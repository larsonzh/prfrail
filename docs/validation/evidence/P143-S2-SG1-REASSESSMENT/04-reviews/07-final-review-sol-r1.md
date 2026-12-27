# P143 ⑦ 终审报告 r1（Sol Max · M 档 1+2 第 1 读）

## 审查范围

只读核对 P143 方案书、停点 1 裁定、最新差异快照、可取得的审查件与派发回执，以及 P122、P125、P142 和 P135 的关键原文与工件。基线按落盘记录为 `84a9594a8cf98f1d44ff82e331fd507043599c5e`，准则 v1.99。本轮未修改文件，未运行构建、测试、探针或重跑提升腿。

**证据支持维持 S-G1「不通过」的建议；本轮不能通过的是审查闭环，不是该建议的证据链。**

## 发现表

| 编号 | SEVERITY | 位置 | 说明 | 修法建议 |
|---|---|---|---|---|
| R1-M1 | Medium | [⑤ 派发回执](tmp/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/05-pre-review-r1.json#L4)、[§5.3 闭环纪律](docs/DELIVERY_DIRECTIVE.md#L622) | 指定的 ⑤ r1 报告在审查目录和最新差异快照中均未找到。回执只证明派发，不能核验 `PASS WITH FIXES` 原文、F-1 的修复，或 F-2 至 F-5 的处置是否充分；也未见 ⑤ 复审回执。 | 从原会话逐字归档 ⑤ r1，逐项挂接处置证据。若 F-1 属须重审的整改，出示已完成的 ⑤ 复审，或在既定 `1+1` 内按 §5.3 补做。 |
| R1-M2 | Medium | [§7.3 锚定硬隔离](docs/DELIVERY_DIRECTIVE.md#L844)、[输入包 §4.5](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md#L76)、[输入包 §5](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md#L81) | 准则要求「⑦ 首轮只给切片定义、diff、契约原句、只读约束」。本轮派单同时提供了检查清单、前序审查结论和已判闭合的信息，停点裁定未登记此项例外。本报告可作为核验记录，不能记作满足硬隔离的首读。 | 如实登记本轮输入偏离，保留原记录。尚未接触前序结论的同环交叉腿使用隔离输入；若无法在既定授权内补足独立性，停报裁定，不自行加轮。 |
| R1-L1 | Low | [台账 CN](docs/t027/REMAINING_SLICES.md#L3715)、[台账 EN](docs/t027/REMAINING_SLICES_EN.md#L3702)、[④ 门禁汇总](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gate-index-04.txt#L52) | 原状态时态已修，但现写「④ 本地验证全绿」；④ 的 index 快照仍有预期的 G8-a 红项，`TOTAL_FAIL=1`。 | 双语注明「④ 原生检查通过；G8-a 待 ⑧a 封包、⑨ 复核」，不把阶段性红项写成全绿。 |
| R1-I1 | Info | [GLM batch1 备注](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/06-glm/batch1.md#L27)、[③ 变更清点](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/03-verify/03-fact-check-report.md#L34) | GLM 将 20 个未跟踪件与 ③ 的 17 项总变更直接对比。③ 实为 6 项已跟踪修改、11 个未跟踪件。允许路径的判定不受影响。 | 汇总时按相同口径比较，保留历史原件。 |

## 核对通过项

- **判据与结论形态。** [v105](docs/t027/CHECKLIST_v105.md#L159)、[v120](docs/t027/CHECKLIST_v120.md#L253) 均为「CLI 可真实启动经准入的 AI 候选并计费」。按 [ADR-046](docs/ADR_REGISTER.md#L57) 和[停点 1 裁定](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-ruling.md#L9)，仅建议维持「不通过」，保留待用户裁定的性质，不更新门表、不使用中间状态、不宣称 S-G1 或 S-G8 解锁。S-G8 不在本片。
- **三因子均不成立。** [P142 §3](docs/validation/p142-s2-sg8-revalidation-3.md#L45) 与[槽位对账](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md#L8) 支持 permit 已消费、R 与 launch-intent 有载荷、离线 stub 已启动；但回放 identity 发布被拒，进程被回收，完成槽为空，链终态为 `FAILED`。真实 argv 上放行不等于真实 host-auth 候选的矩阵准入；`usage.json` 可解码也不等于计费，[账本](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/cost-ledger.json#L44) 为 `settledAmountMicros=0`，无 R/C 结算条目。
- **重评入口未达。** [P122 §4](docs/validation/s2-pre-reassessment.md#L64) 与 [P125 §3.4](docs/validation/s2-gate-reassessment.md#L68) 同口径：P123/P127 前置、permit、R 已满足；`launch-intent→identity`、`completed`、计费记录均未满足。P3 七项也未全部可执行且通过；可用性记录不替代 run 级证据。
- **⑥ 与盲审既有发现。** ⑥ 原结论为 `INDEPENDENT SCAN: PASS`；两份报告指出的状态时态已双语回写。盲审 M-1 已由[输入包勘误](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md#L76) 消解：更正值与 ③ 落盘实算及 [P142 冻结校验表](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/SHA256SUMS.txt#L11) 一致。保留 ⑥ 原文合理，定稿 §5.1 须承接勘误。
- **登记与边界。** [ADR-069 CN](docs/ADR_REGISTER.md#L80)、[EN](docs/ADR_REGISTER_EN.md#L81)、台账及 [DEV_PLAN CN](docs/DEV_PLAN.md#L248)、[EN](docs/DEV_PLAN_EN.md#L249) 关键口径一致；numstat 双语分别为 `+1/-0`、`+26/-0`、`+1/-0`。[最新差异](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-input-changes.diff) 未命中准则、CONTRACTS、门表、schemas、157 件 fixtures、`tools/gates/**`、生产代码、冻结报告或证据包。门表双语仍为 `BLOCKED`，③ 记录两版门表及两版 CONTRACTS 的哈希与基线相等。未见本片 commit、push 或新增探针记录。
- **流程与计量。** ② 未派符合本片零实现裁定及 P125/P131 先例，升级条款未触发。可见的七份回执均具 OB-161 六字段；身份语义触发的盲审先于 ⑦、独立计数，不推进比例抽查窗口。历次同类片 P125/P131/P141 按高风险档 `1+3` 或 `1+4`；本片按 §7.5 M 档 `1+2`，第二次复审收窄输入，Neon Extra High 交叉一次同环。预算背景为本月 Copilot Max 已用 99%；本片取档非降档、不按 OB-37 登记，不得作先例。

## 未覆盖声明

- ④ 存档显示 G4b `unknown=[]`、G6-4 `PASS`；G4a 排除了证据树。已抽核部分归档 Markdown 的 BOM，未逐件验证最终包的 BOM/LF。双语定稿、`MANIFEST.md` / `SHA256SUMS.txt`、⑨ 三作用域及 §7.7 A12 独立佐证均未验收；Neon 同环实派也未见回执。
- 未重新计算哈希或查询实时 Git／远端状态。P135 仅核对转录件抽样和既存哈希记录，不能证明被忽略的整个工作集零改动。⑨ 仍需按停点裁定出示门表、CONTRACTS 和准则双语对的基线哈希与空差异证据。

FINAL REVIEW: FINDINGS