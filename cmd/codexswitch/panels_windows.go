package main

import (
	"codexswitch/internal/detection"
	"fmt"
	"strings"
)

func checkLabel(on bool, label string) string {
	if on {
		return "✓   " + label
	}
	return "○   " + label
}
func dialog(d canvas) {
	if strings.HasPrefix(page, "gh") {
		ghPanel(d)
		return
	}
	if strings.HasPrefix(page, "lib") {
		libraryPanel(d)
		return
	}
	b := panel()
	x, y, w := b.x+24, b.y+18, b.w-48
	bottom := b.y + b.h - 58
	d.rect(b, ui.surface, ui.line, 12)
	title := map[string]string{"new": "New profile", "edit": "Edit profile", "duplicate": "Duplicate preferences", "settings": "Settings", "project": "Choose project", "legacy": "Import existing profiles", "menu": current.Name}[page]
	if page == "setup" {
		title = "Set up Codex"
	}
	if page == "diagnostics" {
		title = "Profile diagnostics"
	}
	d.text(x, y, w-54, 34, title, -23, ui.text)
	d.btn(cancel, "Close", "flat", x+w-60, y, 60, 32, ui.surface)
	btn := func(id int, s, k string, a, t, n int) { d.btn(id, s, k, x+a, y+t, n, buttonH, ui.surface) }
	txt := func(s string, t int) { d.text(x, y+t, w, 24, s, 14, ui.muted) }
	submit := func(id int, s string) { d.btn(id, s, "primary", x+w-166, bottom, 166, 38, ui.surface) }
	switch page {
	case "setup":
		d.text(x, y+49, w, 30, current.Name, -18, ui.text)
		txt("Open VS Code and sign in through the official Codex extension.", 90)
		txt("Your profile settings will be kept separately.", 114)
		txt("Choose the Codex icon or press Ctrl+Shift+P in VS Code and run", 159)
		d.text(x, y+184, w, 25, "Codex: Open Codex Sidebar", -15, ui.text)
		txt("Extension files   ·   "+state(tools.Extension), 230)
		txt("Sign-in status available in VS Code. Account isolation unverified.", 257)
		btn(checkExtension, "Check extension", "", 0, 299, 148)
		btn(diagnose, "Diagnostics", "", 158, 299, 122)
		btn(edit, "Edit profile", "", 290, 299, 116)
		btn(settings, "Dependency settings", "", 0, 347, 186)
		if project(current) == "" {
			submit(changeProject, "Select project")
		} else {
			submit(launch, "Open VS Code")
		}
	case "diagnostics":
		txt("Local details include personal paths. Share only the safe summary.", 44)
		d.btn(detailText, "Local profile details", "input", x, y+80, w, bottom-y-93, ui.surface)
		btn(diagnose, "Refresh status", "", 0, bottom-y, 132)
		btn(setupGuide, "Setup guide", "", 142, bottom-y, 117)
		d.btn(copySummary, "Copy safe summary", "primary", x+w-186, bottom, 186, 38, ui.surface)
	case "new", "duplicate", "edit":
		txt("Profile name", 53)
		if field == "name" {
			d.text(x+115, y+53, w-178, 24, problem, 13, ui.danger)
		}
		d.input(name, "Profile name", x, y+82, w-72)
		if d != 0 {
			avatar(uintptr(d), x+w-54, y+69, 52, get(name), picked)
		}
		txt("Description (optional)", 130)
		d.input(description, "Description", x, y+158, w)
		txt("Profile color", 206)
		for i, s := range colors {
			d.btn(swatch+i, s, "swatch", x+44*i, y+235, 32, 32, ui.surface)
		}
		txt("Default project folder", 281)
		d.input(folder, "Optional folder path", x, y+308, w-104)
		btn(browse, "Browse…", "", w-96, 308, 96)
		if field == "folder" {
			d.text(x, y+344, w, 23, problem, 13, ui.danger)
		}
		if page == "edit" {
			label := "GitHub & Git preferences"
			if current.GitHub != "" {
				label = "GitHub   ·   @" + current.GitHub
			}
			btn(ghPrefs, label, "", 137, 373, w-137)
		}
		btn(favorite, checkLabel(starred, "Favorite"), active(starred), 0, 373, 124)
		if page == "new" {
			d.text(x, y+420, w, 22, "Sign in through the official Codex extension after opening VS Code.", 13, ui.muted)
		}
		submit(save, map[string]string{"new": "Create profile", "edit": "Save changes", "duplicate": "Duplicate profile"}[page])
	case "settings":
		txt("Appearance", 46)
		for i, s := range []string{"System", "Light", "Dark"} {
			btn(themeBase+i, s, active(theme == []string{"system", "light", "dark"}[i]), i*112, 73, 104)
		}
		btn(keep, checkLabel(stay, "Keep CodexSwitch open after launch"), active(stay), 0, 122, 306)
		d.text(x, y+171, w, 23, "Dependencies", -16, ui.text)
		for i, t := range []detection.Tool{tools.Code, tools.Extension, tools.Git, tools.GH, tools.Codex} {
			a := i % 2 * (w / 2)
			d.text(x+a, y+199+i/2*25, w/2, 24, []string{"VS Code", "Codex files", "Git", "GitHub CLI", "Codex CLI"}[i]+"   ·   "+state(t), 14, ui.muted)
		}
		d.text(x+w/2, y+249, w/2, 24, "Authentication unknown", 13, ui.muted)
		btn(refresh, "Refresh", "", 0, 284, 95)
		btn(locate, "Locate VS Code…", "", 104, 284, 158)
		btn(market, "Marketplace", "", 271, 284, 121)
		btn(install, "Install Codex", "", 401, 284, w-401)
		d.text(x, y+339, w, 23, "Profiles", -16, ui.text)
		btn(legacy, "Import legacy profiles", "", 0, 369, 188)
		d.text(x, bottom-18, w, 24, "CodexSwitch  "+version, -15, ui.text)
		d.text(x, bottom+9, w, 22, "Independent, unofficial app. Not affiliated with OpenAI or Microsoft.", 13, ui.muted)
	case "menu":
		txt("Current project", 46)
		d.text(x, y+73, w, 24, project(current), 14, ui.text)
		fav := "Add to favorites"
		if current.Favorite {
			fav = "Remove from favorites"
		}
		for i, id := range []int{launch, history, changeProject, edit, duplicate, toggle, setupGuide, diagnose, remove} {
			k := "menu"
			if id == remove {
				k = "danger"
			}
			btn(id, []string{"Open VS Code", "Open recent project…", "Change project…", "Edit profile", "Duplicate preferences", fav, "Codex setup guide", "Profile diagnostics", "Remove profile…"}[i], k, 0, 107+40*i, w)
		}
	case "project", "legacy":
		if page == "project" {
			txt("Current project  ·  Select or paste a folder", 43)
			d.input(folder, "Project folder", x, y+72, w-106)
			btn(browse, "Browse…", "", w-96, 72, 96)
			btn(libraryPicker, "Library…", "", 285, 118, 112)
			btn(makeDefault, checkLabel(asDefault, "Set as default"), active(asDefault), 0, 118, 150)
			if current.DefaultProject != "" {
				btn(useDefault, "Use default", "", 160, 118, 115)
			}
			if problem != "" {
				d.text(x, y+154, w, 22, problem, 13, ui.danger)
			}
			txt("Recent projects", 180)
			if len(current.Recent) == 0 {
				txt("No recent projects yet.", 216)
			} else {
				d.btn(forget, "Forget selected", "flat", x, bottom, 130, 36, ui.surface)
				d.btn(clearHistory, "Clear history", "flat", x+138, bottom, 122, 36, ui.surface)
			}
			submit(reset, "Use project")
		} else {
			c := candidates[legacyIndex]
			txt("Profile name", 43)
			d.input(name, "Profile name", x, y+72, w)
			txt(c.CodexHome, 117)
			txt(c.UserData, 142)
			txt("Link folders in place", 180)
			submit(importOne, "Import selected")
		}
		for i := 0; i < listRows() && offset+i < listCount(); i++ {
			n := offset + i
			var s string
			selected := false
			if page == "legacy" {
				c := candidates[n]
				state := "Ready"
				if !c.HasHome || !c.HasUserData {
					state = "Incomplete"
				}
				if c.Imported {
					state = "Already imported"
				}
				s = "Account " + c.Number + "    ·    " + state
				selected = n == legacyIndex
			} else {
				s = current.Recent[n]
				selected = s == get(folder)
			}
			k := "menu"
			if selected {
				k = "active"
			}
			btn(itemBase+i, s, k, 0, 210+i*40, w)
		}
		if listCount() > listRows() {
			btn(previous, "‹", "", w-136, 168, 34)
			btn(next, "›", "", w-34, 168, 34)
			d.center(x+w-100, y+170, 64, 32, fmt.Sprintf("%d / %d", offset/listRows()+1, (listCount()+listRows()-1)/listRows()), 12, ui.muted)
		}
	}
}
