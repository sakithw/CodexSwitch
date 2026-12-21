package profile

import (
	"codexswitch/internal/system"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Preferences struct {
	Group          string `json:"group,omitempty"`
	Symbol         string `json:"symbol,omitempty"`
	Order          int    `json:"order,omitempty"`
	AuthorName     string `json:"authorName,omitempty"`
	AuthorEmail    string `json:"authorEmail,omitempty"`
	Name           string `json:"name"`
	Description    string `json:"description,omitempty"`
	Color          string `json:"color"`
	GitHub         string `json:"github,omitempty"`
	DefaultProject string `json:"defaultProject,omitempty"`
	Favorite       bool   `json:"favorite"`
}

type Profile struct {
	Preferences
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	LegacyNumber string    `json:"legacyNumber,omitempty"`
	Recent       []string  `json:"recent,omitempty"`
	Created      time.Time `json:"created"`
	Updated      time.Time `json:"updated"`
	LastLaunched time.Time `json:"lastLaunched,omitzero"`
}

var (
	idPattern     = regexp.MustCompile("^[0-9a-f]{32}$")
	numberPattern = regexp.MustCompile("^[1-9][0-9]*$")
	colorPattern  = regexp.MustCompile("^#[0-9a-fA-F]{6}$")
	username      = regexp.MustCompile("^[a-zA-Z0-9-]{1,39}$")
)

func validID(id string) error {
	if !idPattern.MatchString(id) {
		return errors.New("invalid profile ID")
	}
	return nil
}

func ValidPath(path string) bool {
	return utf8.ValidString(path) && filepath.IsAbs(path) && normalVolume(path) && filepath.Clean(path) == path && !strings.ContainsAny(path[2:], "\x00:*?\"<>|")
}

func CheckProject(path string) error {
	if !ValidPath(path) {
		return errors.New("choose an absolute Windows folder without traversal")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("project folder unavailable: %w", err)
	}
	if !info.IsDir() {
		return errors.New("project must be a directory")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	return f.Close()
}

func validate(ps []Profile) error {
	ids, names, legacy := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range ps {
		if err := validID(p.ID); err != nil {
			return err
		}
		if ids[p.ID] {
			return errors.New("duplicate profile ID")
		}
		ids[p.ID] = true
		name := strings.ToUpper(p.Name)
		if name == "" || strings.TrimSpace(name) != name || !utf8.ValidString(p.Name+p.Description) || strings.ContainsAny(p.Name, "\x00\r\n") {
			return errors.New("enter a valid profile name")
		}
		if names[name] {
			return errors.New("profile name already in use")
		}
		names[name] = true
		if err := ValidateAuthor(p.AuthorName, p.AuthorEmail); err != nil {
			return err
		}
		if !validStyle(p.Preferences) {
			return errors.New("invalid profile style")
		}
		if !colorPattern.MatchString(p.Color) || p.GitHub != "" && (!username.MatchString(p.GitHub) || strings.Trim(p.GitHub, "-") != p.GitHub || strings.Contains(p.GitHub, "--")) {
			return errors.New("invalid profile color or GitHub username")
		}
		if p.Created.IsZero() || p.Updated.Before(p.Created) {
			return errors.New("invalid profile timestamps")
		}
		if p.Type == "legacy" && numberPattern.MatchString(p.LegacyNumber) {
			if legacy[p.LegacyNumber] {
				return errors.New("legacy profile already imported")
			}
			legacy[p.LegacyNumber] = true
		} else if p.Type != "native" || p.LegacyNumber != "" {
			return errors.New("invalid profile type or legacy number")
		}
		if p.DefaultProject != "" && !ValidPath(p.DefaultProject) {
			return errors.New("invalid default folder path")
		}
		seen := map[string]bool{}
		for _, path := range p.Recent {
			k := strings.ToUpper(path)
			if !ValidPath(path) || seen[k] {
				return errors.New("invalid or repeated recent folder")
			}
			seen[k] = true
		}
	}
	return nil
}

func find(ps []Profile, id string) (*Profile, error) {
	if err := validID(id); err != nil {
		return nil, err
	}
	for i := range ps {
		if ps[i].ID == id {
			return &ps[i], nil
		}
	}
	return nil, errors.New("profile no longer exists")
}

func (s *Store) Get(id string) (Profile, error) {
	ps, err := s.List()
	if err != nil {
		return Profile{}, err
	}
	p, err := find(ps, id)
	if err != nil {
		return Profile{}, err
	}
	return *p, nil
}

func fresh(pref Preferences) Profile {
	var id [16]byte
	system.Random(id[:])
	now := time.Now().UTC()
	pref.Name = strings.TrimSpace(pref.Name)
	if pref.Color == "" {
		pref.Color = "#2563EB"
	}
	return Profile{Preferences: pref, ID: hex.EncodeToString(id[:]), Type: "native", Created: now, Updated: now}
}

func (s *Store) CreateMany(prefs []Preferences) ([]Profile, error) {
	var added []Profile
	for _, v := range prefs {
		if v.DefaultProject != "" {
			if err := CheckProject(v.DefaultProject); err != nil {
				return nil, err
			}
		}
		added = append(added, fresh(v))
	}
	err := s.change(func(ps *[]Profile) error { *ps = append(*ps, added...); return nil })
	if err != nil {
		return nil, err
	}
	return added, nil
}

func (s *Store) Create(v Preferences) (Profile, error) {
	ps, err := s.CreateMany([]Preferences{v})
	if err != nil {
		return Profile{}, err
	}
	return ps[0], nil
}

func (s *Store) Duplicate(id, name string) (Profile, error) {
	var copy Profile
	err := s.change(func(ps *[]Profile) error {
		p, err := find(*ps, id)
		if err != nil {
			return err
		}
		copy = fresh(p.Preferences)
		copy.Name = strings.TrimSpace(name)
		*ps = append(*ps, copy)
		return nil
	})
	if err != nil {
		return Profile{}, err
	}
	return copy, nil
}

func (s *Store) Remove(id string) error {
	return s.change(func(ps *[]Profile) error {
		if _, err := find(*ps, id); err != nil {
			return err
		}
		*ps = slices.DeleteFunc(*ps, func(p Profile) bool { return p.ID == id })
		return nil
	})
}

func (s *Store) edit(id string, f func(*Profile) error) error {
	return s.change(func(ps *[]Profile) error {
		p, err := find(*ps, id)
		if err != nil {
			return err
		}
		if err = f(p); err != nil {
			return err
		}
		p.Updated = time.Now().UTC()
		return nil
	})
}

// Update runs under the store lock. Do not call the store from the callback.
func (s *Store) Update(id string, f func(*Preferences)) error {
	return s.edit(id, func(p *Profile) error {
		old := p.DefaultProject
		f(&p.Preferences)
		p.Name = strings.TrimSpace(p.Name)
		if p.DefaultProject != "" && old != p.DefaultProject {
			return CheckProject(p.DefaultProject)
		}
		return nil
	})
}
func (s *Store) Rename(id, name string) error {
	return s.Update(id, func(v *Preferences) { v.Name = name })
}
func (s *Store) Favorite(id string, on bool) error {
	return s.Update(id, func(v *Preferences) { v.Favorite = on })
}
func (s *Store) SetDefault(id, path string) error {
	return s.Update(id, func(v *Preferences) { v.DefaultProject = path })
}
func (s *Store) MarkLaunched(id string) error {
	return s.edit(id, func(p *Profile) error { p.LastLaunched = time.Now().UTC(); return nil })
}

// RecordLaunch commits history and the optional default together after handoff.
func (s *Store) RecordLaunch(id, path string, makeDefault bool, previous string) error {
	return s.RecordEditor(id, path, makeDefault, previous, Editor{})
}
func (s *Store) RecordEditor(id, path string, makeDefault bool, previous string, editor Editor) error {
	return s.transaction(func(c *catalog) error {
		p, err := find(c.Profiles, id)
		if err != nil {
			return err
		}
		path = filepath.Clean(path)
		if makeDefault && p.DefaultProject != previous {
			return errors.New("default changed elsewhere; refresh before replacing it")
		}
		if makeDefault {
			p.DefaultProject = path
		}
		p.Recent = append([]string{path}, without(p.Recent, path)...)
		p.LastLaunched = time.Now().UTC()
		p.Updated = p.LastLaunched
		c.record(p, path, editor)
		return nil
	})
}
func without(paths []string, path string) []string {
	return slices.DeleteFunc(paths, func(v string) bool { return strings.EqualFold(v, path) })
}
func (s *Store) AddRecent(id, path string) error {
	path = filepath.Clean(path)
	if err := CheckProject(path); err != nil {
		return err
	}
	return s.transaction(func(c *catalog) error {
		p, err := find(c.Profiles, id)
		if err != nil {
			return err
		}
		p.Recent = append([]string{path}, without(p.Recent, path)...)
		p.Updated = time.Now().UTC()
		c.addRecent(p, path)
		return nil
	})
}
func (s *Store) RemoveRecent(id, path string) error {
	return s.edit(id, func(p *Profile) error { p.Recent = without(p.Recent, path); return nil })
}
func (s *Store) ClearRecent(id string) error {
	return s.edit(id, func(p *Profile) error { p.Recent = nil; return nil })
}

func Search(ps []Profile, query string) []Profile {
	q := strings.ToUpper(strings.TrimSpace(query))
	var out []Profile
	for _, p := range ps {
		if strings.Contains(strings.ToUpper(p.Name+" "+p.Description+" "+p.Group+" "+p.GitHub), q) {
			out = append(out, p)
		}
	}
	return out
}

func Sort(ps []Profile, favoritesFirst bool) {
	slices.SortFunc(ps, func(a, b Profile) int {
		if favoritesFirst && a.Favorite != b.Favorite {
			if a.Favorite {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToUpper(a.Name), strings.ToUpper(b.Name))
	})
}
func ValidateAuthor(name, email string) error {
	if strings.ContainsAny(name+email, "\x00\r\n\t<>") || len(name) > 200 || len(email) > 254 || email != "" && (strings.Count(email, "@") != 1 || strings.Contains(email, " ") || strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@")) {
		return errors.New("enter a valid Git author name and email, or leave blank")
	}
	return nil
}
