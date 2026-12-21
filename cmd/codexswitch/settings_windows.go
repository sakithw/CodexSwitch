package main

import (
	"codexswitch/internal/profile"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	prefs         = profile.Settings{Version: 1}
	section       int
	sections      = []string{"General", "Appearance", "Profiles", "Projects", "VS Code", "Codex", "GitHub", "Keyboard shortcuts", "Backup and restore", "Diagnostics", "About", "Updates"}
	accentColors  = []int{0x5456df, 0x087563, 0x995119, 0x8545bd, 0x1266b1}
	defaultViews  = []string{"Profiles", "Projects", "Recent projects", "Settings"}
	sortLabels    = []string{"Favorites first", "Name", "Group", "Custom order"}
	exportFlags   = profile.Sections{Preferences: true, Profiles: true, Colors: true, Groups: true, Favorites: true, Projects: true, Associations: true, Keys: true}
	preview       *profile.Preview
	restoreIndex  int
	replaceImport bool
)

const (
	sectionBase = 700
	toggleBase  = 720
	accentBase  = 740
	exportBase  = 750
)
const (
	languageButton = 770 + iota
	startupButton
	resetOptions
	sortButton
	personalize
	groupInput
	symbolButton
	orderInput
	customColor
	saveStyle
	automatic
	titleOnly
	colorOnly
	titleColor
	codexDocs
	appCopy
	keyOne
	keyTwo
	keyThree
	saveKeys
	resetKeys
	exportPage
	exportNow
	importPage
	restoreMode
	restoreBrowse
	restoreNext
	restorePrevious
	restoreNow
	repositoryButton
	docsButton
	trayExit
	trayShow
	traySettings
)

