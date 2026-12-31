package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	coord "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// rotationRecorder accepts whichever manager the gate let through and records
// which one it was, so a test can assert the caller's identity reached the
// service rather than asserting one fixed name.
type rotationRecorder struct {
	session.Manager
	calls int
	owner string
}

func (m *rotationRecorder) ReclaimMonitorWorkloadPod(_ context.Context, owner, _, _, _ string, _ session.WorkloadPodTarget) (string, error) {
	m.calls++
	m.owner = owner
	return "accepted", nil
}

// rotationGate builds the gate with a grant whose recorded owner is grantOwner
// and a caller/lease holder of callerOwner, which is how a chat session
// rotation looks from here: the grant keeps naming who held the slot when it
// was written, the lease names who holds it now.
func rotationGate(t *testing.T, grantOwner, callerOwner, leaseHolder string) (*httptest.ResponseRecorder, *rotationRecorder) {
	t.Helper()
	immutable := true
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "manager-pod", Labels: map[string]string{
		k8s.LabelWorkloadType: "codex-manager", k8s.LabelSessionID: callerOwner,
		"app.kubernetes.io/managed-by": "control-plane",
	}}, Spec: corev1.PodSpec{Volumes: []corev1.Volume{{Name: k8s.AuthSlotVolumeName,
		VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "ns-codex-chat-auth-0"}}}}}}
	cs := fake.NewSimpleClientset(
		&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "monitor-reclaim-expected", Namespace: "ns", UID: "verified-object"},
			Immutable: &immutable, Data: map[string]string{
				"owner": grantOwner, "workerTenant": "workers", "session": "worker",
				"pod": "sess-worker", "uid": "expected", "node": "node", "slot": "0",
			}},
		&coord.Lease{ObjectMeta: metav1.ObjectMeta{Name: "codex-chat-auth-0", Namespace: "ns"},
			Spec: coord.LeaseSpec{HolderIdentity: &leaseHolder}})
	mgr := &rotationRecorder{}
	h := monitorReclaim{cs, "ns", mgr, func(*http.Request) (*corev1.Pod, error) { return pod, nil }, "verified-object", ""}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"sess-worker","uid":"expected","node":"node"}`))
	req.SetPathValue("id", "worker")
	w := httptest.NewRecorder()
	h.serve(w, req)
	return w, mgr
}

// TestMonitorReclaimSurvivesChatSessionRotation: holding the slot's lease is
// what makes a caller the manager lane, and a grant written before a rotation
// must not expire because the session id it happened to record is gone. One
// real grant died that way after two rotations, and the pod it authorized sat
// for twenty days.
func TestMonitorReclaimSurvivesChatSessionRotation(t *testing.T) {
	// The grant remembers the session that held the slot when it was written;
	// the caller is a later one, and the lease says so.
	w, mgr := rotationGate(t, "8d5d25c6-old-session", "5d44872d-current", "5d44872d-current")
	if w.Code != 200 || mgr.calls != 1 {
		t.Fatalf("code=%d calls=%d body=%s — the current lease holder may carry out the grant", w.Code, mgr.calls, w.Body.String())
	}
	if mgr.owner != "5d44872d-current" {
		t.Errorf("owner reaching the service = %q, want the caller that holds the lease", mgr.owner)
	}
}

// TestMonitorReclaimStillRefusesNonHolder is the boundary the rotation case
// must not cross: a manager pod that does not hold the slot's lease is not the
// manager lane, whatever the grant records.
func TestMonitorReclaimStillRefusesNonHolder(t *testing.T) {
	// The grant even names this caller — and it is still refused, because the
	// lease names somebody else.
	w, mgr := rotationGate(t, "impostor", "impostor", "5d44872d-current")
	if w.Code < 400 || mgr.calls != 0 {
		t.Fatalf("code=%d calls=%d — only the lease holder may carry out a reclaim", w.Code, mgr.calls)
	}
	if got := w.Header().Get("X-Session-Reclaim-Reason"); got != refuseLeaseNotHeld {
		t.Errorf("reason = %q, want %q", got, refuseLeaseNotHeld)
	}
}

// TestMonitorReclaimRefusalNamesItsCondition: a refusal that does not say which
// condition fired costs an investigation every time. This one did, for fifteen
// days.
func TestMonitorReclaimRefusalNamesItsCondition(t *testing.T) {
	for _, tc := range []struct {
		name       string
		grant      string
		caller     string
		lease      string
		wantReason string
	}{
		{"lease held by another", "x", "x", "y", refuseLeaseNotHeld},
		{"caller is the target", "x", "worker", "worker", refuseCallerIsTarget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, mgr := rotationGate(t, tc.grant, tc.caller, tc.lease)
			if mgr.calls != 0 {
				t.Fatalf("unsafe acceptance")
			}
			if got := w.Header().Get("X-Session-Reclaim"); got != "refused" {
				t.Errorf("X-Session-Reclaim = %q, want refused", got)
			}
			if got := w.Header().Get("X-Session-Reclaim-Reason"); got != tc.wantReason {
				t.Errorf("reason = %q, want %q", got, tc.wantReason)
			}
		})
	}
}
