# 审查发现索引（P132 S2-REAL-DISPATCH-STARTUP）

| 环 | 轮次 | 结论 | 发现 | 处置 | 状态 |
|---|---|---|---|---|---|
| ③ | r1 | `TEST: PASS WITH FINDINGS` | 1 Low（`_windows.go` 注释锚括注 `:5-10` vs 磁盘 `:7-9`）+ 2 Info | Low 按磁盘原文记录并披露；Info-1 报告正文改准；Info-2 记录 | CLOSED |
| ⑤ | r1 | `PRE-REVIEW: PASS WITH FIXES` | 1 Low（台账停点裁定行锚点转录）+ 3 Info | Low 已改台账锚点；Info-2/3/4 由 ⑧a/⑧b 闭合 | CLOSED |
| ⑤ | r2 | `RE-PREVIEW: PASS` | 无 | — | CLOSED |
| ⑥ | r1 | `INDEPENDENT SCAN: FINDINGS` | 1 Medium（DEV_PLAN P1.9 / ADR-058 未落盘） | 落盘 ADR-058 与 DEV_PLAN P132 条目 | CLOSED |
| ⑥ | r2 | `INDEPENDENT SCAN: PASS` | 无 | — | CLOSED |
| ⑥ | r3 | `INDEPENDENT SCAN: PASS` | 无（格式重发，满足 G7-f 形状） | sixstage 围栏按 r3 转录 | CLOSED |
| 盲审 | 1 | `BLIND REVIEW: FINDINGS` | 1 Medium（§12 推送时态冲突）+ 1 Low（台账授权来源「预期零」） | §12 改「拟定的两次推送」；台账授权来源已改 | CLOSED |
| ⑦ | r1 | `FINAL REVIEW: PASS` | 0 发现（3 Info） | 无需整改 | CLOSED |
| GLM | batch1 | `GLM-BATCH1: FINDINGS` | 确认已裁定不实锚（方案书 r1 原文保留为历史件） | 报告正文已用正确锚 | CLOSED |
| GLM | batch2 | `GLM-BATCH2: COMPLETE` | 无 | — | CLOSED |
| GLM | batch3 | `GLM-BATCH3: FINDINGS` | 1 Low（台账「预期零」表述） | 按「实际：…」句式双语回填 | CLOSED |
