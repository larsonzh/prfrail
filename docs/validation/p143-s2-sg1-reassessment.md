# P143 报告：S2-SG1-REASSESSMENT（S-G1 重估 · 评估/重评类 · S-M · 中高风险 · 停于 ⑩ 报授权）

- 切片：P143；日期：2026-12-27；类型：评估/重评类 docs-only；规模：S-M；风险：中高风险；分级 `[SLICE]`；探针 0。
- 基线：`HEAD = origin/main = 84a9594a8cf98f1d44ff82e331fd507043599c5e`；准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.99（零改动）。
- 报告对：本件（CN 权威）与 `docs/validation/p143-s2-sg1-reassessment_EN.md`（EN 镜像，逐行同形）。
- 证据包：`docs/validation/evidence/P143-S2-SG1-REASSESSMENT/`（`MANIFEST.md` + `SHA256SUMS.txt`）。

## 1 结论摘要

- 结论形态：**建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）；按 ADR-046 口径不附加 PARTIAL 类中间状态词，不自行判。
- 三因子（真实启动 / 准入证据（经准入的 AI 候选）/ 计费记录）经 P142 新事实逐项复评，**均不成立**（fail-closed 归因，不冒充通过）。
- P122 §4 重评触发条件：前置已满足，但事件 3 / completed / 计费记录未满足、重评所需证据未满足 ⇒ 触发条件未完全发生 ⇒ 不进入可重评面。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、准则 v1.99 均零改动；不宣称 S-G1/S-G8 解锁。
- S-G8 不在本片（P142 已收口）；本片不复算 S-G8 判定式。
- 停点 1 用户裁定（2026-12-27）a–e 已采纳并要求照录边界；审查链 ⑤/⑥/盲审/⑦/GLM batch1 已落盘，待 ⑧b/⑨。

## 2 停点 1 裁定（用户 2026-12-27）

