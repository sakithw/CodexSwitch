package update

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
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
	if n, _ := Compare("v1.0.0+one", "v1.0.0+two"); n != 0 || newer("v2.0.0-rc", "v1.0.0") || newer("v1.0.0", "v1.0.1") || (!Stable(Version) && (Instance{Version: "v0.0.1"}).Eligible()) {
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
	manual := Release{Version: "v999.1.0", Date: time.Now(), Size: 1234}
	state, _, e := check(t.Context(), dir, true, func(context.Context) (Release, error) { return manual, nil })
	must(t, e)
	if got, ok := state.Offer(); !ok || got.Version != manual.Version || state.Success == 0 || !state.Disabled {
		t.Fatal("manual check failed")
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
	for _, v := range []string{endpoint} {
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
func TestDiscovery(t *testing.T) {
	v := "v2.1.0"
	current := "v1.0.0"
	assets := []map[string]any{{"state": "uploaded", "size": 4800000, "name": File, "browser_download_url": asset(v, File)}}
	meta := map[string]any{"tag_name": v, "assets": assets, "published_at": "2026-01-01T00:00:00Z", "body": "Sample\nnotes"}
	get := func(ctx context.Context, url string, max int) ([]byte, error) {
		if url != endpoint {
			t.Fatal("unexpected request")
		}
		return json.Marshal(meta)
	}
	ctx := t.Context()
	got, e := discover(ctx, get, current)
	if e != nil || got.Notes != "Sample notes" || got.Size != 4800000 {
		t.Fatal(got, e)
	}
	for _, installed := range []string{v, "v3.0.0"} {
		got, e = discover(ctx, get, installed)
		if e != nil || got.Size != 0 {
			t.Fatal(got, e)
		}
	}
	for _, field := range []string{"prerelease", "draft"} {
		meta[field] = true
		if _, e := discover(ctx, get, current); e != ErrUnavailable {
			t.Fatal(field)
		}
		delete(meta, field)
	}
	assets[0]["browser_download_url"] = "https://example.invalid/CodexSwitch.exe"
	if _, e = discover(ctx, get, current); e != ErrAssets {
		t.Fatal("external asset accepted")
	}
	meta["assets"] = assets[:0]
	if _, e = discover(ctx, get, current); e != ErrAssets {
		t.Fatal(e)
	}
	meta["tag_name"] = "v1.0"
	if _, e = discover(ctx, get, current); e != ErrResponse {
		t.Fatal(e)
	}
	for _, err := range []error{context.DeadlineExceeded, ErrOffline, ErrUnavailable} {
		_, e = discover(ctx, func(context.Context, string, int) ([]byte, error) { return nil, err }, current)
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
func BenchmarkDiscovery(b *testing.B) {
	raw := []byte(`{"tag_name":"v1.0.1","published_at":"2026-01-01T00:00:00Z","assets":[{"state":"uploaded","name":"CodexSwitch.exe","size":4700000,"browser_download_url":"https://github.com/sakithw/CodexSwitch/releases/download/v1.0.1/CodexSwitch.exe"}]}`)
	for b.Loop() {
		if _, e := discover(b.Context(), func(context.Context, string, int) ([]byte, error) { return raw, nil }, "v1.0.0"); e != nil {
			b.Fatal(e)
		}
	}
}
