package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	corev1 "k8s.io/api/core/v1"
)

type resumeRecorder struct {
	session.Manager
	calls int
}

func (m *resumeRecorder) ParentResume(_ context.Context, id, pod, uid string, start bool) (string, error) {
	if id != "own" || pod != "manager" || uid != "current" || !start {
		return "", session.ErrForbidden
	}
	m.calls++
	return "prior", nil
}
func TestParentResumeOnlyUsesAuthenticatedPod(t *testing.T) {
	m := &resumeRecorder{}
	pod := &corev1.Pod{}
	pod.Name = "manager"
	pod.UID = "current"
	pod.Labels = map[string]string{k8s.LabelSessionID: "own", k8s.LabelWorkloadType: string(session.WorkloadTypeCodexManager), "app.kubernetes.io/managed-by": "control-plane"}
	h := monitorReclaim{mgr: m, boundPod: func(r *http.Request) (*corev1.Pod, error) {
		if r.Header.Get("Authorization") == "" {
			return nil, session.ErrForbidden
		}
		return pod, nil
	}}
	for _, tc := range []struct {
		body string
		auth bool
		want int
	}{
		{`{"start":true}`, false, 403}, {`{"start":true,"id":"other"}`, true, 400}, {`{"start":true}`, true, 200},
	} {
		r := httptest.NewRequest("POST", "/api/v1/internal/parent/resume", strings.NewReader(tc.body))
		if tc.auth {
			r.Header.Set("Authorization", "test")
		}
		w := httptest.NewRecorder()
		h.parentResume(w, r)
		if w.Code != tc.want {
			t.Fatalf("%s: %d", tc.body, w.Code)
		}
	}
	if m.calls != 1 {
		t.Fatal(m.calls)
	}
}
