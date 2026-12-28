# P145 ⑥ 独立扫描 r3（MAI Code 2 Flash · 盲扫 · 3/3）

> 主控注记：本文件为主控按 ⑥ 第 3 次返回原文转录（角色 = `independent-reviewer`；模型 = `MAI Code 2 Flash (copilot)`；回执 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r3.json`，`startedAt` = 2026-12-28T08:19:28+08:00）。⑥ 额度 ≤3 已用尽；结论 FINDINGS（2 High + 1 Medium）。主控处置与 ⑦ 裁定见最终报告。

## Section A
INDEPENDENT SCAN: FINDINGS

范围：审查 `git diff HEAD`、新增 P145 实现文件、契约原句及 P39/P40 设计。方法：源代码逐句核对、保护面 diff 树核验、P145 包测试及全仓库测试。

## Section B
| # | SEVERITY | 问题 | 证据 |
|---|---|---|---|
| 1 | High | CLI 在持久化硬化门前直接 `os.ReadFile`。最终组件是 FIFO 或符号链接时，可在 [OpenDurableCostLedgerAt](internal/tickets/durable_cost_ledger_path.go#L47) 的 `Lstat`/special-file 拦截前阻塞或读取别名。 | [internal/console/cli.go](internal/console/cli.go#L762)；[internal/console/cli.go](internal/console/cli.go#L777) |
| 2 | High | 打开后没有在每次读盘或原子替换时重新绑定文件身份。锁按打开时的 realpath 派生，但读写仍使用可变的 caller spelling：父目录符号链接重定向或 final 组件替换后可能绕过原锁身份。 | [durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L69)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L82)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L88)、[durable_cost_ledger.go](internal/tickets/durable_cost_ledger.go#L466)、[durable_cost_ledger.go](internal/tickets/durable_cost_ledger.go#L567) |
| 3 | Medium | 硬链接别名未被拒绝或折叠：实现明确承认无法派生硬链接别名，并转由调用方固定路径约束，而契约要求无法判定同一文件身份时 fail-closed。 | [durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L43)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L89) |

## Section C
- 覆盖：OPEN/MISSING/Lstat/符号链接/父目录别名、settle 幂等与冲突、unknown、commit fault、进程并发、publisher durable sink、CLI assembly 接线、cost report。
- 证据：P145 包测试通过：tickets 6.659s、adapters 305.449s、console 29.434s；`go test -count=1 ./...` 全包通过；`git diff HEAD --check` 无输出；冻结件 diff 无输出。
- 双进程并行结算测试 [durable_cost_ledger_path_test.go](internal/tickets/durable_cost_ledger_path_test.go#L807) 对同 reservation 得到恰好一个 winner；父目录别名测试 [durable_cost_ledger_path_test.go](internal/tickets/durable_cost_ledger_path_test.go#L1086) 验证稳定 reopen。
- `cost report --ledger` 测试包含在全仓库测试中，未发现 schema 或读取面回归。

## Section D
- F1 可证伪：Unix 提供 writerless FIFO；修复前 CLI 会在 FIFO open处阻塞，修复后应在读取前以界限内错误拒绝。
- F2 可证伪：Open 后重定向父目录符号链接或替换 final 组件，再执行 settle；若读盘/提交仍绑定原 inode 和原 lock 则反驳缺口，若提交落到新别名且绕过原锁则成立。
- F3 可证伪：对同 inode建立两个硬链接并并行 settle；若实现拒绝任一路径或共享同一锁则反驳，若两个进程分别拿到锁则成立。
- 正向证据不可推翻：同键幂等、冲突拒绝、unknown、commit fault、visible-unconfirmed re-confirm 均有现有 P145 测试覆盖。

## Section E
- UNCOVERED：当前 Go 环境未启用 CGO，三个 P145 `-race` 命令均以 CGO requirement 失败，未获得竞态检测证据。
- UNCOVERED：未执行真实断电或文件系统介质故障注入，现有证据只覆盖提交阶段 fault 和进程级重开。
- UNCOVERED：本机为 Windows，本轮未运行 Unix FIFO/build-tag 测试；硬链接并发及 symlink retarget 未做专门实跑。
- UNCOVERED：冻结件与保护面已做 `git diff` 零改动核验，但已有主控工作区外部修改未纳入本读盲扫。

INDEPENDENT SCAN: FINDINGS
