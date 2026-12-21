package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"
)

func build() {
	_, err := os.Stat(filepath.Join(os.Getenv("WINDIR"), "Fonts", "SegUIVar.ttf"))
	variable = err == nil
	applyTheme()
	if chooser.active {
		resize()
		set(detailText, chooser.target.Path)
		focus(choiceCancel)
		return
	}
	shell.NewProc("DragAcceptFiles").Call(window, 1)
	resize()
	reload()
}
func resize() {
	var r rect
	user32.NewProc("GetClientRect").Call(window, uintptr(unsafe.Pointer(&r)))
	if r.Right <= 0 || r.Bottom <= 0 {
		return
	}
	width, height = logical(int(r.Right)), logical(int(r.Bottom))
	layout()
}
func track(h uintptr) {
	id := 0
	if h != window {
		v, _, _ := user32.NewProc("GetDlgCtrlID").Call(h)
		id = int(v)
	}
	if hover == id {
		return
	}
	if prev := controls[hover]; prev != 0 {
		invalidate(prev)
	}
	hover = id
	if id != 0 {
		invalidate(h)
	}
}

type paintStruct struct {
	DC              uintptr
	Erase           int32
	Area            rect
	Restore, Update int32
	Reserved        [32]byte
}

func paint(dc uintptr) {
	var ps paintStruct
	if dc == 0 {
		dc, _, _ = user32.NewProc("BeginPaint").Call(window, uintptr(unsafe.Pointer(&ps)))
		defer user32.NewProc("EndPaint").Call(window, uintptr(unsafe.Pointer(&ps)))
	}
	var r rect
	user32.NewProc("GetClientRect").Call(window, uintptr(unsafe.Pointer(&r)))
	user32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&r)), brush(ui.bg))
	if page == "" {
		dashboard(canvas(dc))
	} else {
		dialog(canvas(dc))
	}
}
func events(msg uint32, a, b uintptr) (uintptr, bool) {
	if msg == updateQuit && updateQuit != 0 {
		if !busy && page == "" && !chooser.active && saveSession() {
			user32.NewProc("DestroyWindow").Call(window)
		}
		return 0, true
	}
	if quitPeers != 0 && msg == quitPeers {
		if busy {
			exitPending = true
		} else {
			exitLauncher()
		}
		return 0, true
	}
	if taskbarCreated != 0 && uintptr(msg) == taskbarCreated && trayActive {
		trayActive = false
		setTray(true)
		return 0, true
	}
	switch msg {
	case 0xf:
		paint(0)
	case 0x318:
		paint(a)
	case 0x14:
		return 1, true
	case 0x2b:
		drawButton(b)
		return 1, true
	case 0x133, 0x138:
		gdi.NewProc("SetTextColor").Call(a, rgb(ui.text))
		gdi.NewProc("SetBkColor").Call(a, rgb(ui.surface))
		return brush(ui.surface), true
	case 0x24:
		var data [5]point
		copyWin(unsafe.Pointer(&data), b, unsafe.Sizeof(data))
		data[3] = point{int32(px(580)), int32(px(575))}
		moveMemory.Call(b, uintptr(unsafe.Pointer(&data)), unsafe.Sizeof(data))
	case 5:
		resize()
	case 0x2e0:
		dpi = a & 65535
		var r rect
		copyWin(unsafe.Pointer(&r), b, unsafe.Sizeof(r))
		releaseObjects()
		user32.NewProc("SetWindowPos").Call(window, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x14)
		resize()
	case 0x1a, 0x31a:
		applyTheme()
		layout()
	case 0x20a:
		if !busy {
			scroll(-int(int16(a>>16)) / 120)
		}
	case 0x201, 0x204:
		if page == "" && !busy {
			x, y := logical(int(uint16(b))), logical(int(uint16(b>>16)))
			if x >= width-spacing() && y >= 182 && y < height-44 {
				scroll((y-182)*len(shown)/max(1, height-226) - top)
			} else if i := cardAt(y); i >= 0 {
				current = shown[i]
				focus(rowBase + (i-top)*4)
				if msg == 0x204 {
					openPage("menu")
				} else {
					invalidate(window)
				}
			}
		}
	case ghProgressMessage:
		if page == "ghBusy" {
			invalidate(window)
		}
	case trayMessage:
		switch b {
		case 0x202:
			showLauncher()
		case 0x205:
			trayMenu()
		}
	case updateEvent:
		updateEvents()
	case 0x8002:
		return uintptr(len(snapshot)), true
	default:
		return 0, false
	}
	return 0, true
}
func cardAt(y int) int {
	if y < 182 || y >= 182+rows()*pitch() || (y-182)%pitch() >= pitch()-10 {
		return -1
	}
	i := top + (y-182)/pitch()
	if i >= len(shown) {
		return -1
	}
	return i
}
func down(k uintptr) bool { v, _, _ := user32.NewProc("GetKeyState").Call(k); return v&0x8000 != 0 }
func shortcut(k int, ctrl, typing bool) int {
	if ctrl {
		if k == 188 {
			k = ','
		}
		for i, key := range prefs.Shortcuts() {
			if k == int(key[0]) {
				return []int{add, search, settings}[i]
			}
		}
		return 0
	}
	if k == 27 {
		return cancel
	}
	if typing {
		return 0
	}
	switch k {
	case 113:
		return edit
	case 116:
		return refresh
	case 13:
		return launch
	}
	return 0
}
func keyboard(k int) bool {
	if k == 27 && cancelScan != nil {
		cancelScan()
		return true
	}
	if busy {
		return false
	}
	id := focused()
	typing := widgets[id].style == "input"
	if k == 9 {
		ids := []int{}
		for n := range widgets {
			if enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(controls[n]); enabled != 0 {
				ids = append(ids, n)
			}
		}
		slices.SortFunc(ids, func(a, b int) int {
			u, v := widgets[a], widgets[b]
			if u.y == v.y {
				return u.x - v.x
			}
			return u.y - v.y
		})
		if len(ids) > 0 {
			step := 1
			if down(16) {
				step = -1
			}
			focus(ids[(slices.Index(ids, id)+step+len(ids))%len(ids)])
		}
		return true
	}
	if chooser.active {
		if k == 27 {
			chooseAction(choiceCancel)
			return true
		}
		if k == 13 && id != detailText {
			command(id, 0)
			return true
		}
		return false
	}
	if strings.HasPrefix(page, "gh") {
		if k == 27 {
			ghCommand(ghBack)
			return true
		}
		if k == 116 && page == "ghLocal" {
			inspectGit()
			return true
		}
		if page == "ghRepos" && shortcut(k, down(17), typing) == search {
			focus(ghSearch)
			return true
		}
	}
	if strings.HasPrefix(page, "lib") {
		if k == 27 {
			libraryCommand(libraryBack)
			return true
		}
		if page == "library" {
			switch shortcut(k, down(17), typing) {
			case add:
				addPath("")
				return true
			case search:
				focus(librarySearch)
				send(librarySearch, 0xb1, 0, ^uintptr(0))
				return true
			case settings:
				openPage("settings")
				return true
			case refresh:
				loadLibrary(nil, nil)
				return true
			case edit:
				if id >= projectRow {
					selected = matches[libraryTop+(id-projectRow)/4]
					openPage("libEdit")
				}
				return true
			}
			if !typing && len(matches) > 0 && (k == 38 || k == 40 || k >= 33 && k <= 36) {
				i := libraryTop
				if id >= projectRow {
					i += (id - projectRow) / 4
				}
				switch k {
				case 38:
					i--
				case 40:
					i++
				case 33:
					i -= projectRows()
				case 34:
					i += projectRows()
				case 35:
					i = len(matches) - 1
				case 36:
					i = 0
				}
				i = max(0, min(i, len(matches)-1))
				libraryTop = max(0, min(i, max(libraryTop, i-projectRows()+1)))
				layout()
				focus(projectRow + 4*(i-libraryTop))
				return true
			}
		}
	}
	if k == 27 {
		if page != "" {
			openPage("")
		} else if query != "" {
			set(search, "")
		} else {
			focus(search)
		}
		return true
	}
	if page == "" {
		if id >= rowBase && id < itemBase && top+(id-rowBase)/4 < len(shown) {
			current = shown[top+(id-rowBase)/4]
		}
		if !typing && len(shown) > 0 && (k == 38 || k == 40 || k == 33 || k == 34 || k == 35 || k == 36) {
			i := indexOf(shown, current.ID)
			switch k {
			case 38:
				i--
			case 40:
				i++
			case 33:
				i -= rows()
			case 34:
				i += rows()
			case 35:
				i = len(shown) - 1
			case 36:
				i = 0
			}
			i = max(0, min(len(shown)-1, i))
			current = shown[i]
			top = max(0, min(i, max(top, i-rows()+1)))
			layout()
			focus(rowBase + 4*(i-top))
			return true
		}
		switch shortcut(k, down(17), typing) {
		case add:
			if store != nil {
				openPage("new")
			}
			return true
		case search:
			if len(snapshot) > 0 {
				focus(search)
				send(search, 0xb1, 0, ^uintptr(0))
			}
			return true
		case settings:
			openPage("settings")
			return true
		case refresh:
			reload()
			return true
		case edit:
			if current.ID != "" {
				openPage("edit")
			}
			return true
		}
	}
	if k == 13 && !typing {
		if _, ok := widgets[id]; ok {
			command(id, 0)
		} else if page == "" && current.ID != "" {
			start(false)
		}
		return true
	}
	return false
}
