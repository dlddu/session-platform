package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/api"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	"k8s.io/client-go/kubernetes/fake"
)

// steerServer is the API with a stub agent the test can steer the answer of.
func steerServer(t *testing.T) (*httptest.Server, *agent.StubClient) {
	t.Helper()
	orch := k8s.NewStubOrchestrator("sessions")
	ckpt := archive.NewStubCheckpointer(true)
	stub := agent.NewStubClient()
	mgr := service.New(orch, configmap.NewStore(fake.NewSimpleClientset(), "sessions"), ckpt, stub,
		// A codex session has to be snapshottable here: one of these tests
		// steers a session that has no pod, which is what a snapshot leaves.
		service.WithWorkloadCheckpointer(session.WorkloadTypeCodexManager, ckpt))
	mux := http.NewServeMux()
	api.New(mgr).Routes(mux)
	return httptest.NewServer(mux), stub
}

func steer(t *testing.T, url, id string, body map[string]any) (int, session.Steered) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url+"/api/v1/sessions/"+id+"/steer", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("steer: %v", err)
	}
	defer resp.Body.Close()
	var out session.Steered
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// AC-J9: a codex session's running turn takes the message, and the answer
// says applied — 200, with the turn it landed in.
func TestSteerSession_AppliedReachesThePod(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-ok", "workloadType": "codex-chat"})

	status, out := steer(t, srv.URL, s.ID, map[string]any{"text": "  focus on the newer paper  "})
	if status != http.StatusOK || !out.Applied() {
		t.Fatalf("steer = %d %+v, want 200 applied", status, out)
	}
	if got := stub.Steered(s.Pod); len(got) != 1 || got[0] != "focus on the newer paper" {
		t.Fatalf("pod got %q, want the trimmed message once", got)
	}
}

// A message codex refused is a rejection the caller can act on: 409 with the
// reason, and never reported as delivered.
func TestSteerSession_RejectedIsNotDelivery(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	stub.SteerOutcome = &session.Steered{Status: "rejected", Reason: "expectedTurnId does not match the active turn"}
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-no", "workloadType": "codex-chat"})

	status, out := steer(t, srv.URL, s.ID, map[string]any{"text": "too late"})
	if status != http.StatusConflict || out.Applied() {
		t.Fatalf("steer = %d %+v, want 409 rejected", status, out)
	}
	if out.Reason == "" {
		t.Fatal("a rejection must carry its reason")
	}
}

// Only the codex workloads take free-text mid-turn messages; claude-code's
// mid-turn surface is AC-E2's questions and tool approvals.
func TestSteerSession_WrongWorkloadAndEmptyText(t *testing.T) {
	srv, _ := steerServer(t)
	defer srv.Close()
	_, claude := createRaw(t, srv.URL, map[string]any{"name": "steer-cc", "workloadType": "claude-code"})
	// ErrInvalidState: the session exists but its type has no such surface.
	if status, _ := steer(t, srv.URL, claude.ID, map[string]any{"text": "hi"}); status != http.StatusUnprocessableEntity {
		t.Fatalf("steer a claude-code session = %d, want 422", status)
	}
	_, codex := createRaw(t, srv.URL, map[string]any{"name": "steer-empty", "workloadType": "codex-chat"})
	if status, _ := steer(t, srv.URL, codex.ID, map[string]any{"text": "   "}); status != http.StatusBadRequest {
		t.Fatalf("steer with no text = %d, want 400", status)
	}
	if status, _ := steer(t, srv.URL, "no-such-session", map[string]any{"text": "hi"}); status != http.StatusNotFound {
		t.Fatalf("steer an unknown session = %d, want 404", status)
	}
}

