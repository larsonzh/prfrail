The full adapters suite re-run is still in flight; I have sufficient independent evidence from my own runs plus the on-disk ④/③ logs. Finalizing the pre-review report now.

---

# P145 `S2-COST-LEDGER-PERSISTENCE` · ⑤ 预审报告（第 1 读）

**角色**：⑤ 预审员（`deep-reasoner`）· **模型**：DeepSeek V4 Pro (deepseek) · **日期**：2026-12-28 · **读次**：1+1 中第 1 读
**性质**：只读审查。未修改任何仓库文件；审查前后 `git status --porcelain` 一致（10 修改 + 4 未跟踪）、`HEAD = 7ce641b` 未变。

---

## ① 预审范围与核验方法

**读取物**：停点 1 裁定 `02-stop1/02-stop1-ruling.md`；方案书 `01-proposal-r1.md` / `01-proposal-r2.md`；③ 报告 `tester-report-r1/r2.md`；④ 集成日志（summary/test-all/encoding/protected-paths/contracts）；冻结件全文 `internal/tickets/durable_cost_ledger.go`（含 `runWithLock`/`bootstrap`/`loadLocked`/`verifyIdentityLocked`/`commitLocked`/`classifyReplaceFailureLocked`/`Close`）、`durable_cost_lock_{shared,windows}.go`；改动文件全文：`durable_cost_ledger_path.go`、`agent_runner_terminal_publisher.go`、`runtime_agent.go`、`cli.go`（含 `executeAgentRunnerRun` 全段与 `cost report` 读取面）；新增测试全文：`durable_cost_ledger_path_test.go`（948 行）、`p145_cost_ledger_sink_wiring_test.go`、publisher 追加 P1–P5；`cost.go`（`validateCostLedgerConfig`/`replayCostLedger`/读取面）；CONTRACTS.md:263/212。

**实跑命令（本读）**：

| # | 命令 | 退出码 | 结果 |
|---|---|---|---|
| 1 | `git diff HEAD --stat` / `git status --porcelain` | 0 | 10 修改 + 4 未跟踪，与步骤 0+② 清单一致 |
| 2 | `git diff HEAD -- <8 冻结件>` | 0 | **空**（文件级零改动） |
| 3 | `git status --porcelain -- schemas testdata tools cmd .github <6 治理文档>` | 0 | **空** |
| 4 | `gofmt -l <7 个变更/新增 Go 文件>` | 0 | 空 |
| 5 | `go build ./...` | 0 | 通过 |
| 6 | `go vet ./internal/tickets ./internal/adapters ./internal/console` | 0 | 通过 |
| 7 | `go test -count=1 -run 'TestP145' ./internal/tickets/... ./internal/adapters/... ./internal/console/...` | 0 | tickets 3.216s / adapters 0.751s / console 2.310s 全 PASS |
| 8 | `go test -count=1 ./internal/tickets/... ./internal/console/...` | 0 | tickets 9.463s / console 38.698s 全 PASS |
| 9 | `git diff --numstat`（4 个代码文件） | 0 | publisher `+35/-14`、publisher 测试 `+333/-0`（**仅追加**）、cli `+16/-0`、runtime_agent `+9/-4` |
| 10 | 磁盘证据复核 | — | ④ `test-all.txt`：全量 `go test ./...` 15 个 `ok`（adapters 288.384s）；③ r1：adapters 289.538s；`contracts.txt` 4/4 pass；`encoding.txt` 39 文件 0 违规 |

（补充：本读另起的 adapters 全包重跑在写报告时仍在执行中，完成后由 ⑨ 或第 2 读补录；其结论以 ④/③ 磁盘证据为当前依据。）

**变异核验（引用 ③ r2 实跑证据 + 本读静态复核）**：`-overlay` 删除 `cli.go:801` 的 `CostLedgerSink: costLedgerSink,` 后 `TestP145ExecuteAgentRunnerRunOpensDurableCostLedgerSink` 于 `p145_cost_ledger_sink_wiring_test.go:159` 变红、C1 仍绿——本读静态复核该断言确仅依赖 `cli.go:801` 赋值（`cli.go:781` 的 `defer Close` 仍引用局部变量，删除赋值行可编译）。

---

