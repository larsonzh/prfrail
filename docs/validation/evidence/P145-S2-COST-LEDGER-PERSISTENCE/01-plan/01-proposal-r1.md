# P145 方案书（① 架构师 · 第 1 读 · 只读分析）

`S2-COST-LEDGER-PERSISTENCE` · 磁盘成本账本持久化接线 · 2026-12-28 · 采纳权在用户，本方案书不代裁。

---

## 一、结论摘要（推荐方案一览）

| 维度 | 推荐 | 风险标注 |
|---|---|---|
| A 接线选型 | **候选 A**：`internal/tickets` 同包**新增文件**提供 `OpenDurableCostLedgerAt(ctx, path, record)`，复用 P39/P40 冻结件全部不变量；冻结件 6 文件**零改动** | 中低；同包新增能力须停点 1 确认（见 §四） |
| B 回写点 | `settleTerminalIntent` 加 `ctx` 参数；publisher 新增 `CostLedgerSink *tickets.DurableCostLedger`；sink 非 nil 走 `Settle`→`ack.RequireEntry` 门，nil 走内存兼容路径（既有 51 个 publisher 测试零改动） | 低 |
| C scope/Root | Root = run root；canonical path = `<runDir>/cost-ledger.json`（不变）；identity 取自 CLI 已解码 record；账本**缺失 fail-closed**（不创建、不重发额度） | 低 |
| D 崩溃一致 | 完全沿用 P39 review §3/§5；Windows 目录屏障 no-op 口径照录 | 低（口径已冻结） |
| E 读取面 | 写入字节 = RFC 8785 canonical JSON（UTF-8 无 BOM）；`cost report --ledger`/`--run-dir` 路径语义不变 ⇒ 不回归 | 低 |
| F c6slot | **不新增**（结算不属 replay 发布记录类，3 条现状不变） | 无 |
| G 波及面 | tickets（+2 新文件）/adapters（1 文件改）/console（2 文件改）；schemas/CONTRACTS/准则/门表/INSTALLATION/OPERATIONS/ARCHITECTURE/SECURITY/`tools/gates/**`/fixtures **零改动预判** | 详见 §九 |
| ⑦ | 1 终审 + 2 复审（第 2 次收窄）+ Neon Extra High 交叉 1；**低于 M 档字面 1+4，须 OB-37 元规则登记** | 见 §十一 |
| 盲审 | 复核步骤 0 = **不抽**（第 2 个非必抽，2 < 4）；有一处表面张力如实呈报 | 见 §十一 |

---

## 二、现状与证据（磁盘核验）

### 2.1 生产结算调用链（全部实测锚点，行号以磁盘为准）

1. `internal/console/cli.go:754-766`：`trustedLedgerPath(runDir, defaultCostLedgerName, selectedCostLedger)` → `os.ReadFile` → `DecodeCostLedgerRecord` → `LoadCostLedger`，内存 `*tickets.CostLedger` 于 `:783`（`CostLedger:`）与 `:793`（`CostLedgerPath:`）入 `AgentRunnerAssemblyOptions`。runDir 来源 `cli.go:458-462`（`--run-dir` 或缺省 `<configDir>/tmp/prfrail-runs/<runId>`）。
2. `internal/console/runtime_agent.go:293-302`：装配层二次 `trustedLedgerPath` 派生（生产路径，testInMemoryLedgers=false 时强制）。
3. `runtime_agent.go:1782-1789` `costSource`：每次重读磁盘（`loadCostLedgerSnapshot`，`:2259-2275`），注入 `AgentRunnerReplayDispatcher.CostLedgerSnapshot`（`:1847`）、`AgentRunnerCompositeAdmission.CostLedgerSource`（`:1861`）、`AgentRunnerLaunchReconfirmer.CostLedger`（dispatcher `:289`、reconfirmer `:53`）。
4. `internal/adapters/agent_runner_terminal_publisher.go:350-372` `settleTerminalIntent`：`publisher.CostLedger.Settle(tickets.SettlementInput{...})`，**纯内存、无回写**；调用点在 `PublishTerminal` `:214`（新决策）与 `convergeTerminal` `:291/:326`（恢复），位于 `RecordTerminalIntent`（`:191`）之后、`RecordCompletion`（`:222/:334`）与 `RecordTerminalClosure`（`:229/:341`）之前。
5. `internal/adapters/agent_runner_run.go:426-439` `agentRunnerSettlementFor`：completed 且 UsageComplete ⇒ observed（ProviderEvidence=[UsageHash]）；否则 unknown。
6. 幂等键：`agent_runner_terminal_publisher.go:441` `key := stableTerminalSettlementKey(body.RequestID, completion.RecordHash)`，`SettlementEntryID == SettlementIdempotencyKey == key`；`stableTerminalSettlementKey` 定义在 `internal/tickets/durable_cost_ledger.go:654-661`（域 `proofrail:agent-runner-settlement-key:1\n`，`"settle-"+hex20`）。
7. 缺口事实（P135 precheck-r1 §3：25-28 行）：console 生产代码无 `.Save`/`DurableCostLedger` 引用；P135 报告 §7 R-7-3（105 行）「盘账本持久化另立议题」。

