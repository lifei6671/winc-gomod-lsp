# P1 模块解析、快照与位置映射验收

2026-12-18，服务器 `0.1.0-p1`，Go 1.27.5，x/mod v0.42.0。**P1 通过。** 版本范围可从编辑器原文精确还原，解析出错时服务器停止提供修改。验证覆盖 Windows amd64 独立进程及 Windows、WSL2 Linux amd64 包测试。未重测 Winc 图形界面或 macOS。

## 设计核对

沿用 [golang/mod](https://github.com/golang/mod/tree/v0.42.0/modfile) 的语法解析和 `module.CanonicalVersion`。[gopls 的映射器](https://github.com/golang/tools/tree/master/gopls/internal/protocol) 属于 internal 包，当前项目无法直接导入，且需兼容 Winc 协商的 UTF-32。评估 [go-language-server/uri](https://github.com/go-language-server/uri) 后保留标准库 `net/url`、`path/filepath` 和 `os.Root`，文件范围校验仍须结合工作区完成。没有新增 Go 依赖。

用临时模块执行 `go mod edit -json`，设置 `GOWORK=off`、`GOPROXY=off`。同时核对锁定版本 x/mod 的解析代码和测试输出。

| 输入 | 实测与处理 |
| --- | --- |
| `require "example.com/x" "v1.2"` | Go 输出 v1.2.0。解析结果分别保留原文范围、去引号的 v1.2 与规范版本 v1.2.0。 |
| `require "example.com/x"v1.2.3` | Go 接受相邻 token。通过 `strconv.QuotedPrefix` 确定带引号路径的结束位置。 |
| `v1.2.3+build.1` 与相同路径的多条声明 | Go 去掉普通构建元数据并保留重复声明。独立记录每条原始区间，避免按路径覆盖。 |
| UTF-8 BOM 位于文件开头 | Go 报 `unexpected input character`。索引保留 BOM，解析失败时不提供编辑。 |

## 验收矩阵

| 项目 | 判定与测试依据 |
| --- | --- |
| 文件与工作区 | 通过。`TestLocalModules`、`TestWorkspaceDiscovery` 覆盖多根、无根、中文、空格、转义盘符、百分号、非普通文件、错误 URI、最近的 go.work 和进程 GOWORK。Windows 目录联接与 Linux 符号链接越界分别实测。 |
| 文档快照 | 通过。`TestPositionRoundTrip` 和 `TestEmptyAndInvalidSnapshots` 核对版本、代次、原文摘要、空文件、EOF、Tab、BOM、汉字、非 BMP 字符、CR/LF/CRLF、UTF-16/32 双向转换、半开区间和非法边界。 |
| 模块与声明 | 通过。`TestMixedModule` 在 LF 和 CRLF 下逐条替换[混合样例](../testdata/modules/mixed/go.mod)中的 7 个版本，与预期全文逐字节比较。覆盖单行和分组、转义路径、间接依赖、重复注释、伪版本、预发布、/v2、+incompatible、Go、Toolchain、Replace、Exclude。另测转义版本、重复路径与坏文本。 |
| 失效和恢复 | 通过。`TestFullSyncIsolationAndRepair` 等协议测试用不同于磁盘的原文同时打开两个模块。增删行后重新定位，语法错误时提示、悬停和操作为空。后续有效全量变更恢复。乱序变更、关闭重开、保存、失效定时器和旧命令均有覆盖。 |
| 运行与文件安全 | 通过。[独立进程实录](evidence/p1/stdio.log)记录实际响应、stderr 和前后相同的 SHA-256。协议回归另测客户端拒绝、并发、取消和已修改的样例文件。 |

## 代码审查与修复

1. x/mod 改写引号和版本后，按规范版本长度倒推会截错。改为按语法行的原始 Span 找到路径末尾，再校验版本。任一条失败即丢弃本次解析结果。
2. `didSave` 不带版本号。保存文本冲突时停止提供修改，后续无文本保存也不能恢复旧提示。异常同步通知使旧编辑失效，JSON 解码前拒绝非法 UTF-8，避免替换字符改变字节偏移。
3. Windows 初测时 `filepath.EvalSymlinks` 未拦截指向工作区外的目录联接，独立进程意外返回一个提示。新增 `TestJunctionOutsideWorkspace` 先复现失败，改用 `os.OpenRoot` 和 `Root.Lstat` 后单测及同一进程场景均通过。工作区内经绝对符号链接访问的文件也可能被拒绝，可直接打开实际目录。
4. 旧代码操作通过文档版本和代次一起判定。双文件实验在生成和执行时核对快照范围，发出前复查当前目录和工作区，继续受 P0 显式样例开关和单次限制。

## 命令与证据

Windows PowerShell，依赖已在本机模块缓存中。P1 开始前 `go test -count=1 ./...` 通过。

```powershell
$env:GOPROXY = 'off'
gofmt -l cmd internal
go mod verify
go test -count=1 -cover ./...
go vet ./...
go test -race -count=1 ./...
go test ./internal/document -run '^$' -fuzz '^FuzzPositionRoundTrip$' -fuzztime=6s -parallel=3
go build -o dist/p1/gomod-lsp.exe ./cmd/gomod-lsp
.\dist\p1\gomod-lsp.exe --version
```

- gofmt 无输出，模块校验、vet、race 均通过。覆盖率为 document 96.3%、modfile 93.2%、lsp 90.5%。命令入口无包内测试，单独启动可执行文件验证。位置往返模糊测试通过，6 秒执行 266,847 次。
- Windows 创建符号链接缺少权限，跳过该用例，目录联接用例通过。另设 `GOOS=linux`、`GOARCH=amd64`、`CGO_ENABLED=0`，执行 `go test -c -o <临时目录>/ ./internal/...`。在 WSL2 Ubuntu-22.04 的对应包目录逐一运行 `document.test -test.v`、`modfile.test -test.v`、`lsp.test -test.v`，全部通过，含符号链接越界，跳过 Windows 专用联接测试。
- Windows 启动 `dist/p1/gomod-lsp.exe --stdio`，用独立 Python 客户端按 Content-Length 收发，设置 `GOMOD_LSP_TRACE=1`、`GOWORK=off`，禁用双文件实验。初始化协商 UTF-32，打开越界联接、混合模块和 CRLF 样例。混合模块日志为 `requires=7 sample=false`。样例第二行是 `require "golang.org/x/mod" "v0.41.0" // 版本 🧪 v0.41.0`。收到零基行 1、列 [27,36) 的带引号替换。追加未闭合的 `require (` 后提示和操作均为零，修好并在首行插入注释后范围移至行 2、列 [27,36)。shutdown/exit 返回 0，stdout 只有协议帧。完整哈希见[运行日志](evidence/p1/stdio.log)。

## 剩余边界

P1 只记录工作区候选，未加载 go.work、读取 `go env -w` 配置或求解 MVS。P2 将在可控本地代理下验证隔离查询、缓存和重试。当前只有 P0 固定样例提供候选。客户端已持有的内联编辑无法由服务器主动撤回，[Winc P0 实测](p0-validation.md)仍是界面兼容性依据。V05 的未保存 go.sum 冲突仍未解决，完整自动升级保持禁用。
