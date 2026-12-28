# P145 ⑦ r2 复审收窄输入包（⑦ r1 发现整改关闭核验）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；用途：⑦ 第 2 读（复审收窄输入）。
- 上一读：`04-reviews/07-final-review-sol-r1.md`（`FINAL REVIEW: FINDINGS`：H-1 High、M-1..M-4 Medium、L-1 Low）。
- 复审范围（按 §7.5/§7.8 收窄）：仅核验 r1 发现的逐项关闭；不改判决、不重复全片审查。

## 逐项关闭矩阵

| r1 发现 | 级别 | 整改落地 | 机检证据（可直接复跑） |
|---|---|---|---|
| H-1 公开入口锁内首读未绑定预检身份（冻结 `readDiskLocked` 纯 `os.ReadFile`；对象替换可绕过类型/链接/身份门） | High | `internal/tickets/durable_cost_ledger_path.go`：`openExistingLocked` 不再调用 `ledger.readDiskLocked()`，改为锁内调用 `ReadDurableCostLedgerAt(ledger.path)`（Lstat/regular/symlink/硬链接/SameFile/解码全门），随后才 `verifyIdentityLocked` + `LoadCostLedger` + 设置 `confirmed`/`confirmedModel`；缺失/非法均包装 `ErrInvalidCostLedger`，不写 `.init`、不重建、不返回已确认状态。`internal/tickets/durable_cost_ledger_open_windows.go`：改用 `syscall.CreateFile(..., FILE_FLAG_OPEN_REPARSE_POINT, 0)` + `GetFileInformationByHandle` 拒绝 `FILE_ATTRIBUTE_REPARSE_POINT` 与 `FILE_ATTRIBUTE_DIRECTORY`；成功才 `os.NewFile`。冻结文件零改动。 | 新测试 `TestP145DurablePathInLockHardlinkSubstitutionRejected`（`durable_cost_ledger_path_test.go`）：预检后钩子把账本改名为备份并 `os.Link` 回原路径（nlink=2、同字节同 inode）→ 公开入口拒绝（`ErrInvalidCostLedger` + `hard links`），`.init` 不存在，字节未变。② `-overlay` 变异回 `readDiskLocked`：断言 `in-lock hardlink alias must be refused` 失败（红）。 |
| M-1 T10 不钉公开入口 exists-only 接线 | Medium | `durable_cost_ledger_path.go`：新增未导出测试缝 `durableCostLedgerAfterPrecheckHook`（仅测试赋值，生产 nil），在预检/身份构造之后、`ledger.run(ctx, ledger.openExistingLocked)` 之前调用。 | 新测试 `TestP145DurablePathPublicOpenRefusesMissingLedgerAfterPrecheck`：钩子删账本后调公开入口 → 断言钩子被调用、错误包装 `ErrInvalidCostLedger`、句柄 nil、账本未重建、无 `.init`。② `-overlay` 变异为 `ledger.run(ctx, ledger.bootstrap)`：断言 `exists-only open must not create an init marker` 失败（红）。T10 保留作纵深。 |
| M-2 P3/P4 未证明发布器重放重新确认 | Medium | 仅改 `internal/adapters/agent_runner_terminal_publisher_test.go` 的 P145 P3/P4 段（P1/P2/P5 未动，既有/前置测试未动）。P3：首阻断后故障仍激活时再次 `PublishTerminal`，断言仍阻断且同时包装 `ErrAgentRunnerTerminalSettlementBlocked`/`ErrDurableVisibleUnconfirmed`/`ErrDurableNotCommitted`/注入错误、无 C/closure、盘上 settlement 仍 1；解除故障后原 converge 断言保留（Replayed true、3 段 evidence、closure、settlement 1、outstanding 0）。P4：改可切换 `StageDirBarrier` 故障 + `faultCalls` 计数；首次发布成功且 `faultCalls==0`；故障激活重放必须阻断且 `faultCalls>0`（`:1523` 断言 `replay did not re-execute settlement confirmation`），closure 保留、settlement 仍 1；解除故障重放成功、Replayed true、evidence 结尾同一 closure hash、settlement 1、outstanding 0。 | `go test -count=1 -v -run '^TestP145' ./internal/tickets ./internal/adapters` 全绿（实际运行见固定输出：详见 `04-integration/test-all.txt` 与 r2 复跑）。 |
| M-3 ② 升级条款转述矛盾（`01-proposal-r1.md:270` 旧句） | Medium | `01-plan/01-proposal-r1.md` e 轮次句改写：显式作废「② 首轮若因方案书自身缺陷被打回即可升级」转述句，指向用户停点 1 裁定与 ADR-071 真条件（⑦ 复审额度用尽 + 残余缺陷敞口较大 + 停点裁定需派 ② → Flash 临时升 V4 Pro，一次、下不为例、不得作先例）；`01-plan/01-proposal-r2.md` 对照表 e 行同步更正。裁定 `02-stop1/02-stop1-ruling.md` 未改。 | 文本核对：两文件旧转述句已不存在；新句与 `00-briefing.md` 二节修订授权段和 ADR-071 一致。 |
| M-4 最终保护面证据未完整材料化 | Medium | 新增 `04-integration/final-diff.txt`（`git diff HEAD -- .` 全量 tracked 差异）、`final-untracked.txt`（`git status --porcelain=v1 -uall` + 未跟踪文件 SHA256/字节清单；排除 MANIFEST/SHA256SUMS/self，因 ⑧b 重算）、`final-untracked-diff.txt`（新增源码/测试 no-index 差异）、`index-state.txt`（`git diff --cached --stat/--name-only` 均空：无暂存）、`hash-baseline-check.txt`（门表/CONTRACTS/准则镜像 MATCH；`tools/gates` 101 文件 MATCH；schemas 38 + fixtures 17 MATCH；保护面 porcelain/diff 空；`OVERALL_BASELINE_MATCH=true`）、`protected-paths.txt`（空）。并刷新 `gofmt/build/vet/vet-linux/vet-c6slot/test-all/contracts/encoding` 日志与 `fix5-final-state.md`。 | 文件均已落盘；`hash-baseline-check.txt` 尾行 `OVERALL_BASELINE_MATCH=true`；`encoding.txt` 尾行 `scanned=52 violations=0`。 |
| L-1 P5 收窄登记 | Low | 无生产接口改动；P5 维持只覆盖 `DurableAck` 零值拒绝（不为构造当前不可达状态扩大生产接口）。 | 报告登记项（⑧a 写入）。 |

