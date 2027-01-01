package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chertt007/claudemeter/internal/config"
)

func TestLoginAddsFirstProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	cfg, err := config.LoadOrInit(filepath.Join(home, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	m := New(cfg, nil, nil)
	if len(m.accts) != 0 {
		t.Fatalf("expected no accounts, got %d", len(m.accts))
	}
	dir := filepath.Join(home, ".claude")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"x"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m.Update(loginMsg{dir: dir})
	if len(m.accts) != 1 || !m.accts[0].fetching || !cfg.Has(dir) {
		t.Fatalf("profile not added and refreshed: %+v", m.accts)
	}
	m.Update(loginMsg{dir: dir})
	if len(m.accts) != 1 {
		t.Fatalf("second login duplicated the profile")
	}
	m.Update(loginMsg{dir: dir, err: errors.New("exit status 1")})
	if !strings.Contains(m.notice, "Press l") {
		t.Fatalf("notice: %q", m.notice)
	}
}
