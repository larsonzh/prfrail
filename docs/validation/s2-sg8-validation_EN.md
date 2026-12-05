# P112 report: `S2-SG8-VALIDATION` (resume close-out · S-G8 structurally blocked · stopped at ⑩ without commit)

- Slice: `S2-SG8-VALIDATION` (P112 resume, C1 onward after the P113 fix) · size M · medium-high risk (real candidate / machine state / metering)
- Date: 2026-12-05 · controller = `DeepSeek V4 Pro (deepseek)` Max · ⑧a carrier = `DeepSeek V4.1 Flash (deepseek)` High
- Baseline: HEAD = origin = `4f8a5c6` (after the P113 close-out `dac8a33`) · directive v1.95 unchanged
- Role chain: ① `DeepSeek V4 Pro (deepseek)` Max · ② `DeepSeek V4.1 Flash (deepseek)` (with the D = 1 drift record, impact assessment in `02-vm/03-carrier-drift-impact.md`) · ③ `DeepSeek V4.1 Flash (deepseek)` · ⑤ `DeepSeek V4 Pro (deepseek)` · ⑥ `MAI Code 2 Flash (copilot)` · blind review `GPT-5.3-Codex (copilot)` standard tier · ⑦ `GPT-6.2 Sol (copilot)` Max main read + `Gemini 4 Neon (copilot)` Extra High cross-check (both legs scheduled in the same round)

## 1 Conclusion

- **S-G8 on a Windows S1 same-identity host = structurally blocked**, and fail-closed is the intended design (P85 T2/F01, the `docs/SECURITY.md` trust boundary).
- This conclusion is narrowed to direction 2 of the 2026-12-05 user ruling and goes no further: S-G8 stays blocked and the gate table is untouched.
- The unlock entry is unchanged = real S2 enforcement hookup ⇒ re-assessment before S2 (S-G1/S-G8).
- Direction 1 enters the S2 main line (no separate new slice): S2 start → real enforcement hookup (managed-identity isolation / restricted token) → S-G8 unlock re-assessment, awaiting the user's slice call.
- Direction 3 is not adopted: the command matrix does not move and the environment is unchanged.
- Evidence set = C1-r2 host-auth pass + C2 not executable (R-1) + ② structural-block evidence (REFUSED digests + refusal chain + criterion self-description) + existing unit tests; the ruling text is in `06-direction2-ruling.md`.

## 2 Status of the seven acceptance items

| # | Acceptance item | Status | Evidence |
|---|---|---|---|
| 1 | host-auth (`ai check`) | **Pass**: `exit=0`, `status=available`, `requestsUsed=1`, DUR 25.4 s | `02-win/c1-pass/availability.json` + `02-win/c1-pass/01-stdout.txt`; recordHash `sha256:e59f6efc…6051da` |
| 2 | BYOK confinement and injection | **Not executable (R-1)**: the four required keys plus the optional `COPILOT_PROVIDER_WIRE_API` are all `PRESENT=False`, and `ProofRail/*` targets are 0 | `02-win/c2-pass/00-byok-credential-recheck.txt` |
| 3 | Forward run end to end | structurally not executed | the Step 6b frozen-policy write proof is refused for a managed identity (fail-closed) |
| 4 | Three-state injection | structurally not executed | same as above; the three-state divergence surface was never submitted with C3 |
| 5 | Metering decode (C10) | structurally not executed | no real run ⇒ no `usage.json` artifact to decode |
| 6 | Matrix comparison (C9) | structurally not executed | no reusable artifact |
| 7 | Three negative cases (C6/C7/C8) | structurally not executed | KL-4 unobserved; the C8 R-3 downgrade was not invoked (its substitute premise C6/C7 was never executed ⇒ the premise does not hold) |

- The only substitute evidence for the BYOK item is the C1-r2 host-auth availability plus the static confinement unit test `p85_t8a_tester_test.go`; BYOK forward confinement and injection were **not verified**, and availability is never a substitute for a confinement conclusion.
- The C7 wording erratum is in `07-c7-a6-errata.md`; this report does not reuse the frozen design's "cancelled and failed accepted side by side" phrasing.

## 3 Structural-block evidence

