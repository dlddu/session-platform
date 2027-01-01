// The real, client-go backed PodOrchestrator (port and stub: orchestrator.go).
package k8s

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

const (
	// LabelSessionID ties a data plane pod 1:1 to its session (AC-A2).
	LabelSessionID = "session-id"
	// LabelWorkloadType records which workload type the pod runs (AC-E1), so
	// the type a session was created with is observable on the cluster object
	// and not only in control plane state.
	LabelWorkloadType = "session-platform.dev/workload-type"
	// LabelPodRole separates a session's workload pod from the session-scoped
	// auxiliary pods that serve it (AC-A2's auxiliary-pod clause, AC-F4). Every
	// pod carries the session id, so a selector that keyed off LabelSessionID
	// alone would count a helper pod as a second workload pod for the session;
	// this label is what lets such a selector stay narrow.
	LabelPodRole = "session-platform.dev/pod-role"
	// PodRoleWorkload marks the pod running the session's workload.
	PodRoleWorkload = "workload"
	// PodRoleHelper marks a session-scoped auxiliary pod (AC-F4).
	PodRoleHelper = "helper"
	// labelManagedBy marks the pods this control plane owns so a stray selector
	// never reclaims something it did not create.
	labelManagedBy = "app.kubernetes.io/managed-by"
	managedByValue = "control-plane"

	// AnnotationRestoreArchive marks a pod the orchestrator provisions as a
	// *restore target* of any workload type and records the filesystem archive
	// its agent unpacks (RestoreInto, AC-B2, AC-E5).
	AnnotationRestoreArchive = "session-platform.dev/restore-archive"

	defaultClaudeCredentialsSecret = "claude-code-credentials"
	defaultClaudeConfigConfigMap   = "claude-code-config"
	// ContainerName is the workload container in each data plane pod.
	ContainerName = "session"
	// DataPlaneServiceAccountName is the dedicated identity mounted into every
	// fresh and restored session pod (AC-E6).
	DataPlaneServiceAccountName = "data-plane"

	// defaultDataPlaneImage is the in-code fallback when no DATA_PLANE_IMAGE
	// is injected. It cannot pass the shell readiness probe (no session agent
	// inside), so real deployments MUST inject the published data plane agent
	// image (data-plane/Dockerfile) — deploy/base/deployment.yaml and the e2e overlay
	// both do.
	defaultDataPlaneImage = "alpine:3.20"

	// shellEnvVar propagates the session shell override into the pod; the
	// agent's entrypoint launches ${DATA_PLANE_SHELL:-/bin/bash} (AC-D1).
	shellEnvVar = "DATA_PLANE_SHELL"

	// workloadEnvVar tells the pod which workload type it is running (AC-E1).
	workloadEnvVar = "DATA_PLANE_WORKLOAD"

	// Claude Code runtime configuration (AC-E6).
	ClaudeCodeModelEnvVar = "CLAUDE_CODE_MODEL"
	// ClaudeCodeEffortEnvVar carries a claude-code session's reasoning effort;
	// absent when the session names none (AC-E8).
	ClaudeCodeEffortEnvVar   = "CLAUDE_CODE_EFFORT"
	K3SMCPTokenEnvVar        = "K3S_MCP_TOKEN"
	claudeCodeStateDirEnvVar = "CLAUDE_CODE_STATE_DIR"
	workloadStateVolumePath  = "/session"
	// The state root must be a child of the volume mount, not the mount point
	// itself: archive restore atomically renames this directory into place, and
	// Linux rejects renaming an active mount point with EBUSY.
	workloadStateDir          = workloadStateVolumePath + "/state"
	claudeCodeStateVolumeName = "claude-state"
	// A shell's archived state root shares the same volume layout and the same
	// child-of-the-mount rule; its home directory is $SHELL_STATE_DIR/home.
	// Keep in sync with data-plane/cmd/agent.
	shellStateDirEnvVar            = "SHELL_STATE_DIR"
	shellStateVolumeName           = "shell-state"
	AnthropicBaseURLEnvVar         = "ANTHROPIC_BASE_URL"
	AnthropicAuthTokenEnvVar       = "ANTHROPIC_AUTH_TOKEN"
	ClaudeCodeAuthTokenSecretKey   = "auth-token"
	ClaudeCodeK3SMCPTokenSecretKey = "k3s-mcp-token"
	// ClaudeCodeOAuthTokenSecretKey holds the long-lived Claude subscription
	// token `claude setup-token` prints; a subscription-mode pod gets it as
	// ClaudeCodeOAuthTokenEnvVar (AC-E7). Keep in sync with data-plane/cmd/agent.
	ClaudeCodeOAuthTokenSecretKey = "oauth-token"
	ClaudeCodeOAuthTokenEnvVar    = "CLAUDE_CODE_OAUTH_TOKEN"
	// A subscription-mode session's telemetry goes to Grafana Cloud's OTLP
	// gateway like codex-manager's: the type ConfigMap's optional
	// otel-endpoint and otel-username and the type Secret's optional
	// otel-token (the Codex* keys). Only subscription mode, whose CLI container
	// already holds the OAuth token; the gateway mode keeps every credential
	// in the proxy sidecar. Keep in sync with data-plane/cmd/agent
	// (claudeOTel*Env).
	ClaudeCodeOTelEndpointEnvVar = "CLAUDE_CODE_OTEL_ENDPOINT"
	ClaudeCodeOTelUsernameEnvVar = "CLAUDE_CODE_OTEL_USERNAME"
	ClaudeCodeOTelTokenEnvVar    = "CLAUDE_CODE_OTEL_TOKEN"
	ClaudeCodeModelConfigKey     = "model"
	// ClaudeCodeSubscriptionModelConfigKey is platform-default's model for a
	// claude-code session in subscription mode (AC-E7).
	ClaudeCodeSubscriptionModelConfigKey = "subscription-model"
	ClaudeCodeBaseURLConfigKey           = "base-url"
	// AnthropicCACertEnvVar carries an optional PEM bundle the credential proxy
	// must trust *in addition to* the system roots, for a deployment whose
	// provider `base-url` is a private gateway issued by a CA no public store
	// knows. Like the two bootstrap URLs below it is an address-class setting
	// rather than a credential — a CA certificate is public by construction.
	// The kind e2e SUT is the first such deployment (docs/test/e2e.md
	// 「e2e 충실도 허용목록」의 `CLAUDE-PROVIDER`).
	// Keep in sync with data-plane/cmd/agent (providerCACertEnv).
	AnthropicCACertEnvVar     = "ANTHROPIC_CA_CERT"
	ClaudeCodeCACertConfigKey = "ca-cert"

	// The K3s MCP proxy's two endpoints, as optional keys: absent, the proxy
	// keeps its built-in defaults, so deploy/base/ needs no change.
	K3SMCPURLEnvVar                         = "K3S_MCP_URL"
	ClaudeCodeK3SMCPURLConfigKey            = "k3s-mcp-url"
	ClaudeCodePluginMarketplaceURLConfigKey = "plugin-marketplace-url"
	// ClaudeCodePluginsEnvVar carries a session's own plugin selection
	// (AC-L1), comma-separated, and is set only when the session chose one.
	// Keep in sync with data-plane/cmd/agent (claudePluginsEnv).
	ClaudeCodePluginsEnvVar = "CLAUDE_CODE_PLUGINS"
	// ClaudeCredentialsContainerName identifies the isolated Secret holder.
	ClaudeCredentialsContainerName = "claude-credentials"
	// ClaudeCredentialProxyURL is the loopback-only endpoint visible to the
	// Claude CLI in the pod's shared network namespace.
	ClaudeCredentialProxyURL = "http://127.0.0.1:8091"

	credentialProxyWorkload         = "credential-proxy"
	credentialProxyListenAddr       = "127.0.0.1:8091"
	credentialProxyPort             = 8091
	credentialProxyPlaceholderToken = "session-platform-proxy"
	agentAddrEnvVar                 = "DATA_PLANE_AGENT_ADDR"

	// Approval-gate runtime configuration (docs/prd/approval-gate.md AC-F4/AC-F6).
	// SessionMCPServiceAccountName is the helper pod's identity — see
	// deploy/base/session-mcp-serviceaccount.yaml for why it exists.
	SessionMCPServiceAccountName = "session-mcp"
	// SessionMCPContainerName is the helper pod container that exposes the
	// session's external tools behind the approval gate (AC-F3).
	SessionMCPContainerName = "session-mcp"
	// HelperCredentialProxyContainerName is the helper pod's provider proxy
	// (AC-F6; contract AC-E6 — see credentialProxyContainer).
	HelperCredentialProxyContainerName = "credential-proxy"
	sessionMCPWorkload                 = "mcp"
	// SessionMCPPort is where the helper pod's MCP container serves the session
	// MCP endpoint and its readiness probe.
	SessionMCPPort     = 8092
	sessionMCPPortName = "mcp"
	// SessionMCPURLEnvVar tells the workload pod's agent where its session MCP
	// is (AC-F6).
	SessionMCPURLEnvVar = "SESSION_MCP_URL"
	// helperProxyListenAddr binds the helper pod's proxy to the pod network
	// rather than loopback (AC-F6). What keeps that reachable-from-anywhere bind
	// safe is AC-F2's ingress policy in network_policy.go — and only where the
	// CNI enforces NetworkPolicy (docs/doc-tracker.md).
	helperProxyListenAddr = "0.0.0.0:8091"
	// CredentialProxyPlacementEnvVar tells a credential-proxy container which of
	// its two sanctioned placements it is in, so the data plane can open the
	// pod-network bind for the helper without opening it for the sidecar too.
	// Keep the values in sync with data-plane/cmd/agent (proxyPlacementEnv).
	CredentialProxyPlacementEnvVar = "DATA_PLANE_PROXY_PLACEMENT"
	proxyPlacementSidecar          = "sidecar"
	proxyPlacementHelper           = "helper"
	// The gateway address and caller token (AC-F6) — see helperPodSpec for
	// where they are projected. Keep in sync with data-plane/cmd/agent
	// (approvalGatewayURLEnv, approvalGatewayTokenFileEnv).
	ApprovalGatewayURLEnvVar       = "APPROVAL_GATEWAY_URL"
	ApprovalGatewayTokenFileEnvVar = "APPROVAL_GATEWAY_TOKEN_FILE"
	// ApprovalGatewayTokenAudience must equal PocketAide's K8S_TOKEN_AUDIENCE.
	// A token for the default (apiserver) audience is never sent instead: the
	// receiver could replay it against the apiserver as this pod.
	ApprovalGatewayTokenAudience  = "pocket-aide"
	approvalGatewayTokenVolume    = "approval-gateway-token"
	approvalGatewayTokenDir       = "/var/run/secrets/pocket-aide"
	approvalGatewayTokenPath      = "token"
	approvalGatewayTokenExpirySec = int64(3600)
	// SessionMCPScratchDir is the session MCP container's own writable path; see helperPodSpec.
	SessionMCPScratchDir    = "/tmp"
	sessionMCPScratchVolume = "session-mcp-tmp"
	// RoleSessionEnvVar marks a role session's workload container (AC-R1).
	// Keep in sync with data-plane/cmd/agent (roleSessionEnv).
	RoleSessionEnvVar = "ROLE_SESSION"
	// SessionIDEnvVar tells the MCP container which session it serves — the
	// session half of AC-F3's external identifier.
	// Keep in sync with data-plane/cmd/agent (sessionIDEnv).
	SessionIDEnvVar = "SESSION_ID"

	// restoreModeEnvVar tells a restore-target agent to wait for POST /restore
	// instead of starting a fresh workload (AC-D4, AC-E5).
	// Keep in sync with data-plane/cmd/agent (restoreModeEnv).
	restoreModeEnvVar = "DATA_PLANE_RESTORE_MODE"

	// AgentPort is where the session agent serves /attach and /healthz. Keep
	// in sync with data-plane/cmd/agent (defaultAddr).
	AgentPort     = 8090
	agentPortName = "agent"
	// agentHealthzPath backs the pod readiness probe, so pod Ready implies a
	// live workload agent (AC-D1/E1).
	agentHealthzPath = "/healthz"
	// agentAttachPath is the readiness stream Reach opens and closes.
	agentAttachPath = "/attach"

	// serviceAccountNamespaceFile is where the kubelet mounts the pod's own
	// namespace when running in-cluster.
	serviceAccountNamespaceFile = "/var/run/secrets/kubernetes.io/serviceaccount/namespace"

	defaultPollInterval = 2 * time.Second
	// defaultReadyTimeout covers a pod that first waits for the cluster
	// autoscaler to add a node, then pulls the data plane image on it. Two
	// minutes was not enough for that (2026-11-11: scale-up ~70s + image
	// pull 48s timed a claude-code session out).
	defaultReadyTimeout = 5 * time.Minute
)

