package lsp

import (
	"strconv"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"github.com/lifei6671/winc-gomod-lsp/internal/update"
)

type position = document.Position
type span = document.Range

type edit struct {
	Range   span   `json:"range"`
	NewText string `json:"newText"`
}

// The worker publishes only to its own openDocument. Match the declaration
// again before joining cached metadata to the current snapshot's byte range.
func (d *openDocument) matches(i int) bool {
	dep := d.parsed.Require[i]
	r := d.report.Results[i]
	return (!dep.Indirect || d.indirect) && dep.Path == r.Path && dep.Declared == r.Declared && r.State == update.Available && r.Candidate != ""
}

func (d *openDocument) hasReport() bool {
	return d.parsed != nil && len(d.report.Results) == len(d.parsed.Require) && d.upgraded == ""
}

func (d *openDocument) fresh(now time.Time) bool {
	return d.hasReport() && !d.checking && d.report.Err == nil && now.Before(d.report.ExpiresAt)
}

func (d *openDocument) hints(request span, now time.Time) []object {
	out := []object{}
	// Winc routes window/showMessage to its server log. Keep the save
	// instruction visible on the exact buffer that received the edit.
	if d.upgraded != "" && d.parsed != nil {
		for _, dep := range d.parsed.Require {
			if dep.Path != d.upgraded {
				continue
			}
			if pos, err := d.snapshot.Position(dep.VersionEnd); err == nil && request.Contains(pos) {
				out = append(out, object{"position": pos, "paddingLeft": true, "label": saveReminder})
			}
			return out
		}
	}
	report := d.report
	if d.mode == wave || !d.hasReport() {
		return out
	}
	for i, dep := range d.parsed.Require {
		if !d.matches(i) {
			continue
		}
		v := report.Results[i].Candidate
		e := versionEdit(d.snapshot, dep, v)
		if e != nil && request.Contains(e.Range.End) {
			if d.fresh(now) {
				out = append(out, hint(e, v, d.description(i, now)))
			} else {
				// Keep the last result visible without handing the client an edit.
				out = append(out, object{"position": e.Range.End, "paddingLeft": true,
					"label": "↑ " + v + d.staleLabel(), "tooltip": d.description(i, now)})
			}
		}
	}
	return out
}

func versionEdit(s document.Snapshot, d modfile.Dependency, version string) *edit {
	r, err := s.Range(d.VersionStart, d.VersionEnd)
	if err != nil || d.VersionStart == d.VersionEnd {
		return nil
	}
	if s.Text()[d.VersionStart] == '"' {
		version = strconv.Quote(version)
	}
	return &edit{Range: r, NewText: version}
}

func hint(e *edit, version, description string) object {
	return object{"position": e.Range.End, "label": "↑ " + version, "paddingLeft": true,
		"tooltip": description, "textEdits": []edit{*e}}
}
