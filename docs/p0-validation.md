# P0 实机验证记录

2026-12-18，Windows amd64，系统构建 26200。[Winc 0.3.601 正式版](https://github.com/DEEIX-AI/Winc/releases/tag/v0.3.601)，Go 1.27.5，gopls v0.24.0，插件 0.1.0，服务器 0.1.0-p0。

**P0 固定样例通过核心验证。V05 未通过，完整自动升级暂缓。** 本轮未验证真实模块查询、其他 Winc 版本、macOS 或 Linux。

## 实机结果

使用已安装 Winc 的同哈希可执行文件副本，单独的便携 data 目录、进程 PATH 和 [样例](../testdata/p0/) 副本。设置 GOPROXY=off、GOTOOLCHAIN=local。首次配置只给 Go 配置 gopls，插件实例没有手工关联 .mod 或指定 gomod-lsp。验证完成已撤销样例编辑，退出便携实例，确认其语言服务器进程退出。原窗口和个人配置保留。

| 编号 | 判定 | 证据与边界 |
| --- | --- | --- |
| V01 | 通过本地目录方式 | 将完整插件目录复制到便携版 data/plugins/lifei6671.go-mod-lsp，客户端[发现插件](evidence/p0/plugin.jpg)。用户批准单项进程权限后[已开启](evidence/p0/enabled.jpg)。ZIP 已打包验目录，未另做 ZIP 安装。 |
| V02 | 通过已测范围 | [go.mod 使用 Go Module](evidence/p0/registered.jpg)，[相同内容的 other.mod 为 Plain Text](evidence/p0/other.jpg)，[main.go 使用 Go 和 gopls.exe](evidence/p0/plugin-go.jpg)，[go.sum 为 Plain Text](evidence/p0/plugin-sum.jpg)。Winc PID 58512 同时持有 gomod-lsp.exe PID 51192 和 gopls.exe PID 44164。原环境无额外 Go 插件，未验证第三方工具栏。 |
| V03 | 通过 | [插件实例的服务器日志](evidence/p0/plugin-log.jpg) 第 1–6 行依次显示 UTF-32、didOpen、零个提示、刷新确认和一个提示。[悬停卡片](evidence/p0/plugin-hover.jpg) 显示版本和操作边界。仅返回 tooltip 时未稳定出现，补充 hoverProvider 和版本位置悬停后复测可见。 |
| V04 | 通过已测范围 | [双击后](evidence/p0/plugin-edit.jpg) 文档变脏。读取测试副本的 Winc 未保存备份，去掉元数据行后与只替换版本的预期全文逐字符相等。[撤销](evidence/p0/plugin-undo.jpg)后[刷新恢复](evidence/p0/plugin-restored.jpg)。换行时[旧提示短暂随文字移动](evidence/p0/split.jpg)，刷新后[双击旧位置仅选中注释](evidence/p0/stale.jpg)。[关闭标签](evidence/p0/close.jpg) 后打开相同内容的 other.mod 未继承提示。未对单帧内的竞态做穷举。 |
| V05 | **未通过安全门槛** | [代码操作](evidence/p0/plugin-actions.jpg) 发起命令，Winc [打开原本未打开的 go.sum 并将两文件标脏](evidence/p0/plugin-pair.jpg)，[实际增加两行](evidence/p0/plugin-sum.jpg)，[第 9–11 行确认 applied](evidence/p0/plugin-log.jpg)。两份缓冲区须分别撤销。未保存冲突见下。 |
| V06 | 部分通过 | 未启用时无服务器，启用后从进程 PATH 找到 gomod-lsp --stdio。移除该 PATH 目录后 [requires 给出安装提示](evidence/p0/missing.jpg)。让测试进程先找到临时空 exe 后[显示错误 193、查看日志和重启入口](evidence/p0/invalid.jpg)。未单独模拟用户主动拒绝权限。 |
| V07 | 通过 Windows | 截图来自已发布客户端的实际运行，版本以 winc.exe --version 核对。0.3.601 为清单暂定下限，没有推断更早版本的兼容性。 |

### 双文件风险复现与处理

另用一份隔离 Winc 做对照。该实例临时将 mod 扩展名映射到 TOML，并通过一个透传 stdio、复制 stderr 的本地测试进程启动同一服务器。此配置仅用于记录冲突，插件实例的语言注册证据见上表。

1. 在一次性样例中请求双文件编辑，go.mod 带真实版本，go.sum 的版本为 null。首次成功后只在 go.mod 中撤销，[保留 go.sum 未保存](evidence/p0/dirty.jpg)。
2. 在加单次限制前再次发起同一操作。两次客户端均[确认应用](evidence/p0/winc-stdio.log)，但 [go.sum 中新增的两行重复出现](evidence/p0/conflict.jpg)。此时磁盘文本没有变化。磁盘哈希和 applied=true 无法证明缓冲区没有冲突。
3. 当前仅可通过启动前将 GOMOD_LSP_P0_DIR 设置为全新样例副本的绝对目录启用双文件实验。仅在样例中手动选择，不要对有未保存修改的文件使用。服务器检查两个文件存在、为普通文件、内容符合预期，单会话最多发出一次双文件请求，不创建缺失文件。该限制只能避免同一会话重复发出，无法检测首次执行前其他缓冲区的未保存修改。
4. 未获得可靠的 go.sum 缓冲区保护前，真实升级保留手动 Go CLI 路径。缺失文件、过期命令、并发请求、客户端拒绝、部分失败与取消覆盖在协议测试中，未将其算作全部实机通过。取消已发出的请求无法保证编辑器回滚。

实测样例文件的 SHA-256 在打开、双击未保存、双文件编辑未保存和退出后均保持初值。此处为 LF 样例，检出方式改变换行符会改变哈希。

```text
go.mod  E922AFB8AE634CDA454E12DD4F7A6011307EFDB6FFFB346F1F4F779B1990F86A
go.sum  2136556C30A61C428A360CBB7ED3558C970D89555B7B285BE0E1FF426906B6CC
```

## 复现与工程验证

按[根目录说明](../README.md)启动。需要追踪时，在启动 Winc 前为当前终端设置 `$env:GOMOD_LSP_TRACE = '1'`，从状态栏的服务器菜单查看日志。若要验证双文件操作，再设置 `$env:GOMOD_LSP_P0_DIR = $demo`。提示出现后把光标移到依赖行，点行号左侧灯泡。双文件操作只模拟已知样例编辑，不运行 go get。结束时分别撤销，勿保存实验结果。

| 命令 | 结果 |
| --- | --- |
| `go build -o <临时目录>/bin/gomod-lsp.exe ./cmd/gomod-lsp` 和 `gomod-lsp --version` | 成功，输出 gomod-lsp 0.1.0-p0 go1.27.5 windows/amd64 |
| `go test -count=1 -v ./...` | 4 组通过，internal/lsp 2.948s |
| `go vet ./...` | 退出 0 |
| `go test -race -count=1 ./...` | 通过，internal/lsp 4.214s，无竞态报告 |
| `go mod verify` 和 `gofmt -l cmd internal testdata/p0/main.go` | 依赖校验通过，无格式差异 |
| `winc.exe plugin check plugins/winc` 和 `winc.exe plugin pack plugins/winc -o dist/p0/lifei6671.go-mod-lsp-0.1.0.zip` | 0 错误、3 警告，ZIP 含清单、两份 README 和 LICENSE。0.3.601 忽略 manifestVersion、type 和 license，三项均为 [Registry 必填字段](https://github.com/DEEIX-AI/winc-registry/blob/main/schemas/plugin.schema.json)，予以保留。 |

依赖下载后设置 GOPROXY=off 运行自动测试。首轮失败源于测试把注释构造成了「indirect注释」，按 x/mod 语义改为独立的「// indirect」后通过。测试通过 net.Pipe 驱动真实帧收发，覆盖刷新前后、UTF-16/32、CRLF、范围、关闭重开、版本回退、仅限样例、命令白名单、冲突、单次限制、取消及畸形帧。没有版本查询，不需要代理数据；P2 再提供固定代理。

## 选型与审查

- 比较 [sourcegraph/jsonrpc2](https://github.com/sourcegraph/jsonrpc2) 和 [GLSP](https://github.com/tliron/glsp)。P0 采用前者 v0.2.1（MIT），复用双向请求、ID 关联、串行输出与 LSP 写帧。仅补入有界读取，限制消息体 8 MiB，避免为少量方法引入完整框架。当前同步响应依赖客户端持续读取 stdout，未验证异常客户端停止读取时的背压。Context7 未命中该库，接口用锁定版本源码和运行结果核对。
- [golang.org/x/mod](https://github.com/golang/mod) v0.42.0 要求 Go 1.26。用 modfile.Parse 和语法位置定位固定 token。P0 不比较或推测版本，P2 按方案用 semver 和官方 CLI。
- 审查中补了跨关闭重开的 generation 校验、双文件单次限制和并发操作测试。样例服务器没有写模块文件、启动 Go 或访问网络的路径。插件包和服务器分别交付，未发布。
