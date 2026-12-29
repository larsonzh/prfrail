# P147 report: S1-STRATEGIC-DIRECTION (S1 strategic direction ruling preparation · evaluation/planning · S-M · low risk · stopped at ⑩ for authorization)

- Slice: P147; date: 2026-12-29; type: evaluation/planning docs-only; scale: S-M; risk: low; tier `[SLICE]`; probes 0.
- Baseline: `HEAD = origin/main = c2d089723cb9f6ae3aa58df350ed3dceaa2cbb91`; directive `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 (zero change).
- Report pair: this file (CN authoritative) and `docs/validation/p147-s1-strategic-direction_EN.md` (EN mirror, line-for-line same shape).
- Evidence pack: `docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/` (`MANIFEST.md` + `SHA256SUMS.txt`).

## 1 Conclusion summary

- Stop-point-1 ruling = **option D (A + separate unlock-candidate registration)**: S1 shipping stops at the achieved gates; S-G1 not passed / S-G8 blocked recorded as-is; gate table untouched.
- The eight-gate status is a read-only citation of the v125 snapshot §4 gate table (no re-ruling, no new evidence).
- The unlock chain is consolidated into a single ledger candidate registration slot (not started); this slice claims no gate unlock.
- Zero gate-table / CONTRACTS / directive v1.100 / P36 / schemas (38) / fixtures (17) / `tools/gates/**` criteria-body change; SELFTEST 849/849 unchanged.
- Review chain: ① 1+1 · ③ mandatory · ⑤ 1+1 · ⑥ ≤3 · blind review sample 1 (Codex regular tier) · ⑦ Codex regular tier 1+1 · GLM ×3 · ⑧ actually dispatched.

## 2 Stop-point-1 ruling (user, 2026-12-29)

- a proposal: adopted, option = D (A + separate unlock-candidate registration); ⑦ stays at S-tier row 1+1, `GPT-5.3-Codex (copilot)` regular tier (lower configuration, a user ruling of 2026-12-29, not a precedent; no M-tier escalation); blind review = sample 1 (Codex regular tier, before ⑦, no checklist attached, §12.4 ⑬ caliber); no extra ① Astra cross-check.
- b bilingual equivalence and conservation plan: adopted.
- c blast radius and doc-sync checklist: adopted with reinforcement (all 8 possible-change items listed or moved into the untouched list, nothing omitted).
- d environment confirmation: adopted (Windows local, no VM/proxy, probes 0).
- e round confirmation: adopted, the only adjustment = blind review changed from not sampled to sample 1; ② not dispatched + escalation clause; ③ Flash mandatory ≥1; ⑤ V4 Pro 1+1; ⑥ MAI ≤3; ⑦ Codex regular tier 1+1; GLM ×3; K3.1 not dispatched.
- Boundary recorded verbatim: no commit/push (stopped at ⑩ for authorization), no gitee, no gate unlock claimed.
- Ruling transcript: `docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/02-stop1/02-stop1-ruling.md`.

## 3 Eight-gate status inventory (read-only citation of the v125 snapshot §4 gate table)

| Gate | Criterion | Status | Basis |
|---|---|---|---|
| S-G1 | CLI can genuinely launch an admitted AI candidate and bill it | not passed (Q2=(a) criterion literal) | P76 §4; ADR-046; P125 / P143 recommend keeping "not passed" (recommendation state) |
| S-G2 | `supervised-black-box` implemented and AT-24 ruling holds | passed (T028 `COMPLETED` + AT-24 condition closed) | P76 §4; `0f80c1e`; ADR-046 |
| S-G3 | final ZIP bound to the release record and re-verified | passed (P78 closed) | P78 report §5 / §7 |
| S-G4 | ADR-010 approved by the product owner | passed (user approval 2026-11-16; P77 closed) | P77 report §5 |
| S-G5 | product owner approval | shipping part approved (step one) | ADR-046 Q10=(C); P76 §12; P131 recommends keeping it (recommendation state, not a gate-table update) |
| S-G6 | dependency fields satisfied and the four remaining gates closed | gate-level side established (P80 merged ruling) | P80 report §5 / §6 |
| S-G7 | all AT passed and T018 complete and §14 exit complete | unreachable (synthetic gate) | `docs/validation/s1-exit.md:52` / `:56`–`:58` / `:60` |
| S-G8 | supervised path runs end to end on a real CLI and real candidate | blocked | P142 formula false + refutation condition ④ first hit (no unlock claimed); P131 recommends keeping blocked (recommendation state) |

- Formula: `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false (P1 true / P2 false / P3 false).
- This slice cites the gate states read-only; no re-ruling, no new evidence.

## 4 Unlock-path inventory (read-only citation; each with prerequisites / cycle / uncertainty / evidence status)

- 4.1 identity/closure record-class durability path: prerequisites = a new protocol amendment slice + an evidence-production slice (Windows local, c6slot premise P) + a parser-wiring slice; cycle = long; uncertainty = high (P136 mechanism D unresolved, P139 statistical resolution limited); evidence status = permanently `unproven` (P140 / P141 closed, P137 fact pack transcribed).
- 4.2 real host-auth candidate verification path: prerequisites = real candidate credentials + evidence regenerated inside the freshness window (P135 lesson) + elevated-session execution; cycle = medium; uncertainty = medium-high; evidence status = missing (P135 / P142 residuals: real host-auth candidate unverified, terminal settlement not reached).
- 4.3 S-G8 revalidation path: prerequisites = 4.1 and 4.2 landed and the seven items each judgeable as overall passing; cycle = medium; uncertainty = high; evidence status = false; boundary = even if every factor is true it only enters the re-assessable surface, not an unlock.
- 4.4 S-G1 reassessment path: prerequisites = the three factors (real launch / admission evidence / billing record) flip true; cycle = medium; uncertainty = high; evidence status = maintain "not passed" recommendation (P143).

## 5 Options and ruling result

- A "close out as-is": S1 shipping stops at the achieved gates; gate table untouched; lowest cost.
- B "keep unlocking": start 4.1 → evidence → S-G8 revalidation → S-G1 reassessment; S1 stays pending; long cycle, high cost.
- C "redefine the goal": gate table + contract / directive change, product-level re-ruling; highest threshold, needs same-turn explicit authorization.
- D "combination / other": **user ruling = D (A + separate unlock-candidate registration)**; this slice lands only A's close-out plus the candidate registration slot, and does not start the unlock chain.

## 6 Unlock-candidate registration (single ledger slot)

- Location: the "unlock-chain candidate registration (not started, delivered 2026-12-29)" block of the P147 section in `docs/t027/REMAINING_SLICES{,_EN}.md`.
- Content: unlock chain = P137 protocol amendment → identity/closure evidence → S-G8 revalidation → S-G1 reassessment; dependency = user naming; style per the P137 candidate block, no new semantics, no frozen artifact change.
- Status: not started; this slice claims no gate unlock.

## 7 Change summary and explicit zero-change list

- Must change: report pair (this file and the `_EN` mirror); evidence pack (`MANIFEST.md` + `SHA256SUMS.txt`); ledger P147 section (candidate promotion + ruling + candidate registration + completion record); `docs/DEV_PLAN{,_EN}.md` P1.9 P147 entry; `docs/ADR_REGISTER{,_EN}.md` ADR-073 (ADR max 72→73).
- Possibly change (predicted zero, all 8 listed): `docs/validation/s1-exit{,_EN}.md`, `docs/DELIVERY_DIRECTIVE{,_EN}.md`, `docs/CONTRACTS{,_EN}.md`, `docs/PRODUCT_REQUIREMENTS{,_EN}.md`, `docs/INSTALLATION{,_EN}.md`, `docs/OPERATIONS{,_EN}.md`, `docs/SECURITY{,_EN}.md`, `docs/ARCHITECTURE{,_EN}.md` / `docs/BUSINESS_WORKFLOWS{,_EN}.md`.
- Untouched: `tools/gates/**` criteria body, all of `internal/**`, P36 `docs/validation/strategic-planning-2026-10-31{,_EN}.md` (frozen, not retro-edited), v125 and earlier snapshots (frozen), P125–P146 report pairs and evidence packs (frozen, not retro-edited), README, `docs/DOCUMENTATION_PLAN{,_EN}.md`, `S1_SUPPORT_MATRIX` / `RELEASE_NOTES`, sessbridge, tmp working set, `.github`.
- Mechanical zero-change evidence: `git diff --cached --numstat` for gate table / CONTRACTS / directive / P36 is empty (see §10).

## 8 Evidence pack and verification

- Evidence root: `docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/`; items = step-0 three files (`00-briefing.md` / `freedom-list.md` / `input-list.md`) + step-0 baseline (`00-step0/`) + proposal (`01-plan/01-proposal-r1.md`) + stop point 1 (`02-stop1/` candidates and ruling) + fact check (`03-verify/`) + review archive (`04-reviews/`) + gate readings (`05-gates/`) + dispatch receipts (`06-dispatch-receipts/`).
- Verification: `SHA256SUMS.txt` (each line `<sha256>  <relative path>`, excluding `MANIFEST.md` and the checksum file itself); `MANIFEST.md` is the ⑧b finalization recompute.
- Disclosure: root-level entries are registered together with `MANIFEST.md` to satisfy the G8-a shape; `06-dispatch-receipts/` carries six fields (role / model / stage / startedAt / reason / retryOf).

## 9 Review chain

### 9.1 Review chain table

| Stage | Model | Verdict | Archive | Receipt |
|---|---|---|---|---|
| ① r1 proposal review | `DeepSeek V4 Pro (deepseek)` | 5 items Low / Info (no Medium+) | `01-plan/01-proposal-r1.md` | `06-dispatch-receipts/01-role1-r1.md` |
| ① r2 revision re-review | `DeepSeek V4 Pro (deepseek)` | 5/5 items closed, no Medium+ | `01-plan/01-proposal-r1.md` | `06-dispatch-receipts/02-role1-r2.md` |
| ③ fact check | `DeepSeek V4.1 Flash (deepseek)` | 6/6 items PASS (VERIFY: PASS) | `03-verify/03-fact-check-report.md` | `06-dispatch-receipts/03-role3.md` |
| ⑤ pre-review r1 | `DeepSeek V4 Pro (deepseek)` | PASS WITH FIXES (2 Medium + 2 Low + 2 Info, fixed) | `04-reviews/05-pre-review-r1.md` | `06-dispatch-receipts/05-pre-review-r1.md` |
| ⑤ pre-review r2 | `DeepSeek V4 Pro (deepseek)` | PASS (5/5 items CLOSED) | `04-reviews/05-pre-review-r2.md` | `06-dispatch-receipts/11-pre-review-r2.md` |
| ⑥ independent scan | `MAI Code 2 Flash (copilot)` | PASS (2 Low) | `04-reviews/06-independent-scan.md` | `06-dispatch-receipts/06-independent-scan.md` |
| Blind review | `GPT-5.3-Codex (copilot)` | PASS (0 findings) | `04-reviews/08-blind-review.md` | `06-dispatch-receipts/07-blind-review.md` |
| ⑦ final review r1 | `GPT-5.3-Codex (copilot)` | PASS WITH FIXES (2 Low + 2 Info, fixed) | `04-reviews/09-final-review-r1.md` | `06-dispatch-receipts/09-final-review-r1.md` |
| ⑦ final review r2 | `GPT-5.3-Codex (copilot)` | PASS (2 items CLOSED) | `04-reviews/09-final-review-r2.md` | `06-dispatch-receipts/12-final-review-r2.md` |
| GLM ×3 | `GLM-5.3-Flash (glm)` | passed (batches 1-3 in one merged call, recorded as such) | `06-glm/batch1-3.md` | `06-dispatch-receipts/10-glm-batch.md` |
| ⑧ docs | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE (all seven required items present) | report pair and evidence pack | `06-dispatch-receipts/13-docs.md` |

### 9.2 Review conclusion summary

- ① two reads (r1 + r2) were at the proposal stage; 5/5 items closed, no Medium+ outstanding.
- ③ 6/6 items PASS; ⑤ r1 PASS WITH FIXES → r2 PASS (5/5 items CLOSED); ⑥ PASS (2 Low recorded); blind review PASS (0 findings); ⑦ r1 PASS WITH FIXES → r2 PASS (2 items CLOSED); GLM passed; ⑧ DOCS: DONE.
- No gate unlock claimed anywhere in the slice; gate table untouched; review conclusions follow the archived artifacts.

### 9.3 ⑥ transcription caliber

- ⑥ skipped: the ⑥ output carries Low rows while its verdict is PASS, so a verbatim transcription would violate the sixstage contract (Severity rows ⇔ FINDINGS); the transcript is therefore not reproduced and the archived file `04-reviews/06-independent-scan.md` is authoritative.

## 10 Gate results

| Item | Criterion or content | Reading |
|---|---|---|
| Step-0 baseline | three scopes `TOTAL_FAIL=0` | tree / index both `TOTAL_FAIL=0` (`00-step0/`) |
| gate selftest | `SELFTEST: PASS 849/849` | `SELFTEST: PASS 849/849` (`00-step0/selftest-baseline.txt`) |
| ⑨ tree scope | final-tree gate | `TOTAL_FAIL=0` (`05-gates/gate-final-tree.txt`) |
| ⑨ index scope | final-index gate | `TOTAL_FAIL=0` (`05-gates/gate-final-index.txt`) |
| Bilingual mirror / numstat | report-pair mirror, registry-pair numstat symmetry | report pair line counts equal (six shapes all true); numstat symmetric (ADR +1/-0, DEV_PLAN +1/-0, ledger +29/-0, report pair +194/-0); G3(a) PASS |
| G4b / encoding | `unknown=[]`, BOM + LF | G4b `newCjk=457 unknown=[]`; G4a full run OK (index scope also OK) |

## 11 ⑧c wrap-up

- ⑧c wrap-up executed: cleared the whole `tmp/P147-S1-STRATEGIC-DIRECTION/` directory; tmp top-level re-read = `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/` + `P133-S2-BYOK-ACL-ADMISSION/`.

## 12 Measurement

- Probes 0; R = 0, D = 0; environment: Windows local, no VM, no proxy.
- Review quota: ① 2/2 · ② 0 (predicted not dispatched) · ③ 1 · ⑤ 2/2 · ⑥ 1/3 · blind review 1 (counted separately +1) · ⑦ 2/2 · GLM ×3 (merged into one call) · ⑧ 1.
- Commit authorization: user-authorized 2026-12-29 same turn, 2 commit + 2 push (origin SSH only, never gitee); the main commit and push are executed.

## 13 Commit and CI (§12 backfill slot)

| Slot | Content |
|---|---|
| Commit / push | user-authorized 2026-12-29 same turn: 2 commit + 2 push; main push `c2d0897..06a7ac9 main -> main` (origin SSH only, never gitee) |
| Commit hash | `06a7ac9` (message `docs: record P147 S1 strategic-direction ruling (option D) and unlock candidate registration`; 40 staged items, +2113); the §11.2 backfill commit is docs-only (its hash and backfill CI run are recorded in the ⑩ final receipt; self-hash not stored) |
| CI run id | `52450912305` (head `06a7ac9`) |
| CI conclusion | **success**: Go ubuntu-latest / Go windows-latest both legs success (Candidate build / Candidate probe / Bootstrap skipped as expected); both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=40`, `TOTAL_FAIL=0`; package-level `ok` on both legs includes `internal/adapters` (ubuntu 15.861s / windows 116.268s), `internal/console` (7.192s / 47.606s), `internal/tickets` (3.587s), `internal/guard` (2.118s) and the rest of 15 packages; ubuntu Race leg success (`internal/adapters` 107.150s / `internal/console` 28.559s / `internal/tickets` 8.611s); ubuntu Contract fixtures leg success |
| §11.2 backfill | docs-only backfill commit (origin only; hash in the ⑩ final receipt); the backfill commit CI is an observation record only, no further commit |

## 14 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified model name | Verdict | transcript offset |
|---|---|---|---|---|
| ① proposal review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 5 items Low / Info | `06-dispatch-receipts/01-role1-r1.md` |
| ① proposal revision re-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | RE-REVIEW: PASS | `06-dispatch-receipts/02-role1-r2.md` |
| ③ fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 6/6 items PASS | `06-dispatch-receipts/03-role3.md` |
| ⑤ pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PASS WITH FIXES | `06-dispatch-receipts/05-pre-review-r1.md` |
| ⑤ pre-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | `06-dispatch-receipts/11-pre-review-r2.md` |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | PASS | `06-dispatch-receipts/06-independent-scan.md` |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` | PASS | `06-dispatch-receipts/07-blind-review.md` |
| ⑦ final review r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` | PASS WITH FIXES | `06-dispatch-receipts/09-final-review-r1.md` |
| ⑦ final review r2 | independent-reviewer | `GPT-5.3-Codex (copilot)` | RE-REVIEW: PASS | `06-dispatch-receipts/12-final-review-r2.md` |
| GLM batch | deep-reasoner | `GLM-5.3-Flash (glm)` | passed | `06-dispatch-receipts/10-glm-batch.md` |
| ⑧ docs | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE | `06-dispatch-receipts/13-docs.md` |

## 15 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/p147-s1-strategic-direction.md	repo
docs/validation/p147-s1-strategic-direction_EN.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-briefing.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/03-verify/03-fact-check-report.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/06-independent-scan.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/08-blind-review.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/09-final-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/04-reviews/09-final-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/01-role1-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/02-role1-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/03-role3.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/05-pre-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/06-independent-scan.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/07-blind-review.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/09-final-review-r1.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/10-glm-batch.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/11-pre-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/12-final-review-r2.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-dispatch-receipts/13-docs.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/06-glm/batch1-3.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/MANIFEST.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/SHA256SUMS.txt	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/freedom-list.md	repo
docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/input-list.md	repo
```
