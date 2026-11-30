# P103 — Probe model-source hygiene and the G1-a column-count criterion (tooling slice)

> Slice: `GATES-AGENTPROBE-HYGIENE` (P103); tier `[SLICE]`; size M. Date: 2026-11-30. Kickoff HEAD = `f62f06a`; directive v1.87 → **v1.88** (MINOR). Lead = `DeepSeek V4 Pro (deepseek)` High (stop-1 ruling tier, **must not serve as precedent**). This report is the CN authoritative version and `_EN` is its strict positional mirror.
> Sources of truth: `tools/agent-probe/Invoke-AgentProbe.ps1`, `tools/agent-probe/Invoke-CandidateProbe.ps1`, `tools/agent-probe/Test-AgentProbe.ps1`, `tools/agent-probe/Test-CandidateProbe.ps1`, `tools/gates/lib/criteria/g1a.js`, `tools/gates/selftest.js`, `docs/DELIVERY_DIRECTIVE.md` §6.3, `docs/t027/REMAINING_SLICES.md` known defects table.
> Encoding: UTF-8 with BOM + LF.

## 1. Change summary

- Three deliverables: (1) OB-150 — both probes' `-Model` is made explicitly required (no default); `auto` / blank / control characters (`[\x00-\x1F\x7F]`) are fail-closed; `--model` (both scripts) and `COPILOT_MODEL` (AgentProbe deepseek branch) are single-sourced; and before any process launch (including `--version` / `--help` sampling) the model environment variables are isolated through `Invoke-WithoutModelEnv` (with `[NullString]::Value` preserving fidelity); (2) GATES-G1A-COLUMN-COUNT — `g1a.js` implements the column-count criterion scripted from §6.3 G1-a item 2; (3) step 0 completed the OB-152 registration (29th deferral of the pilot rollback path).
- Guard delta: SELFTEST 810 → **820** (T170–T179, 10 assertions); during ⑦ remediation the fixtures of T178/T179 were extended in place without changing the assertion count.
- Alongside: the ledger gained a P103 block; the directive was raised to MINOR v1.88.
- All five stop-1 rulings (2026-11-30, **must not serve as precedent**) were adopted: a = option A; b = per the design; c = raise to MINOR v1.88; d = OB-152 registration confirmed; e = model tiers (⑦ = `GPT-6.2 Sol (copilot)` Max 1 final + 3 re-reviews + `Gemini 4 Neon (copilot)` Extra High cross 1; ⑥ = `MAI Code 2 Flash (copilot)` 1 required, ≤3; ⑤ = `DeepSeek V4 Pro` 1+1; GLM ≥2; blind review not sampled; probes 0).
- Two behavioral changes, both intentional: both probes' `-Model` moves from optionally defaulted to required, and a missing value is fail-closed (the probes are in-repo tools whose call sites were updated in step); the new `g1a.js` criterion only takes the "append finding" path — item 1's `||` loop, the PASS detail literal, and HEAD remain byte-identical.

## 2. Execution pipeline

| Stage | Role / carrier | Status | Note |
|---|---|---|---|
| Step 0 | Lead | Done | all anchors match; OB-152 registered; P103 block added |
| ① Design | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | Done | option A; stop-1 candidates and ruling |
| ② Implement | Lead executes (`prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` tier, executed by the lead) | Done | 4 probe files + `g1a.js` + `selftest.js` + directive package + ledger |
| ③ Verify | Lead executes (`prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` tier) | Done | positive and negative cases plus runtime-stub capture all green |
| ④ Gates | Lead | Done | three scopes `TOTAL_FAIL=0`; SELFTEST 820/820 |
| ⑤ Pre-review | `deep-reasoner` + `DeepSeek V4 Pro` | Done | r1 `PRE-REVIEW: PASS` (4 Low) → fixed Low1/Low2 → r2 `PASS` (0/0/0) |
| ⑥ Scan | `independent-reviewer` + `MAI Code 2 Flash (copilot)` | Done | 3/3; r1 `SCAN: FINDINGS` (3 Medium) → r2 `PASS` → r3 mechanical close-out `PASS` |
| ⑦ Final review | `independent-reviewer` + `GPT-6.2 Sol (copilot)` (1 final + 3 re-reviews) + `independent-reviewer` + `Gemini 4 Neon (copilot)` (cross 1) | Done | 4/4 + 1/1; r1–r4 and the Neon cross all `FINDINGS`, every item remediated to zero |
| ⑧a Report | `prfrail-documenter` + `DeepSeek V4.1 Flash` | Done | this report pair (CN authoritative) |
| ⑨ Verify | Lead | Done | three scopes + SELFTEST + probe tests + A/B + G8, see §5 |
| ⑧b / ⑧c / ⑩ | `prfrail-documenter` + `DeepSeek V4.1 Flash` / Lead | Done / Done / committed and pushed | main commit `3be3b75`; CI run `46399673543` green on both legs (this row backfilled) |

