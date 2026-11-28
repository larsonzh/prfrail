# DR-FIX reassessment record (the P99 `OB-TRIAGE-ASSESSMENT` companion report)

> Slice: `OB-TRIAGE-ASSESSMENT` (P99). Date: 2026-11-29. Judge = (7) (ruled inside the S-tier final-review round, section 12.2); transcribed and landed by the master. This report is the CN-authoritative mirror pair; `_EN` is strictly position-isomorphic to CN.

## 1. Background and caliber

- The reassessment clause = section 12.2: judge = (7); anchor = running G6/G7 against the DR-FIX commits, **a red verdict counts as catchable**; the OB-14 symptom column records 2 classifiable items (A1 ledger-metadata class / C1 review-bundle-completeness class).
- The reassessment point = whichever of `GATES-G1G5` (v1.36) and `GATES-TIGHTEN` (v1.33) completes first - both have arrived.
- Mechanical anchor: `--check=G6` and `--check=G7` run against the five-commit DR-FIX chain (`ff259b2` / `9f68a52` / `1b01115` / `c8889dd` / `d6592e9`) with `--scope=range:<c>^..<c>`; the raw stdout is archived in the evidence package `03-mech/` (each file starts with `# exit=<code>`).
- **Executed-set delta disclosure**: ruling C.1 names three commits (`ff259b2` / `9f68a52` / `1b01115`); execution covers five (also `c8889dd` = the OB-14 registration and `d6592e9` = the evidence and DR-ledger closure) - both belong to the DR-FIX commit chain and were included to complete the reassessment surface; the judged standing of the ruling-named commits is unchanged.

## 2. Mechanical readings

| Commit | Content | G6 | G7 |
|---|---|---|---|
| `ff259b2` | the fix body (.go) | exit=0 TOTAL_FAIL=0 | exit=0 (no report in scope) |
| `9f68a52` | ledger write-back | **exit=2 UsageError** (no language tag in the files of that era) | exit=0 (no report in scope) |
| `1b01115` | the pilot report pair | exit=0 (scanned 454) | **exit=1 TOTAL_FAIL=2** (G7-a artifacts block missing + G7-f sixstage missing) |
| `c8889dd` | the OB-14 registration | **exit=2 UsageError** (same cause) | exit=0 (no report in scope) |
| `d6592e9` | evidence registration | exit=0 (scanned 56) | **exit=1 TOTAL_FAIL=2** (G7-a + G7-f) |

## 3. The (7) ruling verbatim

1. **C1 (review-bundle completeness) = catchable (counts 1)**: G7-a/G7-f turned mechanically red on both `1b01115` and `d6592e9` (`TOTAL_FAIL=2`), directly pinning the "report without an artifacts block / missing sixstage => missing evidence chain" class of findings; the section 12.2 anchor literal "a red verdict counts as catchable" is satisfied.
2. **A1 (ledger-metadata class) = not counted (0)**: G6 raised UsageError exit=2 on the two ledger commits (`9f68a52`/`c8889dd`) - **the criteria never ran** (the files of that era carry no language tag, so the run is fail-closed refused), not "ran and did not turn red"; no G6 turned red across the whole five-commit chain. Reasons: (1) the section 12.2 anchor literal requires "turns red" and a UsageError does not satisfy it; (2) the anchor is designed to "avoid subjective judgment" - counting "criteria did not run" as "catchable" needs the counterfactual "G6 would surely turn red if it ran", exactly the subjective caliber the anchor excludes; (3) the "missing language tag" a UsageError surfaces and A1's "in-document self-conflict / status-tense" are different categories and cannot be swapped. **This is a new fact not covered by ruling C.4 and must be reported truthfully.**
3. **Recomputation**: catchable = 1 (C1); the self-capture rate = (2+1)/5 = **3/5 = 60% < 3/4 => not reached**. It hits C.4's "only 1 red => 3/5 not reached => stop and escalate to the user, no second exemption".
4. **Dual-track articulation**: the pilot has been deferred 25 times (OB-128) and no new pilot has closed, so this reassessment runs in the **record-item** caliber and does not declare the pilot passed; per C.4 this slice should stop and report to the user at (10). Items to report: (1) the ruling conclusion and the ten readings (1 red + 1 UsageError); (2) the UsageError caliber ruling (if the user rules "criteria not run may also count" => 2/2 red => 4/5 reached and no rollback triggered; the user must explicitly break the "turns red" literal); (3) whether the section 12.2 rollback path's three options (suspend this directive / T027 back to v3.1 / suspend other activities) trigger, or per the dual-track rule (3) merge into one ruling at the new pilot's closure; (4) the follow-up pilot arrangement (the next slice starts as `[PILOT]` or keeps the deferral registration). Minimum supplementary reading set (if re-verification is needed): a **manual per-row recomputation** of the then-added ledger rows of `9f68a52`/`c8889dd` with the current G6-1/G6-2 (non-mechanical anchor, corroboration only).
5. To be landed by the master's transcription: `dr-fix-reassessment{,_EN}.md` + the section 12.4 OB-14 disposition column (this ruling verbatim).

