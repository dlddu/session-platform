// The monitor's regular round over the REST surface (AC-P5): read it, turn it
// on, turn it off.
//
// It sits under work/monitor because it is the same subject as AC-N16 — the
// lane that writes the work records — but it answers the other half of it. The
// monitor view says what the lane is doing now; this says whether it is coming
// back, which is the thing a person actually decides on.
//
// The switch is a PUT rather than two verbs ("enable"/"disable"), because what
// the caller states is the state it wants and repeating it has to be safe: a
// screen whose button was pressed twice, or a client retrying a reply it never
// saw, must not end up having toggled the round.
package api

import (
	"context"
	"net/http"

	"github.com/dlddu/session-platform/control-plane/internal/session"
	"github.com/dlddu/session-platform/control-plane/internal/tenancy"
)

// monitorRoundManager is the manager capability behind AC-P5. It is not part of
// session.Manager, so a manager without it answers 501 rather than failing to
// compile every other implementation of that interface.
type monitorRoundManager interface {
	WorkMonitorRound(ctx context.Context, id string) (session.WorkMonitorRound, error)
	SetWorkMonitorRound(
		ctx context.Context, id string, sw session.WorkMonitorRoundSwitch,
	) (session.WorkMonitorRound, error)
}

// readWorkMonitorRound answers whether the session's regular monitoring round
// is on, how often it runs and when it next runs.
//
// It takes no parameters, like the monitor read beside it: the answer is about
// the one monitoring lane of the session in the path, and the route is scoped by
// that id, so there is nothing here that could be aimed at another person's
// session.
func (a *API) readWorkMonitorRound(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	mgr, ok := a.mgr.(monitorRoundManager)
	if !ok {
		writeErr(w, session.ErrWorkUnsupported)
		return
	}
	view, err := mgr.WorkMonitorRound(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, view)
}

// setWorkMonitorRound turns the round on at an interval, or off, and answers
// with the round as the scheduler holds it afterwards.
//
// The answer is the scheduler's own, not an echo of the request. That is what
// lets a screen show one state rather than two: whatever it displays after a
// press is what the platform is actually holding, including an interval the
// platform chose because the request named none.
func (a *API) setWorkMonitorRound(w http.ResponseWriter, r *http.Request, _ tenancy.Caller) {
	var sw session.WorkMonitorRoundSwitch
	if err := decodeRequestBody(r.Body, &sw, true); err != nil {
		writeErr(w, err)
		return
	}
	mgr, ok := a.mgr.(monitorRoundManager)
	if !ok {
		writeErr(w, session.ErrWorkUnsupported)
		return
	}
	view, err := mgr.SetWorkMonitorRound(r.Context(), r.PathValue("id"), sw)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(r.Context(), w, http.StatusOK, view)
}
