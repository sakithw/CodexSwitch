package github

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"codexswitch/internal/profile"
)

type Identity struct{ Name, Email string }

func (i Identity) String() string {
	if i.Name == "" && i.Email == "" {
		return "Unset"
	}
	return Safe(i.Name) + " <" + Safe(i.Email) + ">"
}
func (i Identity) Valid() bool {
	s := i.Name + i.Email
	return strings.TrimSpace(i.Name) != "" && i.Email != "" && profile.ValidateAuthor(i.Name, i.Email) == nil && Safe(s) == s
}

type Status struct {
	Path, Name, Origin, Branch, Tracking, Last string
	Local, Effective                           Identity
	Changes                                    []string
}

var ErrFolder = errors.New("select the root of a trusted Git working tree")
var ErrDestination = errors.New("choose a new folder under an existing local directory")
var ErrUnsafe = errors.New("custom repository filters or transport settings require manual review in Git")

func (c Client) git(ctx context.Context, dir string, network bool, progress func(string), args ...string) (string, error) {
	if c.Git == "" {
		return "", ErrGit
	}
	opts := []string{"--no-pager", "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false", "-c", "submodule.recurse=false", "-c", "maintenance.auto=false", "-c", "core.quotePath=false", "-c", "filter.lfs.process=", "-c", "filter.lfs.clean=", "-c", "filter.lfs.smudge=", "-c", "filter.lfs.required=false"}
	if network {
		opts = append(opts, "-c", "credential.helper=", "-c", "credential.helper=manager", "-c", "http.followRedirects=false", "-c", "http.sslVerify=true")
	}
	if dir != "" {
		opts = append(opts, "-C", dir)
	}
	opts = append(opts, args...)
	if c.mock != nil {
		return c.mock(ctx, c.Git, opts)
	}
	return run(ctx, c.Git, opts, network, progress)
}

func (c Client) guard(ctx context.Context, path string, transport bool) error {
	if c.Git == "" {
		return ErrGit
	}
	if !profile.ValidPath(path) {
		return ErrFolder
	}
	if _, err := os.Lstat(filepath.Join(path, ".git")); err != nil {
		return ErrFolder
	}
	top, err := c.git(ctx, path, false, nil, "rev-parse", "--show-toplevel")
	if err != nil || !strings.EqualFold(filepath.Clean(top), path) {
		return ErrFolder
	}
	// Don't invoke configured clean/smudge drivers while inspecting files.
	keys, err := c.git(ctx, path, false, nil, "config", "--name-only", "--get-regexp", `^(filter\..*\.(clean|smudge|process)|core\.worktree)$`)
	if err != nil {
		return err
	}
	for _, key := range strings.Split(keys, "\n") {
		if key != "" && key != "filter.lfs.clean" && key != "filter.lfs.smudge" && key != "filter.lfs.process" {
			return ErrUnsafe
		}
	}
	if transport {
		keys, err = c.git(ctx, path, true, nil, "config", "--name-only", "--get-regexp", `^(url\.|http\.|credential\.|remote\.origin\.(proxy|uploadpack|vcs|receivepack)|core\.askpass|include)`)
		if err != nil {
			return err
		}
		// Only command line defaults are allowed in addition to the origin URL.
		for _, k := range strings.Split(keys, "\n") {
			switch strings.ToLower(k) {
			case "", "credential.helper", "http.followredirects", "http.sslverify":
			default:
				return ErrUnsafe
			}
		}
	}
	return ctx.Err()
}

