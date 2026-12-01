package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// A location hint is portable Markdown data, never a command or a focus target.
var ownerTag = regexp.MustCompile(` +<!-- pi-owner: id=([A-Za-z0-9:_-]{1,128}) name=([A-Za-z0-9][A-Za-z0-9._-]{0,23}) rex-block=(block:[a-fA-F0-9-]{36}) --> *$`)

type taskOwner struct{ id, name string }

func ownerOf(line string) (string, taskOwner) {
	if task.MatchString(line) {
		if ix := ownerTag.FindStringSubmatchIndex(line); ix != nil {
			return line[:ix[0]], taskOwner{line[ix[2]:ix[3]], line[ix[4]:ix[5]]}
		}
	}
	return line, taskOwner{}
}
func (o taskOwner) label(width int) string { return ansi.Truncate("π – "+o.name, width, "…") }
func (m *model) owner(row int) taskOwner {
	if row < 0 || row >= len(m.lines) {
		return taskOwner{}
	}
	_, o := ownerOf(m.lines[row])
	return o
}

type visitResult string

func visitOwner(o taskOwner) tea.Cmd {
	return func() tea.Msg {
		bin, err := os.Executable()
		if err != nil || os.Getenv("REX_BLOCK") == "" {
			return visitResult("Location unavailable outside Rex")
		}
		bin, err = filepath.EvalSymlinks(bin)
		if err != nil {
			return visitResult("Location unknown")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, filepath.Join(filepath.Dir(bin), "checklist-visit"), "visit", o.id).CombinedOutput()
		if err != nil {
			if msg := strings.TrimSpace(string(out)); msg != "" {
				return visitResult(msg)
			}
			return visitResult("Checklist navigation unavailable")
		}
		return visitResult("")
	}
}
