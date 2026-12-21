package main

import (
	"fmt"
	"strings"
	"sync/atomic"

	"codexswitch/internal/detection"
	"codexswitch/internal/github"
	"codexswitch/internal/profile"
)

const (
	ghNav = 400 + iota
	ghBack
	ghRefresh
	ghConnect
	ghAccounts
	ghBrowser
	ghClone
	ghSettings
	ghPrefs
	ghUser
	ghName
	ghEmail
	ghSave
	ghUnlink
	ghSelectProfile
	ghSearch
	ghVisibility
	ghPrevPage
	ghNextPage
	ghOpen
	ghCopy
	ghURL
	ghPath
	ghBrowse
	ghSubmit
	ghLocal
	ghChanges
	ghFetch
	ghApply
	ghTree
	ghSource
	ghBranch
	ghProjects
	ghOlder
	ghNewer
	ghNoProfile
)
const ghRow = 600
const ghProgressMessage = 0x8003

var (
	ghProfile                                     profile.Profile
	accounts                                      []github.Account
	activeLogin, accountStatus, ghQuery, ghReturn string
	ghOffset, remotePage, visibility              int
	repositories                                  []github.Repository
	repository                                    github.Repository
	localGit                                      github.Status
	formURL, formPath, formBranch                 string
	progressText                                  atomic.Pointer[string]
)
var views = []string{"all", "private", "public"}

func ghClient() github.Client {
	var c github.Client
	if tools.Git.State == detection.Available {
		c.Git = tools.Git.Path
	}
	if tools.GH.State == detection.Available {
		c.GH = tools.GH.Path
	}
	return c
}
func preferredLogin() string {
	if ghProfile.GitHub == "" {
		return tr("None")
	}
	return "@" + ghProfile.GitHub
}
func ghLabel() string {
	if ghProfile.ID == "" {
		return tr("Choose a profile")
	}
	return ghProfile.Name
}
func ghInput() {
	switch page {
	case "ghPreferences":
		set(ghUser, ghProfile.GitHub)
		set(ghName, ghProfile.AuthorName)
		set(ghEmail, ghProfile.AuthorEmail)
		focus(ghUser)
	case "ghRepos":
		set(ghSearch, ghQuery)
		focus(ghSearch)
	case "ghClone":
		set(ghURL, formURL)
		set(ghPath, formPath)
		focus(ghURL)
	case "ghTree":
		set(ghBranch, formBranch)
		set(ghPath, formPath)
		focus(ghBranch)
	case "ghChanges":
		set(detailText, strings.Join(localGit.Changes, "\r\n"))
		focus(detailText)
	default:
		focus(ghBack)
	}
}
func filteredRepos() []github.Repository {
	var rows []github.Repository
	for _, r := range repositories {
		if strings.Contains(strings.ToLower(r.FullName+" "+r.Description), strings.ToLower(ghQuery)) {
			rows = append(rows, r)
		}
	}
	return rows
}
func ghCount() int {
	switch page {
	case "ghProfiles":
		return len(snapshot)
	case "ghRepos":
		return len(filteredRepos())
	case "ghAccounts":
		return len(accounts)
	}
	return 0
}

const ghRows = 5

