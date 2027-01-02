# P149 ② 实现者修复任务（fix5：⑦ r3 的 1 Medium）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` · 日期 2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 输入：⑦ r3 复审报告 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r3.md`（逐字转录；结论 `RE-REVIEW: FINDINGS`，1 Medium；r2 Medium 已闭合、r2 Low 原例闭合但组合判据未闭合）
- 任务：关闭 r3 Medium；仅改 `tools/p149-rig/Get-P149Verdict.ps1` 与 `tools/p149-rig/Test-P149Rig.ps1`（如确需；不改 Go 测试、`Invoke-P149Matrix.ps1`、`New-P149Evidence.ps1`、生产代码、docs、`fix2-matrix`、既有报告/日志）；不 commit/push；不用 `$env:TEMP`。

## 1. 必须修复 — 夹具不可用时仍以包外固定长度/SHA-256/绑定判 corruption

- 位置：`tools/p149-rig/Get-P149Verdict.ps1:667`（`Get-P149SlotClassification` 的 `if ($FixtureUnavailable)` 早退分支）及后续逐轮形状校验 `:1903`。
- 问题：夹具缺失或不可解析时，分类器在 fixture 字节比较与 premise payload SHA-256 校验之前直接返回 `dispatched-unknown`；若已提交槽的 `recordHash` 被改成另一条格式合法的哈希、其余字段与长度不变，脚本只做哈希格式校验，漏报可证实的 corruption（脚本内包外固定长度/SHA-256 基线仍足以独立判定）。整体仍 exit 1 不会误放行 `proven`，但「内在损坏仍判 corruption」判据未闭合。
- 要求：
  1. 在 `FixtureUnavailable` 分支返回前，仍按类取脚本内包外固定基线（`P149BaselineLaunchIdentityPayloadBytes/Sha256` 或 `P149BaselineTerminalClosurePayloadBytes/Sha256`），校验已提交槽 payload 的字节数和 SHA-256；不符即判 corruption（detail 明确，例如 `slot payload bytes/sha256 do not match the fixed P149 baseline`）。
  2. 保留既有内在校验（magic/长度/UTF-8/JSON 对象/类字段绑定/记录绑定）与成功时 `dispatched-unknown`、`corruption=false`；夹具不可用只跳过「依赖夹具原件」的逐字节比较，不得跳过固定基线；`P149InputIncomplete` 与输入不足退出语义保持不变。
  3. 不得放松正常路径（夹具可用时）的任何校验。
- 测试（`Test-P149Rig.ps1` 必须补并做实跑）：
  - 双 shell 组合断言 A：缺夹具 + 合法已提交槽 → 不计 corruption、exit 1、`VERDICT: FAIL (n failures)`、无 `VERDICT unresolved`（可扩展现有缺失夹具例）。
  - 双 shell 组合断言 B：缺夹具 + 将一个已提交槽的 `recordHash` 改成另一条格式合法哈希 → 该槽被判 corruption（输出含 corruption 诊断），仍 exit 1、`VERDICT: FAIL (n failures)`、无 `VERDICT unresolved`。
  - 补不可解析夹具负例（如 `payload\launch-identity.bin` 置为非法 JSON/截断字节）：应走输入不足（`P149InputIncomplete`、exit 1、`VERDICT: FAIL`），不把合法已提交槽误计 corruption（若同时保留上述固定基线语义）。
  - 记录更新后的 `CHECKS: n/n` 与双 shell 日志一致性。

## 2. 约束与实跑留档

- 编码：PS BOM+LF、全英文、PS 5.1/pwsh 解析 0 错误、禁止内联 `$(if...)`；Go 文件不改（gofmt 仍空）。
- 实跑并留档至 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix5-*.txt`（无 BOM + LF）：双 shell `Test-P149Rig.ps1` 全通过（记录新 `CHECKS: n/n`、exit、双日志是否逐字节一致）；双 shell `Get-P149Verdict.ps1 -Root tmp\...\fix2-matrix` 仍 `VERDICT proven`；编码/解析/行数字节。
- 写报告 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix5-report.md`（BOM+LF），含改动摘要、逐项闭合、原始读数、未解决项、末行 `IMPLEMENT: DONE`。
