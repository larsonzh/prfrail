# input-list（P124 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v104 快照 | `docs/t027/CHECKLIST_v104{,_EN}.md` §二（P123 事实包）/§四/§六 | 当前锚点、P123 收束事实、队列与待裁定 |
| 2 | P114 方案书 | `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md` §2/§4/§5 | 三方向对比、判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 与四反例、五子片路线图 |
| 3 | P114 报告对 | `docs/validation/s2-startup-ruling{,_EN}.md` | 停点 1 裁定 a–e 转录（判定式与四反例采纳口径） |
| 4 | P108 报告对 | `docs/validation/s2-enforcement-hookup{,_EN}.md` §4.2/§4.3（`:70–:82`） | 七项验收口径表、探针口径（pinned CLI + 显式模型名禁 auto + `--max-ai-credits` 下限 30） |
| 5 | P121 报告对 | `docs/validation/s2-sg8-revalidation{,_EN}.md` | 七项四列基线、四反例证据、反例③ ce3 根因件与候选议题③ |
| 6 | P123 报告对 | `docs/validation/s2-assembly-identity-wiring{,_EN}.md` | 接线面（四跳 + 深拷贝）、测试面、T-L1/T-L2、A1 提升腿、残留风险 R-1…R-9（含 R-5 Step 6b 仍 current） |
| 7 | P115 报告对 | `docs/validation/s2-managed-identity{,_EN}.md` | `IdentityKind` 闭集、令牌派生（A1 dedicated / B1 restricted）、观测受管身份化、A1/B1 测试件与「生产装配仍以 current 调用」登记 |
| 8 | P120 报告对 | `docs/validation/s2-identity-evidence{,_EN}.md` | 身份观测域 `:1` 仅声明、生产封存与复验仍只走四槽域 `:2`；ACL 供给叙述 |
| 9 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8 / §11.3 / §1.7.5 / §12.4 | 角色矩阵与 ⑦ 深度档判据、额度、盲审触发、试点、主控档位、审计证据形态、停点代裁禁令 |
| 10 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md` | P123 段格式模板、完成记录与已知缺陷表（DR） |
| 11 | 代码锚点（只读） | `internal/console/runtime_agent.go`（`:56` 选项源 / `:1502/:1505` / `:1639` 绑定）、`internal/adapters/agent_runner_replay_dispatcher.go`（`:41` / `:191` 真实派发点）、`internal/adapters/agent_runner_pinned_cli.go:294`、`internal/chain/agent_runner_launcher.go:26`、`internal/adapters/agent_runner_policy_write_guard_windows.go:95/:106`、`internal/adapters/agent_runner_policy_write_guard.go`、`internal/console/agent_runner_policy.go:331/:768/:986`、`internal/console/cli.go:721`、`internal/guard/process*.go`、`tools/agent-probe/s2-acl/*.ps1` | P2/P3 执行途径、生产选择面、Step 6b 观测面、身份感知观测入口、ACL 供给资产的实读复核 |
| 12 | 本机基线读数 | `tmp/P124-S2-SG8-REVALIDATION-2/gate-baseline-{tree,index,ci}.txt` | 步骤 0 三作用域 `TOTAL_FAIL=0` 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- P112–P123 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/` 与准则 v1.96 只读，且本片须证明零改动。
