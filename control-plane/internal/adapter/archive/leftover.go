package archive

import (
	"context"
	"fmt"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// LeftoverArchiver quarantines a pod the session records no longer name.
//
// It is deliberately not part of Checkpointer. A checkpoint is a step of the
// session's lifecycle — the session freezes, its record points at the archive,
// and a restore brings it back. A quarantine is none of those: the pod it
// archives belongs to no record, nothing will restore from the object it
// writes, and the session's own archive must come out untouched. Folding the
// two together would invite exactly the mistake this exists to prevent, where a
// stale pod's contents land on the key the session restores from.
//
// The service discovers it by type assertion, like the other optional
// capabilities of the adapters (service/reaper.go), so a deployment whose
// archive strategy cannot quarantine simply does not offer the operation
// instead of offering a broken one.
type LeftoverArchiver interface {
	// ArchiveLeftoverPod closes ref's admission barrier under token and stores
	// what it holds under the pod's own key, naming the pod as the writer. The
	// returned Checkpoint is evidence that the object was written, not a
	// session checkpoint: no record should be made to point at it.
	ArchiveLeftoverPod(ctx context.Context, sessionID string, ref k8s.PodRef, token string) (*session.Checkpoint, error)
}

var (
	_ LeftoverArchiver = (*AgentCheckpointer)(nil)
	_ LeftoverArchiver = (*StubCheckpointer)(nil)
)

// ArchiveLeftoverPod implements LeftoverArchiver over the agent's own
// checkpoint endpoint — the archive has to be produced inside the pod that is
// about to go, so there is no other place to get it from.
//
// token plays the part the snapshot generation plays, and only that part: the
// agent requires one and echoes it back, which is what proves the stream
// belongs to this call. It fences nothing durable, because there is nothing
// durable to fence — a quarantine commits no record and is never aborted. The
// pod is deleted after this returns, so there is no barrier left to reopen.
func (c *AgentCheckpointer) ArchiveLeftoverPod(ctx context.Context, sessionID string, ref k8s.PodRef, token string) (*session.Checkpoint, error) {
	if !session.ValidSessionID(sessionID) {
		return nil, fmt.Errorf("quarantine pod %s: malformed session id %q", ref.Name, sessionID)
	}
	if ref.Name == "" {
		return nil, fmt.Errorf("quarantine for session %s: pod name is empty", sessionID)
	}
	if !validArchiveGeneration(token) {
		return nil, fmt.Errorf("quarantine pod %s: archive token is unavailable", ref.Name)
	}
	if c.store == nil {
		return nil, fmt.Errorf("quarantine of pod %s requires a durable store (CHECKPOINT_S3_*)", ref.Name)
	}
	return c.putAgentArchive(ctx, ref, token, session.LeftoverArchiveKey(sessionID, ref.Name), session.PodWriter(ref.Name))
}

// ArchiveLeftoverPod on the stub reports a quarantine that wrote nothing, under
// the stub's usual contract: enabled=false is what the service reads to refuse,
// so the stub never has to pretend an object exists.
func (c *StubCheckpointer) ArchiveLeftoverPod(_ context.Context, sessionID string, ref k8s.PodRef, token string) (*session.Checkpoint, error) {
	return &session.Checkpoint{
		Ref:        "stub-leftover:" + sessionID + "/" + ref.Name,
		CreatedAt:  time.Now().UTC(),
		Reclaimed:  "pod " + ref.Name,
		Writer:     session.PodWriter(ref.Name),
		AbortToken: token,
	}, nil
}
