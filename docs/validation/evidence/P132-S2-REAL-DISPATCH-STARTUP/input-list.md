# input-list（P132 S2-REAL-DISPATCH-STARTUP 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v112 快照 | `docs/t027/CHECKLIST_v112{,_EN}.md` §一/§二（P131 事实包）/§四/§六 | 当前锚点、P131 收束事实、队列与待裁定（待用户点名） |
| 2 | P114 报告 | `docs/validation/s2-startup-ruling{,_EN}.md` | 方向 1 选型（A1 优先 / A2 备选 / B1 host-auth 腿 / C Linux 对照）、BYOK secret 腿先行、S-G8 解锁断言 |
| 3 | P122 报告 §4 | `docs/validation/s2-pre-reassessment{,_EN}.md` | S-G1 重评触发条件（真实 dispatch + permit 认领 + completed 与计费记录） |
| 4 | P125 报告 §5 | `docs/validation/s2-gate-reassessment{,_EN}.md` | 候选议题余项处置建议 |
| 5 | P131 报告 §3/§5 | `docs/validation/p131-s2-post-reassessment{,_EN}.md` | S-G5 第二步批准前置清单 + S-G8 判定式逐因子现状 |
| 6 | P127 报告 §3.1/§3.2 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` | C1 生产选择面门禁 + 三前置 真/假/假 现状 |
| 7 | P126 报告 | `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | B1 记录类覆盖边界、协议先行修订面 |
| 8 | P116 证据包 | `docs/validation/evidence/P116-S2-ACL-PROVISION/` | 供给资产与 icacls 合并坑根因，A3 复用输入 |
| 9 | 门表现状 | `docs/validation/s1-exit{,_EN}.md` | 门表零改动对象（只读，零改动） |
| 10 | ADR 背景 | `docs/ADR_REGISTER{,_EN}.md`（ADR-044/045/049/051/052/053/054） | 门依据链、S2 启动裁定、试点双轨①、协议先行与三缺口裁定 |
| 11 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §7.5 / §7.7 / §13.1 | 登记口径、额度行、盲审窗口口径（v1.99）、步骤 0 通则 |
| 12 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md`（P131 段）+ `docs/DEV_PLAN{,_EN}.md` P1.9 | P132 段格式模板、完成记录与状态行；DEV_PLAN P1.9 追加条目 |
| 13 | 本机基线读数 | `tmp/P132-S2-REAL-DISPATCH-STARTUP/step0-{tree,index,ci}.txt` | 步骤 0 三作用域 `TOTAL_FAIL=0` 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- P124–P131 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/`、准则 v1.99 与 `tools/gates/**` 只读，且本片须证明零改动。
