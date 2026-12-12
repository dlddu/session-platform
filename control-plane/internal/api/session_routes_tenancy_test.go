package api_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// sessionRoutePrefix is the shape of a route that names one session.
const sessionRoutePrefix = "/api/v1/sessions/{id}"

// unguardedSessionRoutes are the session-id routes registered outside
// sessionRoute, each with the reason it checks visibility itself.
var unguardedSessionRoutes = map[string]string{
	"POST /api/v1/sessions/{id}/recover": "the record may be gone; visibility comes from the manifest's tenant",
}

// registeredSessionRoutes reads this package's sources and returns the
// patterns passed to sessionRoute and to mux.HandleFunc that name one session.
func registeredSessionRoutes(t *testing.T) (guarded, unguarded []string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "api", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			for _, arg := range call.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				pattern, err := strconv.Unquote(lit.Value)
				if err != nil || !strings.Contains(pattern, sessionRoutePrefix) {
					continue
				}
				switch sel.Sel.Name {
				case "sessionRoute":
					guarded = append(guarded, pattern)
				default:
					unguarded = append(unguarded, pattern)
				}
			}
			return true
		})
	}
	return guarded, unguarded
}

// Constraint C7 (docs/constraints.md), AC-K2: every route that names a session
// is registered behind the tenant check, so a new one cannot forget it.
func TestSessionRoutesAreRegisteredBehindTheTenantCheck(t *testing.T) {
	guarded, unguarded := registeredSessionRoutes(t)
	if len(guarded) == 0 {
		t.Fatal("found no sessionRoute registrations; the source scan is broken")
	}
	for _, pattern := range unguarded {
		if _, ok := unguardedSessionRoutes[pattern]; !ok {
			t.Errorf("%q is registered outside sessionRoute; register it with sessionRoute or add it to unguardedSessionRoutes with the reason it checks visibility itself", pattern)
		}
	}
}

// Every guarded session route answers another tenant's session exactly like a
// missing one — same status, same body — before it looks at anything else in
// the request (AC-K2). Comparing bodies matters: a route that skipped the check
// could still answer 404 for a reason of its own, such as an unknown question.
func TestEverySessionRouteHidesOtherTenantsSessions(t *testing.T) {
	srv := newTenantServer(t)
	owned := mustCreate(t, srv, "alpha", map[string]any{"name": "a1", "workloadType": "shell"})
	const missingID = "00000000000000000000000000000000"
	guarded, _ := registeredSessionRoutes(t)
	for _, pattern := range guarded {
		method, path, _ := strings.Cut(pattern, " ")
		for strings.Contains(strings.Replace(path, "{id}", "", 1), "{") {
			rest := strings.Replace(path, "{id}", "\x00", 1)
			open := strings.Index(rest, "{")
			end := strings.Index(rest[open:], "}") + open
			path = strings.Replace(rest[:open]+"x"+rest[end+1:], "\x00", "{id}", 1)
		}
		missResp, missBody := tenantCall(t, srv, method, strings.Replace(path, "{id}", missingID, 1), "beta", map[string]any{})
		if missResp.StatusCode != http.StatusNotFound {
			t.Errorf("%s for a missing session = %d %s, want 404", pattern, missResp.StatusCode, missBody)
			continue
		}
		resp, body := tenantCall(t, srv, method, strings.Replace(path, "{id}", owned.ID, 1), "beta", map[string]any{})
		if resp.StatusCode != missResp.StatusCode || string(body) != string(missBody) {
			t.Errorf("%s as another tenant = %d %s, want the missing-session answer %d %s", pattern, resp.StatusCode, body, missResp.StatusCode, missBody)
		}
		if resp, body := tenantCall(t, srv, method, strings.Replace(path, "{id}", owned.ID, 1), "nobody", map[string]any{}); resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s as an unknown caller = %d %s, want 403", pattern, resp.StatusCode, body)
		}
	}
}
