# P119 validation report — `DIRECTIVE-REVIEW-DISPATCH`

- Slice: P119 (`DIRECTIVE-REVIEW-DISPATCH`); date: 2026-12-10; type: governance slice; tier M-L; risk: low-medium.
- Control: `DeepSeek V4 Pro (deepseek)` High (one tier for the whole slice, fixed by user ruling).
- Stop points: stop 1 ruled by the user with twelve one-shot rulings (2026-12-10); the ⑩ stop point reports authorization, no commit.
- Conclusion: all six obligations landed (the §7.5 revision-trigger paragraph + the three dispatch disciplines + the §1.7.5 stop-point no-proxy-decision ban + the audit-evidence form rule + the DEV_PLAN product-task caliber and P1.9 + OB-158 and the same-class quota-exception disposition block); the G7-g criterion landed (SELFTEST 820→849); the review chain ⑤ 1+1 / ⑥ 3 / ⑦ 1+1 fully closed.

## 1 Change summary

| Group | Files | Content |
|---|---|---|
| Directive | `docs/DELIVERY_DIRECTIVE{,_EN}.md` | v1.96: the §1.7.5 stop-point no-proxy-decision ban; the §1.8.2 product-task registration sentence; the new §6.3 G7-g; the §7.5 revision-trigger paragraph; §11.3 five-column dispatch table / missing-part structural defect / subagent-result-body persistence / audit-evidence form; §12.4 OB-158 and the same-class exception disposition block and the spot-check judgement row; three §13 pointers; the §0.3 v1.96 row; appendix C.0bh |
| Product plan | `docs/DEV_PLAN{,_EN}.md` | P1.9 S2 managed execution main line (five sub-slices) + twelve §3 requirement-mapping rows |
| Ledger | `docs/t027/REMAINING_SLICES{,_EN}.md` | the P119 section with full fields + the status row |
| Criterion implementation | `tools/gates/lib/criteria/g7.js`, `tools/gates/selftest.js` | the G7-g four-state criterion + g7gProbe + T180–T189 + five mutation needles |
| Report and evidence | this report pair + the evidence pack + the freedom list | see §17 |

## 2 Execution pipeline

| Step | Role | Status | Note |
|---|---|---|---|
| 0 | Control | ✅ | baseline checks + key-section reading + five-slice fact extraction + OB number (OB-158) + blind-review judgement (not drawn) |
| ① | `deep-reasoner` + V4 Pro | ✅ | proposal DESIGN: DONE; the twelve stop-1 rulings adopted |
| ② | Control (bilingual revision + criterion implementation) | ✅ | the CN/EN directive + the G7-g implementation + DEV_PLAN + the ledger |
| ③ | `prfrail-tester` + Flash ×2 | ✅ | first test at 836 assertions → ⑦-remediation refresh at 849 assertions (G7-g first-judgement self-proof) |
| ④ | Control | ✅ | gofmt/build/vet/test + gates all green |
| ⑤ | `deep-reasoner` + V4 Pro 1+1 | ✅ | r1 FINDINGS → remediation → r2 RE-PREVIEW: PASS |
| ⑥ | `independent-reviewer` + MAI ≤3 | ✅ | r1/r2 FINDINGS → remediation → r3 INDEPENDENT SCAN: PASS |
| ⑦ | `independent-reviewer` + Codex 1+1 | ✅ | r1 FINDINGS → remediation (T189 + ③ refresh) → r2 RE-REVIEW: PASS |
| ⑧a/⑨/⑧b/⑧c | Control | ✅ | report pair + evidence pack + three scopes + ledger write-back + cleanup |
| ⑩ | Control | stop point | reports authorization, nothing committed |

## 3 Anomaly and fallback records

