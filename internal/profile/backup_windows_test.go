package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsUpgradeAndRecovery(t *testing.T) {
	s := setup(t)
	v, err := s.Settings()
	check(t, err)
	if v != (Settings{Version: 1}) || v.Shortcuts() != DefaultKeys {
		t.Fatal(v)
	}
	check(t, os.WriteFile(s.path("settings.json"), []byte(`{"version":1,"keepOpen":true,"theme":"dark"}`), 0600))
	cfg, err := s.ChangeSettings(func(v *Settings) {
		v.Language = "si"
		v.Compact = true
		v.RememberFilter = true
		v.Last.Query = "වැඩ"
		v.Last.Profile = "discard"
		v.Keys = [3]string{"G", "P", "J"}
	})
	check(t, err)
	got, err := reopen(t, s).Settings()
	check(t, err)
	if cfg != got || got.Theme != "dark" || !got.KeepOpen || got.Last.Profile != "" || got.Last.Query != "වැඩ" {
		t.Fatal(got)
	}
	for _, edit := range []func(*Settings){
		func(v *Settings) { v.Keys = [3]string{"K", "K", "N"} },
		func(v *Settings) { v.Keys = [3]string{"X", "F", "N"} },
		func(v *Settings) { v.Accent = -1 }, func(v *Settings) { v.Theme = "auto" }, func(v *Settings) { v.Language = "xx" }, func(v *Settings) { v.Startup = 9 },
	} {
		_, err = s.ChangeSettings(edit)
		reject(t, err)
	}
	check(t, os.WriteFile(s.path("settings.json"), []byte(`{"version":1,"accent":100}`), 0600))
	_, err = s.List()
	reject(t, err)
	check(t, s.Recover())
	v, err = s.Settings()
	check(t, err)
	if v != cfg {
		t.Fatal("wrong backup")
	}
	files, _ := filepath.Glob(s.path("settings.json.damaged-*"))
	if len(files) != 1 {
		t.Fatal("lost damaged file")
	}
}
func TestBackupPrivacyAndRestore(t *testing.T) {
	src, dst := setup(t), setup(t)
	project := filepath.Join(t.TempDir(), "Demo")
	check(t, os.Mkdir(project, 0700))
	p, err := src.Create(Preferences{Name: "Work", Group: "කාර්යය", Symbol: "◆", Order: 8, Description: "Team", DefaultProject: project, Favorite: true, GitHub: "private-user", AuthorName: "Local User", AuthorEmail: "private@example.invalid"})
	check(t, err)
	_, err = src.ChangeSettings(func(v *Settings) {
		v.Theme = "light"
		v.Tray = true
		v.RememberFilter = true
		v.Last.Query = "secret-search"
		v.SkipProfilePrompt = true
	})
	check(t, err)
	e, err := src.Prepare(p.ID)
	check(t, err)
	check(t, os.WriteFile(filepath.Join(e.CodexHome, "auth.json"), []byte("fictional-marker"), 0600))
	inc := Sections{Preferences: true, Profiles: true, Groups: true, Colors: true, Favorites: true, Projects: true, Associations: true, Keys: true}
	file, err := src.Export(t.TempDir(), inc)
	check(t, err)
	raw, err := os.ReadFile(file)
	check(t, err)
	for _, s := range []string{p.ID, "fictional-marker", "private-user", "Local User", "private@example.invalid", "secret-search", "codex-home", "auth.json", "lastLaunched", "Recent", `:\\`} {
		if strings.Contains(string(raw), s) {
			t.Fatal("unexpected metadata", s)
		}
	}
	pv, err := dst.Preview(file)
	check(t, err)
	if len(pv.Folders) != 1 || pv.Connected(0) != "" {
		t.Fatal("unexpected preview")
	}
	reject(t, dst.Restore(pv, true))
	reject(t, pv.Connect(0, filepath.Join(t.TempDir(), "unavailable")))
	local := t.TempDir()
	check(t, pv.Connect(0, local))
	check(t, dst.Restore(pv, false))
	lib, ps, err := reopen(t, dst).ProjectSnapshot()
	check(t, err)
	if len(ps) != 1 || ps[0].ID == p.ID || ps[0].DefaultProject != local || ps[0].Symbol != "◆" || ps[0].Group != p.Group || !ps[0].Favorite || lib.Find(local) == nil {
		t.Fatal("restore mismatch", ps)
	}
	cfg, err := dst.Settings()
	check(t, err)
	if cfg.Tray || cfg.SkipProfilePrompt || cfg.Theme != "light" {
		t.Fatal(cfg)
	}
	id := ps[0].ID
	check(t, dst.Update(id, func(v *Preferences) { v.Description = "Changed" }))
	seed(t, dst, 1)
	pv, err = dst.Preview(file)
	check(t, err)
	if pv.Duplicates != 1 {
		t.Fatal("missing duplicate")
	}
	check(t, pv.Connect(0, local))
	check(t, dst.Restore(pv, false))
	got, err := dst.Get(id)
	check(t, err)
	if got.Description != "Changed" {
		t.Fatal("merge clobbered local change")
	}
	check(t, dst.Restore(pv, true))
	ps, err = dst.List()
	check(t, err)
	if len(ps) != 1 || ps[0].ID != id || ps[0].Description != "Team" {
		t.Fatal("replace mismatch")
	}
	copies, _ := filepath.Glob(dst.backup("before-import-*.json"))
	if len(copies) != 3 {
		t.Fatal("missing recovery point")
	}
	inc.Paths = true
	inc.Usernames = true
	file, err = src.Export(t.TempDir(), inc)
	check(t, err)
	pv, err = dst.Preview(file)
	check(t, err)
	if pv.Folders[0].Hint != project || pv.People[0].Username != p.GitHub || pv.Connected(0) != "" {
		t.Fatal("hint was trusted")
	}
	reject(t, dst.Restore(pv, true))
	check(t, src.Update(p.ID, func(v *Preferences) { v.Description = "password=fictional" }))
	_, err = src.Export(t.TempDir(), inc)
	reject(t, err)
}
func TestRejectUnsafeArchives(t *testing.T) {
	s := setup(t)
	path := filepath.Join(t.TempDir(), "input.json")
	const head = `{"Format":"CodexSwitch metadata","Version":1,"Include":{"Profiles":true,"Projects":true,"Paths":true},`
	for _, raw := range []string{"{", "null", "{}", "{}{}", head + `"Executable":"Code.exe"}`, head + `"People":[{"Name":"Demo"},{"Name":"demo"}]}`, head + `"People":[{"Name":"Demo","Token":"bad"}]}`, head + `"Folders":[{"Name":"Test","Hint":"C:\\a\\..\\b"}]}`, head + `"Folders":[{"Name":"Test","Hint":"\\\\host\\path"}]}`, head + `"Folders":[{"Name":"Test","Hint":"relative"}]}`, head + `"Folders":[{"Name":"Test","Assigned":[-1]}]}`} {
		check(t, os.WriteFile(path, []byte(raw), 0600))
		_, err := s.Preview(path)
		reject(t, err)
	}
}
func TestInterruptedRestore(t *testing.T) {
	s := setup(t)
	p := seed(t, s, 1)[0]
	c, err := s.load()
	check(t, err)
	cfg, err := s.Settings()
	check(t, err)
	check(t, atomicWrite(s.path("restore.pending"), checkpoint{cfg, c}))
	check(t, atomicWrite(s.path("profiles.json"), catalog{Version: 1, Profiles: []Profile{}}))
	check(t, atomicWrite(s.path("settings.json"), Settings{Version: 1, Options: Options{Tray: true}}))
	ps, err := reopen(t, s).List()
	check(t, err)
	v, err := s.Settings()
	check(t, err)
	if len(ps) != 1 || ps[0].ID != p.ID || v.Tray || !missing(s.path("restore.pending")) {
		t.Fatal("rollback failed")
	}
}
func TestEditorCreateOnly(t *testing.T) {
	s := setup(t)
	p := seed(t, s, 1)[0]
	check(t, s.CustomizeEditor(p.ID, true, true))
	path := filepath.Join(s.EnvironmentFor(p).UserData, "User", "settings.json")
	raw, err := os.ReadFile(path)
	check(t, err)
	var m map[string]any
	check(t, json.Unmarshal(raw, &m))
	if len(m) != 2 || !strings.Contains(m["window.title"].(string), p.Name) {
		t.Fatal(m)
	}
	original := "// Comment\n{\"editor.fontSize\": 14,}"
	check(t, os.WriteFile(path, []byte(original), 0600))
	reject(t, s.CustomizeEditor(p.ID, true, false))
	raw, err = os.ReadFile(path)
	check(t, err)
	if string(raw) != original {
		t.Fatal("overwrote JSONC")
	}
}