## 3. Three deliverables and results

### 3.1 OB-150: probe model-source hygiene

- Requiredness: both probes' `-Model` becomes explicitly required with no default value; a missing value is fail-closed and never falls back silently to any implicit model.
- Input validation: `auto`, whitespace-only, and any value containing control characters (`[\x00-\x1F\x7F]`) are rejected with a clear error and enter no branch.
- Single source: `--model` (both scripts) and `COPILOT_MODEL` (AgentProbe deepseek branch) produce the single model value through one shared parser, with no second parsing and no second source of truth.
- Environment isolation: before any child process launches (including sampling calls such as `--version` / `--help`), model-related environment variables are removed via `Invoke-WithoutModelEnv`, and `[NullString]::Value` preserves the "unset" semantics (distinct from an empty string).
- Guards: 10 new assertions, T170–T179, cover requiredness, the fail-closed literal, single sourcing, environment isolation and the sampling path; T178/T179 had their fixtures extended in place during ⑦ remediation with the count unchanged.

### 3.2 GATES-G1A-COLUMN-COUNT: scripted G1-a column-count criterion

- Implemented per §6.3 G1-a item 2 and output **merged into a single record** with item 1; item 1's `||` loop and PASS detail literal are byte-for-byte unchanged.
- Block baseline: prefer the separator row (3 or more hyphens, alignment colons allowed), otherwise the first row of the block.
- Fence state machine: mismatched markers do not close; the closing length must be ≥ the opening length; an opening fence indented ≤3 is valid; a closing line carrying text does not close; the backtick info string must not contain a backtick.
- Scope: only lines changed by this slice (`addedLineNumbers`) are judged, so historical rows are out of view; trailing whitespace-only cells are trimmed before counting.
- Semantic equivalence: the new criterion only takes the "append finding" path and changes neither the shape of existing records nor the criterion body.

### 3.3 OB-152 registration

- Step 0 completed the OB-152 registration with all four elements present and marked "must not serve as precedent"; the pilot rollback path stays deferred, making this the 29th time.
- The initial status and the suggested slice name are in the ledger P103 block and the `docs/t027/REMAINING_SLICES.md` known defects table.

## 4. Review chain

- ⑤ Pre-review (`deep-reasoner` + `DeepSeek V4 Pro`, 1+1): r1 `PRE-REVIEW: PASS` with 4 Low; after fixing Low1/Low2, r2 `PASS` (0/0/0). Raw texts archived as `04-reviews/05-pre-review-r1.txt` and `05-pre-review-r2.txt`.
- ⑥ Independent scan (`independent-reviewer` + `MAI Code 2 Flash (copilot)`, 3/3): r1 `SCAN: FINDINGS` with 3 Medium (separator-row baseline, fence state machine, argv–env single source); after remediation r2 `PASS` (0/0/0); r3 mechanical close-out `PASS`. Raw texts archived as `04-reviews/06-scan-r1.txt`, `06-scan-r2.txt` and `06-scan-r3.txt`.
- ⑦ Final review (`independent-reviewer` + `GPT-6.2 Sol (copilot)`, 4/4 = 1 final + 3 re-reviews):
  - r1 `FINAL-REVIEW: FINDINGS`: 1 High + 5 Medium + 2 Low (environment inheritance, line-number allegation, closing line carrying text, T175–T178 mutation, NUL, input list).
  - r2 `FINDINGS`: 1 High + 6 Medium + 1 Low (NUL, `NullString`, backtick false opening, T179 mutation, env capture, input-list count).
  - r3 `FINDINGS`: 4 Medium + 1 Low (tilde info string, NUL in the same process, parent-environment assertion, version capture artifact, count).
  - r4 `FINDINGS`: 2 Medium (isolation fidelity written to disk, closing-fence NBSP).
  - Raw texts archived as `04-reviews/07-final-r1.txt` … `07-final-r4.txt`.