- **D-1 (deviation, truthfully registered)**: step 0 omitted the `00-briefing.md` landing (the §13.1.10 "startup message is an artifact" hard obligation), pointed out by the user on 2026-12-10; disposition = self-healed landing before ⑨ (the verbatim startup message, BOM+LF) + merged into the evidence-pack MANIFEST entry and SHA256SUMS + this registration; caliber follows the G8-a mid-state precedent - completed before ⑨ plus truthful registration, no false claim ⇒ **D = 1**.
- **batch4 cancelled (truthfully registered)**: the ⑧a number checks were completed by the control with deterministic scripts (hashes / byte counts / entry counts), so GLM batch4 is not dispatched; the actual GLM dispatch = 3 batches.
- Every ⑥/⑦ remediation re-ran that stage in place per §5.3 until no Medium+; control fallback interventions = 0 ⇒ **R = 0**.
- Remediation-round facts: ⑤ F-1 (the doubled caliber sentence on both sides) had the duplicate removed; ⑥ r1-1..r1-6 (exemption-basis wording / five-cell rows / fence awareness / selftest locking / the P1.9 non-retrofit sentence / reading materialization) closed one by one; ⑦ r1-1 (fenced heading) / r1-2 (③ snapshot refresh) / r1-3 (bilingual alias declaration) closed one by one.
- **⑩ receipt carrier-mislabel correction (truthful record, not a D item)**: the previous ⑩ receipt mislabeled the ⑤/⑦ carriers as `quick-verifier` / `expert-arbiter`. A mechanical read of all 13 dispatches in the session transcript shows ① `deep-reasoner`×1, ③ `prfrail-tester`×2, ⑤ `deep-reasoner`×2, ⑥ `independent-reviewer`×3, ⑦ `independent-reviewer`×2, GLM `deep-reasoner`×3, with every model matching §2.2 ⇒ **no carrier deviation, no independence downgrade**; the §13.3.18 D item and the impact assessment are not triggered; the §12 offsets are now filled from the mechanical read.

## 4 Environment and effort tier

| Role | Model | Effort | Note |
|---|---|---|---|
| Control | `DeepSeek V4 Pro (deepseek)` | High | one tier for the whole slice, fixed by user ruling, never changed |
| ①⑤ | `DeepSeek V4 Pro (deepseek)` | carrier tier | read-only carriers |
| ②③⑧ | `DeepSeek V4.1 Flash (deepseek)` | carrier tier | ②⑧ carried by the control's orchestration |
| ⑥ | `MAI Code 2 Flash (copilot)` | carrier default | 3 reads |
| ⑦ | `GPT-5.3-Codex (copilot)` | Extra High | regular tier 1+1 (quota 1+3, 2 left) |
| GLM | `GLM-5.3-Flash (glm)` | carrier tier | batch assistance, 3 batches |
| Environment | Ubuntu VM off, network proxy off, probes 0 | — | never switched on |

## 5 Review-conclusion summary

- **⑤ pre-review (V4 Pro 1+1)**: r1 `PRE-REVIEW: FINDINGS` (1 Medium + 3 Low + 3 OBS) → remediation → r2 `RE-PREVIEW: PASS` (0 Medium+).
- **⑥ independent scan (MAI 3 reads)**: r1 `INDEPENDENT SCAN: FINDINGS` (1 High + 3 Medium + 2 Low) → r2 `INDEPENDENT SCAN: FINDINGS` (2 unclosed) → remediation → r3 `INDEPENDENT SCAN: PASS`. Receipts verbatim in the evidence pack `04-reviews/06-scan-*`.
- **⑦ final review (Codex 1+1)**: r1 `FINAL REVIEW: FINDINGS` (2 Medium + 1 Low) → remediation (fenced-heading state machine + T189, ③ snapshot refresh, bilingual alias declaration) → r2 `RE-REVIEW: PASS` (three closed, no new Medium+). Quota 1+3, 2 left.
- The ⑥ final message is transcribed verbatim below.

