# P115 `S2-MANAGED-IDENTITY` · 02c-fix3-report（② 合并整改轮逐字归档）

> 载体 = ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ② 合并整改轮（FIX-3）输出逐字转录。

# P115 ② merged remediation — implementation report

Gate evidence (all really run):
- `gofmt -l .` → empty; `go build ./...` → ok; `go vet ./internal/guard/ ./internal/adapters/` → clean; `GOOS=linux go vet ./internal/guard/` → clean.
- `go test -count=1 ./internal/guard/... ./internal/adapters/...` → `ok guard 8.451s`, `ok adapters 36.075s`.
- Regression: `go test ./internal/console/` → `ok 18.668s`.

## G-1 (High) restricted SID semantics
- `internal/guard/process_windows.go:395` `managedRestrictedSIDLists` now returns an error: deny-only keeps the union (Administrators + caller SID + spec), restricting is a CLOSED SET (only Everyone/Users/LOCAL); any other SID refuses with `ErrSpawnOwnership` ("outside the closed set"). Helper `managedCanonicalSIDText` compares canonical renderings.
- Comments corrected at `internal/guard/process.go:71-80` and `process_windows.go:326-342` (M-6.2 block).
- Tests: `TestDeriveManagedIdentityTokenRestrictedCustomSIDsWindows` (L203) PASS — legal subset ⇒ trio present, deny union holds; `TestDeriveManagedIdentityTokenRestrictedInvalidSIDWindows` PASS — `S-1-5-11` refused ("outside the closed set"), unparsable text refused in both lists.

## G-2 (High) revert failure must not return a polluted thread
- `internal/adapters/agent_runner_policy_write_guard_windows.go:140-205`: the whole observation runs in a dedicated goroutine that calls `runtime.LockOSThread()` first (`:157`); `impersonating`/`reverted` track the thread state; `UnlockOSThread` (`:168`) runs only when "never impersonated or revert succeeded"; a failed revert returns without unlocking so the runtime terminates the thread. The unconditional safety-net revert is gone.
- Test: `TestManagedPolicyProofRefusesWhenRevertFailsWindows` (seam file L91) PASS — REFUSED, digest `""`, text `revert the managed identity impersonation`.

## G-3 (Medium) credential blob zeroing / NUL / checkptr
- `process_windows.go:466-476`: the defer clears `unsafe.Slice(CredentialBlob, CredentialBlobSize)` byte-by-byte BEFORE `CredFree`.
- `:489` + `:530` `managedCredentialPassword` decodes little-endian UTF-16 from bytes (no `*uint16` cast), refuses odd lengths and any embedded `0x0000` unit ("no usable secret"). `clear(password)` + `runtime.KeepAlive(password)` in the defer (`:494-497`).
- Tests: `TestManagedCredentialPasswordWindows` (L806) PASS (valid decode, odd length, embedded NUL); existing unusable-secret/logon/pin tests PASS.

## G-4 (Medium) reopen-by-PID for dedicated children
- Option (a) chosen and documented: `attach` (`process_windows.go:1138`) and new `identity` (`:1162`) use the handle `CreateProcessAsUser` returned; `internal/guard/process.go:281` calls `platform.identity(pid)`; the startup order attach → identity → OnSpawn → resume is unchanged.
- `platformProcess.identity` added minimally on linux (`process_linux.go`) and unsupported (`process_unsupported.go`) so the shared order names one platform step.
- Exercised by `TestStartManagedRestrictedIdentityWindows` (real spawn) PASS.

## G-5 (Medium) identity-aware API
- `agent_runner_policy_write_guard_windows.go:95` `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(..., spec guard.ProcessIdentitySpec, token syscall.Handle)`; `:106` `managedAgentPolicyDomainSubjectForIdentity` enforces kind/token agreement (current ⇒ no token; restricted/dedicated ⇒ token required; appcontainer ⇒ refused).
- `agent_runner_policy_write_guard.go:132` five-arg export keeps its signature and delegates with kind=current; file-head judgement comment updated (identity entry position; production assembly still calls current). Non-Windows halves gained the internal entry (current only).
- Tests: `TestManagedPolicyProofIdentityAndTokenMustAgreeWindows` (L292) PASS; all identity/refusal/positive tests now drive the export; global seam used only by the seam fault-injection tests.

