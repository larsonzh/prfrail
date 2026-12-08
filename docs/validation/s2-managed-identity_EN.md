# P115 Report: `S2-MANAGED-IDENTITY` (S2 managed-identity landing · guard token derivation and managed-identity observation · held at ⑩ without commit)

- Slice: `S2-MANAGED-IDENTITY` (P115) · tier `[SLICE]` · size M · type = implementation (behavior change) · medium-high risk
- Date: 2026-12-08 · controller = `DeepSeek V4 Pro (deepseek)` Max (§13.1.8 class-1 same-turn authorization, one tier throughout)
- Role chain: ①⑤ 1+1+1 · ②③⑧ Flash · ⑥ 3/3 · ⑦ Sol 1+3+1 + Neon 1 · blind review 1 · probes 0

## 1 Conclusion summary

- **Objective met**: guard managed-identity derivation (A1 dedicated + B1 restricted) and managed-identity observation landed; tests green on both platforms.
- **Unlock boundary**: S-G1 / S-G8 stay locked (ADR-044 condition (c) continues; production assembly still calls current).
- **Readings**: R = 0, D = 0; probes 0; ⑦ quota used in full + one authorized narrowed exception (Sol main 1+3+1, Neon cross-check 1), blind review 1, ⑥ 3/3, ⑤ 1+1+1; the A1 legs re-run elevated and both green (2026-12-09).

## 2 Stop-1 ruling transcript

| Item | Ruling | Landing |
|---|---|---|
| a | A1 = `LogonUserW(BATCH)` primary token + operator Credential Manager (target = `proofrail/agent-runner`); A1 and B1 in the same slice; S4U / service token rejected; A2 enum only, fail-closed | `deriveDedicatedToken` / `deriveRestrictedToken` (`process_windows.go`) |
| b | `ProcessSpec.Identity` nested closed set, zero value = current; derivation failure wraps `ErrSpawnOwnership`, never falls back; Windows switches to `CreateProcessAsUserW`; observation = real-token impersonation probing; observation API carries a seam, production stays current | `process.go` / `process_windows.go` / `agent_runner_policy_write_guard_windows.go` |
| c | B1 runs everywhere with zero machine change; A1 uses paired apply/revert on a real local account, absent account means `t.Skip`; precheck first | four test artifacts (`process_identity_windows_test.go` / `process_identity_linux_test.go` / `agent_runner_policy_write_guard_identity_windows_test.go` / `agent_runner_policy_write_guard_seam_windows_test.go`) + `03-precheck.md` |
| d | `[SLICE]`, no pilot metrics; ⑦ depth tier confirmed unchanged | ledger P115 section |
| e | Models and rounds confirmed, no mid-slice tier change | this report §4 |
| R1 | Credential never echoed or persisted; rotation note goes into the report | §6 |
| R2 | Platform tests first + ⑦ depth-tier review of handle semantics | new test artifacts + §4 |
| R3 | Paired discipline + skip | test fixtures |
| R4 | Precheck + explicit failure classification | `03-precheck.md` |

## 3 Implementation and tests

- **Delivery surface**: eight `.go` modifications under `internal/guard/` and `internal/adapters/` (`process.go` / `process_windows.go` / `process_linux.go` / `process_unsupported.go` / `agent_runner_policy_write_guard.go` / `agent_runner_policy_write_guard_windows.go` / `agent_runner_policy_write_guard_unix.go` / `agent_runner_policy_write_guard_other.go`) plus four new test artifacts.
- **Key mechanics**:
  - `IdentityKind` / `ProcessIdentitySpec` / `ProcessSpec.Identity` closed set `current` / `dedicated` / `restricted` / `appcontainer`, zero value = current, existing call sites unchanged.
  - `deriveManagedIdentityToken`: dedicated = `CredReadW` + `LogonUserW(BATCH)`; restricted = `CreateRestrictedToken` closed-set semantics (restricting only Everyone / Users / LOCAL, deny-only union).
  - `start` branches by kind to `CreateProcessW` / `CreateProcessAsUserW`; job anchoring, suspended creation, environment and handle discipline unchanged, token handle closed on creation return.
  - Observation: managed subject `DuplicateTokenEx` + dedicated goroutine + `runtime.LockOSThread`, per-right probing under impersonation, then `RevertToSelf`; failed revert keeps the thread locked (the thread dies with the goroutine).
  - Exported identity entry `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`, binding checks (token type / account SID / restricting set equality / deny-only Administrators).
- **③ verdict**: r1 `TEST: PASS WITH FINDINGS` (F-1..F-5) → retest `TEST: PASS`; five remediation rounds (02b / 02c / 02d / 02e + a minor round).

## 4 Review chain record