## ② 发现表

| 编号 | 严重度 | 状态 | 问题 | 证据（file:line） | 修法建议（不代裁） |
|---|---|---|---|---|---|
| F-1 | Medium | **已闭合（Resolved，继承 ③）** | CLI→options `CostLedgerSink` 赋值原无证伪测试（假绿） | `internal/console/cli.go:801`；fix1 = `cli.go:49-52,825-827` + `p145_cost_ledger_sink_wiring_test.go:107-110,157-163` | 已由 test-only 钩子闭合，本读确认闭合有效 |
| F-2 | Low | **登记项** | 方案 P5 收窄为 `DurableAck` 零值拒收原语测试；publisher `ack.RequireEntry` 守卫在冻结语义下结构性不可达（`Settle` 成功必返匹配 ack） | `agent_runner_terminal_publisher.go:388-390`；`agent_runner_terminal_publisher_test.go:1491`；`durable_cost_ledger.go:280-288`（`newDurableAck(..., local.EntryHash)` 冻结） | 如实登记收窄；不建议为可证伪性新增生产注入缝 |
| I-1 | Info | 登记项 | sink 打开成功即创建 `.lock` 旁路文件且**持久留存**（含身份门拒绝的 run；`Close` 冻结语义有意保留锁文件）；与提案「零足迹」表述不冲突——零足迹仅指**缺失账本**的 open 失败路径（T2 已钉零文件创建） | `durable_cost_lock_windows.go:71-74`（O_CREATE）；`durable_cost_ledger.go:179-188`（Close 注释）；`p145_cost_ledger_sink_wiring_test.go:133-135`（C2 固化 `.lock` 存在）；`durable_cost_ledger_path_test.go:194-208`（T2 缺失拒绝零文件） | 无需修；报告/回执注明 runDir 将常驻 `cost-ledger.json.lock` |
| I-2 | Info | 登记项 | `executeAgentRunnerRun` 在 `resolvePathFromCWD(--agent-cli)` 之前打开 sink ⇒ 错误优先级变化（账本打开失败先于 agent-cli 路径解析报错）；fail-closed、无新前置要求（账本读取本就先行于 `cli.go:762`） | `internal/console/cli.go:776-782`（sink 先于 `:783` agentCLI 解析） | 无需修；如实登记错误顺序变化 |
| I-3 | Info | 登记项 | `docs/DEV_PLAN.md:249` P145 状态行仍写「停点 1 待裁定」，与已裁定（ADR-071 已登记）不符——步骤 0 落盘件、② 未触碰 docs，归 ⑧ 闭环回填 | `docs/DEV_PLAN.md:249`；`docs/ADR_REGISTER.md:82`（ADR-071 已裁） | ⑧ 闭环时更新状态行 |
| I-4 | Info | 登记项 | publisher 层 sink 冲突路径（`ErrCostSettlementConflict`→blocked→无 C/closure）无直接 publisher 级测试；由账本级 T5 + P2/P3 错误链语义覆盖 | `durable_cost_ledger_path_test.go:390-426`（T5）；`agent_runner_terminal_publisher.go:384-387` | 可接受；如需可顺带在 P 系列补一条 |
| I-5 | Info | 登记项 | `observeAgentRunnerOptions` 观测缝：`CLI` 为值接收者、`NewCLI` 不赋值 ⇒ 生产恒 nil；仅当 CLI 被跨 goroutine 共享且测试注入才可能竞态——生产不可达 | `internal/console/cli.go:49-52,65-75`（NewCLI 未设）；grep 全仓 6 命中仅 cli.go + 测试 | 无需修；维持 test-only 语义 |
| F-3~F-6 | Info | 继承 ③ | F-3 无 durable→`cost report` 直接测试；F-4 nil-sink 分支提局部变量等价；F-5 Linux/Race 待 CI；F-6 极窄竞态先建 `.lock` 再锁内报错 | 见 `03-verify/tester-report-r2.md` §③ | ⑨/CI 阶段留证 |

---

## ③ 逐项核验结论

