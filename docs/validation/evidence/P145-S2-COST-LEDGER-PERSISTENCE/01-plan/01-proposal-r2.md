# P145 停点整改后复核书（① 架构师 · 第 2 读 · 1+1 额度内）

`S2-COST-LEDGER-PERSISTENCE` · 磁盘成本账本持久化接线 · 2026-12-28 · 本读 = 停点 1 裁定（`02-stop1/02-stop1-ruling.md`）后整改复核 · 只读分析，未改任何仓库文件。

---

## 一、结论

`RE-REVIEW: PASS`（0 项 Medium+ 发现；无 FINDINGS）。

停点 1 裁定 a–e 全采 + 六项锁定已在 r1 方案书框架内全部可落地；唯一需要整改的是用户裁定第 6 点明示的 **§2.4 第 2 点盲审口径误读**（连带 §十一 盲审复核段风险标注与 §十三 开放问题 4），以及一处磁盘锚点笔误（§五清单）。其余内容**无需调整**（逐项对照见 §三）。

---

## 二、§2.4 第 2 点误读修正（裁定第 6 点 · 本读核心交付）

### 2.1 原误读段落定位（`01-plan/01-proposal-r1.md` §2.4）

> 2. §12.4 ⑬ 判定行（2026-12-27）称「P135–P143 均属必抽类」，而附录 C.0 各片「审查」行写作「盲审不抽」——**以 §12.4 ⑬ 为权威**（后者是各片按比例抽位的简写口径）。该张力不影响本片判定，但如实呈报（见 §十一）。

问题：把附录 C.0 各片「审查」行与 §12.4 ⑬ 读作「表面张力」，而磁盘事实是两者的管辖时域不同、无冲突。

### 2.2 磁盘核验（`docs/DELIVERY_DIRECTIVE.md` v1.100，行号锚点实测）

1. **§12.4 按比例抽查记录块 ⑬ P144 判定行 = `:1349`**，原文要点：「⑬ P144 判定（2026-12-27）：不抽——必抽三触发词（所有权 / 停机 / 身份）不成立；按比例窗口按 P131–P134 补登注记 ④『后续窗口自 P135 起按 §7.7 正常推进』：P135–P143 均属必抽类（不计入按比例分子），P144 为窗口内第 1 个非必抽正式切片（1 < 4）⇒ 不抽。」→ ⑬ 的管辖对象是 **P135 起的窗口**，是 P135 起唯一权威。
2. **C.0bl（P144）审查行 = `:2798`**，逐字为：「`| 审查 | 按该片 ⑩ 回执与报告为准；本块不复述审查读数与模型名单 |`」→ **不是**「盲审不抽」。C.0bk（P130）审查行同为该措辞（`:2782`）。
3. **附录 C.0 系列「盲审不抽」审查行共 8 处 = `:2624 / 2639 / 2654 / 2669 / 2683 / 2697 / 2739`**，全部位于 ≤P128 切片的台账块（最晚一处 `:2739` = C.0bi P128，v1.97；`:2739` 逐字含「盲审不抽；读数以该片报告为准」）→ 属 ≤P128 口径，**不约束 P135 起的窗口**。
4. **§7.7 原文 = `:902-910`**（必抽盲审 `:906`；按比例抽查「每 4 片抽 1 片」`:907`；窗口计数锚点与登记位置 `:909`）。

结论：附录 C.0「盲审不抽」（≤P128 口径）与 §12.4 ⑬（P135 起权威）管辖时域不重叠 ⇒ **无冲突、无张力**；原「张力呈报」撤回。本片盲审判定 = **不抽**（P145 为窗口内第 2 个非必抽，2 < 4）。

### 2.3 修正后表述（r2 落盘时逐字替换 §2.4 第 2 点）

> 2. 盲审口径（停点 1 裁定第 6 点后修正，原「张力呈报」撤回）：附录 C.0 各片「审查」行的「盲审不抽」记录均属 ≤P128 切片台账块（`DELIVERY_DIRECTIVE.md:2624/2639/2654/2669/2683/2697/2739`，最晚 = C.0bi P128，v1.97）；P144 的 C.0bl 审查行为「按该片 ⑩ 回执与报告为准；本块不复述审查读数与模型名单」（`DELIVERY_DIRECTIVE.md:2798`），非「盲审不抽」；§12.4 按比例抽查记录块 ⑬ P144 判定行（`DELIVERY_DIRECTIVE.md:1349`）为 P135 起唯一权威。两者管辖时域不同、无冲突。本片盲审判定 = 不抽（第 2 个非必抽，2 < 4）。

