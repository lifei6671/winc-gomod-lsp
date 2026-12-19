# P2 版本查询与缓存验收

2026-12-18，服务器 `0.1.0-p2`，Windows amd64 Go 1.27.5，WSL2 Ubuntu-22.04 amd64 Go CLI 1.27.0。**P2 通过。** 真实查询在后台执行，原始模块文件的存在性和 SHA-256 保持不变。P2 通过悬停和手动刷新提供只读结果，真实更新的内联编辑留给 P3。

## 实测修正

在临时模块和隔离的 GOMODCACHE 中以固定文件代理实测。下列调用都使用临时 -modfile、GOWORK=off 和 GOTOOLCHAIN=local。

| 观察 | 处理 |
| --- | --- |
| `go list -m -u -json -mod=readonly … all` 缺少必要校验和时退出 1 | 返回 SUM_REQUIRED。禁止切换为可写模式修补项目。纯本地替换无 go.sum 可以成功，查询后仍无 go.sum。 |
| 当前版本已有缓存，GOPROXY=off 或代理没有版本记录时可能正常退出但省略 Update | 对待确认的直接依赖补充批量 `go list -m -versions -json -mod=readonly`。离线复测为失败，界面不会显示已是最新。 |
| 给 all 加 -versions 会请求主模块 example.com/test 的版本列表 | 补充请求仅传经校验的依赖路径。主模块不会加入该批次。测试代理对主模块请求设有断言。 |
| 最新标签 v1.3.0 在自身 go.mod 中撤回了自己以及 v1.0.0 | Go 返回 Update v1.2.0 和当前版本的撤回原因。仅接受 Go 提供且通过策略校验的 Update。 |

## 自动化测试

[测试代理](../internal/testproxy/proxy.go)只监听本机随机端口，读取[固定元数据](../testdata/proxy/)。测试单独设置 GOMODCACHE、GOENV=off、GOVCS=*:off、GONOPROXY=none，无 direct 回退。仅测试进程为虚构模块设置 GOSUMDB=off。实际服务器继承用户代理、私有模块、校验与认证设置，固定独立工作区和本机工具链。

| 范围 | 结果 |
| --- | --- |
| CLI 隔离 | `TestRealGo` 通过。中文和空格目录、相对 replace、错误 go.work、冲突 vendor、GOFLAGS=-mod=vendor 同时存在。选出 v1.2.0，工作区文件和 vendor 未参与求解。 |
| 故障与清理 | `TestRealFailures`、`TestRealTimeout`、`TestNoSumLocalReplacement`、`TestDecode` 通过。覆盖 Go 不存在、工具链过旧、缺校验和、非普通文件、并发改动、真实代理挂起 2 秒、连续 JSON、截断、重复对象和错误对象。检查临时文件无残留。 |
| 版本语义 | `TestPolicy` 覆盖声明与 MVS 选中值不同、拒绝降级、v1.10 与 v1.9、跨主版本、预发布、伪版本、+incompatible、撤回、废弃、排除、替换及间接依赖。MVS 差异和废弃使用受控结构输入。 |
| 缓存 | `TestCacheRetryAndIsolation` 使用可控时钟验证 30 分钟 TTL、手动刷新、退避至 300 秒、失败保留历史候选、恢复、跨目录隔离、GOENV 和私有配置变化、校验和缺失与空文件区别、128 条上限。 |
| 调度 | `TestSharedCancellation`、`TestConcurrencyAndLastCancellation`、`TestDeadlineAndConcurrentEdit` 验证共享任务、单消费者退出、最后消费者取消、10 个任务最多同时运行 2 个、超时和查询中 go.sum 变化。 |
| 协议 | `TestAsyncCheckAndSave` 在代理主动阻塞时仍收到悬停和内联响应。未保存文本未触发请求，保存后自动重查。另测禁用自动检查、手动刷新、旧命令失效、失败脱敏、过期状态、关闭 9 个模块并退出第 10 个，目录只剩原文件。 |

