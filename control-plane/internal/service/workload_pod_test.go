package service_test

import (
	"context"
	"errors"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
	"reflect"
	"testing"
)

func TestReclaimWorkloadPodPreservesSnapshotAndFencesDelete(t *testing.T) {
	ctx := context.Background()
	target := session.WorkloadPodTarget{Namespace: "sessions", Name: "sess-abc-rold", UID: "uid-old", Node: "worker"}
	pod := &v1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: target.Namespace, Name: target.Name, UID: "uid-old", ResourceVersion: "42", Labels: map[string]string{
		"app.kubernetes.io/managed-by": "control-plane", k8s.LabelSessionID: "abc", k8s.LabelPodRole: k8s.PodRoleWorkload, k8s.LabelWorkloadType: "codex-task",
	}}, Spec: v1.PodSpec{NodeName: target.Node}}
	cs := fake.NewSimpleClientset(pod)
	store := configmap.NewStore(cs, target.Namespace)
	svc := service.New(k8s.NewClientOrchestrator(cs, target.Namespace), store, nil, nil)
	snapshot := &session.Session{ID: "abc", Tenant: "a", WorkloadType: session.WorkloadTypeCodexTask, State: session.StateSnapshot, Checkpoint: &session.Checkpoint{Ref: "archive"}}
	if err := store.Put(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	before, err := store.Get(ctx, "abc")
	if err != nil {
		t.Fatal(err)
	}
	owner := func(tenant string) bool { return tenant == "a" }
	reclaim := func() (string, error) { return svc.ReclaimWorkloadPod(ctx, "abc", target, owner) }
	if _, err := svc.ReclaimWorkloadPod(ctx, "abc", target, func(string) bool { return false }); !errors.Is(err, session.ErrNotFound) {
		t.Fatal(err)
	}
	if err := store.Lock(ctx, "abc", "restore"); err != nil {
		t.Fatal(err)
	}
	if _, err := reclaim(); !errors.Is(err, session.ErrConflict) {
		t.Fatalf("during restore: %v", err)
	}
	if err := store.Unlock(ctx, "abc", "restore"); err != nil {
		t.Fatal(err)
	}
	for _, modify := range []func(*session.Session){
		func(s *session.Session) { s.Pod = "current" }, func(s *session.Session) { s.State = session.StateActive },
		func(s *session.Session) { s.Checkpoint = nil }, func(s *session.Session) { s.WorkloadType = session.WorkloadTypeCodexManager },
		func(s *session.Session) { s.SnapshotTransaction = &session.SnapshotTransaction{} },
	} {
		changed := *snapshot
		modify(&changed)
		if err := store.Put(ctx, &changed); err != nil {
			t.Fatal(err)
		}
		if _, err := reclaim(); !errors.Is(err, session.ErrConflict) {
			t.Fatalf("allowed ineligible snapshot: %v", err)
		}
	}
	if err := store.Put(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	if got, err := reclaim(); err != nil || got != "accepted" {
		t.Fatalf("first call = %q, %v", got, err)
	}
	if got, err := reclaim(); err != nil || got != "absent" {
		t.Fatalf("replayed after lost receipt = %q, %v", got, err)
	}
	pod.UID = "replacement"
	if _, err := cs.CoreV1().Pods(target.Namespace).Create(ctx, pod, metav1.CreateOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := reclaim(); !errors.Is(err, session.ErrConflict) {
		t.Fatal(err)
	}
	deletes := 0
	for _, action := range cs.Actions() {
		if action.Matches("delete", "pods") {
			deletes++
			opts := action.(ktesting.DeleteAction).GetDeleteOptions()
			if opts.Preconditions == nil || opts.Preconditions.UID == nil || string(*opts.Preconditions.UID) != target.UID ||
				opts.Preconditions.ResourceVersion == nil || *opts.Preconditions.ResourceVersion != "42" || opts.PropagationPolicy == nil || *opts.PropagationPolicy != metav1.DeletePropagationOrphan {
				t.Fatalf("unsafe delete %+v", opts)
			}
		}
	}
	if deletes != 1 {
		t.Fatalf("pod deletes = %d", deletes)
	}
	after, err := store.Get(ctx, "abc")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("snapshot changed: %+v, %v", after, err)
	}
}
