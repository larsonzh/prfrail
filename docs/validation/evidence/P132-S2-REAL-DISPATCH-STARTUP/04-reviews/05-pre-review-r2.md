# ⑤ 预审 r2（P132 S2-REAL-DISPATCH-STARTUP）

## 整改核验

**Low-1（台账 P132「停点 1 裁定」行锚点）— CLOSED**
- CN `REMAINING_SLICES.md` P132 停点 1 裁定行、EN `REMAINING_SLICES_EN.md` 同段均已改为「函数 `:10-12`、注释按磁盘实测 `:7-9`（裁定括注 `:5-10`，差异见报告 §11）」，CN/EN 对称一致。
- 磁盘实测复核：`func PublicationDurabilityFor` 确在 `agent_runner_replay_store.go:88`；`agent_runner_replay_store_windows.go` 注释行 7-9、函数行 10-12。
- 无旧锚残留。

**Info-2/3/4（后续阶段落盘动作）— CLOSED（结论保持）**
- §12 明确标注回填槽；§6/§14 仅含 ①/②(不派)/③ 行；§8/§10 对 ⑧a/⑨ 写入均为将来式框架。
- §13 artifacts 为计划变更清单；ADR-058 与 DEV_PLAN P132 条目属后续 doc-sync，报告未将其写成已完成。

**§11 与 §2 锚点披露一致性 — 一致**；**r1 已核面未破坏**；**新发现：无**。

RE-PREVIEW: PASS
