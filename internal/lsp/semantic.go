package lsp

import (
	"strings"

	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
)

// Use standard token types so the editor selects the colors for its theme.
const (
	directiveToken = iota
	pathToken
	versionToken
	commentToken
)

var semanticTypes = [...]string{
	directiveToken: "keyword",
	pathToken:      "string",
	versionToken:   "number",
	commentToken:   "comment",
}

// Highlight the current text even when an unfinished line prevents x/mod
// from parsing the file. These spans never authorize queries or edits.
func (d *openDocument) semanticTokens() []uint32 {
	data := []uint32{}
	if d == nil || d.snapshot.IsSum {
		return data
	}
	var previous position
	emit := func(start, length int, kind uint32) {
		r, err := d.snapshot.Range(start, start+length)
		if err != nil || r.Start.Line != r.End.Line || length == 0 {
			return
		}
		line, col := r.Start.Line-previous.Line, r.Start.Character
		if line == 0 {
			col -= previous.Character
		}
		data = append(data, uint32(line), uint32(col), uint32(r.End.Character-r.Start.Character), kind, 0)
		previous = r.Start
	}

	text := d.snapshot.Text()
	block := ""
	for start := 0; start < len(text); {
		end := len(text)
		if i := strings.IndexAny(text[start:], "\r\n"); i >= 0 {
			end = start + i
		}
		block = highlightLine(text[start:end], end, block, emit)
		start = end + 1
	}
	return data
}

func highlightLine(line string, end int, block string, emit func(int, int, uint32)) string {
	directive := block
	arg, fields := 0, 0
	for {
		line = strings.TrimLeft(line, " \t")
		start := end - len(line)
		if line == "" {
			return block
		}
		if strings.HasPrefix(line, "//") {
			emit(start, len(line), commentToken)
			return block
		}
		switch line[0] {
		case '(':
			block = directive
			line = line[1:]
			continue
		case ')':
			block, directive = "", ""
			line = line[1:]
			continue
		case '[', ']', ',', '{', '}':
			line = line[1:]
			continue
		}
		// The longest directive is "replace path version => path version".
		// Bound column lookups even for a long pasted line of invalid text.
		if fields == 6 {
			return block
		}
		fields++
		field, err := modfile.FieldPrefix(line)
		if err != nil || field == "" {
			return block
		}
		line = line[len(field):]
		if directive == "" {
			switch field {
			case "module", "go", "toolchain", "require", "replace", "exclude", "retract", "tool", "ignore", "godebug":
				emit(start, len(field), directiveToken)
				directive = field
			default:
				return block
			}
			continue
		}
		if directive == "replace" && field == "=>" {
			arg = 0
			continue
		}
		switch directive {
		case "toolchain":
			if field == "default" {
				emit(start, len(field), directiveToken)
			} else {
				emit(start, len(field), versionToken)
			}
		case "go", "retract":
			emit(start, len(field), versionToken)
		case "godebug":
			if _, value, ok := strings.Cut(field, "="); ok {
				emit(start+len(field)-len(value), len(value), versionToken)
			}
		default:
			if arg == 0 {
				emit(start, len(field), pathToken)
			} else {
				emit(start, len(field), versionToken)
			}
		}
		arg++
	}
}
