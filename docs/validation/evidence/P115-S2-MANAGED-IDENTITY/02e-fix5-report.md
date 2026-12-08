# P115 `S2-MANAGED-IDENTITY` · 02e-fix5-report（② FIX-5 逐字归档）

> 载体 = ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ② FIX-5 输出逐字转录。

All four items are implemented and verified. Report:

## P115 ② FIX-5 report

**R3-1 — publish after cleanup (Medium)**
`internal/adapters/agent_runner_policy_write_guard_windows.go:583` (`result := func() proofResult`) and `:621` (`done <- result`). The observation body (impersonate / level check / probes / revert / G-2 unlock decision + `managedPolicyUnlockThreadFn`) now runs inside one inner function; its defer completes, then the goroutine sends. `done` is the last statement ⇒ no send before the unlock decision, no seam-restore race.

**R3-2 — binding tightened (Medium)**
- `:181` `managedPolicyRequireRestrictedSubject(spec, token)`: primary → `TokenUser == caller` → restricting list **set-equal** to the closed-set expectation (`:355` `managedPolicyExpectedRestrictedSIDs`: trio ∪ legal spec subset; out-of-set spec SID refuses) → `S-1-5-32-544` present **deny-only** (`:435` + local `TOKEN_GROUPS` reader). Call site `:119` now passes `spec`.
- `:230` `managedPolicyRequireDedicatedSubject`: primary → `TOKEN_RESTRICTED_SIDS` **empty** (`:296`, read failures reported, not folded into "empty") → `TokenUser == LookupAccountNameW(spec.Account)`.
- All mismatches wrap `ErrManagedAgentPolicyWriteProof`; digest stays `""` (binding precedes observation).

**R3-3 — assertion disambiguation**
`agent_runner_policy_write_guard_identity_windows_test.go:292-298`: diagnosis anchor `"can obtain"` + `"on the "+label` (`:295`). Production text confirmed at `_windows.go:650` (`... on the %s %q`) ⇒ excludes sentinel-only and `classify the root chain of the policy directory`.

**R3-4 — unlock counters after result (G-2)**
`agent_runner_policy_write_guard_seam_windows_test.go:103`; counters are `atomic.Int32`, read after receive with explicit ordering comment (`:137`), and the revert seam itself asserts `!published` (order proven, not assumed): `revertCalls > 0` (`:147`), `unlockCalls == 0` (`:150`).

**R3-2 new assertions** (in `TestManagedPolicyProofRefusesUnboundSubjectTokensWindows`, `:430-462`): mismatched restricting list ⇒ REFUSED; legal subset (`s-1-1-0`, lowercase) still binds; out-of-set spec SID ⇒ REFUSED; dedicated + same-account restricted token ⇒ REFUSED (helper `:467` uses `LookupAccountSidW`).

**Readings**
- `gofmt -l .` → empty; `go build ./...` → 0; `go vet ./internal/guard/ ./internal/adapters/` → 0.
- `go test -count=1 ./internal/guard/... ./internal/adapters/...` → `ok guard 9.077s`, `ok adapters 43.383s`.
- `-v`: PASS `TestManagedPolicyProofRefusesWhenRevertFailsWindows`, `…RefusesUnboundSubjectTokensWindows`, `…RefusedForRestrictedSubjectWindows`, `…AcceptedForRestrictedSubjectWithoutMutationRightsWindows`; all `TestManagedPolicy*` = 10 PASS / 1 SKIP (`…RefusedForDedicatedSubjectWindows`: "not an elevated local administrator") — real dedicated batch-logon path therefore unverified on this host.
- `-race` unavailable (`CGO_ENABLED=0`); ordering guaranteed structurally + `published` flag.

`IMPLEMENT: DONE`

END OF FIX-5