func toggles(v *profile.Settings) []*bool {
	return []*bool{&v.KeepOpen, &v.RememberProfile, &v.RememberProject, &v.RememberWindow, &v.RememberFilter, &v.Tray, &v.Compact, &v.Descriptions, &v.HideRecent, &v.HideStatus, &v.SkipProfilePrompt, &v.SkipProjectPrompt}
}
func exports(v *profile.Sections) []*bool {
	return []*bool{&v.Preferences, &v.Profiles, &v.Colors, &v.Groups, &v.Favorites, &v.Projects, &v.Associations, &v.Keys, &v.Usernames, &v.Paths}
}
func settingsView(d canvas) {
	w := min(width-26, 834)
	h := min(height-22, 596)
	left := (width - w) / 2
	start := (height - h) / 2
	nav := min(196, w/3)
	d.rect(box{left, start, w, h}, ui.surface, ui.line, 12)
	d.text(left+21, start+13, nav-24, 37, "Settings", -22, ui.text)
	gap := min(45, (h-68)/len(sections))
	for i, s := range sections {
		k := "menu"
		if section == i {
			k = "current"
		}
		d.btn(sectionBase+i, s, k, left+10, start+57+i*gap, nav-17, gap-4, ui.surface)
	}
	d.rect(box{left + nav + 4, start + 14, 1, h - 28}, ui.line, ui.line, 0)
	x, y := left+nav+22, start+15
	w -= nav + 41
	d.text(x, y, w-73, 35, sections[section], -21, ui.text)
	d.btn(cancel, "Close", "flat", x+w-66, y, 66, 33, ui.surface)
	btn := func(id int, s, k string, t int) { d.btn(id, s, k, x, y+t, w, 34, ui.surface) }
	pair := func(id int, s string, id2 int, s2 string, t int) {
		d.btn(id, s, "", x, y+t, w/2-4, 34, ui.surface)
		d.btn(id2, s2, "", x+w/2+4, y+t, w/2-4, 34, ui.surface)
	}
	note := func(t int, s string) { d.text(x, y+t, w, 24, s, 14, ui.muted) }
	check := func(i int, label string, t int) {
		on := *toggles(&prefs)[i]
		if i >= 10 {
			on = !on
		}
		btn(toggleBase+i, checkLabel(on, label), "menu", t)
	}
	who := current.Name
	if who == "" {
		who = "No profile selected"
	}
	switch section {
	case 0:
		pair(languageButton, "English  /  සිංහල", startupButton, tr("Start")+"  ·  "+tr(defaultViews[prefs.Startup]), 53)
		for i, s := range []string{"Keep open after launch", "Remember selected profile", "Remember selected project", "Remember window size and position", "Restore dashboard filter", "Use system tray when closed"} {
			check(i, s, 103+i*40)
		}
		note(354, "Tray off and keep-open off exits after launch.")
		note(381, "Tray on keeps the launcher available until Exit.")
		btn(resetOptions, "Reset preferences…", "", 423)
	case 1:
		for i, s := range []string{"System", "Light", "Dark"} {
			d.btn(themeBase+i, s, active(theme == strings.ToLower(s)), x+i*w/3, y+54, w/3-5, 34, ui.surface)
		}
		note(103, "Accent color")
		for i, s := range []string{"Indigo", "Teal", "Amber", "Violet", "Blue"} {
			d.btn(accentBase+i, s, "accent", x+i*48, y+132, 39, 34, ui.surface)
		}
		check(6, "Compact profile layout", 181)
		check(7, "Show profile descriptions", 221)
		check(8, "Hide recent project information", 261)
		check(9, "Hide dependency bar", 301)
		btn(sortButton, tr("Sort")+"  ·  "+tr(sortLabels[prefs.Sort]), "", 349)
		d.rect(box{x, y + 404, w, 47}, ui.hover, ui.line, 8)
		d.rect(box{x + 10, y + 414, 27, 27}, ui.primary, ui.primary, 8)
		sample := tr("Profile preview")
		if prefs.Compact {
			sample += "  ·  " + tr("Compact profile layout")
		}
		d.text(x+49, y+408, w-55, 38, sample, -15, ui.text)
	case 2:
		note(55, who)
		check(10, "Confirm profile removal", 93)
		if current.ID != "" {
			btn(personalize, "Personalize profile", "", 145)
			btn(edit, "Edit profile and default project", "", 190)
			btn(diagnose, "Profile diagnostics", "", 235)
		}
		btn(legacy, "Import legacy profiles", "", 295)
		btn(add, "New profile", "primary", 345)
	case 3:
		check(11, "Confirm project removal", 58)
		btn(projectsNav, "Project library", "", 112)
		btn(recentNav, "Recent projects", "", 158)
		note(231, "Use Recent → History settings to change limits.")
		note(264, "Use Locate to reconnect a moved project.")
		note(297, "Removing a reference keeps project files.")
	case 4:
		note(55, "VS Code   ·   "+tr(state(tools.Code)))
		note(81, tools.Code.Path)
		pair(locate, "Locate VS Code…", automatic, "Automatic", 120)
		note(170, "Shared extensions folder")
		note(197, sharedDirectory())
		note(240, who)
		if current.Type == "native" {
			note(267, "New profile settings files only. Existing files stay unchanged.")
			pair(titleOnly, "Set title…", colorOnly, "Set color…", 308)
			btn(titleColor, "Set title and color…", "", 353)
		}
		btn(refresh, "Refresh dependencies", "", 414)
	case 5:
		note(54, "Codex   ·   "+tr(state(tools.Extension))+"  "+tools.Extension.Version)
		note(82, "Sign in inside the official VS Code extension.")
		note(108, "Sign-in may be required again on another PC.")
		pair(market, "Marketplace", codexDocs, "Documentation", 149)
		btn(install, "Install Codex", "", 193)
		if current.ID != "" && store != nil {
			note(247, who)
			// Two short lines keep the file name visible and the user name off screen.
			e := store.EnvironmentFor(current)
			note(273, "CODEX_HOME  /  config.toml")
			note(299, shortPath(filepath.Dir(e.CodexHome)))
			note(320, filepath.Join(filepath.Base(e.CodexHome), "config.toml"))
			pair(diagnose, "Diagnostics", setupGuide, "Setup guide", 346)
		}
		btn(refresh, "Refresh status", "", 403)
	case 6:
		note(55, "Git   ·   "+tr(state(tools.Git)))
		note(81, "GitHub CLI   ·   "+tr(state(tools.GH)))
		note(130, who)
		login := current.GitHub
		if login == "" {
			login = tr("None")
		}
		note(158, tr("Preferred account")+"   ·   "+login)
		note(196, "Preferences do not select Git credentials.")
		if current.ID != "" {
			btn(ghPrefs, "Profile preferences", "", 236)
		}
		btn(ghNav, "GitHub", "primary", 286)
		btn(refresh, "Refresh dependencies", "", 341)
	case 7:
		note(54, "Local shortcuts  ·  Ctrl + one key from N F G K L P J M U ,")
		for i, s := range []string{"New profile or project", "Search", "Settings"} {
			t := 94 + i*50
			d.text(x, y+t, w-80, 34, s, 15, ui.text)
			d.input(keyOne+i, "Key", x+w-68, y+t, 68)
		}
		pair(saveKeys, "Save keys", resetKeys, "Restore defaults", 252)
		for i, s := range []string{"F2   ·   Edit selection", "F5   ·   Refresh", "Enter   ·   Activate     /     Esc   ·   Back", "Tab / Shift+Tab   ·   Move focus", "↑ ↓   ·   Navigate     /     Home, End, PgUp, PgDn"} {
			note(307+i*30, s)
		}
	case 8:
		note(56, "Export portable metadata only.")
		note(84, "Names and paths may contain personal information.")
		note(112, "Credentials and sessions are excluded.")
		d.input(backupPath, "Optional local backup file (.json)", x, y+150, w)
		btn(exportPage, "Export metadata…", "primary", 202)
		btn(importPage, "Preview a backup…", "", 246)
		note(300, "Review and reconnect folders before restoring.")
		note(334, "A local recovery copy is saved before import.")
	case 9:
		for i, s := range strings.Split(appReport(), "\r\n") {
			note(52+i*27, s)
		}
		pair(appCopy, "Copy diagnostics", refresh, "Refresh", 390)
	case 11:
		updatesView(d, x, y, w)
	case 10:
		if d != 0 {
			mark(uintptr(d), x, y+63, 58)
		}
		d.text(x+74, y+62, w-79, 32, "CodexSwitch  "+version, -20, ui.text)
		note(128, "Switch accounts. Keep coding.")
		note(160, "Portable Windows application  ·  x64")
		note(207, "Independent, unofficial application.")
		note(237, "Unaffiliated with OpenAI, Microsoft or GitHub.")
		note(267, "MIT License  ·  Sakith Wijesinghe")
		pair(repositoryButton, "Repository ↗", docsButton, "Documentation", 330)
	}
}