### 2.2 冻结件现状（P39/P40）

- `internal/tickets/durable_cost_ledger.go`：三态哨兵 `:16-29`；`DurableCostLedgerConfig{Root, Ledger, Initial, CommitFault}` `:36-45`；`DurableAck`（字段私有、零值无效、`RequireEntry`）`:47-66`；`OpenDurableCostLedger(ctx, config)` `:103-131`；`durableLedgerFileName` 派生 `cost-<scopeKind>-<hashhex>.json` `:136-167`；`Reserve/Settle/RequireOutstandingReservation` `:190-287`；`runWithLock`（进程内 mu → 跨进程锁 + 锁序守卫）`:313-363`；`bootstrap`（init marker 缺失账本 fail-closed、不重发额度）`:365-462`；`loadLocked`（锁内重读 + 身份 + 前缀）`:466-507`；`commitLocked` 五阶段 `:510-587`；`classifyReplaceFailureLocked` 三态分类 `:589-632`。
- `durable_cost_lock_windows.go:92-96`：`syncDurableDir` 为 no-op（Windows 目录屏障按契约 `unproven` 口径）；`durable_cost_lock_unix.go:65`：真实目录 `fsync`。
- 测试：`durable_cost_ledger_test.go` 13 个 `Test*`（并发双进程、幂等、unknown 重载、提交故障三态、历史漂移、只读不制造确认、缺账本不重发额度）。**陈旧注释** `:19-21` 仍写「the compile failure is the expected RED state」——API 已实现、测试全绿，属 P39 红测阶段遗留文字；冻结件不改，仅如实标注。
- 生产调用面 = 0：grep 全仓 `OpenDurableCostLedger` 仅定义 + 测试引用。

### 2.3 判据与契约输入（核验）

- P39 review §1-§5（`docs/validation/evidence/P39-T027B-DURABLE-BUDGET/01-arch-design/review.md`）：锁与作用域 / 锁内重读 / 耐久确认序列 / unknown / 失败矩阵——**唯一真值**（§三/§五引用）。
- `docs/CONTRACTS.md:263`（终局发布与结算段）：intent → 账本 `Settle`（按 `idempotencyKey` 去重）→ C → closure；「崩溃恢复只依据 store-local 记录……账本只作强制者（幂等与冲突判定）而非查询源」；`:405/:408` PC-05 与成本契约。
- `schemas/cost-ledger.schema.json`：settlement `oneOf` 含 unknown 分支（`chargedAmountMicros: null`）——零 schema 改动依据。
- `docs/ARCHITECTURE.md:94-102` §4.1/§4.2：已准确描述 DurableCostLedger 与锁序，无需更新。
- `docs/DELIVERY_DIRECTIVE.md`：§7.5（855-900）、§7.7（902-910）、§13.1（1403-1445）、§12.4 抽查块 ⑬（P144 判定行）。
- 步骤 0 基线（`00-step0/baseline-summary.md`）：HEAD `7ce641b`、SELFTEST 849/849、schemas 38 / fixtures 17 / npm fixtureCount 157、门表与 CONTRACTS 与准则 SHA256 基线、`tools/gates/**` 101 文件清单。

### 2.4 与起跑消息的偏差/张力登记（如实标注）

1. 起跑消息引用 precheck「cli.go:685-695」——磁盘现状该段在 `cli.go:754-766`（行号漂移、事实一致，均为磁盘加载）。
2. 盲审口径（停点 1 裁定第 6 点后修正，原「张力呈报」撤回）：附录 C.0 各片「审查」行的「盲审不抽」记录均属 ≤P128 切片台账块（`DELIVERY_DIRECTIVE.md:2624/2639/2654/2669/2683/2697/2739`，最晚 = C.0bi P128，v1.97）；P144 的 C.0bl 审查行为「按该片 ⑩ 回执与报告为准；本块不复述审查读数与模型名单」（`DELIVERY_DIRECTIVE.md:2798`），非「盲审不抽」；§12.4 按比例抽查记录块 ⑬ P144 判定行（`DELIVERY_DIRECTIVE.md:1349`）为 P135 起唯一权威。两者管辖时域不同、无冲突。本片盲审判定 = 不抽（第 2 个非必抽，2 < 4）。
3. 冻结件测试注释陈旧（§2.2），起跑消息未提；不改动，登记。

