package k8s_test

import (
	"encoding/json"
	"math"
	"testing"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// The byte count of every tier, written out rather than recomputed, so a
// change to the arithmetic has to face the numbers the API promises. These are
// floor(512Mi × tier × 9/10): the display figure (0.45GiB, 0.9, 1.8, 3.6, 7.2,
// 14.4) times 2^30, with the fractional byte 9/10 always leaves cut off.
var tierBytes = map[int]int64{
	1:  483183820,
	2:  966367641,
	4:  1932735283,
	8:  3865470566,
	16: 7730941132,
	32: 15461882265,
}

// TierMemory is the exact floor of unit × tier × 9/10 for every tier the
// domain offers, and the GiB figure the API documents is that byte count
// within a byte.
func TestTierMemoryIsTheFlooredNinthTenth(t *testing.T) {
	gib := map[int]float64{1: 0.45, 2: 0.9, 4: 1.8, 8: 3.6, 16: 7.2, 32: 14.4}
	for _, tier := range session.MemoryMultipliers {
		want, ok := tierBytes[tier]
		if !ok {
			t.Fatalf("tier %d has no expected byte count — a new tier needs its own number here", tier)
		}
		got := k8s.TierMemory(tier)
		if got.Value() != want {
			t.Errorf("tier %d = %d bytes, want %d", tier, got.Value(), want)
		}
		// The documented GiB figure is a display of these bytes: exact value
		// minus the floored fraction, which is always under one byte.
		exact := gib[tier] * (1 << 30)
		if diff := exact - float64(want); diff < 0 || diff >= 1 {
			t.Errorf("tier %d: %d bytes is %f off %.2fGiB, want the dropped fraction only", tier, want, diff, gib[tier])
		}
	}
}

// Flooring, not rounding: every tier's quantity stays at or under the exact
// 9/10 share, so a node sized by the tiers it holds is never oversold by the
// rounding itself.
func TestTierMemoryNeverRoundsUp(t *testing.T) {
	unitQ := resource.MustParse(k8s.WorkloadMemoryTierUnit)
	unit := unitQ.Value()
	for _, tier := range session.MemoryMultipliers {
		q := k8s.TierMemory(tier)
		got := q.Value()
		// got <= unit*tier*9/10 < got+1, in integers: compare the scaled sides.
		scaled := unit * int64(tier) * k8s.MemoryTierNumerator
		if got*k8s.MemoryTierDenominator > scaled {
			t.Errorf("tier %d = %d bytes, above its exact 9/10 share", tier, got)
		}
		if (got+1)*k8s.MemoryTierDenominator <= scaled {
			t.Errorf("tier %d = %d bytes, more than a byte under its share", tier, got)
		}
	}
}

// A tier is a quantity Kubernetes accepts and reads back unchanged: a plain
// byte integer, no suffix, no exponent, no float.
func TestTierMemorySerializesAsAnExactByteInteger(t *testing.T) {
	for _, tier := range session.MemoryMultipliers {
		q := k8s.TierMemory(tier)
		wire, err := json.Marshal(q)
		if err != nil {
			t.Fatalf("tier %d marshal: %v", tier, err)
		}
		var want json.Number
		if err := json.Unmarshal(wire, &want); err != nil {
			t.Fatalf("tier %d: quantity %s is not a plain number", tier, wire)
		}
		if want.String() != q.String() {
			t.Errorf("tier %d: wire %s and String() %q disagree", tier, wire, q.String())
		}
		back, err := resource.ParseQuantity(q.String())
		if err != nil || back.Value() != q.Value() {
			t.Errorf("tier %d: %q parses back as %d (%v), want %d", tier, q.String(), back.Value(), err, q.Value())
		}
	}
}

// The int64 the arithmetic runs in holds the largest tier with room to spare,
// so no tier is computed through an overflow. Guards the bound the TierMemory
// comment claims: raise the unit or add a tier far beyond 32 and this fails
// before a pod gets a wrapped byte count.
func TestTierMemoryFitsInt64(t *testing.T) {
	unitQ := resource.MustParse(k8s.WorkloadMemoryTierUnit)
	unit := unitQ.Value()
	largest := int64(0)
	for _, tier := range session.MemoryMultipliers {
		if int64(tier) > largest {
			largest = int64(tier)
		}
	}
	if unit > math.MaxInt64/(largest*k8s.MemoryTierNumerator) {
		t.Fatalf("unit %d × tier %d × %d overflows int64", unit, largest, k8s.MemoryTierNumerator)
	}
}

// An absent tier (0, the stored form of tier 1) and a nonsense one are read as
// tier 1 rather than as no memory at all — the orchestrator is the last reader
// of a value the API already validated, and must not hand Kubernetes a zero or
// negative quantity.
func TestTierMemoryBelowOneIsTierOne(t *testing.T) {
	for _, tier := range []int{math.MinInt32, -1, 0, 1} {
		q := k8s.TierMemory(tier)
		if got := q.Value(); got != tierBytes[1] {
			t.Errorf("tier %d = %d bytes, want tier 1's %d", tier, got, tierBytes[1])
		}
	}
}