// ClientOrchestrator is the real PodOrchestrator: it provisions and reclaims a
// dedicated data plane pod per session through client-go, and dials the pod's
// session agent to prove the shell is reachable (AC-D1).
type ClientOrchestrator struct {
	client                   kubernetes.Interface
	namespace                string
	image                    string
	claudeCredentialsSecret  string // platform Secret referenced by claude-code pods
	claudeConfigConfigMap    string // its non-credential counterpart
	approvalGatewayURL       string // PocketAide base URL handed to gated helper pods
	repoAccessURL            string // control plane URL for the helper's repo access calls (repo_access.go)
	dropURL                  string // drop's in-cluster URL for the helper's drop_* tools (drop.go)
	miniMaxCredentialsSecret string
	miniMaxConfigConfigMap   string
	codexCredentialsSecret   string
	codexConfigConfigMap     string
	codexTask                codexProfile
	claudeAuthMode           ClaudeCodeAuthMode
	// AC-F5's per-session shared claim — see shared_volume.go.
	sharedVolumeStorageClass string
	sharedVolumeSize         resource.Quantity
	workloadImages           map[session.WorkloadType]string
	shell                    string // DATA_PLANE_SHELL override injected into pods ("" = agent default)
	agentPort                int
	pollInterval             time.Duration
	readyTimeout             time.Duration
	autoArchiveBase          AutoArchiveBase
	autoArchiveTypes         map[session.WorkloadType]bool
	// Placement of a workload pod whose memory tier is above 1 — see
	// WithHighMemoryPlacement.
	highMemoryNodeSelector map[string]string
	highMemoryTolerations  []corev1.Toleration
}

