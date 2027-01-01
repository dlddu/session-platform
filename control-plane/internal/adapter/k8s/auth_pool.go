package k8s

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// Agent auth pool (docs/prd/agent-auth-pool.md, AC-N1~N5). A pool is a fixed
// row of login slots, each a PVC named like a StatefulSet's volume claim and
// a Lease of the same name whose holder is the one session using it.
const (
	// AuthPoolCodexTask and AuthPoolCodexChat name the pools. claude-code
	// signs in with an OAuth token instead of a slot (AC-E7).
	//
	// The codex-manager pool keeps the name "codex-chat" the type carried
	// before the 2026-11-17 rename: the name is the Lease and PVC name, so
	// renaming it would strand the deployed slot holding the ChatGPT login and
	// the manager work database (AC-N6, AC-J1).
	AuthPoolCodexTask = "codex-task"
	AuthPoolCodexChat = "codex-chat"

	LabelAuthPool       = "session-platform.dev/auth-pool"
	LabelAuthSlot       = "session-platform.dev/auth-slot"
	AnnotationAuthState = "session-platform.dev/auth-state"
	AuthStateSignedIn   = "signed-in"
	AuthStateSignedOut  = "signed-out"

	// AuthSlotVolumeName, AuthSlotMountPath and AuthSlotDirEnvVar are where a
	// session pod sees its slot. Keep in sync with data-plane/cmd/agent.
	AuthSlotVolumeName = "auth-slot"
	AuthSlotMountPath  = "/var/run/session-platform/auth-slot"
	AuthSlotDirEnvVar  = "AGENT_AUTH_SLOT_DIR"

	// DefaultAuthSlotStorageSize holds one login file with room to spare.
	DefaultAuthSlotStorageSize = "16Mi"
	// DefaultCodexChatSlotStorageSize also holds the manager work database
	// (docs/prd/agent-auth-pool.md AC-N6).
	DefaultCodexChatSlotStorageSize = "1Gi"
	// DefaultAuthPoolReclaimGrace outlasts one create or restore, so a lease
	// taken before the session record exists, or while it is still frozen, is
	// never mistaken for a leftover (AC-N2).
	DefaultAuthPoolReclaimGrace = 10 * time.Minute
)

// AuthSlotLeaseName is slot i's Lease name.
func AuthSlotLeaseName(pool string, slot int) string {
	return pool + "-auth-" + strconv.Itoa(slot)
}

// AuthSlotClaimName is slot i's PVC name. Unlike the Lease it carries the
// namespace: a dynamic provisioner may key the volume on the claim name alone
// (the homelab's EFS class maps `/${.PVC.name}` to one shared access point), so
// a preview's slot of the same name would share — and on teardown delete —
// production's login (AC-N1).
func AuthSlotClaimName(namespace, pool string, slot int) string {
	return namespace + "-" + AuthSlotLeaseName(pool, slot)
}

// StaleHolder reports whether a lease holder no longer runs a pod: its session
// record is gone or frozen. The service answers from its store; the pool only
// asks about leases older than the reclaim grace.
type StaleHolder func(ctx context.Context, holder string) (bool, error)

// AuthPool leases login slots to sessions exclusively (AC-N2, AC-N3).
type AuthPool interface {
	// Acquire returns the slot the session holds, leasing a free one first if
	// it holds none. A full pool is session.ErrAuthPoolExhausted.
	Acquire(ctx context.Context, sessionID string, stale StaleHolder) (int, error)
	// Release frees the session's slot, recording whether it holds a login
	// when signedIn is known. Holding no slot is not an error.
	Release(ctx context.Context, sessionID string, signedIn *bool) error
}

// AuthPoolConfig sizes one pool.
type AuthPoolConfig struct {
	Pool         string
	Slots        int
	StorageClass string
	StorageSize  string
	// ReclaimGrace and Now are injectable for tests.
	ReclaimGrace time.Duration
	Now          func() time.Time
}

