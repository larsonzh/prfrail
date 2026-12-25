② 实现 FIX round fix7 完成（仅改动允许的两个文件，未触及 sessbridge、未做 git 操作）。

变更行：
- `tools/p139-rig/Get-P139Verdict.ps1` 第 1260–1268 行：`reopen.state` 解析新增空串分支——`elseif (([string]$stateValue).Length -eq 0) { Add-P139RoundFailure $sid 'reopen.state must be a non-empty string' }`（附注释说明与 Go 的 `round.Reopen.State == rawState` 无条件比较对齐；非空状态仍须与原始槽状态逐字相等，未放宽任何取值）。
- `tools/p139-rig/Test-P139Rig.ps1` 第 1094–1105 行：新增负向 fixture `round-reopen-state-empty`（`T-slot-created-1` 的 `reopen.state` 置为 `""`，重写 round.json 并 `Sync-P139Journal` 重算 roundSha256/哈希链；cut/reconcile/verdict 保持基础值一致），断言 exit 1 且输出含 `round T-slot-created-1: reopen.state must be a non-empty string`。

读数：
- Parser + BOM/LF：两文件均 `bom=True CR=0 parseErrors=0`。
- `powershell.exe ... -File tools\p139-rig\Test-P139Rig.ps1`：exit 0，`CHECKS: 89/89`，`PASS: negative-round-reopen-state-empty`。
- `pwsh ... -File tools\p139-rig\Test-P139Rig.ps1`：exit 0，`CHECKS: 89/89`，`PASS: negative-round-reopen-state-empty`。
- 双壳 `Get-P139Verdict.ps1 -Root tmp\P139-S2-LT-DURABILITY-SLOT-EVIDENCE\fix6-evidence`：均 exit 0、`VERDICT proven`、`GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`（未重跑矩阵、未改动 fix6 目录）。
- PSScriptAnalyzer（PS 5.1，两条规则 `PSUseDeclaredVarsMoreThanAssignments`/`PSUseApprovedVerbs`）覆盖 `tools\p139-rig` 全部 4 个脚本：`Get-P139Verdict.ps1 findings=0`、`Invoke-P139Matrix.ps1 findings=0`、`New-P139Evidence.ps1 findings=0`、`Test-P139Rig.ps1 findings=0`，totalFindings=0。（分析用临时脚本已删除并回读确认不存在。）

新增检查数：88 → **89**（新增 1 项 `negative-round-reopen-state-empty`）。

IMPLEMENT: DONE