var _ PodOrchestrator = (*ClientOrchestrator)(nil)

// Option customises a ClientOrchestrator.
type Option func(*ClientOrchestrator)

// WithImage overrides the data plane pod image (default: defaultDataPlaneImage).
func WithImage(image string) Option {
	return func(o *ClientOrchestrator) {
		if image != "" {
			o.image = image
		}
	}
}

// WithWorkloadImage overrides the data plane image for one workload type
// (AC-E1). An empty image leaves the type unconfigured — see imageFor.
func WithWorkloadImage(workload session.WorkloadType, image string) Option {
	return func(o *ClientOrchestrator) {
		if image == "" {
			return
		}
		if o.workloadImages == nil {
			o.workloadImages = map[session.WorkloadType]string{}
		}
		o.workloadImages[workload] = image
	}
}

// WithClaudeCredentialsSecret selects the platform-managed Secret claude-code
// pods project their keys from (AC-E6).
func WithClaudeCredentialsSecret(name string) Option {
	return func(o *ClientOrchestrator) {
		if strings.TrimSpace(name) != "" {
			o.claudeCredentialsSecret = strings.TrimSpace(name)
		}
	}
}

// WithClaudeConfigConfigMap selects the platform-managed ConfigMap claude-code
// pods project their non-credential keys from (AC-E6).
func WithClaudeConfigConfigMap(name string) Option {
	return func(o *ClientOrchestrator) {
		if name = strings.TrimSpace(name); name != "" {
			o.claudeConfigConfigMap = name
		}
	}
}

// WithApprovalGatewayURL sets the approval gateway the session MCP container
// asks (AC-F3). Left empty, helper pods start without a gate and the session
// MCP offers no tools.
func WithApprovalGatewayURL(url string) Option {
	return func(o *ClientOrchestrator) {
		o.approvalGatewayURL = strings.TrimSpace(url)
	}
}

// WithShell overrides the interactive shell the session agent launches
// (AC-D1); empty keeps the agent's default (/bin/bash).
func WithShell(shell string) Option {
	return func(o *ClientOrchestrator) {
		if shell != "" {
			o.shell = shell
		}
	}
}

// WithAgentPort overrides the session agent port (default 8090).
func WithAgentPort(port int) Option {
	return func(o *ClientOrchestrator) {
		if port > 0 {
			o.agentPort = port
		}
	}
}

// WithReadiness tunes how Start waits for a pod to report Ready.
func WithReadiness(pollInterval, timeout time.Duration) Option {
	return func(o *ClientOrchestrator) {
		if pollInterval > 0 {
			o.pollInterval = pollInterval
		}
		if timeout > 0 {
			o.readyTimeout = timeout
		}
	}
}

// NewClientOrchestrator builds a real orchestrator from an injected client and
// namespace (see BuildClient).
func NewClientOrchestrator(client kubernetes.Interface, namespace string, opts ...Option) *ClientOrchestrator {
	o := &ClientOrchestrator{
		client:                   client,
		namespace:                namespace,
		image:                    defaultDataPlaneImage,
		agentPort:                AgentPort,
		claudeCredentialsSecret:  defaultClaudeCredentialsSecret,
		claudeConfigConfigMap:    defaultClaudeConfigConfigMap,
		miniMaxCredentialsSecret: defaultMiniMaxCredentialsSecret,
		miniMaxConfigConfigMap:   defaultMiniMaxConfigConfigMap,
		codexCredentialsSecret:   defaultCodexCredentialsSecret,
		codexConfigConfigMap:     defaultCodexConfigConfigMap,
		codexTask: codexProfile{
			credentialsSecret: defaultCodexTaskCredentialsSecret,
			configConfigMap:   defaultCodexTaskConfigConfigMap,
		},
		claudeAuthMode:   ClaudeCodeAuthGateway,
		sharedVolumeSize: resource.MustParse(defaultSharedVolumeSize),
		pollInterval:     defaultPollInterval,
		readyTimeout:     defaultReadyTimeout,
	}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// BuildClient builds a Kubernetes client and resolves the namespace the control
// plane operates in.
//
// Namespace resolution prefers the pod's own service account namespace, because
// the deferred kubeconfig loader does NOT read it in-cluster, and falls back to
// the kubeconfig context for local runs.
func BuildClient() (kubernetes.Interface, string, error) {
	cc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		clientcmd.NewDefaultClientConfigLoadingRules(), &clientcmd.ConfigOverrides{})
	cfg, err := cc.ClientConfig()
	if err != nil {
		return nil, "", err
	}
	ns := namespaceFromServiceAccount()
	if ns == "" {
		if ns, _, err = cc.Namespace(); err != nil {
			return nil, "", err
		}
	}
	client, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, "", fmt.Errorf("build kubernetes client: %w", err)
	}
	return client, ns, nil
}

