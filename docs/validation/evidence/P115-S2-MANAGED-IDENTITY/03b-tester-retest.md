# P115 `S2-MANAGED-IDENTITY` · 03b-tester-retest（③ 复验轮逐字归档）

> 载体 = ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ③ 复验轮输出逐字转录。

**P115 S2-MANAGED-IDENTITY — ③ re-test (narrow scope: M3, M4, coverage table, focused gates)**

`TEST: PASS`

Baseline (pre-mutation, target file): `sha256(agent_runner_policy_write_guard_windows.go)` = `5CCB2BE3…4E6009`; `sha256(git diff -- <file>)` = `2C958088…4AB44` (len 7861).

| Mutation | Red evidence (verbatim) | Restore evidence |
|---|---|---|
| **M3** — subject-path failures fall back to process identity (both `subjectTokenUserSIDText` and `duplicateImpersonationToken` errors → `managedAgentPolicyDomainWriteProofBody(slots, installSourceCurrentUserSIDText())`) | `DuplicationIsDenied`: `:557 a refusal taken before any observation must carry no digest, got "sha256:29cdbb5d…f7144"` → FAIL. `SubjectIsNotAToken`: `:592 … got "sha256:3f139c40…f70f"` → FAIL. (`--- FAIL` both, `exit 1`) | file `5CCB2BE3…4E6009`, diff `2C958088…4AB44` (len 7861) = byte-identical; 3/3 tests PASS |
| **M4** — subject path always refuses (unconditional `ErrManagedAgentPolicyWriteProof` before any probe) | `Accepted…`: `:680 a domain the managed subject can only read must be accepted, got the managed agent can write the frozen policy directory: the managed identity can obtain 1 mutation right(s) on the policy directory` → FAIL (`exit 1`) | same hashes as above = byte-identical; 3/3 PASS (`ok …/adapters 1.626s`) |

Both mutations are falsified by **digest-shape** anchors (`digest == ""` / `ValidHash`), not merely by message text, so the no-fallback and accept semantics are genuinely pinned.

**Coverage matrix (six items)**

| # | Semantics | Test | Assertion anchor | Δ |
|---|---|---|---|---|
| a | Derived restricted subject with read-only access ⇒ ACCEPT | `TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows` | `proofErr != nil` fatal; `evidence.ValidHash(digest)` | CHANGED (F-2) |
| b | Duplication-denied (TOKEN_QUERY-only) ⇒ fail-closed, no observation | `…RefusesWhenSubjectDuplicationIsDeniedWindows` | `digest == ""` + `"duplicate the managed identity token for impersonation"` | CHANGED (F-1) |
| c | Trustee extraction failure (NUL device handle) ⇒ fail-closed | `…RefusesWhenSubjectIsNotATokenWindows` | `digest == ""` + `"read the managed identity user"` | CHANGED (F-1) |
| d | Verdict follows SUBJECT, not process | `Accepted…` tail block; `…RefusedForRestrictedSubjectWindows` | `errors.Is(processErr, …)` at `:686`; refusal + `digest != ""` | unchanged |
| e | Real dedicated account conservation (A1/A-neg) | `…RefusedForDedicatedSubjectWindows` | `errors.Is(proofErr)` + `digest != ""`; `t.Skip` w/o account | unchanged |
| f | Linux half conservation (no identity seam) | `p85_r6_sandwich_linux_test.go`: `TestP85R7LinuxDirectorySlot{ReadsTheACL…,RefusesAReplacedName,ClosingComparisonRefusesAMovedName}` | `errors.Is(…ErrManagedAgentPolicyWriteProof)` | unchanged |

No "untestable" items in this narrow scope; **M3/M4 falsifiability verified by execution**.

**Focused gates**
- `go vet ./internal/guard/ ./internal/adapters/` → `VET_EXIT=0`
- `go test -count=1 ./internal/guard/... ./internal/adapters/...` → `ok …/internal/guard 8.046s`, `ok …/internal/adapters 39.940s`, `TEST_EXIT=0`

**New findings**: none. Note (informational, not a defect): the M3 mutation surfaced only the digest assertion because it is evaluated before the message assertion — ordering is correct; no production code, tests, or fixtures were modified; identical hashes after restore.

`END OF RE-TEST`
