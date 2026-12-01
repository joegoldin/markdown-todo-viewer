package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Nix supplies its packaged GNU nano; other installs use PATH.
var nano = "nano"

type editResult struct {
	text  string
	err   error
	draft string
}

func (m *model) edit() tea.Cmd {
	dir, err := os.MkdirTemp("", "markdown-todo-*")
	if err != nil {
		m.note = err.Error()
		return nil
	}
	p := filepath.Join(dir, filepath.Base(m.path))
	if err = os.WriteFile(p, []byte(m.base), 0600); err != nil {
		os.RemoveAll(dir)
		m.note = err.Error()
		return nil
	}
	m.inNano = true
	return tea.ExecProcess(exec.Command(nano, fmt.Sprintf("+%d", m.row+1), "--", p), func(err error) tea.Msg {
		if err != nil {
			return editResult{err: err, draft: p}
		}
		s, err := readFile(p)
		if err != nil {
			return editResult{err: err, draft: p}
		}
		return editResult{text: s, draft: p}
	})
}
func (m *model) selectTask(active bool) {
	for _, i := range m.visible {
		if i >= len(m.lines) {
			continue
		}
		l := m.lines[i]
		if t := task.FindStringSubmatch(l); t != nil && (!active || t[3] == "/") {
			m.row = i
			return
		}
	}
}
func (m *model) newPrefix() string {
	indent := ""
	if m.row < len(m.lines) {
		if t := task.FindStringSubmatch(m.lines[m.row]); t != nil {
			indent = t[1]
		}
	}
	used := map[string]bool{}
	for _, l := range m.lines {
		if t := task.FindStringSubmatch(l); t != nil {
			used[strings.TrimSpace(t[4])] = true
		}
	}
	for i := 26; ; i++ {
		s := ""
		for n := i + 1; n > 0; n = (n - 1) / 26 {
			s = string(rune('a'+(n-1)%26)) + s
		}
		if !used["#"+s] {
			return indent + "- [ ] #" + s + " "
		}
	}
}
