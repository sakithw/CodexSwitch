package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Diagnostics only inspects directory handles and config metadata. Never enumerate
// a profile home or read user configuration to infer authentication.
type Diagnostics struct {
	Environment
	HomeOK, DataOK, ExtensionsOK, ConfigOK bool
}

func accessible(path string) bool {
	if !directory(path) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	return f.Close() == nil
}
func (s *Store) Inspect(id string) (Diagnostics, error) {
	e, err := s.Resolve(id)
	if err != nil {
		return Diagnostics{}, err
	}
	d := Diagnostics{Environment: e, HomeOK: accessible(e.CodexHome), DataOK: accessible(e.UserData), ExtensionsOK: accessible(e.Extensions)}
	if d.HomeOK {
		fi, err := os.Lstat(filepath.Join(e.CodexHome, "config.toml"))
		d.ConfigOK = err == nil && fi.Mode().IsRegular()
	}
	return d, nil
}

func (d Diagnostics) Prepared() bool {
	return d.HomeOK && d.DataOK && (d.Root == "" || d.ConfigOK)
}

// Summary accepts only boolean observations. Do not redact a formatted local
// report after the fact: paths, profile fields and manifest text are untrusted.
func (d Diagnostics) Summary(code, extension bool) string {
	var out strings.Builder
	out.WriteString("CodexSwitch | local profile exists\r\n")
	for _, item := range []struct {
		name string
		ok   bool
	}{
		{"Environment prepared", d.Prepared()}, {"Codex directory accessible", d.HomeOK}, {"Editor directory accessible", d.DataOK}, {"Extensions directory accessible", d.ExtensionsOK}, {"Configuration present", d.ConfigOK}, {"VS Code detected", code}, {"Codex files detected", extension},
	} {
		fmt.Fprintf(&out, "%s: %t\r\n", item.name, item.ok)
	}
	out.WriteString("Effective credential store, activation, sign-in and account isolation: unknown")
	return out.String()
}
