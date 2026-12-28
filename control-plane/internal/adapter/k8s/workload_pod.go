package k8s

import (
	"context"
	"fmt"
	"strings"

	"github.com/dlddu/session-platform/control-plane/internal/session"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
)

func (o *ClientOrchestrator) ReclaimWorkloadPod(ctx context.Context, id string, target session.WorkloadPodTarget) (string, error) {
	if target.Namespace != o.namespace || len(validation.IsDNS1123Subdomain(target.Name)) != 0 ||
		(target.Name != podName(id) && !strings.HasPrefix(target.Name, podName(id)+"-r")) {
		return "", session.ErrInvalidInput
	}
	pods := o.client.CoreV1().Pods(o.namespace)
	pod, err := pods.Get(ctx, target.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return "absent", nil
	}
	if err != nil {
		return "", err
	}
	labels := pod.Labels
	// The type label is checked for what it must not be, not for what it must
	// be. This is the apiserver-side identity fence — UID, resource version,
	// node, ownership and the session it belongs to — and which workload a
	// frozen session ran is the service's question, already answered against the
	// stored record and the durable manifest before the call gets here. Demanding
	// one type here refused every other type that freezes identically.
	//
	// codex-manager is excluded all the same: an unstated type likewise, because
	// a pod that does not say what it runs is not a pod to delete on a label.
	if string(pod.UID) != target.UID || pod.ResourceVersion == "" || pod.Spec.NodeName != target.Node ||
		labels[labelManagedBy] != managedByValue || labels[LabelPodRole] != PodRoleWorkload ||
		labels[LabelSessionID] != id || labels[LabelWorkloadType] == "" ||
		labels[LabelWorkloadType] == string(session.WorkloadTypeCodexManager) {
		return "", fmt.Errorf("%w: workload pod identity changed", session.ErrConflict)
	}
	if pod.DeletionTimestamp != nil {
		return "terminating", nil
	}
	// Preserve dependents including shared PVCs. ResourceVersion fences changes
	// to the ownership evidence between the GET and the apiserver's DELETE.
	policy := metav1.DeletePropagationOrphan
	err = pods.Delete(ctx, pod.Name, metav1.DeleteOptions{PropagationPolicy: &policy,
		Preconditions: &metav1.Preconditions{UID: &pod.UID, ResourceVersion: &pod.ResourceVersion}})
	if apierrors.IsNotFound(err) {
		return "absent", nil
	}
	if apierrors.IsConflict(err) {
		return "", fmt.Errorf("%w: workload pod changed before deletion", session.ErrConflict)
	}
	if err != nil {
		return "", err
	}
	return "accepted", nil
}
