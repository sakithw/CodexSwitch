package detection

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func TestDiscovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Code.exe")
	paths := []string{".\\Code.exe", path}
	if locate("Code.exe", paths).State != Missing {
		t.Fatal("missing")
	}
	write(t, path, []byte("fake"))
	if locate("Code.exe", paths).State != Invalid {
		t.Fatal("bad executable")
	}
	exe, _ := os.Executable()
	data, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, data)
	if Stable(path).State != Invalid {
		t.Fatal("metadata missing")
	}
	app := filepath.Join(dir, "0123456789", "resources", "app")
	write(t, filepath.Join(app, "product.json"), []byte(`{"applicationName":"code","quality":"stable"}`))
	write(t, filepath.Join(app, "out", "cli.js"), nil)
	if got := locate("Code.exe", paths); got.State != Available || got.CLI == "" {
		t.Fatal(got)
	}
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if err := SaveEditor(path); err != nil {
		t.Fatal(err)
	}
	if got, err := SelectedEditor(); err != nil || got != path {
		t.Fatal("lost manual choice", err)
	}
	if SaveEditor("Code.exe") == nil {
		t.Fatal("accepted relative path")
	}
	t.Chdir(dir)
	if locate("Code.exe", paths).State != Missing {
		t.Fatal("current directory trusted")
	}
	if err := os.Mkdir("data", 0700); err != nil {
		t.Fatal(err)
	}
	if Stable(path).State != Invalid {
		t.Fatal("portable overrides")
	}
	if got, err := SelectedEditor(); err == nil || got != "" {
		t.Fatal("stale choice trusted")
	}
	if err := SaveEditor(""); err != nil {
		t.Fatal(err)
	}
	if got, err := SelectedEditor(); err != nil || got != "" {
		t.Fatal("reset failed")
	}
}
func TestExtension(t *testing.T) {
	root := t.TempDir()
	if Extension(root).State != Missing {
		t.Fatal("missing")
	}
	dir := filepath.Join(root, "openai.chatgpt-1.0.0")
	manifest := filepath.Join(dir, "package.json")
	write(t, manifest, []byte(`{"publisher":"unknown","name":"chatgpt","main":"index.js"}`))
	write(t, filepath.Join(dir, "index.js"), nil)
	if Extension(root).State != Invalid {
		t.Fatal("publisher")
	}
	write(t, manifest, []byte(`{"publisher":"openai","name":"chatgpt","main":"index.js"}`))
	if Extension(root).State != Available {
		t.Fatal("manifest")
	}
	write(t, filepath.Join(root, ".obsolete"), []byte(`{"openai.chatgpt-1.0.0":true}`))
	if Extension(root).State != Missing {
		t.Fatal("obsolete")
	}
}
