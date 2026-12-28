# P145 `S2-COST-LEDGER-PERSISTENCE` · ③ 核对报告

**角色**：`prfrail-tester`（③） · **模型**：`DeepSeek V4.1 Flash (deepseek)` · **日期**：2026-12-28
**性质**：只读事实核对 + 实跑测试。**未修改任何仓库文件、未在仓库内创建临时文件**（所有测试使用 `t.TempDir()`，运行前后 `git status` 一致）。仓库根：`d:\LZProjects\prfrail`，`HEAD = 7ce641b`（未变）。

---

## ① 核对范围与命令清单

核对项：冻结件零改动、候选 A 接线事实、测试实跑与可证伪性、步骤 0 锚点与对称性/编码、验收断言覆盖、越界/偏离检查。

| # | 命令 | 退出码 | 关键输出 / 耗时 |
|---|---|---|---|
| 1 | `git rev-parse --short HEAD` | 0 | `7ce641b` |
| 2 | `git diff --stat HEAD -- <8 个冻结件> schemas testdata tools cmd .github` | 0 | 空（零 diff） |
| 3 | `git status --porcelain -- schemas testdata tools cmd .github docs/CONTRACTS*.md docs/OPERATIONS*.md docs/ARCHITECTURE*.md docs/DELIVERY_DIRECTIVE*.md docs/INSTALLATION*.md docs/SECURITY*.md docs/validation/s1-exit*.md` | 0 | 空 |
| 4 | `gofmt -l <7 个变更/新增 Go 文件>` | 0 | `[]`（空） |
| 5 | `go build ./...` | 0 | 7683 ms |
| 6 | `go vet ./...` | 0 | 5010 ms |
| 7 | `GOOS=linux go vet ./internal/tickets ./internal/adapters ./internal/console` | 0 | 682 ms |
| 8 | `go vet -tags c6slot ./internal/console ./internal/adapters` | 0 | 692 ms |
| 9 | `go test -count=1 ./internal/tickets/...` | 0 | `ok ... 5.206s` |
| 10 | `go test -count=1 ./internal/adapters/...` | 0 | `ok ... 289.538s`（既有长时测试，无失败） |
| 11 | `go test -count=1 ./internal/console/...` | 0 | `ok ... 17.371s` |
| 12 | `go test -count=2 -run 'TestP145' ./internal/tickets/... ./internal/adapters/... ./internal/console/...` | 0 | 6197 ms；每轮 16 PASS + 1 SKIP（helper），两轮全 PASS |
| 13 | `go test -count=1 ./...` | 0 | 292989 ms；22 个 `ok`，`fails=0` |
| 14 | `go test -count=1 -v -run 'TestCostReport\|TestP83Fix6' ./internal/console` | 0 | 9 个用例 PASS（0.574s） |
| 15 | `node tools/gates/gate.js --all --skip-base --scope=ci` | 0 | 与 `00-step0/gate-baseline-ci.txt` **逐字节一致**（`exact_equal=true`，len 4145）；`changed=2`，`TOTAL_FAIL=0` |
| 16 | `node tools/gates/gate.js --all --skip-base --scope=tree`（补充工作树读数） | 0 | `changed=28`，`TOTAL_FAIL=0`；`G3(a)` PASS、`G4b unknown=[]`、`G4a 28 file(s) OK`、`G6-4` PASS |
| 17 | `node tools/gates/selftest.js` | 0 | `SELFTEST: PASS 849/849`（97.2s） |
| 18 | `npm --prefix tools/contracts test` | 0 | `pass 4 / fail 0`；`contracts.test.js:89` 断言 `fixtureCount == 157` 随测试通过 |
| 19 | SHA256 / 计数核对 | 0 | 门表 CN `078641…e20a4fc` / EN `6cf72dc…4339c8a`；CONTRACTS CN `31d7b5…a0ec23d` / EN `d5f3a6…4088d`；准则 CN `bb13a7…9caf8` / EN `61a73a…48e556`；schemas 38、testdata/contracts 17、tools/gates 101（基线清单 101 项 0 失配，实际 101） |
| 20 | node 编码检查（Go / 证据 .md / 证据 .txt） | 0 | 全部 `OK`（见 §④） |
| 21 | `git diff --check`；`git diff --cached --check` | 0 | 均为空（无 stage） |

