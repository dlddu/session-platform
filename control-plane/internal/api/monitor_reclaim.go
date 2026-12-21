package api

import (
	"errors"
	"net/http"
	"strconv"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/kubernetes"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/helperauth"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

func RegisterMonitorReclaim(mux *http.ServeMux, client kubernetes.Interface, namespace string, mgr session.Manager, grantUID string) {
	verifier := helperauth.New(client, namespace, k8s.DataPlaneServiceAccountName, k8s.MonitorReclaimAudience, k8s.LabelSessionID, k8s.LabelPodRole, k8s.PodRoleWorkload)
	h := monitorReclaim{client, namespace, mgr, verifier.Pod, grantUID}
	mux.HandleFunc("POST /api/v1/internal/monitor/sessions/{id}/reclaim-workload-pod", h.serve)
}

type monitorReclaim struct {
	client    kubernetes.Interface
	namespace string
	mgr       session.Manager
	boundPod  func(*http.Request) (*corev1.Pod, error)
	grantUID  string
}

func (h monitorReclaim) serve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pod, err := h.boundPod(r)
	if err != nil || pod.DeletionTimestamp != nil || pod.Labels[k8s.LabelWorkloadType] != string(session.WorkloadTypeCodexManager) || pod.Labels["app.kubernetes.io/managed-by"] != "control-plane" {
		reclaimError(w, session.ErrForbidden)
		return
	}
	var target session.WorkloadPodTarget
	if err := decodeRequestBody(r.Body, &target, true); err != nil {
		reclaimError(w, err)
		return
	}
	if target.Namespace != "" || len(validation.IsDNS1123Label(target.UID)) != 0 {
		reclaimError(w, session.ErrInvalidInput)
		return
	}
	target.Namespace = h.namespace
	owner := pod.Labels[k8s.LabelSessionID]
	worker := r.PathValue("id")
	grant, err := h.client.CoreV1().ConfigMaps(h.namespace).Get(ctx, "monitor-reclaim-"+target.UID, metav1.GetOptions{})
	if err != nil || h.grantUID == "" || string(grant.UID) != h.grantUID || grant.Immutable == nil || !*grant.Immutable || grant.DeletionTimestamp != nil || grant.Data["owner"] != owner || owner == "" || owner == worker ||
		grant.Data["session"] != worker || grant.Data["uid"] != target.UID || grant.Data["pod"] != target.Name || grant.Data["node"] != target.Node {
		reclaimError(w, session.ErrForbidden)
		return
	}
	slot, err := strconv.Atoi(grant.Data["slot"])
	if err != nil || slot < 0 {
		reclaimError(w, session.ErrForbidden)
		return
	}
	claim := k8s.AuthSlotClaimName(h.namespace, k8s.AuthPoolCodexChat, slot)
	mounted := false
	for _, v := range pod.Spec.Volumes {
		if v.Name == k8s.AuthSlotVolumeName && v.PersistentVolumeClaim != nil && v.PersistentVolumeClaim.ClaimName == claim {
			mounted = true
		}
	}
	if !mounted {
		reclaimError(w, session.ErrForbidden)
		return
	}
	lease, err := h.client.CoordinationV1().Leases(h.namespace).Get(ctx, k8s.AuthSlotLeaseName(k8s.AuthPoolCodexChat, slot), metav1.GetOptions{})
	if err != nil || lease.Spec.HolderIdentity == nil || *lease.Spec.HolderIdentity != owner {
		reclaimError(w, session.ErrForbidden)
		return
	}
	tenant, ok := grant.Data["workerTenant"]
	if !ok {
		reclaimError(w, session.ErrForbidden)
		return
	}
	outcome, err := h.mgr.ReclaimMonitorWorkloadPod(ctx, owner, pod.Name, worker, tenant, target)
	if err != nil {
		reclaimError(w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, map[string]any{"sessionId": worker, "target": target, "outcome": outcome})
}

func reclaimError(w http.ResponseWriter, err error) {
	if errors.Is(err, session.ErrForbidden) || errors.Is(err, session.ErrInvalidInput) || errors.Is(err, session.ErrNotFound) || errors.Is(err, session.ErrConflict) {
		w.Header().Set("X-Session-Reclaim", "refused")
	}
	writeErr(w, err)
}
