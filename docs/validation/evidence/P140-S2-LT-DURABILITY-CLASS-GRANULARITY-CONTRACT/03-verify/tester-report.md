TEST: PASS WITH FINDINGS

# P140 ③ 契约事实核对报告 —— `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`

- 切片：`S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`（P140）· 协议修订类 docs-only · M · 中高风险
- 角色：③ `prfrail-tester`（契约事实核对，G7-g 必派；只读核验，未改动 CONTRACTS / 生产代码 / 测试 / 登记）
- 日期：2026-12-26 · 仓库：`d:\LZProjects\prfrail`（HEAD = `886a206`，与 origin/main 一致）
- 输入：停点 1 裁定 `02-stop1/02-stop1-ruling.md`、① 方案书 `01-plan/01-proposal-r1.md`、当前 `docs/CONTRACTS{,_EN}.md`、修订记录 `02-contract/contract-revision-record.md` 与 `contracts.diff`、台账 / ADR-066 / DEV_PLAN、P139 报告对、参照先例 P137 `03-verify/tester-report.md`、解析器现状（只读）
- 发现计数：Low 3（F-1 / F-2 / F-3）· Medium+ 0 · 阻断 0

## 一、必核项核验表

| 项 | 结论 | 证据 |
|---|---|---|
| 1 两处修订逐项落地且与停点 1 裁定 / 草案一致 | **PASS** | CN `docs/CONTRACTS.md:245` / EN `docs/CONTRACTS_EN.md:239`：括注整体替换，新括注全文与 `01-proposal-r1.md` 第六 / 七章草案去空白逐字一致（CN 612 字符 / 非空白 584；EN 1493 字符）。五名闭集（`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`）在 CN:245 与 EN:239 各出现 2 次（闭集定义 + C6 覆盖句），旧括注「经本修订扩展后，C6 槽机制证据覆盖 R/C 槽记录类与 L/T…」在新文件 0 次（HEAD 1 次；EN 同）。C6 覆盖句 = `request-completion`、`launch-intent`、`terminal-intent` 1 次；identity/closure 不在覆盖 + 「其发布门维持独立门控、不受 L/T 槽证据联动」存在（CN 1 / EN 1 等价句）；「经本修订扩展后」/ "after this amendment" 各 1 次（沿用未改词）；R2 兜底句「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」CN 1 / EN "until production wiring lands … production L/T stays `unproven`" 1，与 P139 报告 `docs/validation/p139-s2-lt-durability-slot-evidence.md:7`「生产 L/T 恒 `unproven`」及 §1「生产 L/T 保持 `unproven`」一致。附件 C 追加句 CN `:310` / EN `:298` 各 1 次，既有「本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算。」（EN 同句）old=1/new=1 逐字守恒；表体行 CN 311–322 / EN 299–310 old==new。解析器现状核对：`agent_runner_replay_store.go:51-57` 枚举三值（request-completion / launch / terminal）；`agent_runner_replay_store_c6_evidence.go:44-52` 仅 1 条 `RecordClassRequestCompletion`（windows && c6slot）；`agent_runner_replay_store_launches.go:87,205` 与 `..._terminals.go:86,206` 现行同门控、`agent_runner_terminal_publisher.go:140,271,293` 用 `TerminalPublicationDurability()` ⇒ R2 兜底句与现状一致；「独立门控 vs 现行同门控」窗口由 R2 覆盖（停点 1 裁定 b）。 |
| 2 守恒句零改动 | **PASS** | `git diff -U0 -- docs/CONTRACTS.md docs/CONTRACTS_EN.md`：CN 仅 `:245`、`:310`，EN 仅 `:239`、`:298`（每文件 2 行变化）；两文件改前后行数均 417 / 409（无行位移）。逐行字符级比对：CN:245 前缀 1495 / 后缀 118 字符逐字一致（仅括注内 294→612 字符）；EN:239 前缀 4419 / 后缀 292 字符一致（911→1493）；CN:310 插入点 160 之后仅追加 134 字符；EN:298 插入点 509 之后仅追加 290 字符。守恒串 old/new 出现次数逐项相等（CN 12 项、EN 9 项）：三态口径 1/1、三要件 (a) 2/2、区分力门 1/1、机制证据 1/1、任一缺失即 `unresolved` 1/1、升级解锁边界句「`RecordRequest` 可发布 R 并返回 `first-dispatch`、launch-intent 可发布并允许 spawn」1/1（EN "launch-intent may be published and a spawn allowed" 1/1）、B3b 分级句 1/1、附件 C 规则句 1/1、「identity 缺失表示 launch 身份未证」1/1（CN:257）、「无 terminal-intent 的 C 是孤儿」1/1（CN:263）；C6 段（CN:247 / EN:241）、launch 回执段（CN:257）、终局发布段（CN:263）与附件 C 表体均不在 diff 内。编码：两文件 UTF-8 BOM + LF（bom=true / crlf=false）；改前 / 改后 SHA256 与 `contract-revision-record.md` 所录一致（`767a9468…` → `28a31bd4…`；`4086c159…` → `f1777697…`）；`02-contract/contracts.diff` 与 `git diff HEAD -- docs/CONTRACTS.md docs/CONTRACTS_EN.md` 归一后逐字符相同（44,695 字符）。 |
| 3 CN/EN 逐句等价 + numstat 对称 | **PASS**（F-2 措辞细节见发现清单） | `git diff --numstat`：`docs/CONTRACTS.md` `2/2`、`docs/CONTRACTS_EN.md` `2/2`（对称）。逐句镜像：① 五名闭集（含 `launches/identity.<launchId>.jsonl` / `terminals/terminal-closure.<requestId>.jsonl` 路径，与 CN:257 / :263 既有写法一致）；② C6 覆盖三名 +「即 R/C 槽与 L/T 槽记录文件」/ "(the R/C slots and the L/T slots)"；③ 互不外推 + 非槽路径观测不得折抵槽取证；④ 按记录类分别判定、不向已满足前置的其它记录类新增拒绝；⑤ identity/closure 不在覆盖 + 发布门独立；⑥ 升级前置清单句（守恒）；⑦ R2 兜底句；⑧ 附件 C 适用对象句。全部逐句等价，唯 ⑤ EN "never lifted by" 较 CN「不受…联动」略窄（F-2，Low）。 |
| 4 越界检查 | **PASS** | `git status --porcelain=v1 -uall`：仅 8 个允许的已跟踪文档修改（`docs/CONTRACTS{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`）+ 15 个未跟踪件（全部位于 `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`）。受保护路径零 diff：`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99 仍为现行版本 token）、门表 `docs/validation/s1-exit{,_EN}.md`、`schemas/`、fixtures（157，全仓 status 无涉）、`tools/gates/**`、`tools/**`、`testdata/`、`internal/**`、P136 / P139 冻结证据与报告对（P136 `docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY`、P139 `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE`）；B7 钉住测试 `internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go` 与 `agent_runner_publication_durability_p136_windows_test.go` 零 diff；`sessbridge` 工作区干净；`git diff --check` 无输出。 |
| 5 登记核验 | **PASS WITH FINDINGS**（F-1） | 台账 P140 段存在（CN `REMAINING_SLICES.md:3624` / EN `:3611`）；停点 1 裁定段存在（CN `:3648` / EN `:3635`）；P141 候选登记存在（CN `:3650` / EN `:3637`），含规定追加句：CN「P141 须契约化 launch-intent 允许 spawn 与 launch-identity 未证之间的耦合（identity 发布门独立、恒拒直至各自证据覆盖）」出现 1 次，EN 对应句 1 次；ADR-066 行存在（`docs/ADR_REGISTER.md:77` / `docs/ADR_REGISTER_EN.md:78`，表格竖线数 6 与上行一致，记录「ADR max 65→66」）；DEV_PLAN P140 行存在（`docs/DEV_PLAN.md:245` / `docs/DEV_PLAN_EN.md:246`）。遗留：状态行 / 停点 1 表行 / DEV_PLAN 仍写「待用户裁定 / pending user ruling」（F-1，Low）。 |
| 6 新文本 G4b / G6-4 预检 | **PASS** | G4b（工具读数）：`GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=23 check=G4b` → `PASS G4b CJK diff minus whitelist :: newCjk=509 unknown=[] (whitelist=65 whitelist-source=worktree)`，`TOTAL_FAIL=0`。G6-4 预检：8 个修改文档新增行合计 64 行（合同 4 + 台账 56 + ADR 2 + DEV_PLAN 2），正则 `\d{2,}\s*行` 命中 0。 |
| 7 残余歧义 / 措辞风险 | **PASS WITH FINDINGS** | F-1（登记状态时点，Low）、F-2（EN "never lifted by" vs CN「不受…联动」，Low）、F-3（「记录类闭集五名」与保留的「及其它记录类」措辞张力，Low）。无 Medium+。 |

## 二、关键读数

| 读数 | 值 |
|---|---|
| `git diff --numstat`（合同对） | `docs/CONTRACTS.md` `+2/-2`；`docs/CONTRACTS_EN.md` `+2/-2` |
| 改动行号 | CN `:245`（记录类覆盖边界句）、`:310`（附件 C 表头注记）；EN `:239`、`:298` |
| 行数守恒 | CN 417 → 417；EN 409 → 409 |
| 新插入片段 | CN 括注内 612 字符（去空白 584）；EN 1493 字符；附件 C 追加句 CN 134 字符、EN 290 字符 |
| 旧 / 新锚句计数 | 旧括注 CN/EN：HEAD 1 → 现 0；「记录类闭集」/ "the closed set of record classes"：0 → 1；「经本修订扩展后」/"after this amendment"：1；R2 兜底句 CN/EN：1；附件 C 新增句 CN/EN：1 |
| 台账 / 登记 numstat | 台账 CN/EN 各 `+28/-0`；ADR CN/EN 各 `+1/-0`；DEV_PLAN CN/EN 各 `+1/-0` |
| G4b（tree） | `newCjk=509 unknown=[] (whitelist=65 whitelist-source=worktree)`，`TOTAL_FAIL=0`，`changed=23` |
| G6-4「数字 + 行」 | 新增行 64，命中 0 |
| 编码 / 哈希 | CONTRACTS 两文件 BOM + LF；SHA256 与修订记录一致；`contracts.diff` 与 `git diff HEAD` 一致 |
| `git diff --check` | exit 0，无输出 |

## 三、发现清单（均为 Low）

- **F-1｜Low（登记时点滞后）**：台账 P140 状态行（CN `docs/t027/REMAINING_SLICES.md:3629`、EN `docs/t027/REMAINING_SLICES_EN.md:3616`）、停点 1 表行（CN `:3633`、EN `:3620`）与 `docs/DEV_PLAN.md:245` / `docs/DEV_PLAN_EN.md:246` 的 P140 行仍写「停点 1 待用户裁定 / pending user ruling」，与同段已落的「停点 1 裁定（2026-12-26…）」（CN `:3648` / EN `:3635`）及 ADR-066 记录存在时点差。影响：不改变登记存在性，也不影响裁定已生效；仅状态字面滞后。建议：由 ⑧ 在后续状态更新（或闭环回写）时同步翻新，或在报告中如实说明启动行保持原样。
- **F-2｜Low（CN/EN 语义粒度）**：`docs/CONTRACTS.md:245`「其发布门维持独立门控、不受 L/T 槽证据联动」与 `docs/CONTRACTS_EN.md:239` "their publication gates stay independently gated and are never lifted by L/T slot evidence"：EN 的 "never lifted by" 仅覆盖「不被解除」，较 CN「不受…联动」（不受耦合/影响）略窄。影响：结合前句 "independently gated" 仍可支撑同一契约意图，不改变覆盖边界结论。建议：由 ⑤ / ⑦ 复核等价口径，或后续修订统一为 "are not coupled to L/T slot evidence"（本片按停点 1 裁定照草案落地，不建议为此改文）。
- **F-3｜Low（闭集措辞张力）**：同句既写「记录类闭集 = 五名」（`docs/CONTRACTS.md:245`；EN "the closed set of record classes"），又保留「`launch-identity`、`terminal-closure` 及其它记录类不在本覆盖范围」（EN "and other record classes are outside this coverage"）。若五名为闭集，则不存在「其它记录类」。影响：属草案 / 既有句沿用，读者可理解为防御性兜底，不构成事实错误。建议：由 ⑤ / ⑦ 确认该措辞解释；如需消歧可在后续修订处理（本片照裁定执行，未改）。

## 四、非发现的下游承接提示（③ 不改写，仅供 ⑤ / ⑧ 记账）

- 停点 1 裁定 b：新增「其发布门维持独立门控」句与现实现「同门控」的窗口由 R2 兜底句覆盖——现状核实成立（见必核项 1 的解析器读数）；待 ⑤ 预审确认，并由 ⑧ 在报告 §8 注明为 P141 实现义务。
- 停点 1 裁定 R1：spawn/identity 耦合列为 P141 契约义务——台账 P141 候选登记已含规定句（CN `:3650` / EN `:3637`）；待 ⑧ 在报告 §8 登记为 P141 承接项。
- 停点 1 裁定 R3：B7 两件钉住测试零 diff（`agent_runner_publication_durability_c6slot_windows_test.go`、`agent_runner_publication_durability_p136_windows_test.go`），随 P141 改钉。
- 本片为 docs-only 零代码：无测试 diff；测试 / 可执行面不适用。

## 五、结论摘要

两处修订（记录类覆盖边界句整体替换 + 附件 C 表头注记追加）已按停点 1 裁定 G1 与 ① 方案书第六 / 七章草案在 `docs/CONTRACTS{,_EN}.md` 落地：五名闭集、C6 覆盖三名、identity/closure 独立门控表述、R2 兜底句与附件 C 适用对象句均存在且 CN/EN 逐句等价；守恒句逐字未改（CN/EN 各仅 2 行变化，numstat 对称 `+2/-2`）；受保护面（准则 v1.99、门表、schemas / fixtures、`tools/gates/**`、`internal/**`、P136 / P139 冻结证据、B7 钉住测试、sessbridge）零 diff；登记完备（台账停点 1 裁定段、P141 候选追加句、ADR-066、DEV_PLAN P140 行）；G4b 读数 `newCjk=509 unknown=[]`、G6-4「数字 + 行」命中 0。残余 3 项均为 Low 级措辞 / 状态时点问题，不构成契约事实错误或阻断。

TEST: DONE
