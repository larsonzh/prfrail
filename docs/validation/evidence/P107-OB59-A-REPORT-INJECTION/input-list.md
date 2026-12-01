# P107 输入清单（input-list，步骤 0）

| 序号 | 输入 | 用途 |
|---|---|---|
| 1 | `docs/t027/CHECKLIST_v90.md` / `_EN.md`（§一 锚点 / §四 / 附段 A） | 起跑锚点与义务传递 |
| 2 | `docs/validation/s2-enforcement-prevalidation.md` / `_EN.md`（§4 OB-59 三方向） | A 方向设计依据 |
| 3 | `docs/validation/agentrunner-pid-reader.md` / `_EN.md` | A6 三态契约现状 |
| 4 | `docs/validation/contracts-quota-align.md` / `_EN.md`（写侧先例） | 恒定写与空文件语义先例 |
| 5 | `docs/CONTRACTS.md` 的 A6 段（第 263 条所在的段） | 契约覆盖核查对象 |
| 6 | `docs/DELIVERY_DIRECTIVE.md` 的 §1.4 / §6.3 / §11.1 / §12.1 / §12.2 / §13.1.10 / §13.2.2 | 执行纪律与试点标准 |
| 7 | `internal/adapters/agent_runner_run.go` | 写入点（Run 编排） |
| 8 | `internal/adapters/agent_runner_evidence.go` | 三态读取与第六枚事实 |
| 9 | `internal/adapters/agent_runner_pinned_cli.go` 与 `internal/chain/agent_runner_launcher.go` | 启动结果与进程身份 |
| 10 | `tools/agent-stub/main.go`（`writeEmptyChildPIDReport` 先例） | 0 字节空报告写入形态 |
| 11 | `docs/CODING_CONVENTIONS.md` | `.go` = 无 BOM + LF、gofmt |
