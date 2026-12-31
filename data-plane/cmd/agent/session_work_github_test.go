package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const (
	gitHubTestRepo  = "/repos/dlddu/a"
	gitHubTestSHA   = "1861e6e1516b6d46a66538a96206af1d5c16df7e"
	gitHubTestOther = "2222222222222222222222222222222222222222"
	gitHubTestToken = "ghs_0123456789abcdefghijklmnop"
)

type gitHubAnswer struct {
	status int
	body   any
}

type gitHubPlane struct {
	t       *testing.T
	s       *managerWorkDB
	answers map[string]gitHubAnswer
	issued  []map[string]any
	refuse  string
	reads   []string
}

func gitHubOK(body any) gitHubAnswer { return gitHubAnswer{http.StatusOK, body} }

func gitHubMessage(status int, message string) gitHubAnswer {
	return gitHubAnswer{status, map[string]any{"message": message}}
}

func newGitHubPlane(t *testing.T) *gitHubPlane {
	t.Helper()
	s, _ := newTestManagerWorkDB(t)
	p := &gitHubPlane{t: t, s: s, answers: map[string]gitHubAnswer{
		gitHubTestRepo: gitHubOK(map[string]any{"default_branch": "main"}),
	}}
	gateway := httptest.NewServer(http.HandlerFunc(p.serveK3S))
	t.Cleanup(gateway.Close)
	api := httptest.NewServer(http.HandlerFunc(p.serveGitHub))
	t.Cleanup(api.Close)
	s.workerEndpoint, s.gitHubAPI = gateway.URL, api.URL
	return p
}

func (p *gitHubPlane) serveK3S(w http.ResponseWriter, r *http.Request) {
	var call struct {
		ID     json.RawMessage
		Params struct {
			Name      string
			Arguments map[string]any
		}
	}
	if err := json.NewDecoder(r.Body).Decode(&call); err != nil || call.Params.Name != githubTokenTool {
		p.t.Errorf("unexpected K3s MCP call %q: %v", call.Params.Name, err)
	}
	p.issued = append(p.issued, call.Params.Arguments)
	text := "# Expires at: 2099-01-01T00:00:00Z\nGITHUB_TOKEN=" + gitHubTestToken
	if p.refuse != "" {
		text = p.refuse
	}
	writeJSONRPCResult(w, call.ID, map[string]any{"isError": p.refuse != "",
		"content": []any{map[string]any{"type": "text", "text": text}}})
}

func (p *gitHubPlane) serveGitHub(w http.ResponseWriter, r *http.Request) {
	p.reads = append(p.reads, r.URL.Path)
	if r.Method != http.MethodGet {
		p.t.Errorf("%s %s: a read tool wrote", r.Method, r.URL.Path)
	}
	if r.Header.Get("Authorization") != "Bearer "+gitHubTestToken {
		p.t.Errorf("%s was read without the issued token", r.URL.Path)
	}
	answer, ok := p.answers[r.URL.Path+"?page="+r.URL.Query().Get("page")]
	if !ok {
		answer, ok = p.answers[r.URL.Path]
	}
	if !ok {
		answer = gitHubMessage(http.StatusInternalServerError, "unforeseen "+r.URL.Path)
	}
	w.WriteHeader(answer.status)
	_ = json.NewEncoder(w).Encode(answer.body)
}

func (p *gitHubPlane) call(name string, args map[string]any) (map[string]any, bool) {
	p.t.Helper()
	params, _ := json.Marshal(map[string]any{"name": name, "arguments": args})
	result, rpcErr := p.s.callTool(p.t.Context(), workCaller{lane: laneMonitor, incarnation: "m1"}, params)
	if rpcErr != nil {
		p.t.Fatalf("%s: %s", name, rpcErr.Message)
	}
	envelope := result.(map[string]any)
	text := envelope["content"].([]map[string]any)[0]["text"].(string)
	if strings.Contains(text, "ghs_") {
		p.t.Errorf("%s returned the token: %s", name, text)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		p.t.Fatalf("%s: %v in %s", name, err, text)
	}
	return payload, envelope["isError"].(bool)
}

