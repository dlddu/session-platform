package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// LeftoverBackup is what stands between a leftover pod and its deletion.
type LeftoverBackup string

const (
	// BackupNotNeeded: the agent says it is still waiting for the archive it was
	// started to receive. It has never held session state, so there is nothing
	// to archive — and it refuses a checkpoint, so asking for one would keep
	// the pod forever.
	BackupNotNeeded LeftoverBackup = "not-needed"
	// BackupQuarantine: the pod ran, so its state goes to its own key first.
	BackupQuarantine LeftoverBackup = "quarantine"
)

// LeftoverReclaim is what a sweep did, or in a dry run would do, to one pod.
type LeftoverReclaim struct {
	Backup LeftoverBackup
	// Ref is the verified quarantine object, when one was written.
	Ref string
	// Outcome is the orchestrator's answer to the delete; empty in a dry run.
	Outcome string
}

type restoreStateReader interface {
	AwaitingRestore(ctx context.Context, pod string) (bool, error)
}

const leftoverAgentCallTimeout = 10 * time.Second

// PlanLeftoverReclaim answers what ReclaimLeftoverPod would do, changing nothing.
func (s *Service) PlanLeftoverReclaim(ctx context.Context, pod k8s.ObservedWorkloadPod) (LeftoverReclaim, error) {
	backup, err := s.judgeLeftover(ctx, pod)
	return LeftoverReclaim{Backup: backup}, err
}

// ReclaimLeftoverPod deletes one pod its session's record does not name, after
// making sure nothing is lost with it.
//
// The session's Lease is held throughout. A restore holds the same Lease until
// its record names the new pod, so with the Lease in hand a pod the record does
// not name cannot be one a restore is still about to adopt.
func (s *Service) ReclaimLeftoverPod(ctx context.Context, namespace string, pod k8s.ObservedWorkloadPod) (result LeftoverReclaim, retErr error) {
	ctx, cancel := context.WithTimeout(ctx, snapshotRoundTimeout)
	defer cancel()
	token, err := newID()
	if err != nil {
		return result, err
	}
	if err := s.store.Lock(ctx, pod.SessionID, token); err != nil {
		return result, err
	}
	defer s.unlockBestEffort(pod.SessionID, token)
	ctx, stopRenewal := s.renewLeaseContext(ctx, pod.SessionID, token)
	defer func() {
		if err := stopRenewal(); err != nil {
			retErr = errors.Join(retErr, err)
		}
	}()

	if result.Backup, err = s.judgeLeftover(ctx, pod); err != nil {
		return result, err
	}
	if result.Backup == BackupQuarantine {
		cp, err := s.QuarantineLeftoverPod(ctx, pod.SessionID, pod.Name)
		if err != nil {
			return result, err
		}
		result.Ref = cp.Ref
		defer func() {
			if retErr != nil {
				s.reopenLeftoverBestEffort(pod.WorkloadType, pod.Name, cp.AbortToken)
			}
		}()
		// The pod's preStop archive goes to the session's own key, where a pod
		// the session has moved on from would overwrite the current archive. A
		// pod that will not give its URL back is therefore not deleted.
		if err := s.withdrawAutoArchive(ctx, pod.Name); err != nil {
			return result, err
		}
	}
	if err := s.store.Renew(ctx, pod.SessionID, token); err != nil {
		return result, err
	}
	result.Outcome, err = s.orch.ReclaimWorkloadPod(ctx, pod.SessionID, pod.Target(namespace))
	return result, err
}

// judgeLeftover re-reads the record and asks the agent what the pod holds. A pod
// whose session has no record passes only when it holds nothing: with state in
// it, nothing says whose that is, and that is for a person to decide.
func (s *Service) judgeLeftover(ctx context.Context, pod k8s.ObservedWorkloadPod) (LeftoverBackup, error) {
	err := s.leftoverStillUnnamed(ctx, pod)
	unrecorded := errors.Is(err, session.ErrNotFound)
	if err != nil && !unrecorded {
		return "", err
	}
	backup, stateErr := s.leftoverBackup(ctx, pod.Name)
	if stateErr != nil {
		return "", stateErr
	}
	if unrecorded && backup != BackupNotNeeded {
		return backup, fmt.Errorf("pod %s holds state of a session with no record: %w", pod.Name, err)
	}
	return backup, nil
}

