# 版本提示与悬停验收

2026-12-19，Go Module Assistant 和 gomod-lsp 0.1.0 本地预览。Windows amd64 官方 Winc 0.3.798 与独立修复版通过本次交互验证。Linux 仅在 WSL2 amd64 跑服务端回归，未验证 Linux 或 macOS 客户端。没有推送或发布。

## 使用方式

1. 默认只给可升级的直接依赖画信息级波浪线。悬停**版本号**查看当前版本、可更新目标、升级类型、Go 报告的版本时间和更新日志。日志最多显示三行，内容来自候选模块，未经人工审核。
2. 在 go.mod 第一行按 Alt+Enter，选择[显示模式](evidence/display/menu.jpg)。切换对同一语言服务器会话中的 go.mod 生效。内联和混合模式需要启用编辑器内联提示，双击箭头只修改声明。
3. 启动编辑器前设置 `GOMOD_LSP_DISPLAY_MODE=wave|inline|both` 指定默认模式。`GOMOD_LSP_CHECK_INDIRECT=true` 包括间接声明。`GOMOD_LSP_CHANGELOG=false` 关闭悬停下载。修改环境后需完全重启 Winc。详见 [README](../README.md)。

## 客户端与本地代理

使用 P4 独立便携窗口和已批准的插件清单。未改个人安装或权限，未改 Winc 源码。用 `go build -o <测试目录>/gomod-lsp.exe ./cmd/gomod-lsp` 生成程序，单独指定测试进程 PATH、GOENV=off、GOWORK=off、GOVCS=*:off、GONOPROXY=none、GONOSUMDB=example.com、GOPROXY 为仓库 testdata/proxy 的 file URI、GOMODCACHE 为独立目录。每轮复制 testdata/modules/p3/alpha，核对父子进程及程序路径。两个客户端 CLI 均报告 0.3.798，完整升级根据 LSP 客户端标识区分。

| 实测范围 | 实际结果 |
| --- | --- |
| 官方版，开启间接依赖（初测） | [两条波浪线与更新日志](evidence/display/wave-hover.jpg)。切至[纯内联](evidence/display/inline.jpg)后线消失，再切至[混合](evidence/display/both.jpg)同时出现两种提示。双击直接依赖箭头[仅替换引号内版本](evidence/display/edited.jpg)，保留注释和间接依赖。编辑后清掉旧候选，Ctrl+Z [恢复声明及提示](evidence/display/undo.jpg) |
| 官方版，默认配置（最终构建） | [仅直接依赖有波浪线](evidence/display/default.jpg)，不标引号和行尾重复版本。首行从默认切至混合，保持光标原位重新打开菜单可切回波浪线。[无匹配日志](evidence/display/no-notes.jpg)时仍显示时间和撤回状态。两文件打开后[只有重新检查](evidence/display/stock-menu.jpg) |
| 修复版，开启间接依赖（最终构建） | [间接候选与日志](evidence/display/fixed-hover.jpg)显示 v0.1.0 可更新至 v0.2.0、次版本、2024-01-01 08:00 +08:00、两条样例日志和 v0 兼容风险。Winc 可将[诊断与悬停信息合并](evidence/display/diagnostic.jpg)。[间接依赖](evidence/display/indirect-menu.jpg)只有重新检查，[直接依赖](evidence/display/direct-menu.jpg)保留已验收的升级入口 |
| 数据安全 | 三个窗口退出后测试服务器均已退出。三份样例 go.mod 和 go.sum 分别与仓库原件 SHA-256 一致。此次验证了操作入口，事务回归由自动化覆盖，实际执行证据见 [P4](p4-validation.md) |

最终 GUI 校验构建 SHA-256 为 `BC13E27FBB143D1AA12976149159F98F50F47B9FE07494597F4E1ECC018A8F8B`。初测截图使用修改菜单和时区显示前的构建。波浪线颜色、行号圆点、诊断面板和卡片出现时机由 Winc 控制。鼠标停在版本内的不同字符时，可能只显示简短诊断，移到版本数字上可查看详细卡片。

## 自动化与代码审查