func appReport() string {
	var v struct {
		Size, Major, Minor, Build, Platform uint32
		CSD                                 [128]uint16
	}
	v.Size = uint32(unsafe.Sizeof(v))
	syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion").Call(uintptr(unsafe.Pointer(&v)))
	return fmt.Sprintf("CodexSwitch %s · %s\r\nWindows NT %d.%d · build %d\r\n%s · %s\r\n%s · %d\r\n%s · %d\r\nVS Code · %s\r\nCodex · %s\r\nGit · %s\r\nGitHub CLI · %s\r\n%s · 1\r\n%s", version, runtime.GOARCH, v.Major, v.Minor, v.Build, tr("Portable storage accessible"), tr(yesNo(store != nil && storageOK)), tr("Profiles"), len(snapshot), tr("Projects"), len(library.Items), tr(state(tools.Code)), tr(state(tools.Extension)), tr(state(tools.Git)), tr(state(tools.GH)), tr("Metadata schema"), tr("Refresh after reconnecting your drive."))
}
func sharedDirectory() string {
	return filepath.Join(os.Getenv("USERPROFILE"), ".vscode", "extensions")
}

func yesNo(v bool) string {
	if v {
		return "Yes"
	}
	return "No"
}

// shortPath abbreviates the Windows user folders.
func shortPath(path string) string {
	for _, name := range []string{"LOCALAPPDATA", "USERPROFILE"} {
		if base := os.Getenv(name); base != "" && len(path) > len(base) && strings.EqualFold(path[:len(base)+1], base+`\`) {
			return "%" + name + "%" + path[len(base):]
		}
	}
	return path
}
