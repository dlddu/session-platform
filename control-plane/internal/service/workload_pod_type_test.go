package service_test

import (
	"context"
	"errors"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// reclaimFixture stands up one snapshotted session of the given workload type
// with its leftover pod on a fake apiserver, and returns a reclaim call for it.
// podType is what the pod's label states, which is not always the session's
// type: the two disagreeing is how the apiserver-side fence is exercised.
func reclaimFixture(t *testing.T, workload session.WorkloadType, podType string) func() (string, error) {
	t.Helper()
	ctx := context.Background()
	const id = "abc"
	target := session.WorkloadPodTarget{Namespace: "sessions", Name: "sess-abc-rold", UID: "uid-old", Node: "worker"}
	labels := map[string]string{
		"app.kubernetes.io/managed-by": "control-plane",
		k8s.LabelSessionID:             id,
		k8s.LabelPodRole:               k8s.PodRoleWorkload,
	}
	if podType != "" {
		labels[k8s.LabelWorkloadType] = podType
	}
	pod := &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: target.Namespace, Name: target.Name, UID: "uid-old", ResourceVersion: "42", Labels: labels},
		Spec:       v1.PodSpec{NodeName: target.Node},
	}
	cs := fake.NewSimpleClientset(pod)
	store := configmap.NewStore(cs, target.Namespace)
	manifests := newMemManifests()
	archives := &memAutoArchives{writers: make(map[string]string)}
	ref, err := archives.ArchiveRef(id)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(k8s.NewClientOrchestrator(cs, target.Namespace), store, nil, nil,
		service.WithSessionManifests(manifests), service.WithAutoArchives(archives))
	snapshot := &session.Session{
		ID: id, Tenant: "a", WorkloadType: workload, State: session.StateSnapshot,
		Checkpoint: &session.Checkpoint{Ref: ref, Writer: session.SnapshotWriter("generation")},
	}
	if err := store.Put(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	manager := &session.Session{ID: "manager", Pod: "current-manager", WorkloadType: session.WorkloadTypeCodexManager, State: session.StateActive}
	if err := store.Put(ctx, manager); err != nil {
		t.Fatal(err)
	}
	if err := manifests.PutManifest(ctx, session.ManifestFor(snapshot, snapshot.Checkpoint)); err != nil {
		t.Fatal(err)
	}
	archives.write(id, snapshot.Checkpoint.Writer)
	return func() (string, error) {
		return svc.ReclaimMonitorWorkloadPod(ctx, manager.ID, manager.Pod, id, "a", target)
	}
}

// TestReclaimWorkloadPodAcceptsEveryArchivedType: what makes a leftover pod
// reclaimable is that its session is frozen with the state durably elsewhere,
// not which workload it ran. Every type freezes through the same
// generation-fenced archive, so pinning the reclaim to codex-task refused the
// rest for no safety the surrounding conditions did not already provide.
func TestReclaimWorkloadPodAcceptsEveryArchivedType(t *testing.T) {
	for _, workload := range []session.WorkloadType{
		session.WorkloadTypeClaudeCode,
		session.WorkloadTypeShell,
		session.WorkloadTypeCodexTask,
		session.WorkloadTypeMiniMaxCode,
	} {
		t.Run(string(workload), func(t *testing.T) {
			reclaim := reclaimFixture(t, workload, string(workload))
			got, err := reclaim()
			if err != nil || got != "accepted" {
				t.Fatalf("reclaim = %q, %v — a committed snapshot of this type should be reclaimable", got, err)
			}
		})
	}
}

// TestReclaimWorkloadPodRefusesUnownedPodTypes covers the two the apiserver-side
// fence still rejects on the label alone.
func TestReclaimWorkloadPodRefusesUnownedPodTypes(t *testing.T) {
	t.Run("a pod labelled as the manager lane", func(t *testing.T) {
		// The record says claude-code, so the service gate passes and the
		// refusal has to come from the pod's own label.
		reclaim := reclaimFixture(t, session.WorkloadTypeClaudeCode, string(session.WorkloadTypeCodexManager))
		if _, err := reclaim(); !errors.Is(err, session.ErrConflict) {
			t.Fatalf("err = %v, want a conflict — the manager lane supervises the others", err)
		}
	})

	t.Run("a pod that does not state its type", func(t *testing.T) {
		reclaim := reclaimFixture(t, session.WorkloadTypeClaudeCode, "")
		if _, err := reclaim(); !errors.Is(err, session.ErrConflict) {
			t.Fatalf("err = %v, want a conflict — a pod is not deleted on a label it does not carry", err)
		}
	})
}