// namespaceFromServiceAccount reads the pod's own namespace from the mounted
// service account file, returning "" when absent (i.e. not running in-cluster).
func namespaceFromServiceAccount() string {
	b, err := os.ReadFile(serviceAccountNamespaceFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// Namespace reports the namespace this orchestrator provisions pods in.
func (o *ClientOrchestrator) Namespace() string { return o.namespace }

// Start provisions the session's fresh pod set (AC-A1/A2, AC-F4).
func (o *ClientOrchestrator) Start(ctx context.Context, sessionID string, workload WorkloadSpec) (SessionPods, error) {
	return o.startSet(ctx, sessionID, "", workload)
}

// startSet provisions a session's whole pod set, fresh or restore-target
// (see buildPod). Auxiliary pods come up *first* because the workload pod is configured
// with their addresses: AC-F4 states the restored workload pod is injected with
// the helper pod created for that restore, which is only knowable once it is
// Ready and has an IP. If the workload pod then fails, the auxiliary pods are
// reclaimed with it rather than left behind (AC-A3 hygiene) — and AC-F2's
// network policies go with them, because the helper pod owns them.
func (o *ClientOrchestrator) startSet(ctx context.Context, sessionID, checkpointRef string, workload WorkloadSpec) (SessionPods, error) {
	workloadType, err := session.NormalizeWorkloadType(workload.Type)
	if err != nil {
		return SessionPods{}, err
	}
	// Validate the plugin selection before any pod exists: the helper pod below
	// carries it too, and must not be provisioned for a request buildPod would
	// refuse (AC-L1).
	if workload.Plugins, err = session.NormalizePlugins(workloadType, workload.Plugins); err != nil {
		return SessionPods{}, err
	}
	suffix := ""
	if checkpointRef != "" {
		if suffix, err = restoreSuffix(); err != nil {
			return SessionPods{}, err
		}
	}

	var auxiliary []PodRef
	var helper helperEndpoints
	if workloadType.HasApprovalGate() {
		spec, err := o.helperPodSpec(sessionID, suffix, workloadType, workload.Plugins)
		if err != nil {
			return SessionPods{}, err
		}
		ref, err := o.provision(ctx, spec, func(created *corev1.Pod) error {
			if err := o.applySharedVolumeClaim(ctx, sessionID, created); err != nil {
				return err
			}
			return o.applySessionNetworkPolicies(ctx, sessionID, created)
		})
		if err != nil {
			return SessionPods{}, err
		}
		if ref.IP == "" {
			o.cleanup(ref)
			return SessionPods{}, fmt.Errorf("helper pod %s reported Ready without a pod IP", ref.Name)
		}
		auxiliary = append(auxiliary, ref)
		helper = endpointsFor(ref.IP)
	}

	spec, err := o.buildPod(sessionID, checkpointRef, suffix, workload, helper)
	if err != nil {
		o.cleanup(auxiliary...)
		return SessionPods{}, err
	}
	ref, err := o.provision(ctx, spec, nil)
	if err != nil {
		o.cleanup(auxiliary...)
		return SessionPods{}, err
	}
	return SessionPods{Workload: ref, Auxiliary: auxiliary}, nil
}

// helperEndpoints are the in-cluster addresses of a session's helper pod, as
// injected into its workload pod (AC-F6). The zero value means the session has
// no helper pod.
type helperEndpoints struct {
	ProxyURL  string
	MCPURL    string
	K3SMCPURL string
}

func endpointsFor(podIP string) helperEndpoints {
	return helperEndpoints{
		ProxyURL:  "http://" + net.JoinHostPort(podIP, strconv.Itoa(credentialProxyPort)),
		MCPURL:    "http://" + net.JoinHostPort(podIP, strconv.Itoa(SessionMCPPort)),
		K3SMCPURL: "http://" + net.JoinHostPort(podIP, strconv.Itoa(k3sMCPProxyPort)),
	}
}

// provision creates a pod from spec, waits for its workload agent to report
// Ready, and returns its ref with the pod IP recorded.
func (o *ClientOrchestrator) provision(ctx context.Context, spec *corev1.Pod, afterCreate func(created *corev1.Pod) error) (PodRef, error) {
	created, err := o.client.CoreV1().Pods(o.namespace).Create(ctx, spec, metav1.CreateOptions{})
	if err != nil {
		return PodRef{}, fmt.Errorf("create pod %s: %w", spec.Name, err)
	}
	ref := PodRef{Name: created.Name, Namespace: o.namespace}
	// afterCreate runs against the created object — see applySessionNetworkPolicies.
	if afterCreate != nil {
		if err := afterCreate(created); err != nil {
			o.cleanup(ref)
			return PodRef{}, err
		}
	}
	pod, err := o.waitReady(ctx, ref.Name)
	if err != nil {
		o.cleanup(ref)
		return PodRef{}, err
	}
	ref.IP = pod.Status.PodIP
	return ref, nil
}

// Stop reclaims the given pods (AC-A3). A missing pod is treated as already
// reclaimed so the call is idempotent. PodRef.Namespace
// may be empty (the service layer builds refs from the stored pod name only); it
// falls back to the orchestrator's namespace. Deletion stops at the first real
// error so the caller sees it rather than a partially reclaimed session.
func (o *ClientOrchestrator) Stop(ctx context.Context, refs ...PodRef) error {
	for _, ref := range refs {
		if err := o.stopOne(ctx, ref); err != nil {
			return err
		}
	}
	return nil
}

func (o *ClientOrchestrator) stopOne(ctx context.Context, ref PodRef) error {
	ns := ref.Namespace
	if ns == "" {
		ns = o.namespace
	}
	err := o.client.CoreV1().Pods(ns).Delete(ctx, ref.Name, metav1.DeleteOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("delete pod %s/%s: %w", ns, ref.Name, err)
	}
	return nil
}

// RestoreInto provisions the pod set a session archive is restored into
// (AC-B2). Applying the archive bytes is the Checkpointer's job; supplying the
// correctly shaped pods is all the orchestrator owns.
func (o *ClientOrchestrator) RestoreInto(ctx context.Context, sessionID, checkpointRef string, workload WorkloadSpec) (SessionPods, error) {
	return o.startSet(ctx, sessionID, checkpointRef, workload)
}

// imageFor resolves the data plane image for a workload type (AC-E1). The
// default type falls back to the orchestrator's `image` (DATA_PLANE_IMAGE);
// any other type must have been configured with WithWorkloadImage, otherwise
// provisioning fails loudly instead of handing the session a shell pod that
// does not run the workload its type promises.
func (o *ClientOrchestrator) imageFor(workload session.WorkloadType) (string, error) {
	if img, ok := o.workloadImages[workload]; ok {
		return img, nil
	}
	if podProfile(workload).defaultImage {
		return o.image, nil
	}
	return "", fmt.Errorf("no data plane image configured for workload type %q", workload)
}

// buildPod assembles the session's workload pod. checkpointRef == "" yields a
// fresh session pod (no annotation) under the session's deterministic name; a
// non-empty ref yields a restore-target pod named with the provisioning round's
// suffix, which its helper pod shares so a set is recognisable as one round.
func (o *ClientOrchestrator) buildPod(sessionID, checkpointRef, suffix string, workload WorkloadSpec, helper helperEndpoints) (*corev1.Pod, error) {
	workloadType, err := session.NormalizeWorkloadType(workload.Type)
	if err != nil {
		return nil, err
	}
	model, err := session.NormalizeModel(workloadType, workload.Model)
	if err != nil {
		return nil, err
	}
	plugins, err := session.NormalizePlugins(workloadType, workload.Plugins)
	if err != nil {
		return nil, err
	}
	workload.Plugins = plugins
	if workload.ReasoningEffort, err = session.NormalizeReasoningEffort(workloadType, workload.ReasoningEffort); err != nil {
		return nil, err
	}
	image, err := o.imageFor(workloadType)
	if err != nil {
		return nil, err
	}
	tierMemory := TierMemory(workload.MemoryMultiplier)
	// No command override: the data plane image's entrypoint owns starting the
	// selected agent (AC-A1).
	container := corev1.Container{
		Name:            ContainerName,
		Image:           image,
		ImagePullPolicy: pullPolicyForImage(image),
		Ports: []corev1.ContainerPort{{
			Name:          agentPortName,
			ContainerPort: AgentPort,
			Protocol:      corev1.ProtocolTCP,
		}},
		ReadinessProbe: &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{
				HTTPGet: &corev1.HTTPGetAction{
					Path: agentHealthzPath,
					Port: intstr.FromInt32(AgentPort),
				},
			},
			InitialDelaySeconds: 1,
			PeriodSeconds:       2,
		},
		Resources: corev1.ResourceRequirements{
			// Request and limit are the same quantity (TierMemory); CPU stays
			// unset, as it was before memory tiers existed.
			Requests: corev1.ResourceList{corev1.ResourceMemory: tierMemory},
			Limits:   corev1.ResourceList{corev1.ResourceMemory: tierMemory},
		},
	}
	container.Env = append(container.Env, corev1.EnvVar{Name: workloadEnvVar, Value: string(workloadType)})
	var sidecars []corev1.Container
	var volumes []corev1.Volume
	profile := podProfile(workloadType)
	if profile.assemble != nil {
		sidecars, volumes = profile.assemble(o, &container, podInputs{
			sessionID:    sessionID,
			suffix:       suffix,
			image:        image,
			model:        model,
			plugins:      plugins,
			workload:     workload,
			workloadType: workloadType,
			helper:       helper,
		})
	}
	if profile.hardened {
		container.SecurityContext = shellSecurityContext()
	}
	slotVolumes, err := o.attachAuthSlot(&container, workloadType, workload.AuthSlot)
	if err != nil {
		return nil, err
	}
	volumes = append(volumes, slotVolumes...)
	initContainers, err := attachManagerWorkDB(&container, sidecars, workloadType, image,
		o.codexProfileFor(workloadType).configConfigMap, o.agentPort)
	if err != nil {
		return nil, err
	}
	if profile.managerWorkDB {
		container.Env = append(container.Env,
			managerMonitorRunnerEnv(o.codexProfileFor(workloadType).configConfigMap, o.claudeCredentialsSecret)...)
		volumes = append(volumes, o.platformToolsVolumes(&container, sidecars)...)
	}
	if profile.managerWorkDB && workload.AuthSlot != nil && o.repoAccessURL != "" {
		volumes = append(volumes, monitorReclaimVolumes(&container, sidecars, o.repoAccessURL)...)
	}
	name := podName(sessionID)
	var annotations map[string]string
	if checkpointRef != "" {
		if suffix == "" {
			return nil, fmt.Errorf("restore target for session %s has no provisioning suffix", sessionID)
		}
		name = restorePodName(sessionID, suffix)
		annotations = map[string]string{AnnotationRestoreArchive: checkpointRef}
		container.Env = append(container.Env, corev1.EnvVar{Name: restoreModeEnvVar, Value: "1"})
	}
	containers := append([]corev1.Container{container}, sidecars...)
	// Session workloads intentionally receive a Kubernetes identity so they can
	// inspect cluster resources. Its ClusterRoleBinding uses the built-in `view`
	// role rather than a wildcard rule because RBAC cannot subtract Secrets from
	// an otherwise-wildcard grant.
	// A type without a shell has nothing to use one with (AC-J6, codex-manager);
	// codex-task runs at claude-code's level and gets it (AC-M1).
	automountServiceAccountToken := profile.hasShell

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Namespace:   o.namespace,
			Annotations: annotations,
			Labels: map[string]string{
				LabelSessionID:    sessionID,
				LabelWorkloadType: string(workloadType),
				LabelPodRole:      PodRoleWorkload,
				labelManagedBy:    managedByValue,
			},
		},
		Spec: corev1.PodSpec{
			RestartPolicy:                corev1.RestartPolicyAlways,
			ServiceAccountName:           DataPlaneServiceAccountName,
			AutomountServiceAccountToken: &automountServiceAccountToken,
			SecurityContext:              workloadPodSecurityContext(profile.hardened),
			InitContainers:               initContainers,
			Containers:                   containers,
			Volumes:                      volumes,
		},
	}
	o.placeHighMemory(pod, workload.MemoryMultiplier)
	if err := o.applyAutoArchive(pod, workloadType, sessionID, name, AutoArchiveRunPath); err != nil {
		return nil, err
	}
	return pod, nil
}

