package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// QuarantineLeftoverPod archives one leftover pod under a key of its own and
// proves the object landed, so deleting the pod afterwards cannot lose what it
// held.
//
// This is the step that lets the sweep stop asking the unanswerable question.
// "Did this pod produce anything nobody collected?" cannot be settled from the
// control plane — the work ledger that would answer it lives inside a manager
// pod's own storage. Making the deletion lossless by construction replaces that
// question with one that can be checked: is the object there, and did this pod
// write it.
//
// It archives and verifies only. Deleting is the caller's, and deliberately a
// separate call: the proof has to exist before anything is removed, and two
// steps is how that ordering stays visible.
func (s *Service) QuarantineLeftoverPod(ctx context.Context, sessionID, pod string) (_ *session.Checkpoint, retErr error) {
	if sessionID == "" || pod == "" {
		return nil, session.ErrInvalidInput
	}
	// A record is required, and not only to find the workload type. A pod whose
	// session the platform does not know is the one case where nothing states
	// what it was for, and this call would be deciding that on its own — so it
	// is refused here and left to a judgement with more than a predicate behind
	// it (stale_pod.go, KindUnrecorded).
	sess, err := s.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if slices.Contains(sess.Pods(), pod) {
		// The record names this pod as the session's own. Freezing it would
		// take a live session's workload down.
		return nil, fmt.Errorf("%w: pod %s is the session's current pod", session.ErrConflict, pod)
	}
	ckpt, err := s.checkpointerFor(sess.WorkloadType)
	if err != nil {
		return nil, err
	}
	quarantiner, ok := ckpt.(archive.LeftoverArchiver)
	if !ok {
		return nil, fmt.Errorf("%w: this archive strategy cannot quarantine a pod", session.ErrCheckpointDisabled)
	}
	if s.autoArchives == nil {
		// Without the object store's own read there is no way to tell a written
		// archive from a reported one, and an unverified quarantine is worth
		// less than no quarantine: it would license a delete on a promise.
		return nil, fmt.Errorf("%w: durable archive verification unavailable", session.ErrConflict)
	}
	token, err := newID()
	if err != nil {
		return nil, err
	}
	defer func() {
		if retErr != nil {
			s.reopenLeftoverBestEffort(sess.WorkloadType, pod, token)
		}
	}()
	// Namespace is left to the adapter, as everywhere else the service names a
	// pod: it is the orchestrator that knows which namespace it provisions into.
	cp, err := quarantiner.ArchiveLeftoverPod(ctx, sessionID, k8s.PodRef{Name: pod}, token)
	if err != nil {
		return nil, err
	}
	if cp == nil || cp.Ref == "" {
		return nil, fmt.Errorf("%w: quarantine reported no archive ref", session.ErrConflict)
	}
	writer, exists, err := s.autoArchives.ArchiveWriter(ctx, cp.Ref)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot verify the quarantine object: %w", session.ErrConflict, err)
	}
	if !exists {
		return nil, fmt.Errorf("%w: quarantine object %s is absent", session.ErrConflict, cp.Ref)
	}
	if writer != session.PodWriter(pod) {
		// Another writer holds the key this pod was supposed to have to itself.
		// Deleting on that evidence would be deleting on someone else's archive.
		return nil, fmt.Errorf("%w: quarantine object %s names writer %q, want %q",
			session.ErrConflict, cp.Ref, writer, session.PodWriter(pod))
	}
	s.log.Info("quarantined a leftover pod before reclaim",
		"session", sessionID, "pod", pod, "ref", cp.Ref, "bytes", cp.SizeBytes)
	return cp, nil
}

// reopenLeftoverBestEffort undoes the admission barrier a quarantine closed, for
// a pod that is being kept after all. Left closed, it would refuse every later
// quarantine and the pod could never be reclaimed.
func (s *Service) reopenLeftoverBestEffort(workload session.WorkloadType, pod, token string) {
	if err := s.abortSnapshotGeneration(context.Background(), workload, pod, token); err != nil {
		slog.Warn("a kept leftover pod's checkpoint was not aborted", "pod", pod, "err", err)
	}
}