```sixstage
## Section A
核验范围仅限 r2 剩余两项，无外部清单混入。

## Section B
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/selftest.txt` L839 逐字引文：`ok   T187 G7-g negative: a two-cell ③ row fails (the five-column requirement)`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/selftest.txt` L843 逐字引文：`ok   T188 G7-g negative: a fenced example dispatch table does not count and the new report fails`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/selftest.txt` L850 末行逐字引文：`SELFTEST: PASS 845/845`；闭合。

## Section C
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/gate-tree.txt` L29 逐字引文：`PASS  G6-4 expiring literal :: no expiring literal on added lines (scanned 170) whitelist-source=worktree`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/gate-tree.txt` L47 末行逐字引文：`TOTAL_FAIL=0`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/impl-diff.txt` L1 至 L703 内容为 8 个 P119 文件的现行 diff，含 CN/EN 准则、DEV_PLAN、台账及 G7-g/selftest。末行 L949 逐字引文：`const stale = MUTATION_LOG.filter((m) => !m.applied);`；整改后快照闭合。

## Section D
- `docs/DELIVERY_DIRECTIVE.md` L144 引文片段：`SELFTEST 820→845`；闭合。
- `docs/DELIVERY_DIRECTIVE_EN.md` L144 引文片段：`SELFTEST 820→845`；闭合。
- 最新读数是 `845/845`，故 `820→845` 为 820 基线到 845 现值的一致递增，未仍停在陈旧值。
- G6-4 无形态风险：`tools/gates/lib/criteria/g6.js` L113-L117 仅匹配行比例、行数、文件数与合计数；`820→845` 不匹配该模式；载体也实证为 G6-4 PASS。

## Section E
r1-4 两项与 r1-6 均闭合，无残余 Medium+。

INDEPENDENT SCAN: PASS
```

## 6 8a self-check (four items, all present)

| Item | Present | Evidence path |
|---|---|---|
| ① cost-table mechanical audit | yes | §12 dispatch table + metering table (R7.1 fields: role/model/stage/startedAt/reason/retryOf; the transcript offsets are attached in the ⑩ receipt mechanical-reading stdout) |
| ② "disposed" file:line | yes | §3 remediation-round facts + the per-round receipts in `04-reviews/` |
| ③ old-caliber grep | yes | no old-caliber rewrite: the report follows the directive at v1.96; the §0.3 row reads `SELFTEST 820→849` (820→845→849 evolution, see §9) |
| ④ every ⑥/⑦ Info/Low lands in the report | yes | ⑤ L-1/L-2/L-3 and OBS-1/2/3, ⑥ Low r1-6, ⑦ Low r1-3 dispositions are in §3 and §5 |

## 7 A-NN reference integrity

This report uses no `A-NN` reference.

## 8 Review input-package summary

- **⑥ input** (06-scan): `impl-diff.txt` / `impl-stat.txt` / `porcelain.txt` / `gate-tree.txt` / `selftest.txt` + the ① proposal + the ③ test report + the directive text paths; no ⑤ finding list attached (blind isolation ✓).
- **⑦ r1 input** (07-final): the same four re-materialized items + the ① proposal + the ③ test report + the directive and criterion source paths; no ⑤/⑥ lists attached (§7.3 anchor hard isolation ✓).
- **⑦ r2 narrowed input**: the remediation diff + the previous-round findings + the mechanical readings + `stop1-ruling.md` (the verbatim stop-ruling attachment).
- **Sanitization**: the input packages carry no IPs, user names, host names, SSH paths, credentials or tokens.
- **Blind review**: not drawn - the three mandatory triggers (ownership / shutdown / identity) do not hold; the proportional window uses the "latest 30 closed slices" caliber, P113–P118 have filled one window and P119 starts the next (the reason is registered in the §12.4 table-tail block).

## 9 Falsifiability (mechanical checks + mutation testing)

- **SELFTEST**: `SELFTEST: PASS 849/849` (820→849; T180–T189 cover the four states, the exemption and historical channels, blank reasons, five columns, fenced tables and fenced headings).
- **Mutation testing**: five load-bearing mutation needles (carrier equality / exemption branch / five-cell guard / fence skip / fenced-heading skip); deleting each guard turns its assertion red, and the restore is byte-identical.
- **G7-g real-file four-state self-test** (③ report V5): the `docs/validation/g7g-probe-tmp.md` create-delete probe hit all eight expected shapes with zero residue.

