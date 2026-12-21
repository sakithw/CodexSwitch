package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"codexswitch/internal/github"
	"codexswitch/internal/profile"
)

// Reuse the single-worker gate. Only numeric Git progress and fixed labels
// can reach this UI. The completion closure always runs on the UI thread.
func ghWork(label string, task func(context.Context) (func(), error)) {
	back := page
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	cancelScan = cancel
	progressText.Store(&label)
	openPage("ghBusy")
	work(func() (func(), error) {
		next, err := task(ctx)
		return func() {
			cancel()
			cancelScan = nil
			if err != nil {
				openPage(back)
				if errors.Is(err, context.Canceled) {
					return
				}
				if back == "ghHome" || back == "ghRepos" {
					if errors.Is(err, github.ErrOffline) {
						accountStatus = "Offline. Check your network and refresh."
					}
					if errors.Is(err, github.ErrChanged) || errors.Is(err, github.ErrLogin) {
						accounts = nil
						activeLogin = ""
						repositories = nil
						accountStatus = "Refresh accounts to verify sign-in."
						openPage("ghHome")
					}
				}
				notice(err.Error())
				return
			}
			next()
		}, nil
	})
}
func checkAccounts() {
	c := ghClient()
	accounts = nil
	activeLogin = ""
	accountStatus = ""
	repositories = nil
	ghWork("Checking GitHub CLI accounts…", func(ctx context.Context) (func(), error) {
		rows, err := c.Accounts(ctx)
		return func() {
			accounts = rows
			for _, a := range rows {
				if a.Active {
					activeLogin = a.Login
				}
			}
			accountStatus = fmt.Sprintf("%d verified   ·   Last checked %s", len(rows), time.Now().Format("15:04"))
			openPage("ghHome")
		}, err
	})
}
func browsePage(n, filter int) {
	if activeLogin == "" {
		openPage("ghRepos")
		return
	}
	c := ghClient()
	login := activeLogin
	ghWork("Loading repositories for @"+login+"…", func(ctx context.Context) (func(), error) {
		rows, err := c.Repositories(ctx, login, n, views[filter])
		return func() {
			repositories = rows
			remotePage = n
			visibility = filter
			ghOffset = 0
			openPage("ghRepos")
		}, err
	})
}
func inspectGit() {
	c := ghClient()
	path := selected.Path
	ghWork("Reading local Git metadata…", func(ctx context.Context) (func(), error) {
		st, err := c.Inspect(ctx, path)
		return func() { localGit = st; openPage("ghLocal") }, err
	})
}
func applyIdentity() {
	p := ghProfile
	target := github.Identity{Name: p.AuthorName, Email: p.AuthorEmail}
	if p.ID == "" || !target.Valid() {
		notice("Choose a profile with a saved author name and email in GitHub preferences.")
		return
	}
	st := localGit
	c := ghClient()
	msg := "Change repository-local Git identity?\n\n" + st.Path + "\nCurrent local: " + st.Local.String() + "\nEffective: " + st.Effective.String() + "\nProposed: " + target.String() + "\n\nThis affects other profiles and linked worktrees. It does not select GitHub credentials."
	if !ask(msg) {
		return
	}
	work(func() (func(), error) { return inspectGit, c.SetLocal(context.Background(), st, target) })
}
func saveGHPreferences(login, name, email string) {
	id := ghProfile.ID
	login = strings.TrimSpace(login)
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if github.Safe(login+name+email) != login+name+email {
		notice("Use only a login and author details. Keep credentials out of preferences.")
		return
	}
	work(func() (func(), error) {
		err := store.Update(id, func(v *profile.Preferences) { v.GitHub = login; v.AuthorName = name; v.AuthorEmail = email })
		if err != nil {
			return nil, err
		}
		ps, err := store.List()
		return func() {
			snapshot = ps
			show(id)
			withProfile(id, func(p profile.Profile) { ghProfile = p; openPage("ghHome") })
		}, err
	})
}
func rememberForm() {
	formPath = strings.TrimSpace(get(ghPath))
	if page == "ghClone" {
		formURL = strings.TrimSpace(get(ghURL))
	} else {
		formBranch = strings.TrimSpace(get(ghBranch))
	}
}
func createCheckout() {
	rememberForm()
	path := filepath.Clean(formPath)
	clone := page == "ghClone"
	c := ghClient()
	p := ghProfile
	st := localGit
	branch := formBranch
	if c.Git == "" {
		notice(github.ErrGit.Error())
		return
	}
	if !profile.ValidPath(path) || len(filepath.VolumeName(path)) != 2 {
		notice(github.ErrDestination.Error())
		return
	}
	url := ""
	label := "Creating worktree…"
	proposal := "Create branch " + branch + " from HEAD of " + st.Path + " and register a linked worktree?"
	if clone {
		var err error
		url, err = github.URL(formURL)
		if err != nil {
			notice(err.Error())
			return
		}
		label = "Starting clone…"
		proposal = "Clone " + url + " over HTTPS?\nGit Credential Manager selects credentials independently of the CLI and profile."
	}
	if !ask(proposal + "\n\nNew directory: " + path + "\nAdd to library. Profile: " + ghLabel() + "\n\nContinue only with a trusted repository.") {
		return
	}
	ghWork(label, func(ctx context.Context) (func(), error) {
		var err error
		if clone {
			err = c.Clone(ctx, url, path, func(s string) {
				progressText.Store(&s)
				user32.NewProc("PostMessageW").Call(window, ghProgressMessage, 0, 0)
			})
		} else {
			err = c.Worktree(ctx, st, path, branch)
		}
		if err != nil {
			return nil, err
		}
		v := profile.Project{Path: path, Name: filepath.Base(path)}
		if p.ID != "" {
			v.Assign(p.ID)
			v.Preferred = p.ID
		}
		if err := store.SaveProject("", v); err != nil {
			return nil, errors.New("Git completed but the library could not be updated. The new folder was preserved. Check Projects before retrying")
		}
		return func() {
			selecting = false
			term = ""
			recentOnly = false
			selected = v
			loadLibrary(nil, func() { openPage("libMenu") })
		}, nil
	})
}
func ghURLAction(copy bool) {
	url := localGit.Origin
	if page == "ghRepo" {
		url = repository.URL()
	}
	if _, err := github.URL(url); err != nil {
		notice("No supported credential-free GitHub URL.")
		return
	}
	if copy {
		if err := copyText(url); err != nil {
			notice(err.Error())
		} else {
			notice("Repository URL copied.")
		}
		return
	}
	openBrowser(url)
}
func openBrowser(url string) {
	r, _, _ := shell.NewProc("ShellExecuteW").Call(window, 0, uintptr(unsafe.Pointer(wide(url))), 0, 0, 1)
	if r <= 32 {
		notice("Windows could not open your browser.")
	}
}
func ghCommand(id int) {
	if id >= ghRow && id < ghRow+ghRows {
		i := ghOffset + id - ghRow
		if i >= ghCount() {
			return
		}
		switch page {
		case "ghProfiles":
			ghProfile = snapshot[i]
			switch ghReturn {
			case "ghHome":
				openPage("ghPreferences")
			case "ghAccounts":
				if ask("Save @" + pickedLogin + " as the preferred GitHub account for " + ghProfile.Name + "? This does not switch credentials.") {
					saveGHPreferences(pickedLogin, ghProfile.AuthorName, ghProfile.AuthorEmail)
				}
			default:
				openPage(ghReturn)
			}
		case "ghAccounts":
			pickedLogin = accounts[i].Login
			ghReturn = page
			ghOffset = 0
			openPage("ghProfiles")
		case "ghRepos":
			repository = filteredRepos()[i]
			openPage("ghRepo")
		}
		return
	}
	switch id {
	case ghBack:
		switch page {
		case "ghHome":
			openPage("")
		case "ghLocal":
			openPage("libMenu")
		case "ghChanges", "ghTree":
			openPage("ghLocal")
		case "ghProfiles":
			ghOffset = 0
			openPage(ghReturn)
		case "ghRepo":
			openPage("ghRepos")
		default:
			openPage("ghHome")
		}
	case ghRefresh:
		checkAccounts()
	case ghConnect:
		c := ghClient()
		if c.GH == "" {
			notice(github.ErrCLI.Error())
			return
		}
		if ask("Open the official GitHub CLI web login in a separate console?\n\nThis can change the active CLI account and host protocol. Decline Git setup. GitHub CLI can fall back to a plain-text file if OS storage is unavailable. Continue only with a working credential store. Refresh afterward.") {
			if err := c.Login(); err != nil {
				notice(err.Error())
			} else {
				accounts = nil
				repositories = nil
				activeLogin = ""
				accountStatus = "Complete the CLI login, then refresh status."
				layout()
			}
		}
	case ghSettings:
		openBrowser("https://github.com/settings/profile")
	case ghProjects:
		openLibrary(false)
	case ghAccounts:
		ghOffset = 0
		openPage("ghAccounts")
	case ghSelectProfile:
		if page == "ghClone" || page == "ghTree" {
			rememberForm()
		}
		ghReturn = page
		ghOffset = 0
		openPage("ghProfiles")
	case ghSave:
		saveGHPreferences(get(ghUser), get(ghName), get(ghEmail))
	case ghUnlink:
		set(ghUser, "")
		focus(ghUser)
	case ghNoProfile:
		ghProfile = profile.Profile{}
		openPage(ghReturn)
	case ghBrowser:
		ghQuery = ""
		prompt := "Browse repositories accessible to the active CLI account @" + activeLogin + "? Private names may be visible."
		if github.Mismatch(ghProfile.GitHub, activeLogin) {
			prompt = "Preferred login " + preferredLogin() + " differs from the active CLI account.\n\n" + prompt
		}
		if activeLogin == "" || ask(prompt) {
			browsePage(1, 0)
		}
	case ghVisibility:
		browsePage(1, (visibility+1)%len(views))
	case ghPrevPage:
		browsePage(remotePage-1, visibility)
	case ghNextPage:
		browsePage(remotePage+1, visibility)
	case ghOlder:
		ghScroll(-ghRows)
	case ghNewer:
		ghScroll(ghRows)
	case ghOpen, ghCopy:
		ghURLAction(id == ghCopy)
	case ghClone, ghTree:
		formPath = ""
		formURL = ""
		formBranch = ""
		if id == ghTree {
			openPage("ghTree")
		} else {
			if page == "ghRepo" {
				formURL = repository.URL()
			}
			openPage("ghClone")
		}
	case ghBrowse:
		rememberForm()
		parent, err := pick(true)
		if err != nil {
			notice(err.Error())
			return
		}
		if parent == "" {
			return
		}
		leaf := "new-project"
		if page == "ghClone" {
			if u, e := github.URL(formURL); e == nil {
				leaf = filepath.Base(u)
			}
		} else {
			leaf = filepath.Base(localGit.Path) + "-worktree"
		}
		set(ghPath, filepath.Join(parent, leaf))
	case ghSubmit:
		createCheckout()
	case ghLocal:
		inspectGit()
	case ghChanges:
		openPage("ghChanges")
	case ghApply:
		applyIdentity()
	case ghFetch:
		c, st := ghClient(), localGit
		if st.Origin == "" {
			notice(github.ErrURL.Error())
			return
		}
		if ask("Fetch branches from " + st.Origin + "?\n\nUpdates origin tracking refs and FETCH_HEAD. Git transport uses its own credentials. No merge or push.") {
			work(func() (func(), error) { return inspectGit, c.Fetch(context.Background(), st) })
		}
	case ghSource:
		if ghProfile.ID == "" {
			notice("Choose a profile for this repository first.")
			return
		}
		openWith(ghProfile, localGit.Path)
	}
}

var pickedLogin string
