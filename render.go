package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

var task = regexp.MustCompile(`^( *)([-+*]) +\[([ /xX])\] +(#[a-z]+ +)?(.*)$`)
var inline = regexp.MustCompile("`[^`]+`|\\*\\*[^*]+\\*\\*|\\*[^*]+\\*|\\[[^\\]]+\\]\\([^)]+\\)|#[a-z]+\\b")
var link = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
var heading = regexp.MustCompile(`^#{1,6} +`)
var ref = regexp.MustCompile(`#[a-z]+\b`)

func paint(s, code string, color bool) string {
	if !color || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
func markup(s string, color bool) string {
	return inline.ReplaceAllStringFunc(s, func(t string) string {
		switch t[0] {
		case '#':
			return paint(t, "3;90", color)
		case '`':
			return paint(t[1:len(t)-1], "36", color)
		case '[':
			return paint(link.FindStringSubmatch(t)[1], "4", color)
		default:
			if strings.HasPrefix(t, "**") {
				return paint(t[2:len(t)-2], "1", color)
			}
			return paint(t[1:len(t)-1], "3", color)
		}
	})
}
func renderLine(line string, width int, color bool) []string {
	line, owner := ownerOf(line)
	line = strings.ReplaceAll(line, "\t", "    ")
	prefix := ""
	body := line
	if m := task.FindStringSubmatch(line); m != nil {
		glyph, code := "□", "90"
		switch m[3] {
		case "/":
			glyph, code = "◩", "36"
		case "x", "X":
			glyph, code = "✓", "32"
		}
		prefix = m[1] + paint(glyph, code, color) + " " + paint(m[4], "3;90", color)
		body = markup(m[5], color)
	} else if h := heading.FindString(line); h != "" {
		body = paint(strings.TrimPrefix(line, h), "1", color)
	} else {
		body = markup(body, color)
	}
	pad := ansi.StringWidth(prefix)
	if pad >= width {
		prefix = ""
		pad = 0
	}
	rows := strings.Split(ansi.Wrap(body, max(1, width-pad), ""), "\n")
	for i := range rows {
		if i == 0 {
			rows[i] = prefix + rows[i]
		} else {
			rows[i] = strings.Repeat(" ", pad) + rows[i]
		}
	}
	if owner.id != "" {
		badge := owner.label(width)
		last := len(rows) - 1
		gap := width - ansi.StringWidth(rows[last]) - ansi.StringWidth(badge)
		if gap < 2 {
			rows = append(rows, "")
			last++
			gap = width - ansi.StringWidth(badge)
		}
		rows[last] += strings.Repeat(" ", max(0, gap)) + paint(badge, "4;36", color)
	}
	return rows
}
func summary(lines []string) (int, int) {
	done, n := 0, 0
	for _, l := range lines {
		if m := task.FindStringSubmatch(l); m != nil {
			n++
			if strings.EqualFold(m[3], "x") {
				done++
			}
		}
	}
	return done, n
}
func progress(lines []string) string { d, n := summary(lines); return fmt.Sprintf("%d/%d done", d, n) }
