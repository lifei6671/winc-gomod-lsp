# 系统临时目录隔离验收

2026-12-19，Windows amd64。版本检查、更新日志下载和升级求解统一使用系统临时目录中的副本，客户端无需忽略任何项目文件。用户自行指定的 Go 缓存和代理设置保持不变。

## 复现与实现

在本地 HTTP 模块代理暂停应答时检查模块根目录。旧代码下 `TestCopiesOutsideModule` 失败，实测同时存在原始 go.mod、go.sum 和随机同名的 .mod、.sum 两个额外文件。新版在请求进行中只见两个原件，系统临时目录下有一对内容相同的副本。取消请求后副本目录消失。

先使用 Go 1.27.5 单独验证。以 testdata/modules/p3/alpha 为样例，追加以下内容，并在同级“本地 依赖”文件夹放置声明 example.com/local 的 go.mod。

```go
require example.com/local v1.0.0
replace example.com/local => "../本地 依赖"
```

在原模块目录下执行以下命令，`$mod` 指向模块外的绝对路径 copy.mod，旁边是 copy.sum。代理为仓库 testdata/proxy 的 file URI，禁用工作区和 VCS 回退。

```powershell
go list -m -mod=readonly "-modfile=$mod" -f '{{.Path}} {{.Dir}}' all
go list -m -mod=readonly "-modfile=$mod" -u example.com/lib
go mod download "-modfile=$mod" example.com/other@v0.2.0
go get "-modfile=$mod" example.com/lib@v1.2.0
```

Go 输出的 example.com/local 目录是原模块的同级“本地 依赖”。查询返回 v1.2.0，下载成功，求解副本保留相对 replace。没有改写路径或复制本地依赖。`internal/gocli/list.go` 的 withFiles 集中生成绝对路径，`get.go` 和 `changelog.go` 使用同一路径约定。

## 实机验证

使用两个独立便携版窗口，分别打开样例的两份副本。客户端运行前启动两个 .NET FileSystemWatcher，递归监测样例工程（包括本地替换模块）和独立测试进程的系统临时目录。将 TMP、TEMP、TMPDIR 指定为用户临时目录下独立的“系统临时目录”，缓存单独存放。记录工程全部和临时目录 gomod-lsp-* 范围内的创建、变更、删除、重命名及监测错误。GOMOD_LSP_CHECK_INDIRECT=true，使用本地文件代理，禁用 VCS 回退。通过父进程 ID 和绝对路径核对两个窗口加载的都是本次 ZIP 中的程序。

| 客户端 | 实测操作 | 临时目录记录 |
|---|---|---|
| 官方 0.3.798，32328 → 43152 | 打开双文件，显示两条波浪线。[悬停间接依赖](evidence/system-temp/hover.jpg)显示两行样例日志。直接依赖的[代码操作](evidence/system-temp/official.jpg)仅可重新检查，触发后提示恢复 | 自动查询、日志、手动查询共 3 组 |
| 本地修复版 0.3.798-p4.1，42420 → 8432 | 打开双文件，主动选择[完整升级](evidence/system-temp/upgrade.jpg)。[go.mod 缓冲区](evidence/system-temp/changed.jpg)从 v1.0.0 升至 v1.2.0，保留相对 replace。[go.sum 缓冲区](evidence/system-temp/sum.jpg)新增对应校验和。分别撤销，未保存 | 自动查询、升级求解共 2 组 |

[事件日志](evidence/system-temp/events.log)记录 5 个目录和 10 个副本创建、删除一一对应，工程事件 0，监测错误 0，关闭后两组进程均已退出。两份样例在操作前后 SHA-256 一致。

- go.mod `8693C9C025B94C92967BC006F03E7501C140C4FE30E32FB14539FFC73A756F0F`
- go.sum `39DD3EF51DA1FF97677CE22456E9466FEA5ADE1ADD82A4D6E19A0A963E771299`
- Windows amd64 程序 `0B7BDC73EFE4B37F783072563B365DACB57E6EB5672934A90ED0AC8610C7E883`

## 测试与审查

- [Windows Go 1.27.5](evidence/system-temp/windows.log) 和 [WSL2 Ubuntu 22.04 Go 1.27.0](evidence/system-temp/linux.log) 均为 amd64，依赖已缓存。GOPROXY=off、GOWORK=off、GOENV=off、GOTOOLCHAIN=local。`go mod verify`、`go test -count=1 ./...`、`go vet ./...`、`go test -race -count=1 ./...` 均通过。测试中显式启用本地代理。
- `TestCopiesOutsideModule` 验证检查中及取消后状态。`TestNoModuleFallback` 覆盖系统临时路径不存在、位于模块内和等于模块根目录。`TestTempCleanup` 覆盖求解失败、成功、日志读取和外部文件替换。`TestIsolatedGet` 增加带空格及中文的父级相对替换，保留原有 CRLF、校验和和安全断言。
- 审查三处 Go 调用，保留原 cwd、上下文、进程预算、查询前后校验和升级门槛。临时目录独立创建，副本排他写入。清理校验文件身份，不递归删除目录。替换导致清理失败时拒绝使用结果。强制终止服务可能在系统临时目录留有副本。
- `go run ./scripts/dist -out <独立暂存目录>` 构建六种服务器及插件，[7 份 SHA-256](evidence/system-temp/SHA256SUMS) 全部核对。首次直接在 dist/display 中构建，Windows 在重命名暂存目录时拒绝访问。改在系统临时目录构建后复制到 dist/display/system-temp 并核验。两版 Winc 对解压的插件执行 plugin check，均为 0 错误、0 警告。未进行 macOS 或 Linux 的 GUI 验收。
