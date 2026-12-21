package main

import (
	"codexswitch/internal/profile"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestProjectList(t *testing.T) {
	a := profile.Project{Name: "Zeta", Path: "C:\\Alpha", Pinned: true, Opened: time.Now()}
	b := profile.Project{Name: "Beta", Path: "C:\\Beta", Favorite: true}
	l := profile.Library{Items: []profile.Project{a, b}, Recent: []string{b.Path}}
	if projectMatches(l, "", false, 0)[0].Name != "Beta" || projectMatches(l, "", false, 1)[0].Name != "Zeta" || projectMatches(l, "", false, 2)[0].Name != "Beta" || len(projectMatches(l, "alpha", false, 0)) != 1 || projectMatches(l, "", true, 0)[0].Name != "Zeta" {
		t.Fatal("view ordering or filtering")
	}
}
func TestShortcut(t *testing.T) {
	id := strings.Repeat("b", 32)
	path := filepath.Join(t.TempDir(), "වැඩ & 100% (A)")
	checkArgs, err := shortcutArgs(id, path)
	if err != nil {
		t.Fatal(err)
	}
	var count int32
	args, err := syscall.CommandLineToArgv(wide("CodexSwitch.exe "+checkArgs), &count)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.LocalFree(syscall.Handle(unsafe.Pointer(args)))
	var values []string
	for i := 1; i < int(count); i++ {
		values = append(values, syscall.UTF16ToString(args[i][:]))
	}
	got, folder, err := launchArgs(values)
	if err != nil || got != id || folder != path {
		t.Fatal("shortcut arguments")
	}
	for _, bad := range [][]string{{}, {"--profile", "bad", path}, {"--profile", id, path, "extra"}, {"--version"}, {"C:\\bad\"file"}} {
		if _, _, err := launchArgs(bad); err == nil {
			t.Fatal("invalid shortcut accepted")
		}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		t.Fatal("COM initialization")
	}
	defer ole.NewProc("CoUninitialize").Call()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "test.lnk")
	if err := saveLink(file, exe, checkArgs); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(file); err != nil || info.Size() == 0 {
		t.Fatal("missing link")
	}
}
