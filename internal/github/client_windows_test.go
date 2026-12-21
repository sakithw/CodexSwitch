package github

import (
	"codexswitch/internal/profile"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func TestOfflineAndAccounts(t *testing.T) {
	ctx := context.Background()
	if _, err := (Client{}).Accounts(ctx); err != ErrCLI {
		t.Fatal(err)
	}
	if _, err := (Client{}).Inspect(ctx, t.TempDir()); err != ErrGit {
		t.Fatal(err)
	}
	for s, expected := range map[string]error{"network unavailable": ErrOffline, "HTTP 429": ErrLimit, "rate limit exceeded": ErrLimit, "HTTP 404": ErrDenied, "HTTP 403": ErrDenied, "not logged in": ErrLogin} {
		if failure(s+" secret-canary") != expected {
			t.Fatal("unsafe error")
		}
	}
	raw := "[]"
	c := Client{GH: "fixture", mock: func(ctx context.Context, _ string, args []string) (string, error) {
		if !slices.Contains(args, "--no-refresh") || slices.Contains(args, "--show-token") {
			t.Fatal("unsafe status flags")
		}
		return raw, nil
	}}
	if _, err := c.Accounts(ctx); err != ErrLogin {
		t.Fatal(err)
	}
	raw = `[{"login":"alpha","state":"success","active":true},{"login":"beta","state":"success"},{"login":"expired","state":"error"}]`
	rows, err := c.Accounts(ctx)
	must(t, err)
	if len(rows) != 2 || !rows[0].Active || !Mismatch("beta", rows[0].Login) || Mismatch("ALPHA", "alpha") {
		t.Fatal("identity boundary")
	}
}
func TestRepositoryPages(t *testing.T) {
	ctx := context.Background()
	calls := 0
	changed := false
	c := Client{GH: "fixture", mock: func(_ context.Context, _ string, args []string) (string, error) {
		calls++
		if args[3] == "user" {
			if changed && calls == 3 {
				return "beta", nil
			}
			return "alpha", nil
		}
		if !strings.Contains(args[3], "organization_member") || !strings.Contains(args[3], "visibility=private") || !strings.HasSuffix(args[3], "page=2") {
			t.Fatal("wrong REST parameters")
		}
		return `[{"full_name":"org/alpha","visibility":"private","description":"token=canary","default_branch":"main","updated_at":"2026-01-01T00:00:00Z"}]`, nil
	}}
	rows, err := c.Repositories(ctx, "alpha", 2, "private")
	must(t, err)
	if len(rows) != 1 || rows[0].Description != "[redacted]" || rows[0].Branch != "main" || calls != 3 {
		t.Fatal("invalid response")
	}
	changed = true
	calls = 0
	if _, err := c.Repositories(ctx, "alpha", 2, "private"); err != ErrChanged {
		t.Fatal(err)
	}
}
func TestStrictURLs(t *testing.T) {
	for _, raw := range []string{"file://example/repo", "--upload-pack=test", "https://github.com.evil.invalid/x/y", "https://user:canary@github.com/o/r", "https://github.com/o/r?x=1", "https://github.com/o/..", "https://github.com/o/%2E%2E", "https://github.com/o/.git", "https://github.com/o/a;test", "https://github.com/o/a\nb", "https://github.com/o/r/issues"} {
		if url, err := URL(raw); err == nil || url != "" {
			t.Fatal("invalid URL accepted")
		}
	}
	if u, err := URL("https://github.com/example/demo.git"); err != nil || u != "https://github.com/example/demo" {
		t.Fatal(err)
	}
	if originURL("git@github.com:example/demo.git") != "https://github.com/example/demo" {
		t.Fatal("SSH display")
	}
	for _, value := range []string{"https://user:canary@github.com/o/r", "Bearer canary", "github_pat_canary", "token=canary"} {
		if strings.Contains(Safe(value), "canary") {
			t.Fatal("unredacted")
		}
	}
}
func TestClone(t *testing.T) {
	parent := t.TempDir()
	path := filepath.Join(parent, "වැඩ & demo")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	c := Client{Git: "fixture", mock: func(ctx context.Context, _ string, args []string) (string, error) {
		if args[len(args)-1] != path || args[len(args)-2] != "https://github.com/example/demo.git" || !slices.Contains(args, "core.hooksPath=/dev/null") {
			return "", ErrCommand
		}
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}}
	url := "https://github.com/example/demo"
	must(t, os.WriteFile(filepath.Join(parent, "keep"), []byte("safe"), 0600))
	if c.Clone(ctx, url, parent, nil) != ErrDestination {
		t.Fatal("accepted existing folder")
	}
	result := make(chan error, 1)
	go func() { result <- c.Clone(ctx, url, path, nil) }()
	select {
	case <-started:
		cancel()
	case <-time.After(3 * time.Second):
		t.Fatal("clone did not start")
	}
	if err := <-result; err != context.Canceled {
		t.Fatal(err)
	}
	c.mock = func(context.Context, string, []string) (string, error) { return "", ErrDenied }
	if err := c.Clone(context.Background(), url, path, nil); err != ErrDenied {
		t.Fatal(err)
	}
}
func TestDisposableGit(t *testing.T) {
	git, err := exec.LookPath("git.exe")
	if err != nil {
		t.Skip("Git unavailable")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "Sample වැඩ")
	must(t, os.Mkdir(dir, 0700))
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	// The test writer deliberately runs only in the freshly created fixture.
	fixture := func(args ...string) string {
		cmd := exec.Command(git, append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
		cmd.Dir = dir
		cmd.Env = environment(true)
		b, err := cmd.Output()
		must(t, err)
		return strings.TrimSpace(string(b))
	}
	fixture("init", "--template=", "-b", "main")
	fixture("config", "--local", "user.name", "Fixture")
	fixture("config", "--local", "user.email", "fixture@example.invalid")
	fixture("commit", "--allow-empty", "--no-gpg-sign", "-m", "test")
	fixture("remote", "add", "origin", "https://github.com/example/testing.git")
	fixture("update-ref", "refs/remotes/origin/main", "HEAD")
	fixture("branch", "--set-upstream-to=origin/main", "main")
	fixture("commit", "--allow-empty", "--no-gpg-sign", "-m", "ahead")
	must(t, os.WriteFile(filepath.Join(dir, "new file.txt"), nil, 0600))
	c := Client{Git: git}
	ctx := context.Background()
	st, err := c.Inspect(ctx, dir)
	must(t, err)
	if st.Branch != "main" || st.Name != "example/testing" || len(st.Changes) != 1 || !strings.Contains(st.Tracking, "1 ahead") || st.Local.Name != "Fixture" || !strings.Contains(st.Last, fixture("rev-parse", "--short", "HEAD")) {
		t.Fatal("unexpected status", st.Branch, st.Tracking, len(st.Changes))
	}
	must(t, c.guard(ctx, dir, true))
	must(t, c.SetLocal(ctx, st, Identity{"Local Author", "local@example.invalid"}))
	if fixture("config", "--local", "--get", "user.name") != "Local Author" {
		t.Fatal("identity missing")
	}
	if err := c.SetLocal(ctx, st, Identity{"Old", "old@example.invalid"}); err == nil {
		t.Fatal("stale identity accepted")
	}
	tree := filepath.Join(root, "linked folder")
	must(t, c.Worktree(ctx, st, tree, "feature/demo"))
	other, err := c.Inspect(ctx, tree)
	must(t, err)
	if other.Branch != "feature/demo" {
		t.Fatal("wrong worktree")
	}
	if c.Worktree(ctx, st, tree, "other") != ErrDestination {
		t.Fatal("overwrote worktree")
	}
	fixture("config", "--local", "remote.origin.url", "https://example:canary@github.com/example/testing")
	st, err = c.Inspect(ctx, dir)
	must(t, err)
	if st.Origin != "" {
		t.Fatal("credential-bearing origin displayed")
	}
	fixture("config", "--local", "filter.test.clean", "unused")
	if _, err := c.Inspect(ctx, dir); err != ErrUnsafe {
		t.Fatal("external clean filter allowed")
	}
}
func TestPreferences(t *testing.T) {
	root := t.TempDir()
	for _, k := range []string{"LOCALAPPDATA", "USERPROFILE", "APPDATA"} {
		t.Setenv(k, root)
	}
	s, err := profile.OpenAt(root)
	must(t, err)
	ps, err := s.CreateMany([]profile.Preferences{{Name: "First", GitHub: "alpha", AuthorName: "One", AuthorEmail: "one@example.invalid"}, {Name: "Second", GitHub: "beta"}})
	must(t, err)
	must(t, s.Update(ps[0].ID, func(v *profile.Preferences) { v.GitHub = "" }))
	list, err := s.List()
	must(t, err)
	if list[0].GitHub != "" || list[0].AuthorName != "One" || list[1].GitHub != "beta" {
		t.Fatal("association leaked")
	}
}

func TestFetchUsesReviewedOrigin(t *testing.T) {
	dir := t.TempDir()
	must(t, os.Mkdir(filepath.Join(dir, ".git"), 0700))
	ctx := context.Background()
	st := Status{Path: dir, Origin: "https://github.com/example/project"}
	origin := st.Origin + ".git"
	fetched := false
	c := Client{Git: "fixture", mock: func(_ context.Context, _ string, a []string) (string, error) {
		switch {
		case slices.Contains(a, "rev-parse"):
			return dir, nil
		case slices.Contains(a, "--get-regexp"):
			return "", nil
		case slices.Contains(a, "--get-all"):
			return origin, nil
		case slices.Contains(a, "fetch"):
			fetched = true
			if !slices.Contains(a, "--no-prune") || !slices.Contains(a, st.Origin+".git") || !slices.Contains(a, "credential.helper=manager") {
				t.Fatal("unexpected fetch options")
			}
			return "", nil
		}
		return "", ErrCommand
	}}
	must(t, c.Fetch(ctx, st))
	if !fetched {
		t.Fatal("fetch missing")
	}
	fetched = false
	origin = "https://github.com/other/changed"
	if c.Fetch(ctx, st) != ErrURL || fetched {
		t.Fatal("changed origin accepted")
	}
}

func TestProgressAndCancellation(t *testing.T) {
	if os.Getenv("CODEXSWITCH_PROGRESS_FIXTURE") == "yes" {
		os.Stderr.WriteString("private-canary Receiving objects:  25%\r")
		time.Sleep(15 * time.Second)
		return
	}
	t.Setenv("CODEXSWITCH_PROGRESS_FIXTURE", "yes")
	exe, err := os.Executable()
	must(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	var text string
	_, err = run(ctx, exe, []string{"-test.run=^TestProgressAndCancellation$"}, true, func(v string) { text = v; cancel() })
	if err != context.Canceled || text != "Receiving objects  25%" {
		t.Fatal("progress filtering or cancellation failed", err)
	}
}
