package main

import (
	"codexswitch/internal/profile"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func launchArgs(args []string) (id, path string, err error) {
	switch {
	case len(args) == 1:
		path = args[0]
	case len(args) == 3 && args[0] == "--profile" && len(args[1]) == 32 && strings.Trim(args[1], "0123456789abcdef") == "":
		id, path = args[1], args[2]
	default:
		return "", "", errors.New("expected a folder or --profile ID and folder")
	}
	path = filepath.Clean(path)
	if !profile.ValidPath(path) {
		return "", "", errors.New("choose a valid absolute folder")
	}
	return
}
func shortcutArgs(id, path string) (string, error) {
	if _, _, err := launchArgs([]string{"--profile", id, path}); err != nil {
		return "", err
	}
	return "--profile " + id + " " + syscall.EscapeArg(path), nil
}

// IShellLinkW and IPersistFile on the launcher's existing STA.
func saveLink(file, exe, args string) error {
	cls := syscall.GUID{Data1: 0x21401, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iid := syscall.GUID{Data1: 0x214f9, Data4: cls.Data4}
	persist := syscall.GUID{Data1: 0x10b, Data4: cls.Data4}
	var link, stream *comObject
	fail := errors.New("Windows could not create the shortcut")
	hr, _, _ := ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&link)))
	if int32(hr) < 0 {
		return fail
	}
	defer link.call(2)
	if link.call(20, uintptr(unsafe.Pointer(wide(exe)))) != 0 || link.call(11, uintptr(unsafe.Pointer(wide(args)))) != 0 {
		return fail
	}
	if link.call(0, uintptr(unsafe.Pointer(&persist)), uintptr(unsafe.Pointer(&stream))) != 0 {
		return fail
	}
	defer stream.call(2)
	if stream.call(6, uintptr(unsafe.Pointer(wide(file))), 1) != 0 {
		return fail
	}
	return nil
}

func desktopLink(p profile.Project, pr profile.Profile) error {
	args, err := shortcutArgs(pr.ID, p.Path)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var desktop [260]uint16
	if r, _, _ := shell.NewProc("SHGetFolderPathW").Call(0, 0x10, 0, 0, uintptr(unsafe.Pointer(&desktop[0]))); r != 0 {
		return errors.New("desktop unavailable")
	}
	label := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune("\\/:*?\"<>|", r) {
			return '-'
		}
		return r
	}, p.Name+" - "+pr.Name)
	dest := filepath.Join(syscall.UTF16ToString(desktop[:]), "CodexSwitch - "+truncate(label, 80)+".lnk")
	tmp, err := os.MkdirTemp(filepath.Dir(dest), ".codexswitch-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	file := filepath.Join(tmp, "link.lnk")
	defer os.Remove(file)
	if err := saveLink(file, exe, args); err != nil {
		return err
	}
	return syscall.MoveFile(wide(file), wide(dest))
}
