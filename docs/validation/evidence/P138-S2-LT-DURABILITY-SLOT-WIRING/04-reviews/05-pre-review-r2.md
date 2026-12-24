## 一、r1 发现闭合核对

**R-1（`store.go:464` PrebuildReplaySlots 注释）— 闭合 ✅**
当前磁盘 `internal/adapters/agent_runner_replay_store.go:464-468`：
> `// PrebuildReplaySlots prebuilds the four fixed slots of a run - the request and`
> `// completion records plus the launch and terminal intents (CONTRACTS.md §7`
> `// 「C6 判定路径」, ADR-013). The production assembly calls it`

与 r1 要求「补 R/C 与 L/T intent」一致；全仓 grep 已无「request/completion slots」残留。

**R-2（`c6_enable.go:37` 降级句）— 闭合 ✅**
当前磁盘 `internal/adapters/agent_runner_replay_store_c6_enable.go:37-39`：
> `// A lost prebuild-set therefore loses plan-drift detection and nothing else: R/C`
> `// binding, L/T slot verification, orphan detection and runId validation still`
> `// run, which is the degradation the contract accepts and registers.`

已补「L/T slot verification」，且保留了 r1 认可的「仍属准确」的 R/C binding 表述，方向正确。

**R-4（`p136ObserveSlot` 死 helper）— 闭合 ✅**
`internal/adapters/agent_runner_native_p136_windows_test.go`：`p136ObserveSlot` 定义与调用全部消失；`p136SlotObservation` 类型保留（:769），`p136ObservePlainRecord` 保留（:806，:1563/:1564 两处调用）。全仓 grep：源码 0 命中，仅证据包历史文档与 dispatch 回执的文本引用（记录引用，非代码）。

## 二、语义变更核查

- **工作区文件集合**：`git status` 与 r1 完全一致（4 台账文档 + 8 修改 `.go` + 1 新增 `.go` + P138 证据包），无越界新增/删除。
- **改动落点**：三文件 mtime 均为 2026-12-24 20:11:57，落于 fix1 时段（20:06:44 起）；三处改动与 fix1 回执 `02-impl-fix1.json` reason 逐项对应，未发现声明外的代码行改动。
- **diff 中代码 hunk 归属**：`agent_runner_replay_store.go` 的 five-hook 声明、`readLaunchIntentLocked`/`readTerminalIntentLocked`、`publishReplaySlotOrPlain`/`publishReplayLTNoReplace` 及 `c6_enable.go` 四槽路径等代码 hunk，与 r1 报告 §1/§2 已审内容逐项吻合，属 P138 主改动而非 fix1 引入；生产逻辑自 r1 零变化。
- **观察项（Info，非发现）**：`store.go:246`「The five hooks below」注释 hunk 未在 r1 F-2/R 清单中点名，无法凭现有证据断定由 fix1 顺带修缮或 r1 前已有；无论归属均为纯注释、与 5 个 hook 变量声明一致、零语义，登记备查。
- **编译**：`go test -tags "p136native c6slot" -run "^$" ./internal/adapters` → `ok github.com/larsonzh/prfrail/internal/adapters (cached) [no tests to run]`，p136native 可编译。

## 三、结论

fix1 对 R-1/R-2/R-4 三处整改全部落地：两处注释更新与 r1 措辞要求逐字对应，死 helper 删除后无任何源码残留引用，`p136SlotObservation` 类型按 r1 允许口径保留。自 r1 以来无生产语义变化、无测试逻辑改动（删除死 helper 不影响可执行路径）、无越界文件、p136native+c6slot 编译通过。r1 的 R-3/R-5/R-6/R-7 属报告登记项，不在 fix1 整改范围，不阻断闭集。无新 Medium+ 发现，仅上述一条 Info 观察项。

PRE-REVIEW: PASS
