# P149 ② 实现者修复任务（fix4：⑦ r2 的 1 Medium + 1 Low）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` · 日期 2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 输入：⑦ r2 复审报告 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r2.md`（逐字转录；结论 `RE-REVIEW: FINDINGS`，1 Medium + 1 Low）；当前实现五文件（fix3 后；`New-P149Evidence.ps1` 351 行）。
- 任务：逐项关闭下列两条发现；只改必要文件；不得改变 50 轮矩阵证据（`fix2-matrix`）与既有报告/日志；不 commit/push；不用 `$env:TEMP`。

## 1. Medium（必改）— Go 严格 JSON 校验前吞掉非 JSON 空白

- 位置：`internal/adapters/agent_runner_native_p149_windows_test.go:503`（`p149TrimJSON` / `p149RawJSONObject`）。
- 问题：`bytes.TrimSpace` 在 `evidence.Canonicalize` 之前吞掉垂直制表符（0x0B）等非 JSON 空白；合法 JSON 后附 `0x0B` 时仍可通过 Go 元数据严格校验，与方案 §D.1 的「重复键/UTF-8/尾随数据严格校验」不一致。
- 要求：仅剥离已声明兼容的 UTF-8 BOM；把剥离 BOM 后的剩余原始字节交给 `evidence.Canonicalize`（不得用 `bytes.TrimSpace` 预处理）。根形状检查（对象）如需裁剪，只允许按 JSON 空白字符集（0x20/0x09/0x0A/0x0D）做检查用副本，不得影响传给 `Canonicalize` / `json.Unmarshal` 的原始字节。保留重复键、非法 UTF-8、尾随数据拒绝。
- 负例：在 Go 测试中补非 JSON 尾随空白负例（如合法 premise/round 后附 `0x0B`）必须被拒绝（判据与现有严格 JSON 负例一致）；保留现有重复键负例。

## 2. Low（应改）— PS 缺/坏载荷夹具应走输入不足，不计槽 corruption

- 位置：`tools/p149-rig/Get-P149Verdict.ps1:1018`（缺失/不可解析 `payload\<class>.bin` 分支）。
- 问题：缺载荷夹具只置前提不满足、未置 `$script:P149InputIncomplete = $true`；已提交槽因没有比较基准被误计为 corruption。此路径已拒绝但分类/输出不符合 §D.6「输入不足、无法复算」句。
- 要求：缺失或不可解析的载荷夹具置 `P149InputIncomplete = $true`，并让该类已提交槽不因缺夹具被计为 corruption（无法比对 ≠ 槽损坏）；保留 `VERDICT: FAIL (n failures)` 与 exit 1，不打印 `VERDICT unresolved`（输入不足分支）；不得放松其它 corruption/orphan/绑定判定。
- 测试：`Test-P149Rig.ps1` 补对应负例（缺失夹具）并做双 shell 输出断言（PS 5.1 与 pwsh 一致：exit 1、无 `VERDICT unresolved`、无 `corruption` 误计）；保持自测总检查数可核验（若新增检查请报告新总数）。

## 3. 约束与验证（必须实跑留档）

- 仅可修改：`internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/Get-P149Verdict.ps1`、`tools/p149-rig/Test-P149Rig.ps1`（如确需）；不得改 `Invoke-P149Matrix.ps1`、`New-P149Evidence.ps1`、生产代码、docs、`fix2-matrix`。
- 编码：Go 无 BOM + LF；PS BOM + LF；gofmt；PS 5.1/pwsh 解析 0 错误；禁止内联 `$(if...)`。
- 实跑并留档至 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-*.txt`（无 BOM + LF）：
  - `gofmt -l internal cmd` 空；`go build ./...`、`go vet ./...`、`go vet -tags "p149native c6slot" ./internal/adapters` exit 0；
  - 聚焦测试 `go test -count=1 -tags "p149native c6slot" -run 'TestP149VerdictStateRules|TestP149MechanismDegradeFlushNotExecuted|TestP149ReopenPrecheckRejectsMissingPrebuild|TestP149DirectEntryRejectsUnsafeOutput' ./internal/adapters` 通过（含新增负例）；
  - `Test-P149Rig.ps1` 双 shell 全通过（记录 `CHECKS: n/n` 与 exit）；
  - 用 `Get-P149Verdict.ps1 -Root tmp\...\fix2-matrix` 双 shell 复算仍 `VERDICT proven`（未改动矩阵）；
  - 行数/字节/编码/解析。
- 写报告 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix4-report.md`（BOM+LF），含改动摘要、逐项闭合、原始读数、未解决项与末行 `IMPLEMENT: DONE`。