// LeaseAuthPool is the AuthPool on Lease and PVC objects. Every lease change
// is an Update or Create carrying the read resourceVersion, so two control
// plane paths can never both win the same slot.
type LeaseAuthPool struct {
	client      kubernetes.Interface
	namespace   string
	cfg         AuthPoolConfig
	storageSize resource.Quantity
}

var _ AuthPool = (*LeaseAuthPool)(nil)

// NewLeaseAuthPool validates the pool configuration.
func NewLeaseAuthPool(client kubernetes.Interface, namespace string, cfg AuthPoolConfig) (*LeaseAuthPool, error) {
	if cfg.Pool == "" {
		return nil, errors.New("auth pool needs a name")
	}
	if cfg.Slots < 1 {
		return nil, fmt.Errorf("auth pool %s needs at least one slot", cfg.Pool)
	}
	if cfg.StorageSize == "" {
		cfg.StorageSize = DefaultAuthSlotStorageSize
	}
	size, err := resource.ParseQuantity(cfg.StorageSize)
	if err != nil || size.Sign() <= 0 {
		return nil, fmt.Errorf("auth pool %s storage size %q is not a positive quantity", cfg.Pool, cfg.StorageSize)
	}
	if cfg.ReclaimGrace <= 0 {
		cfg.ReclaimGrace = DefaultAuthPoolReclaimGrace
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &LeaseAuthPool{client: client, namespace: namespace, cfg: cfg, storageSize: size}, nil
}

type slotCandidate struct {
	slot  int
	rank  int
	lease *coordinationv1.Lease // nil: the slot was never leased
}

// acquireAttempts bounds re-listing when a concurrent write moves the held
// lease between our read and our renew.
const acquireAttempts = 5

func (p *LeaseAuthPool) Acquire(ctx context.Context, sessionID string, stale StaleHolder) (int, error) {
	leases, err := p.leases(ctx)
	if err != nil {
		return 0, err
	}
	for attempt := 0; ; attempt++ {
		slot, ok := heldSlot(leases, sessionID)
		if !ok {
			break
		}
		// Reusing a held slot renews it: a lease left behind by a failed
		// release keeps its old renewTime, and a restore reusing it unrenewed
		// would look reclaimable to every other path while it runs (AC-N2).
		renewed, err := p.renew(ctx, leases[slot])
		if err != nil {
			return 0, err
		}
		if renewed {
			return slot, p.ensureClaim(ctx, slot)
		}
		if attempt+1 >= acquireAttempts {
			return 0, fmt.Errorf("renew %s auth slot %d of session %s: lease kept changing", p.cfg.Pool, slot, sessionID)
		}
		if leases, err = p.leases(ctx); err != nil {
			return 0, err
		}
	}
	// A slot that cannot be judged or claimed is skipped, not fatal: one bad
	// lease must not keep a session out of the others. Its error is reported
	// only when nothing else could be claimed.
	var skipped []error
	var candidates []slotCandidate
	for slot := 0; slot < p.cfg.Slots; slot++ {
		lease, ok := leases[slot]
		if !ok {
			// A never-leased slot has never held a login.
			candidates = append(candidates, slotCandidate{slot: slot, rank: 2})
			continue
		}
		free, err := p.free(ctx, lease, stale)
		if err != nil {
			skipped = append(skipped, fmt.Errorf("judge %s: %w", lease.Name, err))
			continue
		}
		if free {
			candidates = append(candidates, slotCandidate{slot: slot, rank: authStateRank(lease), lease: lease})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].rank != candidates[j].rank {
			return candidates[i].rank < candidates[j].rank
		}
		return candidates[i].slot < candidates[j].slot
	})
	for _, c := range candidates {
		won, err := p.claim(ctx, c, sessionID)
		if err != nil {
			skipped = append(skipped, err)
			continue
		}
		if !won {
			continue // another path took it between our list and our write
		}
		if err := p.ensureClaim(ctx, c.slot); err != nil {
			return 0, errors.Join(err, p.Release(context.WithoutCancel(ctx), sessionID, nil))
		}
		if len(skipped) > 0 {
			slog.Warn("auth pool skipped slots it could not judge or claim",
				"pool", p.cfg.Pool, "session", sessionID, "slot", c.slot, "err", errors.Join(skipped...))
		}
		return c.slot, nil
	}
	if len(skipped) > 0 {
		return 0, fmt.Errorf("no %s auth slot could be leased: %w", p.cfg.Pool, errors.Join(skipped...))
	}
	return 0, fmt.Errorf("%w: all %d %s slots are held", session.ErrAuthPoolExhausted, p.cfg.Slots, p.cfg.Pool)
}

