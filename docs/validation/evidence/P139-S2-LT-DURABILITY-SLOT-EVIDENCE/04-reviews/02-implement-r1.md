# ② implement r1 (prfrail-implementer · DeepSeek V4.1 Flash)

## 交付清单

**新建**
- `internal/adapters/agent_runner_native_p139_windows_test.go`（`//go:build p139native && windows && c6slot`）：`PROOFRAIL_P139_*` helper（真实 store + `PrebuildReplaySlots` 四槽 + L/T 测试接缝 + 真实 `RecordLaunchReceipt`/`RecordTerminalIntent` + stage hook 写 marker 后阻塞）+ 50 轮矩阵父测试 + 磁盘复算 `cut/reconcile/verdict` 与钉针断言。
- `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go`（`//go:build windows && c6slot`）：F-4 — L/T 同载荷与分叉载荷并发碰撞环（唯一赢家、冲突/收敛错误、槽字节稳定），terminal publisher 端到端（intent 槽 + closure 普通路径 + 重开 store 幂等收敛，注明 `c6LTProvenStore` 为测试接缝、生产仍 unproven）。
- `tools/p139-rig/Invoke-P139Matrix.ps1`、`Get-P139Verdict.ps1`、`New-P139Evidence.ps1`、`Test-P139Rig.ps1`（全部 UTF-8 BOM + LF，PS 5.1/pwsh 7 兼容，英文注释/输出）。

**修改**
- `internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go`：仅 `c6RunCommitWindowReadRace` 的 L-1 清理顺序（单 deferred：`proceed` 至多关一次 → 回收 writer → 回收 reader → 才恢复 `slotFlushFn`；超时保留接缝不竞态）。

**边界确认**：`agent_runner_replay_store_c6_evidence.go` 零 diff；未改生产代码/契约/文档/ADR/门表/fixtures/sessbridge；未执行 git add/commit/push；已存在的工作区 docs 脏改动未触碰。

## 验证结果

| 命令 | 结果 |
|---|---|
| `gofmt -l <3 个 Go 文件>` | 无输出（pass） |
| `go test -count=1 -tags "p139native c6slot" -run '^$' ./internal/adapters` | `ok` 编译通过 |
| `go test -count=1 -tags "c6slot" -timeout 20m -run 'TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow\|TestC6LTActive\|TestC6LT\|TestC6PrebuildSetRecordFieldsAreExact' ./internal/adapters` | `ok`（5.383s） |
| `go vet -tags "c6slot"` / `go vet -tags "p139native c6slot"` / `go build ./...` | 全部 exit 0 |
| 4 个 PS 脚本 Parser::ParseFile + BOM/LF 独立检查 | parseErrors=0，BOM=true，CR=0 |
| `powershell.exe ... Test-P139Rig.ps1` | `CHECKS: 44/44`，exit 0 |
| `pwsh ... Test-P139Rig.ps1` | `CHECKS: 44/44`，exit 0 |
| `Invoke-P139Matrix.ps1 -Out tmp\...\dryrun-matrix` | exit 0，`go test ok 9.526s`，50 轮完成 |
| `Get-P139Verdict.ps1 -Root ...\dryrun-matrix` | exit 0：`P139 VERDICT OK`；L/T 均 `rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 verdict=proven`；`discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；`VERDICT proven` |
| `New-P139Evidence.ps1 -Root ...\dryrun-matrix -Out ...\dryrun-evidence` | exit 0，`NEW-P139-EVIDENCE OK files=157 bytes=155293`；归档目录复核 verifier exit 0，无 `store` 目录 |

## 限制
- 注入 = `os.Process.Kill`（TerminateProcess，页缓存保留），**不覆盖断电恢复**（`powerLossCovered=false`）。
- 仅在本机 Windows + 本地固定 NTFS 卷前提有效；按 H-1-A，生产 L/T 解析器保持 unproven，未接线。
- 临时 smoke 目录已按仓库 tmp 纪律清理（`tmp` 内已有 orchestrator 内容未动）。

IMPLEMENT: DONE
