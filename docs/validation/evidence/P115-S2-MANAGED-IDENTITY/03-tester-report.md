# P115 `S2-MANAGED-IDENTITY` · 03-tester-report（③ 测试轮逐字归档）

> 载体 = ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`。以下为 ③ 输出逐字转录。

## TEST REPORT — P115 / S2-MANAGED-IDENTITY (③)

`TEST: PASS WITH FINDINGS`

### 1. Six-item coverage (test name : line → assertion anchor)

| # | Item | Test(s) | Anchor |
|---|---|---|---|
| a | restricted derivation success | `TestDeriveManagedIdentityTokenRestrictedWindows` guard:147; `...CustomSIDsWindows` guard:166 | `token != 0` (152/171), close ok |
| b | fail-closed kinds / no-credential | `...RefusesUnsupportedKindsWindows` guard:178; `...DedicatedWithoutCredentialWindows` guard:198; `TestStartManagedDedicatedNeverFallsBackWindows` guard:214 | `errors.Is(err, ErrSpawnOwnership)` + `token == 0`; zero-spawn: `process == nil` (225) |
| c | no operator fallback | guard:214 | `process == nil` (225) + `errors.Is` (229) + `hookRan == false` (232) ⇒ OnSpawn never ran, no child |
| d | observation follows subject | adapters:243 (REFUSED-on-grant), adapters:267 (A1, SKIP here), adapters:495 | refusal + non-empty digest (243/267); adapters:495 asserts `digest == ""` (519) + `"managed identity"` (522) |
| e | dual platform | Windows set above + `process_identity_linux_test.go:20` (restricted/dedicated/appcontainer) | linux: `command == nil` + `errors.Is`; `GOOS=linux go vet` = 0; CI leg `.github/workflows/ci.yml:56,82` (ubuntu-latest `go test ./...`) |
| f | A-neg conservation | B1 variant = adapters:243 (`Users` granted W ⇒ REFUSED); A1 variant = adapters:267 (account SID granted W ⇒ REFUSED, SKIP: no SeImpersonatePrivilege) | `errors.Is(ErrManagedAgentPolicyWriteProof)` + digest retained |

### 2. Gate readings (post-revert, HEAD + ② working tree)
- `gofmt -l .` → empty (no `tmp/` path emitted)
- `go build ./...` → 0; `go vet ./...` → 0
- `GOOS=linux go vet ./internal/guard/ ./internal/adapters/` → 0
- `go test -count=2 ./internal/guard/... ./internal/adapters/...` → `ok guard 13.324s`, `ok adapters 72.151s`, exit 0
- Skips (expected, reason strings match the constants): `TestStartManagedRestrictedIdentityWindows` ("missing SeIncreaseQuotaPrivilege"); `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` ("missing SeImpersonatePrivilege")

### 3. Mutation table (all reverted byte-identically)
| Mut | Change | Result | Restore proof |
|---|---|---|---|
| M1 | `deriveRestrictedToken` → `return 0, fmt.Errorf("mutated")` (no wrap), process_windows.go:298 | **RED**: `RestrictedWindows` (150) + `RestrictedCustomSIDs` (169) | sha256 `0407a9b0…`, diff-hash `9192279…` = baseline |
| M2 | dedicated CredRead failure unwrapped (:370) | **RED**: `DedicatedWithoutCredential` (207) + `NeverFallsBack` (229) | same shas as baseline |
| M3 | impersonate-failure branch → continue as process (fallback) | **GREEN (expected red)** ⇒ branch unreachable by tests | sha `5ccb2be3…`, diff-hash `2c95808…` |
| M4 | subject path `return digest, fmt.Errorf(...always-refuse)` | **GREEN** ⇒ no accept-side assertion exists | same shas as baseline |

### 4. Findings
- **F-1 Medium** `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:495-522` — the "cannot be impersonated" test closes the handle (507), so it fails in `subjectTokenUserSIDText` (GetTokenUser) **before** `DuplicateTokenEx`/`ImpersonateLoggedOnUser`/`RevertToSelf`; M3 stayed green, i.e. the loop's fail-closed impersonation and revert branches are untested and the name overstates.
- **F-2 Medium** same file, 243/267/495 — every subject test asserts refusal; no test asserts ACCEPT when the subject lacks rights (and the operator holds them). M4 ("always refuse, keep digest") survives all three ⇒ a regression that refuses every managed-identity proof would pass.
- **F-3 Low** `internal/guard/process_identity_windows_test.go:147-158` — asserts only `token != 0`; does not pin `TokenType == TokenPrimary` nor the restricted/deny SID composition documented at `process_windows.go:291-296`.
- **F-4 Low** `internal/guard/process_windows.go:377,381,409` — account-pin mismatch, unusable-secret and `LogonUserW` failure branches are never executed: `identityTestRandomAccount` guarantees `CredReadW` fails first ("Element not found"), so "wrong credential" is only exercised at the read step.
- **F-5 Info** Linux half is compile-verified only locally; execution depends on the ubuntu CI leg, which has not yet run this uncommitted tree.

Restoration note: `git diff -- <file>` is intentionally non-empty (②'s uncommitted work); the true "no residual change" proof used here is file sha256 **and** `git diff` text hash equality with the pre-mutation baseline (`0407a9b0…/9192279…`, `5ccb2be3…/2c95808…`). No files added; no commit/push; `docs/`, `tools/gates/`, `schemas/`, `.github/` untouched (only read).

TEST: DONE
END OF TEST
