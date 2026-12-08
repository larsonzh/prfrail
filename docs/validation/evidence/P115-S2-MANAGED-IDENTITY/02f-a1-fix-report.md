# P115 `S2-MANAGED-IDENTITY` · 02f-a1-fix-report（② A1 夹具修复轮逐字归档）

> 载体 = ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ② A1 夹具修复轮输出逐字转录。

## A1 fixture fix report (P115 `S2-MANAGED-IDENTITY`)

### A. Diagnostic bisect (temporary probe, deleted after measurement)

- Probe: `internal/guard/p115_a1_probe_windows_test.go`, Windows-only, calls `netapi32!NetUserAdd` with `USER_INFO_1`, random account `pfrail_t_<10 hex>` + random password, no `net.exe`, no pipe.
- Measured on this host: `elevated=false NetUserAdd status=5 parameter=0`.
- Status 5 = `ERROR_ACCESS_DENIED`, i.e. the refusal happens at the privilege check, before any password-policy evaluation (a policy complaint would be 2245/1325-class). This proves the netapi32 binding is correct and eliminates the "password format/policy" face.
- The probe was deleted after the run (`git status` shows no `p115_a1_probe` file).

### B. Fix landing points

- `internal/guard/process_identity_windows_test.go:49-54` — netapi32 binding (`NetUserAdd`/`NetUserDel`); `:57-66` — `USER_INFO_1` mirror; `:68-72` — `USER_PRIV_USER=1`, `UF_SCRIPT=1`, `NERR_UserNotFound=2221`; `:836` — random 32-hex-char/16-byte password; `:850-886` — creation via `NetUserAdd` (password is a struct field, UTF-16 copy cleared after the call, never on a command line/pipe/log), deletion via `NetUserDel` with `2221` treated as success; call site `:1036`.
- `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:83-89` binding, `:91-100` struct, `:590` password, `:600-636` helper, call site `:542`; the duplicate `net user /delete` cleanup was removed so the helper owns the pair.
- `internal/adapters/...:796` — batch-logon gate tightened: account-created-then-`LogonUserW`-failure is now `t.Fatalf` (1326-class defects can no longer masquerade as environment skips).
- Pairing preserved: `t.Cleanup` LIFO still runs `LsaRemoveAccountRights` → `NetUserDel` (and `CredDeleteW` where a credential exists); non-`2221` delete failures stay `t.Errorf`. The account name and password are one variable each, shared by creation and the credential write, so build-time and CM-stored passwords cannot diverge.
- `internal/guard/process_windows.go:52` — `seGroupUseForDenyOnly` removed.

### C. Design-document addendum

`docs/validation/evidence/P115-S2-MANAGED-IDENTITY/01-arch-design.md:93` — `## 12 A1 夹具修复记录（用户 2026-12-09 裁定）` (1326 facts, bisect conclusion, NetUserAddW replacement, ruling basis, and the "if the elevated re-run still misbehaves ⇒ register sub-slice 2 under path B" obligation). Disk verified: BOM `239,187,191`, `crlf=0`, `lf=101`.

### D. Hygiene deletions (grep evidence)

Pre-delete `git grep` (whole tree): `identityTestGroupUseForDenyOnly` (adapters) = 1 hit (definition, `:51`); `identityTestProbeDomain` = definition + doc comment, no callers; `identityTestRequirePrivilege` = definition only; guard `identityTestTokenHasPrivilege` = 1 hit (definition); `seGroupUseForDenyOnly` = 1 hit (definition).
Post-delete in `internal/`: all five = 0 hits. Guard's own `identityTestGroupUseForDenyOnly` constant is a different symbol and stays (6 hits = definition + 5 uses). `identityTestSealDirectory` retained: 15 hits.
Disclosed extra removals (strictly orphaned by the named deletions, same files): guard `identityTestReadPrivileges` + LUID/TOKEN_PRIVILEGES shapes + `tokenPrivilegesInformation`/`sePrivilegeEnabled`/`procIdentityTestLookupPrivilege`; adapters `identityTestTokenHasPrivilege` + its support + `skipReasonDedicatedPrivilege` — each now 0 hits.

### Gates

`gofmt -l .` empty; `go build ./...` ok; `go vet ./internal/guard/ ./internal/adapters/` ok; `GOOS=linux go vet ./internal/guard/` ok; `go test -count=1 ./internal/guard/... ./internal/adapters/...` ok (9.9s / 41.2s).
Full `go test ./...`: first run showed one transient `internal/console` failure (`TestP84T5h4C7HistoryDepthIsFailClosed`, rename "Access is denied" on a temp path); the test passed twice standalone and the full-suite retry is fully green. Untouched package, attributed to transient file locking.

### Skips (truthful, elevation-based; not 1326 masking)

- guard `TestDeriveManagedIdentityTokenDedicatedSuccessWindows`: "the operator token is not an elevated local administrator (or the LSA is unavailable), so the dedicated success face cannot be produced on this host: the operator token is not an elevated local administrator".
- adapters `TestManagedPolicyProofRefusedForDedicatedSubjectWindows`: "a local probe account cannot be created on this host: the operator token is not an elevated local administrator".

No commit/push; change set = the three code files + the evidence document.

IMPLEMENT: DONE
END OF A1-FIX
