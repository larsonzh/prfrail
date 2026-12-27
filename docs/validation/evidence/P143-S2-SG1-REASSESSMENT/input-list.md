# input-list（P143 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v120 快照 | `docs/t027/CHECKLIST_v120{,_EN}.md` §二/§四/§六 | P142/P141 事实包、队列与待裁定（下一项 = 待用户点名新方向；S-G1 重估候选已登记；S-G1 门行现状照录） |
| 2 | P125 报告对 §3 | `docs/validation/s2-gate-reassessment{,_EN}.md` §3 | S-G1 逐门判定建议 + 三因子现状表（真实启动 / 准入证据 / 计费记录）+ 重评触发条件转述 + 门表零改动证明 |
| 3 | P122 报告对 §4 | `docs/validation/s2-pre-reassessment{,_EN}.md` §4 | S-G1 重评触发条件原文与重评所需证据 |
| 4 | P76 报告 §4 | `docs/validation/s1-exit-closeout-assessment{,_EN}.md` §4 | Q2=(a) 判据字面口径（S-G1 不通过 / S-G2 通过） |
| 5 | ADR-046 | `docs/ADR_REGISTER{,_EN}.md` ADR-046 | 判据字面口径与否决 PARTIAL 折中口径（先例口径） |
| 6 | P142 报告对 | `docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md` | 最新事实输入：判定式 false（P1 真 / P2 假 / P3 假）、真实 dispatch 前半达成、identity 发布被拒、无 completed/无计费（`settledAmountMicros=0`）、环境前置登记案 B + OB-167 + ADR-068 |
| 7 | P142 证据包 | `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/` | P135 提升腿证据入库副本（03 转录件、run-root 终态工件、槽位对账件）与 ③ 事实核对报告 |
| 8 | P124 报告对 §3/§4 | `docs/validation/s2-sg8-revalidation-2{,_EN}.md` §3/§4 | S-G1 因子现状读数引用源（P125 因子表原引；七项口径四列） |
| 9 | P127 报告对 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` | 三缺口实现 + 装配身份接线在库 = P122 §4 触发条件前置证据 |
| 10 | P141 报告对 | `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md` | 五名闭集、四发布点独立门控、c6slot 三条目、L/T intent proven（仅 windows × 前提 P）、identity/closure 恒 unproven |
| 11 | P140 报告对 | `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` | 记录类覆盖边界与 C6 覆盖三名、identity/closure 独立门控恒拒 |
| 12 | P135 提升腿事实包 | `tmp/P135-S2-REAL-DISPATCH-PILOT/` | 2026-12-26 真实 dispatch 终态、环境特权闭环（只读引用、不重跑、原件 SHA256 引用） |
| 13 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明（不宣称解锁、不自行判 S-G 门）与门表现状只读 |
| 14 | v105 快照 §四 层 1 行 | `docs/t027/CHECKLIST_v105.md` §四 | S-G1 判据句主锚（只读） |
| 15 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.7.4 / §5.2 / §7.5 / §7.7 / §13.1.6 / §13.1.18 | 临时授权五要素、⑦ 组合条款、成本上限、盲审触发、步骤 0 通则与 `GOOS=linux vet` 对向、文档同步 |
| 16 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR-046 / ADR-061 / ADR-063 / ADR-064 / ADR-065 / ADR-066 / ADR-067 / ADR-068 先例；ADR max 68） | 体例与顺延预告（ADR-069） |
| 17 | 步骤 0 基线读数 | `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/`（`gate-baseline-{index,tree,ci}.txt`、`selftest-baseline.txt`、`baseline-summary.md`） | 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 849/849 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v120 及更早快照、P125–P142 报告对与证据包冻结，不追改、不回写（含 P136 rig、P139/P140/P141/P142 证据）。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则正文 v1.99 只读（本片零改动声明）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
