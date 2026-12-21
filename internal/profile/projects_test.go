package profile

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestProjectLifecycle(t *testing.T) {
	s := setup(t)
	ps := seed(t, s, 2)
	a, b := ps[0].ID, ps[1].ID
	dir := filepath.Join(s.local, "වැඩ & project")
	check(t, os.Mkdir(dir, 0700))
	check(t, s.SaveProject("", Project{Path: dir}))
	reject(t, s.SaveProject("", Project{Path: strings.ToUpper(dir) + "\\"}))
	check(t, s.EditProject(dir, func(p *Project) { p.Assign(a); p.Assign(b); p.Preferred = b; p.Pinned = true; p.Favorite = true }))
	check(t, s.RecordLaunch(a, dir, true, ""))
	check(t, s.RecordLaunch(b, strings.ToUpper(dir), false, ""))
	l, err := reopen(t, s).Projects()
	check(t, err)
	p := l.Find(dir)
	if len(l.Items) != 1 || len(l.Recent) != 1 || p.Opened.IsZero() || p.Preferred != b || len(p.Profiles) != 2 {
		t.Fatal(l)
	}
	next := filepath.Join(s.local, "moved")
	check(t, os.Rename(dir, next))
	reject(t, CheckProject(dir))
	check(t, s.SaveProject(dir, Project{Name: "Renamed", Path: next}))
	pr, err := s.Get(a)
	check(t, err)
	if pr.DefaultProject != next || !slices.Equal(pr.Recent, []string{next}) {
		t.Fatal(pr)
	}
	check(t, s.Remove(b))
	l, err = s.Projects()
	check(t, err)
	if p = l.Find(next); p.Name != "Renamed" || !p.Favorite || !p.Pinned || p.Preferred != "" || !slices.Equal(p.Profiles, []string{a}) {
		t.Fatal(p)
	}
	check(t, s.RemoveProject(next))
	check(t, CheckProject(next))
	l, err = s.Projects()
	check(t, err)
	pr, err = s.Get(a)
	check(t, err)
	if len(l.Items)+len(l.Recent)+len(pr.Recent) > 0 || pr.DefaultProject != "" {
		t.Fatal("dangling reference")
	}
}
func TestMigrationAndHistory(t *testing.T) {
	s := setup(t)
	ps := seed(t, s, 2)
	a, b := t.TempDir(), t.TempDir()
	ps[0].DefaultProject = b
	ps[0].Recent = []string{a, b}
	ps[1].Recent = []string{b}
	check(t, atomicWrite(s.path("profiles.json"), catalog{Version: 1, Profiles: ps}))
	l, err := s.Projects()
	check(t, err)
	if len(l.Items) != 2 || len(l.Find(b).Profiles) != 2 || !l.Find(a).Opened.IsZero() {
		t.Fatal(l)
	}
	reject(t, s.SetLimit(0))
	check(t, s.SetLimit(1))
	check(t, s.RecordLaunch(ps[0].ID, b, false, ""))
	l, err = s.Projects()
	check(t, err)
	if !slices.Equal(l.Recent, []string{b}) {
		t.Fatal(l)
	}
	check(t, s.ForgetGlobal(b))
	p, err := s.Get(ps[0].ID)
	check(t, err)
	if !slices.Equal(p.Recent, []string{b}) {
		t.Fatal(p)
	}
	check(t, os.WriteFile(s.path("profiles.json"), []byte("{"), 0600))
	_, err = s.Projects()
	reject(t, err)
	check(t, s.Recover())
	l, err = s.Projects()
	check(t, err)
	if len(l.Items) != 2 || l.Limit != 1 {
		t.Fatal("library recovery")
	}
	check(t, os.Rename(s.data, s.data+".offline"))
	_, err = s.Projects()
	reject(t, err)
}
func TestProjectConcurrency(t *testing.T) {
	s := setup(t)
	done := make(chan error, 8)
	for range 8 {
		dir := t.TempDir()
		other := reopen(t, s)
		go func() { done <- other.SaveProject("", Project{Path: dir}) }()
	}
	for range 8 {
		check(t, <-done)
	}
	l, err := s.Projects()
	check(t, err)
	if len(l.Items) != 8 {
		t.Fatal(len(l.Items))
	}
}
func TestDiscovery(t *testing.T) {
	root := t.TempDir()
	for i, name := range []string{".git", "go.mod", "package.json", "pyproject.toml", "Cargo.toml", "pom.xml", "app.SLN", "x.code-workspace"} {
		d := filepath.Join(root, fmt.Sprint(i))
		check(t, os.Mkdir(d, 0700))
		check(t, os.WriteFile(filepath.Join(d, name), nil, 0600))
	}
	for _, name := range []string{"node_modules", "vendor", "build", ".cache", "a/b/c/d"} {
		check(t, os.MkdirAll(filepath.Join(root, name, ".git"), 0700))
	}
	paths, partial, err := DiscoverProjects(context.Background(), root)
	check(t, err)
	if partial || len(paths) != 8 {
		t.Fatal(paths)
	}
	s := setup(t)
	check(t, s.ImportProjects(append(paths, paths...)))
	l, err := s.Projects()
	check(t, err)
	if len(l.Items) != 8 {
		t.Fatal("duplicate discovery")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = DiscoverProjects(ctx, root)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	_, _, err = DiscoverProjects(ctx, filepath.VolumeName(root)+"\\")
	reject(t, err)
	if !ValidPath("\\\\server\\share\\project") || ValidPath("\\\\.\\pipe\\unsafe") || ValidPath("\\\\?\\C:\\unsafe") {
		t.Fatal("network or device path")
	}
}
func BenchmarkLibrary1000(b *testing.B) {
	s := setup(b)
	check(b, s.transaction(func(c *catalog) error {
		for i := range 1000 {
			c.Library.Items = append(c.Library.Items, Project{Name: fmt.Sprint(i), Path: filepath.Join(s.local, fmt.Sprint(i))})
		}
		return nil
	}))
	b.ResetTimer()
	for range b.N {
		l, err := s.Projects()
		check(b, err)
		if len(l.Items) != 1000 {
			b.Fatal(len(l.Items))
		}
	}
}
