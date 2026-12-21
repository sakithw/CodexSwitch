package main

import (
	"codexswitch/internal/update"
	"errors"
	"os"
	"strings"
	"unsafe"

	"codexswitch/internal/detection"
	"codexswitch/internal/launcher"
	"codexswitch/internal/profile"
)

var (
	store           *profile.Store
	tools           detection.Status
	runner          launcher.Launcher
	snapshot, shown []profile.Profile
	candidates      []profile.Candidate
	current         profile.Profile
	busy, updating  bool
	override        string
	queue           = make(chan func(), 1)
)

// All widget and snapshot changes happen on the locked UI thread.

func work(task func() (func(), error)) {
	if busy {
		return
	}
	busy = true
	info = ""
	problem = ""
	layout()
	go func() {
		next, err := task()
		queue <- func() {
			if err != nil {
				if update.IsProbe() {
					os.Exit(2)
				}
				if _, ok := err.(folderError); ok && page != "" {
					field = "folder"
					problem = "Select an available project folder."
					focus(folder)
					return
				}
				notice(err.Error())
				return
			}
			if next != nil {
				next()
			}
		}
		user32.NewProc("PostMessageW").Call(window, completed, 0, 0)
	}()
}
func finish() {
	select {
	case done := <-queue:
		busy = false
		done()
		if exitPending && !busy && window != 0 {
			exitLauncher()
			return
		}
		if window != 0 {
			layout()
		}
	default:
	}
}
func chooseEditor(path string) {
	work(func() (func(), error) {
		return reload, detection.SaveEditor(path)
	})
}
func reload() {
	storageOK = false
	work(func() (func(), error) {
		path, warning := detection.SelectedEditor()
		t := detection.Scan(path)
		s, err := profile.Open()
		if err != nil {
			return func() {
				if update.IsProbe() {
					os.Exit(2)
				}
				tools = t
				notice(err.Error())
			}, nil
		}
		lib, ps, err := s.ProjectSnapshot()
		if err != nil {
			if errors.Is(err, profile.ErrVersion) {
				return nil, err
			}
			return func() {
				if update.IsProbe() {
					os.Exit(2)
				}
				if ask("Cannot read portable metadata. Try the last validated backup? Damaged files will be preserved.") {
					work(func() (func(), error) { e := s.Recover(); return reload, e })
				}
			}, nil
		}
		cfg, err := s.Settings()
		if err != nil {
			return nil, err
		}
		return func() {
			store = s
			override = path
			tools = t
			library = lib
			storageOK = true
			snapshot = ps
			applyOptions(cfg)
			if !startupDone {
				restoreSession()
				if warning != nil && !update.IsProbe() {
					notice(warning.Error())
				}
			}
			show(current.ID)
			if !startupDone {
				initUpdates()
			}
			startup()
		}, nil
	})
}
func start(installing bool) {
	p := current
	path := project(p)
	if !installing && path == "" {
		openPage("project")
		return
	}
	if tools.Code.State != detection.Available {
		section = 4
		openPage("settings")
		notice("Choose Locate VS Code and select Stable Code.exe.")
		return
	}
	if installing {
		if !ask("Install openai.chatgpt using VS Code’s CLI in the shared extensions directory?") {
			return
		}
	} else {
		if tools.Extension.State != detection.Available && !ask("Codex files were not verified. Open VS Code to install the official extension manually?") {
			return
		}

	}
	req := launcher.Request{ID: p.ID, Code: tools.Code.Path, Project: path, PreviousDefault: p.DefaultProject, Install: installing}

	runRequest(req, false)
}

var pendingLaunch launcher.Request