// helperPodSpec assembles a gated session's helper pod: the session
// MCP that fronts the approval gate (AC-F3) and the provider credential proxy
// AC-F2 moved out of the workload pod (AC-F4/AC-F6).
//
// Unlike the workload pod it gets no apiserver credential — nothing in it needs
// the API server, and the pod holds both of the platform's external secrets.
func (o *ClientOrchestrator) helperPodSpec(sessionID, suffix string, workloadType session.WorkloadType, plugins []string) (*corev1.Pod, error) {
	image, err := o.imageFor(workloadType)
	if err != nil {
		return nil, err
	}
	name := helperPodNameFor(sessionID, suffix)
	automountServiceAccountToken := false

	mcp := corev1.Container{
		Name:            SessionMCPContainerName,
		Image:           image,
		ImagePullPolicy: pullPolicyForImage(image),
		Ports: []corev1.ContainerPort{{
			Name:          sessionMCPPortName,
			ContainerPort: SessionMCPPort,
			Protocol:      corev1.ProtocolTCP,
		}},
		Env: []corev1.EnvVar{
			{Name: workloadEnvVar, Value: sessionMCPWorkload},
			{Name: agentAddrEnvVar, Value: ":" + strconv.Itoa(SessionMCPPort)},
			{Name: SessionIDEnvVar, Value: sessionID},
			// AC-F6: the gateway address and caller token live here and nowhere
			// else.
			{Name: ApprovalGatewayURLEnvVar, Value: o.approvalGatewayURL},
			{Name: ApprovalGatewayTokenFileEnvVar, Value: approvalGatewayTokenDir + "/" + approvalGatewayTokenPath},
		},
		// The root filesystem is read-only, and git_push's scratch repository
		// must live somewhere this container owns — not the shared volume, which
		// the workload pod writes (AC-H6).
		VolumeMounts: []corev1.VolumeMount{
			{Name: approvalGatewayTokenVolume, MountPath: approvalGatewayTokenDir, ReadOnly: true},
			{Name: sessionMCPScratchVolume, MountPath: SessionMCPScratchDir},
		},
		// An exec probe for the same reason the proxy container uses one, plus
		// one specific to this pod: an HTTP probe originates at the kubelet, not
		// at a pod, and AC-F2's ingress policy admits only this session's
		// workload pod. Under a CNI that enforces the policy, an HTTP probe
		// would be the one caller the boundary is designed to reject — and the
		// helper pod would never reach Ready.
		ReadinessProbe: &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{Command: []string{
				"/bin/bash", "-c", "exec 3<>/dev/tcp/127.0.0.1/" + strconv.Itoa(SessionMCPPort),
			}}},
			InitialDelaySeconds: 1,
			PeriodSeconds:       2,
		},
		SecurityContext: hardenedSecurityContext(),
	}
	// AC-F5's shared claim, when configured. Its absence from the proxy container
	// built below is the decision, not an omission.
	helperVolumes := []corev1.Volume{
		approvalGatewayTokenVolumeSource(),
		{Name: sessionMCPScratchVolume, VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}},
	}
	if o.sharedVolumeEnabled() {
		mcp.VolumeMounts = append(mcp.VolumeMounts, sharedVolumeMount())
		mcp.Env = append(mcp.Env, corev1.EnvVar{Name: SharedVolumeDirEnvVar, Value: SharedVolumeMountPath})
		helperVolumes = append(helperVolumes, sharedVolume(sharedClaimName(name)))
	}
	helperVolumes = o.addRepoAccess(&mcp, helperVolumes)
	helperVolumes = o.addDrop(&mcp, helperVolumes)
	proxies, err := o.helperProxyContainers(sessionID, workloadType, image, plugins)
	if err != nil {
		return nil, err
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: o.namespace,
			Labels: map[string]string{
				LabelSessionID:    sessionID,
				LabelWorkloadType: string(workloadType),
				LabelPodRole:      PodRoleHelper,
				labelManagedBy:    managedByValue,
			},
		},
		Spec: corev1.PodSpec{
			RestartPolicy:                corev1.RestartPolicyAlways,
			ServiceAccountName:           SessionMCPServiceAccountName,
			AutomountServiceAccountToken: &automountServiceAccountToken,
			Containers:                   append([]corev1.Container{mcp}, proxies...),
			Volumes:                      append(helperVolumes, helperProxyVolumes(workloadType)...),
		},
	}
	workloadPod := podName(sessionID)
	if suffix != "" {
		workloadPod = restorePodName(sessionID, suffix)
	}
	if err := o.applyAutoArchive(pod, workloadType, sessionID, workloadPod, AutoArchiveHoldPath); err != nil {
		return nil, err
	}
	return pod, nil
}

