// Package detection inspects installation metadata without running discovered tools.
package detection

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	Available   = "Available"
	Missing     = "Missing"
	Invalid     = "Invalid"
	Unverified  = "Unverified"
	Marketplace = "https://marketplace.visualstudio.com/items?itemName=openai.chatgpt"
)

type Tool struct{ State, Path, CLI, Version string }
type Status struct{ Code, Extension, Git, GH, Codex Tool }

func regular(path string) bool { f, err := os.Stat(path); return err == nil && f.Mode().IsRegular() }

func executable(path string) bool {
	if !filepath.IsAbs(path) || len(filepath.VolumeName(path)) != 2 {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var b [64]byte
	if _, err = f.ReadAt(b[:], 0); err != nil || string(b[:2]) != "MZ" {
		return false
	}
	off := binary.LittleEndian.Uint32(b[60:])
	if _, err = f.ReadAt(b[:], int64(off)); err != nil {
		return false
	}
	return string(b[:4]) == "PE\x00\x00" && binary.LittleEndian.Uint16(b[22:])&0x2002 == 2
}

func metadata(path string, dst any) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return false
	}
	b, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(b, dst) == nil
}

// Stable supports both direct resources and versioned installation directories.
func Stable(path string) Tool {
	bad := Tool{State: Invalid, Path: path}
	if !strings.EqualFold(filepath.Base(path), "Code.exe") || !executable(path) {
		return bad
	}
	dir := filepath.Dir(path)
	if _, err := os.Stat(filepath.Join(dir, "data")); !os.IsNotExist(err) {
		return bad
	}
	dirs := []string{dir}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() && len(e.Name()) == 10 && strings.Trim(e.Name(), "0123456789abcdef") == "" {
			dirs = append(dirs, filepath.Join(dir, e.Name()))
		}
	}
	for _, root := range dirs {
		app := filepath.Join(root, "resources", "app")
		var p struct{ ApplicationName, Quality string }
		if metadata(filepath.Join(app, "product.json"), &p) && p.ApplicationName == "code" && p.Quality == "stable" {
			result := Tool{State: Available, Path: path}
			if cli := filepath.Join(app, "out", "cli.js"); regular(cli) {
				result.CLI = cli
			}
			return result
		}
	}
	return bad
}

func Extension(root string) Tool {
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return Tool{State: Unverified}
	}
	var obsolete map[string]bool
	metadata(filepath.Join(root, ".obsolete"), &obsolete)
	result := Tool{State: Missing}
	for _, entry := range entries {
		if !entry.IsDir() || obsolete[entry.Name()] || !strings.HasPrefix(strings.ToLower(entry.Name()), "openai.chatgpt-") {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		var m struct{ Publisher, Name, Main, Version string }
		if metadata(filepath.Join(dir, "package.json"), &m) && strings.EqualFold(m.Publisher, "openai") && m.Name == "chatgpt" && filepath.IsLocal(m.Main) && regular(filepath.Join(dir, m.Main)) {
			return Tool{State: Available, Path: dir, Version: m.Version}
		}
		result = Tool{State: Invalid}
	}
	return result
}

func appPath(hive syscall.Handle, name string) string {
	key, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\App Paths\` + name)
	var h syscall.Handle
	if syscall.RegOpenKeyEx(hive, key, 0, syscall.KEY_QUERY_VALUE, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	var buf [32768]uint16
	size := uint32(len(buf) * 2)
	var kind uint32
	if syscall.RegQueryValueEx(h, nil, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil || kind != syscall.REG_SZ {
		return ""
	}
	return strings.Trim(syscall.UTF16ToString(buf[:]), "\"")
}

func locate(name string, paths []string) Tool {
	result := Tool{State: Missing}
	cwd, _ := os.Getwd()
	for _, path := range paths {
		if !filepath.IsAbs(path) || len(filepath.VolumeName(path)) != 2 || !strings.EqualFold(filepath.Base(path), name) || strings.EqualFold(filepath.Dir(path), cwd) {
			continue
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue
		}
		if name == "Code.exe" {
			if t := Stable(path); t.State == Available {
				return t
			}
		} else if executable(path) {
			return Tool{State: Available, Path: path}
		}
		result = Tool{State: Invalid, Path: path}
	}
	return result
}

func find(name, sub string) Tool {
	var paths []string
	for _, root := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if root != "" {
			paths = append(paths, filepath.Join(root, sub, name))
		}
	}
	for _, h := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		paths = append(paths, appPath(h, name))
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		if name == "codex.exe" && strings.Contains(strings.ToLower(dir), "openai.chatgpt-") {
			continue
		}
		paths = append(paths, filepath.Join(dir, name))
		if name == "Code.exe" && strings.EqualFold(filepath.Base(dir), "bin") {
			paths = append(paths, filepath.Join(filepath.Dir(dir), name))
		}
	}
	return locate(name, paths)
}
func Scan(selected string) Status {
	var code Tool
	if selected != "" {
		code = Stable(selected)
	} else {
		code = find("Code.exe", "Microsoft VS Code")
	}
	return Status{code, Extension(filepath.Join(os.Getenv("USERPROFILE"), ".vscode", "extensions")), find("git.exe", "Git/cmd"), find("gh.exe", "GitHub CLI"), find("codex.exe", "OpenAI/Codex")}
}