- a 重估方案书：采纳（方案书 §1–§5）——结论 = **建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新；按 ADR-046 口径不附加 PARTIAL 类中间状态词）；三因子均不成立与 P122 §4 触发条件未完全发生照方案书落盘；「前半达成」不得改写为任何中间状态词；⑦ 锁定 = 案 B：`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max M 档 1+2（第 2 次复审收窄输入）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环），取 §7.5 M 档行字面 1+2（承继 ADR-068 同轮裁定口径，同一读法不得作先例），如实标注「历次同类片 P125/P131/P141 按高风险行 1+3/1+4、本片按 M 档行 1+2、预算背景 = 本月 Copilot Max 已用 99%」，不另裁高风险行。
- b 双语等价与守恒计划：采纳（方案书 §8）。
- c 波及面与文档同步清单：采纳（方案书 §9）；ADR-069 必登记；门表 / CONTRACTS / 准则零改动须 ⑨ 机械核对（基线 SHA256 + diff 为空）。
- d 环境确认：确认（方案书 §10；Windows 本机、不开 VM/代理、探针 0、无新提升腿、P135 证据只读引用）。
- e 轮次确认：确认（方案书 §11/§12）——② 默认不派 + 升级条款（仅当触发且须 ADR-069 登记、下不为例、不得作先例）；③ Flash 必派 ≥1（G7-g）；⑤ V4 Pro 1+1；⑥ MAI ≤3 必做；盲审必抽 1（触「身份」、⑦ 前、不附清单、另计 +1、Codex 常规档）；⑦ 案 B；⑧ 实派；GLM ×3 实派；探针 0；全档不得加轮。
- 边界照录：不宣称 S-G1/S-G8 解锁、门表零改动、不改准则（v1.99）、零生产代码、不 commit/push（停于 ⑩ 报授权）、不做 gitee、P135 提升腿不重跑、结论不得自行改判门表状态。
- 裁定后流水线顺序：②（预期不派）→ ③ → ④ → ⑤ → ⑥ → 盲审 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（无人值守）。

## 3 S-G1 重估结论

### 3.1 判据与口径

- 判据句：S-G1 =「CLI 可真实启动经准入的 AI 候选并计费」；状态 = 不通过（Q2=(a) 判据字面）；依据 = P76 §4、ADR-046（`docs/ADR_REGISTER.md` 行号 57）。
- Q2=(a) 判据字面：门级判定严格按判据字面，AT 层成就不自动折算为门级通过；ADR-046 否决 (b) S-G1 折中 PARTIAL，硬边界 = `docs/validation/s1-exit.md` 行号 52 未修正前不得宣告、S-G8 保持 blocked。
- 主锚：`docs/t027/CHECKLIST_v105.md` 行号 159（§四 层 1 条目）；`docs/t027/CHECKLIST_v120.md` 行号 253（S-G1 门行现状照录）；`docs/validation/s1-exit.md` 行号 52 =「核心任务链与 fail-close 场景 | BLOCKED」。
- 门表不引入 S-G 编号体系（S-G1…S-G8 编号定义于 p57 §4.2），本片仅以门表作为零改动范围与字样出处（只读）。
- 历史 PARTIAL 行（s1-exit 行号 56 起的安装包教程 / 演练 / 支持矩阵域）与 S-G1 判定域无映射关系；本片不引用、不复制、不改写，防误读；ADR-046 的「不附加 PARTIAL 类中间状态词」只约束 S-G1 判定句本身。

### 3.2 三因子逐项现状

> 口径隔离：下表三因子属 S-G1 判据句分解（P125 §3.2 口径）；P142 §3 的 P1/P2/P3 属 S-G8 判定式因子，仅作事实读数引用，不直接代入。

| 因子 | P125 §3.2 原口径 | P142 新事实读数 | 当前因子判定 | 证据锚 |
|---|---|---|---|---|
| **真实启动** | 不成立——P2 真实 dispatch 面不可达（Step 6b 冻结先于 Step 8、observeDomain current wrapper、生产无选择面、permit 0、无 run 目录） | 真实 dispatch **前半达成**：permit 认领 ✓、R 发布（payloadLen 1125）、launch-intent 落盘（payloadLen 815）、dedicated spawn 成功（子进程运行）；**后半未达成**：launch-intent→identity 未达成（launch-identity 发布被拒、恒 unproven fail-closed）、无 `identity.*` / `terminal-closure.*`、state-events 终态 FAILED、终局串 = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`、无 completed | **不成立**（启动链止于 launch-identity 拒绝与进程回收，未产生完整 run 闭环；前半达成不折算为成立，fail-closed 归因） | P142 §3.1 P2 条目（行号 45 起）、§3.4 ③ 行（行号 75 起）；证据包 `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/final-error.json`、`run-root/state-events.jsonl`、`run-root/launch-intent.slot`、`slot-payloadlen-reconciliation.md`；tmp 工作集 `tmp/P135-S2-REAL-DISPATCH-PILOT/03-real-dispatch-transcript-rerun-20261226.txt`（只读） |
| **准入证据（经准入的 AI 候选）** | 不成立——无真实 argv 与矩阵对照对象（七项口径 ⑥ 结构性不可执行）；`ai check` 可用性记录不替代 run 级准入证据；窄替代只登记不判通过 | ⑥ = **部分、不判通过**（③ 统一裁定：对比门在真实 argv 上运行并放行；记录源为 gen 离线声明、不构成真实矩阵对照，不改 P3 = 假）；C2 为生产装配路径对离线 `agent-stub.exe` 的真实派发，**非真实 host-auth 候选端到端**；真实 host-auth 候选未验 | **不成立**（无 run 级矩阵对照准入记录；可用性记录不替代 run 级契约） | P142 §3.4 ⑥ 行；P142 ③ 报告 §3（⑥ 判读统一裁定）；P142 §5.1 披露；P124 §4 ⑥ 行（行号 40 起）；P142 证据包 `03-p135-elevated/inputs/` 与 `04-reviews/` 对应件 |
| **计费记录** | 不成立——无 `usage.json`、无 R/C 结算记录（七项口径 ⑤ 结构性不可执行）；`ai check` 计量不替代 run 级契约 | `usage.json` 严格解码 `{"calls":2,"tokens":123,"durationMs":5}` ✓（存在）；`cost-ledger.json` `settledAmountMicros=0` / `unknownReservedAmountMicros=1000`、无 R/C 摘要结算条目（⑤ = **部分、不判通过**）；终局未结算 | **不成立**（结算记录缺失、settled 为 0；usage 存在不构成计费记录，按判据字面不折算局部成就） | P142 §3.4 ⑤ 行、§5.1「终局未结算」（行号 145）；证据包 `run-root/runs/usage.json`、`run-root/cost-ledger.json` |

**三因子合取**：均不成立 ⇒ 判据句「CLI 可真实启动经准入的 AI 候选并计费」不满足 ⇒ **建议维持「不通过」**（建议、待用户裁定、不构成门表更新）。

### 3.3 P122 §4 重评触发条件逐条核查

> 原文（P122 §4，行号 64/65）：触发条件 =「装配身份接线片落地，S-G8 再次复验出现真实 dispatch（permit 认领、R 发布、launch-intent→identity），并出现 completed 与计费记录时，S-G1 进入可重评面」；重评所需证据 =「P3 七项口径全部可执行且通过，含正向 run 端到端 completed 与六事实、计量解码、矩阵对照、三负例；`ai check` 的可用性记录不替代 run 级契约」。