- ⑦ Cross (`independent-reviewer` + `Gemini 4 Neon (copilot)`, 1/1): `CROSS-REVIEW: FINDINGS` with 2 Medium + 1 Low (T179 comma trap, sepRe unfalsifiable, EN under-translation); after remediation it was closed together with the ⑥ r3 mechanical close-out. Raw text archived as `04-reviews/07-neon-cross.txt`.
- Final state: ⑤ 0/0/0, ⑥ 0/0/0, and the whole ⑦ Sol chain plus the Neon cross were remediated to zero (the mechanical close-out is carried by ⑥ r3).
- Batch-assistance GLM (`GLM-5.3-Flash (glm)`, 2/2, serial): raw texts archived as `04-reviews/batch-1-glm.txt` and `batch-2-glm.txt`.
- Two allegations were verified as unfounded and are registered truthfully in §8: the claim that `ctx.js parseHunkAdditions` skips `+++` bodies does not hold (what is skipped is the diff header, with the same line-number semantics as g1/g2/g4b; index hygiene is guarded by G5-f); BATCH-2's "A/B normalized inequality" does not hold (a regex-escaping artifact on the reviewer side; the lead's deterministic self-proof shows equality after normalization).

## 5. Gate readings

| Item | Reading | Command / recompute caliber |
|---|---|---|
| SELFTEST | `PASS 820/820` (+10 assertions this slice) | `node tools/gates/gate.js --selftest` |
| Three scopes | tree / index / ci all `TOTAL_FAIL=0` | `node tools/gates/gate.js --all --skip-base --scope=tree` (`index` and `ci` run the same way, three runs) |
| Build and static checks | `go build ./...`, `go vet ./...`, `go test ./...` all green | three commands run at the repo root |
| Probe tests | `Test-AgentProbe` exit 0; `Test-CandidateProbe` `checks=52 failures=0` | both Test scripts run directly (one environmental flake, see §8) |
| Sampling isolation evidence | `stub-model-env.txt` and `stub-model-env-version.txt` both prove that the three variables such as `COPILOT_MODEL` were not inherited | CandidateProbe stub capture artifacts |
| A/B | byte-equal after normalization; the only difference is the changed-file count 15 vs 16, caused by A's runtime `g1a.js` being identical to HEAD | pack `05-ab/A-run.txt` (old `g1a.js` x current tree) vs `05-ab/B-run.txt` (new `g1a.js` x current tree), normalization per `05-ab/ab-compare.txt` |
| Criterion semantic equivalence | item 1's double-pipe loop and PASS detail are byte-identical to HEAD | `git show HEAD:tools/gates/lib/criteria/g1a.js` compared against the working tree |
| Bilingual delta symmetry | DD 5/3 and 5/3; REM 22/0 and 22/0 | `git diff --cached --numstat` |
| CI both legs | `success`; both legs `SELFTEST: PASS 820/820`, `changed=35`, `TOTAL_FAIL=0` | run `46399673543` (head `3be3b75`); extracted line by line via `gh run view --log` |
| Evidence package G8 | MANIFEST = payload = SHA256SUMS; 10 payload files and 4 hashes each recomputed and all equal | `SHA256SUMS.txt` recomputed entry by entry |

## 6. Raw review verdicts

- The raw texts of this slice are not embedded in full; they are archived verbatim under `04-reviews/` with the corresponding file names. The block below quotes only the terminal verdict line of each chain, and the archived files are authoritative.

```sixstage
## Section A
P103 staged change set reviewed; review originals archived under 04-reviews/; slice boundary unchanged.

## Section B
(no findings remain; every finding of the 5/6/7 chains was remediated and mechanically re-verified)

## Section C
(mechanical close-out: the (6) r3 scan re-verified the last remediation round and returned PASS)

## Section D
Verification: SELFTEST PASS 820/820; tree/index/ci scopes TOTAL_FAIL=0; go build/vet/test green; both Test-*.ps1 green; A/B outputs byte-identical after normalization; bilingual numstat symmetric.

## Section E
Known limitations: fence state-machine edge shapes beyond the fixtures remain the responsibility of 5/6/7; the ci scope covers committed history only; evidence-tree .md files follow the BOM-less P102 convention.
INDEPENDENT SCAN: PASS
```

