package update

import (
	"codexswitch/internal/system"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"
	"unsafe"
)

var (
	ErrStorage  = errors.New("Use a writable folder with enough free space.")
	ErrBusy     = errors.New("Close other CodexSwitch windows and retry.")
	ErrRecovery = errors.New("Recovery required. Keep the previous copy and see the update guide.")
	ErrIdentity = errors.New("Select an existing CodexSwitch executable with its Data folder.")
)

type Instance struct {
	Path, Version string
	hash          string
}
type index struct {
	Application string
	Copies      []Instance
}

func localPath(p string) bool {
	if len(p) < 3 || !filepath.IsAbs(p) || len(filepath.VolumeName(p)) != 2 || filepath.Clean(p) != p || strings.ContainsAny(p[2:], ":\x00") || strings.ContainsFunc(p, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) {
		return false
	}
	for _, part := range strings.Split(p[3:], `\`) {
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
	}
	return true
}
func plain(dir string) bool {
	if !localPath(dir) {
		return false
	}
	drive, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(wide(dir[:3]))))
	if drive != 2 && drive != 3 {
		return false
	}
	for {
		if !safeDir(dir) {
			return false
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return true
		}
		dir = parent
	}
}

func catalog(edit func(*index)) ([]Instance, error) {
	local := os.Getenv("LOCALAPPDATA")
	if !localPath(local) {
		return nil, ErrStorage
	}
	dir := filepath.Join(local, "CodexSwitch")
	file := filepath.Join(dir, "instance.json")
	if edit == nil {
		if _, e := os.Lstat(file); os.IsNotExist(e) {
			return nil, nil
		}
	}
	if os.MkdirAll(dir, 0700) != nil || !plain(dir) {
		return nil, ErrStorage
	}
	lock, e := lockFile(filepath.Join(dir, "instance.lock"), true, true)
	if e != nil {
		return nil, e
	}
	defer lock.Close()
	var idx index
	if _, e := os.Lstat(file); !os.IsNotExist(e) {
		b, e := readFile(file)
		if e != nil || len(b) > 65536 || json.Unmarshal(b, &idx) != nil || idx.Application != "CodexSwitch" || len(idx.Copies) == 0 {
			return nil, ErrStorage
		}
		for _, c := range idx.Copies {
			if !localPath(c.Path) || parse(c.Version) == nil || !strings.EqualFold(filepath.Ext(c.Path), ".exe") {
				return nil, ErrStorage
			}
		}
	}
	if edit != nil {
		before, _ := json.Marshal(idx)
		idx.Application = "CodexSwitch"
		edit(&idx)
		b, _ := json.Marshal(idx)
		if string(before) == string(b) {
			return idx.Copies, nil
		}
		if len(b) > 65536 {
			return nil, ErrStorage
		}
		tmp, e := os.CreateTemp(dir, "instance-*.tmp")
		if e != nil {
			return nil, ErrStorage
		}
		defer os.Remove(tmp.Name())
		_, e = tmp.Write(b)
		if e == nil {
			e = tmp.Sync()
		}
		if tmp.Close() != nil || e != nil || os.Rename(tmp.Name(), file) != nil {
			return nil, ErrStorage
		}
	}
	return idx.Copies, nil
}
func Known() ([]Instance, error) {
	if len(os.Args) == 2 && os.Args[1] == "--open-existing" {
		os.Args = os.Args[:1]
		return nil, nil
	}
	if len(os.Args) == 2 && os.Args[1] == probe {
		return nil, nil
	}
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	return known(exe)
}
func known(exe string) ([]Instance, error) {
	copies, e := catalog(nil)
	for _, c := range copies {
		if strings.EqualFold(c.Path, exe) {
			return nil, nil
		}
	}
	return copies, e
}
func Register() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	return register(Instance{Path: exe, Version: Version})
}
func register(current Instance) error {
	if !localPath(current.Path) || !strings.EqualFold(filepath.Ext(current.Path), ".exe") || parse(current.Version) == nil {
		return ErrIdentity
	}
	_, e := catalog(func(idx *index) {
		for i, c := range idx.Copies {
			if strings.EqualFold(c.Path, current.Path) {
				idx.Copies[i] = current
				return
			}
		}
		idx.Copies = append(idx.Copies, current)
	})
	return e
}

// Read version resources without loading executable code. These identify the
// product format for accidental replacement prevention, not publisher trust.
func product(path string) string {
	dll := system.DLL("version.dll")
	if dll == nil || dll.Load() != nil {
		return ""
	}
	name := wide(path)
	size, _, _ := dll.NewProc("GetFileVersionInfoSizeW").Call(uintptr(unsafe.Pointer(name)), 0)
	if size == 0 || size > 1<<20 {
		return ""
	}
	buf := make([]byte, size)
	ok, _, _ := dll.NewProc("GetFileVersionInfoW").Call(uintptr(unsafe.Pointer(name)), 0, size, uintptr(unsafe.Pointer(&buf[0])))
	if ok == 0 {
		return ""
	}
	field := func(key string) string {
		var ptr *uint16
		var n uint32
		ok, _, _ := dll.NewProc("VerQueryValueW").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(wide(`\StringFileInfo\040904B0\`+key))), uintptr(unsafe.Pointer(&ptr)), uintptr(unsafe.Pointer(&n)))
		if ok == 0 || n < 1 || n > 128 {
			return ""
		}
		return syscall.UTF16ToString(unsafe.Slice(ptr, n))
	}
	v := field("ProductVersion")
	if parse(v) == nil || field("FileVersion") != v || field("ProductName") != "CodexSwitch" || field("OriginalFilename") != File || field("CompanyName") != "Sakith Wijesinghe" {
		return ""
	}
	return v
}
func Inspect(path string) (Instance, error) {
	c := Instance{Path: path}
	dir := filepath.Dir(path)
	if !localPath(path) || !strings.EqualFold(filepath.Ext(path), ".exe") || !plain(dir) || !safeDir(filepath.Join(dir, "Data")) || !isRegular(path) {
		return c, ErrIdentity
	}
	// Reject aliases, unrelated file types and non-AMD64 images before reading resources.
	exe, _ := os.Executable()
	self, e := os.Stat(exe)
	fi, err := os.Stat(path)
	if e != nil || err != nil || os.SameFile(self, fi) || fi.Size() > MaxSize {
		return c, ErrIdentity
	}
	f, e := pin(path)
	if e != nil {
		return c, ErrIdentity
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if e != nil || len(b) < 128 || len(b) > MaxSize || string(b[:2]) != "MZ" {
		return c, ErrIdentity
	}
	n := int(binary.LittleEndian.Uint32(b[60:]))
	if n+26 > len(b) || string(b[n:n+6]) != "PE\x00\x00\x64\x86" || binary.LittleEndian.Uint16(b[n+22:])&0x2002 != 2 || binary.LittleEndian.Uint16(b[n+24:]) != 0x20b {
		return c, ErrIdentity
	}
	c.hash = digest(b)
	c.Version = product(path)
	if c.Version == "" {
		return c, ErrIdentity
	}
	return c, nil
}
func (c Instance) Eligible() bool { return Stable(Version) && newer(Version, c.Version) }
func Open(c Instance) error {
	held, e := pin(c.Path)
	if e != nil {
		return ErrIdentity
	}
	defer held.Close()
	if actual, e := Inspect(c.Path); e != nil || actual != c {
		return ErrIdentity
	}
	cmd := launcher(c.Path, "--open-existing")
	if cmd.Start() != nil {
		return ErrStorage
	}
	return cmd.Process.Release()
}
