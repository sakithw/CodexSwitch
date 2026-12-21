package main

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"codexswitch/internal/detection"
	"codexswitch/internal/profile"
)

var report profile.Diagnostics

func inspectProfile() {
	id, path := current.ID, override
	work(func() (func(), error) {
		d, err := store.Inspect(id)
		if err != nil {
			return nil, err
		}
		t := detection.Scan(path)
		return func() { report = d; tools = t; openPage("diagnostics") }, nil
	})
}

func localReport() string {
	last := tr("None recorded")
	if !current.LastLaunched.IsZero() {
		last = current.LastLaunched.Local().Format("2006-01-02 15:04 MST")
	}
	v := tools.Extension.Version
	if v == "" || len(v) > 40 || strings.Trim(v, "0123456789.") != "" {
		v = tr("unknown")
	}
	d := report
	lines := []string{
		tr("Local profile") + ": " + current.Name + " (" + current.Type + ")",
		"ID: " + current.ID,
		tr("Environment prepared") + ": " + tr(yesNo(d.Prepared())) + "  |  config.toml " + tr("present") + ": " + tr(yesNo(d.ConfigOK)),
		"VS Code: " + tr(state(tools.Code)) + " " + tools.Code.Path,
		tr("Codex files") + ": " + tr(state(tools.Extension)) + "  |  " + tr("version") + ": " + v,
		tr("Extension activation unknown. Account isolation unverified."),
		tr("Sign-in status available in VS Code"),
		tr("Effective credential store unknown. New native configs request keyring."),
		tr("Last successful launch request") + ": " + last,
		fmt.Sprintf("%s (%s: %s)\r\n%s", tr("Codex home"), tr("accessible"), tr(yesNo(d.HomeOK)), d.CodexHome),
		fmt.Sprintf("%s (%s: %s)\r\n%s", tr("VS Code user data"), tr("accessible"), tr(yesNo(d.DataOK)), d.UserData),
		fmt.Sprintf("%s (%s: %s)\r\n%s", tr("Shared extensions"), tr("accessible"), tr(yesNo(d.ExtensionsOK)), d.Extensions),
	}
	return strings.Join(lines, "\r\n")
}

// CF_UNICODETEXT transfers ownership of movable memory only on success.
func copyText(text string) error {
	buf, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	fail := errors.New("Cannot copy the summary. Try again.")
	kernel := syscall.NewLazyDLL("kernel32.dll")
	size := uintptr(len(buf)) * 2
	h, _, _ := kernel.NewProc("GlobalAlloc").Call(2, size)
	if h == 0 {
		return fail
	}
	defer func() {
		if h != 0 {
			kernel.NewProc("GlobalFree").Call(h)
		}
	}()
	dst, _, _ := kernel.NewProc("GlobalLock").Call(h)
	if dst == 0 {
		return fail
	}
	moveMemory.Call(dst, uintptr(unsafe.Pointer(&buf[0])), size)
	kernel.NewProc("GlobalUnlock").Call(h)
	if ok, _, _ := user32.NewProc("OpenClipboard").Call(window); ok == 0 {
		return fail
	}
	defer user32.NewProc("CloseClipboard").Call()
	if ok, _, _ := user32.NewProc("EmptyClipboard").Call(); ok == 0 {
		return fail
	}
	if ok, _, _ := user32.NewProc("SetClipboardData").Call(13, h); ok == 0 {
		return fail
	}
	h = 0
	return nil
}
