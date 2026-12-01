package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestRender(t *testing.T) {
	s := "  - [/] #ab **Check** the [guide](notes.md) and `tests`"
	r := renderLine(s, 24, true)
	p := ansi.Strip(strings.Join(r, "\n"))
	if !strings.Contains(r[0], "\x1b[3;38;5;245m#ab") || !strings.HasPrefix(p, "  ◩ #ab Check the guide\n        and tests") {
		t.Fatal(p)
	}
	for _, l := range r {
		if ansi.StringWidth(l) > 24 {
			t.Fatal(l)
		}
	}
}
func TestModel(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "tasks.md")
	write := func(s string) {
		t.Helper()
		if e := os.WriteFile(p, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	s := "- [ ] #aa Try #ab\r\n  - [/] #ab Test"
	write(s)
	var osc bytes.Buffer
	m := &model{path: p, input: textinput.New(), status: &osc}
	m.load(s)
	m.row = m.bottom()
	key := func(k string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}) }
	key("e")
	m.input.SetValue("New task")
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	got, _ := readFile(p)
	if got != s+"\r\nNew task\r\n" {
		t.Fatal(got)
	}
	key("g")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.row != 1 {
		t.Fatal(m.row)
	}
	key(" ")
	if !strings.Contains(m.base, "[x] #ab") {
		t.Fatal(m.base)
	}
	key("e")
	m.input.SetValue("keep my draft")
	write("# External save\n")
	m.Update(tick{})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.base != "# External save\n" {
		t.Fatal(m.base)
	}
	drafts, _ := filepath.Glob(filepath.Join(d, ".todo-draft-*"))
	if len(drafts) != 1 {
		t.Fatal(drafts)
	}
	b, _ := readFile(drafts[0])
	if !strings.Contains(b, "keep my draft") {
		t.Fatal(b)
	}
	if !strings.Contains(osc.String(), "\x1b]7501;state=working:app=") {
		t.Fatal("no editing status")
	}
	write("bad\x1b]2;hi\x07")
	if _, e := readFile(p); e == nil {
		t.Fatal("accepted terminal controls")
	}
}
