# P145 ⑦ 终审输入包（主控汇编）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`（实现类 · M · 中高风险 · 磁盘成本账本持久化）；日期：2026-12-28。
- 基线：HEAD = `7ce641b`；工作区 = 步骤 0/裁定/ADR-071 文档 + ② 实现（fix1–fix4） + ③/⑤/⑥ 报告与回执 + ④ 集成日志。
- 用户裁定：`02-stop1/02-stop1-ruling.md`（a–e 全采；候选 A 全采；⑦ 预设 = Sol Max 1 终审 + 2 复审（第 2 次收窄）+ Neon Extra High 交叉 1；低于 M 档行 1+4 字面、系用户 2026-12-28 裁定、不得作先例、按 OB-37 元规则由 ADR-071 独立登记）。

## 1. 设计/契约/裁定（输入）

- `01-plan/01-proposal-r1.md`（① 首读；已按 ① 第 2 读修正 §2.4/§十一/§十三.4/身份构造）
- `01-plan/01-proposal-r2.md`（① 第 2 读：停点整改复核书 + ② 交接清单）
- `02-stop1/02-stop1-candidates.md`、`02-stop1/02-stop1-ruling.md`
- 契约：`docs/CONTRACTS.md:212/:263`；`schemas/cost-ledger.schema.json`；P39 设计评审 `docs/validation/evidence/P39-T027B-DURABLE-BUDGET/01-arch-design/review.md` §1–§5；`docs/ARCHITECTURE.md:94-102`

## 2. 实现改动（当前最终态，相对 HEAD）

- 新增：`internal/tickets/durable_cost_ledger_path.go`（`OpenDurableCostLedgerAt` / `ReadDurableCostLedgerAt` / `resolveDurableCostLedgerPath` / `openExistingLocked` / `durableLedgerIdentityFromRecord`）
- 新增：`internal/tickets/durable_cost_ledger_open_{unix,windows}.go`、`durable_cost_ledger_links_{unix,windows}.go`
- 新增测试：`internal/tickets/durable_cost_ledger_path_test.go`（T1–T13 + helper）、`durable_cost_ledger_path_unix_test.go`（FIFO）
- 改：`internal/adapters/agent_runner_terminal_publisher.go`（`CostLedgerSink`；`settleTerminalIntent(ctx, intent)`；sink 分支 `Settle`→`ack.RequireEntry`；nil-sink 兼容）及测试（`+333` 追加，原 51 测试零改）
- 改：`internal/console/runtime_agent.go`（`AgentRunnerAssemblyOptions.CostLedgerSink` 透传）、`internal/console/cli.go`（`ReadDurableCostLedgerAt` + `OpenDurableCostLedgerAt` + `defer Close` + 赋值 + test-only `observeAgentRunnerOptions` 钩子）
- 新增：`internal/console/p145_cost_ledger_sink_wiring_test.go`
- 冻结 8 件（`durable_cost_ledger.go` / 3 锁文件 / fault / 2 测试 + lock_order/lock_reentry）**零 diff**；`schemas/`、`testdata/`、`tools/`、`cmd/`、`.github/`、治理文档零 diff。

## 3. 审查链事实（截至 ⑦ 前）

- ①：r1（方案书）+ r2（复核书，§2.4 误读修正；`RE-REVIEW: PASS`）——1+1 用尽。
- ②：实现 + fix1（③ F-1）+ fix2（⑥ r1 F-1）+ fix3（⑥ r2 finding 2）+ fix4（⑥ r3 findings 1–3）。
- ③：r1 `VERIFY: FINDINGS`（F-1 Medium 假绿 + F-2 Low）；fix1 后 r2 `VERIFY: PASS`（F-1 闭合经独立 `-overlay` 变异；F-2 Low 收窄登记）。
- ④：集成日志见 `04-integration/summary.md` 与 `final-state.md`（最终态：gofmt/build/vet/linux vet/c6slot vet 全 0；`go test -count=1 ./...` 15 ok / 0 FAIL；npm contracts 4/4；encoding 49 文件 0 违规；保护面空）。
- ⑤：r1 `PRE-REVIEW: PASS`（0 Medium+；F-2 Low + I-1..I-5 Info 登记）；1+1 中第 2 读保留未用。
- ⑥（MAI Code 2 Flash，≤3 用尽）：
  - r1 `INDEPENDENT SCAN: FINDINGS`：F-1 Medium（预检后账本消失可能进入 bootstrap 创建分支并遗留 `.init`）→ ② fix2（`openExistingLocked`，永不进创建分支；T10）。
  - r2 `INDEPENDENT SCAN: FINDINGS`：finding 1 High（读侧 admission/dispatcher/reconfirmer 未走 durable 确认前缀 + publisher 预检用 assembly-time 快照）+ finding 2 Medium（`OpenDurableCostLedgerAt` 缺路径/realpath/regular/身份归一）→ finding 2 由 ② fix3；finding 1 处置见 §4。
  - r3 `INDEPENDENT SCAN: FINDINGS`：finding 1 High（CLI 在硬化门前 `os.ReadFile`，FIFO/symlink 可先阻塞/读别名）+ finding 2 High（打开后读写用 caller spelling，锁按 realpath，可重定向绕过）+ finding 3 Medium（硬链接未拒绝）→ ② fix4（`ReadDurableCostLedgerAt` 安全读取入口、读写/锁统一 resolved realpath、平台 hardlink-count 拒绝；T13/T14/T15）。⑥ 额度 3/3 用尽、未出 PASS；按程序转入 ⑦ 独立终审裁定。

