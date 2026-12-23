# winc-gomod-lsp 技术方案

- 项目：`github.com/lifei6671/winc-gomod-lsp`
- 目标版本：v0.1.0
- 文档日期：2026-12-19
- 状态：[P0 离线样例](p0-validation.md)、[P1 解析与位置映射](p1-validation.md)、[P2 查询与缓存](p2-validation.md)、[P3 Windows 真实候选与双击编辑](p3-validation.md)已验证。[P4 完整升级](p4-validation.md)在 Windows 独立修复版通过。官方 0.3.1030 已实测可用，关闭重开时的版本复用风险见第 7 节。
- [P5 分发验证](p5-validation.md)：六目标预览构建完成，Windows amd64、WSL2 Linux amd64 通过本地测试。托管 CI 和其余实机验收待补，无正式发布。
- 开源协议：沿用仓库现有 MIT License

## 1. 项目定位

为 Winc 提供 Go 依赖版本提醒与快捷升级能力。打开 `go.mod` 后默认用信息级波浪线标记可升级的版本。内联和混合模式支持双击箭头修改声明。支持工作区编辑和文档变更列表的客户端还可用代码操作完整升级直接依赖。见[显示模式实测](display-validation.md)。

项目采用独立的 Go 语言服务器（Language Server Protocol，LSP）与 Winc 声明式社区插件组合的形式，源码、二进制、插件清单均由本仓库维护。Winc Registry 仅登记插件来源、版本和固定提交，用于插件市场分发。语言服务器可以被其他支持 LSP 的编辑器复用。

### 1.1 关键决策

- 使用 Go 开发语言服务器，进程采用标准输入输出（stdio）通信。Winc 使用 Rust 开发不影响语言服务器的实现语言。
- 使用 `golang.org/x/mod/modfile` 解析模块文件，使用 `golang.org/x/mod/semver` 处理版本关系，复用官方 Go CLI 查询版本及求解依赖图。
- 每个 `go.mod` 独立管理模块上下文，按 URI 定位文件，不能使用编辑器启动工作目录猜测模块。
- 检查操作仅更新展示和缓存，不修改项目的 `go.mod`、`go.sum`。完整升级必须由用户主动选择，不能在打开、输入、保存文件时自动执行。
- Winc 专属部分仅负责语言注册、启动服务器、权限、安装引导及少量命令入口；业务逻辑全部在语言服务器中。
- 首先验证 Winc 的真实能力，再确定正式最低 Winc 版本，不能以 Schema 校验成功代替客户端运行验收。

### 1.2 v0.1 范围

核心目标：

1. 自动识别打开的 `go.mod`，显示直接依赖的可靠更新候选。
2. 悬停显示模块路径、当前版本、策略允许的最新版本、升级类型、Go 版本时间、更新日志摘要和状态。
3. 双击提示只对当前文档的版本 token 生成文本修改，保留注释、缩进、其他依赖和撤销能力。
4. 为单个依赖提供显式的完整升级代码操作，使用 Go 工具链求解版本并安全处理 `go.mod` 和已有的 `go.sum`；主机能力不足时保留手动升级路径。
5. 自动后台检查、合并重复请求、限时取消、缓存、失败保留可解释状态；查询不可用不影响正常编辑。
6. 可选显示间接依赖，通过配置控制检查范围；不提示跨主版本迁移。默认仅为已声明预发布版的依赖提示预发布更新。
7. 支持 Windows、macOS、Linux 本地工作区，独立可执行文件与 Winc 社区插件分发。

首版不要求：

- 自动批量升级、跨模块工作区统一升级、迁移 import 路径、自动执行测试或构建。
- 漏洞扫描、AI 生成变更日志、联网服务、账号系统、第三方遥测。
- 自定义编辑器 UI、专有语言服务器接口、修改 Winc 主程序或实现通用包管理器。
- 依赖版本提醒不等同于兼容性保证，也不等同于安全漏洞检查。

## 2. Winc 兼容性依据与验证闸门

当前源码支持以下能力（以调研时的 Winc dev 分支为准，最终以正式发布版本测试结果为准）：

- 插件清单允许 `contributes.languages` 定义独立语言、精确文件名 `fileNames`，以 `extends` 复用内置语言语法；额外的完整文件名识别优先于内置识别（用户显式扩展名设置仍可覆盖）。
- `contributes.languageServers` 可以按语言 ID 注册本地程序，声明 command、args、env、platforms。
- 客户端支持 `textDocument/inlayHint`、`workspace/inlayHint/refresh` 及提示 tooltip、textEdits；当前实现双击有 textEdits 的提示会校验文档 revision 后执行修改。
- 客户端支持代码操作、`workspace/executeCommand`、`workspace/applyEdit`；跨文档修改、未打开文件、新建文件、版本校验及失败行为需在实际客户端验证。
- Registry 采用 v1 声明式插件，社区插件 ID 不使用 `winc.*`；固定完整提交 SHA 和目录摘要；仓库必须公开，收录及社区版本更新均通过 PR 审核。

### 2.1 P0 最小验证程序

在实现依赖查询前，先完成一个不联网的最小服务器与插件样例，使用固定模块和固定版本返回提示。P0 必须形成可复现证据：

- V01：Winc 本地文件夹或 ZIP 安装成功，插件清单运行时校验通过（支持时运行 `winc plugin check plugins/winc`）。
- V02：按完整文件名注册 `go.mod` 和 `go.sum`。仅 go.mod 提供依赖功能，go.sum 同步文本与版本用于升级和冲突检查。普通 .go 文件仍使用原来的 Go 语言及 gopls，现有 Go 插件正常工作。
- V03：LSP initialize、didOpen、inlayHint 链路完整，提示可见且悬停可读；从未返回提示到后台结果就绪，能通过 refresh 重新渲染。
- V04：双击提示仅替换精确版本范围、撤销可用、关闭或修改文档后旧提示不可错误应用。
- V05：代码操作能显式执行服务器命令，客户端能可靠返回工作区编辑结果；验证两个已存在的模块文件、未打开的 go.sum、缺失 go.sum、并发用户编辑、拒绝及失败行为。
- V06：客户端无法定位二进制、权限未批准、LSP 启动失败时有合理提示；插件不干扰普通编辑。确定 PATH、requires、安装引导实际行为。
- V07：在至少一个已发布 Winc 版本上实测并记录版本、操作系统、日志及截图；Windows 为优先平台，macOS/Linux 在首次正式发行前完成。

V02/V03/V04 不通过不得声明行内提示可用。V05 记录客户端的编辑行为与已知风险。是否提供升级操作按第 7 节的协议能力和文件状态判断。

