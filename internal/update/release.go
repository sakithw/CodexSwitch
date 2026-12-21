package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

const (
	File     = "CodexSwitch.exe"
	MaxSize  = 10_000_000
	Latest   = History + "/latest"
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

type fetch func(context.Context, string, int) ([]byte, error)
type Release struct {
	Version, Notes string
	Date           time.Time
	Size           int
}

func (r Release) Page() string {
	if !Stable(r.Version) {
		return History
	}
	return History + "/tag/" + r.Version
}
func asset(v, name string) string { return History + "/download/" + v + "/" + name }
func discover(ctx context.Context, get fetch, current string) (Release, error) {
	var r Release
	raw, e := get(ctx, endpoint, 1<<20)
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
	for _, a := range data.Assets {
		if a.Name != File {
			continue
		}
		if r.Size != 0 || a.URL != asset(r.Version, File) || a.State != "uploaded" || a.Size < 128 || a.Size > MaxSize {
			return Release{}, ErrAssets
		}
		r.Size = a.Size
	}
	if r.Size == 0 {
		return Release{}, ErrAssets
	}
	return r, nil
}
