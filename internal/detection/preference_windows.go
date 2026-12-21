package detection

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// The user-selected executable never enters the portable metadata or its backups.
func preferenceFile() (string, error) {
	root := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(root) {
		return "", errors.New("local application data unavailable")
	}
	return filepath.Join(root, "CodexSwitch", "editor.json"), nil
}

func SelectedEditor() (string, error) {
	file, err := preferenceFile()
	if err != nil {
		return "", err
	}
	if _, err = os.Lstat(file); os.IsNotExist(err) {
		return "", nil
	}
	var path string
	if !metadata(file, &path) || Stable(path).State != Available {
		return "", errors.New("Saved VS Code location unavailable. Using automatic detection. Choose Locate VS Code to update it.")
	}
	return path, nil
}

func SaveEditor(path string) error {
	file, err := preferenceFile()
	if err != nil {
		return err
	}
	if path == "" {
		err = os.Remove(file)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if Stable(path).State != Available {
		return errors.New("select a standard Stable Code.exe without a portable data directory")
	}
	dir := filepath.Dir(file)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "editor-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(path)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}
