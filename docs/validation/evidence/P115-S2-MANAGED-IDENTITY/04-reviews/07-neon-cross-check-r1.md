# P115 `S2-MANAGED-IDENTITY` · 04-reviews/07-neon-cross-check-r1（Neon 交叉复核逐字归档）

> 载体 = ⑦ 独立终审员交叉复核 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High。以下为 Neon r1 输出逐字转录。

CROSS-CHECK: FINDINGS

### Findings

1. **High** — [internal/guard/process_windows.go:359-363](internal/guard/process_windows.go#L359-L363) (also [internal/guard/process.go:75-77](internal/guard/process.go#L75-L77))
   - **Reason**: `managedRestrictedSIDLists` unions caller-supplied `RestrictedSIDs` into `[Everyone, Users, LOCAL]`, inverting Windows `CreateRestrictedToken` semantics — `SidsToRestrict` is a Pass-2 **allowlist** (OR), so adding SIDs (e.g. `S-1-5-11` Authenticated Users) **weakens** restriction rather than tightening it, contradicting the security comment at [internal/guard/process_windows.go:302-308](internal/guard/process_windows.go#L302-L308).
   - **Fix**: Keep union semantics for `DenyOnlySIDs`, but when `RestrictedSIDs` is non-empty require every entry to belong to `{Everyone, Users, LOCAL}` (non-empty subset/intersection, failing closed with `ErrSpawnOwnership` otherwise) and update comments/tests.

2. **High** — [internal/adapters/agent_runner_policy_write_guard_windows.go:101-118](internal/adapters/agent_runner_policy_write_guard_windows.go#L101-L118)
   - **Reason**: Unconditional `defer runtime.UnlockOSThread()` executes even when `RevertToSelf` fails (or fails during panic unwind), returning an OS thread still carrying the managed impersonation token to Go's scheduler pool (note: `01-arch-design.md` §8 explicitly prescribed `defer UnlockOSThread`, which is unsafe in Go); on normal exit the safety-net defer also invokes `RevertToSelf` twice unconditionally.
   - **Fix**: Run the impersonated observation in a dedicated goroutine with `runtime.LockOSThread()`, track `impersonating`/`reverted`, and call `runtime.UnlockOSThread()` ONLY if not impersonating or `RevertToSelf` succeeded; on revert failure, exit that goroutine without unlocking so Go terminates the tainted OS thread.

3. **High** — [internal/guard/process_identity_windows_test.go:119-135](internal/guard/process_identity_windows_test.go#L119-L135) and [internal/guard/process_identity_windows_test.go:398-413](internal/guard/process_identity_windows_test.go#L398-L413)
   - **Reason**: `TestStartManagedRestrictedIdentityWindows` skips unless `SeIncreaseQuotaPrivilege` AND `SeAssignPrimaryTokenPrivilege` are enabled, mis-stating Windows prerequisites — empirically verified on this non-elevated host, `CreateProcessAsUserW` with a restricted child of the caller's token needs **neither** privilege and exits 0, while `SeAssignPrimaryTokenPrivilege` is absent even on elevated Admins, leaving `procCreateProcessAsUserW.Call` + Job/suspended spawn (design R2) with zero test execution.
   - **Fix**: Remove `requireSpawnIdentityPrivileges(t)` from `TestStartManagedRestrictedIdentityWindows` so `RunManaged` executes `CreateProcessAsUserW` + `JOB_LIST` + `HANDLE_LIST` + `CREATE_SUSPENDED` on every Windows host (and assert output/pipe capture).

4. **High** — [internal/guard/process_identity_windows_test.go:756-795](internal/guard/process_identity_windows_test.go#L756-L795)
   - **Reason**: `identityTestHasBatchLogonRight` calls `LookupPrivilegeValueW(NULL, "SeBatchLogonRight", ...)` against the operator token, which empirically fails with Win32 error `1313` (`ERROR_NO_SUCH_PRIVILEGE`) on every Windows host because `SeBatchLogonRight` is an LSA logon right on the **target account**, not a token privilege; moreover `TestDeriveManagedIdentityTokenDedicatedSuccessWindows` never grants `SeBatchLogonRight` to the newly created probe account, making the test permanently dead and incomplete.
   - **Fix**: Gate dedicated-account provisioning on Admin/LSA capability, grant `SeBatchLogonRight` to the probe account with paired `LsaRemoveAccountRights` cleanup, and correct `skipReasonBatchLogon`.

5. **Medium** — [internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:134-168](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go#L134-L168) and [internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:243-297](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go#L243-L297)
   - **Reason**: Both conservation counterexamples are non-falsifiable on their write grants: B1 (`:243`) uses an unsealed 2-level dir without `OWNER RIGHTS:(RC)` plus a test-only `identityTestRestrictedToken` that drops `callerSID` from `SidsToDisable` and adds it to `SidsToRestrict` (diverging from production `deriveRestrictedToken`), so deleting `Users:W` (`:251`) still refuses via owner `WRITE_DAC`/grandparent `DELETE`; A1 (`:267`) uses `C:\ProgramData` as parent where `BUILTIN\Users` already holds `(CI)(WD,AD,WEA,WA)` (verified via `icacls`), so deleting `/grant *accountSID:W` (`:286`) still refuses on the parent slot.
   - **Fix**: Start both B1 and A1 conservation tests from a sealed 3-level domain first verified to **ACCEPT**, then grant the single target write right and assert refusal naming the policy-directory slot (and test the production B1 token shape on a traversable root).

6. **Medium** — [internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:268-278](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go#L268-L278) and [internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:433-453](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go#L433-L453)
   - **Reason**: `identityTestGrantBatchLogon` calls `LsaAddAccountRights` with no paired `LsaRemoveAccountRights` cleanup (leaving orphaned SIDs in machine LSA policy after `net user /delete`), and `:268` gates on `SeImpersonatePrivilege`, mis-stating prerequisites (impersonating a same-process `LogonUserW` token does not need `SeImpersonatePrivilege`; `net user /add` + LSA need local Admin).
   - **Fix**: Pair `LsaRemoveAccountRights` in `t.Cleanup` (LIFO before `net user /delete`), assert `os.RemoveAll` error at `:285`, and gate on local Admin/LSA rights rather than `SeImpersonatePrivilege`.

7. **Medium** — [internal/guard/process_windows.go:384-410](internal/guard/process_windows.go#L384-L410)
   - **Reason**: `deriveDedicatedToken` zeroes its Go copy `password` (without `runtime.KeepAlive`) but leaves plaintext secret bytes unzeroed in `record.CredentialBlob` before `CredFree` returns that buffer to the process heap; it also accepts all-NUL/embedded-NUL UTF-16 blobs and casts `*byte` to `*uint16` assuming 2-byte alignment (`checkptr` risk).
   - **Fix**: Zero `unsafe.Slice(record.CredentialBlob, blobSize)` in the `CredFree` defer before freeing, decode LE `uint16` from bytes, reject any `0x0000` unit, and add `runtime.KeepAlive(password)` after `clear(password)`.

8. **Medium** — [internal/guard/process_windows.go:656-667](internal/guard/process_windows.go#L656-L667), [internal/guard/process_windows.go:1020-1035](internal/guard/process_windows.go#L1020-L1035), and [internal/guard/process_windows.go:1107-1119](internal/guard/process_windows.go#L1107-L1119)
   - **Reason**: `CreateProcessAsUserW` passes `lpProcessAttributes=0`, so a dedicated-account child inherits the dedicated token's `TokenDefaultDacl` (dedicated user + SYSTEM, not operator); `attach(pid)` and `platformIdentity(pid)` then re-open by PID via `OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION)` instead of using `process.process`, risking `ERROR_ACCESS_DENIED` on dedicated spawns without `SeDebugPrivilege`.
   - **Fix**: Query `process.processHandle()` inside `attach` (and startup identity capture), or supply a `SECURITY_ATTRIBUTES` DACL granting the parent process query/terminate rights.

9. **Medium** — [internal/adapters/agent_runner_policy_write_guard_windows.go:41-81](internal/adapters/agent_runner_policy_write_guard_windows.go#L41-L81)
   - **Reason**: Unregistered deviation from `01-arch-design.md` §3/§7/§11 (user ruling): `adapters` adds no exported subject-aware API taking `guard.ProcessIdentitySpec` + probe seam; observation switching is only reachable via unsynchronized package-global test variables (`managedPolicyProbeToken`, `managedPolicyImpersonateFn`, `managedPolicyRevertToSelfFn`).
   - **Fix**: Add an exported identity-aware entry point accepting `guard.ProcessIdentitySpec` (keeping the 5-arg wrapper for current callers) or obtain explicit user sign-off to defer the API to sub-slice 4.

10. **Low** — [internal/guard/process_windows.go:282-295](internal/guard/process_windows.go#L282-L295) and [internal/guard/process_windows.go:416-420](internal/guard/process_windows.go#L416-L420)
    - **Reason**: Non-empty `Account`/`DenyOnlySIDs`/`RestrictedSIDs` are silently ignored when `Kind` is `""`/`IdentityCurrent` (allowing a malformed spec to run as the operator), and `account` in `deriveDedicatedToken` is not checked for `\`/`@` despite the local-account-only comment.
    - **Fix**: Refuse non-empty identity options for `""`/`IdentityCurrent` and reject `\`/`@` in `account`, wrapping `ErrSpawnOwnership`.

11. **Low** — [internal/adapters/agent_runner_policy_write_guard_windows.go:103-105](internal/adapters/agent_runner_policy_write_guard_windows.go#L103-L105)
    - **Reason**: `ImpersonateLoggedOnUser` returns success on Windows even when silently downgraded to `SecurityIdentification`; while later probes fail closed on `ERROR_BAD_IMPERSONATION_LEVEL`, the downgrade is not caught at impersonation time.
    - **Fix**: Verify `OpenThreadToken` + `TokenImpersonationLevel >= SecurityImpersonation` immediately after `ImpersonateLoggedOnUser` and fail closed if downgraded.

12. **Low** — [internal/guard/process_windows.go:89](internal/guard/process_windows.go#L89) and [internal/guard/process_windows.go:326](internal/guard/process_windows.go#L326)
    - **Reason**: Minor Win32 ABI drift: `CreateProcessAsUserW` is loaded from `kernel32.dll` (forwarded on Win10/11, but officially documented in `advapi32.dll`), and `CreateRestrictedToken`'s `SidsToDisable` passes `Attributes=0x10` instead of `0`.
    - **Fix**: Bind `procCreateProcessAsUserW` on `advapi32` and pass `0` for `SidsToDisable` attributes.

13. **Low** — [internal/guard/process_identity_windows_test.go:185-188](internal/guard/process_identity_windows_test.go#L185-L188), [internal/guard/process_identity_windows_test.go:503-544](internal/guard/process_identity_windows_test.go#L503-L544), and [internal/guard/process_identity_windows_test.go:578](internal/guard/process_identity_windows_test.go#L578)
    - **Reason**: Restricted shape tests omit asserting `TokenUser.User.Attributes & 0x10 != 0` (`:185-188` erroneously claims Windows does not report deny-only on `TokenUser`; empirically verified `0x00000010`), and `CredDeleteW` cleanup (`:578`) ignores non-`ERROR_NOT_FOUND` errors.
    - **Fix**: Assert `user.User.Attributes&identityTestGroupUseForDenyOnly != 0` on the derived token and fail cleanup on `CredDeleteW` errors other than `1168`.

14. **Low** — [internal/guard/process_identity_linux_test.go:17-34](internal/guard/process_identity_linux_test.go#L17-L34)
    - **Reason**: Linux test covers `restricted`/`dedicated`/`appcontainer` via `platformProcess.start` only; unknown `IdentityKind` and `StartManaged` `OnSpawn` non-invocation are unpinned.
    - **Fix**: Add an unknown kind case and a `StartManaged` no-fallback test.

15. **Info** — Zero-contract/gate/charter/schema & digest discipline verified clean: `docs/CONTRACTS{,_EN}.md` (`:228`, `:230`, `:233`), `docs/DELIVERY_DIRECTIVE{,_EN}.md`, `schemas/`, `tools/gates/`, `.github/`, `go.mod`, and `internal/console/` have zero diffs; observation domain remains `proofrail:agent-runner-policy-write-guard:2\n` with 4 fixed slots (`∅` placeholder) and subject-token trustee; `go vet` passed for `windows`/`linux`/`darwin` and all 10 touched/new Go files are UTF-8 no-BOM + LF.

### Unable to verify
- Runtime execution of `TestDeriveManagedIdentityTokenDedicatedSuccessWindows`, `TestManagedPolicyProofRefusedForDedicatedSubjectWindows`, and `net user <acct> * /add` piped-stdin password acceptance (requires elevated local-Admin host; read-only review on non-elevated Windows host).
- Runtime execution of `process_identity_linux_test.go` (cross-checked via `GOOS=linux go vet` only; requires Linux host/CI).
- `go test` runtime execution of the test files that write/delete Windows Credential Manager entries (skipped to preserve strict read-only / zero machine-state discipline).

END OF CROSS-CHECK
