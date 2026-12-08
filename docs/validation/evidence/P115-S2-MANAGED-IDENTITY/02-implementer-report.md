# P115 `S2-MANAGED-IDENTITY` · 02-implementer-report（② 实现轮逐字归档）

> 载体 = ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ② 输出逐字转录（§13.1.13 归档口径）。

**Implementation complete — all gates green.**

## Changed files (production)
- `internal/guard/process.go` — added `IdentityKind` + `IdentityCurrent/Dedicated/Restricted/AppContainer`, pure-value `ProcessIdentitySpec`, and `ProcessSpec.Identity` (zero value = current; existing callers unchanged).
- `internal/guard/process_windows.go` — lazy advapi32/kernel32 procs + S2 constants; `deriveManagedIdentityToken` with `deriveRestrictedToken` (deny-only Administrators+caller SID, restricting Everyone/Users/LOCAL, `DISABLE_MAX_PRIVILEGE`, primary token), `deriveDedicatedToken` (`CredReadW` → `proofrail/agent-runner` → `LogonUserW(BATCH)`, account pin check, UTF-16 secret zeroed + `CredFree`, no fallback), appcontainer/unknown-kind fail-closed; `start` derives first, closes the token on return, and branches `CreateProcessW` (verbatim) vs `CreateProcessAsUserW` with identical job-list/handle-list/`CREATE_SUSPENDED`/environment discipline.
- `internal/guard/process_linux.go`, `process_unsupported.go` — non-current kinds refused with `ErrSpawnOwnership`; rest untouched.
- `internal/adapters/agent_runner_policy_write_guard_windows.go` — `managedPolicyProbeToken` seam + test injector; `managedAgentPolicyDomainWriteProofSlots` keeps its 1-arg signature and delegates to the new subject-aware form (production passes the seam,恒 0); non-zero subject → `DuplicateTokenEx` (TOKEN_QUERY|TOKEN_DUPLICATE|TOKEN_IMPERSONATE) → `LockOSThread` → `ImpersonateLoggedOnUser` → per-right loop → explicit `RevertToSelf` (failure = REFUSED) + safety-net revert; trustee SID from the subject token; four-slot vector/directory-as-itself/digest logic moved verbatim into `...WriteProofBody`.
- `internal/adapters/agent_runner_policy_write_guard.go` — doc note only (subject seam reserved; production still judges the process identity).

## New tests
- `process_identity_windows_test.go`: restricted derivation, custom SID override, appcontainer/unknown refusal text, dedicated-without-credential refusal, **dedicated never falls back** (no process, hook not run), zero-identity regression (`cmd /c exit 0`), `CreateProcessAsUser` success (privilege-probed).
- `process_identity_linux_test.go`: restricted/dedicated/appcontainer refused with `ErrSpawnOwnership`.
- `agent_runner_policy_write_guard_identity_windows_test.go`: restricted subject **REFUSED** on a writable domain (sealed parent + Users:W) with a digest; **no-fallback** refusal on an unusable subject handle (empty digest, subject-step error); A1 dedicated-account refusal (privilege-probed).

## Gate output
`gofmt -l .` → empty; `go build ./...` → OK; `go vet ./...` → OK; `GOOS=linux go vet ./internal/guard/` → OK; `go test ./internal/guard/... ./internal/adapters/...` → `ok guard 7.8s`, `ok adapters 39.2s`.

## Skips (classified)
- `TestStartManagedRestrictedIdentityWindows` — `elevation required: CreateProcessAsUser needs SeIncreaseQuotaPrivilege and SeAssignPrimaryTokenPrivilege` (both absent on this filtered token).
- `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` — `elevation required: SeImpersonatePrivilege is not present`.

## Deviations (measured, reported as required)
1. **The requested B1 "positive" case (nil + `ValidHash`) is unreachable on any host for an operator-owned domain.** Measured: the operator owns the temp/policy directory, so the owner-implicit `WRITE_DAC` (plus `DELETE` on the parent) passes BOTH the normal and the restricting-SID access checks (`0x00040000` / `0x00010000,0x00040000`) — exactly the documented S1 "operator is the owner ⇒ refuse" outcome. No ACL edit removes an owner's implicit rights. That test was therefore replaced by `TestManagedPolicyProofRefusesWhenSubjectCannotBeImpersonatedWindows` (pins REFUSED + no process-identity fallback).
2. The probe token's restricting SID list additionally carries the operator SID; without it the restricted subject cannot traverse the user-profile chain, so the observation would refuse before judging any DACL (comment records why).
3. `DuplicateTokenEx` also requests `TOKEN_IMPERSONATE`; without it `ImpersonateLoggedOnUser` fails `ERROR_ACCESS_DENIED` on a non-elevated token (measured).

No commit/push performed. `docs/t027/REMAINING_SLICES{,_EN}.md` show as modified in the working tree from before this task — not touched by me; all other changes are confined to the listed files.

IMPLEMENT: DONE