变更规模（② 产出）：
- 生产代码：`agent_runner_terminal_publisher.go` `+35/-14`、`runtime_agent.go` `+9/-4`、`cli.go` `+9/-0`；
- 测试：`agent_runner_terminal_publisher_test.go` `+333/-0`（仅追加+imports，既有测试零改动），新增 `durable_cost_ledger_path_test.go`（948 行，T1–T9+helper）、`p145_cost_ledger_sink_wiring_test.go`（148 行，2 用例）；
- 新增生产文件：`durable_cost_ledger_path.go`（108 行）；
- 已有 6 个 docs 改动均为步骤 0/停点 1 裁定落盘（见 §3.4）。

---

## ② 发现表

| 编号 | 严重度 | 项 | 证据 | 定位 | 建议 |
|---|---|---|---|---|---|
| **F-1** | **Medium**（覆盖缺口，按 `DELIVERY_DIRECTIVE.md:513-519`「覆盖缺口」= Medium，“Medium+”即阻断） | **CLI→options 的 `CostLedgerSink` 赋值环无可证伪测试（假绿风险）** | console 两测试只钉住：① `OpenDurableCostLedgerAt` 被调用（`.lock` 存在）；② `agentRunnerBindTasks` 对**手工设置**的 `options.CostLedgerSink` 做透传。无任何测试断言 `executeAgentRunnerRun` 构造的 options 携带 sink。删除 `cli.go:797` 的 `CostLedgerSink: costLedgerSink,` 后 `costLedgerSink` 仍被 `:777` 的 `defer Close` 引用、可正常编译；CLI 测试在身份门早退（`p145_cost_ledger_sink_wiring_test.go:131`）不触达 publisher；assembly 测试 `:47` 手工赋值不经 CLI ⇒ 全套测试仍全绿，而生产 `run` 将退化为 nil-sink 内存路径、结算不落盘 | `internal/console/cli.go:797`；`internal/console/p145_cost_ledger_sink_wiring_test.go:26-90,101-146`；`grep CostLedgerSink` 仅这几处（无其他测试引用） | 最小修法二选一：① 把 options 构造抽成可测辅助并在测试中断言 `options.CostLedgerSink == sink`；② 增一条完整 CLI `run`（agent-stub）到终态的测试，断言 `<runDir>/cost-ledger.json` 盘上含 settlement 条目（同时覆盖全链路）。或由主控/⑦ 明确记录“接受该残留” |
| **F-2** | **Low**（方案测试矩阵收窄；该路径在冻结合同下结构性不可达） | 方案 §十 P5 要求「`ack.RequireEntry` 失败路径（构造 entryHash 不匹配）→ 拒绝且无 C」，实际实现为 `TestP145DurableAckZeroValueRejectsEntryHash`：仅测 `tickets.DurableAck` 零值拒绝，未在 publisher 层触发 C/closure 拒收。因 `DurableCostLedger.Settle` 在 `err==nil` 时由 `newDurableAck(..., local.EntryHash)` 保证 ack 必匹配 `outcome.EntryHash`（`durable_cost_ledger.go:280-288`），不引入生产注入缝则不可达；故 publisher `:388-390` 的 `ack.RequireEntry` 守卫删掉也不会变红 | `internal/adapters/agent_runner_terminal_publisher.go:388-390`；`internal/adapters/agent_runner_terminal_publisher_test.go:1491`；方案矩阵 `01-proposal-r1.md:249` | 建议在回执/报告如实登记“P5 按不可达路径收窄为 ack 原语拒收测试”；如需严格证伪，可加最小接口/钩子（属生产改动，须权衡） |
| F-3 | Info | 无「durable 写入字节 → `cost report` CLI」直接新测试 | 但 `BuildCostReport` 与 P1/T1 共用 `DecodeCostLedgerRecord` + `LoadCostLedger`（`cost.go:144-148`），且 `cost.go`/`trusted_ledger.go` 零改动、既有 9 个回归用例全绿 | `internal/console/cost.go:124-148` | 可延后；若补 F-1 的端到端测试可顺带覆盖 |
| F-4 | Info | nil-sink 分支并非“逐字”未动 | `settleTerminalIntent` 将原内联 `tickets.SettlementInput{...}` 提取为局部 `input` 变量（字段/顺序完全一致），随后 `publisher.CostLedger.Settle(input)` 与改造前语义逐字等价；diff 无其他改动 | `internal/adapters/agent_runner_terminal_publisher.go:361-374,393-395` | 无需处置 |
| F-5 | Info | 本机未执行 Linux/Unix 运行时测试与 Race | 本机 Windows 仅跑 `GOOS=linux go vet`（编译面通过）；按停点 1 裁定 d，由 CI ubuntu 腿（含 Race）补真实执行 | 裁定 `02-stop1-ruling.md` 第 4 条 | ⑨/CI 阶段留证据 |
| F-6 | Info | `OpenDurableCostLedgerAt` 在“预检后账本消失”的极窄竞态会先创建 `.lock` 再在锁内报错 | 预检缺失路径不建任何旁路文件（T2 已钉）；锁内二次 `os.Stat` 阻止落入 bootstrap 创建分支（不会写 `.init`/重发额度） | `durable_cost_ledger_path.go:51-79` | 属协议固有行为，可接受 |

