# P118 Validation Report — `P117-FIX-REVERT-RESTORAL`

Verdict: PASS

- Slice: P118 (`P117-FIX-REVERT-RESTORAL`); dates: 2026-12-09 to 2026-12-10; type: fix / small fix; size S; risk: medium.
- Controller: `DeepSeek V4.1 Flash (deepseek)` High (one tier for the whole slice).
- Delivery: main commit `8c915e3` (`feat: land the S2 ACL provisioning assets and the P117/P118 revert fix chain`); CI run `48471583481` is `success` on both legs (windows and ubuntu both `SELFTEST: PASS 820/820` and `TOTAL_FAIL=0`, with a package-level `ok` line for `internal/adapters` on each leg).

## 1 Goal and root cause

The third elevated run failed only at the step-5 revert zero difference (`artifact` / `anchor` / `workspace` `sddl-changed`). Root cause: the baseline records the FULL descriptor including inherited (ID) ACEs captured before the tree was sealed; that set is unreproducible, so a full-descriptor verdict stays red on exactly the three slots whose inheritance source changed, no matter how correct the restore is. Candidates 2 (write API) and 4 (restore order) are refuted by the diagnostic dump.

## 2 Fix

- The verdict is existence -> DACL presence parity -> the explicit DACL with its protection flag (the `D:` spelling for an empty one); difference lines carry `path` and `inherited-aces=N`.
- `Test-P116DaclPresent` decides presence through `RawSecurityDescriptor.DiscretionaryAcl`; a blank or unparseable descriptor throws (fail-closed).
- Full-descriptor differences in both spellings and the snapshot comparison move to `rawDiffLines`; `diffLines` carries only verdict differences; ok semantics, diff format and JSON keys are unchanged.
- Untouched: `Invoke-P116RestoreDacl`, the restore order, `apply-policy-acl.ps1`, `p116-acl-lib.ps1`, `internal/`, the baseline schema.

## 3 Evidence (fourth elevated run, double green)

| Item | Measured |
|---|---|
| `elevated-summary.json` | `ok=true`, `guardExit=0`, `passFound=true`, `skipFound=false` |
| guard leg | `--- PASS: TestP116AclRehearsalWindows`, no `--- SKIP` |
| Leg S (sealed) | apply 0 / revert 0 / `restoral: zero-difference` / `explicitMismatches=0` |
| Leg N (unsealed) | same (control leg) |
| Residue | `residue=[]` (probe trees and temp dirs removed) |
| Five-state DACL presence | `D:` -> present, no `D:` -> absent, invalid -> throw, empty -> throw, whitespace -> throw |
| Gates | tree / index / ci `TOTAL_FAIL=0`; `SELFTEST 820/820`; `go build/vet/test` green |

## 4 Review rounds

| Round | Role / model | Verdict |
|---|---|---|
| 5 r1 | `deep-reasoner` + `DeepSeek V4 Pro` | `ACCEPT` (4 Lows recorded) |
| 5 r2 | same | `ACCEPT` |
| 6 r1 | `independent-reviewer` + `MAI Code 2 Flash` | `ACCEPT-WITH-FIXES` (1 High + 1 Medium + 2 Low) |
| 6 r2 | same | `ACCEPT-WITH-FIXES` (F-1 open) |
| 6 r3 | same | `ACCEPT-WITH-FIXES` (empty short-circuit open) |
| 6 +1 | same (narrowed extra read, quota exception) | `ACCEPT-WITH-FIXES` (whitespace Medium) |
| 7 r1 | `independent-reviewer` + `GPT-5.3-Codex` | `ACCEPT` (FINDINGS NONE) |
| 7 r2 | same | `ACCEPT` (FINDINGS NONE) |

All receipts are archived verbatim under `docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/`.

## 5 Deviations and residual risk

