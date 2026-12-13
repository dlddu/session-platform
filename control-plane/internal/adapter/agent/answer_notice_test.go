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

// The review answer notice comes back under its name from a current pod, and
// under the old name "relay" from a pod started before the rename. Both reach
// the caller as Notice; neither is dropped as "no notice was due".
func TestReviewAnswerNoticeIsReadUnderEitherName(t *testing.T) {
	for name, body := range map[string]string{
		"current": `{` + noticeTurn + `,"notice":{"state":"pending","attempts":2}}`,
		"old pod": `{` + noticeTurn + `,"relay":{"state":"pending","attempts":2}}`,
	} {
		c := noticePod(t, body, `{}`)
		stored, err := c.CreateReviewAnswer(context.Background(), "sess-n",
			session.ReviewAnswerInput{ID: "a1", TaskID: "t1", Text: "승인", Author: "u"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if stored.Notice == nil || stored.Notice.State != session.WorkNoticePending || stored.Notice.Attempts != 2 {
			t.Fatalf("%s: notice = %+v", name, stored.Notice)
		}
	}
	c := noticePod(t, `{`+noticeTurn+`}`, `{}`)
	stored, err := c.CreateReviewAnswer(context.Background(), "sess-n",
		session.ReviewAnswerInput{ID: "a1", TaskID: "t1", Text: "승인", Author: "u"})
	if err != nil || stored.Notice != nil {
		t.Fatalf("an answer with no notice = %+v, %v", stored.Notice, err)
	}
}

// The monitor view's queue rows come back as "notices" from a current pod and
// as "handovers" from an older one; both are the same rows.
func TestMonitorViewNoticesAreReadUnderEitherName(t *testing.T) {
	for name, key := range map[string]string{"current": "notices", "old pod": "handovers"} {
		c := noticePod(t, `{}`, `{"paired":true,"queue":{"durable":true,"`+key+
			`":[{"turn_id":3,"task_id":"t1","state":"delivered","outcome":"waiting","attempts":1}],"waiting":1,"total":1}}`)
		view, err := c.WorkMonitor(context.Background(), "sess-n")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if view.Queue == nil || len(view.Queue.Notices) != 1 || view.Queue.Notices[0].TurnID != 3 {
			t.Fatalf("%s: queue = %+v", name, view.Queue)
		}
	}
}
