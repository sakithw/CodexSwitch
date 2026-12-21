package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Transfer data never embeds a live profile, editor environment or project.
type Sections struct{ Preferences, Profiles, Colors, Favorites, Groups, Projects, Associations, Keys, Usernames, Paths bool }
type Display struct {
	Name, Description, Color, Symbol, Group, Username string
	Order                                             int
	Favorite                                          bool
}
type Folder struct {
	Name, Hint         string
	Favorite, Pinned   bool
	Assigned, Defaults []int
	Preferred          int
}
type Archive struct {
	Format    string
	Version   int
	Include   Sections
	Options   Options
	Shortcuts [3]string
	People    []Display
	Folders   []Folder
}

const backupFormat = "CodexSwitch metadata"

var badBackup = errors.New("invalid or unsafe backup metadata")

// Token prefixes need a word boundary so names such as "task-scheduler" pass.
// A web address is rejected only when it carries credentials.
var (
	secretText = regexp.MustCompile(`(?i)(\b(github_pat_|gh[pousr]_[a-z0-9]{8}|sk-[a-z0-9_-]{10})|bearer\s|password\s*[:=]|token\s*[:=]|api[_ -]?key\s*[:=]|-----begin|://[^/\s]*@|eyJ[a-z0-9_-]{12}\.)`)
	localPath  = regexp.MustCompile(`(?i)(\b[a-z]:[\\/]|\\\\[^\\\s])`)
)

// unsafeItem identifies what to edit without repeating the rejected text.
func unsafeItem(kind string, index int, name string) error {
	label := fmt.Sprintf("%s %d", kind, index+1)
	if safeField(name) && !localPath.MatchString(name) {
		label = fmt.Sprintf("%s %q", kind, name)
	}
	return fmt.Errorf("%w: %s has text that looks like a secret or a local path", badBackup, label)
}

