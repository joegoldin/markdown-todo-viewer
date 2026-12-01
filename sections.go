package main

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"sort"
	"strings"
)

type section struct {
	row, end, level, done, total int
	key, title                   string
	closed                       bool
	handoff                      bool
	notes                        int
}

// Fold state is presentation only. Key by heading ancestry and occurrence, so
// an external task insertion above a heading doesn't reset its fold.
func (m *model) indexSections() {
	m.sections = map[int]*section{}
	if m.folds == nil {
		m.folds = map[string]bool{}
	}
	var stack []*section
	seen := map[string]int{}
	var root *section
	var fence string
	for i, line := range m.lines {
		trim := strings.TrimLeft(line, " ")
		if fence != "" {
			if rest, ok := strings.CutPrefix(trim, fence); ok && strings.Trim(rest, fence[:1]+" \t") == "" {
				fence = ""
			}
			continue
		}
		if len(line)-len(trim) <= 3 && (strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~")) {
			fence = trim[:len(trim)-len(strings.TrimLeft(trim, trim[:1]))]
			continue
		}
		h := heading.FindString(line)
		if h != "" {
			level := len(strings.TrimSpace(h))
			title := strings.TrimSpace(line[len(h):])
			for len(stack) > 0 && stack[len(stack)-1].level >= level {
				stack[len(stack)-1].end = i
				stack = stack[:len(stack)-1]
			}
			key := m.path
			if len(stack) > 0 {
				key = stack[len(stack)-1].key
			}
			key += "\x00" + h + title
			seen[key]++
			s := &section{row: i, end: len(m.lines), level: level, key: fmt.Sprintf("%s:%d", key, seen[key]), title: title}
			if len(stack) == 0 {
				if root != nil {
					root.closed = true
				}
				root = s
			}
			s.handoff = strings.EqualFold(title, "Handoff notes")
			s.closed = s.handoff
			stack = append(stack, s)
			m.sections[i] = s
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			for _, s := range stack {
				if s.handoff {
					s.notes++
				}
			}
		}
		if t := task.FindStringSubmatch(line); t != nil {
			for _, s := range stack {
				s.total++
				if strings.EqualFold(t[3], "x") {
					s.done++
				}
			}
		}
	}
	for _, s := range m.sections {
		if closed, ok := m.folds[s.key]; ok {
			s.closed = closed
		}
	}
	m.refreshVisible()
}
func (m *model) refreshVisible() {
	m.visible = m.visible[:0]
	for i := 0; i <= m.bottom(); {
		m.visible = append(m.visible, i)
		if s := m.sections[i]; s != nil && s.closed {
			if s.end == len(m.lines) {
				break
			}
			i = s.end
		} else {
			i++
		}
	}
	i := sort.SearchInts(m.visible, m.row)
	if i == len(m.visible) || m.visible[i] != m.row {
		m.row = m.visible[max(0, i-1)]
	}
}
func (m *model) step(delta int) {
	i := sort.SearchInts(m.visible, m.row)
	m.row = m.visible[max(0, min(len(m.visible)-1, i+delta))]
}
func (m *model) toggle() bool {
	s := m.sections[m.row]
	if s == nil {
		return false
	}
	s.closed = !s.closed
	m.folds[s.key] = s.closed
	m.sel = selection{}
	m.refreshVisible()
	return true
}
func (s *section) render(width int, color bool) []string {
	mark := "▾ "
	if s.closed {
		mark = "▸ "
	}
	indent := strings.Repeat("  ", min(s.level-1, 3))
	count := fmt.Sprintf("%d/%d done", s.done, s.total)
	if s.handoff {
		count = fmt.Sprintf("(%d)", s.notes)
	}
	lead := indent + mark
	room := width - ansi.StringWidth(lead) - ansi.StringWidth(count) - 1
	rows := strings.Split(ansi.Wrap(s.title, max(1, room), ""), "\n")
	if room < 2 {
		rows = append([]string{""}, strings.Split(ansi.Wrap(s.title, max(1, width-ansi.StringWidth(lead)), ""), "\n")...)
	}
	for i, text := range rows {
		p := strings.Repeat(" ", ansi.StringWidth(lead))
		if i == 0 {
			p = lead
		}
		line := p + text
		if i == 0 {
			line += strings.Repeat(" ", max(0, width-ansi.StringWidth(line)-ansi.StringWidth(count))) + count
		}
		line = ansi.Truncate(line, width, "")
		if !s.closed {
			line = paint(line+strings.Repeat(" ", width-ansi.StringWidth(line)), "7", color)
		}
		rows[i] = line
	}
	return rows
}