| 条 | 内容 | 现状读数 | 判定 | 证据锚 |
|---|---|---|---|---|
| 前置 | 装配身份接线片落地（P123/P127 在库） | P123 全链身份透传（c0c9014）+ P127 三缺口实现（Gap 1 选择面门禁+管道 / Gap 2 Step 6b 身份感知观测接入 / Gap 3 耐久证据驱动解析）均已闭环入库 | **已满足** | P127 §3.1（行号 69）；P123 事实包（v120 快照 §三） |
| 事件 1 | permit 认领 | P142 真实 dispatch：permit claimed | **已满足** | P142 §3.1 P2 条目；`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/probe-permit6.marker`（`"state":"claimed"`） |
| 事件 2 | R 发布 | R payloadLen 1125（槽位表实测） | **已满足** | P142 §3.1 P2 条目；`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md` |
| 事件 3 | launch-intent→identity | launch-identity 发布被拒、恒 unproven fail-closed；终局串 `spawned process reclaimed (stopped)` | **未满足** | P142 §3.1 P2 条目、§3.4 ③ 行；`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/final-error.json` |
| 结果 1 | completed | 无 completed、无 postflight；state-events 终态 FAILED | **未满足** | P142 §3.4 ③ 行；`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/state-events.jsonl` |
| 结果 2 | 计费记录 | `settledAmountMicros=0`、无 R/C 结算条目；终局未结算 | **未满足** | P142 §3.4 ⑤ 行；`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/cost-ledger.json` |
| 证据口径 | P3 七项全部可执行且通过（重评所需证据） | ① 通过（仅可用性面）、② R-1 不可执行、③ 未通过（fail-closed）、④ 未执行（部分观测）、⑤ 部分、⑥ 部分、⑦ 未执行 ⇒ **无一可判整体通过** | **未满足** | P142 §3.4 七项表（行号 75 起）；P124 §4 承继 |

**总判定**：前置已满足，但事件 3 / completed / 计费记录未满足、重评所需证据未满足 ⇒ **触发条件未完全发生 ⇒ 不进入可重评面 ⇒ 建议维持「不通过」**（建议、待用户裁定、不构成门表更新）。

**风险标注**：事件 1/2 的「已满足」只表示该事件曾发生、不改变任何因子判定；触发条件为合取口径（缺一即未完全发生），本片不做任何「部分触发」表述（同 ADR-046 口径）。

### 3.4 总判定

- 三因子合取不成立（真实启动 / 准入证据 / 计费记录均不成立）⇒ S-G1 判据句不满足。
- P122 §4 重评触发条件未完全发生 ⇒ 不进入可重评面。
- 建议态三连：**建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）；不附加 PARTIAL 类中间状态词；不宣称解锁。
- 「前半达成」为 P142 新事实读数，不折算为因子成立，也不改写为任何中间状态词（P142 新读数 ≠ 因子成立）。

## 4 变更概要与登记

### 4.1 文档登记

| 文件对 | numstat（CN） | numstat（EN） | 内容 |
|---|---|---|---|
| `docs/ADR_REGISTER{,_EN}.md` | `+1/-0` | `+1/-0` | ADR-069（本片立项 + 停点 1 裁定 a–e + ⑦ 案 B 口径 + 硬边界；ADR max 68→69） |
| `docs/DEV_PLAN{,_EN}.md` | `+1/-0` | `+1/-0` | P1.9 P143 条目（停点 1 已裁定；① 方案书完成；进行中） |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | `+30/-0` | `+30/-0` | P143 段（含起跑登记、停点 1 裁定段、审查链登记段、完成记录） |

### 4.2 证据包概览

- 包根：`docs/validation/evidence/P143-S2-SG1-REASSESSMENT/`；报告对：`docs/validation/p143-s2-sg1-reassessment{,_EN}.md`；清单：`MANIFEST.md` + `SHA256SUMS.txt`（⑧a 封包）。
- 派单回执 17 件：`06-dispatch-receipts/`（OB-161 六字段 `role` / `model` / `stage` / `startedAt` / `reason` / `retryOf`）。
- `05-gates/` 21 件：④ 日志 9 件 + 终稿日志 12 件（`*-final.txt` 9 件即 gofmt / build / vet / vet-linux / test-default-all / test-c6slot-all / contracts / selftest / encoding；`gate-final-{index,tree,ci}.txt` 3 件）。
- GLM：`06-glm/batch1.md` / `batch2.md` / `batch3.md`；审查件与输入包 / 差异快照：`04-reviews/`（输入包、5 份差异快照、⑤ r1/r2、⑥ r1/r2/r3、盲审、⑦ Sol r1–r3、⑦ Neon）。
- 过程段：`00-briefing.md` / `freedom-list.md` / `input-list.md`、`00-step0/`（基线摘要 + 3 个基线门日志 + selftest 基线）、`01-plan/01-proposal-r1.md`、`02-stop1/`（候选 + 裁定转录）、`03-verify/03-fact-check-report.md`。

