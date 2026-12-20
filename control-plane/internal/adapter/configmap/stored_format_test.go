package configmap

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// Constraint C2 (docs/constraints.md): a session record an earlier image wrote
// is still read by this one. Each fixture under testdata/formats is the bytes
// an image actually wrote, frozen on the day in its name; a change that renames
// or retypes a stored field fails here, where a write-then-read round trip
// cannot. Never regenerate or delete a fixture: a new format adds a new one.
func TestStoredSessionRecordsStillDecode(t *testing.T) {
	at := time.Date(2026, 12, 13, 2, 30, 0, 0, time.UTC)
	checkpoint := &session.Checkpoint{
		Ref:       "s3://session-archives/checkpoints/sessions/0123456789abcdef0123456789abcdef/checkpoint.tar",
		SizeBytes: 73400320,
		CreatedAt: at.Add(-10 * time.Minute),
		Reclaimed: "2 vCPU · 4 GB",
		Writer:    "generation:g-7",
	}
	want := &session.Session{
		ID:               "0123456789abcdef0123456789abcdef",
		WorkloadType:     session.WorkloadTypeClaudeCode,
		Model:            "claude-opus-5-5",
		Plugins:          []string{"homelab@dlddu", "review@dlddu"},
		ReasoningEffort:  "high",
		MemoryMultiplier: 2,
		Tenant:           "pocket-aide-chat",
		Name:             "fixture session",
		State:            session.StateSnapshot,
		Pod:              "session-0123456789abcdef0123456789abcdef-x1y2z",
		AuxiliaryPods:    []string{"session-0123456789abcdef0123456789abcdef-helper-x1y2z"},
		CreatedAt:        at.Add(-48 * time.Hour),
		LastAccess:       at.Add(-70 * time.Minute),
		Checkpoint:       checkpoint,
		SnapshotTransaction: &session.SnapshotTransaction{
			Generation: "g-8",
			Owner:      "lease-owner-1",
			SourcePod:  "session-0123456789abcdef0123456789abcdef-x1y2z",
			Phase:      session.SnapshotPhaseCommitting,
			Checkpoint: checkpoint,
		},
	}
	for _, fixture := range []string{
		// Written by main 83268d2's encodeInto.
		"session-2026-12-13.json",
		// The same record as an image before MemoryMultiplier wrote it:
		// doubleMemory: true meant tier 2.
		"session-legacy-double-memory.json",
	} {
		raw, err := os.ReadFile(filepath.Join("testdata", "formats", fixture))
		if err != nil {
			t.Fatal(err)
		}
		got, err := decode(&corev1.ConfigMap{Data: map[string]string{dataKey: string(raw)}})
		if err != nil {
			t.Errorf("%s: %v", fixture, err)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s decodes to\n%+v\nwant\n%+v", fixture, got, want)
		}
	}
}
