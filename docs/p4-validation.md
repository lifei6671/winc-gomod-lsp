# P4 完整依赖升级验收

2026-12-19，Windows amd64，Go 1.27.5，Rust 1.99.1，Go Module Assistant 0.1.0，gomod-lsp 0.1.0-p4。

**V05 和完整升级事务在 Windows 本地修复版通过。** 仅该客户端开放 `gomod.upgradeDependency`。官方 0.3.601 和 0.3.798 的[首次冲突](p4-v05-validation.md)和[重开复用版本](p4-sum-validation.md)结论仍然有效。未改个人安装，未向上游提交，未发布客户端或插件。

## 1. 独立客户端

在独立副本检出 [Winc v0.3.798](https://github.com/DEEIX-AI/Winc/tree/925224aa3830c6f8ce7c440b27ed181e23c7dfc5)，提交 `925224aa3830c6f8ce7c440b27ed181e23c7dfc5`。保留已有便携测试配置和已批准的插件权限。[本地补丁](evidence/p4b/winc-0.3.798-p4.1.patch)仅用于复现实验，Winc 源码的许可证为 [GPL-3.0-or-later](https://github.com/DEEIX-AI/Winc/blob/925224aa3830c6f8ce7c440b27ed181e23c7dfc5/LICENSE)，补丁不参与 Go 服务器或插件构建。

- `winc-lsp/src/client.rs` 为每个服务器连接维护一个计数器，didOpen 和 didChange 共用。版本可跳号，关闭文件不重置，耗尽时停止分配。`client/tests.rs` 验证跨重开和耗尽行为。
- `winc-app/src/app/lsp/hub.rs` 与 `lsp.rs` 让本地跟踪版本与实际发送版本一致。保留 `workspace.rs` 对整组目标的预检及提交前 revision 检查。
- `winc-lsp/src/client/writer.rs` 通过标准 `initialize.clientInfo` 报告 `Winc / 0.3.798-p4.1`，仅标识本地构建。客户端文件中的 VERSION 仍为 0.3.798。该标识只用于兼容性判定。
- 实测 WincP4Fix.exe 的 SHA-256 为 `9579AD28AB3B00053E22691410E4DA74C6EF9F92660AB6332C7CF275C52C8CEA`。最终无录制服务器 `dist/p4/gomod-lsp.exe` 为 `EA9F26D2025F8FFAA97E769FBD5FFD5BBE5A3FE60393F002C482BA1234FBEC71`。

在本项目根目录使用 PowerShell 7 复现独立客户端构建。需要 Rust 工具链和 Windows MSVC 构建环境。

```powershell
$patch = (Resolve-Path docs/evidence/p4b/winc-0.3.798-p4.1.patch).Path
$work = Join-Path $env:TEMP ("winc-p4-" + [guid]::NewGuid())
git clone --depth=1 --branch v0.3.798 https://github.com/DEEIX-AI/Winc.git $work
git -C $work apply --check $patch
git -C $work apply $patch
Push-Location $work
$env:CARGO_PROFILE_DEV_DEBUG = '0'
cargo build --locked
cargo test --locked -p winc-lsp -p winc-app
Pop-Location
$portable = Join-Path $work 'portable'
New-Item -ItemType Directory -Path "$portable/data" -Force
Copy-Item "$work/target/debug/winc.exe" "$portable/WincP4Fix.exe"
go build -o dist/p4/gomod-lsp.exe ./cmd/gomod-lsp
```

按[根 README](../README.md)准备临时目录和文件代理环境，将启动命令使用的 `$exe` 设为 `"$portable/WincP4Fix.exe"`。使用独立便携配置启用本地插件，核对仅启动 gomod-lsp 的权限。不要替换个人安装或使用生产模块做故障注入。

## 2. V05 前置实测

每组使用 `testdata/p0` 的独立副本。关闭自动查询，`GOPROXY=off`，`GOWORK=off`，`GOENV=off`，`GOTOOLCHAIN=local`，探针目录精确指向该副本。在 go.mod 第 6 行选择 P0 双文件操作。测试构建用临时 Go overlay 录制 stdio。三组冲突实验按发送顺序暂存输出，观察到目标文件重新打开后才放行已生成的 applyEdit，最长等待 90 秒，探针超时临时延长到 110 秒。无冲突组立即投递。没有伪造文档事件、版本、范围或回执。JSON 以方向分组，路径根替换为 `file:///V05`，请求和响应按 ID 对应。

| 服务器 PID 和证据 | 实际事件 | 判定 |
| --- | --- | --- |
| 5896 [重开 go.sum](evidence/p4b/raceFixSum.json) | 请求版本 mod 2、sum 1。sum 文本不变，重开版本为 3。applied 为 false，未出现任何 didChange | 整组拒绝，[go.sum](evidence/p4b/sum-closed.jpg) 和 [go.mod](evidence/p4b/sum-rejected-mod.jpg) 未变 |
| 31900 [重开 go.mod](evidence/p4b/raceFixMod.json) | 请求版本 mod 2、sum 1。mod 重开版本为 3。applied 为 false，未出现任何 didChange | [整组拒绝](evidence/p4b/mod-rejected.jpg) |
| 33004 [复现原错位场景](evidence/p4b/raceFixDirty.json) | sum 插入换行后撤销，版本 3。打开 mod 版本 4，发出请求。sum 重开为 5，插入两个换行后为 6、7。旧请求收到 applied 为 false，命令返回 -32803 | [用户输入保留](evidence/p4b/dirty-rejected.jpg)，两个文件都没有升级内容 |
| 9364 [无冲突对照](evidence/p4b/fixClean.json) | 请求版本 mod 2、sum 1。修改后 sum 3、mod 4，applied 为 true，命令成功 | [校验和正确追加](evidence/p4b/clean-sum.jpg)，两文件可分别撤销 |

四组实验未保存。最终 go.mod SHA-256 均为 `E922AFB8AE634CDA454E12DD4F7A6011307EFDB6FFFB346F1F4F779B1990F86A`，go.sum 均为 `2136556C30A61C428A360CBB7ED3558C970D89555B7B285BE0E1FF426906B6CC`。确认门槛通过后才开始实现真实升级。

## 3. 完整升级实测

使用 `testdata/modules/p3/alpha` 副本和 `testdata/proxy` 本地文件代理，独立空模块缓存，禁用 VCS 和公网校验服务，仅对本次离线夹具生效。新增的 v1.0.0 和 v1.2.0 ZIP 在对应模块目录下各含同版本 .mod 原文及仅声明 `package lib` 的 lib.go。关闭 P0 探针。首次完整流程仅通过入口 overlay 复制 stdio 作为证据，未更改请求时序、超时或 Go 求解逻辑。

1. 依次打开 go.sum 和 go.mod。在直接依赖行按 Alt+Enter，选择[升级 example.com/lib 至 v1.2.0](evidence/p4b/upgrade-menu.jpg)。服务器使用真实 `go get -modfile=<随机临时路径>.mod example.com/lib@v1.2.0` 求解。
2. [PID 37304 协议摘录](evidence/p4b/liveUpgrade.json)中，命令 7 触发请求 1。Winc 将 go.sum 版本从 1 更新到 3，将 go.mod 从 2 更新到 4，返回 applied 为 true。两份回传文本符合计划。Go 将带引号的 require 块重新排版，保留中文和表情注释，间接依赖 example.com/other 仍为 v0.1.0。[go.sum 增加了模块 ZIP 的校验和](evidence/p4b/upgrade-sum.jpg)。
3. 核对下表第一行，确认升级仅在缓冲区中生效。在编辑器依次保存 go.sum、go.mod，两个文件都与计划文本逐字节一致。`go list -m -mod=readonly all` 得到 example.com/alpha、example.com/lib v1.2.0、example.com/other v0.1.0。[重新检查后的悬停](evidence/p4b/upgrade-rechecked.jpg)显示未发现可用更新。
4. 审查修正后使用无 overlay 的最终构建（PID 30220）。将原始 alpha 的 go.mod 与上一步已含目标校验和的 go.sum 配对，再次主动升级。Winc [只将 go.mod 标为未保存](evidence/p4b/cached-sum.jpg)，两份磁盘哈希保持原值，Ctrl+Z [恢复旧声明和原始排版](evidence/p4b/cached-undo.jpg)。

![Winc 中已应用升级，两个缓冲区仍待保存](evidence/p4b/upgrade-applied.jpg)

| 临时模块磁盘 SHA-256 | go.mod | go.sum |
| --- | --- | --- |
| 升级前及应用后未保存 | `5187C7B76C2B3E73A85C1191776F342EE32B91A76ED67C76F27E0E780D531C8F` | `39DD3EF51DA1FF97677CE22456E9466FEA5ADE1ADD82A4D6E19A0A963E771299` |
| 手动保存后 | `BBF6829330CF78F00B070B0562F2F7ECD17CFF70A67522F3BB24911E3D03FAAC` | `0153B9B68ECCEF19355CB2A9C6848D5EAB02C9ABD15D3ED6AB4C9DB327229887` |

## 4. 审查和回归

- 查询报告保留生成候选的文件与环境摘要。只使用已知候选构造 argv。发送前重新检查快照代次、报告时间、磁盘摘要和工作区状态，拒绝重复执行。同一会话按模块目录串行升级，与查询共用两个 Go 进程名额。升级不自动重试。
- 求解使用与查询共用的排他临时文件和清理检查。拒绝模块路径、Go 或 toolchain 指令、replace/exclude 和其他直接依赖的意外变化，拒绝重复声明、目标未命中与现有依赖降级。允许间接依赖调整。CRLF、Unicode、空格路径使用真实 Go CLI 回归。
- Winc 把版本 0 当成无版本，因此两个版本都必须为正。go.sum 无内容变化仍携带版本和空 edits，避免漏掉第二个目标的预检。成功需要有效回执和两份最终快照，回执与 didChange 可以任意先后。收到成功回执但只同步一份已更改文件时，等待超时并要求核对。
- 区分取消、文件冲突、明确拒绝和结果不明。发送后无法保证撤回已投递的编辑。出现异常时不自动回滚，必须查看两个缓冲区和 Git 差异。Winc 将 showMessage 记入日志，成功时另用不可编辑的行内提示提醒保存及测试。
- 调用者主动保存前，服务器不会写入真实模块文件。编辑器保存和撤销仍按文件分别进行，不提供跨文件原子落盘，也不锁定其他进程。macOS、Linux 及其他 Winc 版本尚未通过本项实机验收。

| 命令 | 结果 |
| --- | --- |
| `cargo build --locked`、`cargo fmt -p winc-app -p winc-lsp -- --check` | 本地修复版构建与格式检查通过 |
| `cargo test --locked -p winc-lsp -p winc-app` | 最终 winc-app 391 通过、6 忽略，winc-lsp 22 通过，文档测试通过。首次文档测试遇到 E0463 缺少 winc_editor，在构建结束后独立重跑通过 |
| `WincP4Fix.exe plugin check plugins/winc` | 0 错误，0 警告 |
| `go test -count=1 -v ./internal/update -run 'Test(ValidatePlan\|IsolatedGet)'` | 通过。固定代理、校验和变化、CRLF、版本与指令限制、失败清理 |
| `go test -count=1 -v ./internal/lsp -run '^TestUpgrade'` | 初次定向通过。后续补测 go.sum 不变及求解期间创建 go.work，最终全量覆盖 |
| `gofmt -l internal cmd`、`go vet ./...` | 无格式差异，vet 退出 0 |
| `go test -count=1 ./...` | 5 个测试包通过，2 个包无测试文件，internal/lsp 12.099s |
| `go test -race -count=1 ./...` | 5 个测试包通过，无竞态报告，internal/lsp 13.863s |
| `go build -o dist/p4/gomod-lsp.exe ./cmd/gomod-lsp` | `gomod-lsp 0.1.0-p4 go1.27.5 windows/amd64` |

Go 测试入口使用 `GOPROXY=off` 和 `GOWORK=off`，代理用例自行配置本地 HTTP 服务。阻塞 ZIP 响应时悬停仍可读，同模块第二次执行被拒绝。取消、编辑、磁盘改写、出现 go.work 和代理失败均未产生应用请求。回执乱序、拒绝、部分应用、错误文本、迟到回执与超时由协议测试端注入。
