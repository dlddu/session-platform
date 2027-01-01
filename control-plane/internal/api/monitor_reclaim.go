package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/kubernetes"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/helperauth"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// Refusal reasons this gate reports. They are a closed set of short slugs: the
// caller is an authenticated manager pod that is about to be told "no" either
// way, and a refusal that does not say which condition failed costs an
// investigation every time. None of them carries a session or pod identifier —
// those go to the log line beside it.
const (
	refuseCallerNotManager = "caller-not-manager-pod"
	refuseTargetMalformed  = "target-malformed"
	refuseGrantMissing     = "grant-missing"
	refuseGrantRead        = "grant-read-failed"
	refuseGrantInvalid     = "grant-not-immutable-or-deleting"
	refuseGrantNotPinned   = "grant-not-pinned"
	refusePinsUnavailable  = "grant-pins-unavailable"
	refuseGrantMismatch    = "grant-does-not-name-this-target"
	refuseCallerIsTarget   = "caller-is-the-target"
	refuseSlotMalformed    = "grant-slot-malformed"
	refuseSlotNotMounted   = "caller-does-not-mount-the-slot"
	refuseLeaseNotHeld     = "caller-does-not-hold-the-slot-lease"
	refuseTenantAbsent     = "grant-names-no-worker-tenant"
)

func RegisterMonitorReclaim(mux *http.ServeMux, client kubernetes.Interface, namespace string, mgr session.Manager, grantUID, grantSource string) {
	verifier := helperauth.New(client, namespace, k8s.DataPlaneServiceAccountName, k8s.MonitorReclaimAudience, k8s.LabelSessionID, k8s.LabelPodRole, k8s.PodRoleWorkload)
	h := monitorReclaim{client, namespace, mgr, verifier.Pod, grantUID, grantSource}
	mux.HandleFunc("POST /api/v1/internal/parent/resume", h.parentResume)
	mux.HandleFunc("POST /api/v1/internal/monitor/sessions/{id}/reclaim-workload-pod", h.serve)
}

type monitorReclaim struct {
	client      kubernetes.Interface
	namespace   string
	mgr         session.Manager
	boundPod    func(*http.Request) (*corev1.Pod, error)
	grantUID    string
	grantSource string
}

const reclaimPinPrefix = "monitor-reclaim.session-platform.io/"

func (h monitorReclaim) checkGrantPin(ctx context.Context, uid string) string {
	if uid == "" {
		return refuseGrantNotPinned
	}
	switch h.grantSource {
	case "":
		if uid == h.grantUID {
			return ""
		}
	case "deployment":
		deployment, err := h.client.AppsV1().Deployments(h.namespace).Get(ctx, "control-plane", metav1.GetOptions{})
		if err != nil || deployment.DeletionTimestamp != nil {
			return refusePinsUnavailable
		}
		if deployment.Annotations[reclaimPinPrefix+uid] == "approved" {
			return ""
		}
	default:
		return refusePinsUnavailable
	}
	return refuseGrantNotPinned
}

