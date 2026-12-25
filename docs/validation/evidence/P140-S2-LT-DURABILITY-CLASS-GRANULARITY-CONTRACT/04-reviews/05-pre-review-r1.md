# P140 ⑤ 预审报告（r1）—— `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`

- 角色：⑤ 预审员（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，只读；本报告为唯一写入产物）
- 日期：2026-12-26 · 仓库 `d:\LZProjects\prfrail`（HEAD = origin/main = `886a206`）
- 输入：停点 1 裁定、① 方案书 r1、当前 CONTRACTS CN/EN（对照 HEAD 版）、`02-contract/` 差异与修订记录、③ 报告、台账 / ADR-066 / DEV_PLAN、P139 报告、解析器五个只读源文件、准则 §4.2/§4.3
- 核验方式：全部结论基于本员对磁盘的实际读取与独立复算（node 脚本逐字比对、行级 diff、git 读数、门禁实跑），未采信任何报告自述
- 发现计数：**Medium+ 0** · Low 2 · Info 2

## 〇、审查读取清单（实际读取）

1. `02-stop1/02-stop1-ruling.md`（停点 1 裁定全文）
2. `01-plan/01-proposal-r1.md`（方案书全文）
3. `docs/CONTRACTS.md`（工作区 + `git show HEAD:` 版）与 `docs/CONTRACTS_EN.md`（同）
4. `02-contract/contracts.diff` 与 `02-contract/contract-revision-record.md`
5. `03-verify/tester-report.md`
6. `docs/t027/REMAINING_SLICES{,_EN}.md` P140 段（工作区 + HEAD diff）
7. `docs/ADR_REGISTER{,_EN}.md` ADR-066 行、`docs/DEV_PLAN{,_EN}.md` P140 行
8. `docs/validation/p139-s2-lt-durability-slot-evidence.md` §1/§2/§7/§8 关键结论句
9. 解析器（只读）：`agent_runner_replay_store.go`、`agent_runner_replay_store_c6_evidence.go`、`agent_runner_replay_store_windows.go`、`agent_runner_replay_store_launches.go`、`agent_runner_replay_store_terminals.go`、`agent_runner_terminal_publisher.go`
10. `docs/DELIVERY_DIRECTIVE.md` §4.1/§4.2/§4.2.1/§4.2.2/§4.3
11. 证据包 `freedom-list.md`、派单回执 `06-dispatch-receipts/*.json`

## 一、逐项核验

### 1. 停点 1 裁定合规（逐项 PASS）

| 裁定项 | 结论 | 证据（本员独立核验） |
|---|---|---|
| G1 五名闭集落地 | PASS | CN:245 与 EN:239 各含「记录类闭集 = `request-completion`…`terminal-closure`」1 次；与草案第六章去空白逐字一致（CN 核心 593 字符、EN 核心 1316 字符均含于磁盘原文） |
| C6 覆盖 = 前三名 | PASS | 「经本修订扩展后，C6 槽机制证据覆盖的记录类为 `request-completion`、`launch-intent`、`terminal-intent`（即 R/C 槽与 L/T 槽记录文件）」CN/EN 各 1 次 |
| identity/closure 独立门控恒拒 | PASS | CN「其发布门维持独立门控、不受 L/T 槽证据联动」1 次；EN "stay independently gated and are never lifted by L/T slot evidence" 1 次；附件 C 注记「其门控维持独立、恒拒绝直至各自证据覆盖」/ EN "(their gating stays independent and keeps refusing until each has its own evidence)" 各 1 次 |
| 附件 C 表头注记扩展适用、不改表体 | PASS | 行级比对：CN 417 行 / EN 409 行，各恰好 2 行差异（CN 245/310、EN 239/298）；附件 C 表体行（CN 311–322 / EN 299–310）与表头既有规则句逐字未动；无新增附件 |
| R1 解锁边界句守恒 + P141 候选追加 | PASS | 「launch-intent 可发布并允许 spawn」CN 1/1、EN "launch-intent may be published and a spawn allowed" 1/1，且均不在 diff 行内；台账 P141 候选登记追加句 CN「P141 须契约化 launch-intent 允许 spawn 与 launch-identity 未证之间的耦合（identity 发布门独立、恒拒直至各自证据覆盖）」与 EN "P141 must contractually define the coupling…" 各 1 次 |
| 「经本修订扩展后」沿用现行措辞 | PASS | CN 1 次 / EN "after this amendment" 1 次，与 HEAD 旧括注同一短语起点，未改词 |
| R2 兜底句落地且与 P139 逐字一致 | PASS | CN「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」1 次；EN "until production wiring lands, the parser enumeration and gating keep their current wording verbatim and production L/T stays `unproven`" 1 次；P139 报告原文「H-1-A 下生产解析器零改动、生产 L/T 恒 `unproven`；…提升腿维持阻断、本片不代执行」——「生产 L/T 恒 `unproven`」逐字同源、P135 阻断口径（维持现状 ⇒ 不接线 ⇒ 提升腿维持阻断）一致 |
| R3 B7 钉住测试零 diff | PASS | `agent_runner_publication_durability_c6slot_windows_test.go` 与 `agent_runner_publication_durability_p136_windows_test.go` 对 HEAD diff 均为空；`internal/` 全目录 diff 为空 |
| R4 ③ G7-g + CN/EN 逐句等价 | PASS | ③ 已逐锚核（`03-verify/tester-report.md` 必核项 1/3）；本员独立复算 8 个镜像分句全部两侧等量存在、旧括注 CN/EN 均 0 残留 |

