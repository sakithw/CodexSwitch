package main

import (
	"codexswitch/internal/profile"
	"context"
	"fmt"
	"slices"
	"strings"
)

const (
	projectsNav = 300 + iota
	profilesNav
	addFolder
	scanFolders
	recentNav
	sortMode
	historyOptions
	librarySearch
	libraryPicker
	saveFolder
	selectFolder
	manageProfiles
	renameFolder
	pinFolder
	exploreFolder
	copyFolder
	deleteFolder
	forgetFolder
	launchFolder
	preferProfile
	assignProfile
	defaultFolder
	linkFolder
	retryFolder
	continueLaunch
	saveLimit
	clearGlobal
	importSelected
	stopScan
	allFolders
	checkFolder
	libraryBack
)
const projectRow = 2000

var (
	library                            profile.Library
	matches                            []profile.Project
	selected                           profile.Project
	participant                        profile.Profile
	recentOnly, selecting, partialScan bool
	order, libraryTop                  int
	term                               string
	discovered                         []string
	checked                            map[string]bool
	cancelScan                         context.CancelFunc
	retryProfile                       string
)

func projectRows() int { return max(1, (height-226)/84) }
func profileName(id string) string {
	for _, p := range snapshot {
		if p.ID == id {
			return p.Name
		}
	}
	return "Choose profile"
}
func projectMatches(l profile.Library, q string, recent bool, mode int) []profile.Project {
	rank := map[string]int{}
	for i, v := range l.Recent {
		rank[strings.ToUpper(v)] = i + 1
	}
	out := []profile.Project{}
	q = strings.ToUpper(strings.TrimSpace(q))
	for _, p := range l.Items {
		if recent && !p.Pinned && rank[strings.ToUpper(p.Path)] == 0 {
			continue
		}
		if strings.Contains(strings.ToUpper(p.Name+" "+p.Path), q) {
			out = append(out, p)
		}
	}
	slices.SortStableFunc(out, func(a, b profile.Project) int {
		if recent {
			if a.Pinned != b.Pinned {
				if a.Pinned {
					return -1
				}
				return 1
			}
			return rank[strings.ToUpper(a.Path)] - rank[strings.ToUpper(b.Path)]
		}
		if mode == 1 && !a.Opened.Equal(b.Opened) {
			return b.Opened.Compare(a.Opened)
		}
		if mode == 2 && a.Favorite != b.Favorite {
			if a.Favorite {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToUpper(a.Name), strings.ToUpper(b.Name))
	})
	return out
}
func updateMatches() {
	matches = projectMatches(library, term, recentOnly, order)
	libraryTop = max(0, min(libraryTop, len(matches)-projectRows()))
}
func folderMark(d canvas, x, y int) {
	d.rect(box{x + 8, y + 10, 12, 9}, ui.focus, ui.focus, 3)
	d.rect(box{x + 8, y + 14, 24, 16}, ui.hover, ui.focus, 3)
	d.rect(box{x + 10, y + 19, 20, 9}, ui.focus, ui.focus, 2)
}
func libraryPage(d canvas) {
	m := spacing()
	right := width - m
	w := right - m
	if d != 0 {
		mark(uintptr(d), m, 14, iconSize)
	}
	d.text(m+43, 10, 170, 40, "CodexSwitch", -19, ui.text)
	d.btn(profilesNav, "Profiles", "flat", right-339, 12, 85, 36, ui.bg)
	d.btn(ghNav, "GitHub", "", right-248, 12, 81, 36, ui.bg)
	d.btn(projectsNav, "Projects", "active", right-158, 12, 100, 36, ui.bg)
	d.btn(settings, "Settings", "gear", right-36, 12, 36, 36, ui.bg)
	d.rect(box{0, 59, width, 1}, ui.line, ui.line, 0)
	title := "Projects"
	if recentOnly {
		title = "Recent projects"
	}
	if selecting {
		title = "Select project"
	}
	d.text(m, 72, w-264, 43, title, -25, ui.text)
	d.btn(scanFolders, "Discover", "", right-250, 76, 105, 38, ui.bg)
	d.btn(addFolder, "＋  Add project", "primary", right-135, 76, 135, 38, ui.bg)
	d.input(librarySearch, "Search projects", m, 130, w-263)
	d.btn(recentNav, "Recent", active(recentOnly), right-252, 130, 94, 36, ui.bg)
	if recentOnly {
		d.btn(historyOptions, "History settings", "", right-148, 130, 148, 36, ui.bg)
	} else {
		d.btn(sortMode, []string{"Sort by name", "Last opened", "Favorites first"}[order], "", right-148, 130, 148, 36, ui.bg)
	}
	if len(matches) == 0 {
		y := height/2 - 12
		msg, sub := "Build your project library", "Add an existing folder or discover projects in a parent folder."
		if recentOnly {
			msg, sub = "No recent projects", "Open a project or pin it here from its menu."
		}
		if term != "" {
			msg, sub = "No matching projects", "Try a different name or folder path."
		}
		folderMark(d, width/2-20, y-48)
		d.center(m, y, w, 35, msg, -22, ui.text)
		d.center(m, y+40, w, 24, sub, 14, ui.muted)
		if term == "" && !recentOnly {
			d.btn(selectFolder, "Choose folder…", "primary", width/2-80, y+83, 160, 38, ui.bg)
		}
	}
	for i := libraryTop; i < min(libraryTop+projectRows(), len(matches)); i++ {
		p := matches[i]
		y := 182 + (i-libraryTop)*84
		id := projectRow + (i-libraryTop)*4
		d.rect(box{m, y, w, 77}, ui.surface, ui.line, 10)
		d.rect(box{m + 15, y + 20, 40, 40}, ui.hover, ui.hover, 9)
		folderMark(d, m+15, y+20)
		x := m + 69
		span := right - x - 235
		title := p.Name
		if p.Pinned {
			title = tr("Pinned") + "  ·  " + title
		}
		d.text(x, y+5, span, 26, title, -17, ui.text)
		d.text(x, y+30, span, 22, p.Path, 14, ui.muted)
		opened := ago(p.Opened)
		if p.Opened.IsZero() {
			opened = "No launch time"
		}
		line := profileName(p.Preferred)
		if p.Preferred == "" {
			line = tr(line)
		}
		if !prefs.HideRecent {
			line += "   ·   " + tr(opened)
		}
		d.text(x, y+52, span, 21, line, 13, ui.muted)
		style := "emptyStar"
		if p.Favorite {
			style = "star"
		}
		d.btn(id+1, checkLabel(p.Favorite, tr("Favorite ")+p.Name), style, right-228, y+24, 33, 33, ui.surface)
		action := "Open VS Code"
		if p.Preferred == "" {
			action = "Select profile"
		}
		if selecting {
			action = "Use project"
		}
		d.btn(id, action, "primary", right-187, y+23, 135, 36, ui.surface)
		d.btn(id+3, tr("More options for ")+p.Name, "more", right-44, y+24, 32, 32, ui.surface)
	}
	d.rect(box{0, height - 44, width, 1}, ui.line, ui.line, 0)
	label := trf("%d projects   ·   Drop a folder here to add it", len(matches))
	if selecting {
		label = tr("Choosing for ") + current.Name
	}
	if busy {
		label = "Working…"
	}
	d.text(m, height-44, w-190, 44, label, 13, ui.muted)
	if len(matches) > projectRows() {
		d.btn(previous, "‹", "", right-171, height-39, 36, 32, ui.bg)
		d.center(right-133, height-39, 95, 32, fmt.Sprintf("%d – %d", libraryTop+1, min(libraryTop+projectRows(), len(matches))), 13, ui.text)
		d.btn(next, "›", "", right-36, height-39, 36, 32, ui.bg)
	}
}

func libraryPanel(d canvas) {
	if page == "library" {
		libraryPage(d)
		return
	}
	b := panel()
	x, y, w := b.x+24, b.y+18, b.w-48
	d.rect(b, ui.surface, ui.line, 12)
	btn := func(id int, s, k string, t int) { d.btn(id, s, k, x, y+t, w, 36, ui.surface) }
	txt := func(s string, t int) { d.text(x, y+t, w, 24, s, 14, ui.muted) }
	title := map[string]string{"libAdd": "Add project", "libEdit": "Project details", "libMenu": selected.Name, "libChoose": "Select profile", "libAssign": participant.Name, "libHistory": "Recent projects", "libMissing": "Project unavailable", "libConflict": "Possible editing conflict", "libScan": "Discovering projects", "libReview": "Review projects"}[page]
	d.text(x, y, w-90, 34, title, -22, ui.text)
	if page == "libScan" {
		txt("Looking for project files up to three levels deep…", 65)
		btn(stopScan, "Cancel discovery", "", 118)
		return
	}
	d.btn(libraryBack, "Back", "flat", x+w-76, y, 76, 34, ui.surface)
	switch page {
	case "libAdd", "libEdit":
		txt("Project folder", 60)
		d.input(folder, "Absolute folder path", x, y+90, w-109)
		d.btn(selectFolder, "Browse…", "", x+w-101, y+90, 101, 36, ui.surface)
		txt("Display name", 151)
		d.input(name, "Use the folder name if blank", x, y+181, w)
		txt("Projects can be shared by several local profiles.", 250)
		txt("Only the reference is saved. Your files stay in place.", 277)
		label := "Add project"
		if page == "libEdit" {
			label = "Save changes"
		}
		if !selected.Opened.IsZero() {
			txt(tr("Last successful handoff")+"   ·   "+selected.Opened.Local().Format("2 Jan 2006  15:04:05"), 307)
		}
		btn(saveFolder, label, "primary", 350)
	case "libMenu":
		txt(selected.Path, 42)
		btn(manageProfiles, tr("Profiles and shortcuts")+"   ·   "+profileName(selected.Preferred), "menu", 80)
		btn(renameFolder, "Edit name or folder…", "menu", 120)
		btn(pinFolder, checkLabel(selected.Pinned, "Pin to recent projects"), "menu", 160)
		btn(exploreFolder, "Open folder in Explorer", "menu", 200)
		btn(copyFolder, "Copy full path", "menu", 240)
		d.btn(checkFolder, "Check availability", "menu", x, y+280, 190, 36, ui.surface)
		d.btn(ghLocal, "Git repository…", "", x+202, y+280, w-202, 36, ui.surface)
		btn(forgetFolder, "Forget from global history", "menu", 320)
		btn(deleteFolder, "Remove from library…", "danger", 360)
		btn(launchFolder, "Open VS Code", "primary", 409)
	case "libHistory":
		txt("History limit for global and profile lists (1–1000)", 60)
		d.input(name, "Number of projects", x, y+92, w)
		txt("Reducing the limit trims existing history. Pins stay visible.", 147)
		btn(saveLimit, "Apply limit", "primary", 203)
		btn(clearGlobal, "Clear global history…", "danger", 263)
	case "libChoose", "libReview":
		if page == "libChoose" {
			txt(selected.Name, 44)
			txt("Choose a profile to launch or manage its assignment.", 72)
			if len(snapshot) == 0 {
				txt("Create a profile from the Profiles dashboard first.", 155)
			}
		} else {
			txt("Select folders to import. Existing entries are preserved.", 44)
			if partialScan {
				txt("Partial scan. Some folders were inaccessible or the limit was reached.", 72)
			} else {
				txt(trf("%d candidates", len(discovered)), 72)
			}
			if len(discovered) == 0 {
				txt("No project markers found in the selected folders.", 156)
			}
			if len(discovered) > 0 {
				d.btn(allFolders, "Toggle all", "", x, y+105, 110, 34, ui.surface)
			}
			btn(importSelected, "Import selected", "primary", b.h-78)
		}
		n := listCount()
		if n > listRows() {
			d.btn(previous, "‹", "", x+w-170, y+105, 36, 34, ui.surface)
			d.center(x+w-132, y+105, 93, 34, fmt.Sprintf("%d – %d", offset+1, min(n, offset+listRows())), 13, ui.muted)
			d.btn(next, "›", "", x+w-36, y+105, 36, 34, ui.surface)
		}
		for i := 0; i < listRows() && offset+i < n; i++ {
			j := offset + i
			var s string
			if page == "libChoose" {
				p := snapshot[j]
				s = p.Name
				if p.ID == selected.Preferred {
					s += "   ·   " + tr("Preferred")
				} else if slices.Contains(selected.Profiles, p.ID) {
					s += "   ·   " + tr("Assigned")
				}
			} else {
				s = checkLabel(checked[discovered[j]], discovered[j])
			}
			btn(itemBase+i, s, "menu", 150+i*40)
		}
	case "libAssign":
		txt(selected.Name, 50)
		txt(selected.Path, 78)
		btn(launchFolder, "Open VS Code", "primary", 128)
		btn(assignProfile, checkLabel(slices.Contains(selected.Profiles, participant.ID), "Assigned to this project"), "menu", 184)
		btn(preferProfile, checkLabel(selected.Preferred == participant.ID, "Preferred profile"), "menu", 230)
		btn(defaultFolder, checkLabel(strings.EqualFold(participant.DefaultProject, selected.Path), "Default project for this profile"), "menu", 276)
		btn(linkFolder, "Create desktop shortcut", "menu", 322)
	case "libMissing":
		txt(selected.Name, 53)
		txt(selected.Path, 82)
		txt("Check the drive, network connection or folder permissions.", 137)
		txt("Locate a moved folder to update its saved references.", 165)
		btn(retryFolder, "Retry", "primary", 222)
		btn(selectFolder, "Locate folder…", "", 270)
		if library.Find(selected.Path) != nil {
			btn(deleteFolder, "Remove from library…", "danger", 318)
		}
	case "libConflict":
		txt(selected.Path, 61)
		txt("A different profile launched this folder and its editor is still running.", 115)
		txt("The folder may have closed. Simultaneous edits can conflict.", 145)
		btn(continueLaunch, "Continue with launch", "primary", 225)
		btn(profilesNav, "Cancel launch", "", 272)
	}
}
