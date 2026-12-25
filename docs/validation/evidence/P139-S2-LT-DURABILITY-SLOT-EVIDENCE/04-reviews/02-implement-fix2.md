**P139 fix2 implementation complete（仅动 3 个允许文件；无生产/文档/证据/台账/ADR 改动；无 git add/commit/push）。**

**改动文件与行位**
- `tools/p139-rig/Get-P139Verdict.ps1`（1314→1441 行）
  - 头部注释（L13-26）：补充 `ConvertFrom-Json` 不拒绝重复键的 Go/PS 对等限制；`-DateKind` 需 PS 5.1 或 7.5+ 的说明；移除不准确的“strict JSON”措辞（含 L1021 orphan 文案）。
  - R-4：L824-834 按 Go `p139RequestIDForRound` 计算并钉住 `'request-' + roundId.ToLowerInvariant()`；slot payload 绑定改用派生值。
  - R-5：新增结构有效性跟踪与可归属反例计数（`structOk`/`counterexamples`，L680-1114）；`globalStructOk`（L1167）；per-class `disproven > proven > unresolved` 优先级（L1196-1248）；`VERDICT disproven` 优先输出并 exit 1（L1419-1437）；CLASS 行新增 `counterexamples=N` 报告。
- `tools/p139-rig/Test-P139Rig.ps1`（823→895 行）
  - R-7：`slot-requestid-binding-mismatch` 改为仅 payload requestId 绑定失配（reopen 保持 allowed `dispatched-unknown`、header/长度/magic 有效、hash/journal 一致，reconcile/cut/verdict 保持基线一致）。
  - R-4：新增 `slot-requestid-derived-mismatch`（round.requestId 与 payload 同步改写，验证派生钉住为 load-bearing）。
  - R-5：新增 `attributable-counterexample` 负例（`slot-header-synced` 机制 trace 完整但 state absent，reconcile/verdict 同步为 `disproven`），断言 exit 1 且 stdout 含 `VERDICT disproven`。
- `internal/adapters/agent_runner_native_p139_windows_test.go`（1594→1772 行）
  - 新增 `p139AttributableCounterexample` / `p139ClassVerdict` / `p139TopVerdict`（L1082-1136）；`p139RecomputeVerdict` 增加 `structOK`/`counterexamples`、cell/plan/journal/premise 结构校验及 `disproven` 三态（L1180-1466）；新增 `TestP139VerdictStateRules`（L1489-1560）。

**验证读数**
- PS 5.1 `Test-P139Rig.ps1`：exit 0，`CHECKS: 50/50`（24→26 负例）。
- pwsh `Test-P139Rig.ps1`：exit 0，`CHECKS: 50/50`。
- 新负例结果：`negative-slot-requestid-binding-mismatch`、`negative-slot-requestid-derived-mismatch`、`negative-attributable-counterexample-disproven` 均 PASS；原正例/24 负例全 PASS。
- `gofmt -l internal/adapters/agent_runner_native_p139_windows_test.go` → 空。
- `go test -count=1 -tags "p139native c6slot" -run '^$' ./internal/adapters` → exit 0。
- `TestP139VerdictStateRules` → PASS。
- 新矩阵烟测（`tmp\P139-S2-LT-DURABILITY-SLOT-EVIDENCE\fix2-matrix`）：`Invoke-P139Matrix.ps1` exit 0（`ok ... 9.224s`）；PS 5.1 与 pwsh 复算均 exit 0：
  - `CLASS L/T: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven`
  - `GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`
  - `VERDICT proven`；tmp fix2 已清理（`fix2_exists_after=False`）。

**Residual**
- PS `ConvertFrom-Json` 不拒绝重复键的对等限制保留（已登记口径，Go 严格解码为准）；PS 7.0-7.4 无 `-DateKind` 会 fail-closed（当前 PS 5.1 / pwsh 7.7.1 均通过）。
- 未做任何 git 提交/推送。

IMPLEMENT: DONE