Windows Winc 0.3.601 的声明式插件可注册独立语言并启动服务器。固定样例的提示、悬停、双击与撤销已验证。V05 对客户端单独验收。经授权，在独立的 0.3.798 源码副本中修复文档版本复用，未修改个人安装。详见第 7 节。

## 3. 交互与行为合同

内联模式示例（版本均为演示数据）：

```text
module example.com/demo

go 1.25

require (
    github.com/gin-gonic/gin v1.10.0    ↑ v1.11.0
    github.com/spf13/cobra    v1.9.0     ↑ v1.9.1
    gorm.io/gorm             v1.31.0
)
```

箭头和新版本是编辑器渲染的内联提示，不属于真实文件文本。

### 3.1 展示规则

| 状态 | 展示及行为 |
| --- | --- |
| Checking | 后台查询；不阻塞编辑，不重复弹窗 |
| Up-to-date | 无版本提示，仅表示当前策略与有效查询结果下无更新 |
| UpdateAvailable | 默认仅在版本号下显示波浪线。内联及混合模式额外支持在版本后双击 `↑ vX.Y.Z` |
| Stale | 可显示过期结果但悬停明确标注；过期或输入不匹配时禁止直接升级，需重新确认候选 |
| Retracted / Deprecated | 提供有来源的状态说明，不推荐撤回版本；废弃不代表一定存在安全漏洞 |
| Replaced / Excluded | 根据实际 replace/exclude 关系处理；默认不推荐替换规则中的原模块升级 |
| Unknown / Error | 不能把网络错误、解析错误或缺失结果当作已是最新版；不生成可执行的更新提示 |

- 同一依赖仅显示一个首选候选，在同主版本内按预发布版设置选择更新。悬停展示更新类型和 Go 报告的撤回、废弃等信息，不根据 v0 版本号推断兼容性。
- 隐藏已是最新、间接依赖（默认）、被用户忽略的依赖（后续配置可支持）。
- 对预发布、伪版本、+incompatible、撤回、排除和跨主版本分别处理，不使用字符串字典序比较。
- 行尾注释或多字节字符不影响位置；提示紧贴版本 token 末尾，不依赖硬编码列号。
- `GOMOD_LSP_DISPLAY_MODE` 取 `wave`（缺省及无效值）、`inline`、`both`。在有效 go.mod 第一行按 Alt+Enter 可通过 `gomod.setDisplayMode` 切换同一服务器会话的所有文档。命令仅接受有效快照的 URI、版本、代次和白名单模式。Winc 在同一光标位置可能缓存菜单，因此固定提供三项。切换只重绘已有候选，不触发版本检查或磁盘修改。
- 波浪线采用 Information 级别，具体颜色、行号标记及诊断面板由宿主决定。诊断范围不含双引号，双击编辑范围保留原有引号规则。首选候选与声明必须一致，刷新中、失败退避和过期时保留仍匹配的上次候选，标记状态和上次检查时间。无更新或解析失败时清除。不得伪装成编译错误。

### 3.2 两类升级操作（必须严格区分）

**操作 A：双击内联提示，修改版本声明。**

只返回针对版本 token 的 LSP TextEdit。该行为等同于用户编辑 go.mod；客户端负责撤销和脏文档状态。不启动 go get、不写 go.sum、不声称已完成依赖图升级。悬停明确说明保存后可使用完整升级或执行 go mod tidy，并建议测试项目。

**操作 B：代码操作，完整升级指定依赖。**

可升级的直接依赖行依次显示「升级到 <version>」和「重新检查依赖版本」。通过 LSP codeAction/executeCommand 执行第 7 节的受约束升级流程。仅在用户主动选择后执行；完整操作成功的判据是更新计划生成、快照校验通过、客户端接受全部所需修改，并明确提示文件保存及测试要求。不能以进程 exit 0、某一文件已替换或客户端已接收请求作为成功。

### 3.3 自动触发

- didOpen：解析文档，优先复用缓存，后台获取新版本。
- didChange：合并输入事件，重新计算 token 范围；约 350ms 防抖，不因打字频繁联网。
- didSave：以保存后的快照触发检查；缓存命中则直接使用；新模块或版本变更按需获取。
- didClose：清理文档状态，取消无消费者任务；其他文档共享的请求不受影响。
- 手动刷新：通过代码操作“重新检查依赖版本”绕过正常 TTL（仍受并发和速率限制），查询完成后刷新提示。
- 不要求每次打开或保存都通知；每个文件的版本提示即是主要结果展示。

## 4. 架构与项目结构

```mermaid
flowchart TD
  W[Winc 编辑器] <-->|stdio / LSP| S[gomod-lsp]
  S --> D[文档快照与位置映射]
  D --> P[x/mod/modfile 解析器]
  S --> H[提示 / Hover / Code Action]
  P --> U[版本查询服务]
  U --> C[内存缓存与并发合并]
  U --> G[Go CLI 执行器]
  G --> R[GOPROXY / 本机 Module Cache]
  H --> T[升级计划与快照校验]
  T --> G
  T -->|版本化 WorkspaceEdit| W
  M[Winc 声明式插件] -->|注册 go.mod、go.sum 与启动命令| W
```

建议目录（按实际实现建立；不为未来语言提前引入通用 Provider 框架）：

```text
winc-gomod-lsp/
  cmd/gomod-lsp/main.go
  internal/
    lsp/           LSP 会话、协议传输、请求路由、生命周期
    document/      URI、快照、版本、编码、位置映射
    modfile/       Go 模块解析、依赖声明、版本 token 范围
    update/        查询、候选策略、缓存、调度
    gocli/         Go 工具发现、进程执行、隔离模块文件
    upgrade/       生成升级计划、冲突校验、编辑应用协调
    config/        配置加载及有效值
  plugins/winc/
    plugin.json
    README.md
    README.zh-CN.md
    LICENSE
  testdata/
    modules/       模块规则与文本边界测试夹具
    proxy/         可控模块代理测试夹具
  docs/
    technical-design.md
  .github/workflows/
    ci.yml
    release.yml
  go.mod
  go.sum
  README.md
  LICENSE
```

模块路径：`github.com/lifei6671/winc-gomod-lsp`；命令名：`gomod-lsp`。Go 最低版本由所选 x/mod 依赖和 CI 矩阵共同确定，在 go.mod 中固定，不在运行时下载服务器自身所需工具链。实现优先使用 Go 标准库与 x/mod；如采用第三方 JSON-RPC/LSP 库，先验证 stdio、位置编码、取消和服务端请求，并固定依赖版本。

### 4.1 核心数据（非最终 API 签名）

