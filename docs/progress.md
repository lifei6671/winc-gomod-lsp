# 实施进度

## P0 计划（2026-12-18）

1. 使用 Winc 0.3.601 的便携副本和独立测试目录，检查清单、精确文件名、权限和 PATH。
2. 建立离线 stdio 会话。仅对固定样例延时返回候选，观察空响应、刷新、悬停、双击、撤销和过期编辑。
3. 分开测试显式的单文件和双文件工作区编辑，记录接受、失败、取消、并发与缺失文件。禁止执行真实升级。
4. 运行协议回归、静态检查和竞态检测，核对实机截图及日志。V02–V04 通过后才进入 P1，V05 单独判定。

## P0 结果

Windows Winc 0.3.601 上的固定提示通过核心验证。V05 未通过，暂缓完整自动升级。[验收记录、测试命令和实机截图](p0-validation.md)。

| 范围 | 本次交付 |
| --- | --- |
| 服务器 | `go.mod`、`go.sum`、`cmd/gomod-lsp/main.go`、`internal/lsp/{stream,server,sample,probe,server_test}.go` |
| 插件 | `plugins/winc/` 中的清单、双语说明和 MIT 许可证 |
| 样例与记录 | `testdata/p0/`、`docs/evidence/p0/`、本进度表、验证记录、技术方案修订 |
| 本地运行 | 根 README 和 .gitignore，忽略本机生成的 `dist/p0/` |

## P1 计划

1. 核对 x/mod 的语法位置与规范化行为。定义本地文件边界、模块根目录和工作区探测规则。
2. 新建 `internal/document`，从编辑器原文建立带版本、代次、摘要和行索引的快照，双向映射字节与 UTF-16/32 位置。
3. 新建 `internal/modfile`，从 require 语法行还原版本 token，保留直接与间接依赖、替换、排除和工具链信息。
4. 接入 LSP 全量同步、保存与关闭。保留 P0 的固定候选和操作范围，确保错误快照和旧命令没有可执行修改。
5. 用独立样例、协议回归、真实 stdio 进程、代码审查、vet 与 race 验收并记录结果。

## P1 结果（2026-12-18）

**通过。** 依赖版本定位使用原始字节范围，支持 UTF-16/32，解析失败和过期命令均不会生成新编辑。Windows 独立进程复测与 WSL 包测试通过。[验收、审查与证据](p1-validation.md)。

| 范围 | 新增或修改 |
| --- | --- |
| 文档 | 新增 `internal/document/{file,snapshot}.go` 及对应测试 |
| 解析 | 新增 `internal/modfile/{parse,parse_test}.go` 和 `testdata/modules/mixed/go.mod` |
| 协议 | 修改 `internal/lsp/{server,sample,probe,stream,server_test}.go`，新增 `internal/lsp/document_test.go` |
| 记录 | 更新根 README、本进度表和技术方案，新增 `docs/p1-validation.md`、`docs/evidence/p1/stdio.log` |

## P2 计划

1. 用本地固定代理实测 Go CLI 批量查询、缺失校验和、相对替换、vendor、go.work、失败与取消。比较原文件前后摘要并检查临时文件回收。
2. 复用 x/mod 处理版本语义，分开记录声明、选中、候选、撤回、废弃和未知状态。
3. 实现进程内有界缓存、共享请求、并发上限、超时、取消、退避和手动刷新。后台处理打开、保存与编辑，关闭后无消费者的任务停止。
4. 验证协议交互、独立进程、竞态和日志脱敏，记录审查及验收结果。P3 再提供真实候选的内联编辑。

## P2 结果（2026-12-18）

**通过。** 使用本地代理、真实 Go CLI 和独立 LSP 进程验证了异步检查、缓存命中、手动刷新、失败重试、取消、文件隔离和清理。Windows 与 WSL2 均通过包测试。[验收与代码审查](p2-validation.md)，[进程日志](evidence/p2/stdio.log)。

| 范围 | 新增或修改 |
| --- | --- |
| CLI | 新增 `internal/gocli/{input,list,list_test}.go` |
| 候选与缓存 | 新增 `internal/update/{policy,policy_test,check,check_test}.go` |
| 协议 | 修改 `internal/lsp/server.go`，新增 `internal/lsp/{check,check_test}.go` |
| 本地代理 | 新增 `internal/testproxy/proxy.go`、`testdata/proxy/` 的固定版本元数据与换行规则 |
| 说明与记录 | 更新根 README、插件清单说明和双语 README、技术方案与进度，新增 P2 验收记录和进程日志 |