## G-6 (Low)
- `process_windows.go:311` `managedCurrentIdentityOptionsRefused`: current + Account/DenyOnly/Restricted ⇒ `ErrSpawnOwnership`.
- `:443`: dedicated Account containing `\` or `@` ⇒ `ErrSpawnOwnership` ("local short name").
- Tests: `TestDeriveManagedIdentityTokenCurrentRejectsOptionsWindows`, `TestDeriveManagedIdentityTokenDedicatedRejectsQualifiedAccountWindows` PASS.

## G-7 (Low) impersonation level
- `..._windows.go:254` `managedPolicyVerifyThreadImpersonationLevel` (OpenThreadToken + `TokenImpersonationLevel` ≥ SecurityImpersonation), invoked in the locked goroutine right after impersonation; downgrade ⇒ REFUSED, empty digest.
- Test: `TestManagedPolicyProofRefusesWhenImpersonationLevelDowngradedWindows` (seam L60) PASS.

## G-8 (Low) Win32 ABI
- `process_windows.go:92` CreateProcessAsUserW bound to advapi32; `:355` SidsToDisable attributes = 0.

## T-1 (High)
- `TestStartManagedRestrictedIdentityWindows` (L503) — privilege gate deleted, runs on every host: PASS in 0.12s with `echo restricted-ok` stdout assertion (CreateProcessAsUserW + JOB_LIST + HANDLE_LIST + CREATE_SUSPENDED + pipes).

## T-2 (High)
- Dead `SeBatchLogonRight` lookup removed; gate = `TokenElevation` (`identityTestHasElevatedAdmin`, L123) + LSA open (`identityTestLSAAvailable`); `identityTestGrantBatchLogon` (L944) grants the ACCOUNT right and pairs `LsaRemoveAccountRights`; account names ≤ 20 chars enforced (L839). Test SKIPs on this host with the truthful "not an elevated local administrator" reason.

## T-3 (Medium)
- B1 (`identityTest...identity_windows_test.go:330`) and A1 (`:367`) rewritten: sealed three-level tree ⇒ control ACCEPT, then one write ACE on the policy-directory slot ⇒ REFUSED, error names "policy directory". B1 token now exactly production shape (deny-only Admin+caller, restricting trio). Domain root is `C:\pfrail-policy-probe-*` (`identityTestProbeRoot`, L274) after measuring that the profile, `C:\Users\Public` and `%WINDIR%\Temp` chains are unreadable/unwritable for the restricted token. B1 PASS (0.27s); A1 SKIP (no elevated admin).

## T-4 (Medium)
- `LsaRemoveAccountRights` paired at cleanup in both test packages (LIFO before `net user /delete`).

## T-5 (Low)
- TokenUser deny-only (`0x10`) asserted on derived tokens (guard L203 block and shape test); stale comment deleted.
- `CredDeleteW` cleanup failure other than 1168 now fails the test.
- Linux: unknown kind added to the rejection loop; `TestStartManagedNonCurrentRefusesBeforeOnSpawnLinux` added (OnSpawn not executed).

Skips on this host: `TestDeriveManagedIdentityTokenDedicatedSuccessWindows` and `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` — operator token `TokenElevation=0` (UAC-filtered admin, deny-only Administrators), so no probe account/LSA grant can be produced; both skip with the classified reason. Other skips (`TestReaperHelper*`, `TestSpawnOwnershipHelper`, `TestP83Fix7T5c1*`, `TestP85T8A...`) pre-exist and are unrelated.

```
 git diff --stat -- internal
 .../agent_runner_policy_write_guard.go        |  18 +-
 .../agent_runner_policy_write_guard_other.go  |  16 +-
 .../agent_runner_policy_write_guard_unix.go   |  12 +
 .../agent_runner_policy_write_guard_windows.go| 267 +++++++-
 internal/guard/process.go                     |  44 +-
 internal/guard/process_linux.go               |  12 +
 internal/guard/process_unsupported.go         |  10 +-
 internal/guard/process_windows.go             | 523 +++++++++++-
 8 files changed, 878 insertions(+), 24 deletions(-)
```
(plus the four S2 test files, untracked; no commit/push performed.)

Deviations, all disclosed: platform `identity(pid)` methods added on linux/unsupported (needed by the shared startup order); the five-arg export delegates to the internal identity entry because the exported identity form takes `syscall.Handle` (Windows-only); a third, test-only seam `managedPolicyImpersonationLevelFn` was added for the G-7 fault-injection face; probe root relocated to the volume root for chain readability.

IMPLEMENT: DONE
END OF FIX-3
