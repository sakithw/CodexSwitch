package main

import (
	_ "embed"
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