func safeField(s string) bool {
	return utf8.ValidString(s) && !secretText.MatchString(s) && !strings.ContainsAny(s, "\x00\r\n")
}
func (a Archive) validate() error {
	if a.Format != backupFormat || a.Version != 1 || len(a.People) > 10000 || len(a.Folders) > 50000 {
		return badBackup
	}
	inc := a.Include
	if !inc.Preferences && a.Options != (Options{}) || !inc.Keys && a.Shortcuts != [3]string{} {
		return badBackup
	}
	if !inc.Preferences && !inc.Profiles && !inc.Projects && !inc.Keys {
		return badBackup
	}
	if !inc.Profiles && len(a.People) > 0 || !inc.Projects && len(a.Folders) > 0 || inc.Associations && (!inc.Projects || !inc.Profiles) {
		return badBackup
	}
	if err := (Settings{Version: 1, Options: a.Options, Keys: a.Shortcuts}).Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for n, v := range a.People {
		for _, text := range []string{v.Name, v.Description, v.Group} {
			if !safeField(text) || localPath.MatchString(text) {
				return unsafeItem("profile", n, v.Name)
			}
		}
		if !inc.Colors && v.Color != "" || !inc.Groups && v.Group != "" || !inc.Favorites && v.Favorite || !safeField(v.Username) {
			return badBackup
		}
		key := strings.ToUpper(v.Name)
		if strings.TrimSpace(v.Name) != v.Name || v.Name == "" || seen[key] || !validStyle(Preferences{Group: v.Group, Symbol: v.Symbol, Order: v.Order}) || v.Color != "" && !colorPattern.MatchString(v.Color) || v.Username != "" && (!inc.Usernames || !username.MatchString(v.Username) || strings.Trim(v.Username, "-") != v.Username || strings.Contains(v.Username, "--")) {
			return badBackup
		}
		seen[key] = true
	}
	defaults := map[int]bool{}
	paths := map[string]bool{}
	for n, f := range a.Folders {
		if !safeField(f.Name) || localPath.MatchString(f.Name) {
			return unsafeItem("project", n, f.Name)
		}
		if !inc.Favorites && (f.Favorite || f.Pinned) {
			return badBackup
		}
		if strings.TrimSpace(f.Name) == "" {
			return badBackup
		}
		if f.Hint != "" {
			k := strings.ToUpper(f.Hint)
			if !inc.Paths || !ValidPath(f.Hint) || len(filepath.VolumeName(f.Hint)) != 2 || !safeField(f.Hint) || paths[k] {
				return badBackup
			}
			paths[k] = true
		}
		if !inc.Associations && (len(f.Assigned)+len(f.Defaults) > 0 || f.Preferred != 0) {
			return badBackup
		}
		ids := map[int]bool{}
		for _, i := range f.Assigned {
			if i < 1 || i > len(a.People) || ids[i] {
				return badBackup
			}
			ids[i] = true
		}
		if f.Preferred != 0 && !ids[f.Preferred] {
			return badBackup
		}
		for _, i := range f.Defaults {
			if !ids[i] || defaults[i] {
				return badBackup
			}
			defaults[i] = true
		}
	}
	return nil
}
func (s *Store) Export(dir string, inc Sections) (string, error) {
	var a Archive
	err := s.locked(func() error {
		c, err := s.load()
		if err != nil {
			return err
		}
		var cfg Settings
		if err = read(s.path("settings.json"), &cfg); err != nil {
			return err
		}
		inc.Associations = inc.Associations && inc.Profiles && inc.Projects
		a = Archive{Format: backupFormat, Version: 1, Include: inc}
		if inc.Preferences {
			a.Options = cfg.Options
		}
		if inc.Keys {
			a.Shortcuts = cfg.Shortcuts()
		}
		index := map[string]int{}
		if inc.Profiles {
			for i, p := range c.Profiles {
				index[p.ID] = i + 1
				v := Display{Name: p.Name, Description: p.Description, Symbol: p.Symbol, Order: p.Order}
				if inc.Groups {
					v.Group = p.Group
				}
				if inc.Colors {
					v.Color = p.Color
				}
				if inc.Favorites {
					v.Favorite = p.Favorite
				}
				if inc.Usernames {
					v.Username = p.GitHub
				}
				a.People = append(a.People, v)
			}
		}
		if inc.Projects {
			for _, p := range c.Library.Items {
				f := Folder{Name: p.Name}
				// A drive root is named after its path, which must not be exported.
				if f.Name == `\` || localPath.MatchString(f.Name) {
					f.Name = "Drive " + strings.ToUpper(p.Path[:1])
				}
				if inc.Paths && len(filepath.VolumeName(p.Path)) == 2 {
					f.Hint = p.Path
				}
				if inc.Favorites {
					f.Favorite = p.Favorite
					f.Pinned = p.Pinned
				}
				if inc.Associations {
					for _, id := range p.Profiles {
						n := index[id]
						f.Assigned = append(f.Assigned, n)
						if strings.EqualFold(c.Profiles[n-1].DefaultProject, p.Path) {
							f.Defaults = append(f.Defaults, n)
						}
					}
					f.Preferred = index[p.Preferred]
				}
				a.Folders = append(a.Folders, f)
			}
		}
		return a.validate()
	})
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(a)
	if err != nil || len(raw) > 8<<20 {
		return "", badBackup
	}
	file, err := os.CreateTemp(dir, "CodexSwitch-"+time.Now().Format("20060102")+"-*.json")
	if err != nil {
		return "", err
	}
	path := file.Name()
	_, err = file.Write(raw)
	if err == nil {
		err = file.Sync()
	}
	if e := file.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}

// Selected paths are kept outside the JSON schema. A hint is never used
// in a filesystem call, even for an availability check.
type Preview struct {
	Archive
	local      map[int]string
	Duplicates int
}

func (s *Store) Preview(path string) (*Preview, error) {
	if !strings.EqualFold(filepath.Ext(path), ".json") {
		return nil, badBackup
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return nil, badBackup
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, (8<<20)+1))
	if err != nil || len(raw) > 8<<20 || !utf8.Valid(raw) {
		return nil, badBackup
	}
	p := &Preview{local: map[int]string{}}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&p.Archive) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, badBackup
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	ps, err := s.List()
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, old := range ps {
		names[strings.ToUpper(old.Name)] = true
	}
	for _, v := range p.People {
		if names[strings.ToUpper(v.Name)] {
			p.Duplicates++
		}
	}
	return p, nil
}
func (p *Preview) Detach()                { p.local = maps.Clone(p.local) }
func (p *Preview) Connected(i int) string { return p.local[i] }
func (p *Preview) Connect(i int, path string) error {
	if i < 0 || i >= len(p.Folders) {
		return badBackup
	}
	for j, other := range p.local {
		if i != j && strings.EqualFold(path, other) {
			return errors.New("folder already assigned")
		}
	}
	if err := CheckProject(path); err != nil {
		return err
	}
	p.local[i] = path
	return nil
}

type checkpoint struct {
	Settings Settings
	Catalog  catalog
}

func (s *Store) rollbackPending() error {
	path := s.path("restore.pending")
	if missing(path) {
		return nil
	}
	var v checkpoint
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &v) != nil || v.Settings.Validate() != nil || v.Catalog.Version != 1 || v.Catalog.Library == nil || validate(v.Catalog.Profiles) != nil || v.Catalog.validateLibrary() != nil {
		return errors.New("interrupted restore needs manual recovery")
	}
	if err = atomicWrite(s.path("profiles.json"), v.Catalog); err != nil {
		return err
	}
	if err = atomicWrite(s.path("settings.json"), v.Settings); err != nil {
		return err
	}
	return os.Remove(path)
}

func (s *Store) Restore(p *Preview, replace bool) error {
	if p == nil || p.validate() != nil {
		return badBackup
	}
	// Merge may skip folders that are not available here. Replace may not,
	// because an incomplete list would drop local references.
	for i := range p.Folders {
		if path := p.local[i]; path == "" && !replace {
			continue
		} else if err := CheckProject(path); err != nil {
			return errors.New("reconnect every project before restoring")
		}
	}
	return s.locked(func() error {
		c, err := s.load()
		if err != nil {
			return err
		}
		var cfg Settings
		if err = read(s.path("settings.json"), &cfg); err != nil {
			return err
		}
		prior, err := json.Marshal(checkpoint{cfg, c})
		if err != nil {
			return err
		}
		inc := p.Include
		if inc.Preferences {
			cfg.Options = p.Options
			cfg.Last = Session{}
			cfg.Tray = false
			cfg.SkipProfilePrompt = false
			cfg.SkipProjectPrompt = false
		}
		if inc.Keys {
			cfg.Keys = p.Shortcuts
		}
		if replace && (inc.Profiles || inc.Projects) {
			cfg.Last = Session{}
		}
		existing := map[string]Profile{}
		for _, old := range c.Profiles {
			existing[strings.ToUpper(old.Name)] = old
		}
		if replace && inc.Profiles {
			c.Profiles = []Profile{}
		}
		ids := []string{""}
		for _, v := range p.People {
			old, exists := existing[strings.ToUpper(v.Name)]
			if exists && !replace {
				ids = append(ids, old.ID)
				continue
			}
			item := old
			if !exists {
				item = fresh(Preferences{Name: v.Name})
			}
			item.Name = v.Name
			item.Description = v.Description
			item.Symbol = v.Symbol
			item.Order = v.Order
			if inc.Groups {
				item.Group = v.Group
			}
			if inc.Colors && v.Color != "" {
				item.Color = v.Color
			}
			if inc.Favorites {
				item.Favorite = v.Favorite
			}
			if inc.Usernames {
				item.GitHub = v.Username
			}
			c.Profiles = append(c.Profiles, item)
			ids = append(ids, item.ID)
		}
		if replace && inc.Projects {
			c.Library = &Library{Version: 1, Limit: c.Library.Limit}
			for i := range c.Profiles {
				c.Profiles[i].DefaultProject = ""
				c.Profiles[i].Recent = nil
			}
		}
		for n, f := range p.Folders {
			path := p.local[n]
			if path == "" {
				continue
			}
			v := c.Library.ensure(path)
			if v.Name == filepath.Base(path) || replace {
				v.Name = f.Name
			}
			if inc.Favorites {
				v.Pinned = v.Pinned || f.Pinned
				v.Favorite = v.Favorite || f.Favorite
			}
			for _, i := range f.Assigned {
				v.Assign(ids[i])
			}
			if v.Preferred == "" {
				v.Preferred = ids[f.Preferred]
			}
			for _, i := range f.Defaults {
				pr, e := find(c.Profiles, ids[i])
				if e != nil {
					return e
				}
				if pr.DefaultProject == "" {
					pr.DefaultProject = path
				}
			}
		}
		c.syncDefaults()
		if err = validate(c.Profiles); err != nil {
			return err
		}
		if err = c.validateLibrary(); err != nil {
			return err
		}
		if err = cfg.Validate(); err != nil {
			return err
		}
		backup := s.backup(fmt.Sprintf("before-import-%d.json", time.Now().UnixNano()))
		if err = atomicWrite(backup, json.RawMessage(prior)); err != nil {
			return err
		}
		journal := s.path("restore.pending")
		if err = atomicWrite(journal, json.RawMessage(prior)); err != nil {
			return err
		}
		if err = atomicWrite(s.path("profiles.json"), c); err == nil {
			err = atomicWrite(s.path("settings.json"), cfg)
		}
		if err == nil {
			err = os.Remove(journal)
		}
		if err != nil {
			return errors.Join(err, s.rollbackPending())
		}
		return nil
	})
}

// Unconnected counts projects that have no locally chosen folder yet.
func (p *Preview) Unconnected() int { return len(p.Folders) - len(p.local) }