```go
type Dependency struct {
    Path         string
    Declared     string // unquoted spelling from source
    Canonical    string // x/mod normalization, independent of MVS
    Indirect     bool
    VersionStart int // UTF-8 byte offset of exact token
    VersionEnd   int // exclusive
}

type UpdateResult struct {
    Path, Declared, Selected, Candidate string
    Kind, State, Reason                 string
    CheckedAt, ExpiresAt                 time.Time
}

type DocumentSnapshot struct {
    URI, ModuleRoot string
    Version         int32
    Generation      uint64
    Text            string
    Digest          [32]byte
}
```

不可变文档快照与查询结果分离：缓存只保存模块版本元数据，绝不保存旧文档的行列号。所有提示生成时重新匹配当前快照，并检查文档 generation，防止跨工作区或过期查询覆盖当前结果。

## 5. LSP 协议设计

### 5.1 进程与能力

执行入口：`gomod-lsp --stdio`；`gomod-lsp --version` 输出版本、构建信息并退出。stdout 只写协议帧，日志走 stderr；若缺少 Go CLI，应允许 initialize 后返回可解释状态，而非无限崩溃重启。

采用 JSON-RPC 2.0，按 Content-Length 字节数读取 UTF-8 JSON 消息。读写互不阻塞，独立 writer 串行发送；并发请求以 request id 关联，设置消息体上限（建议 8 MiB），拒绝格式异常并有界关闭。实现 shutdown、exit、$/cancelRequest；进程退出清理自己创建的临时文件及子进程，避免泄漏。

最小能力协商：

- positionEncoding：支持 UTF-16，并在客户能力允许时支持 UTF-32；明确返回协商值，禁止把 UTF-8 字节索引直接作为 LSP character。
- textDocumentSync：Full（全量同步）与 didSave；若实测客户端需要增量则在 P0 明确实现后再声明。
- inlayHintProvider：true；不必首版实现 resolve，提示 tooltip 和 textEdits 可直接包含于响应。
- `semanticTokensProvider` 仅声明 `full: true`，图例顺序固定为 keyword、string、number、comment，修饰符数组为空。无范围或增量请求，沿用 Winc 主题。
- codeActionProvider：提供 quickfix 与刷新，executeCommandProvider 声明服务端命令，按客户端实际能力启用。
- hoverProvider：Winc 0.3.601 实测中仅提供 tooltip 未稳定显示悬停卡片，启用 hoverProvider 并实现版本位置的 textDocument/hover 后可见。保留两者，提示和版本 token 使用同一说明。

### 5.2 协议方法

| 方法 | 行为 |
| --- | --- |
| initialize / initialized | 能力协商，初始化工作区和工具状态 |
| textDocument/didOpen、didChange、didSave、didClose | 维护不可变快照，调度异步查询及清理 |
| textDocument/semanticTokens/full | 按当前 go.mod 快照生成相对编码的语义标记，go.sum、已关闭及未同步的文档返回空数组 |
| textDocument/publishDiagnostics | 仅针对 go.mod，使用协商位置编码和快照版本整组推送信息级诊断。重新检查、失效、到期、关闭或切到纯内联时用空数组清除旧诊断，清除不携带已过时的版本 |
| textDocument/hover | 版本位置使用缓存信息和按需加载的日志，下载异步执行。go.sum 不返回内容 |
| textDocument/inlayHint | 仅解析请求范围内的当前提示，快速返回缓存数据，不等待远端网络 |
| workspace/inlayHint/refresh | 缓存或候选变化时由服务端发送请求，按客户端 capability 限频；不支持时下一次编辑/打开/手动检查重新请求 |
| textDocument/codeAction | 第一行提供显示模式切换。依据当前声明、候选、权限和快照提供刷新与直接依赖升级操作 |
| workspace/executeCommand | 执行白名单命令并校验文档、模块路径、版本以及用户明确触发条件 |
| workspace/applyEdit | 服务端请求应用版本化编辑；等待客户端清晰返回结果 |
| shutdown / exit / $/cancelRequest | 取消、退出和回收资源 |

命令为 `gomod.refresh`、`gomod.upgradeDependency`。升级操作绑定 URI、文档版本、已打开文件的快照代次、声明版本、模块路径和候选版本。服务端与当前有效查询结果逐项匹配，仅使用服务端已验证的模块名和候选版本构造固定命令参数。P0 探针与真实升级分离。

#### go.mod 语义高亮

按请求扫描文档快照原文，复用 `modfile.FieldPrefix` 识别原始字段边界，包括紧邻版本的带引号路径。指令映射到 keyword，模块和本地路径映射到 string，完整版本、Go 版本和工具链版本映射到 number，双斜线注释映射到 comment。支持块和单行指令，replace 的箭头重置路径位置，retract 区间的两个端点分别着色。保留括号、箭头和区间标点的基础样式。颜色由主题选择。

标记按原文顺序产生。通过 `Snapshot.Range` 将字节区间转换为协商的 UTF-16 或 UTF-32 单位，每项发送行差、起始列差（换行后用绝对列）、长度、类型索引和 0。标记之间不重叠，也不跨行。无需访问磁盘、模块代理或更新缓存，文档变更后由 Winc 重新请求。

高亮可以在不完整的文档中保留可识别的字段。严格解析和更新策略继续使用 x/mod。语义标记不产生候选、编辑或升级授权，诊断波浪线和内联提示仍按版本检查结果独立生成。见[实测和审查记录](semantic-validation.md)。

### 5.3 提示返回示例

以下示例基于第 6 行真实文本（从 0 计数），开头一个 Tab，版本 token 位于字符 26 至 33。真实位置必须由解析器计算。

```json
{
  "position": { "line": 5, "character": 33 },
  "label": "↑ v1.11.0",
  "paddingLeft": true,
  "tooltip": "当前 v1.10.0，可更新至 v1.11.0。双击只改版本声明，不更新 go.sum。保存后可运行 go mod tidy 并测试项目。",
  "textEdits": [
    {
      "range": {
        "start": { "line": 5, "character": 26 },
        "end": { "line": 5, "character": 33 }
      },
      "newText": "v1.11.0"
    }
  ]
}
```

示例文本：一个 Tab + `github.com/gin-gonic/gin v1.10.0`。LSP 行列号零起点，range end 不含；注意位置编码、CRLF、BOM、非 ASCII 注释、单行与块式 require。只有候选仍有效且快照一致时才包含 textEdits。

#### P3 实测补充