func (h monitorReclaim) serve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pod, err := h.boundPod(r)
	if err != nil || pod.DeletionTimestamp != nil || pod.Labels[k8s.LabelWorkloadType] != string(session.WorkloadTypeCodexManager) || pod.Labels["app.kubernetes.io/managed-by"] != "control-plane" {
		h.refuse(w, session.ErrForbidden, refuseCallerNotManager, "", "")
		return
	}
	var target session.WorkloadPodTarget
	if err := decodeRequestBody(r.Body, &target, true); err != nil {
		h.refuse(w, err, refuseTargetMalformed, "", pod.Name)
		return
	}
	if target.Namespace != "" || len(validation.IsDNS1123Label(target.UID)) != 0 {
		h.refuse(w, session.ErrInvalidInput, refuseTargetMalformed, "", pod.Name)
		return
	}
	target.Namespace = h.namespace
	owner := pod.Labels[k8s.LabelSessionID]
	worker := r.PathValue("id")
	grant, err := h.client.CoreV1().ConfigMaps(h.namespace).Get(ctx, "monitor-reclaim-"+target.UID, metav1.GetOptions{})
	if err != nil {
		reason := refuseGrantRead
		if apierrors.IsNotFound(err) {
			reason = refuseGrantMissing
		}
		h.refuse(w, session.ErrForbidden, reason, worker, pod.Name)
		return
	}
	if grant.Immutable == nil || !*grant.Immutable || grant.DeletionTimestamp != nil {
		h.refuse(w, session.ErrForbidden, refuseGrantInvalid, worker, pod.Name)
		return
	}
	if reason := h.checkGrantPin(ctx, string(grant.UID)); reason != "" {
		h.refuse(w, session.ErrForbidden, reason, worker, pod.Name)
		return
	}
	// What the grant pins is the *pod it authorizes*: the session it belongs to,
	// its UID, its name and its node. Who may carry that out is not pinned here
	// — see the lease check below.
	if grant.Data["session"] != worker || grant.Data["uid"] != target.UID || grant.Data["pod"] != target.Name || grant.Data["node"] != target.Node {
		h.refuse(w, session.ErrForbidden, refuseGrantMismatch, worker, pod.Name)
		return
	}
	if owner == "" || owner == worker {
		h.refuse(w, session.ErrForbidden, refuseCallerIsTarget, worker, pod.Name)
		return
	}
	slot, err := strconv.Atoi(grant.Data["slot"])
	if err != nil || slot < 0 {
		h.refuse(w, session.ErrForbidden, refuseSlotMalformed, worker, pod.Name)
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
		h.refuse(w, session.ErrForbidden, refuseSlotNotMounted, worker, pod.Name)
		return
	}
	// This is where the caller's standing is decided, and it is the whole of it.
	// Holding the chat slot's lease *is* being the manager lane right now: the
	// pod is a control-plane-managed codex-manager, it mounts that slot's claim,
	// and the lease names it. Those three together admit exactly one live pod.
	//
	// The grant used to carry a fourth copy of the same claim — an `owner`
	// session id, compared by string. It was not a fourth check but a frozen
	// snapshot of the third: the moment the chat session rotated, the grant
	// named a session that no longer existed and the reclaim it authorized
	// became unusable, while the lease went on naming the real holder correctly.
	// One grant written 2026-12-03 was dead by 2026-12-21, two rotations later,
	// and because the grant is immutable and its UID is pinned in the deployment
	// there was no way to renew it without a repo change. Identity here is a
	// role, not a name.
	lease, err := h.client.CoordinationV1().Leases(h.namespace).Get(ctx, k8s.AuthSlotLeaseName(k8s.AuthPoolCodexChat, slot), metav1.GetOptions{})
	if err != nil || lease.Spec.HolderIdentity == nil || *lease.Spec.HolderIdentity != owner {
		h.refuse(w, session.ErrForbidden, refuseLeaseNotHeld, worker, pod.Name)
		return
	}
	tenant, ok := grant.Data["workerTenant"]
	if !ok {
		h.refuse(w, session.ErrForbidden, refuseTenantAbsent, worker, pod.Name)
		return
	}
	outcome, err := h.mgr.ReclaimMonitorWorkloadPod(ctx, owner, pod.Name, worker, tenant, target)
	if err != nil {
		// The service's own refusals already say what they are in the error.
		h.refuse(w, err, "", worker, pod.Name)
		return
	}
	slog.Info("monitor reclaim accepted", "worker", worker, "owner", owner, "pod", target.Name, "node", target.Node, "outcome", outcome)
	writeJSON(w, http.StatusOK, map[string]any{"sessionId": worker, "target": target, "outcome": outcome})
}

// refuse answers the caller and records the refusal where an investigation can
// find it. Before this, a refused reclaim left no server-side trace at all: the
// monitor's round log said "refused" and the control plane said nothing, so
// which of a dozen conditions had fired could only be guessed at from the
// outside. reason travels in a header rather than the body so that it reaches
// clients that only read the status.
func (h monitorReclaim) refuse(w http.ResponseWriter, err error, reason, worker, callerPod string) {
	refused := errors.Is(err, session.ErrForbidden) || errors.Is(err, session.ErrInvalidInput) ||
		errors.Is(err, session.ErrNotFound) || errors.Is(err, session.ErrConflict)
	if refused {
		w.Header().Set("X-Session-Reclaim", "refused")
		if reason != "" {
			w.Header().Set("X-Session-Reclaim-Reason", reason)
		}
	}
	slog.Warn("monitor reclaim refused", "reason", reason, "worker", worker, "caller_pod", callerPod, "err", err)
	writeErr(w, err)
}