func runRequest(req launcher.Request, allow bool) {
	req.AllowConflict = allow
	installing, path := req.Install, req.Project
	work(func() (func(), error) {
		if !installing {
			if err := profile.CheckProject(path); err != nil {
				return func() { missingFolder(path, req.ID) }, nil
			}
		}
		if err := runner.Run(store, req); err != nil {
			if errors.Is(err, launcher.ErrConflict) {
				return func() { pendingLaunch = req; selected = profile.Project{Path: path}; openPage("libConflict") }, nil
			}
			return nil, err
		}
		if installing {
			return reload, nil
		}
		if !stay && !trayActive {
			return func() { chosen[req.ID] = path; closeLauncher() }, nil
		}
		lib, ps, err := store.ProjectSnapshot()
		if err != nil {
			return nil, err
		}
		return func() {
			library = lib
			snapshot = ps
			show(req.ID)
			if !stay {
				closeLauncher()
				return
			}
			info = "Launch request sent to VS Code."
			layout()
		}, nil
	})
}

func openPage(target string) {
	page = target
	problem = ""
	field = ""
	offset = 0
	info = ""
	updating = true
	defer func() { updating = false }()
	layout()
	if strings.HasPrefix(page, "gh") {
		ghInput()
		return
	}
	if strings.HasPrefix(page, "lib") {
		libraryInput()
		return
	}
	switch target {
	case "settings", "personal":
		settingInputs()
	case "new", "edit", "duplicate":
		p := current
		if target == "new" {
			p = profile.Profile{Preferences: profile.Preferences{Color: values[0]}}
		}
		if target == "duplicate" {
			p.Name += tr(" copy")
		}
		picked = p.Color
		starred = p.Favorite
		set(name, p.Name)
		set(description, p.Description)
		set(folder, p.DefaultProject)
		focus(name)
		send(name, 0xb1, 0, ^uintptr(0))
	case "legacy":
		set(name, tr("Account ")+candidates[0].Number)
		focus(itemBase)
	case "project":
		asDefault = false
		set(folder, project(current))
		focus(folder)
	case "":
		focus(rowBase + 4*(indexOf(shown, current.ID)-top))
	case "menu":
		focus(launch)
	case "diagnostics":
		set(detailText, localReport())
		focus(detailText)
	default:
		focus(cancel)
	}
	layout()
}
func change(fn func() (string, error)) {
	work(func() (func(), error) {
		id, err := fn()
		if err != nil {
			return nil, err
		}
		ps, err := store.List()
		if err != nil {
			return nil, err
		}
		return func() {
			if page == "new" || page == "duplicate" || page == "legacy" || page == "edit" {
				favorites = false
				query = ""
				updating = true
				set(search, "")
				updating = false
			}
			created := page == "new" || page == "duplicate"
			snapshot = ps
			page = ""
			show(id)
			if created {
				openPage("setup")
			}
		}, nil
	})
}
func validateName(label, id string, ps []profile.Profile) string {
	clean := strings.TrimSpace(label)
	if clean == "" {
		return "Enter a profile name."
	}
	for _, p := range ps {
		if p.ID != id && strings.EqualFold(p.Name, clean) {
			return "This name is already in use."
		}
	}
	return ""
}
func saveProfile() {
	p := current
	id := ""
	if page == "edit" {
		id = p.ID
	}
	v := profile.Preferences{Name: get(name), Description: get(description), Color: picked, DefaultProject: strings.TrimSpace(get(folder)), Favorite: starred}
	if msg := validateName(v.Name, id, snapshot); msg != "" {
		field = "name"
		problem = msg
		focus(name)
		layout()
		return
	}
	if id != "" && p.DefaultProject != "" && v.DefaultProject != p.DefaultProject && !ask("Replace the saved default project?") {
		return
	}
	change(func() (string, error) {
		if v.DefaultProject != "" && (id == "" || v.DefaultProject != p.DefaultProject) {
			if err := profile.CheckProject(v.DefaultProject); err != nil {
				return "", folderError{err}
			}
		}
		if id == "" {
			if page == "duplicate" {
				v.Group, v.Symbol, v.Order = p.Group, p.Symbol, p.Order
				v.GitHub = p.GitHub
				v.AuthorName = p.AuthorName
				v.AuthorEmail = p.AuthorEmail
			}
			added, err := store.Create(v)
			return added.ID, err
		}
		return id, store.Update(id, func(pref *profile.Preferences) {
			v.Group, v.Symbol, v.Order = pref.Group, pref.Symbol, pref.Order
			v.GitHub = pref.GitHub
			v.AuthorName = pref.AuthorName
			v.AuthorEmail = pref.AuthorEmail
			*pref = v
		})
	})
}