- 在当前打开文档上按声明顺序核对路径、声明版本和直接依赖标记。检查中、查询失败、过期、解析错误或声明不匹配时不返回可执行提示。请求范围按提示锚点判断。只替换当前原始版本 token，原文有双引号时保留引号。
- `tooltip` 和版本处的 `textDocument/hover` 共用说明，显示当前版本、候选、升级类型、检查时间和操作边界。按需补充 v0 风险、实际选中版本、撤回、废弃及独立模块检查说明。完整升级确认后在该版本处显示无编辑行为的保存与测试提示，下一次编辑或保存时清除。
- 变更使旧快照失效。手动重查、替换快照和 TTL 到期均可触发会话合并刷新，刷新中和过期时保留带状态的只读提示，不返回 `textEdits`，不提供完整升级操作，也不再下载更新日志。客户端不支持刷新时，下次请求仍会重新判定有效期。
- Winc 0.3.601 使用 UTF-32。实测双击或换行后的首帧可能保留旧提示。LSP InlayHint.textEdits 没有版本字段和双击前的服务器回调，不能保证已发送编辑在客户端刷新前就被撤回。实测刷新后旧位置无法再应用修改。[实机记录与边界](p3-validation.md)。

## 6. 依赖解析、版本检测与缓存

### 6.1 模块解析

1. 解析 file:// URI，支持 Windows 盘符、空格、百分号编码，以及 macOS/Linux 文件路径。只接收实际名为 go.mod 或 go.sum 的普通文件，拒绝非文件 URI 和越界路径。go.sum 仅保留冲突检测快照，后续解析步骤仅适用于 go.mod。
2. 使用文档内容调用 `modfile.Parse`，获取 Require、Replace、Exclude、Go、Toolchain 等信息；利用 Require.Syntax 行的 Token 与 Span 在源码中精确定位版本，而不是字符串全局替换。存在语法错误时暂停生成该文档的可执行提示。
3. 根据模块文件路径取得所属目录；检测 go.work 和 workspace 环境。本地独立模块是首版主场景；多模块目录树可分别打开独立 go.mod 查询。存在有效 go.work 时只允许明确标注“独立模块检查”的查询，完整升级默认禁用，避免修改共享工作区解析结果。
4. 区分声明版本（require）与 MVS（最小版本选择）实际选中版本；提示中不混用两者。

#### P1 实测补充

- 以初始化的 `workspaceFolders` 为边界，未提供目录时回退到 `rootUri`。两者均为空时，依赖升级仅处理已打开的本地普通 `go.mod` 和同目录已有的普通 `go.sum`。在工作区内用 `os.OpenRoot` 和 `Root.Lstat` 检查相对路径，拒绝越界链接与链接形式的模块文件。仅靠 `filepath.EvalSymlinks` 未能拦截 Windows 目录联接，见 [P1 回归记录](p1-validation.md)。
- 编辑器原文按 UTF-8 计算 SHA-256 并建立行首索引。保留 BOM 和换行符，拒绝跨字符、代理对或 CRLF 中间的偏移。Go 1.27.5 与 x/mod v0.42.0 拒绝文件开头的 BOM，遇到此类输入时保留快照并暂停编辑。
- x/mod 会改写语法行中的路径与版本。按原始 Span 跳过指令、路径与分隔空白，校验原始版本经规范化后与解析结果一致。版本区间含引号，替换时保留引号。相同路径的多条声明独立定位，解析层不推断依赖图选中版本。
- 全量同步按 URI 管理，忽略非递增的变更版本。保存会重新探测文件和工作区并增加代次。保存通知缺少版本号，若携带的文本与当前快照不一致，暂停编辑直到下一次有效全量同步。关闭、重开和变更会使旧命令及定时刷新失效。
- P1 按进程 `GOWORK` 或父目录中的 `go.work` 记录候选。工作区存在或探测异常时禁用双文件实验。P2 查询前重查路径边界和工作区，始终以独立模块语义执行，工作区存在或不确定时在悬停中标明。

### 6.2 查询策略

以保存后的 go.mod 快照为查询基线，优先一次批量获取当前模块的候选，避免每一个依赖启动一个 Go 进程。

示例（命令为实现合同，tmp.mod 为服务器创建的唯一临时文件，使用 argv 而非 shell）：

```bash
go list -m -json -mod=readonly -modfile=/path/to/tmp.mod all
go list -m -u -json -mod=readonly -modfile=/path/to/tmp.mod example.com/lib
```

- cwd 固定为当前模块根目录。查询、日志下载和升级求解各自在系统临时目录通过 `os.MkdirTemp` 创建独立的 `gomod-lsp-*` 目录，使用 `copy.mod` 的绝对路径作为 `-modfile`，配套 `copy.sum`。Go 按 cwd 对应的原始模块根目录解析相对 replace，保留声明原文。临时目录不可用、为相对路径或经解析位于模块内时停止操作，不在模块目录创建副本。
- 为首版独立模块查询设置 GOWORK=off；当存在有效工作区时明确标记该检查不代表 go.work 的实际求解结果。
- 自动查询默认使用 GOTOOLCHAIN=local，避免未经用户操作下载新工具链；本机工具链不足则提示用户安装/选择合适版本。可执行 Go CLI 从系统 PATH 或明确配置的 Go 路径发现。
- `-mod=readonly` 不等于完全无副作用：Go 仍可能访问网络、更新模块缓存、写入校验和临时副本。必须隔离项目的真实 go.mod/go.sum。尊重 GOPROXY、GOPRIVATE、GONOPROXY、GONOSUMDB、GOSUMDB、GOFLAGS 等用户环境。
- 使用 json.Decoder 连续解码多个 JSON object，而不是假设结果为数组；记录 Path、Version、Main、Indirect、Replace、Update、Retracted、Deprecated、Error 等实际字段。过滤主模块、Go/toolchain 虚拟项、未声明的间接项，按解析所得 require 列表匹配。
- CLI 返回错误、超时或不完整输出时，将未确认项置为 Unknown；不能把缺失 Update 简单等同于无更新。完整成功且无候选才可为 Up-to-date。
- 如果用户未保存且变动了依赖声明，暂停该依赖的新提示或仅展示明确标记的旧数据；不把未保存文本直接当作磁盘模块图，也不自动保存文件。保存后重新检查。
- 默认只对有效直接依赖请求更新。设置 `GOMOD_LSP_CHECK_INDIRECT=true` 后追加 go.mod 明确列出的间接依赖。读取依赖图时 Go 仍可获取传递模块元数据。更新查询和版本核验的选中值必须与原始图一致。间接依赖永不成为完整升级目标，代码操作与执行入口均独立检查。

#### P2 实测补充

Go 1.27.5 在本地已缓存当前模块且 GOPROXY=off 时，主查询可能返回 0 且没有 Update。对 all 直接加 -versions 又会向代理请求主模块的版本。新增间接依赖开关后，实测仅按路径调用 -u 会漏掉缺失的 go.sum 校验和。现在先只读解析 all，再按范围批量 -u，对缺少 Update 或允许预发布更新的有效依赖批量查询版本列表。各命令串行共用一次超时和临时文件对。

