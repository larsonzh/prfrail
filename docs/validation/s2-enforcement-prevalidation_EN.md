# P106 `S2-ENFORCEMENT-PREVALIDATION` Verification Report (Assessment · M tier)

> Slice: `S2-ENFORCEMENT-PREVALIDATION` (P106). Date: 2026-12-01. Tier: `[SLICE]` · M tier. Controller: DeepSeek V4.1 Flash (High tier). Status: assessment complete (⑧a first draft; not committed).

## 1. Conclusion summary

- Item-by-item conclusions for the six prerequisites: ① real enforcement wiring = `blocked` (H-1); ② security-remediation closure and F1–F8 closure = `pass`; ③ ADR-047 = `COMPENSATED` maintained = `pass`; ④ zero changes to the gate table = `pass`; ⑤ pilot closeout and double-track ③ merge determination = `blocked` (H-3); ⑥ evidence shape = `blocked + note`.
- Contract-side OB-59 design: recommend **C (keep fail-closed until S2) as the landing point, A (probe-side report injection) as the handover design, and B (consumer-side semantics adjustment) excluded**; **design only, no implementation**, with zero changes to `CONTRACTS{,_EN}.md`, `schemas/` and the contract fixtures.
- Anchor calibration: the design note carries four substantive drifts — pilot selection standard `1080 → 1082`, the S-G8 status line of `CHECKLIST_v87` `145 → 142`, a paragraph offset for the four write points of `tools/agent-stub/main.go`, and the OB-154 location `1186 → 1281`; the body of this report uses the calibrated values throughout, and the drift facts are recorded as they are.

## 2. Goal and scope

Answer the part of the six prerequisites in §4 of the P104 report that is "verifiable on the S1 side and left to the S2 domain for re-evaluation", and produce the contract-side design for the OB-59 CLI contract gap (three-direction comparison + recommendation + falsifiable-assertion design).

Scope is limited to `docs/`: the directive pair, the ledger pair, this report pair and the evidence pack. No contact with `internal/**`, `tools/gates/**`, `schemas/`, contract fixtures, workflows or the `s1-exit{,_EN}.md` gate table (S-G1…S-G8 zero changes); no real CLI assembly (ADR-045 domain); no new ADR; no commit / push.

## 3. Item-by-item review of the six prerequisites

| # | Prerequisite | Conclusion | Domain | Unlock condition |
|---|---|---|---|---|
| 1 | real enforcement wiring | `blocked` | S2 | H-1 |
| 2 | security-remediation closure and F1–F8 closure | `pass` | S1 review | — |
| 3 | ADR-047 = `COMPENSATED` maintained | `pass` | S1 review | — |
| 4 | zero changes to the gate table | `pass` | S1 execution | — |
| 5 | pilot closeout and double-track ③ merge determination | `blocked` | S2 | H-3 |
| 6 | evidence shape | `blocked + note` | S2 (shape template executable in S1) | Self-produced by the pre-S2 re-evaluation (blocked by both H-1 and H-3, see §9) |

**Item 1 (`blocked` · H-1)**: ADR-044 already ruled that the `Sandbox` interface moves forward from S2 to S1 (`docs/ADR_REGISTER.md:55`), with the attached conditions (a) interface and call sites land in the same slice, (b) dead-code prohibition disposition precedes or shares the slice, (c) the implementation report states in writing that "segment B does not unlock S-G1/S-G8"; P73 `T027B-ADMISSION` closed (`docs/t027/CHECKLIST_v87.md:85`). ADR-045 ruled that "end-to-end real CLI cannot start yet; S-G8 stays blocked until S2 enforcement wiring" (`ADR_REGISTER.md:56`), and the S-G8 status line is at `CHECKLIST_v87.md:142`. **H-1 unlock**: only after S2 enforcement real wiring and real candidate assembly complete may S-G1 be re-evaluated and S-G8 unlocked.

