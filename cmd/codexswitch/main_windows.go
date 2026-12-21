package main

import (
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	registerClassExW = user32.NewProc("RegisterClassExW")
	createWindowExW  = user32.NewProc("CreateWindowExW")
	defWindowProcW   = user32.NewProc("DefWindowProcW")
	getMessageW      = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessageW = user32.NewProc("DispatchMessageW")
	postQuitMessage  = user32.NewProc("PostQuitMessage")
	showWindow       = user32.NewProc("ShowWindow")
	updateWindow     = user32.NewProc("UpdateWindow")
)

const (
	csVRedraw          = 0x0001
	csHRedraw          = 0x0002
	wsOverlappedWindow = 0x00CF0000
	wmDestroy          = 0x0002
	swShow             = 5
)

type wndClassEx struct {
	Size, Style                                                        uint32
	WndProc                                                            uintptr
	ClsExtra, WndExtra                                                 int32
	Instance, Icon, Cursor, Background, MenuName, ClassName, SmallIcon uintptr
}
type point struct{ X, Y int32 }
type message struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
}

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func windowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if msg == wmDestroy {
		postQuitMessage.Call(0)
		return 0
	}
	r, _, _ := defWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
func main() {
	instance, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	class := wide("CodexSwitchWindow")
	callback := syscall.NewCallback(windowProc)
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), Style: csVRedraw | csHRedraw, WndProc: callback, Instance: instance, Background: 6, ClassName: uintptr(unsafe.Pointer(class))}
	if r, _, e := registerClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		panic(e)
	}
	title := wide("CodexSwitch")
	hwnd, _, e := createWindowExW.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), wsOverlappedWindow, 0x80000000, 0x80000000, 900, 600, 0, 0, instance, 0)
	if hwnd == 0 {
		panic(e)
	}
	showWindow.Call(hwnd, swShow)
	updateWindow.Call(hwnd)
	var msg message
	for {
		r, _, _ := getMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