```bash
go list -m -versions -json -mod=readonly -modfile=/path/to/tmp.mod example.com/lib
```

命令失败、模块对象缺失、核验时选中版本变化或普通版本的标签列表为空，整批暂停推荐。若选中的是伪版本且两次查询版本相同，Go 成功返回该模块但没有可列出的标签是合法情况。只将该项标为“无法确认更新”，保留其他已核实的候选。缺校验和时返回 SUM_REQUIRED，保留原文件状态。额外选出的版本必须由 Go 独立核验，沿用现有代理配置。详见 [P2 证据](p2-validation.md)。

#### 版本时间与更新日志

时间来自 `Update.Time`，按本地时区及偏移量显示，缺失时明确标注。它代表 Go 报告的模块版本时间，可能与网站公告时间不同。检查时间另列。

默认仅在悬停有效更新时使用 `go mod download -json -modfile=<临时.mod> 路径@候选版本`。`GOMOD_LSP_CHANGELOG=false` 可禁用。下载可能获取完整模块源码并写入本机 Go 缓存，沿用 Go 代理、校验及私有模块规则，无独立 GitHub API 请求。下载前后核对快照、磁盘和环境，复用进程并发上限。单文档只保留当前请求，600 ms 后仍在等待则先回复基础信息，后台最多等待 8 秒。相同快照和查询结果复用摘要，切换目标、撤销请求、重查、文档变化、到期或关闭时取消对应工作。

从 Go 返回的匹配版本目录读取根级 CHANGELOG、CHANGES、RELEASE_NOTES.md、NEWS.md 等常用名称的普通文件。每文件最多扫描 512 KiB，只取与目标版本相符的标题下最多三行纯文本，每行最多 120 字符，过滤控制字符。找不到匹配内容与下载失败分别提示。日志只用于展示，不参与版本选择、命令或编辑。

### 6.3 候选选择

1. 以 Go CLI 的 Update 为首选来源，使用 semver.Compare / Major / Prerelease 校验候选。
2. 候选须比声明版本更高，同一模块路径（包括 /v2 后缀），符合当前预发布版更新策略且不被 exclude 排除；无法确认时不提供升级动作。
3. 已选版本高于声明版本时单独说明 MVS 选中值；不建议降级至低于实际选中版本。被本地目录或其他模块 replace 的依赖默认跳过，避免提示无效升级。
4. 不从 GitHub Release 推导 Go 模块版本，不擅自把 /v2 的标签变成原模块更新，不忽略 +incompatible 或伪版本的真实 Go 语义。
5. 当前版本被 retract 时给出明确状态；仍不能自动升级到撤回版本。使用 Go 默认过滤撤回版本的列表。
6. `GOMOD_LSP_PRERELEASE` 取 `auto`（默认）时跟随 go.mod 声明，伪版本不视为预发布版。`stable` 只接受正式版，`all` 允许检查范围内的所有依赖更新到预发布版。
7. 对允许预发布更新的模块，用 `-versions` 补查比已选版本和同主版本 Update 更高的预发布标签。按语义版本取最高匹配项，用 `go list -m -json -retracted 路径@版本` 批量核对版本、发布时间及撤回信息。核验仍使用只读临时副本，不采用伪版本或撤回版本。

### 6.4 缓存、限流与状态

首版采用进程内有界缓存，不引入数据库与后台服务。建议默认值：

| 参数 | 默认 |
| --- | --- |
| 成功结果有效期和自动检查间隔 | 30 分钟，可通过 `GOMOD_LSP_CHECK_INTERVAL` 设置为 1 分钟至 24 小时 |
| 网络失败退避 | 30 秒起，至多 5 分钟 |
| 最大并行 Go CLI 查询 | 2 |
| 单次查询超时 | 60 秒 |
| 编辑防抖 | 350 ms |
| 缓存条目上限 | 128 个模块上下文 |
| 间接依赖显示 | false。启动参数 `-check-indirect` 优先于 `GOMOD_LSP_CHECK_INDIRECT`，仅在启动时读取 |
| 版本提示模式 | wave |
| 悬停时读取更新日志 | true |
| 自动检查 | true |

CacheKey 至少包括规范化模块根路径、保存版本内容摘要、go.sum（存在性与摘要）、工具链身份、影响解析与私有模块策略的 Go 环境指纹及检查策略。敏感环境值只用于本地指纹，不输出明文，不持久化认证信息。

- 同一 key 只允许一个在途请求，其他消费者复用；更换文档或关闭时取消无消费任务。
- 查询任务完成后按 document generation、dependency fingerprint 比对，过期结果可留缓存但不可回写到不匹配文档。
- 网络不可用时保留匹配的旧版本候选并标注检查时间；修改依赖版本后不使用旧版本的 textEdits。
- 后台扫描只检查已打开的 go.mod，不递归扫描所有磁盘或在没有文档时定时联网。
- `workspace/inlayHint/refresh` 按会话合并，避免每个依赖一次刷新形成抖动。

每个进程启动时固定检查范围、同主版本和预发布版策略。缓存按最近一次实际检查时间淘汰最早的条目。模块目录、go.mod 与 go.sum、Go 可执行文件路径及文件信息、进程环境和 GOENV 内容参与区分。查询后重新计算，发生变化则丢弃结果。同目录不同版本串行，同键共享，最后一位消费者离开时取消。

每次成功检查按完成时间设置有效期。重新使用缓存不延长有效期。开启自动检查时，仍打开的文档到期后启动后台检查。手动刷新会替换旧定时器，关闭、编辑和退出会取消相应任务。关闭自动检查时，到期仅刷新提示状态。刷新失败只保留与当前快照、磁盘和环境一致的历史候选。

自动检查遇到代理错误、输出不完整或超时依次等待 30、60、120、240、300 秒，当前检查最多自动重试五次。已有上次成功结果时，重试结束后按检查间隔安排下一轮，并遵守失败退避。手动刷新可跳过成功 TTL，保留一秒限频与失败退避。每次输入立即使旧编辑失效，350 ms 后检查保存状态。文档与磁盘必须逐字节相同。会话在 100 ms 内合并刷新，过期结果只显示上次检查信息。

## 7. 完整升级事务

完整升级不同于修改单一版本号。Go 求解器可能调整间接依赖、Go 最低版本或 toolchain 指令，也可能修改 go.sum，因此需要明确快照、权限和失败边界。

### 7.1 生成计划与应用