---

## 三、候选比较（停点 1 a · A 项）

### 结构性张力（决定性事实）

`durableLedgerFileName`（`durable_cost_ledger.go:136-167`）恒派生 `cost-<scopeKind>-<hashhex>.json`，**永远不可能等于** `cost-ledger.json`。而生产的读取面全部钉死在 `<runDir>/cost-ledger.json`：
- `cost report --run-dir`（`cost.go:106-120` `resolveCostLedgerPath` → `trustedLedgerPath(runRoot, defaultCostLedgerName, …)`）；
- 装配层 `trustedLedgerPath(options.RunRoot, defaultCostLedgerName, …)`（`runtime_agent.go:298`）与 `loadCostLedgerSnapshot` 重读；
- 因此**结算必须写回 `<runDir>/cost-ledger.json` 本体**，否则 reconfirmation 与 `cost report` 观察不到结算（直接违反 CONTRACTS.md:212 的「settlement persisted after assembly is observed」纪律）。

### 候选

| # | 方案 | 优点 | 缺点 / 风险 |
|---|---|---|---|
| A（推荐） | tickets 同包新增 `durable_cost_ledger_path.go`，`OpenDurableCostLedgerAt(ctx, path, record)`：构造 `&DurableCostLedger{root: Dir(path), path, lockPath: path+".lock", identity: from(record)}`，账本缺失先行拒绝，存在则 `run(ctx, bootstrap)`（复用 exists 分支） | 冻结件 6 文件零改动；复用锁/前缀/五阶段/三态/init-marker 全部不变量；`OpenDurableCostLedger` 既有路径与 13 个测试不动；identity 取自 record 免除字段手抄 | ①「同包新增能力」是否触碰冻结件边界，须停点 1 确认；② 路径别名纪律从「派生唯一」变为「调用方唯一」（写入者必须用同一 path 打开，见 §五）；③ 同包访问未导出字段是 Go 语言特性，非侵入但需 ⑤⑥⑦ 盯住 |
| B | 改冻结件：`DurableCostLedgerConfig` 增加可选 `FileName string`（非空替代派生名） | 能力内聚、显式 | 修改冻结件（违反起跑消息「默认零改动」）；派生不变量语义被打开一个口子；波及 `OpenDurableCostLedger` 与既有 config 校验面 |
| C | console 层自写原子写回（复制五阶段） | 无 | 重复实现、双实现漂移、破坏「持久写入口统一」原则、审计面分裂——**否定**，仅作对比 |
| D | 改默认路径语义（让派生名变成 `cost-ledger.json`） | 无 | 破坏 P39 的 scope 派生不变量、多 scope 同目录冲突、`cost report` 与全部既有约定破坏——**否定** |
| E | 迁移：把既有 `cost-ledger.json` 复制到派生路径 | 无 | `cost report --run-dir` 与 reconfirmer 仍读旧路径 ⇒ 双份账本、写入/读取分裂——**否定** |

**推荐 A**。理由：(1) 满足起跑消息硬边界「冻结件零改动（默认）」；(2) 生产现状本就在 CLI 层解码了 record（identity 现成）；(3) 失败时在 run-root 标记之前拒绝，符合既有 fail-closed 纪律；(4) 所有 P39 不变量由复用而非复制保证。

---

## 四、推荐接线设计（B/C 项 · 接口与文件级改动清单）

### 4.1 tickets 包（新增 2 文件，冻结件零改动）

**`internal/tickets/durable_cost_ledger_path.go`**（新，约 60 行）：

```go
// OpenDurableCostLedgerAt binds the EXISTING canonical ledger at path to the
// frozen durable protocol. Identity is taken from the decoded record, so an
// operator-created ledger can only be opened against its own identity. The
// ledger must already exist: a missing file fails closed and never issues an
// initial allocation (production runs require a pre-existing ledger, matching
// the CLI's os.ReadFile refusal). Callers must open the same physical ledger
// through the same path string every time (the lock file and init marker
// derive from it); aliasing different path spellings for one file is caller
// error.
func OpenDurableCostLedgerAt(ctx context.Context, path string, record CostLedgerRecord) (*DurableCostLedger, error)
```

