package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

type Store struct{ data, local, user, roaming string }
type catalog struct {
	Library  *Library  `json:"library,omitempty"`
	Version  int       `json:"version"`
	Profiles []Profile `json:"profiles"`
}

var ErrVersion = errors.New("unsupported schema version; use a compatible CodexSwitch build")

// MoveFile without REPLACE_EXISTING preserves a competing writer's config.
func installConfig(tmp, path string) error {
	from, err := syscall.UTF16PtrFromString(tmp)
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	err = syscall.MoveFile(from, to)
	if errors.Is(err, os.ErrExist) {
		if info, x := os.Lstat(path); x == nil && info.Mode().IsRegular() {
			return nil
		}
	}
	return err
}

func Open() (*Store, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return OpenAt(filepath.Dir(exe))
}

// OpenAt accepts an explicit portable directory for isolated integration tests.
func OpenAt(dir string) (*Store, error) {
	return open(dir, os.Getenv("LOCALAPPDATA"), os.Getenv("USERPROFILE"), os.Getenv("APPDATA"))
}

func open(dir, local, user, roaming string) (*Store, error) {
	for _, path := range []string{dir, local, user, roaming} {
		if !filepath.IsAbs(path) {
			return nil, errors.New("a required Windows folder is unavailable")
		}
	}
	s := &Store{filepath.Join(dir, "Data"), local, user, roaming}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return nil, errors.New("portable application folder unavailable")
	}
	for _, dir := range []string{s.data, filepath.Join(s.data, "Backups")} {
		if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("cannot create portable data folder: %w", err)
		}
		if !directory(dir) {
			return nil, errors.New("portable data directory unavailable or redirected")
		}
	}
	err := s.locked(func() error {
		// Only initialize a new store. A missing catalog after setup needs explicit recovery.
		path := s.path("profiles.json")
		if missing(path) && missing(s.path("settings.json")) && missing(s.backup("profiles.json")) && missing(s.backup("settings.json")) {
			if err := atomicWrite(path, catalog{Version: 1, Profiles: []Profile{}}); err != nil {
				return err
			}
		}
		if missing(s.path("settings.json")) && missing(s.backup("settings.json")) && missing(s.backup("profiles.json")) {
			var c catalog
			if err := read(path, &c); err != nil {
				return err
			}
			if len(c.Profiles) != 0 {
				return errors.New("settings missing for existing profiles")
			}
			if err := atomicWrite(s.path("settings.json"), settings{Version: 1}); err != nil {
				return err
			}
		}
		if missing(s.backup("settings.json")) {
			var cfg settings
			if err := read(s.path("settings.json"), &cfg); err != nil {
				return err
			}
			return atomicWrite(s.backup("settings.json"), cfg)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

func missing(path string) bool             { _, err := os.Lstat(path); return errors.Is(err, os.ErrNotExist) }
func (s *Store) path(name string) string   { return filepath.Join(s.data, name) }
func (s *Store) backup(name string) string { return filepath.Join(s.data, "Backups", name) }

var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

func (s *Store) locked(f func() error) error {
	file, err := os.OpenFile(s.path("store.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("portable data unavailable or read-only: %w", err)
	}
	defer file.Close() // Windows releases the byte-range lock even after a crash.
	var offset syscall.Overlapped
	if ok, _, e := lockFileEx.Call(file.Fd(), 2, 0, 1, 0, uintptr(unsafe.Pointer(&offset))); ok == 0 {
		return fmt.Errorf("cannot lock portable data: %w", e)
	}
	if err := s.rollbackPending(); err != nil {
		return err
	}
	return f()
}

func read(path string, dst any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", filepath.Base(path), err)
	}
	var head struct{ Version int }
	if !utf8.Valid(b) || json.Unmarshal(b, &head) != nil || head.Version == 0 {
		return fmt.Errorf("damaged %s; check the backup", filepath.Base(path))
	}
	if head.Version != 1 {
		return ErrVersion
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("invalid fields in %s", filepath.Base(path))
	}
	if cfg, ok := dst.(*settings); ok {
		return cfg.Validate()
	}
	if c, ok := dst.(*catalog); ok {
		if c.Profiles == nil {
			return errors.New("missing profiles array")
		}
		if err := validate(c.Profiles); err != nil {
			return err
		}
		if c.Library != nil {
			return c.validateLibrary()
		}
	}
	return nil
}

// The caller holds store.lock. A stale staging file is never treated as committed.
func atomicWrite(path string, value any) error {
	tmp := path + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	err = json.NewEncoder(file).Encode(value)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("cannot save portable data: %w", err)
	}
	// On Windows Go uses MoveFileEx with MOVEFILE_REPLACE_EXISTING.
	return os.Rename(tmp, path)
}

func (s *Store) load() (catalog, error) {
	var c catalog
	if err := read(s.path("settings.json"), &settings{}); err != nil {
		return c, err
	}
	err := read(s.path("profiles.json"), &c)
	if err == nil && c.Library == nil {
		c.migrate()
	}
	return c, err
}

func (s *Store) KeepOpen() (bool, error) {
	var cfg settings
	err := s.locked(func() error { return read(s.path("settings.json"), &cfg) })
	return cfg.KeepOpen, err
}

func (s *Store) SetKeepOpen(on bool) error {
	return s.updateSettings(func(cfg *settings) { cfg.KeepOpen = on })
}

func (s *Store) Theme() (string, error) {
	var cfg settings
	err := s.locked(func() error { return read(s.path("settings.json"), &cfg) })
	if cfg.Theme == "" {
		cfg.Theme = "system"
	}
	return cfg.Theme, err
}
func (s *Store) SetTheme(theme string) error {
	if theme != "light" && theme != "dark" && theme != "system" {
		return errors.New("unknown theme")
	}
	return s.updateSettings(func(cfg *settings) { cfg.Theme = theme })
}
func (s *Store) updateSettings(edit func(*settings)) error {
	return s.locked(func() error {
		var cfg settings
		path := s.path("settings.json")
		if err := read(path, &cfg); err != nil {
			return err
		}
		if err := atomicWrite(s.backup("settings.json"), cfg); err != nil {
			return err
		}
		edit(&cfg)
		if err := cfg.Validate(); err != nil {
			return err
		}
		return atomicWrite(path, cfg)
	})
}

func (s *Store) List() ([]Profile, error) {
	var c catalog
	err := s.locked(func() error {
		var err error
		c, err = s.load()
		return err
	})
	if err != nil {
		return nil, err
	}
	return c.Profiles, nil
}

func (s *Store) change(f func(*[]Profile) error) error {
	return s.transaction(func(c *catalog) error { return f(&c.Profiles) })
}

func (s *Store) transaction(f func(*catalog) error) error {
	return s.locked(func() error {
		c, err := s.load()
		if err != nil {
			return err
		}
		old, err := json.Marshal(c)
		if err != nil {
			return err
		}
		if err = f(&c); err != nil {
			return err
		}
		if err = validate(c.Profiles); err != nil {
			return err
		}
		c.syncDefaults()
		if err = c.validateLibrary(); err != nil {
			return err
		}
		if err = atomicWrite(s.backup("profiles.json"), json.RawMessage(old)); err != nil {
			return err
		}
		return atomicWrite(s.path("profiles.json"), c)
	})
}

// Recover restores only damaged or missing files after explicit confirmation.
// Retain unreadable metadata locally for manual repair.
func (s *Store) Recover() error {
	return s.locked(func() error {
		for _, name := range []string{"settings.json", "profiles.json"} {
			var dst any = &catalog{}
			if name == "settings.json" {
				dst = &settings{}
			}
			path := s.path(name)
			err := read(path, dst)
			if err == nil {
				continue
			}
			if errors.Is(err, ErrVersion) || errors.Is(err, os.ErrPermission) {
				return err
			}
			dst = &catalog{}
			if name == "settings.json" {
				dst = &settings{}
			}
			if err = read(s.backup(name), dst); err != nil {
				return fmt.Errorf("backup unavailable: %w", err)
			}
			if !missing(path) {
				raw, e := os.ReadFile(path)
				if e != nil {
					return e
				}
				file, e := os.CreateTemp(s.data, name+".damaged-*")
				if e != nil {
					return e
				}
				_, e = file.Write(raw)
				if e == nil {
					e = file.Sync()
				}
				closeErr := file.Close()
				if e != nil {
					return e
				}
				if closeErr != nil {
					return closeErr
				}
			}
			if err = atomicWrite(path, dst); err != nil {
				return err
			}
		}
		return nil
	})
}
