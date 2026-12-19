# winc-gomod-lsp

独立的 Go Modules 语言服务器和 Winc 声明式插件。打开或保存 `go.mod` 后自动检查直接依赖。**可升级的版本号下方默认显示波浪线。** 悬停查看当前版本、可更新到的最新稳定版本、升级类型、发布时间和更新日志摘要。可在代码操作中选择“重新检查依赖版本”。

## go.mod 语义高亮

模块路径和版本号各自整段着色，保留 `/v2`、预发布后缀、伪版本和引号。指令和注释使用当前 Winc 主题的关键字色与注释色。无需额外配置，关闭自动检查或离线时仍然生效。已有插件只需更新服务端并重启语言服务器。

| Winc Night，混合模式 | Winc Paper，波浪线模式 |
| --- | --- |
| ![深色主题](docs/evidence/semantic/night.jpg) | ![浅色主题](docs/evidence/semantic/paper.jpg) |

示例开启了间接依赖检查。参见[悬停日志](docs/evidence/semantic/paper-hover.jpg)和[实机验证记录](docs/semantic-validation.md)。

## 提示方式

将光标放在 `go.mod` **第一行**，按 `Alt+Enter` 选择“仅显示波浪线”“仅显示内联提示”或“波浪线和内联提示”。选择对当前语言服务器会话生效，不修改项目文件。内联和混合模式需要启用 Winc 内联提示。双击 `↑ vX.Y.Z` 只修改该版本声明，Ctrl+Z 可撤销。

要指定启动默认值，在启动 Winc 前设置以下进程环境变量，然后完全退出并重新启动编辑器。

| 环境变量 | 默认值 | 可选值 |
| --- | --- | --- |
| `GOMOD_LSP_DISPLAY_MODE` | `wave` 波浪线 | `inline` 内联，`both` 混合 |
| `GOMOD_LSP_CHECK_INDIRECT` | `false` | `true` 同时检查显式标有 `// indirect` 的依赖。完整升级仍仅限直接依赖 |
| `GOMOD_LSP_CHANGELOG` | `true` | `false` 禁止因悬停而下载候选模块 |
| `GOMOD_LSP_AUTO_CHECK` | `true` | `false` 仅手动检查 |

如果只有 `// indirect` 行有更新，默认不会显示波浪线。在 Winc 中可将 Go Module（`go-mod-deps`）的语言服务器命令设为 `gomod-lsp -stdio -check-indirect`，也可将程序名换成绝对路径。重启语言服务器后生效。显式参数优先于环境变量，`-check-indirect=false` 可关闭。旧版程序不识别此参数，请先确认命令指向新版。

首次悬停可升级的版本号时，服务器可能通过 `go mod download` 下载该版本的完整模块包到 Go 缓存。只读取包根目录内能匹配目标版本的日志，最多展示三行。网络慢时先显示版本信息，稍后再次悬停查看日志。发布时间来自 Go 的版本时间，可能与网站发布公告时间不同。没有时间或日志时明确标注。详见[显示模式与实测记录](docs/display-validation.md)。

服务器从 PATH 启动 Go。版本检查、悬停读取日志和升级求解都使用系统临时目录中的独立副本。Go 的工作目录仍是原模块目录，相对 `replace` 无需改写。Go 可能访问模块代理、校验服务和版本库，更新本地模块缓存。使用私有依赖时请先配置好 Go 的代理和私有模块规则。启动 Winc 前可设置环境变量 `GOMOD_LSP_AUTO_CHECK=false` 关闭自动检查，保留手动刷新。

检查使用本机工具链，按独立模块处理，不应用 go.work。原始 go.mod 和 go.sum 只读。系统临时目录须可写且位于模块目录之外，否则停止操作，不回退到模块内创建副本。文件未保存或缺少校验和时暂停检查。成功结果缓存 30 分钟。手动刷新仍受频率及失败退避限制。

插件按完整文件名注册 `go.mod` 和 `go.sum`，不接管普通 `.go` 文件。打开 `go.sum` 时，Winc 会向同一个本地服务器同步文本和文档版本，仅用于冲突保护。该文件不提供版本检查、提示或代码操作。

**完整升级仅在 Windows amd64 服务器配合本地修复版 Winc 0.3.798-p4.1 时启用。** 官方 0.3.601 和 0.3.798 在重开文件时复用文档版本，仍使用手动升级。其他未验收客户端同样禁用。见[实机验收与本地构建方法](docs/p4-validation.md)。

## 安装

从 [v0.1.0 发布页](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.0) 下载 `lifei6671.go-mod-lsp-0.1.0.zip`、对应平台的服务器 ZIP 和 `SHA256SUMS`。服务器与 Winc 声明式插件分别安装。构建和测试需要 Go 1.26 或更高版本。运行时需要能处理目标项目的 Go 工具链。

