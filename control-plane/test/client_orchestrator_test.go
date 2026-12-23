//go:build integration

// The real client-go PodOrchestrator against a fake clientset, so what these buy
// is the submitted pod spec. The runtime half — an actual PTY shell inside the
// pod — is e2e_d1_pty_shell_test.go's.
package integration_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

const testNS = "sessions"

const testPodIP = "10.244.7.42"

// The fake has no kubelet to transition pods, so without this reactor the
// orchestrator's readiness wait would block until timeout.
func newReadyOrchestrator(t *testing.T, opts ...k8s.Option) (*k8s.ClientOrchestrator, *fake.Clientset) {
	t.Helper()
	cs := fake.NewSimpleClientset()
	cs.PrependReactor("create", "pods", func(action k8stesting.Action) (bool, runtime.Object, error) {
		pod := action.(k8stesting.CreateAction).GetObject().(*corev1.Pod)
		// The apiserver assigns a UID on create; the fake tracker does not.
		// Owner references to a session's pods are only meaningful with one.
		pod.UID = types.UID("uid-" + pod.Name)
		pod.Status.Phase = corev1.PodRunning
		pod.Status.PodIP = testPodIP
		pod.Status.Conditions = append(pod.Status.Conditions, corev1.PodCondition{
			Type:   corev1.PodReady,
			Status: corev1.ConditionTrue,
		})
		// Fall through (handled=false) to the tracker, which persists the pod we
		// just mutated, so a later Get observes it Ready.
		return false, pod, nil
	})
	opts = append([]k8s.Option{k8s.WithReadiness(time.Millisecond, 5*time.Second)}, opts...)
	orch := k8s.NewClientOrchestrator(cs, testNS, opts...)
	return orch, cs
}

func listPods(t *testing.T, cs *fake.Clientset) []corev1.Pod {
	t.Helper()
	pods, err := cs.CoreV1().Pods(testNS).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		t.Fatalf("list pods: %v", err)
	}
	return pods.Items
}

func TestClientOrchestrator_StartCreatesOnePodWithLabel(t *testing.T) {
	orch, cs := newReadyOrchestrator(t)
	started, err := orch.Start(context.Background(), "a1b2", k8s.WorkloadSpec{Type: session.WorkloadTypeShell})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	// Neither type provisions auxiliary pods, so the pod set is the workload
	// pod alone.
	if n := len(started.Auxiliary); n != 0 {
		t.Fatalf("auxiliary pods = %d, want 0 for a shell session", n)
	}
	ref := started.Workload
	if ref.Namespace != testNS {
		t.Fatalf("ref namespace=%q want %q", ref.Namespace, testNS)
	}
	pods := listPods(t, cs)
	if len(pods) != 1 {
		t.Fatalf("expected 1 pod, got %d", len(pods))
	}
	p := pods[0]
	if p.Name != ref.Name {
		t.Fatalf("pod name=%q want %q (Start ref)", p.Name, ref.Name)
	}
	if p.Namespace != testNS {
		t.Fatalf("pod namespace=%q want %q", p.Namespace, testNS)
	}
	if got := p.Labels[k8s.LabelSessionID]; got != "a1b2" {
		t.Fatalf("%s label=%q want %q (AC-A2 1:1)", k8s.LabelSessionID, got, "a1b2")
	}
	if p.Spec.ServiceAccountName != k8s.DataPlaneServiceAccountName {
		t.Fatalf("service account=%q want %q", p.Spec.ServiceAccountName, k8s.DataPlaneServiceAccountName)
	}
	if p.Spec.AutomountServiceAccountToken == nil || !*p.Spec.AutomountServiceAccountToken {
		t.Fatal("session pod must mount its read-only Kubernetes service-account token")
	}
	if len(p.Spec.Containers) != 1 || p.Spec.Containers[0].Image == "" {
		t.Fatalf("expected one container with an image, got %+v", p.Spec.Containers)
	}
}