## 4. The user ruling (2026-11-29, verbatim)

1. UsageError caliber = option (a): keep the section 12.2 literal "a red verdict counts as catchable". A UsageError (criteria not run, fail-closed refusal) does not count as catchable, so the 3/5 not-reached self-capture rate stands. Option (b) is not adopted: counting "criteria did not run" as "catchable" would break the frozen section 12.2 literal and import subjective judgment, exactly what the "avoid subjective judgment" sentence excludes; the assessment-slice boundary of this slice forbids changing rule text. The UsageError is recorded truthfully in this report and in the OB-14 disposition-column note (the historical commits predate the lang:zh language tag, so G6 cannot run - a structural limit of the reassessment anchor), neither hidden nor dressed up.
2. Rollback path = not triggered for now, run per the section 12.2 dual-track rule (3): the reassessment point precedes the closing of the deferred new pilot, so the reassessment merges into one ruling at the new pilot's closure (the reassessment point is not revoked). This reassessment runs record-item first: register the 3/5 not-reached reading + the UsageError fact + the merge caliber; no pilot-pass declaration, no directive suspension, no v3.1 restoration, no suspension of other activities. Merge-ruling rule: (1) the new pilot meets all metrics => the directive counts as pilot-passed and this reassessment turns into a record item; (2) not met => the rollback path executes with the merged ruling (no second exemption).
3. Follow-up pilot arrangement = keep deferring (the 26th time, registered at the next slice's step 0). Reason: the queue is empty, the pre-S2 reassessment is blocked until S2 enforcement, there is no startable object satisfying the section 12.1 pilot-selection standard, so no [PILOT] is forced. The next slice (the pre-S2 reassessment or the first S2-era slice) must evaluate at stage (1) whether it meets the pilot-selection standard; if yes it starts as [PILOT] and declares quantitative metrics.

## 5. Conclusion and ledger landing points

- **Reassessment executed (2026-11-29)**: judge = (7); ten mechanical-anchor readings; catchable = 1 (C1), one UsageError class (A1 not counted); self-capture rate = 3/5 < 3/4 => not reached.
- **Rollback path not triggered for now**: per the section 12.2 dual-track rule (3) it merges into one ruling at the deferred new pilot's closure (the reassessment point is not revoked); this reassessment runs record-item first and does not declare the pilot passed.
- **The pilot deferral continues to the 26th time** (registered at the next slice's step 0).
- Ledger landing point: the section 12.4 OB-14 disposition column gained this conclusion (date / judge / reading / merge caliber / UsageError note).

- ⑥ skipped: this slice is an assessment slice touching no criterion-implementation file; confirmed by (7) (the P72 precedent).

## 6. artifacts

```artifacts
docs/validation/dr-fix-reassessment.md	repo
docs/validation/dr-fix-reassessment_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/01-arch/01-arch-assessment.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/02-ruling-stop1.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/02b-ruling-reassessment.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-c8889dd.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-d6592e9.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-ff259b2.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-1b01115.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-9f68a52.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-c8889dd.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-d6592e9.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-ff259b2.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-1b01115.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-9f68a52.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/04-reviews/05-pre-review-r2.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/input-list.md	repo
```