## 10 Gate results

| Scope | Verdict |
|---|---|
| tree | `TOTAL_FAIL=0` (⑨ re-run final value) |
| index | `TOTAL_FAIL=0` (after the ⑨ precise staging) |
| ci | `TOTAL_FAIL=0` (⑨) |
| SELFTEST | `SELFTEST: PASS 849/849` |
| base four | gofmt / build / vet / test all green (④) |
| bilingual | G3(a) symmetric on all three pairs; the directive pair six shapes all true; G4b new-character diff empty; G6-5 no unresolved reference |

## 11 8c wrap-up cleanup record

- The `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/` subdirectories (01-proposal/03-tester/06-scan/07-final) are cleaned in ⑧c; the "tmp recursive count + top-level names + porcelain" triple re-read runs before ⑩.
- The evidence pack and the report pair live inside the repository, not under tmp.

## 12 Cost and metering + dispatch table

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | Transcript offset |
|---|---|---|---|---|
| ① architect | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | DESIGN: DONE | 241 |
| ③ tester | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | TEST: DONE (first test at 836 assertions) | 1000 |
| ③ tester (⑦-remediation refresh) | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | TEST: DONE (final value at 849 assertions) | 1904 |
| ⑤ pre-reviewer | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | r1 FINDINGS → r2 RE-PREVIEW: PASS | 1163 / 1313 |
| ⑥ scanner | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | r1/r2 FINDINGS → r3 INDEPENDENT SCAN: PASS | 1377 / 1526 / 1627 |
| ⑦ final reviewer | `independent-reviewer` | `GPT-5.3-Codex (copilot)` | r1 FINDINGS → r2 RE-REVIEW: PASS | 1741 / 2055 |
| GLM batch | `deep-reasoner` | `GLM-5.3-Flash (glm)` | batch1/2/3 checks done (batch4 cancelled, see §3) | 240 / 242 / 243 |

> The transcript-offset column is filled from the mechanical-reading stdout taken before ⑩ (session-transcript line numbers; `agentName`/`model` checked verbatim - all 13 dispatches match §2.2).

### Metering (R7.1 single-source-of-truth caliber)

| Item | Realized |
|---|---|
| ① architect | ×1 |
| ③ tester | ×2 (first test + ⑦-remediation refresh) |
| ⑤ pre-reviewer | ×2 (1+1) |
| ⑥ independent scan | ×3 (r1/r2/r3) |
| ⑦ final review | ×2 (1 final + 1 re-review; quota 1+3, 2 left) |
| GLM batch assistance | ×3/4 (batch1/2/3 dispatched; batch4 not dispatched, see §3) |
| Probes | 0 |

## 13 Explicitly unexecuted items

- The v100 snapshot (already ruled by the user: generated separately after P119 fully closes, named separately, not merged into this slice).
- README / CONTRACTS / S-G gate table / sessbridge: zero changes (boundary).
- commit / push: not executed (the ⑩ stop point reports authorization; explicit same-turn authorization required).
- The ⑦ quota remainder of 2 is unused (not carried over, not propagated).

## 14 Precedent-ban cross-check

- This slice's registrations include "must not be cited as a precedent" clauses (the OB-157 disposition cell, the OB-158 row, the §7.8.4 OB-37 meta-rule): this slice **executes** those clauses (registration and disposition), it does not cite them as precedents.
- The §1.7.5 stop-point ban is "not retroactive": P117's D-1 stays registered per §11.1 and is not rewritten.
- All twelve stop-1 rulings are marked one-shot and non-propagating.

## 15 Next-step recommendations

