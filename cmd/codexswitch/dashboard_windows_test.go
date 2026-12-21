package main

import (
	"codexswitch/internal/profile"
	"testing"
	"unicode/utf8"
)

func TestDashboard(t *testing.T) {
	ps := []profile.Profile{
		{ID: "1", Preferences: profile.Preferences{Name: "Zebra"}},
		{ID: "2", Preferences: profile.Preferences{Name: "Atlas", Favorite: true}},
		{ID: "3", Preferences: profile.Preferences{Name: "වැඩ", Favorite: true}},
	}
	list := filter(ps, "", false)
	if len(list) != 3 || list[0].ID != "2" || indexOf(list, "1") != 2 || indexOf(list, "missing") != 0 {
		t.Fatal(list)
	}
	if len(filter(ps, "", true)) != 2 || len(filter(ps, "AtL", false)) != 1 || len(filter(ps, "Zebra", true)) != 0 || indexOf(nil, "") != -1 {
		t.Fatal("filter or selection")
	}
	if ps[0].ID != "1" {
		t.Fatal("mutated snapshot")
	}
	for _, s := range []string{"", "  ", " atlas "} {
		if validateName(s, "", ps) == "" {
			t.Fatal(s)
		}
	}
	if validateName("වැඩ", "3", ps) != "" {
		t.Fatal("rejected unchanged name")
	}
}
func TestCardGeometry(t *testing.T) {
	defer func() { width, height, top = 0, 0, 0; shown = nil; widgets = map[int]widget{}; store = nil }()
	store = &profile.Store{}
	width, height = 900, 650
	dashboard(0)
	if widgets[add].label != "Create first profile" || widgets[legacy].w == 0 {
		t.Fatal("empty state")
	}
	shown = make([]profile.Profile, 1000)
	for _, w := range []int{564, 608, 709, 710, 900, 1600} {
		width = w
		for _, h := range []int{530, 650, 1000} {
			height = h
			top = 1000 - rows()
			if cardAt(181) != -1 || cardAt(182) != top || cardAt(182+rows()*pitch()) != -1 {
				t.Fatal("drop target")
			}
			clear(widgets)
			for i := top; i < 1000; i++ {
				card(0, i)
			}
			if len(widgets) != 4*rows() {
				t.Fatal("unbounded controls")
			}
			for id, a := range widgets {
				if a.x < 0 || a.x+a.w > w || a.y+a.h > h-44 {
					t.Fatal(w, h, id, a)
				}
				for other, b := range widgets {
					if other != id && a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y {
						t.Fatal("overlap", id, other)
					}
				}
			}
		}
	}
	for i, want := range []int{launch, toggle, changeProject, optional} {
		if cardAction(rowBase+8+i) != want {
			t.Fatal(i)
		}
	}
}
func TestTextAndShortcuts(t *testing.T) {
	if initials("Atlas Studio") != "AS" || initials("වැඩ") != "වැ" || initials(" ") != "?" {
		t.Fatal("initials")
	}
	if got := truncate("Aවැඩ", 3); !utf8.ValidString(got) || got != "A…" {
		t.Fatal(got)
	}
	if shortcut(13, false, true) != 0 || shortcut(113, false, true) != 0 || shortcut(13, false, false) != launch || shortcut(113, false, false) != edit || shortcut(116, false, false) != refresh || shortcut(27, false, true) != cancel {
		t.Fatal("editing guard")
	}
	for k, want := range map[int]int{'N': add, 'F': search, 188: settings} {
		if shortcut(k, true, false) != want {
			t.Fatal(k)
		}
	}
}
func TestTheme(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"LOCALAPPDATA", "USERPROFILE", "APPDATA"} {
		t.Setenv(key, root)
	}
	s, err := profile.OpenAt(root)
	if err != nil {
		t.Fatal(err)
	}
	if mode, e := s.Theme(); mode != "system" || e != nil {
		t.Fatal(mode, e)
	}
	if s.SetTheme("invalid") == nil {
		t.Fatal("invalid theme")
	}
	if err = s.SetTheme("dark"); err != nil {
		t.Fatal(err)
	}
	if err = s.SetKeepOpen(true); err != nil {
		t.Fatal(err)
	}
	s, err = profile.OpenAt(root)
	if err != nil {
		t.Fatal(err)
	}
	if mode, e := s.Theme(); mode != "dark" || e != nil {
		t.Fatal(mode, e)
	}
	if err = s.SetTheme("light"); err != nil {
		t.Fatal(err)
	}
	if keep, e := s.KeepOpen(); !keep || e != nil {
		t.Fatal("lost setting")
	}
}
