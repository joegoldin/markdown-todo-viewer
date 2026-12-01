package main

import (
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-isatty"
)

type tick time.Time

func poll() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg { return tick(t) })
}

type location struct {
	path string
	row  int
}
type model struct {
	path, base, note       string
	lines                  []string
	row, w, h              int
	color, editing, insert bool
	input                  textinput.Model
	trail                  []location
	status                 io.Writer
	lastStatus             string
}

func (m *model) load(s string) { m.base = s; m.lines = split(s); m.row = min(m.row, m.bottom()) }
func (m *model) bottom() int {
	n := len(m.lines) - 1
	if m.lines[n] != "" {
		n++
	}
	return n
}
func (m *model) Init() tea.Cmd { return poll() }
func (m *model) report() {
	if m.status == nil {
		return
	}
	d, n := summary(m.lines)
	state := "idle"
	if n > 0 && d == n {
		state = "done"
	}
	if m.editing {
		state = "working"
	}
	msg := progress(m.lines)
	if m.note != "" {
		msg = m.note
	}
	record := "state=" + state + ":app=markdown-todo-viewer:msg=" + base64.StdEncoding.EncodeToString([]byte(ansi.Truncate(msg, 200, "")))
	if record != m.lastStatus {
		fmt.Fprintf(m.status, "\x1b]7501;%s\x1b\\", record)
		m.lastStatus = record
	}
}
func (m *model) proposed() string {
	lines := append([]string(nil), m.lines...)
	if m.insert {
		lines = append(lines, "")
		copy(lines[m.row+1:], lines[m.row:])
		lines[m.row] = m.input.Value()
	} else if m.row < len(lines) {
		lines[m.row] = m.input.Value()
	} else {
		lines = append(lines, m.input.Value())
	}
	if m.row == len(lines)-1 && lines[m.row] != "" {
		lines = append(lines, "")
	}
	return join(lines, m.base)
}
func (m *model) persist(s string) {
	err := save(m.path, m.base, s)
	if errors.Is(err, conflict) {
		path, e := privateCopy(filepath.Dir(m.path), ".todo-draft-*", s)
		if e != nil {
			m.note = e.Error()
			return
		}
		m.note = "Disk changed; draft: " + filepath.Base(path)
		if fresh, e := readFile(m.path); e == nil {
			m.load(fresh)
		}
	} else if err != nil {
		m.note = err.Error()
		return
	} else {
		m.load(s)
		m.note = "Saved"
	}
	m.editing = false
	m.insert = false
}
func (m *model) follow() {
	if m.row >= len(m.lines) {
		return
	}
	line := m.lines[m.row]
	if t := task.FindStringSubmatch(line); t != nil {
		line = t[5]
	}
	if id := ref.FindString(line); id != "" {
		for i, l := range m.lines {
			if t := task.FindStringSubmatch(l); t != nil && strings.TrimSpace(t[4]) == id {
				m.row = i
				return
			}
		}
	}
	l := link.FindStringSubmatch(line)
	if l == nil {
		return
	}
	u, e := url.Parse(l[2])
	if e != nil || u.Scheme != "" || u.Host != "" || u.Path == "" {
		m.note = "Enter opens local file links only"
		return
	}
	p := u.Path
	if !filepath.IsAbs(p) {
		p = filepath.Join(filepath.Dir(m.path), p)
	}
	if s, e := readFile(p); e == nil {
		m.trail = append(m.trail, location{m.path, m.row})
		m.path = p
		m.row = 0
		m.load(s)
	} else {
		m.note = e.Error()
	}
}
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	defer m.report()
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = max(1, v.Width)
		m.h = max(2, v.Height)
		m.input.Width = max(1, m.w-3)
	case tick:
		if s, e := readFile(m.path); e != nil {
			m.note = e.Error()
		} else if s != m.base {
			if m.editing {
				m.note = "Disk changed · save keeps a private draft"
			} else {
				bottom := m.row == m.bottom()
				m.load(s)
				if bottom {
					m.row = m.bottom()
				}
			}
		}
		return m, poll()
	case tea.KeyMsg:
		k := v.String()
		if m.editing {
			switch k {
			case "esc":
				m.editing = false
				m.insert = false
				m.row = min(m.row, m.bottom())
				m.note = ""
			case "ctrl+s":
				m.persist(m.proposed())
			default:
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				return m, cmd
			}
			return m, nil
		}
		m.note = ""
		switch k {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			m.row = max(0, m.row-1)
		case "down", "j":
			m.row = min(m.bottom(), m.row+1)
		case "pgup":
			m.row = max(0, m.row-m.h+2)
		case "pgdown":
			m.row = min(m.bottom(), m.row+m.h-2)
		case "g", "home":
			m.row = 0
		case "G", "end":
			m.row = m.bottom()
		case "enter":
			m.follow()
		case "backspace":
			if n := len(m.trail); n > 0 {
				loc := m.trail[n-1]
				if s, e := readFile(loc.path); e == nil {
					m.trail = m.trail[:n-1]
					m.path = loc.path
					m.row = loc.row
					m.load(s)
				} else {
					m.note = e.Error()
				}
			}
		case " ":
			if m.row < len(m.lines) {
				l := m.lines[m.row]
				if ix := task.FindStringSubmatchIndex(l); ix != nil {
					a, b := ix[6], ix[7]
					to := map[string]string{" ": "/", "/": "x", "x": " ", "X": " "}
					ls := append([]string(nil), m.lines...)
					ls[m.row] = l[:a] + to[l[a:b]] + l[b:]
					m.persist(join(ls, m.base))
				}
			}
		case "a", "e":
			m.editing = true
			m.input.SetValue("")
			if k == "a" && m.row < m.bottom() {
				m.row++
				m.insert = true
			} else if m.row < len(m.lines) {
				m.input.SetValue(m.lines[m.row])
			}
			m.input.CursorEnd()
			return m, m.input.Focus()
		}
	}
	return m, nil
}
func (m *model) View() string {
	var rows []string
	at := 0
	for i := 0; i <= m.bottom(); i++ {
		s := ""
		if i < len(m.lines) {
			s = m.lines[i]
		}
		r := renderLine(s, max(1, m.w-2), m.color)
		for j, l := range r {
			lead := "  "
			if i == m.row && j == 0 {
				lead = paint("› ", "36", m.color)
				at = len(rows)
			}
			rows = append(rows, lead+l)
		}
	}
	h := max(1, m.h-2)
	start := min(max(0, at-h/2), max(0, len(rows)-h))
	rows = rows[start:min(start+h, len(rows))]
	for len(rows) < h {
		rows = append(rows, "")
	}
	hint := "↑↓ move  Space cycle  e edit  a add  ↵ link  q quit"
	if m.editing {
		rows = append(rows, m.input.View())
		hint = "Ctrl-S save  Esc cancel"
	} else {
		rows = append(rows, progress(m.lines))
	}
	if m.note != "" {
		hint = strings.Map(func(r rune) rune {
			if r < 32 || (r >= 127 && r <= 159) {
				return ' '
			}
			return r
		}, m.note)
	}
	rows = append(rows, ansi.Truncate(hint, m.w, "…"))
	return strings.Join(rows, "\n")
}
func run() error {
	plain := flag.Bool("print", false, "print the rendered document once (also the default when redirected)")
	width := flag.Int("width", 80, "columns for --print")
	status := flag.String("status", "auto", "OSC 7501: auto (Rex), always or never")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: markdown-todo-viewer [options] FILE.md")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 || *width < 1 || (*status != "auto" && *status != "always" && *status != "never") {
		flag.Usage()
		return errors.New("invalid arguments")
	}
	p := flag.Arg(0)
	var s string
	var e error
	if p == "-" {
		var b []byte
		b, e = io.ReadAll(os.Stdin)
		if e == nil {
			s, e = document(b)
		}
		*plain = true
	} else {
		s, e = readFile(p)
	}
	if e != nil {
		return e
	}
	m := &model{path: p, w: *width, h: 24, color: os.Getenv("NO_COLOR") == "", input: textinput.New()}
	m.load(s)
	m.row = m.bottom()
	if *plain || !isatty.IsTerminal(os.Stdout.Fd()) {
		for _, l := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n") {
			for _, r := range renderLine(l, *width, false) {
				if _, e := fmt.Println(r); e != nil {
					return e
				}
			}
		}
		return nil
	}
	if *status == "always" || (*status == "auto" && os.Getenv("REX_BLOCK") != "") {
		m.status = os.Stdout
		defer fmt.Fprint(m.status, "\x1b]7501;state=clear:app=markdown-todo-viewer\x1b\\")
	}
	_, e = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return e
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
