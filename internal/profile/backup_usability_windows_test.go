package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportAcceptsOrdinaryText(t *testing.T) {
	s := setup(t)
	for _, name := range []string{"task-scheduler-app", "risk-management", "desk-support-team", `Home\Office`} {
		_, err := s.Create(Preferences{Name: name, Description: "Docs at https://example.com/guide"})
		check(t, err)
	}
	_, err := s.Export(t.TempDir(), Sections{Profiles: true})
	check(t, err)
}

func TestExportRejectsSecretsAndNamesTheItem(t *testing.T) {
	for _, bad := range []string{"ghp_abcdefgh1234", "key sk-abcdefghij12", "https://me:hunter2@example.com", `C:\Users\someone\notes`, `\\server\share`, "token: abc"} {
		s := setup(t)
		_, err := s.Create(Preferences{Name: "Work", Description: bad})
		check(t, err)
		_, err = s.Export(t.TempDir(), Sections{Profiles: true})
		if err == nil || !strings.Contains(err.Error(), "Work") {
			t.Fatal(bad, err)
		}
	}
}

func TestExportDriveRootProject(t *testing.T) {
	s := setup(t)
	root := filepath.VolumeName(t.TempDir()) + `\`
	check(t, s.SaveProject("", Project{Path: root}))
	_, err := s.Export(t.TempDir(), Sections{Projects: true})
	check(t, err)
}

func TestMergeSkipsFoldersLeftUnconnected(t *testing.T) {
	src, dst := setup(t), setup(t)
	base := t.TempDir()
	var paths []string
	for _, n := range []string{"here", "gone"} {
		p := filepath.Join(base, n)
		check(t, os.Mkdir(p, 0700))
		paths = append(paths, p)
	}
	_, err := src.Create(Preferences{Name: "Work", DefaultProject: paths[1]})
	check(t, err)
	check(t, src.ImportProjects(paths[:1]))
	file, err := src.Export(t.TempDir(), Sections{Profiles: true, Projects: true, Associations: true})
	check(t, err)
	pv, err := dst.Preview(file)
	check(t, err)
	local := t.TempDir()
	for i, f := range pv.Folders {
		if f.Name == "here" {
			check(t, pv.Connect(i, local))
		}
	}
	if pv.Unconnected() != 1 {
		t.Fatal(pv.Unconnected())
	}
	reject(t, dst.Restore(pv, true)) // replacing with an incomplete list would drop local references
	check(t, dst.Restore(pv, false))
	lib, ps, err := dst.ProjectSnapshot()
	check(t, err)
	if len(ps) != 1 || ps[0].DefaultProject != "" || len(lib.Items) != 1 || lib.Find(local) == nil {
		t.Fatal(ps, lib.Items)
	}
}
