package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"codexswitch/internal/detection"
	"codexswitch/internal/launcher"
	"codexswitch/internal/profile"
)

var (
	store                   *profile.Store
	tools                   detection.Status
	runner                  launcher.Launcher
	snapshot, shown         []profile.Profile
	candidates              []profile.Candidate
	current                 profile.Profile
	busy, preview, updating bool
	override                string
	queue                   = make(chan func(), 1)
)

// All widget and snapshot changes happen on the locked UI thread.
func work(task func() (func(), error)) {
	if busy {
		return
	}
	busy = true
	for id := refresh; id <= useDefault; id++ {
		enable(id, false)
	}
	set(feedback, "Working…")
	go func() {
		next, err := task()
		queue <- func() {
			if err != nil {
				set(feedback, "Check the details and retry.")
				messageBox(err.Error(), 0x10)
				return
			}
			set(feedback, "")
			if next != nil {
				next()
			}
		}
		user32.NewProc("PostMessageW").Call(window, completed, 0, 0)
	}()
}
func finish() {
	var done func()
	select {
	case done = <-queue:
	default:
		return
	}
	busy = false
	for id := refresh; id <= useDefault; id++ {
		enable(id, true)
	}
	done()
	if !busy {
		buttons()
	}
}
func buttons() {
	ready := store != nil
	has := current.ID != "" && !preview
	enable(add, ready && !preview)
	enable(save, has)
	enable(remove, has)
	enable(legacy, ready)
	enable(importOne, preview && selected(profiles) >= 0)
	enable(search, !preview)
	enable(keep, ready)
	enable(install, has && tools.Code.CLI != "" && tools.Extension.State != detection.Available)
	enable(launch, has)
	enable(useDefault, has && current.DefaultProject != "")
	enable(forget, has && len(current.Recent) > 0)
	enable(clearHistory, has && len(current.Recent) > 0)
}
func display(t detection.Status) {
	tools = t
	ext := t.Extension.State
	if ext == detection.Available {
		ext = "Files found"
	}
	set(status, fmt.Sprintf("VS Code   %s      •      Codex   %s      •      Git   %s", t.Code.State, ext, t.Git.State))
	set(optional, fmt.Sprintf("GitHub CLI   %s     /     Codex CLI   %s     /     Activation and sign-in unknown", t.GH.State, t.Codex.State))
}
func reload(path string) {
	work(func() (func(), error) {
		t := detection.Scan(path)
		if path != "" && t.Code.State != detection.Available {
			return nil, errors.New("select a standard Stable Code.exe without a portable data directory")
		}
		s, err := profile.Open()
		if err != nil {
			return nil, err
		}
		ps, err := s.List()
		if err != nil {
			return nil, err
		}
		on, err := s.KeepOpen()
		if err != nil {
			return nil, err
		}
		return func() {
			store = s
			override = path
			display(t)
			tick(keep, on)
			snapshot = ps
			show(current.ID)
		}, nil
	})
}
func show(id string) {
	preview = false
	set(legacy, "Find legacy profiles")
	shown = profile.Search(snapshot, get(search))
	profile.Sort(shown, true)
	names := []string{}
	index := 0
	for i, p := range shown {
		if p.ID == id {
			index = i
		}
		prefix := ""
		if p.Favorite {
			prefix = "★  "
		}
		names = append(names, prefix+p.Name+"   ·   "+p.Type)
	}
	fill(profiles, names, index)
	selectProfile()
}
func selectProfile() {
	i := selected(profiles)
	if preview {
		if i >= 0 && i < len(candidates) {
			c := candidates[i]
			set(name, "Account "+c.Number)
			set(feedback, c.CodexHome+"\r\n"+c.UserData)
		}
		buttons()
		return
	}
	current = profile.Profile{}
	if i >= 0 && i < len(shown) {
		current = shown[i]
	}
	p := current
	set(name, p.Name)
	ci := slices.Index(values, p.Color)
	if ci < 0 {
		ci = 0
	}
	fill(color, colors, ci)
	tick(favorite, p.Favorite)
	tick(makeDefault, false)
	path := p.DefaultProject
	if path == "" && len(p.Recent) > 0 {
		path = p.Recent[0]
	}
	set(folder, path)
	fill(recent, p.Recent, -1)
	switch {
	case len(snapshot) == 0:
		set(feedback, "No profiles yet. Enter a profile name and choose Add as new to get started.")
	case p.ID == "":
		set(feedback, "No matches. Change the search or create a profile.")
	default:
		set(feedback, "Edit the selected profile or enter a different name to add a new one.")
	}
	buttons()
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
			first := len(snapshot) == 0 && len(ps) > 0
			snapshot = ps
			updating = true
			set(search, "")
			updating = false
			show(id)
			if first {
				notice("Open VS Code and sign in through the official Codex extension. A profile name is only a local label.")
			}
		}, nil
	})
}
func choose(path string) {
	work(func() (func(), error) {
		if err := profile.CheckProject(path); err != nil {
			return nil, err
		}
		return func() { set(folder, path); set(feedback, "Folder selected. Choose Open VS Code when ready.") }, nil
	})
}
func discover() {
	if preview {
		show(current.ID)
		return
	}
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
			preview = true
			var rows []string
			for _, c := range cs {
				state := "Ready"
				if !c.HasHome || !c.HasUserData {
					state = "Incomplete"
				}
				if c.Imported {
					state = "Already imported"
				}
				rows = append(rows, "Account "+c.Number+"   ·   "+state)
			}
			set(legacy, "Back to profiles")
			fill(profiles, rows, 0)
			selectProfile()
		}, nil
	})
}
func start(installing bool) {
	p := current
	path := filepath.Clean(strings.TrimSpace(get(folder)))
	if tools.Code.State != detection.Available {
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
		if checked(makeDefault) && p.DefaultProject != "" && !strings.EqualFold(path, p.DefaultProject) && !ask("Replace the saved default project for "+p.Name+"?") {
			return
		}
	}
	req := launcher.Request{ID: p.ID, Code: tools.Code.Path, Project: path, PreviousDefault: p.DefaultProject, MakeDefault: checked(makeDefault), Install: installing}
	stay := checked(keep)
	work(func() (func(), error) {
		if err := runner.Run(store, req); err != nil {
			return nil, err
		}
		if installing {
			return func() { reload(override) }, nil
		}
		if !stay {
			return func() { user32.NewProc("DestroyWindow").Call(window) }, nil
		}
		ps, err := store.List()
		if err != nil {
			return nil, err
		}
		return func() {
			snapshot = ps
			show(p.ID)
			set(folder, path)
			set(feedback, "Launch request sent. Check the VS Code window for account status.")
		}, nil
	})
}
func command(id, n int) {
	if updating {
		return
	}
	if id == search && n == 0x300 {
		show(current.ID)
		return
	}
	if n == 1 {
		switch id {
		case profiles:
			selectProfile()
		case recent:
			if i := selected(recent); i >= 0 && i < len(current.Recent) {
				set(folder, current.Recent[i])
			}
		}
		return
	}
	if n != 0 {
		return
	}
	p := current
	switch id {
	case refresh:
		reload(override)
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
			reload(path)
		}
	case market:
		r, _, _ := shell.NewProc("ShellExecuteW").Call(window, 0, uintptr(unsafe.Pointer(wide(detection.Marketplace))), 0, 0, 1)
		if r <= 32 {
			notice("Could not open the browser. Search VS Code Extensions for openai.chatgpt.")
		}
	case add, save:
		v := profile.Preferences{Name: get(name), Favorite: checked(favorite), Color: values[max(0, selected(color))]}
		change(func() (string, error) {
			if id == add {
				created, err := store.Create(v)
				return created.ID, err
			}
			return p.ID, store.Update(p.ID, func(pref *profile.Preferences) { pref.Name = v.Name; pref.Color = v.Color; pref.Favorite = v.Favorite })
		})
	case remove:
		if ask("Remove " + p.Name + " from the list? Projects and sign-in directories will be kept.") {
			change(func() (string, error) { return "", store.Remove(p.ID) })
		}
	case legacy:
		discover()
	case importOne:
		i := selected(profiles)
		if i < 0 || i >= len(candidates) {
			return
		}
		c := candidates[i]
		label := get(name)
		if c.Imported || !c.HasHome || !c.HasUserData {
			notice("Select a complete account that has not been imported.")
			return
		}
		change(func() (string, error) { added, err := store.Import(c.Number, label); return added.ID, err })
	case useDefault:
		set(folder, p.DefaultProject)
	case forget:
		i := selected(recent)
		if i < 0 {
			notice("Select a recent project first.")
			return
		}
		change(func() (string, error) { return p.ID, store.RemoveRecent(p.ID, p.Recent[i]) })
	case clearHistory:
		if ask("Clear recent projects for " + p.Name + "?") {
			change(func() (string, error) { return p.ID, store.ClearRecent(p.ID) })
		}
	case keep:
		on := checked(keep)
		work(func() (func(), error) {
			err := store.SetKeepOpen(on)
			return func() {
				if err != nil {
					tick(keep, !on)
					notice(err.Error())
				}
			}, nil
		})
	case install, launch:
		start(id == install)
	}
}
