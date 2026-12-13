package k8s

import (
	corev1 "k8s.io/api/core/v1"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// podInputs is what a type's assemble step may read about the session whose
// workload container it fills in.
type podInputs struct {
	sessionID    string
	suffix       string
	image        string
	model        string
	plugins      []string
	workload     WorkloadSpec
	workloadType session.WorkloadType
	helper       helperEndpoints
}

// workloadPodProfile is everything about a workload type's pods that differs
// by type (constraint C6, docs/constraints.md). The rest of this package reads
// these fields and never compares a type by name, so adding a type is one
// entry in workloadPodProfiles plus the functions it points at.
type workloadPodProfile struct {
	// defaultImage: with no image configured for the type, use the
	// orchestrator's default image (DATA_PLANE_IMAGE) rather than refuse (AC-E1).
	defaultImage bool
	// assemble adds the type's environment, mounts and volumes to the workload
	// container and returns its same-pod sidecars and volumes.
	assemble func(o *ClientOrchestrator, container *corev1.Container, in podInputs) ([]corev1.Container, []corev1.Volume)
	// hardened runs the workload container as the non-root shell user with no
	// privilege escalation, no capabilities and the runtime seccomp profile,
	// and gives the pod that user's fsGroup (constraint C4 (b)).
	hardened bool
	// hasShell: someone — the person or the model — can run commands in the
	// workload container. Such a pod gets the session's Kubernetes identity, and
	// gets no telemetry token in its environment, since a token there is the
	// model's to read (AC-J6, AC-M1).
	hasShell bool
	// authPool is the login pool a session of this type leases a slot from,
	// or "" for none (AC-M2, AC-N6).
	authPool string
	// managerWorkDB: the slot carries the manager work database, served by the
	// k3s-mcp-proxy sidecar, and the pod may reclaim leftover task pods (AC-N6).
	managerWorkDB bool
	// codexTaskConfig: the type reads codex-task's own Secret and ConfigMap
	// rather than codex-manager's (AC-M1).
	codexTaskConfig bool
	// helperProxies are the helper pod's provider and K3s MCP proxies for a
	// gated type; nil for a type without a helper pod (AC-G5, AC-G6).
	helperProxies func(o *ClientOrchestrator, sessionID, image string, plugins []string) []corev1.Container
	// helperMarketplaceScratch: the helper pod's K3s MCP proxy seeds plugins
	// and needs the marketplace scratch volume.
	helperMarketplaceScratch bool
}

// workloadPodProfiles lists every workload type's pod profile. A test keeps it
// in step with the workload catalog (session.WorkloadTypes). It is filled in
// init because the assemble functions read profiles themselves, which a
// package-level initializer would count as a cycle.
var workloadPodProfiles map[session.WorkloadType]workloadPodProfile

func init() {
	workloadPodProfiles = map[session.WorkloadType]workloadPodProfile{
		session.WorkloadTypeShell: {
			defaultImage: true,
			assemble:     (*ClientOrchestrator).shellContainer,
			hardened:     true,
			hasShell:     true,
		},
		session.WorkloadTypeClaudeCode: {
			assemble: (*ClientOrchestrator).claudeCodeContainer,
			hasShell: true,
		},
		session.WorkloadTypeMiniMaxCode: {
			assemble:                 (*ClientOrchestrator).miniMaxCodeContainer,
			hasShell:                 true,
			helperProxies:            (*ClientOrchestrator).miniMaxHelperProxies,
			helperMarketplaceScratch: true,
		},
		session.WorkloadTypeCodexManager: {
			assemble:      (*ClientOrchestrator).codexContainer,
			authPool:      AuthPoolCodexChat,
			managerWorkDB: true,
		},
		session.WorkloadTypeCodexTask: {
			assemble:        (*ClientOrchestrator).codexContainer,
			hasShell:        true,
			authPool:        AuthPoolCodexTask,
			codexTaskConfig: true,
		},
	}
}

// podProfile is the type's profile; an unknown type gets the zero profile,
// which assembles nothing and grants nothing.
func podProfile(t session.WorkloadType) workloadPodProfile {
	return workloadPodProfiles[t]
}