**与 ② 声明的事实核对**：除 F-2 所述 P5 内容收窄外，② 回执与起跑背景中的文件清单、冻结件零改动、测试全绿声明**均属实**。

---

## ③ 逐项证据

### 3.1 冻结件与保护面零改动（核对项 1）

```
git diff --stat HEAD -- internal/tickets/durable_cost_ledger.go \
  internal/tickets/durable_cost_lock_shared.go internal/tickets/durable_cost_lock_unix.go \
  internal/tickets/durable_cost_lock_windows.go internal/tickets/durable_cost_fault.go \
  internal/tickets/durable_cost_ledger_test.go internal/tickets/durable_cost_lock_order_test.go \
  internal/tickets/durable_cost_lock_reentry_test.go schemas testdata tools cmd .github
→ （空输出，EXIT 0）
```

- P39/P40 冻结 6 文件 + 2 个锁序/重入测试：`git diff --name-only` 为空。
- `schemas/`、`testdata/`、`tools/`、`cmd/`、`.github/`：`git status --porcelain` 也为空（无新增未跟踪件）。
- 计数：schemas 38、`testdata/contracts` 17、`tools/gates` 101 文件（SHA256 清单 101 项 0 失配）。
- 治理文档（CONTRACTS / OPERATIONS / ARCHITECTURE / DELIVERY_DIRECTIVE / INSTALLATION / SECURITY / s1-exit）`git status` 为空、SHA256 与基线一致。

### 3.2 候选 A 接线事实（核对项 2）

**(a) `OpenDurableCostLedgerAt`（`internal/tickets/durable_cost_ledger_path.go`）**

