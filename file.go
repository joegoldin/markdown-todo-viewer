package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

var conflict = errors.New("file changed on disk")

func readFile(path string) (string, error) {
	info, e := os.Stat(path)
	if e != nil {
		return "", e
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("not a regular file: %s", path)
	}
	f, e := os.ReadFile(path)
	if e != nil {
		return "", e
	}
	return document(f)
}

func document(f []byte) (string, error) {
	s := string(f)
	if !utf8.ValidString(s) || strings.IndexFunc(strings.ReplaceAll(s, "\r\n", "\n"), func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) >= 0 {
		return "", errors.New("expected UTF-8 Markdown without terminal control characters")
	}
	return s, nil
}
func split(s string) []string { return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") }
func join(lines []string, base string) string {
	sep := "\n"
	if strings.Contains(base, "\r\n") {
		sep = "\r\n"
	}
	return strings.Join(lines, sep)
}
func privateCopy(dir, pattern, s string) (string, error) {
	f, e := os.CreateTemp(dir, pattern)
	if e != nil {
		return "", e
	}
	_, e = f.WriteString(s)
	if ce := f.Close(); e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}
func save(path, base, s string) error {
	info, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", path)
	}
	tmp, e := privateCopy(filepath.Dir(path), ".todo-save-*", s)
	if e != nil {
		return e
	}
	defer os.Remove(tmp)
	if e = os.Chmod(tmp, info.Mode().Perm()); e != nil {
		return e
	}
	old, e := readFile(path)
	if e != nil {
		return e
	}
	if old != base {
		return conflict
	}
	return os.Rename(tmp, path)
}
