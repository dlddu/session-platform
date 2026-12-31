//go:build integration

// AC-J1/AC-J3/AC-J6 on the real client-go orchestrator: the pod a codex
// session is submitted as. Same fake clientset helpers as the other suites.
package integration_test

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

const codexImage = "ghcr.io/dlddu/session-platform-codex:dev"

func startCodex(t *testing.T, sessionID, model string) (corev1.Pod, k8s.SessionPods) {
	t.Helper()
	orch, cs := newReadyOrchestrator(t,
		k8s.WithImage("ghcr.io/dlddu/session-platform-data-plane:dev"),
		k8s.WithWorkloadImage(session.WorkloadTypeCodexManager, codexImage),
		k8s.WithCodexCredentialsSecret("codex-k3s"),
		k8s.WithCodexConfigConfigMap("codex-cfg"),
	)
	slot := 0
	started, err := orch.Start(context.Background(), sessionID, k8s.WorkloadSpec{Type: session.WorkloadTypeCodexManager, Model: model, Plugins: []string{"session-platform", "extra"}, AuthSlot: &slot})
	if err != nil {
		t.Fatalf("start codex session: %v", err)
	}
	pods := listPods(t, cs)
	if len(pods) != 1 {
		t.Fatalf("pods = %d, want exactly the workload pod (no helper pod)", len(pods))
	}
	return pods[0], started
}

