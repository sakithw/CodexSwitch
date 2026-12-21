package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIndependentResolution(t *testing.T) {
	s := setup(t)
	profiles := seed(t, s, 100)
	seen := map[string]bool{}
	for _, p := range profiles {
		e, err := s.Resolve(p.ID)
		check(t, err)
		for _, path := range []string{e.CodexHome, e.UserData} {
			key := strings.ToLower(path)
			if seen[key] || filepath.Base(filepath.Dir(path)) != p.ID {
				t.Fatal("unexpected shared directory")
			}
			seen[key] = true
		}
	}
}

func TestDiagnosticBoundaries(t *testing.T) {
	s := setup(t)
	ps := seed(t, s, 2)
	id := ps[1].ID
	d, err := s.Inspect(id)
	check(t, err)
	if d.Prepared() || d.HomeOK || d.DataOK || !missing(d.Root) {
		t.Fatal("inspection prepared missing directories")
	}
	_, err = s.Prepare(ps[0].ID)
	check(t, err)
	e, err := s.Prepare(id)
	check(t, err)
	config := filepath.Join(e.CodexHome, "config.toml")
	const marker = "private-canary"
	check(t, os.WriteFile(config, []byte(marker), 0600))
	check(t, s.Remove(ps[0].ID))
	d, err = reopen(t, s).Inspect(id)
	check(t, err)
	if !d.Prepared() || d.Environment != e {
		t.Fatal("other profile affected")
	}
	data, err := os.ReadFile(config)
	check(t, err)
	if string(data) != marker {
		t.Fatal("modified config")
	}
	summary := d.Summary(true, false)
	for _, value := range []string{s.user, id, ps[1].Name, marker, "\\", "@"} {
		if strings.Contains(summary, value) {
			t.Fatal("personal details in summary")
		}
	}
	if !strings.Contains(summary, "isolation: unknown") {
		t.Fatal("misleading status")
	}
	check(t, os.Remove(e.UserData))
	d, err = s.Inspect(id)
	check(t, err)
	if d.Prepared() || d.DataOK {
		t.Fatal("missing directory undetected")
	}
	check(t, os.WriteFile(e.UserData, []byte(marker), 0600))
	_, err = s.Prepare(id)
	reject(t, err)
	_, err = s.Inspect(ps[0].ID)
	reject(t, err)
}
