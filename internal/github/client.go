// Package github contains the optional github.com and local Git workflows.
// It never requests a token or interprets arbitrary URLs as commands.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	ErrCLI       = errors.New("install current GitHub CLI (gh) to connect and browse, or clone by URL with Git")
	ErrGit       = errors.New("install Git for Windows and refresh dependencies in Settings")
	ErrLogin     = errors.New("no verified active GitHub CLI account. Connect or refresh accounts")
	ErrDenied    = errors.New("repository access denied or unavailable. Check permissions, SSO and transport credentials")
	ErrOffline   = errors.New("GitHub unreachable. Check your connection and retry")
	ErrLimit     = errors.New("GitHub rate limit reached. Wait before retrying")
	ErrChanged   = errors.New("active GitHub CLI account changed. Refresh accounts before browsing")
	ErrCommand   = errors.New("command failed. Check the installed tool, permissions and configuration")
	ErrURL       = errors.New("use a clean https://github.com/owner/repository URL")
	repoPattern  = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9][A-Za-z0-9-]{0,38})/([A-Za-z0-9_.-]{1,100})$`)
	loginPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}$`)
	sensitive    = regexp.MustCompile(`(?i)(gh[pousr]_|github_pat_|bearer |://[^/ ]*@|password[=:]|token[=:]|authorization:|sk-[a-z0-9]{16})`)
)

func Safe(s string) string {
	if sensitive.MatchString(s) {
		return "[redacted]"
	}
	return strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 {
			return ' '
		}
		return r
	}, s)
}

func URL(raw string) (string, error) {
	raw = strings.TrimSuffix(strings.TrimSpace(raw), "/")
	parts := repoPattern.FindStringSubmatch(raw)
	if parts == nil || strings.HasSuffix(parts[1], "-") || strings.Contains(parts[1], "--") || sensitive.MatchString(raw) {
		return "", ErrURL
	}
	name := strings.TrimSuffix(parts[2], ".git")
	if strings.Trim(name, ".") == "" || strings.HasSuffix(name, ".") || strings.HasSuffix(name, ".git") {
		return "", ErrURL
	}
	return "https://github.com/" + parts[1] + "/" + name, nil
}

type Account struct {
	Login, State string
	Active       bool
}
type Repository struct {
	FullName                string `json:"full_name"`
	Description, Visibility string
	Branch                  string    `json:"default_branch"`
	Updated                 time.Time `json:"updated_at"`
}

func (r Repository) URL() string { return "https://github.com/" + r.FullName }

type Client struct {
	Git, GH string
	// Tests supply an in-memory command boundary for all network actions.
	mock func(context.Context, string, []string) (string, error)
}

func (c Client) gh(ctx context.Context, args ...string) (string, error) {
	if c.GH == "" {
		return "", ErrCLI
	}
	if c.mock != nil {
		return c.mock(ctx, c.GH, args)
	}
	if args[0] != "api" {
		return run(ctx, c.GH, args, false, nil)
	}
	// gh api may rotate a stored credential. Cancel pagination and discard
	// this response without terminating a refresh inside the CLI.
	if err := ctx.Err(); err != nil {
		return "", err
	}
	type response struct {
		raw string
		err error
	}
	done := make(chan response, 1)
	go func() {
		raw, err := run(context.WithoutCancel(ctx), c.GH, args, false, nil)
		done <- response{raw, err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-done:
		return r.raw, r.err
	}
}

func (c Client) Accounts(ctx context.Context) ([]Account, error) {
	raw, err := c.gh(ctx, "auth", "status", "--hostname", "github.com", "--no-refresh", "--json", "hosts", "--jq", `[.hosts["github.com"][]? | {login,state,active}]`)
	if err != nil {
		return nil, err
	}
	var rows []Account
	if json.Unmarshal([]byte(raw), &rows) != nil {
		return nil, ErrCommand
	}
	var verified []Account
	for _, a := range rows {
		if a.State == "success" && loginPattern.MatchString(a.Login) && Safe(a.Login) == a.Login {
			verified = append(verified, a)
		}
	}
	if len(verified) == 0 && len(rows) > 0 {
		return nil, errors.New("CLI could not verify accounts. Check connectivity or sign-in")
	}
	if len(verified) == 0 {
		return nil, ErrLogin
	}
	return verified, nil
}

const PageSize = 10

func (c Client) Repositories(ctx context.Context, login string, page int, visibility string) ([]Repository, error) {
	if !loginPattern.MatchString(login) {
		return nil, ErrLogin
	}
	if page < 1 || page > 10000 || visibility != "all" && visibility != "private" && visibility != "public" {
		return nil, ErrCommand
	}
	check := func() error {
		user, err := c.gh(ctx, "api", "--hostname", "github.com", "user", "--jq", ".login")
		if err != nil {
			return err
		}
		if !strings.EqualFold(strings.TrimSpace(user), login) {
			return ErrChanged
		}
		return ctx.Err()
	}
	if err := check(); err != nil {
		return nil, err
	}
	route := fmt.Sprintf("user/repos?affiliation=owner,collaborator,organization_member&sort=updated&visibility=%s&per_page=%d&page=%d", visibility, PageSize, page)
	raw, err := c.gh(ctx, "api", "--hostname", "github.com", route, "--jq", "[.[] | {full_name,description,visibility,default_branch,updated_at}]")
	if err != nil {
		return nil, err
	}
	var rows []Repository
	if json.Unmarshal([]byte(raw), &rows) != nil || len(rows) > PageSize {
		return nil, ErrCommand
	}
	for i, r := range rows {
		if url, err := URL(r.URL()); err != nil || url != r.URL() {
			return nil, ErrURL
		}
		rows[i].Description = Safe(r.Description)
		rows[i].Branch = Safe(r.Branch)
		rows[i].Visibility = Safe(r.Visibility)
	}
	if err := check(); err != nil {
		return nil, err
	}
	return rows, nil
}
func Mismatch(preferred, active string) bool {
	return preferred != "" && active != "" && !strings.EqualFold(preferred, active)
}