func TestCodex_OnePodWithLoopbackK3SProxy(t *testing.T) {
	pod, started := startCodex(t, "cx01", session.PlatformDefaultModel)
	if len(started.Auxiliary) != 0 {
		t.Fatalf("auxiliary pods = %+v, want none", started.Auxiliary)
	}
	if got := pod.Labels[k8s.LabelWorkloadType]; got != string(session.WorkloadTypeCodexManager) {
		t.Errorf("workload label = %q", got)
	}
	if pod.Spec.AutomountServiceAccountToken == nil || *pod.Spec.AutomountServiceAccountToken {
		t.Errorf("automountServiceAccountToken = %v, want false: no codex tool can use an API credential", pod.Spec.AutomountServiceAccountToken)
	}
	if n := len(pod.Spec.Containers); n != 2 {
		t.Fatalf("containers = %d, want agent + k3s-mcp-proxy", n)
	}
	agent := container(t, pod, k8s.ContainerName)
	if v, _ := envValue(agent, "DATA_PLANE_WORKLOAD"); v != "codex-manager" {
		t.Errorf("agent workload = %q", v)
	}
	if v, _ := envValue(agent, k8s.K3SMCPProxyURLEnvVar); v != "http://127.0.0.1:8093" {
		t.Errorf("agent %s = %q, want the loopback sidecar", k8s.K3SMCPProxyURLEnvVar, v)
	}
	if v, _ := envValue(agent, k8s.SchedulerMCPURLEnvVar); v != "http://127.0.0.1:8093/scheduler/mcp" {
		t.Errorf("agent %s = %q, want the sidecar's scheduler MCP (AC-P1)", k8s.SchedulerMCPURLEnvVar, v)
	}
	for _, e := range agent.Env {
		if e.ValueFrom != nil && e.ValueFrom.SecretKeyRef != nil {
			// The telemetry token is AC-J6's one deliberate exception: the
			// type Secret's optional otel-token key, nothing else.
			if ref := e.ValueFrom.SecretKeyRef; e.Name == k8s.CodexOTelTokenEnvVar && ref.Name == "codex-k3s" &&
				ref.Key == k8s.CodexOTelTokenSecretKey && ref.Optional != nil && *ref.Optional {
				continue
			}
			// The second, constraint C3's: the Claude monitor lane's token,
			// under a name no CLI reads (AC-N11).
			if ref := e.ValueFrom.SecretKeyRef; e.Name == k8s.ManagerMonitorClaudeOAuthTokenEnvVar && ref.Name == "claude-code-credentials" &&
				ref.Key == k8s.ClaudeCodeOAuthTokenSecretKey && ref.Optional != nil && *ref.Optional {
				continue
			}
			t.Errorf("agent env %s reads Secret %s: the workload container must hold no platform credential (AC-J6)", e.Name, e.ValueFrom.SecretKeyRef.Name)
		}
		if e.Name == k8s.CodexModelEnvVar && (e.ValueFrom == nil || e.ValueFrom.ConfigMapKeyRef == nil ||
			e.ValueFrom.ConfigMapKeyRef.Name != "codex-cfg" || e.ValueFrom.ConfigMapKeyRef.Optional == nil || !*e.ValueFrom.ConfigMapKeyRef.Optional) {
			t.Errorf("platform-default model must come from codex-cfg's optional key, got %+v", e)
		}
	}
	if ref := optionalConfigMapRef(agent, k8s.CodexReasoningEffortEnvVar); ref == nil || ref.Name != "codex-cfg" || ref.Key != k8s.CodexReasoningEffortConfigKey {
		t.Errorf("%s must come from codex-cfg's optional reasoning-effort key (AC-J1), got %+v", k8s.CodexReasoningEffortEnvVar, ref)
	}
	if ref := optionalConfigMapRef(agent, k8s.CodexOTelEndpointEnvVar); ref == nil || ref.Name != "codex-cfg" || ref.Key != k8s.CodexOTelEndpointConfigKey {
		t.Errorf("%s must come from codex-cfg's optional otel-endpoint key, got %+v", k8s.CodexOTelEndpointEnvVar, ref)
	}
	if ref := optionalConfigMapRef(agent, k8s.CodexOTelUsernameEnvVar); ref == nil || ref.Name != "codex-cfg" || ref.Key != k8s.CodexOTelUsernameConfigKey {
		t.Errorf("%s must come from codex-cfg's optional otel-username key, got %+v", k8s.CodexOTelUsernameEnvVar, ref)
	}
	// AC-N11: the monitor's runner is the deployment's choice, and the parent's
	// model and effort are not the monitor's.
	for name, key := range map[string]string{
		k8s.ManagerMonitorRunnerEnvVar:       k8s.CodexManagerMonitorRunnerConfigKey,
		k8s.ManagerMonitorCodexModelEnvVar:   k8s.CodexManagerMonitorCodexModelConfigKey,
		k8s.ManagerMonitorCodexEffortEnvVar:  k8s.CodexManagerMonitorCodexEffortConfigKey,
		k8s.ManagerMonitorClaudeModelEnvVar:  k8s.CodexManagerMonitorClaudeModelConfigKey,
		k8s.ManagerMonitorClaudeEffortEnvVar: k8s.CodexManagerMonitorClaudeEffortConfigKey,
	} {
		if ref := optionalConfigMapRef(agent, name); ref == nil || ref.Name != "codex-cfg" || ref.Key != key {
			t.Errorf("%s must come from codex-cfg's optional %s key, got %+v", name, key, ref)
		}
	}
	proxy := container(t, pod, k8s.K3SMCPProxyContainerName)
	want := map[string]string{
		"DATA_PLANE_WORKLOAD":         "k3s-mcp-proxy",
		"DATA_PLANE_AGENT_ADDR":       "127.0.0.1:8093",
		"DATA_PLANE_PROXY_PLACEMENT":  "sidecar",
		"SESSION_ID":                  "cx01",
		"PLUGIN_SEED_PLUGINS":         "session-platform,extra",
		"K3S_MCP_TOOL_POLICY":         "allow-all",
		"SESSION_SCHEDULER_AGENT_URL": "http://127.0.0.1:8090",
	}
	for name, value := range want {
		if got, _ := envValue(proxy, name); got != value {
			t.Errorf("proxy %s = %q, want %q", name, got, value)
		}
	}
	var token bool
	for _, e := range proxy.Env {
		if e.Name == k8s.K3SMCPTokenEnvVar {
			token = e.ValueFrom != nil && e.ValueFrom.SecretKeyRef != nil && e.ValueFrom.SecretKeyRef.Name == "codex-k3s" &&
				e.ValueFrom.SecretKeyRef.Optional != nil && *e.ValueFrom.SecretKeyRef.Optional
		}
	}
	if !token {
		t.Errorf("proxy must read the optional k3s-mcp-token from codex-k3s")
	}
	if proxy.SecurityContext == nil || proxy.SecurityContext.ReadOnlyRootFilesystem == nil || !*proxy.SecurityContext.ReadOnlyRootFilesystem {
		t.Errorf("proxy must run hardened with a read-only root filesystem")
	}
}

func TestCodex_ConcreteModelIsLiteral(t *testing.T) {
	pod, _ := startCodex(t, "cx02", "gpt-6-sol")
	agent := container(t, pod, k8s.ContainerName)
	if v, ok := envValue(agent, k8s.CodexModelEnvVar); !ok || v != "gpt-6-sol" {
		t.Errorf("%s = %q, want the literal session model", k8s.CodexModelEnvVar, v)
	}
}