### 2. 裁定 b 专项确认 —— **覆盖成立**

**问题**：草案新增「其发布门维持独立门控」（EN "…stay independently gated…"）为现在时陈述，而现实现中 `RecordLaunchIdentity` 与 `RecordLaunchReceipt` 共用 `LaunchPublicationDurability()` 门（`agent_runner_replay_store_launches.go:87/205`）、`RecordTerminalClosure` 与 `RecordTerminalIntent` 共用 `TerminalPublicationDurability()` 门（`agent_runner_replay_store_terminals.go:86/206`）、terminal publisher 三处同门（`agent_runner_terminal_publisher.go:140/271/293`），枚举为 3 值（`agent_runner_replay_store.go:51-57`）。结构上存在「契约五名独立门控 vs 实现同门控」的窗口。

**覆盖成立的四点论证（基于代码证据 + 契约内部一致性）**：
1. **可执行面空真成立**：该句的可执行禁令 =「不受 L/T 槽证据联动 / never lifted by L/T slot evidence」。现实现中不存在任何 L/T 证据条目：`agent_runner_replay_store_c6_evidence.go` 仅含 request-completion 一条（windows && c6slot 构建）；`agent_runner_replay_store_windows.go` 明示「No launch-class evidence exists ⇒ unproven」「No terminal-class evidence exists ⇒ unproven」；默认构建证据集为空。故 `Launch/TerminalPublicationDurability()` 恒 unproven，intent 与 identity/closure 门全部恒拒（fail-closed）——identity/closure 的拒绝不被任何 L/T 证据解除，禁令空真成立，行为面与契约无冲突。
2. **R2 兜底句精确覆盖窗口的两个维度**：「生产接线落地前，解析器枚举与门控维持现状逐字不变」——「解析器枚举」（3 值 vs 五名）与「门控」（同门控 vs 独立门控）正是窗口的全部内容，契约以自身文本显式声明过渡体制，「生产接线落地前」给出边界。与 P137「未激活的平台与激活前的实现维持既有口径逐字不变」同型口径。
3. **结构目标态为 P141 义务**：五名粒度与独立门控是接线后契约目标态；P141 候选登记已载明「identity 发布门独立、恒拒直至各自证据覆盖」为 P141 契约义务，本报告 §8 建议注明（裁定 b 要求）。
4. **契约内部一致性**：C6 覆盖句只覆盖前三名 + identity/closure「须各自证据覆盖」+ R2 兜底句三者自洽；若未来有人将 P139 证据直接接线，将同时违反本修订句与击穿 B7 钉住（`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows` 等，本片零 diff、持续有效），双保险成立。

**反例可证伪性（§4.2.1 第 4 条）**：若删除 R2 兜底句，契约「独立门控」将单独面对同门控实现且无过渡声明 ⇒ 契约-实现不一致失去治理（可 grep「生产接线落地前」计数由 1→0 证伪）；若删除 P141 候选登记追加句，R1 裁定将悬空（可 grep「P141 须契约化」计数由 1→0 证伪）。现两者均为 1，覆盖成立。

**结论：覆盖成立**；「独立门控」句为 **P141 实现义务**，应由 ⑧ 在报告 §8 注明（与裁定 b 一致）。

### 3. ③ 三项 Low 的处置合理性

- **F-1（登记状态滞后）——已闭合，复核 PASS**：台账状态行已同步（CN「停点 1 已裁定（G1 粒度拆分），② 契约修订已执行」、EN "stop point 1 ruled (G1 granularity split), ② contract amendment executed"）；DEV_PLAN CN/EN P140 行均已写「停点 1 已裁定 G1」。块内仅存「待用户裁定」1 处位于**起跑登记历史叙述**（「停点 1 五项候选已报（`02-stop1-candidates.md`，待用户裁定）」）——该处是候选上报时点的正确历史描写，非状态滞后，无需改。
- **F-2（EN "never lifted by" 较 CN「不受…联动」略窄）——维持 Low，非 Medium+ 契约缺陷**：两侧均含结构句（"stay independently gated" ↔ 「维持独立门控」）与禁令句（"never lifted by" ↔ 「不受…联动」）。证据解析器只有「解除」（unproven→proven）一个影响方向，L/T 证据对 identity/closure 门唯一可想象的影响即「解除拒绝」，EN 禁令已覆盖全部影响方向 ⇒ 可执行语义等价，无 CN 断言 X / EN 断言 Y 的实质分歧（§4.3「双语失配」不适用）。且该句系用户裁定「修订草案全文按 01-proposal-r1 第六章 / 第七章执行」的原文，本片改文须推翻裁定 ⇒ **本片不整改**；建议在 P141 或后续修订中统一为 "are not coupled to L/T slot evidence"（记录，可延后）。
- **F-3（「记录类闭集」与「及其它记录类」措辞张力）——维持 Low**：「闭集五名」定义记录类全集，「不在本覆盖范围」陈述的是 C6 **覆盖范围**（覆盖 ⊆ 全集），「及其它记录类」为沿用句的防御性兜底（覆盖未来修订可能新增的记录类），不构成事实错误、不影响任何判据。**本片不整改**（同 F-2，系裁定执行原文）。

