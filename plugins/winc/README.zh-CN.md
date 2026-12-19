# Go Module Assistant

go.mod 的指令、模块路径、完整版本号和注释随 Winc 主题着色。语义高亮可离线使用，独立于版本检查和更新提示。普通 Go 源文件和 go.sum 保持原有高亮。

先从校验过的服务器 ZIP 安装或从源码构建 gomod-lsp，将它和 Go 加入 Winc 进程的 PATH，再从本地安装插件，核对并批准启动 gomod-lsp 的权限。插件仅匹配完整文件名 go.mod 和 go.sum。打开 go.sum 时，Winc 向本地服务器同步文本与文档版本，仅用于冲突保护，不触发依赖检查。

打开或保存 go.mod 后，悬停版本波浪线查看当前版本、候选版本、升级类型、发布时间与更新日志。首次悬停可能通过 go mod download 在临时副本上下载候选模块到 Go 缓存，读取最多三行日志。设置 GOMOD_LSP_CHANGELOG=false 可关闭悬停下载，GOMOD_LSP_CHECK_INDIRECT=true 可同时检查间接依赖。完整升级仍仅限直接依赖。可通过代码操作重新检查。检查、日志读取和升级求解使用系统临时目录中的独立副本。Go 仍从原模块目录解析相对 replace，不应用 go.work，不修改原始 go.mod、go.sum。Go 可能联网并更新模块缓存。请先配置好私有模块规则。启动 Winc 前设置 GOMOD_LSP_AUTO_CHECK=false 可关闭自动检查。

在 go.mod 第一行按 Alt+Enter 可切换当前会话的显示方式。启动 Winc 前可用 GOMOD_LSP_DISPLAY_MODE 指定 wave（默认波浪线）、inline（内联）或 both（混合）。内联和混合模式下开启 Winc 内联提示后，双击版本旁的 ↑ vX.Y.Z 只修改当前声明，不修改 go.sum。可在编辑器撤销，保存后会重新检查。输入后请等待提示刷新。

完整升级仅在标识为 Winc 0.3.798-p4.1 的 Windows amd64 本地修复版中启用。打开并保存两个文件，在直接依赖行按 Alt+Enter 选择升级。服务器在临时副本上运行 go get，通过带版本的编辑请求修改缓冲区。请核对两个文件，保存并测试。撤销需按文件分别操作。官方版请保存后手动运行 go get。
