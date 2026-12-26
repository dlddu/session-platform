package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// quarantineRef is the ref the stub archive strategy reports for a quarantine,
// so the test can seed the object store's view of it.
func quarantineRef(id, pod string) string { return "stub-leftover:" + id + "/" + pod }

// seedQuarantine puts an object at the quarantine ref with the given writer, as
// an upload would.
func seedQuarantine(f *autoFixture, id, pod, writer string) {
	f.archives.mu.Lock()
	defer f.archives.mu.Unlock()
	f.archives.writers[quarantineRef(id, pod)] = writer
}

// leftoverSession creates a session, snapshots it so the record names no pods,
// and returns the pod that kept running.
func leftoverSession(t *testing.T, f *autoFixture, name string) (string, string) {
	t.Helper()
	ctx := context.Background()
	sess, err := f.svc.Create(ctx, session.CreateRequest{Name: name})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	pod := sess.Pod
	if _, err := f.svc.Snapshot(ctx, sess.ID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	return sess.ID, pod
}

// TestQuarantineLeftoverPodProvesTheObject covers the step that makes a later
// delete lossless: the archive goes to the pod's own key and the call only
// succeeds once the object store says that object is there and this pod wrote
// it.
func TestQuarantineLeftoverPodProvesTheObject(t *testing.T) {
	ctx := context.Background()

	t.Run("archives to the pod's own key and verifies the writer", func(t *testing.T) {
		f := newAutoFixture()
		id, pod := leftoverSession(t, f, "frozen-but-running")
		seedQuarantine(f, id, pod, session.PodWriter(pod))

		cp, err := f.svc.QuarantineLeftoverPod(ctx, id, pod)
		if err != nil {
			t.Fatalf("quarantine: %v", err)
		}
		if cp.Writer != session.PodWriter(pod) {
			t.Errorf("writer = %q, want %q", cp.Writer, session.PodWriter(pod))
		}
		// The session's own archive key must not be what the quarantine wrote.
		sessionRef, _ := f.archives.ArchiveRef(id)
		if cp.Ref == sessionRef {
			t.Fatalf("quarantine wrote the session's archive key %q — a stale pod would overwrite the session's archive", sessionRef)
		}
	})

	t.Run("refuses when the object is absent", func(t *testing.T) {
		f := newAutoFixture()
		id, pod := leftoverSession(t, f, "upload-never-landed")
		// Nothing seeded: the strategy reported a ref the store has no object for.

		_, err := f.svc.QuarantineLeftoverPod(ctx, id, pod)
		if !errors.Is(err, session.ErrConflict) {
			t.Fatalf("err = %v, want a conflict — an unverified quarantine must not license a delete", err)
		}
		if !strings.Contains(err.Error(), "absent") {
			t.Errorf("err = %v, want it to name the absent object", err)
		}
	})

	t.Run("refuses when another writer holds the key", func(t *testing.T) {
		f := newAutoFixture()
		id, pod := leftoverSession(t, f, "someone-elses-archive")
		seedQuarantine(f, id, pod, session.PodWriter("sess-other-pod"))

		_, err := f.svc.QuarantineLeftoverPod(ctx, id, pod)
		if !errors.Is(err, session.ErrConflict) {
			t.Fatalf("err = %v, want a conflict", err)
		}
	})

	t.Run("refuses the session's current pod", func(t *testing.T) {
		f := newAutoFixture()
		sess, err := f.svc.Create(ctx, session.CreateRequest{Name: "live"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		seedQuarantine(f, sess.ID, sess.Pod, session.PodWriter(sess.Pod))

		_, err = f.svc.QuarantineLeftoverPod(ctx, sess.ID, sess.Pod)
		if !errors.Is(err, session.ErrConflict) {
			t.Fatalf("err = %v, want a conflict — freezing the current pod would take the live session down", err)
		}
	})

	t.Run("refuses a session the platform does not know", func(t *testing.T) {
		f := newAutoFixture()

		_, err := f.svc.QuarantineLeftoverPod(ctx, "0123456789abcdef0123456789abcdef", "sess-ghost-r1")
		if !errors.Is(err, session.ErrNotFound) {
			t.Fatalf("err = %v, want not found — nothing states what an unrecorded pod was for", err)
		}
	})
}

// TestLeftoverArchiveKeyIsPerPod: the session's key is one per session and
// every writer overwrites it, so a leftover pod needs its own or preserving it
// would destroy the session's archive.
func TestLeftoverArchiveKeyIsPerPod(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	first := session.LeftoverArchiveKey(id, "sess-x-r1")
	second := session.LeftoverArchiveKey(id, "sess-x-r2")

	if first == second {
		t.Fatalf("two pods of one session share the key %q", first)
	}
	if first == session.ArchiveKey(id) || second == session.ArchiveKey(id) {
		t.Fatalf("a leftover key collides with the session's archive key %q", session.ArchiveKey(id))
	}
	if !strings.HasPrefix(first, "sessions/"+id+"/") {
		t.Errorf("key = %q, want it under the session it belongs to", first)
	}
}
