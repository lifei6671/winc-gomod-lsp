# P4 方案 A 实机验收

> 本页记录官方客户端的限制。后续已获准在独立源码副本验证修复，见 [P4 本地修复版与完整事务验收](p4-validation.md)。

2026-12-18，Windows amd64，Go 1.27.5，Go Module Assistant 0.1.0。承接[首次 V05 复测](p4-v05-validation.md)。

**V05 仍未通过。** 两个文件共享会话，发送前可拒绝未保存的 go.sum。请求发出后，即使两个文件都带真实版本，Winc 仍可能把旧编辑应用到关闭后重开的缓冲区。0.3.601 和 0.3.798 均复现。当前只保留受目录限制的 P0 实验，未运行 go get，未实现或启用完整升级事务。

## 实机结果

每行对应一个独立服务器进程。JSON 保留初始化中的工作区能力和相关双向消息，临时路径替换为 `file:///V05`。两个方向分别按原顺序排列，按请求 ID 配对。单次进程中可以看到两个 URI 的 didOpen 和同一个 applyEdit。

| Winc / PID | 操作与协议结果 | 判定与证据 |
| --- | --- | --- |
| 0.3.601 / 9412 | 两文件初始版本均为 1。go.sum 首行插入空行后执行双文件操作，命令 12 返回 -32602，未发编辑。撤销后 go.sum 版本 3，命令 17 以 1/3 发送，两个版本变成 2/4，applied 为 true | 通过。[协议](evidence/p4a/guard.json)、[未保存](evidence/p4a/guard-dirty.jpg)、[拒绝](evidence/p4a/guard-blocked.jpg)、[恢复后追加](evidence/p4a/guard-sum.jpg) |
| 0.3.601 / 56520 | 先开 go.sum。发送 1/1 后在 go.sum 首行插入空行，版本升至 2。applied 为 false，命令返回 -32803，go.mod 未改 | 通过。[协议](evidence/p4a/raceSum.json)、[界面](evidence/p4a/raceSum.jpg) |
| 0.3.601 / 19220 | 发送 1/1 后在 go.mod 末尾插入空行，版本升至 2。applied 为 false，命令返回 -32803，go.sum 未改 | 通过。[协议](evidence/p4a/raceMod.json)、[界面](evidence/p4a/raceMod.jpg) |
| 0.3.601 / 25024 | 发送后关闭 go.sum，保持关闭。Winc 取消命令 7，applied 为 false，命令返回 -32800 | 本次没有应用编辑。[协议](evidence/p4a/raceReopen.json)、[界面](evidence/p4a/reopen-origin.jpg) |
| 0.3.601 / 49212 | 发送 1/1 后关闭 go.sum，在临时磁盘副本开头加一个 LF，再打开时仍为版本 1。Winc 修改 go.mod 并把新行插在两条旧记录之间，applied 为 true | **失败**。[协议](evidence/p4a/raceCycle.json)、[前](evidence/p4a/cycle-before.jpg)、[后](evidence/p4a/cycle-after.jpg) |
| 0.3.798 / 48432 | 发送 1/3 后重开 go.sum，在编辑器中产生内容不同的版本 3。Winc 修改两个缓冲区，applied 为 true，初版探针误报成功 | **失败**。[协议](evidence/p4a/raceCycle798.json)、[前](evidence/p4a/cycle798-before.jpg)、[后](evidence/p4a/cycle798-after.jpg) |
| 0.3.798 / 7384 | 审查修正后重复上一组。服务器报告 -32803，Winc 仍先修改两个缓冲区 | **失败**。[最终协议](evidence/p4a/raceReviewed.json)、[前](evidence/p4a/reviewed-before.jpg)、[后](evidence/p4a/reviewed-after.jpg) |

## 关键反例与复现方法

1. 使用独立便携配置，插件精确注册 go.mod、go.sum 到 `go-mod-deps`，仅允许启动 gomod-lsp。每轮复制 `testdata/p0` 的两个文件到新的临时模块目录。将 `GOMOD_LSP_P0_DIR` 设为该目录的绝对路径，`GOMOD_LSP_AUTO_CHECK=false`，`GOPROXY=off`，`GOWORK=off`，`GOENV=off`，`GOTOOLCHAIN=local`。
2. 用测试传输层延迟投递服务器已经生成的 `workspace/applyEdit`，同时继续接收客户端消息。打开 go.sum 和 go.mod。在 go.sum 首行按 Enter 后撤销，确认内容与磁盘一致且版本为 3。
3. 在 go.mod 第 6 行选择“P0 测试：修改样例 go.mod 和 go.sum”。最终复测中命令 13 触发请求 1。目标是 go.mod 版本 1 的版本号和 go.sum 版本 3 的末尾，后者为从零计数的 `(2,0)`。
4. 在请求到达 Winc 前关闭 go.sum，重新打开，版本从 1 重新开始。在首行连续插入两个换行，观察到版本 2、3，保留未保存状态。此时末尾已移至 `(4,0)`。全程无需修改磁盘。
5. 预期 Winc 拒绝整组请求。实际 go.mod 变成 v0.42.0，go.sum 在两条旧记录**之前**插入两条新记录。两个 didChange 分别报告版本 2、4。Winc 回复 `applied:true` 后，服务器向命令 13 返回 `-32803 document closed during edit; check both buffers`。取消消息指向其他请求，没有取消命令 13。