实现要点：
- 校验 ctx、`filepath.Clean(path)` 非空；`identity` 由 `record.Ledger` 七字段构造 `CostLedgerConfig`（仿 `replayCostLedger` 同款：`time.Parse(timestampLayout, record.Ledger.CreatedAt)` → 字段填充 → `validateCostLedgerConfig`；同包可访问 `timestampLayout`）。
- `os.Stat(path)`：不存在 ⇒ `fmt.Errorf("%w: durable ledger %q does not exist; a production run requires a pre-existing ledger", ErrInvalidCostLedger, path)`（不写 init marker、不创建）。
- 存在 ⇒ `ledger := &DurableCostLedger{root: filepath.Dir(path), path: path, lockPath: path + ".lock", identity: identity, initial: AllocationInput{}, commitFault: nil}`；`ledger.run(ctx, ledger.bootstrap)`。
- 复用 `bootstrap` 的 exists 分支 ⇒ `verifyIdentityLocked`（身份漂移 fail-closed）、`verifyPrefixLocked`（本轮 confirmed 为空，仅判不缩短）、init marker 与账本缺失的双重 fail-closed 全继承。

**`internal/tickets/durable_cost_ledger_path_test.go`**（新，见 §八测试矩阵）。

### 4.2 adapters 包（1 文件改 + 1 测试文件新增钉）

`internal/adapters/agent_runner_terminal_publisher.go`：

1. 结构体加字段（`:47-57` 区）：
```go
// CostLedgerSink is the durable settlement port. When non-nil it is the ONLY
// settlement path (the in-memory CostLedger is not double-written); nil keeps
// the in-memory compatibility path for tests and legacy callers.
CostLedgerSink *tickets.DurableCostLedger
```
2. `settleTerminalIntent(intent)` → `settleTerminalIntent(ctx context.Context, intent)`；三处调用点传 ctx（`:214`、`:291`、`:326`），`convergeTerminal` 签名加 ctx（`PublishTerminal` 内传）。
3. `settleTerminalIntent` 体：
```go
input := tickets.SettlementInput{...} // 现有字段
if publisher.CostLedgerSink != nil {
    outcome, ack, err := publisher.CostLedgerSink.Settle(ctx, input)
    if err != nil { return fmt.Errorf("%w: %w", ErrAgentRunnerTerminalSettlementBlocked, err) }
    // ack.RequireEntry is the linearization gate: without it neither C nor
    // closure may be published. An invalid ack (zero value) fails this check.
    if err := ack.RequireEntry(outcome.EntryHash); err != nil {
        return fmt.Errorf("%w: %w", ErrAgentRunnerTerminalSettlementBlocked, err)
    }
    return nil
}
if _, err := publisher.CostLedger.Settle(input); err != nil { ... } // 逐字保留既有分支
```
- 三态映射（固定为代码注释）：err 非 nil（含 `ErrDurableNotCommitted`/`ErrDurableVisibleUnconfirmed`/`ErrDurableOutcomeUnknown`）⇒ **一律返回错误**，`RecordCompletion`/`RecordTerminalClosure` 不执行、不回滚、不删可见快照；`durableOutcomeVisible` 返回的局部 outcome **不得使用**（ack 无效即拒绝）。重放/恢复（`convergeTerminal`）按原 intent（原键、原载荷）重走 sink ⇒ 锁内重读 + 同键幂等重新确认。
- `beforeSettle`/`afterSettle` 探针不动（sink 路径同样经过）。

### 4.3 console 包（2 文件改）

`internal/console/runtime_agent.go`：
- `AgentRunnerAssemblyOptions` 加导出字段 `CostLedgerSink *tickets.DurableCostLedger`（`:120` 区）。
- `agentRunnerBindTasks` publisher 构造（`:1872-1876`）加 `CostLedgerSink: options.CostLedgerSink`。多任务串行共享同一实例（DurableCostLedger 自带进程内 mu + confirmed 缓存）。

`internal/console/cli.go`（`executeAgentRunnerRun`，`:754-766` 后）：
```go
costLedgerSink, err := tickets.OpenDurableCostLedgerAt(ctx, costLedgerPath, costLedgerRecord)
if err != nil { return writeCommandError(stdout, stderr, "run", jsonOutput, err) }
defer costLedgerSink.Close() // run 结束时释放（Close 幂等；不删锁文件/快照）
```
- `options.CostLedgerSink = costLedgerSink`。
- 打开失败发生在 `ExecuteAgentRunnerRun` 之前 ⇒ 无 run-root 标记、零足迹拒绝（与 T1/P83 fix round 6 的「装配前拒绝」纪律一致）。
- `testInMemoryLedgers`/测试装配不设置 sink ⇒ 内存兼容路径不变。

### 4.4 为什么不动 admission/dispatcher/reconfirmer