// AC-N6: the codex-manager slot is split by subPath. The workload container
// mounts only the login directory, the sidecar only the database directory,
// and the root slot-init container that prepares both is the one place the
// whole slot is mounted.
func TestCodexChat_SlotSplitsLoginAndDatabase(t *testing.T) {
	pod, _ := startCodex(t, "cx03", session.PlatformDefaultModel)
	claim := k8s.AuthSlotClaimName(pod.Namespace, k8s.AuthPoolCodexChat, 0)
	var claims []string
	for _, v := range pod.Spec.Volumes {
		if v.PersistentVolumeClaim != nil {
			claims = append(claims, v.PersistentVolumeClaim.ClaimName)
		}
	}
	if len(claims) != 1 || claims[0] != claim {
		t.Fatalf("pod claims = %v, want only %s", claims, claim)
	}
	slotMount := func(c corev1.Container) (corev1.VolumeMount, bool) {
		for _, m := range c.VolumeMounts {
			if m.Name == k8s.AuthSlotVolumeName {
				return m, true
			}
		}
		return corev1.VolumeMount{}, false
	}

	agent := container(t, pod, k8s.ContainerName)
	if m, ok := slotMount(agent); !ok || m.MountPath != k8s.AuthSlotMountPath || m.SubPath != "auth" {
		t.Errorf("agent slot mount = %+v, want %s from subPath auth", m, k8s.AuthSlotMountPath)
	}
	if v, _ := envValue(agent, k8s.AuthSlotDirEnvVar); v != k8s.AuthSlotMountPath {
		t.Errorf("agent %s = %q", k8s.AuthSlotDirEnvVar, v)
	}
	if v, _ := envValue(agent, k8s.ManagerWorkDBMCPURLEnvVar); v != "http://127.0.0.1:8093/manager-work-db/mcp" {
		t.Errorf("agent %s = %q, want the sidecar's database MCP", k8s.ManagerWorkDBMCPURLEnvVar, v)
	}
	if _, ok := envValue(agent, k8s.ManagerWorkDBDirEnvVar); ok {
		t.Errorf("agent has %s: the workload container must not see the database", k8s.ManagerWorkDBDirEnvVar)
	}

	proxy := container(t, pod, k8s.K3SMCPProxyContainerName)
	if m, ok := slotMount(proxy); !ok || m.MountPath != k8s.ManagerWorkDBMountPath || m.SubPath != "db" {
		t.Errorf("proxy slot mount = %+v, want %s from the slot-level subPath db", m, k8s.ManagerWorkDBMountPath)
	}
	if v, _ := envValue(proxy, k8s.ManagerWorkDBDirEnvVar); v != k8s.ManagerWorkDBMountPath {
		t.Errorf("proxy %s = %q", k8s.ManagerWorkDBDirEnvVar, v)
	}

	if n := len(pod.Spec.InitContainers); n != 1 {
		t.Fatalf("init containers = %d, want slot-init", n)
	}
	init := pod.Spec.InitContainers[0]
	if m, ok := slotMount(init); !ok || m.SubPath != "" {
		t.Errorf("slot-init mount = %+v, want the whole slot", m)
	}
	if sc := init.SecurityContext; sc == nil || sc.AllowPrivilegeEscalation == nil || *sc.AllowPrivilegeEscalation ||
		sc.ReadOnlyRootFilesystem == nil || !*sc.ReadOnlyRootFilesystem || sc.Capabilities == nil || len(sc.Capabilities.Drop) != 1 {
		t.Errorf("slot-init security context = %+v, want no escalation, read-only root and ALL dropped", sc)
	}
}

// codex-manager now needs a slot like codex-task (AC-N6): a spec without one is
// refused before any pod exists.
func TestCodexChat_RefusesWithoutSlot(t *testing.T) {
	orch, cs := newReadyOrchestrator(t,
		k8s.WithImage("ghcr.io/dlddu/session-platform-data-plane:dev"),
		k8s.WithWorkloadImage(session.WorkloadTypeCodexManager, codexImage),
	)
	if _, err := orch.Start(context.Background(), "cx04", k8s.WorkloadSpec{Type: session.WorkloadTypeCodexManager}); err == nil {
		t.Fatal("codex-manager started without an auth slot")
	}
	if n := len(listPods(t, cs)); n != 0 {
		t.Fatalf("pods = %d, want none", n)
	}
}

