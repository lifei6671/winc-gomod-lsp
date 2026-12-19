package gocli

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/mod/module"
)

// Changelog lets the installed Go tool verify and locate the exact candidate.
// No module paths or credentials are sent to a separate release service.
func Changelog(ctx context.Context, in Input, path, version string) (string, error) {
	if module.Check(path, version) != nil || module.CanonicalVersion(version) != version || strings.Contains(path, "...") {
		return "", ErrQuery
	}
	return withFiles(in, func(_ *os.Root, modpath string) (string, error) {
		out, err := execute(ctx, in, "mod", "download", "-json", "-modfile="+modpath, path+"@"+version)
		if err != nil {
			return "", err
		}
		var m struct{ Path, Version, Dir, Error string }
		if json.NewDecoder(out).Decode(&m) != nil || m.Error != "" || m.Path != path || m.Version != version || !filepath.IsAbs(m.Dir) {
			return "", ErrIncomplete
		}
		root, err := os.OpenRoot(m.Dir)
		if err != nil {
			return "", ErrFiles
		}
		defer root.Close()
		for _, name := range []string{"CHANGELOG.md", "Changelog.md", "changelog.md", "CHANGELOG", "CHANGELOG.txt", "CHANGES.md", "CHANGES", "RELEASE_NOTES.md", "NEWS.md"} {
			info, err := root.Lstat(name)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			file, err := root.Open(name)
			if err != nil {
				return "", ErrFiles
			}
			note := releaseSection(file, version)
			file.Close()
			if note != "" {
				return note, nil
			}
		}
		return "", nil
	})
}

// Only quote a section whose heading identifies this version. Never present
// an Unreleased section or another version's notes as the requested release.
var heading = regexp.MustCompile(`^(?:#{1,6}\s+)?(?:[Rr]elease\s+|[Vv]ersion\s+)?\[?v?([0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.-]+)?)($|[\]\s:])`)

func releaseSection(r io.Reader, version string) string {
	s := bufio.NewScanner(io.LimitReader(r, 512<<10))
	want := strings.TrimSuffix(strings.TrimPrefix(version, "v"), "+incompatible")
	var lines []string
	level := -1
	for s.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(s.Text(), "\ufeff"))
		if line == "" {
			continue
		}
		depth := len(line) - len(strings.TrimLeft(line, "#"))
		if m := heading.FindStringSubmatch(line); m != nil {
			if level >= 0 {
				break
			}
			if strings.TrimSuffix(m[1], "+incompatible") == want {
				level = depth
			}
			continue
		}
		if level < 0 {
			continue
		}
		if depth > 0 && (level == 0 || depth <= level) {
			break
		}
		if depth > 0 || strings.Trim(line, "-=") == "" || !utf8.ValidString(line) {
			continue
		}
		line = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
				return ' '
			}
			return r
		}, line)
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		if runes := []rune(line); len(runes) > 120 {
			line = string(runes[:120]) + "…"
		}
		lines = append(lines, line)
		if len(lines) == 3 {
			break
		}
	}
	return strings.Join(lines, "\n")
}