## 7. Cost and metering

- ① 1 call (`DeepSeek V4 Pro`); ⑤ 2/2 (`DeepSeek V4 Pro`); ⑥ 3/3 (`MAI Code 2 Flash`).
- ⑦ `GPT-6.2 Sol (copilot)` 4/4 (1 final + 3 re-reviews) + `Gemini 4 Neon (copilot)` cross 1/1.
- Batch-assistance GLM 2/2 (`GLM-5.3-Flash (glm)`, serial).
- ⑧a / ⑧b 1 each (`DeepSeek V4.1 Flash`).
- **R = 0; §5.1 temporary artifacts D = 1; probes 0.**

## 8. Deviations and anomalies

- ① One environmental flake occurred in the `Test-CandidateProbe` reparse assertion and turned green on re-run; observational, it changes no conclusion.
- ② Once during ⑦ remediation `Test-AgentProbe.ps1` hit an editor dirty buffer, leaving disk and memory inconsistent; the lead repaired precisely against the disk anchors and verified by re-reading, and the delivery follows the disk.
- ③ Two allegations from ⑦ r2 were verified as unfounded (`ctx.js parseHunkAdditions` skipping `+++` bodies; BATCH-2's "A/B normalized inequality"), see the last item of §4.
- ④ The evidence-package `.md` files follow the no-BOM convention (same precedent as P102; the evidence tree is scope-excluded).
- ⑤ During the pre-step-10 final verification the lead redirected gate output files onto the repository root (`tmp-check1..7.txt`, which belong under `tmp/`), causing a transient tree/index red; they were removed immediately and the outputs moved to the system TEMP, after which all three scopes re-ran green. Truthfully registered as **D = 1** (section 5.1 temp-artifact discipline, not counted toward R).
| DR-20 | the `Test-CandidateProbe` reparse assertion (environmental junction flake) first ran red once and immediately re-ran green | registered per DR boundary 1 (a new test name => a separate registration); does not block P103; **observing**: if the same assertion string reappears, reopen / promote to a fix slice |
- Items above are truthful registrations; the first four are not counted as D (same caliber as P100), item ⑤ counts as D = 1.

## 9. Explicitly not performed

- Untouched: `docs/DELIVERY_DIRECTIVE.md` §2.4 body text, `CONTRACTS`, schemas, `internal/**`, `ci.yml`, `workflows`, fixtures, `CopilotCli.ps1`, `appcontainer-b2`, the G5-b closed set and the model whitelist.
- No ADR was added; no other non-terminal OB was advanced; the 30th pilot deferral awaits the step 0 registration of the next slice.
- The main commit `3be3b75` was committed and pushed to origin under the user's authorization (no gitee); CI run `46399673543` is green on both legs; this backfill commit's own run is observation only (section 11.2).

## 10. artifacts

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/00-briefing.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/input-list.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/freedom-list.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/01-arch/01-arch-design.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/02-stop1-candidates.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/03-ruling-stop1.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/05-pre-review-r2.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/06-scan-r1.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/06-scan-r2.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/06-scan-r3.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r2.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r3.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r4.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-neon-cross.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/batch-1-glm.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/batch-2-glm.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/05-ab/A-run.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/05-ab/B-run.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/05-ab/ab-compare.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/MANIFEST.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/SHA256SUMS.txt	repo
docs/validation/gates-agentprobe-hygiene.md	repo
docs/validation/gates-agentprobe-hygiene_EN.md	repo
tools/agent-probe/Invoke-AgentProbe.ps1	repo
tools/agent-probe/Invoke-CandidateProbe.ps1	repo
tools/agent-probe/Test-AgentProbe.ps1	repo
tools/agent-probe/Test-CandidateProbe.ps1	repo
tools/gates/lib/criteria/g1a.js	repo
tools/gates/selftest.js	repo
```
