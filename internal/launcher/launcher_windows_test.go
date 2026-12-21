package launcher

import (
	"codexswitch/internal/detection"
	"codexswitch/internal/profile"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type capture struct {
	Args     []string
	Home     string
	Override bool
}

// Only a copied test executable named Code.exe acts as the child.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == "Code.exe" && os.Getenv("SWITCH_CAPTURE") != "" {
		r := capture{Args: os.Args[1:], Home: os.Getenv("CODEX_HOME")}
		for _, k := range []string{"OPENAI_API_KEY", "VSCODE_IPC_HOOK_CLI", "CODEX_SQLITE_HOME", "NODE_OPTIONS", "GITHUB_TOKEN"} {
			if os.Getenv(k) != "" {
				r.Override = true
			}
		}
		data, _ := json.Marshal(r)
		dest := os.Getenv("SWITCH_CAPTURE")
		if os.Getenv("SWITCH_MULTI") == "yes" {
			dest = filepath.Join(dest, filepath.Base(filepath.Dir(r.Home))+".json")
		}
		if os.WriteFile(dest, data, 0600) != nil {
			os.Exit(9)
		}
		if os.Getenv("SWITCH_FAIL") == "yes" {
			os.Exit(17)
		}
		if os.Getenv("SWITCH_DELAY") == "yes" {
			time.Sleep(1600 * time.Millisecond)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func setup(t *testing.T) (*profile.Store, Request) {
	root := t.TempDir()
	for _, k := range []string{"LOCALAPPDATA", "USERPROFILE", "APPDATA"} {
		t.Setenv(k, root)
	}
	t.Setenv("SWITCH_CAPTURE", filepath.Join(root, "record.json"))
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	t.Setenv("SWITCH_FAIL", "")
	t.Setenv("SWITCH_DELAY", "")
	t.Setenv("SWITCH_MULTI", "")
	dir := filepath.Join(root, "VS Code")
	app := filepath.Join(dir, "resources", "app")
	ok(t, os.MkdirAll(app, 0700))
	ok(t, os.WriteFile(filepath.Join(app, "product.json"), []byte(`{"applicationName":"code","quality":"stable"}`), 0600))
	binary, err := os.Executable()
	ok(t, err)
	data, err := os.ReadFile(binary)
	ok(t, err)
	r := Request{Code: filepath.Join(dir, "Code.exe"), Project: filepath.Join(root, "වැඩ & (100%) ^ ! 日本"), MakeDefault: true}
	ok(t, os.WriteFile(r.Code, data, 0700))
	ok(t, os.Mkdir(r.Project, 0700))
	s, err := profile.OpenAt(root)
	ok(t, err)
	p, err := s.Create(profile.Preferences{Name: "Test"})
	ok(t, err)
	r.ID = p.ID
	return s, r
}
func TestConcurrentProfiles(t *testing.T) {
	s, r := setup(t)
	root := os.Getenv("USERPROFILE")
	t.Setenv("SWITCH_CAPTURE", root)
	t.Setenv("SWITCH_MULTI", "yes")
	t.Setenv("Codex_Home", "parent")
	t.Setenv("oPenAi_api_Key", "fixture")
	requests := []Request{r}
	for _, label := range []string{"Second", "Third"} {
		p, err := s.Duplicate(r.ID, label)
		ok(t, err)
		next := r
		next.ID = p.ID
		next.Project = filepath.Join(root, label)
		ok(t, os.Mkdir(next.Project, 0700))
		requests = append(requests, next)
	}
	ok(t, s.Update(r.ID, func(p *profile.Preferences) { p.Name = "Renamed" }))
	done := make(chan error, len(requests))
	start := make(chan struct{})
	for _, q := range requests {
		go func() { <-start; done <- new(Launcher).Run(s, q) }()
	}
	close(start)
	for range requests {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	again, err := profile.OpenAt(root)
	ok(t, err)
	for _, q := range requests {
		d, err := again.Inspect(q.ID)
		ok(t, err)
		raw, err := os.ReadFile(filepath.Join(root, q.ID+".json"))
		ok(t, err)
		var got capture
		ok(t, json.Unmarshal(raw, &got))
		want := []string{"--new-window", "--user-data-dir", d.UserData, "--extensions-dir", d.Extensions, q.Project}
		if !d.Prepared() || got.Override || got.Home != d.CodexHome || !slices.Equal(got.Args, want) {
			t.Fatal("child isolation mismatch")
		}
	}
	if os.Getenv("CODEX_HOME") != "parent" || os.Getenv("OPENAI_API_KEY") != "fixture" {
		t.Fatal("changed parent")
	}
}

func TestEnvironmentBoundaries(t *testing.T) {
	keep := []string{"Path=tools", "HTTPS_PROXY=proxy", "GIT_ASKPASS=independent", "SSH_AUTH_SOCK=agent", "PROJECT=value=1"}
	input := append(slices.Clone(keep), "Codex_Home=wrong", "CODEX_HOME=duplicate", "CODEX_sqlite_home=wrong", "VsCode_ipc_hook_cli=wrong", "OpenAI_API_KEY=wrong", "chatgpt_session=wrong", "Azure_OpenAI_endpoint=wrong", "Gh_enterprise_token=wrong", `SSH_ASKPASS=C:\extensions\git\dist\askpass.sh`)
	e := profile.Environment{CodexHome: "target"}
	if !slices.Equal(e.ChildEnv(editorEnvironment(input)), append(keep, "CODEX_HOME=target")) {
		t.Fatal("lost development variables or retained inherited overrides")
	}
}

func TestLaunch(t *testing.T) {
	s, r := setup(t)
	for _, k := range []string{"CODEX_HOME", "OPENAI_API_KEY", "VSCODE_IPC_HOOK_CLI", "CODEX_SQLITE_HOME", "NODE_OPTIONS", "GITHUB_TOKEN"} {
		t.Setenv(k, "fixture")
	}
	var l Launcher
	ok(t, l.Run(s, r))
	env, err := s.Resolve(r.ID)
	ok(t, err)
	raw, err := os.ReadFile(os.Getenv("SWITCH_CAPTURE"))
	ok(t, err)
	var got capture
	ok(t, json.Unmarshal(raw, &got))
	want := []string{"--new-window", "--user-data-dir", env.UserData, "--extensions-dir", env.Extensions, r.Project}
	if !slices.Equal(got.Args, want) || got.Home != env.CodexHome || got.Override || os.Getenv("CODEX_HOME") != "fixture" {
		t.Fatal(got)
	}
	p, err := s.Get(r.ID)
	ok(t, err)
	if p.DefaultProject != r.Project || !slices.Equal(p.Recent, []string{r.Project}) || p.LastLaunched.IsZero() {
		t.Fatal(p)
	}
	r.PreviousDefault = p.DefaultProject
	ok(t, l.Run(s, r))
	p, err = s.Get(r.ID)
	ok(t, err)
	if len(p.Recent) != 1 {
		t.Fatal("duplicate history")
	}
}
func TestFailures(t *testing.T) {
	s, r := setup(t)
	var l Launcher
	t.Setenv("SWITCH_FAIL", "yes")
	if l.Run(s, r) == nil {
		t.Fatal("ignored nonzero exit")
	}
	ok(t, os.Remove(r.Project))
	if l.Run(s, r) == nil {
		t.Fatal("missing folder")
	}
	r.Code = ""
	if l.Run(s, r) == nil {
		t.Fatal("missing editor")
	}
	p, err := s.Get(r.ID)
	ok(t, err)
	if len(p.Recent) != 0 || !p.LastLaunched.IsZero() {
		t.Fatal("recorded failed launch")
	}
}
func TestIndependentAndBusy(t *testing.T) {
	s, r := setup(t)
	root := os.Getenv("USERPROFILE")
	ok(t, os.MkdirAll(filepath.Join(root, ".codex-account7"), 0700))
	ok(t, os.MkdirAll(filepath.Join(root, "Code", "CodexAccount7"), 0700))
	legacy, err := s.Import("7", "old")
	ok(t, err)
	var l Launcher
	t.Setenv("SWITCH_DELAY", "yes")
	done := make(chan error, 1)
	go func() { done <- l.Run(s, r) }()
	deadline := time.Now().Add(4 * time.Second)
	for !l.busy.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if l.Run(s, r) == nil {
		t.Fatal("duplicate launch")
	}
	other, err := s.Prepare(legacy.ID)
	ok(t, err)
	ok(t, <-done)
	first, err := s.Resolve(r.ID)
	ok(t, err)
	if other.CodexHome == first.CodexHome || other.UserData == first.UserData || other.Extensions != first.Extensions {
		t.Fatal("shared state")
	}
	time.Sleep(800 * time.Millisecond)
	r.ID = legacy.ID
	t.Setenv("SWITCH_DELAY", "")
	ok(t, l.Run(s, r))
	raw, err := os.ReadFile(os.Getenv("SWITCH_CAPTURE"))
	ok(t, err)
	var got capture
	ok(t, json.Unmarshal(raw, &got))
	if got.Home != other.CodexHome {
		t.Fatal(got)
	}
}
func TestSettings(t *testing.T) {
	s, r := setup(t)
	if on, err := s.KeepOpen(); on || err != nil {
		t.Fatal("expected auto exit")
	}
	ok(t, s.SetKeepOpen(true))
	again, err := profile.OpenAt(os.Getenv("USERPROFILE"))
	ok(t, err)
	if on, err := again.KeepOpen(); !on || err != nil {
		t.Fatal("setting lost")
	}
	if detection.Scan(r.Code).Code.State != detection.Available {
		t.Fatal("selected editor")
	}
}