## 4. 主控对 ⑥ 剩余发现（r2 finding 1）的处置建议（供 ⑦ 裁定，不代裁）

- **事实核对**：
  - `runtime_agent.go:1782-1789` 的 `costSource` 每次调用 `loadCostLedgerSnapshot(options.CostLedgerPath)` **重读盘上 canonical ledger**（不是 assembly-time 内存副本），并注入 dispatcher（`CostLedgerSnapshot`）、admission（`CostLedgerSource`）；dispatcher 在重确认前调用 `CostLedgerSnapshot()` 并传给 reconfirmer（`agent_runner_replay_dispatcher.go:232-238,289`）。因此「读侧基于可见磁盘快照」属实，但不是 assembly-time 陈旧副本；原子替换保证读到完整快照。
  - `publisher.CostLedger`（assembly-time 快照）仍用于 `PublishTerminal` 的前置预检（`agent_runner_terminal_publisher.go:155`）；但任何过期/冲突在写 intent 后的 `Settle`（durable、锁内重读）处被拒绝（`ErrCostReservationSettled` / `ErrCostSettlementConflict`），不会发布 C/closure。
  - 完整 P39 §1「同一 DurableCostLedger 实例注入 admission/dispatcher/reconfirmer/publisher」属 P39 原始全局设计，但 P145 停点 1 裁定采候选 A，方案书 §4.4 明确「不动 admission/dispatcher/reconfirmer …… 本片只补『写』这一半」，用户裁定采候选 A 全采并采方案书 §九 波及面（无该三件）。
- **建议处置**：按用户已裁范围判为**范围外设计观察（future-slice candidate）**，不在本片扩范围；在报告 §8 候选/后续片建议中登记「读侧预算端口 durable 确认前缀接线（P39 §1 完整形态）」。请 ⑦ 独立判断该处置是否成立；若认为属片内缺陷，请给出 severity 与证据。

## 5. 偏离/异常（如实登记，供 ⑦ 复核）

- **D-1**：③ r2 清理变异副本时误删 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/` 整个目录（含回执 4 件与脚本），违反「⑧c 前只增不删」；证据包未受影响；主控重建回执 6 件（01-design / 01-remediation-review / 02-implement / 02-fix1 / 03-verify-r1 / 03-verify-r2）并重建必要脚本；后续 fix2–fix4 回执正常落盘。D 计数 = 1。
- **A-1**：保存 ① r2 时复用固定目标脚本短暂覆盖 `01-proposal-r1.md`，当日从原始输出恢复（31069 bytes）并另存 r2；已核对。
- **⑥ 发现处置记录**：见 §3/§4（③ F-1 闭合经独立变异；⑥ 各轮 Medium+ 除 r2 finding 1 外均 fix2–fix4 闭环；⑥ 3/3 用尽未出 PASS → 交 ⑦ 裁定）。

## 6. 材料清单（供 ⑦ 读取）

- `03-verify/tester-report-r1.md` / `tester-report-r2.md`
- `04-reviews/05-pre-review-r1.md`
- `04-reviews/06-independent-scan-r1.md` / `r2.md` / `r3.md`
- `04-integration/summary.md` / `final-state.md` 与日志
- `tmp/P145-S2-COST-LEDGER-PERSISTENCE/deviation-log.md`
- 代码：`git diff HEAD` + 未跟踪新文件（见 §2）
- 文档改动：`docs/t027/REMAINING_SLICES{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`
