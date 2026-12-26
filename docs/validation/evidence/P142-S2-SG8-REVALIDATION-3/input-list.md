# input-list（P142 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v119 快照 | `docs/t027/CHECKLIST_v119{,_EN}.md` §二/§四/§六 | P141/P140 事实包、队列与待裁定（下一项 = 待用户点名新方向；S-G8 复验候选已登记） |
| 2 | P114 方案书 §4 | `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md` §4 | 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3`、四反例、四推翻条件、正向证据路径 |
| 3 | P108 §4.3 七项口径 | `docs/validation/s2-enforcement-hookup{,_EN}.md` §4.3 | 七项验收口径原文（①–⑦） |
| 4 | P121 报告对 | `docs/validation/s2-sg8-revalidation{,_EN}.md` | 复验基线（判定式 false、七项四列模板、四反例） |
| 5 | P124 报告对 | `docs/validation/s2-sg8-revalidation-2{,_EN}.md` §3/§7 | 判定式 + 七项口径 + 四反例 + 三缺口 |
| 6 | P125 报告对 | `docs/validation/s2-gate-reassessment{,_EN}.md` §4.1 | 判定式逐因子表与 S2 前重评口径 |
| 7 | P131 报告对 | `docs/validation/p131-s2-post-reassessment{,_EN}.md` §1/§5.1 | S-G8 复验面预登记 + 判定式建议口径 |
| 8 | P127 报告对 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` | 三缺口实现 + 三前置真值 真/假/假 |
| 9 | P135 提升腿事实包 | `tmp/P135-S2-REAL-DISPATCH-PILOT/`（`03-real-dispatch-transcript-rerun-20261226.txt`、`real-tree/run-root/`、`probe/`、`acl-state-rerun7/`、`acl-state-rerun6/`） | 2026-12-26 真实 dispatch 终态、环境前置闭环、探针四腿输出（只读引用、不重跑、原件 SHA256 引用） |
| 10 | P141 报告对 | `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md` | 五名闭集、四发布点独立门控、c6slot 三条目、L/T intent proven |
| 11 | P140 报告对 | `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` | 记录类覆盖边界与 C6 覆盖三名、identity/closure 独立门控恒拒 |
| 12 | P122 报告对 | `docs/validation/s2-pre-reassessment{,_EN}.md:112` | 预登记风险「权限与特权缺失 Medium+」（四特权）与提升腿口径 |
| 13 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明（不宣称解锁、不自行判 S-G 门） |
| 14 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.7.4 / §5.2 / §7.5 / §7.7 / §13.1.6 / §13.1.18 | 临时授权五要素、⑦ 组合条款、成本上限、盲审触发、步骤 0 通则与 `GOOS=linux vet` 对向、文档同步 |
| 15 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR-061/063/064/065/066/067 先例；ADR max 67） | 体例与顺延预告（ADR-068） |
| 16 | CONTRACTS（P140/P141 修订后） | `docs/CONTRACTS{,_EN}.md` | 环境前置登记落点候选案 A；判定式复验的契约事实锚（记录类覆盖边界句 / 发布耐久等级与升级条件 / 身份观测域 / 生产身份选择面边界） |
| 17 | INSTALLATION | `docs/INSTALLATION{,_EN}.md` | 环境前置登记落点候选案 B |
| 18 | 步骤 0 基线读数 | `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/`（`gate-baseline-{index,tree,ci}.txt`、`selftest-baseline.txt`、`baseline-summary.md`） | 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 849/849 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v119 及更早快照、P121–P141 报告对与证据包冻结，不追改、不回写（含 P136 rig、P139 证据、P140/P141 证据）。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则正文 v1.99 只读（本片零改动声明）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
