# P5 跨平台构建与分发验证

2026-12-19，服务器与插件均为 0.1.0，本地预览。六个服务器 ZIP 和独立插件 ZIP 已构建并校验。Windows amd64 和 WSL2 Linux amd64 通过本地回归。**三平台实机验收尚未齐全。** 本次没有创建 tag、推送、运行托管 CI 或发布 Release。

## 覆盖范围

| 服务器目标 | 归档与测试 | Winc 实测 | 完整升级 |
| --- | --- | --- | --- |
| windows/amd64 | Go 1.27.5，全量 test、vet、race 和解压运行通过 | 0.3.601 CLI，官方 0.3.798 和本地修复版 GUI 对照 | 只对已验收的修复版开放 |
| windows/arm64 | PE Aarch64 和 6 个测试程序交叉编译通过 | 未运行 | 禁用 |
| darwin/amd64 | Mach-O x86_64 和 6 个测试程序交叉编译通过 | 未运行 | 禁用 |
| darwin/arm64 | Mach-O arm64 和 6 个测试程序交叉编译通过 | 未运行 | 禁用 |
| linux/amd64 | WSL2 Ubuntu 22.04，Go 1.27.0、GCC 11.4，全量 test、vet、race 通过。另运行 Go 1.27.5 归档 | 未运行 Linux GUI | 禁用 |
| linux/arm64 | QEMU 6.2.0 模拟，归档运行通过，测试受限，见下文 | 未运行原生硬件或 GUI | 禁用 |

## 复现与证据

1. 仓库根目录使用 Go 1.27.5，`GOWORK=off`，先执行 `go mod download` 和 `go mod verify`。本地 Linux 在独立副本里从 Windows Go 模块缓存的 file 代理获取 go.sum 对应的依赖。后续设置 `GOPROXY=off`。查询和升级测试通过 `internal/testproxy` 提供固定本地模块，不依赖公网版本。
2. `gofmt -l cmd internal scripts` 无输出。`go test -count=1 ./...`、`go vet ./...`、`go test -race -count=1 ./...` 均退出 0。见 [Windows 日志](evidence/p5/windows.log)和 [Linux 日志](evidence/p5/linux.log)。补上拒绝错误 tag 和覆盖输出的测试后，两端另跑 `go vet ./scripts/dist` 及该包普通和 race 测试，均通过。`actionlint .github/workflows/ci.yml` 使用 v1.7.9 通过。
3. `go run ./scripts/dist` 从根目录生成预览，需要新目录，可指定 `-out`。在 Windows 使用 `Get-FileHash -Algorithm SHA256`，Linux 使用 `sha256sum -c SHA256SUMS`，全部 7 项匹配[校验清单](evidence/p5/SHA256SUMS)。ZIP CRC、文件列表、版本、执行位及 [PE、Mach-O、ELF 架构](evidence/p5/archives.log)均核对通过。更新 INSTALL.md 和统一 LICENSE 换行后重打包，逐文件比较确认六个可执行文件和 plugin.json 与实测版本一致。最终插件 ZIP 仅许可证换行有变化，三个客户端均重新 check、pack 并核对解压内容。
4. `go test -v -count=1 ./scripts/dist` 在中文及空格路径解压原生包，执行 `--version`，通过 `--stdio` 验证 initialize、内联、悬停能力、命令列表、shutdown、exit 及 stdout 无额外输出。模拟 0.3.601、0.3.798、0.3.798-p4.1、未知更高版本和分别缺少两项编辑能力的客户端。实际 Windows 仅修复版且两项能力齐全时返回升级命令，Linux 全部拒绝。`TestVerifiedClient` 覆盖六目标、非 Winc、空版本和未验证后缀。
5. 在临时 GOBIN 中 `go install ./cmd/gomod-lsp`，Windows 和 Linux 均能执行并显示 0.1.0。在 WSL2 另将当前服务器源码、go.mod、go.sum 和 LICENSE 按模块路径打入本地 file 代理的 v0.1.0 ZIP，配套 .mod、.info 和 list。空模块缓存、GOVCS=*:off、仅本次模拟关闭校验服务，依赖也取自本机缓存。`go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.0` 成功，`go version -m` 确认主模块版本。公网安装和真实 tag 仍待发布后验证。
6. Windows 设置对应 GOOS、GOARCH 与 CGO_ENABLED=0，`go test -c -o <各目标新目录> ./...` 为另三个未运行目标分别生成六个测试程序。Linux 用 BusyBox unzip 解压两个 Linux ZIP，amd64 直接启动，arm64 用 `qemu-aarch64-static` 启动。分别走 stdio 打开 alpha 的 go.sum 和 go.mod，从本地代理查得 v1.2.0，编辑保留引号。模拟上报修复版仍只有重新检查，原文件逐字节不变，进程退出码 0。

### Linux arm64 模拟限制