// approvalGatewayTokenVolumeSource is the only token in the helper pod: the
// pod-wide automount stays off, so no container holds an apiserver token.
func approvalGatewayTokenVolumeSource() corev1.Volume {
	expiry := approvalGatewayTokenExpirySec
	return corev1.Volume{
		Name: approvalGatewayTokenVolume,
		VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{
			Sources: []corev1.VolumeProjection{{
				ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
					Audience:          ApprovalGatewayTokenAudience,
					ExpirationSeconds: &expiry,
					Path:              approvalGatewayTokenPath,
				},
			}},
		}},
	}
}

// claudeCredentialProxy holds provider credentials outside the tool-running
// container (AC-E6).
func (o *ClientOrchestrator) claudeCredentialProxy(image string) corev1.Container {
	return o.credentialProxyContainer(ClaudeCredentialsContainerName, image, credentialProxyListenAddr, proxyPlacementSidecar)
}

// credentialProxyContainer builds the provider proxy in either of its two
// placements. One behaviour contract (AC-E6) for both; only the placement and
// bind address differ (AC-F6).
func (o *ClientOrchestrator) credentialProxyContainer(name, image, listenAddr, placement string) corev1.Container {
	return corev1.Container{
		Name:            name,
		Image:           image,
		ImagePullPolicy: pullPolicyForImage(image),
		Env: []corev1.EnvVar{
			{Name: workloadEnvVar, Value: credentialProxyWorkload},
			{Name: agentAddrEnvVar, Value: listenAddr},
			// Declared rather than inferred from the bind address: the data
			// plane refuses a bind its placement does not sanction, and a
			// missing declaration means the restrictive one.
			{Name: CredentialProxyPlacementEnvVar, Value: placement},
			configMapEnv(AnthropicBaseURLEnvVar, o.claudeConfigConfigMap, ClaudeCodeBaseURLConfigKey),
			secretEnv(AnthropicAuthTokenEnvVar, o.claudeCredentialsSecret, ClaudeCodeAuthTokenSecretKey),
			optionalConfigMapEnv(AnthropicCACertEnvVar, o.claudeConfigConfigMap, ClaudeCodeCACertConfigKey),
		},
		// An exec probe reaches the proxy over loopback from inside its own
		// container, which works for both placements. An HTTP probe would come
		// from the kubelet at the pod IP and would force the loopback-bound
		// sidecar placement onto the cluster network.
		ReadinessProbe: &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{Command: []string{
				"/bin/bash", "-c", "exec 3<>/dev/tcp/127.0.0.1/" + strconv.Itoa(credentialProxyPort),
			}}},
			InitialDelaySeconds: 1,
			PeriodSeconds:       2,
		},
		SecurityContext: hardenedSecurityContext(),
	}
}

// hardenedSecurityContext is the profile the platform's own helper containers
// run under: they execute no user or model code.
func hardenedSecurityContext() *corev1.SecurityContext {
	runAsNonRoot := true
	runAsUser := int64(65532)
	disallowPrivilegeEscalation := false
	readOnlyRootFilesystem := true
	return &corev1.SecurityContext{
		RunAsNonRoot:             &runAsNonRoot,
		RunAsUser:                &runAsUser,
		RunAsGroup:               &runAsUser,
		AllowPrivilegeEscalation: &disallowPrivilegeEscalation,
		ReadOnlyRootFilesystem:   &readOnlyRootFilesystem,
		Capabilities: &corev1.Capabilities{
			Drop: []corev1.Capability{"ALL"},
		},
		SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
	}
}