**Item 2 (`pass`)**: the terminal-state primary anchors are "all of security remediation F1–F8 closed" at `CHECKLIST_v87.md:131` and "the ADR-047 rollback clause no longer blocks" at `:150`. The P79 / P83 / P84 / P86 / P85 stage rows (`:94`–`:98`) serve only as provenance; the "partially closed" wording there is a stage-time conclusion and must not be read as the terminal state.

**Item 3 (`pass`)**: the status column of `ADR_REGISTER.md:58` keeps `COMPENSATED` (decider = user; date = 2026-11-20; reason = compensation obligation fulfilled), and the compensation obligation was fulfilled by P79 with the report archived. This slice does not change that file.

**Item 4 (`pass`)**: the gate-table anchor is the nine rows under `docs/validation/s1-exit.md:48` (`:52`–`:60`); the P71 applicability note at `:62` pins the row names, row count and status determination, all unchanged. This slice proves zero contact mechanically through the diff path set of ⑨.

**Item 5 (`blocked` · H-3)**: the pilot selection standard is at `docs/DELIVERY_DIRECTIVE.md:1082`, the deferred companion ② is at `:1100`, the double-track priority rule ③ of §12.2 is at `:1108`, and a DR-FIX re-evaluation missing 3/5 is merged under double-track ③ (`:1133`); the D-1 ruling note of the OB-59 entry is at `:1186`. **H-3 unlock**: an independent business-behaviour-change slice must start as `[PILOT]` with all metrics meeting the bar, and the re-evaluation joins the same determination. This slice is docs-only and must not serve as a pilot itself.

**Item 6 (`blocked + note`)**: the shape template is pinned by the P104 / P105 evidence packs (`MANIFEST.md` + `SHA256SUMS.txt` + the report pair + three-scope readings); the body of the re-evaluation evidence can only be self-produced by the pre-S2 re-evaluation ⇒ S2 domain. note = this slice itself is delivered in the same shape, serving as live evidence that "the shape remains usable".

## 4. Contract-side OB-59 design

### 4.1 Fact baseline

The A6 section of the contract (`docs/CONTRACTS.md:263`) already carries the constant-write semantics (write a 0-byte empty file when there is no child process, write one line with one pid when there is a child process, and if interrupted before writing or the write fails the report may be missing and the behaviour is fail-closed), the three-state semantics and the mutual-inference prohibition (missing ≠ empty), as well as "the file name is a pinned stub convention, and the file name must be re-evaluated when wiring in a real CLI candidate, while the constant-write and empty-file semantics stay unchanged".

Write-side status quo: `tools/agent-stub/main.go:144-146` (the constant-write call site inside `execute()`), `:183-187` (`Start()` failure writes an empty report and returns 5), `:189-194` (pid-list write failure kills the child process, returns 6, leaves a missing report), `:268-272` (`writeEmptyChildPIDReport()` write failure exits 11). P46 `CONTRACTS-QUOTA-ALIGN` has closed that side (`docs/validation/contracts-quota-align.md:52-55`), and path D `internal/adapters/ai_probe_copilot.go` is unchanged (`:57`).

The four consumer readers agree on the three states (closed by OB-110): `internal/adapters/agent_runner_run.go:319` (three-valued return of `readAgentRunnerChildPIDs`), `:261` (`agentRunnerVerifyTreeGoneWith` returns immediately on missing without polling), `internal/adapters/agent_runner_evidence.go:36/:79/:163-164/:351/:359/:369-371`; harness mirrors `tools/b4-e2e/ports.go:367/:511`, `postflight.go:222`, `runmap.go:90`.

Residual gap: the production path (the `AgentRunnerPinnedCLIRun.Run` orchestration at `agent_runner_run.go:44-56` plus the production mirror at `internal/console/runtime_agent.go:1350`) has no report-writing entry, so the write obligation nominally still rests with the candidate CLI itself ⇒ when a real candidate writes no report, the production positive chain judges `uncertain`.