- **v100 snapshot** (user-named): annex-A cancellation plus the P116 ⑥ correction note (the CHECKLIST_v99 annex-A "⑥ +1" transcription slip).
- **S2 sub-slice 3 `S2-IDENTITY-EVIDENCE`** (to be named): contract revision, ⑦ keeps `gpt-5.3-codex`.
- Effort-tier recommendations: control `DeepSeek V4 Pro` High; ⑦ governance slices Codex regular tier 1+3; ①②③⑤⑥⑧ per the §2.2 allow-list.

## 16 Stop-ruling record

The twelve stop-1 rulings (user 2026-12-10, one-shot; the verbatim text is in the review input package `stop1-ruling.md`):

1. The P116 ⑥ ambiguity: caliber A - the ledger "⑥ three reads" stands, the v99 annex-A "⑥ +1" is a transcription slip; the v100 annex A carries the correction note, v99 is not rewritten.
2. The G7-g judgement face: full-text read of the dispatch-table subsection (the G7-f ABSENCE precedent).
3. The G7-g exemption form: `- ③ 豁免：<non-empty reason>` + the `- ③ 历史豁免：` channel, modeled on SIXSTAGE_SKIP/HIST_RE; the blank-reason precondition.
4. The unified dispatch-table subsection: five columns (stage / agentName / qualified name / conclusion / transcript offset) written into the §11.3 structure chain.
5. The stop-point no-proxy-decision ban: lands at §1.7.5; applies immediately from this slice, not retroactive; the §13.1.15 pointer synced.
6. The audit-evidence form rule: recorded state (no G7-h; path resolvability carried by G7-b).
7. The P1.9 REQ mapping: twelve rows appended to the §3 requirement-mapping table.
8. The P115–P118 disposition: option (a), the §12.4 table-tail "same-class quota-exception disposition record" block; the P116 row writes "⑥ three reads (within budget, no exception)".
9. OB-158: the four elements and "the 4th same-class instance" approved; the count chain's 6th–8th instances marked "to be verified".
10. The version package: the v1.96 structure approved; the §0.3 row wording follows the proposal draft.
11. The ⑦ tier: Codex regular tier, the governance-slice row 1+3; blind review not drawn (the reason is registered in the §12.4 record block).
12. G7-g bootstrap: this slice must really dispatch `prfrail-tester` (G7-g first-judgement self-proof); the report dispatch table lands in the new five-column form.

## 17 artifacts fence

The archive-entry list of this slice follows (path + disposition, TAB-separated).

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/directive-review-dispatch.md	repo
docs/validation/directive-review-dispatch_EN.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH-freedom-list.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/00-briefing.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/01-proposal/01-proposal.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/03-tester-report.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/05-prereview-r2.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/06-scan-r2.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/06-scan-r3.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/07-final-r2.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/MANIFEST.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/SHA256SUMS.txt	repo
tools/gates/lib/criteria/g7.js	repo
tools/gates/selftest.js	repo
```

## 18 11.2 backfill (docs-only commit, CI evidence completion)

- Main commit: `f134e3078a042bc4c017068fd23647f7a04e22f7` (`feat: P119 DIRECTIVE-REVIEW-DISPATCH v1.96 (G7-g + dispatch disciplines + OB-158)`).
- CI run: `48527607747` (push to `main`; both legs `Go ubuntu-latest` / `Go windows-latest` succeeded).
- Both legs' gate readings: `GATE REPORT scope=ci changed=23` → `TOTAL_FAIL=0`; `SELFTEST: PASS 849/849` (identical on both legs).
- Package-level `ok` evidence: ubuntu leg 21 entries (Test 15 + Race 6), windows leg 15 entries (Test only, no Race step); the `ok` package set across both legs is `examples/whois-shadow`, `internal/{adapters,applier,chain,console,evidence,gates,guard,release,repair,snapshot,taskdef,tickets}`, `tools/agent-probe/enforcement-proxy`, `tools/agent-stub`.
- This backfill commit's own CI run is observation-only; no further commit is added (the §11.2 ledger completion-row caliber).
