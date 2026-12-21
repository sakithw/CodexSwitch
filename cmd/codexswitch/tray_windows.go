package main

import (
	"codexswitch/internal/profile"
	"fmt"
	"hash/fnv"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// Only sibling launchers running this copy receive the cooperative Exit request.
var quitPeers = exitMessage()
var exitPending bool

func exitMessage() uint32 {
	path, err := os.Executable()
	if err != nil {
		return 0
	}
	return pathMessage("CodexSwitch.Exit.", path)
}
func pathMessage(prefix, path string) uint32 {
	sum := fnv.New64a()
	sum.Write([]byte(strings.ToLower(path)))
	msg, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide(prefix + fmt.Sprint(sum.Sum64())))))
	return uint32(msg)
}
func exitAll() {
	if quitPeers != 0 {
		class := wide("CodexSwitchWindow")
		var h uintptr
		for {
			h, _, _ = user32.NewProc("FindWindowExW").Call(0, h, uintptr(unsafe.Pointer(class)), 0)
			if h == 0 {
				break
			}
			if h != window {
				user32.NewProc("PostMessageW").Call(h, uintptr(quitPeers), 0, 0)
			}
		}
	}
	if busy {
		exitPending = true
		return
	}
	exitLauncher()
}

const trayMessage = 0x8010

var (
	trayActive           bool
	trayFavorites        []profile.Profile
	trayRecent           []string
	taskbarCreated, _, _ = user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
)

type notification struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Version            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               syscall.GUID
	Balloon            uintptr
}

func setTray(on bool) {
	if on == trayActive {
		return
	}
	n := notification{Window: window, ID: 1, Flags: 7, Message: trayMessage, Icon: logo}
	n.Size = uint32(unsafe.Sizeof(n))
	copy(n.Tip[:], syscall.StringToUTF16("CodexSwitch"))
	op := uintptr(2)
	if on {
		op = 0
	}
	r, _, _ := shell.NewProc("Shell_NotifyIconW").Call(op, uintptr(unsafe.Pointer(&n)))
	trayActive = on && r != 0
	if on && !trayActive {
		showWindow.Call(window, 5)
		notice("System tray unavailable. Closing will exit.")
	}
}

type trayEntry struct {
	id   int // zero separates groups
	text string
}

func trayEntries() []trayEntry {
	escape := func(v string) string { return strings.ReplaceAll(v, "&", "&&") }
	out := []trayEntry{{trayShow, tr("Open CodexSwitch")}, {}}
	trayFavorites = nil
	for _, p := range snapshot {
		if p.Favorite && len(trayFavorites) < 3 {
			out = append(out, trayEntry{810 + len(trayFavorites), escape(p.Name)})
			trayFavorites = append(trayFavorites, p)
		}
	}
	if len(trayFavorites) > 0 {
		out = append(out, trayEntry{})
	}
	trayRecent = append([]string(nil), library.Recent[:min(3, len(library.Recent))]...)
	for i, path := range trayRecent {
		out = append(out, trayEntry{820 + i, escape(path)})
	}
	if len(trayRecent) > 0 {
		out = append(out, trayEntry{})
	}
	return append(out, trayEntry{traySettings, tr("Settings")}, trayEntry{trayExit, tr("Exit completely")})
}

func showLauncher() {
	showWindow.Call(window, 9)
	user32.NewProc("SetForegroundWindow").Call(window)
}

// The menu is built only when requested, so an idle tray icon does no work.
func trayMenu() {
	if !trayActive {
		return
	}
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		showLauncher()
		return
	}
	defer user32.NewProc("DestroyMenu").Call(menu)
	add := user32.NewProc("AppendMenuW")
	for _, e := range trayEntries() {
		if e.id == 0 {
			add.Call(menu, 0x800, 0, 0)
		} else {
			add.Call(menu, 0, uintptr(e.id), uintptr(unsafe.Pointer(wide(e.text))))
		}
	}
	var at struct{ X, Y int32 }
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&at)))
	// Foreground first, so clicking elsewhere dismisses the menu.
	user32.NewProc("SetForegroundWindow").Call(window)
	id, _, _ := user32.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(at.X), uintptr(at.Y), 0, window, 0)
	user32.NewProc("PostMessageW").Call(window, 0, 0, 0)
	if id != 0 {
		trayChoose(int(id))
	}
}

// Exit always works. Other choices never discard an open dialog or interrupt work.
func trayChoose(id int) {
	if id == trayExit {
		exitAll()
		return
	}
	showLauncher()
	if !busy && page == "" {
		settingAction(id)
	}
}

func closeLauncher() {
	if trayActive {
		saveSession()
		openPage("")
		showWindow.Call(window, 0)
		return
	}
	exitLauncher()
}
func exitLauncher() { saveSession(); user32.NewProc("DestroyWindow").Call(window) }
func saveSession() bool {
	if store == nil || !(prefs.RememberWindow || prefs.RememberProfile || prefs.RememberProject || prefs.RememberFilter) {
		return true
	}
	last := profile.Session{Profile: current.ID, ProjectOwner: current.ID, Project: project(current), Query: query, Favorites: favorites, Window: prefs.Last.Window}
	ic, _, _ := user32.NewProc("IsIconic").Call(window)
	mx, _, _ := user32.NewProc("IsZoomed").Call(window)
	if ic == 0 && mx == 0 {
		user32.NewProc("GetWindowRect").Call(window, uintptr(unsafe.Pointer(&last.Window)))
	}
	v, err := store.ChangeSettings(func(v *profile.Settings) { v.Last = last })
	if err != nil {
		notice("Unable to save window and selection preferences.")
	} else {
		prefs.Last = v.Last
	}
	return err == nil
}
func placement(r [4]int32, area rect, minW, minH int32) rect {
	w := min(area.Right-area.Left, max(minW, r[2]-r[0]))
	h := min(area.Bottom-area.Top, max(minH, r[3]-r[1]))
	x := max(area.Left, min(area.Right-w, r[0]))
	y := max(area.Top, min(area.Bottom-h, r[1]))
	return rect{x, y, x + w, y + h}
}

// workArea is the usable area of the monitor nearest the saved window.
func workArea(saved [4]int32) (rect, bool) {
	info := struct {
		Size          uint32
		Monitor, Work rect
		Flags         uint32
	}{}
	info.Size = uint32(unsafe.Sizeof(info))
	monitor, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&saved)), 2)
	r, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	return info.Work, r != 0
}
func restoreSession() {
	l := prefs.Last
	if prefs.RememberProject && l.ProjectOwner != "" {
		chosen[l.ProjectOwner] = l.Project
	}
	if prefs.RememberProfile {
		current.ID = l.Profile
	}
	if prefs.RememberFilter {
		query = l.Query
		favorites = l.Favorites
		updating = true
		layout()
		set(search, query)
		updating = false
	}
	if prefs.RememberWindow && l.Window != [4]int32{} {
		if a, ok := workArea(l.Window); ok {
			b := placement(l.Window, a, int32(px(580)), int32(px(575)))
			user32.NewProc("SetWindowPos").Call(window, 0, uintptr(b.Left), uintptr(b.Top), uintptr(b.Right-b.Left), uintptr(b.Bottom-b.Top), 0x14)
		}
	}
}
