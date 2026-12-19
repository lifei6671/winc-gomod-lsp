## 变更说明

首次收录 [Go Module Assistant](https://github.com/lifei6671/winc-gomod-lsp/tree/577fa2d488445965d30cd266e293ad5a45b46aeb/plugins/winc)。仅新增 `plugins/lifei6671.go-mod-lsp.toml`。在 `go.mod` 中提供语义高亮、依赖更新波浪线、悬停详情及可双击的内联提示。普通 `.go` 文件仍由原语言服务处理。

| 插件 | 原版本 | 新版本 | 上游提交 |
| --- | --- | --- | --- |
| `lifei6671.go-mod-lsp` | 首次收录 | 0.1.0 | [577fa2d488445965d30cd266e293ad5a45b46aeb](https://github.com/lifei6671/winc-gomod-lsp/commit/577fa2d488445965d30cd266e293ad5a45b46aeb) |

**审核要点**

- [声明式清单](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/plugins/winc/plugin.json)要求 Winc ≥ 0.3.601，使用 [MIT 许可证](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/plugins/winc/LICENSE)。唯一权限为 `process`，允许 Winc 启动 `gomod-lsp --stdio`。插件不含可执行文件，无自动安装命令。
- 请按[安装指南](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/INSTALL.md)将 Go 和 [v0.1.0 服务器](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.0)加入 Winc 的 PATH。服务器也可用 `go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.0` 安装。
- 服务器在打开或保存时调用 `go list -m` 检查直接依赖，首次悬停可能调用 `go mod download` 读取更新日志。使用系统临时副本，Go 可能访问代理、校验服务或版本库并写入缓存。请先配置私有模块规则。`GOMOD_LSP_AUTO_CHECK=false` 可关闭自动检查，`GOMOD_LSP_CHANGELOG=false` 可关闭悬停下载。
- `go.sum` 仅向同一本地语言服务器同步文本和版本以检测冲突。双击只替换 `go.mod` 中的版本号。官方 Winc 禁用完整升级。只有通过[双文件验收](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/docs/p4-validation.md)的 Windows amd64 本地修复版 0.3.798-p4.1 支持用户主动触发 `go get`，在临时副本求解后请求带版本的工作区编辑。

**校验结果**

- 在 Registry 基线 [903edcf](https://github.com/DEEIX-AI/winc-registry/commit/903edcff99fdcd4fa48b86b987f3792c35892f63) 本地运行 `registry check`、增量 `review`、`build` 和 `verify` 均通过。新增一项社区登记，需人工审核。官方 `verify_archive` 核验固定提交的四个源文件通过，内容与 Release 插件 ZIP 一致。
- Winc 0.3.798 执行 `winc plugin check` 为 0 错误、0 警告。Windows amd64 [深浅主题与编辑实测](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/docs/semantic-validation.md)通过。[较旧的 0.3.601](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/docs/p5-validation.md) 会忽略三个 Registry 必填字段并给出警告。
- [v0.1.0 CI](https://github.com/lifei6671/winc-gomod-lsp/actions/runs/50442652231) 的 Windows、macOS、Linux 测试和打包通过。macOS、Linux 的 Winc 图形界面未实测。
