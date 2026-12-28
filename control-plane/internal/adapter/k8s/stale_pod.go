package k8s

import (
	"context"
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// ObservedWorkloadPod is one workload pod as the apiserver reports it, reduced
// to what deciding "does any session record still own this pod?" needs.
//
// It carries UID and Node because that pair is what a later reclaim fences on
// (WorkloadPodTarget): a pod recreated under the same name between the sweep's
// read and its delete is a different pod, and the preconditions must say so.
type ObservedWorkloadPod struct {
	Name         string
	UID          string
	Node         string
	SessionID    string
	WorkloadType session.WorkloadType
	CreatedAt    time.Time
	// Terminating is true once the apiserver accepted a delete for this pod.
	// Such a pod is already going, so a sweep counts it as in progress rather
	// than as something it still has to act on.
	Terminating bool
}

// Target renders the pod as the coordinate a reclaim fences on.
func (p ObservedWorkloadPod) Target(namespace string) session.WorkloadPodTarget {
	return session.WorkloadPodTarget{Namespace: namespace, Name: p.Name, UID: p.UID, Node: p.Node}
}

// workloadPodSelector narrows the list to pods this control plane provisioned
// as a session's *workload* pod. Both labels matter: managed-by keeps the
// selector off anything the platform did not create, and pod-role keeps a
// session's auxiliary pods (AC-F4) from being read as a second workload pod
// for the same session id.
func workloadPodSelector() string {
	return fmt.Sprintf("%s=%s,%s=%s", labelManagedBy, managedByValue, LabelPodRole, PodRoleWorkload)
}

// ListWorkloadPods returns every workload pod this control plane owns in its
// namespace, following the apiserver's continue tokens to the end.
//
// Paging is not optional here. A caller that reads one page and stops would
// silently treat the pods beyond it as absent, and "absent" is exactly the
// conclusion a sweep must never reach by accident — so a truncated read has to
// be either completed or reported as a failure, never rounded down to what the
// first page happened to hold.
func (o *ClientOrchestrator) ListWorkloadPods(ctx context.Context) ([]ObservedWorkloadPod, error) {
	var observed []ObservedWorkloadPod
	opts := metav1.ListOptions{LabelSelector: workloadPodSelector(), Limit: 200}
	for {
		page, err := o.client.CoreV1().Pods(o.namespace).List(ctx, opts)
		if err != nil {
			return nil, err
		}
		for i := range page.Items {
			pod := &page.Items[i]
			// A pod with no session id cannot be matched against any record, and
			// guessing an owner from its name is how a sweep deletes the wrong
			// thing. Skipping it keeps it visible to an operator and untouched.
			id := pod.Labels[LabelSessionID]
			if id == "" {
				continue
			}
			// An absent or unrecognised type is reported as the empty type
			// rather than dropped, and deliberately not run through
			// NormalizeWorkloadType — that folds "" to shell, which would turn
			// "this pod does not say what it runs" into a confident claim that
			// it runs a shell. The caller protects what it cannot classify.
			var workload session.WorkloadType
			if raw := pod.Labels[LabelWorkloadType]; raw != "" {
				if normalized, err := session.NormalizeWorkloadType(session.WorkloadType(raw)); err == nil {
					workload = normalized
				}
			}
			observed = append(observed, ObservedWorkloadPod{
				Name:         pod.Name,
				UID:          string(pod.UID),
				Node:         pod.Spec.NodeName,
				SessionID:    id,
				WorkloadType: workload,
				CreatedAt:    pod.CreationTimestamp.Time.UTC(),
				Terminating:  pod.DeletionTimestamp != nil,
			})
		}
		if page.Continue == "" {
			return observed, nil
		}
		opts.Continue = page.Continue
	}
}