// An omitted tier (the WorkloadSpec zero value) provisions tier 1's quantity
// on both sides, the same as an explicit 1 — the submitted spec, not just the
// computation, carries the whole-byte figures the API documents.
func TestClientOrchestrator_WorkloadContainerHasMemoryRequestAndLimit(t *testing.T) {
	for _, tier := range []int{0, 1} {
		orch, cs := newReadyOrchestrator(t)
		if _, err := orch.Start(context.Background(), "mem1", k8s.WorkloadSpec{Type: session.WorkloadTypeShell, MemoryMultiplier: tier}); err != nil {
			t.Fatalf("tier %d start: %v", tier, err)
		}
		c := listPods(t, cs)[0].Spec.Containers[0]
		if c.Name != k8s.ContainerName {
			t.Fatalf("first container=%q want %q", c.Name, k8s.ContainerName)
		}
		if got := c.Resources.Requests.Memory().String(); got != tierMemoryBytes[1] {
			t.Errorf("tier %d memory request=%q want %q", tier, got, tierMemoryBytes[1])
		}
		if got := c.Resources.Limits.Memory().String(); got != tierMemoryBytes[1] {
			t.Errorf("tier %d memory limit=%q want %q", tier, got, tierMemoryBytes[1])
		}
	}
}

// The quantity each tier submits, as the serialized byte integer that reaches
// the API server: floor(512Mi × tier × 9/10), which is 0.45GiB per tier step.
var tierMemoryBytes = map[int]string{
	1:  "483183820",
	2:  "966367641",
	4:  "1932735283",
	8:  "3865470566",
	16: "7730941132",
	32: "15461882265",
}

// Every tier puts the same quantity on request and limit, so the pod reserves
// exactly what it may use. CPU and the sidecars stay out of it.
func TestClientOrchestrator_MemoryMultiplierSetsEqualRequestAndLimit(t *testing.T) {
	for _, tier := range session.MemoryMultipliers {
		want, ok := tierMemoryBytes[tier]
		if !ok {
			t.Fatalf("tier %d has no expected quantity — a new tier needs its own number here", tier)
		}
		orch, cs := newReadyOrchestrator(t)
		if _, err := orch.Start(context.Background(), "mem"+strconv.Itoa(tier), k8s.WorkloadSpec{Type: session.WorkloadTypeShell, MemoryMultiplier: tier}); err != nil {
			t.Fatalf("tier %d start: %v", tier, err)
		}
		c := listPods(t, cs)[0].Spec.Containers[0]
		request, limit := c.Resources.Requests.Memory().String(), c.Resources.Limits.Memory().String()
		if request != want || limit != want {
			t.Errorf("tier %d memory request=%q limit=%q, want both %q", tier, request, limit, want)
		}
		// The tier scales memory only; CPU is out of scope and must stay unset.
		if got := c.Resources.Requests.Cpu().String(); got != "0" {
			t.Errorf("tier %d cpu request=%q want unset (0)", tier, got)
		}
		if got := c.Resources.Limits.Cpu().String(); got != "0" {
			t.Errorf("tier %d cpu limit=%q want unset (0)", tier, got)
		}
	}
}

// The pod a restore or a recover starts reserves its tier exactly as a fresh
// one does: RestoreInto and Start share buildPod, so the tier a recover asks
// for is the tier the restore-target pod submits. Pinned for every tier
// because the restore path is the only way an existing session reaches a new
// tier at all — a live session is refused one.
func TestClientOrchestrator_RestoreIntoSetsTheTierMemory(t *testing.T) {
	const ref = "s3://checkpoints/sess-rmem/0123456789abcdef0123456789abcdef/checkpoint.tar"
	for _, tier := range session.MemoryMultipliers {
		want, ok := tierMemoryBytes[tier]
		if !ok {
			t.Fatalf("tier %d has no expected quantity — a new tier needs its own number here", tier)
		}
		orch, cs := newReadyOrchestrator(t)
		if _, err := orch.RestoreInto(context.Background(), "rmem"+strconv.Itoa(tier), ref,
			k8s.WorkloadSpec{Type: session.WorkloadTypeShell, MemoryMultiplier: tier}); err != nil {
			t.Fatalf("tier %d restore into: %v", tier, err)
		}
		p := listPods(t, cs)[0]
		// Guard that this really is the restore branch and not a fresh start.
		if got := p.Annotations[k8s.AnnotationRestoreArchive]; got != ref {
			t.Fatalf("tier %d: annotation %s=%q, want the checkpoint ref", tier, k8s.AnnotationRestoreArchive, got)
		}
		c := p.Spec.Containers[0]
		request, limit := c.Resources.Requests.Memory().String(), c.Resources.Limits.Memory().String()
		if request != want || limit != want {
			t.Errorf("tier %d restored memory request=%q limit=%q, want both %q", tier, request, limit, want)
		}
		if got := c.Resources.Limits.Cpu().String(); got != "0" {
			t.Errorf("tier %d restored cpu limit=%q want unset (0)", tier, got)
		}
	}
}

