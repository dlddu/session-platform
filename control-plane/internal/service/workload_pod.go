package service

import (
	"context"
	"fmt"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// reclaimWorkloadPod takes the same occupancy lease as restore. It never
// drives a pending archive forward or changes the stored session.
func (s *Service) reclaimWorkloadPod(ctx context.Context, id string, target session.WorkloadPodTarget, tenant string) (string, error) {
	if target.Namespace == "" || target.Name == "" || target.UID == "" || target.Node == "" {
		return "", session.ErrInvalidInput
	}
	token, err := newID()
	if err != nil {
		return "", err
	}
	if err := s.store.Lock(ctx, id, token); err != nil {
		return "", err
	}
	defer s.unlockBestEffort(id, token)
	// Bound both reads and the apiserver write to less than a lease period.
	ctx, cancel := context.WithTimeout(ctx, s.leaseRenewInterval)
	defer cancel()
	if err := s.store.Renew(ctx, id, token); err != nil {
		return "", err
	}
	sess, err := s.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if sess.Tenant != tenant {
		return "", session.ErrNotFound
	}
	if sess.State != session.StateSnapshot || sess.WorkloadType != session.WorkloadTypeCodexTask || len(sess.Pods()) != 0 || sess.SnapshotTransaction != nil || sess.Checkpoint == nil || sess.Checkpoint.Ref == "" {
		return "", fmt.Errorf("%w: a committed codex-task snapshot with no current pods is required", session.ErrConflict)
	}
	if s.manifests == nil {
		return "", fmt.Errorf("%w: no durable snapshot manifest", session.ErrConflict)
	}
	manifest, err := s.manifests.GetManifest(ctx, id)
	if err != nil {
		return "", err
	}
	if manifest.ID != id || manifest.Tenant != tenant || manifest.WorkloadType != sess.WorkloadType || manifest.Checkpoint.Ref != sess.Checkpoint.Ref || !manifest.Checkpoint.CreatedAt.Equal(sess.Checkpoint.CreatedAt) {
		return "", fmt.Errorf("%w: stored snapshot differs from durable manifest", session.ErrConflict)
	}
	return s.orch.ReclaimWorkloadPod(ctx, id, target)
}

func (s *Service) ReclaimMonitorWorkloadPod(ctx context.Context, owner, ownerPod, worker, tenant string, target session.WorkloadPodTarget) (string, error) {
	if owner == "" || ownerPod == "" || owner == worker {
		return "", session.ErrForbidden
	}
	token, err := newID()
	if err != nil {
		return "", err
	}
	if err = s.store.Lock(ctx, owner, token); err != nil {
		return "", err
	}
	defer s.unlockBestEffort(owner, token)
	ctx, cancel := context.WithTimeout(ctx, s.leaseRenewInterval)
	defer cancel()
	manager, err := s.Get(ctx, owner)
	if err != nil {
		return "", err
	}
	if manager.Pod != ownerPod || manager.WorkloadType != session.WorkloadTypeCodexManager || manager.SnapshotTransaction != nil || (manager.State != session.StateActive && manager.State != session.StateIdle) {
		return "", session.ErrForbidden
	}
	return s.reclaimWorkloadPod(ctx, worker, target, tenant)
}