### 4.2 Three-direction comparison

| Direction | Change surface | Falsifiable-assertion design | Risk | Conclusion |
|---|---|---|---|---|
| A probe-side report injection | Write point = inside the `Run` orchestration of `agent_runner_run.go` (before waiting / collection); zero changes to the four consumer readers and the harness; zero changes to the contract text | A-pos: when the production path spawns no child process, a 0-byte `stub-child.pid` exists in the evidence directory (exists + size 0) and tree verification returns true — the current code must go red (missing ⇒ `present=false` ⇒ tree verification false) and turns green after implementation; A-neg1: write failure or pre-write interruption ⇒ missing report ⇒ still fail-closed judging `uncertain`; A-neg2: an empty report must not be read as "never written" (three-state regression) | Covers only child processes spawned directly by prfrail; lower-level processes are outside the injectable surface; handing the writer role from the candidate CLI to prfrail may touch the A6 writer semantics (protocol first); no real traffic inside S1 ⇒ a write path with no caller | Design adopted, implementation deferred |
| B consumer-side semantics adjustment | Change the A6 three-state semantics and the mutual-inference prohibition, and synchronise the four readers and the harness | No falsifiable assertion can be defined before the contract changes; if "missing ⇒ no child process" is relaxed directly, A-neg1 fails immediately | High: revokes the four-reader consistency of OB-110, weakens fail-closed, and conflicts with the ADR-046 blocking-strength retention requirement | Not recommended (only the evaluation conclusion enters the report, left to S2) |
| C keep fail-closed until S2 | Zero changes: contract, write side, consumer side and harness all untouched | C-pos: existing three-state tests and the reader-consistency regression stay fully green; C-neg: the fact that the production side has no write entry continues to hold and is recorded | Medium-low: if A is still unimplemented when S2 wires in, the first real run has a blank window on "who fulfils the constant write" | **Adopted as the landing point** |

### 4.3 Three-state shapes and write obligations (real CLI path)

| Direction | missing (report absent) | empty (0 bytes) | non-empty (pid list) | Write-obligation owner |
|---|---|---|---|---|
| A | evidence gap ⇒ fail-closed `uncertain`, must not be mutually inferred with empty | truly no child process | parse pids line by line (prfrail injects its directly spawned child processes) | prfrail probe / adapter side (a failed write means missing) |
| B | redefined as "no child process", or a new degraded state is added | weakened as on the left | as on the left | defined by the new semantics after the contract is rewritten (not designed in this slice) |
| C | evidence gap ⇒ fail-closed `uncertain` | truly no child process (provable only on the offline stub path) | parsed line by line (provable only on the offline stub path) | keep the current A6 text: nominally the candidate CLI, with no write entry on the prfrail production side |

### 4.4 Recommendation and deferred-implementation boundary

Recommendation = **C as landing point plus A as handover, B excluded**. Basis: ① this slice is docs-only and designs without implementing; ② the production path sits in the ADR-045 blocking domain and S1 has no real traffic, so implementing A inside S1 would be a write path with no caller (the same type of conflict as the dead-code prohibition); ③ B touches contract semantics, revokes OB-110 consistency and weakens fail-closed, conflicting with ADR-046; ④ the writer handover in A requires the implementation slice to run the contract-coverage check first (§1.4 protocol first).

**Double declaration**: ㈠ this slice **designs without implementing** and produces no implementation code; ㈡ implementation of A **forms a separate implementation slice and re-passes the §1.6 tiering**, and this slice touches neither `CONTRACTS{,_EN}.md` nor `schemas/` nor the contract fixtures (mechanically proven by the diff path set of ⑨).

## 5. Risks and the mechanical check list