func originURL(s string) string {
	if strings.HasPrefix(s, "git@github.com:") {
		s = "https://github.com/" + strings.TrimPrefix(s, "git@github.com:")
	}
	u, _ := URL(s)
	return u
}
func (c Client) Inspect(ctx context.Context, path string) (Status, error) {
	var st Status
	if err := c.guard(ctx, path, false); err != nil {
		return st, err
	}
	st.Path = path
	st.Name = Safe(filepath.Base(path))
	st.Tracking = "No local comparison"
	st.Last = "No commit available"
	read := func(args ...string) string { s, _ := c.git(ctx, path, false, nil, args...); return s }
	st.Origin = originURL(read("config", "--get", "remote.origin.url"))
	if st.Origin != "" {
		st.Name = strings.TrimPrefix(st.Origin, "https://github.com/")
	}
	st.Local = Identity{Safe(read("config", "--local", "--get", "user.name")), Safe(read("config", "--local", "--get", "user.email"))}
	st.Effective = Identity{Safe(read("config", "--get", "user.name")), Safe(read("config", "--get", "user.email"))}
	if id := read("var", "GIT_AUTHOR_IDENT"); id != "" {
		if name, rest, ok := strings.Cut(id, " <"); ok {
			email, _, _ := strings.Cut(rest, ">")
			st.Effective = Identity{Safe(name), Safe(email)}
		}
	}
	if last := read("log", "-1", "--no-show-signature", "--format=%h  %cs"); last != "" {
		st.Last = Safe(last)
	}
	raw, err := c.git(ctx, path, false, nil, "status", "--porcelain=v2", "--branch", "--no-renames", "--ignore-submodules=all", "--untracked-files=normal")
	if err != nil {
		return Status{}, err
	}
	for _, line := range strings.Split(raw, "\n") {
		switch {
		case strings.HasPrefix(line, "# branch.head "):
			st.Branch = Safe(strings.TrimPrefix(line, "# branch.head "))
		case strings.HasPrefix(line, "# branch.ab "):
			var a, b int
			if _, e := fmt.Sscanf(line, "# branch.ab +%d -%d", &a, &b); e == nil {
				st.Tracking = fmt.Sprintf("%d ahead  ·  %d behind", a, b)
			}
		case strings.HasPrefix(line, "? "):
			st.Changes = append(st.Changes, "New   "+Safe(line[2:]))
		case strings.HasPrefix(line, "1 "), strings.HasPrefix(line, "u "):
			count := 9
			if line[0] == 'u' {
				count = 11
			}
			fields := strings.SplitN(line, " ", count)
			if len(fields) == count {
				st.Changes = append(st.Changes, Safe(fields[1]+"   "+fields[count-1]))
			}
		}
	}
	return st, nil
}

func (c Client) SetLocal(ctx context.Context, old Status, target Identity) error {
	if !target.Valid() {
		return errors.New("enter an author name and email in profile preferences")
	}
	if err := c.guard(ctx, old.Path, false); err != nil {
		return err
	}
	config := func(args ...string) error {
		_, err := c.git(ctx, old.Path, false, nil, append([]string{"config", "--local"}, args...)...)
		return err
	}
	for _, x := range []struct{ key, expected string }{{"user.name", old.Local.Name}, {"user.email", old.Local.Email}} {
		v, err := c.git(ctx, old.Path, false, nil, "config", "--local", "--get", x.key)
		if err != nil || v != x.expected {
			return errors.New("local identity changed or unavailable. Refresh before applying")
		}
	}
	if err := config("user.name", target.Name); err != nil {
		return err
	}
	if err := config("user.email", target.Email); err != nil {
		if old.Local.Name == "" {
			config("--unset", "user.name")
		} else {
			config("user.name", old.Local.Name)
		}
		return errors.New("email change failed. Verify both repository-local settings")
	}
	return nil
}

func (c Client) Fetch(ctx context.Context, st Status) error {
	if err := c.guard(ctx, st.Path, true); err != nil {
		return err
	}
	raw, err := c.git(ctx, st.Path, true, nil, "config", "--get-all", "remote.origin.url")
	if err != nil || st.Origin == "" || originURL(raw) != st.Origin || !strings.HasPrefix(raw, "https://github.com/") {
		return ErrURL
	}
	_, err = c.git(ctx, st.Path, true, nil, "fetch", "--no-tags", "--no-prune", "--no-recurse-submodules", "--no-auto-maintenance", st.Origin+".git", "refs/heads/*:refs/remotes/origin/*")
	return err
}

func Destination(path string) error {
	if !profile.ValidPath(path) || len(filepath.VolumeName(path)) != 2 || !filepath.IsLocal(filepath.Base(path)) || strings.TrimRight(path, ". ") != path {
		return ErrDestination
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return ErrDestination
	}
	if parent, err := os.Stat(filepath.Dir(path)); err != nil || !parent.IsDir() {
		return ErrDestination
	}
	return nil
}

func (c Client) Clone(ctx context.Context, raw, path string, progress func(string)) error {
	url, err := URL(raw)
	if err != nil {
		return err
	}
	if err = Destination(path); err != nil {
		return err
	}
	if progress == nil {
		progress = func(string) {}
	}
	progress("Connecting to GitHub…")
	_, err = c.git(ctx, "", true, progress, "clone", "--progress", "--no-recurse-submodules", "--template=", "--", url+".git", path)
	return err
}

var branchPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_/-]{0,79}$`)

func (c Client) Worktree(ctx context.Context, st Status, path, branch string) error {
	if !branchPattern.MatchString(branch) || strings.Contains(branch, "//") || strings.HasSuffix(branch, "/") {
		return errors.New("use letters, digits, hyphens, underscores or slash in a new branch name")
	}
	if err := Destination(path); err != nil {
		return err
	}
	if strings.HasPrefix(strings.ToUpper(path), strings.ToUpper(st.Path)+"\\") {
		return errors.New("choose a folder outside the original project")
	}
	if err := c.guard(ctx, st.Path, false); err != nil {
		return err
	}
	_, err := c.git(ctx, st.Path, false, nil, "worktree", "add", "-b", branch, "--", path, "HEAD")
	return err
}
