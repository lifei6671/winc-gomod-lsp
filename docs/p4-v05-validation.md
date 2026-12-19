# P4 前置验收：V05 双文件冲突保护

> 本页记录仅注册 go.mod 时的结果。批准额外同步 go.sum 后的复测见[方案 A 验收记录](p4-sum-validation.md)。

2026-12-18，Windows amd64，Go 1.27.5，Go Module Assistant 0.1.0，gomod-lsp 0.1.0-p3。

**V05 未通过，P4 完整升级事务暂停。** 在 Winc 0.3.601 和 0.3.798 上，首次请求就可能修改已有未保存内容的 go.sum。服务器没有收到该文件的文档同步，磁盘校验也发现不了这次编辑。两个版本均回复 `applied:true`。本次只运行 P0 固定样例，未执行 go get，未启用真实升级。

## 实机结果

| 场景 | 客户端和服务器行为 | 判定 |
| --- | --- | --- |
| 0.3.601，两个文件存在，[只打开 go.mod](evidence/p4/unopened-before.jpg) | [请求与响应](evidence/p4/unopened.json)显示 `applied:true`。Winc 打开 go.sum，将两条新校验和[追加到原两条之后](evidence/p4/unopened-after.jpg)。两个缓冲区均未保存。 | 基本编辑通过 |
| 0.3.601，go.sum [首行已有未保存空行](evidence/p4/dirty-before.jpg) | 首次选择[双文件操作](evidence/p4/dirty-action.jpg)后，[版本声明已改](evidence/p4/dirty-mod.jpg)，两条新校验和[插入原有两条之间](evidence/p4/dirty-after.jpg)。[响应](evidence/p4/dirty.json)为 `applied:true`。 | **冲突保护失败** |
| [0.3.798](evidence/p4/version798.jpg)，同一冲突 | [操作前](evidence/p4/dirty798-before.jpg)与[操作后](evidence/p4/dirty798-after.jpg)同样出现错位。[响应](evidence/p4/dirty798.json)为 `applied:true`。 | **冲突保护失败** |
| 0.3.601，命令发出后修改 go.mod | 请求携带实际版本 1，交付前在首行插入空行，文档变为版本 2。Winc [拒绝编辑](evidence/p4/race.json)，`applied:false`，服务器返回 -32803。[手工空行保留、声明未变](evidence/p4/race-refused.jpg)，go.sum 没有打开或写盘。 | 此冲突被拒绝。版本和位置同时变化，未单独归因，也未证明所有失败都能原子回滚 |
| 0.3.601，缺失 go.sum | [服务器返回 -32602](evidence/p4/missing.json)，未发送 applyEdit，[声明保持原样](evidence/p4/missing.jpg)，未创建 go.sum。 | 安全拒绝通过，未验证客户端创建文件能力 |

0.3.601 冲突组在 go.sum 中撤销一次移除了两条新记录，原空行保留。再撤销一次[还原 go.sum 时 go.mod 仍有修改](evidence/p4/dirty-sum-restored.jpg)，需单独撤销。没有保存实验结果。两个客户端的临时缓冲区备份与界面文本一致。所有已存在的副本文件在测试前、操作后和退出后 SHA-256 一致。

| 文件 | SHA-256 |
| --- | --- |
| go.mod | `E922AFB8AE634CDA454E12DD4F7A6011307EFDB6FFFB346F1F4F779B1990F86A` |
| go.sum | `2136556C30A61C428A360CBB7ED3558C970D89555B7B285BE0E1FF426906B6CC` |

## 复现条件与取证

