package api_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	authv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/api"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	"github.com/dlddu/session-platform/control-plane/internal/tenancy"
)

// AC-N7: the pod is told a message is the person's only when the caller's token
// proved the app's chat account. The accounts are the deployed shape: other
// sessions write as the K3s MCP, and the app's session tab has its own.
func TestOnlyTheChatAccountsMessagesArePassedOnAsThePersons(t *testing.T) {
	const header = "X-Session-Person-Message"
	var said []string
	pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/write" || r.URL.Path == "/steer" {
			said = append(said, r.URL.Path+" "+r.Header.Get(header))
		}
		_, _ = w.Write([]byte(`{"status":"applied","ticket":"e-1"}`))
	}))
	defer pod.Close()
	host, portText, _ := net.SplitHostPort(strings.TrimPrefix(pod.URL, "http://"))
	port, _ := strconv.Atoi(portText)

	cs := fake.NewSimpleClientset()
	cs.PrependReactor("create", "tokenreviews", func(action k8stesting.Action) (bool, runtime.Object, error) {
		review := action.(k8stesting.CreateAction).GetObject().(*authv1.TokenReview)
		review.Status = authv1.TokenReviewStatus{Authenticated: true, Audiences: []string{tenancy.DefaultAudience},
			User: authv1.UserInfo{Username: "system:serviceaccount:" + review.Spec.Token}}
		return true, review, nil
	})
	tenants, err := tenancy.Parse(`{"tenants":[
		{"name":"homelab-k3s-mcp","serviceAccounts":["homelab-k3s-mcp/homelab-k3s-mcp","pocket-aide/pocket-aide-sessions"],"workloadTypes":["*"]},
		{"name":"pocket-aide-chat","serviceAccounts":["pocket-aide/pocket-aide-chat"],"workloadTypes":["codex-chat"]}
	]}`)
	if err != nil {
		t.Fatal(err)
	}
	mgr := service.New(k8s.NewStubOrchestrator("sessions"), configmap.NewStore(cs, "sessions"),
		archive.NewStubCheckpointer(true), agent.NewHTTPClient(cs, "sessions", agent.WithPort(port)))
	mux := http.NewServeMux()
	api.New(mgr, api.WithTenancy(tenancy.NewTokenReviewResolver(cs, "", tenants), tenants),
		api.WithPersonChatAccounts("pocket-aide/pocket-aide-chat")).Routes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	create := func(tenant string) *session.Session {
		t.Helper()
		sess, err := mgr.Create(context.Background(), session.CreateRequest{Name: "chat", Tenant: tenant, WorkloadType: session.WorkloadTypeCodexManager})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cs.CoreV1().Pods("sessions").Create(context.Background(), &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: sess.Pod},
			Status: corev1.PodStatus{Phase: corev1.PodRunning, PodIP: host}}, metav1.CreateOptions{}); err != nil {
			t.Fatal(err)
		}
		return sess
	}
	chat, homelab := create("pocket-aide-chat"), create("homelab-k3s-mcp")

	for name, tt := range map[string]struct {
		sess   *session.Session
		token  string
		status int
		mark   string
	}{
		"the person's app":            {chat, "pocket-aide:pocket-aide-chat", http.StatusOK, "true"},
		"another session":             {chat, "homelab-k3s-mcp:homelab-k3s-mcp", http.StatusNotFound, ""},
		"no token":                    {chat, "", http.StatusOK, ""},
		"another session, own tenant": {homelab, "homelab-k3s-mcp:homelab-k3s-mcp", http.StatusOK, ""},
		"the app's session tab":       {homelab, "pocket-aide:pocket-aide-sessions", http.StatusOK, ""},
	} {
		for path, body := range map[string]string{"write": `{"payload":"2번"}`, "steer": `{"text":"2번"}`} {
			said = nil
			req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/sessions/"+tt.sess.ID+"/"+path, strings.NewReader(body))
			// A caller asking for the mark itself gets nothing for it.
			req.Header.Set(header, "true")
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != tt.status {
				t.Errorf("%s %s = %d, want %d", name, path, resp.StatusCode, tt.status)
			}
			if want := "/" + path + " " + tt.mark; tt.status == http.StatusOK && (len(said) != 1 || said[0] != want) {
				t.Errorf("%s %s reached the pod as %q, want %q", name, path, said, want)
			} else if tt.status != http.StatusOK && len(said) != 0 {
				t.Errorf("%s %s was refused and still reached the pod: %q", name, path, said)
			}
		}
	}
}
