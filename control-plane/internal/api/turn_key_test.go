package api_test

import (
	"context"
	"encoding/json"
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
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/api"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

func TestSessionRoutesRelayTheTurnKey(t *testing.T) {
	var calls []string
	pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path+"?"+r.URL.RawQuery)
		switch {
		case r.URL.Query().Get("turnKey") == "used":
			http.Error(w, "this turnKey already names a turn with a different prompt", http.StatusUnprocessableEntity)
		case r.URL.Path == "/write":
			_, _ = w.Write([]byte(`{"status":"done","ticket":"e-1","accepted_seq":2,"turn_key":"turn-754","replayed":true}`))
		default:
			_, _ = w.Write([]byte(`{"payload":"","nextOffset":0,"turn":{"turn_key":"turn-754","ticket":"e-1","epoch":"f","seq":2,"state":"done","status":"ok","final_answer":"done","cost_usd":0.25}}`))
		}
	}))
	defer pod.Close()
	host, portText, _ := net.SplitHostPort(strings.TrimPrefix(pod.URL, "http://"))
	port, _ := strconv.Atoi(portText)
	cs := fake.NewSimpleClientset()
	mgr := service.New(k8s.NewStubOrchestrator("sessions"), configmap.NewStore(cs, "sessions"), archive.NewStubCheckpointer(true), agent.NewHTTPClient(cs, "sessions", agent.WithPort(port)))
	mux := http.NewServeMux()
	api.New(mgr).Routes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	create := func(workload session.WorkloadType) *session.Session {
		t.Helper()
		sess, err := mgr.Create(context.Background(), session.CreateRequest{Name: "key-" + string(workload), WorkloadType: workload})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cs.CoreV1().Pods("sessions").Create(context.Background(), &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: sess.Pod}, Status: corev1.PodStatus{Phase: corev1.PodRunning, PodIP: host}}, metav1.CreateOptions{}); err != nil {
			t.Fatal(err)
		}
		return sess
	}
	call := func(sess *session.Session, operation, body string, want int) map[string]any {
		t.Helper()
		resp, err := http.Post(server.URL+"/api/v1/sessions/"+sess.ID+"/"+operation, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var got map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&got); err != nil || resp.StatusCode != want {
			t.Fatalf("%s %s: %v, HTTP %d %v, want %d", operation, body, err, resp.StatusCode, got, want)
		}
		return got
	}

	worker := create(session.WorkloadTypeClaudeCode)
	write := call(worker, "write", `{"payload":"do it","turnKey":"turn-754"}`, http.StatusOK)
	if write["turn_key"] != "turn-754" || write["replayed"] != true || write["ticket"] != "e-1" || write["accepted_seq"] != float64(2) {
		t.Fatalf("keyed write = %v", write)
	}
	turn, _ := call(worker, "read", `{"offset":0,"turnKey":"turn-754"}`, http.StatusOK)["turn"].(map[string]any)
	if turn["turn_key"] != "turn-754" || turn["state"] != "done" || turn["final_answer"] != "done" || turn["cost_usd"] != 0.25 {
		t.Fatalf("keyed read = %v", turn)
	}
	if want := []string{"/write?turnKey=turn-754", "/read?offset=0&turnKey=turn-754"}; strings.Join(calls, " ") != strings.Join(want, " ") {
		t.Fatalf("pod saw %v, want %v", calls, want)
	}
	call(worker, "write", `{"payload":"other","turnKey":"used"}`, http.StatusBadRequest)

	calls = nil
	shell := create(session.WorkloadTypeShell)
	call(worker, "write", `{"payload":"x","turnKey":"not a key"}`, http.StatusBadRequest)
	call(worker, "read", `{"offset":0,"turnKey":"turn-754","ticket":"e-1"}`, http.StatusBadRequest)
	call(shell, "write", `{"payload":"ls\n","turnKey":"turn-754"}`, http.StatusBadRequest)
	call(shell, "read", `{"offset":0,"turnKey":"turn-754"}`, http.StatusBadRequest)
	if len(calls) != 0 {
		t.Fatalf("a refused call reached the pod: %v", calls)
	}
}
