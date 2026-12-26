package session

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"
)

// A manifest written while the tier was the boolean doubleMemory recovers at
// tier 2.
func TestLegacyDoubleMemoryManifestReadsAsTierTwo(t *testing.T) {
	wire := []byte(`{"version":1,"id":"0123456789abcdef0123456789abcdef","name":"n","workloadType":"shell","doubleMemory":true,"createdAt":"2026-11-16T00:00:00Z","checkpoint":{"ref":"r"}}`)
	m, err := DecodeManifest(wire)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.SnapshotSession(time.Now()).MemoryTier(); got != 2 {
		t.Fatalf("legacy manifest tier = %d, want 2", got)
	}
	for _, tier := range []int{8, 32} {
		explicit := []byte(fmt.Sprintf(`{"version":1,"id":"0123456789abcdef0123456789abcdef","name":"n","workloadType":"shell","memoryMultiplier":%d,"doubleMemory":true,"createdAt":"2026-11-16T00:00:00Z","checkpoint":{"ref":"r"}}`, tier))
		if m, err = DecodeManifest(explicit); err != nil || m.MemoryMultiplier != tier {
			t.Fatalf("memoryMultiplier beside the legacy flag: %v %v, want %d", m, err, tier)
		}
	}
}

// The tiers a session may run at: these six and nothing between or beyond
// them. Every create and restore path validates against this list, so what it
// holds is the whole allowed-value contract.
func TestValidMemoryMultiplier(t *testing.T) {
	if want := []int{1, 2, 4, 8, 16, 32}; !slices.Equal(MemoryMultipliers, want) {
		t.Fatalf("MemoryMultipliers = %v, want %v", MemoryMultipliers, want)
	}
	for _, m := range MemoryMultipliers {
		if !ValidMemoryMultiplier(m) {
			t.Errorf("tier %d is in MemoryMultipliers but not valid", m)
		}
	}
	for _, m := range []int{math.MinInt, -32, -16, -1, 0, 3, 5, 6, 7, 9, 12, 15, 17, 24, 31, 33, 48, 64, math.MaxInt} {
		if ValidMemoryMultiplier(m) {
			t.Errorf("tier %d is valid, want refused", m)
		}
	}
}

// SetMemoryTier stores tier 1 as the omitted default.
func TestSetMemoryTier(t *testing.T) {
	for _, tc := range []struct{ tier, stored int }{{1, 0}, {2, 2}, {4, 4}, {8, 8}, {16, 16}, {32, 32}} {
		s := Session{MemoryMultiplier: 4}
		s.SetMemoryTier(tc.tier)
		if s.MemoryMultiplier != tc.stored || s.MemoryTier() != tc.tier {
			t.Errorf("tier %d: stored %d reads %d", tc.tier, s.MemoryMultiplier, s.MemoryTier())
		}
	}
}

func TestDefaultMemoryMultiplier(t *testing.T) {
	for w, want := range map[WorkloadType]int{
		WorkloadTypeCodexManager: 2,
		WorkloadTypeCodexTask:    1,
		WorkloadTypeShell:        1,
		WorkloadTypeClaudeCode:   1,
		WorkloadTypeMiniMaxCode:  1,
	} {
		if got := DefaultMemoryMultiplier(w); got != want {
			t.Errorf("%s: default tier %d, want %d", w, got, want)
		}
	}
}
