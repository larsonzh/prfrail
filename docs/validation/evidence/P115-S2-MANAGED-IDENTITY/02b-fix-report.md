# P115 `S2-MANAGED-IDENTITY` · 02b-fix-report（② 整改轮逐字归档）

> 载体 = ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ② 整改轮输出逐字转录。

**Implementation report — P115 `S2-MANAGED-IDENTITY` fix round (tests only + one test seam)**

**F-1 (Medium) — impersonation branch now actually executed**
- `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:533` `TestManagedPolicyProofRefusesWhenSubjectDuplicationIsDeniedWindows`: seam token = live process token opened with `TOKEN_QUERY` only; the test first proves `GetTokenUser` succeeds (so the closed-handle branch is not the one under test), then asserts `ErrManagedAgentPolicyWriteProof`, error text `duplicate the managed identity token for impersonation`, and digest `""`.
- `:568` `TestManagedPolicyProofRefusesWhenSubjectIsNotATokenWindows`: seam = handle to `NUL` (non-token object); `GetTokenUser` verified to fail; asserts refusal, error text `read the managed identity user`, digest `""`.
- Deviation (flagged, not silent): the request asked for "digest non-empty"; production fail-closes *before* any observation so it returns `""` by contract (`agent_runner_policy_write_guard_windows.go:93,97`). A non-empty digest is exactly what a fallback would produce, so I asserted `""` and pinned the failing step by message instead.

**F-2 (Medium) — positive case (0 mutation rights ⇒ ACCEPT), now discriminating**
- `:665` `TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows`; sealer at `:633`. Result: `nil` error + `evidence.ValidHash(digest)` true. It then resets the seam and re-runs the same handles: the process identity is **REFUSED** — so a mutant that ignores the subject/restricting list goes red.
- Two measured corrections to the prescribed recipe:
  1. `icacls /setowner *S-1-5-32-544` fails on an unelevated token with **win32 1307** (Administrators deny-only, no SeRestorePrivilege). Instead the DACL carries an **OWNER RIGHTS (`S-1-3-4`) `(RC)`** ace, which replaces the implicit owner `READ_CONTROL|WRITE_DAC`, plus `Authenticated Users:(OI)(CI)F` (not a restricting SID ⇒ the subject cannot use it; the operator/fallback can).
  2. DACL must include a read ace (`Everyone:(OI)(CI)RX`); with Admin+SYSTEM only, the observation refuses for missing `READ_CONTROL`/traversal, not for a mutation right.
  3. Three-level tree needed: a first version failed with exactly right **0x00010000 (DELETE)** on the parent slot, because DELETE is also granted through `FILE_DELETE_CHILD` on the containing directory; sealing the temp root too removes that path.

**F-3 (Low) — token shape pinned**
- `internal/guard/process_identity_windows_test.go:361` `TestDeriveManagedIdentityTokenRestrictedShapeWindows`: `TokenType == TokenPrimary`, `TokenRestrictedSids ⊇ {S-1-1-0, S-1-5-32-545, S-1-2-0}`, `TokenGroups` has `S-1-5-32-544` with `SE_GROUP_USE_FOR_DENY_ONLY`.

**F-4 (Low) — LogonUser failure branch executed**
- Seam: `internal/guard/process_windows.go:71` `var managedCredentialTarget = "proofrail/agent-runner"` (production value unchanged), read at `:362`.
- `process_identity_windows_test.go:449` `TestDeriveManagedIdentityTokenDedicatedLogonFailureWindows` with writer at `:411`: `CredWriteW` of a generic credential (random target `proofrail/probe-*`, `CRED_PERSIST_LOCAL_MACHINE`, random non-echoed password, non-existent account), `CredDeleteW` in cleanup, seam restored. Assertion: `errors.Is(err, ErrSpawnOwnership)` **and** error contains `log on the dedicated account` (proves `CredReadW` succeeded).

**Gates (measured on this host, unelevated)**
- `gofmt -l .` → empty; `go build ./...` → ok; `go vet ./internal/guard/... ./internal/adapters/...` → clean.
- `go test -count=1 ./internal/guard/... ./internal/adapters/...` → `ok guard 7.222s`, `ok adapters 35.884s`.
- New tests all `PASS` (non-skip): F-1 ×2, F-2, F-3, F-4. Only pre-existing skips remain (`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`, SeImpersonatePrivilege absent; spawn-privilege tests).
- Encoding: three touched `.go` files CR=0, BOM=false.

**Diff scope**: `internal/guard/process_windows.go` modified (cumulative uncommitted S2 work; my delta = seam var + one read site), two new untracked test files. No `docs/`, `schemas/`, `gates/`, `.github/`, `go.mod` touched; no commit, no push. Temporary diagnostic test created during measurement was deleted (verified absent); `tmp/` holds only pre-existing entries.

END OF FIX
