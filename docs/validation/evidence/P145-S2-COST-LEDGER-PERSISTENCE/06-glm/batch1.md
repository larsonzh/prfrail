`GLM-BATCH1: PASS`

## 核验范围与结论

对照代码、冻结件、schema、测试与证据包逐项核验，**未发现需闭环的缺陷（0 findings）**；仅 4 条 Info 级观察（见下）。

## 核对项摘要

**1. 结算路径语义（报告 §3.1）— 全部相符**
- `settleTerminalIntent`（`agent_runner_terminal_publisher.go`）：`RecordTerminalIntent` 之后、`RecordCompletion`/`RecordTerminalClosure` 之前；sink 非 nil 走 `Settle(ctx, input)` → `ack.RequireEntry(outcome.EntryHash)` 门；nil 保留内存分支。逐字核实。
- "durable sink 非 nil 时是唯一结算路径"：P1 断言 `admission.CostLedger.RequireOutstandingReservation` 仍成功（内存账本未被双写），结构上 sink 分支不触内存账本。
- 幂等键：`SettlementEntryID == SettlementIdempotencyKey` = `stableTerminalSettlementKey(requestId, completionRecordHash)` → `settle-` + 20 hex（`agent_runner_terminal_record.go:302`）；P1 断言盘上 `EntryID == IdempotencyKey`。
- 冲突/重复语义与冻结 `cost.go applySettlement` 一致：同键同载荷幂等重放（T4）、同键异载荷 `ErrCostSettlementConflict`（`sameSettlementPayload` 含 `IdempotencyKey` 比对）、同 reservation 异键 `ErrCostReservationSettled`（T5）。
- 错误矩阵：未提交/可见未确认/结果未知（T7 三态注入均拒绝 ack、不动可见快照、字节不变 P2）+ 零值 `DurableAck` 拒收（P5）；全部阻断 C 与 closure（P2/P3 断言无 C 无 closure、可见快照保留）。

**2. schema/fixtures 零改动 + 类型复用 — 属实**
- `git diff HEAD`/`status` 对 `schemas/`、`internal/console/cost.go`、`trusted_ledger.go`、P39/P40 冻结 6+2 件全空；`hash-baseline-check.txt`：schemas 38 / testdata 17 / tools/gates 101 全 MATCH、`OVERALL_BASELINE_MATCH=true`、保护面 porcelain/diff 空。
- 写入字节走冻结 `commitLocked` → `evidence.EncodeCanonical`（canonical JSON）；读取面零 diff；无新增协议字段/类型（新增 9 个 Go 文件均为路径/句柄加固与测试，`CostLedgerRecord`/entries 类型未动）。

**3. sequence/reload/未结预留/unknown 保留 — 相符且无超claim**
- T1 开既有账本+结算、T4 同键跨调用幂等、T6 unknown 过 reopen 重放复命中原条目 + `OutstandingReservations()=0` + `UnknownHoldReservations()=1` + shared cap 仍被占用 + `RequireOutstandingReservation`→`ErrCostReservationSettled`；P1（结算后 outstanding=0）、P2（未提交后 outstanding=1）。
- ⑤ I-4（publisher 层冲突路径无直接测试）与 ③ F-2/⑦ L-1（publisher 不匹配 ack 分支在冻结合同下结构性不可达）为诚实披露，代码核实属实（err==nil 时 ack.entryHash 恒等于 outcome.EntryHash）。

**4. §3/§5/§9 数字 vs 日志 — 一致**
- `test-p145-verbose.txt`：PASS 41 / SKIP 4 / FAIL 0（含缩进子测试计数）；4 个 SKIP 名单与披露逐字一致（helper 子进程 1 + symlink 3）；Windows 8.3 两用例与 console 2 条接线用例均实跑 PASS；verbose 含 tickets/adapters/console 三包。
- `test-all.txt`：15 个 `ok`、0 FAIL；时长 adapters 328.788s / console 35.442s / tickets 11.525s 与 §9 逐字一致。
- `contracts.txt`：tests 4 / pass 4 / fail 0 ✓；`encoding.txt` 尾行 `scanned=71 violations=0` ✓；`gofmt.txt` 仅 2 个 P135 范围外文件、`gofmt-slice.txt` 空 ✓；numstat 4 件代码（35/14、397/0、15/3、9/4）与 3 对文档（+1/-0 ×2、+29/-0）逐字吻合；回执 21 件（含 D-1 重建 6 件）✓；证据树 73 = 50+21+2，MANIFEST 与 SHA256SUMS 条目集 50/50 全对齐。

**5. c6slot 3 条不变 — 属实**
- `agent_runner_replay_store_c6_evidence.go` `init()` 恰好 3 条（request-completion / launch-intent / terminal-intent），证据束指向 P134/P139。

**附加：双语与转录一致性**
- CN/EN 各 395 行、29 个标题对齐、关键数字短语逐一相同、artifacts 围栏 94 行两侧一致；CN/EN `sixstage` 围栏与归档 `06-independent-scan-r3.md`（`## Section A` 至末行）LF 归一后逐字节一致。

## Info 观察（不需闭环，⑧b/⑨ 留意）

| ID | 位置 | 说明 |
|---|---|---|
| I-1 | §9 契约测试行 / `contracts.txt` | "fixtureCount 157" 未打印于 `contracts.txt`；该断言位于 `tools/contracts/contracts.test.js`（P120 注释 146+4+7=157），随 tests 4/4 通过隐式成立。数字正确、证据指向宽松。 |
| I-2 | `SHA256SUMS.txt` | 恰有 1 条陈旧哈希：`04-reviews/06-independent-scan-r3.md`（fix8 快照后按 G7-f 归一了大小写）。与“阶段快照、⑧b 重算”声明一致且围栏/归档件一致已验证；⑧b 重算须覆盖该条。 |
| I-3 | §3.1 "Root = runDir" | 实现为 `root = filepath.Dir(canonicalPath)`（EvalSymlinks 解析后的 runDir 别名归一）；语义等价，代码注释已披露，非缺陷。 |
| I-4 | publisher `ack.RequireEntry` 门 | 冻结 `Settle` 契约下 err==nil 时 ack 与 outcome 必然同名，不匹配分支结构性不可达——报告已按 ③ F-2/⑦ L-1 如实登记为“记录在案、不扩接口”，保持纵深防御，无需处置。 |
