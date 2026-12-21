package update

import (
	"crypto/ed25519"
	"crypto/rand"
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
func signed(t *testing.T, v string, exe []byte, k ed25519.PrivateKey) Release {
	t.Helper()
	m, e := Describe(v, exe)
	must(t, e)
	return Release{Version: v, Size: len(exe), Proof: Proof{m.Bytes(), ed25519.Sign(k, m.Bytes()), ed25519.Sign(k, exe), m.Checksums()}}
}
func fixture(t *testing.T, dir, v string, pub ed25519.PublicKey) []byte {
	t.Helper()
	path, e := filepath.Abs("version.go")
	must(t, e)
	src, e := os.ReadFile(path)
	must(t, e)
	replacement := strings.Replace(string(src), `const Version = "`+Version+`"`, `const Version = "`+v+`"`, 1)
	replacement = strings.Replace(replacement, `const PublicKey = "`+PublicKey+`"`, fmt.Sprintf(`const PublicKey = "%x"`, pub), 1)
	file := filepath.Join(dir, v+".go")
	must(t, put(file, []byte(replacement)))
	overlay, _ := json.Marshal(map[string]any{"Replace": map[string]string{path: file}})
	config := file + ".json"
	must(t, put(config, overlay))
	out := file + ".exe"
	cmd := exec.Command("go", "build", "-overlay", config, "-ldflags=-s -w -H=windowsgui", "-o", out, "./testdata/launcher")
	if output, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(e, string(output))
	}
	b, e := readFile(out)
	must(t, e)
	return b
}
func TestPortableTransaction(t *testing.T) {
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	must(t, e)
	temp := t.TempDir()
	old := fixture(t, temp, "v1.0.0", pub)
	fresh := fixture(t, temp, "v1.1.0", pub)
	r := signed(t, "v1.1.0", fresh, key)
	raw, _ := json.Marshal(r)
	t.Run("interrupted before replacement", func(t *testing.T) {
		dir := t.TempDir()
		d := filepath.Join(dir, stageName)
		must(t, os.Mkdir(d, 0700))
		target := filepath.Join(dir, File)
		must(t, put(target, old))
		journal, _ := json.Marshal(ticket{"v1.0.0", r.Version, digest(old), r.Proof})
		must(t, put(filepath.Join(d, receipt), journal))
		must(t, put(filepath.Join(d, next), fresh))
		must(t, put(filepath.Join(d, helper), old))
		if recoverStage(dir, "v1.0.0", pub) != "Rollback completed" || !identical(target, old) || recoverStage(dir, "v1.0.0", pub) != "" {
			t.Fatal("interrupted transaction recovery")
		}
	})
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("failure-%t", fail), func(t *testing.T) {
			dir := t.TempDir()
			data := filepath.Join(dir, "Data")
			must(t, os.Mkdir(data, 0700))
			files := map[string][]byte{"profiles.json": []byte(`{"version":1,"profiles":[{"name":"Demo"}],"library":{"items":[{"name":"Sample"}]}}`), "settings.json": []byte(`{"version":1,"theme":"dark"}`)}
			for name, b := range files {
				must(t, put(filepath.Join(data, name), b))
			}
			exe := filepath.Join(dir, File)
			must(t, put(exe, old))
			must(t, put(filepath.Join(dir, "fixture.bin"), fresh))
			must(t, put(filepath.Join(dir, "fixture.json"), raw))
			want := "v1.1.0 Update completed"
			expected := fresh
			if fail {
				must(t, put(filepath.Join(dir, "fail"), nil))
				want = "v1.0.0 Rollback completed"
				expected = old
			}
			cmd := exec.Command(exe, "install")
			if e := cmd.Run(); e != nil {
				b, _ := os.ReadFile(filepath.Join(dir, "error"))
				t.Fatal(e, string(b))
			}
			for deadline := time.Now().Add(40 * time.Second); ; {
				b, e := os.ReadFile(filepath.Join(dir, "initialized"))
				if e == nil && len(b) > 0 {
					if string(b) != want {
						t.Fatalf("initialization: %s", b)
					}
					t.Log(want)
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("helper timeout")
				}
				time.Sleep(100 * time.Millisecond)
			}
			if !identical(exe, expected) {
				t.Fatal("wrong installed binary")
			}
			for name, b := range files {
				if !identical(filepath.Join(data, name), b) {
					t.Fatal("metadata modified")
				}
			}
			if _, e := os.Stat(filepath.Join(dir, stageName)); !os.IsNotExist(e) {
				t.Fatal("staging remains")
			}
			if recoverStage(dir, "v1.0.0", pub) != "" {
				t.Fatal("repeated recovery")
			}
		})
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
	if recoverStage(d, "v1.0.0", nil) != ErrRecovery.Error() {
		t.Fatal("silent recovery")
	}
	if !identical(target, []byte("test")) {
		t.Fatal("changed original")
	}
}