预算**读取**面（`RequireOutstandingReservation`/`validateAgentRunnerBudget`）已由 `costSource`→`loadCostLedgerSnapshot` 每次重读磁盘（`runtime_agent.go:1782-1789`、`:2259-2275`），结算写回盘上后这些路径自动可见新 settlement ⇒ **零改动**。本片只补「写」这一半。

---

## 五、scope/Root 绑定与崩溃一致语义（C/D 项）

1. **身份**：`CostLedgerConfig{LedgerID, CreatedAt, ScopeKind, ScopeHash, Currency, PricingMode, PricingVersion}` 全部取自 CLI 已解码的 `costLedgerRecord`（`cli.go:762`），与盘上账本 `verifyIdentityLocked` 逐项比对（`durable_cost_ledger.go:482-497`）——解码成功不等于选中正确账本，身份漂移 fail-closed。
2. **Root/路径**：Root = runDir；canonical = `<runDir>/cost-ledger.json`；旁路 `.lock`（`LockFileEx` 固定 1 字节区间，句柄不继承）与 `.init`（缺失账本 + marker 存在 ⇒ fail-closed，`bootstrap:390-399`）。
3. **Initial**：不适用——账本缺失即拒绝（`OpenDurableCostLedgerAt` 先行 stat），**初始额度永不重发**（生产现状 `os.ReadFile` 缺失报错同义）。`AllocationInput{}` 零值仅占位，永不触达。
4. **并发与别名**：同 run root 多任务串行共享 sink（进程内 mu）；跨进程（两 run 写同一账本）由共享锁序列化。**别名纪律**：写入者必须用同一 path 字符串打开（console 层唯一调用方、path 恒由 `trustedLedgerPath` 派生）——这是候选 A 相对派生路径的唯一新增纪律，须写进新文件注释并由 ⑤⑥⑦ 审查。
5. **崩溃一致**（P39 review §3 提交序列 + §5 失败矩阵为唯一真值）：五阶段「写满 → tmp Sync → Close → rename → 目录屏障 → 签发 ack → 放锁」；提交前失败 = 未提交（不提交、无效 ack）；rename 报错锁内重读三分类；提交后失败 = 可见未确认（**保留快照、不回滚、不释放额度**）。Windows 差异：`syncDurableDir` no-op（`durable_cost_lock_windows.go:92-96`）⇒ Windows 上「目录屏障/目录关闭失败」分支不可达、可见未确认仅来自 rename 后分类路径；契约口径（P39 §4 待裁定项 + CONTRACTS 发布耐久段）照录、不改判。
6. **锁序**：预算锁不与 replay/registry 锁嵌套——settle 点位于 `RecordTerminalIntent` 与 `RecordCompletion` 之间，store 锁已释放；`runWithLock` 的锁序守卫（`:313-363`）拒同 goroutine 非递增重入，与 store 锁体系互不注册、无交互。
7. **可见未确认后重开/重放**：同键同载荷 `Settle` 在锁内重读幂等命中（`applySettlement` 返回既有 hash、`Appended=false`），仍执行 `commitLocked` + 签发 ack（P39 §3「`Appended=false` 不免确认」）⇒ 恢复自动重新确认；同键异载荷 `ErrCostSettlementConflict`；同 reservation 异键 `ErrCostReservationSettled`（不追加第二次）。
8. **unknown**：`normalizeSettlementEntry`（`cost.go:679-717`）清空 amount/calls/tokens；unknown 结束 outstanding 资格（`RequireOutstandingReservation` → `ErrCostReservationSettled`）但 `UnknownHoldReservations` 与共享上限仍计（`cost.go:741-753`）——接线不改变任何语义，既有 `TestDurableUnknownKeepsOccupancyAfterReload` 即回归钉。

---

## 六、`cost report --ledger` 读取面兼容（E 项）

- 写入字节 = `evidence.EncodeCanonical`（RFC 8785，单行、无 BOM、UTF-8；`internal/evidence/canonical.go` 纯 stdlib 输出）。
- 读取 = `BuildCostReport` → `DecodeCostLedgerRecord` → `LoadCostLedger`（`cost.go:122-169`），对 canonical 字节天然兼容；`validateCostLedgerRecord` 重算 `ledgerHash` 与 summary（写入方 `Snapshot` 已重算，两者一致）。
- **字节形态唯一变化**：首次 durable 写回后，盘上文件从「操作员既有字节」变为 canonical 单行——若既有文件非 canonical 但可严格解码（无 BOM），打开与读取不受影响；首次 Settle 后即归一。
- `--ledger`/`--run-dir` 路径解析（`cost.go:106-120`）与 `trustedLedgerPath` 拒绝语义零改动 ⇒ **`cost report --ledger` 不回归（硬要求）**，`--run-dir` 默认路径不变、继续读同一文件。
- 无锁读：rename 原子 ⇒ 读者只见旧/新完整快照，无撕裂。

