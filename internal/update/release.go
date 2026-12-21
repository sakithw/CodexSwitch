package update

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

const (
	endpoint = "https://api.github.com/repos/sakithw/CodexSwitch/releases/latest"
	History  = "https://github.com/sakithw/CodexSwitch/releases"
)

var (
	ErrOffline     = errors.New("Offline or connection timed out")
	ErrUnavailable = errors.New("No public stable release. The repository may be private.")
	ErrAssets      = errors.New("Release assets missing or invalid")
	ErrResponse    = errors.New("Invalid GitHub response")
	ErrLimit       = errors.New("GitHub rate limit reached. Try later.")
	ErrCancel      = errors.New("Update cancelled")
)

type Progress func(done int)
type fetch func(context.Context, string, int, Progress) ([]byte, error)
type Release struct {
	Version, Notes string
	Date           time.Time
	Size           int
	Proof          Proof
}

func (r Release) Page() string {
	if !Stable(r.Version) {
		return History
	}
	return History + "/tag/" + r.Version
}
func asset(v, name string) string { return History + "/download/" + v + "/" + name }
func discover(ctx context.Context, get fetch, k ed25519.PublicKey, current string) (Release, error) {
	var r Release
	raw, e := get(ctx, endpoint, 1<<20, nil)
	if e != nil {
		return r, e
	}
	var data struct {
		Tag               string `json:"tag_name"`
		Body              string
		Published         time.Time `json:"published_at"`
		Draft, Prerelease bool
		Assets            []struct {
			Name  string
			URL   string `json:"browser_download_url"`
			Size  int
			State string
		}
	}
	if len(raw) > 1<<20 || json.Unmarshal(raw, &data) != nil || len(data.Tag) > 100 || parse(data.Tag) == nil {
		return r, ErrResponse
	}
	if data.Draft || data.Prerelease || !Stable(data.Tag) {
		return r, ErrUnavailable
	}
	if data.Published.IsZero() {
		return r, ErrResponse
	}
	r.Version = data.Tag
	r.Date = data.Published
	notes := strings.Join(strings.Fields(strings.Map(func(c rune) rune {
		if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) {
			return ' '
		}
		return c
	}, data.Body)), " ")
	r.Notes = fmt.Sprintf("%.300s", notes)
	if !newer(r.Version, current) {
		return r, nil
	}
	required := map[string]int{File: MaxSize, File + ".sig": 64, ManifestFile: 2048, ManifestFile + ".sig": 64, Sums: 128}
	sizes := map[string]int{}
	for _, a := range data.Assets {
		limit, ok := required[a.Name]
		if !ok {
			continue
		}
		if a.Size <= 0 || a.Size > limit || a.State != "uploaded" || sizes[a.Name] != 0 || a.URL != asset(r.Version, a.Name) {
			return Release{}, ErrAssets
		}
		sizes[a.Name] = a.Size
	}
	if len(sizes) != len(required) {
		return Release{}, ErrAssets
	}
	r.Size = sizes[File]
	if len(k) == 0 {
		return r, ErrConfig
	}
	for _, item := range []struct {
		name string
		dst  *[]byte
	}{{ManifestFile, &r.Proof.Manifest}, {ManifestFile + ".sig", &r.Proof.Signature}, {Sums, &r.Proof.Checksums}, {File + ".sig", &r.Proof.BinarySignature}} {
		b, e := get(ctx, asset(r.Version, item.name), sizes[item.name], nil)
		if e != nil {
			return Release{}, e
		}
		if len(b) != sizes[item.name] {
			return Release{}, ErrVerify
		}
		*item.dst = b
	}
	if e := r.Proof.verifyMetadata(k, r.Version, r.Size); e != nil {
		return Release{}, e
	}
	return r, nil
}
func download(ctx context.Context, get fetch, r Release, k ed25519.PublicKey, current string, progress Progress) ([]byte, error) {
	if !newer(r.Version, current) || r.Proof.verifyMetadata(k, r.Version, r.Size) != nil {
		return nil, ErrVerify
	}
	b, e := get(ctx, asset(r.Version, File), r.Size, progress)
	if e != nil {
		return nil, e
	}
	if ctx.Err() != nil {
		return nil, ErrCancel
	}
	if progress != nil {
		progress(-1)
	}
	if e = r.Proof.Verify(k, r.Version, b); e != nil {
		return nil, e
	}
	return b, nil
}
