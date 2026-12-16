package agent_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// noticePod answers the review answer write and the monitor view with fixed
// bodies, the way a pod on one image or another would.
func noticePod(t *testing.T, stored, monitor string) *agent.HTTPClient {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /work/review-answers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(stored))
	})
	mux.HandleFunc("GET /work/monitor", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(monitor))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	host, portStr, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	port, _ := strconv.Atoi(portStr)
	cs := fake.NewSimpleClientset(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "sess-n", Namespace: "sessions"},
		Status:     corev1.PodStatus{Phase: corev1.PodRunning, PodIP: host},
	})
	return agent.NewHTTPClient(cs, "sessions", agent.WithPort(port))
}

const noticeTurn = `"turn":{"id":7,"task_id":"t1","request":"승인","origin":"review_answer","choices":[],"artifacts":[],"requested_at":"x"},"replayed":false`

// A pod on an older image still reports what became of its notice ("notice",
// or "relay" before that) and the monitor view's queue. Those fields are no
// longer part of the answer; they are ignored rather than refused, so a store
// or a read against a pod that has not restarted yet still succeeds.
func TestAnOlderPodsNoticeFieldsAreIgnored(t *testing.T) {
	for name, body := range map[string]string{
		"current":    `{` + noticeTurn + `}`,
		"notice pod": `{` + noticeTurn + `,"notice":{"state":"pending","attempts":2}}`,
		"relay pod":  `{` + noticeTurn + `,"relay":{"state":"accepted","attempts":1}}`,
	} {
		c := noticePod(t, body, `{"paired":true,"lane":{"observed":true},"queue":{"durable":true,"notices":[{"turn_id":3}]}}`)
		stored, err := c.CreateReviewAnswer(context.Background(), "sess-n",
			session.ReviewAnswerInput{ID: "a1", TaskID: "t1", Text: "승인", Author: "u"})
		if err != nil || stored.Turn.ID != 7 || stored.Replayed {
			t.Fatalf("%s: stored = %+v, %v", name, stored, err)
		}
		view, err := c.WorkMonitor(context.Background(), "sess-n")
		if err != nil || !view.Paired || view.Lane == nil || !view.Lane.Observed {
			t.Fatalf("%s: view = %+v, %v", name, view, err)
		}
	}
}
