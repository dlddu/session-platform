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

// AC-J9 + AC-N11: a message may name which conversation of a manager pod its
// receipt belongs to, with the read's vocabulary and the read's default.
//
// The lane travels because a receipt is a *lane's*: both lanes number their own
// turns, so the same receipt string names a turn in either, and a lane guessed
// wrong would reach the other lane's request.
func TestSteerSession_LaneNamesWhichConversationTheReceiptIsIn(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-lane", "workloadType": "codex-manager"})

	status, out := steer(t, srv.URL, s.ID, map[string]any{
		"text": "이건 그만해 주세요", "ticket": "e7-9", "seq": 9, "lane": "monitor",
	})
	if status != http.StatusOK || !out.Applied() {
		t.Fatalf("steer = %d %+v, want 200 applied", status, out)
	}
	got := stub.SteerRequests()
	if len(got) != 1 {
		t.Fatalf("want one relayed message, got %d", len(got))
	}
	if got[0].Request.Lane != session.LaneMonitor {
		t.Fatalf("lane reached the agent as %q, want %q", got[0].Request.Lane, session.LaneMonitor)
	}
	if got[0].Request.Ticket != "e7-9" || got[0].Request.Seq != 9 {
		t.Fatalf("the receipt must travel with its lane, got %+v", got[0].Request)
	}
}

// Backward compatibility: a message that mentions no lane is the person's chat,
// exactly as before the pair existed.
func TestSteerSession_NoLaneIsTheParentChat(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-default", "workloadType": "codex-chat"})

	if status, out := steer(t, srv.URL, s.ID, map[string]any{"text": "그대로"}); status != http.StatusOK || !out.Applied() {
		t.Fatalf("steer = %d %+v, want 200 applied", status, out)
	}
	got := stub.SteerRequests()
	if len(got) != 1 || !got[0].Request.Lane.IsDefault() {
		t.Fatalf("a message with no lane must be the default lane, got %+v", got)
	}
}

// A misspelt lane is refused rather than defaulted: a client that thinks it is
// steering the monitor must never silently reach the chat.
func TestSteerSession_UnknownLaneIsRefused(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-bad-lane", "workloadType": "codex-manager"})

	status, _ := steer(t, srv.URL, s.ID, map[string]any{"text": "x", "lane": "moniter"})
	if status != http.StatusBadRequest {
		t.Fatalf("steer with a misspelt lane = %d, want 400", status)
	}
	if got := stub.SteerRequests(); len(got) != 0 {
		t.Fatalf("nothing should have been relayed, got %+v", got)
	}
}

// Naming the second conversation of a session that runs only one is its own
// refusal — not a silent fall back to the chat.
//
// codex-task is the single-lane steerable workload: "codex-chat" is the legacy
// spelling of codex-manager and folds to it (NormalizeWorkloadType), so it is
// a paired session and would be the wrong case to assert here.
func TestSteerSession_MonitorLaneOnASingleLaneSessionIsUnsupported(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-single", "workloadType": "codex-task"})

	status, _ := steer(t, srv.URL, s.ID, map[string]any{"text": "x", "ticket": "r1-1", "lane": "monitor"})
	if status == http.StatusOK {
		t.Fatalf("a single-lane session must refuse the monitor lane, got %d", status)
	}
	if got := stub.SteerRequests(); len(got) != 0 {
		t.Fatalf("nothing should have been relayed, got %+v", got)
	}
}

// SERVER BOUNDARY. A message that names a lane must name the request too, for
// **every** client — not just the one app that happens to send a ticket.
//
// Without this the lane would relay as the *untargeted* steer, which the agent
// delivers to whichever turn is running in that lane. That would make the
// monitor lane reachable as general input, which is a wider power than naming
// one handed-over request — the only thing `lane` was opened for. The refusal
// happens before the session is looked up and before the agent is called, so
// nothing is forwarded.
func TestSteerSession_MonitorLaneRequiresANamedRequest(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-lane-unnamed", "workloadType": "codex-manager"})

	// No ticket at all, an explicitly empty one, and a whitespace-only one: the
	// three shapes a caller can reach "named a lane but no request" by.
	for _, body := range []map[string]any{
		{"text": "일반 입력", "lane": "monitor"},
		{"text": "일반 입력", "ticket": "", "lane": "monitor"},
		{"text": "일반 입력", "ticket": "   ", "lane": "monitor"},
	} {
		status, _ := steer(t, srv.URL, s.ID, body)
		if status != http.StatusBadRequest {
			t.Fatalf("steer %v = %d, want 400", body, status)
		}
	}
	if got := stub.SteerRequests(); len(got) != 0 {
		t.Fatalf("an unnamed lane message must forward nothing, got %+v", got)
	}
}

// And the two paths that must keep working: a correctly named monitor target
// forwards exactly once, and the parent lane's own untargeted message — the
// one every client that predates lanes sends — is untouched.
func TestSteerSession_NamedMonitorForwardsOnceAndParentStaysUntargeted(t *testing.T) {
	srv, stub := steerServer(t)
	defer srv.Close()
	_, s := createRaw(t, srv.URL, map[string]any{"name": "steer-lane-ok", "workloadType": "codex-manager"})

	if status, out := steer(t, srv.URL, s.ID, map[string]any{
		"text": "B만 그만", "ticket": "m7-9", "seq": 9, "lane": "monitor",
	}); status != http.StatusOK || !out.Applied() {
		t.Fatalf("named monitor steer = %d %+v, want 200 applied", status, out)
	}
	got := stub.SteerRequests()
	if len(got) != 1 {
		t.Fatalf("want exactly one forward, got %d", len(got))
	}
	if got[0].Request.Lane != session.LaneMonitor || got[0].Request.Ticket != "m7-9" {
		t.Fatalf("the forward must carry the lane and its receipt, got %+v", got[0].Request)
	}

	// The parent lane keeps the untargeted path: no lane, no ticket, applied.
	if status, out := steer(t, srv.URL, s.ID, map[string]any{"text": "부모 일반 입력"}); status != http.StatusOK || !out.Applied() {
		t.Fatalf("parent untargeted steer = %d %+v, want 200 applied", status, out)
	}
	got = stub.SteerRequests()
	if len(got) != 2 {
		t.Fatalf("want a second forward for the parent, got %d", len(got))
	}
	if !got[1].Request.Lane.IsDefault() || got[1].Request.Ticket != "" {
		t.Fatalf("the parent's own message must stay untargeted and lane-less, got %+v", got[1].Request)
	}
}
