package profile

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Library struct {
	Version int       `json:"version"`
	Items   []Project `json:"items"`
	Recent  []string  `json:"recent,omitempty"`
	Limit   int       `json:"limit"`
}

type Project struct {
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Favorite  bool      `json:"favorite,omitempty"`
	Pinned    bool      `json:"pinned,omitempty"`
	Profiles  []string  `json:"profiles,omitempty"`
	Preferred string    `json:"preferred,omitempty"`
	Opened    time.Time `json:"opened,omitzero"`
	Editors   []Editor  `json:"editors,omitempty"`
}

// A process identity is only a hint until checked against the running OS.
type Editor struct {
	Profile string `json:"profile"`
	PID     uint32 `json:"pid"`
	Created int64  `json:"created"`
}

func normalVolume(path string) bool {
	v := filepath.VolumeName(path)
	if len(v) == 2 {
		return v[1] == ':' && ((v[0] >= 'A' && v[0] <= 'Z') || (v[0] >= 'a' && v[0] <= 'z'))
	}
	if !strings.HasPrefix(v, "\\\\") || strings.ContainsAny(v[2:], ":?*\"<>|\x00") {
		return false
	}
	host, share, ok := strings.Cut(v[2:], "\\")
	return ok && host != "" && host != "." && host != ".." && share != "" && share != "." && share != ".."
}

func (l Library) Find(path string) *Project {
	for i := range l.Items {
		if strings.EqualFold(l.Items[i].Path, path) {
			return &l.Items[i]
		}
	}
	return nil
}

func (l *Library) ensure(path string) *Project {
	if p := l.Find(path); p != nil {
		return p
	}
	name := filepath.Base(path)
	if name == "\\" || name == "." {
		name = path
	}
	l.Items = append(l.Items, Project{Name: name, Path: path})
	return &l.Items[len(l.Items)-1]
}
func (p *Project) Assign(id string) {
	if !slices.Contains(p.Profiles, id) {
		p.Profiles = append(p.Profiles, id)
	}
}

func (c *catalog) migrate() {
	c.Library = &Library{Version: 1, Limit: 20}
	// Older metadata only records order per profile. Interleave by rank
	// without inventing timestamps or choosing a preferred identity.
	for i := range c.Profiles {
		p := &c.Profiles[i]
		c.Library.Limit = max(c.Library.Limit, len(p.Recent))
		for _, path := range p.Recent {
			c.Library.ensure(path).Assign(p.ID)
		}
	}
	for rank := 0; ; rank++ {
		found := false
		for _, p := range c.Profiles {
			if rank < len(p.Recent) {
				found = true
				path := p.Recent[rank]
				if !slices.ContainsFunc(c.Library.Recent, func(v string) bool { return strings.EqualFold(path, v) }) {
					c.Library.Recent = append(c.Library.Recent, path)
				}
			}
		}
		if !found {
			break
		}
	}
	c.Library.Limit = max(c.Library.Limit, len(c.Library.Recent))
	c.syncDefaults()
}

func (c *catalog) syncDefaults() {
	ids := map[string]bool{}
	for _, p := range c.Profiles {
		ids[p.ID] = true
		if p.DefaultProject != "" {
			c.Library.ensure(p.DefaultProject).Assign(p.ID)
		}
	}
	for i := range c.Library.Items {
		p := &c.Library.Items[i]
		p.Profiles = slices.DeleteFunc(p.Profiles, func(id string) bool { return !ids[id] })
		if !ids[p.Preferred] {
			p.Preferred = ""
		}
		p.Editors = slices.DeleteFunc(p.Editors, func(e Editor) bool { return !ids[e.Profile] })
	}
}

func (c *catalog) validateLibrary() error {
	l := c.Library
	if l.Version != 1 {
		return ErrVersion
	}
	if l.Limit < 1 {
		return errors.New("invalid history limit")
	}
	paths := map[string]bool{}
	ids := map[string]bool{}
	for _, p := range c.Profiles {
		ids[p.ID] = true
	}
	for _, p := range l.Items {
		k := strings.ToUpper(p.Path)
		if !ValidPath(p.Path) || paths[k] || strings.TrimSpace(p.Name) == "" || !utf8.ValidString(p.Name) || strings.ContainsAny(p.Name, "\x00\r\n") {
			return errors.New("invalid or duplicate project")
		}
		paths[k] = true
		seen := map[string]bool{}
		for _, id := range p.Profiles {
			if !ids[id] || seen[id] {
				return errors.New("invalid project assignment")
			}
			seen[id] = true
		}
		if p.Preferred != "" && !seen[p.Preferred] {
			return errors.New("assign the preferred profile first")
		}
		for _, e := range p.Editors {
			if !ids[e.Profile] || e.PID == 0 || e.Created == 0 {
				return errors.New("invalid editor reference")
			}
		}
	}
	for _, path := range l.Recent {
		k := strings.ToUpper(path)
		if !paths[k] {
			return errors.New("invalid recent project")
		}
		delete(paths, k)
	}
	return nil
}

func (s *Store) Projects() (Library, error) {
	l, _, err := s.ProjectSnapshot()
	return l, err
}

