# P145 ⑥ 独立扫描 r2（MAI Code 2 Flash · 盲扫）

> 主控注记：本文件为主控按 ⑥ 第 2 次返回原文转录（角色 = `independent-reviewer`；模型 = `MAI Code 2 Flash (copilot)`；回执 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r2.json`，`startedAt` = 2026-12-28T07:50:01+08:00）。本轮 ⑥ 在 r1 整改（fix2）后重扫，仍报 1 High + 1 Medium；主控处置见最终报告 §。

## Section A

INDEPENDENT SCAN: FINDINGS

范围：基于 `HEAD` 当前 diff、P39/P40 合同原句和 P145 代码实跑；方法为盲扫，无参考前轮审查结论。

## Section B

|编号|SEVERITY|问题|证据|
|---|---|---|---|
|1|HIGH|持久 sink 未贯通 Admission、Dispatcher、Reconfirmer；预算决策仍基于可见磁盘快照的内存重放，未使用 DurableAck 确认前缀。终端 Publisher 也在结算前对 assembly-time 内存快照预检，可能读到陈旧状态。|[runtime_agent.go:1788](internal/console/runtime_agent.go#L1788)、[runtime_agent.go:1851](internal/console/runtime_agent.go#L1851)、[runtime_agent.go:1865](internal/console/runtime_agent.go#L1866)、[runtime_agent.go:1878](internal/console/runtime_agent.go#L1878)、[agent_runner_launch_reconfirmer.go:26](internal/adapters/agent_runner_launch_reconfirmer.go#L26)、[agent_runner_admission.go:236](internal/adapters/agent_runner_admission.go#L236)、[agent_runner_terminal_publisher.go:155](internal/adapters/agent_runner_terminal_publisher.go#L155)。现有接线测试只证明 sink 到达 Publisher，未覆盖 durable 确认前缀准入：[p145_cost_ledger_sink_wiring_test.go:85](internal/console/p145_cost_ledger_sink_wiring_test.go#L85)。|
|2|MEDIUM|`OpenDurableCostLedgerAt` 只清理字符串、只拒绝目录，不做绝对路径/realpath/regular-file/文件身份归一；lock 路径直接由清理后的字符串派生。符号链接、硬链接或相对路径别名可能绕过统一锁，或让 FIFO 等特殊文件进入阻塞读取。|[durable_cost_ledger_path.go:46](internal/tickets/durable_cost_ledger_path.go#L46)、[durable_cost_ledger_path.go:53](internal/tickets/durable_cost_ledger_path.go#L53)、[durable_cost_ledger_path.go:60](internal/tickets/durable_cost_ledger_path.go#L60)、[durable_cost_ledger_path.go:66](internal/tickets/durable_cost_ledger_path.go#L66)。|

## Section C

覆盖与证据：P145 tickets 路径测试、幂等、冲突、unknown、提交故障、跨进程竞态及消失竞态均通过；P145 adapters durable sink 与 ack 门测试通过；P145 console 接线及 cost report 测试通过。目标包 `tickets/...`、`adapters/...`、`console/...` 回归通过；`git diff --check HEAD`通过；冻结件和保护面的 `git diff --quiet` 为零差异。

未发现新初始化分支、`.init` 写入、Initial 重发、canonical ledger 截断或未获 ack 即发布 C/closure 的直接缺口。

## Section D

推翻本 `FINDINGS`：若修复使 admission、dispatcher、reconfirmer 和 Publisher 均通过同一 durable sink 的锁内 `RequireOutstandingReservation`/确认前缀判定，并新增可证伪的无确认 tail、陈旧快照和路径别名测试，发现 1 可被推翻；若新增别名测试证明统一锁或 fail-closed，发现 2 可被推翻。

## Section E

UNCOVERED：未执行真实断电、跨重启与真实 Windows/Unix 目录持久化正负对照，无法证明物理崩溃耐久等级。

UNCOVERED：仓库级全量 `go test ./...` 未取得可核验的最终完整结论，报告不据此作全仓 PASS；目标包证据已完整。

INDEPENDENT SCAN: FINDINGS
