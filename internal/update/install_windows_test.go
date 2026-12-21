package update

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func fixture(t *testing.T, v string) []byte {
	t.Helper()
	root, e := filepath.Abs("../..")
	must(t, e)
	dir := t.TempDir()
	read := func(p string) string { b, e := os.ReadFile(p); must(t, e); return string(b) }
	write := func(name, s string) { must(t, put(filepath.Join(dir, name), []byte(s))) }
	write("go.mod", fmt.Sprintf("module codexswitch/fixture\n\ngo 1.26\nrequire codexswitch v0.0.0\nreplace codexswitch => %q\n", filepath.ToSlash(root)))
	write("main.go", read("testdata/launcher/main.go"))
	path := filepath.Join(root, "internal/update/version.go")
	write("version.txt", strings.Replace(read(path), Version, v, 1))
	overlay, _ := json.Marshal(map[string]any{"Replace": map[string]string{path: filepath.Join(dir, "version.txt")}})
	write("overlay.json", string(overlay))
	rc := strings.NewReplacer("BUILD_NUMBERS", strings.ReplaceAll(v[1:], ".", ",")+",0", "BUILD_FLAGS", "0", "BUILD_VERSION", v)
	write("version.rc", rc.Replace(read("../../assets/version.rc")))
	run := func(name string, args ...string) {
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
	}
	run("windres.exe", "-F", "pe-x86-64", "-i", "version.rc", "-o", "version.syso")
	run("go", "build", "-overlay", "overlay.json", "-ldflags=-s -w -H=windowsgui", "-o", File, ".")
	b, e := os.ReadFile(filepath.Join(dir, File))
	must(t, e)
	return b
}
func TestPortableTransaction(t *testing.T) {
	old := fixture(t, "v1.0.0")
	fresh := fixture(t, "v1.0.1")
	for _, mode := range []string{"approve", "fail", "separate", "locked"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("LOCALAPPDATA", dir)
			home, downloads := filepath.Join(dir, "MyTools"), filepath.Join(dir, "Downloads")
			data := filepath.Join(home, "Data")
			must(t, os.MkdirAll(data, 0700))
			must(t, os.Mkdir(downloads, 0700))
			target, source := filepath.Join(home, File), filepath.Join(downloads, "CodexSwitch (1).exe")
			must(t, put(target, old))
			must(t, put(source, fresh))
			files := map[string]string{"profiles.json": `{"profiles":[{"id":"demo","name":"Test","favorite":true,"color":"blue"}],"library":{"items":[{"path":"D:/Sample","profiles":["demo"]}],"recent":["D:/Sample"]}}`, "settings.json": `{"language":"si","theme":"dark","editor":"D:/Editor","environment":"demo"}`}
			for name, b := range files {
				must(t, put(filepath.Join(data, name), []byte(b)))
			}
			run := func(path, action string) { cmd := launcher(path, action); must(t, cmd.Run()) }
			run(target, "first")
			if c, e := Inspect(target); e != nil || c.Version != "v1.0.0" {
				t.Fatal(c, e)
			}
			run(source, "cancel")
			if _, e := os.Stat(filepath.Join(downloads, "Data")); !os.IsNotExist(e) || !identical(target, old) {
				t.Fatal("cancel changed installation")
			}
			if mode == "fail" {
				must(t, put(filepath.Join(home, "fail"), nil))
			}
			if mode == "locked" {
				f, e := pin(target)
				must(t, e)
				defer f.Close()
			}
			if mode == "separate" {
				run(source, mode)
				copies, e := catalog(nil)
				if e != nil || len(copies) != 2 {
					t.Fatal(copies, e)
				}
			} else {
				run(source, "approve")
			}
			want := old
			switch mode {
			case "approve":
				want = fresh
				deadline := time.Now().Add(8 * time.Second)
				for !identical(filepath.Join(home, "initialized"), []byte("v1.0.1 Update completed")) {
					if time.Now().After(deadline) {
						r, _ := os.ReadFile(filepath.Join(downloads, "result"))
						t.Fatal("restart failed", string(r))
					}
					time.Sleep(50 * time.Millisecond)
				}
				if copies, e := known(target); e != nil || len(copies) != 0 {
					t.Fatal("restart loop")
				}
			case "fail":
				if !identical(filepath.Join(downloads, "result"), []byte(ErrRestored.Error())) {
					t.Fatal("rollback failed")
				}
			case "locked":
				if !identical(filepath.Join(downloads, "result"), []byte(ErrFailed.Error())) {
					t.Fatal("lock failure")
				}
			}
			if !identical(target, want) || !identical(source, fresh) {
				t.Fatal("wrong binary")
			}
			for name, b := range files {
				if !identical(filepath.Join(data, name), []byte(b)) {
					t.Fatal("data changed", name)
				}
			}
			if _, e := os.Stat(filepath.Join(home, stageName)); !os.IsNotExist(e) {
				t.Fatal("staging left behind")
			}
		})
	}
}
func TestLocations(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	c := Instance{Path: filepath.Join(dir, "Moved", File), Version: "v1.0.0"}
	if copies, e := known(c.Path); len(copies) != 0 || e != nil {
		t.Fatal(e)
	}
	must(t, register(c))
	if _, e := Inspect(c.Path); e == nil {
		t.Fatal("missing drive accepted")
	}
	if copies, e := known(filepath.Join(dir, "other.exe")); e != nil || len(copies) != 1 {
		t.Fatal("lost location")
	}
	if !localPath(c.Path) || localPath("relative.exe") || localPath(c.Path+":alternate") || localPath(filepath.Dir(c.Path)+"\\..\\Other.exe") {
		t.Fatal("unsafe instance path")
	}
	file := filepath.Join(dir, "CodexSwitch", "instance.json")
	must(t, os.WriteFile(file, []byte("{"), 0600))
	if register(c) == nil || !identical(file, []byte("{")) {
		t.Fatal("overwrote invalid metadata")
	}
	if !Stable(Version) && c.Eligible() {
		t.Fatal("development update")
	}
}
func TestStorageAndLocks(t *testing.T) {
	d := t.TempDir()
	must(t, os.Mkdir(filepath.Join(d, "Data"), 0700))
	a, e := acquire(d, false)
	must(t, e)
	defer a.Close()
	b, e := acquire(d, false)
	must(t, e)
	defer b.Close()
	if c, e := acquire(d, true); e != ErrBusy {
		if c != nil {
			c.Close()
		}
		t.Fatal("peer not excluded")
	}
	target := filepath.Join(d, File)
	must(t, put(target, []byte("test")))
	if _, e := Inspect(target); e == nil {
		t.Fatal("filename alone accepted")
	}
	held, e := pin(target)
	must(t, e)
	defer held.Close()
	tmp := filepath.Join(d, "other")
	must(t, put(tmp, []byte("replacement")))
	if move(tmp, target) == nil {
		t.Fatal("locked target replaced")
	}
	held.Close()
	if space(d, ^uint64(0)) || space(filepath.Join(d, "missing"), 1) {
		t.Fatal("storage check")
	}
	if put(filepath.Join(target, "child"), nil) == nil {
		t.Fatal("invalid destination")
	}
	stage := filepath.Join(d, stageName)
	must(t, os.Mkdir(stage, 0700))
	must(t, put(filepath.Join(stage, receipt), []byte("interrupted")))
	if recoverStage(target) != ErrRecovery.Error() {
		t.Fatal("silent recovery")
	}
	if !identical(target, []byte("test")) {
		t.Fatal("changed original")
	}
	raw, _ := json.Marshal(ticket{File, digest([]byte("test")), digest([]byte("replacement"))})
	must(t, os.WriteFile(filepath.Join(stage, receipt), raw, 0600))
	if recoverStage(target) != "Rollback completed" || recoverStage(target) != "" {
		t.Fatal("interrupted replacement")
	}
}
