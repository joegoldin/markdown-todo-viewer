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
	if !strings.Contains(r[0], "\x1b[3;90m#ab") || !strings.HasPrefix(p, "  ◩ #ab Check the guide\n        and tests") {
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
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
	m.input.SetValue("New task")
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	got, _ := readFile(p)
	if got != s+"\r\n- [ ] #ac New task\r\n" {
		t.Fatal(got)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyHome})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.row != 1 {
		t.Fatal(m.row)
	}
	key(" ")
	if !strings.Contains(m.base, "[x] #ab") {
		t.Fatal(m.base)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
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

func TestMoveSubtree(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tasks.md")
	a := "- [ ] #aa One\n  - [ ] #ab Child\n    - [ ] #ac Grandchild"
	b := "- [/] #ad Two\n  - [ ] #ae Next child"
	s := a + "\n\n" + b + "\n"
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
	m := model{path: p}
	m.load(s)
	m.move(1)
	if m.base != b+"\n\n"+a+"\n" || m.row != 3 {
		t.Fatal(m.base, m.row)
	}
	m.move(-1)
	if m.base != s || m.row != 0 {
		t.Fatal(m.base, m.row)
	}
	m.row = 1
	m.move(1)
	if m.base != s {
		t.Fatal("moved child outside its parent")
	}
}

func TestChecklistStatus(t *testing.T) {
	for _, c := range []struct{ doc, state string }{{"title", "idle"}, {"- [ ] next", "working"}, {"- [/] now", "working"}, {"- [x] done", "done"}} {
		var b bytes.Buffer
		m := model{status: &b}
		m.load(c.doc)
		m.report()
		if !strings.Contains(b.String(), "state="+c.state+":") {
			t.Fatal(c, b.String())
		}
	}
}

func TestMouseSelectWithoutMode(t *testing.T) {
	m := model{w: 52, h: 18}
	m.load("# A title that is long enough to wrap before reaching the progress column\n- [ ] #aa Alpha beta\n- [ ] #ab Another\n")
	view := m.View()
	rows := strings.Split(ansi.Strip(view), "\n")
	if !strings.Contains(rows[1], "0/2 done") || !strings.Contains(rows[2], "progress column") {
		t.Fatal(view)
	}
	var x, y int
	for i, s := range rows {
		if k := strings.Index(s, "Alpha"); k >= 0 {
			x = ansi.StringWidth(s[:k])
			y = i
			break
		}
	}
	click := tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
	m.Update(click)
	if m.row != 1 || m.sel.active {
		t.Fatal("single click")
	}
	m.Update(click)
	if s := m.selectedText(); s != "Alpha" {
		t.Fatal(s)
	}
	m.Update(click)
	if s := m.selectedText(); !strings.Contains(s, "Alpha beta") {
		t.Fatal(s)
	}
	click.X = x + 6
	m.Update(click)
	click.Action = tea.MouseActionMotion
	click.X += 3
	m.Update(click)
	if s := m.selectedText(); s != "beta" {
		t.Fatal(s)
	}
}

func TestCompactFooter(t *testing.T) {
	m := model{w: 64, h: 40}
	m.load("# Title\n- [ ] #aa Short\n")
	lines := strings.Split(m.View(), "\n")
	footer := strings.TrimSpace(lines[len(lines)-1])
	if footer != "^X Quit  ^A Add  ^E Edit  Spc Cycle  ↵ Link" {
		t.Fatal(lines)
	}
	if len(lines) != 40 {
		t.Fatal("footer not on last screen row", len(lines))
	}
	m.Update(tea.WindowSizeMsg{Width: 37, Height: 14})
	lines = strings.Split(m.View(), "\n")
	if len(lines) != 14 || !strings.Contains(lines[12], "^X Quit") || !strings.Contains(lines[13], "↵ Link") {
		t.Fatal(lines)
	}
}

func TestPlainLettersDoNotActInPreview(t *testing.T) {
	m := model{row: 1}
	m.load("# Title\n- [ ] task\n")
	for _, r := range "aeqjkGgvyAE" {
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		if cmd != nil || m.editing || m.inNano || m.row != 1 {
			t.Fatalf("plain %q triggered an action", r)
		}
	}
}

func TestSectionHistory(t *testing.T) {
	doc := "# Archive\n- [x] #aa Original\n# Current\n## Shopping\n- [/] #ab Milk\n- [ ] #ac After #aa\n"
	m := model{path: "test", w: 50, h: 20, color: true, input: textinput.New()}
	m.load(doc)
	m.selectTask(true)
	if m.row != 4 || strings.Contains(m.View(), "Original") || !strings.Contains(m.View(), "1/1 done") || !strings.Contains(m.View(), "0/2 done") {
		t.Fatal(m.View())
	}
	m.row = 0
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "Original") || !strings.Contains(m.View(), "\x1b[7m▾ Archive") {
		t.Fatal(m.View())
	}
	m.row = 3
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if strings.Contains(m.View(), "Milk") {
		t.Fatal("subgroup still open")
	}
	m.load(strings.Replace(doc, "Original", "Original edited", 1))
	if m.sections[0].closed || !m.sections[3].closed {
		t.Fatal("lost fold choices on reload")
	}
	_, hits := m.layout()
	for y, i := range hits {
		if i == 3 {
			m.Update(tea.MouseMsg{X: 3, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
			break
		}
	}
	if !strings.Contains(m.View(), "Milk") {
		t.Fatal("mouse did not open subgroup")
	}
	m.input.SetValue("# Tomorrow")
	if !strings.HasSuffix(m.proposed(), "\n\n# Tomorrow\n") {
		t.Fatal(m.proposed())
	}
	m.row = 4
	m.insert = true
	m.input.SetValue("## Errands")
	if !strings.Contains(m.proposed(), "\n## Errands\n- [/] #ab") {
		t.Fatal(m.proposed())
	}
}

func TestHeadingLevels(t *testing.T) {
	m := model{}
	m.load("# One\n## Two\n### Three\n#### Four\n##### Five\n###### Six\n```md\n# Example only\n```\n")
	if len(m.sections) != 6 {
		t.Fatal(m.sections)
	}
	for i := 0; i < 6; i++ {
		m.row = i
		if !m.toggle() || !m.sections[i].closed || !m.toggle() {
			t.Fatalf("level %d", i+1)
		}
	}
}
