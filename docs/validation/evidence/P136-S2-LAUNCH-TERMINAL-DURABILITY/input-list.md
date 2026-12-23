# input-list（P136 S2-LAUNCH-TERMINAL-DURABILITY 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v115 快照 | `docs/t027/CHECKLIST_v115{,_EN}.md` §二（P134+P135 事实包）/§四/§六 | 当前锚点、P134+P135 收束事实、队列与待裁定（下一项 = 待用户点名新方向） |
| 2 | P135 报告与提升腿转录 | `docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md` + `docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/09-elevated/01-real-dispatch-transcript.txt` | RecordLaunchReceipt 阻断实证（launch 类无证据、fail-closed） |
| 3 | P134 报告 | `docs/validation/p134-s2-durability-evidence-production{,_EN}.md` | A7 装置 + R-C 证据生产先例 + c6slot 机制 + 反外推 + OB-165/166 例外登记 |
| 4 | A7 先例 | `docs/validation/t027-b3b-durability{,_EN}.md` | 前提 P / kill 矩阵 / 允许集 / 五条件 |
| 5 | 解析器现状 | `internal/adapters/agent_runner_replay_store.go:74-89`；`agent_runner_replay_store_windows.go`；`agent_runner_replay_store_c6_evidence.go` | productionEvidence 仅 1 条 R-C；Launch/Terminal 恒 unproven 注释 |
| 6 | CONTRACTS | `docs/CONTRACTS{,_EN}.md` C1/B1/B2 | 升级前置 + 记录类覆盖边界 |
| 7 | P126 / P127 报告 | `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md`（P126）；`docs/validation/s2-assembly-identity-wiring-2{,_EN}.md`（P127） | B1 记录类覆盖边界；Windows 耐久证据驱动解析 |
| 8 | P121 / P124 证据包 | `docs/validation/evidence/P121-S2-SG8-REVALIDATION/`、`docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/` | A7 测试腿参照 |
| 9 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明对象（只读） |
| 10 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1 | 产品任务登记 / 角色矩阵 / 成本上限 / 盲审窗口 / 步骤 0 通则 |
| 11 | 台账与 DEV_PLAN | `docs/t027/REMAINING_SLICES{,_EN}.md`（P135 段）+ `docs/DEV_PLAN{,_EN}.md` P1.9 | P136 段格式模板；DEV_PLAN P1.9 追加条目 |
| 12 | P135 tmp 工作集 | `tmp/P135-S2-REAL-DISPATCH-PILOT/`（gen / inputs / bin / acl-state / baseline-store / real-tree） | 〇.5 承接：只读复用（不属本片临时件，⑧c 不清除） |
| 13 | 本机基线读数 | `docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/` | 步骤 0 三作用域 TOTAL_FAIL=0 与 SELFTEST 基线留痕 |

## 读取纪律

- 全部输入按只读引用；不在本片修改（冻结对象列于起跑消息七「不动」清单）。
- 行号仅作定位提示，以磁盘原文为准；发现漂移先登记。
