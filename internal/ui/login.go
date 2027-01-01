package ui

import (
	"errors"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/chertt007/claudemeter/internal/claude"
	"github.com/chertt007/claudemeter/internal/config"
)

type loginMsg struct {
	dir string
	err error
}

// login hands the terminal to `claude auth login` for the selected profile, or
// for ~/.claude when nothing is tracked yet. The dashboard resumes afterwards.
func (m *Model) login() tea.Cmd {
	dir, email := m.deskHome, ""
	if a := m.selected(); a != nil {
		dir, email = a.cfg.Dir, a.ident.Email
	}
	if dir == "" {
		return nil
	}
	cmd, err := claude.LoginCmd(dir, email)
	if err != nil {
		m.notice = loginError(err)
		return nil
	}
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return loginMsg{dir: dir, err: err} })
}

func (m *Model) onLogin(msg loginMsg) tea.Cmd {
	m.now = time.Now()
	if msg.err != nil {
		m.notice = loginError(msg.err)
		return nil
	}
	var a *account
	for _, x := range m.accts {
		if config.Normalize(x.cfg.Dir) == config.Normalize(msg.dir) {
			a = x
		}
	}
	if a == nil {
		if !config.HasCredentials(msg.dir) {
			return nil
		}
		acc := config.Account{Name: config.NameFromDir(msg.dir), Dir: msg.dir}
		m.cfg.Accounts = append(m.cfg.Accounts, acc)
		if err := m.cfg.Save(); err != nil {
			m.notice = "Could not save config: " + err.Error()
		}
		a = m.addAccount(acc)
		m.sel = len(m.accts) - 1
	}
	a.setIdent(claude.ReadIdentity(a.cfg.Dir))
	a.notBefore = time.Time{}
	return tea.Batch(m.fetch(a), m.scan(a), m.animate())
}

func loginError(err error) string {
	if errors.Is(err, claude.ErrNoCLI) {
		return "Claude Code not found. Install it first: https://claude.com/claude-code"
	}
	return "Login did not finish (" + err.Error() + "). Press l to try again."
}
