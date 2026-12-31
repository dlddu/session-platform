// Package api exposes the control plane REST surface (/api/v1) over a
// session.Manager.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	"github.com/dlddu/session-platform/control-plane/internal/tenancy"
)

type API struct {
	personChatAccounts []string
	mgr                session.Manager
	modelConfigs       map[session.WorkloadType]modelConfig
	// nil offers every known type; an empty map offers none.
	offered map[session.WorkloadType]bool
	callers tenancy.Resolver
	tenants *tenancy.Config
}

type modelConfig struct {
	defaultModel string
	models       []string
}

const maxRequestBodyBytes = 8 << 20

type Option func(*API)

// WithClaudeCodeModelConfig exposes the rollout-scoped, non-sensitive model
// picker configuration to the SPA. Copying it keeps the API's startup snapshot
// immutable.
func WithClaudeCodeModelConfig(defaultModel string, models []string) Option {
	return WithWorkloadModelConfig(session.WorkloadTypeClaudeCode, defaultModel, models)
}

func WithWorkloadModelConfig(w session.WorkloadType, defaultModel string, models []string) Option {
	return func(a *API) {
		a.modelConfigs[w] = modelConfig{defaultModel: defaultModel, models: append([]string{}, models...)}
	}
}

// WithOfferedWorkloadTypes filters GET /config only; create still validates against every known type.
func WithOfferedWorkloadTypes(types ...session.WorkloadType) Option {
	return func(a *API) {
		a.offered = make(map[session.WorkloadType]bool, len(types))
		for _, w := range types {
			a.offered[w] = true
		}
	}
}

// WithTenancy scopes every session route to the caller's tenant (AC-K1~K4).
// Without it every request is the operator, exactly as before tenancy.
func WithTenancy(callers tenancy.Resolver, tenants *tenancy.Config) Option {
	return func(a *API) {
		a.callers = callers
		a.tenants = tenants
	}
}

// WithPersonChatAccounts names the ServiceAccounts that write to a chat only
// what the person in it typed. Without any, no message is a person's (AC-N7).
func WithPersonChatAccounts(accounts ...string) Option {
	return func(a *API) { a.personChatAccounts = accounts }
}

// speaksForPerson is decided from the account the token proved, never from the
// request: the operator is whoever reached this API without a token, and other
// sessions write through an account of their own.
func (a *API) speaksForPerson(caller tenancy.Caller) bool {
	return caller.ServiceAccount != "" && slices.Contains(a.personChatAccounts, caller.ServiceAccount)
}

func New(mgr session.Manager, opts ...Option) *API {
	a := &API{
		mgr:          mgr,
		modelConfigs: map[session.WorkloadType]modelConfig{},
		callers:      tenancy.StaticResolver(tenancy.OperatorCaller),
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Routes registers the /api/v1 endpoints on a ServeMux. Go 1.22+ method+path
// patterns keep routing dependency-free.
func (a *API) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/healthz", a.health)
	mux.HandleFunc("GET /api/v1/config", a.runtimeConfig)
	mux.HandleFunc("POST /api/v1/sessions", a.createSession)
	mux.HandleFunc("GET /api/v1/sessions", a.listSessions)
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}", a.getSession)
	a.sessionRoute(mux, "DELETE /api/v1/sessions/{id}", a.deleteSession)
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/stream", a.streamSession)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/read", a.readSession)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/write", a.writeSession)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/steer", a.steerSession)
	// AC-N11: which conversations this session's pod runs. The lane itself is a
	// parameter of read, write and stream above rather than a route of its own —
	// a lane is a conversation inside one session, not a session beside it.
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/lanes", a.listSessionLanes)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/switch", a.switchSession)

	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/snapshot", a.snapshotSession)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/plugins/refresh", a.refreshPlugins)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/github-credentials", a.installGitHubCredentials)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/attachments", a.uploadAttachment)
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/questions", a.listQuestions)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/questions/{questionId}/answer", a.answerQuestion)
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/tool-approvals", a.listToolApprovals)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/tool-approvals/{approvalId}/decide", a.decideToolApproval)
	// recover is the one {id} route outside sessionRoute: the session record may
	// be gone, so it decides visibility from the manifest's tenant itself (AC-K2).
	mux.HandleFunc("POST /api/v1/sessions/{id}/recover", a.recoverSession)
	// AC-N9/AC-N10: the agreed work records, which are the whole task surface.
	// The ledger routes that used to sit beside these are gone with the ledger
	// they read: a page with nowhere to put a task's description and completion
	// criteria or anything a turn holds could show that work exists but never
	// the work, and there is no second set of rows behind it any more.
	//
	// A task's turns are its history, so there is no separate history route — a
	// past management event was never a turn, and dressing one up as a turn
	// would put words in a person's mouth.
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/work/tasks", a.listWorkTasks)
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns", a.listWorkTurns)
	a.sessionRoute(mux, "POST /api/v1/sessions/{id}/work/tasks/{taskID}/review-answers", a.createReviewAnswer)
	// AC-N16: where that session's monitor lane stands. It sits under work/
	// because it is about the lane that writes those records and is only
	// meaningful beside them, but it is not a task read — the three routes above
	// answer about tasks, and none of them can say whether anything is looking
	// at one.
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/work/monitor", a.readWorkMonitor)
	// AC-P5: whether that monitor lane is coming back — its regular round, and
	// the switch for it. The route above says what the lane is doing now, which
	// cannot tell a lane resting between rounds from one with no rounds left;
	// this says which of the two it is, and turns the round on and off without
	// going through the model.
	a.sessionRoute(mux, "GET /api/v1/sessions/{id}/work/monitor/round", a.readWorkMonitorRound)
	a.sessionRoute(mux, "PUT /api/v1/sessions/{id}/work/monitor/round", a.setWorkMonitorRound)
}

