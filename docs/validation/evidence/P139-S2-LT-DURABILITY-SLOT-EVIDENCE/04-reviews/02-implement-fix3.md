**fix3 实施完成（② 范围）**

**改动文件与行数**
- `internal/adapters/agent_runner_native_p139_windows_test.go`（1772→2646 行）：按类固定 requestId 和载荷冻结（premise 四字段），校验槽体按阶段保持固定形状，marker 增加 `mechanisms` 实机制令牌并加入降级臂，严格校验连续 trace 前缀，重新加入 `rounds/` 封闭集，保证 Go 与 PS 对结构、损坏的判定一致，helper 加入 2 分钟自退保护，完善 kill/reap 错误处理与 Abort 路径（不提前读 diagnostics），重开前先校验 prebuild 集合且不补建；扩展 `TestP139VerdictStateRules`，新增 `TestP139MechanismDegradeFlushNotExecuted`、`TestP139ReopenPrecheckRejectsMissingPrebuild`。
- `tools/p139-rig/Get-P139Verdict.ps1`（1441→1674 行）：按类固定 requestId，校验 premise 载荷字段，逐轮校验槽体字节和摘要形状，校验 mechanisms，严格 prefix，拒绝 null 或空 JSON，按 ordinal 区分大小写，校验结构有效性与 rounds 闭集。
- `tools/p139-rig/Test-P139Rig.ps1`（895→1044 行）：固定类载荷与 premise 字段、mechanisms 生成；新增 14 个负例并断言诊断子串（payload-byte/digest、slot-created-non-16b、slot-written-missing-tail、trace-skipped-prefix、mechanism-missing-header-write/flush-2、null-cut/reconcile/verdict、case-mismatch-requestid/class、unsafe-testname 等）。
- `tools/p139-rig/Invoke-P139Matrix.ps1`（183→197 行）：用 `try/finally` 恢复环境变量并校验 `-TestName`。
- `tools/p139-rig/New-P139Evidence.ps1`（316→335 行）：为源顶层文件及目录增加 reparse-point 检查。

**验证读数**
- `gofmt -l internal/adapters/agent_runner_native_p139_windows_test.go` → 空。
- 4 个 PS 脚本：解析错误 0、UTF-8 BOM + LF、无 inline `$(if ...)`；`Test-P139Rig.ps1` 在 PS 5.1 与 pwsh 下均 exit 0，`CHECKS: 63/63`。
- `go test -count=1 -tags "p139native c6slot" -run '^TestP139VerdictStateRules$|^TestP139MechanismDegradeFlushNotExecuted$' ./internal/adapters` → PASS（另 `TestP139ReopenPrecheckRejectsMissingPrebuild` PASS）。
- 新矩阵 `tmp\P139-S2-LT-DURABILITY-SLOT-EVIDENCE\fix3-matrix`：`Invoke-P139Matrix.ps1` exit 0（9.550s）；PS 5.1 与 pwsh 复算均 exit 0，`VERDICT proven`；`CLASS L/T: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0`；`GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`。
- 载荷冻结：L=632B `9cae4ed9…`，T=2312B `8b9f69fa…`，同类 25 轮字节一致、L/T 不同；50 个互异 PID、exitCode 全非 0、error 全空。
- 归档 `tmp\...\fix3-evidence`：`NEW-P139-EVIDENCE OK files=157 bytes=155469`；与原始批次 157/157 SHA-256 一致；归档双 shell 复算 exit 0、`VERDICT proven`。

**残余**
- 无新增阻断项；保留既有已登记限制（PS `ConvertFrom-Json` 不拒绝重复键、PS 7.0–7.4 无 `-DateKind`）。未改生产/文档/证据/台账/活动测试文件，未访问 `sessbridge`，未执行任何 git 写操作。

IMPLEMENT: DONE