package github

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

func environment(networkGit bool) []string {
	var env []string
	for _, s := range os.Environ() {
		k, _, _ := strings.Cut(s, "=")
		k = strings.ToUpper(k)
		if strings.HasPrefix(k, "GIT_") || strings.HasPrefix(k, "GITHUB_") || strings.HasPrefix(k, "GH_") && k != "GH_CONFIG_DIR" || strings.HasPrefix(k, "GCM_") || k == "SSH_ASKPASS" || k == "LC_ALL" {
			continue
		}
		env = append(env, s)
	}
	env = append(env, "GH_NO_UPDATE_NOTIFIER=1", "GH_NO_EXTENSION_UPDATE_NOTIFIER=1", "GH_PAGER=cat", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=https", "LC_ALL=C")
	if networkGit {
		env = append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=NUL")
	}
	return env
}

func failure(msg string) error {
	msg = strings.ToLower(msg)
	switch {
	case strings.Contains(msg, "rate limit"), strings.Contains(msg, "http 429"):
		return ErrLimit
	case strings.Contains(msg, "could not resolve"), strings.Contains(msg, "connection"), strings.Contains(msg, "network"), strings.Contains(msg, "timeout"), strings.Contains(msg, "dial tcp"):
		return ErrOffline
	case strings.Contains(msg, "not logged"), strings.Contains(msg, "gh auth login"), strings.Contains(msg, "http 401"):
		return ErrLogin
	case strings.Contains(msg, "not found"), strings.Contains(msg, "http 403"), strings.Contains(msg, "http 404"), strings.Contains(msg, "authentication failed"), strings.Contains(msg, "access denied"):
		return ErrDenied
	case strings.Contains(msg, "unknown flag"):
		return errors.New("update GitHub CLI to use safe account checks")
	}
	return ErrCommand
}

type limited struct {
	bytes.Buffer
	max      int
	overflow bool
}

func (b *limited) Write(p []byte) (int, error) {
	n := len(p)
	if n > b.max-b.Len() {
		p = p[:b.max-b.Len()]
		b.overflow = true
	}
	b.Buffer.Write(p)
	return n, nil
}

// Hide embedded ReadFrom so that io.Copy cannot bypass the size limit.
type sink struct{ io.Writer }

var percent = regexp.MustCompile(`(Receiving objects|Resolving deltas|Updating files):\s*([0-9]{1,3}%)`)

type progressWriter struct {
	update func(string)
	last   string
}

func (w *progressWriter) Write(p []byte) (int, error) {
	if m := percent.FindSubmatch(p); m != nil {
		label := string(m[1]) + "  " + string(m[2])
		if label != w.last {
			w.last = label
			w.update(label)
		}
	}
	return len(p), nil
}

func run(ctx context.Context, exe string, args []string, networkGit bool, progress func(string)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = environment(networkGit)
	cmd.WaitDelay = 2 * time.Second
	out, diag := &limited{max: 2 << 20}, &limited{max: 32768}
	cmd.Stdout = sink{out}
	cmd.Stderr = sink{diag}
	if progress != nil {
		cmd.Stderr = io.MultiWriter(sink{diag}, &progressWriter{update: progress})
	}
	// Clone can spawn transport helpers. Cancel their job as a group.
	if progress != nil {
		kernel := syscall.NewLazyDLL("kernel32.dll")
		job, _, _ := kernel.NewProc("CreateJobObjectW").Call(0, 0)
		if job == 0 {
			return "", ErrCommand
		}
		defer syscall.CloseHandle(syscall.Handle(job))
		cmd.Cancel = func() error {
			kernel.NewProc("TerminateJobObject").Call(job, 1)
			return cmd.Process.Kill()
		}
		if err := cmd.Start(); err != nil {
			return "", ErrCommand
		}
		h, e := syscall.OpenProcess(0x101, false, uint32(cmd.Process.Pid))
		if e == nil {
			ok, _, _ := kernel.NewProc("AssignProcessToJobObject").Call(job, uintptr(h))
			syscall.CloseHandle(h)
			if ok == 0 && ctx.Err() != nil {
				cmd.Process.Kill()
			}
		}
	} else if err := cmd.Start(); err != nil {
		return "", ErrCommand
	}
	err := cmd.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 && diag.Len() == 0 && contains(args, "config") {
			return "", nil
		}
		return "", failure(diag.String())
	}
	if out.overflow {
		return "", errors.New("too many results to display safely")
	}
	return strings.TrimRight(out.String(), "\r\n"), nil
}
func contains(args []string, key string) bool {
	for _, v := range args {
		if v == key {
			return true
		}
	}
	return false
}

// Login runs in gh's own console. No application pipes see codes or prompts.
// Redirect any optional Git setup to an isolated temporary Git config.
func (c Client) Login() error {
	if c.GH == "" {
		return ErrCLI
	}
	tmp, err := os.CreateTemp("", "codexswitch-login-*")
	if err != nil {
		return ErrCommand
	}
	tmp.Close()
	env := append(environment(false), "GIT_CONFIG_GLOBAL="+tmp.Name())
	sort.Slice(env, func(i, j int) bool { return strings.ToUpper(env[i]) < strings.ToUpper(env[j]) })
	block := utf16.Encode([]rune(strings.Join(env, "\x00") + "\x00\x00"))
	app, _ := syscall.UTF16PtrFromString(c.GH)
	dir, _ := syscall.UTF16PtrFromString(filepath.Dir(c.GH))
	line, _ := syscall.UTF16PtrFromString(syscall.EscapeArg(c.GH) + " auth login --hostname github.com --web --skip-ssh-key")
	var si syscall.StartupInfo
	var pi syscall.ProcessInformation
	si.Cb = uint32(unsafe.Sizeof(si))
	if syscall.CreateProcess(app, line, nil, nil, false, 0x410, &block[0], dir, &si, &pi) != nil {
		os.Remove(tmp.Name())
		return ErrCommand
	}
	syscall.CloseHandle(pi.Thread)
	go func() {
		syscall.WaitForSingleObject(pi.Process, syscall.INFINITE)
		syscall.CloseHandle(pi.Process)
		os.Remove(tmp.Name())
	}()
	return nil
}