### 2.4 连带修正（r2 落盘时同步替换，均为裁定 6 的直接推论）

- **§十一「盲审 §7.7 复核」段**：删除末句风险标注「附录 C.0 各片『审查』行『盲审不抽』与 ⑬……存在表面张力——若用户裁定前者为各片真实口径……判定反转；建议以 §12.4 ⑬ 为唯一权威」，替换为：「**张力呈报撤回（用户 2026-12-28 裁定第 6 点）**：附录 C.0『盲审不抽』记录属 ≤P128 切片；P144 的 C.0bl 审查行系『按该片 ⑩ 回执与报告为准』（`DELIVERY_DIRECTIVE.md:2798`）；与 §12.4 ⑬（`:1349`）无冲突。判定维持不抽、已无张力风险。」
- **§十三 开放问题 4**：由「是否需未来治理片统一表述（本片不追改、仅登记）」改为「已消解（停点 1 裁定第 6 点）：两者无冲突，无需治理片统一表述；本修正由 ① 第 2 读完成并在回执如实登记」。
- **回执登记（主控执行）**：OB-161 回执件 + 最终报告「异常登记」区记录：① 第 2 读修正了 r1 §2.4 第 2 点盲审口径误读（张力呈报撤回）；修正依据 = 用户 2026-12-28 裁定第 6 点；修正面 = §2.4 第 2 点 + §十一盲审段 + §十三第 4 条。

---

## 三、裁定落地确认（逐项对照；未列明处一律无需调整）

| 裁定项 | r1 对应位置 | 判定 |
|---|---|---|
| a 候选 A 全采 + 冻结件零改动硬边界 + ② 越界停报条件 | §三（候选 A 推荐）、§四、§九「越界项呈列」 | **无需调整**；唯二处机械锚点修正见 §五（`costLedgerConfigFromRecord` 函数名不存在、`cli.go:783→788`） |
| b 双语镜像 + numstat + G3(a.1) + 六形状 + G6-4/G4b 规避 | §十一候选 b | 无需调整 |
| c 波及面按 §九 + ADR-071 本裁定后登记 | §九 + 候选 c | 无需调整 |
| d Windows 本机 / 不开 VM 代理 / 探针 0 / GOOS=linux 对向 + CI Race | §十一候选 d + §八.9 | 无需调整 |
| e ⑦ 维持预设（1 终审 + 2 复审收窄 + Neon 交叉 1）+ ② 升级条款以用户裁定与起跑消息原文为准 | §十一「⑦ 锁定复核」+ 候选 e；起跑消息原文（`00-briefing.md` 二节）与裁定 `02-stop1-ruling.md` 第 5 条一致；r1 原「方案书自身缺陷即升级」转述句已作废（⑦ r1 M-3）、不作为派单依据 | 无需调整（仅更正转述）；低于 M 档 1+4 字面照标、ADR-071 登记（OB-37 元规则） |
| P39 §4 待裁定项照录不改判、② 激活即停报 | §五.5（照录）+ §九越界项 | 无需调整 |
| 盲审不抽 + 张力撤回 | §2.4 第 2 点、§十一、§十三.4 | **已修正**（§二） |

---

## 四、方案书 → ② 实现交接清单（可直接作 ② 任务包输入）

### 4.1 文件级清单（最终裁定后）