// renew CAS-writes a fresh renewTime on the session's own lease. false means
// the lease moved under us and the caller re-reads.
func (p *LeaseAuthPool) renew(ctx context.Context, lease *coordinationv1.Lease) (bool, error) {
	now := metav1.NewMicroTime(p.cfg.Now())
	next := lease.DeepCopy()
	next.Spec.AcquireTime = &now
	next.Spec.RenewTime = &now
	_, err := p.client.CoordinationV1().Leases(p.namespace).Update(ctx, next, metav1.UpdateOptions{})
	if apierrors.IsConflict(err) || apierrors.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("renew %s: %w", lease.Name, err)
	}
	return true, nil
}

// free applies AC-N2: an empty holder is free; a held lease is reclaimable
// only once it is older than the grace and its holder runs no pod.
func (p *LeaseAuthPool) free(ctx context.Context, lease *coordinationv1.Lease, stale StaleHolder) (bool, error) {
	holder := leaseHolder(lease)
	if holder == "" {
		return true, nil
	}
	if stale == nil {
		return false, nil
	}
	renewed := lease.CreationTimestamp.Time
	if lease.Spec.RenewTime != nil {
		renewed = lease.Spec.RenewTime.Time
	}
	if p.cfg.Now().Sub(renewed) < p.cfg.ReclaimGrace {
		return false, nil
	}
	return stale(ctx, holder)
}

func (p *LeaseAuthPool) claim(ctx context.Context, c slotCandidate, sessionID string) (bool, error) {
	now := metav1.NewMicroTime(p.cfg.Now())
	holder := sessionID
	leases := p.client.CoordinationV1().Leases(p.namespace)
	if c.lease == nil {
		_, err := leases.Create(ctx, &coordinationv1.Lease{
			ObjectMeta: metav1.ObjectMeta{
				Name:      AuthSlotLeaseName(p.cfg.Pool, c.slot),
				Namespace: p.namespace,
				Labels:    p.labels(c.slot),
			},
			Spec: coordinationv1.LeaseSpec{HolderIdentity: &holder, AcquireTime: &now, RenewTime: &now},
		}, metav1.CreateOptions{})
		if apierrors.IsAlreadyExists(err) {
			return false, p.foreignLease(ctx, c.slot)
		}
		return err == nil, err
	}
	next := c.lease.DeepCopy()
	next.Spec.HolderIdentity = &holder
	next.Spec.AcquireTime = &now
	next.Spec.RenewTime = &now
	_, err := leases.Update(ctx, next, metav1.UpdateOptions{})
	if apierrors.IsConflict(err) {
		return false, nil
	}
	return err == nil, err
}

// foreignLease tells a lost create race from a lease of the slot's name that
// the pool cannot see: one without its labels is invisible to the list, so
// every create would lose to it forever and the slot would quietly never be
// used. That is reported, not skipped silently.
func (p *LeaseAuthPool) foreignLease(ctx context.Context, slot int) error {
	name := AuthSlotLeaseName(p.cfg.Pool, slot)
	lease, err := p.client.CoordinationV1().Leases(p.namespace).Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read lease %s: %w", name, err)
	}
	if lease.Labels[LabelAuthPool] != p.cfg.Pool || lease.Labels[LabelAuthSlot] != strconv.Itoa(slot) {
		return fmt.Errorf("lease %s exists without the %s auth pool labels; slot %d is unusable until it is relabelled or removed", name, p.cfg.Pool, slot)
	}
	return nil
}