---

## 七、c6slot 证据条目判定（F 项）

**不新增**。依据：C6 记录类闭集 5 类（CONTRACTS「发布耐久等级与升级条件」段：`request-completion`/`launch-intent`/`launch-identity`/`terminal-intent`/`terminal-closure`），c6slot 生产证据 3 条 = `request-completion`/`launch-intent`/`terminal-intent`（`agent_runner_replay_store_c6_evidence.go:77`）。成本账本结算是 CONTRACTS:263「store-local 二文件协议」的第二文件，**不属 replay 发布记录类**、不参与 publish durability 等级判定、不改任何槽文件路径/字节/可见性 ⇒ 现状 3 条不变。

---

## 八、可机械核验的验收断言清单（H 项）

1. **结算落盘**：结算成功后读 `<runDir>/cost-ledger.json` → `DecodeCostLedgerRecord` 含 `kind=settlement` 且 `idempotencyKey=settle-<hex20>` 条目。
2. **sequence 连续**：`entries[i].Sequence == i+1` 全序无洞。
3. **重开验证**：`OpenDurableCostLedgerAt` 重开 + `LoadCostLedger` 通过，身份七字段一致。
4. **幂等重放**：同 intent 二次 `PublishTerminal`（converge）→ 盘上 settlement 计数不变、`Appended=false` 且 ack 有效（`RequireEntry` 通过）。
5. **`cost report --ledger` 不回归**：`cost report --ledger <path>` 与 `--run-dir` 默认路径输出 settledAmountMicros 等正确；既有 `p83_fixround6_tester_test.go` 全绿。
6. **unknown 语义不变**：unknown 结算后 `OutstandingReservations()==0`、`UnknownHoldReservations()==1`、共享上限仍计。
7. **SELFTEST 849/849 不变**。
8. **零改动 SHA256 基线**：schemas（38 文件）/ fixtures（testdata/contracts 17 文件）/ 门表镜像（CN `078641…e20a4fc` / EN `6cf72dc…4339c8a`）/ CONTRACTS 镜像（CN `31d7b5…a0ec23d` / EN `d5f3a6…4088d`）/ 准则 v1.100 镜像（CN `bb13a7…9caf8` / EN `61a73a…48e556`）/ `tools/gates/**` 101 文件清单——与 `00-step0/baseline-summary.md` 逐项核对。
9. **构建门禁全绿**：`gofmt -l` 空；`go build ./...`；`go vet ./...`；`GOOS=linux go vet ./internal/console ./internal/adapters ./internal/tickets`；`go test ./...`；`go vet -tags c6slot ./internal/console ./internal/adapters`；`npm --prefix tools/contracts test` fixtureCount=157 全 pass。
10. **G4b** `unknown=[]`；`git diff --cached --check` 无告警。

---

## 九、波及面与文档同步清单（G 项 + 停点 1 c）

| 路径 | 判定 | 理由 |
|---|---|---|
| `internal/tickets/**` | **改（+2 新文件）** | 见 §4.1；冻结件 6 文件零改动（**同包新增是否越冻结件边界 = 停点 1 呈列项**） |
| `internal/adapters/agent_runner_terminal_publisher.go` | 改 | 字段 + ctx + 分支（约 30 行） |
| `internal/adapters/*_test.go` | 新增钉 | 新测试追加，既有 51 个 publisher 测试零改动 |
| `internal/console/runtime_agent.go` | 改 | options 字段 + publisher 透传（约 5 行） |
| `internal/console/cli.go` | 改 | 打开 sink + defer Close + 赋值（约 12 行） |
| `internal/console/cost.go` / `trusted_ledger.go` | 不改 | 读取面与路径纪律不动 |
| `schemas/`（38） | **不改** | settlement 类型已齐备（预判零，SHA256 核对） |
| `testdata/contracts/`（17） | 不改 | 无 wire 变更 |
| `CONTRACTS{,_EN}.md` | **不改（预判）** | :263 已定义「随后向成本账本 Settle」，无内存限定；账本仍为强制者。若 ② 复查发现须修订 ⇒ 停报转治理片 |
| `DELIVERY_DIRECTIVE{,_EN}.md`（v1.100） | 不改 | 零准则语义 |
| `INSTALLATION{,_EN}.md` / `SECURITY{,_EN}.md` | 不改 | grep 无 cost-ledger 引用 |
| `OPERATIONS{,_EN}.md` | **不改（预判）** | `:23` 的 `cost report --ledger` 示例不受影响；② 执行时复查确认 |
| `ARCHITECTURE{,_EN}.md` | **不改（预判）** | §4.1/§4.2 已准确；如需一句「生产接线」属加法，默认不加、停点 1 可裁 |
| `tools/gates/**`（101） | 不改 | 判据本体 SHA256 基线 |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | 改（常规） | P145 段已登记（`:3768`），闭环回填 |
| `docs/DEV_PLAN{,_EN}.md` | 改（常规） | P1.9 P145 条目已追加，闭环回填 |
| `docs/ADR_REGISTER{,_EN}.md` | 改（常规） | **ADR-071 预登记位**（本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064/066/067/068/069/070 先例，停点 1 裁定后登记） |
| `docs/validation/p145-…{,_EN}.md` + 证据包 | 新增（常规） | 报告对 + `docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/` |

