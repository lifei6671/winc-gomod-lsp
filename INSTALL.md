# 安装 Go Module Assistant

服务器、Go 工具链和 Winc 插件需要分别安装。从 [v0.1.0 发布页](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.0) 下载插件、对应平台的服务器和校验清单。平台名 darwin 表示 macOS，amd64 表示 x86-64，arm64 表示 AArch64。可运行 `go env GOHOSTOS GOHOSTARCH` 核对 Go 所在环境。请使用与系统架构相符的服务器。

## 校验并安装服务器

在同一目录放入可信来源的 SHA256SUMS、对应平台的服务器 ZIP 和 `lifei6671.go-mod-lsp-0.1.0.zip`。下列示例只校验选定的两个文件。校验失败时停止安装。选用空安装目录，保留旧版本直至新版本验证成功。

Windows PowerShell（以 amd64 为例）

```powershell
$server = 'gomod-lsp-v0.1.0-windows-amd64.zip'
$plugin = 'lifei6671.go-mod-lsp-0.1.0.zip'
foreach ($file in $server,$plugin) {
    $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $file).Hash
    if ((Get-Content SHA256SUMS) -notcontains "$hash  $file") { throw "校验失败 $file" }
}
$bin = Join-Path $HOME 'gomod-lsp-0.1.0'
Expand-Archive -LiteralPath $server -DestinationPath $bin -ErrorAction Stop
$env:PATH = "$bin;$env:PATH"
gomod-lsp --version
go version
```

macOS 或 Linux（在 bash 中指定对应的系统与架构）

```bash
(
  set -eu
  server=gomod-lsp-v0.1.0-darwin-arm64.zip
  plugin=lifei6671.go-mod-lsp-0.1.0.zip
  for file in "$server" "$plugin"; do
    if command -v sha256sum >/dev/null; then
      line=$(sha256sum "$file")
    else
      line=$(shasum -a 256 "$file")
    fi
    grep -Fxq "$line" SHA256SUMS || { echo "校验失败 $file" >&2; exit 1; }
  done
  bin="$HOME/gomod-lsp-0.1.0"
  mkdir "$bin" &&
    unzip "$server" -d "$bin" &&
    chmod 755 "$bin/gomod-lsp" &&
    "$bin/gomod-lsp" --version &&
    go version
) && export PATH="$HOME/gomod-lsp-0.1.0:$PATH"
```

## 安装插件并验证

支持语义标记的 Winc 会自动为 go.mod 着色，配色随编辑器主题变化。升级旧版时，请确认 Go Module 语言服务器命令指向新的可执行文件，并重启语言服务器。无需更改语法主题或启用自动检查。

系统临时目录应可写并位于模块目录之外。查询、读取日志和升级求解均在此创建独立副本，Go 仍从原模块目录解析相对 replace。手动指定 Winc 的 Go Module 命令时，可用 `gomod-lsp -stdio -check-indirect` 开启间接依赖提示。

1. 上述 PATH 只对当前终端和子进程生效。将安装目录与 Go 的 bin 目录加入 Winc 进程的 PATH，完全退出再从这个终端启动 Winc。macOS 从 Finder 启动时若找不到程序，在终端直接执行应用包 Contents/MacOS 里的主程序。发行包未经系统发行签名或公证，请遵守系统安全提示。
2. 在 Winc「设置 → 插件 → 添加插件」选择校验过的插件 ZIP，核对并批准仅启动 gomod-lsp。插件不下载服务器。开启语言服务器和内联提示。
3. 打开已保存的 go.mod，悬停版本波浪线查看升级信息。首次悬停可能下载候选模块到 Go 缓存以读取日志。私有模块请先设置 Go 的访问规则。设置 GOMOD_LSP_CHANGELOG=false 可关闭该下载，GOMOD_LSP_CHECK_INDIRECT=true 可检查间接依赖。在第一行按 Alt+Enter 选择内联或混合模式，双击箭头仅替换声明，支持撤销。打开的 go.sum 仅同步到本地服务器做冲突检测。
4. 官方 Winc 上完整升级禁用，请保存后在模块目录手动执行 `go get 模块路径@目标版本`，审查差异并测试。只有 Windows amd64 服务器和已验证的本地 Winc 0.3.798-p4.1 组合才开放完整升级。包内不含 Winc。

更多安装选项和实测范围见[项目仓库](https://github.com/lifei6671/winc-gomod-lsp)。