// optionalConfigMapRef is the ConfigMap key an env var reads, nil unless it is
// an optional configMapKeyRef.
func optionalConfigMapRef(c corev1.Container, name string) *corev1.ConfigMapKeySelector {
	for _, e := range c.Env {
		if e.Name == name && e.ValueFrom != nil && e.ValueFrom.ConfigMapKeyRef != nil &&
			e.ValueFrom.ConfigMapKeyRef.Optional != nil && *e.ValueFrom.ConfigMapKeyRef.Optional {
			return e.ValueFrom.ConfigMapKeyRef
		}
	}
	return nil
}

// AC-J10: the tokens that speak for the pod are the sidecar's alone, and the
// workload container learns only the loopback address.
func TestCodexManager_PlatformToolsTokensStayInSidecar(t *testing.T) {
	start := func(t *testing.T, workloadType session.WorkloadType, opts ...k8s.Option) corev1.Pod {
		t.Helper()
		orch, cs := newReadyOrchestrator(t, append([]k8s.Option{
			k8s.WithImage("ghcr.io/dlddu/session-platform-data-plane:dev"),
			k8s.WithWorkloadImage(workloadType, codexImage),
		}, opts...)...)
		slot := 0
		if _, err := orch.Start(context.Background(), "pt01", k8s.WorkloadSpec{Type: workloadType, Model: session.PlatformDefaultModel, AuthSlot: &slot}); err != nil {
			t.Fatal(err)
		}
		return listPods(t, cs)[0]
	}
	audiences := func(pod corev1.Pod) map[string]string {
		out := map[string]string{}
		for _, v := range pod.Spec.Volumes {
			if v.Name != k8s.PlatformToolsTokenVolume {
				continue
			}
			for _, source := range v.Projected.Sources {
				out[source.ServiceAccountToken.Path] = source.ServiceAccountToken.Audience
			}
		}
		return out
	}
	controlPlane := k8s.WithRepoAccess("http://control-plane-gateway/")
	pocketAide := k8s.WithApprovalGatewayURL("http://pocket-aide:8080")

	pod := start(t, session.WorkloadTypeCodexManager, controlPlane, pocketAide)
	if got := audiences(pod); len(got) != 2 || got["session-platform"] != "session-platform" || got["pocket-aide"] != "pocket-aide" {
		t.Errorf("token audiences = %v", got)
	}
	agent, proxy := container(t, pod, k8s.ContainerName), container(t, pod, k8s.K3SMCPProxyContainerName)
	if v, _ := envValue(agent, k8s.PlatformToolsMCPURLEnvVar); v != "http://127.0.0.1:8093/platform-tools/mcp" {
		t.Errorf("agent %s = %q", k8s.PlatformToolsMCPURLEnvVar, v)
	}
	for _, m := range agent.VolumeMounts {
		if m.Name == k8s.PlatformToolsTokenVolume {
			t.Error("the workload container mounts the platform tools tokens")
		}
	}
	for name, want := range map[string]string{
		k8s.SessionAPIURLEnvVar: "http://control-plane-gateway", k8s.SessionAPITokenFileEnvVar: "/var/run/secrets/platform-tools/session-platform",
		k8s.PocketAideURLEnvVar: "http://pocket-aide:8080", k8s.PocketAideTokenFileEnvVar: "/var/run/secrets/platform-tools/pocket-aide",
	} {
		if v, _ := envValue(proxy, name); v != want {
			t.Errorf("proxy %s = %q, want %q", name, v, want)
		}
		if _, ok := envValue(agent, name); ok {
			t.Errorf("agent has %s", name)
		}
	}

	if got := audiences(start(t, session.WorkloadTypeCodexManager, pocketAide)); len(got) != 1 || got["pocket-aide"] == "" {
		t.Errorf("PocketAide only: audiences = %v", got)
	}
	bare := start(t, session.WorkloadTypeCodexManager)
	if _, ok := envValue(container(t, bare, k8s.ContainerName), k8s.PlatformToolsMCPURLEnvVar); ok || len(audiences(bare)) != 0 {
		t.Error("an unconfigured deployment still offers the platform tools")
	}
	task := start(t, session.WorkloadTypeCodexTask, controlPlane, pocketAide)
	if _, ok := envValue(container(t, task, k8s.ContainerName), k8s.PlatformToolsMCPURLEnvVar); ok || len(audiences(task)) != 0 {
		t.Error("codex-task got the manager's platform tools")
	}
}
