# P149 ⑦ r2 发现闭合登记（主控，2027-01-02）

- 输入：`04-reviews/07-re-review-sol-r2.md`（结论 `RE-REVIEW: FINDINGS`：1 Medium + 1 Low；r1 的 H-1/M-1/M-2/M-3/M-4-原缺陷/M-5/L-1-原例/L-2 均核为闭合；fix3 未见非覆盖语义回退）。
- 修复：② 实现者 fix4（`02-implement/02-implementer-fix4-report.md`）；仅修改 `internal/adapters/agent_runner_native_p149_windows_test.go`（5231→5324 行）、`tools/p149-rig/Get-P149Verdict.ps1`（2370→2426 行）、`tools/p149-rig/Test-P149Rig.ps1`（1784→1825 行）；`Invoke-P149Matrix.ps1`、`New-P149Evidence.ps1`、生产代码、`fix2-matrix` 与既有报告/矩阵未改。

## 逐条闭合

| 编号 | 发现摘要 | 修复与证据 | 状态 |
|---|---|---|---|
| r2-Medium | Go `p149RawJSONObject` 先 `bytes.TrimSpace` 吞掉 0x0B 等非 JSON 空白，严格校验前缺口 | `p149TrimJSON` 仅剥 BOM（`:505-507`）；新增 `p149IsJSONSpace` / `p149JSONSpaceCopy`（`:509-530`）；`p149RawJSONObject` 把剥 BOM 后的原始字节交 `evidence.Canonicalize` 与 `json.Unmarshal`，仅根形状检查用 JSON 空白副本（`:532-557`）；同类严格路径去除 `bytes.TrimSpace`；`rawJSONCases` 新增 0x0B 正/负例与端到端 `premise-trailing-vertical-tab` / `round-trailing-vertical-tab` 夹具负例；保留重复键负例 | 已闭合（待 r3 复核） |
| r2-Low | PS 缺/坏载荷夹具未标记输入不足；已提交槽因无基准被误计 corruption | 新增 `Set-P149FixtureUnavailable`（`:486-505`），缺失/不可解析夹具分支置 `P149InputIncomplete = $true` 并回填 premise 记录 hash（`:1069-1086`）；`Get-P149SlotClassification` 新增 `-FixtureUnavailable` 跳过夹具字节比较、保留内在校验，缺夹具时合法已提交槽返回 `dispatched-unknown` 且 `corruption=false`（`:515-679`）；两调用点传入该参数；`Test-P149Rig.ps1:981-984,1569-1600` 新增缺失夹具负例与双 shell 一致性断言；输出仍走 `VERDICT: FAIL (n failures)` exit 1、不打印 `VERDICT unresolved` | 已闭合（待 r3 复核） |

## 主控复核读数（原始日志见 `02-implement/fix4-*.txt`）
- 编码/行数：Go 5324 行 / 236260 B 无 BOM+LF；`Get-P149Verdict.ps1` 2426 行 / 131961 B、`Test-P149Rig.ps1` 1825 行 / 111394 B 均 BOM+LF、双 shell 解析 0 错误；`New-P149Evidence.ps1` 351 行不变。
- `gofmt -l internal cmd` 空；`go build ./...`、`go vet ./...`、`go vet -tags "p149native c6slot" ./internal/adapters` exit 0。
- 聚焦 Go 测试 4 项 PASS（含新增 0x0B 负例），`ok internal/adapters 37.231s`。
- `Test-P149Rig.ps1` 双 shell：PS 5.1 与 pwsh 均 `CHECKS: 117/117` exit 0，双日志逐字节一致（SHA-256 `f7be400d…`）；新增 `negative-missing-payload-fixture-input-incomplete` 与 `missing-payload-fixture-verdict-fail-dual-shell` 均 PASS。
- `fix2-matrix` 双 shell 复算仍 exit 0、`VERDICT proven`（`totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`）。

## 结论
- r2 的 1 Medium + 1 Low 均已修复并留有实现者原始读数；r1 的 8 项维持闭合；fix3 维持；重生成 ⑦ r3 输入包（只核本轮 Medium+ 闭合路径）并派 ⑦ Sol r3。