客户端声明 `workspace.applyEdit` 和 `workspace.workspaceEdit.documentChanges` 时注册升级命令，不要求 `clientInfo`、特定版本或平台。2026-12-23 在 Windows x64 官方 Winc 0.3.1030 上，仅打开目标模块的 `go.mod`，选择「升级到 v1.0.0-beta.15」，确认 Winc 同步修改版本并打开包含新增校验和的 `go.sum`。两份改动留在编辑器中，磁盘文件保持不变。

**已知风险**　[首次复测](p4-v05-validation.md)和[关闭重开实验](p4-sum-validation.md)记录了旧请求误用到新内容的情况。[本地修复版](p4-validation.md)通过共享递增计数器解决了版本复用。官方 0.3.1030 延迟投递双文件编辑时仍可复现版本复用。升级期间应避免关闭后重开目标文件。服务器发现冲突时报告失败，无法撤回已投递的编辑。

```mermaid
sequenceDiagram
  participant U as 用户
  participant W as Winc
  participant L as gomod-lsp
  participant G as Go CLI
  U->>W: 选择升级模块的代码操作
  W->>L: workspace/executeCommand
  L->>L: 验证当前候选与文件快照
  L->>G: 在隔离的 mod/sum 上执行 go get
  G-->>L: 计划文件与退出状态
  L->>L: 检查依赖图变更及并发冲突
  L->>W: workspace/applyEdit
  W-->>L: applied 或失败原因
  L-->>W: 反馈并刷新版本提示
```

1. **预检**　候选必须来自当前有效查询。要求 `go.mod` 已打开，`go.sum` 已存在，两者与查询时的磁盘摘要一致。拒绝未同步的缓冲区、失效的操作和启用 `go.work` 的模块。
2. **Plan**：同模块单并发锁，记录 go.mod/go.sum 哈希、存在性及可用的 LSP 文档版本。复制到受控临时 mod/sum；Go 进程使用模块目录为 cwd、GOWORK=off、GOTOOLCHAIN=local 与用户已有模块网络配置，运行：
   `go get -modfile=<temporary.mod> <module>@<candidate>`。
   不运行 `go get -u ./...`、不自动执行 go mod tidy、测试、构建或任意脚本。
3. **Validate**：exit 0 后验证两个计划文件可读取、模块声明与路径正确、目标依赖确实升级、无意外降级或用户未同意的其他直接依赖升级。若 Go 或 toolchain 指令改变、其他直接依赖发生非预期变动，v0.1 阻断自动应用并提示用户通过 Go CLI 人工处理；允许 Go 求解器产生合理的间接依赖和校验和变化。可以展示简短变化摘要，不能承诺客户端不存在的预览弹窗。
4. **Revalidate**：应用前重新对比文档 revision、磁盘哈希、go.sum 状态和候选有效性；任一发生变化，丢弃计划，并提示重新选择升级。禁止覆盖用户未保存修改。
5. **应用**　使用一个 `WorkspaceEdit.documentChanges`。已打开的文件使用真实版本，已打开且无变化的 `go.sum` 仅检查版本。未打开的 `go.sum` 使用求解前的磁盘文本计算区间，有变化时发送 `version: null`，由 Winc 加载并编辑，无变化时省略。保留原换行风格，不自动创建缺失文件，不直接写入项目文件。
6. **Finish**：清理临时文件，等待并核实编辑应用及后续文档变化。客户端拒绝、部分应用或超时均报告实际状态，不假定事务跨文件原子；若发生部分应用，提示用户检查两个文件与 Git diff，不自动覆盖恢复。若编辑仍未保存，提示用户保存并运行项目测试（如 `go test ./...`）。

本地实现按会话内模块目录限制同时只运行一个升级，复用查询的两个 Go 进程名额。命令总时限 25 秒，其中求解最多 20 秒，编辑确认最多 5 秒，低于 Winc 的 30 秒工作区命令时限。已打开的文件通过 `didChange` 核对递增版本和完整文本。由编辑操作打开的 `go.sum` 通过 `didOpen` 核对结果。只有文档同步和成功回执均已收到且磁盘输入未变时才报告成功。请求发出后取消或超时无法撤回已投递的编辑，不自动重试、不回滚用户缓冲区。Winc 将 `window/showMessage` 记入日志，因此在 go.mod 中另显示保存与测试提示。

### 7.2 错误分类

| 错误 | 用户行为 |
| --- | --- |
| GO_NOT_FOUND / GO_TOO_OLD | 安装或选择满足要求的 Go 工具链 |
| QUERY_TIMEOUT / PROXY_ERROR / PRIVATE_AUTH | 检查代理、网络或私有模块认证，手动重试 |
| MOD_PARSE_ERROR | 修复语法后重新检查 |
| STALE_TARGET / DIRTY_DOCUMENT / CONFLICT | 保存或合并用户修改后重新选择升级 |
| WORKSPACE_UNSUPPORTED | 在 go.work 下使用 Go 原生命令处理，首版不变更工作区 |
| UPGRADE_PLAN_UNSAFE | 检查求解结果、Go/toolchain 或其他直接依赖变化后人工执行 |
| APPLY_UNSUPPORTED / APPLY_REJECTED / APPLY_UNCERTAIN | 提供明确的 CLI 命令及实际状态，不自动重试或覆盖文件 |

客户端缺少相应能力时，用户仍可双击内联提示修改版本，或保存文件后在模块目录执行 `go get module@version` 完整升级。

## 8. Winc 插件接入与安装

### 8.1 插件清单基线

以下为 [v0.1.0 发布清单](../plugins/winc/plugin.json)。P0 使用实测的 0.3.601 作为暂定下限，未测试更早版本。该客户端会警告并忽略 Registry 必填的 manifestVersion、type、license，保留三项供收录校验。

```json
{
  "manifestVersion": 1,
  "type": "declarative",
  "id": "lifei6671.go-mod-lsp",
  "name": "Go Module Assistant",
  "version": "0.1.0",
  "winc": ">=0.3.601",
  "license": "MIT",
  "description": "Check go.mod dependencies with Go, hover for details and double-click an inline update to change its version.",
  "permissions": [
    { "kind": "process", "command": "gomod-lsp" }
  ],
  "requires": [
    {
      "program": "gomod-lsp",
      "message": "请先安装 gomod-lsp 并将其加入 Winc 的 PATH。",
      "url": "https://github.com/lifei6671/winc-gomod-lsp"
    }
  ],
  "contributes": {
    "languages": [
      {
        "id": "go-mod-deps",
        "name": "Go Module",
        "extends": "go",
        "extensions": [],
        "fileNames": ["go.mod", "go.sum"]
      }
    ],
    "languageServers": [
      {
        "language": "go-mod-deps",
        "command": "gomod-lsp",
        "args": ["--stdio"]
      }
    ]
  }
}
```

