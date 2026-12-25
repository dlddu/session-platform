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
	// What has to be true is that the session is frozen with its state durably
	// elsewhere — not that it is one particular workload type. Pinning the type
	// to codex-task made the reclaim unusable for every other type that freezes
	// the same way: a claude-code session that reached snapshot state did so
	// through the same generation-fenced archive, recorded the same checkpoint,
	// and wrote the same manifest. The conditions below already say all of that,
	// and the durable verification after them says it again against the object
	// store, so the type equality added no safety — only a silent refusal for
	// five sixths of the leftover pods it was meant to cover.
	//
	// The manager lane stays out, and not because its archive is different: it
	// is what supervises the other sessions, so reclaiming it removes the
	// supervisor.
	if sess.State != session.StateSnapshot || sess.WorkloadType == session.WorkloadTypeCodexManager ||
		len(sess.Pods()) != 0 || sess.SnapshotTransaction != nil || sess.Checkpoint == nil || sess.Checkpoint.Ref == "" {
		return "", fmt.Errorf("%w: a committed snapshot of a non-manager session with no current pods is required", session.ErrConflict)
	}
	if s.manifests == nil || s.autoArchives == nil {
		return "", fmt.Errorf("%w: durable archive verification unavailable", session.ErrConflict)
	}
	manifest, err := s.manifests.GetManifest(ctx, id)
	if err != nil {
		return "", err
	}
	cp := sess.Checkpoint
	if manifest.ID != id || manifest.Tenant != tenant || manifest.WorkloadType != sess.WorkloadType || manifest.Checkpoint.Ref != cp.Ref ||
		!manifest.Checkpoint.CreatedAt.Equal(cp.CreatedAt) || cp.Writer == "" || manifest.Checkpoint.Writer != cp.Writer ||
		manifest.Checkpoint.SizeBytes != cp.SizeBytes || manifest.Checkpoint.Reclaimed != cp.Reclaimed {
		return "", fmt.Errorf("%w: stored snapshot differs from durable manifest", session.ErrConflict)
	}
	ref, err := s.autoArchives.ArchiveRef(id)
	if err != nil || ref != cp.Ref {
		return "", fmt.Errorf("%w: checkpoint does not name this session's archive", session.ErrConflict)
	}
	writer, exists, err := s.autoArchives.ArchiveWriter(ctx, ref)
	if err != nil {
		return "", fmt.Errorf("%w: cannot verify committed archive object: %w", session.ErrConflict, err)
	}
	if !exists || writer != cp.Writer {
		return "", fmt.Errorf("%w: committed archive object missing or overwritten", session.ErrConflict)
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