// ensureClaim makes the slot's PVC if it is missing. It is never deleted
// (AC-N1): the login outlives every session that used it.
func (p *LeaseAuthPool) ensureClaim(ctx context.Context, slot int) error {
	claims := p.client.CoreV1().PersistentVolumeClaims(p.namespace)
	name := AuthSlotClaimName(p.namespace, p.cfg.Pool, slot)
	if _, err := claims.Get(ctx, name, metav1.GetOptions{}); err == nil {
		return nil
	} else if !apierrors.IsNotFound(err) {
		return fmt.Errorf("read auth slot claim %s: %w", name, err)
	}
	claim := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: p.namespace, Labels: p.labels(slot)},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceStorage: p.storageSize},
			},
		},
	}
	if p.cfg.StorageClass != "" {
		class := p.cfg.StorageClass
		claim.Spec.StorageClassName = &class
	}
	if _, err := claims.Create(ctx, claim, metav1.CreateOptions{}); err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("create auth slot claim %s: %w", name, err)
	}
	return nil
}

// releaseAttempts bounds the retries when a concurrent write moves the
// lease's resourceVersion between our read and our update.
const releaseAttempts = 5

func (p *LeaseAuthPool) Release(ctx context.Context, sessionID string, signedIn *bool) error {
	leasesAPI := p.client.CoordinationV1().Leases(p.namespace)
	for attempt := 0; attempt < releaseAttempts; attempt++ {
		leases, err := p.leases(ctx)
		if err != nil {
			return err
		}
		slot, ok := heldSlot(leases, sessionID)
		if !ok {
			return nil
		}
		next := leases[slot].DeepCopy()
		next.Spec.HolderIdentity = nil
		now := metav1.NewMicroTime(p.cfg.Now())
		next.Spec.RenewTime = &now
		if signedIn != nil {
			if next.Annotations == nil {
				next.Annotations = map[string]string{}
			}
			next.Annotations[AnnotationAuthState] = AuthStateSignedOut
			if *signedIn {
				next.Annotations[AnnotationAuthState] = AuthStateSignedIn
			}
		}
		_, err = leasesAPI.Update(ctx, next, metav1.UpdateOptions{})
		if apierrors.IsConflict(err) {
			continue
		}
		return err
	}
	return fmt.Errorf("release %s auth slot of session %s: lease kept changing", p.cfg.Pool, sessionID)
}

// leases maps slot index to lease for every lease of this pool.
func (p *LeaseAuthPool) leases(ctx context.Context) (map[int]*coordinationv1.Lease, error) {
	list, err := p.client.CoordinationV1().Leases(p.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: LabelAuthPool + "=" + p.cfg.Pool,
	})
	if err != nil {
		return nil, fmt.Errorf("list %s auth slot leases: %w", p.cfg.Pool, err)
	}
	out := make(map[int]*coordinationv1.Lease, len(list.Items))
	for i := range list.Items {
		lease := &list.Items[i]
		slot, err := strconv.Atoi(lease.Labels[LabelAuthSlot])
		if err != nil || slot < 0 || lease.Name != AuthSlotLeaseName(p.cfg.Pool, slot) {
			continue // not ours to interpret
		}
		out[slot] = lease
	}
	return out, nil
}

func (p *LeaseAuthPool) labels(slot int) map[string]string {
	return map[string]string{
		LabelAuthPool:  p.cfg.Pool,
		LabelAuthSlot:  strconv.Itoa(slot),
		labelManagedBy: managedByValue,
	}
}

// heldSlot finds the session's slot, in or out of range: a pool shrunk under
// a running session still lets that session release it.
func heldSlot(leases map[int]*coordinationv1.Lease, sessionID string) (int, bool) {
	slots := make([]int, 0, len(leases))
	for slot := range leases {
		slots = append(slots, slot)
	}
	sort.Ints(slots)
	for _, slot := range slots {
		if leaseHolder(leases[slot]) == sessionID {
			return slot, true
		}
	}
	return 0, false
}

func leaseHolder(lease *coordinationv1.Lease) string {
	if lease.Spec.HolderIdentity == nil {
		return ""
	}
	return strings.TrimSpace(*lease.Spec.HolderIdentity)
}