![最终复测中，新校验和位于旧记录之前](evidence/p4a/reviewed-after.jpg)

### 实验边界

- 0.3.601 为本机程序的独立副本，程序 SHA-256 为 `73757942B89AF7804E5642C2B9307DDCD7B87BA6B666CDEC701C92148D6015C6`。0.3.798 使用 Windows x64 便携包，ZIP SHA-256 为 `1CA4EFBBB4508044AE22F017FDEBEFEC851CD6193CC0AAB224D3D508AD676E90`。
- 测试用 `go build -overlay <overlay.json> -o <临时目录>/bin/gomod-lsp.exe ./cmd/gomod-lsp` 在入口通过 `io.TeeReader` 和 `io.MultiWriter` 捕获 stdio。并发实验把探针等待上限从 10 秒延长到 60 秒。普通拒绝组延迟输出 23 秒，关闭组 38 秒。三组重开实验使用顺序队列异步写 stdout，0.3.601 延迟 27 秒，0.3.798 延迟 29 秒。仅扩大请求发出到应用之间的时间窗口，未伪造版本、范围或回执，未修改 Winc。该实验验证冲突发生时的客户端行为，不能估算日常触发概率。仓库运行代码没有录制、延迟或延长超时。
- 七组 go.mod 磁盘 SHA-256 均为 `E922AFB8AE634CDA454E12DD4F7A6011307EFDB6FFFB346F1F4F779B1990F86A`。go.sum 初值为 `2136556C30A61C428A360CBB7ED3558C970D89555B7B285BE0E1FF426906B6CC`。仅 raceCycle 手动注入 LF 后为 `5C5248583A38F67D7D3C4AACB7A9F33D1185E8C5EA9E5FAB5BDE5800CD50EEB0`，其余六组保持初值。测试不保存缓冲区，真实项目文件未参与实验。

## 审查与回归

- go.sum 沿用本地普通文件与工作区边界检查。同步后直接返回，不解析依赖、不发查询、不提供悬停、提示或代码操作。保存文本不一致时使快照失效。插件不匹配普通 .go 或任意 .sum 文件。
- 双文件探针只匹配同模块、唯一且已同步的 go.sum，发送前逐字节核对磁盘与两份快照，拒绝缺失、未保存和过期状态。两个 TextDocumentEdit 取自对应快照，保留 CRLF。
- 审查发现仅检查 go.mod 的代次会让旧操作绑定到新打开的 go.sum。已加入 `sumGeneration` 校验。请求发出后任一目标关闭或重开，成功回执也按冲突报告，禁止自动重试。收到回执后再回滚可能覆盖新输入，未做自动回滚。前六组使用审查前探针，最后一组和回归测试覆盖修正。
- `TestPairProbe/reused_sum_version` 同时验证发送前旧操作被拒绝、发送后同版本重开且回执成功时报告冲突。它只证明服务端响应正确，客户端拒绝能力以上述实机结果为准。

| 命令 | 实际结果 |
| --- | --- |
| `WincP4.exe plugin check plugins/winc` | 0 错误，0.3.601 对 manifestVersion、type、license 报 3 条既有警告 |
| `go test -v -count=1 -run 'Test(ApplyEdit\|PairProbe\|SumSyncOnly\|SaveRefreshesWorkspace\|LocalModules)$' ./internal/lsp ./internal/document` | 通过，分别 2.407s、1.075s |
| `gofmt -l internal` | 无输出 |
| `go test -count=1 ./...` | 5 个有测试的包通过，internal/lsp 7.586s |
| `go vet ./...` | 退出码 0 |
| `go test -race -count=1 ./...` | 5 个有测试的包通过，internal/lsp 14.577s，无竞态报告 |

## 最小调整建议，待确认

在独立的本地 Winc 源码副本中，让同一 LSP 会话对同一 URI 的版本号跨关闭、重开保持递增，保留应用前对全部目标的版本检查。先复测上述正常、并发和重开路径，再对 go.mod 做对称重开实验。任一目标不匹配时应返回 `applied:false` 且两个缓冲区均无计划中的修改。修复版通过也不能推定旧版本安全，启用前还需能识别已验证客户端。未经确认不修改 Winc，现阶段继续使用手动 CLI。
