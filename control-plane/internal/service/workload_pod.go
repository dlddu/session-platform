package service

import (
	"context"
	"fmt"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// ReclaimWorkloadPod takes the same occupancy lease as restore. It never
// drives a pending archive forward or changes the stored session.
func (s *Service) ReclaimWorkloadPod(ctx context.Context, id string, target session.WorkloadPodTarget, seesTenant func(string) bool) (string, error) {
	if target.Namespace == "" || target.Name == "" || target.UID == "" || target.Node == "" || seesTenant == nil {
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
	if !seesTenant(sess.Tenant) {
		return "", session.ErrNotFound
	}
	if sess.State != session.StateSnapshot || sess.WorkloadType != session.WorkloadTypeCodexTask || len(sess.Pods()) != 0 || sess.SnapshotTransaction != nil || sess.Checkpoint == nil || sess.Checkpoint.Ref == "" {
		return "", fmt.Errorf("%w: a committed codex-task snapshot with no current pods is required", session.ErrConflict)
	}
	return s.orch.ReclaimWorkloadPod(ctx, id, target)
}