// authStateRank orders free slots signed-in, unknown, signed-out (AC-N2).
func authStateRank(lease *coordinationv1.Lease) int {
	switch lease.Annotations[AnnotationAuthState] {
	case AuthStateSignedIn:
		return 0
	case AuthStateSignedOut:
		return 2
	default:
		return 1
	}
}

// ClaudeCodeAuthMode selects claude-code's provider auth (AC-E7).
type ClaudeCodeAuthMode string

const (
	// ClaudeCodeAuthGateway is AC-E6's credential-proxy sidecar, the default.
	ClaudeCodeAuthGateway ClaudeCodeAuthMode = "gateway"
	// ClaudeCodeAuthSubscription signs the CLI in to a Claude subscription
	// with the platform's long-lived OAuth token (`claude setup-token`).
	ClaudeCodeAuthSubscription ClaudeCodeAuthMode = "subscription"

	// ClaudeCodeAuthModeEnvVar tells a subscription-mode agent where its login
	// comes from. Keep in sync with data-plane/cmd/agent.
	ClaudeCodeAuthModeEnvVar = "CLAUDE_CODE_AUTH_MODE"
)

// ParseClaudeCodeAuthMode reads CLAUDE_CODE_AUTH_MODE; empty is gateway.
func ParseClaudeCodeAuthMode(value string) (ClaudeCodeAuthMode, error) {
	switch mode := ClaudeCodeAuthMode(strings.TrimSpace(value)); mode {
	case "", ClaudeCodeAuthGateway:
		return ClaudeCodeAuthGateway, nil
	case ClaudeCodeAuthSubscription:
		return mode, nil
	default:
		return "", fmt.Errorf("unknown claude-code auth mode %q (want gateway or subscription)", value)
	}
}

// WithClaudeCodeAuthMode selects claude-code's provider auth (AC-E7).
func WithClaudeCodeAuthMode(mode ClaudeCodeAuthMode) Option {
	return func(o *ClientOrchestrator) {
		if mode != "" {
			o.claudeAuthMode = mode
		}
	}
}

// AuthPoolFor names the pool a session of this type leases from, if any:
// codex-task and codex-manager (AC-M2, AC-N6; the latter's pool is still named
// "codex-chat"). claude-code takes none in either auth mode — a subscription
// signs in with the platform's OAuth token (AC-E7).
func AuthPoolFor(workload session.WorkloadType) (string, bool) {
	pool := podProfile(workload).authPool
	return pool, pool != ""
}