// ---- request/response DTOs ----

// restoreReq is the optional body of switch and recover: what the restore
// from snapshot should change. Absent keeps the session as it was.
type restoreReq struct {
	MemoryMultiplier *int `json:"memoryMultiplier"`
}

func (r restoreReq) options() (session.RestoreOptions, error) {
	if r.MemoryMultiplier != nil && !session.ValidMemoryMultiplier(*r.MemoryMultiplier) {
		return session.RestoreOptions{}, session.ErrInvalidInput
	}
	return session.RestoreOptions{MemoryMultiplier: r.MemoryMultiplier}, nil
}

type createReq struct {
	Name string `json:"name"`
	// WorkloadType stays raw so omitted can differ from explicit empty/null.
	WorkloadType json.RawMessage `json:"workloadType"`

	// Model is raw for the same reason; its contract is AC-E6.
	Model json.RawMessage `json:"model"`

	// Plugins is raw so an omitted list (the type's default plugins) differs
	// from an explicit null; its contract is AC-L1.
	Plugins json.RawMessage `json:"plugins"`
	// ReasoningEffort is raw for the same reason; its contract is AC-E8.
	ReasoningEffort json.RawMessage `json:"reasoningEffort"`

	// MemoryMultiplier is a pointer only so an explicit 0 is refused rather
	// than read as omitted.
	MemoryMultiplier *int `json:"memoryMultiplier"`

	// Role starts a role session (AC-R1).
	Role bool `json:"role"`

	Tenant json.RawMessage `json:"tenant"`
}

type writeReq struct {
	Payload string `json:"payload"`
	// ToolApprovals asks for the one turn this write queues to put every tool
	// call the platform policy allows to the session owner (AC-E2). Omitted or
	// false runs the turn the platform's own way.
	ToolApprovals bool `json:"toolApprovals"`
	// Lane is which conversation of a manager pod this prompt is for (AC-N11).
	// Omitted is the person's chat, so a caller that knows nothing about lanes
	// writes where it always did.
	Lane    string `json:"lane"`
	TurnKey string `json:"turnKey"`
	// Attachments are digests from POST /sessions/{id}/attachments that this
	// turn shows the model (AC-J5). They name files this session's own pod
	// stored: a digest another session uploaded is unknown there, and a path,
	// URI or URL is not a digest and is refused, so a write can only show the
	// model what was uploaded to this session.
	Attachments []string `json:"attachments"`
}

type readReq struct {
	Ticket  string `json:"ticket,omitempty"`
	TurnKey string `json:"turnKey,omitempty"`
	// Offset is the read cursor defined by AC-D3.
	Offset int64 `json:"offset"`
	// Lane is which conversation of a manager pod to read (AC-N11). Each lane
	// has its own output buffer and therefore its own cursor: an offset means
	// nothing across lanes, which is why it travels beside the lane that
	// produced it.
	Lane string `json:"lane"`
}

type readResp struct {
	Turns      []session.TicketTurn `json:"turns,omitempty"`
	Turn       *session.TicketTurn  `json:"turn,omitempty"`
	Session    *session.Session     `json:"session"`
	Path       string               `json:"path"`
	Payload    string               `json:"payload"`
	NextOffset int64                `json:"nextOffset"`
}

type writeResp struct {
	session.TurnAcceptance
	Session *session.Session `json:"session"`
	Path    string           `json:"path"`
}

// pluginRefreshResp flattens the refresh's changes beside the session.
type pluginRefreshResp struct {
	Session *session.Session `json:"session"`
	Path    string           `json:"path"`
	session.PluginChanges
}

