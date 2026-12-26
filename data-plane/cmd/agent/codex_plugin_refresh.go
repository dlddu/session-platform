package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// AC-J7: a long-lived codex session takes a plugin update without losing its
// conversation. Nothing refreshes on its own; the operator asks, between turns.
// The sidecar clones the marketplace again and the agent syncs the managed
// skills from it. The platform does not write into the conversation: the
// refresh leaves a transcript line for the user, and an in-turn refresh_skills
// call names the changes in its own tool result.
const (
	// pluginRefreshPath is the agent route the control plane calls.
	pluginRefreshPath = "/plugins/refresh"
	// pluginRefreshTurnPath is the loopback route the skills MCP's
	// refresh_skills calls from inside a running turn (AC-J7).
	pluginRefreshTurnPath = "/plugins/refresh/turn"
	// The sidecar's refresh is one clone, bounded by its own clone timeout.
	codexPluginRefreshTimeout = miniMaxCloneTimeout + 30*time.Second
	codexSkillChangeAdded     = "added"
	codexSkillChangeUpdated   = "updated"
	codexSkillChangeRemoved   = "removed"
	codexRevisionDisplayChars = 12
)

// pluginRefresh is what a refresh did, as the agent and the control plane
// report it.
type pluginRefresh struct {
	State    string   `json:"state"`
	Revision string   `json:"revision,omitempty"`
	Added    []string `json:"added"`
	Updated  []string `json:"updated"`
	Removed  []string `json:"removed"`
	// Lanes is every conversation of this pod the one fetched seed was
	// installed into, the lane that asked first. It is present only on a pod
	// that runs the manager pair (manager_lane.go), because that is the only
	// pod where "the skills were refreshed" is a claim about more than one set
	// of files; its absence means this pod has one lane and the fields above
	// are the whole of it.
	//
	// The fields above stay the asking lane's own, unchanged, so a reader that
	// predates the pair still reads what it always did rather than a merge of
	// two lanes that would belong to neither.
	Lanes []laneRefresh `json:"lanes,omitempty"`
}

// laneRefresh is one lane's share of one refresh: what that lane's installed
// files actually became. Each lane carries its own revision rather than
// inheriting the top-level one, because the whole point of reporting lanes
// separately is to be able to see them disagree — a lane that was skipped or
// failed has no revision, and saying it had the seed's would be the error this
// reporting exists to catch.
type laneRefresh struct {
	Role     string   `json:"role"`
	State    string   `json:"state"`
	Revision string   `json:"revision,omitempty"`
	Added    []string `json:"added"`
	Updated  []string `json:"updated"`
	Removed  []string `json:"removed"`
	// Error is why this lane does not hold the seed, empty when it does.
	Error string `json:"error,omitempty"`
}

const (
	// laneRefreshSkipped is a lane that could not be written to now and was
	// not: it is being frozen, or it is awaiting a restore that will seed it.
	// Its next boot or restore installs the marketplace anyway (ensureHome),
	// so this is a lane that will catch up, as distinct from one that tried
	// and could not.
	laneRefreshSkipped = "skipped"
	// laneRefreshFailed is a lane whose install was attempted and errored. Its
	// files are whatever the failed sync left, which is why it is never
	// reported with a revision.
	laneRefreshFailed = "failed"
)

// pluginSeed is one read of the marketplace: the sidecar cloned once, and this
// is what that clone held. A refresh fetches exactly one of these and installs
// it into every lane of the pod — which is what makes "both lanes are at the
// same revision" a fact about one clone rather than two refreshes that happened
// to agree.
type pluginSeed struct {
	// configured is false when this pod has no marketplace to refresh at all.
	// Such a seed installs nothing anywhere rather than syncing every lane's
	// skills away.
	configured bool
	sidecar    codexSidecar
}

// pluginRefresher is an agentCLI whose platform plugins can be fetched again
// in a running session. Fetching and installing are separate because a pod can
// have more than one lane to install into: one fetch answers "what does the
// marketplace hold now", and the install is done once per lane's HOME.
type pluginRefresher interface {
	fetchPluginSeed() (pluginSeed, error)
	installPluginSeed(homeDir string, seed pluginSeed) (pluginRefresh, error)
}

var (
	errPluginRefreshUnsupported = errors.New("this workload has no platform plugins to refresh")
	errPluginRefreshBusy        = errors.New("a turn is running or queued; refresh plugins between turns")
	errPluginRefreshRunning     = errors.New("a plugin refresh is already running")
	errPluginRefreshFailed      = errors.New("plugin marketplace refresh failed")
	errPluginRefreshNoTurn      = errors.New("no turn is running; the in-turn refresh is for the running turn's own call")
	errPluginRefreshTurnLimit   = errors.New("this turn already refreshed the plugin skills; refresh again in a later turn")
)

var _ pluginRefresher = codexCLI{}

// fetchPluginSeed asks the sidecar to clone the marketplace again and reads the
// result once. Nothing is written to any lane here: a fetch that fails leaves
// every lane's skills exactly as they were, which is why a refresh that cannot
// read a new seed is an error before it is a change.
func (c codexCLI) fetchPluginSeed() (pluginSeed, error) {
	if c.k3sProxyURL == "" {
		return pluginSeed{}, nil
	}
	refresh := c.refreshSidecar
	if refresh == nil {
		refresh = postCodexSidecarRefresh
	}
	result, err := refresh(c.k3sProxyURL)
	if err != nil {
		return pluginSeed{}, err
	}
	if result.State == miniMaxSeedStateUnconfigured {
		return pluginSeed{}, nil
	}
	probe := c.probeSidecar
	if probe == nil {
		probe = func(proxyURL string) (codexSidecar, error) {
			return fetchCodexSidecar(proxyURL, codexSidecarWait)
		}
	}
	// Unlike a boot, a refresh that cannot read the new seed keeps the skills
	// the session has rather than syncing them away.
	sidecar, err := probe(c.k3sProxyURL)
	if err != nil {
		return pluginSeed{}, fmt.Errorf("%w: read the refreshed seed: %v", errPluginRefreshFailed, err)
	}
	return pluginSeed{configured: true, sidecar: sidecar}, nil
}