// The codex-manager slot layout (AC-N6): the slot is split into a login
// directory and a database directory, and each container mounts only its own
// one through a subPath, so the sidecar that serves the database never sees
// the login and the workload container never sees the database file.
const (
	codexChatSlotAuthDir = "auth"
	codexChatSlotDBDir   = "db"
	// slotInitContainerName prepares both directories: a subPath the kubelet
	// creates is root-owned 0750, which the non-root sidecar cannot write.
	slotInitContainerName = "slot-init"
	slotInitMountPath     = "/slot"

	// ManagerWorkDBMountPath and ManagerWorkDBDirEnvVar are where the sidecar sees the
	// database directory. Keep in sync with data-plane/cmd/agent.
	ManagerWorkDBMountPath = "/var/run/session-platform/manager-work-db"
	ManagerWorkDBDirEnvVar = "MANAGER_WORK_DB_DIR"
	// ManagerWorkDBMCPURLEnvVar tells the workload agent to register the
	// sidecar's database MCP. Keep in sync with data-plane/cmd/agent.
	ManagerWorkDBMCPURLEnvVar = "MANAGER_WORK_DB_MCP_URL"
	managerWorkDBMCPPath      = "/manager-work-db/mcp"

	// ManagerMonitorLaneEnvVar turns the manager's second lane on (AC-N11): the
	// monitor that moves the work beside the parent that talks to the person,
	// in the same pod. Keep in sync with data-plane/cmd/agent.
	//
	// It comes from the deployment's codex ConfigMap rather than from the
	// session, for the reason the raw SQL opt-in does: it changes what a
	// manager pod is, and a chat session cannot ask for a second lane of
	// itself. Unset is a manager with one lane — every session created before
	// the pair keeps behaving exactly as it did.
	ManagerMonitorLaneEnvVar = "MANAGER_MONITOR_LANE"
	// CodexManagerMonitorLaneConfigKey is that ConfigMap key.
	CodexManagerMonitorLaneConfigKey = "manager-monitor-lane"
	// ManagerMonitorRunnerEnvVar and the keys below it choose the CLI the
	// monitor lane runs. Codex inherits unset options from the parent. Claude
	// uses its own options and the subscription token. The parent lane is
	// Codex either way. Keep in sync with data-plane/cmd/agent
	// (managerMonitorRunnerEnv and its neighbours).
	ManagerMonitorRunnerEnvVar               = "MANAGER_MONITOR_RUNNER"
	CodexManagerMonitorRunnerConfigKey       = "manager-monitor-runner"
	ManagerMonitorCodexModelEnvVar           = "MANAGER_MONITOR_CODEX_MODEL"
	CodexManagerMonitorCodexModelConfigKey   = "manager-monitor-codex-model"
	ManagerMonitorCodexEffortEnvVar          = "MANAGER_MONITOR_CODEX_EFFORT"
	CodexManagerMonitorCodexEffortConfigKey  = "manager-monitor-codex-effort"
	ManagerMonitorClaudeModelEnvVar          = "MANAGER_MONITOR_CLAUDE_MODEL"
	CodexManagerMonitorClaudeModelConfigKey  = "manager-monitor-claude-model"
	ManagerMonitorClaudeEffortEnvVar         = "MANAGER_MONITOR_CLAUDE_EFFORT"
	CodexManagerMonitorClaudeEffortConfigKey = "manager-monitor-claude-effort"
	ManagerMonitorClaudeOAuthTokenEnvVar     = "MANAGER_MONITOR_CLAUDE_OAUTH_TOKEN"
	// ManagerMonitorStateDirEnvVar is where the monitor lane keeps its own
	// conversation, HOME and managed config. It is on the pod's state volume
	// and deliberately *outside* the archived tree (workloadStateDir): the
	// session's archive is the person's chat, and a second conversation written
	// while a checkpoint is being taken would make that archive inconsistent.
	// The monitor's own record of where it stands is the slot's database.
	ManagerMonitorStateDirEnvVar = "MANAGER_MONITOR_STATE_DIR"
	managerMonitorStateDir       = workloadStateVolumePath + "/state-monitor"

	// ManagerMonitorWriteURLEnvVar is the monitor lane's own write address,
	// given to the sidecar that holds the slot's database (AC-N11). The parent
	// lane hands the person's request to that sidecar, which puts it on this
	// address and returns the receipt the lane issued for it — so the parent
	// does not wait for a turn it did not start. The hop is the one the
	// scheduler already makes (SchedulerAgentURLEnvVar): loopback, inside this
	// pod, onto the lane's own queue.
	//
	// The address is unconditional — it is a fact about this pod's shape, not a
	// decision — and the pair's opt-in travels beside it to decide whether the
	// handover exists at all. That way an unpaired manager's sidecar simply has
	// no second lane to offer, while a paired one that somehow has no address
	// fails to start instead of offering the parent a call that reaches nothing.
	// Keep in sync with data-plane/cmd/agent.
	ManagerMonitorWriteURLEnvVar = "MANAGER_MONITOR_WRITE_URL"
	managerMonitorWritePath      = "/monitor/write"

	// ManagerWorkDBRawSQLEnvVar carries the raw SQL debug opt-in to the sidecar,
	// which refuses any value but `debug`. Keep in sync with
	// data-plane/cmd/agent. It comes from the deployment's codex ConfigMap, not
	// from the session: a chat session cannot ask for raw SQL.
	ManagerWorkDBRawSQLEnvVar = "MANAGER_WORK_DB_RAW_SQL"
	// CodexManagerWorkDBRawSQLConfigKey is that ConfigMap key.
	CodexManagerWorkDBRawSQLConfigKey = "manager-work-db-raw-sql"
)

// CodexChatManagerWorkDBMCPURL is the database MCP on the loopback sidecar.
var CodexChatManagerWorkDBMCPURL = K3SMCPProxyLoopbackURL + managerWorkDBMCPPath