func (p *gitHubPlane) pull() (map[string]any, bool) {
	p.t.Helper()
	return p.call(gitHubPullRequestTool, map[string]any{"repository": "dlddu/a", "number": 7})
}

func (p *gitHubPlane) commit(sha string) (map[string]any, bool) {
	p.t.Helper()
	return p.call(gitHubCommitTool, map[string]any{"repository": "dlddu/a", "sha": sha})
}

func gitHubPullBody(number int, state, mergedAt, head string) map[string]any {
	body := map[string]any{"number": number, "title": "t", "html_url": "u", "state": state, "merged_at": nil,
		"commits": 2, "merge_commit_sha": "trial", "base": map[string]any{"ref": "main"},
		"head": map[string]any{"ref": "feat/x", "sha": head, "repo": nil}}
	if mergedAt != "" {
		body["merged_at"] = mergedAt
	}
	return body
}

func (p *gitHubPlane) checks(runs, statuses []any) {
	p.answers[gitHubTestRepo+"/commits/"+gitHubTestSHA+"/check-runs"] = gitHubOK(map[string]any{"total_count": len(runs), "check_runs": runs})
	p.answers[gitHubTestRepo+"/commits/"+gitHubTestSHA+"/status"] = gitHubOK(map[string]any{"total_count": len(statuses), "statuses": statuses})
}

func gitHubTexts(value any) []string {
	out := []string{}
	list, _ := value.([]any)
	for _, item := range list {
		text, _ := item.(string)
		out = append(out, text)
	}
	return out
}

func TestAPullRequestIsReadAsItIsNow(t *testing.T) {
	for want, body := range map[string]map[string]any{
		gitHubPullOpen:   gitHubPullBody(7, "open", "", gitHubTestSHA),
		gitHubPullMerged: gitHubPullBody(7, "closed", "2026-12-07T01:21:03Z", gitHubTestSHA),
		gitHubPullClosed: gitHubPullBody(7, "closed", "", gitHubTestSHA),
	} {
		p := newGitHubPlane(t)
		p.answers[gitHubTestRepo+"/pulls/7"] = gitHubOK(body)
		p.checks(nil, nil)
		pr, failed := p.pull()
		if failed || pr["found"] != true || pr["state"] != want || pr["head_sha"] != gitHubTestSHA {
			t.Errorf("%s: %v", want, pr)
		}
		if _, has := pr["merge_commit_sha"]; has != (want == gitHubPullMerged) {
			t.Errorf("%s: merge_commit_sha present = %v; the trial merge of an unmerged one is on no branch", want, has)
		}
	}
}

func TestTheChecksOfTheHeadAreSummarised(t *testing.T) {
	run := func(status, conclusion string) any {
		return map[string]any{"name": "run", "status": status, "conclusion": conclusion}
	}
	status := func(state string) any { return map[string]any{"context": "status", "state": state} }
	for name, c := range map[string]struct {
		runs, statuses []any
		want           string
	}{
		"passed":          {[]any{run("completed", "success"), run("completed", "skipped"), run("completed", "neutral")}, []any{status("success")}, gitHubChecksSuccess},
		"running":         {[]any{run("completed", "success"), run("in_progress", "")}, nil, gitHubChecksPending},
		"cancelled":       {[]any{run("completed", "cancelled"), run("queued", "")}, nil, gitHubChecksFailure},
		"timed out":       {[]any{run("completed", "timed_out")}, nil, gitHubChecksFailure},
		"status pending":  {[]any{run("completed", "success")}, []any{status("pending")}, gitHubChecksPending},
		"status error":    {nil, []any{status("error")}, gitHubChecksFailure},
		"nothing has run": {nil, nil, gitHubChecksNone},
	} {
		p := newGitHubPlane(t)
		p.answers[gitHubTestRepo+"/pulls/7"] = gitHubOK(gitHubPullBody(7, "open", "", gitHubTestSHA))
		p.checks(c.runs, c.statuses)
		pr, _ := p.pull()
		checks := pr["checks"].(map[string]any)
		if checks["state"] != c.want || checks["total"] != float64(len(c.runs)+len(c.statuses)) {
			t.Errorf("%s: %v, want %s", name, checks, c.want)
		}
	}

	p := newGitHubPlane(t)
	p.answers[gitHubTestRepo+"/pulls/7"] = gitHubOK(gitHubPullBody(7, "open", "", gitHubTestSHA))
	p.checks(nil, nil)
	runs := gitHubTestRepo + "/commits/" + gitHubTestSHA + "/check-runs"
	p.answers[runs+"?page=1"] = gitHubOK(map[string]any{"total_count": 2, "check_runs": []any{run("completed", "success")}})
	p.answers[runs+"?page=2"] = gitHubOK(map[string]any{"total_count": 2, "check_runs": []any{}})
	if pr, _ := p.pull(); pr["checks"].(map[string]any)["state"] != gitHubChecksUnknown || len(gitHubTexts(pr["unverified"])) != 1 {
		t.Errorf("checks read in part are not a success: %v", pr)
	}
	p.answers[runs+"?page=1"] = gitHubMessage(http.StatusForbidden, "Resource not accessible by integration")
	if pr, failed := p.pull(); failed || pr["state"] != gitHubPullOpen || pr["checks"].(map[string]any)["state"] != gitHubChecksUnknown {
		t.Errorf("unreadable checks leave the rest readable: %v", pr)
	}
}