`GOARCH=arm64 CGO_ENABLED=0 go test -exec qemu-aarch64-static -count=1 ./internal/...` 在默认配置下的 LSP 测试出现 SIGBUS（sync.Pool），改成 cortex-a53 后出现 SIGSEGV（runtime.memmove）。未确定根因。移除 CPU 覆盖，仅在模拟测试进程设置 `GOMAXPROCS=2 GODEBUG=asyncpreemptoff=1` 后，分别对 `./internal/...` 和 `./scripts/dist` 执行上述命令[通过](evidence/p5/arm64-limited.log)。Go CLI 为宿主 amd64。未将这些设置放入程序、用户配置或 CI。默认模拟配置的归档握手与查询通过，原生 arm64 仍待验证。

## Windows 真实 Winc

- 使用解压后的插件目录运行 `winc plugin check <目录>` 和 `winc plugin pack <目录> -o <新文件.zip>`。三个客户端均退出 0，重打包的四个文件内容与原插件相同。0.3.601 报 0 错误 3 警告，忽略 manifestVersion、type、license，保留 Registry 必需字段。两份 0.3.798 均为 0 错误 0 警告。
- 复用 P4 独立便携配置，先核对 plugin.json 与已批准的清单 SHA-256 一致，备份测试插件，将插件 ZIP 解压到该便携插件目录。没有新增权限，没有修改个人安装。未走首次安装的 ZIP 选择框。服务器从 `中文 验收` 下的解压目录通过进程 PATH 启动。Go 使用本地 file 代理与独立模块缓存，打开 `P5 中文` 内 alpha 样例副本的两个文件。
- 官方 0.3.798（程序 SHA-256 前 12 位 `2F2AAA9EFB09`，PID 32876 → 40120）显示[内联与悬停](evidence/p5/stock-hint.jpg)，直接依赖行 Alt+Enter [只有重新检查](evidence/p5/stock-actions.jpg)。独立修复版（`9579AD28AB3B`，PID 14348 → 38576）相同行出现[完整升级和重新检查](evidence/p5/fixed-actions.jpg)。两者 CLI 都显示 0.3.798，区分依据是 LSP clientInfo。完整事务执行、拒绝和撤销见 [P4](p4-validation.md)，本轮仅对照操作入口。
- 两次关闭后均确认子进程已退出，样例仅余原文件。go.mod SHA-256 为 `5187c7b76c2b3e73a85c1191776f342ee32b91a76ed67c76f27e0e780d531c8f`，go.sum 为 `39dd3ef51da1ff97677ce22456e9466fea5ade1add82a4d6e19a0a963e771299`，与仓库样例一致。

## 审查与分发限制

- P4 只判断 Windows，交叉构建可能放行 arm64。现只接受 windows/amd64 的服务器目标、精确的 Winc 0.3.798-p4.1 标识以及 applyEdit 和 documentChanges。标识不承担认证，不能据此判断物理 CPU 或仿真环境。命令执行还要通过 [P4 事务校验](p4-validation.md)。
- Linux 首轮 TestIsolatedGet 已确认两份原文件哈希不变，但清理只读缓存时报 permission denied。仅测试代理使用 `GOFLAGS=-modcacherw`，普通用户复测通过。
- 使用标准库和已有 x/mod，不新增模块。插件只允许当前四个文件、现有进程权限、语言关联及启动参数，不接受未审查的新资源路径。服务器包含 VERSION、安装和变更说明、项目及第三方许可证。归档不含 Winc 或本地补丁。真实构建校验 Go build info 中的命令路径、系统、架构及 CGO_ENABLED=0。
- [工作流](../.github/workflows/ci.yml) 固定三项 Action 的完整提交、Go 1.27.5、只读 contents。三个测试任务通过后才打包。普通构建仅验证。仅推送匹配当前版本的正式 tag 时保留候选制品供审核。实测 `-tag v0.1.0-rc.1`、脏工作区 `-tag v0.1.0` 和已有输出目录均退出 1。未创建测试 tag，未验证托管成功路径。正式发布前需更新预览说明、核对实机范围并另获授权。预览未做系统发行签名或公证。

## 最少实机补验

1. 在待测系统按 [INSTALL.md](../INSTALL.md) 校验、解压对应 ZIP，在新 Winc 测试配置通过「添加插件」选择插件 ZIP，仅批准启动 gomod-lsp。记录系统和架构、Winc 版本、`gomod-lsp --version` 与 `go version`。macOS 另核对常用 GUI 启动方式是否能找到两个程序。
2. 复制 testdata/modules/p3/alpha 到可写临时目录。只给测试进程设置 GOPROXY 为仓库 testdata/proxy 的绝对 file URI、GONOPROXY=none、GONOSUMDB=example.com、GOVCS=*:off 和空的独立 GOMODCACHE。打开两文件，核对悬停与 ↑ v1.2.0，双击后撤销，确认 Alt+Enter 只有重新检查。关闭后核对两文件未被自动改写，反馈结果或错误截图。

上述补验不自动开放完整升级。任何新客户端仍须单独完成 V05 和事务冲突验收。
