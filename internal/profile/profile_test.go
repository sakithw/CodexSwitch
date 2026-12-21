package profile

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func reject(t testing.TB, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected rejection")
	}
}
func setup(t testing.TB) *Store {
	root := t.TempDir()
	dir := filepath.Join(root, "portable app")
	check(t, os.Mkdir(dir, 0700))
	s, err := open(dir, root, root, filepath.Join(root, "roaming"))
	check(t, err)
	return s
}
func reopen(t testing.TB, s *Store) *Store {
	other, err := open(filepath.Dir(s.data), s.local, s.user, s.roaming)
	check(t, err)
	return other
}
func seed(t testing.TB, s *Store, n int) []Profile {
	prefs := make([]Preferences, n)
	for i := range prefs {
		prefs[i].Name = fmt.Sprintf("Account %04d", i)
	}
	ps, err := s.CreateMany(prefs)
	check(t, err)
	return ps
}
func TestScale(t *testing.T) {
	for _, n := range []int{1, 100, 1000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s := setup(t)
			ps := seed(t, s, n)
			got, err := reopen(t, s).List()
			check(t, err)
			if len(got) != n || got[n-1].ID != ps[n-1].ID {
				t.Fatal("reload mismatch")
			}
		})
	}
}
func TestLifecycle(t *testing.T) {
	s := setup(t)
	p, err := s.Create(Preferences{Name: "  වැඩ  ", GitHub: "example"})
	check(t, err)
	if p.Name != "වැඩ" {
		t.Fatal(p.Name)
	}
	e, err := s.Prepare(p.ID)
	check(t, err)
	if !strings.HasPrefix(e.Root, filepath.Join(s.local, "CodexSwitch", "Profiles", p.ID)) || !directory(e.UserData) {
		t.Fatal(e)
	}
	cfg := filepath.Join(e.CodexHome, "config.toml")
	b, err := os.ReadFile(cfg)
	check(t, err)
	if string(b) != "cli_auth_credentials_store = \"keyring\"\n" {
		t.Fatal("credential preference")
	}
	check(t, os.WriteFile(cfg, []byte("# keep"), 0600))
	check(t, s.Rename(p.ID, "Work"))
	e2, err := s.Prepare(p.ID)
	check(t, err)
	if e2 != e {
		t.Fatal("rename moved state")
	}
	base := []string{"A=B", "codex_home=x", "CODEX_HOME=y"}
	if !slices.Equal(e.ChildEnv(base), []string{"A=B", "CODEX_HOME=" + e.CodexHome}) || base[1] != "codex_home=x" {
		t.Fatal("wrong environment")
	}
	project := t.TempDir()
	check(t, s.SetDefault(p.ID, project))
	check(t, s.Favorite(p.ID, true))
	check(t, s.MarkLaunched(p.ID))
	check(t, s.AddRecent(p.ID, project))
	dup, err := s.Duplicate(p.ID, "Copy")
	check(t, err)
	d, err := s.Prepare(dup.ID)
	check(t, err)
	if d.CodexHome == e.CodexHome || d.UserData == e.UserData || d.Extensions != e.Extensions || dup.DefaultProject != project || !dup.Favorite || !dup.LastLaunched.IsZero() || len(dup.Recent) != 0 {
		t.Fatal("duplicate state")
	}
	check(t, s.Favorite(dup.ID, false))
	ps, err := s.List()
	check(t, err)
	Sort(ps, true)
	if ps[0].ID != p.ID || ps[1].Favorite || ps[0].LastLaunched.IsZero() || len(Search(ps, "WORK")) != 1 {
		t.Fatal(ps)
	}
	check(t, s.Remove(p.ID))
	_, err = s.Get(p.ID)
	reject(t, err)
	b, err = os.ReadFile(cfg)
	check(t, err)
	if string(b) != "# keep" || !directory(project) {
		t.Fatal("state lost")
	}
}
func TestProjects(t *testing.T) {
	s := setup(t)
	id := seed(t, s, 1)[0].ID
	a, b := t.TempDir(), t.TempDir()
	for _, path := range []string{a, b, a} {
		check(t, s.AddRecent(id, path))
	}
	p, err := s.Get(id)
	check(t, err)
	if !slices.Equal(p.Recent, []string{a, b}) {
		t.Fatal(p.Recent)
	}
	check(t, s.RemoveRecent(id, a))
	p, err = s.Get(id)
	check(t, err)
	if !slices.Equal(p.Recent, []string{b}) {
		t.Fatal(p.Recent)
	}
	check(t, s.ClearRecent(id))
	check(t, s.SetDefault(id, a))
	check(t, os.Remove(a))
	reject(t, CheckProject(a))
	reject(t, s.AddRecent(id, a))
	p, err = reopen(t, s).Get(id)
	check(t, err)
	if len(p.Recent) != 0 || p.DefaultProject != a {
		t.Fatal(p)
	}
}
func TestInvalid(t *testing.T) {
	s := setup(t)
	p := seed(t, s, 1)[0]
	for _, name := range []string{"", "  ", "account 0000"} {
		_, err := s.Create(Preferences{Name: name})
		reject(t, err)
	}
	for _, id := range []string{"", "..", "../escape", strings.Repeat("x", 32)} {
		_, err := s.Resolve(id)
		reject(t, err)
		_, err = s.Import(id, "bad")
		reject(t, err)
	}
	reject(t, s.SetDefault(p.ID, s.local+"\\..\\escape"))
	reject(t, s.Update(p.ID, func(v *Preferences) { v.Color = "invalid" }))
	p.Name = "other"
	reject(t, s.change(func(ps *[]Profile) error { *ps = append(*ps, p); return nil }))
}
func TestRecovery(t *testing.T) {
	s := setup(t)
	p := seed(t, s, 1)[0]
	check(t, s.Rename(p.ID, "Changed"))
	file := s.path("profiles.json")
	check(t, os.WriteFile(file+".tmp", []byte("{"), 0600))
	check(t, os.WriteFile(file, []byte("{"), 0600))
	_, err := reopen(t, s).List()
	reject(t, err)
	reject(t, s.Remove(p.ID))
	check(t, s.Recover())
	got, err := s.Get(p.ID)
	check(t, err)
	if got.Name != p.Name || !missing(file+".tmp") {
		t.Fatal("bad restore")
	}
	check(t, os.WriteFile(s.path("settings.json"), []byte("{\"version\":2}"), 0600))
	if !errors.Is(s.Recover(), ErrVersion) {
		t.Fatal("downgraded schema")
	}
	check(t, os.WriteFile(s.path("settings.json"), []byte("{}"), 0600))
	check(t, s.Recover())
	check(t, os.Remove(file))
	_, err = reopen(t, s).List()
	reject(t, err)
	check(t, s.Recover())
	check(t, os.Rename(s.data, s.data+".offline"))
	_, err = s.List()
	reject(t, err)
	reject(t, s.Rename(p.ID, "lost"))
	if !missing(s.data) {
		t.Fatal("silently redirected")
	}
}
func TestInterruptedSave(t *testing.T) {
	s := setup(t)
	p := seed(t, s, 1)[0]
	path := s.path("profiles.json")
	check(t, os.WriteFile(path+".tmp", []byte("{"), 0600))
	got, err := reopen(t, s).Get(p.ID)
	check(t, err)
	if got.Name != p.Name {
		t.Fatal("staging file superseded committed data")
	}
	// A Windows reader without FILE_SHARE_DELETE prevents replacement.
	reader, err := os.Open(path)
	check(t, err)
	err = s.Rename(p.ID, "Should fail")
	check(t, reader.Close())
	reject(t, err)
	got, err = s.Get(p.ID)
	check(t, err)
	if got.Name != p.Name || !missing(path+".tmp") {
		t.Fatal("failed replacement lost original or left staging data")
	}
}

