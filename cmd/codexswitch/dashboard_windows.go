package main

import (
	"codexswitch/internal/detection"
	"codexswitch/internal/profile"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unsafe"
)

var (
	width, height, top, hover                     int
	page, problem, field, info, picked            string
	favorites, starred, asDefault, stay, variable bool
	chosen                                        = map[string]string{}
	query                                         string
	offset                                        int
)

func initials(s string) string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return "?"
	}
	first := func(w string) string {
		r := []rune(w)
		n := 1
		for n < len(r) && unicode.IsMark(r[n]) {
			n++
		}
		return strings.ToUpper(string(r[:n]))
	}
	out := first(words[0])
	if len(words) > 1 {
		out += first(words[len(words)-1])
	}
	return out
}
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n < 2 {
		return "…"
	}
	end := n - 1
	for end > 0 && unicode.IsMark(r[end]) {
		end--
	}
	return string(r[:end]) + "…"
}
func project(p profile.Profile) string {
	if path := chosen[p.ID]; path != "" {
		return path
	}
	if p.DefaultProject != "" {
		return p.DefaultProject
	}
	if len(p.Recent) > 0 {
		return p.Recent[0]
	}
	return ""
}
func filter(ps []profile.Profile, q string, only bool) []profile.Profile {
	out := profile.Search(ps, q)
	if only {
		kept := out[:0]
		for _, p := range out {
			if p.Favorite {
				kept = append(kept, p)
			}
		}
		out = kept
	}
	profile.Sort(out, true)
	return out
}
func indexOf(ps []profile.Profile, id string) int {
	for i, p := range ps {
		if p.ID == id {
			return i
		}
	}
	if len(ps) == 0 {
		return -1
	}
	return 0
}
func show(id string) {
	shown = filter(snapshot, query, favorites)
	if prefs.Sort != 0 {
		slices.SortStableFunc(shown, func(a, b profile.Profile) int {
			if prefs.Sort == 3 && a.Order != b.Order {
				return a.Order - b.Order
			}
			if prefs.Sort == 2 && !strings.EqualFold(a.Group, b.Group) {
				return strings.Compare(strings.ToLower(a.Group), strings.ToLower(b.Group))
			}
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		})
	}
	i := indexOf(shown, id)
	current = profile.Profile{}
	if i >= 0 {
		current = shown[i]
	}
	top = max(0, min(top, i))
	if i >= top+rows() {
		top = i - rows() + 1
	}
	layout()
}
func rows() int { return max(1, (height-226)/pitch()) }
func pitch() int {
	if width < 710 {
		return 116
	}
	if prefs.Compact {
		return 83
	}
	return 102
}
func spacing() int {
	if width < 710 {
		return 16
	}
	return margin
}
func scroll(delta int) {
	if strings.HasPrefix(page, "gh") {
		ghScroll(delta)
		return
	}
	if page == "library" {
		libraryTop = max(0, min(libraryTop+delta, len(matches)-projectRows()))
		layout()
		return
	}
	if page != "" {
		offset = max(0, min(offset+delta, listCount()-listRows()))
		layout()
		return
	}
	top = max(0, min(top+delta, len(shown)-rows()))
	layout()
}
func listCount() int {
	if page == "libChoose" {
		return len(snapshot)
	}
	if page == "libReview" {
		return len(discovered)
	}
	if page == "legacy" {
		return len(candidates)
	}
	return len(current.Recent)
}
func listRows() int {
	if page == "library" {
		return projectRows()
	}
	return max(1, (panel().h-270)/40)
}
func panel() box {
	w, h := min(586, width-32), min(558, height-24)
	return box{(width - w) / 2, (height - h) / 2, w, h}
}
func ago(t time.Time) string {
	if t.IsZero() {
		return "Never opened"
	}
	d := time.Since(t)
	if d < time.Minute {
		return "Just now"
	}
	if d < time.Hour {
		return fmt.Sprintf(tr("%d min ago"), int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf(tr("%d hr ago"), int(d.Hours()))
	}
	return t.Local().Format("2 Jan 2006")
}
func state(t detection.Tool) string {
	if t.State == "" {
		return "Checking"
	}
	return t.State
}

type canvas uintptr

func (d canvas) rawText(x, y, w, h int, s string, size, c int) {
	if d != 0 {
		label(uintptr(d), box{x, y, w, h}, s, size, c, 0)
	}
}
func (d canvas) text(x, y, w, h int, s string, size, c int) {
	if d != 0 {
		label(uintptr(d), box{x, y, w, h}, tr(s), size, c, 0)
	}
}
func (d canvas) center(x, y, w, h int, s string, size, c int) {
	if d != 0 {
		label(uintptr(d), box{x, y, w, h}, tr(s), size, c, 1)
	}
}
func (d canvas) rect(b box, c, l, r int) {
	if d != 0 {
		round(uintptr(d), b, c, l, r)
	}
}
func (d canvas) btn(id int, s, k string, x, y, w, h, bg int) {
	if d == 0 {
		widgets[id] = widget{box{x, y, w, h}, tr(s), k, bg}
	}
}
func (d canvas) input(id int, title string, x, y, w int) {
	border := ui.line
	if focused() == id {
		border = ui.focus
	}
	d.rect(box{x, y, w, 36}, ui.surface, border, 7)
	if id == search || id == librarySearch {
		d.text(x+12, y+1, 21, 34, "\ue721", 99, ui.muted)
		d.text(x+37, y, 58, 36, "Search", 14, ui.muted)
		d.rect(box{x + 91, y + 9, 1, 18}, ui.line, ui.line, 0)
		x += 91
		w -= 91
	}
	d.btn(id, title, "input", x+11, y+8, w-22, 21, ui.surface)
}
func dashboard(d canvas) {
	if chooser.active {
		chooseView(d)
		return
	}
	m := spacing()
	w := width - 2*m
	if d != 0 {
		mark(uintptr(d), m, 14, iconSize)
	}
	d.text(m+43, 10, 220, 40, "CodexSwitch", -19, ui.text)
	d.btn(recentNav, "Recent", "flat", width-m-335, 12, 80, 36, ui.bg)
	d.btn(ghNav, "GitHub", "", width-m-248, 12, 81, 36, ui.bg)
	d.btn(projectsNav, "Projects", "", width-m-158, 12, 101, 36, ui.bg)
	d.btn(settings, "Settings", "gear", width-m-36, 12, 36, 36, ui.bg)
	d.rect(box{0, 59, width, 1}, ui.line, ui.line, 0)
	if len(snapshot) == 0 && store != nil {
		y := (height - 218) / 2
		if d != 0 {
			mark(uintptr(d), width/2-32, y, 64)
		}
		d.center(m, y+82, w, 40, "Welcome to CodexSwitch", -27, ui.text)
		d.center(m, y+127, w, 24, "Manage profiles and open projects in separate VS Code environments.", 14, ui.muted)
		d.btn(updatesOpen, "Daily GitHub update checks · Manage", "flat", width/2-193, y+228, 386, 32, ui.bg)
		d.btn(add, "Create first profile", "primary", width/2-184, y+179, 171, 40, ui.bg)
		d.btn(legacy, "Import existing profiles", "", width/2-3, y+179, 187, 40, ui.bg)
	} else {
		d.text(m, 72, 106, 43, "Profiles", -27, ui.text)
		count := fmt.Sprint(len(shown))
		d.rect(box{m + 106, 83, 48, 24}, ui.surface, ui.line, 12)
		d.center(m+106, 83, 48, 24, count, -13, ui.muted)
		d.btn(add, "＋  New profile", "primary", width-m-148, 76, 148, 38, ui.bg)
		d.input(search, "Search profiles", m, 130, w-243)
		d.btn(all, "All profiles", active(!favorites), width-m-230, 130, 111, 36, ui.bg)
		d.btn(stars, "Favorites", active(favorites), width-m-111, 130, 111, 36, ui.bg)
		if len(shown) == 0 {
			d.center(m, height/2, w, 40, "No matching profiles", 18, ui.muted)
		}
		for i := top; i < min(top+rows(), len(shown)); i++ {
			card(d, i)
		}
		if len(shown) > rows() {
			track := rows()*pitch() - 10
			h := max(22, track*rows()/len(shown))
			d.rect(box{width - m/2 - 2, 182 + (track-h)*top/(len(shown)-rows()), 4, h}, ui.muted, ui.muted, 2)
		}
	}
	if upgrades.notify && !busy && info == "" {
		d.btn(updatesOpen, tr(upgrades.message)+"  "+upgrades.release.Version+"   ›", "current", m, height-40, min(w, 390), 34, ui.bg)
		return
	}
	if prefs.HideStatus && !busy && info == "" {
		return
	}
	d.rect(box{0, height - 44, width, 1}, ui.line, ui.line, 0)
	if busy || info != "" {
		s := info
		if busy {
			s = "Working…"
		}
		d.text(m, height-43, w-100, 42, s, 14, ui.muted)
	} else {
		x := m
		for i, t := range []detection.Tool{tools.Code, tools.Extension, tools.Git} {
			col := ui.good
			if t.State != detection.Available {
				col = ui.warn
			}
			d.rect(box{x, height - 26, 8, 8}, col, col, 4)
			value := state(t)
			if i == 1 && value == detection.Available {
				value = "Files found"
			}
			span := min(166, (w-74)/3)
			d.text(x+14, height-43, span-16, 42, []string{"VS Code", "Codex", "Git"}[i]+"  "+tr(value), 12, ui.muted)
			x += span
		}
	}
	d.text(width-m-73, height-43, 80, 42, version, 12, ui.muted)
}
func active(v bool) string {
	if v {
		return "active"
	}
	return ""
}
func card(d canvas, i int) {
	p := shown[i]
	y := 182 + (i-top)*pitch()
	m := spacing()
	right := width - m
	stroke := ui.line
	if current.ID == p.ID && focused() >= rowBase {
		stroke = ui.focus
	}
	d.rect(box{m, y, right - m, pitch() - 10}, ui.surface, stroke, radius)
	if d != 0 {
		av := p.Name
		if p.Symbol != "" {
			av = p.Symbol
		}
		avatar(uintptr(d), m+17, y+(pitch()-54)/2, 44, av, p.Color)
	}
	x := m + 75
	id := rowBase + 4*(i-top)
	compact := width < 710
	actions := right - 323
	if compact {
		actions = right - 54
	}
	s := p.Name
	if p.Group != "" {
		s += " · " + p.Group
	}
	if p.Type == "legacy" {
		s = tr("Legacy") + "  ·  " + s
	}
	if pitch() == 83 {
		y -= 8
	}
	d.rawText(x, y+13, actions-x-51, 28, truncate(s, 80), -17, ui.text)
	star := "emptyStar"
	if p.Favorite {
		star = "star"
	}
	starY := y + 30
	if compact {
		starY = y + 10
	}
	d.btn(id+1, checkLabel(p.Favorite, tr("Favorite ")+p.Name), star, actions-46, starY, 32, 32, ui.surface)
	path := project(p)
	projectName := filepath.Base(path)
	if path == "" {
		projectName = tr("No project selected")
	}
	d.rect(box{x, y + 50, 8, 4}, ui.muted, ui.muted, 1)
	d.rect(box{x, y + 52, 15, 10}, ui.surface, ui.muted, 2)
	if pitch() == 83 && prefs.Descriptions && p.Description != "" {
		projectName += " · " + p.Description
	}
	d.rawText(x+22, y+44, actions-x-36, 24, projectName, 14, ui.muted)
	by := y + 28
	if compact {
		by = y + 68
		actions = right - 290
	}
	d.btn(id+2, "Change project", "", actions, by, 134, 32, ui.surface)
	title := "Open VS Code"
	if path == "" {
		title = "Select folder"
	}
	d.btn(id, title, "primary", actions+143, by, 132, 32, ui.surface)
	d.btn(id+3, tr("More options for ")+p.Name, "more", right-42, starY, 32, 32, ui.surface)
	detail := ago(p.LastLaunched)
	if prefs.HideRecent {
		detail = ""
	}
	if prefs.Descriptions && p.Description != "" {
		detail = p.Description
	}
	if pitch() == 83 {
		return
	}
	if compact {
		d.text(m+18, by, actions-m-24, 32, detail, 12, ui.muted)
	} else {
		d.text(x, y+66, actions-x-45, 18, detail, 12, ui.muted)
	}
}
func layout() {
	if window == 0 || width == 0 {
		return
	}
	top = max(0, min(top, len(shown)-rows()))
	libraryTop = max(0, min(libraryTop, len(matches)-projectRows()))
	previousWidgets := widgets
	widgets = make(map[int]widget, len(previousWidgets))
	if page == "" {
		dashboard(0)
	} else {
		dialog(0)
	}
	for id, h := range controls {
		if _, ok := widgets[id]; !ok && previousWidgets[id].w != 0 {
			user32.NewProc("ShowWindow").Call(h, 0)
		}
	}
	for id, w := range widgets {
		h := controls[id]
		if h == 0 {
			class := "BUTTON"
			style := uintptr(0x4001000b)
			text := w.label
			if w.style == "input" {
				class = "EDIT"
				style = 0x40010080
				if id == detailText {
					style = 0x40210844
				} // read-only multiline, vertical scrolling
				text = ""
			}
			var err error
			h, _, err = createWindowExW.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(text))), style, 0, 0, 0, 0, window, uintptr(id), instance, 0)
			if h == 0 {
				panic(err)
			}
			controls[id] = h

		}
		if w.style == "input" && previousWidgets[id].label != w.label {
			sendMessage.Call(h, 0x1501, 1, uintptr(unsafe.Pointer(wide(w.label))))
		}
		if w.style != "input" && previousWidgets[id].label != w.label {
			set(id, w.label)
			if w.style == "gear" || w.style == "more" || w.style == "emptyStar" || w.style == "star" || w.style == "accent" || w.style == "swatch" {
				tooltip(h, w.label)
			}
		}
		if previousWidgets[id].box != w.box || layoutDPI != dpi {
			send(id, 0x30, font(15), 0)
			user32.NewProc("SetWindowPos").Call(h, 0, px(w.x), px(w.y), px(w.w), px(w.h), 0x54)
		}
		enabled := !busy || id == stopScan
		if !chooser.active && store == nil && id != refresh && id != settings && id != cancel && id != locate && (id < sectionBase || id >= sectionBase+len(sections)) && id != appCopy {
			enabled = false
		}
		if id == install {
			enabled = enabled && current.ID != "" && tools.Code.CLI != "" && tools.Extension.State != detection.Available
		}
		user32.NewProc("EnableWindow").Call(h, flag(enabled))
		if w != previousWidgets[id] || layoutPalette != ui || layoutDPI != dpi || w.style == "swatch" {
			invalidate(h)
		}
	}
	layoutDPI = dpi
	layoutPalette = ui
	invalidate(window)
}

var layoutDPI uintptr
var layoutPalette palette
