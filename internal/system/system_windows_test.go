package system

import (
	"bytes"
	"crypto/sha256"
	"path/filepath"
	"strings"
	"testing"
)

func TestSHA256MatchesStandardLibrary(t *testing.T) {
	for _, n := range []int{0, 1, 55, 56, 64, 65, 1000, 5_000_000} {
		data := bytes.Repeat([]byte{0xa5}, n)
		if SHA256(data) != sha256.Sum256(data) {
			t.Fatalf("wrong digest for %d bytes", n)
		}
	}
	if SHA256(nil) != sha256.Sum256(nil) {
		t.Fatal("wrong digest for nil")
	}
}

func TestRandomFillsDistinctValues(t *testing.T) {
	seen := map[[16]byte]bool{{}: true}
	for range 1000 {
		var id [16]byte
		Random(id[:])
		if seen[id] {
			t.Fatal("repeated or empty identifier")
		}
		seen[id] = true
	}
}

// A portable program may run beside untrusted downloads. Never search its folder.
func TestDLLUsesSystemDirectory(t *testing.T) {
	name := DLL("bcrypt.dll").Name
	if !filepath.IsAbs(name) || !strings.EqualFold(filepath.Base(filepath.Dir(name)), "System32") {
		t.Fatalf("unexpected library path %q", name)
	}
}
