package main

import (
	"codexswitch/internal/profile"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLocalization(t *testing.T) {
	old := prefs
	defer func() { prefs = old }()
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(catalogSI), "\n") {
		k, v, ok := strings.Cut(line, "|")
		if !ok || seen[k] || v == "" || !utf8.ValidString(v) || strings.ContainsRune(v, utf8.RuneError) {
			t.Fatal("invalid translation", k)
		}
		seen[k] = true
	}
	for _, group := range [][]string{sections, defaultViews, sortLabels, {"Search", "New profile", "Open VS Code", "Settings", "Change project", "Edit profile", "No matching profiles", "No matching projects", "Preferences", "Save", "Back", "Copy diagnostics", "Keyboard shortcuts", "Keep open after launch", "Restore preview", "No profile selected", "Enter a profile name.", "Remove profile…", "Profile preferences", "Connect account", "Git author email", "More options for ", "choose distinct shortcut keys", "Exit completely"}} {
		for _, key := range group {
			prefs.Language = "en"
			if tr(key) != key {
				t.Fatal(key)
			}
			prefs.Language = "si"
			if key != "VS Code" && key != "GitHub" && key != "Codex" && !strings.ContainsFunc(tr(key), func(r rune) bool { return r >= 0xd80 && r <= 0xdff }) {
				t.Error("missing translation", key)
			}
		}
	}
	if tr("Settings") != "සැකසුම්" || tr("Unrecognized") != "Unrecognized" {
		t.Fatal("Unicode or fallback")
	}
}
func TestPlacementOnSmallerDisplay(t *testing.T) {
	a := rect{0, 0, 1280, 720}
	for _, r := range [][4]int32{{-2000, -2000, 3000, 3000}, {3000, 20, 3800, 650}, {10, 20, -50, -30}} {
		b := placement(r, a, 580, 575)
		if b.Left < 0 || b.Top < 0 || b.Right > 1280 || b.Bottom > 720 || b.Right-b.Left < 580 || b.Bottom-b.Top < 575 {
			t.Fatal(b)
		}
	}
}
func TestPreferencePreview(t *testing.T) {
	old, pal, mode, hc, w := prefs, ui, theme, highContrast, width
	defer func() { prefs, ui, theme, highContrast, width = old, pal, mode, hc, w }()
	prefs = profile.Settings{Version: 1, Keys: [3]string{"G", "K", "P"}}
	if shortcut('G', true, false) != add || shortcut('P', true, false) != settings || shortcut('K', true, true) != search || shortcut('F', true, false) != 0 {
		t.Fatal("remapping")
	}
	width = 900
	base := pitch()
	prefs.Compact = true
	if pitch() >= base {
		t.Fatal("compact")
	}
	for _, m := range []string{"dark", "light", "system"} {
		theme = m
		applyTheme()
		if !highContrast && (m == "light" && ui != light || m == "dark" && ui != dark) {
			t.Fatal(m)
		}
	}
	prefs.Accent = 2
	applyTheme()
	if !highContrast && ui.primary != accentColors[2] {
		t.Fatal("accent")
	}
}
func TestSanitizedDiagnostics(t *testing.T) {
	old := snapshot
	defer func() { snapshot = old }()
	snapshot = []profile.Profile{{Preferences: profile.Preferences{Name: "fictional-marker", DefaultProject: `D:\fictional-marker`}}}
	if s := appReport(); strings.Contains(s, "fictional-marker") || !strings.Contains(s, version) {
		t.Fatal("unsafe report")
	}
}
