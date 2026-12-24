# input-list（P137 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v116 快照 | `docs/t027/CHECKLIST_v116{,_EN}.md` §二/§四/§六 | P136 事实包、队列与待裁定（下一项 = 待用户点名新方向；P137 候选排队） |
| 2 | P136 报告对 | `docs/validation/p136-s2-launch-terminal-durability{,_EN}.md` | 机制 D 结论、解析器零改动、反外推守恒、P137 候选段 |
| 3 | P136 停点 1 裁定转录 | `docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-ruling.md` | 机制 D + P137 候选登记（协议先行修订 + 独立评审 + C6 接缝范围句落地） |
| 4 | CONTRACTS 现行段 | `docs/CONTRACTS{,_EN}.md`（发布耐久等级与升级条件 / Windows 升级路径 / C6 判定路径 / §7 附件 C / 记录类覆盖边界句） | 修订对象与守恒边界 |
| 5 | B3b 结论账本 | `docs/validation/t027-b3b-durability{,_EN}.md` | C1 永不 proven、C2 proven 分级、不整体升级句、前提 P |
| 6 | A7 装置先例与 P134/P136 装置 | `tools/p134-rig/`、`tools/p136-rig/`（冻结只读）；P136 报告 §2/§3 | 三要件映射与允许集判据的先例输入 |
| 7 | P126 协议先行先例 | `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | CONTRACTS 修订 + 独立评审的切片形态与报告体例 |
| 8 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR-052/053/062/063；ADR max 63） | ADR 体例与顺延预告（ADR-064） |
| 9 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明（不宣称解锁） |
| 10 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1 | 白名单、文档形态分层、额度、盲审触发、步骤 0 通则 |
| 11 | 本机基线读数 | `tmp/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-baseline-{index,tree,ci}.txt`、`selftest-baseline.txt` | 步骤 0 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 849/849 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v116 及更早快照、P125–P136 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则正文 v1.99 只读（本片零改动声明）。
- `tools/p134-rig/`、`tools/p136-rig/` 冻结只读。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
- 零生产代码、零解析器改动（P136 结论在修订生效前逐字不变）。