| Id | Content | Classification |
|---|---|---|
| OB-37 | The user directly overrode the hard cap so the slice could continue (the termination record is preserved) | **must not become a precedent**; queued for section 7.5 |
| D-2 | The one-word fix was not re-scanned by the 6 reviewer (hard cap kept) and is covered by 7 | recorded deviation; both 7 reads returned ACCEPT |
| Residual risk | An object replaced in place whose explicit DACL and protection flag equal the baseline cannot be detected; effective rights are covered by the guard legs and the ancestor check | known residual, declared as measured |

R = 0, D = 1 (D-2).

## 6 Independent scan text

The fenced block quotes the 6 / 7 conclusions; nothing is added outside it.

```sixstage
## Section A
Scope: this slice changes exactly one production script - tools/agent-probe/s2-acl/revert-policy-acl.ps1. The restorer (Invoke-P116RestoreDacl), the restore order, apply-policy-acl.ps1, p116-acl-lib.ps1, every file under internal/ and the baseline schema are untouched.

## Section B
Root cause: the baseline snapshot records the FULL descriptor, which includes inherited (ID) ACEs captured before the probe tree was sealed. Those ACEs cannot be reproduced by any restore, so a verdict computed on the full descriptor fails forever on exactly the objects whose inheritance source changed (artifact, anchor, workspace), while the explicitly changed slots (run-root, policy directory) stay green. Candidates 2 (write API) and 4 (restore order) are refuted by the dump: PHASE 4 of the earlier diagnostic shows a single explicit write already restores run-root, and parents-first ordering is correct.

## Section C
Fix: the verdict is now existence, DACL presence parity (a null DACL must never pass as an empty one, decided through RawSecurityDescriptor.DiscretionaryAcl and refused for a blank descriptor) and the explicit DACL with its protection flag. Full-descriptor differences in both spellings plus the snapshot comparison stay in rawDiffLines as information. ok semantics, diff file format and every JSON key are unchanged, so the Go consumer and the step 5/6 assertions are untouched.

## Section D
Evidence: the fourth elevated run returned ok=true with guardExit=0, passFound=true, skipFound=false, Leg S and Leg N both at applyExit=0 / revertExit=0 / revertOk=true / diff=restoral: zero-difference / explicitMismatches=0, and residue empty. The five-state DACL presence test is D: -> present, no D: -> absent, invalid -> throw, empty -> throw, whitespace -> throw.

## Section E
Residual risk: an object replaced in place at the same path whose explicit DACL and protection flag happen to equal the baseline cannot be detected by this comparison; the effective-rights consequence is covered by the guard legs and the ancestor-deny check. The one-word whitespace fix was not re-scanned by the 6 reviewer because the user kept the hard cap (recorded deviation D-2); it is covered by the 7 final review.

INDEPENDENT SCAN: PASS (5 x2 ACCEPT, 6 four reads with fixes, 7 x2 ACCEPT)
```

## 7 artifacts fence

Archive entries for this slice (path + owner, TAB separated, ASCII order).

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/00-briefing.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/MANIFEST.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/SHA256SUMS.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-allow.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-allow.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-sddl.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-sddl.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-user.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-user.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/freedom-list.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/input-list.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/mechanics-smoke.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/mechanics-smoke.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/nonElevated-apply.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/nonElevated-rehearsal.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/run-elevated.ps1	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/00-briefing.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/05-prereview-r2.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r2.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r3.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r4-narrowed.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/07-final-r2.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/MANIFEST.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/SHA256SUMS.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/elevated-guard-test.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/elevated-summary.json	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/freedom-list.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/input-list.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-N-apply.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-N-revert.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-N-sddl.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-S-apply.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-S-revert.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-S-sddl.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/nonElevated-revert.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/nonElevated-runner.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/run-elevated.ps1	repo
docs/validation/p117-fix-revert-restoral.md	repo
docs/validation/p117-fix-revert-restoral_EN.md	repo
tools/agent-probe/s2-acl/revert-policy-acl.ps1	repo
```
