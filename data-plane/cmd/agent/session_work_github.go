package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

const (
	gitHubPullRequestTool = "github_pull_request_get"
	gitHubCommitTool      = "github_commit_get"

	gitHubAPIBase           = "https://api.github.com"
	gitHubReadBodyLimit     = 8 << 20
	gitHubReadPageSize      = 100
	gitHubReadPagesMax      = 5
	gitHubSearchVerifiedMax = 5

	gitHubPullOpen   = "open"
	gitHubPullMerged = "merged"
	gitHubPullClosed = "closed_unmerged"

	gitHubChecksSuccess = "success"
	gitHubChecksPending = "pending"
	gitHubChecksFailure = "failure"
	gitHubChecksNone    = "none"
	gitHubChecksUnknown = "unknown"
)

var (
	gitHubRepositoryPattern = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)
	gitHubCommitSHAPattern  = regexp.MustCompile(`^[0-9a-fA-F]{7,40}$`)

	gitHubReadPermissions = map[string]string{
		"metadata": "read", "contents": "read", "pull_requests": "read", "checks": "read", "statuses": "read",
	}
)

func isGitHubReadTool(name string) bool {
	return name == gitHubPullRequestTool || name == gitHubCommitTool
}

func gitHubReadDefinitions() []map[string]any {
	repository := map[string]any{"type": "string", "description": "Repository as owner/name, for example dlddu/session-platform."}
	const common = " Read-only and never waits for an approval. unverified lists what could not be read: treat those as unknown, never as absent. An error means nothing was learned."
	return []map[string]any{
		{
			"name": gitHubPullRequestTool,
			"description": "Reads one GitHub pull request as it is now, with the checks of its head commit. state is open, merged or closed_unmerged. " +
				"found=false means the repository was read and has no such number. checks.state is success, pending, failure, none, or unknown when some could not be read; " +
				"it does not say which checks the repository requires. A pull request keeps its commits on GitHub after it is closed without merging and its branch is deleted." + common,
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"repository": repository,
				"number":     map[string]any{"type": "integer", "minimum": 1},
			}, "required": []string{"repository", "number"}, "additionalProperties": false},
		},
		{
			"name": gitHubCommitTool,
			"description": "Finds out whether a commit is on GitHub and what keeps it there. found=false means the repository was read and does not have it: it was never pushed there. " +
				"kept_by is default_branch, pull_request (the listed pull_requests, those closed without merging included) or branch (it is the tip of the listed branch_tips; a branch that moved past it is not listed). " +
				"An empty kept_by means nothing found refers to the commit, so it is not safely kept even though found is true. A squash-merged commit is not on the default branch itself; its pull request says merged." + common,
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"repository": repository,
				"sha":        map[string]any{"type": "string", "description": "7 to 40 hex characters; give all 40 when you have them. Branches and tags are refused."},
			}, "required": []string{"repository", "sha"}, "additionalProperties": false},
		},
	}
}

