# P143 GLM batch1 报告

| # | 检查项 | 结果 | 证据锚（路径 + 行号提示） |
|---|---|---|---|
| 1 | v105 §四 层 1 行 S-G1 判据/状态/依据 | PASS | `docs/t027/CHECKLIST_v105.md` §四 执行队列（行号 145 起）→ 层 1 主线硬门（行号 151 起）→ S-G1 行（行号 159）：判据「CLI 可真实启动经准入的 AI 候选并计费」、状态「**不通过**（Q2=(a) 判据字面）」、依据「P76 §4；ADR-046」，三格逐字相符 |
| 2 | v120 S-G1 门行（判据相同 + 不通过 + P125 建议态依据） | PASS | `docs/t027/CHECKLIST_v120.md` §四 → 层 1 主线硬门 → S-G1 门行（行号 253）：判据句与 v105 逐字相同、状态「**不通过**（Q2=(a) 判据字面）」、依据含「P125 建议维持「不通过」（建议态，不构成门表更新）」（另含 P126 / P127 不宣称解锁） |
| 3 | s1-exit BLOCKED 行及 EN 同位 | PASS | `docs/validation/s1-exit.md` 行号 52 = `| 核心任务链与 fail-close 场景 | BLOCKED | …`；`docs/validation/s1-exit_EN.md` 行号 52 同位 = `| Core task chain and fail-closed scenarios | BLOCKED | …` |
| 4 | P125 §3.2 三因子行 + §3.4 触发条件转述 | PASS | `docs/validation/s2-gate-reassessment.md` §3.2（行号 54 起）：真实启动 / 准入证据（经准入的 AI 候选）/ 计费记录 三行齐备且均「不成立」；§3.4（行号 68 起）「重评触发条件（转述 P122 §4 口径，语义一致）」存在 |
| 5 | P122 §4 两句原文 | PASS | `docs/validation/s2-pre-reassessment.md` §4（行号 59 起）：「重评触发条件」句逐字含「装配身份接线片落地，S-G8 再次复验出现真实 dispatch（permit 认领、R 发布、launch-intent→identity），并出现 completed 与计费记录时，S-G1 进入可重评面」；「重评所需证据」句逐字存在 |
| 6 | P142 §3.1 判定式 + §3.4 七项口径 | PASS | `docs/validation/p142-s2-sg8-revalidation-3.md` §3.1（行号 45 起）：P1 真 / P2 假 / P3 假；§3.4（行号 75 起）：① 通过（仅可用性面）/ ② R-1 不可执行 / ③ 未通过（fail-closed）/ ④ 未执行（部分观测）/ ⑤ 部分 / ⑥ 部分 / ⑦ 未执行，七项逐条与磁盘一致 |
| 7 | P142 证据包关键工件读数 | PASS | `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/`：`final-error.json` error 串含 `AgentRunner launch identity unproven` 与 `spawned process reclaimed (stopped)`；`run-root/runs/usage.json` 逐字 `{"calls":2,"tokens":123,"durationMs":5}`；`run-root/cost-ledger.json` summary `settledAmountMicros` = 0、`unknownReservedAmountMicros` = 1000；`run-root/state-events.jsonl` 11 条、末条（agent-runner-event-11）chain `RUNNING`→`FAILED`；`slot-payloadlen-reconciliation.md` §1 槽位表 R 槽 payloadLen 1125 / launch-intent 815 / completion 与 terminal-intent 均 16 B 空槽（payloadLen 0） |
| 8 | P135 事实包转录件只读存在 | PASS | `tmp/P135-S2-REAL-DISPATCH-PILOT/03-real-dispatch-transcript-rerun-20261226.txt` 存在（30752 B；未重跑、未修改） |
| 9 | P141 §3.2 行为守恒 | PASS | `docs/validation/p141-s2-lt-durability-class-granularity-wiring.md` §3.2（行号 52 起）：行为守恒矩阵与结论行——c6slot 仅 request-completion + launch-intent + terminal-intent 在（windows × 前提 P + 预建成功）后 `proven`、`launch-identity` / `terminal-closure` 恒 `unproven` 不联动、Unix 五类 `proven` |
| 10 | P127 §3.1 三缺口实现 | PASS | `docs/validation/s2-assembly-identity-wiring-2.md` §3.1 三缺口实现（行号 69 起）：Gap 1（C1 选择面边界）/ Gap 2（Step 6b 身份感知观测）/ Gap 3（Windows 发布耐久）三行在库 |
| 11 | 门表 + CONTRACTS 四件哈希基线 | PASS | 终端 `Get-FileHash`（SHA256）实算：`s1-exit.md` = `078641…a4fc`、`s1-exit_EN.md` = `6cf72d…9c8a`、`CONTRACTS.md` = `31d7b5…c23d`、`CONTRACTS_EN.md` = `d5f3a6…088d`，四件与给定基线逐字符一致 |
| 12 | ADR-069 行（CN/EN 各 +1/-0） | PASS | `docs/ADR_REGISTER.md` 行号 80 / `docs/ADR_REGISTER_EN.md` 行号 81：ADR-069 = P143 立项 + 停点 1 裁定；CN 硬边界含「不宣称 S-G1/S-G8 解锁」、EN 硬边界含 `no S-G1/S-G8 unlock claim`；numstat 各 `+1/-0` |
| 13 | 台账 P143 段（CN/EN 对称） | PASS | `docs/t027/REMAINING_SLICES.md` P143 段（行号 3710 起，含起跑登记 2026-12-27 与停点 1 裁定段）与 `REMAINING_SLICES_EN.md` 对应段（行号 3697 起，Startup registration / Stop point 1 ruling 同构）；numstat CN/EN 各 `+26/-0` 对称 |
| 14 | DEV_PLAN P1.9 P143 行（CN/EN） | PASS | `docs/DEV_PLAN.md` 行号 248 / `docs/DEV_PLAN_EN.md` 行号 249：均含「停点 1 已裁定（2026-12-27，a–e，见台账 P143 段）」/ "stop point 1 ruled (2026-12-27, a–e, see the P143 ledger section)"；numstat 各 `+1/-0` |
| 15 | 方案书结论形态（三因子 / 触发条件 / 建议态 / 无 PARTIAL 词） | PASS | `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/01-plan/01-proposal-r1.md`：§3 三因子表三行结论均「不成立」+ 合取「均不成立 ⇒ 建议维持『不通过』」；§4 核查表总判定「前置已满足，事件 3 / completed / 计费记录未满足 ⇒ 触发条件未完全发生 ⇒ 不进入可重评面 ⇒ 建议维持『不通过』」；全文建议态（「建议、待用户裁定、不构成门表更新」）；「PARTIAL」仅出现为否定式/元引用；「部分」仅作 P142 七项口径（⑤/⑥）事实引用且所属因子结论仍「不成立」并明示「不折算为成立」 |
| 16 | 停点 1 裁定转录（a–e） | PASS | `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-ruling.md` 存在：a 重估方案书 / b 双语等价 / c 波及面同步 / d 环境确认 / e 轮次确认 五项齐备 + 边界照录 |
| 17 | fact-check 末行 | PASS | `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/03-verify/03-fact-check-report.md` 末行（终端磁盘实读）= `VERIFY: PASS` |
| 18 | porcelain 禁止路径扫描 | PASS | `git status --porcelain=v1 -uall`：6 个已跟踪修改（ADR_REGISTER / DEV_PLAN / REMAINING_SLICES 各 CN/EN，均在登记面）+ 20 个未跟踪件（全部位于 `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/**` 证据包内）；`s1-exit*`、`CONTRACTS*`、`DELIVERY_DIRECTIVE*`、`INSTALLATION*`、`schemas/`、`internal/`、`tools/gates/`、`CHECKLIST_v*`、P125–P142 报告对与证据包、`docs/validation/p1*.md`、`docs/validation/s2-*.md` 禁止路径命中 0 |

## 备注（如实登记，非 FAIL）

- 方案书（当前编辑器打开件）经工作区视图读取，其内容与 ③ fact-check 报告的磁盘实读结论交叉一致（三因子结论、触发条件总判定、建议态措辞均同）；关键机械读数（哈希、末行）均以终端磁盘实算为准。
- 未跟踪件数（20）较 ③ 报告时点（17）增加，为 ③ 之后证据包自然增长（03-verify / 04-reviews / 05-gates 各件），仍在允许范围、判定面不变。
- 台账 P143 段「状态」字段仍为「① 方案书进行中 / 停点 1 待用户裁定」与已追加的停点 1 裁定段并存，属中段态、预期 ⑧ 回填（③ 已作同类观察），不影响本批各项判据。
- 本批全程只读：仅文件读取、`Get-FileHash`、`git status`、`git diff --numstat`；未运行构建/测试/探针，未修改任何文件。

GLM-BATCH1: PASS