Windows 运行命令如下。依赖已缓存在本机，使用真实代理的测试用例在各自测试进程中覆盖 GOPROXY。

```powershell
$env:GOPROXY = 'off'
gofmt -l cmd internal
go mod verify
go test -count=1 -cover ./...
go vet ./...
go test -race -count=1 ./...
go build -o dist/p2/gomod-lsp.exe ./cmd/gomod-lsp
.\dist\p2\gomod-lsp.exe --version
```

gofmt 无输出，模块校验、vet、race 全部通过。覆盖率为 gocli 81.5%、update 92.6%、lsp 88.0%、document 96.3%、modfile 93.2%。命令入口和测试辅助包没有独立包内测试。Windows 跳过需要符号链接权限的用例，目录联接用例通过。

设置 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`，在 Windows 用 `go test -c -o <临时目录>/ ./internal/...` 生成 Linux 测试程序。WSL2 中以各包目录为 cwd、PATH 含 /usr/local/go/bin 执行五个测试程序，全部通过。Linux 跳过 Windows 联接测试，符号链接用例通过。gocli 和 lsp 调用的是 WSL 本机 Go。

## 独立进程证据

[最终运行日志](evidence/p2/stdio.log)来自 Windows 可执行文件 `--stdio` 和独立 Python LSP 客户端。测试在临时副本使用本机 HTTP 代理，开启 GOMOD_LSP_TRACE。初始化后打开模块，先返回 HTTP 503，随后恢复固定响应，不发送编辑或刷新指令，等待自动重试。

- 首次显示 PROXY_ERROR，没有可执行编辑。30.070 秒后发起重试，选出 v1.2.0 并标明当前版本已撤回。
- 原文保存命中缓存，代理请求次数不变。等待超过一秒后调用 `gomod.refresh`，代理收到新请求。请求路径均属于夹具依赖。stderr 未包含测试秘密和模块路径。
- 热缓存下 100 次 inlayHint 往返 P95 为 0.944 ms。P2 对真实依赖返回空提示，本数字仅测协议响应。P3 需对真实候选重新测量。
- shutdown/exit 返回 0，stdout 只有协议帧。模块目录无遗留临时文件。原文件前后 SHA-256 如下。

```text
go.mod  55a20ce030372324a01c86a7819039aad3d54c6898d4d636aaa88edeee0bbfd5
go.sum  7feacba629bdc3a07faf80595db05db63657ef6a741339976d5901e82d0222a3
```

## 代码审查与边界

- 复用 [golang/mod](https://github.com/golang/mod) 的版本和路径规则、标准库 os.Root、os/exec 和 context。评估了 [x/sync/singleflight](https://github.com/golang/sync/tree/master/singleflight) 与 [golang-lru](https://github.com/hashicorp/golang-lru)。前者没有最后一个消费者退出时取消的语义，后者不能直接管理检查和退避。使用受锁保护的在途表及 128 项缓存，无新增依赖。
- 查询前复核工作区边界，临时文件独占创建，权限 0600，关闭后按文件身份清理。查询后复核原文件和环境摘要，生成结果时核对文档实例。非零退出和不完整输出均不发布部分候选。
- 审查中修正了输出缓冲可能绕过限制的问题。stdout 上限 32 MiB，stderr 最多保留 32 KiB 用于错误分类。清理、解析、权限等非网络错误不会无限重试。
- 手动刷新初测发现旧结果仍带有“可更新至”字样。已将刷新中、失败和过期结果改为“上次候选”，增加 `TestStaleCandidateStatus` 并复测代理请求数。
- 尚未在 macOS 或 Winc 图形界面验证 P2。未实测公网、私有认证或直接 VCS 拉取的孙进程终止。缓存不监视其他目录中本地替换模块的内容变化，修改后可手动刷新。工作区检查只代表独立模块。P0 V05 仍限制完整升级。
