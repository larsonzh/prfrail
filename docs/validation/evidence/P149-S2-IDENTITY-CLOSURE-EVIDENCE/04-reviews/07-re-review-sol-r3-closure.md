# P149 ⑦ r3 发现闭合登记（主控，2027-01-02）

- 输入：`04-reviews/07-re-review-sol-r3.md`（结论 `RE-REVIEW: FINDINGS`：1 Medium；r2 Medium 闭合；r2 Low 原例闭合但组合判据未闭合）。
- 修复：② 实现者 fix5（`02-implement/02-implementer-fix5-report.md`）；仅修改 `tools/p149-rig/Get-P149Verdict.ps1`（2426→2447 行）与 `tools/p149-rig/Test-P149Rig.ps1`（1825→1946 行）；Go 测试（5324 行）、`Invoke-P149Matrix.ps1`、`New-P149Evidence.ps1`、生产代码、`fix2-matrix` 与既有报告/矩阵未改。

## 逐条闭合

| 编号 | 发现摘要 | 修复与证据 | 状态 |
|---|---|---|---|
| r3-Medium | 夹具缺失/不可解析时 `if ($FixtureUnavailable)` 早退跳过夹具逐字节比较与 premise payload SHA-256 校验，`recordHash` 改为另一合法格式哈希时漏报可证实 corruption；缺夹具/不可解析夹具与坏槽组合双 shell 断言缺失 | `Get-P149SlotClassification` 早退分支返回前按类校验包外固定基线（`P149BaselineLaunchIdentityPayloadBytes/Sha256` 390 B / `P149BaselineTerminalClosurePayloadBytes/Sha256` 519 B）：长度不符或 SHA-256 不符均置 `corruption=true` 并给出明确 detail（`Get-P149Verdict.ps1:669-697`）；内在校验、正常路径与 `P149InputIncomplete` 退出语义保持不变；`Test-P149Rig.ps1` 新增 `negative-missing-payload-fixture-corrupt-slot-recordhash`、`negative-unparseable-payload-fixture-input-incomplete` 与双 shell 组合断言 `missing-payload-fixture-verdict-fail-dual-shell` / `missing-payload-fixture-corrupt-slot-dual-shell` / `unparseable-payload-fixture-input-incomplete-dual-shell`（`:537-563,1022-1034,1618-1721`）；`CHECKS: 121/121` 双 shell 一致 | 已闭合（待 r4 复核） |

## 主控复核读数（原始日志见 `02-implement/fix5-*.txt`）
- 编码/行数：`Get-P149Verdict.ps1` 2447 行 / 133257 B、`Test-P149Rig.ps1` 1946 行 / 121458 B，均 BOM+LF、双 shell 解析 0 错误；Go 测试 5324 行不变。
- `Test-P149Rig.ps1` 双 shell：PS 5.1 与 pwsh 均 `CHECKS: 121/121` exit 0，双日志逐字节一致（SHA-256 `79979b37…`）；新增 5 项检查均 PASS。
- `fix2-matrix` 双 shell 复算仍 exit 0、`VERDICT proven`（`totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`）。
- 范围：仅两文件改动；无生产/契约/门表/矩阵改动；无 `$env:TEMP` 残留。

## 结论
- r3 的 1 Medium 已修复并留有实现者原始读数；r2 Medium 维持闭合、r2 Low 组合判据已补；重生成 ⑦ r4 输入包（只核本轮 Medium+ 闭合路径）并派 ⑦ Sol r4。
