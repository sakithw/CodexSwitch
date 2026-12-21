// Disposable integration executable. No fixture inputs exist in CodexSwitch.
package main

import (
	"codexswitch/internal/update"
	"encoding/json"
	"os"
	"path/filepath"
)

func main() {
	if update.Helper() {
		return
	}
	exe, _ := os.Executable()
	d := filepath.Dir(exe)
	if e := update.Begin(); e != nil {
		os.Exit(2)
	}
	defer update.Close()
	if update.IsProbe() {
		if _, e := os.Stat(filepath.Join(d, "fail")); e == nil {
			os.Exit(3)
		}
	}
	if len(os.Args) == 2 && os.Args[1] == "install" {
		raw, _ := os.ReadFile(filepath.Join(d, "fixture.json"))
		var r update.Release
		if json.Unmarshal(raw, &r) != nil {
			os.Exit(4)
		}
		b, _ := os.ReadFile(filepath.Join(d, "fixture.bin"))
		if e := update.Install(r, b); e != nil {
			os.WriteFile(filepath.Join(d, "error"), []byte(e.Error()), 0600)
			os.Exit(5)
		}
		return
	}
	msg := update.Ready()
	os.WriteFile(filepath.Join(d, "initialized"), []byte(update.Version+" "+msg), 0600)
}