| Risk | Level | Mitigation |
|---|---|---|
| R-1 semantics misalignment (a stage row read as the terminal state) | Medium | Terminal state uses `CHECKLIST_v87.md:131/:150` as the primary anchor; stage rows are provenance only; ③ re-verifies item by item |
| R-2 A read as already-authorized implementation | Medium | Double declaration in section 4.4 + freedom-list F-3 / F-6 |
| R-3 gate table touched collaterally | Medium | ⑨ dedicated check: zero occurrences of `s1-exit{,_EN}.md` in the diff path set |
| R-4 false positives from new CJK characters and numerals with measure words | Medium | Pre-check before landing; rewrite on any hit instead of widening the whitelist |
| R-5 bilingual six-shape / numstat asymmetry | Medium | Re-run the mirror comparison after each landing round |

Mechanical check list: bilingual six-shape equality; numstat equality pair by pair; boundary zero-contact whitelist; gate-table zero-change dedicated check; G4b `unknown=[]`; `SELFTEST` 820/820 unchanged; three-scope `TOTAL_FAIL=0`; OB-155 registration slot and four-element check.

## 6. Review and scan record

| Ring | Carrier / model | Round | Conclusion | Disposition |
|---|---|---|---|---|
| ⑤ r1 | `deep-reasoner` / `DeepSeek V4 Pro (deepseek)` | 1/2 | `PRE-REVIEW: PASS` | 1 Low (⑨ tense wording) + 3 Info; the Low and one Info were fixed, the other 2 Info recorded as they are |
| ⑥ r1 | `independent-reviewer` / `MAI Code 2 Flash (copilot)` | 1/3 | `INDEPENDENT SCAN: FINDINGS` | 2 Medium: `SHA256SUMS.txt` hash drift and stale tense in the P106 ledger section; both fixed in the same round |
| ⑥ r2 | same as above | 2/3 | `INDEPENDENT SCAN: PASS` | 0 findings (re-check round) |
| ⑦ r1 | `independent-reviewer` / `GPT-5.3-Codex (copilot)` | 1/3 | `FINAL REVIEW: PASS` | 0 findings; no Medium+ ⇒ re-review budget unused |

- The verbatim texts of ⑤ and ⑥ are archived in `04-reviews/05-prereview-r1.md`, `06-scan-r1.md`, `06-scan-r2.md` and `07-final-r1.md` (§13.1.13).
- ⑦ carrier note: after the stop point the first round hit 3 consecutive network failures, and the controller stopped to ask per the "no silent downgrade" discipline; on 2026-12-01 the user ruled to retry twice, and **the first retry succeeded**, so no fallback carrier was switched and no OB-37 registration was needed, with budget and tier still the regular ones.

```sixstage
## Section A
INDEPENDENT SCAN: PASS

Re-checked the P106 report, the evidence pack, the bilingual changed lines of the directive and the bilingual P106 section of the ledger. Recomputed the on-disk SHA-256 item by item and cross-checked the set and the bilingual wording manually; modified no files and performed no Git write operations.

## Section B
| # | Level | Location | Issue | Suggestion |
|---|---|---|---|---|
| — | — | — | No findings | — |

## Section C
1. The current SHA of all five payloads matches `SHA256SUMS.txt`; `MANIFEST.md`, the hash list and the actual payload set are all five items, with no extra, missing or wrong entries among the three.
2. The state of the P106 bilingual ledger already states "stop point 1 ruled", and none of the current gaps still claim the ruling is pending; CN / EN semantics agree.
3. No new drift was found in the CN / EN wording of the directive header v1.91, the §0.3 v1.91 line, the §12.4 OB-155 line and the OB-59 note. The §0.3 "stop point 1 awaiting ruling" is a step-0 time-point record and does not conflict with the current ledger state.
4. The EN report not being on disk matches this stage's expectation and is not counted as a defect.

## Section D
This round was strictly read-only: no documents modified, no gate write operations run, no commit / push. The start-up message and the early input list in the evidence keep a step-0 tense record and cannot be used to infer the current ruling state.

## Section E
CI was not re-run and post-commit gates were not executed, nor were runtime and real candidate assembly verified; the conclusion of this round is limited to the specified documents, the evidence pack and the disk-byte cross-check.

INDEPENDENT SCAN: PASS
```