// authSlotSubPath is where the login lives inside a pool's slot: the root
// for the login-only pools, its own directory for codex-manager's.
func authSlotSubPath(pool string) string {
	if pool == AuthPoolCodexChat {
		return codexChatSlotAuthDir
	}
	return ""
}

// attachAuthSlot mounts the session's slot PVC — its login part — into the
// workload container only — never a sidecar — and refuses a pod spec whose
// type needs a slot but was given none, so a misconfigured service cannot
// start a pod that would sign in somewhere the pool does not track (AC-N4,
// AC-N5).
func (o *ClientOrchestrator) attachAuthSlot(container *corev1.Container, workloadType session.WorkloadType, slot *int) ([]corev1.Volume, error) {
	pool, uses := AuthPoolFor(workloadType)
	switch {
	case !uses && slot == nil:
		return nil, nil
	case !uses:
		return nil, fmt.Errorf("workload type %q takes no auth slot", workloadType)
	case slot == nil || *slot < 0:
		return nil, fmt.Errorf("workload type %q needs an auth slot from the %s pool", workloadType, pool)
	}
	container.Env = append(container.Env, corev1.EnvVar{Name: AuthSlotDirEnvVar, Value: AuthSlotMountPath})
	container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
		Name: AuthSlotVolumeName, MountPath: AuthSlotMountPath, SubPath: authSlotSubPath(pool),
	})
	return []corev1.Volume{{
		Name: AuthSlotVolumeName,
		VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
			ClaimName: AuthSlotClaimName(o.namespace, pool, *slot),
		}},
	}}, nil
}

// attachManagerWorkDB gives a codex-manager pod the database part of its slot
// (AC-N6): the slot-init container that prepares both directories, and a
// mount of the database directory in the k3s-mcp-proxy sidecar, which serves
// it as the manager work DB MCP. The directory belongs to the slot, not to the
// session, so the database carries over to whichever chat session holds the
// slot next. The workload container only learns the MCP's address. Other
// types get nothing.
func attachManagerWorkDB(container *corev1.Container, sidecars []corev1.Container, workloadType session.WorkloadType, image, configMap string, agentPort int) ([]corev1.Container, error) {
	if !podProfile(workloadType).managerWorkDB {
		return nil, nil
	}
	proxy := -1
	for i := range sidecars {
		if sidecars[i].Name == K3SMCPProxyContainerName {
			proxy = i
		}
	}
	if proxy < 0 {
		return nil, fmt.Errorf("workload type %q has no %s sidecar to serve its manager work database", workloadType, K3SMCPProxyContainerName)
	}
	sidecars[proxy].VolumeMounts = append(sidecars[proxy].VolumeMounts, corev1.VolumeMount{
		Name: AuthSlotVolumeName, MountPath: ManagerWorkDBMountPath, SubPath: codexChatSlotDBDir,
	})
	sidecars[proxy].Env = append(sidecars[proxy].Env,
		corev1.EnvVar{Name: ManagerWorkDBDirEnvVar, Value: ManagerWorkDBMountPath},
		optionalConfigMapEnv(ManagerWorkDBRawSQLEnvVar, configMap, CodexManagerWorkDBRawSQLConfigKey),
		// The sidecar does not need to be told which lane is calling it — the
		// address a call arrives on says that. What it does need is the lane to
		// notify when a review answer commits, and the same opt-in the workload reads,
		// so the pair cannot be half on (AC-N11).
		optionalConfigMapEnv(ManagerMonitorLaneEnvVar, configMap, CodexManagerMonitorLaneConfigKey),
		managerMonitorWriteEnv(agentPort))
	container.Env = append(container.Env,
		corev1.EnvVar{Name: ManagerWorkDBMCPURLEnvVar, Value: CodexChatManagerWorkDBMCPURL},
		// The pair's opt-in and where its second lane lives (AC-N11). Both go
		// on the workload container, because the lanes are two workloads in it.
		optionalConfigMapEnv(ManagerMonitorLaneEnvVar, configMap, CodexManagerMonitorLaneConfigKey),
		corev1.EnvVar{Name: ManagerMonitorStateDirEnvVar, Value: managerMonitorStateDir})
	return []corev1.Container{slotInitContainer(image)}, nil
}

