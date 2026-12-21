package main

import (
	"codexswitch/internal/update"
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

const (
	choiceCancel = 860 + iota
	choiceSeparate
	choiceNext
	choiceLocate
	choiceProceed
	choiceRetry
	choiceLanguage
	choiceTheme
)

type locationView struct {
	active, confirm, done bool
	copies                []update.Instance
	index                 int
	target                update.Instance
	status                string
}

var chooser locationView
var updateQuit = func() uint32 { path, _ := os.Executable(); return pathMessage("CodexSwitch.Update.", path) }()

func prepareLaunch() bool {
	copies, err := update.Known()
	if len(copies) > 0 || err != nil {
		chooser = locationView{active: true, copies: copies}
		if err != nil {
			chooser.status = "Unable to read known locations."
		} else {
			selectCopy(copies[0].Path)
		}
		return true
	}
	if e := update.Begin(); e != nil {
		if update.IsProbe() {
			os.Exit(2)
		}
		notice(e.Error())
		return false
	}
	return true
}
func selectCopy(path string) {
	c, e := update.Inspect(path)
	chooser.target = c
	chooser.confirm = false
	chooser.status = ""
	if e != nil {
		chooser.status = "Location unavailable. Reconnect the drive or locate the application."
	}
}
func requestClose(path string) {
	msg := pathMessage("CodexSwitch.Update.", path)
	if msg == 0 {
		return
	}
	class := wide("CodexSwitchWindow")
	var h uintptr
	for {
		h, _, _ = user32.NewProc("FindWindowExW").Call(0, h, uintptr(unsafe.Pointer(class)), 0)
		if h == 0 {
			return
		}
		user32.NewProc("PostMessageW").Call(h, uintptr(msg), 0, 0)
	}
}
func sameFolder(exe string, selected update.Instance, copies []update.Instance) bool {
	for _, c := range append(copies[:len(copies):len(copies)], selected) {
		if c.Path != "" && strings.EqualFold(filepath.Dir(exe), filepath.Dir(c.Path)) {
			return true
		}
	}
	return false
}
func chooseAction(id int) {
	if busy {
		return
	}
	c := chooser.target
	switch id {
	case choiceCancel:
		user32.NewProc("DestroyWindow").Call(window)
		return
	case choiceLanguage:
		if prefs.Language == "si" {
			prefs.Language = "en"
		} else {
			prefs.Language = "si"
		}
	case choiceTheme:
		if ui.bg == dark.bg {
			theme = "light"
		} else {
			theme = "dark"
		}
		applyTheme()
	case choiceSeparate:
		exe, _ := os.Executable()
		if sameFolder(exe, c, chooser.copies) {
			notice("Move this copy to a separate folder first.")
			return
		}
		if e := update.Begin(); e != nil {
			notice(e.Error())
			return
		}
		chooser = locationView{}
		build()
		return
	case choiceLocate:
		p, e := pick(false)
		if e != nil {
			notice(e.Error())
			return
		}
		if p == "" {
			return
		}
		selectCopy(p)
	case choiceNext:
		if len(chooser.copies) < 2 {
			return
		}
		chooser.index = (chooser.index + 1) % len(chooser.copies)
		selectCopy(chooser.copies[chooser.index].Path)
	case choiceRetry:
		selectCopy(c.Path)
	case choiceProceed:
		if chooser.done || c.Version == "" {
			return
		}
		if !c.Eligible() {
			if !ask("Open this existing executable only if you trust its location.") {
				return
			}
			if e := update.Open(c); e != nil {
				notice(e.Error())
				return
			}
			user32.NewProc("DestroyWindow").Call(window)
			return
		}
		if !chooser.confirm {
			chooser.confirm = true
			chooser.status = ""
			layout()
			focus(choiceCancel)
			return
		}
		busy = true
		chooser.status = "Preparing update"
		h := window
		go func() {
			err := update.Replace(c, requestClose, func(s string) { dispatch(h, func() { chooser.status = s }) })
			dispatch(h, func() {
				busy = false
				chooser.confirm = false
				if err != nil {
					chooser.status = err.Error()
					return
				}
				chooser.done = true
				chooser.status = "Update completed"
			})
		}()
	default:
		return
	}
	layout()
	if !busy && !chooser.done {
		set(detailText, chooser.target.Path)
	}
}

func chooseView(d canvas) {
	v := chooser
	x := max(20, (width-660)/2)
	w := width - 2*x
	y := max(14, (height-460)/2)
	if d != 0 {
		mark(uintptr(d), x, y, 36)
	}
	title := "Existing application"
	if v.confirm {
		title = "Update CodexSwitch"
	}
	if v.done || busy {
		title = "CodexSwitch"
	}
	d.text(x+48, y, w-218, 38, title, -23, ui.text)
	if !busy {
		d.btn(choiceLanguage, "English / සිංහල", "flat", x+w-172, y, 116, 34, ui.bg)
		d.btn(choiceTheme, "◐", "", x+w-43, y, 43, 34, ui.bg)
	}
	if busy || v.done {
		d.text(x, y+112, w, 45, v.status, -20, ui.text)
		if v.done {
			d.btn(choiceCancel, "Close", "primary", x, y+204, w, 40, ui.bg)
		}
		return
	}
	c := v.target
	d.text(x, y+65, w/2, 23, "Current", 14, ui.muted)
	d.text(x+w/2, y+65, w/2, 23, "This copy", 14, ui.muted)
	d.rawText(x, y+87, w/2, 31, orDash(c.Version), -19, ui.text)
	d.rawText(x+w/2, y+87, w/2, 31, version, -19, ui.text)
	d.text(x, y+137, w, 22, "Existing location", 14, ui.muted)
	d.btn(detailText, "Existing location", "input", x, y+164, w, 62, ui.surface)
	if !v.confirm {
		d.btn(choiceLocate, "Locate application", "flat", x, y+232, w/3, 34, ui.bg)
		if len(v.copies) > 1 {
			d.btn(choiceNext, "Next location", "flat", x+w/3, y+232, w/3, 34, ui.bg)
		}
		d.btn(choiceRetry, "Retry", "flat", x+2*w/3, y+232, w/3, 34, ui.bg)
	}
	msg := "Profiles, projects and settings stay in the existing folder."
	action := "Review update"
	if !c.Eligible() {
		action = "Open existing"
		msg = "This version cannot update the existing copy."
		if n, ok := update.Compare(version, c.Version); ok && n < 0 {
			msg = "This copy is older. Downgrades are blocked."
		}
	}
	if c.Version == version {
		msg = "This version is already installed."
	}
	if v.confirm {
		action = "Update"
		msg = "Close the existing launcher and replace only its executable?"
	}
	if v.status != "" {
		msg = v.status
	}
	d.text(x, y+278, w, 28, msg, -15, ui.text)
	d.text(x, y+315, w, 24, "Continue only if you downloaded from the official GitHub release.", 14, ui.muted)
	d.text(x, y+340, w, 24, "Your downloaded file stays in place.", 14, ui.muted)
	d.btn(choiceCancel, "Cancel", "", x, y+395, w/4, 41, ui.bg)
	d.btn(choiceSeparate, "Run separately", "", x+w/4+8, y+395, w/3, 41, ui.bg)
	if c.Version != "" {
		d.btn(choiceProceed, action, "primary", x+w/4+w/3+16, y+395, w-w/4-w/3-16, 41, ui.bg)
	}
}
