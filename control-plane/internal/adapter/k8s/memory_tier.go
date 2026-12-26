package k8s

import (
	"maps"
	"slices"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

const (
	// WorkloadMemoryTierUnit is what one memory tier is worth before the
	// headroom factor: tier 1 counts one unit, tier 32 counts thirty-two.
	WorkloadMemoryTierUnit = "512Mi"
	// MemoryTierNumerator / MemoryTierDenominator is the headroom factor every
	// tier is taken at, so the sum of the tiers a node holds leaves room for
	// the node's own overhead instead of promising its whole capacity.
	MemoryTierNumerator   = 9
	MemoryTierDenominator = 10
)

// TierMemory is the workload container's memory request *and* limit at tier
// multiplier: the same quantity on both sides, so a session can use every byte
// its tier reserves and cannot burst into a byte it did not. A tier below 1
// counts as 1.
//
// The value is WorkloadMemoryTierUnit × multiplier × 9/10, floored to whole
// bytes. The unit is a power of two and the factor is not, so a tier's exact
// value has a fractional byte (tier 1 is 483183820.8) that has to go somewhere:
// flooring keeps every tier inside the budget its unit count promises, and one
// integer expression keeps the Quantity an exact byte count rather than
// wherever a float64 product happens to land. int64 cannot overflow here — the
// largest product, tier 32, is 512Mi × 32 × 9 ≈ 1.5e11 (TestTierMemoryFitsInt64).
func TierMemory(multiplier int) resource.Quantity {
	if multiplier < 1 {
		multiplier = 1
	}
	unit := resource.MustParse(WorkloadMemoryTierUnit)
	b := unit.Value() * int64(multiplier) * MemoryTierNumerator / MemoryTierDenominator
	return *resource.NewQuantity(b, resource.BinarySI)
}

// WithHighMemoryPlacement sends a workload pod whose memory tier is above 1 to
// the nodes nodeSelector picks, tolerating their taints. Placement is
// deployment configuration: which nodes can hold a large request, and whether
// they are kept off interruptible capacity, is the cluster's to say. Left
// empty, every tier schedules like tier 1. Helper pods are never moved — they
// hold no session state and are small.
func WithHighMemoryPlacement(nodeSelector map[string]string, tolerations []corev1.Toleration) Option {
	return func(o *ClientOrchestrator) {
		o.highMemoryNodeSelector = maps.Clone(nodeSelector)
		o.highMemoryTolerations = slices.Clone(tolerations)
	}
}

func (o *ClientOrchestrator) placeHighMemory(pod *corev1.Pod, multiplier int) {
	if multiplier <= 1 {
		return
	}
	if len(o.highMemoryNodeSelector) > 0 {
		pod.Spec.NodeSelector = maps.Clone(o.highMemoryNodeSelector)
	}
	pod.Spec.Tolerations = append(pod.Spec.Tolerations, o.highMemoryTolerations...)
}
