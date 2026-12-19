# 变更记录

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