// A tier above 1 goes where WithHighMemoryPlacement says; tier 1 and helper
// pods keep scheduling as before, and without the option nothing moves.
func TestClientOrchestrator_HighMemoryPlacement(t *testing.T) {
	selector := map[string]string{"node.kubernetes.io/lifecycle": "on-demand"}
	toleration := corev1.Toleration{Key: "lifecycle", Operator: corev1.TolerationOpEqual, Value: "on-demand", Effect: corev1.TaintEffectNoSchedule}
	placed := k8s.WithHighMemoryPlacement(selector, []corev1.Toleration{toleration})

	for _, tc := range []struct {
		name  string
		opts  []k8s.Option
		tier  int
		moved bool
	}{
		{"tier 1", []k8s.Option{placed}, 1, false},
		{"tier 2", []k8s.Option{placed}, 2, true},
		{"tier 8", []k8s.Option{placed}, 8, true},
		// The placement rule is "above tier 1", not a list of tiers, so the
		// tiers added after it was written are placed without touching it.
		{"tier 16", []k8s.Option{placed}, 16, true},
		{"tier 32", []k8s.Option{placed}, 32, true},
		{"unconfigured tier 8", nil, 8, false},
		{"unconfigured tier 32", nil, 32, false},
	} {
		orch, cs := newReadyOrchestrator(t, tc.opts...)
		if _, err := orch.Start(context.Background(), "place", k8s.WorkloadSpec{Type: session.WorkloadTypeShell, MemoryMultiplier: tc.tier}); err != nil {
			t.Fatalf("%s start: %v", tc.name, err)
		}
		p := listPods(t, cs)[0]
		gotSelector := p.Spec.NodeSelector["node.kubernetes.io/lifecycle"] == "on-demand"
		gotToleration := len(p.Spec.Tolerations) == 1 && p.Spec.Tolerations[0] == toleration
		if gotSelector != tc.moved || gotToleration != tc.moved {
			t.Errorf("%s: nodeSelector %v tolerations %v, want placed=%v", tc.name, p.Spec.NodeSelector, p.Spec.Tolerations, tc.moved)
		}
	}
}

func TestClientOrchestrator_NSessionsNUniquePods(t *testing.T) {
	orch, cs := newReadyOrchestrator(t)
	ids := []string{"aa01", "bb02", "cc03", "dd04"}
	names := map[string]bool{}
	for _, id := range ids {
		started, err := orch.Start(context.Background(), id, k8s.WorkloadSpec{Type: session.WorkloadTypeShell})
		if err != nil {
			t.Fatalf("start %s: %v", id, err)
		}
		names[started.Workload.Name] = true
	}
	if len(names) != len(ids) {
		t.Fatalf("expected %d unique pod names, got %d: %v", len(ids), len(names), names)
	}
	pods := listPods(t, cs)
	if len(pods) != len(ids) {
		t.Fatalf("expected %d pods, got %d", len(ids), len(pods))
	}
	for _, p := range pods {
		if p.Labels[k8s.LabelSessionID] == "" {
			t.Fatalf("pod %s missing %s label", p.Name, k8s.LabelSessionID)
		}
	}
}

