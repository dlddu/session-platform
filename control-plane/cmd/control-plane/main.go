// Command control-plane is the single entrypoint for the session platform
// control plane: it serves the REST API (/api/v1) and the embedded React SPA
// on one port. Domain logic is delegated to a session.Manager built from the
// k8s pod orchestrator, the ConfigMap/Lease state store, and workload-specific
// snapshot strategies. Disabled strategies fail closed and never reclaim a
// live pod.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/checkpointstore"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/api"
	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	"github.com/dlddu/session-platform/control-plane/internal/static"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := loadConfig()
	if err == nil {
		err = validateMiniMaxSecret(cfg.miniMax, cfg.claudeCredentialsSecret, cfg.claudeConfigConfigMap)
	}
	if err == nil {
		others := map[string]string{
			"CLAUDE_CODE_CREDENTIALS_SECRET":  cfg.claudeCredentialsSecret,
			"CLAUDE_CODE_CONFIG_CONFIGMAP":    cfg.claudeConfigConfigMap,
			"MINIMAX_CODE_CREDENTIALS_SECRET": cfg.miniMax.credentialsSecret,
			"MINIMAX_CODE_CONFIG_CONFIGMAP":   cfg.miniMax.configConfigMap,
		}
		err = validateCodexTaskConfig(cfg.codexTask, map[string]string{
			"CODEX_CREDENTIALS_SECRET": cfg.codex.credentialsSecret,
			"CODEX_CONFIG_CONFIGMAP":   cfg.codex.configConfigMap,
		})
		if err == nil {
			err = validateCodexTaskConfig(cfg.codexTask, others)
		}
		if err == nil {
			err = validateCodexConfig(cfg.codex, others)
		}
	}
	if err != nil {
		logger.Error("invalid runtime configuration", "err", err)
		os.Exit(1)
	}

	// The control plane drives data plane pods AND stores session state via
	// client-go, so it needs a reachable cluster: the in-cluster config as a pod,
	// or the ambient kubeconfig for local development against a kind cluster.
	client, namespace, err := k8s.BuildClient()
	if err != nil {
		logger.Error("k8s: no reachable cluster (in-cluster config or kubeconfig required)", "err", err)
		os.Exit(1)
	}
	logger.Info("starting control plane",
		"addr", cfg.addr,
		"namespace", namespace,
		"shell_archive_enabled", cfg.shellArchiveEnabled,
		"data_plane_image", cfg.dataPlaneImage,
		"data_plane_claude_code_image", cfg.dataPlaneClaudeCodeImage,
		"data_plane_minimax_code_image", cfg.miniMax.image,
		"data_plane_codex_image", cfg.codex.image,
		"data_plane_codex_task_image", cfg.codexTask.image,
		"codex_chat_auth_slots", cfg.codex.pool.slots,
		"codex_task_auth_slots", cfg.codexTask.pool.slots,
		"claude_code_auth_mode", cfg.claudeAuth.mode,
		"tenants", len(cfg.tenancy.tenants.Tenants()),
		"approval_gateway_url", cfg.approvalGatewayURL,
		"data_plane_shell", cfg.dataPlaneShell,
		"claude_code_default_model", cfg.claudeCodeDefaultModel,
		"claude_code_models", len(cfg.claudeCodeModels),
		"repo_access_enabled", cfg.repoAccess.enabled,
		"drop_url", cfg.dropURL,
		"high_memory_node_selector", cfg.highMemoryNodeSelector,
		"high_memory_tolerations", len(cfg.highMemoryTolerations),
	)
	if cfg.dataPlaneImage == "" {
		// The in-code fallback image has no session agent, so session pods will
		// never pass the shell readiness probe (AC-D1). Deployments must inject
		// the published data plane agent image.
		logger.Warn("DATA_PLANE_IMAGE is not set; falling back to a placeholder image that cannot run session shells")
	}

	// The store is built below; pods are only built once it is set.
	var autoArchiveStore *checkpointstore.S3
	orch := k8s.NewClientOrchestrator(client, namespace,
		k8s.WithAutoArchive(func(sessionID, pod string) (string, error) {
			if autoArchiveStore == nil {
				return "", errors.New("automatic archive needs the S3 checkpoint store")
			}
			return autoArchiveStore.AutoArchiveBase(context.Background(), sessionID, pod)
		}, cfg.autoArchiveTypes()...),
		k8s.WithImage(cfg.dataPlaneImage), k8s.WithShell(cfg.dataPlaneShell),
		// Per-type image (AC-E1); empty is a no-op — see the config fields.
		k8s.WithWorkloadImage(session.WorkloadTypeClaudeCode, cfg.dataPlaneClaudeCodeImage),
		k8s.WithWorkloadImage(session.WorkloadTypeMiniMaxCode, cfg.miniMax.image),
		k8s.WithClaudeCredentialsSecret(cfg.claudeCredentialsSecret),
		k8s.WithClaudeConfigConfigMap(cfg.claudeConfigConfigMap),
		k8s.WithMiniMaxCredentialsSecret(cfg.miniMax.credentialsSecret),
		k8s.WithMiniMaxConfigConfigMap(cfg.miniMax.configConfigMap),
		k8s.WithWorkloadImage(session.WorkloadTypeCodexManager, cfg.codex.image),
		k8s.WithCodexCredentialsSecret(cfg.codex.credentialsSecret),
		k8s.WithCodexConfigConfigMap(cfg.codex.configConfigMap),
		k8s.WithWorkloadImage(session.WorkloadTypeCodexTask, cfg.codexTask.image),
		k8s.WithCodexTaskCredentialsSecret(cfg.codexTask.credentialsSecret),
		k8s.WithCodexTaskConfigConfigMap(cfg.codexTask.configConfigMap),
		k8s.WithClaudeCodeAuthMode(cfg.claudeAuth.mode),
		k8s.WithApprovalGatewayURL(cfg.approvalGatewayURL),
		k8s.WithSharedVolume(cfg.sharedVolumeStorageClass, cfg.sharedVolumeSize),
		k8s.WithHighMemoryPlacement(cfg.highMemoryNodeSelector, cfg.highMemoryTolerations),
		k8s.WithRepoAccess(cfg.repoAccess.helperURL(namespace)),
		k8s.WithDropURL(cfg.dropURL))
	store := configmap.NewStore(client, namespace)
	// Shell I/O (write→stdin, read→scrollback delta) AND checkpoint/restore ride
	// the same agent client: it resolves pod name → IP per request and dials the
	// session agent directly (AC-D2/D3, and /checkpoint·/restore for archives).
	agentClient := agent.NewHTTPClient(client, namespace)

	// Snapshot archives may contain workspace and conversation data. They are
	// sent to the configured durable store only behind an explicit mechanism
	// gate per workload type: SHELL_ARCHIVE_ENABLED, CLAUDE_CODE_ARCHIVE_ENABLED
	// and MINIMAX_CODE_ARCHIVE_ENABLED.
	var cstore archive.CheckpointStore
	if cfg.anyArchiveEnabled() {
		cstore, err = buildCheckpointStore(cfg)
		if err != nil {
			logger.Error("checkpoint store misconfigured", "err", err)
			os.Exit(1)
		}
	}

	// 게이트가 꺼진 배포에서 쉘 동결은 이 스텁이 거부한다(pod를 회수하지 않는다).
	var shellCkpt archive.Checkpointer = archive.NewStubCheckpointer(false)
	if cfg.shellArchiveEnabled {
		shellCkpt = archive.NewAgentCheckpointer(agentClient, cstore)
		logger.Info("shell filesystem archive enabled", "store", cfg.checkpointStoreDesc())
	}

	var serviceOpts []service.Option
	if cfg.claudeArchiveEnabled {
		if cfg.dataPlaneClaudeCodeImage == "" {
			logger.Error("CLAUDE_CODE_ARCHIVE_ENABLED needs DATA_PLANE_CLAUDE_CODE_IMAGE")
			os.Exit(1)
		}
		serviceOpts = append(serviceOpts, service.WithWorkloadCheckpointer(
			session.WorkloadTypeClaudeCode,
			archive.NewAgentCheckpointer(agentClient, cstore),
		))
		logger.Info("claude-code filesystem archive enabled", "store", cfg.checkpointStoreDesc())
	}
	miniMaxArchive, err := miniMaxArchiveOption(cfg.miniMax, agentClient, cstore)
	if err != nil {
		logger.Error("minimax-code archive misconfigured", "err", err)
		os.Exit(1)
	}
	if miniMaxArchive != nil {
		serviceOpts = append(serviceOpts, miniMaxArchive)
		logger.Info("minimax-code filesystem archive enabled", "store", cfg.checkpointStoreDesc())
	}
	codexArchive, err := codexArchiveOption(cfg.codex, agentClient, cstore)
	if err != nil {
		logger.Error("codex archive misconfigured", "err", err)
		os.Exit(1)
	}
	if codexArchive != nil {
		serviceOpts = append(serviceOpts, codexArchive)
		logger.Info("codex filesystem archive enabled", "store", cfg.checkpointStoreDesc())
	}
	codexTaskArchive, err := codexTaskArchiveOption(cfg.codexTask, agentClient, cstore)
	if err != nil {
		logger.Error("codex-task archive misconfigured", "err", err)
		os.Exit(1)
	}
	if codexTaskArchive != nil {
		serviceOpts = append(serviceOpts, codexTaskArchive)
		logger.Info("codex-task filesystem archive enabled", "store", cfg.checkpointStoreDesc())
	}
	poolOpts, err := authPoolOptions(cfg, client, namespace)
	if err != nil {
		logger.Error("auth pool misconfigured", "err", err)
		os.Exit(1)
	}
	serviceOpts = append(serviceOpts, poolOpts...)
	if manifests, ok := cstore.(service.SessionManifests); ok {
		serviceOpts = append(serviceOpts, service.WithSessionManifests(manifests))
	}
	if s3store, ok := cstore.(*checkpointstore.S3); ok && len(cfg.autoArchiveTypes()) > 0 {
		autoArchiveStore = s3store
		serviceOpts = append(serviceOpts, service.WithAutoArchives(s3store))
		logger.Info("automatic archive on pod termination enabled (AC-B5)", "types", cfg.autoArchiveTypes())
	}
	metrics := observability.NewMetrics()
	serviceOpts = append(serviceOpts, service.WithObservability(logger, metrics))
	mgr := service.New(orch, store, shellCkpt, agentClient, serviceOpts...)
	snapshotEnabled := cfg.anyArchiveEnabled()

	// AC-B1: the operational idle->snapshot trigger. Manual snapshots reach the
	// same manager operation through the product API, without the idle wait.
	// A snapshot that keeps failing holds a pod, and its node, indefinitely —
	// so the reaper reports that to the same registry the rounds report to.
	reaper := service.NewIdleReaper(mgr, session.MaxIdle, cfg.idleScanInterval, nil, logger).
		WithStuckSnapshotMetrics(metrics, 0)

	// The leftover scan compares the workload pods the cluster holds against the
	// session records. It deletes the ones a record disowns only when
	// LEFTOVER_SWEEP_ENABLED says so; otherwise it logs what it would delete.
	leftovers := service.NewLeftoverPodScanner(mgr, orch, cfg.leftoverGrace, nil, logger).
		WithCensusMetrics(metrics).
		WithSweep(mgr, namespace, cfg.leftoverSweepEnabled)

	mux := http.NewServeMux()
	claudeDefaultModel, claudeModels := cfg.claudeAuth.claudeCodeModelConfig(cfg.claudeCodeDefaultModel, cfg.claudeCodeModels)
	api.New(mgr,
		api.WithClaudeCodeModelConfig(claudeDefaultModel, claudeModels),
		api.WithWorkloadModelConfig(session.WorkloadTypeCodexManager, cfg.codex.defaultModel, cfg.codex.models),
		api.WithWorkloadModelConfig(session.WorkloadTypeCodexTask, cfg.codexTask.defaultModel, cfg.codexTask.models),
		api.WithOfferedWorkloadTypes(cfg.offeredWorkloadTypes()...),
		cfg.tenancy.apiOption(client),
		api.WithPersonChatAccounts(cfg.tenancy.personChatAccounts...),
	).Routes(mux)
	repoAccess, err := openRepoAccess(context.Background(), cfg.repoAccess)
	if err != nil {
		logger.Error("repo access misconfigured", "err", err)
		os.Exit(1)
	}
	defer repoAccess.close()
	repoAccess.routes(mux, client, namespace, mgr, logger)
	api.RegisterMonitorReclaim(mux, client, namespace, mgr, os.Getenv("MONITOR_RECLAIM_GRANT_UID"), os.Getenv("MONITOR_RECLAIM_GRANT_SOURCE"))
	if cfg.metricsEnabled {
		mux.Handle("GET /internal/metrics", observability.Handler(metrics))
		logger.Info("provisioning metrics exposition mounted", "path", "/internal/metrics")
	}
	mux.Handle("/", static.Handler())

	// Tracing wraps the logging handler rather than the other way round, so the
	// server span covers everything the request is charged for inside this
	// process. A caller's trace stopped at the gateway before this: the three
	// store and pod reads under one task-detail read were a single opaque span
	// (see internal/observability/trace.go).
	var handler http.Handler = withLogging(logger, mux)
	var traceExporter *observability.OTLPExporter
	if cfg.tracesEndpoint != "" {
		traceExporter = observability.NewOTLPExporter(cfg.tracesEndpoint, cfg.tracesService, logger)
		go traceExporter.Run()
		handler = observability.NewTracer(cfg.tracesService, traceExporter).Handler(handler)
		logger.Info("distributed tracing enabled",
			"endpoint", cfg.tracesEndpoint, "service", cfg.tracesService)
	}

	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
	}

	// graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if snapshotEnabled {
		go reaper.Run(ctx)
		go mgr.RunParentResumes(ctx)
	} else {
		logger.Warn("idle reaper disabled: no real snapshot strategy is enabled")
	}
	// Unconditional, unlike the reaper: the census is worth having even
	// where no archive strategy is on, because a deployment that cannot snapshot
	// is exactly one where leftover pods accumulate unseen.
	go leftovers.Run(ctx, cfg.leftoverScanInterval)

	go func() {
		logger.Info("listening", "addr", cfg.addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	// Before the server, whose drain waits for the very requests these rounds
	// are serving. Both bounds fit the pod's 30-second termination grace period.
	roundsCtx, cancelRounds := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelRounds()
	if err := mgr.Shutdown(roundsCtx); err != nil {
		logger.Warn("provisioning rounds did not finish reclaiming their pods", "err", err)
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	// After the server, so the spans of the requests it was still draining are
	// queued before the exporter is told to stop. Its own flush is bounded by
	// the same deadline: a collector that is not answering must not hold the
	// process past shutdown.
	if traceExporter != nil {
		traceExporter.Shutdown(shutdownCtx)
	}
}

type config struct {
	addr           string
	dataPlaneImage string
	dataPlaneShell string
	// dataPlaneClaudeCodeImage is the image for `workloadType=claude-code`
	// sessions (AC-E1). Unset means the type is not deployable here: creating
	// such a session fails loudly rather than getting a shell pod.
	dataPlaneClaudeCodeImage string
	// approvalGatewayURL is the PocketAide approval API the helper pod's MCP
	// container asks (AC-F3). Unset leaves gated sessions without tools.
	approvalGatewayURL string
	// sharedVolumeStorageClass and sharedVolumeSize size the ReadWriteMany claim
	// a gated session's two pods share (AC-F5; see WithSharedVolume).
	// An empty class leaves the volume off: only a deployment that knows which
	// of its classes serves ReadWriteMany can ask for one that will bind.
	sharedVolumeStorageClass string
	sharedVolumeSize         resource.Quantity
	// highMemoryNodeSelector and highMemoryTolerations place a session whose
	// memory tier is above 1 (see WithHighMemoryPlacement). Empty leaves every
	// tier scheduling like tier 1.
	highMemoryNodeSelector map[string]string
	highMemoryTolerations  []corev1.Toleration
	// claudeArchiveEnabled explicitly permits workspace/conversation/output
	// archives to be written to CHECKPOINT_S3_* (default false).
	claudeArchiveEnabled bool
	// shellArchiveEnabled permits a shell's home directory and scrollback to
	// be archived to CHECKPOINT_S3_* (default false). A restored shell is a
	// fresh process started in that home directory.
	shellArchiveEnabled bool
	// autoArchiveEnabled has pods of every archive-gated type upload their own
	// archive when terminated (AC-B5).
	autoArchiveEnabled      bool
	claudeCredentialsSecret string
	claudeConfigConfigMap   string
	// claudeCodeDefaultModel is the effective, public default shown by the SPA.
	// It is a concrete ConfigMap-backed model when configured, otherwise the
	// stable platform-default alias.
	claudeCodeDefaultModel string
	// claudeCodeModels is the ordered, public model catalog shown by the SPA.
	// Empty preserves the free-text model input and existing API behaviour.
	claudeCodeModels []string
	// metricsEnabled mounts the provisioning metrics exposition. Default off:
	// the control plane answers unauthenticated in-cluster callers, so a route
	// is added only where someone has decided to scrape it.
	metricsEnabled bool
	// tracesEndpoint is the OTLP/HTTP base URL finished spans are posted to
	// ("http://alloy.alloy.svc.cluster.local:4318"). Empty leaves tracing off
	// entirely — no exporter goroutine and no spans — which is what every
	// deployment without a collector gets. The name follows the OTLP env
	// convention so an operator who knows OTLP does not have to learn ours.
	tracesEndpoint string
	// tracesService is the service.name finished spans are reported under. It
	// is what a trace view groups this process's spans by, so it is
	// configurable for a deployment that runs the control plane under another
	// name.
	tracesService string
	// idleScanInterval is how often the reaper scans for sessions past their
	// idle limit (AC-B1). The 60m limit itself is session.MaxIdle; this only
	// bounds how promptly a newly-idle session is noticed.
	idleScanInterval time.Duration
	// leftoverScanInterval is how often the leftover scan runs, and
	// leftoverGrace is how long the cluster and the records may disagree before
	// the difference counts as leftover rather than a provisioning race.
	leftoverScanInterval time.Duration
	leftoverGrace        time.Duration
	leftoverSweepEnabled bool
	// Checkpoint/archive store used by any explicitly enabled strategy: an S3
	// bucket reached through checkpointstore.NewS3. checkpointS3Endpoint targets
	// an S3-compatible backend instead of AWS.
	checkpointS3Bucket      string
	checkpointS3RoleARN     string
	checkpointS3Region      string
	checkpointS3Prefix      string
	checkpointS3SessionName string
	checkpointS3Endpoint    string
	miniMax                 miniMaxConfig
	codex                   codexConfig
	codexTask               codexTaskConfig
	claudeAuth              claudeAuthConfig
	tenancy                 tenancyConfig
	repoAccess              repoAccessConfig
	dropURL                 string // drop's in-cluster URL for helper pods (docs/prd/drop-file-share.md AC-I2)
}

// GET /config lists only these, so clients never offer a type whose create would fail.
func (c config) offeredWorkloadTypes() []session.WorkloadType {
	types := []session.WorkloadType{session.WorkloadTypeShell}
	for w, offered := range map[session.WorkloadType]bool{
		session.WorkloadTypeClaudeCode:   c.dataPlaneClaudeCodeImage != "",
		session.WorkloadTypeMiniMaxCode:  c.miniMax.image != "",
		session.WorkloadTypeCodexManager: c.codex.offered(),
		session.WorkloadTypeCodexTask:    c.codexTask.offered(),
	} {
		if offered {
			types = append(types, w)
		}
	}
	return types
}

// autoArchiveTypes are the types AC-B5 covers: every type whose archive gate
// is on, since an automatic archive restores through the same checkpointer.
func (c config) autoArchiveTypes() []session.WorkloadType {
	if !c.autoArchiveEnabled {
		return nil
	}
	var types []session.WorkloadType
	for t, on := range map[session.WorkloadType]bool{
		session.WorkloadTypeShell:        c.shellArchiveEnabled,
		session.WorkloadTypeClaudeCode:   c.claudeArchiveEnabled,
		session.WorkloadTypeMiniMaxCode:  c.miniMax.archiveEnabled,
		session.WorkloadTypeCodexManager: c.codex.archiveEnabled,
		session.WorkloadTypeCodexTask:    c.codexTask.archiveEnabled,
	} {
		if on {
			types = append(types, t)
		}
	}
	return types
}

// anyArchiveEnabled reports whether any workload type's archive gate is on,
// which is what makes the durable store and the idle reaper necessary.
func (c config) anyArchiveEnabled() bool {
	return c.shellArchiveEnabled || c.claudeArchiveEnabled ||
		c.miniMax.archiveEnabled || c.codex.archiveEnabled ||
		c.codexTask.archiveEnabled
}

// buildCheckpointStore builds the checkpoint archive backend.
func buildCheckpointStore(cfg config) (archive.CheckpointStore, error) {
	if cfg.checkpointS3Bucket == "" {
		return nil, errors.New("snapshot strategy needs a checkpoint store: set CHECKPOINT_S3_BUCKET")
	}
	return checkpointstore.NewS3(context.Background(), checkpointstore.Config{
		Bucket:      cfg.checkpointS3Bucket,
		RoleARN:     cfg.checkpointS3RoleARN,
		Region:      cfg.checkpointS3Region,
		Prefix:      cfg.checkpointS3Prefix,
		SessionName: cfg.checkpointS3SessionName,
		Endpoint:    cfg.checkpointS3Endpoint,
	})
}

// checkpointStoreDesc renders the selected backend for the startup log.
func (c config) checkpointStoreDesc() string {
	desc := "s3:" + c.checkpointS3Bucket
	if c.checkpointS3Endpoint != "" {
		desc += " @" + c.checkpointS3Endpoint
	}
	if c.checkpointS3RoleARN != "" {
		desc += " (assume " + c.checkpointS3RoleARN + ")"
	}
	return desc
}

func loadConfig() (config, error) {
	claudeCodeDefaultModel, err := parseClaudeCodeDefaultModel(os.Getenv("CLAUDE_CODE_DEFAULT_MODEL"))
	if err != nil {
		return config{}, fmt.Errorf("CLAUDE_CODE_DEFAULT_MODEL: %w", err)
	}
	claudeCodeModels, err := parseClaudeCodeModels(os.Getenv("CLAUDE_CODE_MODELS"))
	if err != nil {
		return config{}, fmt.Errorf("CLAUDE_CODE_MODELS: %w", err)
	}
	// Parsed even when the volume is off, so a typo surfaces at startup rather
	// than on the day the class is configured. Unlike envDuration/envBool below
	// a bad value fails startup: a claim that binds at an unintended size is worse.
	sharedVolumeSize, err := resource.ParseQuantity(env("SESSION_SHARED_VOLUME_SIZE", "1Gi"))
	if err != nil {
		return config{}, fmt.Errorf("SESSION_SHARED_VOLUME_SIZE: %w", err)
	}
	// Like the volume size, a bad placement fails startup: a session landing
	// on interruptible nodes it was meant to avoid would go unnoticed.
	highMemoryNodeSelector, err := parseNodeSelector(os.Getenv("SESSION_HIGH_MEMORY_NODE_SELECTOR"))
	if err != nil {
		return config{}, fmt.Errorf("SESSION_HIGH_MEMORY_NODE_SELECTOR: %w", err)
	}
	highMemoryTolerations, err := parseTolerations(os.Getenv("SESSION_HIGH_MEMORY_TOLERATIONS"))
	if err != nil {
		return config{}, fmt.Errorf("SESSION_HIGH_MEMORY_TOLERATIONS: %w", err)
	}
	codex, err := loadCodexConfig()
	if err != nil {
		return config{}, err
	}
	codexTask, err := loadCodexTaskConfig()
	if err != nil {
		return config{}, err
	}
	claudeAuth, err := loadClaudeAuthConfig()
	if err != nil {
		return config{}, err
	}
	tenants, err := loadTenancyConfig()
	if err != nil {
		return config{}, err
	}
	return config{
		addr:           env("CP_ADDR", ":8080"),
		dataPlaneImage: env("DATA_PLANE_IMAGE", ""),
		// Propagated into session pods; the agent launches
		// ${DATA_PLANE_SHELL:-/bin/bash} on a PTY (AC-D1).
		dataPlaneShell:           env("DATA_PLANE_SHELL", ""),
		dataPlaneClaudeCodeImage: env("DATA_PLANE_CLAUDE_CODE_IMAGE", ""),
		approvalGatewayURL:       env("APPROVAL_GATEWAY_URL", ""),
		sharedVolumeStorageClass: env("SESSION_SHARED_VOLUME_STORAGE_CLASS", ""),
		sharedVolumeSize:         sharedVolumeSize,
		highMemoryNodeSelector:   highMemoryNodeSelector,
		highMemoryTolerations:    highMemoryTolerations,
		claudeArchiveEnabled:     envBool("CLAUDE_CODE_ARCHIVE_ENABLED", false),
		claudeCredentialsSecret:  env("CLAUDE_CODE_CREDENTIALS_SECRET", "claude-code-credentials"),
		claudeConfigConfigMap:    env("CLAUDE_CODE_CONFIG_CONFIGMAP", "claude-code-config"),
		claudeCodeDefaultModel:   claudeCodeDefaultModel,
		claudeCodeModels:         claudeCodeModels,
		shellArchiveEnabled:      envBool("SHELL_ARCHIVE_ENABLED", false),
		autoArchiveEnabled:       envBool("AUTO_ARCHIVE_ENABLED", false),
		metricsEnabled:           envBool("CP_METRICS_ENABLED", false),
		tracesEndpoint:           env("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		tracesService:            env("OTEL_SERVICE_NAME", "control-plane"),
		idleScanInterval:         envDuration("IDLE_SCAN_INTERVAL", time.Minute),
		leftoverScanInterval:     envDuration("LEFTOVER_SCAN_INTERVAL", 5*time.Minute),
		leftoverGrace:            envDuration("LEFTOVER_GRACE", 30*time.Minute),
		leftoverSweepEnabled:     envBool("LEFTOVER_SWEEP_ENABLED", false),
		checkpointS3Endpoint:     env("CHECKPOINT_S3_ENDPOINT", ""),
		checkpointS3Bucket:       env("CHECKPOINT_S3_BUCKET", ""),
		checkpointS3RoleARN:      env("CHECKPOINT_S3_ROLE_ARN", ""),
		checkpointS3Region:       env("CHECKPOINT_S3_REGION", env("AWS_REGION", "")),
		checkpointS3Prefix:       env("CHECKPOINT_S3_PREFIX", "checkpoints"),
		checkpointS3SessionName:  env("CHECKPOINT_S3_SESSION_NAME", ""),
		miniMax:                  loadMiniMaxConfig(),
		codex:                    codex,
		codexTask:                codexTask,
		claudeAuth:               claudeAuth,
		tenancy:                  tenants,
		repoAccess:               loadRepoAccessConfig(),
		dropURL:                  env("DROP_URL", ""),
	}, nil
}

// parseClaudeCodeDefaultModel validates the optional ConfigMap-backed default
// model. The reserved alias is produced only as the missing/empty fallback;
// explicitly configuring it would hide a likely ConfigMap projection mistake.
func parseClaudeCodeDefaultModel(value string) (string, error) {
	if value == "" {
		return session.PlatformDefaultModel, nil
	}
	if value != strings.TrimSpace(value) {
		return "", errors.New("must be a model without surrounding whitespace")
	}
	normalized, err := session.NormalizeModel(session.WorkloadTypeClaudeCode, value)
	if err != nil {
		return "", errors.New("must be a valid model")
	}
	if normalized == session.PlatformDefaultModel {
		return "", fmt.Errorf("reserved alias %q cannot be configured explicitly", session.PlatformDefaultModel)
	}
	return normalized, nil
}

// parseClaudeCodeModels decodes the optional ConfigMap-backed JSON catalog. It is
// intentionally presentation configuration, not an API allowlist: existing
// clients may still submit any model accepted by session.NormalizeModel.
func parseClaudeCodeModels(value string) ([]string, error) {
	if value == "" {
		return []string{}, nil
	}
	var models []string
	if err := json.Unmarshal([]byte(value), &models); err != nil {
		return nil, fmt.Errorf("must be a JSON string array: %w", err)
	}
	if models == nil {
		return nil, errors.New("must be a JSON string array, not null")
	}
	seen := make(map[string]struct{}, len(models))
	for i, model := range models {
		if model == "" || model != strings.TrimSpace(model) {
			return nil, fmt.Errorf("entry %d must be a non-empty model without surrounding whitespace", i)
		}
		normalized, err := session.NormalizeModel(session.WorkloadTypeClaudeCode, model)
		if err != nil {
			return nil, fmt.Errorf("entry %d is not a valid model", i)
		}
		if normalized == session.PlatformDefaultModel {
			return nil, fmt.Errorf("entry %d uses reserved alias %q", i, session.PlatformDefaultModel)
		}
		if _, duplicate := seen[normalized]; duplicate {
			return nil, fmt.Errorf("entry %d duplicates model %q", i, normalized)
		}
		seen[normalized] = struct{}{}
	}
	return append([]string{}, models...), nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	if v := os.Getenv(k); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			return b
		}
	}
	return def
}

func envDuration(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil && d > 0 {
			return d
		}
	}
	return def
}

// withLogging is a tiny request logger so the scaffolding is observable.
func withLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Debug("request", "method", r.Method, "path", r.URL.Path, "dur", time.Since(start).String())
	})
}
