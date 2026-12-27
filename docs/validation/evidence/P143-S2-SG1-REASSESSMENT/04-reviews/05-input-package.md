# P143 `S2-SG1-REASSESSMENT` · 审查输入包（只读材料；仅事实与锚点，不含 ⑤/⑥/⑦ 结论）

- 切片：P143 `S2-SG1-REASSESSMENT`（S-G1 重估 · 评估/重评类 docs-only · S-M · 中高风险 · `[SLICE]` · 探针 0）
- 基线：`HEAD = origin/main = 84a9594a8cf98f1d44ff82e331fd507043599c5e`；准则 v1.99（未升版）；SELFTEST 849/849；步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 2 = 步骤 0 实测值）。
- 环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面；无新提升腿（P135 证据只读引用、不重跑）。
- 输入包口径：本文件为各审查环节（⑤ / ⑥ / 盲审 / ⑦）的共享只读输入；仅陈述事实、锚点、变更清单与硬边界；回执 / 报告由主控在审查后归档。

## 1 切片目标（起跑消息要点）

1. S-G1 判据逐因子重估：判据 =「CLI 可真实启动经准入的 AI 候选并计费」；Q2=(a) 判据字面 + ADR-046 口径（否决 PARTIAL 折中）；三因子分解表照 P125 报告 §3 口径（真实启动 / 准入证据（经准入的 AI 候选）/ 计费记录），现状读数引 P142 新证据 + P140/P141 L/T intent proven（c6slot 构建、仅 windows × 前提 P）+ P135 环境特权闭环。
2. 重评触发条件（P122 §4）逐条核查：前置（装配身份接线片落地，P123/P127 在库）已满足；真实 dispatch 三事件（permit ✓ / R ✓ / launch-intent→identity ✗）+ completed 与计费记录（✗）⇒ 触发条件未完全发生 ⇒ 结论形态 = 维持「不通过」建议（建议、待用户裁定、不构成门表更新、不附加 PARTIAL 类中间状态词——ADR-046 先例口径、不自行判）。
3. 门表 `docs/validation/s1-exit{,_EN}.md` 零改动 + 机械证据（对该两文件 diff 为空）。
4. 不宣称 S-G1/S-G8 解锁；S-G8 不在本片（P142 已收口）；结论交停点 1 用户裁定；零生产实现、探针 0。

## 2 停点 1 用户裁定（2026-12-27，原文见 `02-stop1/02-stop1-ruling.md`）

