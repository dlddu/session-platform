package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

func (h monitorReclaim) parentResume(w http.ResponseWriter, r *http.Request) {
	pod, err := h.boundPod(r)
	if err != nil || pod == nil || pod.DeletionTimestamp != nil || pod.Labels[k8s.LabelWorkloadType] != string(session.WorkloadTypeCodexManager) || pod.Labels["app.kubernetes.io/managed-by"] != "control-plane" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	var request struct {
		Start bool `json:"start"`
	}
	if decodeRequestBody(r.Body, &request, true) != nil {
		w.WriteHeader(400)
		return
	}
	mgr, ok := h.mgr.(interface {
		ParentResume(context.Context, string, string, string, bool) (string, error)
	})
	if !ok {
		w.WriteHeader(501)
		return
	}
	last, err := mgr.ParentResume(r.Context(), pod.Labels[k8s.LabelSessionID], pod.Name, string(pod.UID), request.Start)
	if err != nil {
		w.WriteHeader(409)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"uid": string(pod.UID), "last": last})
}
