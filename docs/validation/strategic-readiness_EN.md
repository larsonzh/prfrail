# P104 `STRATEGIC-READINESS` Strategic Readiness Assessment (assessment type · M tier)

> Slice: `STRATEGIC-READINESS` (P104). Date: 2026-11-30. Tier: `[SLICE]`. Control: DeepSeek V4.1 Flash (High); ⑦: GPT-6.2 Sol Max (1+3) + Gemini 4 Neon Extra High (cross 1) + Gemini 4 Carbon High (e2 = 1). Status: assessment complete (not committed).

## 1. Conclusion Summary

- WP1: the ledger table column-count drift audit produces a plan only - the scanning rules are aligned clause by clause with G1-a item 2, and the run reports 100 drift entries, 36 hit documents and the `4/7/+3` reproduction of OB-138, with root causes grouped as RC-1 to RC-5 and no line touched.
- WP2: the preferred candidate for the first `[PILOT]` pilot is OB-59 (CLI contract gap), concluded as "preferred candidate (pending verification)"; N-1 to N-4 must be settled first, and both the "no pilot can start" verdict path and the two lists (reopen triggers / admission evidence) are given.
- WP3: the recommended S2 sequence is "pilot → enforcement pre-verification → pre-S2 re-review"; the hard constraints are only H-1 / H-2 / H-3, and the ordering advice S-1 to S-3 is left to the user's ruling; the gate table is untouched and the argument is implemented nowhere.
- All five stop-point 1 rulings (a-e) are adopted, with e2 = 1; this slice changes no rule text, criterion, code or drift line.

## 2. WP1 Ledger Table Column-Count Drift Audit (Plan Only)

**Rules (G1-a item 2)**: escaped `\|` is removed before counting; a table block's baseline is its first separator row (each cell, after trimming, is 3+ hyphens with optional alignment colons), otherwise the block's first row; inside `~~~` fences and backtick fences, lines starting with `|` do not take part in block detection; each row's column count is compared with the baseline through `cellCount` (split on `|` after removing `\|`, then drop the leading and trailing empty segments), and any inequality is a drift row.

**Scope and exclusions**: live documents under `docs/` (`docs/` root, `docs/t027/`, `docs/validation/*`); `docs/validation/evidence/**` (frozen history packages, OB-79) and `tmp/**` (ignored, not delivered) are excluded.

**Hard boundary**: this slice lists plans only and touches no line - every drift line receives a repair option, and existing lines (including OB-138) keep their bytes.

