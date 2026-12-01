package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type point struct{ x, y int }
type selection struct {
	anchor, from, to, last point
	pressed, active, hold  bool
	clicks, top            int
	lastTime               time.Time
}

func before(a, b point) bool { return a.y < b.y || a.y == b.y && a.x < b.x }

var words = regexp.MustCompile(`[\pL\pM\pN_#-]+|\s+|[^\pL\pM\pN_#\s-]`)

func (m *model) mouse(v tea.MouseMsg, now time.Time) {
	if v.Action == tea.MouseActionRelease {
		m.sel.pressed = false
		return
	}
	if v.Button != tea.MouseButtonLeft {
		return
	}
	view, hits := m.layout()
	if v.Y < 0 || v.Y >= len(hits) || hits[v.Y] < 0 {
		return
	}
	rows := strings.Split(ansi.Strip(view), "\n")
	p := point{min(max(2, v.X), max(2, ansi.StringWidth(rows[v.Y]))), v.Y}
	s := &m.sel
	if v.Action == tea.MouseActionMotion {
		if s.pressed && p != s.anchor {
			s.from, s.to = s.anchor, p
			if before(s.to, s.from) {
				s.from, s.to = s.to, s.from
			}
			s.to.x++
			s.active = true
		}
		return
	}
	if v.Action != tea.MouseActionPress {
		return
	}
	if p == s.last && now.Sub(s.lastTime) < 450*time.Millisecond {
		s.clicks = s.clicks%3 + 1
	} else {
		s.clicks = 1
	}
	s.last, s.lastTime, s.anchor = p, now, p
	s.hold = true
	s.pressed = true
	s.active = false
	m.row = hits[v.Y]
	if sec := m.sections[m.row]; sec != nil && v.X < 4+2*min(sec.level-1, 3) {
		m.toggle()
		return
	}
	switch s.clicks {
	case 2:
		for _, span := range words.FindAllStringIndex(rows[p.y], -1) {
			left := ansi.StringWidth(rows[p.y][:span[0]])
			right := left + ansi.StringWidth(rows[p.y][span[0]:span[1]])
			if p.x >= left && p.x < right {
				s.from, s.to = point{max(2, left), p.y}, point{right, p.y}
				s.active = true
				break
			}
		}
	case 3:
		lo, hi := p.y, p.y
		for lo > 0 && hits[lo-1] == m.row {
			lo--
		}
		for hi+1 < len(hits) && hits[hi+1] == m.row {
			hi++
		}
		s.from, s.to = point{2, lo}, point{ansi.StringWidth(rows[hi]), hi}
		s.active = true
	}
}
func (s selection) bounds(y, width int) (int, int) {
	if !s.active || y < s.from.y || y > s.to.y {
		return 0, 0
	}
	lo, hi := 2, width
	if y == s.from.y {
		lo = max(2, s.from.x)
	}
	if y == s.to.y {
		hi = min(width, s.to.x)
	}
	return lo, hi
}
func (m *model) selectedText() string {
	view, hits := m.layout()
	var out strings.Builder
	last := -1
	for y, line := range strings.Split(ansi.Strip(view), "\n") {
		lo, hi := m.sel.bounds(y, ansi.StringWidth(line))
		if y >= len(hits) || !m.sel.active || y < m.sel.from.y || y > m.sel.to.y {
			continue
		}
		piece := ansi.Cut(line, lo, hi)
		if last >= 0 {
			if last == hits[y] {
				out.WriteByte(' ')
				piece = strings.TrimLeft(piece, " ")
			} else {
				out.WriteByte('\n')
			}
		}
		out.WriteString(piece)
		last = hits[y]
	}
	return out.String()
}
func copyText(w io.Writer, s string) error {
	_, err := fmt.Fprintf(w, "\x1b]52;c;%s\x1b\\", base64.StdEncoding.EncodeToString([]byte(s)))
	return err
}