type folderError struct{ error }

func choose(path string) {
	if path == "" {
		return
	}
	work(func() (func(), error) {
		if err := profile.CheckProject(path); err != nil {
			return nil, folderError{err}
		}
		return func() {
			if page == "" {
				openPage("project")
			}
			set(folder, path)
			layout()
		}, nil
	})
}
func discover() {
	work(func() (func(), error) {
		cs, err := store.Discover()
		if err != nil {
			return nil, err
		}
		return func() {
			if len(cs) == 0 {
				notice("No numbered legacy folders found.")
				return
			}
			candidates = cs
			legacyIndex = 0
			openPage("legacy")
		}, nil
	})
}

var legacyIndex int

func command(id, n int) {
	if updating || busy {
		return
	}
	if chooser.active {
		if n == 0 {
			chooseAction(id)
		}
		return
	}
	if n == 0x100 || n == 0x200 {
		invalidate(window)
		return
	}
	if n == 0x300 {
		switch id {
		case ghSearch:
			ghQuery = get(ghSearch)
			ghOffset = 0
			layout()
		case librarySearch:
			term = get(librarySearch)
			libraryTop = 0
			updateMatches()
			layout()
		case search:
			query = get(search)
			top = 0
			show("")
		case name, folder:
			problem = ""
			invalidate(window)
		}
		return
	}
	if n != 0 {
		return
	}
	if _, ok := widgets[id]; !ok {
		return
	}
	info = ""
	if id >= sectionBase && id < 900 && !strings.HasPrefix(page, "gh") {
		settingAction(id)
		return
	}
	if id == ghNav {
		ghProfile = current
		openPage("ghHome")
		return
	}
	if id == ghPrefs {
		if page == "edit" && (get(name) != current.Name || get(description) != current.Description || get(folder) != current.DefaultProject || picked != current.Color || starred != current.Favorite) && !ask("Discard unsaved profile edits and open GitHub preferences?") {
			return
		}
		ghProfile = current
		openPage("ghPreferences")
		return
	}
	if strings.HasPrefix(page, "gh") {
		ghCommand(id)
		return
	}
	if strings.HasPrefix(page, "lib") {
		libraryCommand(id)
		return
	}
	if id == recentNav {
		openLibrary(false)
		recentOnly = true
		return
	}
	if id == projectsNav || id == libraryPicker {
		openLibrary(id == libraryPicker)
		return
	}
	if id >= itemBase {
		i := offset + id - itemBase
		if page == "legacy" {
			legacyIndex = i
			set(name, tr("Account ")+candidates[i].Number)
		} else {
			set(folder, current.Recent[i])
		}
		layout()
		return
	}
	if id >= rowBase {
		current = shown[top+(id-rowBase)/4]
		id = cardAction(id)
	}
	p := current
	switch {
	case id >= swatch && id < swatch+len(values):
		picked = values[id-swatch]
		layout()
		return
	case id >= themeBase && id < themeBase+3:
		t := []string{"system", "light", "dark"}[id-themeBase]
		changeOptions(func(v *profile.Settings) { v.Theme = t })
		return
	}
	switch id {
	case setupGuide:
		openPage("setup")
	case diagnose:
		inspectProfile()
	case checkExtension:
		reload()
	case copySummary:
		if err := copyText(report.Summary(tools.Code.State == detection.Available, tools.Extension.State == detection.Available)); err != nil {
			notice(err.Error())
		} else {
			notice("Copied a summary without personal details or paths.")
		}
	case settings:
		section = 0
		if page == "setup" {
			section = 4
		}
		openPage("settings")
	case cancel:
		if page == "personal" || page == "export" || page == "restore" {
			openPage("settings")
			return
		}
		openPage("")
	case add:
		openPage("new")
	case edit:
		openPage("edit")
	case duplicate:
		openPage("duplicate")
	case optional:
		openPage("menu")
	case favorite:
		starred = !starred
		layout()
	case toggle:
		change(func() (string, error) { return p.ID, store.Favorite(p.ID, !p.Favorite) })
	case save:
		saveProfile()
	case remove:
		if prefs.SkipProfilePrompt || ask(tr("Remove ")+p.Name+tr("? Project files and authentication directories will be preserved.")) {
			change(func() (string, error) { return "", store.Remove(p.ID) })
		}
	case all, stars:
		favorites = id == stars
		top = 0
		show("")
	case previous:
		scroll(-listRows())
	case next:
		scroll(listRows())
	case refresh:
		reload()
	case market:
		r, _, _ := shell.NewProc("ShellExecuteW").Call(window, 0, uintptr(unsafe.Pointer(wide(detection.Marketplace))), 0, 0, 1)
		if r <= 32 {
			notice("Search VS Code Extensions for openai.chatgpt.")
		}
	case locate, browse:
		path, err := pick(id == browse)
		if err != nil {
			notice(err.Error())
			return
		}
		if path == "" {
			return
		}
		if id == browse {
			choose(path)
		} else {
			chooseEditor(path)
		}
	case legacy:
		discover()
	case importOne:
		c := candidates[legacyIndex]
		label := get(name)
		if c.Imported || !c.HasHome || !c.HasUserData {
			notice("Choose a complete pair that has not been imported.")
			return
		}
		change(func() (string, error) { added, err := store.Import(c.Number, label); return added.ID, err })
	case history, changeProject:
		openPage("project")
	case makeDefault:
		asDefault = !asDefault
		layout()
	case useDefault:
		set(folder, p.DefaultProject)
	case forget, clearHistory:
		path := get(folder)
		if id == clearHistory && !ask(trf("Clear recent projects for %s?", p.Name)) {
			return
		}
		if id == forget && !contains(p.Recent, path) {
			notice("Select a recent folder to forget.")
			return
		}
		work(func() (func(), error) {
			var err error
			if id == forget {
				err = store.RemoveRecent(p.ID, path)
			} else {
				err = store.ClearRecent(p.ID)
			}
			if err != nil {
				return nil, err
			}
			ps, err := store.List()
			return func() { snapshot = ps; show(p.ID); set(folder, project(current)) }, err
		})
	case reset:
		path := strings.TrimSpace(get(folder))
		if asDefault && p.DefaultProject != "" && !strings.EqualFold(path, p.DefaultProject) && !ask(trf("Replace the default project for %s?", p.Name)) {
			return
		}
		work(func() (func(), error) {
			if err := profile.CheckProject(path); err != nil {
				return nil, folderError{err}
			}
			if asDefault {
				if err := store.SetDefault(p.ID, path); err != nil {
					return nil, err
				}
			}
			ps, err := store.List()
			return func() { chosen[p.ID] = path; snapshot = ps; page = ""; show(p.ID) }, err
		})
	case keep:
		on := !stay
		work(func() (func(), error) { err := store.SetKeepOpen(on); return func() { stay = on }, err })
	case launch, install:
		if id == launch {
			page = ""
			layout()
		}
		start(id == install)
	}
}
func contains(paths []string, path string) bool {
	for _, v := range paths {
		if strings.EqualFold(v, path) {
			return true
		}
	}
	return false
}
func cardAction(id int) int { return []int{launch, toggle, changeProject, optional}[(id-rowBase)%4] }