func (p *gitHubPlane) onGitHub(comparison string) {
	base := gitHubTestRepo + "/commits/" + gitHubTestSHA
	p.answers[base] = gitHubOK(map[string]any{"sha": gitHubTestSHA, "commit": map[string]any{"message": "head\n\nbody",
		"committer": map[string]any{"date": "2026-12-07T05:11:07Z"}}})
	p.answers[gitHubTestRepo+"/compare/main..."+gitHubTestSHA] = gitHubOK(map[string]any{"status": comparison})
	p.answers[base+"/pulls"] = gitHubOK([]any{})
	p.answers[base+"/branches-where-head"] = gitHubOK([]any{})
	p.answers["/search/issues"] = gitHubOK(map[string]any{"total_count": 0, "items": []any{}})
}

func gitHubFound(number int) gitHubAnswer {
	return gitHubOK(map[string]any{"total_count": 1, "items": []any{map[string]any{"number": number}}})
}

func TestACommitSaysWhatKeepsItOnGitHub(t *testing.T) {
	base := gitHubTestRepo + "/commits/" + gitHubTestSHA
	commits := func(shas ...string) gitHubAnswer {
		list := []any{}
		for _, sha := range shas {
			list = append(list, map[string]any{"sha": sha})
		}
		return gitHubOK(list)
	}
	for name, c := range map[string]struct {
		comparison string
		answers    map[string]gitHubAnswer
		want       []string
		pull       string
	}{
		"in the default branch": {"behind", nil, []string{"default_branch"}, ""},
		"its tip": {"identical", map[string]gitHubAnswer{base + "/branches-where-head": gitHubOK([]any{map[string]any{"name": "main"}})},
			[]string{"default_branch", "branch"}, ""},
		"only ahead of it":     {"ahead", nil, []string{}, ""},
		"nothing refers to it": {"diverged", nil, []string{}, ""},
		"squash merged":        {"diverged", map[string]gitHubAnswer{base + "/pulls": gitHubOK([]any{gitHubPullBody(303, "closed", "2026-12-07T01:21:03Z", gitHubTestOther)})}, []string{"pull_request"}, gitHubPullMerged},
		"closed without a merge": {"diverged", map[string]gitHubAnswer{"/search/issues": gitHubFound(307),
			gitHubTestRepo + "/pulls/307": gitHubOK(gitHubPullBody(307, "closed", "", gitHubTestSHA))}, []string{"pull_request"}, gitHubPullClosed},
		"inside a closed one": {"diverged", map[string]gitHubAnswer{"/search/issues": gitHubFound(307),
			gitHubTestRepo + "/pulls/307":         gitHubOK(gitHubPullBody(307, "closed", "", gitHubTestOther)),
			gitHubTestRepo + "/pulls/307/commits": commits(gitHubTestSHA, gitHubTestOther)}, []string{"pull_request"}, gitHubPullClosed},
		"only quoted in a description": {"diverged", map[string]gitHubAnswer{"/search/issues": gitHubFound(307),
			gitHubTestRepo + "/pulls/307":         gitHubOK(gitHubPullBody(307, "open", "", gitHubTestOther)),
			gitHubTestRepo + "/pulls/307/commits": commits(gitHubTestOther, gitHubTestOther)}, []string{}, ""},
	} {
		p := newGitHubPlane(t)
		p.onGitHub(c.comparison)
		for path, answer := range c.answers {
			p.answers[path] = answer
		}
		commit, failed := p.commit(gitHubTestSHA)
		if failed || commit["found"] != true || !slices.Equal(gitHubTexts(commit["kept_by"]), c.want) || commit["unverified"] != nil {
			t.Errorf("%s: %v, want kept_by %v", name, commit, c.want)
		}
		pulls, _ := commit["pull_requests"].([]any)
		if c.pull != "" && (len(pulls) != 1 || pulls[0].(map[string]any)["state"] != c.pull) {
			t.Errorf("%s: pull requests %v, want one %s", name, pulls, c.pull)
		}
	}
}