- Criterion self-description (`internal/adapters/agent_runner_policy_write_guard.go:21-24`): on S1 the managed identity IS the operator identity and the assembly creates the policy directory itself, so the owner holds the mutation rights and the proof cannot succeed — refusal is the expected outcome, not a defect.
- Refusal chain anchors: `internal/console/runtime_agent.go:295` (permit claim) → `:304` (run-root marker) → `:309` (replay store) → `:326` (snapshot store) → `:376` (Step 6b policy freeze) → `:465` (Step 8 engine); the freeze sits between the permit and the engine, so a refusal launches nothing.
- Guard precheck, two forms, one digest: the name form and the handle form are both `REFUSED` with the same digest `sha256:3bc7b850…7fe5eb`; the policy directory and its parent each report 5 mutation rights (`02-win/c3/00-guard-precheck.txt`).
- No production bypass: the 4 + 3 production-side environment reads are the assembly's own frozen set and tightening checks, and the 12/6 and 25/10 test-side reads are the same; `managedWriteProof` is unexported and always empty.
- Counter-example unit test: `internal/console/p85_t2_frozen_policy_tester_test.go` pins "cannot prove it is refuse it".

## 4 Metering and accounting

- Paid provider calls: 1 (quota of 8); premium: 1 (cap 190) — this is the §7.6 budget accounting, not a vendor bill; the truth value is the `usage.json` and R-C settlement.
- Permit claims: 0 — C3–C8 were never submitted, and the markers from `c3` to `c8` are all `EXISTS=False` (`02-win/c3/04-permit-absence-check.txt`).
- Retries: 0; C1-r2 passed on the first attempt and produced no further charge.
- Evidence fidelity: every resume addition lands in a new subdirectory or under a new file name and the frozen artifacts stay read-only; the SHA256 recheck is in `02-win/00-resume-probe/05-frozen-integrity-recheck.txt`.

## 5 Review chain record

| Step | Carrier | Rounds | Result |
|---|---|---|---|
| ③ checks | `DeepSeek V4.1 Flash (deepseek)` | 1 | `FINDINGS` (F-1/F-2 line-number errata) → ② remediation |
| ④ gates | — | 1 | G8-a 19 paths OK; G8-b red = new files absent from the frozen list (expected mid-state, closed by the ⑨ rebuild) |
| ⑤ pre-review | `DeepSeek V4 Pro (deepseek)` | 2 | r1 `PASS` (4 Low all dispositioned) + r2 re-review (final state carried only the M-7.2 formatting item, closed by a mechanical fix) |
| ⑥ independent scan | `MAI Code 2 Flash (copilot)` | 3 | r1 `FINDINGS` (2 Low) → r2 → r3 `PASS` |
| Blind review | `GPT-5.3-Codex (copilot)` standard tier | 1 | `PASS` (§7.7 mandatory draw, not counted against the 1+3 quota) |
| ⑦ final review | `GPT-6.2 Sol (copilot)` Max | 4 | r1 (1 High + 6 Medium) → r2/r3/r4 narrowing (quota 1+3 exhausted) |
| ⑦ cross-check | `Gemini 4 Neon (copilot)` Extra High | 3 | r1 (4 Medium + 3 Low) → r2 `PASS` → r3 caught the M-7 original-artifact defect → fixed, then closed by the ⑤ r2 final check |

- ⑦ both legs were scheduled in the same round: Sol and Neon started and closed together, never the "run Neon after Sol closes" serial shape.
- All 4 Low findings of the ⑤ r1 round were dispositioned; the r2 residue was a mechanical formatting item, fixed in place and re-read to closure.

## 6 Errata and registrations

- C7/A6 erratum (`07-c7-a6-errata.md`): an external termination is observed as a non-zero natural exit → `failed` with `exitCode` retained; only an observed cancellation reaches `cancelled`; the closed set is unchanged.
- §13.1.20 commandErrata: E-1 / E-2 in `anomalies.md` are the authoritative correction of capture files whose `COMMAND:` line is a summary rather than the real command, with matching pointers in `index.json`; the capture payloads are not rewritten.
- Carrier drift: the first ② dispatch did not pass a qualified model ⇒ the real carrier drifted (`D = 1`), the impact assessment is on disk, and that round's ② may not claim carrier independence from ①.
- Controller drift count = 1 (carried over); one more occurrence triggers stop condition ⑥.
- Archive: the verbatim ⑤⑥⑦ and blind-review receipts are now on disk under `04-reviews/` (archived by ⑧b); this report still carries the conclusion-level transcription as its inline record.
- artifacts declaration: the ledger pair is a modification and every other row is a resume addition, still untracked; the second column stays `repo` and the allowed disposition values are the gate's closed set.
- Counters: R = 0, D = 1; no mid-slice abort.

