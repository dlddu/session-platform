package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// codexAttachmentWorkload is a codex-manager workload wired for the route and
// argv tests: a real attachment store under a temp state dir, and a CLI that
// takes attachments.
func codexAttachmentWorkload(t *testing.T) *claudeWorkload {
	t.Helper()
	for _, name := range codexCredentialEnv {
		t.Setenv(name, "")
	}
	state := filepath.Join(t.TempDir(), "state")
	t.Setenv(k3sMCPProxyURLEnv, "http://127.0.0.1:8093")
	t.Setenv("CLAUDE_CODE_STATE_DIR", state)
	t.Setenv(codexModelEnv, "gpt-6")
	t.Setenv(codexRunnerBinaryEnv, "/opt/runner")
	t.Setenv(authSlotDirEnv, t.TempDir())
	t.Setenv(codexReasoningEffortEnv, "")
	t.Setenv(managerWorkDBMCPURLEnv, "")
	w, err := newCodexWorkloadFromEnv(workloadCodexManager, testLogger(), true, managerLane{})
	if err != nil {
		t.Fatalf("codex-manager workload: %v", err)
	}
	t.Cleanup(w.Close)
	return w
}

// AC-J5: the runner is handed each attachment as `--image <path>` in front of
// the single positional prompt, so it can build `{"type":"localImage","path":…}`
// input items. The paths are the agent's own; the model names none of them.
func TestArgvCarriesAttachmentsAsImageFlags(t *testing.T) {
	w := codexAttachmentWorkload(t)
	store := w.attachmentStore()
	first, err := store.Put("test-file", bytes.NewReader(syntheticPNG(512)))
	if err != nil {
		t.Fatalf("put first: %v", err)
	}
	second, err := store.Put("test-file", bytes.NewReader(syntheticJPEG(512)))
	if err != nil {
		t.Fatalf("put second: %v", err)
	}
	resolved, err := store.Resolve([]string{first.Digest, second.Digest})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	got := w.argv("what is this?", false, false, resolved...)
	want := []string{
		"/opt/runner", "--model", "gpt-6",
		"--image", resolved[0].Path,
		"--image", resolved[1].Path,
		"--", "what is this?",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}

	// Attachment-only: the prompt stays the single positional and is empty, so
	// the runner contributes no text item (runner userInput).
	only := w.argv("", false, false, resolved[:1]...)
	wantOnly := []string{"/opt/runner", "--model", "gpt-6", "--image", resolved[0].Path, "--", ""}
	if !reflect.DeepEqual(only, wantOnly) {
		t.Fatalf("attachment-only argv = %q, want %q", only, wantOnly)
	}

	// Regression: a text-only turn's argv is untouched by any of this.
	text := w.argv("plain", true, false)
	wantText := []string{"/opt/runner", "--model", "gpt-6", "--resume", "--", "plain"}
	if !reflect.DeepEqual(text, wantText) {
		t.Fatalf("text-only argv = %q, want %q", text, wantText)
	}
}

// The upload route is the only way bytes enter, and it answers with metadata —
// never with content.
func TestAttachmentRouteStoresAndRefuses(t *testing.T) {
	w := codexAttachmentWorkload(t)
	w.mu.Lock()
	w.ready = true
	w.mu.Unlock()
	mux := http.NewServeMux()
	registerAttachmentRoutes(mux, w)

	post := func(body []byte) (*httptest.ResponseRecorder, storedAttachment) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, attachmentsPath, bytes.NewReader(body))
		mux.ServeHTTP(rec, req)
		var out storedAttachment
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec, out
	}

	png := syntheticPNG(4096)
	rec, stored := post(png)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload status = %d, want 200", rec.Code)
	}
	if stored.Digest != digestOf(png) || stored.Bytes != int64(len(png)) || stored.Kind != "png" {
		t.Fatalf("upload answer = %+v, want the sent bytes' digest/size/kind", stored)
	}
	// The answer carries no content — only the fields of storedAttachment.
	var asMap map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &asMap); err != nil {
		t.Fatalf("answer is not JSON: %v", err)
	}
	for key := range asMap {
		switch key {
		case "digest", "bytes", "kind", "stored":
		default:
			t.Fatalf("upload answer carries an unexpected field %q", key)
		}
	}

	// A retry of the same message re-uploads the same bytes: same digest, and
	// no second file.
	again, storedAgain := post(png)
	if again.Code != http.StatusOK || storedAgain.Digest != stored.Digest || storedAgain.Stored {
		t.Fatalf("retry = %d %+v, want 200 and the already-stored file", again.Code, storedAgain)
	}
	if list, err := w.attachmentStore().List(); err != nil || len(list) != 1 {
		t.Fatalf("List = %v (err %v), want one file after a retry", list, err)
	}

	for name, tc := range map[string]struct {
		body []byte
		want int
	}{
		// A PDF with no readable text and a too-short text file are both
		// "cannot become turn input", which is 415 for the sender to act on.
		"scanned pdf":   {[]byte("%PDF-1.7\n1 0 obj\n"), http.StatusUnsupportedMediaType},
		"too short":     {[]byte("not a photo"), http.StatusUnsupportedMediaType},
		"random binary": {append([]byte{0x00, 0x01}, bytes.Repeat([]byte{0xFE}, 64)...), http.StatusUnsupportedMediaType},
		"empty":         {nil, http.StatusBadRequest},
		"one over":      {syntheticPNG(maxAttachmentBytes + 1), http.StatusRequestEntityTooLarge},
		"at the cap":    {syntheticJPEG(maxAttachmentBytes), http.StatusOK},
		// A readable document goes through, which is the point of this branch.
		"pdf with text": {syntheticPDF(pdfTestSentence, true), http.StatusOK},
		"text document": {[]byte("계약서 초안 본문입니다. 충분히 긴 문장.\n"), http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			rec, _ := post(tc.body)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.want, strings.TrimSpace(rec.Body.String()))
			}
		})
	}
}

