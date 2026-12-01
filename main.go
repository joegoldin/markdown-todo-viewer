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
	badgeFocus             bool
	prefix                 string
	inNano                 bool
	sel                    selection
	clipboard              io.Writer
	dismissed              string
	matchIndex             int
	sections               map[int]*section
	folds                  map[string]bool
	visible                []int
	input                  textinput.Model
	trail                  []location
	status                 io.Writer
	lastStatus             string
}

func (m *model) load(s string) {
	m.sel = selection{}
	m.badgeFocus = false
	m.base = s
	m.lines = split(s)
	m.row = min(m.row, m.bottom())
	m.indexSections()
}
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
	if d < n {
		state = "working"
	} else if n > 0 {
		state = "done"
	}
	if m.editing || m.inNano {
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
	value := m.input.Value()
	prefix := m.prefix
	if heading.MatchString(value) {
		prefix = ""
		if strings.HasPrefix(value, "# ") {
			return strings.TrimRight(m.base, "\r\n") + join([]string{"", "", value, ""}, m.base)
		}
	}
	lines := append([]string(nil), m.lines...)
	if m.insert {
		lines = append(lines, "")
		copy(lines[m.row+1:], lines[m.row:])
		lines[m.row] = prefix + value
	} else if m.row < len(lines) {
		lines[m.row] = prefix + value
	} else {
		lines = append(lines, prefix+value)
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
				for _, sec := range m.sections {
					if sec.closed && sec.row < i && i < sec.end {
						sec.closed = false
						m.folds[sec.key] = false
					}
				}
				m.row = i
				m.refreshVisible()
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
func (m *model) mouseMode() tea.Cmd {
	if m.editing {
		return tea.DisableMouse
	}
	return tea.EnableMouseCellMotion
}
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	defer m.report()
	switch v := msg.(type) {
	case visitResult:
		m.note = string(v)
		return m, nil
	case editResult:
		m.inNano = false
		if v.err != nil {
			m.note = fmt.Sprintf("%v · draft: %s", v.err, v.draft)
			return m, m.mouseMode()
		}
		if v.text != m.base {
			m.persist(v.text)
			if m.note != "Saved" && !strings.HasPrefix(m.note, "Disk changed; draft:") {
				m.note += " · draft: " + v.draft
				return m, m.mouseMode()
			}
			m.selectTask(true)
		}
		os.RemoveAll(filepath.Dir(v.draft))
		return m, m.mouseMode()
	case tea.WindowSizeMsg:
		m.sel = selection{}
		m.w = max(1, v.Width)
		m.h = max(2, v.Height)
		m.input.Width = max(1, m.w-3)
	case tick:
		if s, e := readFile(m.path); e != nil {
			m.note = e.Error()
		} else if s != m.base {
			if m.editing || m.inNano {
				m.note = "Disk changed · save keeps a private draft"
			} else {
				m.load(s)
				m.selectTask(true)
			}
		}
		return m, poll()
	case tea.MouseMsg:
		if !m.editing && !m.inNano {
			if v.Action == tea.MouseActionPress && v.Button == tea.MouseButtonLeft {
				view, hits := m.layout()
				if v.Y >= 0 && v.Y < len(hits) && (v.Y+1 >= len(hits) || hits[v.Y+1] != hits[v.Y]) {
					o := m.owner(hits[v.Y])
					line := ansi.Strip(strings.Split(view, "\n")[v.Y])
					label := o.label(max(1, m.w-2))
					end := ansi.StringWidth(line)
					if o.id != "" && strings.HasSuffix(line, label) && v.X >= end-ansi.StringWidth(label) && v.X < end {
						m.row = hits[v.Y]
						m.sel = selection{}
						return m, visitOwner(o)
					}
				}
			}
			m.badgeFocus = false
			switch v.Button {
			case tea.MouseButtonWheelUp:
				m.sel = selection{}
				m.step(-1)
			case tea.MouseButtonWheelDown:
				m.sel = selection{}
				m.step(1)
			default:
				m.mouse(v, time.Now())
			}
		}
	case tea.KeyMsg:
		k := v.String()
		if m.editing {
			if s := m.matches(); s != nil {
				n := len(s.items)
				switch k {
				case "esc":
					m.dismissed = s.token
					return m, nil
				case "up", "down":
					if n > 0 {
						step := 1
						if k == "up" {
							step = -1
						}
						m.matchIndex = (m.matchIndex + step + n) % n
					}
					return m, nil
				case "tab", "enter":
					if n > 0 {
						m.accept(s)
					}
					return m, nil
				}
			}
			switch k {
			case "esc", "ctrl+x":
				m.editing = false
				m.insert = false
				m.row = min(m.row, m.bottom())
				m.note = ""
			case "enter", "ctrl+o", "ctrl+s":
				if strings.TrimSpace(m.input.Value()) != "" {
					isTop := strings.HasPrefix(m.input.Value(), "# ")
					m.persist(m.proposed())
					if isTop && m.note == "Saved" {
						m.row = len(m.lines) - 2
					}
				}
			default:
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				m.dismissed = ""
				m.matchIndex = 0
				return m, cmd
			}
			return m, m.mouseMode()
		}
		if v.Type == tea.KeyRunes && k != " " {
			return m, nil
		}
		if k == "ctrl+c" && m.sel.active {
			text := m.selectedText()
			m.sel = selection{}
			if m.clipboard != nil && text != "" {
				if e := copyText(m.clipboard, text); e != nil {
					m.note = e.Error()
				} else {
					m.note = "Copied"
				}
			}
			return m, nil
		}
		m.sel = selection{}
		m.note = ""
		if k == "tab" {
			m.badgeFocus = !m.badgeFocus && m.owner(m.row).id != ""
			return m, nil
		}
		if k == "enter" && m.badgeFocus {
			m.badgeFocus = false
			return m, visitOwner(m.owner(m.row))
		}
		m.badgeFocus = false
		switch k {
		case "ctrl+c", "ctrl+x":
			return m, tea.Quit
		case "shift+up":
			m.move(-1)
		case "shift+down":
			m.move(1)
		case "up":
			m.step(-1)
		case "down":
			m.step(1)
		case "pgup":
			m.step(-max(1, m.h-2))
		case "pgdown":
			m.step(max(1, m.h-2))
		case "home":
			m.row = 0
		case "end":
			m.row = m.visible[len(m.visible)-1]
		case "enter":
			if !m.toggle() {
				m.follow()
			}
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
			if m.toggle() {
				break
			}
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
		case "ctrl+e":
			return m, m.edit()
		case "ctrl+a":
			if sec := m.sections[m.row]; sec != nil && sec.closed {
				m.toggle()
			}
			m.dismissed = ""
			m.matchIndex = 0
			m.prefix = m.newPrefix()
			m.editing = true
			m.input.SetValue("")
			if m.row < m.bottom() {
				m.row++
				m.insert = true
			}
			m.input.CursorEnd()
			return m, tea.Batch(m.input.Focus(), m.mouseMode())
		}
	}
	return m, nil
}
func (m *model) View() string {
	view, _ := m.layout()
	return view
}

// Render and hit-test the same viewport: every continuation row selects its source line.
func (m *model) layout() (string, []int) {
	var rows []string
	var logical []int
	at := 0
	for _, i := range m.visible {
		s := ""
		if i < len(m.lines) {
			s = m.lines[i]
		}
		r := renderLine(s, max(1, m.w-2), m.color)
		if sec := m.sections[i]; sec != nil {
			r = sec.render(max(1, m.w-4), m.color)
		}
		for j, l := range r {
			lead := "  "
			if i == m.row && j == 0 {
				lead = paint("› ", "36", m.color)
				at = len(rows)
			}
			rows = append(rows, lead+l)
			logical = append(logical, i)
		}
	}
	pad := min(2, max(0, (m.w-1)/2))
	inner := max(1, m.w-2*pad)
	margin := strings.Repeat(" ", pad)
	chip := func(key, label string) string { return paint(key, "7", m.color) + " " + label }
	chips := []string{chip("^X", "Quit"), chip("^A", "Add"), chip("^E", "Edit"), chip("Spc", "Cycle"), chip("↵", "Link")}
	if m.badgeFocus {
		chips = []string{chip("↵", "Visit "+m.owner(m.row).name), chip("Tab", "Back")}
	}
	picker := m.matches()
	picks := m.matchRows(picker, inner)
	if m.editing {
		chips = []string{chip("^O", "Add task"), chip("^X", "Cancel")}
	}
	if picker != nil {
		chips = []string{chip("↑↓", "Choose"), chip("Tab/↵", "Insert"), chip("Esc", "Dismiss")}
	}
	footer := shortcutRows(chips, inner)
	if m.note != "" {
		hint := strings.Map(func(r rune) rune {
			if r < 32 || (r >= 127 && r <= 159) {
				return ' '
			}
			return r
		}, m.note)
		footer = strings.Split(ansi.Wrap(hint, inner, ""), "\n")
	}
	var header []string
	if len(m.sections) == 0 {
		count := ansi.Truncate(progress(m.lines), inner, "")
		header = []string{margin + strings.Repeat(" ", inner-ansi.StringWidth(count)) + count}
	}
	space := 1
	if m.h < 10 {
		space = 0
	}
	h := max(1, m.h-len(header)-len(footer)-2*space)
	if m.editing {
		h = max(1, h-1-len(picks))
	}
	start := min(max(0, at-h/2), max(0, len(rows)-h))
	if m.sel.hold {
		start = min(m.sel.top, max(0, len(rows)-h))
	} else {
		m.sel.top = start
	}
	end := min(start+h, len(rows))
	var hits []int
	if space > 0 {
		hits = append(hits, -1)
	}
	for range header {
		hits = append(hits, -1)
	}
	hits = append(hits, logical[start:end]...)
	rows = rows[start:end]
	content := header
	content = append(content, rows...)
	if m.editing {
		content = append(content, margin+ansi.Truncate(m.prefix+m.input.View(), inner, "…"))
		for _, p := range picks {
			content = append(content, margin+p)
		}
	}
	if space > 0 {
		content = append([]string{""}, content...)
	}
	for len(content)+len(footer) < m.h {
		content = append(content, "")
	}
	for _, l := range footer {
		left := pad
		if m.note == "" {
			left += max(0, (inner-ansi.StringWidth(l))/2)
		}
		content = append(content, strings.Repeat(" ", left)+l)
	}
	for y, line := range content {
		w := ansi.StringWidth(line)
		lo, hi := m.sel.bounds(y, w)
		if hi > lo {
			content[y] = ansi.Cut(line, 0, lo) + "\x1b[7m" + ansi.Strip(ansi.Cut(line, lo, hi)) + "\x1b[0m" + ansi.Cut(line, hi, w)
		}
	}
	return strings.Join(content, "\n"), hits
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
	m := &model{clipboard: os.Stdout, path: p, w: *width, h: 24, color: os.Getenv("NO_COLOR") == "", input: textinput.New()}
	m.load(s)
	m.selectTask(false)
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
	_, e = tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return e
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