| 文件 | 动作 | 磁盘锚点（实测） |
|---|---|---|
| `internal/tickets/durable_cost_ledger_path.go` | **新增**（~60 行，无 build tag） | 同包新文件；复用 `durable_cost_ledger.go:80-101`（结构）、`:103-131`（Open 范式）、`:358-407`（bootstrap exists 分支）、`:480-495`（verifyIdentityLocked） |
| `internal/tickets/durable_cost_ledger_path_test.go` | **新增**（T1–T9） | 见 §4.4 |
| `internal/adapters/agent_runner_terminal_publisher.go` | 改 | 结构体 `:44-55`（新字段加在 `CostLedger` `:46` 后）；`settleTerminalIntent` 定义 `:350`、调用点 `:214/:291/:326`；`convergeTerminal` 定义 `:241`（签名加 ctx）、调用点 `:117/:164/:207`；`stableTerminalSettlementKey` 调用 `:437` |
| `internal/adapters/agent_runner_terminal_publisher_test.go` | 只追加（P1–P6），既有 33 个 `Test*` 零改动 | 构造点 `:21/:640/:667`（全键控字面量） |
| `internal/console/runtime_agent.go` | 改 | `AgentRunnerAssemblyOptions` `:77`、`CostLedger` 字段 `:110`（新字段 `CostLedgerSink` 加其后）；publisher 构造 `:1870-1875`（首行 `:1871`）加透传 |
| `internal/console/cli.go` | 改 | `executeAgentRunnerRun` 定义 `:664`；账本加载段 `:754-766`（trustedLedgerPath `:754` → ReadFile `:758` → Decode `:762` → Load `:766`）后加 `OpenDurableCostLedgerAt` + `defer Close`；options 赋值 `CostLedger:` `:788`、`CostLedgerPath:` `:793`（r1 的 783 为笔误） |

### 4.2 关键不变量（② 必须逐条保持）

1. 冻结 6 文件**文件级零改动**：`durable_cost_ledger.go` / `durable_cost_lock_shared.go` / `durable_cost_lock_unix.go` / `durable_cost_lock_windows.go` / `durable_cost_fault.go` / `durable_cost_ledger_test.go`（`internal/tickets/` 目录实测清单）；连带 `durable_cost_lock_order_test.go`、`durable_cost_lock_reentry_test.go` 同样零改动。
2. nil sink ⇒ **逐字保留**既有内存 `publisher.CostLedger.Settle` 分支（`:350-373`）；sink 非 nil 时它是唯一结算路径（不双写）。
3. 三态映射固定：err 非 nil ⇒ 一律错误返回，`RecordCompletion`/`RecordTerminalClosure` 不执行、不回滚、不删快照；`durableOutcomeVisible`（`durable_cost_ledger.go:294-296`）返回的局部 outcome **不得使用**；`ack.RequireEntry`（`:65-76`）是 C/closure 之前的线性化门。
4. 幂等键不变：`stableTerminalSettlementKey`（`:654-661`，域 `proofrail:agent-runner-settlement-key:1\n`）→ 恢复重放同键同载荷 ⇒ 锁内重读幂等重新确认；同键异载荷 `ErrCostSettlementConflict`。
5. 账本缺失 **fail-closed**：`OpenDurableCostLedgerAt` 先 `os.Stat` 拒绝，不写 `.init`（`writeInitMarkerLocked` `:410-442` 永不触达）、不重发初始额度。
6. 读取面零改动：`defaultCostLedgerName = "cost-ledger.json"`（`internal/console/cost.go:13`）、`resolveCostLedgerPath`（`:106-120`）、`trustedLedgerPath`（`internal/console/trusted_ledger.go:31-52`）全部不动；写入字节 = `evidence.EncodeCanonical`（RFC 8785，无 BOM），`DecodeCostLedgerRecord`（`internal/tickets/cost.go:245`）天然兼容。

### 4.3 零改动基线（⑨ 机械核对口径）

- publisher 相关测试 = **51**，构成精确为：`agent_runner_terminal_publisher_test.go` 33 + `agent_runner_terminal_publisher_p141_c6slot_windows_test.go` 3 + `agent_runner_terminal_chain_test.go` 4 + `agent_runner_replay_store_terminals_test.go` 11（③ 核对按此口径，避免把「33」误判为 r1 的 51 漂移）。`AgentRunnerTerminalPublisher{` 构造面 8 处（5 个测试文件 7 处 + `runtime_agent.go:1871`）**全为键控字面量** ⇒ 加字段不破坏编译。
- `durable_cost_ledger_test.go` 13 个 `Test*` 零改动（陈旧注释 `:19-22`「compile failure is the expected RED state」仅登记不改）。
- SHA256 零改动基线（`00-step0/baseline-summary.md`）：schemas 38 / fixtures 17 / 门表 CN `078641…e20a4fc`、EN `6cf72dc…4339c8a` / CONTRACTS CN `31d7b5…a0ec23d`、EN `d5f3a6…4088d` / 准则 v1.100 CN `bb13a7…9caf8`、EN `61a73a…48e556` / `tools/gates/**` 101 文件。
- 构建面：`go vet -tags c6slot ./internal/console ./internal/adapters`（c6slot 证据 3 条 = `agent_runner_replay_store_c6_evidence.go` init，P134 request-completion + P139 launch-intent/terminal-intent）；npm contracts fixtureCount=157；SELFTEST 849/849。

