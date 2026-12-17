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
)

func TestSessionRoutesRelayTicketsAndOldAgentPages(t *testing.T) {
	for _, old := range []bool{true, false} {
		t.Run(map[bool]string{true: "old-agent", false: "current-agent"}[old], func(t *testing.T) {
			const ticket = "epoch-8"
			const payload = "progress\nfinal\n"
			const cursor = 321
			outcome := map[string]any{"ticket": ticket, "epoch": "epoch", "seq": 14, "state": "done", "status": "ok", "ended_at": "2026-11-30T01:00:00Z", "final_answer": "final"}
			pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				switch r.URL.Path {
				case "/write":
					body = map[string]any{"status": "queued"}
					if !old {
						body["ticket"] = ticket
						body["accepted_seq"] = 14
					}
				case "/read":
					if r.URL.Query().Get("offset") != "38" {
						t.Error("offset lost")
					}
					body = map[string]any{"payload": payload, "nextOffset": cursor}
					if !old {
						if r.URL.Query().Get("ticket") == ticket {
							body["turn"] = outcome
						} else {
							body["turns"] = []any{outcome}
						}
					}
				default:
					http.NotFound(w, r)
					return
				}
				_ = json.NewEncoder(w).Encode(body)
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
			sess := createForTest(t, server, "receipt-test")
			_, err := cs.CoreV1().Pods("sessions").Create(context.Background(), &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: sess.Pod}, Status: corev1.PodStatus{Phase: corev1.PodRunning, PodIP: host}}, metav1.CreateOptions{})
			if err != nil {
				t.Fatal(err)
			}
			call := func(operation, body string) map[string]any {
				t.Helper()
				resp, err := http.Post(server.URL+"/api/v1/sessions/"+sess.ID+"/"+operation, "application/json", strings.NewReader(body))
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				var got map[string]any
				if err := json.NewDecoder(resp.Body).Decode(&got); err != nil || resp.StatusCode != 200 {
					t.Fatalf("%s: %v, HTTP %d %v", operation, err, resp.StatusCode, got)
				}
				if got["session"].(map[string]any)["id"] != sess.ID {
					t.Fatal("routed session differs")
				}
				return got
			}
			write := call("write", `{"payload":"hello"}`)
			page := call("read", `{"offset":38}`)
			specific := call("read", `{"offset":38,"ticket":"epoch-8"}`)
			for _, p := range []map[string]any{page, specific} {
				if p["payload"] != payload || p["nextOffset"] != float64(cursor) {
					t.Fatal("page or cursor changed", p)
				}
			}
			if old {
				if write["ticket"] != nil || write["accepted_seq"] != nil || page["turns"] != nil || specific["turn"] != nil {
					t.Fatal("old image acquired an outcome")
				}
				return
			}
			if write["ticket"] != ticket || write["accepted_seq"] != float64(14) {
				t.Fatal("receipt lost", write)
			}
			for _, turn := range []any{specific["turn"], page["turns"].([]any)[0]} {
				v := turn.(map[string]any)
				if v["ticket"] != write["ticket"] || v["seq"] != write["accepted_seq"] || v["final_answer"] != "final" || v["ended_at"] != outcome["ended_at"] {
					t.Fatal("outcome not preserved", v)
				}
			}
		})
	}
}