**1. 正确性（对照方案书与裁定）— PASS**
- `OpenDurableCostLedgerAt`（`durable_cost_ledger_path.go:33-85`）：nil ctx（`:34-36`）/`ctx.Err`（`:37-39`）/TrimSpace+Clean 空路径（`:40-44`）✓；identity 七字段（LedgerID/CreatedAt/ScopeKind/ScopeHash/Currency/PricingMode/PricingVersion）由 `record.Ledger` 构造并 `validateCostLedgerConfig`（`:45-48,89-107`），与冻结 `replayCostLedger`（`cost.go:982-1000`）同构 ✓；缺失账本 fail-closed：`os.Stat` 先行拒绝（`:52-56`，不取锁、不建 `.lock`/`.init`/不重发 Initial），锁内二次 `os.Stat`（`:72-79`）阻断消失后落入 `bootstrap` 创建分支 ✓；存在时经 `ledger.run(ctx, bootstrap)`（`:69-85`）锁内 `verifyIdentityLocked`（`durable_cost_ledger.go:480-495`，7 字段比对）✓；新文件全文 **无** `os.MkdirAll`/`writeInitMarkerLocked` 调用 ✓；别名纪律注释（`:21-31`）与唯一生产调用方 `cli.go:777`（全仓 grep 仅此 1 处生产调用）✓。
- `settleTerminalIntent` sink 分支（`agent_runner_terminal_publisher.go:378-392`）：`Settle` 错误一律 `ErrAgentRunnerTerminalSettlementBlocked` 包装返回（`:384-387`）、`ack.RequireEntry(outcome.EntryHash)` 为 C/closure 前线性化门（`:388-390`）、err 非 nil 时局部 `outcome` 不使用（先 return）、C/closure 在 settle 成功后（`PublishTerminal` `:218→:226→:233`；`convergeTerminal` `:295/:330→:338→:345`）、不回滚不删可见快照（publisher 无删除代码、`commitLocked` 冻结语义只删 tmp）✓；`beforeSettle` 首行（`:355-359`）/`afterSettle`（`:221-225,333-337`）保持 ✓；`convergeTerminal` ctx 三调用点 `:121/:168/:211` 全传 ctx ✓；幂等重放（P3/P4/T4）、冲突（T5）、unknown（T6）语义成立 ✓；nil-sink 分支逐字等价保留（`:393-395`，仅内联字面量提为 `input` 局部变量）✓。

**2. 崩溃一致与错误语义 — PASS**（细节同 1 的 sink 分支核验；三态错误链 `errors.Is(blocked/notCommitted/visibleUnconfirmed/injected)` 由 P2/P3/T7 实测钉住）

**3. 并发与锁序 — PASS**
- 单 sink 实例由 CLI 创建（`cli.go:777`）→ 同一指针注入每个 task publisher（`runtime_agent.go:1878`）；`DurableCostLedger` 自带进程内 `mu`（`runWithLock :321`）+ 跨进程 LockFileEx 共享锁 + 锁序守卫（`durable_cost_lock_shared.go:56-99`）；装配串行合同 ⇒ 安全。
- settle 调用点（`:218/:295/:330`）均在 `RecordTerminalIntent`/store 方法返回后，**不嵌套** store 锁；durable 锁与 replay 锁体系互不注册、无嵌套 ✓。
- `Close` 冻结语义（置 closed、留锁文件/快照，`durable_cost_ledger.go:179-188`）✓；`observeAgentRunnerOptions` 生产恒 nil、测试单 goroutine（I-5）✓。

**4. 接线完整性 — PASS**
- `AgentRunnerAssemblyOptions.CostLedgerSink`（`runtime_agent.go:111-114`）→ `agentRunnerBindTasks` publisher 字面量（`:1878`）→ publisher 字段（`agent_runner_terminal_publisher.go:51`）链完整（C1 钉 `:1878`、fix1 钉 `cli.go:801`）✓。
- `executeAgentRunnerRun`：打开（`:777`）→ 失败早退 `writeCommandError`（`:778-780`）→ `defer Close`（`:781`）→ 赋值（`:801`）→ 钩子（`:825-827`）→ `ExecuteAgentRunnerRun`（`:829`）✓。
- `cost report --ledger`/`--run-dir` 读取面：`cost.go`/`trusted_ledger.go` **零 diff**；写入字节 = `evidence.EncodeCanonical`（T1 钉无 BOM + re-encode 相等）⇒ 字节兼容 ✓。
- `.lock` 副作用可接受（I-1 详析；与提案「零足迹」无矛盾）✓。

