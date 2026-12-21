package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	stageName = ".CodexSwitch-update"
	helper    = "CodexSwitch.helper.exe"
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

type ticket struct {
	From, To, Digest string
	Proof            Proof
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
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
	return recoverStage(root(), Version, trusted())
}
func recoverStage(dir, current string, k ed25519.PublicKey) string {
	d := filepath.Join(dir, stageName)
	if _, e := os.Lstat(d); os.IsNotExist(e) {
		return ""
	}
	if !safeDir(d) {
		return ErrRecovery.Error()
	}
	raw, e := readFile(filepath.Join(d, receipt))
	var t ticket
	if e != nil || len(raw) > 16384 || json.Unmarshal(raw, &t) != nil {
		return ErrRecovery.Error()
	}
	var m Manifest
	if !newer(t.To, t.From) || json.Unmarshal(t.Proof.Manifest, &m) != nil || t.Proof.verifyMetadata(k, t.To, m.Size) != nil {
		return ErrRecovery.Error()
	}
	b, e := readFile(filepath.Join(dir, File))
	if e != nil {
		return ErrRecovery.Error()
	}
	msg := "Update completed"
	if current == t.From && digest(b) == t.Digest {
		msg = "Rollback completed"
	} else if current != t.To || t.Proof.Verify(k, current, b) != nil {
		return ErrRecovery.Error()
	}
	// Never execute a leftover backup or take paths from the receipt.
	for _, name := range []string{helper, previous, next} {
		path := filepath.Join(d, name)
		if _, e := os.Lstat(path); os.IsNotExist(e) {
			continue
		}
		x, e := readFile(path)
		if e != nil {
			return ErrRecovery.Error()
		}
		if name == next {
			if t.Proof.Verify(k, t.To, x) != nil {
				return ErrRecovery.Error()
			}
		} else if digest(x) != t.Digest {
			return ErrRecovery.Error()
		}
	}
	if !cleanup(d) {
		return ErrRecovery.Error()
	}
	return msg
}
func cleanup(d string) bool {
	if !safeDir(d) {
		return false
	}
	for _, name := range []string{helper, previous, next, receipt} {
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
func Download(ctx context.Context, r Release, progress Progress) ([]byte, error) {
	if !CanInstall() {
		return nil, ErrConfig
	}
	s, err := Preferences(nil)
	if err != nil {
		return nil, err
	}
	if !s.due(time.Now().Unix(), true) {
		return nil, ErrLimit
	}
	if !space(root(), uint64(r.Size+2*MaxSize+1<<20)) {
		return nil, ErrStorage
	}
	ctx, stop := context.WithTimeout(ctx, 3*time.Minute)
	defer stop()
	b, e := download(ctx, request, r, trusted(), Version, progress)
	var l limitError
	if errors.As(e, &l) {
		_, _ = Preferences(func(s *State) { s.Retry = time.Now().Unix() + l.seconds })
	}
	if ctx.Err() == context.DeadlineExceeded {
		return nil, ErrOffline
	}
	return b, e
}

// Install starts only a byte-identical copy of the running launcher.
// The parent retains the exclusive lease through exit. No path is passed via argv.
func Install(r Release, b []byte) error {
	exe, e := os.Executable()
	if e != nil || !strings.EqualFold(filepath.Base(exe), File) || !CanInstall() || lease == nil {
		return ErrConfig
	}
	dir := root()
	if !newer(r.Version, Version) || r.Proof.Verify(trusted(), r.Version, b) != nil {
		return ErrVerify
	}
	Close()
	lease, e = acquire(dir, true)
	if e != nil {
		lease, _ = acquire(dir, false)
		return e
	}
	started := false
	defer func() {
		if !started {
			Close()
			lease, _ = acquire(dir, false)
		}
	}()
	d := filepath.Join(dir, stageName)
	if os.Mkdir(d, 0700) != nil {
		return ErrStorage
	}
	defer func() {
		if !started {
			cleanup(d)
		}
	}()
	old, err := readFile(exe)
	if err != nil {
		return ErrStorage
	}
	t := ticket{Version, r.Version, digest(old), r.Proof}
	raw, _ := json.Marshal(t)
	h := filepath.Join(d, helper)
	if put(filepath.Join(d, receipt), raw) != nil || put(filepath.Join(d, next), b) != nil || put(h, old) != nil {
		return ErrStorage
	}
	held, e := pin(h)
	if e != nil {
		return ErrStorage
	}
	defer held.Close()
	if !identical(h, old) {
		return ErrVerify
	}
	cmd := exec.Command(h, "--apply-update")
	cmd.Dir = dir
	reader, writer, err := os.Pipe()
	if err != nil {
		return ErrStorage
	}
	defer reader.Close()
	_, err = writer.Write([]byte(digest(raw)))
	writer.Close()
	if err != nil {
		return ErrStorage
	}
	cmd.Stdin = reader
	if cmd.Start() != nil {
		return ErrFailed
	}
	started = true
	go cmd.Wait()
	return nil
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
func Helper() bool {
	if len(os.Args) < 2 || os.Args[1] != "--apply-update" {
		return false
	}
	exe, _ := os.Executable()
	if len(os.Args) != 2 || filepath.Base(exe) != helper || filepath.Base(root()) != stageName || !CanInstall() || !pipe(os.Stdin) {
		return true
	}
	token, _ := io.ReadAll(io.LimitReader(os.Stdin, 65))
	dir := filepath.Dir(root())
	var lock *os.File
	if !retry(func() error { var e error; lock, e = acquire(dir, true); return e }) {
		return true
	}
	defer lock.Close()
	err := replace(dir, Version, trusted(), string(token), lock, 25*time.Second)
	if err != nil && err.Error() != "Rollback completed" {
		msg := err.Error()
		syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(msg))), uintptr(unsafe.Pointer(wide("CodexSwitch"))), 0x30)
	}
	return true
}
func move(from, to string) error {
	r, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(wide(from))), uintptr(unsafe.Pointer(wide(to))), 9)
	if r == 0 {
		return e
	}
	return nil
}
func replace(dir, current string, k ed25519.PublicKey, token string, lock *os.File, timeout time.Duration) error {
	d := filepath.Join(dir, stageName)
	target := filepath.Join(dir, File)
	src, backup := filepath.Join(d, next), filepath.Join(d, previous)
	if !safeDir(d) || !safeDir(dir) {
		return ErrStorage
	}
	raw, e := readFile(filepath.Join(d, receipt))
	var t ticket
	if e != nil || len(raw) > 16384 || digest(raw) != token || json.Unmarshal(raw, &t) != nil || t.From != current || !newer(t.To, current) {
		return ErrVerify
	}
	old, e := readFile(target)
	if e != nil || digest(old) != t.Digest || !identical(filepath.Join(d, helper), old) {
		return ErrVerify
	}
	b, e := readFile(src)
	if e != nil || t.Proof.Verify(k, t.To, b) != nil {
		return ErrVerify
	}
	if put(backup, old) != nil || !identical(backup, old) {
		return ErrStorage
	}
	if !retry(func() error { return move(src, target) }) {
		return ErrFailed
	}
	if boot(target, t, timeout, k, lock) {
		return nil
	}
	if !identical(backup, old) || !retry(func() error { return move(backup, target) }) {
		return ErrRecovery
	}
	held, e := pin(target)
	if e != nil {
		return ErrRecovery
	}
	defer held.Close()
	if !identical(target, old) {
		return ErrRecovery
	}
	lock.Close()
	if exec.Command(target).Start() != nil {
		return ErrRecovery
	}
	return errors.New("Rollback completed")
}
func boot(target string, t ticket, timeout time.Duration, k ed25519.PublicKey, lock *os.File) bool {
	held, e := pin(target)
	if e != nil {
		return false
	}
	defer held.Close()
	b, e := readFile(target)
	if e != nil || t.Proof.Verify(k, t.To, b) != nil {
		return false
	}
	cmd := exec.Command(target, probe)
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
		buf := make([]byte, len(t.To)+1)
		_, e := io.ReadFull(out, buf)
		ready <- e == nil && string(buf) == t.To+"\n"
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
