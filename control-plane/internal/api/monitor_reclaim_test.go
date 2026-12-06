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

type monitorReclaimRecorder struct {
	session.Manager
	calls int
}

func (m *monitorReclaimRecorder) ReclaimMonitorWorkloadPod(_ context.Context, owner, pod, id, tenant string, target session.WorkloadPodTarget) (string, error) {
	if owner != "manager" || pod != "manager-pod" || id != "worker" || tenant != "workers" || target.Namespace != "ns" || target.UID != "expected" {
		return "", session.ErrForbidden
	}
	m.calls++
	return "accepted", nil
}

func TestMonitorReclaimOwnerAndSlot(t *testing.T) {
	for _, tc := range []string{"valid", "worker caller", "other manager", "reassigned slot", "other claim", "other name", "other UID", "namespace", "invalid token", "missing grant", "unconfigured", "recreated grant"} {
		t.Run(tc, func(t *testing.T) {
			immutable := true
			approvedUID := "verified-object"
			owner := "manager"
			holder := owner
			typ := "codex-manager"
			claim := "ns-codex-chat-auth-0"
			name := "sess-worker"
			uid := "expected"
			ns := ""
			switch tc {
			case "unconfigured":
				approvedUID = ""
			case "recreated grant":
				approvedUID = "previous-object"
			case "worker caller":
				typ = "codex-task"
			case "other manager":
				owner = "other"
			case "reassigned slot":
				holder = "other"
			case "other claim":
				claim = "ns-codex-chat-auth-1"
			case "other name":
				name = "other"
			case "other UID":
				uid = "new"
			case "namespace":
				ns = "another"
			case "missing grant":
				immutable = false
			}
			pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "manager-pod", Labels: map[string]string{k8s.LabelWorkloadType: typ, k8s.LabelSessionID: owner, "app.kubernetes.io/managed-by": "control-plane"}}, Spec: corev1.PodSpec{Volumes: []corev1.Volume{{Name: k8s.AuthSlotVolumeName, VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: claim}}}}}}
			cs := fake.NewSimpleClientset(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "monitor-reclaim-expected", Namespace: "ns", UID: "verified-object"}, Immutable: &immutable, Data: map[string]string{"owner": "manager", "workerTenant": "workers", "session": "worker", "pod": "sess-worker", "uid": "expected", "node": "node", "slot": "0"}},
				&coord.Lease{ObjectMeta: metav1.ObjectMeta{Name: "codex-chat-auth-0", Namespace: "ns"}, Spec: coord.LeaseSpec{HolderIdentity: &holder}})
			mgr := &monitorReclaimRecorder{}
			h := monitorReclaim{cs, "ns", mgr, func(*http.Request) (*corev1.Pod, error) {
				if tc == "invalid token" {
					return nil, session.ErrForbidden
				}
				return pod, nil
			}, approvedUID}
			req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"`+name+`","uid":"`+uid+`","node":"node","namespace":"`+ns+`"}`))
			req.SetPathValue("id", "worker")
			w := httptest.NewRecorder()
			h.serve(w, req)
			if tc == "valid" {
				if w.Code != 200 || mgr.calls != 1 {
					t.Fatalf("valid %d %s", w.Code, w.Body.String())
				}
			} else if w.Code < 400 || mgr.calls != 0 {
				t.Fatalf("unsafe acceptance %d", w.Code)
			}
		})
	}
}
