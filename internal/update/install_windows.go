package update

import (
	"codexswitch/internal/system"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const (
	stageName = ".CodexSwitch-update"
	previous  = "previous.exe"
	next      = "verified.new"
	receipt   = "transaction.json"
	probe     = "--update-probe"
)

var (
	lease     *os.File
	probing   bool
	ErrFailed = errors.New("Update failed. The original application was kept.")
)

type ticket struct{ Name, Old, New string }

var ErrRestored = errors.New("Update failed. Previous version restored.")

func digest(b []byte) string { return fmt.Sprintf("%x", system.SHA256(b)) }
func acquire(dir string, exclusive bool) (*os.File, error) {
	data := filepath.Join(dir, "Data")
	if !safeDir(data) {
		return nil, ErrStorage
	}
	return lockFile(filepath.Join(data, "launcher.lock"), exclusive, false)
}
func Close() {
	if lease != nil {
		lease.Close()
		lease = nil
	}
}
func IsProbe() bool { return probing }
func Begin() error {
	probing = len(os.Args) == 2 && os.Args[1] == probe
	if probing {
		if !pipe(os.Stdin) || !pipe(os.Stdout) {
			return ErrFailed
		}
		os.Args = os.Args[:1]
		return nil
	}
	dir := root()
	if !safeDir(filepath.Join(dir, "Data")) {
		if os.Mkdir(filepath.Join(dir, "Data"), 0700) != nil {
			return ErrStorage
		}
	}
	var err error
	lease, err = acquire(dir, false)
	return err
}
func pipe(f *os.File) bool {
	t, e := syscall.GetFileType(syscall.Handle(f.Fd()))
	return e == nil && t == syscall.FILE_TYPE_PIPE
}

// Called on the UI thread only after the real window and validated catalog are ready.
func Ready() string {
	if probing {
		if _, e := fmt.Fprintln(os.Stdout, Version); e != nil {
			os.Exit(2)
		}
		var ack [1]byte
		if _, e := io.ReadFull(os.Stdin, ack[:]); e != nil || ack[0] != 1 {
			os.Exit(2)
		}
		probing = false
		var e error
		lease, e = acquire(root(), false)
		if e != nil {
			os.Exit(2)
		}
	}
	exe, _ := os.Executable()
	return recoverStage(exe)
}
func recoverStage(exe string) string {
	d := filepath.Join(filepath.Dir(exe), stageName)
	if _, e := os.Lstat(d); os.IsNotExist(e) {
		return ""
	}
	if !plain(d) {
		return ErrRecovery.Error()
	}
	raw, e := readFile(filepath.Join(d, receipt))
	var t ticket
	if e != nil || json.Unmarshal(raw, &t) != nil || t.Name != filepath.Base(exe) {
		return ErrRecovery.Error()
	}
	b, e := readFile(exe)
	if e != nil {
		return ErrRecovery.Error()
	}
	msg := "Update completed"
	if digest(b) == t.Old {
		msg = "Rollback completed"
	} else if digest(b) != t.New {
		return ErrRecovery.Error()
	}
	for name, hash := range map[string]string{previous: t.Old, next: t.New} {
		file := filepath.Join(d, name)
		if _, e := os.Lstat(file); os.IsNotExist(e) {
			continue
		}
		if b, e := readFile(file); e != nil || digest(b) != hash {
			return ErrRecovery.Error()
		}
	}
	if !cleanup(d) {
		return ErrRecovery.Error()
	}
	return msg
}
func cleanup(d string) bool {
	if !plain(d) {
		return false
	}
	for _, name := range []string{previous, next, receipt} {
		path := filepath.Join(d, name)
		if _, e := os.Lstat(path); os.IsNotExist(e) {
			continue
		}
		if !isRegular(path) {
			return false
		}
		if !retry(func() error { return os.Remove(path) }) {
			return false
		}
	}
	return os.Remove(d) == nil
}
func retry(fn func() error) bool {
	for i := 0; i < 20; i++ {
		if fn() == nil {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}
func pin(path string) (*os.File, error) {
	if !isRegular(path) {
		return nil, ErrStorage
	}
	h, e := syscall.CreateFile(wide(path), syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(h), path), nil
}
func move(from, to string) error {
	r, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(wide(from))), uintptr(unsafe.Pointer(wide(to))), 9)
	if r == 0 {
		return e
	}
	return nil
}
func launcher(path string, args ...string) *exec.Cmd {
	cmd := exec.Command(path, args...)
	cmd.Dir = filepath.Dir(path)
	return cmd
}

// CopyFileW preserves Windows file streams where supported. Never overwrite a staged file.
func copyChecked(src, dst, hash string) error {
	ok, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("CopyFileW").Call(uintptr(unsafe.Pointer(wide(src))), uintptr(unsafe.Pointer(wide(dst))), 1)
	if ok == 0 {
		return ErrStorage
	}
	f, e := os.OpenFile(dst, os.O_WRONLY, 0)
	if e != nil {
		return ErrStorage
	}
	e = f.Sync()
	f.Close()
	if e != nil {
		return ErrStorage
	}
	if b, e := readFile(dst); e != nil || digest(b) != hash {
		return ErrFailed
	}
	return nil
}

// Called only after the user confirms the exact displayed destination.
func Replace(c Instance, closePeers func(string), progress func(string)) error {
	src, e := os.Executable()
	if e != nil || !c.Eligible() || !plain(filepath.Dir(src)) || !isRegular(src) || product(src) != Version {
		return ErrIdentity
	}
	target := c.Path
	dir := filepath.Dir(target)
	if actual, e := Inspect(target); e != nil || actual != c {
		return ErrIdentity
	}
	a, e := os.Stat(src)
	b, err := os.Stat(target)
	if e != nil || err != nil || os.SameFile(a, b) {
		return ErrIdentity
	}
	if !space(dir, uint64(a.Size()+b.Size()+1<<20)) {
		return ErrStorage
	}
	d := filepath.Join(dir, stageName)
	if _, err := os.Lstat(d); !os.IsNotExist(err) {
		return ErrRecovery
	}
	tmp, e := os.CreateTemp(dir, ".CodexSwitch-*.tmp")
	if e != nil {
		return ErrStorage
	}
	tmp.Close()
	if os.Remove(tmp.Name()) != nil {
		return ErrStorage
	}
	progress("Waiting for CodexSwitch to close")
	closePeers(target)
	var lock *os.File
	if !retry(func() error { lock, e = acquire(dir, true); return e }) {
		return ErrBusy
	}
	defer lock.Close()
	if !plain(dir) || os.Mkdir(d, 0700) != nil {
		return ErrStorage
	}
	keep := false
	defer func() {
		if !keep {
			cleanup(d)
		}
	}()
	if !plain(d) {
		return ErrStorage
	}
	if actual, e := Inspect(target); e != nil || actual != c {
		return ErrIdentity
	}
	old, e := readFile(target)
	if e != nil || digest(old) != c.hash {
		return ErrIdentity
	}
	fresh, e := readFile(src)
	if e != nil {
		return ErrStorage
	}
	t := ticket{filepath.Base(target), digest(old), digest(fresh)}
	raw, _ := json.Marshal(t)
	if put(filepath.Join(d, receipt), raw) != nil {
		return ErrStorage
	}
	backup, staged := filepath.Join(d, previous), filepath.Join(d, next)
	progress("Creating backup")
	if e := copyChecked(target, backup, t.Old); e != nil {
		return e
	}
	if e := copyChecked(src, staged, t.New); e != nil {
		return e
	}
	progress("Replacing application")
	if !plain(d) || !identical(target, old) || !identical(staged, fresh) || !identical(backup, old) {
		return ErrIdentity
	}
	if !retry(func() error { return move(staged, target) }) {
		if !plain(d) || !identical(target, old) {
			keep = true
			return ErrRecovery
		}
		return ErrFailed
	}
	keep = true
	progress("Starting updated application")
	if boot(target, fresh, lock, 25*time.Second) {
		return nil
	}
	progress("Restoring previous version")
	if !plain(d) || !identical(target, fresh) || !identical(backup, old) || !retry(func() error { return move(backup, target) }) || !identical(target, old) {
		return ErrRecovery
	}
	keep = false
	return ErrRestored
}
func boot(target string, fresh []byte, lock *os.File, timeout time.Duration) bool {
	held, e := pin(target)
	if e != nil {
		return false
	}
	defer held.Close()
	b, e := readFile(target)
	if e != nil || digest(b) != digest(fresh) {
		return false
	}
	cmd := launcher(target, probe)
	out, e := cmd.StdoutPipe()
	if e != nil {
		return false
	}
	defer out.Close()
	in, e := cmd.StdinPipe()
	if e != nil {
		return false
	}
	defer in.Close()
	if cmd.Start() != nil {
		return false
	}
	ready := make(chan bool, 1)
	go func() {
		buf := make([]byte, len(Version)+1)
		_, e := io.ReadFull(out, buf)
		ready <- e == nil && string(buf) == Version+"\n"
	}()
	select {
	case ok := <-ready:
		if ok {
			lock.Close()
			if _, e := in.Write([]byte{1}); e == nil {
				cmd.Process.Release()
				return true
			}
		}
	case <-time.After(timeout):
	}
	// Only the uninitialized process started above can be terminated.
	cmd.Process.Kill()
	cmd.Wait()
	return false
}
