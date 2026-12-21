// Disposable Windows fixture. No test switches exist in the desktop executable.
package main

import (
	"codexswitch/internal/update"
	"os"
	"path/filepath"
)

func main() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	copies, e := update.Known()
	if e != nil {
		os.Exit(10)
	}
	if len(copies) > 0 {
		switch os.Args[1] {
		case "cancel":
			return
		case "separate":
		case "approve":
			c, e := update.Inspect(copies[0].Path)
			if e != nil {
				os.Exit(11)
			}
			e = update.Replace(c, func(string) {}, func(string) {})
			if e != nil {
				os.WriteFile(filepath.Join(dir, "result"), []byte(e.Error()), 0600)
			}
			return
		default:
			os.Exit(12)
		}
	}
	if update.Begin() != nil {
		os.Exit(13)
	}
	defer update.Close()
	if update.IsProbe() {
		if _, e := os.Stat(filepath.Join(dir, "fail")); e == nil {
			os.Exit(3)
		}
	}
	msg := update.Ready()
	if update.Register() != nil {
		os.Exit(14)
	}
	os.WriteFile(filepath.Join(dir, "initialized"), []byte(update.Version+" "+msg), 0600)
}