// The data plane image's entrypoint owns the PTY shell, so the orchestrator
// must not override the container command; readiness is the agent's /healthz,
// which is what makes "pod Ready" mean "shell alive".
func TestClientOrchestrator_PodSpecRunsShellAgent(t *testing.T) {
	orch, cs := newReadyOrchestrator(t)
	if _, err := orch.Start(context.Background(), "d1a1", k8s.WorkloadSpec{Type: session.WorkloadTypeShell}); err != nil {
		t.Fatalf("start: %v", err)
	}
	pods := listPods(t, cs)
	if len(pods) != 1 {
		t.Fatalf("expected 1 pod, got %d", len(pods))
	}
	c := pods[0].Spec.Containers[0]

	if len(c.Command) != 0 || len(c.Args) != 0 {
		t.Fatalf("container overrides the image entrypoint (command=%v args=%v); the agent must own the shell (AC-D1)", c.Command, c.Args)
	}
	for _, env := range c.Env {
		if env.Name == "DATA_PLANE_SHELL" {
			t.Fatalf("DATA_PLANE_SHELL env present without an override: %q", env.Value)
		}
	}

	var port *corev1.ContainerPort
	for i := range c.Ports {
		if c.Ports[i].ContainerPort == k8s.AgentPort {
			port = &c.Ports[i]
		}
	}
	if port == nil {
		t.Fatalf("agent port %d not declared on the container (ports=%v)", k8s.AgentPort, c.Ports)
	}

	rp := c.ReadinessProbe
	if rp == nil || rp.HTTPGet == nil {
		t.Fatal("expected an HTTP readiness probe against the agent (pod Ready must mean shell alive, AC-D1)")
	}
	if rp.HTTPGet.Path != "/healthz" {
		t.Fatalf("readiness path=%q want /healthz", rp.HTTPGet.Path)
	}
	if got := rp.HTTPGet.Port.IntValue(); got != k8s.AgentPort {
		t.Fatalf("readiness port=%d want %d", got, k8s.AgentPort)
	}
}

// A mutable :latest agent image must be pulled Always so a session never comes
// up on a stale node-cached agent (e.g. a pre-/read build) while a freshly
// published one exists — the failure mode where read returns the agent's 404.
// Immutable references (:<sha>, digest, the kind-loaded :dev image) stay
// IfNotPresent so they are served from the node without a registry round-trip.
func TestClientOrchestrator_PullPolicyByImageTag(t *testing.T) {
	cases := []struct {
		image string
		want  corev1.PullPolicy
	}{
		{"ghcr.io/dlddu/session-platform-data-plane:latest", corev1.PullAlways},
		{"ghcr.io/dlddu/session-platform-data-plane", corev1.PullAlways}, // untagged == latest
		{"ghcr.io/dlddu/session-platform-data-plane:abc123", corev1.PullIfNotPresent},
		{"session-platform/data-plane:dev", corev1.PullIfNotPresent},
		{"ghcr.io/dlddu/session-platform-data-plane@sha256:" +
			"0000000000000000000000000000000000000000000000000000000000000000", corev1.PullIfNotPresent},
		// a registry with an explicit port must not be read as a tag
		{"localhost:5000/data-plane:latest", corev1.PullAlways},
		{"localhost:5000/data-plane:dev", corev1.PullIfNotPresent},
	}
	for _, tc := range cases {
		orch, cs := newReadyOrchestrator(t, k8s.WithImage(tc.image))
		if _, err := orch.Start(context.Background(), "img1", k8s.WorkloadSpec{Type: session.WorkloadTypeShell}); err != nil {
			t.Fatalf("start (%s): %v", tc.image, err)
		}
		got := listPods(t, cs)[0].Spec.Containers[0].ImagePullPolicy
		if got != tc.want {
			t.Errorf("image %q pull policy = %q, want %q", tc.image, got, tc.want)
		}
	}
}

