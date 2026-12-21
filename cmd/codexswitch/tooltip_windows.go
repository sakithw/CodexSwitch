package main

import (
	"codexswitch/internal/system"
	"unsafe"
)

var tipWindow uintptr

// The tooltip control subclasses the button and follows native hover timing.
func tooltip(h uintptr, s string) {
	if tipWindow == 0 {
		system.DLL("comctl32.dll").NewProc("InitCommonControls").Call()
		tipWindow, _, _ = createWindowExW.Call(8, uintptr(unsafe.Pointer(wide("tooltips_class32"))), 0, 0x80000003, 0, 0, 0, 0, window, 0, instance, 0)
		if tipWindow == 0 {
			return
		}
	}
	ti := struct {
		Size, Flags    uint32
		Owner, ID      uintptr
		Bounds         rect
		Instance       uintptr
		Text           *uint16
		Data, Reserved uintptr
	}{Flags: 0x11, Owner: window, ID: h, Text: wide(s)}
	ti.Size = uint32(unsafe.Sizeof(ti))
	sendMessage.Call(tipWindow, 0x433, 0, uintptr(unsafe.Pointer(&ti)))
	sendMessage.Call(tipWindow, 0x432, 0, uintptr(unsafe.Pointer(&ti)))
}
