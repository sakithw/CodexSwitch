package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var ole = syscall.NewLazyDLL("ole32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")

type comObject struct{ table *[32]uintptr }

//go:uintptrescapes
func (c *comObject) call(slot int, args ...uintptr) uint32 {
	r, _, _ := syscall.SyscallN(c.table[slot], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	return uint32(r)
}

// IFileOpenDialog with filesystem-only results. The UI thread owns the STA.
func pick(folder bool) (string, error) {
	cls := syscall.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	iid := syscall.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	var dialog, item *comObject
	hr, _, _ := ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&dialog)))
	failure := func(code uint32) (string, error) { return "", fmt.Errorf("Windows file picker failed (0x%08x)", code) }
	if int32(hr) < 0 {
		return failure(uint32(hr))
	}
	defer dialog.call(2)
	options := uintptr(0x40 | 0x800 | 0x1000 | 8 | 0x2000000)
	if folder {
		options |= 0x20
	}
	if code := dialog.call(9, options); code != 0 {
		return failure(code)
	}
	if code := dialog.call(3, window); code != 0 {
		if code == 0x800704c7 {
			return "", nil
		}
		return failure(code)
	}
	if code := dialog.call(20, uintptr(unsafe.Pointer(&item))); code != 0 {
		return failure(code)
	}
	defer item.call(2)
	var path *uint16
	if code := item.call(5, 0x80058000, uintptr(unsafe.Pointer(&path))); code != 0 {
		return failure(code)
	}
	defer ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(path)))
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("lstrlenW").Call(uintptr(unsafe.Pointer(path)))
	return syscall.UTF16ToString(unsafe.Slice(path, n)), nil
}

func dropped(h uintptr) {
	defer shell.NewProc("DragFinish").Call(h)
	if busy {
		return
	}
	query := shell.NewProc("DragQueryFileW")
	count, _, _ := query.Call(h, 0xffffffff, 0, 0)
	if count != 1 {
		notice("Drop one project folder at a time.")
		return
	}
	n, _, _ := query.Call(h, 0, 0, 0)
	buf := make([]uint16, n+1)
	query.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), n+1)
	if page == "library" {
		addPath(syscall.UTF16ToString(buf))
		return
	}
	if page == "libAdd" || page == "libEdit" {
		set(folder, syscall.UTF16ToString(buf))
		return
	}
	if page == "" {
		var pt point
		shell.NewProc("DragQueryPoint").Call(h, uintptr(unsafe.Pointer(&pt)))
		if i := cardAt(logical(int(pt.Y))); i >= 0 {
			current = shown[i]
		} else {
			if store != nil {
				incoming(syscall.UTF16ToString(buf), "")
			}
			return
		}
	} else if page != "new" && page != "edit" && page != "duplicate" && page != "project" {
		return
	}
	choose(syscall.UTF16ToString(buf))
}
