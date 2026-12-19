package lsp

import (
	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
)

const (
	sampleModule = "example.com/winc-p0"
	oldVersion   = "v0.41.0"
	newVersion   = "v0.42.0"
	tooltip      = "golang.org/x/mod  v0.41.0 → v0.42.0（离线样例）\n双击只改版本声明，不更新 go.sum。v0 次版本可能不兼容。"
)

// The P0 probe is isolated from real queries and workspace upgrades.
func sampleEdit(snapshot document.Snapshot, f *modfile.File) *edit {
	if f.Module != sampleModule || len(f.Require) != 1 || len(f.Replace)+len(f.Exclude) != 0 {
		return nil
	}
	req := f.Require[0]
	if req.Indirect || req.Path != "golang.org/x/mod" || req.Declared != oldVersion {
		return nil
	}
	return versionEdit(snapshot, req, newVersion)
}