func (s *managerWorkDB) callGitHubRead(ctx context.Context, name string, raw json.RawMessage) (any, *jsonRPCError) {
	invalid := func(message string) (any, *jsonRPCError) {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: name + ": " + message}
	}
	var args struct {
		Repository string `json:"repository"`
		Number     int64  `json:"number"`
		SHA        string `json:"sha"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&args); err != nil {
		return invalid("arguments: " + err.Error())
	}
	_, repo, _ := strings.Cut(args.Repository, "/")
	if !gitHubRepositoryPattern.MatchString(args.Repository) || repo == "." || repo == ".." {
		return invalid("repository must be owner/name")
	}
	if name == gitHubPullRequestTool && (args.Number < 1 || args.SHA != "") {
		return invalid("give repository and a number of 1 or more")
	}
	if name == gitHubCommitTool && (!gitHubCommitSHAPattern.MatchString(args.SHA) || args.Number != 0) {
		return invalid("give repository and a sha of 7 to 40 hex characters; branches and tags are not accepted")
	}

	ctx, cancel := context.WithTimeout(ctx, managerWorkDBCallTimeout)
	defer cancel()
	result, err := s.readGitHub(ctx, name, args.Repository, args.Number, args.SHA)
	if err != nil {
		message := redactGitHubTokens(err.Error())
		s.logger.Info("github read failed", "tool", name, "repository", args.Repository, "err", message)
		return managerWorkDBToolResult(map[string]string{"error": message}, true), nil
	}
	return managerWorkDBToolResult(result, false), nil
}

func (s *managerWorkDB) readGitHub(ctx context.Context, name, repository string, number int64, sha string) (any, error) {
	reader, err := s.openGitHubReader(ctx, repository)
	if err != nil {
		return nil, err
	}
	if name == gitHubPullRequestTool {
		return reader.pullRequest(ctx, repository, number)
	}
	return reader.commit(ctx, repository, sha)
}

type gitHubReader struct {
	client        *http.Client
	apiBase       string
	token         string
	path          string
	defaultBranch string
}

func (s *managerWorkDB) openGitHubReader(ctx context.Context, repository string) (*gitHubReader, error) {
	if s.workerEndpoint == "" {
		return nil, errGitHubCredentialsUnavailable
	}
	_, name, _ := strings.Cut(repository, "/")
	arguments, err := json.Marshal(map[string]any{"repositories": []string{name}, "permissions": gitHubReadPermissions})
	if err != nil {
		return nil, err
	}
	loopback := http.DefaultTransport.(*http.Transport).Clone()
	loopback.Proxy = nil
	defer loopback.CloseIdleConnections()
	issued, err := issueGitHubToken(ctx, &http.Client{Transport: loopback}, s.workerEndpoint, arguments)
	if err != nil {
		return nil, err
	}
	base := s.gitHubAPI
	if base == "" {
		base = gitHubAPIBase
	}
	reader := &gitHubReader{client: http.DefaultClient, apiBase: base, token: issued.token, path: "/repos/" + repository}
	var found struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := reader.get(ctx, reader.path, nil, &found); err != nil {
		return nil, fmt.Errorf("the repository could not be read: %w", err)
	}
	reader.defaultBranch = found.DefaultBranch
	return reader, nil
}

type gitHubPull struct {
	Found          bool          `json:"found"`
	Repository     string        `json:"repository"`
	Number         int64         `json:"number"`
	Title          string        `json:"title,omitempty"`
	URL            string        `json:"url,omitempty"`
	State          string        `json:"state,omitempty"`
	Draft          bool          `json:"draft,omitempty"`
	MergedAt       string        `json:"merged_at,omitempty"`
	ClosedAt       string        `json:"closed_at,omitempty"`
	MergeCommitSHA string        `json:"merge_commit_sha,omitempty"`
	BaseBranch     string        `json:"base_branch,omitempty"`
	HeadBranch     string        `json:"head_branch,omitempty"`
	HeadRepository string        `json:"head_repository,omitempty"`
	HeadSHA        string        `json:"head_sha,omitempty"`
	Commits        int           `json:"commits,omitempty"`
	Checks         *gitHubChecks `json:"checks,omitempty"`
	Unverified     []string      `json:"unverified,omitempty"`
}

type gitHubChecks struct {
	State   string   `json:"state"`
	Total   int      `json:"total"`
	Failing []string `json:"failing,omitempty"`
	Pending []string `json:"pending,omitempty"`
}

type gitHubCommit struct {
	Found           bool                  `json:"found"`
	Repository      string                `json:"repository"`
	SHA             string                `json:"sha"`
	Headline        string                `json:"headline,omitempty"`
	CommittedAt     string                `json:"committed_at,omitempty"`
	DefaultBranch   string                `json:"default_branch,omitempty"`
	OnDefaultBranch *bool                 `json:"on_default_branch,omitempty"`
	PullRequests    []gitHubPullReference `json:"pull_requests,omitempty"`
	BranchTips      []string              `json:"branch_tips,omitempty"`
	KeptBy          []string              `json:"kept_by"`
	Unverified      []string              `json:"unverified,omitempty"`
}

type gitHubPullReference struct {
	Number int64  `json:"number"`
	State  string `json:"state"`
	Title  string `json:"title"`
	URL    string `json:"url"`
}

type gitHubStatusError struct {
	status  int
	message string
	path    string
}

func (e *gitHubStatusError) Error() string {
	return fmt.Sprintf("%s returned %d: %s", e.path, e.status, e.message)
}

func (r *gitHubReader) get(ctx context.Context, path string, query url.Values, into any) error {
	target := r.apiBase + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return fmt.Errorf("build request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+r.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "session-platform-manager")

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("get %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, gitHubReadBodyLimit))
	if err != nil {
		return fmt.Errorf("read %s: %v", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		var answer struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &answer)
		return &gitHubStatusError{status: resp.StatusCode, message: answer.Message, path: path}
	}
	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("parse %s: %v", path, err)
	}
	return nil
}

func gitHubStatusOf(err error) (*gitHubStatusError, bool) {
	var status *gitHubStatusError
	ok := errors.As(err, &status)
	return status, ok
}

type gitHubPullAnswer struct {
	Number         int64  `json:"number"`
	Title          string `json:"title"`
	HTMLURL        string `json:"html_url"`
	State          string `json:"state"`
	Draft          bool   `json:"draft"`
	MergedAt       string `json:"merged_at"`
	ClosedAt       string `json:"closed_at"`
	MergeCommitSHA string `json:"merge_commit_sha"`
	Commits        int    `json:"commits"`
	Base           struct {
		Ref string `json:"ref"`
	} `json:"base"`
	Head struct {
		Ref  string `json:"ref"`
		SHA  string `json:"sha"`
		Repo *struct {
			FullName string `json:"full_name"`
		} `json:"repo"`
	} `json:"head"`
}

func (a *gitHubPullAnswer) state() string {
	switch {
	case a.MergedAt != "":
		return gitHubPullMerged
	case a.State == "open":
		return gitHubPullOpen
	default:
		return gitHubPullClosed
	}
}

func (a *gitHubPullAnswer) reference() gitHubPullReference {
	return gitHubPullReference{Number: a.Number, State: a.state(), Title: a.Title, URL: a.HTMLURL}
}

func (r *gitHubReader) pullRequest(ctx context.Context, repository string, number int64) (*gitHubPull, error) {
	var answer gitHubPullAnswer
	if err := r.get(ctx, fmt.Sprintf("%s/pulls/%d", r.path, number), nil, &answer); err != nil {
		if status, ok := gitHubStatusOf(err); ok && status.status == http.StatusNotFound {
			return &gitHubPull{Repository: repository, Number: number}, nil
		}
		return nil, err
	}
	pr := &gitHubPull{
		Found: true, Repository: repository, Number: answer.Number, Title: answer.Title, URL: answer.HTMLURL,
		State: answer.state(), Draft: answer.Draft, MergedAt: answer.MergedAt, ClosedAt: answer.ClosedAt,
		BaseBranch: answer.Base.Ref, HeadBranch: answer.Head.Ref, HeadSHA: answer.Head.SHA, Commits: answer.Commits,
	}
	if pr.State == gitHubPullMerged {
		pr.MergeCommitSHA = answer.MergeCommitSHA
	}
	if answer.Head.Repo != nil {
		pr.HeadRepository = answer.Head.Repo.FullName
	}
	pr.Checks, pr.Unverified = r.checks(ctx, answer.Head.SHA)
	return pr, nil
}

func (r *gitHubReader) checks(ctx context.Context, sha string) (*gitHubChecks, []string) {
	checks := &gitHubChecks{}
	var unverified []string

	seen := 0
	for page := 1; ; page++ {
		var runs struct {
			TotalCount int `json:"total_count"`
			CheckRuns  []struct {
				Name       string `json:"name"`
				Status     string `json:"status"`
				Conclusion string `json:"conclusion"`
			} `json:"check_runs"`
		}
		if err := r.get(ctx, r.path+"/commits/"+sha+"/check-runs", gitHubPageQuery(page), &runs); err != nil {
			unverified = append(unverified, "check runs: "+err.Error())
			break
		}
		for _, run := range runs.CheckRuns {
			seen++
			switch {
			case run.Status != "completed":
				checks.Pending = append(checks.Pending, run.Name)
			case !slices.Contains([]string{"success", "neutral", "skipped"}, run.Conclusion):
				checks.Failing = append(checks.Failing, run.Name)
			}
		}
		if seen >= runs.TotalCount {
			break
		}
		if len(runs.CheckRuns) == 0 || page == gitHubReadPagesMax {
			unverified = append(unverified, fmt.Sprintf("check runs: read %d of %d", seen, runs.TotalCount))
			break
		}
	}

	var combined struct {
		TotalCount int `json:"total_count"`
		Statuses   []struct {
			Context string `json:"context"`
			State   string `json:"state"`
		} `json:"statuses"`
	}
	if err := r.get(ctx, r.path+"/commits/"+sha+"/status", gitHubPageQuery(1), &combined); err != nil {
		unverified = append(unverified, "commit statuses: "+err.Error())
	} else {
		for _, status := range combined.Statuses {
			seen++
			switch status.State {
			case "success":
			case "pending":
				checks.Pending = append(checks.Pending, status.Context)
			default:
				checks.Failing = append(checks.Failing, status.Context)
			}
		}
		if len(combined.Statuses) < combined.TotalCount {
			unverified = append(unverified, fmt.Sprintf("commit statuses: read %d of %d", len(combined.Statuses), combined.TotalCount))
		}
	}

	checks.Total = seen
	switch {
	case len(checks.Failing) > 0:
		checks.State = gitHubChecksFailure
	case len(unverified) > 0:
		checks.State = gitHubChecksUnknown
	case len(checks.Pending) > 0:
		checks.State = gitHubChecksPending
	case seen == 0:
		checks.State = gitHubChecksNone
	default:
		checks.State = gitHubChecksSuccess
	}
	return checks, unverified
}

func gitHubPageQuery(page int) url.Values {
	return url.Values{"per_page": {fmt.Sprint(gitHubReadPageSize)}, "page": {fmt.Sprint(page)}}
}

func (r *gitHubReader) commit(ctx context.Context, repository, sha string) (*gitHubCommit, error) {
	var answer struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message   string `json:"message"`
			Committer struct {
				Date string `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	if err := r.get(ctx, r.path+"/commits/"+sha, nil, &answer); err != nil {
		status, ok := gitHubStatusOf(err)
		if ok && status.status == http.StatusUnprocessableEntity && strings.HasPrefix(status.message, "No commit found") {
			return &gitHubCommit{Repository: repository, SHA: sha, KeptBy: []string{}}, nil
		}
		return nil, err
	}
	if !strings.HasPrefix(strings.ToLower(answer.SHA), strings.ToLower(sha)) {
		return nil, fmt.Errorf("%s resolved to %s, which is another commit", sha, answer.SHA)
	}

	headline, _, _ := strings.Cut(answer.Commit.Message, "\n")
	commit := &gitHubCommit{
		Found: true, Repository: repository, SHA: answer.SHA, Headline: headline,
		CommittedAt: answer.Commit.Committer.Date, KeptBy: []string{},
	}
	r.readDefaultBranch(ctx, commit)
	r.readPullRequests(ctx, commit)
	r.readBranchTips(ctx, commit)

	if commit.OnDefaultBranch != nil && *commit.OnDefaultBranch {
		commit.KeptBy = append(commit.KeptBy, "default_branch")
	}
	if len(commit.PullRequests) > 0 {
		commit.KeptBy = append(commit.KeptBy, "pull_request")
	}
	if len(commit.BranchTips) > 0 {
		commit.KeptBy = append(commit.KeptBy, "branch")
	}
	return commit, nil
}