- a 重估方案书：采纳（方案书 §1–§5）——结论 = **S-G1 维持「不通过」建议**（建议、待用户裁定、不构成门表更新；不附加 PARTIAL 类中间状态词——ADR-046 口径；不自行判）；三因子均不成立（真实启动 / 准入证据 / 计费记录）与 P122 §4 触发条件未完全发生（launch-intent→identity 未达成、无 completed、无计费记录）的逐条核查照方案书落盘；「前半达成」不得改写为任何中间状态词。
- ⑦ 锁定 = **案 B**：`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max M 档 1+2（第 2 次复审收窄输入）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环）——确认本片取 §7.5 M 档行字面 1+2（用户 2026-12-27 裁定；承继 ADR-068 同轮裁定口径、同一读法不得作先例）；如实标注「历次同类片 P125/P131/P141 按高风险行 1+3/1+4、本片按 M 档行 1+2、预算背景 = 本月 Copilot Max 已用 99%」；不另裁高风险行。
- b 双语等价与守恒计划：采纳（方案书 §8）。
- c 波及面与文档同步清单：采纳（方案书 §9）；ADR-069 必登记；门表 / CONTRACTS / 准则零改动须 ⑨ 机械核对（基线 SHA256 + diff 为空）。
- d 环境确认：确认（方案书 §10；Windows 本机、不开 VM/代理、探针 0、无新提升腿、P135 证据只读引用）。
- e 轮次确认：确认（方案书 §11/§12）——② 默认不派 + 升级条款（仅当 ⑦ 额度用尽且残余问题缺口较大且裁定需派 ② 时，② 可 Flash→V4 Pro 下不为例、须 ADR-069 登记、不得作先例）；③ Flash 必派 ≥1（G7-g）；⑤ V4 Pro 1+1；⑥ MAI ≤3 必做；盲审必抽 1（触「身份」、⑦ 前、不附清单、另计 +1、Codex 常规档）；⑦ 案 B；⑧ 实派；GLM ×3 实派；探针 0；全档不得加轮。
- 边界照录：不宣称 S-G1/S-G8 解锁、门表零改动、不改准则（v1.99）、零生产代码、不 commit/push（停于 ⑩ 报授权）、不做 gitee、P135 提升腿不重跑、结论不得自行改判门表状态。

## 3 S-G1 三因子与触发条件核查（方案书 + ③ 复核）

- 判据句与主锚：S-G1 =「CLI 可真实启动经准入的 AI 候选并计费」；状态 = 不通过（Q2=(a) 判据字面）；依据 = P76 §4、ADR-046；主锚 = `docs/t027/CHECKLIST_v105.md` §四 层 1 行（行号 159）；v120 门行（行号 253）照录；`docs/validation/s1-exit.md` 行号 52 =「核心任务链与 fail-close 场景 | BLOCKED」。
- **三因子逐项**（照 P125 §3 口径；与 S-G8 的 P1/P2/P3 严格隔离，仅作事实读数引用）：
  1. **真实启动** = 不成立：P142 真实 dispatch 前半达成（permit 认领 / R 发布 payloadLen 1125 / launch-intent 落盘 payloadLen 815 / dedicated spawn 成功、子进程运行）；但 launch-intent→identity 未达成（launch-identity 发布被拒、恒 unproven fail-closed）、无 `identity.*` / `terminal-closure.*`、state-events 11 条终态 FAILED、终局串 `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`、无 completed；前半达成不折算为成立。
  2. **准入证据（经准入的 AI 候选）** = 不成立：⑥ = 部分、不判通过（③ 统一裁定：对比门在真实 argv 上运行并放行；记录源为 gen 离线声明、不构成真实矩阵对照）；C2 为生产装配路径对离线 `agent-stub.exe` 的真实派发、非真实 host-auth 候选端到端；真实 host-auth 候选未验；`ai check` 可用性记录不替代 run 级契约。
  3. **计费记录** = 不成立：`usage.json` 严格解码 `{"calls":2,"tokens":123,"durationMs":5}` 存在；`cost-ledger.json` `settledAmountMicros=0` / `unknownReservedAmountMicros=1000`、无 R/C 摘要结算条目；终局未结算。
- **P122 §4 触发条件逐条**：前置（装配身份接线片落地，P123/P127 在库）= 已满足；事件 1（permit 认领）= 已满足；事件 2（R 发布）= 已满足；事件 3（launch-intent→identity）= 未满足；结果 1（completed）= 未满足；结果 2（计费记录）= 未满足；重评所需证据（P3 七项口径全部可执行且通过）= 未满足（① 通过（仅可用性面）/ ② R-1 不可执行 / ③ 未通过（fail-closed）/ ④ 未执行（部分观测）/ ⑤ 部分 / ⑥ 部分 / ⑦ 未执行）⇒ **触发条件未完全发生 ⇒ 不进入可重评面 ⇒ 建议维持「不通过」**。
- 结论形态：建议句 =「**建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）」；边界 = 建议态 / 不附加 PARTIAL 类中间状态词 / 门表零改动 / 不宣称 S-G1/S-G8 解锁 / 不自行判。
- 门表状态（只读）：`docs/validation/s1-exit{,_EN}.md` 零改动（基线 SHA256 与 P142 零改动参照同值）；不引入 S-G1…S-G8 编号体系；无任何解锁表述。
- ③ 事实核对：`03-verify/03-fact-check-report.md`（末行 `VERIFY: PASS`；逐项核对 S-G1 判据与主锚 / 三因子口径 / P142 读数与磁盘工件 / P135 事实包只读存在性 / P140/P141 口径 / P127 前置 / 四件基线 SHA256 实算 / 登记与 numstat 对称 / porcelain 边界 / 措辞扫描 / 裁定转录）。

## 4 本片已落盘变更（步骤 0 + 停点 1 裁定登记）

### 4.1 文档登记（`git diff --cached --numstat` 实测）

| 文件对 | numstat（CN / EN） | 落点 |
|---|---|---|
| `docs/ADR_REGISTER{,_EN}.md` | `1 0` / `1 0` | ADR-069 所在行（CN `:80` / EN `:81`，紧接 ADR-068；含本片立项 + 停点 1 裁定 + 硬边界；ADR max 68→69） |
| `docs/DEV_PLAN{,_EN}.md` | `1 0` / `1 0` | P1.9 P143 条目状态更新（「停点 1 已裁定（2026-12-27，a–e，见台账 P143 段）；① 方案书完成；进行中」） |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | `26 0` / `26 0` | P143 段：起跑登记 + 停点 1 裁定段（CN `:3734` / EN `:3721`） |

- 显式零改动（③ 已按 SHA256 / diff 复核）：`docs/CONTRACTS{,_EN}.md`（CN `31d7b59f…` / EN `d5f3a69b…`）、`docs/validation/s1-exit{,_EN}.md`（CN `07864149…` / EN `6cf72dca…`）、准则 v1.99（`docs/DELIVERY_DIRECTIVE{,_EN}.md` 零改动）、`internal/**`、`tools/gates/**`、`schemas/**`、fixtures（157）、`docs/INSTALLATION{,_EN}.md`、`.github/**`、v120 及更早快照、P125–P142 冻结报告对与证据包、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`。

### 4.2 证据包（`docs/validation/evidence/P143-S2-SG1-REASSESSMENT/`）

- 根：`00-briefing.md`（起跑消息原文）、`freedom-list.md`、`input-list.md`。
- `00-step0/`：`baseline-summary.md` + `gate-baseline-{ci,index,tree}.txt` + `selftest-baseline.txt`。
- `01-plan/01-proposal-r1.md`（① 重估方案书）。
- `02-stop1/02-stop1-candidates.md`、`02-stop1/02-stop1-ruling.md`（用户裁定原文转录）。
- `03-verify/03-fact-check-report.md`（③ 事实核对报告）。
- `04-reviews/`：本文件与差异快照（`05-input-docs.diff`、`05-input-changes.diff`）；审查轮次报告随后归档。
- `05-gates/`：④ 时的日志（`*-04.txt`）与 ⑨ 终稿日志（`*-final.txt`）。
- 备注：`MANIFEST.md` / `SHA256SUMS.txt` 将在 ⑧a 归档时补齐（当前门禁 G8-a 因缺两件而红属预期；其余判据绿）。

### 4.3 关键证据锚（P142 证据包 / P135 事实包，只读引用；经 ③ 核验）

- P142 报告：§3.1（行号 45 起；P1 真 / P2 假 / P3 假）、§3.3（行号 64 起；推翻条件④ 首命中）、§3.4（行号 75 起；七项口径）。
- P142 证据包 `03-p135-elevated/`：`final-error.json`（终局串）、`run-root/runs/usage.json`（39 B = `{"calls":2,"tokens":123,"durationMs":5}`）、`run-root/cost-ledger.json`（settledAmountMicros=0 / unknownReservedAmountMicros=1000）、`run-root/state-events.jsonl`（11 条、末条 FAILED）、`slot-payloadlen-reconciliation.md`（R 槽 1141 B / payloadLen 1125；launch-intent 槽 831 B / payloadLen 815；completion 与 terminal-intent 均 16 B 空槽）。
- P135 事实包：`tmp/P135-S2-REAL-DISPATCH-PILOT/03-real-dispatch-transcript-rerun-20261226.txt`（30752 B，SHA256 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`，与 P142 副本一致；只读、不重跑）。
- 判据输入：P125 §3（行号 40 起；§3.2 三因子行号 54 起）、P122 §4（行号 59 起；触发条件行号 64、所需证据行号 65）、P124 §3/§4（行号 32 / 40 起）、P127 §3.1（行号 69 起）、P140 §3（行号 32 起）、P141 §3.2（行号 52 起）、P76 §4（行号 44 起）、ADR-046（行号 57）、v105 §四 层 1 行（行号 159）、v120 门行（行号 253）、`s1-exit.md` 行号 52。

### 4.4 本地机械读数（④）

- `gofmt -l cmd internal tools examples` 空输出（exit 0）；`go build ./...` exit 0；`go vet ./cmd/... ./internal/... ./tools/... ./examples/...` exit 0；`GOOS=linux go vet`（同范围）exit 0。
- `go test -count=1 ./...` exit 0：15 包 `ok`、7 条 `[no test files]`（含 `tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}` 与 P124 证据探针包；adapters 314.976s / console 33.268s）。
- `go test -count=1 -tags c6slot ./...` exit 0：15 包 `ok`、7 条 `[no test files]`（adapters 478.939s / console 75.320s）。
- `node --test tools/contracts/contracts.test.js`：tests 4 / pass 4 / fail 0（duration_ms 952.5796；fixtures 157 未改）。
- `node tools/gates/gate.js --selftest`：`SELFTEST: PASS 849/849`。
- 注：`gofmt -l .` 的模块级通配会把 gitignored 的 `tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}` 纳入（既有只读工作集，非本片改动）；故 ④ 采用排除 tmp 的范围命令（同 P142 口径）。日志：`05-gates/*-04.txt`。

### 4.5 已登记勘误与发现处置（审查链）

| 来源 | 编号 | 级别 | 处置 |
|---|---|---|---|
| ⑤ r1 | F-1 | Low | 输入包 §4.1 DEV_PLAN numstat `1 1` → `1 0`（已修）；磁盘实测 1/0，③/GLM/④ G3(a) 三处一致 |
| ⑤ r1 | F-2 | Low | 历史对照枚举：用户裁定原文 + ADR-069 + 台账按原文「P125/P131/P141」忠实转录；报告如实标注处统一按磁盘写「P124/P125/P131/P141（P124/P125=1+3、P131/P141=1+4）」，并登记与 ADR-068 枚举的差异（记录态，不改用户原文） |
| ⑤ r1 | F-3 | Info | 台账状态行已回写（停点 1 已裁定；③ ④ ⑤ ⑥ 盲审完成；审查链进行中） |
| ⑤ r1 | F-4 | Info | G8-a 预期红 → ⑧a 补 MANIFEST + SHA256SUMS 后 ⑨ 复核 |
| ⑤ r1 | F-5 | Info | 「承继 ADR-068 同轮裁定口径」为用户原文措辞，报告引用不得扩写；记录态 |
| ⑥ r1 | 1 | Low | 台账状态行时态已回写（同上） |
| 盲审 | M-1（#1） | Medium | ⑥ r1 Section C 的 P135 转录件 SHA256 转述失真 `…C4EDD134…` → 磁盘双实算与 ③ 报告真值 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`（30,752 B）；归档件不改历史原文（同 P142 §5.1 口径），本片报告 §5.1 同项勘误 |
| 盲审 | 2 | Low | 台账状态行已回写（同上） |
| ⑦ r1 | R1-M1 | Medium | ⑤ r1 报告未归档 → 已逐字归档 `04-reviews/05-pre-review-r1.md`；并派 ⑤ r2（1+1 额度内）复审 F-1 修复与 F-2..F-5 处置（报告另归档 `04-reviews/05-pre-review-r2.md`） |
| ⑦ r1 | R1-M2 | Medium | ⑦ r1 输入含检查清单与前序审查结论，偏离 §7.3「⑦ 首轮只给切片定义、diff、契约原句、只读约束」硬隔离 → 如实登记为过程偏离（不记 D、不得作先例）；r1 保留为核验记录，不计硬隔离首读；在剩余 M 档 1+2 额度内以隔离输入补一次 ⑦ 读（r2），同环 Neon 交叉亦使用隔离输入 |
| ⑦ r1 | R1-L1 | Low | 台账状态行「④ 本地验证全绿」→ 改为「④ 原生检查通过（G8-a 待 ⑧a 封包）」，双语同步 |
| ⑦ r1 | R1-I1 | Info | GLM batch1 备注中未跟踪件数比较口径差异（20 vs ③ 的 17 项总变更 = 6 M + 11 ??）；记录态、不影响判定 |
| ⑦ r2 | R2-1 | Medium | 词表与 `tools/gates/**` 零改动清单的口径冲突（起跑消息原文即写「按需」）→ 已作双语说明并落台账两语版本「审查链登记」段：词表属数据白名单、非判据本体，本片 G4b 实测 `unknown=[]` 故零改动；遇 `unknown` 即停报、须另行授权、绝不扩白名单；报告 §5.1/§7 承接 |
| ⑦ r2 | R2-2 | Low | 隔离输入 §1 把三因子/触发条件误记为裁定 b → 已按转录更正（a = 采纳方案书，含三因子不成立与触发条件未完全发生；b = 双语等价与守恒计划） |
| ⑦ r2 | R2-3 | Low | 方案书 §3 计费因子引注「P142 §1 结论摘要『终局未结算』」出处有误 → 磁盘核实原句在 P142 §5.1（行号 145）；已入台账「审查链登记」+ 报告 §5.1 勘误承接（归档方案书原文不改，同 P142 先例） |
| ⑦ r2 | R2-4 | Info | ④ `gate-index-04` `TOTAL_FAIL=1`（仅 G8-a）属预期中段态 → ⑧a 补 MANIFEST/SHA256SUMS 后 ⑨ 复核；台账状态行已如实表述 |
| ⑤ r2 | — | 复审 | 收窄复核 F-1..F-5 闭合表（全部 CLOSED，另 2 条 Info 观察）；末行 `PRE-REVIEW: PASS`（归档 `04-reviews/05-pre-review-r2.md`） |
| ⑦ r3 | — | 复审 | 收窄复核 ⑦ r2 四条（R2-1..R2-4 全部 CLOSED）、无新发现；末行 `FINAL REVIEW: PASS`（归档 `04-reviews/07-final-review-sol-r3.md`） |
| ⑦-Neon | N1 | Info | ④ 门禁留档为 ⑦ 整改前快照（`changed=31`、台账 `26/0`）且含 G8-a 预期红 → 保持历史日志原样；⑧a 封包后 ⑨ 全量复跑至 `TOTAL_FAIL=0` 并留终稿日志 |
| ⑦-Neon | N2 | Info | 方案书三处引注粒度提示（P142 §5.1 行号 145 已在 R2-3 登记；准入证据主件 P142 ③ 报告 §3；事件 1 机读件 `probe-permit6.marker`）→ 不回改历史方案书；⑧a 报告对直接采用一手锚点（P142 §5.1 行号 145、P142 ③ 报告 §3、`probe-permit6.marker`） |

### 4.6 过程偏离登记（R1-M2）

- 事由：⑦ r1（Sol Max 终审首读）的输入包含共享输入包（含审查重点清单）与 ⑤/⑥/盲审既有结论，不符合 §7.3「锚定硬隔离：⑦ 首轮只给切片定义、diff、契约原句、只读约束」。
- 处置：如实登记为过程偏离（不记 D、不得作先例）；⑦ r1 保留为核验记录，不主张满足硬隔离首读；在既定 M 档 1+2 额度内（已用 1 读）以隔离输入补一次 ⑦ 读（r2 = 隔离首读替代）；同环 Neon Extra High 交叉 1 亦使用隔离输入；若仍无法在授权内补足，则停报用户裁定。
- 隔离输入位置：`04-reviews/07-isolated-input.md`（仅切片定义 / 停点 1 裁定 / 契约原句 / 只读约束）+ `04-reviews/08-input-changes-isolated.diff`（排除 `04-reviews/**` 的变更快照）。

## 5 审查重点（⑤ / ⑥ / ⑦ 共用口径）

1. 建议结论是否严格为建议态（建议、待用户裁定、不构成门表更新）、是否不附加 PARTIAL 类中间状态词（ADR-046 口径）、是否无任何解锁表述 / 无门表改动。
2. 三因子逐项现状表是否照 P125 §3 口径、逐因子附证据锚；「前半达成」事实是否未被改写为任何中间状态词；与 S-G8 的 P1/P2/P3 是否严格隔离、未被当作 S-G1 结论。
3. P122 §4 重评触发条件逐条核查是否完整（前置 + 三事件 + completed + 计费 + 重评所需证据）且结论 = 未完全发生 ⇒ 不进入可重评面。
4. 证据锚点的磁盘一致性（P142 读数 / P135 事实包只读 / P125/P122/P124/P127/P140/P141 / ADR-046 / v105 / v120 / s1-exit 行号 52）。
5. ADR-069 是否准确记录停点 1 裁定（含 ⑦ 案 B 口径：M 档 1+2 字面合规、非降档、不按 OB-37 登记、如实标注 1+3/1+4 对照与 99% 预算背景、不得作先例）与硬边界。
6. 台账 P143 段 / DEV_PLAN P1.9 / ADR-069 登记是否一致、CN/EN 对称、不重复新增段。
7. 证据包结构、③ 报告结论（`VERIFY: PASS`）与局限登记（tmp/P135 只读）。
8. 双语 / 编码 / 门禁纪律：BOM + LF、CN/EN numstat 对称（G3(a)）、G4b 未知新字（当前 `unknown=[]`）、G6-4 / G6-6 合规。
9. 硬边界：无 S-G1/S-G8 解锁宣称；门表 / CONTRACTS / 准则（v1.99）/ schemas / fixtures（157）/ `tools/gates/**` / 生产代码 `internal/**` / 冻结报告对与证据包零改动；未 commit / push；无 gitee；P135 提升腿未重跑；探针 0。

## 6 硬约束（复述，审查时逐条对照）

- 不宣称 S-G1 / S-G8 解锁，不改门表 `docs/validation/s1-exit{,_EN}.md`（零改动）。
- 不改准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99 未升版）；不改 `docs/CONTRACTS{,_EN}.md`；不改 `docs/INSTALLATION{,_EN}.md`。
- 零生产代码 `internal/**`；零 `tools/gates/**`、`schemas/**`、fixtures（157）改动；v120 及更早快照冻结；P125–P142 报告对与证据包冻结不追改；`tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集零改动（只读）。
- 编码：`.md` / `.ps1` = UTF-8 with BOM + LF；`.json` / `.txt` / `.go` = without BOM + LF。
- 探针 0；P135 提升腿未重跑；不开 VM / 代理；未 commit、未 push（停于 ⑩ 报授权；origin only，绝不 gitee）。
- 审查只读：不得修改任何文件；结论以报告文本返回。