- Windows Go 1.27.5 和 WSL2 Ubuntu Go 1.27.0 使用已缓存的固定依赖，设置 GOWORK=off、GOPROXY=off。`go mod verify`、`go test -count=1 ./...`、`go vet ./...`、`go test -race -count=1 ./...` 均通过，`gofmt -l cmd internal scripts` 无输出。见 [Windows 输出](evidence/display/windows.log)和 [Linux 输出](evidence/display/linux.log)。Windows 的 actionlint 通过。
- `TestDisplayModes` 用真实 Go 和本地 HTTP 代理验证默认检查范围、CRLF、带引号路径及版本、精确范围、三个可重复使用的菜单命令、清除诊断和过期命令拒绝。`TestDisplayRefreshFailure` 覆盖外部修改后手动刷新。`TestIndirectHoverAndSafety` 在仅含间接依赖的模块中校验候选、日志、go.sum 隔离、伪造升级命令拒绝及文件安全。
- `TestSlowNotes` 主动阻塞 ZIP 请求，仍收到内联响应和带有加载状态的悬停回复。文档变化后代理确认下载取消。`TestReleaseSection`、`TestChangelogGuards` 覆盖候选标题匹配、跳过预发布和其他版本、长度限制、控制字符、缺失日志、非法版本、上下文取消和临时副本。
- 审查发现直接按路径运行 `go list -m -u` 会漏检缺失的 go.sum 项。在样例目录复制 go.mod 为 missing.mod，不创建 missing.sum。带 `-mod=readonly -modfile=missing.mod` 查询 example.com/lib 返回候选，改查 all 报 missing go.sum entry。现保留独立只读图校验，再按配置批量检查，缺少 Update 时继续核验，跨步骤选中版本必须一致。
- Winc 同光标位置会重用旧代码操作列表，初版仅列其余两项导致无法立即切回。已固定三个简短选项并复测。切换不重新查询模块。双击保留 [P3 的客户端刷新限制](p3-validation.md)，完整升级仍要求 windows/amd64、Winc 0.3.798-p4.1、编辑能力及全部 P4 校验。菜单和执行入口均拒绝间接依赖完整升级。
- 日志按需调用官方 Go 命令，复用两进程预算，不向额外网站发送模块名。首次悬停可下载完整候选包。600 ms 后先返回版本信息，下载最多等待 8 秒。再次悬停复用本快照结果，手动重查可重试。只识别模块根目录常见日志文件及匹配的版本标题。仅在发行网站提供的说明、非标准格式或无对应条目均可能无法显示。Go 模块时间不保证与发行网站时间一致。

## 无标签伪版本回归（2026-12-19）

在 Windows amd64 上使用包含 11 个直接依赖、14 个间接依赖的模块副本。原预览版默认无可提示的直接更新。开启间接依赖后，Go 对其中一个伪版本返回了相同的选中版本和空标签列表，旧程序报 `INCOMPLETE_RESULT`，丢失其他 4 个候选。

新增本地代理测试 `TestUntaggedIndirectDoesNotHideUpdates`，先复现缺少诊断，再验证伪版本显示“无法确认更新”且保留其他模块的诊断。修复后 `go test -count=1 ./...`、`go vet ./...`、`go test -race -count=1 ./...` 在 Windows 全部通过。另用 `-stdio -check-indirect` 覆盖值为 false 的环境变量，在同一模块副本上得到 4 条诊断。使用官方 Winc 0.3.798 独立便携版和环境变量开启间接检查，第 25、27、29、31 行均出现波浪线，第 25 行悬停显示 v5.2.2 → v5.2.4。本次关闭日志下载，文件哈希保持不变。原预览 ZIP 未替换，单独编译到 `dist/display/fix/gomod-lsp.exe`。

## 本地交付

执行 `go run ./scripts/dist -out dist/display`。六个目标服务器 ZIP、一个插件 ZIP 均通过 SHA-256 校验，见[本轮清单](evidence/display/SHA256SUMS)。解压 Windows amd64 程序并执行 `--version` 成功。官方及修复版 Winc 0.3.798 对解压的插件执行 `plugin check`，均为 0 错误、0 警告。原 dist/p5 为旧版验收归档，保留原样。未修改插件清单、go.mod、go.sum，未新增第三方依赖。
