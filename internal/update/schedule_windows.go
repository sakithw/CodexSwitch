package update

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

type State struct {
	Disabled                        bool
	Attempt, Success, Retry, Later  int64
	Latest, Skipped, Remind, Status string
	Cached                          string `json:",omitempty"`
}

func (s State) Offer() (Release, bool) {
	var r Release
	if json.Unmarshal([]byte(s.Cached), &r) != nil || r.Version != s.Latest || !newer(r.Version, Version) || r.Proof.verifyMetadata(trusted(), r.Version, r.Size) != nil {
		return Release{}, false
	}
	return r, true
}
func (s State) Notify(v string, now int64) bool {
	return newer(v, Version) && v != s.Skipped && (v != s.Remind || now >= s.Later || s.Later-now > 86400)
}
func (s State) due(now int64, manual bool) bool {
	if s.Retry > now && s.Retry-now <= 86400 {
		return false
	}
	return manual || !s.Disabled && (s.Attempt == 0 || now-s.Attempt >= 86400 || s.Attempt-now > 86400)
}

func root() string { p, _ := os.Executable(); return filepath.Dir(p) }
func lockFile(file string, exclusive, wait bool) (*os.File, error) {
	f, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, ErrStorage
	}
	var flag uintptr
	if exclusive {
		flag |= 2
	}
	if !wait {
		flag |= 1
	}
	var off syscall.Overlapped
	ok, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx").Call(f.Fd(), flag, 0, 1, 0, uintptr(unsafe.Pointer(&off)))
	if ok == 0 {
		f.Close()
		return nil, ErrBusy
	}
	return f, nil
}
func persist(dir string, edit func(*State)) (State, error) {
	var s State
	lock, err := lockFile(filepath.Join(dir, "updates.lock"), true, true)
	if err != nil {
		return s, err
	}
	defer lock.Close()
	path := filepath.Join(dir, "updates.json")
	raw, err := os.ReadFile(path)
	if !os.IsNotExist(err) {
		if err != nil || len(raw) > 16384 || json.Unmarshal(raw, &s) != nil {
			return State{Disabled: true}, ErrStorage
		}
	}
	if edit == nil {
		return s, nil
	}
	before := s
	edit(&s)
	if before == s {
		return s, nil
	}
	b, _ := json.Marshal(s)
	tmp, e := os.CreateTemp(dir, "updates-*.tmp")
	if e != nil {
		return before, ErrStorage
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Sync()
	}
	if e = tmp.Close(); err != nil || e != nil || os.Rename(tmp.Name(), path) != nil {
		return before, ErrStorage
	}
	return s, nil
}
func Preferences(edit func(*State)) (State, error) {
	return persist(filepath.Join(root(), "Data"), edit)
}
func Check(ctx context.Context, manual bool) (State, Release, error) {
	return check(ctx, filepath.Join(root(), "Data"), manual, func(ctx context.Context) (Release, error) { return discover(ctx, request, trusted(), Version) })
}
func check(ctx context.Context, dir string, manual bool, lookup func(context.Context) (Release, error)) (State, Release, error) {
	var r Release
	lock, e := lockFile(filepath.Join(dir, "discovery.lock"), true, false)
	if e != nil {
		s, _ := persist(dir, nil)
		return s, r, e
	}
	defer lock.Close()
	now := time.Now().Unix()
	reserved := false
	s, e := persist(dir, func(s *State) {
		if s.due(now, manual) {
			reserved = true
			s.Status = ""
			s.Cached = ""
			s.Attempt = now
			s.Retry = 0
		}
	})
	if e != nil {
		return s, r, e
	}
	if !reserved {
		if manual {
			return s, r, ErrLimit
		}
		return s, r, nil
	}
	ctx, stop := context.WithTimeout(ctx, 30*time.Second)
	defer stop()
	r, e = lookup(ctx)
	if ctx.Err() == context.Canceled {
		e = ErrCancel
	} else if ctx.Err() != nil {
		e = ErrOffline
	}
	s, writeErr := persist(dir, func(s *State) {
		if e != nil {
			s.Status = e.Error()
			var l limitError
			if errors.As(e, &l) {
				s.Retry = time.Now().Unix() + l.seconds
			}
			if e == ErrConfig {
				s.Latest = r.Version
			}
			return
		}
		s.Cached = ""
		s.Success = time.Now().Unix()
		s.Latest = r.Version
		s.Status = "Up to date"
		if newer(r.Version, Version) {
			s.Status = "Update available"
			b, _ := json.Marshal(r)
			s.Cached = string(b)
		}
	})
	if writeErr != nil {
		return s, Release{}, writeErr
	}
	return s, r, e
}
func isRegular(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode().IsRegular() && fi.Sys().(*syscall.Win32FileAttributeData).FileAttributes&0x400 == 0
}
func safeDir(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.IsDir() && fi.Sys().(*syscall.Win32FileAttributeData).FileAttributes&0x400 == 0
}
func put(file string, data []byte) error {
	f, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return ErrStorage
	}
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	if x := f.Close(); e != nil || x != nil {
		return ErrStorage
	}
	return nil
}
func space(dir string, need uint64) bool {
	var free uint64
	ok, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(wide(dir))), uintptr(unsafe.Pointer(&free)), 0, 0)
	return ok != 0 && free >= need
}
func readFile(path string) ([]byte, error) {
	if !isRegular(path) {
		return nil, ErrStorage
	}
	f, e := os.Stat(path)
	if e != nil || f.Size() > MaxSize {
		return nil, ErrStorage
	}
	return os.ReadFile(path)
}
func identical(path string, data []byte) bool {
	b, e := readFile(path)
	return e == nil && bytes.Equal(data, b)
}
