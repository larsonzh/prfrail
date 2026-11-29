# P101 审查输入清单（OB-93 时序说明：逐件断言申报输入存在）

| # | 输入（路径） | 用途 |
|---|---|---|
| 1 | `docs/t027/CHECKLIST_v84.md` / `_EN` | 步骤 0 锚点、队列与观察项 |
| 2 | `docs/DELIVERY_DIRECTIVE.md` §2.2 / §2.4 | 三元组、白名单闭集、auto 禁令落点 |
| 3 | `docs/DELIVERY_DIRECTIVE.md` §5.1 | 同命令建删特例（OB-135 落点） |
| 4 | `docs/DELIVERY_DIRECTIVE.md` §5.2 / §7.5 | 选型矩阵、成本上限与单价（OB-53 重估落点） |
| 5 | `docs/DELIVERY_DIRECTIVE.md` §12.4 OB-53 / OB-135 / OB-148 行 | 台账处置与顺延登记范式 |
| 6 | `internal/adapters/ai_probe_copilot.go`、`ai_probe_copilot_executor.go` | `model:"auto"` 透传与 `copilotCLIProbeModelToken` 现值 |
| 7 | `docs/t027/REMAINING_SLICES.md` / `_EN` | P101 登记位与完成记录体例 |
| 8 | `docs/validation/directive-review-tier-align{,_EN}.md`、`directive-ci-invocation-sync{,_EN}.md` | 治理片先例（P98 / P91） |
| 9 | `docs/CODING_CONVENTIONS.md` | 编码与行尾硬规则 |
| 10 | `00-briefing.md` | 起跑消息原文（本目录） |

> 生成器要求：包内清单与申报输入一一对应；缺件即停止派发（OB-93）。