- 从源码安装服务器，在仓库根目录执行 `go install ./cmd/gomod-lsp`，将 `go env GOBIN` 指向的目录加入 Winc 的 PATH。未设置 GOBIN 时使用 GOPATH 首个目录下的 bin。运行 `gomod-lsp --version` 和 `go version` 确认。按下方步骤安装 `plugins/winc`。
- 从本地 ZIP 安装，按[安装说明](INSTALL.md)校验 SHA-256、解压并配置 PATH。Windows、macOS 和 Linux 都有 amd64、arm64 构建。已实际运行的环境和限制见 [P5 验收报告](docs/p5-validation.md)。
- 也可用 `go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.0` 安装指定版本的服务器，再通过 Winc「设置 → 插件 → 添加插件」选择插件 ZIP。

## 本地验证与打包

只打包声明式插件，在仓库根目录执行以下命令。输出目录必须尚不存在。

```sh
go run ./scripts/dist -plugin-only -out dist/plugin
```

`dist/plugin` 中包含 `lifei6671.go-mod-lsp-0.1.0.zip` 和 `SHA256SUMS`。按 [Winc 插件规范 v1](https://github.com/DEEIX-AI/winc-registry/blob/main/docs/plugins/README.zh-CN.md)，本项目将 `plugin.json`、`README.md`、`README.zh-CN.md`、`LICENSE` 直接放在 ZIP 根目录。请单独安装 `gomod-lsp`。已安装 Winc CLI 时，可用 `winc plugin check plugins/winc` 检查源目录，也可以用 `winc plugin pack plugins/winc` 直接打包。

完整测试和跨平台打包使用以下命令。

```sh
go mod download
go mod verify
gofmt -l cmd internal scripts
go test -count=1 ./...
go vet ./...
go test -race -count=1 ./...
go run ./scripts/dist
```

race 需要支持的平台和 C 编译器。三平台 [CI](.github/workflows/ci.yml) 固定 Go 1.27.5。打包脚本在新目录 `dist/p5` 生成六个服务器 ZIP、一个插件 ZIP 和 SHA256SUMS。再次构建请用 `-out` 选择新目录。预览构建不会创建 tag 或发布。版本历史见[变更记录](CHANGELOG.md)。

## 在 Windows 试用

在仓库根目录使用 Go 1.26 或更高版本和 PowerShell 7.4 以上版本。下面将两个示例复制到临时目录。测试窗口使用本地文件代理和独立模块缓存。请只在该窗口打开示例，代理为 alpha 的 example.com/lib 提供了升级所需的模块包。

```powershell
go build -o dist/demo/gomod-lsp.exe ./cmd/gomod-lsp
$demo = Join-Path $env:TEMP ("winc-demo-" + [guid]::NewGuid())
Copy-Item testdata/modules/p3 $demo -Recurse
$testEnv = @{
    PATH = "$(Resolve-Path dist/demo);$env:PATH"
    GOPROXY = ([uri](Resolve-Path testdata/proxy).Path).AbsoluteUri
    GOMODCACHE = "$demo-cache"
    GOENV = 'off'
    GONOPROXY = 'none'
    GONOSUMDB = 'example.com'
    GOVCS = '*:off'
}
$exe = Join-Path (Split-Path (Get-Command winc.cmd).Source) '../winc.exe'
Start-Process -FilePath $exe -ArgumentList "-n `"$demo`"" -Environment $testEnv
```

1. 在新窗口的「设置 → 插件 → 添加插件」中选择本地 `plugins/winc` 文件夹，或使用 `winc plugin pack plugins/winc` 生成的 ZIP。启用 Go Module Assistant，核对并批准启动 `gomod-lsp`。服务器需要单独构建。
2. 确认状态栏显示 Go Module，开启语言服务器。打开 alpha/go.mod 和 beta/go.mod，悬停波浪线应分别显示 v1.2.0 和 v0.2.0，beta 包含样例更新日志。启用内联提示并在第一行切换为混合模式可同时看到箭头。保存后等待复查。
3. 双击只修改编辑器中的声明。在已验证的本地修复版中，可改用下方的完整升级操作。使用官方客户端时，请先核对并保存 go.mod 和已有的 go.sum，再在对应目录自行执行 `go get 模块路径@目标版本`，检查差异并测试。

## 使用完整升级

1. 在同一窗口打开并保存同一模块的 go.sum 和 go.mod。有生效的 go.work、文件缺失或状态不明时不应用升级。
2. 等待检查完成，在直接依赖行按 Alt+Enter，选择“升级 模块路径 至 版本（更新模块依赖）”。此操作会在临时副本上执行 go get，可能联网、更新模块缓存、调整间接依赖和格式。
3. 核对两个缓冲区的差异，分别保存并运行项目测试。Winc 按文件撤销。若操作中断或结果不明，请先检查两个标签页和 Git 差异，避免重复应用。

日常使用时将 `gomod-lsp` 和 Go 加入 Winc 的 PATH，用正常 Go 环境重新启动编辑器。参见[技术方案](docs/technical-design.md)、[实施进度](docs/progress.md)和 [P3 实测与限制](docs/p3-validation.md)。
