package main

import (
	"github.com/charmbracelet/x/ansi"
	"sort"
	"strings"
	"unicode"
)

type taskMatch struct {
	id, title string
	score     int
}
type suggestions struct {
	start, end int
	token      string
	items      []taskMatch
}

func tokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_'
}

// Prefer exact IDs, then prefixes, then compact subsequences of the title.
func rank(query, s string) int {
	if query == "" {
		return 0
	}
	s = strings.ToLower(s)
	if strings.HasPrefix(s, query) {
		return 200
	}
	needle := []rune(query)
	j, first, last := 0, -1, 0
	for i, r := range []rune(s) {
		if r == needle[j] {
			if first < 0 {
				first = i
			}
			last = i
			j++
			if j == len(needle) {
				return 100 - min(99, last-first+first/2)
			}
		}
	}
	return -1
}
func (m *model) matches() *suggestions {
	if !m.editing {
		return nil
	}
	r := []rune(m.input.Value())
	end := m.input.Position()
	start := end
	for start > 0 && tokenRune(r[start-1]) {
		start--
	}
	if start == 0 || r[start-1] != '#' || (start > 1 && tokenRune(r[start-2])) {
		return nil
	}
	start--
	token := string(r[start:end])
	if m.dismissed == token {
		return nil
	}
	query := strings.ToLower(token[1:])
	for end < len(r) && tokenRune(r[end]) {
		end++
	}
	s := &suggestions{start: start, end: end, token: token}
	for _, line := range m.lines {
		line, _ = ownerOf(line)
		t := task.FindStringSubmatch(line)
		if t == nil || t[4] == "" {
			continue
		}
		id := strings.TrimSpace(t[4])
		title := markup(t[5], false)
		score := max(rank(query, id[1:]), rank(query, title))
		if query == id[1:] {
			score = 300
		}
		if score >= 0 {
			s.items = append(s.items, taskMatch{id, title, score})
		}
	}
	sort.SliceStable(s.items, func(i, j int) bool { return s.items[i].score > s.items[j].score })
	return s
}
func (m *model) accept(s *suggestions) {
	r := []rune(m.input.Value())
	id := s.items[m.matchIndex%len(s.items)].id
	rest := string(r[s.end:])
	sp := ""
	if rest == "" {
		sp = " "
	}
	left := string(r[:s.start]) + id + sp
	m.input.SetValue(left + rest)
	m.input.SetCursor(len([]rune(left)))
	m.dismissed = id
	m.matchIndex = 0
}
func (m *model) matchRows(s *suggestions, width int) []string {
	if s == nil {
		return nil
	}
	if len(s.items) == 0 {
		return []string{ansi.Truncate("No matching tasks", width, "…")}
	}
	selected := m.matchIndex % len(s.items)
	n := min(3, len(s.items))
	start := min(max(0, selected-1), len(s.items)-n)
	var rows []string
	for i := start; i < start+n; i++ {
		p := "  "
		if i == selected {
			p = paint("› ", "36", m.color)
		}
		item := s.items[i]
		rows = append(rows, ansi.Truncate(p+paint(item.id, "3;90", m.color)+"  "+item.title, width, "…"))
	}
	return rows
}
func shortcutRows(chips []string, width int) []string {
	for n := 1; n <= len(chips); n++ {
		var rows []string
		idx := 0
		for i := 0; i < n; i++ {
			k := len(chips) / n
			if i < len(chips)%n {
				k++
			}
			row := strings.Join(chips[idx:idx+k], "  ")
			if ansi.StringWidth(row) > width {
				break
			}
			rows = append(rows, row)
			idx += k
		}
		if idx == len(chips) {
			return rows
		}
	}
	var rows []string
	for _, c := range chips {
		rows = append(rows, ansi.Truncate(c, width, "…"))
	}
	return rows
}