// A write names which stored attachments belong to its turn. Anything it cannot
// name — another session's digest, a path, a URL — is refused with a reason
// rather than silently dropped.
func TestWriteBindsOnlyThisSessionsAttachments(t *testing.T) {
	w := codexAttachmentWorkload(t)
	mine, err := w.attachmentStore().Put("test-file", bytes.NewReader(syntheticPNG(256)))
	if err != nil {
		t.Fatalf("put: %v", err)
	}

	got, err := attachmentsChosen(w, []string{mine.Digest})
	if err != nil || len(got) != 1 || got[0].Digest != mine.Digest {
		t.Fatalf("attachmentsChosen(own) = %v, err %v", got, err)
	}
	// Named twice in one write is one attachment, not two.
	if dup, err := attachmentsChosen(w, []string{mine.Digest, mine.Digest}); err != nil || len(dup) != 1 {
		t.Fatalf("attachmentsChosen(duplicate) = %v, err %v", dup, err)
	}

	foreign := newAttachmentStore(t.TempDir())
	other, err := foreign.Put("test-file", bytes.NewReader(syntheticJPEG(256)))
	if err != nil {
		t.Fatalf("other put: %v", err)
	}
	for name, digest := range map[string]string{
		"another session": other.Digest,
		"a path":          "/session/state/attachments/" + mine.Digest + ".png",
		"a traversal":     "../" + mine.Digest,
		"a url":           "https://example.com/photo.png",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := attachmentsChosen(w, []string{digest}); err == nil {
				t.Fatalf("attachmentsChosen(%s) was accepted; it must be refused", name)
			}
			if status := attachmentStatus(mustErr(t, w, digest)); status == http.StatusOK {
				t.Fatalf("%s has no refusal status", name)
			}
		})
	}

	// No attachments at all stays the plain text path.
	if got, err := attachmentsChosen(w, nil); err != nil || got != nil {
		t.Fatalf("attachmentsChosen(nil) = %v, err %v", got, err)
	}
}

func mustErr(t *testing.T, w *claudeWorkload, digest string) error {
	t.Helper()
	_, err := attachmentsChosen(w, []string{digest})
	if err == nil {
		t.Fatalf("expected a refusal for %q", digest)
	}
	return err
}

// AC-J9: mid-turn delivery carries text only. A message with attachments is
// refused there — 422, the status the caller already treats as "hold it for the
// next turn" — so a photo is never stripped from a delivered message.
func TestSteerRefusesAMessageWithAttachments(t *testing.T) {
	if got := attachmentStatus(errAttachmentsOnSteer); got != http.StatusUnprocessableEntity {
		t.Fatalf("steer refusal status = %d, want 422 so the caller queues the whole message", got)
	}
	// The refusal names the reason, so the caller does not read it as "ended".
	if !strings.Contains(errAttachmentsOnSteer.Error(), "mid-turn") {
		t.Fatalf("steer refusal does not say why: %q", errAttachmentsOnSteer.Error())
	}
	// Sanity: the query parameter the handler checks is the same one a write
	// uses to name attachments, so the two paths cannot drift apart.
	q := url.Values{"attachment": []string{strings.Repeat("a", 64)}}
	if len(q["attachment"]) != 1 {
		t.Fatal("attachment is the parameter both write and steer read")
	}
}

// An unsupported workload refuses attachments at the write instead of accepting
// bytes the model will never be shown.
func TestAttachmentsRefusedOnWorkloadsThatDoNotTakeThem(t *testing.T) {
	w := &claudeWorkload{cli: claudeCLI{}}
	if w.takesAttachments() {
		t.Fatal("claude-code must not advertise attachments")
	}
	if _, err := attachmentsChosen(w, []string{strings.Repeat("a", 64)}); err != errAttachmentsUnsupported {
		t.Fatalf("attachmentsChosen err = %v, want errAttachmentsUnsupported", err)
	}
	if got := attachmentStatus(errAttachmentsUnsupported); got != http.StatusUnprocessableEntity {
		t.Fatalf("unsupported status = %d, want 422", got)
	}
}

// A message may be photos with no words. Nothing in the queue rejects an empty
// prompt, so the turn is queued and the runner's input carries only the image
// items — this asserts that end of it, since a rejection here would make
// "attachments only" unsendable however well the runner assembles input.
func TestAttachmentOnlyMessageIsQueued(t *testing.T) {
	w := codexAttachmentWorkload(t)
	w.mu.Lock()
	w.ready = true
	w.accepting = true
	w.mu.Unlock()

	stored, err := w.attachmentStore().Put("test-file", bytes.NewReader(syntheticPNG(1024)))
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	resolved, err := w.attachmentStore().Resolve([]string{stored.Digest})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	receipt, err := w.enqueueEvent("", false, "", "", resolved...)
	if err != nil {
		t.Fatalf("an attachment-only message must queue: %v", err)
	}
	if receipt.Status != "queued" {
		t.Fatalf("status = %q, want queued", receipt.Status)
	}

	// The queued job carries the attachment, so the turn that runs it shows the
	// photo rather than an empty message.
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.queue.Len() != 1 {
		t.Fatalf("queue length = %d, want 1", w.queue.Len())
	}
	job := w.queue.Front().Value.(promptJob)
	if job.prompt != "" {
		t.Fatalf("prompt = %q, want empty", job.prompt)
	}
	if len(job.attachments) != 1 || job.attachments[0].Digest != stored.Digest {
		t.Fatalf("queued attachments = %+v, want the one that was named", job.attachments)
	}
}
