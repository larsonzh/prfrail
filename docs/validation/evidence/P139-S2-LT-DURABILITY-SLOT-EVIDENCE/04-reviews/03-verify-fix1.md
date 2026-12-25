**③ tester — P139 fix1 完成报告（仅修改允许文件）**

- 变更文件：`internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go`（未触碰 `sessbridge`、文档/证据/账本/ADR/生产代码；未执行 git add/commit/push；文件为 `??` 未暂存状态；无 BOM、无 CR）
- 变更内容：
  - 新增辅助函数（41-158 行）：`c6LTProvenReopenedStore`（独立 store 重开校验 + 仅内存抬升 L/T 接缝）、`c6LTReadCommittedSlot`（解析 `PRSLOT1\0` 头与提交载荷）、`c6LTLedgerCounts`、`c6LTTreeSnapshot` / `c6LTSnapshotEqual`（全量文件哈希快照）。
  - `TestC6LTActiveSamePayloadCollisionRing`（160 行）：改为共享根上每 worker 独立 store 实例、barrier 并发，断言 1 winner / 其余收敛，槽载荷与字节稳定。
  - `TestC6LTActiveDivergentPayloadCollisionRing`（296 行）：同样改为独立 store 实例并发，断言唯一赢家、败者冲突/收敛错误、槽载荷等于赢家候选且稳定。
  - `TestC6LTActiveTerminalPublisherEndToEnd`（447 行）：改为真实 `AgentRunnerTerminalPublisher.PublishTerminal` 端到端（`compositeAdmissionFixture` → `RecordRequest` → intent → settle → C → closure）；断言 T/C 槽为提交态 slot、closure 为普通 JSONL、`CostLedger` 恰 1 条 settlement 且 reservation 已结算；重开根后断言 L/T durability 仍为 `PublishDurabilityUnproven`，并用新 publisher 同 outcome 重放断言 `Replayed=true`、无新文件/无字节变化/无新账本条目。
- 命令与读数：
  - `gofmt -l internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go` → 空输出
  - `go test -count=1 -tags "c6slot" -run '^TestC6LTActive' ./internal/adapters` → `ok github.com/larsonzh/prfrail/internal/adapters 3.278s`
  - `go test -count=2 -tags "c6slot" -run '^TestC6LTActive' ./internal/adapters` → `ok github.com/larsonzh/prfrail/internal/adapters 5.772s`
  - 同上 `-v`（单次）→ 三项测试及 L/T 子测试全部 PASS（Same 0.19s；Divergent 0.36s；TerminalPublisher 0.10s）
  - `go test -count=1 -tags "c6slot" -run '^TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow$' ./internal/adapters` → `ok github.com/larsonzh/prfrail/internal/adapters 2.984s`

TEST: DONE