func TestAbsentOnGitHubIsNotTheSameAsUnread(t *testing.T) {
	p := newGitHubPlane(t)
	p.answers[gitHubTestRepo+"/pulls/7"] = gitHubMessage(http.StatusNotFound, "Not Found")
	p.answers[gitHubTestRepo+"/commits/bd6ed32"] = gitHubMessage(http.StatusUnprocessableEntity, "No commit found for SHA: bd6ed32")
	if pr, failed := p.pull(); failed || pr["found"] != false {
		t.Errorf("a number the repository lacks = %v", pr)
	}
	if commit, failed := p.commit("bd6ed32"); failed || commit["found"] != false || commit["kept_by"] == nil {
		t.Errorf("a commit never pushed = %v", commit)
	}

	for _, status := range []int{401, 403, 409, 422, 429, 500, 502} {
		p.answers[gitHubTestRepo+"/pulls/7"] = gitHubMessage(status, "something else")
		p.answers[gitHubTestRepo+"/commits/bd6ed32"] = gitHubMessage(status, "something else")
		if pr, failed := p.pull(); !failed {
			t.Errorf("%d read as %v", status, pr)
		}
		if commit, failed := p.commit("bd6ed32"); !failed {
			t.Errorf("%d read as %v", status, commit)
		}
	}

	p.answers[gitHubTestRepo] = gitHubMessage(http.StatusNotFound, "Not Found")
	p.answers[gitHubTestRepo+"/pulls/7"] = gitHubMessage(http.StatusNotFound, "Not Found")
	if pr, failed := p.pull(); !failed {
		t.Errorf("a repository that cannot be read says nothing about its pull requests: %v", pr)
	}

	p.answers[gitHubTestRepo] = gitHubOK(map[string]any{"default_branch": "main"})
	p.answers[gitHubTestRepo+"/commits/abcdef1"] = gitHubOK(map[string]any{"sha": gitHubTestSHA})
	if commit, failed := p.commit("abcdef1"); !failed {
		t.Errorf("a branch named like a short SHA answered for the commit: %v", commit)
	}
}

func TestACommitNamesWhatCouldNotBeRead(t *testing.T) {
	base := gitHubTestRepo + "/commits/" + gitHubTestSHA
	for path, what := range map[string]string{
		gitHubTestRepo + "/compare/main..." + gitHubTestSHA: "on_default_branch",
		base + "/pulls":               "pull_requests",
		base + "/branches-where-head": "branch_tips",
		"/search/issues":              "closed pull requests",
	} {
		p := newGitHubPlane(t)
		p.onGitHub("diverged")
		p.answers[path] = gitHubMessage(http.StatusForbidden, "rate limited")
		commit, failed := p.commit(gitHubTestSHA)
		unverified := gitHubTexts(commit["unverified"])
		if failed || len(unverified) != 1 || !strings.HasPrefix(unverified[0], what+":") {
			t.Errorf("%s unread: %v", what, commit)
		}
		if _, answered := commit["on_default_branch"]; what == "on_default_branch" && answered {
			t.Errorf("an unread comparison was answered: %v", commit)
		}
	}

	p := newGitHubPlane(t)
	p.onGitHub("diverged")
	long := gitHubPullBody(307, "closed", "", gitHubTestOther)
	long["commits"] = 300
	p.answers["/search/issues"] = gitHubFound(307)
	p.answers[gitHubTestRepo+"/pulls/307"] = gitHubOK(long)
	p.answers[gitHubTestRepo+"/pulls/307/commits"] = gitHubOK([]any{map[string]any{"sha": gitHubTestOther}})
	if commit, _ := p.commit(gitHubTestSHA); len(gitHubTexts(commit["unverified"])) != 1 || commit["pull_requests"] != nil {
		t.Errorf("a pull request too long to read to the end: %v", commit)
	}
}

