# P102 审查输入清单（OB-93 时序说明：逐件断言申报输入存在）

| # | 输入（路径） | 用途 |
|---|---|---|
| 1 | `docs/t027/CHECKLIST_v85.md` / `_EN` | 步骤 0 锚点、队列与观察项 |
| 2 | `docs/DELIVERY_DIRECTIVE.md` §12.4 OB-61 / OB-99 / OB-100 / OB-149 行 | 三项目标条目的现象与处置列、顺延登记范式 |
| 3 | `docs/DELIVERY_DIRECTIVE.md` §5.1 | 自愈档 / 非自愈档 / 累计上界三段处置架（OB-99 / OB-100 的既有架子） |
| 4 | `docs/DELIVERY_DIRECTIVE.md` §6.3 的 G9 行「已知边界」段 | G9 静态形态闭集与未提交位置违规的边界 2 |
| 5 | `docs/DELIVERY_DIRECTIVE.md` §7.5 / §13.1.10 / §13.2.2 | ⑦ 额度、起跑原文落盘、派单表机械读取 |
| 6 | `internal/console/runtime_agent_e2e_test.go`、`internal/console/runtime_supervised_test.go` | OB-61 指向的源码级不变量测试实读（文本计数 / token 扫描 + 语义孪生测试） |
| 7 | `tools/gates/lib/criteria/g9.js` | G9 三谓词与其「不覆盖时序形态」的自述（OB-100 的判据现状） |
| 8 | `tools/gates/lib/baseCache.js` | 未跟踪路径枚举的既有能力（`porcelain -uall`）——G9-d 可行性的既有设施 |
| 9 | `docs/t027/REMAINING_SLICES.md` / `_EN` | P102 登记位与完成记录体例 |
| 10 | `docs/validation/ob-triage-assessment.md` / `_EN`（P99） | 评估类三合一先例（论证结构与四选一结论体例） |
| 11 | `docs/CODING_CONVENTIONS.md` | 编码与行尾硬规则 |
| 12 | `00-briefing.md` | 起跑消息原文（本目录） |

> 生成器要求：包内清单与申报输入一一对应；缺件即停止派发（OB-93）。