func ghScroll(delta int) {
	ghOffset = max(0, min(ghOffset+delta, ghCount()-ghRows))
	layout()
}
func ghPanel(d canvas) {
	b := panel()
	x, y, w := b.x+24, b.y+18, b.w-48
	d.rect(b, ui.surface, ui.line, 12)
	title := map[string]string{"ghHome": "GitHub", "ghAccounts": "Verified CLI accounts", "ghPreferences": "GitHub & Git preferences", "ghProfiles": "Choose a profile", "ghRepos": "Repositories", "ghRepo": repository.FullName, "ghClone": "Clone repository", "ghLocal": "Git repository", "ghChanges": "Working tree changes", "ghTree": "Create worktree", "ghBusy": "Working…"}[page]
	d.text(x, y, w-90, 34, title, -22, ui.text)
	text := func(t int, s string) { d.text(x, y+t, w, 23, s, 14, ui.muted) }
	bold := func(t int, s string) { d.text(x, y+t, w, 26, s, -16, ui.text) }
	btn := func(id int, s, k string, left, t, width int) { d.btn(id, s, k, x+left, y+t, width, 36, ui.surface) }
	pair := func(a int, l string, b int, r string, t int) {
		btn(a, l, "", 0, t, w/2-5)
		btn(b, r, "", w/2+5, t, w/2-5)
	}
	if page == "ghBusy" {
		if label := progressText.Load(); label != nil {
			bold(100, *label)
		}
		text(150, "You can cancel this operation. Partial files may remain.")
		btn(stopScan, "Cancel", "", 0, 222, 135)
		return
	}
	btn(ghBack, "Back", "flat", w-76, 0, 76)
	switch page {
	case "ghHome":
		text(43, "Git for Windows   ·   "+tr(state(tools.Git))+"       GitHub CLI   ·   "+tr(state(tools.GH)))
		d.rect(box{x, y + 79, w, 95}, ui.hover, ui.line, 10)
		label := "Accounts not checked"
		if activeLogin != "" {
			label = tr("Active CLI account") + "   ·   @" + activeLogin
		} else if len(accounts) > 0 {
			label = "No verified active CLI account"
		}
		if tools.GH.State != detection.Available {
			label = "Install GitHub CLI for accounts and browsing"
		}
		d.text(x+14, y+87, w-28, 25, label, -16, ui.text)
		status := accountStatus
		if status == "" {
			status = "Refresh to verify accounts online. Local projects work offline."
		}
		d.text(x+14, y+114, w-28, 23, status, 14, ui.muted)
		pref := tr("Preferred") + "   ·   " + preferredLogin() + "   /   " + ghLabel()
		if github.Mismatch(ghProfile.GitHub, activeLogin) {
			pref = tr("Account mismatch") + "   ·   " + pref
		}
		d.text(x+14, y+139, w-28, 23, pref, 13, ui.text)
		btn(ghRefresh, "Refresh status", "", 0, 187, 142)
		btn(ghAccounts, "Accounts", "", 152, 187, 110)
		btn(ghConnect, "Connect account", "primary", 272, 187, w-272)
		pair(ghBrowser, "Browse repositories", ghClone, "Clone by URL", 240)
		pair(ghSelectProfile, "Profile preferences", ghSettings, "GitHub settings ↗", 288)
		btn(ghProjects, "Projects  →  More options  →  Git repository", "menu", 0, 337, w)
		text(386, "Git author, CLI login, VS Code session and Git transport can differ.")
		text(411, "Preferences never switch accounts or select Git credentials.")
		if tools.Git.State != detection.Available {
			text(437, "Install Git for Windows for local status, clone and worktrees.")
		}
	case "ghPreferences":
		bold(42, ghLabel())
		text(78, "Preferred GitHub login  ·  optional, without @")
		d.input(ghUser, "GitHub login", x, y+104, w)
		text(151, "Git author name")
		d.input(ghName, "Name", x, y+177, w)
		text(224, "Git author email")
		d.input(ghEmail, "Email", x, y+250, w)
		text(306, "Stored locally in portable metadata. These fields do not sign you in.")
		text(331, "Apply an author separately from a project's Git repository view.")
		btn(ghUnlink, "Clear association", "", 0, 390, 175)
		btn(ghSave, "Save preferences", "primary", w-178, 390, 178)
	case "ghProfiles", "ghAccounts", "ghRepos":
		var labels []string
		switch page {
		case "ghProfiles":
			text(51, "Select a profile for this action.")
			if ghReturn == "ghClone" || ghReturn == "ghTree" {
				btn(ghNoProfile, "No preferred profile", "", 0, 392, 200)
			}
			for _, p := range snapshot {
				s := p.Name
				if p.GitHub != "" {
					s += "   ·   @" + p.GitHub
				}
				labels = append(labels, s)
			}
		case "ghAccounts":
			text(51, "Select a verified login to save it as a profile preference.")
			for _, a := range accounts {
				s := "@" + a.Login + "    ·    " + tr("Verified")
				if a.Active {
					s += "    ·    " + tr("Active CLI account")
				}
				labels = append(labels, s)
			}
		case "ghRepos":
			if activeLogin == "" {
				text(52, "Personal and organization repositories")
				d.rect(box{x, y + 101, w, 143}, ui.hover, ui.line, 10)
				d.center(x+10, y+125, w-20, 34, "Verify your CLI account first", -18, ui.text)
				d.center(x+10, y+167, w-20, 26, "No repository data has been requested.", 14, ui.muted)
				d.center(x+10, y+192, w-20, 26, "Use Refresh status in GitHub to choose how to proceed.", 14, ui.muted)
				btn(ghClone, "Clone by URL", "", 0, 290, w)
				btn(ghProjects, "Browse local projects", "primary", 0, 340, w)
				return
			}
			text(42, trf("@%s   ·   Page %d   ·   Search filters this page only", activeLogin, remotePage))
			d.input(ghSearch, "Search this page", x, y+74, w-148)
			btn(ghVisibility, tr("Filter")+"   ·   "+tr(views[visibility]), "", w-138, 74, 138)
			for _, r := range filteredRepos() {
				labels = append(labels, r.FullName+"   ·   "+tr(r.Visibility))
			}
			if remotePage > 1 {
				btn(ghPrevPage, "Previous page", "", 0, 392, 148)
			}
			if len(repositories) == github.PageSize {
				btn(ghNextPage, "Next page", "", w-145, 392, 145)
			}
		}
		if len(labels) == 0 {
			text(165, map[string]string{"ghRepos": "No matches on this page. Try another page.", "ghAccounts": "No verified accounts. Return to GitHub and refresh.", "ghProfiles": "Create a profile from the dashboard first."}[page])
		}
		for i := 0; i < ghRows && ghOffset+i < len(labels); i++ {
			t := 124 + i*41
			d.rect(box{x, y + t, w, 38}, ui.surface, ui.line, 8)
			btn(ghRow+i, labels[ghOffset+i], "menu", 2, t+1, w-4)
		}
		if len(labels) > ghRows {
			btn(ghOlder, "‹", "", 0, 339, 42)
			btn(ghNewer, "›", "", w-42, 339, 42)
			d.center(x+48, y+339, w-96, 36, trf("%d – %d of %d", ghOffset+1, min(ghOffset+ghRows, len(labels)), len(labels)), 14, ui.muted)
		}
	case "ghRepo":
		text(52, tr("Visibility")+"   ·   "+tr(repository.Visibility)+"      "+tr("Updated")+"   ·   "+repository.Updated.Format("2006-01-02"))
		text(85, tr("Default branch")+"   ·   "+repository.Branch)
		bold(126, "Description")
		desc := []rune(repository.Description)
		for i := 0; i < 5 && len(desc) > 0; i++ {
			n := min(len(desc), 54)
			text(155+i*24, string(desc[:n]))
			desc = desc[n:]
		}
		pair(ghOpen, "Open on GitHub ↗", ghCopy, "Copy URL", 310)
		btn(ghClone, "Clone repository", "primary", 0, 367, w)
	case "ghClone", "ghTree":
		label := "GitHub HTTPS URL"
		id := ghURL
		hint := "https://github.com/owner/repository"
		action := "Review clone"
		if page == "ghTree" {
			label = "New branch from HEAD"
			id = ghBranch
			hint = "feature/my-change"
			action = "Review worktree"
		}
		text(48, label)
		d.input(id, hint, x, y+75, w)
		text(127, "New local folder  ·  browse for the parent or enter the full path")
		d.input(ghPath, "New destination", x, y+154, w-110)
		btn(ghBrowse, "Browse…", "", w-100, 154, 100)
		text(211, "Preferred Codex profile  ·  optional")
		btn(ghSelectProfile, ghLabel(), "", 0, 242, w)
		if page == "ghClone" {
			text(304, "HTTPS uses Git Credential Manager. Verify the transport account.")
			text(331, "A profile preference cannot guarantee private repository access.")
		} else {
			text(304, "Creates a new branch and linked working directory.")
			text(331, "Worktrees share repository configuration and Git objects.")
		}
		btn(ghSubmit, action, "primary", 0, 388, w)
	case "ghLocal":
		bold(40, localGit.Name)
		origin := localGit.Origin
		if origin == "" {
			origin = "Unavailable or hidden"
		}
		text(67, "Origin   ·   "+tr(origin))
		text(92, localGit.Branch+"   ·   "+trackingLabel(localGit.Tracking)+"   ·   "+trf("Changes %d", len(localGit.Changes)))
		text(117, tr("Last commit")+"   ·   "+tr(localGit.Last))
		text(142, tr("Local author")+"   ·   "+localGit.Local.String())
		text(167, tr("Effective author")+"   ·   "+localGit.Effective.String())
		pair(ghSelectProfile, ghLabel(), ghApply, "Apply local author…", 202)
		pair(ghChanges, "View changes", ghLocal, "Refresh status", 247)
		pair(ghOpen, "Open on GitHub ↗", ghCopy, "Copy repository URL", 292)
		pair(ghFetch, "Fetch origin…", ghTree, "Create worktree…", 337)
		btn(ghSource, "Open VS Code    ·    Ctrl+Shift+G for Source Control", "primary", 0, 391, w)
	case "ghChanges":
		text(51, "Index and working tree status   ·   local files only")
		d.btn(detailText, "Changed paths", "input", x, y+86, w, b.h-153, ui.surface)
	}
}
func trackingLabel(s string) string {
	var ahead, behind int
	if n, _ := fmt.Sscanf(s, "%d ahead  ·  %d behind", &ahead, &behind); n == 2 {
		return trf("%d ahead  ·  %d behind", ahead, behind)
	}
	return tr(s)
}