| 要求 | 证据（file:line） | 判定 |
|---|---|---|
| 校验 ctx/path | `:33-50`：nil ctx / `ctx.Err()` / TrimSpace 空路径 / `filepath.Clean`；目录路径拒绝 `:67-69` | ✓ |
| `record.Ledger` 构造 `CostLedgerConfig` | `:89-108`：`time.Parse(timestampLayout, body.CreatedAt)`（`:91`）+ 七字段 + `validateCostLedgerConfig(identity)`（`:104`），与 `replayCostLedger`（`cost.go:981-1000`）同构 | ✓ |
| 缺失 fail-closed | `:51-64` 先 `os.Stat`，`ErrNotExist` 返回 `ErrInvalidCostLedger`（不取锁）；锁内二次 `os.Stat`（`:73-79`）阻止丢失后落入创建分支；**不重发初始额度** | ✓ |
| 存在时走 `ledger.run` + `bootstrap` 身份/前缀校验 | `:76-85` `ledger.run(ctx, ... ledger.bootstrap())`；`bootstrap` exists 分支 `durable_cost_ledger.go:358-378`：`verifyIdentityLocked`（`:480-495`，6 字段 + CreatedAt）+ `LoadCostLedger` + 确认前缀 | ✓ |
| 不得调 `os.MkdirAll`/`writeInitMarkerLocked` | 新文件内 grep 0 命中；exists 分支不触达 `writeInitMarkerLocked`（`:410-442`） | ✓ |

**(b) `settleTerminalIntent` sink 分支（`internal/adapters/agent_runner_terminal_publisher.go`）**

- `:377-391` sink 分支：
  - `Settle` 错误一律返回并包装 `ErrAgentRunnerTerminalSettlementBlocked`（`:384-387`）；
  - `ack.RequireEntry(outcome.EntryHash)` 作为成功门（`:388-390`），失败同样包装 blocked；
  - `err != nil` 时**未使用**局部 `outcome`（先 return，`:385-387`）；仅 `err == nil` 才使用 `outcome.EntryHash` 校验 ack。
- C/closure 在 settle 之后（顺序锚点）：`PublishTerminal` `:218` settle → `:226` RecordCompletion → `:233` RecordTerminalClosure；`convergeTerminal` `:295` / `:330` settle → `:338` C → `:345` closure。
- nil sink 分支 `:393-395`：相对 HEAD 仅把内联字面量提为 `input` 变量（字段/顺序一致），调用与错误包装不变；既有 publisher 测试全绿。
- 既有测试计数：publisher 相关 56 = 38（本文件，含 5 新增）+ 3（c6slot windows）+ 4（terminal chain）+ 11（replay store terminals）；原 51 个测试零改动（`git diff --numstat` = `+333/-0`，diff 仅 imports 与实际追加块）。

**(c) options 透传与 CLI 接线**

- `internal/console/runtime_agent.go:111-114` 定义 `CostLedgerSink *tickets.DurableCostLedger`；`:1878` `CostLedgerSink: options.CostLedgerSink,` 透传到 `AgentRunnerTerminalPublisher` 字面量。
- `internal/console/cli.go`：`:766` `LoadCostLedger` → `:773` `OpenDurableCostLedgerAt(ctx, costLedgerPath, costLedgerRecord)` → `:774-776` 失败早退 `writeCommandError` → `:777` `defer func() { _ = costLedgerSink.Close() }()` → `:797` 赋值 `CostLedgerSink: costLedgerSink`；`ExecuteAgentRunnerRun` 同步执行（`:820`），defer 在返回后释放。
- `internal/console/cost.go`、`internal/console/trusted_ledger.go`：`git diff` 空（读取面零改动）。

**(d) `PublishTerminal` 前置拒绝与探针**

- `:75-77` `if publisher.CostLedger == nil { ... }` 未在 diff 中（保持不动）；sink 路径仍以非 nil `CostLedger` 为前提（CLI 同时赋值 `CostLedger` 与 `CostLedgerSink`）。
- `beforeSettle`：`settleTerminalIntent` 首行 `:355-359`（sink 路径同样经过）；`afterSettle` 调用 `:221-225` / `:333-337` 未改动。

### 3.3 测试实跑与可证伪性（核对项 3）

**实跑结果**（原始输出摘要）：