func TestRejectMalformedCatalog(t *testing.T) {
	s := setup(t)
	path := s.path("profiles.json")
	for _, raw := range []string{
		`{"version":1,"profiles":null}`,
		`{"version":1,"profiles":[],"unexpected":true}`,
		`{"version":1,"profiles":[]}{}`,
		`{"version":2,"profiles":[]}`,
	} {
		check(t, os.WriteFile(path, []byte(raw), 0600))
		_, err := s.Create(Preferences{Name: "Example"})
		reject(t, err)
		got, err := os.ReadFile(path)
		check(t, err)
		if string(got) != raw {
			t.Fatal("invalid data replaced")
		}
	}
}

func TestConcurrent(t *testing.T) {
	s := setup(t)
	other := reopen(t, s)
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			_, err := []*Store{s, other}[i%2].Create(Preferences{Name: fmt.Sprint(i)})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	ps, err := s.List()
	check(t, err)
	if len(ps) != 16 {
		t.Fatal("lost updates", len(ps))
	}
}
func TestProcesses(t *testing.T) {
	if name := os.Getenv("CODEXSWITCH_TEST_WRITER"); name != "" {
		root := os.Getenv("CODEXSWITCH_TEST_ROOT")
		s, err := open(filepath.Join(root, "portable app"), root, root, filepath.Join(root, "roaming"))
		check(t, err)
		for i := range 4 {
			_, err = s.Create(Preferences{Name: fmt.Sprintf("%s-%d", name, i)})
			check(t, err)
		}
		return
	}
	s := setup(t)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() {
			cmd := exec.Command(os.Args[0], "-test.run=^TestProcesses$")
			cmd.Env = append(os.Environ(), "CODEXSWITCH_TEST_ROOT="+s.local, fmt.Sprintf("CODEXSWITCH_TEST_WRITER=%d", i))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v %s", err, out)
			}
		})
	}
	wg.Wait()
	ps, err := s.List()
	check(t, err)
	if len(ps) != 12 {
		t.Fatal("lost cross-process writes", len(ps))
	}
}

