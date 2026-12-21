package main

import (
	"codexswitch/internal/system"
	"codexswitch/internal/update"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const completed = 0x8001
const (
	status = 100 + iota
	optional
	refresh
	locate
	market
	install
	search
	profiles
	name
	color
	favorite
	add
	save
	remove
	legacy
	importOne
	folder
	browse
	recent
	forget
	clearHistory
	makeDefault
	keep
	launch
	feedback
	useDefault
	description
	settings
	cancel
	all
	stars
	edit
	duplicate
	changeProject
	history
	toggle
	previous
	next
	reset
	setupGuide
	diagnose
	copySummary
	detailText
	checkExtension
)
const (
	themeBase = 160
	swatch    = 180
	rowBase   = 1000
	itemBase  = 5000
	radius    = 10
	margin    = 28
	iconSize  = 32
	buttonH   = 36
	version   = update.Version
)

type palette struct{ bg, surface, hover, line, primary, over, text, muted, good, warn, danger, white, focus int }

var dark = palette{0x101114, 0x1a1c21, 0x23262d, 0x2c3038, 0x5456df, 0x6264ed, 0xf4f4f5, 0xa1a1aa, 0x22c55e, 0xf59e0b, 0xff7777, 0xffffff, 0xa5b4fc}
var light = palette{0xf5f6f8, 0xffffff, 0xf0f1f5, 0xdde1e7, 0x4f46e5, 0x4338ca, 0x18181b, 0x52525b, 0x15803d, 0xa16207, 0xb91c1c, 0xffffff, 0x4338ca}
var (
	window, dpi, instance, logo uintptr
	ui                          = light
	theme                       = "system"
	highContrast                bool
	controls                    = map[int]uintptr{}
	widgets                     = map[int]widget{}
	fonts                       = map[int]uintptr{}
	brushes                     = map[int]uintptr{}
	sendMessage                 = user32.NewProc("SendMessageW")
	gdi                         = syscall.NewLazyDLL("gdi32.dll")
	moveMemory                  = syscall.NewLazyDLL("kernel32.dll").NewProc("RtlMoveMemory")
	readRegistry                = syscall.NewLazyDLL("advapi32.dll").NewProc("RegGetValueW")
	setAttribute                = system.DLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	selectObject                = gdi.NewProc("SelectObject")
	setMode                     = gdi.NewProc("SetBkMode")
	setInk                      = gdi.NewProc("SetTextColor")
	drawText                    = user32.NewProc("DrawTextW")
	stockObject                 = gdi.NewProc("GetStockObject")
	penColor                    = gdi.NewProc("SetDCPenColor")
	brushColor                  = gdi.NewProc("SetDCBrushColor")
	roundedRect                 = gdi.NewProc("RoundRect")
	values                      = []string{"#5355DB", "#8051CD", "#BC4081", "#CE434B", "#BC570B", "#138361", "#087E99", "#2563EB"}
	colors                      = []string{"Indigo", "Purple", "Pink", "Red", "Orange", "Green", "Teal", "Blue"}
)

type rect struct{ Left, Top, Right, Bottom int32 }
type box struct{ x, y, w, h int }
type widget struct {
	box
	label, style string
	bg           int
}

func px(n int) uintptr  { return uintptr((n*int(dpi) + 48) / 96) }
func logical(n int) int { return (n*96 + int(dpi)/2) / int(dpi) }
func rgb(c int) uintptr { return uintptr((c&255)<<16 | c&0xff00 | (c>>16)&255) }
func flag(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}
func send(id int, m, a, b uintptr) int {
	r, _, _ := sendMessage.Call(controls[id], m, a, b)
	return int(int32(r))
}
func set(id int, s string) {
	user32.NewProc("SetWindowTextW").Call(controls[id], uintptr(unsafe.Pointer(wide(s))))
}
func get(id int) string {
	n := send(id, 14, 0, 0)
	if n <= 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	user32.NewProc("GetWindowTextW").Call(controls[id], uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}
func messageBox(s string, mode uintptr) bool {
	r, _, _ := user32.NewProc("MessageBoxW").Call(window, uintptr(unsafe.Pointer(wide(tr(s)))), uintptr(unsafe.Pointer(wide("CodexSwitch"))), mode)
	return r == 6
}
func notice(s string)   { messageBox(localMessage(s), 0x40) }
func ask(s string) bool { return messageBox(s, 0x124) }
func focus(id int) {
	if h := controls[id]; h != 0 {
		user32.NewProc("SetFocus").Call(h)
	}
}
func focused() int {
	h, _, _ := user32.NewProc("GetFocus").Call()
	if h == 0 || h == window {
		return 0
	}
	r, _, _ := user32.NewProc("GetDlgCtrlID").Call(h)
	return int(r)
}
func invalidate(h uintptr) { user32.NewProc("InvalidateRect").Call(h, 0, 0) }
func applyTheme() {
	var hc struct {
		Size, Flags uint32
		Scheme      uintptr
	}
	hc.Size = uint32(unsafe.Sizeof(hc))
	user32.NewProc("SystemParametersInfoW").Call(0x42, uintptr(hc.Size), uintptr(unsafe.Pointer(&hc)), 0)
	highContrast = hc.Flags&1 != 0
	value := uint32(1)
	size := uint32(4)
	readRegistry.Call(syscall.HKEY_CURRENT_USER, uintptr(unsafe.Pointer(wide(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))), uintptr(unsafe.Pointer(wide("AppsUseLightTheme"))), 16, 0, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&size)))
	night := theme == "dark" || theme == "system" && value == 0
	ui = light
	if night {
		ui = dark
	}
	if prefs.Accent > 0 {
		ui.primary = accentColors[prefs.Accent]
		ui.over = ui.primary
	}
	if highContrast {
		sys := func(i uintptr) int { r, _, _ := user32.NewProc("GetSysColor").Call(i); return int(rgb(int(r))) }
		bg, fg, hi := sys(5), sys(8), sys(13)
		ui = palette{bg, bg, bg, fg, hi, hi, fg, fg, fg, fg, fg, sys(14), fg}
	}
	mode := int32(flag(night && !highContrast))
	setAttribute.Call(window, 20, uintptr(unsafe.Pointer(&mode)), 4)
}
func releaseObjects() {
	for _, cache := range []map[int]uintptr{fonts, brushes} {
		for _, v := range cache {
			gdi.NewProc("DeleteObject").Call(v)
		}
		clear(cache)
	}
}
func brush(c int) uintptr {
	if brushes[c] == 0 {
		brushes[c], _, _ = gdi.NewProc("CreateSolidBrush").Call(rgb(c))
	}
	return brushes[c]
}
func font(size int) uintptr {
	if fonts[size] == 0 {
		face := "Segoe UI"
		weight := uintptr(400)
		n := size
		if n < 0 {
			weight = 600
			n = -n
		}
		if n == 99 {
			face = "Segoe MDL2 Assets"
			n = 16
		}
		if n >= 18 {
			// Windows' font mapper falls back for missing glyphs.
			if variable {
				face = "Segoe UI Variable Text"
			}
		}
		fonts[size], _, _ = gdi.NewProc("CreateFontW").Call(0-px(n), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(face))))
	}
	return fonts[size]
}
func selectObj(dc, h uintptr) uintptr {
	old, _, _ := selectObject.Call(dc, h)
	return old
}
func round(dc uintptr, b box, fill, line, r int) {
	stock := stockObject
	pen, _, _ := stock.Call(19)
	br, _, _ := stock.Call(18)
	old := selectObj(dc, pen)
	oldB := selectObj(dc, br)
	penColor.Call(dc, rgb(line))
	brushColor.Call(dc, rgb(fill))
	roundedRect.Call(dc, px(b.x), px(b.y), px(b.x+b.w), px(b.y+b.h), px(r*2), px(r*2))
	selectObj(dc, oldB)
	selectObj(dc, old)
}
func label(dc uintptr, b box, s string, size, c int, align uintptr) {
	if b.w <= 0 {
		return
	}
	r := rect{int32(px(b.x)), int32(px(b.y)), int32(px(b.x + b.w)), int32(px(b.y + b.h))}
	old := selectObj(dc, font(size))
	if prefs.Language == "si" && size != 99 && strings.ContainsFunc(s, func(r rune) bool { return r >= 0xd80 && r <= 0xdff }) {
		for size > 11 || size < -11 {
			var calc rect
			drawText.Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&calc)), 0xc20)
			if calc.Right <= r.Right-r.Left-2 && calc.Bottom <= r.Bottom-r.Top {
				break
			}
			if size > 0 {
				size--
			} else {
				size++
			}
			selectObj(dc, font(size))
		}
	}
	setMode.Call(dc, 1)
	setInk.Call(dc, rgb(c))
	drawText.Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x8824|align)
	selectObj(dc, old)
}
func tint(s string) int {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if highContrast {
		return ui.primary
	}
	return int(v)
}
func avatar(dc uintptr, x, y, n int, s, c string) {
	col := tint(c)
	round(dc, box{x, y, n, n}, col, col, n/2)
	label(dc, box{x, y, n, n}, initials(s), -16, ui.white, 1)
}
func mark(dc uintptr, x, y, n int) {
	user32.NewProc("DrawIconEx").Call(dc, px(x), px(y), logo, px(n), px(n), 0, 0, 3)
}

