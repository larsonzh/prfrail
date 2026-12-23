# P136 ③ 整改 r2 收官复验报告（r3 · prfrail-tester · DeepSeek V4.1 Flash）

范围：只核 ③ r2 的 F-1..F-5 闭合 + 必要读数复跑；未改代码、未改证据包（MANIFEST/SHA256SUMS 保持原样）。

## 一、F-1..F-5 逐项闭合

| 项 | 结论 | 核验证据 |
|---|---|---|
| F-1 | PASS | `p136RunMatrixRounds` 已调用 `p136SessionBlockReason`（`agent_runner_native_p136_windows_test.go:1674`）；marker 解码失败路径置 `SessionBlock=true`（`:1291`）；helper 注入臂 `PROOFRAIL_P136_CORRUPT_MARKER`（`:844/:926`）；负测 `TestP136NativeSessionBlockCorruptMarker`（`:2222`）存在且 PASS（fresh run 0.12s） |
| F-2 | PASS | `Test-P136Rig.ps1:938-941` 断言 `verdict=unresolved` + `counterexamples=0` + `visibilityAnomalies=1`；对照 `Get-P136Verdict.ps1:2007-2025` 三分法，回退为「异常即反例」会使该断言变红（可证伪）；双 shell 自检 PASS |
| F-3 | PASS | `Get-P136Verdict.ps1:1313-1352` 逐字段对账 `class/stage/record/reopen/mechanism/verdict`（容忍 `file:line:` 前缀）；新负测 `negative-stdout-field-mismatch-rejected`（`Test-P136Rig.ps1:952`）断言精确拒因 PASS |
| F-4 | PASS | 两处 codec 探针清单已迁至 `tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\selftest\`（GUID 名，finally 删除）：`Test-P136Rig.ps1:795-839`、`Get-P136Verdict.ps1:625-669`；全 rig 脚本无 `GetTempFileName`；复跑后 `tmpdir codec leftovers=0`、`selftest/` 为空、无残留 scratch 目录 |
| F-5 | PASS | 新负测 `negative-inventory-overread-rejected`（`Test-P136Rig.ps1:965`，注入 `reads=5`）断言 `reads must be 2..4`（`Get-P136Verdict.ps1:594-596`）PASS |

## 二、复跑读数

- **自检双 shell**：PS 5.1 → `checks=35 failures=0` PASS exit 0（`SCRATCH-CLEANUP removedFiles=7260 existsAfter=False`）；pwsh 7 → 同上 `checks=35 failures=0` PASS exit 0。
- **验证器 07-evidence 双 shell**：均为 `GET-P136-VERDICT: PASS` exit 0，SUMMARY：
  `rounds=50 cells=10 roundsPerCell=5 allowedSetOk=True decisionCellsMechanismOk=False gateOk=False visibilityObservation(negativeLost=10/10 positiveSurvived=10/10) visibilityAnomalies=0 invalidRounds=0 corruption=0 partialReadable=0 prebuildReopenOk=True requestSlotUnchanged=True prebuildSetUnchanged=True stateInspectConsistent=True journalChainOk=True counterexamples=0 verdict=unresolved`
- **go test** `-tags "p136native,c6slot" -run '^TestP136' -v`：PASS，`ok .../internal/adapters 15.383s`；含 Matrix、Classification、StageEscape、Timeout、CorruptMarker、LaunchTerminalAlwaysUnprovenWindows。
- **MANIFEST / SHA256SUMS**：集合相等（manifestOnly=0 / sumsOnly=0）；磁盘 payload 与清单条目一致、无未列条目（条目数以重建后 `MANIFEST.md` / `SHA256SUMS.txt` 为准；本报告的时点快照值随 ⑦ 整改后重建而变化，不再写死）。复跑验证器后重算哈希仍 0 失配。
- **gate.js** `--all --scope=tree --skip-base`：`GATE REPORT changed=443`，`TOTAL_FAIL=0`，exit 0。
- **红线（git diff）**：已跟踪改动仅 4 个文档（`DEV_PLAN{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md`）；未跟踪为证据包 + 2 个 `*_p136_windows_test.go` + `tools/p136-rig/`（4 脚本）。无生产 `.go`、CONTRACTS、schemas、rules、`tools/gates/**` 改动。

## 三、矩阵事实（07-evidence 复核）

`verdict=unresolved`、`discriminationGate.ok=false / established=false`、`visibilityObservation` 负控 10/10 丢失 + 正控 10/10 存活、`decisionCellsMechanismOk=false`、`counterexamples=0`、`visibilityAnomalies=0`、`invalidRounds=0`、`rounds=50`（cells=10、roundsPerCell=5）；journal 50 行全部 `result=ok`；50 个 round 目录、reconcile 50 轮 verdict=ok；stdout 50 条 `P136 round` 行逐字段一致。

## 四、发现（§4.3）

无新增发现；F-1..F-5 全部闭合。沿用开放项（非本轮整改范围）：ADR-063 待主控登记；配套报告待 ⑧a。

TEST: DONE
