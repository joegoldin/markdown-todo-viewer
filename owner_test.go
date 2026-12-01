package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestOwnerBadge(t *testing.T) {
	line := "- [/] #ab Test routing. <!-- pi-owner: id=real-session name=routing rex-block=block:00000000-0000-0000-0000-000000000000 -->"
	m := model{w: 30, h: 16}
	m.load("# Work\n" + line + "\n## Handoff notes\n- Keep the ID stable\n")
	m.row = 1
	view, hits := m.layout()
	if strings.Contains(view, "pi-owner") || strings.Contains(view, "Keep the ID") || !strings.Contains(view, "(1)") {
		t.Fatal(view)
	}
	rows := strings.Split(view, "\n")
	for y, row := range rows {
		if !strings.Contains(row, "π – routing") {
			continue
		}
		if ansi.StringWidth(row) > m.w || hits[y] != 1 {
			t.Fatal(row)
		}
		_, cmd := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: ansi.StringWidth(row) - 1, Y: y})
		if cmd == nil {
			t.Fatal("click missed badge")
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if !strings.Contains(m.View(), "Visit routing") {
		t.Fatal(m.View())
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || m.badgeFocus {
		t.Fatal("enter did not visit")
	}
	_, o := ownerOf(strings.Replace(line, "name=routing", "name=$(bad)", 1))
	if o.id != "" {
		t.Fatal("malformed badge accepted")
	}
}