## P3 计划

1. 沿用 P2 真实查询和 P1 快照，按当前请求范围生成内联提示。提示和版本悬停共用说明，只在有效候选上附带替换版本的编辑。
2. 编辑、保存、刷新、过期、检查失败和关闭时撤回旧提示，验证缓存恢复、引号、Unicode、重复注释及多模块隔离。
3. 使用固定代理和独立 Winc 实例，实测双击、撤销、保存后重新检查与跨模块切换。核对文件哈希、日志、界面和自动化测试，审查并记录限制。

## P3 结果（2026-12-18）

**通过已测范围。** Windows Winc 0.3.601 已实测真实候选、双击、撤销、保存复查、CRLF 和多模块隔离。检测到版本文本错误时刷新并撤下提示。已交给客户端的旧编辑在刷新前有短暂窗口。[验收、截图、审查与测试命令](p3-validation.md)。

| 范围 | 新增或修改 |
| --- | --- |
| 协议 | 新增 `internal/lsp/hints.go`、`hints_test.go`，修改同目录 `server.go`、`sample.go`、`check.go`、`check_test.go` |
| 夹具 | 新增 `testdata/modules/p3/` 中的 alpha、beta 及换行规则，扩充 `testdata/proxy/example.com/other/@v/` |
| 插件与说明 | 修改 `plugins/winc/plugin.json` 的描述、插件中英文 README 和根 README，语言注册及权限不变 |
| 记录 | 更新技术方案与实施进度，新增 `docs/p3-validation.md` 和 `docs/evidence/p3/` |

## P4 计划

1. 先复测 V05。在独立 Winc 中用一次性副本对比未打开和已有未保存修改的 go.sum，核对客户端能力、文档同步、编辑结果及磁盘哈希。
2. 审查缺失文件、并发修改与拒绝路径。只有能够验证两个文件的状态并安全拒绝冲突时，才进入完整升级事务实现。
3. 门槛不满足时保留手动 Go CLI 路径，记录证据和最小调整方案，等待确认。

## P4 前置验收结果（2026-12-18）

**V05 未通过。** Windows Winc 0.3.601 和 0.3.798 都接受了对未保存 go.sum 的首次编辑，实际插入位置错误。0.3.601 另验证了未打开文件、缺失文件和并发修改 go.mod 的拒绝行为。见[实机证据、代码审查与测试结果](p4-v05-validation.md)。

- 修改 `internal/lsp/server_test.go`，补充目录限制、异常响应和取消后重发保护的回归测试。全量测试、vet 和 LSP race 检测通过。
- 更新本进度与技术方案，新增 `docs/p4-v05-validation.md` 和 `docs/evidence/p4/`。插件与运行时代码未变，未实施真实升级事务。
- 保持手动升级。若确认允许额外同步 go.sum，下一步只验证双文件版本与冲突拒绝。V05 通过后再实施事务。P5、P6 未开始。

## P4 方案 A 复测（2026-12-18）

经确认，允许额外同步 go.sum 的文本和版本，仅用于冲突保护。按共享会话、未保存拒绝、正常双文件编辑、请求发出后并发变更和关闭重开的顺序验证。详见[实机证据与审查记录](p4-sum-validation.md)。

**V05 仍未通过。** 0.3.601 已验证正常双文件编辑和普通版本冲突拒绝。0.3.601 与 0.3.798 均在重开后复用版本号并接受了旧编辑。修正后服务器可检测冲突并报告失败，无法阻止客户端应用。未进入升级事务、P5 或 P6。

| 范围 | 文件与结果 |
| --- | --- |
| 注册与同步 | 修改 `plugins/winc/plugin.json`、`internal/document/file.go` 和 `internal/lsp/server.go`，go.sum 仅参与冲突检测 |
| 探针与审查 | 修改 `internal/lsp/probe.go`，绑定两个快照、核对磁盘和真实版本，检查请求期间的关闭与重开 |
| 测试 | 修改 `internal/document/file_test.go`、`internal/lsp/document_test.go`、`internal/lsp/server_test.go`。定向测试、全量测试、vet、全量 race 通过 |
| 说明与证据 | 更新根 README、插件中英文 README、技术方案、本进度和首次复测索引。新增 `docs/p4-sum-validation.md` 与 `docs/evidence/p4a/` 下七组记录 |

下一步待确认是否在独立 Winc 源码副本验证跨重开的版本递增与整组拒绝。当前保持手动升级。