### 4.3 显式零改动清单

- 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.99 零改动（规则正文与版本）；门表 `docs/validation/s1-exit{,_EN}.md` 零改动；`docs/CONTRACTS{,_EN}.md` 与 `docs/INSTALLATION{,_EN}.md` 零改动。
- schemas 与 fixtures 157 零改动；`tools/gates/**`（含词表）零改动；生产代码 `internal/**` 零改动；`.github` 零改动。
- v120 及更早快照、P125–P142 报告对与证据包冻结；README / OPERATIONS / ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY / DOCUMENTATION_PLAN / S1_SUPPORT_MATRIX / RELEASE_NOTES 零改动。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 只读零改动；`d:\LZProjects\sessbridge` 零改动。
- 基线 SHA256（③ 留档实测）：`docs/validation/s1-exit.md` `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc`；`docs/validation/s1-exit_EN.md` `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`；`docs/CONTRACTS.md` `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d`；`docs/CONTRACTS_EN.md` `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`。

### 4.4 审查链整改登记

- R2-1 词表口径：`tools/gates/cjk-newwords.txt` 属数据白名单、非判据本体；本片 G4b 实测 `unknown=[]`、零改动；遇 `unknown` 即停报、另行授权、绝不扩白名单。
- R2-3 引注更正：P142「终局未结算」出处为 §5.1，行号 145，非 §1；归档方案书原文不改。
- ⑥ 哈希转述失真勘误：真值 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`（30,752 B）；归档原文保留失真串不改，以 ③ 实测真值为准。
- F-2 枚举口径：历史同类片按高风险行：P124/P125 = 1+3、P131/P141 = 1+4；本片经 2026-12-27 用户裁定按 M 档 1+2，与 ADR-068 枚举差异如实登记。
- N2 三处引注粒度：报告采用一手锚点：P142 §5.1 行号 145、P142 ③ 报告 §3、`probe-permit6.marker`。

## 5 证据包与校验

### 5.1 证据披露与勘误

- ⑥ r1 归档原文保留失真哈希（归档件不改历史原文，同 P142 口径；以 ③ 实测真值为准）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读（gitignore，无 git 信号）；未重跑、未修改。
- ④ `gate-index-04` 含 G8-a 预期红（`TOTAL_FAIL=1`）；属 ⑧a 封包前中段态。
- 方案书三处引注粒度（承 N2）：不回改历史方案书，报告对直接采一手锚点。

### 5.2 校验与封包

- `SHA256SUMS.txt` 每行 `<sha256>  <相对路径>`（原始字节哈希）。
- `MANIFEST.md` 的 `## 归档条目清单` 与 SHA256SUMS 条目集 == 包内 payload 集（不含 `MANIFEST.md` 与 `SHA256SUMS.txt` 自身）。
- 封包在 ⑧a 完成、⑨ 复跑三作用域至 `TOTAL_FAIL=0`。

## 6 审查链

### 6.1 审查链表

| 环节 | 模型 | 结论 | 归档 | 回执 |
|---|---|---|---|---|
| ① 设计 | `DeepSeek V4 Pro (deepseek)` | 方案书完成（14 节） | `01-plan/01-proposal-r1.md` | `06-dispatch-receipts/01-design.json` |
| ③ 事实核对 | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS` | `03-verify/03-fact-check-report.md` | `06-dispatch-receipts/03-fact-check.json` |
| ⑤ r1 预审 | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | `04-reviews/05-pre-review-r1.md` | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑤ r2 复审 | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | `04-reviews/05-pre-review-r2.md` | `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ r1 独立扫描 | `MAI Code 2 Flash (copilot)` | 契约违反（Section B 有 Low 行但结论为 PASS）；归档 `04-reviews/06-independent-scan-r1.md` | `04-reviews/06-independent-scan-r1.md` | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 独立扫描（重做） | `MAI Code 2 Flash (copilot)` | 契约违反（缺 Section C–E）；归档 `04-reviews/06-independent-scan-r2.md` | `04-reviews/06-independent-scan-r2.md` | `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ r3 独立扫描（重做） | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | `04-reviews/06-independent-scan-r3.md` | `06-dispatch-receipts/06-independent-scan-r3.json` |
| 盲审 | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: FINDINGS` | `04-reviews/07-blind-review.md` | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ r1 | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS` | `04-reviews/07-final-review-sol-r1.md` | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ r2 | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS` | `04-reviews/07-final-review-sol-r2.md` | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ r3 | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: PASS` | `04-reviews/07-final-review-sol-r3.md` | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ Neon | `Gemini 4 Neon (copilot)` | `CROSS-REVIEW: PASS` | `04-reviews/07-cross-review-neon.md` | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS` | `06-glm/batch1.md` | `06-dispatch-receipts/06-glm-batch1.json` |

