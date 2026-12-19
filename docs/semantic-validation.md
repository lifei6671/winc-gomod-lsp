# go.mod 语义高亮验收

2026-12-19，Windows amd64 官方 Winc 0.3.798。使用同一个服务端与两份内容相同的测试模块，分别运行内置 Winc Night 和 Winc Paper。颜色取自当前主题，其他主题的实际色值可能不同。

| [Winc Night，混合模式](evidence/semantic/night.jpg) | [Winc Paper，波浪线模式](evidence/semantic/paper.jpg) |
| --- | --- |
| ![深色显示](evidence/semantic/night.jpg) | ![浅色显示](evidence/semantic/paper.jpg) |

## 实机结果

- 便携版客户端 SHA-256 与本机官方版一致，均为 `2F2AAA9EFB09FA5E2984481F7C0C7372E81226BD795A94A663272F7EC981F06D`。使用独立的已批准配置。核对两次 Winc 父进程和服务端子进程，实际加载的都是本次 Windows amd64 ZIP 解压的程序，SHA-256 为 `B08E0DEA1AE3E36BB26343E3D313B843C9705D3460A49C8C77C7AF7D1EF830A6`。
- 样例使用 testdata/modules/p3/alpha 的 go.sum 和本地文件代理 testdata/proxy，禁用工作区及 VCS 回退，分开设置 Go 缓存。直接依赖 example.com/lib v1.0.0、间接依赖 example.com/other v0.1.0 及由本地目录替换的 example.com/cli/v2 v2.1.0-beta.14 同时存在。开启间接检查和日志，加入 exclude、retract 区间和中文注释。
- 深色窗口 37488 → 42300。指令橙色、路径绿色、版本粉紫色、注释灰色。路径 `/v2` 和版本 `-beta.14` 各自与前文同色。两条波浪线与内联箭头同时显示，[间接依赖悬停](evidence/semantic/night-hover.jpg)可读到两条日志。双击直接依赖的箭头后[仅修改版本为 v1.2.0](evidence/semantic/night-edited.jpg)，旧候选清空，编辑中的颜色保留。[撤销](evidence/semantic/night-undo.jpg)恢复声明与两条提示。
- 浅色窗口 9500 → 43504。指令红棕色、路径绿色、版本紫色、注释灰色。[波浪线悬停](evidence/semantic/paper-hover.jpg)显示目标版本、时间和日志。首行按 Alt+Enter 切到[仅内联](evidence/semantic/paper-inline.jpg)，波浪线消失，两个箭头出现，路径、版本和注释保留颜色。
- 两组样例磁盘内容未变化，go.mod 和 go.sum 的 SHA-256 分别为 `F97086E6D5F15B81493C32F790C732F01A2111AFBE8CB2BFE491571154B0B8BE`、`39DD3EF51DA1FF97677CE22456E9466FEA5ADE1ADD82A4D6E19A0A963E771299`。测试进程已退出，便携版配置已恢复。未操作个人安装。
- 双击后鼠标停在原箭头位置时，Winc 仍可能显示[上一次的提示卡](evidence/semantic/night-previous-tooltip.jpg)。移开指针后消失。此时原箭头和波浪线已经清除。未在 Linux 或 macOS 图形客户端验收。

## 自动化和审查

[Windows Go 1.27.5](evidence/semantic/windows.log) 和 [WSL2 Ubuntu 22.04 Go 1.27.0](evidence/semantic/linux.log) 均为 amd64。设置 GOPROXY=off、GOWORK=off、GOENV=off、GOTOOLCHAIN=local，依赖来自固定缓存，查询测试使用可控本地模块代理。`go mod verify`、`go test -count=1 ./...`、`go vet ./...` 和 `go test -race -count=1 ./...` 均通过。Windows 的 `gofmt -l cmd internal scripts` 无输出。

- 新增 internal/lsp/semantic.go 和 semantic_test.go，修改 server.go、server_test.go、check_test.go、display_test.go 及 internal/modfile/parse.go。复用现有快照、通信库和原文引号处理，未新增依赖。更新技术设计、进度、README、安装说明、变更记录及插件中英文说明。
- `TestSemanticTokens` 解码真实 JSON-RPC 响应，逐项核对原文字段、顺序和长度，覆盖 UTF-16、UTF-32、LF、CRLF、引号、转义、中文、emoji、伪版本、预发布、版本区间和替换两侧的路径。`TestSemanticEditingAndIsolation` 覆盖旧版本通知、未完成输入、修复、清空、关闭、go.sum 和普通 Go 文件。
- `TestAsyncCheckAndSave` 阻塞本地代理直到收到高亮和悬停回复。`TestDisplayModes` 验证三种显示模式切换前后的语义数据完全一致。服务端初始化测试同时核对图例及全文能力。
- 审查关注原文位置、损坏输入和编辑权限。x/mod 会规范化版本拼写，着色取自原文。对单行最多读取最长合法指令所需的六个字段，避免异常长行反复计算列偏移。容错着色不参与严格解析、版本决策或升级事务。没有扩大客户端权限，也没有改变完整升级安全门槛。
- `go run ./scripts/dist -out <临时目录>/package` 生成六个服务器包和插件包，复制到 dist/display/semantic 后核对[七份 SHA-256](evidence/semantic/SHA256SUMS)。官方 Winc 对解压插件执行 plugin check，结果为 0 错误、0 警告。未推送或发布。