## P4 本地客户端修复与完整升级（2026-12-19）

获准在独立源码副本实施最小修复。先用两个文件分别重开、重开后产生未保存修改和无冲突对照验证 V05，再开发隔离求解、计划审核、工作区编辑及结果确认。最后用本地代理和真实客户端分别验证需要新增校验和、校验和已经齐全的情况。

**Windows 本地修复版验收通过。** 三组过期请求均返回 `applied:false` 且无部分应用，无冲突请求正常接受。真实升级后两个缓冲区与求解计划一致，保存前磁盘哈希不变，保存后复查通过。官方 0.3.601 和 0.3.798 继续使用手动 CLI。见[验收记录、补丁及测试证据](p4-validation.md)。

| 范围 | 新增及修改文件 |
| --- | --- |
| 独立 Winc 副本 | `crates/winc-app/src/app/lsp.rs`、`lsp/hub.rs`，`crates/winc-lsp/src/client.rs`、`client/tests.rs`、`client/writer.rs`。共享递增版本号，标识本地构建 |
| 求解与验证 | 新增 `internal/gocli/get.go`、`internal/update/upgrade.go`，修改 `internal/gocli/list.go`、`internal/update/check.go` |
| 协议和提示 | 新增 `internal/lsp/upgrade.go`，修改同目录 `server.go`、`probe.go`、`check.go`、`hints.go` |
| 测试 | 新增 `internal/update/upgrade_test.go`、`internal/lsp/upgrade_test.go`，修改 `internal/lsp/server_test.go`，新增 `testdata/proxy/example.com/lib/@v/` 下 v1.0.0、v1.2.0 两个离线 ZIP |
| 文档 | 更新根 README、插件中英文 README、技术方案、方案 A 记录和本进度。新增 `docs/p4-validation.md`、`docs/evidence/p4b/` |

审查修正了计划重验、取消与冲突分类，并保留无变化文件的版本预检。Go 全量测试、vet、race 和客户端两个相关包的测试通过。未修改个人安装，未执行推送、发布或上游 PR。

## P5 工程交付（2026-12-19）

**本地构建、分发演练和可用环境回归已完成，跨平台实机验收待补。** [验收记录](p5-validation.md)包含测试命令、[归档校验清单](evidence/p5/SHA256SUMS)、实测截图及最少补验步骤。

按审查客户端限制、构建与测试矩阵、独立安装、真实 Winc 对照、复核证据的顺序推进。Windows amd64 和 WSL2 Linux amd64 通过 test、vet、race。Windows arm64 和两种 macOS 目标完成交叉编译。Linux arm64 归档通过模拟运行，QEMU 默认配置下的测试崩溃尚未在原生硬件核实。

| 范围 | 文件与结果 |
| --- | --- |
| 构建和 CI | 新增 .github/workflows/ci.yml、.gitattributes、scripts/dist/{main.go,plugin.go,main_test.go}，调整 .gitignore。输出六个服务器 ZIP、一个独立插件 ZIP 和 SHA256SUMS，位于忽略目录 dist/p5 |
| 兼容性与回归 | 修改 internal/lsp/{server.go,upgrade_test.go}、internal/testproxy/proxy.go。收紧架构条件，解决 Linux 测试缓存清理失败。官方 0.3.798 与本地修复版实测菜单不同，仅已验收的 windows/amd64 修复版组合可升级 |
| 安装及证据 | 新增 INSTALL.md、CHANGELOG.md、docs/p5-validation.md、docs/evidence/p5/。更新根 README、插件中英文 README、技术设计和本进度。未改插件权限、go.mod 或 go.sum |

托管 CI、首次通过选择框安装 ZIP、其余硬件和系统的真实客户端测试尚未完成。未创建 tag、推送或发布。P6 未开始，正式兼容性证据和发布条件具备后再准备收录材料。

## 版本提示增强（2026-12-19）

已完成默认波浪线、首行代码操作切换三种显示模式、候选版本时间及日志摘要、可选间接依赖查询。按模块图校验、候选筛选、展示与清理、异步日志、安全审查、真实客户端复测的顺序实施。见[验收记录](display-validation.md)。