```
ok  github.com/larsonzh/prfrail/internal/tickets    5.206s   (count=1)
ok  github.com/larsonzh/prfrail/internal/adapters   289.538s (count=1)
ok  github.com/larsonzh/prfrail/internal/console    17.371s  (count=1)
go test -count=1 ./... → exit 0, 22 ok / 0 FAIL (292.989s)
go test -count=2 -run 'TestP145' ... → 两轮全 PASS (tickets 9 PASS + helper SKIP；adapters 5 PASS；console 2 PASS)
```

- tickets：`TestP145DurablePathOpenExistingAndSettle`、`MissingLedgerFailsClosed`、`RejectsIdentityDrift`、`SameKeyReplayIsIdempotent`、`RejectsConflictingSettlements`、`UnknownSettlementSurvivesReopen`、`CommitFaultsRejectAckAndKeepSnapshot`（4 子例）、`ConcurrentProcessSettleSingleWinner`、`LockAndInitMarkerStayStable`（2 子例）+ helper（正常 run SKIP）。
- adapters：P1–P4（happy / uncommitted / visible-unconfirmed / replay）+ ack 零值拒收。
- console：`TestP145AgentRunnerOptionsCostLedgerSinkReachesPublisher`、`TestP145ExecuteAgentRunnerRunOpensDurableCostLedgerSink`。
- 未遇到与本片无关 flake（DR-24 未触发）。
- `go test -count=1 ./internal/console/...` 内含 `TestCostReport*`（3）与 `TestP83Fix6*`（6），另单独聚焦复跑均 PASS（0.574s）。

**“未接线 ⇒ 变红”证伪性检查（读测试源码判断）**：

| 被删/被改点 | 是否会变红 | 依据 |
|---|---|---|
| `runtime_agent.go:1878`（options→publisher 透传） | **会红** | `TestP145AgentRunnerOptionsCostLedgerSinkReachesPublisher` 断言 `tasks[0].publisher.CostLedgerSink != sink`（`:85-90`） |
| `cli.go:773`（`OpenDurableCostLedgerAt` 调用） | **会红** | `TestP145ExecuteAgentRunnerRunOpensDurableCostLedgerSink` 断言 `.lock` 存在（`:133-135`） |
| `cli.go:797`（`CostLedgerSink: costLedgerSink` 赋值） | **不会红（假绿）** | 无测试观察 CLI 构造的 options；CLI 测试在身份门早退不触达 publisher；assembly 测试手工设 `options.CostLedgerSink`（`:47`）⇒ **F-1（Medium）** |
| publisher sink 分支 `:377-391` | 会红 | P1/P3/P4 断言盘上 settlement、in-memory 未双写（`:1300-1333`）、converge 补齐 |
| publisher `ack.RequireEntry` 行 `:388-390` | 不会红（结构性不可达） | `Settle` 成功时 ack 必匹配 entryHash ⇒ **F-2（Low）** |

### 3.4 越界/偏离检查（核对项 6）

- 生产代码仅触及方案范围内 4 文件（publisher / runtime_agent / cli）+ 新增 `durable_cost_ledger_path.go`；测试 3 文件。**未见 CONTRACTS / OPERATIONS / ARCHITECTURE / INSTALLATION / SECURITY / 门表 / 准则 / schemas / testdata / tools / cmd / .github 改动**。
- `docs/**` 现有 6 个改动（ADR_REGISTER / DEV_PLAN / REMAINING_SLICES 各 CN+EN）内容均为**步骤 0 + 停点 1 裁定既有落盘**：ADR-071 为“P145 立项 + 停点 1 裁定”登记；DEV_PLAN 行写“停点 1 待裁定”；台账 P145 段止于“停点 1 已裁定…ADR-071 已登记…进入 ② 实现”，**未见 ② 新增的完成记录或报告**；证据目录也无 ② 新增文件（仅 step0/plan/stop1）。判定：② 未触碰 docs（步骤 0/裁定既有除外）。
- 未发现需触发停报的越界项（CONTRACTS/OPERATIONS/ARCHITECTURE 连带为零；P39/P40 冻结件零改动；P39 §4 未激活）。

