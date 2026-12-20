# 插件与服务器 0.1.1 本地安装验收

以已发布的 0.1.0 为兼容基线。以下记录来自 0.1.1 发布前的本地验证。下方早期记录里的 0.2.x 是开发期间使用的临时编号，未对外发布。

## 2026-12-20 首装、命令迁移与回退复测

Windows amd64，官方 Winc 0.3.798，Go 1.27.5。重新创建两个便携环境，配置、用户目录、Go 模块缓存与日常环境分开。Go 安装时未指定 GOBIN 或 GOPATH。0.1.1 通过本地文件代理提供，未验证公网下载或市场在线更新。插件信任与项目授权由用户在 Winc 中操作。

### 全新安装

Fresh011 使用刚生成的 0.1.1 插件 ZIP。初始没有服务器，PATH 不含 Go 用户目录。在插件设置的「需要的程序」点击「安装」，核对 `go version -m` 为 v0.1.1。自动模式仍未找到，手动选中候选列表里的 `~\go\bin\gomod-lsp.exe`，为项目启用后，运行进程路径与所选文件一致，[直接依赖出现更新和分组详情](evidence/installation/migration-fresh.jpg)。

### 从市场版迁移

1. Market011 在官方列表安装 0.1.0。旧命令使用含中文和空格的绝对路径，参数为 `--stdio -check-indirect`，命令 `env` 包含自定义 `GOMODCACHE`，另将自动检查、更新日志和间接依赖检查设为 `false`。
2. **原命令无法在该版本可靠保存。** 即使启用插件后重启，Winc 仍报告无法识别 `lsp.commands.go-mod-deps`。通过「自定义命令…」保存还遇到「已在磁盘上更改」。因此没有验证原命令在 Winc 中跨重启直接沿用。两版程序单独通过 stdio 对照参数与环境的优先级。下面验证[手动迁移](../INSTALL.md#迁移旧命令和环境变量)。
3. 备份后把旧目录加到测试进程 PATH，把原命令的环境转入 `lsp.servers.gomod-lsp.env`。因命令行优先，将间接依赖设为 `true`。市场版启动 0.1.0，打开时无自动检查，手动检查后两条依赖均有更新，自定义缓存写入了间接依赖元数据。
4. 在隔离用户配置的 `plugins.dev` 登记本地 0.1.1 并启用。从 PATH 移除旧目录，插件选用旧程序绝对路径，三项偏好分别设为关闭自动检查、开启间接依赖、关闭日志。服务器环境只保留自定义缓存。验证新插件以 `--stdio` 启动原程序，手动检查仍有两条提示。
5. 在状态栏停止旧程序，定位「安装或升级 gomod-lsp 到 Go 目录」。确认期间 Go 目录已生成 v0.1.1，没有重复安装。原程序仍为 0.1.0，[此时插件查询仍返回 0.1.0](evidence/installation/migration-path.jpg)。在下拉列表改选新程序并重新授权。核对运行路径后手动检查，直接与间接依赖都显示更新，[悬停间接依赖名出现分组详情且无日志段落](evidence/installation/migration-upgraded.jpg)。

### 分别回退插件和服务器

退出测试实例，在隔离配置中撤销本次开发目录登记，恢复原服务器环境变量。保留 0.1.1 的路径偏好和文件，以验证市场版的实际选用规则。

| 市场版 0.1.0 的启动环境 | 实测结果 |
| --- | --- |
| PATH 无服务器 | [提示未找到](evidence/installation/rollback-no-path.jpg)，不会读取新版插件路径 |
| PATH 优先使用 Go 目录 | 启动 0.1.1，手动检查两条依赖均有更新 |
| PATH 优先使用旧程序目录 | 启动 0.1.0，保持手动检查、检查间接依赖和关闭日志，[版本号恢复纯文本详情](evidence/installation/rollback-market.jpg) |

回退后市场插件仍开启，`registry: true`，来源提交 `577fa2d`，四个文件逐一与 v0.1.0 标签一致。测试结束后日常服务器、插件清单、Winc 用户配置的 SHA-256 均与测试前相同。

### 本轮构建

最新本地预览在 `dist/0.1.1-migration`。插件 ZIP 与 Fresh011 实装包的 SHA-256 相同。六个服务器 ZIP 均逐项核对校验清单、安装指南、变更记录和离线截图。仅 Windows amd64 实机运行。下方旧记录中的产物目录仅对应当次验收。

## 2026-12-20 首轮实机验收

Windows amd64、官方 Winc 0.3.798、Go 1.27.5。两个便携副本从独立空配置开始，分别使用临时用户目录和模块缓存。通过界面开启模块，用户完成插件信任和项目授权。未设置 GOBIN 或 GOPATH。验收时 0.1.1 尚未发布，测试进程使用本地 Go 文件代理提供当前源码、依赖及样例模块，仅在测试进程中关闭外部校验服务。

### 全新安装

1. Fresh011 初始没有服务器，Go 的用户程序目录也不在 PATH。通过「选择 ZIP 压缩包」安装本地 0.1.1 插件。
2. 首次安装通知已消失。在「最近的提示」点击「未找到 gomod-lsp」直接执行安装命令，没有第二次确认。Go 在测试用户的 `go\bin` 生成 0.1.1，Winc [仍提示未找到程序](evidence/installation/fresh-path-warning.jpg)。
3. 在插件设置中[选择 Go 目录里的程序](evidence/installation/fresh-path-choice.jpg)，重开 `go.mod`，在状态栏请求启动并为项目启用服务器。进程路径与所选文件一致，出现[更新诊断和新版浮层](evidence/installation/fresh-0.1.1.jpg)。

### 从官方市场版 0.1.0 试用 0.1.1

1. Market011 从官方列表安装并启用[市场版 0.1.0](evidence/installation/market-0.1.0.jpg)。隔离用户的 `go\bin` 已在 PATH，内有已发布的 0.1.0 服务器。授权后可在版本号看到[纯文本详情](evidence/installation/market-hover-0.1.0.jpg)。
2. 将本地插件 ZIP 解压到独立目录，通过「加载开发插件」启用 [0.1.1](evidence/installation/market-dev-0.1.1.jpg)。未设置自定义命令。新版插件用 `--stdio` 启动旧服务器，依赖诊断正常，[插件查询返回 0.1.0](evidence/installation/market-before-upgrade.jpg)。
3. 通过状态栏停止旧进程，在命令面板定位「安装或升级 gomod-lsp 到 Go 目录」。确认期间同一路径的程序已更新，未重复执行。启动前[插件查询返回 0.1.1](evidence/installation/market-after-upgrade.jpg)，状态栏仍显示「未启动」。手动启动后确认新进程使用原路径，悬停依赖名显示[分组详情](evidence/installation/market-hover-0.1.1.jpg)。
4. 升级后市场来源仍为 `registry: true`，提交与 v0.1.0 标签一致（`577fa2d`）。原市场插件的四个文件逐一与标签比对一致。两套服务器的 Go 构建信息均为 v0.1.1，模块校验值相同。

### 配置和异常场景

- Fresh011 保留已安装的服务器，在进程 PATH 中去掉 Go 后重启。`module` 出现一条警告，右下角「查看问题」可见原因，[悬停依赖版本可见完整修复建议](evidence/installation/fresh-no-go.jpg)。恢复 Go 后警告消失。
- 插件将「检查间接依赖」设为关闭。Winc 的 `lsp.servers.gomod-lsp.env` 将 `GOMOD_LSP_CHECK_INDIRECT` 设为 `true` 时，[两条依赖都显示更新](evidence/installation/winc-env-override.jpg)。将同一变量改为只从进程环境继承后，[仅直接依赖显示更新](evidence/installation/plugin-env-override.jpg)。
- 0.1.0 和 0.1.1 的 stdio 测试覆盖单横线和双横线形式的 `check-indirect`、显式 `=false` 及环境变量。全量 Go 测试、竞态检测、静态检查和 Winc 清单检查通过。本轮插件及六个服务器 ZIP 位于 `dist/0.1.1-e2e`，已核对校验清单。

日常 Winc 配置、插件清单和服务器文件的 SHA-256 均未变化。未验证尚未上架的 0.1.1 市场更新、公开 Go 代理分发或其他平台桌面端。

## 早期 0.1.1 命令行和预设环境验收

在 Windows amd64、官方 Winc 0.3.798 和 Go 1.27.5 上测试。使用临时用户目录和独立模块缓存，文件代理提供本次服务器源码、依赖与样例模块。仅测试进程关闭外部校验服务。安装测试直接执行插件清单中的程序和参数。

| 场景 | 验证结果 |
| --- | --- |
| 首次安装 | 未设置 GOBIN 和 GOPATH，PATH 中没有服务器。Go 在测试用户的 `go\bin` 生成 0.1.1。目录不在 PATH 时，指定完整路径可以运行。 |
| 原地升级 | 在含中文与空格的 GOBIN 放入已发布的 0.1.0，执行清单安装命令后，同一路径变为 0.1.1，Go 构建信息中模块版本为 v0.1.1。 |
| PATH 中旧版优先 | 按程序名运行返回 0.1.0。独立 Winc 便携副本中，预先选中 Go 目录内的 0.1.1，命令面板运行「查看插件选用的 gomod-lsp 版本」返回 0.1.1，实际语言服务器进程路径一致。 |
| 旧版参数与环境 | 分别以插件的 `--stdio` 和旧版自定义命令 `--stdio --check-indirect` 启动。前者通过环境开启间接依赖，后者覆盖关闭的环境值，均显示两条更新诊断。 |
| 悬停 | 同一样例的 0.1.0 仅在版本号返回纯文本。0.1.1 在依赖名和版本号返回 Markdown。Winc 中[实测 v0 次版本浮层](evidence/installation/hover-0.1.1.jpg)保留更新类型与日志，未出现推测性警告。 |

该轮便携副本已解压本地插件 ZIP，预设模块、插件授权和服务器路径。全新安装和市场版升级见上方实机验收。

全量 Go 测试、竞态检测、`go vet ./...`、Winc 清单检查通过。`go run ./scripts/dist -out dist/0.1.1` 生成插件和六个服务器 ZIP，逐项复核 SHA-256。

## 早期本地试验记录（临时编号 0.2.2）

2026-12-19，Windows amd64，官方 Winc 0.3.798，Go 1.27.5。仅验证本地预览版，未发布或提交 PR。

### 首次安装

使用独立的 Winc 便携副本、空用户目录和空 Go 缓存。将插件 ZIP 解压到空的插件目录，核对四个文件，预先开启插件和语言服务器模块、插件进程权限。未设置 GOBIN 或 GOPATH，PATH 只含 Go 工具链和系统目录。

1. 打开样例项目的 go.mod，右上角出现[安装通知](evidence/installation/go-install-prompt.jpg)。点击「安装」，Go 在用户目录下的 `go\bin` 生成 gomod-lsp.exe，版本为 0.2.2。
2. 因为该目录未加入 PATH，Winc [提示执行完毕但未找到程序](evidence/installation/go-not-in-path.jpg)。在插件设置的[路径下拉列表](evidence/installation/go-bin-choice.jpg)中选择已发现的程序，无需重复安装。
3. 为测试项目启用服务器。进程从上述路径以 `--stdio` 启动，[仅直接依赖出现更新提示](evidence/installation/go-installed.jpg)。

### 升级旧版

另用独立 Winc 窗口验证，复用本机 Go 安装目录、PATH 和语言服务器设置。测试窗口启用新版插件，将旧预览版保存的间接依赖布尔偏好设为新版对应的「开启」。主窗口的插件启用状态和用户配置未改动。

- 未手填服务器路径。Winc 直接启动 Go 安装目录中已有的 0.1.0，直接和间接依赖均有更新提示。[查看升级前的浮层](evidence/installation/before-go-upgrade.jpg)
- 停止旧进程后，命令面板操作期间检测到其他输入。确认同一路径下程序已更新为 0.2.2，Go 构建信息与测试代理中的模块版本和校验和一致。点击「启动语言服务器」，检查进程路径与版本，[确认显示新版浮层](evidence/installation/after-go-upgrade.jpg)。
- 正常关闭测试窗口，从备份还原原有 0.1.0。复核程序版本、程序和日常 Winc 配置文件的 SHA-256，与测试前一致。
- 为独立验证点击过程，在含中文和空格的隔离 GOBIN 中放入同一份 0.1.0，并仅把该目录加入测试进程 PATH。通过状态栏停止旧服务器，在[命令面板](evidence/installation/go-upgrade-command.jpg)点击「安装或升级 gomod-lsp」。程序变为 0.2.2，手动启动后两条波浪线恢复。日常服务器仍为原始 0.1.0。

以上测试使用本地文件代理提供当前源码、依赖和样例模块，仅在测试进程里禁用外部校验服务和版本库回退。样例 go.mod 和 go.sum 哈希未变。没有测试市场安装、公共 Go 代理分发、系统 ZIP 文件选择框或其他平台的桌面客户端。

### 0.2.2 构建与检查

Go 全量测试、竞态检测、vet、模块校验、格式检查、Winc 清单检查与官方 Schema 校验通过。独立遍历 108 组设置，确认每组只选中一条语言服务器命令，只传 `--stdio`，未明确设置的环境变量保持继承。

执行 `go run ./scripts/dist -out dist/0.2.2`，核对插件和六个服务器压缩包的 SHA-256。最终插件 ZIP 与客户端实测包一致。解压 Windows amd64 程序运行 `--version` 返回 0.2.2。

| 文件 | SHA-256 |
| --- | --- |
| lifei6671.go-mod-lsp-0.2.2.zip | `74d17101394ad307c43e94e2962d5fb655aaee4980bcb3cb31bf142040a726d7` |
| gomod-lsp-v0.2.2-windows-amd64.zip | `61696727410f8b77023172b201cd65eb0fad3834fbfe4db0617fd90ce78b0776` |

## 0.2.0 历史记录（首次打开与处理进度）

以下两组记录仅适用于旧预览包，安装命令和 PATH 配置以当前 [README](../README.md) 为准。

使用两个全新的 Winc 便携副本，未导入个人配置。解压插件 ZIP 到各自的 `data/plugins/lifei6671.go-mod-lsp`，核对所有四个文件与源码一致。测试起点是插件已启用，预置插件和语言服务器模块开关以及本地测试插件的进程权限。未配置项目授权、全局自动启动或自定义服务器命令。

两个进程分别使用独立的空 GOBIN、GOPATH、GOMODCACHE 和 GOCACHE。PATH 含测试目录 `Go 工具` 和 Go 工具链，排除了个人服务器目录。为测试尚未发布的版本，将本地服务器源码、已缓存的依赖和样例模块放入仅监听本机的临时 Go 代理。只在隔离环境中关闭公网校验与版本库回退。代理对样例的版本列表和模块 ZIP 延迟 3.2 秒响应，以便观察进度。

| 操作 | 实测结果 |
| --- | --- |
| 打开样例项目的 `go.mod` | [右上角出现「安装」和「安装方法」](evidence/installation/first-open.jpg)，无需打开命令面板 |
| 点击「安装」 | 实际请求 v0.2.0 模块并完成 Go 编译。运行生成的程序加 `--version` 确认是 0.2.0。[左下角显示已找到，右下角仍显示未找到](evidence/installation/installed.jpg) |
| 安装后启动 | 第一轮通过[状态栏菜单](evidence/installation/start-server.jpg)启动。第二轮重开文件，Winc 询问是否为 alpha 启用服务器。点击「启用」后，进程从测试 GOBIN 启动 |
| 自动检查、第一行 Alt+Enter 手动重新检查 | [右下角显示正在处理](evidence/installation/processing.jpg)，随后恢复服务器名，[直接依赖显示波浪线](evidence/installation/checked.jpg) |
| 悬停版本号 | [读取日志时出现处理进度](evidence/installation/notes-progress.jpg)，版本信息先返回，下载结束后进度消失。样例文件哈希不变 |

首轮样例模块代理目录多嵌套了一层，修正后验证了手动检查和加载日志。第二轮使用最终插件包和全新缓存，从点击安装到自动检查、加载日志完整复测。没有使用定制 Winc。未验证公共代理分发、市场安装、本次 ZIP 选择对话框或其他平台 GUI。

协议回归覆盖不同任务的独立令牌、检查取消、关闭文档、创建进度时关闭、客户端拒绝、手动检查及慢速日志请求。使用 `go test -race -run Progress ./internal/lsp` 可单独复测。当时的 ZIP 由下方构建命令生成，六个服务器包和插件包均已核验，Windows amd64 归档内的程序可运行并报告 0.2.0。

| 文件 | SHA-256 |
| --- | --- |
| 最终插件 ZIP | `39919e3afc5d43bb7ebda27c04d3bb02adcb64701865b5a37f0f03a5c03cccd8` |
| 配套 Windows amd64 服务器 ZIP | `4834405ef78bce73d907e6382457d0b62bb812b4c9bb068aaba52e0bb619d61b` |

## 早期预览记录（配套服务器 0.1.0）

2026-12-19 在 Windows amd64、官方 Winc 0.3.798、Go 1.27.5 上验证。插件配套已发布的服务器 v0.1.0。此次只生成本地预览包，未发布，也未更改市场索引。

### 全新环境

复制官方客户端并将副本命名为 `WincGoTest.exe`，使用独立便携目录。初始 `data/config.json` 为 `{}`，防止导入已有配置，未复制已安装插件。第一次打开测试项目的 `go.mod` 显示 Plain Text。[模块页](evidence/installation/modules.jpg)中仅开启「插件」和「语言服务器」，全程未开启终端模块或全局自动启动，未填写自定义语言服务器命令。

为测试进程单独配置 PATH，排除日常使用的服务器目录，将空的 GOBIN 放入 PATH。使用空的 GOPATH 和模块缓存，设置 `GOENV=off`、`GOTOOLCHAIN=local`。项目使用 [p3 样例](../testdata/modules/p3)副本，优先访问[本地模块代理](../testdata/proxy)，再使用公开代理下载服务器及其依赖。仅为测试域 `example.com` 关闭校验服务。未改用户的 Go 配置。

### 实际客户端结果

| 操作 | 观察到的结果 |
| --- | --- |
| 在已安装列表开启插件 | 文件识别为 Go Module。[语言服务器页](evidence/installation/language-server.jpg)标明「来自 Go Module Assistant」 |
| 在[需要的程序](evidence/installation/install.jpg)点「安装」 | 从空缓存开始下载、编译，测试目录生成 `gomod-lsp.exe`。重新打开设置可见两个程序均已找到 |
| 在安装前已打开的文件上启动 | 状态栏曾保留「未找到」。点「启动语言服务器」即可运行，默认参数为 `--stdio --check-indirect=false`，只有直接依赖显示波浪线 |
| 从候选列表选定测试程序，关闭自动检查和悬停下载，打开间接依赖及混合提示 | 进程路径与选择一致，参数为 `--stdio --check-indirect=true`。重启客户端并移除该目录的 PATH 项，仍使用已选程序。手动检查前悬停显示「尚未检查」 |
| 第一行 Alt+Enter，选择「重新检查依赖版本」 | [直接和间接依赖](evidence/installation/manual-check.jpg)均出现波浪线和内联提示，候选分别为 `v1.2.0` 和 `v0.2.0`。悬停可看版本信息，样例候选模块未下载 ZIP |
| 双击 `↑ v1.2.0` 再撤销 | 只修改对应的版本声明，撤销后 `go.mod` 和 `go.sum` 的 SHA-256 均与初始值相同 |
| 服务器运行期间从[命令面板](evidence/installation/command.jpg)执行「安装或更新 gomod-lsp」 | Go 安装目录中的程序写入时间更新。该命令重新安装固定版本，不跟踪 latest |
| 换用最终 ZIP，恢复默认设置，在 PATH 中加入新的空目录 `Go 工具` 作为 GOBIN，用命令面板安装 | 安装后重开 `go.mod`，点击[项目提示中的「启用」](evidence/installation/enable.jpg)，实际进程从含中文和空格的目录启动，默认直接依赖波浪线自动出现 |

### ZIP 安装范围

Windows 系统文件选择框在自动化输入文件名时超时。首次客户端测试将预览 ZIP 解压到空插件目录。最终 ZIP 则用 [Winc 0.3.798 的安装器源码](https://github.com/DEEIX-AI/Winc/tree/925224aa3830c6f8ce7c440b27ed181e23c7dfc5/crates/winc-app/src/app/plugins) 安装到空插件目录，再由官方客户端加载。两轮的服务器安装、设置和编辑操作均在真实客户端中完成。

具体做法是在该提交的独立源码副本中添加临时测试，依次调用原有的 `prepare_source`、`install` 和 `read_manifest`。确认仅识别到一个新插件，安装后的四个文件与仓库逐一匹配。使用 Winc 的条件匹配、命令展开和参数拆分函数检查 48 种组合，覆盖三种显示方式、三个布尔开关、默认命令和含中文空格的路径。每组只匹配一条服务器配置，参数和环境变量均符合预期。

未完成 Windows 系统对话框选取 ZIP 或浏览 EXE 的全鼠标流程，已验证候选列表选取。未测试市场下载安装 0.2.0，也未进行 macOS 和 Linux 的客户端实测。

| 本次文件 | SHA-256 |
| --- | --- |
| Winc 0.3.798 官方客户端 | `2f2aaa9efb09fa5e2984481f7c0c7372e81226bd795a94a663272f7ec981f06d` |
| lifei6671.go-mod-lsp-0.2.0.zip | `4cf32c83a34829f8307a91237e4b786c83de89bdd574ea4fa82016428807f41d` |
| 两个安装目录中的 gomod-lsp.exe | `e5b8c531a252dc27e74e36d1fd965eb9706ea7dcf3be1ecdac0e70809f2b388b` |

## 仓库检查与本地构建

从仓库根目录运行，打包输出目录须尚不存在。只构建插件可参考[源码安装说明](../INSTALL.md#从源码安装)。

```sh
go mod verify
gofmt -l cmd internal scripts
go test -count=1 ./...
go vet ./...
go test -race -count=1 ./...
winc plugin check plugins/winc
go run ./scripts/dist -out dist/local-full
```

本次 Go 检查通过，Winc 清单检查为 0 错误、0 警告，使用 Ajv 通过 [Winc 官方清单 Schema](https://github.com/DEEIX-AI/Winc/blob/7c660e165bdc1d4ed9f983a41e2d61369dea1816/crates/winc-config/plugin.schema.json) 校验。已核对插件 ZIP、Windows、macOS 和 Linux 各自 amd64 与 arm64 的六个服务器 ZIP 及校验清单。完整构建与仅打包插件生成的插件 ZIP 哈希一致。