func secretEnv(envName, secretName, key string) corev1.EnvVar {
	return corev1.EnvVar{
		Name: envName,
		ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: secretName},
			Key:                  key,
		}},
	}
}

func optionalSecretEnv(envName, secretName, key string) corev1.EnvVar {
	env := secretEnv(envName, secretName, key)
	optional := true
	env.ValueFrom.SecretKeyRef.Optional = &optional
	return env
}

func configMapEnv(envName, configMapName, key string) corev1.EnvVar {
	return corev1.EnvVar{
		Name: envName,
		ValueFrom: &corev1.EnvVarSource{ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: configMapName},
			Key:                  key,
		}},
	}
}

func optionalConfigMapEnv(envName, configMapName, key string) corev1.EnvVar {
	env := configMapEnv(envName, configMapName, key)
	optional := true
	env.ValueFrom.ConfigMapKeyRef.Optional = &optional
	return env
}

// podName derives a deterministic, DNS-safe pod name from the session id so the
// session<->pod mapping is 1:1 and recoverable from the id alone (AC-A2).
func podName(sessionID string) string {
	return "sess-" + sessionID
}

// helperPodName derives the deterministic name of a session's helper pod (AC-F4).
func helperPodName(sessionID string) string {
	return podName(sessionID) + "-helper"
}

// helperPodNameFor names the round's helper pod: deterministic for a fresh set,
// suffixed for a restore round. Both pod specs and the shared claim go through
// it, so the workload pod cannot end up naming a claim the helper pod does not.
func helperPodNameFor(sessionID, suffix string) string {
	if suffix != "" {
		return helperRestorePodName(sessionID, suffix)
	}
	return helperPodName(sessionID)
}

// restoreSuffix generates the per-provisioning-round suffix shared by a restore
// target's pods, so a set is recognisable as one round.
//
// Maximum entropy that still keeps the 32-hex session ID in a 63-char DNS label:
// "sess-" + id + "-r" + 24 hex chars = 63.
func restoreSuffix() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate restore pod suffix: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// restorePodName names a restore-target workload pod: the session's
// deterministic name plus that round's suffix. The frozen pod carried the
// deterministic name, and its deletion (snapshot's Stop) is asynchronous — when
// a restore-on-access follows the snapshot immediately, that pod may still be
// Terminating, so reusing the name would race an AlreadyExists on create.
// A unique name removes the race and matches the service contract that restore
// provisions a *new* pod rather than reusing the old name (the session-id
// label, not the name, carries the 1:1 session mapping — AC-A2).
func restorePodName(sessionID, suffix string) string {
	return podName(sessionID) + "-r" + suffix
}

// helperRestorePodName names a restore round's helper pod, sharing the workload
// pod's suffix so the two stay obviously paired.
func helperRestorePodName(sessionID, suffix string) string {
	return podName(sessionID) + "-h" + suffix
}

// pullPolicyForImage mirrors kubelet's own default: a mutable :latest (or
// untagged) reference is pulled Always, so a freshly published data plane agent
// is picked up on the next session instead of the node serving a stale cache of
// the same tag — the exact failure where a new control plane calls /read on an
// old cached agent that never had the route. An immutable reference (a :<sha>
// tag, a digest, or the kind-loaded :dev image) stays IfNotPresent so it is
// used from the node without a registry round-trip.
func pullPolicyForImage(image string) corev1.PullPolicy {
	ref := image
	// Drop any registry host[:port]/repo prefix so a registry port colon is not
	// mistaken for a tag separator.
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		ref = ref[i+1:]
	}
	// A digest pin (name@sha256:...) is immutable.
	if strings.Contains(ref, "@") {
		return corev1.PullIfNotPresent
	}
	tag := ""
	if i := strings.LastIndex(ref, ":"); i >= 0 {
		tag = ref[i+1:]
	}
	if tag == "" || tag == "latest" {
		return corev1.PullAlways
	}
	return corev1.PullIfNotPresent
}

// waitReady polls until the pod reports Ready — returning its final state, so
// callers can record the pod IP — or the readiness timeout elapses.
func (o *ClientOrchestrator) waitReady(ctx context.Context, name string) (*corev1.Pod, error) {
	ctx, cancel := context.WithTimeout(ctx, o.readyTimeout)
	defer cancel()
	ticker := time.NewTicker(o.pollInterval)
	defer ticker.Stop()

	var last string
	for {
		pod, err := o.client.CoreV1().Pods(o.namespace).Get(ctx, name, metav1.GetOptions{})
		switch {
		case err != nil:
			last = err.Error()
		case podReady(pod):
			return pod, nil
		default:
			last = "phase=" + string(pod.Status.Phase)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("pod %s/%s not Ready: %w (last: %s)", o.namespace, name, ctx.Err(), last)
		case <-ticker.C:
		}
	}
}

// Reach proves the control plane can reach the session shell (AC-D1): it opens
// the agent's attach WebSocket stream at the pod IP and closes it immediately.
// The control plane dials over the pod network; it never execs into the pod.
func (o *ClientOrchestrator) Reach(ctx context.Context, ref PodRef) error {
	if ref.IP == "" {
		return fmt.Errorf("reach session pod %s: ref has no pod IP (Reach applies to freshly started pods)", ref.Name)
	}
	url := "ws://" + net.JoinHostPort(ref.IP, strconv.Itoa(o.agentPort)) + agentAttachPath
	conn, resp, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		return fmt.Errorf("open attach stream %s for pod %s: %w", url, ref.Name, err)
	}
	_ = conn.WriteControl(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
	return conn.Close()
}

// Gone reports a pod that is absent or terminally finished. Session pods
// restart in place, so Failed/Succeeded only follows an eviction; an evicted
// pod is kept by the kubelet but never runs again (AC-C5). A pod still
// terminating is not yet gone: the next access sees it absent.
func (o *ClientOrchestrator) Gone(ctx context.Context, ref PodRef) (bool, error) {
	ns := ref.Namespace
	if ns == "" {
		ns = o.namespace
	}
	pod, err := o.client.CoreV1().Pods(ns).Get(ctx, ref.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("get pod %s/%s: %w", ns, ref.Name, err)
	}
	switch pod.Status.Phase {
	case corev1.PodFailed, corev1.PodSucceeded:
		return true, nil
	}
	return false, nil
}