---

## ④ 步骤 0 对称性与 ci changed=2 核对（核对项 4）

**ci 基线一致性**：`HEAD` 仍为 `7ce641b`。重跑 `node tools/gates/gate.js --all --skip-base --scope=ci` 与 `00-step0/gate-baseline-ci.txt` 做 UTF-8 精确比较：`exact_equal=true base_len=4145 now_len=4145`；两处均为 `changed=2`、`TOTAL_FAIL=0`。**一致**。

**落盘对称性**（`git diff --numstat`）：

| 文件对 | CN | EN | 对称 |
|---|---|---|---|
| `docs/t027/REMAINING_SLICES.md` / `_EN.md` | `27 / 0` | `27 / 0` | ✓ |
| `docs/DEV_PLAN.md` / `_EN.md` | `1 / 0` | `1 / 0` | ✓ |
| `docs/ADR_REGISTER.md` / `_EN.md` | `1 / 0` | `1 / 0` | ✓ |

工作树补充读数（`--scope=tree`，共 28 文件）：`G3(a) symmetry + mirror parity` PASS（上述三对数值一致）；`G4a BOM+LF :: 28 file(s) OK`；`G4b CJK diff minus whitelist :: newCjk=444 unknown=[]`；`G6-4` PASS；`TOTAL_FAIL=0`。EN 侧标记核对：`ADR_REGISTER_EN.md:83` 含 ADR-071、`DEV_PLAN_EN.md:250` 含 P145 条目、`REMAINING_SLICES_EN.md:3755/3759/3766` 含 P145 段。

**编码核对**（node 逐文件检查）：

- 变更/新增 Go（7 文件）：全部 `bom=false crlf=false utf8=true`（UTF-8 无 BOM + LF）。
- 证据包 `.md`（9 文件：00-briefing、freedom-list、input-list、MANIFEST、baseline-summary、proposal r1/r2、candidates、ruling）+ 6 个 docs `.md`：全部 `bom=true crlf=false utf8=true`（UTF-8 with BOM + LF）。
- 证据包 `.txt`（gate-baseline-{ci,index,tree}、selftest-baseline、tools-gates-baseline-sha256、SHA256SUMS，共 6 文件）：全部 `bom=false crlf=false`。

---

## ⑤ 验收断言覆盖表（核对项 5）

### 5.1 测试覆盖矩阵（编号 / 测试名 / 类型 / 对应测试点）

