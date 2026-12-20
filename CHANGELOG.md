# 变更记录

## 0.1.1 - 2026-12-20

Go Module Assistant 0.1.1 支持在 Winc 内安装语言服务器，改进依赖更新详情和进度提示。

**升级前请注意**　插件最低要求从 Winc 0.3.601 提升到 0.3.798。为支持选择服务器路径，Winc 会提示允许插件运行任意程序。请核对插件来源，重新启用时只选择可信的 `gomod-lsp`。

### 安装与升级

- 首次安装可在 Winc 插件市场核对版本。若仍显示 0.1.0，可先使用旧插件搭配新服务器，或在全新环境安装附件 `lifei6671.go-mod-lsp-0.1.1.zip`。请勿用 ZIP 覆盖市场安装的插件，以免丢失市场更新来源。
- 打开 `go.mod` 后按提示安装服务器。已有旧版时先停止服务器，再运行「安装或升级 gomod-lsp 到 Go 目录」。也可以在终端执行 `go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.1`。
- 安装后若仍找不到程序或仍使用旧版，请在插件设置选择新程序，确认版本后重新启动服务器。详见[安装、迁移与回退指南](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.1/INSTALL.md)。

### 主要变化

- 补充从市场版 0.1.0 试用和回退的步骤，说明自定义命令、参数和环境变量的手动迁移方法。服务器 ZIP 内附安装指南引用的截图。
- 依赖检查找不到 Go 时，在 `module` 处显示警告，保留离线高亮。每个服务器会话仅发送一次缺失通知。
- 支持 Winc 0.3.798 及以上版本。统一使用 `go install` 安装和升级，写入 Go 安装目录。自动查找 PATH 中的程序，也可从候选列表选择用户目录下的 `go/bin` 或手动浏览。
- 兼容 0.1.0 服务器，四项偏好默认沿用环境变量。可在命令面板查看插件选用的服务器版本。安装或升级后请确认版本并手动启动服务器。
- 0.1.1 服务器支持在依赖名和完整版本号上查看分组详情。移除根据 v0 次版本号生成的兼容性提醒，保留 Go 报告的撤回、废弃信息。检查依赖和下载日志超过 300 毫秒时可显示进度，任务结束或关闭文档后清理进度。
- 提供 Windows、macOS、Linux 的 amd64 和 arm64 服务器 ZIP，可用附件 `SHA256SUMS` 校验。

## 0.1.0 - 2026-12-19

Go Module Assistant 首次发布，为 Winc 中的 `go.mod` 提供语义高亮和依赖更新提示。

### 安装

下载 `lifei6671.go-mod-lsp-0.1.0.zip`、对应平台的 `gomod-lsp-v0.1.0-系统-架构.zip` 和 `SHA256SUMS`。按[安装说明](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/INSTALL.md)校验文件并解压服务器，将 `gomod-lsp` 和 Go 加入 Winc 的 PATH，再在「设置 → 插件 → 添加插件」中选择插件 ZIP。

### 主要功能

- 打开或保存 go.mod 后异步检查直接依赖，支持缓存、手动刷新、失败退避和取消。
- 新增 go.mod 语义高亮，指令、模块路径、完整版本号和注释使用 Winc 当前主题配色。关闭自动检查时仍可着色。
- 版本查询、悬停日志和升级计划改用系统临时目录，保留相对 replace 语义。支持 `-check-indirect`，无标签的伪版本不再遮蔽其他模块的更新。
- 默认在版本号下绘制信息级波浪线，支持内联和混合模式。悬停支持发布时间与候选模块中的更新日志摘要，可选检查间接依赖。双击内联提示只修改版本声明，保留注释，不修改 go.sum。
- go.sum 仅同步文本与版本用于冲突检测。完整升级仅对通过双文件验收的 Windows amd64 本地 Winc 0.3.798-p4.1 开放，官方 Winc 请保存后手动运行 go get。

### 验证范围

Windows、macOS（darwin）、Linux 各提供 amd64 和 arm64 构建。Winc 图形界面实测覆盖 Windows amd64，Linux amd64 另在 WSL2 验证服务器。其他平台的 Winc 界面尚未实测。发行包未经系统发行签名或公证。详见[平台验证记录](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/docs/p5-validation.md)和[语义高亮实测](https://github.com/lifei6671/winc-gomod-lsp/blob/v0.1.0/docs/semantic-validation.md)。