**越界项呈列**（不获裁定则停报）：① tickets 同包新增文件是否触碰「冻结件」边界（推荐：不算，文件级零改动）；② OPERATIONS/ARCHITECTURE/CONTRACTS 的「预判零改动」若 ② 复查发现连带，按停点 1 之前停报呈列。

---

## 十、测试矩阵（I 项）

**新增（`durable_cost_ledger_path_test.go`，tickets 包）**：
- T1 打开既有盘上账本 → Settle → 落盘（canonical、无 BOM、可 Decode）。
- T2 缺失 fail-closed：无账本无 marker ⇒ 报错、不创建、不写 `.init`；有 marker 无账本 ⇒ 报错（不重发额度）。
- T3 身份漂移拒绝（record 身份 ≠ 盘上）。
- T4 同键重放幂等（`Appended=false`、ack 有效、entryHash 同、盘上 1 条）。
- T5 同键异载荷 → `ErrCostSettlementConflict`；同 reservation 异键 → `ErrCostReservationSettled`。
- T6 unknown 结算 → 重开重放 → outstanding=0 / unknownHold=1 / cap 仍计。
- T7 故障注入三态：StageWrite（未提交）、StageRename+篡改（`ErrDurableOutcomeUnknown`）、StageDirBarrier（可见未确认）；均无效 ack、不删可见快照。
- T8 双进程并发 Settle 同账本（复用 helper 形态）恰一赢家。
- T9 锁文件/init marker 跨提交稳定（不随 rename 替换）。

**新增（adapters 包，publisher sink 接线）**：
- P1 sink happy path：settle 后盘上含 settlement、C/closure 发布、Evidence 3 条。
- P2 sink 未提交失败（StageWrite）→ 无 C 无 closure、错误链含 `ErrAgentRunnerTerminalSettlementBlocked`。
- P3 可见未确认（StageDirBarrier）→ 无 C 无 closure；随后 converge 重放同键重新确认并补齐 C/closure。
- P4 converge 同键幂等：盘上 settlement 仍 1 条。
- P5 `ack.RequireEntry` 失败路径（构造 entryHash 不匹配）→ 拒绝且无 C。
- P6 sink=nil 兼容路径（既有 51 测试即钉，不改）。

**既有测试**：零改钉——`durable_cost_ledger_test.go` 13 个、publisher 51 个、`p83_f2`/`p83_fixround6`、npm contracts 157。

---

## 十一、风险与停点 1 五项候选（含 ⑦ 复核、盲审复核）

**风险清单**：① 冻结件边界解释（§九呈列项）；② 路径别名纪律从「派生唯一」变「调用方唯一」（唯一调用方 = console，实测可控）；③ Windows 目录屏障 unproven 口径下「可见未确认」分支可达性差异（照录 P39 待裁定，不改变）；④ 陈旧注释（§2.2）不改动。

**⑦ 锁定复核**：本消息预设 = M 档行字面 1+4，实际取 **1 终审 + 2 复审（第 2 次复审收窄输入：只给修复 diff + 前轮发现 + 机械读数）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（同环排期）**。判定：低于 M 档行字面 ⇒ 属「规则语义变更、超出/低于 §2.2 字面标准、系用户 2026-12-28 直接裁定」，**须按 OB-37 元规则独立登记**（四要素 + 「不得作为先例」），报告如实标注「本片 ⑦ 实读低于 §7.5 M 档行字面 1+4、系用户 2026-12-28 裁定、不得作先例」；用户可同轮另裁 1+4。风险：若第 2 次复审后仍余 Medium+ 需第 3/4 次收窄读 ⇒ 升额须再裁（§7.5 表后句）。