func TestLegacy(t *testing.T) {
	s := setup(t)
	for _, n := range []string{"1", "2", "13"} {
		e := s.legacyPaths(n)
		if n != "1" {
			check(t, os.MkdirAll(e.CodexHome, 0700))
		}
		if n != "2" {
			check(t, os.MkdirAll(e.UserData, 0700))
		}
	}
	candidates, err := s.Discover()
	check(t, err)
	if len(candidates) != 3 || candidates[0].HasHome || candidates[1].HasUserData || candidates[2].Number != "13" {
		t.Fatal(candidates)
	}
	ps, err := s.List()
	check(t, err)
	if len(ps) != 0 {
		t.Fatal("automatic import")
	}
	_, err = s.Import("1", "Incomplete")
	reject(t, err)
	p, err := s.Import("13", "Legacy")
	check(t, err)
	_, err = s.Import("13", "Other")
	reject(t, err)
	e, err := s.Prepare(p.ID)
	check(t, err)
	if e != s.legacyPaths("13") || !missing(filepath.Join(e.CodexHome, "config.toml")) {
		t.Fatal(e)
	}
	dup, err := s.Duplicate(p.ID, "Native")
	check(t, err)
	if dup.Type != "native" || dup.LegacyNumber != "" {
		t.Fatal(dup)
	}
	check(t, s.Remove(p.ID))
	if !directory(e.CodexHome) || !directory(e.UserData) {
		t.Fatal("removed legacy state")
	}
}

func BenchmarkLoad(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := setup(b)
			seed(b, s, n)
			for b.Loop() {
				_, err := s.List()
				check(b, err)
			}
		})
	}
}
func BenchmarkSearch(b *testing.B) {
	ps := seed(b, setup(b), 1000)
	for b.Loop() {
		Search(ps, "099")
	}
}
func BenchmarkSave(b *testing.B) {
	s := setup(b)
	id := seed(b, s, 100)[0].ID
	on := true
	for b.Loop() {
		check(b, s.Favorite(id, on))
		on = !on
	}
}