### 4.4 新增测试矩阵（照采 r1 §十，无调整）

- tickets 包（`durable_cost_ledger_path_test.go`）：T1 打开既有账本→Settle→落盘 canonical 可 Decode；T2 缺失 fail-closed（无账本无 marker；有 marker 无账本）；T3 身份漂移拒绝；T4 同键重放幂等（Appended=false、entryHash 同、盘上 1 条）；T5 同键异载荷冲突 / 同 reservation 异键冲突；T6 unknown→重开重放→outstanding=0 / unknownHold=1 / 共享上限仍计；T7 故障注入三态（StageWrite/StageRename+篡改/StageDirBarrier，Stage* 常量 = `durable_cost_fault.go:10-17`）；T8 双进程并发恰一赢家；T9 锁文件/init marker 跨提交稳定。
- adapters 包（追加到 `agent_runner_terminal_publisher_test.go`）：P1 sink happy path（C/closure 发布、Evidence 3 条）；P2 未提交失败→无 C 无 closure、错误链含 `ErrAgentRunnerTerminalSettlementBlocked`；P3 可见未确认→converge 同键重放补齐；P4 converge 幂等盘上仍 1 条；P5 `ack.RequireEntry` 失败→拒绝；P6 sink=nil 兼容（既有 51 测试即钉）。

### 4.5 实现易错点/墙（② 开工前必读）

