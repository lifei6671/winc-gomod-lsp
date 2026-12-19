# P3 内联提示和双击编辑验收

2026-12-18，Windows amd64，Winc 0.3.601，插件 0.1.0，gomod-lsp 0.1.0-p3，Go 1.27.5。**P3 在已测范围内通过。** 真实候选来自本地代理与官方 Go CLI。完整依赖升级仍受 [P0 V05](p0-validation.md) 限制。

![最终构建中的内联更新与悬停](evidence/p3/final-hover.jpg)

## 客户端与数据

使用已安装 Winc 的便携副本，独立 data、PATH、GOMODCACHE 和测试工作区。由于同名应用的窗口识别冲突，验证使用 WincP3.exe，源程序和副本的 SHA-256 均为 `73757942B89AF7804E5642C2B9307DDCD7B87BA6B666CDEC701C92148D6015C6`。用户在[插件页](evidence/p3/enabled.jpg)批准启动 gomod-lsp。确认测试实例 PID 49368 启动了独立服务器 PID 10796，没有替换个人实例正在使用的程序。

可按[根 README](../README.md)复制[两个临时模块](../testdata/modules/p3/)和使用[固定代理](../testdata/proxy/)。实机实例的测试环境使用本地 file 代理、GOVCS=*:off 和 GOSUMDB=off。README 的示例只给 example.com 设置 GONOSUMDB，实测也可返回相同候选。两份 go.sum 预置了当前版本和目标版本的 go.mod 校验和，以验证保存后的成功复查。普通项目若缺目标校验和则会报告 SUM_REQUIRED，双击不会填补它。

## 真实 Winc 验收

| 步骤 | 实际观察 |
| --- | --- |
| 打开与悬停 | [alpha](evidence/p3/alpha.jpg) 的带引号版本后显示 ↑ v1.2.0，间接依赖无提示。[悬停](evidence/p3/hover.jpg)说明次版本、当前版本撤回、时间、双击范围与后续操作。[服务器日志](evidence/p3/open-log.jpg)第 1–8 行确认 UTF-32、sample=false、真实查询、一次提示和刷新应答。 |
| 双击 | [首帧](evidence/p3/edit-frame.jpg)中声明变为 "v1.2.0"，标签变脏。[刷新后](evidence/p3/edited.jpg)原提示消失。读取 Winc 测试副本的未保存备份，去掉元数据首行后逐字符等于仅替换带引号版本的预期全文，包含缩进、中文、emoji、行尾旧版本与其他声明。四个原文件哈希未变。 |
| 撤销 | 一次 [Ctrl+Z](evidence/p3/undo.jpg) 恢复 "v1.0.0" 及干净状态。[提示恢复](evidence/p3/restored.jpg)，日志第 20 行显示缓存命中。 |
| 过期保护 | 在版本后换行，Winc [短暂移动旧提示](evidence/p3/split-frame.jpg)，刷新后[双击原位置只选中注释](evidence/p3/stale.jpg)。最终构建复测，在引号内换行造成[语法错误](evidence/p3/invalid.jpg)时不再显示提示，[撤销后恢复](evidence/p3/repaired.jpg)。 |
| 保存复查 | 再次双击后[保存 alpha](evidence/p3/saved.jpg)，[日志](evidence/p3/save-log.jpg)第 46–49 行显示 didSave version=6、generation=7、hit=false、两项查询成功、刷新应答及零条提示。[悬停更新为 v1.2.0 未发现可用更新](evidence/p3/rechecked.jpg)。撤销并保存后恢复初始哈希。 |
| 多模块 | [beta](evidence/p3/beta.jpg) 仅显示 other 的 ↑ v0.2.0，[悬停说明 v0 风险](evidence/p3/beta-hover.jpg)。[双击后](evidence/p3/beta-edited.jpg)备份等于只改 other 版本的预期全文。保留 beta 脏状态[切回 alpha](evidence/p3/isolated.jpg)，alpha 仍只显示 lib 的 ↑ v1.2.0。返回 beta，[撤销后提示恢复](evidence/p3/beta-restored.jpg)。 |
| Windows 换行 | 复制 alpha，将模块名改为 example.com/crlf 并改用 CRLF。[打开](evidence/p3/crlf.jpg)、[双击后保存](evidence/p3/crlf-saved.jpg)均正常。实测文件 SHA-256 与仅替换版本且保留 CRLF 的预期字节完全一致。 |

