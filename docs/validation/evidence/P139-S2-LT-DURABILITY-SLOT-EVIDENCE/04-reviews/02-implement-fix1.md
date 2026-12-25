整改完成（P139 fix1，仅改动 ② 自有制品）：

**改动文件与行号**
- `tools/p139-rig/Test-P139Rig.ps1` L703-733：新增 4 个负例（均断言 `Get-P139Verdict.ps1` exit 1，hash/chain 已按需修复一致）：
  - `premise-power-loss-covered`（`powerLossCovered=true`）
  - `slot-requestid-binding-mismatch`（L 槽 payload `receipt.requestId` 失配，round/slot/journal 摘要保持一致）
  - `journal-marker-sha-mismatch`（journal `markerSha256` 翻转，`prev` 链重算）
  - `reconcile-state-count-tamper`（`matrix/reconcile.json` 的 `classes.L.states.absent` 15→14）
  - 编码校验：UTF-8 BOM（239,187,191）+ LF（CR=0）；Parser 0 错误；无内联 `$(if ...)`。
- `internal/adapters/agent_runner_native_p139_windows_test.go`：
  - L366-383：新增 `p139StringArrayEquals` 与 `p139HeaderMagicOK`。
  - L1095-1097：`p139RecomputeVerdict` premise 校验补齐 `buildTags`/`classes`/`stages`（与 PS 校验等价）。
  - L389/L707/L1234：`headerMagicOk` 统一走 `p139HeaderMagicOK`，文件短于 16 字节时即使首字节含 magic 也判 false（与 PS 对齐，仍 fail-closed）。
  - `gofmt -l` 空；无 BOM、LF。

**验证读数**
- Windows PowerShell 5.1：`CHECKS: 48/48`，exit 0。
- pwsh：`CHECKS: 48/48`，exit 0。
- 编译：`go test -count=1 -tags "p139native c6slot" -run '^$' ./internal/adapters` → `ok`。
- 矩阵烟测（`tmp\P139-S2-LT-DURABILITY-SLOT-EVIDENCE\fix1-matrix`）：`Invoke-P139Matrix.ps1` exit 0（50 轮）；`Get-P139Verdict.ps1` PS 5.1 与 pwsh 均 exit 0，`VERDICT proven`（L/T 各 25/25，A/B/C=true，corruption=0，orphans=0，journalBindings=50，premiseSatisfied=true）。tmp 临时目录已清理，无残留。

**残余**：无（F-3 已按简单安全路径完成）。未触碰其他文件，未执行 git add/commit/push。

IMPLEMENT: DONE