1. **`costLedgerConfigFromRecord` 不存在**（grep 全 `internal/**` 零命中）——r1 §4.1 引用了不存在的函数名。正确构造 = 仿照磁盘既有范式 `replayCostLedger`（`internal/tickets/cost.go:981-1000`）：`createdAt, err := time.Parse(timestampLayout, record.Ledger.CreatedAt)` → 七字段 `CostLedgerConfig{...}`（`cost.go:135-143`，`CreatedAt` 为 `time.Time`）→ `validateCostLedgerConfig`（`cost.go:837-860`）。`timestampLayout = "2006-01-02T15:04:05.000Z"`（`internal/tickets/ledger.go:14`）。
2. **未导出字段访问**：`DurableCostLedger{root, path, lockPath, identity, initial, commitFault, confirmed, confirmedModel, closed}`（`durable_cost_ledger.go:80-101`）仅同包新文件可直构；**`mu` 绝不手动加锁**，一切走 `run`/`runRead`（`:311-319`）。
3. **bootstrap exists 分支**（`:358-378`）在 `ledger.run(ctx, ledger.bootstrap)` 内执行（同 `OpenDurableCostLedger` `:129`）；`OpenDurableCostLedgerAt` 必须先做 ctx 检查与 `os.Stat` 拒绝，且**不得调用** `os.MkdirAll`/`writeInitMarkerLocked`。
4. **`verifyIdentityLocked` 的 CreatedAt 比对**（`:480-495`，`:491` 用 `identity.CreatedAt.UTC().Format(timestampLayout)`）：identity 构造时 CreatedAt 必须 Parse 成功，否则打开即被身份门拒。
5. **publisher 前置校验**：`PublishTerminal` 开头 `CostLedger == nil` 拒绝（`:66-68`）保持不动；sink 路径不得绕过它。`beforeSettle`/`afterSettle` 探针（`:51-54`）在 sink 路径同样经过（`settleTerminalIntent` 首行）。
6. **`convergeTerminal` 签名加 ctx**：三处调用 `:117/:164/:207` 均在 `PublishTerminal` 内、ctx 现成；不得把 converge 的 ctx 置 nil（`runWithLock` 对 nil ctx 容忍但 `Settle` 前置 ctx.Err 检查会失效语义——统一传 `PublishTerminal` 的 ctx）。
7. **Windows 目录屏障**：`syncDurableDir` no-op（`durable_cost_lock_windows.go:94-97`）⇒ 真实「目录屏障/目录关闭失败」分支不可达；但 `StageDirBarrier`/`StageDirClose` 注入（`injectFault` 在 `syncDurableDir` 之前，`:515-582`）仍可驱动 `ErrDurableVisibleUnconfirmed` ⇒ T7/P3 在 Windows 上可测。照录 P39 §4 待裁定口径，不改判。
8. **别名纪律**：`durableLedgerFileName`（`:138-167`）恒派生 `cost-<scope>-<hex>.json`、**永不等于** `cost-ledger.json` ⇒ 候选 A 把「派生唯一」改为「调用方唯一」；唯一生产调用方 = console（path 恒由 `trustedLedgerPath` 派生，`cli.go:754`），新文件注释必须写明「写入者必须用同一 path 字符串打开」。
9. **多任务串行共享 sink**：多 task 共享同一 `DurableCostLedger` 实例（进程内 mu + `durableLockOrder` 锁序守卫 `:321-352`，同 goroutine 非递增重入拒绝）；跨进程由 LockFileEx 共享锁序列化——② 不得为多 task 各开一个 sink。
10. **`Close` 语义**（`:179-188`）：只置 `closed`，不删锁文件/快照；cli 层 `defer costLedgerSink.Close()` 即可，不得在 defer 里删盘上账本或 `.lock`。
11. **读取面兼容**：首次 Settle 后盘上字节由「操作员既有字节」变 canonical 单行——`BuildCostReport`→`DecodeCostLedgerRecord`→`LoadCostLedger`（`internal/tickets/cost.go:329`）对 canonical 字节兼容；`cost report --ledger`/`--run-dir` 不回归为硬要求（`OPERATIONS.md:23/43/141` 示例不回归）。
12. **多构建面**：新文件无 build tag ⇒ 同时进入 windows 本机、`GOOS=linux go vet` 对向、`-tags c6slot` 三面；`cmd/prfrail/main.go:12-13` 与 `cmd/prfrail-release/main.go:14` 均无 tag、不受影响（release 工具不触账本）。console→tickets 已有 import（无环）。

---

## 五、r1 锚点漂移修正清单（r2 落盘时机械替换，语义不变）

| r1 原文 | 磁盘实测 |
|---|---|
| `cli.go:783`（`CostLedger:`） | `cli.go:788`（`:793` `CostLedgerPath:` 正确） |
| `runtime_agent.go:1872-1876` publisher 构造 | `:1870-1875`（首行 `:1871`） |
| `runtime_agent.go:2259-2275` loadCostLedgerSnapshot | 函数体 `:2266-2276`（注释起 `:2259`） |
| `durable_cost_ledger.go:365-462` bootstrap | `:358-407`（`writeInitMarkerLocked` `:410-442`、`loadLocked` `:444-463` 独立） |
| `durable_cost_ledger.go:466-507` loadLocked | `:444-463` |
| `durable_cost_ledger.go:510-587` commitLocked | `:515-582` |
| `durable_cost_ledger.go:589-632` classify | `:617-631` |
| `durable_cost_lock_windows.go:92-96` | `:94-97`（函数体） |
| 陈旧注释 `:19-21` | `:19-22`（`durable_cost_ledger_test.go`） |
| §4.1 `costLedgerConfigFromRecord(record.Ledger)` | 无此函数（见 §4.5-1，改用 `replayCostLedger` 同款构造，`tickets/cost.go:981-1000`） |

---

## 六、复核结论行

`RE-REVIEW: PASS` — 0 项 Medium+ 发现。§2.4 第 2 点误读已按裁定第 6 点修正（§二给出逐字替换文本）；§十一/§十三连带两处同步整改；其余内容在 a–e 全采 + 六项锁定下无需调整；② 交接清单（§四）与锚点修正清单（§五）可直接作为 ② 任务包输入。本读为 1+1 额度内第 2 读，不再开新读。