### 文件校验

| 文件与阶段 | SHA-256 |
| --- | --- |
| alpha/go.mod 初值及还原后 | `5187C7B76C2B3E73A85C1191776F342EE32B91A76ED67C76F27E0E780D531C8F` |
| alpha/go.mod 用户操作路径保存 v1.2.0 后 | `3EC1F26BC163FA204E755F6973227FB9532C9B3B0C4859C8E2D9C1C9F6D455AB` |
| beta/go.mod 全程 | `58D2C9CD1CF8D4A1CD651257A20D06D943169BA29FEEC161F7D0795522D7C88C` |
| crlf/go.mod 保存后的预期和实测 | `F579BA420456A7A330AF3E1B858C238B15EAC0C3DE38A020B0FFB370CD3B8860` |
| 三份 go.sum 均保持初值 | `39DD3EF51DA1FF97677CE22456E9466FEA5ADE1ADD82A4D6E19A0A963E771299` |

## 自动化测试与审查

```powershell
$env:GOPROXY = 'off'
gofmt -l cmd internal
go mod verify
go test -count=1 -cover ./...
go vet ./...
go test -race -count=1 ./...
go build -o dist/p3/gomod-lsp.exe ./cmd/gomod-lsp
winc plugin check plugins/winc
```

- Windows 全部通过，gofmt 无输出，模块校验成功，vet 和 race 退出 0。覆盖率为 lsp 88.3%、update 92.6%、gocli 81.5%、document 96.3%、modfile 93.2%。插件校验 0 错误，Winc 忽略 manifestVersion、type、license 的 3 条原有警告仍在。
- 以 GOOS=linux、GOARCH=amd64、CGO_ENABLED=0 执行 `go test -c -o <临时目录>/ ./internal/...`，在 WSL2 Ubuntu-22.04 各包目录运行五个 Linux 测试程序，全部通过。Windows 普通符号链接权限受限，Linux 覆盖该场景。Windows 联接测试只在 Windows 运行。
- `TestRealHints` 用本机 HTTP 代理和真实 go list 一次返回两项，验证 UTF-32、CRLF、Tab、引号、范围边界、悬停与 tooltip 一致、解析失败时刷新。`TestHintIsolationAndUndo` 验证 UTF-16、两个文档的独立候选、关闭、编辑和撤销。首测用固定列 25 查询较长路径，实际没有命中版本，改为两个样例版本内部的列 27 后通过。
- `TestHintGuards` 覆盖 TTL 边界、刷新中、失败保留旧数据、候选过滤、声明路径或版本不匹配、补丁类型、MVS 和废弃说明。`TestAsyncCheckAndSave` 增加保存最新版本后零提示的断言。
- 独立进程通过 stdio 打开 alpha，连续 100 次请求都返回一条 ↑ v1.2.0，UTF-32 零基行 5、列 [19,27)，新值含引号。P95 为 **0.085 ms**，低于 50 ms 目标。只测本机热缓存协议往返，不包含网络和绘制。[实测输出](evidence/p3/stdio.log)记录语法错误后零提示、退出码与哈希。

审查时将快照失效后的刷新提取到统一入口，补齐同步参数错误、文件失效和解析失败等无法等待下一次成功查询的路径。双击只返回当前文档的一条 TextEdit，无 Go 升级命令或跨文件操作。客户端支持刷新时，手动检查、文档替换与到期会请求刷新。TTL 判定使用受控时间测试，未在 GUI 中等待 30 分钟。

## 已知边界

Winc 可以在刷新抵达前短暂显示旧提示。标准内联编辑没有双击时回调服务器的机制，不能保证已经发出的编辑在刷新前绝对不会被点击。实测覆盖了刷新后旧位置和无效文档。macOS、Linux 图形客户端及其他 Winc 版本未实测。P4 仍需先解决未保存 go.sum 冲突。