| Ring | Rounds | Verdict |
|---|---|---|
| ⑤ | 1+1+1 | `PRE-REVIEW: PASS` → `RE-PREVIEW: PASS`; +1 narrowed (quota exception) → `RE-PREVIEW: PASS` |
| ⑥ | 3/3 | r1 `FINDINGS` (four Medium) → r2 `PASS`; r3 `FINDINGS` (cleanup-order Medium, closed) |
| Blind | 1 | `FINDINGS` (one Medium + one Low) → ⑦ r1 Section C ruling = inside the ruled boundary / no concurrent write face in this slice |
| ⑦ Sol | 1+3+1 | r1 `FINDINGS` (1 High + 6 Medium + 1 Low) → r2 `FINDINGS` (two Medium) → r3 `FINDINGS` (two Medium) → r4 `PASS`; +1 narrowed (quota exception) → `RE-REVIEW: PASS` |
| ⑦ Neon | 1 | `FINDINGS` (4 High + 5 Medium + 5 Low, folded into FIX-3) |

- **Quota-exception authorisation record (user same-turn 2026-12-09, this slice only, never a precedent)**:
  - ⑤ +1 narrowed read (only the A1 fixture-fix increment + prior-round findings; the ADR-050 equivalent) - four elements: ruled by = user; date = 2026-12-09; reason = the fixture-fix round after the 1326 A1 re-run needs pre-review coverage; basis = the user ruling 3 of 2026-12-09. Same-kind count = the 2nd instance of ⑤ (attached to the section 7.5 revision slice).
  - ⑦ +1 narrowed read (only the fix diff + prior-round findings + mechanical readings; model = `GPT-6.2 Sol (copilot)` Max) - four elements: ruled by = user; date = 2026-12-09; reason = the ⑦ quota was exhausted (Sol 4/4 + Neon 1/1) and the fix round needs final-review coverage; basis = the section 7.5 table trailing sentence + the section 7.8.3 user-authorised exception row + the user ruling 3 of 2026-12-09. Same-kind count = the 5th instance of ⑦ (attached to the section 7.5 revision slice).

Transcript scope: verbatim copy of the five ⑥ sections and the conclusion line from `04-reviews/06-independent-scan-r2.md`; text outside the fence is not part of the transcript.
```sixstage
## Section A
Read-only closure scan covered the three implementation diff hunks and all three requested test files. No edits made.

## Section B
- **M-6.1 Closed:** `TestManagedIdentitySpawnPlanKindBasedWindows` asserts empty/current uses `CreateProcessW`, while restricted/dedicated with a zero handle return `ErrSpawnOwnership` and `"returned no token"` ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L271)). `TestStartManagedDedicatedNeverFallsBackWindows` confirms no process or spawn hook ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L356)).
- **M-6.2 Closed:** `TestDeriveManagedIdentityTokenRestrictedCustomSIDsWindows` pins mandatory-plus-caller/custom SID unions ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L173)). `TestManagedSidAndAttributesDeduplicatesWindows` asserts canonical dedupe, and the invalid-SID test requires `ErrSpawnOwnership` ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L235)).
- **M-6.3 Closed:** Account mismatch, unusable secret, missing credential, and logon failure branches are explicitly pinned ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L602), [process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L626), [process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L658)). Dedicated success asserts the derived token SID equals the real account ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L788)).
- **M-6.4 Closed:** Both new seam tests pass. They assert `ErrManagedAgentPolicyWriteProof`, empty digest, and the impersonation/revert-specific error text ([agent_runner_policy_write_guard_seam_windows_test.go](internal/adapters/agent_runner_policy_write_guard_seam_windows_test.go#L23), [agent_runner_policy_write_guard_seam_windows_test.go](internal/adapters/agent_runner_policy_write_guard_seam_windows_test.go#L49)). Existing closed-handle, duplicate-denied, and non-token subject tests also pass.

## Section C
No NEW Medium+ finding was introduced by the changed hunks or new helper/seam test files.

## Section D
- `gofmt -l .`: pass, no output.
- `go vet ./internal/guard/ ./internal/adapters/`: pass.
- `go test -count=1 ./internal/guard/... ./internal/adapters/...`: pass.
- Verbose M-6 tests: all executable M-6 assertions passed. Environment-dependent skips are classified for missing `SeIncreaseQuotaPrivilege`, `SeBatchLogonRight`, and `SeImpersonatePrivilege`.

## Section E
The closure is real and mutation-discriminating. Host-only success-face tests remain correctly skipped rather than converted into false passes.

INDEPENDENT SCAN: PASS
```

## 5 Change summary and freedom degrees

- **Changed path set**: `internal/guard/` four modified and two new; `internal/adapters/` four modified and two new; ledger pair (P115 section, written back at ⑧b).
- **F-0**: temporary artifacts landed in `tmp/P115-S2-MANAGED-IDENTITY/` at step 0 and moved into the fixed evidence path at ⑧a; in-bounds (baseline placeholder).
- **F-2**: observation API shape deviation — the design says `ProcessIdentitySpec` + probe seam, the implementation exports `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(..., spec, token)` (token-handle parameter, 0 = process identity); registered and confirmed inside the ruling boundary by ⑦ r4.

## 6 Environment limits and truthful declarations