| 编号 | 测试名 | 类型 | 对应测试点 |
|---|---|---|---|
| T1 | `TestP145DurablePathOpenExistingAndSettle` | 正例 | 打开既有账本→Settle→canonical 无 BOM/可 Decode/sequence 连续/重载/汇总/ack 正反例（`durable_cost_ledger_path_test.go:105`） |
| T2 | `TestP145DurablePathMissingLedgerFailsClosed`（4 子例） | 反例 + 边界 | 缺失 fail-closed 不建账本/`.lock`/`.init`、marker 存在不重发、目录拒绝、nil/cancelled ctx、空路径（`:186`） |
| T3 | `TestP145DurablePathRejectsIdentityDrift`（2 子例） | 反例 | ledgerID / createdAt 漂移拒绝且字节不变（`:277`） |
| T4 | `TestP145DurablePathSameKeyReplayIsIdempotent` | 正例/幂等 | 同键同载荷幂等（含 Close→重开→重放，盘上 1 条）（`:321`） |
| T5 | `TestP145DurablePathRejectsConflictingSettlements` | 反例 | 同键异载荷冲突、同 reservation 异键拒绝、无有效 ack（`:390`） |
| T6 | `TestP145DurablePathUnknownSettlementSurvivesReopen` | 边界/语义 | unknown 重开重放：outstanding=0 / unknownHold=1 / 金额 400 / 共享上限仍计 / 序列化 null（`:428`） |
| T7 | `TestP145DurablePathCommitFaultsRejectAckAndKeepSnapshot`（4 子例） | 崩溃/故障注入 | StageWrite 未提交、StageRename 不确定、可见目标未确认、StageDirBarrier 可见未确认；无效 ack、不删快照、重试幂等（`:507`） |
| T8 | `TestP145DurablePathConcurrentProcessSettleSingleWinner`（+helper） | 并发 | 双进程同一 reservation 恰一赢家、盘上单条 settlement（`:804`） |
| T9 | `TestP145DurablePathLockAndInitMarkerStayStable`（2 子例） | 边界/正例 | 锁文件/init marker 跨提交稳定、不创建 `.init`、无临时文件残留（`:873`） |
| P1 | `TestP145TerminalPublisherDurableSinkHappyPath` | 正例 | sink 结算落盘、C/closure、Evidence 3 条、盘上 settlement 键/金额/状态、in-memory 未双写（`agent_runner_terminal_publisher_test.go:1271`） |
| P2 | `TestP145TerminalPublisherDurableSinkUncommittedFailureBlocksChain` | 反例/故障 | 未提交失败→无 C/closure、错误链含 blocked+notCommitted、字节不变（`:1339`） |
| P3 | `TestP145TerminalPublisherDurableSinkVisibleUnconfirmedRecoversOnConverge` | 崩溃恢复 | 可见未确认→无 C/closure、快照保留；converge 重放同键补齐 C/closure、不追加第二条（`:1393`） |
| P4 | `TestP145TerminalPublisherDurableSinkReplayKeepsSingleSettlement` | 幂等 | 重放盘上仍 1 条 settlement、Evidence 一致（`:1463`） |
| P5 | `TestP145DurableAckZeroValueRejectsEntryHash` | 反例（收窄） | 零值 `DurableAck` 拒绝有效 hash（非方案 P5 的 publisher 路径，见 F-2）（`:1491`） |
| C1 | `TestP145AgentRunnerOptionsCostLedgerSinkReachesPublisher` | 接线正例 | options→publisher 指针同一 + Path 一致（`p145_cost_ledger_sink_wiring_test.go:26`） |
| C2 | `TestP145ExecuteAgentRunnerRunOpensDurableCostLedgerSink` | 接线正例 | CLI 调 `OpenDurableCostLedgerAt`（lock 存在、无 `.init`、账本字节不变、无 event log）；**未钉 `cli.go:797` 赋值**（F-1）（`:101`） |
| 既有 | publisher 相关 51 + `durable_cost_ledger_test.go` 13 + `TestCostReport*` 3 + `TestP83Fix6*` 6 | 回归钉 | sink=nil 兼容与读取面不回归 |

五类覆盖：正例（T1/T4/T9/P1/C1/C2）、反例（T2/T3/T5/P2/P5）、边界（T2/T6/T9/T7 三态）、并发（T8）、崩溃（T7/P2/P3）——**齐全**（P5 收窄见 F-2）。

### 5.2 验收断言逐条覆盖

