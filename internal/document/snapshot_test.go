package document

import (
	"crypto/sha256"
	"testing"
)

func TestPositionRoundTrip(t *testing.T) {
	const text = "\ufeff列🧪\tA\r\n\n中\rZ\n"
	for _, enc := range []string{UTF16, UTF32} {
		t.Run(enc, func(t *testing.T) {
			s, err := (File{URI: "file:///a/go.mod", ModuleRoot: "/a"}).Snapshot(text, 17, 42, enc)
			if err != nil {
				t.Fatal(err)
			}
			if s.Text() != text || s.Digest != sha256.Sum256([]byte(text)) || s.Version != 17 || s.Generation != 42 || s.ModuleRoot != "/a" {
				t.Fatal("snapshot metadata changed")
			}
			col := 3
			if enc == UTF16 {
				col = 4
			}
			for off, want := range map[int]Position{
				0: {0, 0}, 3: {0, 1}, 6: {0, 2}, 10: {0, col}, 11: {0, col + 1}, 12: {0, col + 2},
				14: {1, 0}, 15: {2, 0}, 18: {2, 1}, 19: {3, 0}, 20: {3, 1}, 21: {4, 0},
			} {
				got, err := s.Position(off)
				if err != nil || got != want {
					t.Errorf("Position(%d)=%v, %v; want %v", off, got, err, want)
				}
				back, err := s.Offset(want)
				if err != nil || back != off {
					t.Errorf("Offset(%v)=%d, %v; want %d", want, back, err, off)
				}
			}
			for _, bad := range []int{-1, 1, 4, 7, 8, 9, 13, 16, len(text) + 1} {
				if _, err := s.Position(bad); err == nil {
					t.Errorf("accepted offset %d", bad)
				}
			}
			for _, bad := range []Position{{-1, 0}, {0, -1}, {0, col + 3}, {1, 1}, {4, 1}, {5, 0}} {
				if _, err := s.Offset(bad); err == nil {
					t.Errorf("accepted position %v", bad)
				}
			}
			if enc == UTF16 {
				if _, err := s.Offset(Position{0, 3}); err == nil {
					t.Error("accepted split surrogate")
				}
			}
			r, err := s.Range(6, 18)
			if err != nil || r.Start != (Position{0, 2}) || r.End != (Position{2, 1}) || !r.Contains(r.Start) || r.Contains(r.End) {
				t.Fatal(r, err)
			}
			for _, pair := range [][2]int{{10, 6}, {-1, 1}, {0, 7}} {
				if _, err := s.Range(pair[0], pair[1]); err == nil {
					t.Error(pair)
				}
			}
		})
	}
}

func TestEmptyAndInvalidSnapshots(t *testing.T) {
	file := File{}
	s, err := file.Snapshot("", 0, 1, UTF16)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := s.Position(0); err != nil || p != (Position{}) {
		t.Fatal(p, err)
	}
	if _, err := file.Snapshot("\xff", 1, 2, UTF32); err == nil {
		t.Error("bad UTF-8")
	}
	if _, err := file.Snapshot("abc", 1, 2, "utf-8"); err == nil {
		t.Error("bad encoding")
	}
}

func FuzzPositionRoundTrip(f *testing.F) {
	f.Add("原文🧪\r\n", 7)
	f.Add("\n", 1)
	f.Add("😀", 2)
	f.Fuzz(func(t *testing.T, text string, off int) {
		for _, enc := range []string{UTF16, UTF32} {
			s, err := (File{}).Snapshot(text, 0, 1, enc)
			if err != nil {
				return
			}
			p, err := s.Position(off)
			if err != nil {
				continue
			}
			if got, err := s.Offset(p); err != nil || got != off {
				t.Fatal(off, p, got, err)
			}
		}
	})
}