## 7. Mechanical readings and gates

- `SELFTEST`: `PASS 820/820` (this slice does not change `tools/gates/**`).
- Three scopes (`--all --skip-base`): `ci` = `TOTAL_FAIL=0`; `tree` = `TOTAL_FAIL=1` (sole FAIL is `G7-b`) and `index` = `TOTAL_FAIL=1` (sole FAIL is `G5(f)`); both are expected intermediate states caused by the deliberate absence of staging.
- Bilingual six shapes: after ⑧a produces the report pair they are cross-checked item by item (line count, heading line-number sequence, bold count, pipe count, blank-line count, backtick count); the directive pair and the ledger pair were verified symmetric at ③ (directive pair `+4/-2` vs `+4/-2`, ledger pair `+22/-0` vs `+22/-0`).
- numstat symmetry: the added/deleted lines are equal pair by pair for every CN / EN file pair (re-checked at ⑨).
- Boundary zero-contact: the change path set is limited to the four directive / ledger files, this report pair and the P106 evidence pack; `s1-exit{,_EN}.md`, `CONTRACTS{,_EN}.md`, `schemas/`, contract fixtures, `tools/gates/**`, `internal/**`, `ci.yml`, workflows, `DEV_PLAN{,_EN}.md`, `ADR_REGISTER{,_EN}.md` and whitelist files have zero occurrences.
- Staging and gate convergence: per the user's execution supplement 3, staging was left to the authorized commit; after authorization exactly 17 items were staged and both `--scope=index` and `--scope=tree` report `TOTAL_FAIL=0` (`G7-b` / `G5(f)` turned green).
- Commit and CI: main commit `c2dda35` (17 paths, +914/−4); CI run `46688760759` green on both legs, hard evidence = `SELFTEST: PASS 820/820` + `GATE REPORT scope=ci changed=17` + `TOTAL_FAIL=0` on both legs.

## 8. Deviations and metering

- R = 0, D = 0; probes 0; batch assistance (GLM) 0 times (the start-up message sets no lower bound for this slice, recorded as it is); blind review not sampled.
- Anchor drift record: four line numbers in the design note do not match the disk (1080→1082, 145→142, the four write-point paragraph offsets of agent-stub (136-141→144-146, 179-183→183-187, 187-192→189-194, 260-268→268-272), 1186→1281), which is a line-number position bias when ① read the disk, not a rule or conclusion defect; ② the landing always uses the calibrated values and ③ re-checked the whole table.
- ⑦ carrier anomaly: after the stop point the first round had 3 network failures (network failures do not count as review rounds), and under the user's ruling "retry twice first" the first retry succeeded ⇒ no fallback carrier triggered, no OB-37 registration produced, no budget consumed.
- Dispatch-sheet mechanical read: this session's debug log did not yield `transcript.arguments.agentName` ⇒ the ⑩ receipt explicitly marks "not mechanically verified" per §13.2.2 and records it as a known fact.

## 9. Next steps

The pre-S2 re-evaluation remains blocked by both H-1 and H-3: the former awaits real enforcement wiring and candidate assembly, the latter awaits the `[PILOT]` slice closing with the bar met plus the double-track ③ merge determination. OB-59 hands over with C as the landing point; design A goes to an independent implementation slice, executed in the same window as the S2 enforcement wiring, or moved earlier if the user names it.

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/00-briefing.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/02-stop1-candidates.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/06-scan-r2.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/freedom-list.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/input-list.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/MANIFEST.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/SHA256SUMS.txt	repo
docs/validation/s2-enforcement-prevalidation.md	repo
docs/validation/s2-enforcement-prevalidation_EN.md	repo
```
