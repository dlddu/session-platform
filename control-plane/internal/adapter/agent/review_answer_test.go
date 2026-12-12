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

// reviewAnswerPod serves the agent's write under the given paths only, the way
// an image from before or after the rename would.
func reviewAnswerPod(t *testing.T, paths ...string) (*agent.HTTPClient, *[]string) {
	t.Helper()
	var hits []string
	mux := http.NewServeMux()
	for _, path := range paths {
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			hits = append(hits, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"turn":{"id":7,"task_id":"t1","request":"승인","origin":"review_answer","choices":[],"artifacts":[],"requested_at":"x"},"replayed":false}`))
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	host, portStr, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	port, _ := strconv.Atoi(portStr)
	cs := fake.NewSimpleClientset(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "sess-ra", Namespace: "sessions"},
		Status:     corev1.PodStatus{Phase: corev1.PodRunning, PodIP: host},
	})
	return agent.NewHTTPClient(cs, "sessions", agent.WithPort(port)), &hits
}

// A pod on the current image takes the answer under its own name.
func TestCreateReviewAnswerUsesTheNewRoute(t *testing.T) {
	c, hits := reviewAnswerPod(t, "/work/review-answers")
	stored, err := c.CreateReviewAnswer(context.Background(), "sess-ra",
		session.ReviewAnswerInput{ID: "a1", TaskID: "t1", Text: "승인", Author: "u"})
	if err != nil || stored.Turn.ID != 7 {
		t.Fatalf("store = %+v, %v", stored, err)
	}
	if len(*hits) != 1 || (*hits)[0] != "/work/review-answers" {
		t.Fatalf("hits = %v, want only the new route", *hits)
	}
}

// A pod still on an image from before the rename answers a plain 404 for the
// new name, and the same write goes through under the old one.
func TestCreateReviewAnswerFallsBackForAnOlderPod(t *testing.T) {
	c, hits := reviewAnswerPod(t, "/work/requests")
	stored, err := c.CreateReviewAnswer(context.Background(), "sess-ra",
		session.ReviewAnswerInput{ID: "a1", TaskID: "t1", Text: "승인", Author: "u"})
	if err != nil || stored.Turn.ID != 7 {
		t.Fatalf("store = %+v, %v", stored, err)
	}
	if len(*hits) != 1 || (*hits)[0] != "/work/requests" {
		t.Fatalf("hits = %v, want the old route once", *hits)
	}
}