| 断言（`01-proposal-r1.md` §八 / `r2` §4） | 状态 | 保证方式 / 证据 | 缺口 / 风险 |
|---|---|---|---|
| 1 结算后盘上含 settlement（`idempotencyKey=settle-<hex20>`） | **已覆盖（publisher 层）** | T1 盘上 settlement+canonical；P1 断言盘上 settlement 数=1、金额=500、状态 observed、`IdempotencyKey == intent.SettlementIdempotencyKey`、`EntryID == IdempotencyKey`（`publisher_test.go:1319-1327`）；键生成 `agent_runner_terminal_record.go:302-310` | CLI→options 赋值环无证伪测试（F-1）；无显式正则断言 key 形态（由既有函数保持不变保证） |
| 2 sequence 连续 | **已覆盖** | T1 `p145RequireSequencesContiguous`；T7 dirBarrier 子例同断言 | — |
| 3 重开 reload 验证（身份七字段一致） | **已覆盖** | T1 `LoadCostLedger` 重载；T4 `OpenDurableCostLedgerAt` 重开+重放；T3 身份漂移（`ledgerID`/`createdAt`）；`verifyIdentityLocked` 6 字段+CreatedAt（`durable_cost_ledger.go:480-495`） | — |
| 4 幂等重放（converge 不增条目、ack 有效） | **已覆盖** | P4（重放仍 1 条）、P3（converge 重放补齐 C/closure）、T4（跨重开幂等 + `RequireEntry`） | — |
| 5 `cost report --ledger`/`--run-dir` 不回归 | **已覆盖（回归）** | `cost.go`/`trusted_ledger.go` 零 diff；console 包全绿；`TestCostReport*` 3 + `TestP83Fix6*` 6 聚焦复跑 PASS | 无 durable 写入字节→`cost report` CLI 的直接新测试（共用 Decode+LoadCostLedger，F-3 Info） |
| 6 unknown 语义不变 | **已覆盖** | T6：`OutstandingReservations()==0`、`UnknownHoldReservations()==1`、unknown 金额 400、共享上限仍计、盘上 `chargedAmountMicros:null` | — |
| 7 SELFTEST 849/849 不变 | **已覆盖** | 实跑 `SELFTEST: PASS 849/849`（exit 0） | — |
| 8 零改动 SHA256 基线（schemas/fixtures/门表/CONTRACTS/准则/tools-gates 101） | **已覆盖** | 三组镜像哈希全部与基线一致；schemas 38 / testdata/contracts 17 / tools/gates 101 项 hash 0 失配；`git diff` 空 | ⑨ 终跑按最终证据包复核（正常流程） |
| 9 构建门禁全绿（gofmt/build/vet/linux vet/c6slot/test/npm 157） | **已覆盖** | 见 §① 命令 4–13、18；`go test ./...` 0 FAIL；npm `pass 4/0` 且 `fixtureCount == 157` 断言通过 | — |
| 10 G4b `unknown=[]`；`git diff --cached --check` | **已覆盖** | 工作树 gate `G4b unknown=[]`（与 ci 基线 `unknown=[]`）；`git diff --check`/`--cached --check` exit 0 | — |

**显式「不可测」项**：
1. **Linux/Unix 运行时行为与 Race**：本机 Windows 未实跑（仅 `GOOS=linux go vet` 通过）；按停点 1 裁定 d 由 CI ubuntu 腿补——本机「不可测」。
2. **publisher 层 ack 不匹配拒收**：冻结合同下 `Settle` 成功必返匹配 ack，需生产注入缝才能构造——本机「不可测」（F-2）。
3. **Windows 真实目录屏障 syscall 失败分支**：`syncDurableDir` 在 Windows 为 no-op，依 P39 §4 待裁定口径照录；已用 `StageDirBarrier` 注入覆盖“可见未确认”语义（T7/P3）。

---

## ⑥ 结论行

**核对结论**：冻结件与保护面零改动、候选 A 接线事实全部成立、构建/vet/全量测试/SELFTEST 849/849/契约 157/步骤 0 对称性与 `ci changed=2` 全部通过；未发现生产代码行为缺陷。唯一阻断级问题为**测试可证伪性覆盖缺口**：

- **F-1（Medium，覆盖缺口）**：`internal/console/cli.go:797` 的 `CostLedgerSink: costLedgerSink` 赋值没有任何测试钉住，删除它全套测试仍绿（假绿），而生产 `run` 会退化为内存结算、不落盘。建议补一条可证伪测试（抽 options 构造辅助并断言，或完整 CLI run 断言盘上 settlement）。
- **F-2（Low）**：方案 P5 按不可达路径收窄为零值 ack 拒收测试，publisher `ack.RequireEntry` 守卫不可证伪；建议如实登记该收窄。
- F-3～F-6 为 Info，不阻断。

`VERIFY: FINDINGS`

`TEST: DONE`
