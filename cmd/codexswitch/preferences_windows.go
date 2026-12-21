package main

import (
	"codexswitch/internal/profile"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const backupPath = 804

var storageOK bool
var symbolIndex int

func applyOptions(v profile.Settings) {
	prefs = v
	stay = v.KeepOpen
	theme = v.Theme
	if theme == "" {
		theme = "system"
	}
	applyTheme()
	setTray(v.Tray)
}
func changeOptions(edit func(*profile.Settings)) {
	work(func() (func(), error) {
		v, err := store.ChangeSettings(edit)
		return func() {
			applyOptions(v)
			show(current.ID)
			if page == "settings" && section == 7 {
				settingInputs()
			}
		}, err
	})
}
func settingInputs() {
	if page == "personal" {
		set(groupInput, current.Group)
		set(orderInput, strconv.Itoa(current.Order))
		set(customColor, current.Color)
		symbolIndex = max(0, slices.Index(profile.Symbols, current.Symbol))
		focus(groupInput)
	} else if section == 7 {
		for i, k := range prefs.Shortcuts() {
			set(keyOne+i, k)
		}
	} else if section == 8 {
		set(backupPath, "")
	}
}
func settingAction(id int) {
	switch {
	case id >= updatesOpen && id <= updatesInstall:
		updateAction(id)
		return
	case id >= sectionBase && id < sectionBase+len(sections):
		section = id - sectionBase
		openPage("settings")
		if section == 9 {
			reload()
		}
		return
	case id >= toggleBase && id < toggleBase+len(toggles(&prefs)):
		changeOptions(func(v *profile.Settings) { b := toggles(v)[id-toggleBase]; *b = !*b })
		return
	case id >= accentBase && id < accentBase+len(accentColors):
		changeOptions(func(v *profile.Settings) { v.Accent = id - accentBase })
		return
	case id >= exportBase && id < exportBase+len(exports(&exportFlags)):
		b := exports(&exportFlags)[id-exportBase]
		*b = !*b
		layout()
		return
	case id >= 810 && id < 813:
		current = trayFavorites[id-810]
		openPage("")
		start(false)
		return
	case id >= 820 && id < 823:
		incoming(trayRecent[id-820], "")
		return
	}
	switch id {
	case languageButton:
		changeOptions(func(v *profile.Settings) {
			if v.Language == "si" {
				v.Language = "en"
			} else {
				v.Language = "si"
			}
		})
	case startupButton:
		changeOptions(func(v *profile.Settings) { v.Startup = (v.Startup + 1) % len(defaultViews) })
	case sortButton:
		changeOptions(func(v *profile.Settings) { v.Sort = (v.Sort + 1) % len(sortLabels) })
	case resetOptions:
		if ask("Reset application preferences and shortcuts? Profiles and projects will stay.") {
			changeOptions(func(v *profile.Settings) { *v = profile.Settings{Version: 1} })
		}
	case personalize:
		openPage("personal")
	case symbolButton:
		symbolIndex = (symbolIndex + 1) % len(profile.Symbols)
		layout()
	case saveStyle:
		n, err := strconv.Atoi(get(orderInput))
		if err != nil || n < 0 || n > 99999 {
			notice("Choose an order from 0 to 99999.")
			return
		}
		group, col, symbol, key := strings.TrimSpace(get(groupInput)), strings.TrimSpace(get(customColor)), profile.Symbols[symbolIndex], current.ID
		change(func() (string, error) {
			return key, store.Update(key, func(p *profile.Preferences) { p.Group = group; p.Symbol = symbol; p.Color = col; p.Order = n })
		})
	case automatic:
		chooseEditor("")
	case titleOnly, colorOnly, titleColor:
		key := current.ID
		if ask(tr("Create VS Code settings for ") + current.Name + "?") {
			work(func() (func(), error) {
				err := store.CustomizeEditor(key, id != colorOnly, id != titleOnly)
				return func() { notice("Profile settings created.") }, err
			})
		}
	case codexDocs, repositoryButton, docsButton:
		url := "https://github.com/sakithw/CodexSwitch"
		if id == codexDocs {
			url = "https://developers.openai.com/codex/ide/"
		} else if id == docsButton {
			url += "#readme"
		}
		r, _, _ := shell.NewProc("ShellExecuteW").Call(window, 0, uintptr(unsafe.Pointer(wide(url))), 0, 0, 1)
		if r <= 32 {
			notice("Unable to open the browser.")
		}
	case appCopy:
		if err := copyText(appReport()); err != nil {
			notice(err.Error())
		} else {
			notice("Copied a summary without personal details or paths.")
		}
	case saveKeys:
		var keys [3]string
		for i := range keys {
			keys[i] = strings.ToUpper(strings.TrimSpace(get(keyOne + i)))
		}
		if keys == [3]string{} {
			notice("choose distinct shortcut keys")
			return
		}
		changeOptions(func(v *profile.Settings) { v.Keys = keys })
	case resetKeys:
		changeOptions(func(v *profile.Settings) { v.Keys = [3]string{} })
	case exportPage:
		openPage("export")
	case exportNow, importPage, restoreBrowse:
		var path string
		if id == importPage {
			path = strings.TrimSpace(get(backupPath))
		}
		if path == "" {
			var err error
			path, err = pick(id != importPage)
			if err != nil {
				notice(err.Error())
				return
			}
			if path == "" {
				return
			}
		}
		flags := exportFlags
		work(func() (func(), error) {
			switch id {
			case exportNow:
				file, err := store.Export(path, flags)
				return func() { notice(tr("Saved backup") + "\n" + file) }, err
			case importPage:
				p, err := store.Preview(path)
				return func() { preview = p; restoreIndex = 0; replaceImport = false; openPage("restore") }, err
			default:
				copyPreview := *preview
				copyPreview.Detach()
				err := copyPreview.Connect(restoreIndex, path)
				return func() { preview = &copyPreview }, err
			}
		})
	case restoreMode:
		replaceImport = !replaceImport
		layout()
	case restorePrevious:
		restoreIndex = max(0, restoreIndex-1)
		layout()
	case restoreNext:
		restoreIndex = min(len(preview.Folders)-1, restoreIndex+1)
		layout()
	case restoreNow:
		msg := "Merge this backup into your local metadata?"
		if replaceImport {
			msg = "Replace the included metadata? Local entries absent from the backup may be removed."
		}
		msg = tr(msg)
		if n := preview.Unconnected(); n > 0 {
			if replaceImport {
				notice("Reconnect every project before replacing.")
				return
			}
			msg += "\n\n" + fmt.Sprintf(tr("Projects without a local folder will be skipped: %d"), n)
		}
		if ask(msg) {
			work(func() (func(), error) {
				err := store.Restore(preview, replaceImport)
				return func() {
					chosen = map[string]string{}
					preview = nil
					query = ""
					favorites = false
					openPage("")
					set(search, "")
					reload()
				}, err
			})
		}
	case trayShow:
		showLauncher()
	case traySettings:
		section = 0
		openPage("settings")
	case trayExit:
		exitAll()
	}
}

func extraPanel(d canvas) {
	b := panel()
	d.rect(b, ui.surface, ui.line, 12)
	x, y, w := b.x+23, b.y+20, b.w-46
	btn := func(id int, s, k string, t int) { d.btn(id, s, k, x, y+t, w, 34, ui.surface) }
	note := func(t int, s string) { d.text(x, y+t, w, 26, s, 14, ui.muted) }
	d.btn(cancel, "Back", "flat", x+w-80, y, 80, 34, ui.surface)
	d.text(x, y, w-86, 36, map[string]string{"personal": "Personalize profile", "export": "Export metadata", "restore": "Restore preview"}[page], -22, ui.text)
	switch page {
	case "personal":
		note(52, current.Name)
		for i, s := range []string{"Group", "Custom order", "Color  #RRGGBB"} {
			t := 103 + i*57
			note(t, s)
			d.input([]int{groupInput, orderInput, customColor}[i], s, x+205, y+t, w-205)
		}
		sym := profile.Symbols[symbolIndex]
		if sym == "" {
			sym = tr("Initials")
		}
		btn(symbolButton, tr("Avatar")+"  ·  "+sym, "", 281)
		btn(saveStyle, "Save", "primary", 380)
	case "export":
		note(54, "Names and paths may contain personal information.")
		note(82, "Review free text before sharing. Never include secrets.")
		for i, s := range []string{"Preferences", "Profiles", "Colors", "Groups", "Favorites", "Projects", "Associations", "Keyboard shortcuts", "GitHub usernames", "Project paths"} {
			d.btn(exportBase+i, checkLabel(*exports(&exportFlags)[i], s), "menu", x+i%2*w/2, y+127+i/2*45, w/2-3, 38, ui.surface)
		}
		note(364, "Associations require both profiles and projects.")
		btn(exportNow, "Choose destination…", "primary", 421)
	case "restore":
		p := preview
		note(46, fmt.Sprintf("%s %d   ·   %s %d   ·   %s %d", tr("Profiles"), len(p.People), tr("Matches"), p.Duplicates, tr("Projects"), len(p.Folders)))
		var items []string
		if p.Include.Preferences {
			items = append(items, tr("Preferences"))
		}
		if p.Include.Keys {
			items = append(items, tr("Keyboard shortcuts"))
		}
		for _, v := range p.People {
			items = append(items, v.Name)
			if len(items) >= 6 {
				break
			}
		}
		note(76, strings.Join(items, "  ·  "))
		mode := "Merge"
		hint := "Matching profiles keep local preferences."
		if replaceImport {
			mode = "Replace"
			hint = "Only included sections will be replaced."
		}
		btn(restoreMode, mode, "", 114)
		note(156, hint)
		if len(p.Folders) > 0 {
			i := restoreIndex
			f := p.Folders[i]
			note(195, fmt.Sprintf("%d / %d    %s", i+1, len(p.Folders), f.Name))
			note(224, tr("Hint")+"   "+orDash(f.Hint))
			note(253, tr("Local folder")+"   "+orDash(p.Connected(i)))
			d.btn(restorePrevious, "←", "", x, y+292, 48, 35, ui.surface)
			d.btn(restoreBrowse, "Reconnect folder…", "", x+56, y+292, w-112, 35, ui.surface)
			d.btn(restoreNext, "→", "", x+w-48, y+292, 48, 35, ui.surface)
		}
		note(363, "A local recovery copy is saved before import.")
		btn(restoreNow, "Confirm restore…", "primary", 420)
	}
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
