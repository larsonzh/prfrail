# P147 报告：S1-STRATEGIC-DIRECTION（S1 走向战略裁定准备 · 评估/规划类 · S-M · 低风险 · 停于 ⑩ 报授权）

- 切片：P147；日期：2026-12-29；类型：评估/规划类 docs-only；规模：S-M；风险：低风险；分级 `[SLICE]`；探针 0。
- 基线：`HEAD = origin/main = c2d089723cb9f6ae3aa58df350ed3dceaa2cbb91`；准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100（零改动）。
- 报告对：本件（CN 权威）与 `docs/validation/p147-s1-strategic-direction_EN.md`（EN 镜像，逐行同形）。
- 证据包：`docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/`（`MANIFEST.md` + `SHA256SUMS.txt`）。

## 1 结论摘要

- 停点 1 裁定 = **选项 D（A + 另立解锁候选登记）**：S1 发行以已达成门为界；S-G1 不通过 / S-G8 blocked 照录；门表零改动。
- 八门现状照 v125 快照 §四 门表只读引用（不重裁、不新取证）。
- 解锁链收束为台账单一候选登记位（未启动）；本片不宣称任何门解锁。
- 零门表 / CONTRACTS / 准则 v1.100 / P36 / schemas（38）/ fixtures（17）/ `tools/gates/**` 判据本体改动；SELFTEST 849/849 不变。
- 审查链：① 1+1 · ③ 必派 · ⑤ 1+1 · ⑥ ≤3 · 盲审抽 1（Codex 常规档）· ⑦ Codex 常规档 1+1 · GLM ×3 · ⑧ 实派。

## 2 停点 1 裁定（用户 2026-12-29）

- a 方案书：采，选项 = D（A + 另立解锁候选登记）；⑦ 维持 S 档行 1+1、`GPT-5.3-Codex (copilot)` 常规档（低配、系用户 2026-12-29 裁定、不得作先例；不升 M 档）；盲审 = 抽 1（Codex 常规档、⑦ 前、不附清单、§12.4 ⑬ 口径）；① Astra 对照不另加。
- b 双语等价与守恒计划：照采。
- c 波及面与文档同步清单：采并补强（「可能改」全列 8 项或并入不动清单，不得遗漏）。
- d 环境确认：照采（Windows 本机、不开 VM/代理、探针 0）。
- e 轮次确认：照采，唯一调整 = 盲审由不抽改为抽 1；② 预判不派 + 升级条款；③ Flash 必派 ≥1；⑤ V4 Pro 1+1；⑥ MAI ≤3；⑦ Codex 常规档 1+1；GLM ×3；K3.1 不派。
- 边界照录：不 commit/push（停于 ⑩ 报授权）、不做 gitee、不宣称任何门解锁。
- 裁定转录：`docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/02-stop1/02-stop1-ruling.md`。

## 3 八门现状盘点（照 v125 快照 §四 门表，只读引用）

| 门 | 判据 | 现状 | 依据 |
|---|---|---|---|
| S-G1 | CLI 可真实启动经准入的 AI 候选并计费 | 不通过（Q2=(a) 判据字面） | P76 §4；ADR-046；P125 / P143 建议维持「不通过」（建议态） |
| S-G2 | `supervised-black-box` 实现完成且 AT-24 判定成立 | 通过（T028 `COMPLETED` + AT-24 条件闭合） | P76 §4；`0f80c1e`；ADR-046 |
| S-G3 | 最终 ZIP 绑定发行记录并复验 | 通过（P78 闭环） | P78 报告 §5 / §7 |
| S-G4 | ADR-010 获产品所有者批准 | 通过（2026-11-16 用户批准；P77 闭环） | P77 报告 §5 |
| S-G5 | 产品所有者作出批准 | 发行部分已批准（第一步） | ADR-046 Q10=(C)；P76 §12；P131 建议维持（建议态、不构成门表更新） |
| S-G6 | 依赖字段满足且四道剩余门闭合 | 门级侧成立（P80 合并判定） | P80 报告 §5 / §6 |
| S-G7 | 全 AT 通过且 T018 完成且 §14 全 exit | 不可达（合成门） | `docs/validation/s1-exit.md:52` / `:56`–`:58` / `:60` |
| S-G8 | 受监督路径可在真实 CLI 与真实候选下端到端运行 | blocked | P142 判定式 false + 推翻条件④ 首命中（不宣称解锁）；P131 建议维持 blocked（建议态） |