- 不接管 .go 或 go.work。保留 `extends: go` 提供基础高亮，go.mod 叠加语义标记。go.sum 仅同步冲突检测所需的文本和版本，保持基础高亮。
- Winc 负责加载、进程启动批准与显示；语言服务器自身通过受控 argv 运行 Go CLI，进程权限不是隔离沙箱，文档必须说明其联网及运行 Go 的行为。
- 插件目录包含 UTF-8 README.md、README.zh-CN.md、LICENSE，许可证沿用仓库；引用资源均放在插件目录内，不引用上级相对路径。
- P0 测试 requires 是否实际适用于语言服务器启动，以及宿主应用的 PATH 查找（特别是 macOS GUI 启动时），失败时提供按平台的明确配置说明。
- 自动检查开关、间接依赖策略、TTL、版本策略可以先使用语言服务器配置文件或明确环境变量；在验证 Winc 工作区配置传递后再接入原生设置，不声明无法接收的设置项。

### 8.2 服务器分发

Winc Registry 安装声明式插件目录，不代表已安装语言服务器可执行文件。独立二进制先通过两个途径发布，避免首版插件自行下载运行未经验证的文件：

1. Go 用户在 tag 发布后执行：
   `go install github.com/lifei6671/winc-gomod-lsp/cmd/gomod-lsp@v0.1.0`。
   确认 GOBIN 或 GOPATH/bin 在编辑器进程 PATH 中。
2. 从本项目官方 GitHub Releases 下载匹配平台与架构的归档，校验 SHA-256，安装或配置到明确的 PATH 中。

可选后续：Winc 支持 requires.install 指向用户主动触发的安装命令。若提供该入口，命令固定为已审核的版本（例如 go install ...@v0.1.0）、声明对应 go 进程权限、不执行 shell 拼接、不使用 @latest 隐式漂移，失败时提示 PATH/网络原因。它需要独立安全审查和客户端验收，不能把 Registry 收录当作自动安装授权。

### 8.3 Registry 社区插件收录

正式流程：

1. 发布独立语言服务器 tag 和对应 Release，固定插件清单版本并在默认分支提交插件目录。
2. 使用 `gh api repos/lifei6671/winc-gomod-lsp` 获取真实 owner_id/repository_id，读取完整提交 SHA。
3. 向 DEEIX-AI/winc-registry 提交 `plugins/lifei6671.go-mod-lsp.toml`（首次只提交注册文件，不手动编辑 index.json）。
4. PR 说明仓库链接、固定提交、权限清单、外部 Go CLI/服务器依赖、安装指引和兼容性证据；等待维护者审核收录。

v0.1.0 的[注册文件](registry/plugins/lifei6671.go-mod-lsp.toml)固定到标签对应的提交，使用 GitHub 返回的两个数字 ID。注册文件和[审核说明](registry/pr-body.zh-CN.md)保存在插件目录之外。Registry 从固定提交的 GitHub 源码归档中提取 `plugins/winc`，由工具计算目录摘要。Release 的插件 ZIP 用于手动安装，有独立的文件校验和。详见 [P6 验证记录](p6-validation.md)。

社区插件的更新需要更新 version、commit 后重新提交 PR。插件自身版本与服务器版本首版保持同步，README 记载兼容矩阵；后续如需独立版本，必须明确定义兼容范围。Registry 不会替代二进制更新机制；插件不能静默升级服务器或启动未获信任的其他程序。

## 9. 配置、日志与安全

### 9.1 配置建议

最小配置项及初始值：autoCheck=true、includeIndirect=false、prerelease=auto、interval=30m、queryTimeout=60s、maxConcurrentQueries=2、goBinary=PATH 查找。提供明确优先级：进程明确配置 > 编辑器传入配置（经兼容验证） > 默认值。无真实读取路径的配置不出现在正式 README。

P2 已接入进程变量 `GOMOD_LSP_AUTO_CHECK=false`，只关闭自动触发，仍允许主动检查。其他查询参数使用表中固定默认值。保留 `example.com/winc-p0` 作为离线测试模块。

### 9.2 安全要求

- Go 及 gomod-lsp 子进程均使用 exec.CommandContext 或等效 argv 接口，不使用 shell 拼接；只执行已确认的 Go binary 与固定子命令。验证模块路径、语义化版本、文件 URI、workspace 边界；不接受任意 CLI 参数、命令或环境注入。
- 默认尊重用户 Go 私有模块规则和认证，不将模块路径、私有仓库、凭据发送到额外服务，不做遥测。日志脱敏，不输出 token、带认证 URL、完整环境变量或私有模块内容。
- Go CLI 的代理、模块缓存、认证机制属于 Go 自身行为；不关闭 TLS、证书校验或 GOSUMDB 来兜底联网失败。
- 每次操作使用独立随机临时目录，副本用 `O_EXCL` 和 0600 权限创建。命令正常结束、失败、超时及取消时，按文件身份清理自己的副本，关闭目录句柄后只删除同一空目录。遇到替换或额外文件时保留外来内容并报告 CLEANUP_FAILED。进程被强制终止可能留下系统临时目录，不自动扫描删除。
- 查询自动执行与升级显式执行隔离；升级从快照到应用全过程校验，禁止后台修改真实模块文件。
- 依赖版本更新可能破坏兼容性，即使是补丁版本；UI 与文档不承诺更新可以直接上线。

### 9.3 日志与可观测性

日志仅写 stderr，禁止 stdout 调试输出污染 LSP 帧。提供错误码、事件、耗时、cache hit、取消原因及服务版本信息，默认不输出每次请求的原始 JSON。调试日志需用户主动开启。为查询耗时、进程退出、缓存命中等保留本地可测试指标，无须接入外部监控系统。

## 10. 测试与发布

### 10.1 自动测试

- 模块解析：单行/块式 require、Tab、CRLF、非 ASCII 注释、合法带引号 path、语法错误、重复注释、indirect、replace、exclude、v0、伪版本、预发布、+incompatible、/v2。
- 位置映射：UTF-16/UTF-32、行尾和独占区间、增删行后重新匹配、旧提示 revision 冲突。
- 版本策略：声明版本与选中版本不同、撤回/废弃、跳过替换模块、跨主版本及排除版本、无更新与未知状态区别。
- Go CLI：多个连续 JSON object、部分结果、超时、非 0 退出、代理离线、本地工具链不足、相对 replace、vendor、go.work 环境、路径空格；使用本地测试代理和临时模块目录，测试不依赖公网。
- 缓存调度：同一 key 只运行一次、TTL 命中过期、手动刷新、失败退避、跨仓库隔离、配置变更与关闭文档取消。
- LSP：stdio 收发、多个消息帧、init/shutdown、请求取消、服务端 refresh、代码操作白名单、版本化 WorkspaceEdit、客户端拒绝与部分应用。
- 升级：在测试代理中通过固定版本完成计划，原始磁盘文件检查查询前后 SHA-256 一致；计划过期、go.sum 缺失、其他直接依赖变化、Go/toolchain 变化、go CLI 失败时原文件不被服务器覆盖。

