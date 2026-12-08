# P115 `S2-MANAGED-IDENTITY` · 02d-fix4-report（② FIX-4 逐字归档）

> 载体 = ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ② FIX-4 输出逐字转录。

## P115 FIX-4 — ② implementer report (English, ≤4,000 chars)

All 6 items closed. No commit/push.

**R2-1** `agent_runner_policy_write_guard_identity_windows_test.go:270-288` — new `identityTestRequireMutationRefusal` requires **both** `"can obtain"` and the slot label; applied at `:445` and `:500`. Production text confirmed at `agent_runner_policy_write_guard_windows.go:225` (`the managed identity can obtain %d mutation right(s) on the %s %q`). So a probe error or the *other* slot's refusal cannot pass. Test: `TestManagedPolicyProofRefusedForRestrictedSubjectWindows` PASS 0.21s.

**R2-2** `agent_runner_policy_write_guard_windows.go:110-140` split cases; `:151` restricted = TokenPrimary + non-empty `TokenRestrictedSids` + `TokenUser`==caller; `:180` dedicated = Account non-empty + `LookupAccountNameW(NULL,Account)` SID == `TokenUser`; helpers `:200`/`:214`/`:232`, proc `:401`. All REFUSED (`ErrManagedAgentPolicyWriteProof`, empty digest). Test `TestManagedPolicyProofRefusesUnboundSubjectTokensWindows` PASS 0.00s: unrestricted primary token, missing account, unresolvable account, SYSTEM mismatch → refused; positive control (production-shaped restricted token) accepted.
Side effect handled: three pre-existing no-fallback tests now refuse at the binding. Re-pinned — closed handle and NUL device assert `"subject token"`; the duplication face was rebuilt with `DuplicateHandle(…, TOKEN_QUERY, …)` over a shape-valid restricted token, so it still reaches and asserts the duplication message. All PASS.

**R2-3** `agent_runner_policy_write_guard_windows.go:458-462` seam `managedPolicyUnlockThreadFn` (prod unchanged), used at `:320`. `agent_runner_policy_write_guard_seam_windows_test.go:104-135`: revert counted (`>0`), unlock counted (`==0`). `TestManagedPolicyProofRefusesWhenRevertFailsWindows` PASS 0.00s.

**R2-4** `internal/guard/process_windows.go:73-78` seam (prod nil), invoked `:462-463` after the byte clear and before `CredFree`. `TestDeriveManagedIdentityTokenWipesCredentialBlobWindows` (`process_identity_windows_test.go:749`) PASS 0.01s: real credential via `managedCredentialTarget`, captured length == `(units-1)*2`, every byte 0x00; both seams reset in cleanup.

**R2-5** shared helper moved to platform-neutral `internal/guard/process.go:89` (added `strings` import; windows call site unchanged), called from `process_linux.go:65` and `process_unsupported.go:26` in the zero/current branch → wraps `ErrSpawnOwnership`. `TestStartRejectsCurrentIdentityOptionsLinux` (`process_identity_linux_test.go:41`) covers account / DenyOnlySIDs / RestrictedSIDs. Not runnable on this Windows host — cross-compiled and vetted only.

**R2-6** `identity_windows_test.go:282-290` helper reports `icacls /reset` failures (used `:225`, `:258`, `:914`); `:309-315` reports `RemoveAll` failure with the residual path. Guard side re-checked: CredDelete already `t.Errorf`; `net user /delete` already `t.Errorf` (`process_identity_windows_test.go:851`).

**Verification**: `gofmt -l .` empty; `go build ./...` OK; `go vet ./internal/guard/ ./internal/adapters/` OK; `GOOS=linux` and `GOOS=darwin` `go vet ./internal/guard/` OK; `go test -count=1 ./internal/guard/...` → `ok … 7.9s`; `./internal/adapters/...` → `ok … 40.0s`. All touched `.go` files: no BOM, LF.

**Skips**: `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` — `skipReasonDedicatedAccount` (operator token is not an elevated local administrator); Linux-only tests skipped on this host by design.

Note: pre-existing uncommitted changes to `docs/t027/*` and the non-Windows policy files are not part of this round; this round touched only the files listed above.

END OF FIX-4
