# P139 ⑦ r5 停止点收口记录（方案 A）

- 裁定：用户 2026-12-25 真实裁定（原文 `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling-r5.md`）——⑦ Sol Max 1+4 用尽，不追加第 6 读；采方案 A 最小整改并确定性复核闭合；额度例外第 5 例并入 ADR-065（不得作先例、§7.5 修订片挂账 +1）。
- ② 最小整改（fix7；`04-reviews/02-implement-fix7.md`）：
  - `tools/p139-rig/Get-P139Verdict.ps1`：`reopen.state` 空字符串 ⇒ `Add-P139RoundFailure`（`reopen.state must be a non-empty string`），与 Go 侧 `round.Reopen.State == rawState` 精确比较对齐；
  - `tools/p139-rig/Test-P139Rig.ps1`：新增负例 `round-reopen-state-empty`（空 state ⇒ exit 1 + 诊断）。
- ② 双 shell 验证：`Test-P139Rig.ps1` PS5.1 / pwsh 均 `CHECKS: 89/89`、exit 0；fix6 归档双 shell 复算 exit 0、`VERDICT proven`（L/T 25/25 A/B/C=true，gate=true，50/50 journal）；PSScriptAnalyzer 两条规则在 4 个 p139-rig 脚本均 0 告警；BOM+LF 通过。
- 主控确定性自证（不重跑固定批次）：
  - 从 `fix6-evidence` 复制出 `r5-empty-state` 探针，仅将 `rounds/T-slot-created-1/round.json` 的 `reopen.state` 从 `"absent"` 改为 `""`，并重算 round Sha256 与 journal `prev` 链；
  - `Get-P139Verdict.ps1` PS5.1 与 pwsh 均 exit 1，诊断含 `FAIL: round T-slot-created-1: reopen.state must be a non-empty string`，并给 `T requirementA=false / verdict=unresolved`；
  - Go 侧 `TestP139VerdictStateRules` 通过（`ok ... 8.536s`），代码对齐点：`round.Reopen.State == rawState` 无条件精确比较（不因空串跳过）；探针已清理。
- 额度例外登记：ADR-065 已并入（CN/EN 同序，四要素 + 不得作先例 + §7.5 挂账 +1）。fix6 规范批次保持不变（157 文件、载荷 L=632B/T=2312B、archive 157/157），不重跑矩阵。
