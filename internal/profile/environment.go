package profile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Environment struct{ Root, CodexHome, UserData, Extensions string }

// ChildEnv returns a new slice suitable for exec.Cmd.Env.
func (e Environment) ChildEnv(base []string) []string {
	env := make([]string, 0, len(base)+1)
	for _, v := range base {
		key, _, _ := strings.Cut(v, "=")
		key = strings.ToUpper(key)
		if strings.HasPrefix(key, "CODEX_") || strings.HasPrefix(key, "OPENAI_") || strings.HasPrefix(key, "AZURE_OPENAI_") || strings.HasPrefix(key, "CHATGPT_") {
			continue
		}
		env = append(env, v)
	}
	return append(env, "CODEX_HOME="+e.CodexHome)
}

func (s *Store) legacyPaths(n string) Environment {
	return Environment{CodexHome: filepath.Join(s.user, ".codex-account"+n), UserData: filepath.Join(s.roaming, "Code", "CodexAccount"+n), Extensions: filepath.Join(s.user, ".vscode", "extensions")}
}

func (s *Store) Resolve(id string) (Environment, error) {
	p, err := s.Get(id)
	if err != nil {
		return Environment{}, err
	}
	return s.EnvironmentFor(p), nil
}
func (s *Store) EnvironmentFor(p Profile) Environment {
	id := p.ID
	if p.Type == "legacy" {
		return s.legacyPaths(p.LegacyNumber)
	}
	root := filepath.Join(s.local, "CodexSwitch", "Profiles", id)
	return Environment{root, filepath.Join(root, "codex-home"), filepath.Join(root, "vscode-data"), filepath.Join(s.user, ".vscode", "extensions")}
}

func directory(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

// Prepare is lazy so browsing profiles never writes to account directories.
func (s *Store) Prepare(id string) (Environment, error) {
	e, err := s.Resolve(id)
	if err != nil {
		return Environment{}, err
	}
	if e.Root == "" {
		if !directory(e.CodexHome) || !directory(e.UserData) {
			return Environment{}, errors.New("legacy folders unavailable; reconnect the original folders")
		}
		return e, nil
	}
	for _, dir := range []string{filepath.Join(s.local, "CodexSwitch"), filepath.Dir(e.Root), e.Root, e.CodexHome, e.UserData} {
		if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return Environment{}, err
		}
		if !directory(dir) {
			return Environment{}, errors.New("profile directory unavailable or redirected")
		}
	}
	path := filepath.Join(e.CodexHome, "config.toml")
	if !missing(path) {
		if info, x := os.Lstat(path); x == nil && info.Mode().IsRegular() {
			return e, nil
		}
		return Environment{}, errors.New("invalid profile configuration file")
	}
	file, err := os.CreateTemp(e.CodexHome, "config-*.tmp")
	if err != nil {
		return Environment{}, err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString("cli_auth_credentials_store = \"keyring\"\n")
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return Environment{}, err
	}
	if closeErr != nil {
		return Environment{}, closeErr
	}
	return e, installConfig(file.Name(), path)
}

type Candidate struct {
	Number string
	Environment
	HasHome, HasUserData, Imported bool
}

func (s *Store) Discover() ([]Candidate, error) {
	ps, err := s.List()
	if err != nil {
		return nil, err
	}
	imported := map[string]bool{}
	for _, p := range ps {
		imported[p.LegacyNumber] = true
	}
	numbers := map[string]bool{}
	for base, prefix := range map[string]string{s.user: ".codex-account", filepath.Join(s.roaming, "Code"): "CodexAccount"} {
		entries, err := os.ReadDir(base)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("cannot preview legacy folders: %w", err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if !entry.IsDir() || len(name) <= len(prefix) || !strings.EqualFold(name[:len(prefix)], prefix) {
				continue
			}
			if n := name[len(prefix):]; numberPattern.MatchString(n) {
				numbers[n] = true
			}
		}
	}
	var out []Candidate
	for n := range numbers {
		e := s.legacyPaths(n)
		out = append(out, Candidate{n, e, directory(e.CodexHome), directory(e.UserData), imported[n]})
	}
	slices.SortFunc(out, func(a, b Candidate) int {
		if len(a.Number) != len(b.Number) {
			return len(a.Number) - len(b.Number)
		}
		return strings.Compare(a.Number, b.Number)
	})
	return out, nil
}

func (s *Store) Import(number, name string) (Profile, error) {
	if !numberPattern.MatchString(number) {
		return Profile{}, errors.New("invalid legacy account number")
	}
	e := s.legacyPaths(number)
	if !directory(e.CodexHome) || !directory(e.UserData) {
		return Profile{}, errors.New("select a legacy account with both folders available")
	}
	p := fresh(Preferences{Name: name})
	p.Type = "legacy"
	p.LegacyNumber = number
	err := s.change(func(ps *[]Profile) error { *ps = append(*ps, p); return nil })
	if err != nil {
		return Profile{}, err
	}
	return p, nil
}