func TestClientOrchestrator_PodSpecPropagatesShellOverride(t *testing.T) {
	orch, cs := newReadyOrchestrator(t, k8s.WithShell("/bin/zsh"))
	if _, err := orch.Start(context.Background(), "d1b2", k8s.WorkloadSpec{Type: session.WorkloadTypeShell}); err != nil {
		t.Fatalf("start: %v", err)
	}
	c := listPods(t, cs)[0].Spec.Containers[0]
	var got string
	for _, env := range c.Env {
		if env.Name == "DATA_PLANE_SHELL" {
			got = env.Value
		}
	}
	if got != "/bin/zsh" {
		t.Fatalf("DATA_PLANE_SHELL env=%q want /bin/zsh", got)
	}
}

// The restore-target branch is what stops a restore from booting an empty shell
// and losing the frozen state. The pod is otherwise the same shell-agent pod, so
// pod-Ready still means "restored shell alive".
func TestClientOrchestrator_RestoreIntoMarksRestoreTargetPod(t *testing.T) {
	orch, cs := newReadyOrchestrator(t)
	const ref = "s3://checkpoints/sess-r1a2/0123456789abcdef0123456789abcdef/checkpoint.tar"

	restoredPods, err := orch.RestoreInto(context.Background(), "r1a2", ref, k8s.WorkloadSpec{Type: session.WorkloadTypeShell})
	if err != nil {
		t.Fatalf("restore into: %v", err)
	}
	restored := restoredPods.Workload

	pods := listPods(t, cs)
	if len(pods) != 1 {
		t.Fatalf("expected 1 pod, got %d", len(pods))
	}
	p := pods[0]
	if p.Name != restored.Name {
		t.Fatalf("pod name=%q want %q (RestoreInto ref)", p.Name, restored.Name)
	}
	if p.Spec.ServiceAccountName != k8s.DataPlaneServiceAccountName ||
		p.Spec.AutomountServiceAccountToken == nil || !*p.Spec.AutomountServiceAccountToken {
		t.Fatalf("restore pod service account/token = %q/%v, want %q/mounted",
			p.Spec.ServiceAccountName, p.Spec.AutomountServiceAccountToken, k8s.DataPlaneServiceAccountName)
	}
	if got := p.Annotations[k8s.AnnotationRestoreArchive]; got != ref {
		t.Fatalf("restore pod annotation %s=%q want %q (restore target, not fresh shell)", k8s.AnnotationRestoreArchive, got, ref)
	}
	if got := p.Labels[k8s.LabelSessionID]; got != "r1a2" {
		t.Fatalf("%s label=%q want r1a2", k8s.LabelSessionID, got)
	}
	if c := p.Spec.Containers[0]; len(c.Command) != 0 || len(c.Args) != 0 {
		t.Fatalf("restore pod overrides the entrypoint (command=%v args=%v); the agent must await the archive", c.Command, c.Args)
	}
	// Restore mode: the agent starts without a shell and awaits POST /restore, so
	// the pod can become Ready before the control plane pushes the archive.
	var restoreMode string
	for _, e := range p.Spec.Containers[0].Env {
		if e.Name == "DATA_PLANE_RESTORE_MODE" {
			restoreMode = e.Value
		}
	}
	if restoreMode != "1" {
		t.Fatalf("restore pod DATA_PLANE_RESTORE_MODE=%q, want \"1\" (agent must await the checkpoint)", restoreMode)
	}
	// The restore pod must NOT reuse the frozen pod's deterministic name
	// (sess-<id>): that pod's deletion is async, so a restore-on-access right
	// after a snapshot would race an AlreadyExists against its Terminating
	// remains. A unique per-restore name removes the race (k3s verification
	// follow-up, 2026-07-22).
	if restored.Name == "sess-r1a2" {
		t.Fatalf("restore pod reused the frozen pod's name %q; want a unique per-restore name", restored.Name)
	}
	if !strings.HasPrefix(restored.Name, "sess-r1a2-r") {
		t.Fatalf("restore pod name=%q, want the session's deterministic prefix + restore suffix", restored.Name)
	}
	againPods, err := orch.RestoreInto(context.Background(), "r1a2", ref, k8s.WorkloadSpec{Type: session.WorkloadTypeShell})
	if err != nil {
		t.Fatalf("second restore into: %v", err)
	}
	again := againPods.Workload
	if again.Name == restored.Name {
		t.Fatalf("two restores produced the same pod name %q; want unique names", again.Name)
	}

	if _, err := orch.Start(context.Background(), "f9b8", k8s.WorkloadSpec{Type: session.WorkloadTypeShell}); err != nil {
		t.Fatalf("start: %v", err)
	}
	for _, fp := range listPods(t, cs) {
		if fp.Labels[k8s.LabelSessionID] != "f9b8" {
			continue
		}
		if _, marked := fp.Annotations[k8s.AnnotationRestoreArchive]; marked {
			t.Fatalf("fresh Start pod carries the restore marker %s; only RestoreInto should", k8s.AnnotationRestoreArchive)
		}
	}
}