type runtimeConfigResp struct {
	// ClaudeCode predates WorkloadTypes and is kept for existing clients.
	ClaudeCode    claudeCodeConfigResp   `json:"claudeCode"`
	WorkloadTypes []workloadTypeConfResp `json:"workloadTypes"`
	// Tenant is the calling tenant, null for the operator (AC-K4).
	Tenant *tenantResp `json:"tenant"`
	// Tenants is what the operator may pick from; empty for a tenant caller.
	Tenants []tenantResp `json:"tenants"`
}

type tenantResp struct {
	Name          string                 `json:"name"`
	WorkloadTypes []session.WorkloadType `json:"workloadTypes"`
}

type workloadTypeConfResp struct {
	Type        session.WorkloadType `json:"type"`
	Label       string               `json:"label"`
	Description string               `json:"description"`
	TakesModel  bool                 `json:"takesModel"`
	// TakesPlugins says whether a create request may carry plugins (AC-L1).
	TakesPlugins bool              `json:"takesPlugins"`
	Input        session.InputMode `json:"input"`
	// ApprovalGate tells the client to render the gated workspace (AC-F2~F6).
	ApprovalGate bool `json:"approvalGate"`
	// DefaultModel is null exactly when TakesModel is false.
	DefaultModel *string  `json:"defaultModel"`
	Models       []string `json:"models"`
	// ReasoningEfforts is never null; empty means the type takes none (AC-E8).
	ReasoningEfforts []string `json:"reasoningEfforts"`
}

type claudeCodeConfigResp struct {
	DefaultModel string   `json:"defaultModel"`
	Models       []string `json:"models"`
}

type errResp struct {
	Error string `json:"error"`
}

// ---- handlers ----

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) runtimeConfig(w http.ResponseWriter, r *http.Request) {
	caller, ok := a.caller(w, r)
	if !ok {
		return
	}
	// Avoid browser/proxy caching so a control-plane rollout immediately
	// exposes its new snapshot.
	w.Header().Set("Cache-Control", "no-store")
	claude := a.modelConfig(session.WorkloadTypeClaudeCode)
	resp := runtimeConfigResp{
		ClaudeCode:    claudeCodeConfigResp{DefaultModel: claude.defaultModel, Models: claude.models},
		WorkloadTypes: []workloadTypeConfResp{},
		Tenants:       []tenantResp{},
	}
	if caller.Tenant != nil {
		resp.Tenant = &tenantResp{Name: caller.Tenant.Name, WorkloadTypes: a.offeredOf(caller.Tenant)}
	} else {
		for _, t := range a.tenants.Tenants() {
			resp.Tenants = append(resp.Tenants, tenantResp{Name: t.Name, WorkloadTypes: a.offeredOf(t)})
		}
	}
	for _, info := range session.WorkloadTypes() {
		if a.offered != nil && !a.offered[info.Type] {
			continue
		}
		if caller.Tenant != nil && !caller.Tenant.Allows(info.Type) {
			continue
		}
		entry := workloadTypeConfResp{
			Type:         info.Type,
			Label:        info.Label,
			Description:  info.Description,
			TakesModel:   info.TakesModel,
			TakesPlugins: info.TakesPlugins,
			Input:        info.Input,
			ApprovalGate: info.ApprovalGate,
			Models:       []string{},
			// WorkloadTypes copies the list, so it is never the catalog's own.
			ReasoningEfforts: info.ReasoningEfforts,
		}
		if info.TakesModel {
			mc := a.modelConfig(info.Type)
			entry.DefaultModel = &mc.defaultModel
			entry.Models = mc.models
		}
		resp.WorkloadTypes = append(resp.WorkloadTypes, entry)
	}
	writeJSON(w, http.StatusOK, resp)
}

// offeredOf keeps the types of a tenant's grant this deployment offers, in
// catalog order, so a picker never shows a type whose create would fail.
func (a *API) offeredOf(t *tenancy.Tenant) []session.WorkloadType {
	out := []session.WorkloadType{}
	for _, info := range session.WorkloadTypes() {
		if (a.offered == nil || a.offered[info.Type]) && t.Allows(info.Type) {
			out = append(out, info.Type)
		}
	}
	return out
}

func (a *API) modelConfig(w session.WorkloadType) modelConfig {
	mc, ok := a.modelConfigs[w]
	if !ok || mc.defaultModel == "" {
		mc.defaultModel = session.PlatformDefaultModel
	}
	mc.models = append([]string{}, mc.models...)
	return mc
}

