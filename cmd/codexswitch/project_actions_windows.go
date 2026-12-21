package main

import (
	"codexswitch/internal/profile"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

func loadLibrary(edit func() error, after func()) {
	work(func() (func(), error) {
		if edit != nil {
			if err := edit(); err != nil {
				return nil, err
			}
		}
		l, ps, err := store.ProjectSnapshot()
		if err != nil {
			return nil, err
		}

		return func() {
			snapshot = ps
			library = l
			show(current.ID)
			if v := library.Find(selected.Path); v != nil {
				selected = *v
			}
			updateMatches()
			if after != nil {
				after()
			} else {
				openPage("library")
			}
		}, nil
	})
}
func openLibrary(pick bool) {
	selecting = pick
	libraryTop = 0
	term = ""
	recentOnly = false
	loadLibrary(nil, nil)
}
func addPath(path string) {
	selected = profile.Project{Path: path}
	openPage("libAdd")
}
func libraryInput() {
	switch page {
	case "library":
		set(librarySearch, term)
		focus(librarySearch)
	case "libAdd", "libEdit":
		set(folder, selected.Path)
		set(name, selected.Name)
		focus(folder)
	case "libHistory":
		set(name, strconv.Itoa(library.Limit))
		focus(name)
	default:
		focus(libraryBack)
	}
}
func withProfile(id string, fn func(profile.Profile)) {
	for _, p := range snapshot {
		if p.ID == id {
			fn(p)
			return
		}
	}
	notice("This profile is unavailable. Refresh and choose another.")
}
func openWith(p profile.Profile, path string) {
	selecting = false
	current = p
	chosen[p.ID] = path
	page = ""
	layout()
	start(false)
}
func launchSelected() {
	if selecting {
		openPage("project")
		set(folder, selected.Path)
		return
	}
	if selected.Preferred == "" {
		openPage("libChoose")
		return
	}
	withProfile(selected.Preferred, func(p profile.Profile) { openWith(p, selected.Path) })
}
func incoming(path, id string) {
	if id != "" {
		withProfile(id, func(p profile.Profile) { openWith(p, path) })
		return
	}
	selecting = false
	term = ""
	recentOnly = false
	loadLibrary(nil, func() {
		if p := library.Find(path); p != nil {
			selected = *p
			launchSelected()
			return
		}
		addPath(path)
	})
}

var startupDone bool

func startup() {
	if startupDone {
		return
	}
	startupDone = true
	if len(os.Args) <= 1 {
		switch prefs.Startup {
		case 1, 2:
			openLibrary(false)
			recentOnly = prefs.Startup == 2
		case 3:
			openPage("settings")
		}
		return
	}
	id, path, err := launchArgs(os.Args[1:])
	if err != nil {
		notice(err.Error())
		return
	}
	incoming(path, id)
}

func missingFolder(path, id string) {
	retryProfile = id
	selected = profile.Project{Name: filepath.Base(path), Path: path}
	loadLibrary(nil, func() { openPage("libMissing") })
}
func saveReference(original string, v profile.Project) {
	loadLibrary(func() error { return store.SaveProject(original, v) }, func() {
		for id, path := range chosen {
			if original != "" && strings.EqualFold(path, original) {
				chosen[id] = v.Path
			}
		}
		term = ""
		recentOnly = false
		libraryTop = 0
		updateMatches()
		if p := library.Find(filepath.Clean(v.Path)); p != nil {
			selected = *p
		}
		if selecting {
			openPage("project")
			set(folder, selected.Path)
			return
		}
		openPage("libMenu")
	})
}
func scanParent() {
	root, err := pick(true)
	if err != nil {
		notice(err.Error())
		return
	}
	if root == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancelScan = cancel
	openPage("libScan")
	work(func() (func(), error) {
		results, partial, err := profile.DiscoverProjects(ctx, root)
		return func() {
			cancelled := ctx.Err() != nil
			cancel()
			cancelScan = nil
			if cancelled || err != nil {
				openPage("library")
				if !cancelled {
					notice(err.Error())
				}
				return
			}
			discovered = results
			partialScan = partial
			checked = map[string]bool{}
			openPage("libReview")
		}, nil
	})
}
func checkSelected(explore bool) {
	path := selected.Path
	work(func() (func(), error) {
		if profile.CheckProject(path) != nil {
			return func() { retryProfile = ""; openPage("libMissing") }, nil
		}
		if explore {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
			if int32(hr) >= 0 {
				defer ole.NewProc("CoUninitialize").Call()
			}
			r, _, _ := shell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("explore"))), uintptr(unsafe.Pointer(wide(path))), 0, 0, 1)
			if r <= 32 {
				return nil, errors.New("could not open Explorer")
			}
			return func() { openPage("library") }, nil
		}
		return func() { openPage("libMenu"); notice("Folder is available.") }, nil
	})
}
func libraryCommand(id int) {
	p := selected
	pr := participant
	if id >= itemBase {
		i := offset + id - itemBase
		if page == "libReview" {
			path := discovered[i]
			checked[path] = !checked[path]
			layout()
		} else {
			participant = snapshot[i]
			openPage("libAssign")
		}
		return
	}
	if id >= projectRow {
		selected = matches[libraryTop+(id-projectRow)/4]
		switch (id - projectRow) % 4 {
		case 0:
			launchSelected()
		case 1:
			path := selected.Path
			loadLibrary(func() error { return store.EditProject(path, func(v *profile.Project) { v.Favorite = !v.Favorite }) }, nil)
		case 3:
			openPage("libMenu")
		}
		return
	}
	switch id {
	case profilesNav:
		selecting = false
		openPage("")
	case projectsNav:
		openLibrary(false)
	case settings:
		openPage("settings")
	case libraryBack:
		switch page {
		case "libAssign":
			openPage("libChoose")
		case "libEdit", "libChoose":
			openPage("libMenu")
		case "library":
			if selecting {
				openPage("project")
			} else {
				openPage("")
			}
		case "libConflict":
			openPage("")
		default:
			openPage("library")
		}
	case previous:
		scroll(-listRows())
	case next:
		scroll(listRows())
	case recentNav:
		recentOnly = !recentOnly
		libraryTop = 0
		updateMatches()
		layout()
	case sortMode:
		order = (order + 1) % 3
		libraryTop = 0
		updateMatches()
		layout()
	case historyOptions:
		openPage("libHistory")
	case addFolder:
		addPath("")
	case scanFolders:
		scanParent()
	case allFolders:
		all := true
		for _, v := range discovered {
			if !checked[v] {
				all = false
				break
			}
		}
		for _, v := range discovered {
			checked[v] = !all
		}
		layout()
	case importSelected:
		var paths []string
		for _, v := range discovered {
			if checked[v] {
				paths = append(paths, v)
			}
		}
		if len(paths) == 0 {
			notice("Select at least one folder.")
			return
		}
		term = ""
		recentOnly = false
		loadLibrary(func() error { return store.ImportProjects(paths) }, nil)
	case saveLimit:
		limit, err := strconv.Atoi(strings.TrimSpace(get(name)))
		if err != nil || limit < 1 || limit > 1000 {
			notice("Enter a number from 1 to 1000.")
			return
		}
		if limit < library.Limit && !ask("Trim global and profile histories to the new limit?") {
			return
		}
		loadLibrary(func() error { return store.SetLimit(limit) }, nil)
	case clearGlobal:
		if ask("Clear global history? Pinned projects stay visible.") {
			loadLibrary(func() error { return store.ForgetGlobal("") }, nil)
		}
	case forgetFolder:
		loadLibrary(func() error { return store.ForgetGlobal(p.Path) }, nil)
	case selectFolder:
		path, err := pick(true)
		if err != nil {
			notice(err.Error())
			return
		}
		if path == "" {
			return
		}
		switch page {
		case "library":
			addPath(path)
		case "libMissing":
			old := p.Path
			if library.Find(old) == nil {
				old = ""
			}
			p.Path = path
			saveReference(old, p)
		default:
			set(folder, path)
		}
	case saveFolder:
		old := ""
		if page == "libEdit" {
			old = p.Path
		}
		p.Path = filepath.Clean(strings.TrimSpace(get(folder)))
		p.Name = strings.TrimSpace(get(name))
		if p.Name == "" {
			p.Name = filepath.Base(p.Path)
		}
		saveReference(old, p)
	case manageProfiles:
		openPage("libChoose")
	case renameFolder:
		openPage("libEdit")
	case pinFolder:
		loadLibrary(func() error { return store.EditProject(p.Path, func(v *profile.Project) { v.Pinned = !v.Pinned }) }, nil)
	case copyFolder:
		if err := copyText(p.Path); err != nil {
			notice(err.Error())
		} else {
			notice("Project path copied.")
		}
	case ghLocal:
		ghProfile = profile.Profile{}
		for _, v := range snapshot {
			if v.ID == p.Preferred {
				ghProfile = v
			}
		}
		inspectGit()
	case exploreFolder, checkFolder:
		checkSelected(id == exploreFolder)
	case deleteFolder:
		if !prefs.SkipProjectPrompt && !ask("Remove this reference, matching defaults and history? All project files stay in place.") {
			return
		}
		loadLibrary(func() error { return store.RemoveProject(p.Path) }, func() {
			for id, path := range chosen {
				if strings.EqualFold(path, p.Path) {
					delete(chosen, id)
				}
			}
			openPage("library")
		})
	case launchFolder:
		if page == "libAssign" {
			openWith(pr, p.Path)
		} else {
			launchSelected()
		}
	case assignProfile, preferProfile:
		loadLibrary(func() error {
			return store.EditProject(p.Path, func(v *profile.Project) {
				if id == preferProfile {
					if v.Preferred == pr.ID {
						v.Preferred = ""
					} else {
						v.Assign(pr.ID)
						v.Preferred = pr.ID
					}
				} else if slices.Contains(v.Profiles, pr.ID) {
					v.Profiles = slices.DeleteFunc(v.Profiles, func(s string) bool { return s == pr.ID })
					if v.Preferred == pr.ID {
						v.Preferred = ""
					}
				} else {
					v.Assign(pr.ID)
				}
			})
		}, func() { openPage("libAssign") })
	case defaultFolder:
		path := p.Path
		if strings.EqualFold(pr.DefaultProject, path) {
			path = ""
		} else if pr.DefaultProject != "" && !ask(trf("Replace the default project for %s?", pr.Name)) {
			return
		}
		loadLibrary(func() error { return store.SetDefault(pr.ID, path) }, func() {
			delete(chosen, pr.ID)
			withProfile(pr.ID, func(v profile.Profile) { participant = v; openPage("libAssign") })
		})
	case linkFolder:
		if err := desktopLink(p, pr); err != nil {
			notice(err.Error())
		} else {
			notice("Desktop shortcut created.")
		}
	case retryFolder:
		if retryProfile != "" {
			withProfile(retryProfile, func(v profile.Profile) { openWith(v, p.Path) })
		} else {
			checkSelected(false)
		}
	case continueLaunch:
		page = ""
		layout()
		runRequest(pendingLaunch, true)
	}
}
