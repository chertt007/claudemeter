package claude

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestProfileEnv(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	env := []string{"A=1", "CLAUDE_CONFIG_DIR=/old"}
	if got := profileEnv(env, filepath.Join(home, ".claude")); !slices.Equal(got, []string{"A=1"}) {
		t.Errorf("default profile: %v", got)
	}
	work := filepath.Join(home, ".claude-work")
	if got := profileEnv(env, work); !slices.Equal(got, []string{"A=1", "CLAUDE_CONFIG_DIR=" + work}) {
		t.Errorf("extra profile: %v", got)
	}
}

func TestBundledNewestFirst(t *testing.T) {
	root := t.TempDir()
	for _, v := range []string{"2.1.9", "2.1.120", "2.0.300"} {
		if err := os.MkdirAll(filepath.Join(root, v), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, v, "claude.exe"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := bundled(root, "claude.exe")
	if len(got) != 3 || filepath.Base(filepath.Dir(got[0])) != "2.1.120" {
		t.Errorf("order: %v", got)
	}
}

func TestInExtensionsNewestFirst(t *testing.T) {
	home := t.TempDir()
	for _, v := range []string{"2.1.99", "2.1.229"} {
		if err := os.MkdirAll(filepath.Join(home, ".vscode", "extensions", "anthropic.claude-code-"+v+"-win32-x64"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	got := inExtensions(home, "claude.exe")
	want := filepath.Join(home, ".vscode", "extensions", "anthropic.claude-code-2.1.229-win32-x64", "resources", "native-binary", "claude.exe")
	if len(got) != 2 || got[0] != want {
		t.Errorf("got %v", got)
	}
}