- `internal/gocli` 调整 list.go 和测试，新增 changelog.go 和测试。`internal/update` 调整 check.go、policy.go 及相关测试，新增 changelog.go。增加 testdata/proxy/example.com/other/@v/v0.2.0.zip 作为固定日志夹具。
- `internal/lsp` 新增 display.go、hover.go、display_test.go，修改 server.go、server_test.go、check.go、hints.go、probe.go、upgrade.go。完整升级权限保持不变。
- 更新 README、INSTALL、CHANGELOG、插件双语说明、技术设计和 .gitignore，新增 docs/evidence/display/。本地预览包单独放在 dist/display。

Windows amd64 官方与独立修复版实测通过。Windows、WSL2 Linux amd64 全量 go test、vet、race 通过。其余平台未做本轮 GUI 验收。未进入 P6，未推送或发布。

## 系统临时目录隔离（2026-12-19）

已将 `internal/gocli` 的版本查询、日志下载、升级求解统一迁移到系统临时目录，保留原模块 cwd。补充 `internal/gocli/list_test.go` 与 `internal/update/upgrade_test.go`，同步使用说明和技术设计。官方 Winc 与独立修复版实测 5 组副本均已清理，工程目录监测到 0 次变动。Windows 和 WSL2 Linux 的测试、vet、race 均通过。见[实机截图与记录](system-temp-validation.md)。新版预览位于 `dist/display/system-temp`，没有覆盖在用程序。

## go.mod 语义高亮（2026-12-19）

实现全文语义标记，复用原文位置映射，支持编辑中高亮。Windows 官方 Winc 实测 Winc Night 和 Winc Paper，覆盖三种提示模式、悬停日志、双击与撤销。Windows 和 WSL2 Linux 全量测试、vet 和 race 通过。详见[实机证据、审查和已知限制](semantic-validation.md)。本地包位于 `dist/display/semantic`，未覆盖在用程序。

## Winc 插件独立打包（2026-12-19）

`go run ./scripts/dist -plugin-only -out dist/plugin` 只生成插件 ZIP 和 SHA256SUMS。打包时检查重复 JSON 键、文档和许可文件的大小及清单权限。回归测试覆盖嵌套键、转义键、中文空格路径、输出文件集合、内容及校验和。打包命令和安装方式见 [README](../README.md#本地验证与打包)。

- 官方 Winc 0.3.798 执行 `winc plugin pack plugins/winc` 成功。项目脚本生成的 ZIP 解压后执行 `winc plugin check`，结果为 0 错误、0 警告。四个根文件逐一与官方打包结果及源码比对，内容相同。源清单及解压后的清单均通过[官方 Schema](https://github.com/DEEIX-AI/winc-registry/blob/main/schemas/plugin.schema.json) 校验。
- 从 Git 暂存区导出干净副本，Windows amd64、Go 1.27.5、`GOPROXY=off` 下 `go mod verify`、`go test -count=1 ./...`、`go vet ./...`、`go test -race -count=1 ./...` 全部通过。
- 独立和全量打包生成的插件 ZIP 的 SHA-256 均为 `61680dfed20cf84c690e832a6b2350e064397e619fdbd677cec53516ae57e54c`。全量预览的七个 ZIP 均通过校验。Windows amd64 解压后执行 `gomod-lsp --version` 返回 `gomod-lsp 0.1.0 go1.27.5 windows/amd64`。其余五个目标本次仅做交叉构建和包校验。

本地预览保存在 `dist/preview-0.1.0`。未发布、未提交社区收录申请，完整升级仍使用原有客户端限制。

## v0.1.0 发布与 P6 社区收录准备（2026-12-19）

[v0.1.0](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.0) 已发布，标签和发布时的 `master` 指向 `577fa2d`。[标签 CI](https://github.com/lifei6671/winc-gomod-lsp/actions/runs/50442652231) 三平台测试及打包通过，六个服务器 ZIP、独立插件 ZIP 和校验清单均已重新下载并核验。

P6 本地准备通过。已准备[唯一注册文件](registry/plugins/lifei6671.go-mod-lsp.toml)和[审核正文](registry/pr-body.zh-CN.md)。官方工具检查、社区来源审核、增量索引验证、源码归档与发行包比对均通过。详见[测试、审查与验收边界](p6-validation.md)。

提交 [Winc Registry PR #10](https://github.com/DEEIX-AI/winc-registry/pull/10) 后，官方索引已收录 0.1.0，状态为 `active`。

## 插件和服务器 0.1.1

通过 Go 标准安装目录安装和升级，自动查找 PATH 中的程序，可直接启动 0.1.0 服务器。0.1.1 服务器增加进度与分组悬停详情。[安装验收和构建记录](installation-validation.md)。市场插件版本以官方索引为准。