// installPluginSeed makes one lane's HOME hold the skills of a seed already
// fetched. It takes the seed rather than fetching its own, so two lanes of one
// pod cannot end up at two revisions: there is one clone, and this is applied
// to each lane from it.
func (c codexCLI) installPluginSeed(homeDir string, seed pluginSeed) (pluginRefresh, error) {
	return installSkillsSeed(codexSkillsDir(homeDir), seed, c.log())
}

// installSkillsSeed syncs a fetched seed into one lane's skills directory,
// wherever that lane's CLI looks for skills.
func installSkillsSeed(skillsDir string, seed pluginSeed, logger *slog.Logger) (pluginRefresh, error) {
	if !seed.configured {
		return pluginRefresh{State: miniMaxSeedStateUnconfigured, Added: []string{}, Updated: []string{}, Removed: []string{}}, nil
	}
	changes, err := syncCodexSkills(skillsDir, codexSkillsFromSeed(seed.sidecar.plugins, logger), logger)
	if err != nil {
		return pluginRefresh{}, err
	}
	return pluginRefresh{
		State:    miniMaxSeedStateReady,
		Revision: seed.sidecar.revision,
		Added:    nonNil(changes.Added),
		Updated:  nonNil(changes.Updated),
		Removed:  nonNil(changes.Removed),
	}, nil
}

func nonNil(names []string) []string {
	if names == nil {
		return []string{}
	}
	return names
}

func postCodexSidecarRefresh(proxyURL string) (miniMaxRefreshResult, error) {
	client := &http.Client{Timeout: codexPluginRefreshTimeout}
	resp, err := client.Post(strings.TrimRight(proxyURL, "/")+miniMaxPluginRefreshPath, "application/json", nil)
	if err != nil {
		return miniMaxRefreshResult{}, fmt.Errorf("%w: %v", errPluginRefreshFailed, err)
	}
	defer resp.Body.Close()
	var result miniMaxRefreshResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result); err != nil {
		return miniMaxRefreshResult{}, fmt.Errorf("%w: sidecar answered %d without a result", errPluginRefreshFailed, resp.StatusCode)
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return result, nil
	case http.StatusConflict:
		return result, fmt.Errorf("%w: %s", errPluginRefreshRunning, result.Error)
	default:
		return result, fmt.Errorf("%w: %s", errPluginRefreshFailed, result.Error)
	}
}

func shortRevision(revision string) string {
	if len(revision) > codexRevisionDisplayChars {
		return revision[:codexRevisionDisplayChars]
	}
	return revision
}

// pluginChangeSummary names what a refresh did to one set of installed files,
// empty when it did nothing to them.
func pluginChangeSummary(added, updated, removed []string) string {
	var parts []string
	for _, group := range []struct {
		kind  string
		names []string
	}{{codexSkillChangeAdded, added}, {codexSkillChangeUpdated, updated}, {codexSkillChangeRemoved, removed}} {
		if len(group.names) > 0 {
			parts = append(parts, group.kind+" "+strings.Join(group.names, ", "))
		}
	}
	return strings.Join(parts, "; ")
}

// pluginRefreshLaneNote is what one lane's transcript says about the other lane
// of its pod. A lane is told about its peer because one call refreshes both: a
// model that refreshed its skills and then hands work to the other lane would
// otherwise have to assume that lane is reading the same rules, and the whole
// reason this note exists is that it was not.
func pluginRefreshLaneNote(lane laneRefresh) string {
	switch lane.State {
	case miniMaxSeedStateReady:
		if summary := pluginChangeSummary(lane.Added, lane.Updated, lane.Removed); summary != "" {
			return "the " + lane.Role + " lane: " + summary
		}
		return "the " + lane.Role + " lane: no changes"
	case laneRefreshSkipped:
		return "the " + lane.Role + " lane did not take it (" + lane.Error + "); its next start installs it"
	case laneRefreshFailed:
		return "the " + lane.Role + " lane could not take it (" + lane.Error + ")"
	default:
		return "the " + lane.Role + " lane has no plugin marketplace"
	}
}

// pluginRefreshNotice is the transcript line a refresh leaves for the user. peer
// is the pod's other lane when there is one, so the line a lane leaves says
// what happened to that lane's files and what happened to its peer's — never
// the two added together, which would describe a set of files that does not
// exist anywhere.
func pluginRefreshNotice(result pluginRefresh, peer *laneRefresh) string {
	if result.State == miniMaxSeedStateUnconfigured {
		return "\n[session-platform: this session has no plugin marketplace to refresh]\n"
	}
	revision := ""
	if result.Revision != "" {
		revision = " at " + shortRevision(result.Revision)
	}
	summary := pluginChangeSummary(result.Added, result.Updated, result.Removed)
	if summary == "" {
		summary = "no changes"
	}
	if peer != nil {
		summary += "; " + pluginRefreshLaneNote(*peer)
	}
	return "\n[session-platform: plugin skills refreshed" + revision + " — " + summary + "]\n"
}
