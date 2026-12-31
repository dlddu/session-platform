package service

import (
	"context"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// ParentResume is reached only through a pod-bound service account. The
// generation is the source Pod UID, never a client-supplied session id.
func (s *Service) ParentResume(ctx context.Context, id, pod, uid string, start bool) (string, error) {
	sess, err := s.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if uid == "" || pod == "" || sess.Pod != pod || sess.WorkloadType != session.WorkloadTypeCodexManager || sess.State == session.StateSnapshot || sess.SnapshotTransaction != nil {
		return "", session.ErrInvalidState
	}
	if _, err = s.checkpointerFor(sess.WorkloadType); err != nil {
		return "", err
	}
	if !start || sess.ParentResume == uid {
		return sess.ParentResume, nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), snapshotRoundTimeout)
	defer cancel()
	_, err = s.snapshot(ctx, id, nil, nil, &resumeSource{pod, uid})
	return uid, err
}

const maxResumeAttempts = 5

type resumeRestoreKey struct{}

type resumeSource struct{ pod, uid string }

// The snapshot transaction and restore both take the session Lease. A new
// controller can finish a committed delete or roll back an abandoned prepare.
func (s *Service) RunParentResumes(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.scanParentResumes(ctx)
		}
	}
}

func (s *Service) scanParentResumes(ctx context.Context) {
	rows, err := s.store.List(ctx)
	if err != nil {
		return
	}
	for _, row := range rows {
		if row.WorkloadType != session.WorkloadTypeCodexManager || !row.ResumePending {
			continue
		}
		if row.SnapshotTransaction != nil {
			row, err = s.recoverSnapshot(ctx, row.ID)
			if err != nil {
				continue
			}
		}
		if row.State == session.StateSnapshot && row.ResumePending && row.ResumeAttempts < maxResumeAttempts {
			if _, err = s.Restore(context.WithValue(ctx, resumeRestoreKey{}, row.ParentResume), row.ID); err != nil {
				s.logger().Warn("parent restore pending", "session", row.ID, "attempt", row.ResumeAttempts+1, "err", err)
			}
		}
	}
}
