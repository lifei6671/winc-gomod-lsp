// Package document maps immutable editor text to local Go module files.
package document

import (
	"crypto/sha256"
	"errors"
	"sort"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	UTF16 = "utf-16"
	UTF32 = "utf-32"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

func (p Position) Before(q Position) bool {
	return p.Line < q.Line || p.Line == q.Line && p.Character < q.Character
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func (r Range) Contains(p Position) bool {
	return !p.Before(r.Start) && p.Before(r.End)
}

// Snapshot is passed by value. The text and its index never change after construction.
// Version belongs to the client. Generation also distinguishes reopenings of the same URI.
type Snapshot struct {
	File
	Version    int32
	Generation uint64
	text       string
	Digest     [sha256.Size]byte
	encoding   string
	lines      []int
}

func (f File) Snapshot(text string, version int32, generation uint64, encoding string) (Snapshot, error) {
	if encoding != UTF16 && encoding != UTF32 {
		return Snapshot{}, errors.New("unsupported position encoding")
	}
	if !utf8.ValidString(text) {
		return Snapshot{}, errors.New("invalid UTF-8 document")
	}
	s := Snapshot{
		File: f, Version: version, Generation: generation,
		Digest: sha256.Sum256([]byte(text)),
		text:   text, encoding: encoding, lines: []int{0},
	}
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
		case '\n':
		default:
			continue
		}
		s.lines = append(s.lines, i+1)
	}
	return s, nil
}

func (s Snapshot) Text() string { return s.text }

func (s Snapshot) width(r rune) int {
	if s.encoding == UTF16 {
		return utf16.RuneLen(r)
	}
	return 1
}

// Position rejects offsets inside a code point or a CRLF pair. EOF is valid.
func (s Snapshot) Position(offset int) (Position, error) {
	if offset < 0 || offset > len(s.text) || len(s.lines) == 0 {
		return Position{}, errors.New("invalid byte offset")
	}
	if offset < len(s.text) && (!utf8.RuneStart(s.text[offset]) ||
		(offset > 0 && s.text[offset-1] == '\r' && s.text[offset] == '\n')) {
		return Position{}, errors.New("offset splits a character or line ending")
	}
	line := sort.Search(len(s.lines), func(i int) bool { return s.lines[i] > offset }) - 1
	column := 0
	for _, r := range s.text[s.lines[line]:offset] {
		column += s.width(r)
	}
	return Position{line, column}, nil
}

// Offset is strict for edits: never snap a split surrogate or an invalid column
// to a different character.
func (s Snapshot) Offset(p Position) (int, error) {
	if p.Line < 0 || p.Line >= len(s.lines) || p.Character < 0 {
		return 0, errors.New("invalid position")
	}
	i := s.lines[p.Line]
	for column := 0; column < p.Character; {
		if i == len(s.text) || s.text[i] == '\r' || s.text[i] == '\n' {
			return 0, errors.New("column past line end")
		}
		r, n := utf8.DecodeRuneInString(s.text[i:])
		column += s.width(r)
		if column > p.Character {
			return 0, errors.New("column splits surrogate pair")
		}
		i += n
	}
	return i, nil
}

func (s Snapshot) Range(start, end int) (Range, error) {
	if end < start {
		return Range{}, errors.New("reversed byte range")
	}
	a, err := s.Position(start)
	if err != nil {
		return Range{}, err
	}
	b, err := s.Position(end)
	if err != nil {
		return Range{}, err
	}
	return Range{a, b}, nil
}
