package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSemVer(t *testing.T) {
	ordered := []string{"v0.10.0-dev", "v1.0.0-alpha", "v1.0.0-alpha.1", "v1.0.0-beta.2", "v1.0.0-beta.11", "v1.0.0-rc.1", "v1.0.0", "v1.0.1", "v1.1.0", "v1.10.0", "v2.0.0", "v100000000000000000000.0.0"}
	for i, v := range ordered {
		for j, w := range ordered {
			n, ok := Compare(v, w)
			if !ok || (n < 0) != (i < j) || (n == 0) != (i == j) {
				t.Fatal(v, w, n)
			}
		}
	}
	for _, v := range []string{"", "v1", "v01.1.0", "v1.0.1-01", "v1.1.1-", "v1.1.1+", "v1.1.1-rc..4", "v1.0.0/other", "1.0.0"} {
		if _, ok := Compare(v, Version); ok {
			t.Fatal(v)
		}
	}
	if n, _ := Compare("v1.0.0+one", "v1.0.0+two"); n != 0 || newer("v2.0.0-rc", "v1.0.0") || newer("v1.0.0", "v1.0.1") || (!Stable(Version) && CanInstall()) {
		t.Fatal("channel policy")
	}
}
func TestSchedule(t *testing.T) {
	now := time.Now().Unix()
	s := State{Attempt: now, Skipped: "v2.0.0", Later: now + 600, Remind: "v3.0.0"}
	if s.due(now, false) || !s.due(now+86400, false) || !s.due(now-90000, false) || !s.due(now, true) || s.Notify("v2.0.0", now) || s.Notify("v3.0.0", now) || !s.Notify("v3.0.0", now+700) || !s.Notify("v4.0.0", now) {
		t.Fatal(s)
	}
	dir := t.TempDir()
	calls := 0
	get := func(context.Context) (Release, error) { calls++; return Release{}, ErrOffline }
	for i := 0; i < 2; i++ {
		_, _, _ = check(t.Context(), dir, false, get)
	}
	if calls != 1 {
		t.Fatal("retry storm")
	}
	_, e := persist(dir, func(s *State) { s.Disabled = true; s.Attempt = 0 })
	must(t, e)
	_, _, _ = check(t.Context(), dir, false, get)
	if calls != 1 {
		t.Fatal("disabled check")
	}
	_, _, e = check(t.Context(), dir, true, func(context.Context) (Release, error) { return Release{}, status(429, "100", "") })
	if e == nil {
		t.Fatal("rate limit")
	}
	_, _, e = check(t.Context(), dir, true, get)
	if e != ErrLimit || calls != 1 {
		t.Fatal("ignored limit")
	}
	lock, e := lockFile(filepath.Join(dir, "discovery.lock"), true, false)
	must(t, e)
	defer lock.Close()
	_, _, e = check(t.Context(), dir, true, get)
	if e != ErrBusy {
		t.Fatal(e)
	}
}
func TestTransportPolicy(t *testing.T) {
	for _, v := range []string{"http://github.com/a", "https://github.com.evil.invalid/a", "https://github.com@evil.invalid/", "https://github.com:123/foo", "https://github.com/another/repo/releases/download/v1/a", "https://api.github.com/user", "https://release-assets.githubusercontent.com\\@invalid/"} {
		if _, e := destination(v); e == nil {
			t.Fatal(v)
		}
	}
	for _, v := range []string{endpoint, asset("v1.0.0", File), "https://release-assets.githubusercontent.com/github-production-release-asset/demo?x=2"} {
		_, e := destination(v)
		must(t, e)
	}
	for _, code := range []int{401, 404} {
		if status(code, "", "") != ErrUnavailable {
			t.Fatal(code)
		}
	}
	if status(403, "", "") == nil || status(503, "", "") != ErrOffline || status(400, "", "") != ErrResponse {
		t.Fatal("status")
	}
}
func TestSignedDiscovery(t *testing.T) {
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	must(t, e)
	b := make([]byte, 200)
	copy(b, "MZ")
	b[60] = 64
	copy(b[64:], "PE\x00\x00\x64\x86")
	b[86] = 2
	b[88] = 11
	b[89] = 2
	v := "v2.1.0"
	current := "v1.0.0"
	r := signed(t, v, b, key)
	p := r.Proof
	if p.Verify(trusted(), v, b) == nil {
		t.Fatal("test key trusted in production")
	}
	wrong, _, _ := ed25519.GenerateKey(rand.Reader)
	if p.Verify(wrong, v, b) == nil || p.Verify(pub, v, b[:199]) == nil || p.Verify(pub, current, b) == nil {
		t.Fatal("accepted invalid file")
	}
	tampered := bytes.Clone(b)
	tampered[190]++
	if p.Verify(pub, v, tampered) == nil {
		t.Fatal("modified executable")
	}
	for _, edit := range []func(*Proof){
		func(p *Proof) { p.Signature = nil }, func(p *Proof) { p.BinarySignature = nil }, func(p *Proof) { p.Checksums = []byte("bad") },
		func(p *Proof) { p.Manifest = []byte("{") }, func(p *Proof) { p.Manifest = append(p.Manifest, ' ') },
	} {
		q := p
		edit(&q)
		if q.Verify(pub, v, b) == nil {
			t.Fatal("invalid proof")
		}
	}
	for _, edit := range []func(*Manifest){
		func(m *Manifest) { m.Application = "Other" }, func(m *Manifest) { m.Platform = "windows-arm64" }, func(m *Manifest) { m.Size++ }, func(m *Manifest) { m.Filename = "../other.exe" }, func(m *Manifest) { m.SHA256 = strings.Repeat("0", 64) },
	} {
		q := p
		m, e := Describe(v, b)
		must(t, e)
		edit(&m)
		q.Manifest = m.Bytes()
		q.Signature = ed25519.Sign(key, q.Manifest)
		q.Checksums = m.Checksums()
		if q.Verify(pub, v, b) == nil {
			t.Fatal("accepted inconsistent signed metadata")
		}
	}
	items := map[string][]byte{}
	assets := []map[string]any{}
	for name, data := range map[string][]byte{File: b, File + ".sig": p.BinarySignature, ManifestFile: p.Manifest, ManifestFile + ".sig": p.Signature, Sums: p.Checksums} {
		url := asset(v, name)
		assets = append(assets, map[string]any{"state": "uploaded", "size": len(data), "name": name, "browser_download_url": url})
		items[url] = data
	}
	meta := map[string]any{"tag_name": v, "assets": assets, "published_at": "2026-01-01T00:00:00Z", "body": "Sample\nnotes"}
	reads := 0
	get := func(ctx context.Context, url string, max int, progress Progress) ([]byte, error) {
		if url == endpoint {
			return json.Marshal(meta)
		}
		if url == asset(v, File) {
			reads++
		}
		return items[url], nil
	}
	ctx := t.Context()
	for _, installed := range []string{v, "v3.0.0"} {
		latest, e := discover(ctx, get, pub, installed)
		if e != nil || latest.Size != 0 || newer(latest.Version, installed) {
			t.Fatal("unexpected update offer")
		}
	}
	got, e := discover(ctx, get, pub, current)
	must(t, e)
	if reads != 0 || got.Notes != "Sample notes" {
		t.Fatal("discovery downloaded payload")
	}
	_, e = download(ctx, get, got, pub, current, nil)
	must(t, e)
	for _, version := range []string{v, "v3.0.0"} {
		if _, e = download(ctx, get, got, pub, version, nil); e == nil {
			t.Fatal("downgrade")
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = download(cancelled, get, got, pub, current, nil); e != ErrCancel {
		t.Fatal(e)
	}
	items[asset(v, File)] = b[:140]
	if _, e = download(ctx, get, got, pub, current, nil); e != ErrVerify {
		t.Fatal(e)
	}
	for _, field := range []string{"prerelease", "draft"} {
		meta[field] = true
		if _, e := discover(ctx, get, pub, current); e != ErrUnavailable {
			t.Fatal(field)
		}
		delete(meta, field)
	}
	meta["assets"] = assets[:2]
	if _, e = discover(ctx, get, pub, current); e != ErrAssets {
		t.Fatal(e)
	}
	meta["tag_name"] = "v1.0"
	if _, e = discover(ctx, get, pub, current); e != ErrResponse {
		t.Fatal(e)
	}
	for _, err := range []error{context.DeadlineExceeded, ErrOffline, ErrUnavailable} {
		_, e = discover(ctx, func(context.Context, string, int, Progress) ([]byte, error) { return nil, err }, pub, current)
		if !errors.Is(e, err) {
			t.Fatal(e)
		}
	}
}
func TestWriteDeniedFixture(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, File)
	must(t, put(target, []byte("existing")))
	held, e := pin(target)
	must(t, e)
	defer held.Close()
	other := filepath.Join(dir, next)
	must(t, put(other, []byte("candidate")))
	if move(other, target) == nil || !identical(target, []byte("existing")) {
		t.Fatal("overwrote read-only target")
	}
}
