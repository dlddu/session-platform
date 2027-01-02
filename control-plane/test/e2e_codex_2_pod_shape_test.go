//go:build e2e

// 검증 시나리오: codex-workload.md#시나리오 2
package e2e_test

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func TestCodex2_OnePodTokenOnlyInSidecar(t *testing.T) {
	cs, _, ok := kubeClient(t)
	if !ok {
		t.Skip("no kube credentials for the SUT")
	}
	s := createAs(t, "", map[string]any{"name": uniqueName(t), "workloadType": "codex-manager"})
	resp, raw := doAs(t, "", http.MethodGet, "/api/v1/sessions/"+s.ID, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: %d %s", resp.StatusCode, raw)
	}
	pods, err := cs.CoreV1().Pods(sessionNamespace()).List(context.Background(), metav1.ListOptions{
		LabelSelector: "session-id=" + s.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pods.Items) != 1 {
		t.Fatalf("pods for the session = %d, want 1 (no helper pod)", len(pods.Items))
	}
	pod := pods.Items[0]
	if pod.Spec.AutomountServiceAccountToken == nil || *pod.Spec.AutomountServiceAccountToken {
		t.Error("codex pod mounts an API credential")
	}
	if len(pod.Spec.Containers) != 2 {
		t.Fatalf("containers = %d, want the agent and k3s-mcp-proxy", len(pod.Spec.Containers))
	}
	// AC-N6: the one claim is the session's codex-manager slot, split by subPath
	// so the agent sees only the login and the sidecar only the database.
	var claims []string
	for _, v := range pod.Spec.Volumes {
		if v.PersistentVolumeClaim != nil {
			claims = append(claims, v.PersistentVolumeClaim.ClaimName)
		}
	}
	if len(claims) != 1 || !strings.HasPrefix(claims[0], sessionNamespace()+"-codex-chat-auth-") {
		t.Errorf("pod claims = %v, want one codex-chat slot", claims)
	}
	wantSubPath := map[string]string{"session": "auth", "k3s-mcp-proxy": "db"}
	for _, c := range pod.Spec.Containers {
		for _, m := range c.VolumeMounts {
			if m.Name == "auth-slot" && m.SubPath != wantSubPath[c.Name] {
				t.Errorf("container %s mounts the slot from subPath %q, want %q", c.Name, m.SubPath, wantSubPath[c.Name])
			}
		}
	}
	if len(pod.Spec.InitContainers) != 1 || pod.Spec.InitContainers[0].Name != "slot-init" {
		t.Errorf("init containers = %+v, want slot-init", pod.Spec.InitContainers)
	}
	for _, c := range pod.Spec.Containers {
		for _, e := range c.Env {
			secret := e.ValueFrom != nil && e.ValueFrom.SecretKeyRef != nil
			switch c.Name {
			case "k3s-mcp-proxy":
				if secret && (e.Name != "K3S_MCP_TOKEN" || e.ValueFrom.SecretKeyRef.Name != "codex-credentials") {
					t.Errorf("sidecar reads Secret %s into %s", e.ValueFrom.SecretKeyRef.Name, e.Name)
				}
			default:
				// AC-J6's two exceptions: the telemetry token, from the same
				// Secret, and the Claude monitor lane's token (AC-N11).
				allowed := map[string][2]string{
					"CODEX_OTEL_TOKEN":                   {"codex-credentials", "otel-token"},
					"MANAGER_MONITOR_CLAUDE_OAUTH_TOKEN": {"claude-code-credentials", "oauth-token"},
				}
				if secret && allowed[e.Name] != [2]string{e.ValueFrom.SecretKeyRef.Name, e.ValueFrom.SecretKeyRef.Key} {
					t.Errorf("container %s reads Secret %s into %s", c.Name, e.ValueFrom.SecretKeyRef.Name, e.Name)
				}
				if e.Name == "K3S_MCP_PROXY_URL" && e.Value != "http://127.0.0.1:8093" {
					t.Errorf("K3S_MCP_PROXY_URL = %q, want the loopback sidecar", e.Value)
				}
			}
		}
	}
}

// The memory tier the scenario names reaches both the wire and the pod: a
// codex-manager session that omits memoryMultiplier runs at tier 2 and the
// API reports that tier, while a session that names tier 1 explicitly runs
// at tier 1. A tier's memory is the tier unit (512Mi) times the tier, taken
// at the platform's headroom factor of 9/10, and the request and the limit
// are that one quantity (adapter/k8s.TierMemory) — so tier 2 is 966367641
// bytes on both sides and tier 1 is 483183820. Tier 2 also carries the
// high-memory placement the deployment configured; tier 1 is left alone.
// Placement is compared without the tolerations the cluster gives every pod,
// so what is compared is the placement the product chose.
func TestCodex2_MemoryTierReachesThePodAndTheWire(t *testing.T) {
	cs, _, ok := kubeClient(t)
	if !ok {
		t.Skip("no kube credentials for the SUT")
	}

	// Tier 2 by default: the create omits memoryMultiplier, so codex-manager
	// takes its own default (control-plane/internal/session/memory.go).
	grade2 := createAs(t, "", map[string]any{"name": uniqueName(t), "workloadType": "codex-manager"})
	if got := sessionMemoryMultiplier(t, grade2.ID); got != 2 {
		t.Fatalf("GET session memoryMultiplier = %d, want 2", got)
	}
	pod2 := sessionWorkloadPod(t, cs, grade2.ID)
	assertWorkloadMemory(t, pod2, "966367641", "966367641")

	// Tier 1 named explicitly: the base tier, and no high-memory placement.
	// The tier values are the ones the kind SUT measures, not the ones the
	// scenario text still names (1Gi / 2Gi and 512Mi / 1Gi) — the tier
	// relation is what the scenario asks for, and it is unchanged.
	grade1 := createAs(t, "", map[string]any{
		"name": uniqueName(t), "workloadType": "codex-manager", "memoryMultiplier": 1,
	})
	pod1 := sessionWorkloadPod(t, cs, grade1.ID)
	assertWorkloadMemory(t, pod1, "483183820", "483183820")
	if len(pod1.Spec.NodeSelector) != 0 || len(placementTolerations(pod1.Spec.Tolerations)) != 0 {
		t.Errorf("tier 1 pod placement = selector %v tolerations %+v, want none",
			pod1.Spec.NodeSelector, placementTolerations(pod1.Spec.Tolerations))
	}

	// Tier 2 carries the placement the deployment configured. The scenario
	// says "if the deployment set it", so the expectation is read from the
	// deployment instead of being fixed here.
	wantSelector, wantTolerations := deploymentHighMemoryPlacement(t, cs)
	if !maps.Equal(pod2.Spec.NodeSelector, wantSelector) {
		t.Errorf("tier 2 pod nodeSelector = %v, want %v", pod2.Spec.NodeSelector, wantSelector)
	}
	if !slices.Equal(placementTolerations(pod2.Spec.Tolerations), wantTolerations) {
		t.Errorf("tier 2 pod tolerations = %+v, want %+v",
			placementTolerations(pod2.Spec.Tolerations), wantTolerations)
	}
}

// placementTolerations drops the tolerations every pod in the cluster carries
// — node.kubernetes.io/not-ready and node.kubernetes.io/unreachable, both
// NoExecute — so what is left is the placement the product chose: the
// high-memory tolerations, or nothing at all.
func placementTolerations(tolerations []corev1.Toleration) []corev1.Toleration {
	out := make([]corev1.Toleration, 0, len(tolerations))
	for _, tol := range tolerations {
		switch tol.Key {
		case "node.kubernetes.io/not-ready", "node.kubernetes.io/unreachable":
			continue
		}
		out = append(out, tol)
	}
	return out
}

// assertWorkloadMemory checks the workload container's memory request and limit.
func assertWorkloadMemory(t *testing.T, pod corev1.Pod, wantRequest, wantLimit string) {
	t.Helper()
	var main *corev1.Container
	for i := range pod.Spec.Containers {
		if pod.Spec.Containers[i].Name == "session" {
			main = &pod.Spec.Containers[i]
		}
	}
	if main == nil {
		t.Fatalf("pod %s has no container named session: %+v", pod.Name, pod.Spec.Containers)
	}
	gotRequest := main.Resources.Requests[corev1.ResourceMemory]
	gotLimit := main.Resources.Limits[corev1.ResourceMemory]
	if gotRequest.Cmp(resource.MustParse(wantRequest)) != 0 {
		t.Errorf("%s memory request = %s, want %s", main.Name, gotRequest.String(), wantRequest)
	}
	if gotLimit.Cmp(resource.MustParse(wantLimit)) != 0 {
		t.Errorf("%s memory limit = %s, want %s", main.Name, gotLimit.String(), wantLimit)
	}
}

// sessionMemoryMultiplier reads the memory tier the API reports for a session.
func sessionMemoryMultiplier(t *testing.T, id string) int {
	t.Helper()
	resp, raw := doAs(t, "", http.MethodGet, "/api/v1/sessions/"+id, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %s: %d %s", id, resp.StatusCode, raw)
	}
	var got struct {
		MemoryMultiplier *int `json:"memoryMultiplier"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode session: %v body=%s", err, raw)
	}
	if got.MemoryMultiplier == nil {
		return 0
	}
	return *got.MemoryMultiplier
}

// deploymentHighMemoryPlacement reads what the control plane was told to use
// for a session whose memory tier is above 1 — SESSION_HIGH_MEMORY_NODE_SELECTOR
// and SESSION_HIGH_MEMORY_TOLERATIONS, in the formats
// cmd/control-plane/memory_placement.go reads.
func deploymentHighMemoryPlacement(t *testing.T, cs kubernetes.Interface) (map[string]string, []corev1.Toleration) {
	t.Helper()
	deployments, err := cs.AppsV1().Deployments(metav1.NamespaceAll).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		t.Fatalf("list deployments: %v", err)
	}
	var selector map[string]string
	var tolerations []corev1.Toleration
	found := false
	for _, d := range deployments.Items {
		if d.Name != "control-plane" {
			continue
		}
		found = true
		for _, c := range d.Spec.Template.Spec.Containers {
			for _, e := range c.Env {
				switch e.Name {
				case "SESSION_HIGH_MEMORY_NODE_SELECTOR":
					selector = parseNodeSelectorPairs(e.Value)
				case "SESSION_HIGH_MEMORY_TOLERATIONS":
					tolerations = parseTolerationItems(e.Value)
				}
			}
		}
	}
	if !found {
		t.Fatal("no control-plane deployment in the cluster — the high-memory placement it configures cannot be read")
	}
	return selector, tolerations
}

// parseNodeSelectorPairs reads the comma-separated key=value form
// cmd/control-plane/memory_placement.go reads.
func parseNodeSelectorPairs(raw string) map[string]string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	out := map[string]string{}
	for _, item := range strings.Split(raw, ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(item), "=")
		out[key] = value
	}
	return out
}

// parseTolerationItems reads the comma-separated key=value:Effect / key:Effect
// form cmd/control-plane/memory_placement.go reads.
func parseTolerationItems(raw string) []corev1.Toleration {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []corev1.Toleration
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		keyValue, effect, _ := strings.Cut(item, ":")
		t := corev1.Toleration{Key: keyValue, Operator: corev1.TolerationOpExists, Effect: corev1.TaintEffect(effect)}
		if key, value, hasValue := strings.Cut(keyValue, "="); hasValue {
			t.Key, t.Operator, t.Value = key, corev1.TolerationOpEqual, value
		}
		out = append(out, t)
	}
	return out
}
