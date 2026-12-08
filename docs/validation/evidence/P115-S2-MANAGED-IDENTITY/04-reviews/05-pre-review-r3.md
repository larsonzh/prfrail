# P115 `S2-MANAGED-IDENTITY` · 04-reviews/05-pre-review-r3（⑤ +1 收窄读逐字归档）

> 载体 = ⑤ 预审员 `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`。用户 2026-12-09 同轮授权的额度例外第 3 读（收窄：仅 A1 夹具修复增量 + 前轮发现；ADR-050 同类口径、不得作先例）。以下为 ⑤ r3 输出逐字转录。

RE-PREVIEW: FINDINGS

Scope honored: only the A1 fixture-fix increment (unstaged diff of the 3 files) + §12 + prior-round references. No full-slice re-read.

**A. NetUserAddW fixture — PASS.** `identityTestUserInfo1` field order/types match SDK `USER_INFO_1`; Go natural alignment reproduces the layout on amd64 (and 386). `UTF16PtrFromString` (name) + `UTF16FromString` (password) with error checks; `defer clear(passwordUnits)` zeroes the copy right after the call returns. Single source confirmed: guard `TestDeriveManagedIdentityTokenDedicatedSuccessWindows` feeds one `identityTestRandomPassword` variable to both `identityTestCreateLocalAccount` and `identityTestWriteProbeCredential` (CredWriteW); adapters A-neg feeds the same variable to account creation and `LogonUserW`. Cleanup: `NetUserDel`, `2221` (NERR_UserNotFound) treated as success (idempotent), any other status → `t.Errorf` (red). Name cap `len(account) > 20` present; both probes are 19 chars. Binding verified against the DLL export table: netapi32 exports `NetUserAdd`/`NetUserDel` (W-suffixed names do NOT exist), so `NewProc("NetUserAdd")` is correct.

**B. Gate tightening — PASS.** `identityTestBatchLogonToken` (adapters) has only one post-grant exit: `t.Fatalf` on `LogonUserW` failure ("…after a successful batch-logon grant") — no Skipf remains, 1326 can no longer be masked. Live re-run on this host: both legs SKIP through the elevation gate with "not an elevated local administrator" strings, no 1326 content. Guard dedicated-success test fails on derivation error (no skip path after setup).

**C. Hygiene deletion — PASS with one residue.** `git grep` across the repo: zero code references to any deleted symbol (`identityTestLUID/LUIDAndAttributes/TokenPrivileges/TokenHasPrivilege/RequirePrivilege/ReadPrivileges/ProbeDomain`, `procIdentityTestLookupPrivilege`, `skipReasonDedicatedPrivilege`, `seGroupUseForDenyOnly`, adapters' `identityTestGroupUseForDenyOnly`, class/flag consts). `identityTestSealDirectory` retained: 15 occurrences in the adapters test. Guard-package `identityTestGroupUseForDenyOnly` retained: 6 occurrences. Redundant `net user /delete` cleanup block in the adapters A-neg test removed; no double-delete.

**D. §12 factual accuracy — PASS.** Corroborated against the elevated-run evidence: guard FAIL at 1326 ("The user name or password is incorrect."), adapters SKIP with the same 1326 at the batch-logon gate — both recorded verbatim. NetUserAddW replacement, single-source password, cleanup pairing, and the path-B obligation sentence all match the code. The `status=5 (parameter=0)` probe observation is the architect's recorded measurement; not independently re-executed (would touch machine state).

**E. Gate re-read — PASS.** `gofmt -l .` clean; `go build ./...` exit 0; `go vet ./internal/guard/ ./internal/adapters/` exit 0; `GOOS=linux go vet ./internal/guard/` exit 0; `go test -count=1 ./internal/guard/... ./internal/adapters/...` ok/ok (8.1s / 40.9s).

**Findings**
- **Low** — `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:43`: `skipReasonDedicatedLogon` is now orphaned (its only use became the `t.Fatalf` in B). Compiles (package-level const), no semantic risk, but the "related orphans" sweep is incomplete by one. Recommend deleting in the fix round.
- **Info** — `internal/guard/process_identity_windows_test.go:1029`: skip message duplicates "the operator token is not an elevated local administrator" (const already carries it). Truthful, cosmetic.
- **Info** — both files' comments say "NetUserAddW"/"NetUserDelW"; the bound procs are `NetUserAdd`/`NetUserDel` (verified exports). Wording nit only.

**Not re-verifiable here**: the historical "machine residue 0" claim; the ② `status=5` probe (recorded, not re-run); the pending elevated re-run of both legs (user action; L2 environment-coverage gap remains open as registered). The ③ retest artifact for this round (L1/L2) is not yet on disk — confirm its merge at ⑨. Prior-round ⑤ r1/r2 closure accepted as input.

END OF RE-PREVIEW