// A caller with several requests in flight names the one it means. The receipt
// has to reach the pod — a relay that dropped it would steer whichever turn
// happened to be running, which is the whole thing being prevented — and the
// answer has to carry where that request stands, separately from what became
// of the delivery.
func TestSteerSession_TargetedReceiptReachesThePodAndAnswersTheTarget(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-target", "workloadType": "codex-chat"})

	status, out := steer(t, srv.URL, s.ID, map[string]any{"text": "wind this one down", "ticket": "run7-3", "seq": 3})
	if status != http.StatusOK || !out.Applied() {
		t.Fatalf("targeted steer = %d %+v, want 200 applied", status, out)
	}
	relayed := stub.SteerRequests()
	if len(relayed) != 1 {
		t.Fatalf("the pod got %d messages, want 1", len(relayed))
	}
	if got := relayed[0].Request; got.Ticket != "run7-3" || got.Seq != 3 || got.Text != "wind this one down" {
		t.Fatalf("the pod got %+v, want the receipt and the words it was given", got)
	}
	if out.Ticket != "run7-3" || out.Target == nil || out.Target.State != "running" {
		t.Fatalf("answer = %+v, want it to name the request it reached", out)
	}
	// Delivered is not ended: nothing in a successful delivery reports the
	// target turn finishing.
	if out.Target.EndStatus != "" {
		t.Fatalf("a delivery reported an ending: %+v", out.Target)
	}
}

// The receipt's own refusal travels back whole: 409 with the state the session
// resolved it to, so the caller learns what its receipt came to rather than
// being told only that something did not work.
func TestSteerSession_ATargetThatIsNotRunningIsARejectionWithItsState(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	stub.SteerOutcome = &session.Steered{
		Status: "rejected",
		Reason: "that request's turn already ended (ok)",
		Ticket: "run7-3",
		Target: &session.SteerTarget{Ticket: "run7-3", Epoch: "run7", Seq: 3, State: "done", EndStatus: "ok"},
	}
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-ended", "workloadType": "codex-chat"})

	status, out := steer(t, srv.URL, s.ID, map[string]any{"text": "wind this one down", "ticket": "run7-3"})
	if status != http.StatusConflict || out.Applied() {
		t.Fatalf("steer an ended target = %d %+v, want 409 rejected", status, out)
	}
	if out.Target == nil || out.Target.State != "done" || out.Target.EndStatus != "ok" {
		t.Fatalf("answer = %+v, want the target's own state and ending", out.Target)
	}
}

// A session with no pod has no run at all, so a receipt for it cannot resolve
// to one of its turns — which is what unknown_run means to whoever holds it.
// Still passive: no restore, no promotion, and nothing relayed.
func TestSteerSession_ASnapshotTargetIsUnknownRunNotADelivery(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-snap", "workloadType": "codex-chat"})
	frozen, err := http.Post(srv.URL+"/api/v1/sessions/"+s.ID+"/snapshot", "application/json", nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	defer frozen.Body.Close()
	if frozen.StatusCode != http.StatusOK {
		t.Fatalf("snapshot = %d, want 200", frozen.StatusCode)
	}

	status, out := steer(t, srv.URL, s.ID, map[string]any{"text": "wind this one down", "ticket": "run7-3"})
	if status != http.StatusConflict || out.Applied() {
		t.Fatalf("steer a snapshot = %d %+v, want 409 rejected", status, out)
	}
	if out.Target == nil || out.Target.State != "unknown_run" {
		t.Fatalf("answer = %+v, want unknown_run", out.Target)
	}
	if len(stub.SteerRequests()) != 0 {
		t.Fatalf("a snapshot was relayed to a pod: %+v", stub.SteerRequests())
	}
}

// seq names a turn of a receipt, so it cannot stand on its own: a number with
// no receipt behind it names nothing and is refused as input.
func TestSteerSession_SeqWithoutATicketIsRefused(t *testing.T) {
	srv, _ := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-seq", "workloadType": "codex-chat"})
	if status, _ := steer(t, srv.URL, s.ID, map[string]any{"text": "hi", "seq": 2}); status != http.StatusBadRequest {
		t.Fatalf("seq without a ticket = %d, want 400", status)
	}
}