- 判定式：`S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（P1 真 / P2 假 / P3 假）。
- 本片对上述门态只读引用、不重裁、不新取证。

## 4 解锁路径盘点（只读引用；逐项附前提 / 周期 / 不确定性 / 证据现状）

- 4.1 identity/closure 记录类耐久路径：前提 = 新协议修订片 + 证据生产片（Windows 本机 c6slot 前提 P）+ 解析器接线片；周期 = 长；不确定性 = 高（P136 机制 D unresolved、P139 统计分辨率受限）；证据现状 = 恒 `unproven`（P140 / P141 已闭环，P137 事实包照录）。
- 4.2 真实 host-auth 候选验证路径：前提 = 真实候选凭据 + 新鲜度窗口内重生成证据（P135 教训）+ 提升会话执行；周期 = 中；不确定性 = 中高；证据现状 = 缺（P135 / P142 残余：真实 host-auth 候选未验、终局未结算）。
- 4.3 S-G8 复验路径：前提 = 4.1 与 4.2 落地且七项口径逐项可判整体通过；周期 = 中；不确定性 = 高；证据现状 = false；边界 = 即便逐因子全真亦仅进入可重评面，不构成解锁。
- 4.4 S-G1 重评路径：前提 = 三因子（真实启动 / 准入证据 / 计费记录）翻真；周期 = 中；不确定性 = 高；证据现状 = 维持「不通过」建议（P143）。

## 5 选项与裁定结果

- A「按现状收口」：S1 发行以已达成门为界；门表零改动；成本最低。
- B「继续解锁」：启动 4.1 → 证据 → S-G8 复验 → S-G1 重评；S1 保持 pending；周期长、成本高。
- C「目标重定义」：门表 + 契约 / 准则改动，产品级重裁；门槛最高，须同轮明确授权。
- D「组合 / 其它」：**用户裁定 = D（A + 另立解锁候选登记）**；本片只落 A 的收口与候选登记位，不启动解锁链。

## 6 解锁候选登记（台账单一登记位）

- 位置：`docs/t027/REMAINING_SLICES{,_EN}.md` P147 段的「解锁链候选登记（未启动，2026-12-29 送达）」段。
- 内容：解锁链 = P137 协议修订 → identity/closure 证据 → S-G8 复验 → S-G1 重评；依赖 = 用户点名；体例照 P137 候选段、不新造语义、不改冻结件。
- 状态：未启动；本片不宣称任何门解锁。

## 7 变更概要与显式零改动清单

- 必改：报告对（本件与 `_EN` 镜像）；证据包（`MANIFEST.md` + `SHA256SUMS.txt`）；台账 P147 段（候选转正 + 裁定 + 候选登记 + 完成记录）；`docs/DEV_PLAN{,_EN}.md` P1.9 P147 条目；`docs/ADR_REGISTER{,_EN}.md` ADR-073（ADR max 72→73）。
- 可能改（预判零改动，全列 8 项）：`docs/validation/s1-exit{,_EN}.md`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`docs/PRODUCT_REQUIREMENTS{,_EN}.md`、`docs/INSTALLATION{,_EN}.md`、`docs/OPERATIONS{,_EN}.md`、`docs/SECURITY{,_EN}.md`、`docs/ARCHITECTURE{,_EN}.md` / `docs/BUSINESS_WORKFLOWS{,_EN}.md`。
- 不动：`tools/gates/**` 判据本体、`internal/**` 全部、P36 `docs/validation/strategic-planning-2026-10-31{,_EN}.md`（冻结不追改）、v125 及更早快照（冻结）、P125–P146 报告对与证据包（冻结不追改）、README、`docs/DOCUMENTATION_PLAN{,_EN}.md`、`S1_SUPPORT_MATRIX` / `RELEASE_NOTES`、sessbridge、tmp 工作集、`.github`。
- 零改动机械证据：门表 / CONTRACTS / 准则 / P36 的 `git diff --cached --numstat` 为空（见 §10）。

## 8 证据包与校验

- 证据根：`docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/`；条目 = 步骤 0 三件（`00-briefing.md` / `freedom-list.md` / `input-list.md`）+ 步骤 0 基线（`00-step0/`）+ 方案书（`01-plan/01-proposal-r1.md`）+ 停点 1（`02-stop1/` 候选与裁定）+ 事实核对（`03-verify/`）+ 审查归档（`04-reviews/`）+ 门禁读数（`05-gates/`）+ 派单回执（`06-dispatch-receipts/`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`，不含 `MANIFEST.md` 与校验件自身）；`MANIFEST.md` 为 ⑧b 定稿重算版本。
- 披露：证据包根级件按 G8-a 形态要求随 `MANIFEST.md` 一并登记；`06-dispatch-receipts/` 六字段（role / model / stage / startedAt / reason / retryOf）。

## 9 审查链

### 9.1 审查链表

| 环节 | 模型 | 结论 | 归档 | 回执 |
|---|---|---|---|---|
| ① r1 方案书评审 | `DeepSeek V4 Pro (deepseek)` | 5 项 Low / Info（无 Medium+） | `01-plan/01-proposal-r1.md` | `06-dispatch-receipts/01-role1-r1.md` |
| ① r2 修订复核 | `DeepSeek V4 Pro (deepseek)` | 5/5 项闭合、无 Medium+ | `01-plan/01-proposal-r1.md` | `06-dispatch-receipts/02-role1-r2.md` |
| ③ 事实核对 | `DeepSeek V4.1 Flash (deepseek)` | 6/6 项 PASS（VERIFY: PASS） | `03-verify/03-fact-check-report.md` | `06-dispatch-receipts/03-role3.md` |
| ⑤ 预审 r1 | `DeepSeek V4 Pro (deepseek)` | PASS WITH FIXES（2 Medium + 2 Low + 2 Info，已整改） | `04-reviews/05-pre-review-r1.md` | `06-dispatch-receipts/05-pre-review-r1.md` |
| ⑤ 预审 r2 | `DeepSeek V4 Pro (deepseek)` | PASS（5/5 项 CLOSED） | `04-reviews/05-pre-review-r2.md` | `06-dispatch-receipts/11-pre-review-r2.md` |
| ⑥ 独立扫描 | `MAI Code 2 Flash (copilot)` | PASS（2 Low） | `04-reviews/06-independent-scan.md` | `06-dispatch-receipts/06-independent-scan.md` |
| 盲审 | `GPT-5.3-Codex (copilot)` | PASS（0 发现） | `04-reviews/08-blind-review.md` | `06-dispatch-receipts/07-blind-review.md` |
| ⑦ 终审 r1 | `GPT-5.3-Codex (copilot)` | PASS WITH FIXES（2 Low + 2 Info，已整改） | `04-reviews/09-final-review-r1.md` | `06-dispatch-receipts/09-final-review-r1.md` |
| ⑦ 终审 r2 | `GPT-5.3-Codex (copilot)` | PASS（2 项 CLOSED） | `04-reviews/09-final-review-r2.md` | `06-dispatch-receipts/12-final-review-r2.md` |
| GLM ×3 | `GLM-5.3-Flash (glm)` | 通过（batch1–3 合并一次调用，如实登记） | `06-glm/batch1-3.md` | `06-dispatch-receipts/10-glm-batch.md` |
| ⑧ 文档 | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE（七项必备件齐备） | 报告对与证据包 | `06-dispatch-receipts/13-docs.md` |

### 9.2 审查结论摘要

- ① 两读（r1 + r2）皆为方案书阶段；5/5 项闭合、无 Medium+ 遗留。
- ③ 6/6 项 PASS；⑤ r1 PASS WITH FIXES → r2 PASS（5/5 项 CLOSED）；⑥ PASS（2 Low 已记录）；盲审 PASS（0 发现）；⑦ r1 PASS WITH FIXES → r2 PASS（2 项 CLOSED）；GLM 通过；⑧ DOCS: DONE。
- 全片无门解锁宣称、门表零改动；评审结论均以归档件为准。

### 9.3 ⑥ 转录口径

- ⑥ 跳过：⑥ 输出含 Low 行而结论为 PASS，逐字转录将违反 sixstage 契约（Severity 行 ⇔ FINDINGS），故不复写转录、以归档件 `04-reviews/06-independent-scan.md` 为准。

## 10 门禁结果

| 项 | 判据或内容 | 读数 |
|---|---|---|
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0` | tree / index 均 `TOTAL_FAIL=0`（`00-step0/`） |
| gate selftest | `SELFTEST: PASS 849/849` | `SELFTEST: PASS 849/849`（`00-step0/selftest-baseline.txt`） |
| ⑨ tree 作用域 | 终稿 tree 门禁 | `TOTAL_FAIL=0`（`05-gates/gate-final-tree.txt`） |
| ⑨ index 作用域 | 终稿 index 门禁 | `TOTAL_FAIL=0`（`05-gates/gate-final-index.txt`） |
| 双语镜像 / numstat | 报告对镜像、登记文档对 numstat 对称 | 报告对双向行数相等（六形状全 true）；numstat 对称（ADR +1/-0、DEV_PLAN +1/-0、台账 +29/-0、报告对 +194/-0）；G3(a) PASS |
| G4b / 编码 | `unknown=[]`、BOM + LF | G4b `newCjk=457 unknown=[]`；G4a 全量 OK（index 作用域同为 OK） |

## 11 ⑧c 收尾

- ⑧c 收尾已执行：清除 `tmp/P147-S1-STRATEGIC-DIRECTION/` 整目录；tmp 顶层复核 = `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/` + `P133-S2-BYOK-ACL-ADMISSION/`。

## 12 计量

- 探针 0；R = 0、D = 0；环境：Windows 本机、无 VM、无代理。
- 审查额度：① 2/2 · ② 0（预判不派）· ③ 1 · ⑤ 2/2 · ⑥ 1/3 · 盲审 1（另计 +1）· ⑦ 2/2 · GLM ×3（合并一次调用）· ⑧ 1。
- 提交授权：用户 2026-12-29 同轮授权 2 commit + 2 push（仅 origin SSH、绝不 gitee）；主提交与推送已执行。

## 13 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户 2026-12-29 同轮授权 2 commit + 2 push；主提交 push `c2d0897..06a7ac9 main -> main`（仅 origin SSH，绝不 gitee） |
| 提交号 | `06a7ac9`（提交信息 `docs: record P147 S1 strategic-direction ruling (option D) and unlock candidate registration`；暂存集 40 项、+2113）；§11.2 回填提交为 docs-only（其 hash 与回填 CI run 见 ⑩ 终态回执，self-hash 不入库） |
| CI run 号 | `52450912305`（head `06a7ac9`） |
| CI 结论 | **success**：Go ubuntu-latest / Go windows-latest 双腿 success（Candidate build / Candidate probe / Bootstrap 三腿 skipped 属预期）；两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=40`、`TOTAL_FAIL=0`；两腿包级 `ok` 含 `internal/adapters`（ubuntu 15.861s / windows 116.268s）、`internal/console`（7.192s / 47.606s）、`internal/tickets`（3.587s）、`internal/guard`（2.118s）等 15 包；ubuntu Race 腿 success（`internal/adapters` 107.150s / `internal/console` 28.559s /`internal/tickets` 8.611s）；ubuntu Contract fixtures 腿 success |
| §11.2 回填 | docs-only 回填提交（仅 origin；hash 见 ⑩ 终态回执）；回填提交 CI 只作观察记录、不再新增提交 |

## 14 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 方案书评审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 5 项 Low / Info | `06-dispatch-receipts/01-role1-r1.md` |
| ① 方案书修订复核 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | RE-REVIEW: PASS | `06-dispatch-receipts/02-role1-r2.md` |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 6/6 项 PASS | `06-dispatch-receipts/03-role3.md` |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PASS WITH FIXES | `06-dispatch-receipts/05-pre-review-r1.md` |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | `06-dispatch-receipts/11-pre-review-r2.md` |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | PASS | `06-dispatch-receipts/06-independent-scan.md` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` | PASS | `06-dispatch-receipts/07-blind-review.md` |
| ⑦ 终审 r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` | PASS WITH FIXES | `06-dispatch-receipts/09-final-review-r1.md` |
| ⑦ 终审 r2 | independent-reviewer | `GPT-5.3-Codex (copilot)` | RE-REVIEW: PASS | `06-dispatch-receipts/12-final-review-r2.md` |
| GLM batch | deep-reasoner | `GLM-5.3-Flash (glm)` | 通过 | `06-dispatch-receipts/10-glm-batch.md` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE | `06-dispatch-receipts/13-docs.md` |

## 15 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/p147-s1-strategic-direction.md	repo
docs/validation/p147-s1-strategic-direction_EN.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-briefing.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/03-verify/03-fact-check-report.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/06-independent-scan.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/08-blind-review.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/09-final-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/09-final-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/01-role1-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/02-role1-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/03-role3.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/05-pre-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/06-independent-scan.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/07-blind-review.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/09-final-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/10-glm-batch.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/11-pre-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/12-final-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/13-docs.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-glm/batch1-3.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/MANIFEST.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/SHA256SUMS.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/freedom-list.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/input-list.md	repo
```
