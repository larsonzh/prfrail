## 修改文件与行数（仅 3 个允许文件）
- `internal/adapters/agent_runner_native_p139_windows_test.go`：3196 → 3798 行（+602）
  - 新增原始 JSON 严格类型解码助手（`p139RawStrict`、`p139StrictField`、字符串数组/对象解码器），以及 premise/volume、marker、round/reopen、journal、plan 的必需字段类型与 `null` 检查；可选 `error`/`killError`/`reapError` 仅允许字符串且有效轮必须为空。
  - `p139RunRound` 父进程 marker 读取改为 `p139RawJSONObject` + 精确键集 + 严格类型解码；`p139ParseJournal`、`p139ValidateDiskPlan`、`p139RecomputeVerdict` 及所有测试侧 round/marker/plan/journal/premise 读取均走精确键集/严格解码助手。
  - `TestP139VerdictStateRules` 新增 8 个字段类型/空值负例（与 PS 对齐）。
- `tools/p139-rig/Get-P139Verdict.ps1`：1842 → 1979 行（+137）
  - premise/volume、plan、marker、round/reopen/journal/optional、cut、reconcile、verdict 全量必需字段类型校验（含 `recordedAt`、`headerPayloadLen`、`slotSize`、`roundIndex`、hashes/hex64、数组/对象非空），错误类型与取值不匹配拆分为明确诊断。
  - cut/reconcile/verdict 增加精确键集检查；`recordedAt` 与可选字段 `null` 均拒绝。
- `tools/p139-rig/Test-P139Rig.ps1`：1231 → 1312 行（+81）
  - 新增 8 个 R4-1 负例夹具：`round-headerpayloadlen-null`、`round-recordedat-nonstring`、`round-recordedat-null`、`round-slotsize-string`、`round-error-null`、`round-reopen-found-null`、`marker-cutat-number`、`premise-powerloss-null`。

## 新检查与结果
- PS 自测：`CHECKS: 88/88`（原 80/80，+8），PS5.1 与 pwsh 均全部 PASS（含 8 个新负例全部 PASS；正例 `positive-fixture-verdict` PASS）。
- PS 静态：两脚本 parse_errors=0；UTF-8 BOM + LF；无内联 `$(if ...)`；Go `gofmt -l` 空。
- Go：`TestP139VerdictStateRules` PASS（8.42s，含新负例）、`TestP139MechanismDegradeFlushNotExecuted` PASS、`TestP139ReopenPrecheckRejectsMissingPrebuild`（含 prebuild-set/slot 子测试）PASS；`go vet -tags "p139native c6slot" ./internal/adapters` exit 0。
- 新矩阵：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix6-matrix`（50 轮，8.227s）；PS5.1 与 pwsh 复算均 exit 0、`VERDICT proven`（L/T 25/25，A/B/C 全真，neg 10/10，pos 5/5，mech 5/5，gate=true，total=50，corruption=0，orphans=0，journalBindings=50，premiseSatisfied=true）。
- 归档：`New-P139Evidence` → `fix6-evidence`（157 files / 155497 bytes）；归档复算 PS5.1 与 pwsh 均 exit 0、`VERDICT proven`；源/归档 SHA256 逐文件比对 157/157 匹配。
- 已删除 `fix5-matrix`、`fix5-evidence`；保留 `fix6-matrix`/`fix6-evidence` 供 ⑦ r5。

## 残余
- R4-1、R4-2 均已闭合；无新增代码残余。生产判定面、契约/文档/证据台账及 `sessbridge` 零改动。

IMPLEMENT: DONE