// A shell's archived state lives under SHELL_STATE_DIR on an EmptyDir mounted
// one level above it: restore renames the state root into place, which Linux
// refuses for a mount point. That needs no privilege, so the shell runs as a
// non-root user with every capability dropped.
func TestClientOrchestrator_ShellPodMountsArchivableStateRoot(t *testing.T) {
	orch, cs := newReadyOrchestrator(t)
	if _, err := orch.Start(context.Background(), "shst", k8s.WorkloadSpec{Type: session.WorkloadTypeShell}); err != nil {
		t.Fatalf("start: %v", err)
	}
	pod := listPods(t, cs)[0]
	c := pod.Spec.Containers[0]
	var stateDir string
	for _, e := range c.Env {
		if e.Name == "SHELL_STATE_DIR" {
			stateDir = e.Value
		}
	}
	if stateDir != "/session/state" {
		t.Fatalf("SHELL_STATE_DIR=%q, want /session/state", stateDir)
	}
	var mountVolume string
	for _, m := range c.VolumeMounts {
		if m.MountPath == "/session" {
			mountVolume = m.Name
		}
	}
	if mountVolume == "" {
		t.Fatalf("no volume mounted at /session (mounts=%+v)", c.VolumeMounts)
	}
	if !strings.HasPrefix(stateDir, "/session/") {
		t.Fatalf("state root %q is not a child of the /session mount", stateDir)
	}
	var emptyDir bool
	for _, v := range pod.Spec.Volumes {
		if v.Name == mountVolume && v.EmptyDir != nil {
			emptyDir = true
		}
	}
	if !emptyDir {
		t.Fatalf("volume %q mounted at /session is not an EmptyDir (volumes=%+v)", mountVolume, pod.Spec.Volumes)
	}
	sc := c.SecurityContext
	if sc == nil || sc.RunAsNonRoot == nil || !*sc.RunAsNonRoot ||
		sc.RunAsUser == nil || *sc.RunAsUser != k8s.ShellUserID ||
		sc.AllowPrivilegeEscalation == nil || *sc.AllowPrivilegeEscalation ||
		(sc.Privileged != nil && *sc.Privileged) ||
		sc.Capabilities == nil || len(sc.Capabilities.Drop) != 1 || sc.Capabilities.Drop[0] != "ALL" ||
		len(sc.Capabilities.Add) != 0 ||
		sc.SeccompProfile == nil || sc.SeccompProfile.Type != corev1.SeccompProfileTypeRuntimeDefault {
		t.Fatalf("shell container securityContext=%+v, want non-root uid %d, no escalation, drop ALL, RuntimeDefault seccomp",
			sc, k8s.ShellUserID)
	}
	if psc := pod.Spec.SecurityContext; psc == nil || psc.FSGroup == nil || *psc.FSGroup != k8s.ShellUserID {
		t.Fatalf("shell pod securityContext=%+v, want fsGroup %d", psc, k8s.ShellUserID)
	}
}

func TestClientOrchestrator_StartRecordsPodIP(t *testing.T) {
	orch, _ := newReadyOrchestrator(t)
	started, err := orch.Start(context.Background(), "d1c3", k8s.WorkloadSpec{Type: session.WorkloadTypeShell})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	ref := started.Workload
	if ref.IP != testPodIP {
		t.Fatalf("ref.IP=%q want %q (pod IP recorded at Ready)", ref.IP, testPodIP)
	}
}