// managerMonitorRunnerEnv chooses the monitor lane's runner (AC-N11) and hands
// over what the Claude one needs. All of it is optional in the pod spec, so a
// deployment without the keys or the Secret runs the Codex monitor; the agent
// refuses to start a Claude monitor that has no token.
//
// The token goes to the workload container, which is where the lanes run —
// constraint C3's exception for the subscription token, widened to this one
// type. The agent takes it out of its own environment at start and gives it to
// the monitor's runner alone, whose turns have no tool that reads it.
func managerMonitorRunnerEnv(configMap, claudeCredentialsSecret string) []corev1.EnvVar {
	return []corev1.EnvVar{
		optionalConfigMapEnv(ManagerMonitorRunnerEnvVar, configMap, CodexManagerMonitorRunnerConfigKey),
		optionalConfigMapEnv(ManagerMonitorCodexModelEnvVar, configMap, CodexManagerMonitorCodexModelConfigKey),
		optionalConfigMapEnv(ManagerMonitorCodexEffortEnvVar, configMap, CodexManagerMonitorCodexEffortConfigKey),
		optionalConfigMapEnv(ManagerMonitorClaudeModelEnvVar, configMap, CodexManagerMonitorClaudeModelConfigKey),
		optionalConfigMapEnv(ManagerMonitorClaudeEffortEnvVar, configMap, CodexManagerMonitorClaudeEffortConfigKey),
		optionalSecretEnv(ManagerMonitorClaudeOAuthTokenEnvVar, claudeCredentialsSecret, ClaudeCodeOAuthTokenSecretKey),
	}
}

// managerMonitorWriteEnv is the monitor lane's write address on this pod's
// loopback. It is the agent's own port — the lanes share one listener, and the
// lane is a path prefix (AC-N11) — so there is no second port to get wrong.
func managerMonitorWriteEnv(agentPort int) corev1.EnvVar {
	return corev1.EnvVar{
		Name:  ManagerMonitorWriteURLEnvVar,
		Value: "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(agentPort)) + managerMonitorWritePath,
	}
}

// slotInitContainer creates the slot's two directories and hands the
// database one to the sidecar's user. chown fails on a volume that maps every
// client to one owner (an EFS access point), which is also a volume the
// sidecar can already write, so a failed chown is not an error.
func slotInitContainer(image string) corev1.Container {
	root := int64(0)
	runAsNonRoot := false
	allowPrivilegeEscalation := false
	readOnlyRootFilesystem := true
	sidecarUser := strconv.FormatInt(*hardenedSecurityContext().RunAsUser, 10)
	auth := slotInitMountPath + "/" + codexChatSlotAuthDir
	db := slotInitMountPath + "/" + codexChatSlotDBDir
	script := "set -e; mkdir -p " + auth + " " + db + "; chmod 0700 " + auth + "; " +
		"chown " + sidecarUser + ":" + sidecarUser + " " + db + " 2>/dev/null || true; " +
		"chmod 0700 " + db + " 2>/dev/null || true"
	return corev1.Container{
		Name:            slotInitContainerName,
		Image:           image,
		ImagePullPolicy: pullPolicyForImage(image),
		Command:         []string{"/bin/bash", "-c", script},
		VolumeMounts:    []corev1.VolumeMount{{Name: AuthSlotVolumeName, MountPath: slotInitMountPath}},
		SecurityContext: &corev1.SecurityContext{
			RunAsUser:                &root,
			RunAsGroup:               &root,
			RunAsNonRoot:             &runAsNonRoot,
			AllowPrivilegeEscalation: &allowPrivilegeEscalation,
			ReadOnlyRootFilesystem:   &readOnlyRootFilesystem,
			Capabilities: &corev1.Capabilities{
				Drop: []corev1.Capability{"ALL"},
				Add:  []corev1.Capability{"CHOWN", "FOWNER"},
			},
			SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
		},
	}
}