## 机械读数（fix5 后，全部落盘于 `04-integration/`）

- `gofmt -l .`：无输出，exit 0（`gofmt.txt`）
- `go build ./...`：无输出，exit 0（`build.txt`）
- `go vet ./...`：无输出，exit 0（`vet.txt`）
- `go vet -tags c6slot ./internal/console ./internal/adapters`：无输出，exit 0（`vet-c6slot.txt`）
- `GOOS=linux go vet ./internal/...`：无输出，exit 0（`vet-linux.txt`）
- `go test -count=1 ./...`：15 个 `ok`、0 个 `FAIL`，exit 0（adapters 350.613s / console 38.852s / tickets 7.773s；`test-all.txt`）
- `npm --prefix tools/contracts test`：tests 4 / pass 4 / fail 0，exit 0（`contracts.txt`）
- 保护面：`protected-paths.txt` 空；冻结 8 件 + `schemas/testdata/tools/cmd/.github` + 保护文档零改动
- 编码：`encoding.txt` 尾行 `scanned=52 violations=0`
- 基线哈希：`hash-baseline-check.txt` 尾行 `OVERALL_BASELINE_MATCH=true`

## 补充说明（复审时请一并纳入判断）

- ⑥ 额度 3/3 已用尽（r1/r2/r3 均 `FINDINGS`）：⑥ r1 F-1 由 fix2 闭合；⑥ r2 finding 2 由 fix3 闭合；⑥ r3 1–3 由 fix4 闭合；⑥ r2 finding 1（读侧/派发器/重整确认器不在可证确认前缀）经 r1 裁定为候选 A 范围外后续片观察，非写侧缺陷。
- ② fix5 的 `-overlay` 变异验证仅用于证明测试红灯，未改真实文件，临时目录已清除（② 报告与主控复核一致）。
- 当前 MANIFEST/SHA256SUMS 为阶段登记；r2/r3/Neon 报告与 ⑧a 报告对落盘后，于 ⑨/⑧b 按最终字节重算。
- 本包不改变用户裁定，不含新决策；若 r2 认为仍有 Medium+ 未闭合，请给出 `RE-REVIEW: FINDINGS` 及精确关闭路径；若全部闭合，请给出 `RE-REVIEW: PASS`。