func TestGitHubIsReadWithANarrowTokenTheModelNeverSees(t *testing.T) {
	p := newGitHubPlane(t)
	p.onGitHub("behind")
	p.commit(gitHubTestSHA)
	if len(p.issued) != 1 {
		t.Fatalf("issued %v", p.issued)
	}
	if repositories, _ := p.issued[0]["repositories"].([]any); len(repositories) != 1 || repositories[0] != "a" {
		t.Errorf("repositories = %v", p.issued[0]["repositories"])
	}
	permissions, _ := p.issued[0]["permissions"].(map[string]any)
	if len(permissions) != 5 {
		t.Errorf("permissions = %v", permissions)
	}
	for name, level := range permissions {
		if level != "read" {
			t.Errorf("asked for %s: %v", name, level)
		}
	}

	p.refuse, p.reads = "upstream said "+gitHubTestToken, nil
	answer, failed := p.commit(gitHubTestSHA)
	if !failed || !strings.Contains(answer["error"].(string), githubTokenTool) || len(p.reads) != 0 {
		t.Errorf("without a token: %v, reads %v", answer, p.reads)
	}
	p.s.workerEndpoint = ""
	if answer, failed := p.pull(); !failed {
		t.Errorf("without a K3s MCP: %v", answer)
	}
}

func TestGitHubReadsAreOfferedToEveryLaneAndCheckTheirArguments(t *testing.T) {
	p := newGitHubPlane(t)
	for _, caller := range []workCaller{{}, {lane: laneParent, incarnation: "p1"}, {lane: laneMonitor, incarnation: "m1"}} {
		names := []string{}
		for _, definition := range p.s.toolDefinitions(t.Context(), caller) {
			names = append(names, definition["name"].(string))
		}
		if !slices.Contains(names, gitHubPullRequestTool) || !slices.Contains(names, gitHubCommitTool) {
			t.Errorf("lane %q is not offered the GitHub reads: %v", caller.lane, names)
		}
	}
	for _, c := range []struct{ tool, args string }{
		{gitHubPullRequestTool, `{"number":1}`},
		{gitHubPullRequestTool, `{"repository":"dlddu","number":1}`},
		{gitHubPullRequestTool, `{"repository":"dlddu/..","number":1}`},
		{gitHubPullRequestTool, `{"repository":"dlddu/a"}`},
		{gitHubPullRequestTool, `{"repository":"dlddu/a","number":0}`},
		{gitHubPullRequestTool, `{"repository":"dlddu/a","number":"1"}`},
		{gitHubPullRequestTool, `{"repository":"dlddu/a","number":1,"state":"open"}`},
		{gitHubCommitTool, `{"repository":"dlddu/a/b","sha":"abcdef1"}`},
		{gitHubCommitTool, `{"repository":"dlddu/a","sha":"abcdef"}`},
		{gitHubCommitTool, `{"repository":"dlddu/a","sha":"main-branch"}`},
		{gitHubCommitTool, `{"repository":"dlddu/a?x=1","sha":"abcdef1"}`},
	} {
		params := json.RawMessage(`{"name":"` + c.tool + `","arguments":` + c.args + `}`)
		if _, rpcErr := p.s.callTool(t.Context(), workCaller{}, params); rpcErr == nil || rpcErr.Code != jsonRPCInvalidParams {
			t.Errorf("%s %s was accepted: %v", c.tool, c.args, rpcErr)
		}
	}
	if len(p.issued)+len(p.reads) != 0 {
		t.Errorf("a refused call reached the K3s MCP or GitHub: %v %v", p.issued, p.reads)
	}
}