func (s *Service) leftoverStillUnnamed(ctx context.Context, pod k8s.ObservedWorkloadPod) error {
	if pod.SessionID == "" || pod.Name == "" {
		return session.ErrInvalidInput
	}
	if pod.WorkloadType == session.WorkloadTypeCodexManager {
		return fmt.Errorf("%w: the manager lane is not swept", session.ErrConflict)
	}
	sess, err := s.Get(ctx, pod.SessionID)
	if err != nil {
		return err
	}
	if sess.WorkloadType == session.WorkloadTypeCodexManager {
		return fmt.Errorf("%w: the manager lane is not swept", session.ErrConflict)
	}
	if slices.Contains(sess.Pods(), pod.Name) ||
		(sess.SnapshotTransaction != nil && sess.SnapshotTransaction.SourcePod == pod.Name) {
		return fmt.Errorf("%w: the record names pod %s", session.ErrConflict, pod.Name)
	}
	return nil
}

func (s *Service) leftoverBackup(ctx context.Context, pod string) (LeftoverBackup, error) {
	reader, ok := s.agent.(restoreStateReader)
	if !ok {
		return "", fmt.Errorf("%w: the agent client cannot read a pod's restore state", session.ErrConflict)
	}
	ctx, cancel := context.WithTimeout(ctx, leftoverAgentCallTimeout)
	defer cancel()
	awaiting, err := reader.AwaitingRestore(ctx, pod)
	if err != nil {
		return "", err
	}
	if awaiting {
		return BackupNotNeeded, nil
	}
	return BackupQuarantine, nil
}

func (s *Service) withdrawAutoArchive(ctx context.Context, pod string) error {
	targeter, ok := s.agent.(autoArchiveTargeter)
	if !ok {
		return fmt.Errorf("%w: the automatic archive URL cannot be withdrawn", session.ErrConflict)
	}
	ctx, cancel := context.WithTimeout(ctx, autoArchiveCallTimeout)
	defer cancel()
	if err := targeter.ClearAutoArchiveTarget(ctx, pod); err != nil {
		return err
	}
	s.autoTargets.forget(pod)
	return nil
}

// leftoverReclaimer is the part of the service a sweep acts through.
type leftoverReclaimer interface {
	PlanLeftoverReclaim(context.Context, k8s.ObservedWorkloadPod) (LeftoverReclaim, error)
	ReclaimLeftoverPod(context.Context, string, k8s.ObservedWorkloadPod) (LeftoverReclaim, error)
}

// WithSweep has each scan act on the pods it classified as sweepable. Without
// enabled it only logs what it would do.
func (s *LeftoverPodScanner) WithSweep(r leftoverReclaimer, namespace string, enabled bool) *LeftoverPodScanner {
	s.reclaimer, s.namespace, s.sweepEnabled = r, namespace, enabled
	return s
}

// sweep deletes at most one pod per scan, so a wrong judgement costs one pod
// and leaves an interval to notice it in. A pod that fails does not use up the
// turn: one that can never be archived must not shield the rest.
func (s *LeftoverPodScanner) sweep(ctx context.Context, found []Leftover) {
	if s.reclaimer == nil {
		return
	}
	for _, item := range found {
		if (!item.Kind.Swept() && item.Kind != KindUnrecorded) || ctx.Err() != nil {
			continue
		}
		log := s.log.With("kind", string(item.Kind), "session", item.Pod.SessionID, "pod", item.Pod.Name, "node", item.Pod.Node)
		if !s.sweepEnabled {
			plan, err := s.reclaimer.PlanLeftoverReclaim(ctx, item.Pod)
			if err != nil {
				log.Warn("leftover pod sweep dry run: would not delete", "err", err)
				continue
			}
			log.Info("leftover pod sweep dry run: would delete", "backup", string(plan.Backup))
			continue
		}
		done, err := s.reclaimer.ReclaimLeftoverPod(ctx, s.namespace, item.Pod)
		if err != nil {
			log.Warn("leftover pod kept", "backup", string(done.Backup), "ref", done.Ref, "err", err)
			continue
		}
		log.Info("leftover pod deleted", "backup", string(done.Backup), "ref", done.Ref, "outcome", done.Outcome)
		return
	}
}