- 使用 [0.3.601](https://github.com/DEEIX-AI/Winc/releases/tag/v0.3.601) 本机程序副本，SHA-256 为 `73757942B89AF7804E5642C2B9307DDCD7B87BA6B666CDEC701C92148D6015C6`。另用 [0.3.798 官方 Windows x64 便携包](https://github.com/DEEIX-AI/Winc/releases/tag/v0.3.798)，ZIP 校验值 `1CA4EFBBB4508044AE22F017FDEBEFEC851CD6193CC0AAB224D3D508AD676E90`，程序校验值 `2F2AAA9EFB09FA5E2984481F7C0C7372E81226BD795A94A663272F7EC981F06D`。使用独立便携配置和进程 PATH，插件只注册 go.mod。未更新个人安装。
- 每个场景用新目录复制 [P0 样例](../testdata/p0/) 的 go.mod 和 go.sum，缺失组只复制 go.mod。每次重新启动独立进程，设置 `GOMOD_LSP_P0_DIR` 为该副本绝对路径，`GOMOD_LSP_AUTO_CHECK=false`、`GOWORK=off`、`GOPROXY=off`、`GOTOOLCHAIN=local`。只在一次性副本操作。
- 先打开 go.mod。冲突组再打开 go.sum，在文件开头按 Enter，不保存，切回 go.mod。在第 6 行点灯泡，选择一次「P0 测试：修改样例 go.mod 和 go.sum」。检查两个标签页、校验和顺序和磁盘文件，然后分别撤销并退出。
- 通过临时 `go build -overlay` 在 main 入口用 `io.TeeReader` 和 `io.MultiWriter` 复制协议流。仅并发组另对包含 `workspace/applyEdit` 的输出延迟 18 秒，将样例等待上限从 10 秒调至 45 秒，以便手工修改。未改写请求版本、范围或客户端回复。记录按方向保留初始化的 workspace 能力、文档同步、执行命令、工作区编辑及对应回复，替换临时根路径为 `file:///V05`。各方向内部按原顺序排列。临时记录功能未加入产品。

## 代码审查

1. [插件清单](../plugins/winc/plugin.json)只绑定 go.mod。对照组与两个冲突组里，本服务器均只收到 go.mod 的 didOpen、didChange 和 didClose。客户端声明 applyEdit 和 documentChanges，没有声明 failureHandling。依据这些消息和相同磁盘内容，服务器无法区分未打开和已打开但有未保存修改的 go.sum。
2. [样例检查](../internal/lsp/probe.go#L66)读取磁盘，固定在零基 `(2,0)` 插入。加入空行后，原文件末尾移到 `(3,0)`。该实验观察到错位插入，未观察到原文字被删除。单会话一次限制无法防止首次冲突。不能用双重哈希、文件监视、假定版本或事后撤销代替缓冲区校验。
3. Winc [0.3.601](https://github.com/DEEIX-AI/Winc/blob/v0.3.601/crates/winc-app/src/app/lsp/workspace.rs#L166-L196) 和 [0.3.798](https://github.com/DEEIX-AI/Winc/blob/v0.3.798/crates/winc-app/src/app/lsp/workspace.rs#L166-L196) 的工作区编辑实现与观察一致。版本非空时要求有相应会话记录，未发送修改的检查也依赖该记录。未跟踪且版本为空时，可以直接用当前缓冲区换算位置。后续 revision 检查只能保护客户端准备编辑之后的变动。
4. [命令处理](../internal/lsp/probe.go#L89)在发送前检查目录、文档版本和代次，发出后禁止重发双文件请求。取消不能撤回客户端已收到的编辑。保留该隔离实验，不将它复用于真实升级。

## 自动化验证

在 `GOPROXY=off`、`GOWORK=off` 下运行，查询测试继续使用受控本地代理。

| 命令 | 实际结果 |
| --- | --- |
| `gofmt -l internal/lsp/server_test.go` | 无输出 |
| `go test -v -count=1 -run 'Test(ApplyEdit\|PairProbe)$' ./internal/lsp` | PASS，1.349s |
| `go test -count=1 ./...` | 5 个有测试的包全部通过，另 2 个包无测试文件 |
| `go vet ./...` | 退出 0 |
| `go test -race -count=1 ./internal/lsp` | 通过，7.071s |

[回归测试](../internal/lsp/server_test.go#L247)覆盖缺失文件、磁盘变化、重入、拒绝和取消。本轮新增目录未授权或不匹配时直接提交双文件命令的拒绝、取消后迟到成功响应不能触发重发、`applied:true` 同时附带 `failedChange:0` 按失败处理。异常组合与迟到响应由模拟客户端提供。

## 待确认的调整

保持原有范围时，继续只服务 go.mod，保留 P3 提示及双击修改声明。完整升级由用户先处理未保存内容，确认两个文件均已保存后在模块目录手动运行 `go get 模块路径@目标版本`，检查两份差异并测试。自动升级保持关闭。

若继续争取自动升级，最小的待验证变更是允许同一服务器额外同步精确文件名 go.sum 的文本和版本。仅用于冲突保护，不对它提供提示、查询或代码操作，不匹配其他 .sum 或 .go。此举改变“仅接管 go.mod”的范围，可能改变 go.sum 的语言归属，需先确认。

获准后先在隔离副本复测同一会话内的双文件同步与真实版本校验。仅当两文件都存在、已打开、文本与磁盘一致且版本可验证时才允许尝试。任一文件关闭、丢失、不同步或发生冲突必须拒绝整组。分别测试两文件在请求途中变化及客户端拒绝后无部分修改。验证通过后再进入第 7 节的升级事务，失败则继续手动路径。
