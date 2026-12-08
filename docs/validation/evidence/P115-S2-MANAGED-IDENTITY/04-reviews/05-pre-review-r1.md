# P115 `S2-MANAGED-IDENTITY` · 04-reviews/05-pre-review-r1（⑤ r1 逐字归档）

> 载体 = ⑤ 预审员 `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`。以下为 ⑤ r1 输出逐字转录。

PRE-REVIEW: PASS

**A. Ruling conformance (§11 a–e + R1–R4) — PASS.**
- a: `LogonUserW(LOGON32_LOGON_BATCH=4)` + Credential Manager generic target `proofrail/agent-runner` (`process_windows.go:71,362-419`); B1 in-slice (`deriveRestrictedToken`, deny-only Admins+caller SID, restricting Everyone/Users/LOCAL, `DISABLE_MAX_PRIVILEGE`); S4U/service-token absent (no code); A2 = enum + `ErrSpawnOwnership("appcontainer identity is unsupported in S2")`. BYOK face untouched.
- b: `ProcessSpec.Identity` nested `ProcessIdentitySpec`, closed set via switch default → refusal; zero value = current (no production caller sets it — grep confirms only tests); every derivation failure wraps `ErrSpawnOwnership` (process.go:39, `%w` chain verified); no fallback pinned by `TestStartManagedDedicatedNeverFallsBackWindows` (process==nil, hookRan==false). CreateProcessAsUserW branch keeps Job-attr list, `CREATE_SUSPENDED|CREATE_UNICODE_ENVIRONMENT|EXTENDED_STARTUPINFO`, startup info, env/handle discipline identical; token `defer Close` on every exit path (`start` :467-481, :569-607). Credentials never logged: all error texts carry only stable classification + raw win32 Errno; no account/password/secret in any message (read all three files).
- c: paired apply/revert, prefix `pfrail_t_`, random password fed on stdin (never argv/disk), idempotent delete, cleanup failure `t.Errorf`, absent→`t.Skip` (constants). d: `[SLICE]`, no pilot metrics (ledger :3014-3030). e: unverifiable from repo (reports assert). R1–R4 mitigations all observed in code/tests.

**B. Zero-contract/gate/charter/schema — PASS.** `git status --porcelain` closed set: 台账 ×2 + guard 4M/2new + adapters 2M/1new; `internal/console/**` zero; no `schemas/`, `tools/gates/`, `.github/`; `git diff -- go.mod go.sum` empty; diff stat = 8 files, +519/-16; new tests untracked only.

**C. Observation switch — PASS.** Seam `managedPolicyProbeToken` production value stays 0 (`agent_runner_policy_write_guard_windows.go:36`; no production writer); LockOSThread/defer UnlockOSThread paired; defers ordered revert→unlock→close (LIFO correct); explicit `RevertToSelf` failure → REFUSED + safety-net deferred revert (panic-safe); trustee from subject `GetTokenUser` before impersonation; digest domain `proofrail:agent-runner-policy-write-guard:2\n` and `∅` marker untouched (`_domain.go:20`, `_guard.go:59`); four-slot loop moved verbatim into `...WriteProofBody` (hunks confined to +151..+200 region; slot observation/P85 sandwich unmodified).

**D. Test adequacy — PASS.** Six items: a (restricted success + custom SIDs + shape pin TokenPrimary/deny-only :361-407), b (unsupported kinds :178; dedicated-no-credential :198; logon-failure branch :449-481), c (:214-233), d (REFUSED-on-grant :243; ACCEPT :665-703; duplication-denied :533; not-a-token :568; A1 dedicated :267), e (linux test :20-35 + GOOS=linux vet=0), f (A-neg B1 :243 executed; A1 :267 skip-classified). M1–M4: M1/M2 RED (③), M3/M4 RED after 02b tests (03b, digest-shape anchors + restore hashes). ACCEPT credibility: OWNER RIGHTS (RC) ace suppresses implicit owner WRITE_DAC, Authenticated Users F discriminates subject vs process, 3-level sealed tree kills FILE_DELETE_CHILD leak. Skips honest: 2 classes with constant reasons (spawn privileges; SeImpersonatePrivilege).

**E. Platform conservation — PASS.** Linux/unsupported refuse non-current with `ErrSpawnOwnership` before any child (`process_linux.go:57-61`, `process_unsupported.go:19-23`, fmt imported); F01/P85 frozen face intact: shared `_guard.go` comment-only (+5/-1), unix adapter untouched, `ai_install_proof_windows.go` anchors at :341/:382 unchanged, console `observeDomain` zero-diff.

**F. Hygiene — PASS.** `gofmt -l .` empty; `go build ./...`=0; `go vet ./...`=0; `GOOS=linux go vet`=0; `go test -count=1 ./internal/guard/... ./internal/adapters/...` ok (7.76s/37.92s); 9 touched `.go` all no-BOM+LF; ledger `.md` BOM+LF kept.

**Findings**
- `Info` `internal/guard/process_windows.go:52-53,101,104-105` — observation-half declarations (`procDuplicateTokenEx`, `procImpersonateLoggedOn`, `procRevertToSelf`, `securityImpersonation`, `tokenImpersonation`) are unused in guard (adapters keeps its own copy). Fix: remove from guard to prevent drift of duplicated primitives.
- `Low` `internal/guard/process_windows.go:~425` — `managedUTF16PtrToString` scans for NUL unbounded; a corrupt credential `UserName` would over-read. Fix: bound the scan (cap length).
- `Info` A1 positive legs (dedicated derivation success, A-neg dedicated REFUSED, restricted `CreateProcessAsUserW` spawn) skip on this host (SeImpersonatePrivilege / SeIncreaseQuota+SeAssignPrimary absent) — failure faces only executed locally. Fix: run once elevated before slice 4 relies on these; CI ubuntu leg has not yet run this uncommitted tree.
- `Info` ② report does not archive the ruling-c precheck checklist (password policy / LogonUser grant / CredRead / SE_IMPERSONATE) as a distinct item. Fix: record it in the ④ report pair.
- `Info` `agent_runner_policy_write_guard_windows.go:~205` comment "a primary token is not a valid impersonation token" is imprecise (the duplicate converts type/level); cosmetic.
- `Info` mutable production package vars as test seams (`managedCredentialTarget`, `managedPolicyProbeToken`) — accepted per ruling; keep documented at slice closeout.

**UNVERIFIABLE / OVERTURN CONDITIONS**: real-account token semantics beyond the executed tests (needs elevated local run + ⑦ handle review); CI ubuntu leg of the Linux test (not yet run for this uncommitted tree); ③/③b mutation hashes not independently recomputed by me (gate reruns green). Overturn if: elevated run shows A1 legs failing; ubuntu CI leg fails; ⑦ finds handle-semantics defects in `CreateProcessAsUserW`+Job-anchor or `DuplicateTokenEx`+impersonate usage.

END OF PRE-REVIEW