**盲审 §7.7 复核**：**认同步骤 0 判定 = 不抽**。三触发词（所有权/停机/身份）不成立（结算回写不触所有权转移、不停机、不涉身份语义）；按比例窗口以 §12.4 ⑬ 为权威：P135–P143 均属必抽类（不计入分子），P144 = 第 1 个非必抽、P145 = 第 2 个非必抽（2 < 4）⇒ 不抽。**张力呈报撤回（用户 2026-12-28 裁定第 6 点）**：附录 C.0「盲审不抽」记录属 ≤P128 切片；P144 的 C.0bl 审查行系「按该片 ⑩ 回执与报告为准」（`DELIVERY_DIRECTIVE.md:2798`）；与 §12.4 ⑬（`:1349`）无冲突。判定维持不抽、已无张力风险。

**停点 1 五项候选**：
- **a 方案书**：本文件。推荐 = 候选 A + §四接线 + 零冻结件改动；风险 = §十一①。
- **b 双语计划**：报告对 `docs/validation/p145-s2-cost-ledger-persistence{,_EN}.md`（§12 回填槽）；G3(a.1) 双语对称、G4b `unknown=[]`、G6-4 规避、numstat 对称；台账 P145 段双语；⑧ = `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)`。
- **c 波及面与文档同步**：§九清单 + ADR-071 预登记位（停点 1 裁定后按 §11.2 回写）。
- **d 环境**：Windows 本机；不开 Ubuntu VM、不开网络代理；探针 0；`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿（含 Race）补真实测试。
- **e 轮次**：② `prfrail-implementer`（`DeepSeek V4.1 Flash (deepseek)`）**必派**（实现类生产代码）；③ `prfrail-tester`（`DeepSeek V4.1 Flash (deepseek)`）**必派 ≥1**（G7-g 可机检）；⑤ `DeepSeek V4 Pro` 1+1；⑥ `MAI Code 2 Flash (copilot)` ≤3 必做；⑦ 见上（1 终审 + 2 复审 + Neon 交叉 1）；GLM ×3（`deep-reasoner` · `GLM-5.3-Flash (glm)`，机械核对/双语镜像/派单草案）；**升级条款（以用户停点 1 裁定与起跑消息原文为准）**：仅当 ⑦ 复审额度用尽且残余缺陷敞口较大且停点裁定需派 ② 时，② 整改角色可由 Flash 临时升级为 `DeepSeek V4 Pro (deepseek)`（下不为例、须 ADR-071 登记、不得作先例）；原「② 首轮若因方案书自身缺陷被打回即可升级」转述句已作废（⑦ r1 M-3），不构成派单依据；**盲审**：不抽（§7.7，见上）。

---

## 十二、附：证据锚点清单（磁盘实测，行号仅定位）

`cli.go:458-462,749-766,783,793` · `runtime_agent.go:104-120,293-302,1782-1789,1847-1876,2259-2275` · `cost.go:13,106-120,122-169` · `trusted_ledger.go:27-52` · `agent_runner_terminal_publisher.go:47-57,191,214,222,229,291,326,350-372,441` · `agent_runner_admission.go:29-37,124-130,149,236-247` · `agent_runner_replay_dispatcher.go:81-86,232-238,289` · `agent_runner_launch_reconfirmer.go:29,53` · `agent_runner_run.go:426-439` · `durable_cost_ledger.go:16-29,36-45,47-66,103-131,136-167,190-287,313-363,365-462,466-507,510-587,589-632,654-661` · `durable_cost_lock_windows.go:92-96` / `_unix.go:65` · `durable_cost_fault.go:14-21` · `cost.go:41-48,245-296,426-447,478-559,586-674,679-717,741-753,1081` · `schemas/cost-ledger.schema.json`（settlement oneOf） · P39 review §1-§5 · `p39-durable-budget.md:1-80` · `p40-lock-reaper.md:14-17` · `p135-s2-real-dispatch-pilot.md:105,145` · precheck-r1 §3 · `CONTRACTS.md:212,263,405,408` · `ARCHITECTURE.md:94-102` · `DELIVERY_DIRECTIVE.md:855-910,1403-1445`（§12.4 ⑬ 判定行） · `REMAINING_SLICES.md:3768` · `baseline-summary.md` 全表。

## 十三、开放问题

1. tickets 同包新增文件是否触碰「冻结件」边界（停点 1 a 裁定，默认不触碰）。
2. 「账本缺失 fail-closed、不提供首开」是否满足操作员预期，或需另片提供「run 首开账本」能力（本片建议不做、维持现状语义）。
3. `cost report` 无锁读的既有口径是否需要在 OPERATIONS 加一句「读取为快照级一致性」——默认不加。
4. 已消解（停点 1 裁定第 6 点）：附录 C.0 与 §12.4 ⑬ 无冲突，无需治理片统一表述；本修正由 ① 第 2 读完成并在回执如实登记。
