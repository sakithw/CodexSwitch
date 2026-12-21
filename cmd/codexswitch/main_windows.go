package main

import (
	"codexswitch/internal/update"
	"os"
	"runtime"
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
	wsOverlappedWindow = 0x02CF0000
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
	if window != 0 {
		if result, handled := events(msg, wParam, lParam); handled {
			return result
		}
	}
	switch msg {
	case 0x111:
		if busy && cancelScan != nil && int(wParam&65535) == stopScan {
			cancelScan()
			return 0
		}
		if !busy {
			command(int(wParam&65535), int(wParam>>16))
		}
		return 0
	case 0x233:
		dropped(wParam)
		return 0
	case completed:
		finish()
		return 0
	case 0x10:
		if !busy {
			closeLauncher()
		}
		return 0
	}
	if msg == wmDestroy {
		setTray(false)
		window = 0
		releaseObjects()
		postQuitMessage.Call(0)
		return 0
	}
	r, _, _ := defWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
func main() {
	runtime.LockOSThread()
	if update.Helper() {
		return
	}
	if e := update.Begin(); e != nil {
		if update.IsProbe() {
			os.Exit(2)
		}
		notice(e.Error())
		return
	}
	defer update.Close()
	aware := user32.NewProc("SetProcessDpiAwarenessContext")
	if aware.Find() == nil {
		aware.Call(^uintptr(3))
	} else {
		user32.NewProc("SetProcessDPIAware").Call()
	}
	dpi, _, _ = user32.NewProc("GetDpiForSystem").Call()
	ole.NewProc("CoInitializeEx").Call(0, 2)
	defer ole.NewProc("CoUninitialize").Call()
	instance, _, _ = syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	class := wide("CodexSwitchWindow")
	callback := syscall.NewCallback(windowProc)
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	logo, _, _ = user32.NewProc("LoadImageW").Call(instance, 1, 1, 64, 64, 0x8000)
	small, _, _ := user32.NewProc("LoadImageW").Call(instance, 1, 1, px(16), px(16), 0x8000)
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), Style: csVRedraw | csHRedraw, WndProc: callback, Instance: instance, Icon: logo, SmallIcon: small, Cursor: cursor, ClassName: uintptr(unsafe.Pointer(class))}
	if r, _, e := registerClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		panic(e)
	}
	title := wide("CodexSwitch")
	rect := [4]int32{0, 0, int32(px(900)), int32(px(650))}
	user32.NewProc("AdjustWindowRect").Call(uintptr(unsafe.Pointer(&rect)), wsOverlappedWindow, 0)
	hwnd, _, e := createWindowExW.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), wsOverlappedWindow, 0x80000000, 0x80000000, uintptr(rect[2]-rect[0]), uintptr(rect[3]-rect[1]), 0, 0, instance, 0)
	if hwnd == 0 {
		panic(e)
	}
	window = hwnd
	build()
	showWindow.Call(hwnd, swShow)
	updateWindow.Call(hwnd)
	var msg message
	for {
		r, _, _ := getMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if msg.Message == 0x200 {
			track(msg.Hwnd)
		}
		if msg.Message == 0x100 && keyboard(int(msg.WParam)) {
			continue
		}
		if handled, _, _ := user32.NewProc("IsDialogMessageW").Call(hwnd, uintptr(unsafe.Pointer(&msg))); handled != 0 {
			continue
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