**Measured readings**: the scan covers 505 Markdown documents (③'s first run was 503; the difference of 2 is this report inspecting itself), reports 100 drift entries and 36 hit documents with distribution A=34 / B=58 / C=8, exit code 1 (drift present). OB-138 has one entry each on CN / `_EN`: `baselineCols=4`, `rowCols=7`, `delta=+3`, `pipesRaw=8`, `pipesAfterUnescape=8`, `fixOption=A`. The exclusion set yields 0 hits.

**OB-138 wording ruling**: the G1-a `cellCount` measured `4/7/+3` is authoritative; `4/9/+5` is a withdrawn initial expectation (the "pipes + 1" mix-up) and is no longer a criterion reference.

**RC-1 to RC-5 root-cause table** (Carbon table one, links removed):

| Group | Entries | Documents | Representative lines | Repair |
|---|---|---|---|---|
| RC-1 separator rows carry more cells than the header (the baseline is replaced and compliant rows are reported as collateral) | 55 | 5 | `docs/validation/directive-carrier-adjust.md:5`, `docs/validation/gates-ci-perf.md:9`, `docs/t027/CHECKLIST_v63_EN.md:136` | C: repair only the extra cell in the 9 separator rows; the 55 collateral entries stay untouched |
| RC-2 a blank line splits the block so the short first row becomes the baseline without a separator row | 8 | 2 | `docs/DELIVERY_DIRECTIVE.md:1008-1011` | C: delete the in-table blank line and pad the short first row (both languages) |
| RC-3 a bare pipe inside a code span splits a cell | 34 | 28 | `docs/DELIVERY_DIRECTIVE.md:1264` (OB-138), `docs/t027/B3A_RIG_DESIGN.md:128` | A: escape the offending pipe as `\|` (each of the paired pipes in `:128` escaped one by one) |
| RC-4 data rows carry structural extra columns | 2 | 2 | `docs/validation/agentrunner-prod-patch.md:26`, `_EN:26` | C: drop the duplicated trailing cell |
| RC-5 two records pasted on one line with a double pipe | 1 | 1 | `docs/t027/A6_PILOT_LAUNCH.md:269` | C: add a line break and split back into two records |

**Caveat on the readings**: the script's per-line `fixOption` is heuristic and points at collateral lines or mislabels `B` on 66 entries (RC-1 55 + RC-2 8 + RC-4 2 + RC-5 1); clearing the ledger follows the root-cause repair, never the raw CSV column applied to compliant lines.

**Re-runnable command**: `node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js`; exit codes 0 = no drift, 1 = drift present (files written), 2 = usage or environment error; output `tmp/P104-STRATEGIC-READINESS/table-cols.csv`. The script is a one-off audit tool and does not enter the change set.

## 3. WP2 Selection Assessment for the First `[PILOT]` Pilot

**Eight dimensions** (✓ met / △ partly met / ✗ not met / — not applicable): ① medium complexity; ② behavioural change; ③ real gates; ④ real review; ⑤ cost controlled; ⑥ high risk avoided; ⑦ pure documentation avoided; ⑧ reachability (prerequisite dependencies cleared). Dimension ⑧ is new in this slice: §12.1 does not list it, but the unreachability of OB-21 and v87 §4 "the requeue entry = dependency cleared" show that reachability is a factual blocker, sharing its source with the §5.0 dependency check.

**Candidate coverage**: all 11 non-terminal entries of §12.4 enter the table with no omission; OB-120 is a consumed item (settled in v1.61), layer 3 is an empty set (v87 §4), and the snapshot §6 predictions are judged not applicable as a scheduled item / an open item / an assessment.

**Scoring conclusion**: the preferred candidate is OB-59 (CLI contract gap: always write the sub-report), concluded as "preferred candidate (pending verification)"; ②④⑥⑦ are ✓ while ①③⑤⑧ are △. The rest: OB-21 (real AT-23 candidate leg) is ✗ on ⑧, OB-75 offers no in-repo mechanical criterion, OB-19 hits the pure-documentation exclusion, OB-69 is a review input item, and OB-7 / 10 / 33 / 107 / 111 / 147 are governance or criterion items.

**N-1 to N-4 checklist**: N-1 remaining production writer (name the file:line and the failure consequence; if it cannot be named, the gap may already be closed by an earlier slice); N-2 executable acceptance (whether existing tests cover it and which falsifiable assertion is added after closure); N-3 scope and cost (whether CONTRACTS / schema / fixtures move, and whether the budget-doubling condition of §12.1 is triggered); N-4 reachability blocker (whether the residual gap falls entirely inside the S2 blocker domain of ADR-045 - if so, ⑧ becomes ✗ and it may not be a pilot).

**Supplement to ruling b**: the "DR-2 + DR-3 repair slice" quoted in §12.1 has expired and been settled; it re-enters no candidate set (DR-2 was repaired and verified by DR-FIX on 2026-09-22).

**DR-FIX re-review and the merged ruling**: the DR-FIX re-review (2026-11-29) scored a self-capture rate of 3/5 on the fixed denominator, below ≥ 3/4, so rollback is not triggered; under §12.2 dual-track ③, the conclusion merges into the single ruling at the close of the next pilot - full compliance means the directive is treated as passed by pilot and the re-review becomes a record item, otherwise the §12.2 rollback runs with the merged ruling and no second exemption.

**Verdict when no pilot can start**: when the four checks are unsettled or dimension ⑧ falls to ✗, the verdict is "no pilot can start at present", and the 30th deferral registration (OB-153) stays in force; the two lists are kept separate as follows.

- (i) Reopen triggers (they reopen the assessment only, not admission): T-1 real S2 enforcement integration; T-2 substantive progress on candidates or assembly; T-3 the user names a new candidate or slice.
- (ii) Pilot admission evidence (every applicable item met; one missing item blocks `[PILOT]`): A-1 the candidate really starts (evidence by candidate type); A-2 assembly gap closed when assembly is a dependency; A-3 same-turn user authorization with declared metrics; A-4 budget doubled for the scenarios §12.1 names (e.g. B4 · AT-23); A-5 re-scored on the eight dimensions with a written trace.

## 4. WP3 S2 Handover Roadmap (Argument Only)

**Input facts**: S-G1 not passed (Q2=(a) on the literal criterion, ADR-046); S-G8 blocked until S2 enforcement integration (ADR-045); ADR-047 = `COMPENSATED`, with F1–F8 closure resting on v87 §4 and the P85 closure assertion (the P83 report is a stage-level `PARTIALLY CLOSED`); S-G5 is approved in step one with step two after S2 (ADR-046 Q10=(C)); the queue is empty (v87 §4).

**Hard constraints (H group)**: H-1 (ADR-045) the re-review follows enforcement - unblocking S-G8 and re-reviewing S-G1 both depend on real enforcement integration and candidate assembly; H-2 (ADR-046 Q10=(C)) S-G5 step two and S-G7 follow S2, and the approval of step one must not be read as an S1 Exit pass; H-3 (§12.1 / §12.2) an unpassed pilot forbids claiming the directive is verified, and ≥2 deferrals escalate to the user slice by slice.

**Recommended ordering (S group, subject to the user's ruling)**: S-1 the pilot precedes S2 - S2 is a large behavioural-change stage and §12.1 says to avoid it as a pilot, so an independent business slice should finish the pilot first; S-2 the rejected ordering and its consequence - putting the pilot after S2 makes rollback most expensive, and re-reviewing before enforcement leaves S-G8 undecidable, though an independent medium-risk business slice after S2 stays within §12.1; S-3 the recommended order = pilot → enforcement pre-verification → pre-S2 re-review, with only H-1 / H-2 / H-3 as hard constraints.

**Pre-S2 re-review preconditions (six)**: ① real enforcement integration (the ADR-044 Sandbox interface was pulled forward to S1; verification stays in S2); ② P79 + P83 / 84 / 86 / 85 security remediation closed and F1–F8 closed (source = v87 §4 and the P85 closure assertion); ③ ADR-047 = `COMPENSATED` maintained; ④ the `s1-exit{,_EN}.md` gate table untouched; ⑤ the pilot closed and the dual-track ③ merged ruling executed (advice item); ⑥ evidence shape (report pair + evidence package + three-scope readings).

**Risk and the S2 freeze point**: a failed pilot triggers the §12.2 rollback and hits S2 in a chain, so the "S2 freeze point on pilot failure" is pre-set - S2 keeps only the completed enforcement pre-verification output and opens no further stage until the user rules; if the user puts the pilot after S2, the freeze point becomes "a failed pilot freezes the later S2 stages", and S2 itself is never used as the pilot.

**Decision points (D-1 to D-6)**: D-1 settle N-1 to N-4 first, then decide whether OB-59 becomes a pilot with declared metrics; D-2 accept the merged pilot / DR-FIX ruling; D-3 scope and approval of the S2 enforcement pre-verification slice; D-4 schedule of the pre-S2 re-review; D-5 the S2 freeze / rollback point on pilot failure; D-6 schedule of S-G5 step two and S-G7.

**Boundary**: the gate table is untouched; this paper argues and implements nothing, adds no ADR and changes no §12 clause.

## 5. Boundary and Compliance

- Assessment-type boundary: plans and arguments only; no rule text, criterion, code or drift line changes.
- `tools/gates/**`, `internal/**`, `ci.yml`, workflows, `docs/CONTRACTS.md`, `schemas/` and fixtures are untouched.
- No drift line is repaired (OB-138 included).
- No commit or push was executed during the assessment phase itself; this slice's commit and CI facts are registered in §7 and §9.
- Temporary files stay under `tmp/P104-STRATEGIC-READINESS/` and never enter the change set.
- S2 is argued, not implemented; the `s1-exit{,_EN}.md` gate table is untouched.

## 6. Review and Scan Record

- ⑤ pre-review r1 (DeepSeek V4 Pro): `PRE-REVIEW: PASS`, 4 Low items (OB-138 expectation wording, repair-option precedence, separator-row attribution, exclusion-set case sensitivity), all remediated.
- ⑥ independent scan (MAI Code 2 Flash), four rounds: r1 and r2 returned FINDINGS and r3 converged to a pass; the first three rounds reported the exclusion-rule case sensitivity, the ADR-047 conflation with the three-state evidence, and two Low items (`hasEscape` classifying too broadly, the verify record keeping the pre-remediation readings). Round 4 is the mechanical re-review round authorized by the user in the same turn on 2026-12-01 (scoped to this slice only and never a precedent); it output the ⑥ independent-scan conclusion line PASS with no SEVERITY row; the previous round r3's final message carried 2 Low items yet concluded PASS, a §7.2.2 conclusion-line consistency contract conflict, so one round was added under that authorization.
- ⑦ Sol, four rounds (GPT-6.2 Sol Max): r1 to r3 returned FINDINGS (r1 = 4 Medium + 4 Low), r4 returned `RE-REVIEW: PASS`.
- ⑦ Neon cross-review (Gemini 4 Neon Extra High): the cross-review returned FINDINGS (4 Medium + 1 Low), all remediated.
- ⑦ Carbon document tier (Gemini 4 Carbon High, e2 = 1): the long read passed and supplied the WP1 root-cause grouping and the WP2 conclusion-strength ruling.
- GLM batch assist, two batches: BATCH-1 passed; BATCH-2 carried one gap (the draft lacked measured readings) which was backfilled and re-read as consistent.

## 7. Mechanical Readings and Gates

- WP1 scan basis: 505 Markdown documents (the first scan counted 503; the 2-document gap is this report inspecting itself), 100 drift entries, 36 hit documents, distribution A=34 / B=58 / C=8.
- SELFTEST: `820/820` (this slice does not touch `selftest.js`).
- Three scopes: `--all --scope=index` / `tree` / `ci` all report `TOTAL_FAIL=0`.
- The directive pair is equal in all six shapes; numstat symmetry: the directive pair at 3/1 versus 3/1 and the ledger pair at 22/0 versus 22/0.
- Commit and CI: main commit `111afaf`; CI run `46553644017` green on both legs, hard evidence = `SELFTEST: PASS 820/820`, `changed=26`, `TOTAL_FAIL=0` on each leg.
- The evidence package carries 18 payloads whose hashes match `SHA256SUMS.txt`.
- OB-153 and v1.89 sit at the same position in CN / `_EN`, both four-column, and the first status word belongs to the G6-6 closed set.

## 8. Deviation and Cost Accounting

- R = 0: every ⑤ / ⑥ / ⑦ round stayed inside its quota and counts as a review-loop round, not R.
- §5.1 temporary-file D = 3 (final upper bound; user ruling 2026-12-01: all three are self-healed, registered only, no extra penalty):
  - D-1: `%TEMP%\p104-scan.txt` (scan exit-code capture, deleted in the same round after reading, with a readback);
  - D-2: an 8b role temp script landed at the `tmp/` root (self-reported, deleted in the same round, readback absent);
  - D-3: `%TEMP%\p104-ci.log` (CI log capture, deleted after reading, readback absent).
  None entered the repository or the staging set; from that ruling on, a fourth violation in this slice no longer qualifies for the self-heal tier.
- Probes: 0.
- OB-37 meta-rule registration (⑥ round 4): ruling person = the user; date = 2026-12-01; reason = the ⑥ r3 output violated the §7.2.2 consistency contract (a SEVERITY row ⇔ conclusion FINDINGS), so one mechanical re-review round was needed to close it; basis = the user's 2026-12-01 stop-slice ruling as written (option A). Nature: beyond the literal §7.5 "⑥ ≤3" standard and equally beyond the literal e3 "no round may be added"; a direct user ruling that must not serve as a precedent, registered under the OB-37 meta-rule.
- Per-loop rounds: ① 1, ② 1, ③ 1, ⑤ 1/1, ⑥ 4/4 (authorized round), ⑦ Sol 1+3, Neon 1, Carbon 1, GLM 2, ⑧a 1.

## 9. Next Step

- Commit and CI: main commit `111afaf` pushed to origin (`fca728a..111afaf`, SSH only); CI run `46553644017` green on both legs (hard evidence in §7).
- Backfill: this commit is the §11.2 docs-only backfill (commit id, run id and D=3).
- Pilot handover: if the user rules to open OB-59, the starting slice must run as `[PILOT]` and declare the metrics up front (self-capture ≥ 3/4, ③ ≤ 2, ④ ≤ 2, ⑦ invalid rounds 0, controller fallback ≤ 3, user-found omissions 0).

**Evidence package payloads (`artifacts`)**:

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/strategic-readiness.md	repo
docs/validation/strategic-readiness_EN.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/00-briefing.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/input-list.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/freedom-list.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/01-arch/01-arch-design.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/01-arch/02-assessment-draft.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/02-stop1-candidates.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/03-ruling-stop1.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/06-scans-all-rounds.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/06-scan-r4.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/07-sol-all-rounds.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/07-neon-cross.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/07-carbon-long.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/batch-glm.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/scan-table-cols.js	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/table-cols.csv	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/table-cols.json	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/03-verify.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/MANIFEST.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/SHA256SUMS.txt	repo
```

**⑥ independent scan, final round, verbatim transcription (`sixstage`)**:

```sixstage
## Section A 扫描范围与方法
只核验指定的 `pickFixOption`、Low#2 更正段和 §7.2.2 原文，依据已提供的机械读数复核。

## Section B
无

## Section C 与准则条款的对照
Low#1 已整改：仅 `line.includes('\\|')`置位转义，并附加 `info.delta > 0`；行内代码管道另有独立判定。Low#2 已补齐 `exit 0` 清洁夹具证据，且分布未变。格式、结论闭集和严重度口径均符合契约。

## Section D 边界与越界风险
若删掉 `delta > 0` 守卫，短行可被误归 A；若恢复任意反斜杠判定，旧逻辑可引入假阳性。未覆盖运行态并发、脚本后台落盘及报告外其他文件。

## Section E 我无法验证的部分
未自行重跑，也无法验证本轮之外的运行时波动。若清洁夹具实际退出非零、代码恢复旧判定或机械读数不一致，即推翻 PASS。

INDEPENDENT SCAN: PASS
```

> Gate note: the readings in §7 are snapshots taken at the ⑥ scan; after the authorized round 4 re-review the `sixstage` fence body carries no severity row and concludes PASS, so G7-f's "severity row ⇔ FINDINGS" face is consistent; G7-b's staging precondition still requires the paths declared in `artifacts` to be `git add`ed first.
