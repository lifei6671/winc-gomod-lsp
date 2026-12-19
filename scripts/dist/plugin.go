package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/lifei6671/winc-gomod-lsp/internal/lsp"
)

const pluginID = "lifei6671.go-mod-lsp"

func pluginFiles(dir string) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, name := range []string{"plugin.json", "README.md", "README.zh-CN.md", "LICENSE"} {
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("expected regular file: %s", path)
		}
		if name != "plugin.json" && info.Size() > 1<<20 {
			return nil, fmt.Errorf("%s exceeds the 1 MiB registry limit", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(data) || len(bytes.TrimSpace(data)) == 0 {
			return nil, fmt.Errorf("expected nonempty UTF-8: %s", path)
		}
		files[name] = data
	}
	if err := checkManifest(files["plugin.json"]); err != nil {
		return nil, err
	}
	return files, nil
}

// The current plugin has no local resource references. Require an explicit
// review before adding any, widening file associations or starting new tools.
func checkManifest(data []byte) error {
	type object = map[string]any
	var m object
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	if err := uniqueKeys(json.NewDecoder(bytes.NewReader(data))); err != nil {
		return err
	}
	for _, field := range []string{"name", "description"} {
		if value, ok := m[field].(string); !ok || strings.TrimSpace(value) == "" {
			return fmt.Errorf("missing %s", field)
		}
		delete(m, field)
	}
	want := object{
		"manifestVersion": 1.0, "type": "declarative", "id": pluginID,
		"version": lsp.Version, "winc": ">=0.3.601", "license": "MIT",
		"permissions": []any{object{"kind": "process", "command": "gomod-lsp"}},
		"requires": []any{object{
			"program": "gomod-lsp", "message": "请先安装 gomod-lsp 并将其加入 Winc 的 PATH。",
			"url": "https://github.com/lifei6671/winc-gomod-lsp",
		}},
		"contributes": object{
			"languages": []any{object{
				"id": "go-mod-deps", "name": "Go Module", "extends": "go",
				"extensions": []any{}, "fileNames": []any{"go.mod", "go.sum"},
			}},
			"languageServers": []any{object{
				"language": "go-mod-deps", "command": "gomod-lsp", "args": []any{"--stdio"},
			}},
		},
	}
	if !reflect.DeepEqual(m, want) {
		return fmt.Errorf("plugin.json does not match the reviewed %s plugin contract", version)
	}
	return nil
}

// json.Unmarshal accepts repeated keys. Registry v1 forbids them even in
// nested objects, so walk the already validated JSON before packaging.
func uniqueKeys(dec *json.Decoder) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return nil
	}
	seen := map[string]bool{}
	for dec.More() {
		if token == json.Delim('{') {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name := key.(string)
			if seen[name] {
				return fmt.Errorf("duplicate plugin.json key %q", name)
			}
			seen[name] = true
		}
		if err := uniqueKeys(dec); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}
