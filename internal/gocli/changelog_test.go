package gocli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
)

func TestReleaseSection(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"# Changelog\n## Unreleased\nlater\n## [1.2.0] - 2025-04-01\r\n### Fixed\n- 本次修复\n## 1.1.0\nold", "- 本次修复"},
		{"## v1.2.0-rc.1\npreview\n## v1.2.01\nother", ""},
		{"# Version 1.2.0\none\ntwo\nthree\nfour", "one\ntwo\nthree"},
		{"1.2.0\n=====\ntext\u202e here\n1.1.0\nolder", "text here"},
		{"## v1.2.0\n" + strings.Repeat("测", 260), strings.Repeat("测", 120) + "…"},
		{"No version label\nSee v1.2.0", ""},
	} {
		if got := releaseSection(strings.NewReader(tc.input), "v1.2.0"); got != tc.want {
			t.Errorf("%q != %q", got, tc.want)
		}
	}
}

func TestChangelogGuards(t *testing.T) {
	testproxy.Start(t, nil)
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	in, err := Prepare(s)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Changelog(t.Context(), in, "example.com/lib", "v1.2.0"); err != nil || got != "" {
		t.Fatal(got, err)
	}
	if _, err := Changelog(t.Context(), in, "example.com/lib", "latest"); err != ErrQuery {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Changelog(ctx, in, "example.com/lib", "v1.2.0"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if after, err := Prepare(s); err != nil || after.Key != in.Key {
		t.Fatal(err, "files changed")
	}
}
