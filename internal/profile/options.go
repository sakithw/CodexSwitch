package profile

import (
	"errors"
	"slices"
	"strings"
)

type Options struct {
	KeepOpen          bool   `json:"keepOpen,omitempty"`
	Theme             string `json:"theme,omitempty"`
	Language          string `json:"language,omitempty"`
	Accent            int    `json:"accent,omitempty"`
	Compact           bool   `json:"compact,omitempty"`
	Descriptions      bool   `json:"descriptions,omitempty"`
	HideRecent        bool   `json:"hideRecent,omitempty"`
	HideStatus        bool   `json:"hideStatus,omitempty"`
	Sort              int    `json:"sort,omitempty"`
	RememberProfile   bool   `json:"rememberProfile,omitempty"`
	RememberProject   bool   `json:"rememberProject,omitempty"`
	RememberWindow    bool   `json:"rememberWindow,omitempty"`
	RememberFilter    bool   `json:"rememberFilter,omitempty"`
	Startup           int    `json:"startup,omitempty"`
	SkipProfilePrompt bool   `json:"skipProfilePrompt,omitempty"`
	SkipProjectPrompt bool   `json:"skipProjectPrompt,omitempty"`
	Tray              bool   `json:"tray,omitempty"`
}
type Session struct {
	Profile      string
	Project      string
	ProjectOwner string
	Query        string
	Favorites    bool
	Window       [4]int32
}
type Settings struct {
	Version int `json:"version"`
	Options
	Keys [3]string `json:"keys,omitempty"`
	Last Session   `json:"last,omitempty"`
}
type settings = Settings

var DefaultKeys = [3]string{"N", "F", ","}

func (s Settings) Shortcuts() [3]string {
	if s.Keys == [3]string{} {
		return DefaultKeys
	}
	return s.Keys
}
func (s Settings) Validate() error {
	if s.Version != 1 {
		return ErrVersion
	}
	if !slices.Contains([]string{"", "system", "light", "dark"}, s.Theme) || !slices.Contains([]string{"", "en", "si"}, s.Language) || s.Accent < 0 || s.Accent > 4 || s.Sort < 0 || s.Sort > 3 || s.Startup < 0 || s.Startup > 3 {
		return errors.New("invalid application preferences")
	}
	seen := map[string]bool{}
	for _, k := range s.Shortcuts() {
		if len(k) != 1 || !strings.Contains("NFGKLPJMU,", k) || seen[k] {
			return errors.New("choose distinct shortcut keys")
		}
		seen[k] = true
	}
	if strings.ContainsRune(s.Last.Query, 0) {
		return errors.New("invalid saved filter")
	}
	if s.Last.Project != "" && !ValidPath(s.Last.Project) {
		return errors.New("invalid remembered project")
	}
	return nil
}
func (s *Store) Settings() (Settings, error) {
	var cfg Settings
	err := s.locked(func() error { return read(s.path("settings.json"), &cfg) })
	return cfg, err
}
func (s *Store) ChangeSettings(edit func(*Settings)) (Settings, error) {
	var result Settings
	err := s.updateSettings(func(v *settings) {
		edit(v)
		if !v.RememberProfile {
			v.Last.Profile = ""
		}
		if !v.RememberProject {
			v.Last.Project = ""
			v.Last.ProjectOwner = ""
		}
		if !v.RememberWindow {
			v.Last.Window = [4]int32{}
		}
		if !v.RememberFilter {
			v.Last.Query = ""
			v.Last.Favorites = false
		}
		result = *v
	})
	return result, err
}

var Symbols = []string{"", "★", "◆", "●", "▲", "♥", "✦"}

func validStyle(v Preferences) bool {
	return slices.Contains(Symbols, v.Symbol) && len(v.Group) <= 100 && !strings.ContainsAny(v.Group, "\r\n\x00") && v.Order >= 0 && v.Order <= 99999
}