### 4. 守恒句与越界（PASS）

- 行级守恒：CN 417 行 / EN 409 行均与 HEAD 同长，恰好 2 行差异（CN 245、310；EN 239、298）；`git diff --numstat` 对称 `2/2`。
- 守恒句逐字未改：三要件本体句、三态口径句、升级解锁边界句（含 spawn 句）、B3b 分级句、C6 段既有句、launch 回执段与终局发布段既有句（「identity 缺失表示 launch 身份未证」「无 terminal-intent 的 C 是孤儿」）、附件 C 表体与规则句均不在差异行内。
- 越界零 diff：`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99 仍在位）、门表 `docs/validation/s1-exit{,_EN}.md`、`schemas/` + `testdata/`（零改动；「fixtures（157）」为自 P128 沿用的历史冻结口径数字，本片以零 diff 为操作面）、`tools/gates/**`、`internal/**`、P136/P139 冻结证据与报告对、B7 钉住测试、sessbridge 全部零 diff；porcelain 仅 8 个已跟踪文档 + 15 个证据包未跟踪件。

### 5. CN/EN 逐句等价与编码/门禁预检（PASS）

- numstat 严格对称（CN 2/2 = EN 2/2；台账 28/0 = 28/0；ADR 1/0 = 1/0；DEV_PLAN 1/0 = 1/0）。
- G4b（本员实跑 `--check=G4b --scope=tree`）：`PASS G4b CJK diff minus whitelist :: newCjk=509 unknown=[]`，`TOTAL_FAIL=0`（changed=25 较 ③ 读数多 2，系本员置于 `tmp/` 的核验脚本，用毕即清，不影响判定）。
- G6-4：8 个修改文档新增行合计 64 行，`\d{2,}\s*行` 命中 0。
- 编码：CONTRACTS CN/EN、台账、ADR、DEV_PLAN 及证据包 `.md` 全部 UTF-8 **with BOM + LF**；回执 `.json` 与 `contracts.diff` 无 BOM + LF；`git diff --check` 无输出。
- `02-contract/contracts.diff` 与 `git diff HEAD -- docs/CONTRACTS{,_EN}.md` 归一后逐字符一致（44,696 字符）。

### 6. P79 型安全评审关系（不需）

本片为协议修订类 docs-only：零生产代码、零运行时行为、零权限/ACL/信任边界/秘密供给面改动。不触安全信任边界 ⇒ **不需 P79 型安全评审**，不报「停报」。与方案书 §8 与台账 P140 段口径一致。

## 二、发现清单

| 编号 | 级别 | 证据（file:line 或唯一串） | 影响 | 必需处置 |
|---|---|---|---|---|
| L-1 | Low | `docs/CONTRACTS.md:245`「其发布门维持独立门控、**不受 L/T 槽证据联动**」vs `docs/CONTRACTS_EN.md:239` "…**never lifted by L/T slot evidence**" | 措辞粒度差异；可执行语义等价（见一.3 F-2 论证），不改变任何契约义务 | 记录，本片不整改（裁定照草案执行）；建议 P141 或后续修订统一措辞 |
| L-2 | Low | 同句「记录类**闭集** = 五名」与「及其它记录类不在本覆盖范围」 | 防御性兜底措辞张力，无事实错误、无判据影响 | 记录，本片不整改 |
| I-1 | Info | G4b `changed=25`（③ 读数为 23） | 差值 2 = 本员 `tmp/p140-precheck*.js` 临时脚本，属审查环境噪声 | 临时脚本随本报告落盘即清除 |
| I-2 | Info | 「fixtures（157）」为历史冻结口径；`schemas/` 38 + `testdata/` 24 = 62 件，本片零 diff | 仅口径溯源，不影响零改动结论 | 无需处置 |

## 三、结论

- 停点 1 裁定 G1（五名闭集 + 附件 C 表头注记）及连带 R1–R4 全部按裁定与草案逐字落地；裁定 b 的「独立门控 vs 同门控」窗口由 R2 兜底句**覆盖成立**（本句为 P141 实现义务，建议 ⑧ 在报告 §8 注明）；③ 三项 Low 处置合理（F-1 已闭合；F-2/F-3 维持 Low、本片不整改）；守恒句与受保护面零 diff；CN/EN 逐句等价、numstat 对称、G4b/G6-4/BOM+LF 全部通过；不触安全信任边界，不需 P79 型评审。
- **Medium+ 数量 = 0**（2 Low + 2 Info，均记录在案、可延后）。

PRE-REVIEW: PASS