### 10.2 CI 与 Release

CI：Windows、macOS、Linux 矩阵运行 `go test ./...`、`go vet ./...`；支持平台运行 race 测试；检查 gofmt、插件清单、必要文件及引用路径。通过固定测试数据，不依赖公网包版本是否刚好更新。固定 Go 与 Action 依赖版本，最小 GitHub Actions 权限。

Release：以经测试的 `vX.Y.Z` tag 为唯一发行入口，使用 GoReleaser 或简洁的 Go 构建脚本产出 Windows amd64/arm64、macOS amd64/arm64、Linux amd64/arm64（平台实际跑通后再宣称支持）；原则上纯 Go 且 CGO_ENABLED=0，使用 zip 或 tar.gz，附 SHA256SUMS、版本信息和变更日志。构建成功不等于每个架构实机兼容，发布说明列出测试覆盖的环境。

P5 采用 `go run ./scripts/dist` 和独立插件 ZIP。默认输出到新目录 dist/p5，供本地验证。CI 固定 Go 1.27.5，三系统测试全部通过后构建，只有匹配清单、服务器版本和 HEAD 的正式版本 tag 推送才保留候选制品供审核。工作流仅有 contents: read 权限，不创建 Release。正式发布前补实机记录和发行说明，发布操作需另行授权。

### 10.3 Winc 手工验收清单

- [ ] Winc 安装版本、系统、架构、插件版本、服务器版本可追溯。
- [ ] 插件开启后普通 .go 文件及现有 gopls、Go 工具栏行为不变。
- [ ] 打开 go.mod 能很快返回编辑器控制权，后台查询后提示正确，等待期间能编辑。
- [ ] 打开第二个模块，跨文件只显示各自候选；间接依赖开关生效（如已实现）。
- [ ] 双击只改版本 token，注释及其他文本不变，撤销可用，不改 go.sum。
- [ ] 完整升级由明确代码操作触发，Go 求解结果和已有 go.sum 更新正确；未保存文件、过期提示、拒绝和冲突不覆盖用户内容。
- [ ] 离线、Go 不存在、代理错误、无更新四类状态不会混淆。
- [ ] 不同平台路径（含空格、中文、Windows 盘符）可正常工作。
- [ ] 关闭文件或编辑器后进程与临时文件可回收；持续打开和编辑不会无限增加子进程。
- [ ] 新用户按 README 安装服务器并从本地安装插件成功，无需修改 Winc 源码。
- [ ] Registry 运行时校验、固定版本及提交信息正确；提交前确认仓库真实公开状态。

性能预算（首版目标，需通过测试量化）：热缓存的 inlayHint 请求在参考机器不含网络情况下 P95 ≤ 50ms；网络检查异步、单模块最多一个查询、全局并发上限 2；10 个普通 go.mod 连续打开/关闭无持续进程或临时文件堆积。冷启动和网络时延记录实际环境，不虚报为固定秒数。

## 11. 实施任务与完成标准

按如下顺序实现，前置验证未通过不得依赖后续未经证实的宿主功能。

| 任务 | 交付物 | 完成标准 |
| --- | --- | --- |
| P0 Winc 能力验证 | 最小 stdio LSP、plugin.json、固定提示样例、兼容性记录 | V01-V07 中核心 V02-V04 通过；完整升级门槛单独标记 |
| P1 Go 模块解析 | document/modfile 包、位置映射、测试 | 精确定位版本 token，错误文本不产生修改 |
| P2 版本查询 | gocli/update 包、官方模块语义、缓存调度、固定代理夹具 | 异步查询可靠，真实 go.mod/go.sum 查询前后哈希一致 |
| P3 行内体验 | inlayHint、tooltip、refresh、双击版本修改 | 修改、撤销、保存、重新检查闭环；过期提示安全 |
| P4 完整升级 | codeAction、执行命令、隔离计划、WorkspaceEdit、冲突/错误处理 | P0 V05 通过后完成；既有两文件验证，失败不自动覆盖用户内容 |
| P5 工程交付 | 三平台 CI、Release、README、安装验证、插件包 | 独立安装和回归报告可复现 |
| P6 社区收录 | Registry 注册 PR、版本固定、审核材料 | 仅在正式兼容证据完成后提交，收录结果单独记录 |

每个任务按设计冻结 → 增量实施 → 测试证据 → 代码审查 → 验收推进。验收不能以代码编译成功代替真实 Winc 交互测试。首个可交付里程碑是 P0-P3（行内版本提醒与双击修改声明），P4-P6 是 v0.1 的完整产品化交付；P4 未通过时须明确标记能力边界。

## 12. 参考资料

- Winc Registry 插件规范：https://github.com/DEEIX-AI/winc-registry/blob/main/docs/plugins/README.zh-CN.md
- 社区插件收录及更新：https://github.com/DEEIX-AI/winc-registry/blob/main/.github/CONTRIBUTING.zh-CN.md
- Registry 清单 Schema：https://github.com/DEEIX-AI/winc-registry/blob/main/schemas/plugin.schema.json
- Winc 客户端清单 Schema：https://github.com/DEEIX-AI/Winc/blob/dev/crates/winc-config/plugin.schema.json
- Winc Go 官方插件：https://github.com/DEEIX-AI/winc-plugins/blob/main/plugins/go/plugin.json
- Winc 内联提示、双击修改与 refresh 实现：https://github.com/DEEIX-AI/Winc/blob/dev/crates/winc-app/src/app/lsp/inlays.rs
- Winc 代码操作实现：https://github.com/DEEIX-AI/Winc/blob/dev/crates/winc-app/src/app/lsp/actions.rs
- Winc 语言识别规则：https://github.com/DEEIX-AI/Winc/blob/dev/crates/winc-syntax/src/lang.rs
- Go 模块参考（go list、go get、-modfile 等）：https://go.dev/ref/mod
- Go 依赖管理：https://go.dev/doc/modules/managing-dependencies
- Go 模块文件解析：https://pkg.go.dev/golang.org/x/mod/modfile
- Go 语义化版本：https://pkg.go.dev/golang.org/x/mod/semver
- LSP 规范：https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/
