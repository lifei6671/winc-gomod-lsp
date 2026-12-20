# P6 社区插件收录准备

2026-12-19，v0.1.0 已被[官方索引](https://github.com/DEEIX-AI/winc-registry/blob/main/index.json)收录，状态为 `active`。[Winc Registry PR #10](https://github.com/DEEIX-AI/winc-registry/pull/10) 的提交和待审核过程保留在下文。0.1.1 仍是本地预览版。

## 提交与官方 CI

- 提交前确认官方 `main` 仍为 `903edcff99fdcd4fa48b86b987f3792c35892f63`。再次运行下文的注册检查、来源审核、增量构建和验证，结果与本地审核报告一致。GitHub 源码归档中的四个文件与 v0.1.0 发行包相符。
- 从 `lifei6671:dev/register-go-mod-lsp` 向 `DEEIX-AI:main` 提交[注册文件](https://github.com/DEEIX-AI/winc-registry/pull/10/files)。[提交 f270af1](https://github.com/lifei6671/winc-registry/commit/f270af1972a1f6f9d29b461c20685080f3df8fd7)仅新增一个文件、六行。已核对远端文件 Git 对象和 PR 正文，与本项目 `4d18118` 中的材料一致。
- 2026-12-19 15:56:50（北京时间），GitHub 记录了 `ready_for_review` 事件，PR 状态为 `open`、`draft=false`。转为待审核后再次查询，[Registry checks](https://github.com/DEEIX-AI/winc-registry/actions/runs/50461092188) 仍为 `action_required`，等待官方维护者批准来自 fork 的工作流。任务数为 0，`Registry check` 和 `Registration review` 均未启动。下文结果仅代表本地验证。

## 待审材料

| 材料 | 用途 |
| --- | --- |
| [lifei6671.go-mod-lsp.toml](registry/plugins/lifei6671.go-mod-lsp.toml) | 唯一需要复制到 Registry 的文件，目标为 `plugins/lifei6671.go-mod-lsp.toml` |
| [中文 PR 正文](registry/pr-body.zh-CN.md) | 按[官方模板](https://github.com/DEEIX-AI/winc-registry/blob/903edcff99fdcd4fa48b86b987f3792c35892f63/.github/pull_request_template.md)整理，建议标题为“首次收录 Go Module Assistant 0.1.0” |
| [本地审核工具输出](evidence/p6/review.json) | 一项新增，`manual=true`，`process=true`，由维护者审核 |

按[首次收录指南](https://github.com/DEEIX-AI/winc-registry/blob/903edcff99fdcd4fa48b86b987f3792c35892f63/.github/CONTRIBUTING.zh-CN.md)和[插件规范](https://github.com/DEEIX-AI/winc-registry/blob/903edcff99fdcd4fa48b86b987f3792c35892f63/docs/plugins/README.zh-CN.md)审查。保留已发布目录及命令权限，未额外声明作者。官方规范要求有明确署名依据，仓库所有权不单独作为依据。索引由官方自动生成，申请中不附加索引、服务器、ZIP、说明文档或审核报告。

## 来源及兼容性

- `gh api repos/lifei6671/winc-gomod-lsp` 确认仓库公开、未归档。所有者 ID 为 `3665700`，仓库 ID 为 `1502037735`。首次核验时，`git ls-remote` 显示 `master` 与 `v0.1.0^{}` 均指向 [577fa2d488445965d30cd266e293ad5a45b46aeb](https://github.com/lifei6671/winc-gomod-lsp/commit/577fa2d488445965d30cd266e293ad5a45b46aeb)。登记固定到该发布提交，后续文档提交不改变登记版本。可用 `git merge-base --is-ancestor 'v0.1.0^{commit}' origin/master` 复核提交仍在默认分支历史中。
- [上游目录](https://github.com/lifei6671/winc-gomod-lsp/tree/577fa2d488445965d30cd266e293ad5a45b46aeb/plugins/winc)具备清单、英中 README 和 MIT 许可证。仅启动 `gomod-lsp --stdio`。服务器和 Go 需单独安装，工具调用、私有模块网络访问、缓存写入、双文件保护及升级限制见[审核说明](registry/pr-body.zh-CN.md)。
- [正式 Release](https://github.com/lifei6671/winc-gomod-lsp/releases/tag/v0.1.0) 已发布。[标签 CI](https://github.com/lifei6671/winc-gomod-lsp/actions/runs/50442652231) 三系统测试及打包通过。重新下载插件和 Windows amd64 服务器，按 `SHA256SUMS` 核验，通过 `git hash-object --no-filters` 对比插件与固定提交的四个文件。官方 Winc 0.3.798 对解压目录执行 `winc plugin check`，0 错误、0 警告。
- `gomod-lsp --version` 输出 `gomod-lsp 0.1.0 go1.27.5 windows/amd64`。服务器可执行文件 SHA-256 为 `b08e0dea1ae3e36bb26343e3d313b843c9705d3460a49c8c77c7af7d1ef830a6`，与[语义高亮实机证据](semantic-validation.md)一致。服务器 ZIP 内发行说明已更新，因此比较解压后的程序。沿用 [P5 兼容性边界](p5-validation.md)，未验证官方商店安装、macOS 或 Linux 的 Winc GUI。官方 Winc 完整升级仍禁用。

## 官方工具复核

使用 WSL2 Ubuntu 22.04、CPython 3.12.16 和 Registry 的 `registry/requirements.txt`。在两个独立的临时 Git 副本中按[校验工作流](https://github.com/DEEIX-AI/winc-registry/blob/903edcff99fdcd4fa48b86b987f3792c35892f63/.github/workflows/validate.yml)模拟。`base` 是未修改的官方 `main`，`proposal` 同基线，仅暂存上述 TOML。未修改官方远端。

复核时从本项目根目录运行以下 Bash 命令。需有 Git、Python ≥ 3.11.4 和具备公开仓库读取权限的 `GH_TOKEN`。以下命令固定本次基线，检查新版规则时改用当时的 `main` 提交。

```bash
set -eu
src="$PWD/docs/registry/plugins/lifei6671.go-mod-lsp.toml"
work=$(mktemp -d)
cd "$work"
git clone https://github.com/DEEIX-AI/winc-registry.git base
git -C base checkout --detach 903edcff99fdcd4fa48b86b987f3792c35892f63
git clone --no-hardlinks base proposal
cp "$src" proposal/plugins/
git -C proposal add -- plugins/lifei6671.go-mod-lsp.toml
git -C proposal diff --cached --name-status
python3 -m venv venv
py="$work/venv/bin/python"
"$py" -m pip install -r base/registry/requirements.txt
cd base
"$py" -m registry check --incremental --directory "$work/proposal/plugins"
REGISTRY_REVIEW_PATH="$work/review.json" "$py" -m registry review --incremental --candidate "$work/proposal/plugins"
cd ../proposal
"$py" -m registry check
SOURCE_DATE_EPOCH=$(git log -1 --format=%ct) "$py" -m registry build --incremental
digest=$(sha256sum dist/plugins/v1/index.json | cut -d' ' -f1)
"$py" -m registry verify --incremental --sha256 "$digest"
```

两次 `check` 均退出 0。`review` 核实来源身份、默认分支历史和插件目录，社区新增 1 项，复用 42 项，下架 0 项。`build` 仅在临时目录生成候选索引。`verify` 通过，共 43 项。按[官方摘要规则](https://github.com/DEEIX-AI/winc-registry/blob/903edcff99fdcd4fa48b86b987f3792c35892f63/docs/publication.zh-CN.md#索引格式)，从候选项的 [download.url](https://codeload.github.com/lifei6671/winc-gomod-lsp/zip/577fa2d488445965d30cd266e293ad5a45b46aeb) 下载源码，调用 `registry.catalog.verify_archive` 验证 4 个文件。详情中的逐文件摘要与 Release 插件 ZIP 解压结果全部一致。

| 本次校验对象 | SHA-256 |
| --- | --- |
| TOML 原始文件 | `841461b8b1190f36d874edd756c102ebc18a88f3f250df4858935fd19926e2a5` |
| 源目录 `download.filesSha256` | `53102506df5a691f7dfaa4c9db26d483b11e24daea7511e74091deea687a7714` |
| 插件详情 `detailSha256` | `76ebeb362478edf32bf978b8edb1fc21b4aaebee4ab89787312beb985de26396` |
| 本地候选索引 | `2b5eea378fcf960a47f08c1e02ad2750a556aafd521c635affe1fe31f41b9662` |
| Release 插件 ZIP | `61680dfed20cf84c690e832a6b2350e064397e619fdbd677cec53516ae57e54c` |

反例均使用独立副本。为同一目录增加另一份注册文件，`registry check` 拒绝重复来源。仅保留内容为 `{}` 的清单构造残缺源码包，`verify_archive` 拒绝与详情不一致的文件集。审查确认候选差异仅有六行 TOML，未引入新权限、安装命令或运行时依赖。

本项目执行 `go test -count=1 -run 'TestPlugin|TestRefuse' -v ./scripts/dist`，三个测试均通过。另核对设计清单与实际 JSON、登记字段与标签、审核报告、文档相对链接及正文引用的发布文件。`git diff --check` 通过，插件目录、服务器和打包代码相对 v0.1.0 无差异。
