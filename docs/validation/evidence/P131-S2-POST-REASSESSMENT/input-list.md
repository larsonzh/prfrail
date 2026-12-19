# input-list（P131 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v111 快照 | `docs/t027/CHECKLIST_v111{,_EN}.md` §一/§二（P130 事实包）/§四/§六 | 当前锚点、P130 收束事实、队列与待裁定（S2 后重评项） |
| 2 | P80 报告 §7 | `docs/validation/sg6-gatelevel-consolidate{,_EN}.md` | S2 后重评顺序（S-G5 第二步 / S-G1-S-G8 重评前提 / S-G7 不可达 / P79 已履行） |
| 3 | P125 报告 | `docs/validation/s2-gate-reassessment{,_EN}.md` | S2 前重评（S-G1/S-G8 判定线、候选议题余项、门表零改动五件机械证据） |
| 4 | P124 报告 §3/§7 | `docs/validation/s2-sg8-revalidation-2{,_EN}.md` | 判定式逐因子、七项口径四列、四反例、推翻条件、解锁路径缺口三项 |
| 5 | P121 报告 | `docs/validation/s2-sg8-revalidation{,_EN}.md` | 复验基线（七项四列基线、四反例证据、ce3 根因件） |
| 6 | P127 报告 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` | 三缺口实现（生产选择面门禁 / Step 6b 身份观测接入 / Windows 耐久解析；三前置真值 真/假/假） |
| 7 | P126 报告 | `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | 协议先行 CONTRACTS 修订（身份观测域 `:1` / 发布耐久升级路径 / 生产选择面边界） |
| 8 | P122 报告 | `docs/validation/s2-pre-reassessment{,_EN}.md` | 重评触发条件与所需证据 |
| 9 | 门表现状 | `docs/validation/s1-exit{,_EN}.md` | 门表零改动对象（只读，零改动） |
| 10 | ADR 背景 | `docs/ADR_REGISTER{,_EN}.md`（ADR-044/045/049/051/052/053/054/055/056/057） | 门依据链、S2 启动裁定、试点双轨①、协议先行与三缺口裁定 |
| 11 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §7.7 / §7.5 / §1.8.2 | 盲审窗口口径（v1.99）、额度行（v1.98）、DEV_PLAN P1.9 登记口径 |
| 12 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md`（P130 段）+ `docs/DEV_PLAN{,_EN}.md` P1.9 | P131 段格式模板、完成记录与状态行；DEV_PLAN P1.9 追加条目 |
| 13 | 本机基线读数 | `tmp/P131-S2-POST-REASSESSMENT/00-step0/step0-{tree,index,ci,selftest}.txt` | 步骤 0 三作用域 `TOTAL_FAIL=0` 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- P124–P130 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/`、准则 v1.99 与 `tools/gates/**` 只读，且本片须证明零改动。
- `tmp/P124-S2-SG8-REVALIDATION-2/` 按 §17 保留，不得清理。
