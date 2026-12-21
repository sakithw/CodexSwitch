package profile

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
)

// Only publish a new file. Never parse or rewrite existing JSONC.
func (s *Store) CustomizeEditor(id string, title, color bool) error {
	p, err := s.Get(id)
	if err != nil {
		return err
	}
	if p.Type != "native" || !title && !color {
		return errors.New("select a native profile and a customization")
	}
	if title && regexp.MustCompile(`[$\r\n{}]`).MatchString(p.Name) {
		return errors.New("profile name contains title variables")
	}
	e, err := s.Prepare(id)
	if err != nil {
		return err
	}
	dir := filepath.Join(e.UserData, "User")
	if err = os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	if !directory(dir) {
		return errors.New("editor folder unavailable or redirected")
	}
	path := filepath.Join(dir, "settings.json")
	if !missing(path) {
		return errors.New("existing VS Code settings preserved. Edit them in VS Code to keep comments and unrelated keys")
	}
	values := map[string]any{}
	if title {
		values["window.title"] = p.Name + "  ·  " + "$" + "{activeEditorShort} — $" + "{rootName}"
	}
	if color {
		values["workbench.colorCustomizations"] = map[string]string{"titleBar.activeBackground": p.Color}
	}
	f, err := os.CreateTemp(dir, "settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(values)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	from, err := syscall.UTF16PtrFromString(f.Name())
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return syscall.MoveFile(from, to)
}