func (c *gitHubCommit) unverified(what string, err error) {
	c.Unverified = append(c.Unverified, what+": "+err.Error())
}

func (r *gitHubReader) readDefaultBranch(ctx context.Context, commit *gitHubCommit) {
	commit.DefaultBranch = r.defaultBranch

	var comparison struct {
		Status string `json:"status"`
	}
	query := url.Values{"per_page": {"1"}, "page": {"2"}}
	path := r.path + "/compare/" + url.PathEscape(r.defaultBranch) + "..." + commit.SHA
	if err := r.get(ctx, path, query, &comparison); err != nil {
		commit.unverified("on_default_branch", err)
		return
	}
	on := comparison.Status == "behind" || comparison.Status == "identical"
	commit.OnDefaultBranch = &on
}

func (r *gitHubReader) readPullRequests(ctx context.Context, commit *gitHubCommit) {
	var associated []gitHubPullAnswer
	if err := r.get(ctx, r.path+"/commits/"+commit.SHA+"/pulls", gitHubPageQuery(1), &associated); err != nil {
		commit.unverified("pull_requests", err)
	}
	known := map[int64]bool{}
	for i := range associated {
		known[associated[i].Number] = true
		commit.PullRequests = append(commit.PullRequests, associated[i].reference())
	}
	var found struct {
		TotalCount        int  `json:"total_count"`
		IncompleteResults bool `json:"incomplete_results"`
		Items             []struct {
			Number int64 `json:"number"`
		} `json:"items"`
	}
	query := url.Values{"q": {"repo:" + strings.TrimPrefix(r.path, "/repos/") + " type:pr " + commit.SHA}, "per_page": {"30"}}
	if err := r.get(ctx, "/search/issues", query, &found); err != nil {
		commit.unverified("closed pull requests", err)
		return
	}
	if found.IncompleteResults || found.TotalCount > len(found.Items) {
		commit.Unverified = append(commit.Unverified, "closed pull requests: the search did not return every match")
	}
	verified := 0
	for _, item := range found.Items {
		if known[item.Number] {
			continue
		}
		if verified == gitHubSearchVerifiedMax {
			commit.Unverified = append(commit.Unverified, fmt.Sprintf("closed pull requests: checked %d candidates only", gitHubSearchVerifiedMax))
			return
		}
		verified++
		reference, err := r.pullRequestHolding(ctx, item.Number, commit.SHA)
		if err != nil {
			commit.unverified(fmt.Sprintf("pull request %d", item.Number), err)
			continue
		}
		if reference != nil {
			commit.PullRequests = append(commit.PullRequests, *reference)
		}
	}
}

