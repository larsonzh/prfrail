# P145 ⑥ 独立扫描 r1（MAI Code 2 Flash · 盲扫）

> 主控注记：本文件为主控按 ⑥ 第 1 次返回原文转录（角色 = `independent-reviewer`；模型 = `MAI Code 2 Flash (copilot)`；回执 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r1.json`，`startedAt` = 2026-12-28T07:24:28+08:00）。

## Section A
INDEPENDENT SCAN: FINDINGS

范围与方法：只审查 `git diff HEAD`、P145 实现/测试、契约原句及实跑结果；未读取任何他环发现清单。

## Section B
| 编号 | SEVERITY | 问题 | 证据 |
|---|---|---|---|
| F-1 | SEVERITY: MEDIUM | 预检后账本消失时，打开逻辑仍可能进入共享 bootstrap 创建分支，先写 `.init`/`.lock`，再因零初始分配校验失败退出，可能遗留初始化标记。 | [durable_cost_ledger_path.go:51](internal/tickets/durable_cost_ledger_path.go#L51)、[durable_cost_ledger_path.go:69](internal/tickets/durable_cost_ledger_path.go#L69)、[durable_cost_ledger.go:358](internal/tickets/durable_cost_ledger.go#L358)、[durable_cost_ledger.go:382](internal/tickets/durable_cost_ledger.go#L382)、[durable_cost_ledger.go:389](internal/tickets/durable_cost_ledger.go#L389) |

## Section C
覆盖的内容：路径绑定、身份校验、missing ledger、幂等回放、冲突拒绝、unknown 保持、跨进程结算、ack 门、终局 sink 接线、CLI/Options 透传、冻结件边界及 cost report 包集成。

可执行证据：P145 tickets/adapters/console 定向测试通过；三个受影响包树全量测试通过；并发与幂等用例重复 20 次通过；`go vet`、`git diff --check` 通过；冻结件和 Contract/Schema/Tools/Cmd/GitHub 范围差异为零。

## Section D
可证伪条件：锁竞争期间删除已存在账本，若打开仍成功并创建或重签初始化账本，或成功返回后遗留 `.init`/`.lock`，则证伪本中断判定。

现有 [T2 缺失测试](internal/tickets/durable_cost_ledger_path_test.go#L186)只覆盖打开前已有缺失，未覆盖预检后消失窗口。

## Section E
UNCOVERED: 未实施独立外部删除窗口注入，因此 F-1 为静态控制流结论而非已实跑复现。

UNCOVERED: 未运行真实断电、磁盘损坏和跨平台 Linux/Windows 盘级进程矩阵；`-race` 因 cgo 未启用不可运行。

UNCOVERED: 未对账本文件级 symlink/reparse alias 做独立注入验证。

INDEPENDENT SCAN: FINDINGS
