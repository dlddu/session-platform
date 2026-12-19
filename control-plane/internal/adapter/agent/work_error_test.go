package agent

import (
	"errors"
	"net/http"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// A refused review answer is classified by the slot's own code. task_closed is
// an answer to a finished task and not_in_review one to a task nobody asked
// anything of (AC-N7): the task is right as it is, so both are a conflict to
// report, not a stale screen to re-read.
func TestWorkWriteErrorClassifiesByCode(t *testing.T) {
	for code, want := range map[string]error{
		"stale_choice":     session.ErrWorkChoiceStale,
		"task_closed":      session.ErrConflict,
		"not_in_review":    session.ErrConflict,
		"conflict":         session.ErrConflict,
		"not_found":        session.ErrNotFound,
		"invalid_argument": session.ErrInvalidInput,
	} {
		err := workWriteError("pod-1", http.StatusConflict, []byte(`{"code":"`+code+`","error":"refused"}`))
		if !errors.Is(err, want) {
			t.Errorf("%s classified as %v, want %v", code, err, want)
		}
		if code == "task_closed" && errors.Is(err, session.ErrWorkChoiceStale) {
			t.Errorf("a finished task was reported as a stale screen: %v", err)
		}
	}
}
