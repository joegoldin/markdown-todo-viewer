package main

import "strings"

// A sibling ends before the next line at its indentation or shallower. Keep
// nested tasks and indented notes with their parent, but leave separators alone.
func groupEnd(lines []string, row, indent int) int {
	end := row + 1
	for i := end; i < len(lines); i++ {
		s := lines[i]
		if strings.TrimSpace(s) == "" {
			continue
		}
		if len(s)-len(strings.TrimLeft(s, " ")) <= indent {
			break
		}
		end = i + 1
	}
	return end
}
func (m *model) move(delta int) {
	if m.sections[m.row] != nil {
		return
	}
	ls := append([]string(nil), m.lines...)
	n := len(ls)
	if n > 0 && ls[n-1] == "" {
		n--
	}
	if m.row >= n {
		return
	}
	start := m.row
	t := task.FindStringSubmatch(ls[start])
	end := start + 1
	other := start + delta
	otherEnd := other + 1
	if t != nil {
		indent := len(t[1])
		end = groupEnd(ls[:n], start, indent)
		if delta > 0 {
			other = end
			for other < n && strings.TrimSpace(ls[other]) == "" {
				other++
			}
		} else {
			for other >= 0 {
				l := ls[other]
				if strings.TrimSpace(l) != "" && len(l)-len(strings.TrimLeft(l, " ")) <= indent {
					break
				}
				other--
			}
		}
		if other < 0 || other >= n {
			return
		}
		sibling := task.FindStringSubmatch(ls[other])
		if sibling == nil || len(sibling[1]) != indent {
			return
		}
		otherEnd = groupEnd(ls[:n], other, indent)
	} else if other < 0 || other >= n || m.sections[other] != nil {
		return
	}
	a, b, c, d := start, end, other, otherEnd
	row := start + (otherEnd - end)
	if delta < 0 {
		a, b, c, d = other, otherEnd, start, end
		row = other
	}
	part := append([]string{}, ls[c:d]...)
	part = append(part, ls[b:c]...)
	part = append(part, ls[a:b]...)
	copy(ls[a:d], part)
	m.persist(join(ls, m.base))
	if m.note == "Saved" {
		m.row = row
	}
}
