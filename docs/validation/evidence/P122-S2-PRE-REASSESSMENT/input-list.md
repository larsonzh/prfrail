# input-list（P122 只读输入清单）

> 性质：本片为评估类切片，全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | P121 报告对 | `docs/validation/s2-sg8-revalidation{,_EN}.md` | 判定式 false 结论、七项口径四列证据、四反例、三项候选议题 |
| 2 | P121 证据包 | `docs/validation/evidence/P121-S2-SG8-REVALIDATION/` | 结论的证据锚（ce3-03、seven-items、probe-ledger 等） |
| 3 | P114 方案书 | `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md` §4/§5 | 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3`、四反例、五子片路线图 |
| 4 | P114 报告对 | `docs/validation/s2-startup-ruling{,_EN}.md` | 停点 1 裁定 a–e 转录 |
| 5 | P112 报告对 | `docs/validation/s2-sg8-validation{,_EN}.md` | 方向 2 收口与结构性 blocked 归因 |
| 6 | P115 / P116–P118 / P120 报告对 | `docs/validation/s2-managed-identity{,_EN}.md`、ACL 供给报告对、`docs/validation/s2-identity-evidence{,_EN}.md` | S2 前四子片现状 |
| 7 | v102 快照 | `docs/t027/CHECKLIST_v102{,_EN}.md` §二/§四/§五/§六 | 当前锚点、队列、观察项、待裁定 |
| 8 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8 | 角色矩阵、额度、盲审触发、试点、主控档位 |
| 9 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md` | P121 完成记录与已知缺陷表 |
| 10 | 代码锚点（只读） | `internal/adapters/agent_runner_replay_dispatcher.go`、`internal/adapters/agent_runner_pinned_cli.go`、`internal/console/runtime_agent.go` | P1 半面缺口的行号复核 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- 报告对与证据包（P112–P121）冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md` 只读，且本片须证明零改动。