func TestClientOrchestrator_ReachOpensAttachStream(t *testing.T) {
	upgraded := make(chan struct{}, 1)
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/attach" {
			http.NotFound(w, r)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		upgraded <- struct{}{}
		defer conn.Close()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return // peer closed — Reach hangs up right after opening
			}
		}
	}))
	defer srv.Close()

	host, portStr, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split httptest addr: %v", err)
	}
	port, _ := strconv.Atoi(portStr)

	orch, _ := newReadyOrchestrator(t, k8s.WithAgentPort(port))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := orch.Reach(ctx, k8s.PodRef{Name: "sess-ok", IP: host}); err != nil {
		t.Fatalf("reach against live agent: %v", err)
	}
	select {
	case <-upgraded:
	default:
		t.Fatal("agent never saw the attach stream open")
	}

	dead, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve dead port: %v", err)
	}
	deadPort := dead.Addr().(*net.TCPAddr).Port
	dead.Close()
	orchDead, _ := newReadyOrchestrator(t, k8s.WithAgentPort(deadPort))
	if err := orchDead.Reach(ctx, k8s.PodRef{Name: "sess-dead", IP: "127.0.0.1"}); err == nil {
		t.Fatal("reach against dead endpoint succeeded; want error (AC-D1 gate)")
	}

	// A ref rebuilt from stored state can lack an IP.
	if err := orch.Reach(ctx, k8s.PodRef{Name: "sess-noip"}); err == nil {
		t.Fatal("reach without pod IP succeeded; want error")
	}
}

func TestClientOrchestrator_StopDeletesPodIdempotently(t *testing.T) {
	orch, cs := newReadyOrchestrator(t)
	started, err := orch.Start(context.Background(), "ee05", k8s.WorkloadSpec{Type: session.WorkloadTypeShell})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	ref := started.Workload
	if n := len(listPods(t, cs)); n != 1 {
		t.Fatalf("expected 1 pod after start, got %d", n)
	}
	if err := orch.Stop(context.Background(), ref); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if n := len(listPods(t, cs)); n != 0 {
		t.Fatalf("expected 0 pods after stop, got %d", n)
	}
	if err := orch.Stop(context.Background(), ref); err != nil {
		t.Fatalf("stop (idempotent) returned error: %v", err)
	}
}

func TestClientOrchestrator_TranscriptReceiver(t *testing.T) {
	for _, kind := range []session.WorkloadType{session.WorkloadTypeShell, session.WorkloadTypeClaudeCode, session.WorkloadTypeMiniMaxCode, session.WorkloadTypeCodexManager, session.WorkloadTypeCodexTask} {
		t.Run(string(kind), func(t *testing.T) {
			orch, cs := newMiniMaxOrchestrator(t, k8s.WithWorkloadImage(session.WorkloadTypeCodexManager, codexImage), k8s.WithWorkloadImage(session.WorkloadTypeCodexTask, codexImage))
			spec := k8s.WorkloadSpec{Type: kind}
			if kind.IsCodex() {
				slot := 0
				spec.AuthSlot = &slot
			}
			if _, err := orch.Start(context.Background(), "transcript1", spec); err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, pod := range listPods(t, cs) {
				for _, c := range pod.Spec.Containers {
					for _, e := range c.Env {
						if e.Name != "SESSION_TRANSCRIPT_LOKI_URL" {
							continue
						}
						count++
						if c.Name != k8s.ContainerName || e.ValueFrom == nil || e.ValueFrom.ConfigMapKeyRef == nil {
							t.Fatalf("unexpected receiver on %s", c.Name)
						}
						ref := e.ValueFrom.ConfigMapKeyRef
						if ref.Name != "session-transcripts" || ref.Key != "loki-push-url" || ref.Optional == nil || !*ref.Optional {
							t.Fatalf("bad receiver reference: %+v", ref)
						}
					}
				}
			}
			want := 1
			if kind == session.WorkloadTypeShell {
				want = 0
			}
			if count != want {
				t.Errorf("receiver count %d, want %d", count, want)
			}
		})
	}
}
