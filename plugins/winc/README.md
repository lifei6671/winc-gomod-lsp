# Go Module Assistant

Hover over a version in go.mod to see the available update, release date and changelog. Server 0.1.1 also supports hovering over dependency names. Server 0.1.0 only recognizes versions.

## First use

The server is installed separately. You can keep using server 0.1.0. For a manual installation, run `go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.1` or extract the [server ZIP for your platform](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.1) and select its executable in plugin settings.

1. Use Winc 0.3.798 or later. Install [Go 1.26 or later](https://go.dev/dl/) and restart Winc.
2. In Settings → Modules, turn on Plugins and Language Servers. Enable Go Module Assistant. Winc requires permission to start arbitrary programs for a selectable server path. Check the plugin source and choose only a trusted gomod-lsp.
3. Open **go.mod**. Auto looks for gomod-lsp on PATH. Click Install if Winc reports a missing server. Wait for Go to download and build it.
4. If Winc still cannot find the server, select the installed executable in plugin settings. Reopen go.mod or choose Start Language Server at the bottom right. Enable the server for this project when prompted.

Open Quick Fix on the first line of a valid, saved go.mod. Three display options confirm the server is connected. Run a check in a module with direct dependencies. If server 0.1.1 cannot find Go, it marks the module keyword with a warning. Check Winc’s PATH and restart Winc.

| Keymap | Quick Fix | Command palette | Hover |
| --- | --- | --- | --- |
| IntelliJ | Alt+Enter | Ctrl+Shift+A | Ctrl+Q |
| VS Code | Ctrl+. | Ctrl+Shift+P or F1 | Ctrl+K then Ctrl+I |

On macOS, IntelliJ uses Option+Enter, Cmd+Shift+A and F1 or Ctrl+J respectively. For VS Code on macOS, replace Ctrl with Cmd.

## Upgrading from the 0.1.0 marketplace plugin

Update through the marketplace when available. Replacing a marketplace plugin with a ZIP or a local installation clears its update source. If only 0.1.0 is listed and you want to try 0.1.1, keep the old executable and configuration and load the extracted folder as a development plugin. For hover and progress features alone, keep the 0.1.0 plugin and upgrade just the server.

Before removing a development plugin, stop the server. Plugin 0.1.0 ignores the new path and preferences. Put the desired executable's directory first on PATH, restore the original environment, and check `gomod-lsp --version`. To revert the server too, restore or reinstall the 0.1.0 executable. Remove only the development registration, check that the marketplace plugin is enabled, then quit and reopen Winc.

## Settings and updates

Open Settings → Plugins → Installed → Go Module Assistant and select the plugin's Settings tab. Check both required programs. If a saved path no longer exists, choose the executable under 语言服务器路径 or switch back to Auto and reopen settings to use Install.

Back up the path, arguments and `env` from `lsp.commands.go-mod-deps` before resetting anything. Winc 0.3.798 can fail to save or reload this language key. Select the executable in the plugin, map the preferences from the old environment and merge other required variables into `lsp.servers.gomod-lsp.env`. The flags `-check-indirect`, `--check-indirect` and explicit `=true` enable indirect checks. An explicit `=false` disables them. Use the old environment only if the flag was absent. Then restore the default for Go Module. If Winc rejects the language key, quit Winc and remove only the migrated command entry.

The prerelease setting (预发布版更新) follows each declared version by default. Dependencies already on a prerelease can receive newer prereleases or releases. Choose releases only or allow prereleases for all dependencies to override this behavior. The published 0.1.1 server does not support this setting.

Values in Winc’s `lsp.servers.gomod-lsp.env` take precedence over explicit plugin choices. Plugin choices take precedence over inherited environment variables. With no overrides, opening or saving go.mod checks direct dependencies and marks updates with a wavy underline. Run a manual check from Quick Fix on line one. For inline updates, enable Winc inlay hints. Double-click an arrow to change just that version. Undo is supported. If the upgrade action is unavailable, run `go get module@version` in the module directory and review the changes.

With a server built from the current source, save your files and choose “升级到” (Upgrade to) from Quick Fix on a direct dependency. “重新检查依赖版本” only refreshes the list of updates. The server runs `go get` on temporary copies. Winc opens an existing go.sum if it needs changes. Avoid closing and reopening either file during the upgrade because Winc can reuse document versions and apply stale edits. Review and save the changes, then run your tests.

With a matching development server, automatic checks refresh open go.mod files every 30 minutes by default. Choose 15 minutes, 30 minutes, 1 hour or 2 hours under 检查间隔. With automatic checks disabled, expiration only marks the result stale. While refreshing or after a failure, the last candidate and check time remain visible. Editing and upgrade actions resume after a successful check.

With the 0.1.1 server, checks and changelog downloads taking longer than 300 ms show progress in the status bar. Hover over the server name to see the task. The indicator clears when work finishes.

If Go installed the server outside PATH, select it from the list or browse to it. Run `go env GOBIN GOPATH` to find the directory. Use GOBIN if set, otherwise use `bin` under the first GOPATH entry (usually `~/go/bin`).

Stop the old server and run “安装或升级 gomod-lsp 到 Go 目录” to install 0.1.1 into Go’s bin directory. Select the new executable and run “查看插件选用的 gomod-lsp 版本” before restarting. An active custom command takes priority. Update its executable path directly, keep its arguments and environment, and check that path with `--version`. Verify the running process after restarting. The plugin query only checks the plugin selection.

Configure private module access before checking. Go may access the network and update its cache. Hovering can download a candidate module for release notes. Ordinary .go files are unaffected.

[Manual installation and troubleshooting](https://github.com/lifei6671/winc-gomod-lsp/blob/master/INSTALL.md)