// cleanup best-effort deletes pods that failed to come up (or that a later
// failure in the same provisioning round orphaned), on a fresh context so a
// cancelled parent context doesn't also abort the cleanup.
func (o *ClientOrchestrator) cleanup(refs ...PodRef) {
	if len(refs) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = o.Stop(ctx, refs...)
}

// podReady reports whether the pod is Running with a true Ready condition.
func podReady(pod *corev1.Pod) bool {
	if pod.Status.Phase != corev1.PodRunning {
		return false
	}
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

// shellContainer fills in a shell pod's workload container: the PTY's shell
// and its state directory (AC-D1, AC-D4).
func (o *ClientOrchestrator) shellContainer(container *corev1.Container, in podInputs) ([]corev1.Container, []corev1.Volume) {
	var sidecars []corev1.Container
	var volumes []corev1.Volume
	if o.shell != "" {
		container.Env = append(container.Env, corev1.EnvVar{Name: shellEnvVar, Value: o.shell})
	}
	container.Env = append(container.Env,
		corev1.EnvVar{Name: shellStateDirEnvVar, Value: workloadStateDir})
	container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
		Name: shellStateVolumeName, MountPath: workloadStateVolumePath,
	})
	volumes = append(volumes, corev1.Volume{
		Name:         shellStateVolumeName,
		VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
	})
	return sidecars, volumes
}

// claudeCodeContainer fills in a claude-code pod's workload container and
// returns its credential and K3s MCP sidecars (AC-E6, AC-E7, AC-L1).
func (o *ClientOrchestrator) claudeCodeContainer(container *corev1.Container, in podInputs) ([]corev1.Container, []corev1.Volume) {
	var sidecars []corev1.Container
	var volumes []corev1.Volume
	modelEnv := corev1.EnvVar{Name: ClaudeCodeModelEnvVar, Value: in.model}
	if in.model == session.PlatformDefaultModel {
		// platform-default resolves at pod start from the optional key (AC-E6);
		// a subscription reads its own key, since the gateway's in.model ids are
		// not subscription models (AC-E7).
		key := ClaudeCodeModelConfigKey
		if o.claudeAuthMode == ClaudeCodeAuthSubscription {
			key = ClaudeCodeSubscriptionModelConfigKey
		}
		modelEnv = optionalConfigMapEnv(ClaudeCodeModelEnvVar, o.claudeConfigConfigMap, key)
	}
	// The K3s MCP token stays in the loopback k3s-mcp-proxy sidecar, which
	// also seeds the selected in.plugins; the CLI container gets its address
	// (AC-E6). K3S_MCP_URL is not a credential: the agent reads its path and
	// recognises the K3s server in a plugin by it.
	container.Env = append(container.Env,
		modelEnv,
		optionalConfigMapEnv(K3SMCPURLEnvVar, o.claudeConfigConfigMap, ClaudeCodeK3SMCPURLConfigKey),
		corev1.EnvVar{Name: K3SMCPProxyURLEnvVar, Value: K3SMCPProxyLoopbackURL},
		corev1.EnvVar{Name: claudeCodeStateDirEnvVar, Value: workloadStateDir},
	)
	// Only a session that chose its in.plugins carries the variable; without it
	// the agent enables none (AC-L1).
	if in.plugins != nil {
		container.Env = append(container.Env,
			corev1.EnvVar{Name: ClaudeCodePluginsEnvVar, Value: strings.Join(in.plugins, ",")})
	}
	if in.workload.ReasoningEffort != "" {
		container.Env = append(container.Env, corev1.EnvVar{Name: ClaudeCodeEffortEnvVar, Value: in.workload.ReasoningEffort})
	}
	if in.workload.Role {
		container.Env = append(container.Env, corev1.EnvVar{Name: RoleSessionEnvVar, Value: "1"})
	}
	container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
		Name: claudeCodeStateVolumeName, MountPath: workloadStateVolumePath,
	})
	volumes = append(volumes, corev1.Volume{
		Name:         claudeCodeStateVolumeName,
		VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
	})
	if o.claudeAuthMode == ClaudeCodeAuthSubscription {
		// AC-E7: the CLI reaches the provider itself with the platform's
		// subscription OAuth token, so there is no proxy to point it at and
		// no gateway token to hold.
		container.Env = append(container.Env,
			corev1.EnvVar{Name: ClaudeCodeAuthModeEnvVar, Value: string(ClaudeCodeAuthSubscription)},
			secretEnv(ClaudeCodeOAuthTokenEnvVar, o.claudeCredentialsSecret, ClaudeCodeOAuthTokenSecretKey),
			optionalConfigMapEnv(ClaudeCodeOTelEndpointEnvVar, o.claudeConfigConfigMap, CodexOTelEndpointConfigKey),
			optionalConfigMapEnv(ClaudeCodeOTelUsernameEnvVar, o.claudeConfigConfigMap, CodexOTelUsernameConfigKey),
			optionalSecretEnv(ClaudeCodeOTelTokenEnvVar, o.claudeCredentialsSecret, CodexOTelTokenSecretKey),
			corev1.EnvVar{Name: SessionIDEnvVar, Value: in.sessionID},
		)
	} else {
		container.Env = append(container.Env,
			corev1.EnvVar{Name: AnthropicBaseURLEnvVar, Value: ClaudeCredentialProxyURL},
			corev1.EnvVar{Name: AnthropicAuthTokenEnvVar, Value: credentialProxyPlaceholderToken},
		)
		sidecars = append(sidecars, o.claudeCredentialProxy(in.image))
	}
	sidecars = append(sidecars, o.loopbackK3SMCPProxy(in.sessionID, in.image,
		o.claudeCredentialsSecret, o.claudeConfigConfigMap, strings.Join(in.plugins, ",")))
	volumes = append(volumes, pluginSeedMarketplaceEmptyDir())
	return sidecars, volumes
}

// miniMaxCodeContainer fills in a minimax-code pod's workload container (AC-G2).
func (o *ClientOrchestrator) miniMaxCodeContainer(container *corev1.Container, in podInputs) ([]corev1.Container, []corev1.Volume) {
	return o.miniMaxCodePod(container, in.model, in.helper, helperPodNameFor(in.sessionID, in.suffix))
}

// codexContainer fills in a codex-manager or codex-task pod's workload
// container (AC-J1, AC-M1).
func (o *ClientOrchestrator) codexContainer(container *corev1.Container, in podInputs) ([]corev1.Container, []corev1.Volume) {
	return o.codexPod(container, in.sessionID, in.workload, in.workloadType, in.model, in.image)
}