### 6.2 ⑥ r3 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A 扫描范围与方法

只读复核了当前暂存集：62 个文件（登记文档 8 件、证据包 54 件），未修改文件，未运行构建、测试、门禁或探针。
核对了结论形态、三因子、P122 §4 触发条件、硬边界、双语镜像、封包清单与暂存范围。

## Section B 发现表

无

## Section C 核验细节

- 结论形态一致：建议维持 S-G1「不通过」，待用户裁定，不构成门表更新，不附 PARTIAL 中间态，不宣称解锁。
- 三因子均未成立，P122 §4 合取触发条件未完全发生：前置满足，permit 与 R 已满足，launch-intent→identity、completed 与计费记录均未满足。
- 基线 origin/main 为 `84a9594a8cf98f1d44ff82e331fd507043599c5e`，与报告基线一致。
- 门表、CONTRACTS、准则及生产代码无暂存 diff；暂存路径完全落在声明的文档与证据包范围内。
- [报告对](docs/validation/p143-s2-sg1-reassessment.md) 与 [EN 镜像](docs/validation/p143-s2-sg1-reassessment_EN.md) 均为 319 行新增、结构镜像差异为 0。
- ADR/DEV_PLAN/台账 numstat 分别对称为 `1/0`、`1/0`、`28/0`；报告 artifacts 栏精确覆盖全部 62 个暂存路径。
- [MANIFEST.md](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/MANIFEST.md)、[SHA256SUMS.txt](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/SHA256SUMS.txt) 均含 52 个 payload，集合一致；无缺失、额外项、SHA 不一致或字节数差异。
- 编码与行尾核验通过；基线门表及 CONTRACTS 的 4 个 SHA256 与报告记录逐字一致。

## Section D 可证伪性

- 若 launch-intent→identity、completed 与计费记录同时成立且 P3 七项可执行并通过，则 P122 §4 触发结论可被推翻。
- 若 P135/P142 磁盘工件、三因子证据或门表基线散列与报告冲突，则结论需重核。
- 若受保护目录出现暂存 diff 或结论被改写为肯定式解锁、PARTIAL 状态或门表自更新，则硬边界结论失效。

## Section E 未验证部分与推翻条件

- 本轮未运行构建、测试、门禁、探针或提升腿。
- 未执行 ⑧b 定稿、⑨ 最终三作用域复跑、⑧c 收尾及提交/推送。
- P135 外部工作集无法由 git 完全证明目录级零改动，报告仅核验了已引用工件与转录散列。
- ⑥ r3 输出尚未归档；本轮结论仅对当前暂存快照有效。