type drawInfo struct {
	Kind, ID, Item, Action, State uint32
	Handle, DC                    uintptr
	Rect                          rect
	Data                          uintptr
}

func copyWin(dst unsafe.Pointer, src, size uintptr) {
	moveMemory.Call(uintptr(dst), src, size)
}
func drawButton(ptr uintptr) {
	var d drawInfo
	copyWin(unsafe.Pointer(&d), ptr, unsafe.Sizeof(d))
	w, ok := widgets[int(d.ID)]
	if !ok {
		return
	}
	dc := d.DC
	user32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&d.Rect)), brush(w.bg))
	b := box{0, 0, w.w, w.h}
	fill, line, ink := ui.surface, ui.line, ui.text
	s := w.label
	size := -14
	align := uintptr(1)
	hot := int(d.ID) == hover || d.State&65 != 0
	switch w.style {
	case "primary":
		fill = ui.primary
		if hot {
			fill = ui.over
		}
		line = fill
		ink = ui.white
	case "active":
		fill = ui.hover
		line = ui.focus
		ink = ui.focus
	case "icon", "star", "more", "emptyStar", "gear":
		fill = w.bg
		if hot {
			fill = ui.hover
		}
		line = fill
		size = 99
		ink = ui.muted
		switch w.style {
		case "gear":
			s = "\ue713"
		case "more":
			s = "\ue712"
		case "star":
			s = "\ue735"
			ink = ui.warn
		case "emptyStar":
			s = "\ue734"
		}
	case "current":
		fill, line, ink = ui.hover, ui.focus, ui.focus
		align, size = 0, 14
	case "accent":
		i := int(d.ID) - accentBase
		fill = accentColors[i]
		ink = ui.white
		line = fill
		s = ""
		if highContrast {
			fill = ui.primary
			line = ui.text
			s = strconv.Itoa(i + 1)
		}
		if i == prefs.Accent {
			s = "✓"
		}
	case "swatch":
		fill = tint(values[int(d.ID)-swatch])
		line = fill
		ink = ui.white
		s = ""
		if strings.EqualFold(values[int(d.ID)-swatch], picked) {
			s = "✓"
		}
	case "flat", "danger", "menu":
		fill = w.bg
		if hot {
			fill = ui.hover
		}
		line = fill
		if w.style == "danger" {
			ink = ui.danger
		}
		if w.style == "menu" || w.style == "danger" {
			align = 0
			size = 14
		}
	default:
		if hot {
			fill = ui.hover
		}
	}
	if d.State&4 != 0 {
		ink = ui.muted
		fill = ui.hover
		line = ui.line
	}
	if d.State&16 != 0 {
		round(dc, b, ui.focus, ui.focus, 8)
		b = box{2, 2, w.w - 4, w.h - 4}
	}
	round(dc, b, fill, line, 7)
	if align == 0 {
		b.x += 12
		b.w -= 24
	}
	label(dc, b, s, size, ink, align)
}
