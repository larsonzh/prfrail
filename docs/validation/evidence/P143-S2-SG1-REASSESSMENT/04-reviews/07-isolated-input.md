# P143 ⑦ 隔离输入（切片定义 / 契约原句 / diff / 只读约束）

> 本件为 ⑦ 位「硬隔离首读替代」专用输入（依 §7.3 锚定硬隔离口径：首读只给切片定义、diff、契约原句、只读约束）。本件不含任何审查清单、前序审查结论、发现表或处置记录；审查者不得读取本包 `04-reviews/` 下其他文件与 `06-glm/` 下任何文件。

## 1 切片定义（起跑消息口径，摘录）

- **切片 ID**：P143 `S2-SG1-REASSESSMENT`（S-G1 重估 · 评估/重评类 · docs-only · S-M · 中高风险 · `[SLICE]` · 探针 0）。
- **基线**：`HEAD = origin/main = 84a9594`；准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` 版本 v1.99（本片不改）。
- **目标**：
  1. S-G1 判据逐因子重估：判据句 =「CLI 可真实启动经准入的 AI 候选并计费」；口径 = Q2=(a) 判据字面（ADR-046，否决 PARTIAL 折中）；三因子分解照 P125 报告 §3 口径（真实启动 / 准入证据（经准入的 AI 候选）/ 计费记录）；现状读数引 P142 新证据（真实 dispatch 前半达成、`launch-intent→identity` 未达成、无 completed、无计费）与 P140/P141 L/T intent proven。
  2. 重评触发条件（P122 §4）逐条核查：前置（装配身份接线片落地，P123/P127 在库）+ 真实 dispatch 三事件（permit 认领、R 发布、launch-intent→identity）+ completed + 计费记录 + 重评所需证据（P3 七项口径全部可执行且通过）。
  3. 门表 `docs/validation/s1-exit{,_EN}.md` 零改动 + 机械证据（基线 SHA256 + diff 为空）。
  4. 不宣称 S-G1/S-G8 解锁；S-G8 不在本片（P142 已收口）；结论交停点 1 用户裁定。
- **结论形态（起跑消息 + 停点 1 用户裁定 a 项）**：S-G1 维持「不通过」建议——**建议、待用户裁定、不构成门表更新、不附加 PARTIAL 类中间状态词（ADR-046 口径）、不自行判**；「前半达成」不得改写为任何中间状态词。
- **硬边界**：不自行解锁 S-G1/S-G8；不改门表、不改 `docs/CONTRACTS{,_EN}.md`、不改准则 v1.99；不代执行提升腿；不 commit/push；不做 gitee；全档不得加轮；零生产代码；不改 `schemas/**`、`internal/**`、`tools/gates/**`、fixtures、既有快照与既有报告对/证据包；不改 `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集；不改 `d:\LZProjects\sessbridge`。
- **停点 1 用户裁定（2026-12-27，a–e 全采）**：a = 采纳重估方案书（方案书 §1–§5：含三因子均不成立、P122 §4 触发条件未完全发生、结论形态同上、⑦ 锁定案 B）；b = 采纳双语等价与守恒计划（方案书 §8）；c = 采纳波及面与文档同步清单（方案书 §9）+ ADR-069 必登记 + 门表/CONTRACTS/准则零改动须 ⑨ 机械核对；d = 环境确认；e = 轮次确认（② 默认不派；③ Flash 必派 ≥1；⑤ V4 Pro 1+1；⑥ MAI ≤3；盲审必抽 1；⑦ 案 B = Sol Max M 档 1+2 + Neon Extra High 交叉 1；⑧ 实派；GLM ×3 实派；探针 0；全档不得加轮）。
- **落盘物**：报告对 `docs/validation/p143-s2-sg1-reassessment{,_EN}.md`（⑧ 产出）；登记面 `docs/t027/REMAINING_SLICES{,_EN}.md`（P143 段）、`docs/DEV_PLAN{,_EN}.md`（P1.9 P143 行）、`docs/ADR_REGISTER{,_EN}.md`（ADR-069 行）；证据包 `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/`。

## 2 契约原句（只读锚点，磁盘原文）

### 2.1 S-G1 判据句与门级现状

- `docs/t027/CHECKLIST_v105.md` §四 层 1 行（行号 159）：

  `| S-G1 | CLI 可真实启动经准入的 AI 候选并计费 | **不通过**（Q2=(a) 判据字面） | P76 §4；ADR-046 |`

- `docs/t027/CHECKLIST_v120.md` 门行（行号 253）含「P125 建议维持『不通过』（建议态，不构成门表更新）；P126 协议先行修订（不宣称解锁）；P127 三缺口实现（不宣称解锁）」标注。

### 2.2 门表状态行（零改动范围，只读）

- `docs/validation/s1-exit.md` 行号 52 =「核心任务链与 fail-close 场景 | BLOCKED | …」；同文声明门表不引入 S-G 编号体系（S-G1…S-G8 定义于 p57 §4.2）；同文件对他域历史 PARTIAL 状态行的使用与 S-G1 判定域无映射关系。

### 2.3 ADR-046 口径

- `docs/ADR_REGISTER.md` 行号 57（ADR-046）：Q2 = (a) 判据字面（S-G1 判据不满足 ⇒ 不通过；S-G2 判据满足 ⇒ 通过）；「不选 (b) S-G1 折中 PARTIAL（会把核心链阻断弱化为局部门语义，与 `s1-reach:30` 的 G-I 依据冲突）」；硬边界 = `s1-exit.md:52` 未修正前不得宣告；S-G8 保持 blocked。

### 2.4 P122 §4 重评触发条件与所需证据（`docs/validation/s2-pre-reassessment.md` 行号 63–65）

- **维持**：「P121 判定式中 P2『真实 dispatch 面不可达』直接否掉『真实启动并计费』的前件，无新证据支持改判，维持不通过不变。」
- **重评触发条件**：「装配身份接线片落地，S-G8 再次复验出现真实 dispatch（permit 认领、R 发布、launch-intent→identity），并出现 completed 与计费记录时，S-G1 进入可重评面。」
- **重评所需证据**：「P3 七项口径全部可执行且通过，含正向 run 端到端 completed 与六事实、计量解码、矩阵对照、三负例；`ai check` 的可用性记录不替代 run 级契约。」

### 2.5 P125 §3.2 三因子原口径（`docs/validation/s2-gate-reassessment.md` §3.2）

| 因子（S-G1 判据分解） | 现状读数（P125 时点） |
|---|---|
| 真实启动 | **不成立**：P2 真实 dispatch 面不可达——Step 6b 策略冻结先于 Step 8 引擎；`observeDomain` 仍 current wrapper；生产无身份选择面；即便接线 Windows `RecordRequest` 耐久门先拒（`PublicationDurability=unproven`）；permit 0、无 run 目录 |
| 准入证据（经准入的 AI 候选） | **不成立**：无真实 argv 与矩阵对照对象（七项口径 ⑥ 结构性不可执行）；`ai check` 可用性记录不替代 run 级准入证据；窄替代只登记不判通过 |
| 计费记录 | **不成立**：无 `usage.json`、无 R/C 结算记录（七项口径 ⑤ 结构性不可执行）；`ai check` 计量不替代 run 级契约 |

### 2.6 P125 §3.4 重评触发条件转述（`docs/validation/s2-gate-reassessment.md` §3.4）

- 触发条件：装配身份接线片落地后，S-G8 再次复验出现**真实 dispatch（permit 认领、R 发布、launch-intent→identity）**，并出现 **completed 与计费记录**时，S-G1 进入可重评面（P122 §4）。
- 重评所需证据：P3 七项口径全部可执行且通过，含正向 run 端到端 completed 与六事实、计量解码、矩阵对照、三负例；`ai check` 的可用性记录不替代 run 级契约（P122 §4）。

## 3 变更材料（唯一允许的 diff）

- `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/08-input-changes-isolated.diff`：本片全部已暂存变更（**排除** `04-reviews/**` 与 `06-glm/**`，共 27 个文件）。
- 可只读对照的既有事实源（非审查件）：`docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md` 与其证据包 `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`（事实读数）、`docs/validation/evidence/P140-*/`、`docs/validation/evidence/P141-*/`、`docs/validation/evidence/P135-*/`、`docs/validation/evidence/P123-*/`、`docs/validation/evidence/P127-*/`；以及 §2 所列契约原句文件。

## 4 只读约束

- 全程只读：不得修改任何文件；不得运行构建、测试、门禁、探针；不得 commit/push。
- 允许只读的辅助操作：读文件、`grep`、`git status`、`git diff --cached --numstat`、`git rev-parse`、`Get-FileHash`、行号抽核。
- **禁止读取**：`docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/` 下除本件以外的任何文件；`docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-glm/` 下任何文件。
- 审查输出只依据本件 §1–§3 与可只读对照的契约/事实源，不得臆测前序结论。
