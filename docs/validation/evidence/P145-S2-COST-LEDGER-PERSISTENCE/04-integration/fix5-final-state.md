# P145 ④ fix5 后最终状态（⑦ r1 整改后机械读数）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；阶段：④ 集成（fix5 后刷新；主控执行）。
- HEAD：`7ce641b`（未变）；索引：无暂存（`index-state.txt`：`git diff --cached --stat` 空；⑨/⑧b 前不暂存）。
- 判定：所有机械门禁通过；保护面空；基线哈希全匹配（`hash-baseline-check.txt`：`OVERALL_BASELINE_MATCH=true`）。

## fix5 变更范围

- 修改（tracked）：`internal/adapters/agent_runner_terminal_publisher_test.go`（仅 P145 P3/P4 段；P1/P2/P5 未动）。
- 新增（untracked）：`internal/tickets/durable_cost_ledger_path.go`、`durable_cost_ledger_open_windows.go`、`durable_cost_ledger_path_test.go`（本片新建/续写文件，均属候选 A 范围）。
- 冻结面：`durable_cost_ledger.go`、`durable_cost_lock_{shared,unix,windows}.go`、`durable_cost_fault.go`、冻结测试 3 件零改动（`protected-paths.txt` 空；`hash-baseline-check.txt` 保护面 porcelain/diff 均空）。
- ② fix5 追加 2 个确定性测试（`TestP145DurablePathPublicOpenRefusesMissingLedgerAfterPrecheck` / `TestP145DurablePathInLockHardlinkSubstitutionRejected`）并强化 P3/P4 重放再确认断言；未改生产接口、未扩范围。

## 命令与结果（fix5 后）

| 检查 | 命令 | 退出码 | 结果 / 证据 |
|---|---|---|---|
| 格式 | `gofmt -l .` | 0 | 原始输出仅列 2 个范围外 P135 临时文件（`gofmt.txt`）；本片文件为空（`gofmt-slice.txt`） |
| 编译 | `go build ./...` | 0 | 无输出（`build.txt`） |
| 静态检查 | `go vet ./...` | 0 | 无输出（`vet.txt`） |
| c6slot 面包 | `go vet -tags c6slot ./internal/console ./internal/adapters` | 0 | 无输出（`vet-c6slot.txt`） |
| Linux 交叉 | `GOOS=linux go vet ./internal/...` | 0 | 无输出（`vet-linux.txt`） |
| 全量测试 | `go test -count=1 ./...` | 0 | 15 个 `ok`、0 个 `FAIL`（adapters 350.613s / console 38.852s / tickets 7.773s；`test-all.txt`） |
| 契约测试 | `npm --prefix tools/contracts test` | 0 | tests 4 / pass 4 / fail 0（`contracts.txt`） |
| 保护面 | `git diff --stat HEAD -- <保护面清单>` | 0 | 空（`protected-paths.txt`） |
| 编码 | node 变更/新增文件核验（BOM/LF 规则） | 0 | 原始尾行见 `encoding.txt`（⑧b 定稿按最终字节重算） |
| 基线对照 | 门表/CONTRACTS/准则镜像 + `tools/gates` 101 文件 + schemas 38 + fixtures 17 | 0 | 全部 MATCH（`hash-baseline-check.txt`） |

## ⑦ r1 整改关闭矩阵（指向）

| 发现 | 级别 | 整改位置 / 证据 |
|---|---|---|
| H-1：公开入口锁内首读未绑定预检身份 | High | `internal/tickets/durable_cost_ledger_path.go` `openExistingLocked` 改走 `ReadDurableCostLedgerAt`；`internal/tickets/durable_cost_ledger_open_windows.go` 拒绝终名重解析点/目录；测试 `durable_cost_ledger_path_test.go` `TestP145DurablePathInLockHardlinkSubstitutionRejected`（② overlay 变异回 `readDiskLocked` 时断言 `in-lock hardlink alias must be refused` 失败） |
| M-1：T10 不钉公开入口 exists-only 接线 | Medium | 测试缝 `durableCostLedgerAfterPrecheckHook` + 新测试 `TestP145DurablePathPublicOpenRefusesMissingLedgerAfterPrecheck`；② overlay 变异接回 `bootstrap` 时断言 `exists-only open must not create an init marker` 失败 |
| M-2：P3/P4 未证明发布器重放重新确认 | Medium | `agent_runner_terminal_publisher_test.go` P3 增故障激活时重放再阻断（`:1435` 断言）；P4 改故障开关 + `faultCalls`，故障激活时重放必须阻断且 `faultCalls>0`（`:1523` 断言） |
| M-3：② 升级条款转述矛盾 | Medium | `01-proposal-r1.md` e 轮次句与 `01-proposal-r2.md` 对照表行已改写作废旧转述句，指向停点 1 裁定与 ADR-071；不改裁定 |
| M-4：最终保护面证据未完整材料化 | Medium | `final-diff.txt`（`git diff HEAD -- .`）、`final-untracked.txt`（porcelain + 未跟踪哈希清单）、`final-untracked-diff.txt`（新增源码 no-index 差异）、`index-state.txt`（无暂存）、`hash-baseline-check.txt`（镜像/tools/gates/计数/保护面）、`protected-paths.txt` |
| L-1：P5 收窄登记 | Low | 无生产接口改动；报告登记（P5 只覆盖 `DurableAck` 零值拒绝，不为不可达状态扩大接口） |

## 事实包补记

- ② fix5 独立变异验证（`go test -overlay`，未改真实文件；临时覆盖目录已清除）：M-1 与 H-1 两处均按预期红，真实代码恢复绿。
- ⑥ 额度 3/3 已用尽（r1/r2/r3 均 `FINDINGS`），其发现已由 fix2/fix3/fix4 与 fix5 的 H-1 部分闭合；r2 finding 1 经 ⑦ r1 裁定为候选 A 范围外后续片观察（读侧/派发器/重整确认器不在本片可证确认前缀，非写侧缺陷）。
- MANIFEST/SHA256SUMS 在 ⑨/⑧b 按最终字节重算；当前为阶段登记版本。

## r2 Low 证据摘要更正（⑦ r2 发现）

- `gofmt -l .` 原始日志 `gofmt.txt` 列出 2 个范围外 P135 临时文件（`tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}/main.go`）；本片被改/新增 Go 文件的 `gofmt -l` 为空（`gofmt-slice.txt`）。旧摘要的「无输出/空」表述与原始日志不符，已按原始读数更正；未改 P135 文件。
- 编码扫描计数随证据增补变化；以 `encoding.txt` 原始尾行为准，⑧b 定稿按最终字节重算。
