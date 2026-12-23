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

// Winc requires process permission for a user-selected executable. Keep the
// installer, executable sources, arguments and environment under review.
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
	const server = "${setting:server}"
	const pkg = "github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@" + version
	preference := func(key, title, fallback string) object {
		return object{"key": key, "title": title, "type": "choice", "default": "inherit",
			"options":      []any{"inherit", "true", "false"},
			"optionLabels": []any{"沿用环境（默认" + fallback + "）", "开启", "关闭"}}
	}
	want := object{
		"manifestVersion": 1.0, "type": "declarative", "id": pluginID,
		"version": lsp.Version, "winc": ">=0.3.798", "license": "MIT",
		"permissions": []any{"process"},
		"requires": []any{object{
			"program": server, "install": "install-server",
			"message": "旧路径失效时请改选 Go 安装的程序，或恢复「自动」后安装。完成后重开 go.mod。",
			"url":     "https://github.com/lifei6671/winc-gomod-lsp/blob/master/INSTALL.md",
		}},
		"contributes": object{
			"languages": []any{object{
				"id": "go-mod-deps", "name": "Go Module", "extends": "go",
				"nameChars": []any{".", "-", "+"}, "extensions": []any{}, "fileNames": []any{"go.mod", "go.sum"},
			}},
			"commands": []any{object{
				"id": "install-server", "title": "安装或升级 gomod-lsp 到 Go 目录",
				"command": "go", "args": []any{"install", pkg}, "shell": false, "in": "background",
				"requires": []any{object{
					"program": "go", "message": "请先安装 Go 1.26 或更高版本，重新启动 Winc 后再安装 gomod-lsp。",
					"url": "https://go.dev/dl/",
				}},
			}, object{
				"id": "server-version", "title": "查看插件选用的 gomod-lsp 版本",
				"command": server, "args": []any{"--version"}, "shell": false, "in": "background",
			}},
			"settings": []any{
				object{"key": "server", "title": "语言服务器路径", "type": "choice", "discover": object{
					"auto": "gomod-lsp", "browse": "file",
					"path":  object{"windows": []any{"gomod-lsp.exe"}, "default": []any{"gomod-lsp"}},
					"files": object{"windows": []any{"~/go/bin/gomod-lsp.exe"}, "default": []any{"~/go/bin/gomod-lsp"}},
				}},
				preference("autoCheck", "自动检查更新", "开启"),
				object{"key": "interval", "title": "检查间隔", "type": "choice", "default": "inherit",
					"options":      []any{"inherit", "15m", "30m", "1h", "2h"},
					"optionLabels": []any{"沿用环境（默认 30 分钟）", "15 分钟", "30 分钟", "1 小时", "2 小时"}},
				preference("indirect", "检查间接依赖", "关闭"),
				object{"key": "prerelease", "title": "预发布版更新", "type": "choice", "default": "inherit",
					"options":      []any{"inherit", "auto", "stable", "all"},
					"optionLabels": []any{"沿用环境（默认跟随当前版本）", "跟随当前版本", "仅正式版", "允许所有依赖升级到预发布版"}},
				object{"key": "display", "title": "更新提示方式", "type": "choice", "default": "inherit",
					"options": []any{"inherit", "wave", "inline", "both"}, "optionLabels": []any{"沿用环境（默认波浪线）", "波浪线", "内联提示", "波浪线和内联提示"}},
				preference("changelog", "悬停时下载模块查看更新日志", "开启"),
			},
			"languageServers": serverCommands(),
		},
	}
	if !reflect.DeepEqual(m, want) {
		return fmt.Errorf("plugin.json does not match the reviewed %s plugin contract", version)
	}
	return nil
}

// Winc 0.3.798 substitutes settings in arguments but not in env. The 0.1.0
// server accepts only --stdio and --check-indirect, so use literal env for
// each combination. Omitting inherited keys preserves the user's environment.
func serverCommands() []any {
	type object = map[string]any
	toggles := []string{"inherit", "true", "false"}
	settings := []struct {
		key, env string
		values   []string
	}{
		{"interval", "GOMOD_LSP_CHECK_INTERVAL", []string{"inherit", "15m", "30m", "1h", "2h"}},
		{"prerelease", "GOMOD_LSP_PRERELEASE", []string{"inherit", "auto", "stable", "all"}},
		{"display", "GOMOD_LSP_DISPLAY_MODE", []string{"inherit", "wave", "inline", "both"}},
		{"autoCheck", "GOMOD_LSP_AUTO_CHECK", toggles},
		{"indirect", "GOMOD_LSP_CHECK_INDIRECT", toggles},
		{"changelog", "GOMOD_LSP_CHANGELOG", toggles},
	}
	var commands []any
	var expand func(int)
	values := make([]string, len(settings))
	expand = func(i int) {
		if i < len(settings) {
			for _, value := range settings[i].values {
				values[i] = value
				expand(i + 1)
			}
			return
		}
		when, env := object{}, object{}
		for j, setting := range settings {
			when[setting.key] = values[j]
			if values[j] != "inherit" {
				env[setting.env] = values[j]
			}
		}
		command := object{"language": "go-mod-deps", "command": "${setting:server}", "args": []any{"--stdio"}, "when": object{"settings": when}}
		if len(env) > 0 {
			command["env"] = env
		}
		commands = append(commands, command)
	}
	expand(0)
	return commands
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
