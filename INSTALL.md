# Go Module Assistant 安装与排障

先在 Winc 的「设置 → 模块」打开「插件」和「语言服务器」。在「设置 → 插件 → 已安装」查看 Go Module Assistant 的版本。

- **已从市场安装 0.1.1**，请通过市场更新插件，再[升级已有的服务器](#升级已有的服务器)。旧插件的安装命令固定安装 0.1.1。请勿用 ZIP 覆盖市场版，以免丢失更新来源。
- **已从市场安装 0.1.0**，可以[只升级服务器](#只升级服务器)或[保留市场版试用新版插件](#保留市场版试用新版插件)。市场显示 0.1.2 时请通过市场更新，核对新权限后重新启用。
- **首次安装 0.1.2**，在「设置 → 插件 → 浏览」点击「获取列表」，搜索 `Go Module Assistant`，确认版本是 0.1.2 后安装并启用。也可下载[插件 ZIP](https://github.com/lifei6671/winc-gomod-lsp/releases/download/v0.1.2/lifei6671.go-mod-lsp-0.1.2.zip)，通过「添加插件 → 选择 ZIP 压缩包」安装。使用 Winc 0.3.798 或更新版本及 [Go 1.26 或更高版本](https://go.dev/dl/)，核对任意程序权限后开启插件，再[按提示安装服务器](#通过首次打开提示安装)。
- **0.1.0 市场版**没有安装按钮。已经装过插件的用户只需安装语言服务器。

## 使用市场版 0.1.0

1. 在「设置 → 插件 → 浏览」点击「获取列表」，搜索 `Go Module Assistant`，安装并启用。核对 ID 为 `lifei6671.go-mod-lsp`。
2. 打开系统终端，确认已安装 [Go 1.26 或更高版本](https://go.dev/dl/)。已有服务器时先运行 `gomod-lsp --version`，可以继续使用现有版本。仅在未安装时执行以下命令。

```sh
go version
go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.0
gomod-lsp --version
```

3. 确认版本后，完全退出再重新启动 Winc，打开项目的 `go.mod`。按提示为当前项目启用服务器。若终端找不到程序，见下文。

## 只升级服务器

0.1.0 插件可以直接启动 0.1.2 服务器。停止所有窗口中的旧服务器，保留原文件和配置。若原来从 Go 安装目录启动，运行 `go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.2`。若原来使用独立程序，将新版服务器 ZIP 解压到新目录，把该目录放在 Winc 可见的 PATH 前面。确认 `gomod-lsp --version` 后完全退出并重开 Winc。如有仍在生效的自定义命令，须在原命令中修改程序路径，保留参数与环境变量。

## 保留市场版试用新版插件

1. 先升级到 Winc 0.3.798 或更高版本。0.1.2 为支持选择本机程序，要求运行任意程序的权限。请核对来源，确认后重新启用。
2. **不要通过「选择 ZIP 压缩包」或「选择插件所在目录」覆盖市场版。** 这会清除市场更新来源。如果已经覆盖，请在「插件 → 浏览」从官方列表重新安装，注意核对即将替换的版本。
3. 将 0.1.2 插件 ZIP 解压到 Winc 安装目录之外，或使用源码中的 `plugins/winc`。在「设置 → 插件 → 添加插件 → 加载开发插件」选择包含 `plugin.json` 的目录。启用后，「已安装」会[同时列出两个版本，图中以 0.1.1 为例](docs/evidence/installation/market-dev-0.1.1.jpg)。0.1.0 显示「已被开发插件覆盖」表示当前使用的是 0.1.2，原安装文件和市场来源仍保留。试用期间不要移动开发目录。
4. [迁移旧命令和环境变量](#迁移旧命令和环境变量)，打开 `go.mod`。先确认能使用原服务器，再[升级服务器](#升级已有的服务器)。保留原程序和配置，方便[结束试用](#退回市场版-010)。

## 退回市场版 0.1.0

1. **先停止服务器。** 退回插件后也可以继续用 0.1.2 服务器。若要同时退回服务器，选用备份的 0.1.0。旧程序已被覆盖时，按[市场版安装步骤](#使用市场版-010)重新安装，或单独解压 0.1.0 服务器 ZIP。
2. **让市场版找到程序。** 它不读取 0.1.2 插件的路径和偏好。把目标程序目录放在 PATH 中其他同名程序之前。Windows 新开 PowerShell，用 `Get-Command gomod-lsp -All` 查看顺序，再运行 `gomod-lsp --version`。macOS 和 Linux 用 `command -v gomod-lsp` 查看路径。
3. **恢复偏好。** 对照备份还原原有的服务器环境变量。如果旧命令无法保存，把需要保留的参数效果转成[环境变量](#环境变量)。例如旧命令用了 `-check-indirect`，将 `GOMOD_LSP_CHECK_INDIRECT` 设为字符串 `"true"`。原命令仍有效时，核对它指向的路径、参数和 `env`。
4. 「设置 → 插件 → 已安装」中选中 **0.1.2 开发插件**，点击右侧「… → 移除」。确认提示写的是取消登记开发插件，保留 0.1.0 市场插件和开发目录。确认市场版已开启。完全退出并重新启动 Winc，打开 `go.mod`，按提示启用服务器，检查依赖和悬停详情。用 0.1.0 服务器时只在版本号上显示纯文本。

## 从源码安装

使用 Winc 0.3.798 或更新版本。通过「设置 → 插件 → 添加插件 → 选择插件所在目录」选择仓库中的 `plugins/winc` 目录，核对显示的版本为 0.1.2。也可以在仓库根目录执行以下命令生成本地 ZIP。输出目录必须尚不存在。

```sh
go run ./scripts/dist -plugin-only -out dist/local-plugin
```

选择「添加插件 → 选择 ZIP 压缩包」，打开 `dist/local-plugin/lifei6671.go-mod-lsp-0.1.2.zip`。仅在首次安装或原来使用 ZIP 时选择此方式。在「已安装」中启用新版插件。

PATH 中已有 0.1.0 服务器时可以直接打开项目。首次安装或升级到新版时，在仓库根目录执行 `go install ./cmd/gomod-lsp`。升级前从状态栏停止正在运行的服务器。安装后如果 Winc 找不到程序，请[选择实际安装路径](#已安装但找不到程序)。

**需要自选路径时**，可以解压服务器压缩包并直接选择其中的程序。也可以从仓库根目录构建独立副本，不影响已安装的旧版。以下命令适用于 Windows，macOS 和 Linux 去掉文件名的 `.exe` 后缀。

```sh
go build -o dist/local-bin/gomod-lsp.exe ./cmd/gomod-lsp
./dist/local-bin/gomod-lsp.exe --version
```

确认显示 `gomod-lsp 0.1.2`，在插件设置的「语言服务器路径」中选择此文件。打开项目的 `go.mod`，按提示启用。已启动旧版时请选择「重新启动语言服务器」。

### 通过首次打开提示安装

启用 0.1.2 插件后，打开 `go.mod`，在未找到程序的通知中点击「安装」。Winc 后台运行 `go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.2`，无需开启终端模块。看到「已找到」后重开文件，或点击右下角「语言服务器 → 启动语言服务器」。

先打开 `go.sum` 也可能触发同一条通知。错过提示可在插件设置的「需要的程序」点击「安装」。Winc 0.3.798 在「最近的提示」中点击这条安装通知也可能直接执行安装。

### 升级已有的服务器

1. 在「设置 → 语言服务器 → Go Module」核对启动方式。显示「来自 Go Module Assistant」时，由插件管理。如果自定义命令仍生效，直接对命令中的程序运行 `--version`，升级后只替换原命令的程序路径，保留参数和环境变量。命令无法保存或想改由插件管理时，先[迁移旧命令和环境变量](#迁移旧命令和环境变量)。
2. 由 0.1.2 插件管理时，在[命令面板](#常用快捷键)运行「查看插件选用的 gomod-lsp 版本」。它只查询插件选中的文件。若已达到目标版本或更高，无需安装。
3. 在所有使用该程序的窗口停止服务器，备份 Go 目录中的同名文件。在命令面板运行「安装或升级 gomod-lsp 到 Go 目录」。它固定安装 0.1.2，会覆盖这个位置的旧版，其他目录的副本和所选路径保持不变。
4. 再查一次版本。即使 Winc 提示「已找到」，自选路径或 PATH 排在前面的程序仍可能是旧版。若仍显示旧版，请按第 1 步的启动方式切换到[新安装的程序](#已安装但找不到程序)，确认版本后启动服务器。路径改变后可能需要再次为项目启用。

Windows 下可在 PowerShell 核对实际启动的程序。打开多个项目时按进程号和路径区分，将示例路径替换成上一步查到的实际路径。

```powershell
Get-Process gomod-lsp | Select-Object Id, Path
& 'D:\旧版 tools\gomod-lsp.exe' --version
```

## 已安装但找不到程序

看到「安装命令已执行完毕，但仍未找到」时，请先检查 Go 的安装位置。

```sh
go env GOBIN GOPATH
```

第一行有内容时它就是程序目录。第一行为空时，取第二行中第一个目录下的 `bin`。常见位置如下。

| 系统 | 程序 |
| --- | --- |
| Windows | `%USERPROFILE%\go\bin\gomod-lsp.exe` |
| macOS、Linux | `~/go/bin/gomod-lsp` |

**0.1.2** 在「设置 → 插件 → 已安装 → Go Module Assistant → 设置 → 语言服务器路径」中选择程序。自动模式查找 PATH 中的 `gomod-lsp`。候选列表也会搜索 `PATH` 和用户主目录的 `go/bin`。自定义 GOBIN 没有出现在列表时用「浏览…」选择实际文件。

**旧程序被移动或删除**时，通知可能只让你打开设置。直接改选现有程序即可。需要重新安装时，先切回「自动」，重新打开插件设置，在「需要的程序」里点「安装」。

**0.1.0** 把程序目录加入 Winc 进程能看到的 PATH，完全退出 Winc 后重新启动。Windows 可在新开的 PowerShell 运行 `Get-Command gomod-lsp -All`，确认要用的程序排在最前面。Winc 0.3.798 上不建议依赖「自定义命令…」保存此路径。

## 迁移旧命令和环境变量

从未自定义过命令、只在系统中配置过环境变量时，保持插件偏好为「沿用环境」即可。修改系统环境变量后请完全退出并重开 Winc。

**先备份，再恢复默认。** Winc 0.3.798 实测可能无法保存 Go Module 的自定义命令，重启时也可能提示无法识别 `lsp.commands.go-mod-deps`。插件不会自动搬运旧配置。先备份原程序和 Winc 用户配置 `config.json`（Windows 常规安装在 `%APPDATA%\winc`，便携版在程序旁的 `data`）。只在本机保管含私有代理或凭据的备份。

1. 记录 `lsp.commands.go-mod-deps` 的程序、参数和 `env`，以及 `lsp.servers.gomod-lsp.env`。仍生效的自定义命令会跳过插件的路径和偏好。若有包装脚本或多条命令，先确认它们的作用，不能直接用一个程序路径代替。
2. 在「设置 → 插件 → 已安装 → Go Module Assistant → 设置」选择原程序文件，路径中不要填引号或参数。插件会传 `--stdio`。按下表转移原偏好。

| 旧环境变量 | 插件设置 | 迁移方式 |
| --- | --- | --- |
| `GOMOD_LSP_CHECK_INDIRECT` | 检查间接依赖 | 优先看参数。`-check-indirect`、`--check-indirect` 或带 `=true` 时开启，带 `=false` 时关闭。没有参数才看变量 |
| `GOMOD_LSP_PRERELEASE` | 预发布版更新 | `auto` 跟随当前版本，`stable` 仅正式版，`all` 允许所有依赖升级到预发布版（需新版插件和服务器） |
| `GOMOD_LSP_AUTO_CHECK` | 自动检查更新 | `false` 表示仅手动检查 |
| `GOMOD_LSP_CHECK_INTERVAL` | 检查间隔 | 可选 `15m`、`30m`、`1h` 或 `2h`。自定义时选择「沿用环境」 |
| `GOMOD_LSP_CHANGELOG` | 悬停时下载模块查看更新日志 | `false` 表示不下载日志 |
| `GOMOD_LSP_DISPLAY_MODE` | 更新提示方式 | `wave`、`inline`、`both` 分别为波浪线、内联、两者同时显示 |

3. **处理同名变量。** 原自定义命令的 `env` 优先于服务器 `env`，其次是系统环境。改用插件后，服务器 `env` 优先于插件明确选择的值，其次是系统环境。希望由插件控制时，只移走服务器 `env` 中已转给插件的同名项。只在系统设置的变量可继续「沿用环境」。
4. **保留其余变量。** 完全退出 Winc 再编辑用户配置。把原命令仍需的 `GOMODCACHE`、`GOPRIVATE` 等合并进 `lsp.servers.gomod-lsp.env`，保留其他配置。此处作用于同名服务器，避免扩大私有配置的使用范围。
5. 确认迁移后，如果「设置 → 语言服务器 → Go Module」仍有生效的自定义命令，选择「恢复默认」。若 Winc 报「无法识别」或无法写入，退出后只移除已迁移的 `lsp.commands.go-mod-deps` 项。保留其他语言的命令和 Go 源文件的 `gopls` 设置。

**示例**　原命令为 `"D:\旧版 tools\gomod-lsp.exe" --stdio -check-indirect`，命令的 `env` 将检查间接依赖、自动检查、下载日志都设为 `"false"`，还指定了缓存目录。由于命令行参数优先，迁移后要**开启**间接依赖检查。下面只展示相关字段，按层合并到已有配置，勿覆盖整份文件。

```json
{
  "plugins": {
    "settings": {
      "lifei6671.go-mod-lsp": {
        "server": "D:\\旧版 tools\\gomod-lsp.exe",
        "indirect": "true",
        "autoCheck": "false",
        "changelog": "false"
      }
    }
  },
  "lsp": {
    "servers": {
      "gomod-lsp": { "env": { "GOMODCACHE": "D:\\GoCache" } }
    }
  }
}
```

重开 Winc，确认 Go Module 使用插件提供的服务器。按示例配置，打开文件时不会自动检查。在含可更新间接依赖的 `go.mod` 第一行用「快速修复 → 重新检查依赖版本」。悬停间接依赖的版本号应能看到版本详情，且没有日志段落。

## 常用快捷键

| 键位方案 | 快速修复 | 命令面板 | 悬停详情 |
| --- | --- | --- | --- |
| IntelliJ | Alt+Enter | Ctrl+Shift+A | Ctrl+Q |
| VS Code | Ctrl+. | Ctrl+Shift+P 或 F1 | Ctrl+K 再按 Ctrl+I |

macOS 的 IntelliJ 键位依次为 Option+Enter、Cmd+Shift+A、F1 或 Ctrl+J。VS Code 键位将表中的 Ctrl 换为 Cmd。自定义绑定请查看「设置 → 快捷键」。

## 不方便编译时使用预编译程序

从 [v0.1.2 发布页](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.2) 下载对应平台的服务器 ZIP 和 `SHA256SUMS`。如需回退，从 [v0.1.1 发布页](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.1) 下载对应文件，把示例中的 `0.1.2` 换成 `0.1.1`。使用 `go env GOHOSTOS GOHOSTARCH` 查看平台，macOS 对应 darwin，常见 Intel 或 AMD 64 位机器对应 amd64，Apple 芯片对应 arm64。

在下载目录核验 SHA-256。Windows PowerShell 示例使用 amd64。

```powershell
$file = 'gomod-lsp-v0.1.2-windows-amd64.zip'
$hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $file -ErrorAction Stop).Hash
if ((Get-Content -LiteralPath SHA256SUMS -ErrorAction Stop) -notcontains "$hash  $file") { throw "校验失败 $file" }
$bin = Join-Path $HOME 'gomod-lsp-0.1.2'
Expand-Archive -LiteralPath $file -DestinationPath $bin -ErrorAction Stop
& (Join-Path $bin 'gomod-lsp.exe') --version
```

macOS 或 Linux 示例使用 Apple 芯片。其他平台请替换文件名。

```bash
(
  set -eu
  file=gomod-lsp-v0.1.2-darwin-arm64.zip
  if command -v sha256sum >/dev/null; then
    line=$(sha256sum "$file")
  else
    line=$(shasum -a 256 "$file")
  fi
  grep -Fxq "$line" SHA256SUMS || { echo "校验失败 $file" >&2; exit 1; }
  bin="$HOME/gomod-lsp-0.1.2"
  mkdir "$bin"
  unzip "$file" -d "$bin"
  chmod 755 "$bin/gomod-lsp"
  "$bin/gomod-lsp" --version
)
```

确认版本后，按上面的步骤选择实际程序。预编译服务器未经系统发行签名或公证，请遵守系统安全提示。检查依赖仍需要能处理当前项目的 Go 工具链。

## 检查失败或配置未生效

- **安装命令失败**。确认「需要的程序」里的 `go` 已找到。终端运行上文的固定版本安装命令可以看到 Go 返回的具体错误。若下载失败，检查网络和 `go env GOPROXY`。不要把密钥或包含密码的代理地址发到公开问题中。
- **状态栏显示 Plain Text**。确认文件名正好是 `go.mod`、两个模块都已开启且插件已启用。重开该文件。插件也会同步 `go.sum` 以检测编辑冲突，但只在 `go.mod` 上检查版本。
- **状态栏显示未启用或未找到**。点右下角的服务器名称，为当前项目启用或启动服务器。重新安装后请选「重新启动语言服务器」。如果程序被占用，先停止服务器再安装。
- **没有版本提示**。保存 `go.mod`，在第一行通过[快速修复](#常用快捷键)手动检查。确认 Go 能访问目标模块、校验和齐全，系统临时目录可写且不在模块内。检查使用临时副本，保留相对 `replace`，不应用 `go.work`。成功结果默认保留 30 分钟。新版服务器在自动检查开启时到期刷新。刷新中或刷新失败时，同一份输入的上次候选只供查看。手动检查仍受频率和失败退避限制。
- **找不到 Go（GO_NOT_FOUND）**。0.1.2 服务器会在检查依赖时给 `module` 标上警告。预编译服务器仍需要 Go 才能检查更新。确认 `go version` 可用，并把 Go 程序所在目录加入 Winc 能看到的 PATH，完全退出后重开 Winc。
- **已改设置但行为未变**。检查 Go Module 下面是否写着「来自 Go Module Assistant」，然后按[配置优先级](#迁移旧命令和环境变量)排查。

### 环境变量

启动 Winc 前设置，完全退出并重开后生效。0.1.2 插件默认沿用这些值。

| 环境变量 | 默认值 | 可选值 |
| --- | --- | --- |
| `GOMOD_LSP_DISPLAY_MODE` | `wave` | `inline` 或 `both` |
| `GOMOD_LSP_PRERELEASE` | `auto` | `stable` 仅提示正式版，`all` 也为正式版依赖检查预发布版。未设置或无效时跟随声明版本。需要 0.1.2 服务器 |
| `GOMOD_LSP_CHECK_INDIRECT` | `false` | `true` 检查间接依赖。命令行 `--check-indirect` 优先 |
| `GOMOD_LSP_CHANGELOG` | `true` | `false` 关闭悬停下载 |
| `GOMOD_LSP_AUTO_CHECK` | `true` | `false` 仅手动检查，到期标记过期，不自动请求 |
| `GOMOD_LSP_CHECK_INTERVAL` | `30m` | Go 时长，范围 `1m` 至 `24h`，如 `45m`、`1h30m`。无效或超出范围时使用默认值。需要 0.1.2 服务器 |