func (r *gitHubReader) pullRequestHolding(ctx context.Context, number int64, sha string) (*gitHubPullReference, error) {
	path := fmt.Sprintf("%s/pulls/%d", r.path, number)
	var pr gitHubPullAnswer
	if err := r.get(ctx, path, nil, &pr); err != nil {
		return nil, err
	}
	reference := pr.reference()
	if pr.Head.SHA == sha {
		return &reference, nil
	}
	read := 0
	for page := 1; page <= gitHubReadPagesMax; page++ {
		var commits []struct {
			SHA string `json:"sha"`
		}
		if err := r.get(ctx, path+"/commits", gitHubPageQuery(page), &commits); err != nil {
			return nil, err
		}
		for _, commit := range commits {
			read++
			if commit.SHA == sha {
				return &reference, nil
			}
		}
		if len(commits) < gitHubReadPageSize {
			break
		}
	}
	if read < pr.Commits {
		return nil, fmt.Errorf("read %d of its %d commits", read, pr.Commits)
	}
	return nil, nil
}

func (r *gitHubReader) readBranchTips(ctx context.Context, commit *gitHubCommit) {
	var branches []struct {
		Name string `json:"name"`
	}
	if err := r.get(ctx, r.path+"/commits/"+commit.SHA+"/branches-where-head", nil, &branches); err != nil {
		commit.unverified("branch_tips", err)
		return
	}
	for _, branch := range branches {
		commit.BranchTips = append(commit.BranchTips, branch.Name)
	}
}
