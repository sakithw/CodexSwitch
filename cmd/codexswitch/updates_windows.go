package main

import (
	"codexswitch/internal/update"
	"context"
	"fmt"
	"time"
)

const updateEvent = 0x8004
const (
	updatesOpen = 840 + iota
	updatesAuto
	updatesCheck
	updatesHistory
	updatesGet
	updatesLater
	updatesSkip
	updatesReset
	updatesCancel
	updatesNotes
)

type updateView struct {
	state         update.State
	release       update.Release
	message       string
	offer, notify bool
	stop          context.CancelFunc
}

var upgrades updateView
var changes = make(chan func(), 64)

func dispatch(h uintptr, apply func()) {
	changes <- apply
	user32.NewProc("PostMessageW").Call(h, updateEvent, 0, 0)
}
func updateEvents() {
	select {
	case apply := <-changes:
		apply()
		layout()
	default:
	}
}
func initUpdates() {
	msg := update.Ready()
	if update.Register() != nil && msg == "" {
		msg = "Could not save this application location."
	}
	var e error
	upgrades.state, e = update.Preferences(nil)
	if e != nil {
		upgrades.message = e.Error()
		return
	}
	upgrades.message = upgrades.state.Status
	upgrades.release, upgrades.offer = upgrades.state.Offer()
	if upgrades.message == "Update available" && !upgrades.offer {
		upgrades.message = "Never checked"
	}
	if msg != "" {
		upgrades.message = msg
		upgrades.notify = true
		return
	}
	if !upgrades.state.Disabled {
		checkUpdates(false)
	}
}
func checkUpdates(manual bool) {
	u := &upgrades
	if u.stop != nil {
		return
	}
	ctx, stop := context.WithCancel(context.Background())
	u.stop = stop
	u.message = "Checking…"

	u.offer = false
	u.notify = false
	layout()
	h := window
	go func() {
		s, r, e := update.Check(ctx, manual)
		dispatch(h, func() {
			defer stop()
			u.stop = nil
			u.state = s
			u.release = r
			u.message = s.Status
			if e != nil {
				if manual || e != update.ErrBusy {
					u.message = e.Error()
				}
				return
			}
			n, ok := update.Compare(r.Version, version)
			if r.Version == "" {
				u.release, u.offer = s.Offer()
				if u.message == "Update available" && !u.offer {
					u.message = "Never checked"
				}
				return
			}
			u.offer = ok && n > 0
			u.notify = u.offer && s.Notify(r.Version, time.Now().Unix()) && !manual
		})
	}()
}
func updateAction(id int) {
	u := &upgrades
	edit := func(fn func(*update.State)) {
		s, e := update.Preferences(fn)
		if e != nil {
			notice(e.Error())
			return
		}
		u.state = s
		u.notify = false
		layout()
	}
	switch id {
	case updatesOpen:
		section = 11
		u.notify = false
		openPage("settings")
	case updatesAuto:
		if !u.state.Disabled && u.stop != nil {
			u.stop()
		}
		edit(func(s *update.State) { s.Disabled = !u.state.Disabled })
	case updatesCheck:
		checkUpdates(true)
	case updatesCancel:
		if u.stop != nil {
			u.stop()
		}
	case updatesHistory:
		openBrowser(update.History)
	case updatesNotes:
		openBrowser(u.release.Page())
	case updatesGet:
		if u.offer {
			openBrowser(update.Latest)
		}
	case updatesReset:
		edit(func(s *update.State) { s.Skipped = ""; s.Remind = ""; s.Later = 0 })
	case updatesLater, updatesSkip:
		edit(func(s *update.State) {
			if id == updatesSkip {
				s.Skipped = u.release.Version
			} else {
				s.Remind = u.release.Version
				s.Later = time.Now().Add(24 * time.Hour).Unix()
			}
		})
		openPage("")
	}
}
func updatesView(d canvas, x, y, w int) {
	u := &upgrades
	line := func(t int, s string) { d.text(x, y+t, w, 23, s, 14, ui.muted) }
	btn := func(id int, label, style string, t int) { d.btn(id, label, style, x, y+t, w, 34, ui.surface) }
	pair := func(a int, l string, b int, r string, t int) {
		d.btn(a, l, "", x, y+t, w/2-4, 34, ui.surface)
		d.btn(b, r, "", x+w/2+4, y+t, w/2-4, 34, ui.surface)
	}
	last, latest, status := tr("Never checked"), orDash(u.state.Latest), u.message
	if u.state.Attempt != 0 {
		last = time.Unix(u.state.Attempt, 0).Local().Format("2006-01-02  15:04")
	}
	if status == "" {
		status = "Never checked"
	}
	line(42, tr("Stable")+"   ·   "+tr("Current")+" "+version+"    /    "+tr("Latest")+" "+latest)
	d.text(x, y+68, w, 26, status, -15, ui.text)
	line(96, tr("Last checked")+"   ·   "+last)
	btn(updatesAuto, checkLabel(!u.state.Disabled, "Check GitHub automatically every 24 hours"), "menu", 124)
	line(160, "Public GitHub API only. No account or usage data.")
	if u.stop != nil {
		btn(updatesCancel, "Cancel", "", 197)
		return
	}
	pair(updatesCheck, "Check for updates", updatesHistory, "Release history", 193)
	if u.offer {
		line(236, fmt.Sprintf("%s    ·    %s    ·    %.2f MB", u.release.Version, u.release.Date.Format("2006-01-02"), float64(u.release.Size)/1e6))
		d.rawText(x, y+263, w, 25, u.release.Notes, 14, ui.text)
		btn(updatesNotes, "View full release notes", "flat", 291)
		pair(updatesSkip, "Skip this version", updatesLater, "Remind me later", 333)
		btn(updatesGet, "Download update", "primary", 378)
	} else {
		line(252, "Download updates manually from GitHub Releases.")
	}
	if u.state.Skipped != "" || u.state.Remind != "" {
		btn(updatesReset, "Restore update notifications", "flat", 423)
	}
}
