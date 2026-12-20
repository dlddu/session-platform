package session

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Constraint C2 (docs/constraints.md): a manifest an earlier image wrote to S3
// is still read by this one, so a session it froze can still be recovered.
// Each fixture under testdata/formats is the bytes an image wrote, frozen on
// the day in its name. Never regenerate or delete a fixture: a new format adds
// a new one beside it.
func TestStoredManifestsStillDecode(t *testing.T) {
	at := time.Date(2026, 12, 13, 2, 30, 0, 0, time.UTC)
	const id = "0123456789abcdef0123456789abcdef"
	ref := "s3://session-archives/checkpoints/sessions/" + id + "/checkpoint.tar"
	want := &Manifest{
		Version:          1,
		ID:               id,
		Name:             "fixture session",
		WorkloadType:     WorkloadTypeClaudeCode,
		Model:            "claude-opus-5-5",
		Plugins:          []string{"homelab@dlddu", "review@dlddu"},
		ReasoningEffort:  "high",
		MemoryMultiplier: 2,
		Tenant:           "pocket-aide-chat",
		CreatedAt:        at.Add(-48 * time.Hour),
		Checkpoint: Checkpoint{
			Ref:       ref,
			SizeBytes: 73400320,
			CreatedAt: at.Add(-10 * time.Minute),
			Reclaimed: "2 vCPU · 4 GB",
			Writer:    "generation:g-7",
		},
		AutoArchive: &Checkpoint{
			Ref:       ref,
			SizeBytes: 81000000,
			CreatedAt: at.Add(-5 * time.Minute),
			Writer:    "pod:session-" + id + "-x1y2z",
		},
	}
	for _, fixture := range []string{
		// Written by main 83268d2's ManifestFor and PutManifest encoding.
		"manifest-2026-12-13.json",
		// The same manifest as an image before MemoryMultiplier wrote it:
		// doubleMemory: true meant tier 2.
		"manifest-legacy-double-memory.json",
	} {
		raw, err := os.ReadFile(filepath.Join("testdata", "formats", fixture))
		if err != nil {
			t.Fatal(err)
		}
		got, err := DecodeManifest(raw)
		if err != nil {
			t.Errorf("%s: %v", fixture, err)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s decodes to\n%+v\nwant\n%+v", fixture, got, want)
		}
	}
}

// The archive key is part of every stored checkpoint ref and manifest: a
// session frozen under this key must be found under it again (constraint C2).
func TestArchiveKeyLayoutIsStable(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	if got, want := ArchiveKey(id), "sessions/"+id+"/checkpoint.tar"; got != want {
		t.Errorf("ArchiveKey = %q, want %q", got, want)
	}
	if got, want := SnapshotWriter("g-7"), "generation:g-7"; got != want {
		t.Errorf("SnapshotWriter = %q, want %q", got, want)
	}
	if got, want := PodWriter("p"), "pod:p"; got != want {
		t.Errorf("PodWriter = %q, want %q", got, want)
	}
}
