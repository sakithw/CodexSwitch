package main

import (
	"codexswitch/internal/profile"
	"testing"
)

func TestTrayMenuEntries(t *testing.T) {
	s, l := snapshot, library
	defer func() { snapshot, library = s, l }()
	snapshot = nil
	for _, n := range []string{"A&B", "Two", "Three", "Four"} {
		snapshot = append(snapshot, profile.Profile{Preferences: profile.Preferences{Name: n, Favorite: true}})
	}
	library.Recent = []string{`D:\one`}
	var ids []int
	for _, e := range trayEntries() {
		if e.id != 0 {
			ids = append(ids, e.id)
		}
		if e.id == 810 && e.text != "A&&B" {
			t.Fatal("ampersand not escaped", e.text)
		}
	}
	want := []int{trayShow, 810, 811, 812, 820, traySettings, trayExit}
	if len(ids) != len(want) {
		t.Fatal(ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatal(ids)
		}
	}
}

func TestWorkAreaForDisconnectedMonitor(t *testing.T) {
	a, ok := workArea([4]int32{90000, 90000, 90900, 90650})
	if !ok || a.Right <= a.Left || a.Bottom <= a.Top || a.Left >= 90000 {
		t.Fatal(a, ok)
	}
}