**5. 测试可信度/可证伪性 — PASS（含已闭合 F-1 与登记 F-2）**
- T1–T9 / P1–P5 / C1–C2 逐条核验：每项均钉住所声明不变量（T1 canonical+sequence+重载+ack 正反例；T2 四子例零足迹；T3 漂移字节不变；T4 跨重开幂等；T5 双冲突；T6 unknown 占用跨重开；T7 三态故障注入；T8 双进程恰一赢家（helper 退出码协议）；T9 锁/marker 文件身份稳定+无 tmp 残留；P1 盘上单条+in-memory 不双写；P2/P3 无 C/closure+错误链；P4 重放单条；P5 零值 ack 拒收；C1/C2 接线指针与路径）✓。
- F-1 fix1 足够：静态论证 + ③ 独立 `-overlay` 变异实跑双确认（本读静态复核一致）✓；P5 收窄合理（冻结语义下 `ack` 不匹配结构性不可达，原语级负例 + P1/T1 正例覆盖门）✓。
- 确定性：T8 用 barrier+退出码协议无墙钟竞态；测试全 `t.TempDir`；helper 经 env 隔离 ✓。兼容性：publisher 51 既有测试零改动（numstat `+333/-0`）、durable 13 既有测试零改动，④ 全量 `go test ./...` 15 `ok` ✓。

**6. 边界与治理 — PASS**
- 冻结 8 文件 + `schemas/`(38) + `testdata/`(17) + `tools/gates/**`(101) + `cmd/` + `.github/` + 6 治理文档：本读实测 diff/status **全空** ✓。
- CONTRACTS 连带：`CONTRACTS.md:263` 原文「随后向成本账本 `Settle` 该计划…账本只作强制者」**无内存限定**，sink 接线不触发修订；OPERATIONS（`cost report` 示例）、ARCHITECTURE §4.1 均不连带 ⇒ **无停报项** ✓。
- P39 §4（Windows 目录屏障口径）：未激活（`syncDurableDir` 冻结 no-op 未动；测试经 `StageDirBarrier` 注入覆盖语义），照录不改判 ✓。
- docs 改动仅为步骤 0/裁定/ADR 既有（ADR-071 登记、DEV_PLAN P1.9 行、台账 P145 段含起跑+裁定转录）；② 未触碰 docs ✓（I-3 为闭环回填事项）。

**7. 代码质量 — PASS**
- gofmt 空、`go build`/`go vet`（本机三包 + ④ 的 `./...`、`-tags c6slot`、`GOOS=linux`）全绿 ✓。
- 同包新文件直构 `DurableCostLedger{root,path,lockPath,identity,initial,commitFault}` 为 Go 合法同包访问，冻结件字段零改动 ⇒ 无脆弱假设；`mu` 不走手动加锁（全经 `run`/`runRead`）✓。
- 错误可程序化识别：`ErrInvalidCostLedger`（open 全路径）/`ErrAgentRunnerTerminalSettlementBlocked`（sink 全路径）+ `%w` 链 ✓。
- `CLI` 新增 func 字段：全仓无 `CLI` 值比较/map key 用法（grep 空）、`AgentRunnerAssemblyOptions` 构造面 14 处全键控字面量 ⇒ 无连带编译/语义影响 ✓。

---

## ④ 结论行

`PRE-REVIEW: PASS`（0 项 Medium+）

- 阻断级问题为零：F-1（Medium，假绿）已由 fix1 闭合并经独立变异实跑确认；本读独立复核代码语义、冻结件零改动、保护面零改动、接线链完整、崩溃一致语义严格，与 ③ 两轮报告结论一致。
- 剩余 F-2（Low）与 I-1~I-5（Info）均为登记项，不要求代码整改；建议由主控在回执/报告如实登记（尤其 F-2 收窄与 I-1 `.lock` 常驻副作用），并随 ⑧/⑨ 收口（I-3 DEV_PLAN 状态行）。
- 本读 = 1+1 中第 1 读；第 2 读保留给整改后复核（如有）或 ⑦ 前收口复核。