## 7 Next steps

- S-G8 stays blocked; the unlock entry = real S2 enforcement hookup (managed-identity isolation / restricted token) ⇒ re-assessment before S2 (S-G1/S-G8).
- Direction 1 enters the S2 main line and awaits the user's slice call; this slice starts no separate new slice, and the command matrix and environment stay unchanged.
- This slice stops at the ⑩ checkpoint: stage only, no commit, no push; suggested commit message (English) `docs: close P112 S-G8 validation with the structural-blocked ruling`.
- After ⑩ authorization, generate the v96 snapshot (P112 close-out + P113 close-out as a double record, rolling window v94/v95/v96).

## artifacts

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/00-resume-probe.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/01-pinned-cli-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/02-host-auth-credential-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/03-install-source-precheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/04-admin-install-dir-precheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/05-frozen-integrity-raw.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/05-frozen-integrity-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/frozen-recheck.ps1	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/ai-install-source-proof.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/01-stdout.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/02-stderr.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/availability.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-resume/01-stdout.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-resume/02-stderr.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-resume/03-out-record-absent.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c2-pass/00-byok-credential-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/00-guard-precheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/01-guard-probe-source.go.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/02-code-anchors.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/04-permit-absence-check.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-blind-review.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r3.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r4.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-neon-cross-check-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-neon-cross-check-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-neon-cross-check-r3.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/05-resume-briefing.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/07-c7-a6-errata.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/anomalies.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/index.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/MANIFEST.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/SHA256SUMS.txt	repo
docs/validation/s2-sg8-validation.md	repo
docs/validation/s2-sg8-validation_EN.md	repo
```

## 8 ⑥ verbatim transcript

- Transcription basis: a conclusion-level transcription of the three `MAI Code 2 Flash (copilot)` rounds; the five section headings appear in order inside the fence, and the first line of Section A and the block-final line carry the same conclusion value.

```sixstage
## Section A
INDEPENDENT SCAN: PASS
Scan target: the P112 resume final shape — the report pair, the P112 ledger section and the resume additions.

## Section B
No Medium+ finding; the 2 Low items of r1 were dispositioned before r2.

## Section C
- The conclusion wording matches direction 2 of the user ruling: S-G8 stays blocked, the gate table is untouched, and the unlock entry = real S2 enforcement hookup.
- The seven acceptance states and their evidence paths all resolve; the BYOK item is recorded as "not executable (R-1)" and is never written as a pass.
- The C7/A6 erratum and the §13.1.20 commandErrata are both registered, and the report no longer reuses the frozen design's side-by-side phrasing.

## Section D
- The structural-block evidence chain closes: criterion self-description, refusal chain anchors, two forms with one REFUSED digest, 5 mutation rights, no production bypass, counter-example unit test.
- Metering and permit accounting match the capture files: paid 1/8, premium 1/190, permit 0, retries 0.
- Bilingual symmetry and fence shape were re-read by ⑨, with nothing after the conclusion inside the fence.

## Section E
The conclusion scope is limited to closing out direction 2; a later measurement that shows a same-identity host can pass the write proof, or an unresolvable path, or a ledger or report wording that departs from the ruling, overturns this PASS.

INDEPENDENT SCAN: PASS
```

> Note: the fence holds a conclusion-level transcription (not verbatim); the five headings and the first and final conclusion lines sit at the G7-f positions; the verbatim 5/6/7 and blind-review receipts are archived by 8b in `04-reviews/`.

## 9 Commit and CI

- The main commit `151eacf` (`docs: close P112 S-G8 validation with the structural-blocked ruling`, 46 items +1835/-12) is pushed to `origin/main` (SSH, `4f8a5c6..151eacf`; not to gitee).
- CI run `47556573175` (head `151eacf`, attempt 1): conclusion `success`; `Go ubuntu-latest` => success, `Go windows-latest` => success; the three dispatch-only jobs skipped as usual.
- The `Gates` step on both legs: `SELFTEST: PASS 820/820`, `TOTAL_FAIL=0` (both legs).
- Package `ok`: ubuntu `Test` 15 ok + `Race` 6 ok (adapters / chain / console / gates / guard / tickets); windows `Test` 15 ok; `FAIL` 0.
- The backfill commit (this section plus the ledger completion-record commit/run backfill) follows this evidence capture and is pushed right after; its own run adds no further commit.

DOCS: DONE