func (a *API) createSession(w http.ResponseWriter, r *http.Request) {
	caller, ok := a.caller(w, r)
	if !ok {
		return
	}
	var req createReq
	if err := decodeRequestBody(r.Body, &req, true); err != nil {
		if errors.Is(err, session.ErrRequestBodyTooLarge) {
			writeErr(w, err)
		} else {
			writeErr(w, session.ErrInvalidInput)
		}
		return
	}
	var workload session.WorkloadType
	if len(req.WorkloadType) != 0 {
		if err := json.Unmarshal(req.WorkloadType, &workload); err != nil || workload == "" {
			writeErr(w, session.ErrInvalidInput)
			return
		}
		normalized, err := session.NormalizeWorkloadType(workload)
		if err != nil {
			writeErr(w, session.ErrInvalidInput)
			return
		}
		workload = normalized
	}
	var model string
	if len(req.Model) != 0 {
		if err := json.Unmarshal(req.Model, &model); err != nil || model == "" || model != strings.TrimSpace(model) {
			writeErr(w, session.ErrInvalidInput)
			return
		}
	}
	var plugins []string
	if len(req.Plugins) != 0 {
		// An explicit null decodes to a nil slice, which would silently mean
		// "type default"; only a JSON array is a selection.
		if err := json.Unmarshal(req.Plugins, &plugins); err != nil || plugins == nil {
			writeErr(w, session.ErrInvalidInput)
			return
		}
	}
	var effort string
	if len(req.ReasoningEffort) != 0 {
		if err := json.Unmarshal(req.ReasoningEffort, &effort); err != nil || effort == "" {
			writeErr(w, session.ErrInvalidInput)
			return
		}
	}
	if req.MemoryMultiplier != nil && !session.ValidMemoryMultiplier(*req.MemoryMultiplier) {
		writeErr(w, session.ErrInvalidInput)
		return
	}
	tenant, err := a.createTenant(caller, req.Tenant, workload)
	if err != nil {
		writeErr(w, err)
		return
	}
	sess, err := a.mgr.Create(r.Context(), session.CreateRequest{
		Name: req.Name, WorkloadType: workload, Model: model, Plugins: plugins, ReasoningEffort: effort,
		MemoryMultiplier: valueOr(req.MemoryMultiplier, 0), Role: req.Role, Tenant: tenant,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sess)
}

func (a *API) listSessions(w http.ResponseWriter, r *http.Request) {
	caller, ok := a.caller(w, r)
	if !ok {
		return
	}
	filter, filtered := r.URL.Query()["tenant"]
	if filtered && (!caller.Operator || len(filter) != 1) {
		writeErr(w, session.ErrInvalidInput)
		return
	}
	sessions, err := a.mgr.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	visible := make([]*session.Session, 0, len(sessions))
	for _, sess := range sessions {
		if !caller.Sees(sess.Tenant) || (filtered && sess.Tenant != filter[0]) {
			continue
		}
		visible = append(visible, sess)
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": visible})
}

func (a *API) getSession(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	sess, err := a.mgr.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (a *API) deleteSession(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	if err := a.mgr.Terminate(r.Context(), r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// streamSession proxies the selected pod's passive SSE output feed. The
// Last-Event-ID header wins over the query cursor so a native EventSource
// reconnect resumes from the last event the browser accepted.
func (a *API) streamSession(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	offset, err := outputStreamOffset(r)
	if err != nil {
		writeErr(w, session.ErrInvalidInput)
		return
	}
	lane, err := requestLane(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, errResp{Error: "streaming is unsupported by this server"})
		return
	}
	stream, err := a.mgr.StreamLane(r.Context(), r.PathValue("id"), lane, offset)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer stream.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	buf := make([]byte, 32<<10)
	for {
		n, readErr := stream.Read(buf)
		if n > 0 {
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				return
			}
			flusher.Flush()
		}
		if readErr != nil {
			return
		}
	}
}

func outputStreamOffset(r *http.Request) (int64, error) {
	value := r.URL.Query().Get("offset")
	if lastEventID := r.Header.Get("Last-Event-ID"); lastEventID != "" {
		value = lastEventID
	}
	if value == "" {
		return 0, nil
	}
	offset, err := strconv.ParseInt(value, 10, 64)
	if err != nil || offset < 0 {
		return 0, session.ErrInvalidInput
	}
	return offset, nil
}

func (a *API) readSession(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	var req readReq
	if err := decodeRequestBody(r.Body, &req, false); err != nil {
		writeErr(w, err)
		return
	}
	if req.Offset < 0 {
		writeErr(w, session.ErrInvalidInput)
		return
	}
	lane, err := session.NormalizeLane(strings.TrimSpace(req.Lane))
	if err != nil {
		writeErr(w, err)
		return
	}
	var res *session.ReadResult
	if reader, ok := a.mgr.(interface {
		ReadLaneTurn(context.Context, string, session.Lane, int64, session.TurnRef) (*session.ReadResult, error)
	}); ok && (req.Ticket != "" || req.TurnKey != "") {
		res, err = reader.ReadLaneTurn(r.Context(), r.PathValue("id"), lane, req.Offset, session.TurnRef{Ticket: req.Ticket, Key: req.TurnKey})
	} else {
		res, err = a.mgr.ReadLane(r.Context(), r.PathValue("id"), lane, req.Offset)
	}
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, readResp{Session: res.Session, Path: res.Path, Payload: res.Payload, NextOffset: res.NextOffset, Turn: res.Turn, Turns: res.Turns})
}

func (a *API) writeSession(w http.ResponseWriter, r *http.Request, caller tenancy.Caller) {
	var req writeReq
	if err := decodeRequestBody(r.Body, &req, false); err != nil {
		writeErr(w, err)
		return
	}
	lane, err := session.NormalizeLane(strings.TrimSpace(req.Lane))
	if err != nil {
		writeErr(w, err)
		return
	}
	res, err := a.mgr.WriteTurn(r.Context(), r.PathValue("id"), req.Payload,
		session.WriteOptions{ToolApprovals: req.ToolApprovals, Lane: lane, TurnKey: req.TurnKey, Attachments: req.Attachments,
			FromPerson: a.speaksForPerson(caller)})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeResp{Session: res.Session, Path: res.Path, TurnAcceptance: res.TurnAcceptance})
}

func (a *API) switchSession(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	var req restoreReq
	if err := decodeRequestBody(r.Body, &req, false); err != nil {
		writeErr(w, err)
		return
	}
	opts, err := req.options()
	if err != nil {
		writeErr(w, err)
		return
	}
	sess, err := a.mgr.Switch(r.Context(), r.PathValue("id"), opts)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

// snapshotSession freezes a session and reclaims its pod (AC-B1/AC-A3).
func (a *API) snapshotSession(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	if err := decodeRequestBody(r.Body, &struct{}{}, false); err != nil {
		writeErr(w, err)
		return
	}
	sess, err := a.mgr.Snapshot(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

// recoverSession puts a deleted session back (AC-B4). The id has no record to
// authorize against, so the check runs on the recovered manifest instead.
func (a *API) recoverSession(w http.ResponseWriter, r *http.Request) {
	caller, ok := a.caller(w, r)
	if !ok {
		return
	}
	var req restoreReq
	if err := decodeRequestBody(r.Body, &req, false); err != nil {
		writeErr(w, err)
		return
	}
	opts, err := req.options()
	if err != nil {
		writeErr(w, err)
		return
	}
	sess, err := a.mgr.Recover(r.Context(), r.PathValue("id"), opts, func(rec *session.Session) error {
		if !caller.Sees(rec.Tenant) {
			return session.ErrNotFound
		}
		if caller.Tenant != nil && !caller.Tenant.Allows(rec.WorkloadType) {
			return session.ErrForbidden
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

// refreshPlugins fetches a codex session's plugin skills again, between
// turns, without ending its conversation (AC-J7).
func (a *API) refreshPlugins(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	if err := decodeRequestBody(r.Body, &struct{}{}, false); err != nil {
		writeErr(w, err)
		return
	}
	res, err := a.mgr.RefreshPlugins(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pluginRefreshResp{
		Session:       res.Session,
		Path:          res.Path,
		PluginChanges: res.Changes,
	})
}

// githubCredentialsManager is the manager capability behind AC-E10. It is not
// part of session.Manager, so a manager without it answers 501.
type githubCredentialsManager interface {
	InstallGitHubCredentials(ctx context.Context, id string, in session.GitHubCredentialsRequest) (*session.GitHubCredentialsResult, error)
}

type githubCredentialsResp struct {
	Session *session.Session `json:"session"`
	Path    string           `json:"path"`
	session.GitHubCredentials
}

// installGitHubCredentials has a claude-code or codex-task session install a
// short-lived GitHub token for its git and gh (AC-E10). The token is issued
// and written inside that session's pod; neither this API nor its caller sees
// it.
// attachmentManager is the manager capability behind a chat message's images
// (AC-J5). It is not part of session.Manager, so a deployment whose manager
// lacks it refuses rather than pretending to have stored the photo.
type attachmentManager interface {
	UploadAttachment(ctx context.Context, id string, body io.Reader) (*session.AttachmentResult, error)
}

// maxAttachmentUploadBytes mirrors the pod's per-file ceiling
// (data-plane/cmd/agent maxAttachmentBytes). Kept in step deliberately rather
// than shared: the pod's copy is the one that decides what is stored, and this
// one only stops an unbounded body at the edge.
const maxAttachmentUploadBytes = 10 * 1024 * 1024

// uploadAttachment takes one image's bytes for a session's next message
// (AC-J5). The body is the raw file, streamed to the session's own pod, which
// is where the magic-byte and size rules live; the answer is the digest a
// write uses to name it, and never the content.
//
// The upload is a separate call from the write because the turn does not exist
// yet when the bytes arrive, and it is content-addressed because a retried
// message sends the same bytes again — the second upload resolves to the same
// stored file, so one turn cannot be shown the same photo twice.
func (a *API) uploadAttachment(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	uploader, ok := a.mgr.(attachmentManager)
	if !ok {
		writeErr(w, session.ErrAttachmentsUnsupported)
		return
	}
	// One byte past the pod's ceiling: enough for the pod to tell "exactly at
	// the limit" from "over it", and a bound on what this process relays.
	body := http.MaxBytesReader(w, r.Body, maxAttachmentUploadBytes+1)
	defer func() { _ = body.Close() }()
	res, err := uploader.UploadAttachment(r.Context(), r.PathValue("id"), body)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) installGitHubCredentials(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	var in session.GitHubCredentialsRequest
	if err := decodeRequestBody(r.Body, &in, false); err != nil {
		writeErr(w, err)
		return
	}
	installer, ok := a.mgr.(githubCredentialsManager)
	if !ok {
		writeErr(w, session.ErrWorkUnsupported)
		return
	}
	res, err := installer.InstallGitHubCredentials(r.Context(), r.PathValue("id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, githubCredentialsResp{Session: res.Session, Path: res.Path, GitHubCredentials: res.Credentials})
}

// listQuestions lists what a claude-code session's running turn asked a
// person (AC-E2).
func (a *API) listQuestions(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	questions, err := a.mgr.Questions(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, questionsResp{Questions: questions})
}

// answerQuestion answers one waiting question; the turn goes on with it
// (AC-E2).
func (a *API) answerQuestion(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	var req answerQuestionReq
	if err := decodeRequestBody(r.Body, &req, true); err != nil {
		writeErr(w, err)
		return
	}
	if err := a.mgr.AnswerQuestion(r.Context(), r.PathValue("id"), r.PathValue("questionId"), req.Answers); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, answerQuestionResp{Status: "answered"})
}

// steerSession hands a message to the running turn rather than the queue
// behind it (AC-J9). The answer tells applied from rejected: a caller that
// wanted the running turn to see it must not treat a rejection as delivery.
func (a *API) steerSession(w http.ResponseWriter, r *http.Request, caller tenancy.Caller) {
	var req steerReq
	if err := decodeRequestBody(r.Body, &req, true); err != nil {
		writeErr(w, err)
		return
	}
	lane, err := session.NormalizeLane(strings.TrimSpace(req.Lane))
	if err != nil {
		writeErr(w, err)
		return
	}
	steered, err := a.mgr.Steer(r.Context(), r.PathValue("id"), session.SteerRequest{
		Text:       strings.TrimSpace(req.Text),
		Ticket:     strings.TrimSpace(req.Ticket),
		Seq:        req.Seq,
		Lane:       lane,
		FromPerson: a.speaksForPerson(caller),
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	status := http.StatusOK
	if !steered.Applied() {
		status = http.StatusConflict
	}
	writeJSON(w, status, steered)
}

// listToolApprovals lists the tool calls a claude-code session's running turn
// put to its owner (AC-E2).
func (a *API) listToolApprovals(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	page, err := a.mgr.ToolApprovals(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

// decideToolApproval relays the owner's decision on one waiting call; the turn
// goes on with it (AC-E2). The decision has to name the call it was taken on,
// and the agent refuses one that names any other.
func (a *API) decideToolApproval(w http.ResponseWriter, r *http.Request, caller tenancy.Caller) {
	var req decideToolApprovalReq
	if err := decodeRequestBody(r.Body, &req, true); err != nil {
		writeErr(w, err)
		return
	}
	// Who decided is the control plane's word, not the caller's: it is the
	// identity this request authenticated as, and the body has no field for
	// it to claim another.
	decision := session.ToolApprovalDecision{
		Decision:  req.Decision,
		ArgsHash:  req.ArgsHash,
		Epoch:     req.Epoch,
		Reason:    req.Reason,
		DecidedBy: callerName(caller),
	}
	if err := a.mgr.DecideToolApproval(r.Context(), r.PathValue("id"), r.PathValue("approvalId"), decision); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, decideToolApprovalResp{Status: decision.Decision + "d"})
}

type decideToolApprovalReq struct {
	Decision string `json:"decision"`
	ArgsHash string `json:"argsHash"`
	Epoch    string `json:"epoch"`
	Reason   string `json:"reason"`
}

type decideToolApprovalResp struct {
	Status string `json:"status"`
}

type questionsResp struct {
	Questions []session.PendingQuestion `json:"questions"`
}

type answerQuestionReq struct {
	Answers map[string]string `json:"answers"`
}

// steerReq is one mid-turn message and, when the caller holds more than one
// request in flight, the receipt it is for (AC-J9).
type steerReq struct {
	Text   string `json:"text"`
	Ticket string `json:"ticket"`
	Seq    int    `json:"seq"`
	// Lane is which conversation of a manager pod this message is for (AC-N11),
	// read with the same vocabulary as readReq.Lane. Omitted is the person's
	// chat, which is what every caller that predates the pair sends.
	Lane string `json:"lane"`
}

type answerQuestionResp struct {
	Status string `json:"status"`
}

// ---- tenancy ----

// caller resolves the request's caller, answering the request itself when it
// cannot (AC-K1).
func (a *API) caller(w http.ResponseWriter, r *http.Request) (tenancy.Caller, bool) {
	if a.callers == nil {
		return tenancy.OperatorCaller, true
	}
	caller, err := a.callers.Resolve(r)
	if err != nil {
		writeErr(w, err)
		return tenancy.Caller{}, false
	}
	return caller, true
}

// sessionRoute registers a /api/v1/sessions/{id} route behind the tenant check,
// so a new session route cannot forget it (constraint C7, AC-K2). The handler
// runs only for a caller that sees the session, and gets that caller.
func (a *API) sessionRoute(mux *http.ServeMux, pattern string, h func(http.ResponseWriter, *http.Request, tenancy.Caller)) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		// The server span opened upstream could only name itself by raw path,
		// which carries the session and record ids. The pattern is the same
		// route for every caller, so renaming here is what makes one route's
		// spans aggregate instead of splitting one per session.
		observability.SetName(r.Context(), pattern)
		caller, ok := a.authorizedCaller(w, r)
		if !ok {
			return
		}
		h(w, r, caller)
	})
}

// authorizedCaller resolves the caller of a session-id route and admits it only
// when it sees the session. Another tenant's session answers exactly like a
// missing one, so a tenant cannot learn which ids exist (AC-K2). The caller it
// returns is the identity the request proved, not one it sent in a body.
func (a *API) authorizedCaller(w http.ResponseWriter, r *http.Request) (tenancy.Caller, bool) {
	caller, ok := a.caller(w, r)
	if !ok {
		return tenancy.Caller{}, false
	}
	if caller.Operator {
		return caller, true
	}
	// Spanned apart from the handler's own read of the same session: both end
	// up as store reads under one request, and a trace that shows them as two
	// unnamed siblings cannot say that the second is the admission check rather
	// than a retry.
	ctx, span := observability.StartSpan(r.Context(), "authorize session caller", observability.SpanKindInternal)
	defer span.End()
	sess, err := a.mgr.Get(ctx, r.PathValue("id"))
	if err == nil && !caller.Sees(sess.Tenant) {
		err = session.ErrNotFound
	}
	if err != nil {
		span.Fail(err)
		writeErr(w, err)
		return tenancy.Caller{}, false
	}
	return caller, true
}

// callerName is how the session's record names who acted: the tenant that
// owns the session, or the operator when no token names one (AC-K2/K4).
func callerName(caller tenancy.Caller) string {
	if caller.Tenant != nil {
		return "tenant " + caller.Tenant.Name
	}
	return "the platform operator"
}

// createTenant decides the tenant a new session belongs to (AC-K2, AC-K3). A
// tenant caller always creates into its own tenant; the operator names one or
// none. Either way the owning tenant must be granted the workload type.
func (a *API) createTenant(caller tenancy.Caller, raw json.RawMessage, requested session.WorkloadType) (string, error) {
	var named string
	if len(raw) != 0 {
		if err := json.Unmarshal(raw, &named); err != nil || named == "" {
			return "", session.ErrInvalidInput
		}
	}
	owner := caller.Tenant
	if caller.Operator && named != "" {
		t, ok := a.tenants.Lookup(named)
		if !ok {
			return "", session.ErrInvalidInput
		}
		owner = t
	}
	if owner == nil {
		return "", nil
	}
	if named != "" && named != owner.Name {
		return "", session.ErrForbidden
	}
	workload, err := session.NormalizeWorkloadType(requested)
	if err != nil {
		return "", err
	}
	if !owner.Allows(workload) {
		return "", session.ErrForbidden
	}
	return owner.Name, nil
}

// ---- helpers ----

func valueOr[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}
	return *p
}

func decodeRequestBody(body io.Reader, dst any, required bool) error {
	wire, err := io.ReadAll(io.LimitReader(body, maxRequestBodyBytes+1))
	if err != nil {
		return session.ErrInvalidInput
	}
	if len(wire) > maxRequestBodyBytes {
		return session.ErrRequestBodyTooLarge
	}
	decoder := json.NewDecoder(bytes.NewReader(wire))
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) && !required {
			return nil
		}
		return session.ErrInvalidInput
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil || containsJSONNull(value) {
		return session.ErrInvalidInput
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return session.ErrInvalidInput
	}
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	if err := strict.Decode(dst); err != nil {
		return session.ErrInvalidInput
	}
	return nil
}

func containsJSONNull(value any) bool {
	switch value := value.(type) {
	case nil:
		return true
	case map[string]any:
		for _, child := range value {
			if containsJSONNull(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if containsJSONNull(child) {
				return true
			}
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writePage answers a read with a record page, under a span of its own.
//
// Only the paged reads use it, not writeJSON: the encode is worth a span where
// the body grows with the record — a turns page is serialised straight onto the
// socket, so a large page and a slow reader are both paid for here rather than
// in the store read or the pod hop the handler already spans — and is noise on
// a fixed-size body like a session record or an error.
func writePage(ctx context.Context, w http.ResponseWriter, page any) {
	_, span := observability.StartSpan(ctx, "encode page", observability.SpanKindInternal)
	defer span.End()
	writeJSON(w, http.StatusOK, page)
}

func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, session.ErrNotFound), errors.Is(err, session.ErrQuestionNotFound),
		errors.Is(err, session.ErrToolApprovalNotFound):
		status = http.StatusNotFound
	case errors.Is(err, session.ErrUnauthenticated):
		status = http.StatusUnauthorized
	case errors.Is(err, session.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, session.ErrInvalidInput), errors.Is(err, session.ErrToolApprovalsUnsupported):
		status = http.StatusBadRequest
	case errors.Is(err, session.ErrInvalidState):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, session.ErrConflict), errors.Is(err, session.ErrAlreadyExists),
		errors.Is(err, session.ErrToolApprovalStale):
		status = http.StatusConflict
	case errors.Is(err, session.ErrWorkloadQueueFull):
		status = http.StatusTooManyRequests
	case errors.Is(err, session.ErrWorkloadPromptTooLarge):
		status = http.StatusRequestEntityTooLarge
	case errors.Is(err, session.ErrRequestBodyTooLarge):
		status = http.StatusRequestEntityTooLarge
	case errors.Is(err, session.ErrWorkloadOutputFull):
		status = http.StatusInsufficientStorage
	case errors.Is(err, session.ErrCheckpointDisabled):
		status = http.StatusServiceUnavailable
	case errors.Is(err, session.ErrWorkloadBusy):
		status = http.StatusConflict
	case errors.Is(err, session.ErrPluginRefreshFailed), errors.Is(err, session.ErrGitHubCredentialsFailed):
		status = http.StatusBadGateway
	case errors.Is(err, session.ErrGitHubCredentialsUnavailable):
		status = http.StatusServiceUnavailable
	case errors.Is(err, session.ErrAttachmentsUnsupported):
		// The session exists and answers; its turns just have no conversation
		// input for a photo (AC-J5). 501 says that, where 404 would say the
		// session is not there and 200 would be an attachment the model never sees.
		status = http.StatusNotImplemented
	case errors.Is(err, session.ErrWorkUnsupported):
		status = http.StatusNotImplemented
	case errors.Is(err, session.ErrLanesUnsupported):
		// The session is fine and its chat is there; this workload just runs
		// one conversation (AC-N11). 501 says that, where 404 would say the
		// session does not exist and an empty list would say it has no chat.
		status = http.StatusNotImplemented
	case errors.Is(err, session.ErrWorkChoiceStale):
		// The screen is out of date, not the request: 409 with the slot's own
		// sentence, so the caller can re-read the task and keep the words the
		// person already typed.
		status = http.StatusConflict
	case errors.Is(err, session.ErrWorkUnavailable):
		// Not 404 and not an empty page: the records exist on the slot, they just
		// cannot be reached while no pod holds it. Reading never starts one.
		status = http.StatusConflict
	case errors.Is(err, session.ErrAuthPoolExhausted):
		// The wrapped cause names slots and holders; clients only get the class.
		writeJSON(w, http.StatusServiceUnavailable, errResp{Error: session.ErrAuthPoolExhausted.Error()})
		return
	}
	writeJSON(w, status, errResp{Error: err.Error()})
}