- Host = non-elevated token: all four privileges `SeImpersonatePrivilege` / `SeBatchLogonRight` / `SeAssignPrimaryTokenPrivilege` / `SeIncreaseQuotaPrivilege` are absent.
- **B1 full chain executed locally**: `CreateProcessAsUserW` really runs in `TestStartManagedRestrictedIdentityWindows` PASS (asserts the `restricted-ok` output).
- **A1 legs re-run elevated and both green (2026-12-09)**: the dedicated-derivation success face PASS (derivedSID == accountSID) + the A-neg(A1) conservation counterexample PASS (REFUSED + non-empty digest), no SKIP, exit 0/0, zero `pfrail_t_` residue; the outputs are archived in the evidence pack `a1-elevated/` (four files). Fix background: the first elevated re-run failed both legs with 1326 -> the fixture-fix round (NetUserAdd replacing the net.exe pipe), see design-note section 12.
- Linux half: local cross-compile `GOOS=linux go vet` passes; execution awaits the CI ubuntu leg (this tree is uncommitted, so CI has not run).
- **A1 credential rotation**: responsibility = operator; target `proofrail/agent-runner`; credential never echoed and never enters logs / config / repository; rotation = the operator replaces the generic credential in Windows Credential Manager and it takes effect with no code change.
- Test seams (production values unchanged, annotated in code): `managedCredentialTarget` / `managedPolicyImpersonateFn` / `managedPolicyRevertToSelfFn` / `managedPolicyUnlockThreadFn` / `managedPolicyImpersonationLevelFn` / `managedCredentialWipeHook`.

## 7 Mechanical readings and gates

- Three scopes: `tree` / `index` re-run after remediation with `TOTAL_FAIL=0`, `ci` `TOTAL_FAIL=0` (the first run had 3 FAIL items = the G2 placeholder sentences / G5(d) fence missing the code files / G8-b metadata rows, all remediated in place and re-run to zero).
- SELFTEST: `PASS 820/820` (this slice changes nothing under `tools/gates/**`).
- Bilingual six shapes: both files have equal line counts and equal heading-line sequences / bold / pipes / blank lines / backticks.
- numstat symmetry: the ledger pair and the report pair are pairwise equal (verified by `git diff --cached --numstat`); `G4b` difference set `unknown=[]` (all new characters are in the corpus).
- ⑧c whole-tree encoding: `tracked=5911 text=5821 binary=90`; violations in this slice's change set 0; evidence-package exemptions 36; historical residue 1 (`docs/validation/t025-operator-interaction.md` double BOM, not introduced by this slice, registered truthfully).

## 8 Boundary zero-touch declaration

- Zero changes: `docs/DELIVERY_DIRECTIVE{,_EN}.md` (v1.95) / `docs/CONTRACTS{,_EN}.md` / `schemas/` / `docs/validation/s1-exit{,_EN}.md` / `docs/ADR_REGISTER{,_EN}.md` / `docs/SECURITY.md` / `docs/DEV_PLAN{,_EN}.md` / `docs/t027/CHECKLIST_v97` and earlier / `tools/gates/` / `internal/console/` / `.github/` / `go.mod`.
- Frozen, not rewritten: P112 / P113 / P114 report pairs and evidence packages; `internal/console` zero diff independently confirmed by three review layers.

## 9 Write-back check

- Ledger: written back (the P115 section status + bilingual completion record, with the 2026-12-09 addendum).
- Report: this file.
- ADR: not applicable (no new ADR); DEV_PLAN: not applicable (S2 slices are not written back).
- Commit and CI: the main commit `b05167f` (`feat: land the S2 managed identity token derivation and subject-aware observation`, change set 50 files) is pushed to origin/main (SSH, not gitee); CI run `48168826657` green on both legs (both legs `SELFTEST: PASS 820/820`, `TOTAL_FAIL=0`, `GATE REPORT scope=ci changed=50`; package ok: ubuntu Test adapters / console / guard + Race three packages, windows Test three packages, `FAIL` 0). The backfill commit's own run is observation-only with no further commit (§11.2).

## 10 artifacts

```artifacts
internal/adapters/agent_runner_policy_write_guard.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_other.go	repo
internal/adapters/agent_runner_policy_write_guard_seam_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_unix.go	repo
internal/adapters/agent_runner_policy_write_guard_windows.go	repo
internal/guard/process.go	repo
internal/guard/process_identity_linux_test.go	repo
internal/guard/process_identity_windows_test.go	repo
internal/guard/process_linux.go	repo
internal/guard/process_unsupported.go	repo
internal/guard/process_windows.go	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/00-briefing.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/01-arch-design.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02-implementer-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02-stop1-candidates.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02b-fix-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02c-fix3-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02d-fix4-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02e-fix5-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02f-a1-fix-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03-precheck.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03-tester-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03b-tester-retest.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03c-a1-retest.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/05-pre-review-r3.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-blind-review.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r3.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r4.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r5.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-neon-cross-check-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/adapters-a1-neg.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/adapters-exit.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/guard-dedicated-success.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/guard-exit.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/MANIFEST.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/SHA256SUMS.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/freedom-list.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/input-list.md	repo
docs/validation/s2-managed-identity.md	repo
docs/validation/s2-managed-identity_EN.md	repo
```

DOCS: DONE