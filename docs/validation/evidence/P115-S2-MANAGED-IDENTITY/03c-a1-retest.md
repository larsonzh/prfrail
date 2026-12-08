# P115 `S2-MANAGED-IDENTITY` · 03c-a1-retest（③ A1 修复复测逐字归档）

> 载体 = ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ③ A1 修复复测输出逐字转录。

## TEST: PASS WITH FINDINGS

**Scope**: P115 A1 fixture fix re-test (4 items). No commit/push; no production code touched.

### M1 — gate falsifiability (adapters `identityTestBatchLogonToken`)
| Step | Mutant | Runtime evidence |
|---|---|---|
| Current gate | `t.Fatalf` (L796) | `--- FAIL: TestA1BatchLogonGateProbe` / `the probe account cannot be logged on ... The user name or password is incorrect.` (RED) |
| M1 mutant | `t.Fatalf` → `t.Skipf("%s: MUTANT %v",...)` | `--- SKIP ... MUTANT The user name or password is incorrect.` (silently masked) |
| Restore | — | sha256 `B9CF6726…BB113` == baseline; diff-hash `C84091A7…EFD07` == baseline; probe file deleted (residue count 0) |

Method: real test is unreachable non-elevated (pre-gate at L535), so a temporary in-package probe drove the gate with a non-existent subject (LogonUser fails regardless of elevation), then was removed. The gate therefore has exactly one failure exit — FAIL, never SKIP.

### M2 — password single-source
- Mutant: guard L1040 `identityTestWriteProbeCredential(..., password)` → `identityTestRandomPassword(t)` ⇒ run still `SKIP` at L1029 (elevation gate) ⇒ not runtime-falsifiable here; static proof only (as authorized).
- Static proof: `password := identityTestRandomPassword(t)` appears exactly **1×** per file; consumers `identityTestCreateLocalAccount(t, account, password)` (guard L1036, adapters L542) and `identityTestWriteProbeCredential` L1040 / `identityTestBatchLogonToken` L558 both pass the same `password`. Restored: sha256 `85C7FF24…0D836D` == baseline.

### Skip reasons (verbatim, no 1326/credential wording)
- guard: `the operator token is not an elevated local administrator (or the LSA is unavailable), so the dedicated success face cannot be produced on this host: the operator token is not an elevated local administrator`
- adapters: `a local probe account cannot be created on this host: the operator token is not an elevated local administrator`

### Gates
`gofmt -l .` → empty; `go build ./...` → 0; `go vet ./internal/guard/ ./internal/adapters/` → 0; `GOOS=linux go vet ./internal/guard/` → 0; `go test -count=1 ./internal/guard/... ./internal/adapters/...` → `ok guard 8.185s` / `ok adapters 40.956s`.
Hygiene grep: 0 hits for `seGroupUseForDenyOnly`, `identityTestProbeDomain`, `identityTestRequirePrivilege`, `identityTestTokenHasPrivilege`; only guard's own test-local `identityTestGroupUseForDenyOnly` remains (L496 decl + 5 shape-assertion uses) — expected exception.

### Findings
- **LOW** `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:796` — FAIL text is prefixed with the skip-class reason string, producing "cannot be logged on with a batch logon: … the batch logon failed"; triage-ambiguous, no functional impact.
- **LOW** `internal/guard/process_identity_windows_test.go:1040` — the shared-password property is only statically assertable on non-elevated hosts; a regression splitting the password would not turn local CI red (same environment coverage gap that produced the original 1326).

Co-Authored-By: prfrail-tester
END OF A1-RE-TEST