INDEPENDENT SCAN: PASS
```

## 7 发现与处置

| 来源 | 编号 | 级别 | 摘要 | 处置 |
|---|---|---|---|---|
| ⑤ r1 | F-1 | Low | 输入包 §4.1 DEV_PLAN numstat `1 1` → 已改 `1 0` | 已修（磁盘实测 1/0，③/GLM/④ G3(a) 三处一致） |
| ⑤ r1 | F-2 | Low | 历史枚举口径：报告写全集 P124/P125/P131/P141 + 差异登记 | 已整改（见 §4.4；用户原文与 ADR-069 忠实保留） |
| ⑤ r1 | F-3 | Info | 状态行已回写 | 已处置（台账状态行已更新） |
| ⑤ r1 | F-4 | Info | G8-a 预期红（⑧a 封包后清零） | 已处置（⑧a 封包完成；⑨ 复核） |
| ⑤ r1 | F-5 | Info | 用户原文措辞记录态 | 记录在案（不改用户原文） |
| ⑥ r1 | 1 | Low | 状态行时态已回写 | 已修（台账状态行双语同步） |
| 盲审 | M-1 | Medium | ⑥ r1 哈希转述失真 → 报告 §5.1 勘误闭合，归档原文不改 | 已闭合（真值 30,752 B；见 §4.4/§5.1） |
| 盲审 | 2 | Low | 状态行已回写 | 已修 |
| ⑦ r1 | R1-M1 | Medium | ⑤ r1 归档 + ⑤ r2 复审闭合 | 已闭合（`04-reviews/05-pre-review-r1.md` + `05-pre-review-r2.md`） |
| ⑦ r1 | R1-M2 | Medium | 硬隔离偏离登记 + r2 隔离输入补读闭合 | 已闭合（见 §8；不记 D、不得作先例） |
| ⑦ r1 | R1-L1 | Low | 状态行措辞改为如实反映 ④ 阶段性读数 | 已修（双语同步） |
| ⑦ r1 | R1-I1 | Info | GLM 计数口径差异记录 | 记录在案（不影响判定） |
| ⑦ r2 | R2-1 | Medium | 词表口径双语登记见 §4.4 | 已闭合（见 §4.4） |
| ⑦ r2 | R2-2 | Low | 隔离输入 §1 裁定归属已更正 | 已修（归 a） |
| ⑦ r2 | R2-3 | Low | 引注更正见 §4.4 | 已闭合（P142 §5.1 行号 145） |
| ⑦ r2 | R2-4 | Info | ④ 预期红如实登记 | 记录在案（⑨ 复核） |
| ⑦ Neon | N1 | Info | ④ 日志保留原样、⑨ 复跑 | 记录在案（⑨ 终稿日志） |
| ⑦ Neon | N2 | Info | ⑧a 采一手锚点 | 已处置（见 §4.4） |
| GLM batch1 | — | Info | 无 FAIL；备注 4 条（观察级，记录态） | 记录在案 |
| GLM batch2 | — | — | GLM-BATCH2: PASS（0 发现；范围外观察 1 条） | 已闭合 |
| GLM batch3 | — | — | GLM-BATCH3: PASS（B3-1..B3-3 Info） | 已闭合（B3-1 由 ⑧b 刷新；B3-2 回执补齐；B3-3 已登记） |
| ⑥ r1 | 契约 | — | 输出契约违反：Section B 有 Low 行但结论为 PASS（G7-f 面 3） | 已登记；按 ⑥ ≤3 额度重做（⑥ r2） |
| ⑥ r2 | 1 | Medium | 报告声明 `MANIFEST.md`/`SHA256SUMS.txt` 时尚未封包 | 已闭合（⑧a 封包：MANIFEST + SHA256SUMS 落盘并 stage） |
| ⑥ r2 | 契约 | — | 输出缺 Section C–E，不满足 G7-f | 已登记；按 ⑥ 剩余额度重做（⑥ r3） |
| ⑥ r3 | — | — | `INDEPENDENT SCAN: PASS`（0 发现，A–E 完整契约） | 已闭合（⑥ 额度 3/3 用尽） |

## 8 偏离 / 额度例外 / ⑨ 自检

1. 偏离登记：R1-M2 —— ⑦ r1 输入含清单与前序结论、偏离 §7.3 硬隔离；登记为过程偏离、不记 D、不得作先例；r2 以隔离输入补读。
2. R = 0、D = 0；无额度例外。
3. 额度汇总：① 1/2（1+1 余 1）· ② 0（预期不派；升级条款未触发）· ③ 1 · ⑤ 2/2（1+1 用尽）· ⑥ 3/3（用尽）· 盲审 1（另计 +1）· ⑦ Sol 3/3（M 档 1+2 用尽）· ⑦ Neon 1/1 · GLM 3/3（batch1/batch2/batch3 均 PASS）· ⑧ a/b · 探针 0 · K3.1 Pro 0。
4. ⑨ 自检：⑨ 全量复验通过——gofmt / go build / go vet / GOOS=linux go vet 空输出 exit 0；默认与 c6slot 两套 go test 各 15 包 ok、7 条 no-test-files（adapters 275.307s / 308.021s、console 31.339s / 33.372s）；contracts 4/4；SELFTEST PASS 849/849；三作用域门禁 TOTAL_FAIL=0（`05-gates/gate-final-{index,tree,ci}.txt`）；编码扫描 violations=0（`05-gates/encoding-final.txt`）；见 §9。
5. 硬边界逐条：不宣称 S-G1/S-G8 解锁、门表零改动、不改准则（v1.99）、零生产代码、不 commit/push（停于 ⑩ 报授权）、不做 gitee、P135 提升腿不重跑、结论不得自行改判门表状态。
6. 冻结件零改动：v120 及更早快照、P125–P142 报告对与证据包零 diff。
7. 零越界声明：零准则 / 门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）/ `tools/gates/**` / `internal/**` 改动；零 commit/push；零 gitee；探针 0。
8. 报告对自检：CN/EN 行数与逐行形状 0 mismatch；⑥ r3 `sixstage` 围栏与源文件去 BOM 后逐字节一致（r1/r2 契约违反已登记）；`artifacts` 围栏覆盖全部暂存路径。
9. 审查链完整性：⑤ r2 / ⑥ r3 / ⑦ r3 / ⑦ Neon 均 PASS；⑥ r1/r2 契约违反已登记后由 r3 重做达标；盲审 / ⑦ r1 / ⑦ r2 的发现均已闭合或记录在案。
10. 停于 ⑩ 报授权（本片未执行提交与推送；仅 origin SSH、绝不 gitee）。
11. 最终状态：⑧b 定稿（报告对、MANIFEST、SHA256SUMS、17 件回执、05-gates 21 件日志已落盘并暂存；⑧c 已清理 tmp 本片目录；停于 ⑩ 报授权，未提交未推送）。

## 9 门禁结果

| 项 | 判据或内容 | 读数 |
|---|---|---|
| 本地验证（④） | `gofmt` / `go build ./...` / `go vet`（范围）/ `GOOS=linux go vet`（范围）/ `go test` 默认 / `go test` c6slot / `node --test tools/contracts/contracts.test.js` / `gate --selftest` | gofmt/build/vet/linux vet 空输出 exit 0；默认与 c6slot 各 15 包 ok（adapters 314.976s / 478.939s、console 33.268s / 75.320s）；contracts 4/4；selftest 849/849 |
| gofmt | 仓库 Go 文件空输出 | exit 0、空输出（`05-gates/gofmt-final.txt`） |
| go build | exit 0 | exit 0（`05-gates/build-final.txt`） |
| go vet | `go vet ./cmd/... ./internal/... ./tools/... ./examples/...` | exit 0（`05-gates/vet-final.txt`） |
| linux vet | `GOOS=linux go vet`（同范围） | exit 0（`05-gates/vet-linux-final.txt`） |
| go test 默认 | exit 0、全包 ok | 15 包 ok、7 条 `[no test files]`（adapters 275.307s、console 31.339s；`05-gates/test-default-all-final.txt`） |
| go test c6slot | exit 0、全包 ok | 15 包 ok、7 条 `[no test files]`（adapters 308.021s、console 33.372s；`05-gates/test-c6slot-all-final.txt`） |
| npm contracts（157） | `node --test tools/contracts/contracts.test.js` | tests 4 / pass 4 / fail 0（duration_ms 1410.2408；`05-gates/contracts-final.txt`） |
| gate selftest | `SELFTEST: PASS 849/849` 起 | `SELFTEST: PASS 849/849`（exit 0；`05-gates/selftest-final.txt`） |
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 2） | 三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=2） |
| ④ index 门禁 | ④ 时点 index 作用域 | `TOTAL_FAIL=1`（仅 G8-a 预期红；⑧a 封包后由 ⑨ 复核） |
| tree 门禁 | ⑨ 终稿三作用域门禁（tree） | `TOTAL_FAIL=0`（`05-gates/gate-final-tree.txt`） |
| index 门禁 | ⑨ 终稿三作用域门禁（index） | `TOTAL_FAIL=0`（`05-gates/gate-final-index.txt`） |
| ci 门禁 | ⑨ 终稿三作用域门禁（ci） | `TOTAL_FAIL=0`（`05-gates/gate-final-ci.txt`） |
| 双语镜像 / numstat / G4b / 编码 | 报告对镜像、登记文档对 numstat 对称、`G4b unknown=[]`、BOM + LF | 报告对镜像 0 mismatch（CN/EN 等行数、逐行形状一致）；逐对对称（ADR `+1/-0`、DEV_PLAN `+1/-0`、台账 `+30/-0`）；三作用域均 `TOTAL_FAIL=0`；G3(a) PASS；G4a PASS；G4b PASS（`unknown=[]`）；G6-4 PASS；G5(d) PASS；G9 PASS；终稿编码扫描 violations=0（`05-gates/encoding-final.txt`） |

- 注：⑨ 终稿读数以 `05-gates/*-final.txt` / `gate-final-*.txt` / `encoding-final.txt` 为准；`*-04.txt` 为 ④ 时点读数保留对照。

## 10 ⑧c 收尾

- ⑧c 收尾已执行：已清除 `tmp/P143-S2-SG1-REASSESSMENT/` 整目录；保留 `tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读工作集）与 `tmp/gates-cache/`；清理后二次回读确认 tmp 顶层仅 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/` 并复核 staged 与 worktree 一致（`git diff --name-only` 空）。

## 11 计量

- 探针 0；R = 0、D = 0；环境：Windows 本机、无 VM、无代理、提升腿未重跑。
- 审查额度汇总：① 1/2 · ② 0（预期不派）· ③ 1 · ⑤ 2/2 · ⑥ 3/3（用尽）· 盲审 1（另计 +1）· ⑦ Sol 3/3 · ⑦ Neon 1/1 · GLM 3/3 · ⑧ a/b；探针 0；K3.1 Pro 0。
- 派单回执 17 件：六字段、精确 `startedAt`。
- 提交授权：停于 ⑩ 报「N commit + N push」同轮授权（仅 origin SSH、绝不 gitee）；本片未执行提交与推送。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 2 commit + 2 push（一次打包，仅覆盖这两次）：主提交 + §11.2 回填；主提交 push：`84a9594..8abba55 main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `8abba55`（`8abba5516945cbd21e646f795673875fa623180b`；提交信息 `docs: reassess S-G1 gate (maintain not-passed recommendation) and register ADR-069 (P143)`，暂存集 81 项）；§11.2 回填提交：`docs: P143 closeout backfill CI evidence (§11.2)`（docs-only；hash 与回填 CI run 见 ⑩ 终态回执） |
| CI run 号 | `52077112093`（head `8abba55`，https://github.com/larsonzh/prfrail/actions/runs/52077112093） |
| CI 结论 | **success**：Go ubuntu-latest / Go windows-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿 `GATE REPORT scope=ci changed=81`、`TOTAL_FAIL=0`；两腿 `SELFTEST: PASS 849/849`；包级 `ok` 证据：ubuntu `internal/adapters 15.699s` / `internal/console 6.335s`、windows `internal/adapters 123.795s` / `internal/console 66.249s`（两腿各 15 包 `ok`）；ubuntu Race 腿 success（`internal/adapters 106.116s` / `internal/console 26.377s`）；ubuntu Contract fixtures 腿 success；windows Race 与 Contract fixtures 腿 skipped 属预期 |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: P143 closeout backfill CI evidence (§11.2)`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实）；台账 P143 段：已补注（主提交 hash + CI run + 双腿读数）；DEV_PLAN：不适用；ADR：不适用 |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 重估方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（14 节） | `06-dispatch-receipts/01-design.json` |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS` | `06-dispatch-receipts/03-fact-check.json` |
| ⑤ r1 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES`（Low 2 + Info 3） | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑤ r2 复审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ r1 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | 契约违反（Section B 有 Low 行但结论为 PASS；归档 06-independent-scan-r1.md） | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 独立扫描（重做） | independent-reviewer | `MAI Code 2 Flash (copilot)` | 契约违反（缺 Section C–E） | `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ r3 独立扫描（重做） | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS`（0 发现） | `06-dispatch-receipts/06-independent-scan-r3.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)`（常规档） | `BLIND REVIEW: FINDINGS`（Medium 1 + Low 1） | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS`（Medium 2 + Low 1 + Info 1） | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ 主读 r2（硬隔离首读替代） | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS`（Medium 1 + Low 2 + Info 1） | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ 主读 r3（复审） | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: PASS` | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ 交叉 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: PASS`（Info 2） | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS` | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: PASS` | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS` | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧a 报告初稿 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 报告对初稿（含修订轮 A–D）+ 证据包封包 | `06-dispatch-receipts/08-docs-a.json` |
| ⑧b 报告定稿 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 报告定稿（⑨ 终稿读数、GLM 发现入表、完成态同步；⑧c 收尾记录） | `06-dispatch-receipts/08-docs-b.json` |

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/baseline-summary.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/03-verify/03-fact-check-report.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-changes.diff	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-docs.diff	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-input-changes.diff	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-isolated-input.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/08-input-changes-isolated.diff	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/09-input-changes-r3.diff	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/09-r3-input.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/build-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/build-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/contracts-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/contracts-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/encoding-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gate-index-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gofmt-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/selftest-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/selftest-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/test-c6slot-all-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/test-c6slot-all-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/test-default-all-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/vet-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/vet-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/vet-linux-04.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/03-fact-check.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-glm/batch1.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-glm/batch2.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-glm/batch3.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P143-S2-SG1-REASSESSMENT/input-list.md	repo
docs/validation/p143-s2-sg1-reassessment.md	repo
docs/validation/p143-s2-sg1-reassessment_EN.md	repo
```
