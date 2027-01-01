package claude

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// ErrNoCLI means no Claude Code executable was found on this machine.
var ErrNoCLI = errors.New("Claude Code not found")

// LoginCmd builds `claude auth login` for the profile in dir. The sign-in
// itself happens in the browser; Claude Code then stores the new credentials.
func LoginCmd(dir, email string) (*exec.Cmd, error) {
	exe, err := FindCLI()
	if err != nil {
		return nil, err
	}
	args := []string{"auth", "login"}
	if email != "" {
		args = append(args, "--email", email)
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = profileEnv(os.Environ(), dir)
	return cmd, nil
}

// profileEnv points CLAUDE_CONFIG_DIR at dir. The default profile must run
// without it: Claude Code keeps ~/.claude.json elsewhere when it is set.
func profileEnv(env []string, dir string) []string {
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if k, _, _ := strings.Cut(kv, "="); !strings.EqualFold(k, "CLAUDE_CONFIG_DIR") {
			out = append(out, kv)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && strings.EqualFold(filepath.Clean(dir), filepath.Join(home, ".claude")) {
		return out
	}
	return append(out, "CLAUDE_CONFIG_DIR="+dir)
}

// FindCLI locates Claude Code: on PATH, in the usual install folders, or the
// copy bundled with the Claude desktop app (Windows).
func FindCLI() (string, error) {
	if p, err := exec.LookPath("claude"); err == nil {
		return p, nil
	}
	name := "claude"
	if runtime.GOOS == "windows" {
		name = "claude.exe"
	}
	var candidates []string
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".local", "bin", name))
	}
	if runtime.GOOS == "windows" {
		if roaming := os.Getenv("APPDATA"); roaming != "" {
			candidates = append(candidates, filepath.Join(roaming, "npm", "claude.cmd"))
			candidates = append(candidates, bundled(filepath.Join(roaming, "Claude", "claude-code"), name)...)
		}
		// The Store build of the desktop app keeps its data in its package folder.
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			pkgs, _ := filepath.Glob(filepath.Join(local, "Packages", "Claude_*", "LocalCache", "Roaming", "Claude", "claude-code"))
			for _, p := range pkgs {
				candidates = append(candidates, bundled(p, name)...)
			}
		}
	}
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p, nil
		}
	}
	return "", ErrNoCLI
}

// bundled lists <root>/<version>/<name>, newest version first.
func bundled(root, name string) []string {
	m, _ := filepath.Glob(filepath.Join(root, "*", name))
	sort.SliceStable(m, func(i, j int) bool {
		return newer(filepath.Base(filepath.Dir(m[i])), filepath.Base(filepath.Dir(m[j])))
	})
	return m
}

func newer(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x > y
		}
	}
	return len(as) > len(bs)
}
