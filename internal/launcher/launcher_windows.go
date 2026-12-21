package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"codexswitch/internal/detection"
	"codexswitch/internal/profile"
)

type Request struct {
	Code, ID, Project, PreviousDefault  string
	AllowConflict, MakeDefault, Install bool
}

type Launcher struct {
	busy atomic.Bool
}

func editorEnvironment(base []string) []string {
	var clean []string
	for _, item := range base {
		key, _, _ := strings.Cut(item, "=")
		key = strings.ToUpper(key)
		if strings.HasPrefix(key, "VSCODE_") || strings.HasPrefix(key, "ELECTRON_") {
			continue
		}
		switch key {
		case "NODE_OPTIONS", "NODE_PATH", "GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN", "GIT_DIR", "GIT_WORK_TREE":
			continue
		case "GIT_ASKPASS", "SSH_ASKPASS":
			// Keep independent developer helpers, but detach the previous editor's IPC helper.
			_, path, _ := strings.Cut(item, "=")
			if strings.Contains(strings.ToLower(filepath.ToSlash(path)), "/extensions/git/dist/askpass") {
				continue
			}
		}
		clean = append(clean, item)
	}
	return clean
}

func (l *Launcher) Run(s *profile.Store, r Request) error {
	if !l.busy.CompareAndSwap(false, true) {
		return errors.New("another request is in progress")
	}
	defer l.busy.Store(false)
	code := detection.Stable(r.Code)
	if code.State != detection.Available {
		return errors.New("locate a standard VS Code Stable installation without a portable data folder")
	}
	if !r.Install {
		if err := profile.CheckProject(r.Project); err != nil {
			return fmt.Errorf("choose another project folder: %w", err)
		}
	} else if code.CLI == "" {
		return errors.New("VS Code CLI unavailable; install Codex from the Marketplace")
	}
	if !r.Install && !r.AllowConflict {
		l, err := s.Projects()
		if err != nil {
			return err
		}
		if p := l.Find(r.Project); p != nil && conflict(p.Editors, r.ID) {
			return ErrConflict
		}
	}
	e, err := s.Prepare(r.ID)
	if err != nil {
		return err
	}
	args := []string{"--user-data-dir", e.UserData, "--extensions-dir", e.Extensions}
	env := e.ChildEnv(editorEnvironment(os.Environ()))
	if r.Install {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		args = append([]string{code.CLI}, args...)
		cmd := exec.CommandContext(ctx, code.Path, append(args, "--install-extension", "openai.chatgpt")...)
		cmd.Dir = filepath.Dir(code.Path)
		cmd.Env = append(env, "ELECTRON_RUN_AS_NODE=1")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("Codex installation failed; check connectivity or use the Marketplace: %w", err)
		}
		return nil
	}
	args = append(append([]string{"--new-window"}, args...), r.Project)
	cmd := exec.Command(code.Path, args...)
	cmd.Dir = filepath.Dir(code.Path)
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cannot start VS Code: %w", err)
	}
	// A reused instance may return immediately. Never tie the editor to a context.
	pid := uint32(cmd.Process.Pid)
	created := processStamp(pid)
	handle, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(cmd.Process.Pid))
	if err != nil {
		cmd.Process.Release()
		return fmt.Errorf("VS Code started but handoff could not be checked: %w", err)
	}
	status, err := syscall.WaitForSingleObject(handle, 1200)
	syscall.CloseHandle(handle)
	if status == syscall.WAIT_OBJECT_0 && err == nil {
		created = 0
		if err := cmd.Wait(); err != nil {
			return fmt.Errorf("VS Code exited early: %w", err)
		}
	} else {
		cmd.Process.Release()
		if err != nil {
			return fmt.Errorf("could not verify handoff: %w", err)
		}
	}
	if err := s.RecordEditor(r.ID, r.Project, r.MakeDefault, r.PreviousDefault, profile.Editor{PID: pid, Created: created}); err != nil {
		return fmt.Errorf("VS Code was started but history could not be saved: %w", err)
	}
	return nil
}

var ErrConflict = errors.New("another profile launched this folder and its editor process is still running")

func processStamp(pid uint32) int64 {
	h, err := syscall.OpenProcess(0x1000|syscall.SYNCHRONIZE, false, pid)
	if err != nil {
		return 0
	}
	defer syscall.CloseHandle(h)
	var created, exit, kernel, user syscall.Filetime
	if syscall.GetProcessTimes(h, &created, &exit, &kernel, &user) != nil {
		return 0
	}
	if state, err := syscall.WaitForSingleObject(h, 0); err != nil || state != syscall.WAIT_TIMEOUT {
		return 0
	}
	return created.Nanoseconds()
}
func conflict(editors []profile.Editor, id string) bool {
	for _, e := range editors {
		if e.Profile != id && e.Created != 0 && processStamp(e.PID) == e.Created {
			return true
		}
	}
	return false
}
