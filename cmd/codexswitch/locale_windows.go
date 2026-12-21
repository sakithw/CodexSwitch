package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed si.txt
var catalogSI string
var translations = func() map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(catalogSI, "\n") {
		// A written \n stands for a line break in multi-line dialogs.
		k, v, ok := strings.Cut(strings.ReplaceAll(strings.TrimSuffix(line, "\r"), `\n`, "\n"), "|")
		if ok {
			if strings.HasSuffix(k, " ") {
				v += " "
			}
			m[k] = v
		}
	}
	return m
}()

func tr(s string) string {
	if prefs.Language == "si" {
		if v := translations[s]; v != "" {
			return v
		}
	}
	return s
}
func trf(format string, args ...any) string { return fmt.Sprintf(tr(format), args...) }

// Keep Windows and tool details verbatim after a translated error context.
func localMessage(s string) string {
	if prefs.Language != "si" {
		return s
	}
	if head, detail, ok := strings.Cut(s, ": "); ok {
		if head == "invalid or unsafe backup metadata" {
			if label, found := strings.CutSuffix(detail, " has text that looks like a secret or a local path"); found {
				kind, value, _ := strings.Cut(label, " ")
				return trf("%s %s has text that looks like a secret or a local path", tr(kind), value)
			}
			return tr(head)
		}
		if t := tr(head); t != head {
			return t + ": " + localMessage(detail)
		}
	}
	for _, name := range []string{"profiles.json", "settings.json"} {
		for _, pattern := range []string{"damaged %s; check the backup", "invalid fields in %s", "cannot read %s"} {
			key := fmt.Sprintf(pattern, name)
			if strings.HasPrefix(s, key) {
				return trf(pattern, name) + strings.TrimPrefix(s, key)
			}
		}
	}
	return tr(s)
}
