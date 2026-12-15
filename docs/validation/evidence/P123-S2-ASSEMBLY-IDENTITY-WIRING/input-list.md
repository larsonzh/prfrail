# input-list（P123 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | P122 报告对 | `docs/validation/s2-pre-reassessment{,_EN}.md` | 接线片立项建议节（名称 / 范围 / 规模 / ⑦ 档位 / 探针面 / 步骤链 / 风险 6 行）与三项候选议题处理建议 |
| 2 | P114 方案书 | `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md` §2/§4/§5 | 三方向对比、判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 与四反例、五子片路线图 |
| 3 | P114 报告对 | `docs/validation/s2-startup-ruling{,_EN}.md` | 停点 1 裁定 a–e 转录（判定式与四反例采纳口径） |
| 4 | P121 报告对 | `docs/validation/s2-sg8-revalidation{,_EN}.md` | 判定式 false 结论、七项口径四列证据、四反例、反例③ ce3 根因件 |
| 5 | P115 报告对 | `docs/validation/s2-managed-identity{,_EN}.md` | `IdentityKind` 闭集、令牌派生（A1 dedicated / B1 restricted）、观测受管身份化、A1/B1 测试件与「生产装配仍以 current 调用」登记 |
| 6 | v103 快照 | `docs/t027/CHECKLIST_v103{,_EN}.md` §四/§六 | 当前锚点、队列、观察项与待裁定 |
| 7 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8 / §13.1.6 / §13.1.18 / §11.3 | 角色矩阵与 ⑦ 深度档判据、额度、盲审触发、试点、主控档位、跨 GOOS 编译面、文档同步、审计证据形态 |
| 8 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md` | P122 段格式模板、完成记录与已知缺陷表（DR） |
| 9 | 代码锚点（只读） | `internal/adapters/agent_runner_replay_dispatcher.go`、`internal/adapters/agent_runner_pinned_cli.go`、`internal/console/runtime_agent.go`、`internal/console/agent_runner_policy.go`、`internal/adapters/agent_runner_policy_write_guard*.go`、`internal/guard/process*.go`、`internal/chain/agent_runner_launcher.go`、`internal/console/p109_s2_enforcement_assembly_test.go`、`internal/console/runtime_agent_e2e_test.go` | P1 半面缺口与接线面实测复核：`AgentRunnerProcessConfig` 当前字段、`:294` 的 `ProcessSpec` 字面量、`:1502/:1505` 注入面、`StartManaged` 身份接缝、观测受管身份入口、装配夹具与现有回归件 |
| 10 | 本机基线读数 | `tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/gate-baseline-{tree,index,ci}.txt` | 步骤 0 三作用域 `TOTAL_FAIL=0` 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- P112–P122 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/` 与准则 v1.96 只读，且本片须证明零改动。
