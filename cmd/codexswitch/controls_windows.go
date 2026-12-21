package main

import (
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
)

var (
	window, dpi uintptr
	controls    = map[int]uintptr{}
	sendMessage = user32.NewProc("SendMessageW")
	colors      = []string{"Blue", "Green", "Purple", "Orange", "Red", "Teal"}
	values      = []string{"#2563EB", "#15803D", "#7C3AED", "#EA580C", "#DC2626", "#0D9488"}
)

func px(n int) uintptr { return (uintptr(n)*dpi + 48) / 96 }
func send(id int, m, a, b uintptr) int {
	r, _, _ := sendMessage.Call(controls[id], m, a, b)
	return int(int32(r))
}
func set(id int, s string) {
	user32.NewProc("SetWindowTextW").Call(controls[id], uintptr(unsafe.Pointer(wide(s))))
}
func get(id int) string {
	buf := make([]uint16, 32768)
	user32.NewProc("GetWindowTextW").Call(controls[id], uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}
func flag(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}
func tick(id int, v bool)   { send(id, 0xf1, flag(v), 0) }
func checked(id int) bool   { return send(id, 0xf0, 0, 0) == 1 }
func enable(id int, v bool) { user32.NewProc("EnableWindow").Call(controls[id], flag(v)) }
func messageBox(s string, mode uintptr) bool {
	r, _, _ := user32.NewProc("MessageBoxW").Call(window, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("CodexSwitch"))), mode)
	return r == 6
}
func notice(s string)   { messageBox(s, 0x40) }
func ask(s string) bool { return messageBox(s, 0x124) }
func fill(id int, items []string, index int) {
	reset, addItem, selectItem := uintptr(0x14b), uintptr(0x143), uintptr(0x14e)
	if id == profiles {
		reset, addItem, selectItem = 0x184, 0x180, 0x186
	}
	send(id, reset, 0, 0)
	for _, s := range items {
		sendMessage.Call(controls[id], addItem, 0, uintptr(unsafe.Pointer(wide(s))))
	}
	send(id, selectItem, uintptr(index), 0)
}
func selected(id int) int {
	if id == profiles {
		return send(id, 0x188, 0, 0)
	}
	return send(id, 0x147, 0, 0)
}

func build(instance uintptr) {
	font, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("CreateFontW").Call(0-px(15), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	child := func(id int, k, s string, x, y, w, h int, style uintptr) {
		ex := uintptr(0)
		if k != "STATIC" {
			style |= 0x10000
		}
		if k == "EDIT" || k == "LISTBOX" {
			ex = 0x200
		}
		handle, _, err := createWindowExW.Call(ex, uintptr(unsafe.Pointer(wide(k))), uintptr(unsafe.Pointer(wide(s))), 0x50000000|style, px(x), px(y), px(w), px(h), window, uintptr(id), instance, 0)
		if handle == 0 {
			panic(err)
		}
		controls[id] = handle
		send(id, 0x30, font, 1)
	}
	label := func(id int, s string, x, y, w int) { child(id, "STATIC", s, x, y, w, 22, 0x80) }
	button := func(id int, s string, x, y, w int) { child(id, "BUTTON", s, x, y, w, 29, 0) }
	box := func(id int, s string, x, y, w int) { child(id, "BUTTON", s, x, y, w, 24, 3) }
	combo := func(id, x, y, w int) { child(id, "COMBOBOX", "", x, y, w, 196, 0x200003) }
	label(0, "CodexSwitch     /     Switch accounts. Keep coding.", 18, 13, 510)
	label(0, "v0.3.0-dev", 592, 13, 90)
	label(status, "Checking local software…", 18, 42, 670)
	label(optional, "", 18, 64, 670)
	button(refresh, "Refresh", 18, 90, 94)
	button(locate, "Locate VS Code…", 122, 90, 154)
	button(market, "Codex Marketplace", 286, 90, 170)
	button(install, "Install Codex…", 466, 90, 206)
	label(0, "Search profiles", 18, 135, 290)
	child(search, "EDIT", "", 18, 158, 308, 26, 0x80)
	child(profiles, "LISTBOX", "", 18, 192, 308, 121, 0x200101)
	label(0, "Profile name", 346, 135, 310)
	child(name, "EDIT", "", 346, 158, 326, 26, 0x80)
	combo(color, 346, 195, 154)
	fill(color, colors, 0)
	box(favorite, "Favorite", 514, 194, 156)
	button(add, "Add as new", 346, 229, 110)
	button(save, "Save edits", 462, 229, 100)
	button(remove, "Remove…", 568, 229, 104)
	button(legacy, "Find legacy profiles", 346, 270, 166)
	button(importOne, "Import selected", 520, 270, 152)
	label(0, "Project folder    /    Drop one folder here or browse", 18, 325, 560)
	child(folder, "EDIT", "", 18, 350, 551, 27, 0x80)
	button(browse, "Browse…", 578, 349, 94)
	combo(recent, 18, 388, 342)
	button(useDefault, "Use default", 369, 386, 102)
	button(forget, "Forget", 478, 386, 91)
	button(clearHistory, "Clear recent", 576, 386, 96)
	box(makeDefault, "Set as default project on launch", 18, 426, 320)
	box(keep, "Keep CodexSwitch open after launch", 346, 426, 326)
	child(feedback, "STATIC", "Loading profiles…", 18, 468, 438, 78, 0x80)
	child(launch, "BUTTON", "Open VS Code", 469, 464, 203, 47, 1)
	shell.NewProc("DragAcceptFiles").Call(window, 1)
	user32.NewProc("SetFocus").Call(controls[search])
	reload("")
}