// ProjectSnapshot reads the library and its profile references under one lock.
func (s *Store) ProjectSnapshot() (Library, []Profile, error) {
	var l Library
	var ps []Profile
	err := s.locked(func() error {
		c, err := s.load()
		if err == nil {
			l = *c.Library
			ps = c.Profiles
		}
		return err
	})
	return l, ps, err
}

func (s *Store) ImportProjects(paths []string) error {
	clean := make([]string, len(paths))
	for i, path := range paths {
		clean[i] = filepath.Clean(path)
		if err := CheckProject(clean[i]); err != nil {
			return err
		}
	}
	return s.transaction(func(c *catalog) error {
		seen := map[string]bool{}
		for _, p := range c.Library.Items {
			seen[strings.ToUpper(p.Path)] = true
		}
		for _, path := range clean {
			key := strings.ToUpper(path)
			if !seen[key] {
				c.Library.Items = append(c.Library.Items, Project{Name: filepath.Base(path), Path: path})
				seen[key] = true
			}
		}
		return nil
	})
}

// An empty original adds a new folder. Moving a reference updates all
// matching defaults and history in the same transaction, without moving files.
func (s *Store) SaveProject(original string, v Project) error {
	v.Path = filepath.Clean(v.Path)
	v.Name = strings.TrimSpace(v.Name)
	if original == "" || v.Path != original {
		if err := CheckProject(v.Path); err != nil {
			return err
		}
	}
	return s.transaction(func(c *catalog) error {
		l := c.Library
		if l.Find(v.Path) != nil && !strings.EqualFold(original, v.Path) {
			return errors.New("project already in library")
		}
		if original == "" {
			if v.Name == "" {
				v.Name = filepath.Base(v.Path)
			}
			l.Items = append(l.Items, v)
			return nil
		}
		p := l.Find(original)
		if p == nil {
			return errors.New("project changed elsewhere, refresh the library")
		}
		p.Name = v.Name
		if v.Path != original {
			c.replacePath(original, v.Path)
			p.Path = v.Path
			p.Editors = nil
		}
		return nil
	})
}

func (c *catalog) replacePath(old, next string) {
	replace := func(paths []string) []string {
		if next == "" {
			return without(paths, old)
		}
		for i, path := range paths {
			if strings.EqualFold(path, old) {
				paths[i] = next
			}
		}
		return paths
	}
	c.Library.Recent = replace(c.Library.Recent)
	for i := range c.Profiles {
		p := &c.Profiles[i]
		if strings.EqualFold(p.DefaultProject, old) {
			p.DefaultProject = next
		}
		p.Recent = replace(p.Recent)
	}
}

func (s *Store) RemoveProject(path string) error {
	return s.transaction(func(c *catalog) error {
		l := c.Library
		if l.Find(path) == nil {
			return errors.New("project no longer exists")
		}
		l.Items = slices.DeleteFunc(l.Items, func(p Project) bool { return strings.EqualFold(path, p.Path) })
		c.replacePath(path, "")
		return nil
	})
}

func (s *Store) EditProject(path string, edit func(*Project)) error {
	return s.transaction(func(c *catalog) error {
		p := c.Library.Find(path)
		if p == nil {
			return errors.New("project no longer exists")
		}
		old := p.Path
		edit(p)
		if p.Path != old {
			return errors.New("use Locate to change a folder")
		}
		for _, pr := range c.Profiles {
			if strings.EqualFold(pr.DefaultProject, path) && !slices.Contains(p.Profiles, pr.ID) {
				return errors.New("change this profile's default before unassigning it")
			}
		}
		return nil
	})
}

func (c *catalog) addRecent(p *Profile, path string) {
	l := c.Library
	l.ensure(path).Assign(p.ID)
	l.Recent = append([]string{path}, without(l.Recent, path)...)
	l.Recent = l.Recent[:min(l.Limit, len(l.Recent))]
	p.Recent = p.Recent[:min(l.Limit, len(p.Recent))]
}
func (c *catalog) record(p *Profile, path string, e Editor) {
	c.addRecent(p, path)
	v := c.Library.Find(path)
	v.Opened = p.LastLaunched
	if e.PID != 0 && e.Created != 0 {
		e.Profile = p.ID
		v.Editors = slices.DeleteFunc(v.Editors, func(x Editor) bool { return x.Profile == p.ID })
		v.Editors = append(v.Editors, e)
	}
}
func (s *Store) ForgetGlobal(path string) error {
	return s.transaction(func(c *catalog) error {
		if path == "" {
			c.Library.Recent = nil
		} else {
			c.Library.Recent = without(c.Library.Recent, path)
		}
		return nil
	})
}
func (s *Store) SetLimit(n int) error {
	if n < 1 || n > 1000 {
		return errors.New("choose a history limit from 1 to 1000")
	}
	return s.transaction(func(c *catalog) error {
		l := c.Library
		l.Limit = n
		l.Recent = l.Recent[:min(n, len(l.Recent))]
		for i := range c.Profiles {
			p := &c.Profiles[i]
			p.Recent = p.Recent[:min(n, len(p.Recent))]
		}
		return nil
	})
}
