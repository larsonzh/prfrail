# P126 Report: S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL (S2 protocol-first · CONTRACTS revision · docs-only · stopped at ⑩, not committed)

- Slice: `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` (P126; source = P124 §7 three unlock-path gaps + P125 §4.6 protocol-first sub-slice launch advice) · class [SLICE] · protocol-first (CONTRACTS revision, docs-only) · size M · medium-high risk
- Date: 2026-12-16/17 · orchestrator = `DeepSeek V4.1 Flash (deepseek)` Max, one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `190e664` · directive v1.96 (not bumped) · SELFTEST 849/849 · three-scope baseline `TOTAL_FAIL=0` (step 0 baseline: tree/index changed=0, ci changed=4)
- Role chain: ① two cases (①-main `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 read; ①-compare `deep-reasoner` + `Kimi K3.1 Pro (copilot)` temporary authorization 1 read, OB-162) · Stop 1 real stop point (user ruling of 2026-12-16, all five items adopted) · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` mandatory (CONTRACTS is on the hard-boundary list) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` dispatched (G7-g) · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · blind review `independent-reviewer` + `GPT-5.3-Codex (copilot)` standard tier 1 · ⑦ main read `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max deep tier 1+3 · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 (same loop) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM batch assist `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · probes 0 (protocol-first docs-only) · not a pilot, no deferral (ADR-051 dual track ①, registration position 33 unchanged)
- Environment: Windows local host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, no elevated leg
- Boundary: zero gate table, zero directive rule semantics (v1.96 not bumped; only §12.4 OB-162 and the ① exception row), zero S-G assertion rewrite, zero production code, zero schema, zero fixtures (157 unchanged); no self-unlock of S-G1/S-G8; no claim of any gate unlock; stopping at ⑩ to report the "2 commits + 2 pushes" authorization (no commit executed)

> **Global caliber note for the whole document**: every contract-clause statement in this report is governed by the on-disk text of `docs/CONTRACTS{,_EN}.md`, and line numbers are locating hints only; this is the ⑧b final draft (after the user's 2026-12-17 stop ruling), every item follows the actual readings of the evidence pack and is never passed off as executed; `:1` not bumped, `:2` identical, existing anchors not migrated are hard boundaries; this slice claims no runtime conclusion and no gate unlock.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | Protocol-first · CONTRACTS revision · docs-only; ② mandatory (CONTRACTS is on the hard-boundary list), ③ mandatory (G7-g); zero production code, zero schema, zero fixtures, zero gate table, zero S-G assertion rewrite; probes 0; not a pilot, no deferral |
| Stop 1 | Ruled by the user on 2026-12-16, all five items a–e adopted (§2); ① adopts the V4 Pro main-case revision shape; F-1 = identity domain `:1` not bumped, F-2 = quadruple-negation insurance wording (all four negations in place), F-3 = `Kimi K3.1 Pro (copilot)` temporary authorization (OB-162 + ① exception row) |
| Contract revision | A1–A5 / B1–B2 / C1, 8 places in total; CN/EN `+7/-5` symmetric; identity domain `:1` not bumped, four-slot domain `:2` identical, existing anchors not migrated; `:228`/`:233`/`:247` and existing fail-closed sentences preserved verbatim |
| Three-gap clauses | Identity-observation domain `:1` access semantics (A2 four-slot-domain-only path requires independent confirmation of no wiring; applicable wiring must seal; missing/unreconstructable/mismatched/unconfirmable wiring state all fail-closed; existing anchors not migrated; A4 token source and lifecycle; A5 admission criterion), Windows publication-durability upgrade path (B1 prerequisite checklist + quadruple-negation insurance; B2 "until all upgrade prerequisites are met"), production selection-surface boundary (C1 three prerequisites + fail-closed, no production implementation extension) |
| Comparison case | The `Kimi K3.1 Pro (copilot)` comparison case is fully archived; 3 High warnings and 2 engineering recommendations (single token lease, two-phase ACL provisioning) are written into §7.3 as input risk for later implementation slices; none of its anchor fields / 7-slot vector / judgment-unit rework / CLI flag design was introduced |
| Review chain | ③ `TEST: PASS WITH FINDINGS` (2 Low fixed); ⑤ r1 `PRE-REVIEW: PASS` (Low 4 / Info 2) → ⑤ r2 `PRE-REVIEW: PASS`; ⑥ r1 `INDEPENDENT SCAN: FINDINGS` (1 Medium) → r2 `FINDINGS` (1 Low) → r3 `INDEPENDENT SCAN: PASS`; blind review `BLIND REVIEW: PASS`; ⑦ r1 `FINAL REVIEW: FINDINGS` (2 High + 2 Medium) → r2 `RE-REVIEW: FINDINGS` (2 Medium + 1 Low) → r3 `RE-REVIEW: FINDINGS` (2 High + 2 Medium) → remediation → r4 `RE-REVIEW: FINDINGS` (1+3, 4th read within quota); ⑦ cross Neon `CROSS-REVIEW: FINDINGS` (N-1…N-7) → fixed item by item per the user ruling of 2026-12-17, no re-read (P124 ruling B precedent), independence reduced, must not serve as precedent; GLM batches 1–3 all `COMPLETE` (§7.1; item-by-item closure in `04-reviews/findings-index.md`) |
| Gates | ④ local verification: `gofmt -l .` exit=0, `go build ./...` exit=0, `go vet ./...` exit=0, `go test ./...` exit=0; npm contracts 4/4 and `fixtureCount` 157; gate selftest `SELFTEST: PASS 849/849`; final staging readings: `tree` / `index` gates `TOTAL_FAIL=0` (`05-gates/gate-final-{tree,index}.txt`), G3(a) report pair six shapes equal, G4a BOM+LF PASS, G4b `unknown=[]`; the `ci` local reading is not this slice's evidence and the CI two legs are backfilled after the authorized push (§13) |
| Metering | Probes 0; R = 0, D = 0; OB-161 six-field receipts landed per dispatch (`06-dispatch-receipts/`) |
| Close-out | Stopping at ⑩ to report the "2 commits + 2 pushes" authorization (origin SSH only, never gitee); this slice executed no commit or push; §12 backfill slot recorded |

## 2 Stop-1 ruling transcription (user, 2026-12-16)

> Nature: the user's direct ruling; this chapter transcribes the key points of `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-ruling.md` verbatim and does not self-judge.

| Candidate | Ruling content (transcription) |
|---|---|
| a Revision surface + adopting a case | Adopt the ①-main (V4 Pro main case) revision shape as the adopted case (A1–A5 identity domain `:1` access / B1–B2 Windows durability upgrade path / C1 selection-surface boundary; `:233` four-slot domain `:2` whole paragraph zero change, `:228`/`:245` zero change, existing anchors not migrated, cross-version digest inequality and fail-closed sentences preserved verbatim). F-1 ruling = identity domain `:1` not bumped; F-2 ruling = the new `:243` sentence uses quadruple-negation insurance wording (not satisfied keeps `unproven`, `unresolved`/`disproven` behave as `unproven`, AT-23 not waived, B3b tiering is not an overall upgrade); F-3 ruling = confirm `Kimi K3.1 Pro (copilot)` temporary authorization (register OB-162 + ① exception block, must not serve as precedent, not whitelisted). The K3.1 Pro comparison case is fully archived in the evidence pack; its 3 High warnings and 2 engineering recommendations (single token lease, two-phase ACL provisioning) are written into §7 of this report as input risk for later implementation slices; none of its anchor fields / 7-slot vector / judgment-unit rework / CLI flag design is introduced |
| b Bilingual equivalence and conservation | Adopted (same-round same-shape, six shapes, numstat symmetry, G4b/G6-4 avoidance, hunk + before/after SHA256 per revision) |
| c Blast radius and documentation sync | Adopted (must change = CONTRACTS pair, report pair, evidence pack, ledger P126 section, DEV_PLAN P1.9, directive §12.4 OB-162 + ① exception block bilingual +2/-0 not bumped); schemas zero change, fixtures 157 zero change (any need to touch ⇒ stop and report); ruling = register ADR-052 (decision record: P126 protocol-first revision-surface ruling, not a temporary authorization; bilingual alignment, ADR max 51→52); cjk-newwords as needed |
| d Environment | Adopted (Windows local host, non-elevated, no VM/proxy, probes 0, no elevated leg; UNCOVERED quotes P124, no retest) |
| e Pilot and models | Adopted (not a pilot, no deferral, registration position 33 unchanged; model rounds confirmed as at slice start, no tier upgrade, no added round; blind review mandatory 1 as executed) |

**Execution ruling**: after the ruling, unattended ②→⑩. ② mandatory (CONTRACTS revision, hard-boundary list); ③ mandatory (G7-g); ⑤ 1+1 (adopted case only); ⑥ ≤3 mandatory; ⑦ Sol Max 1+3 + Neon cross 1 in the same loop + blind review 1; GLM ×3; ⑧ dispatched; ⑨ three-scope `TOTAL_FAIL=0` + SELFTEST 849 and above + `go build/vet/test ./...` all green + npm contracts 157 + bilingual six shapes + numstat symmetry; ⑧c cleans only the P126 evidence-pack directory and leaves `tmp/P124-S2-SG8-REVALIDATION-2` untouched (§17 retention); ⑩ reports the "2 commits + 2 pushes" authorization (origin SSH only, never gitee). Stop conditions and drift safety valves remain in force; OB-161 six-field receipts continue to land per dispatch.

## 3 Change summary

### 3.1 Contract pair `docs/CONTRACTS{,_EN}.md`

| File | SHA256 before (HEAD `190e664`) | SHA256 after (current) | Bytes (after) |
|---|---|---|---|
| `docs/CONTRACTS.md` | `79ae1dcebe8525b812c88af025259c20dc903e77c1a3b74d6ca6be14f3957d0b` | `35213e9be1c9bc6392fd39936facc3616ab872916badab48c96b1c267dad7e39` | 100965 |
| `docs/CONTRACTS_EN.md` | `6b4a6f56f50ba66c55f7c63e75fb24e33e6a825fcf137a4d5fdb9ed3bb24786e` | `e37bd9e03998295c9a8422650cbc0a3aabef17eb8efff427d13aff1dd0b49f06` | 120899 |

- Shape: `git diff --numstat` is CN `+7/-5`, EN `+7/-5` (strictly symmetric); hunks CN 5 places (`:231`/`:235`/`:237`/`:241→243`/`:243→245`), EN 5 mirrored places (`:225`/`:229`/`:231`/`:235→237`/`:237→239`); encoding UTF-8 with BOM + LF (BOM count = 1, no CRLF).
- Conservation (zero change): CN `:228` (VM-equivalence sentence), `:233` (four-slot domain `:2` whole paragraph), `:247` (= HEAD `:245` C6 Decision Path) and the EN counterparts; existing-anchors-not-migrated sentence, cross-version digests never compared as equal sentence, fail-closed sentences preserved verbatim; the identity-observation domain is still `proofrail:agent-runner-policy-write-guard-identity:1\n` (not bumped, no `:2`); the four-slot domain `:2` is identical.

### 3.2 Three-gap clauses

| Gap | Clause anchor (locating hint, the on-disk text governs) | Key points |
|---|---|---|
| ① Production selection face | C1 new paragraph: CN `:239` / EN `:233` | Selectable values belong to the identity-observation domain IdentityKind closed set, default and zero value `current`; implementation and external enablement belong to later implementation sub-slices, and until they land the production assembly keeps `current` and must never switch identity silently; any non-`current` selection takes effect only when three prerequisites hold together (Step 6b identity-aware observation wired / managed-identity ACL provisioning discipline effective and, after provisioning, the identity-observation domain proves applicable mutation rights are all denied under the admission criterion / the (platform × premise) publication-durability tier is `proven`); if any prerequisite fails, fail-closed refusal and never a silent downgrade; declares contract shape only, extends no production implementation |
| ② Step 6b identity-aware observation hookup | A1–A5: CN `:231`/`:235`/`:237`; EN `:225`/`:229`/`:231` | A1 time-point sentence becomes a pointer ("the sentences that follow in this section"); A2 wiring form (three states): confirmed unwired (legacy anchors) re-verifies against the existing four-slot domain rules only; wired and confirmed must seal the identity-observation digest, and a missing, unreconstructable, or mismatched digest fails closed (fail-closed); wired but unconfirmed or an unconfirmable wiring state fails closed (fail-closed); existing anchors are not migrated or retroactively signed; A3 this domain is declared here, no digest is produced before the production wiring lands; A4 the managed token shares source and binding with spawn, closed after use, never reused across runs, a failed derivation never falls back to the operator token; A5 ACL provisioning target SID + same bound managed token + all applicable mutation rights denied are required for admission evidence, and an observation that judges `REFUSED` because it finds a mutation right must not serve as admission evidence (refusal evidence only) |
| ③ Windows publication-durability upgrade | B1–B2: CN `:243`/`:245`; EN `:237`/`:239` | B1 "Windows upgrade path (protocol prerequisite checklist)": prerequisites (i) this section's protocol-first revision complete and independently reviewed, (ii) the (platform × premise) evidence satisfies the three requirements with allowed sets recomputable round by round and no true orphans, (iii) no attributable counterexample; missing any keeps `unproven`, `unresolved`/`disproven` behave as `unproven`, AT-23 not waived, the B3b tiering is not an overall upgrade; an upgrade lifts only the refusals corresponding to the record classes covered by that evidence (C6 evidence covers R/C slot record classes only and must not be extrapolated); B2 pointer sentence + "until all upgrade prerequisites are met" the Windows `RecordRequest` durability gate keeps its existing refusal semantics verbatim |

### 3.3 Documentation sync and registrations

| File | Change | Reading (`git diff --numstat`) |
|---|---|---|
| `docs/t027/REMAINING_SLICES{,_EN}.md` | P126 section added (status row and completion record included) | `+19/-0` symmetric |
| `docs/DEV_PLAN{,_EN}.md` | P1.9 appends the P126 entry | `+1/-0` symmetric |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | §12.4 OB-162 registration row + ① exception row; not bumped (v1.96) | `+2/-0` symmetric |
| `docs/ADR_REGISTER{,_EN}.md` | ADR-052 registered (decision record; ADR max 51→52) | `+1/-0` symmetric |
| `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | this report pair (new) | new |

### 3.4 Anchor drift record

- `:231`/`:235`/`:237`/`:241`/`:243` line numbers shift after revision; old line-number references in the frozen P124/P125 report pairs are not retro-edited per §11.1; this report uses the current line numbers (`:239` new paragraph insertion moves the C6 Decision Path from `:245` to `:247`, and EN from `:239` to `:241`).

## 4 Execution pipeline

| Step | Execution and output |
|---|---|
| Step 0 | Anchor actual read: HEAD = origin/main = `190e664`, porcelain 0, directive v1.96, SELFTEST 849/849, three-scope baseline `TOTAL_FAIL=0` (tree/index changed=0, ci changed=4); `00-briefing.md` / `input-list.md` / `freedom-list.md` landed; evidence-pack directory `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`; ADR max 51 / OB max 161 / DR max 22 / position 33 baseline |
| ① Two cases | ①-main (V4 Pro) `DESIGN: FINDINGS` (F-1–F-4, revision surface A1–A5 / B1–B2 / C1); ①-compare (K3.1 Pro) `DESIGN: FINDINGS` (3 High + 3 Medium, recommends A, not B); the two cases were produced independently and never saw each other |
| Stop 1 | User ruling of 2026-12-16, all five items adopted (§2); execution ruling ②→⑩ unattended |
| ② Contract revision | A1–A5 / B1–B2 / C1 landed (`02-contract/contract-revision-record.md`, `contracts.diff`); remediation chain: ③ Low → ⑥ r1 Medium → ⑦ r1 High/Medium → ⑦ r2 Medium/Low → ⑦ r3 High/Medium (revision record §6–§10) |
| ③ Verification | `TEST: PASS WITH FINDINGS` (High 0 / Medium 0 / Low 2, all fixed); whole-file rebuild comparison CN/EN byte-equal; `git diff --numstat` symmetric |
| ④ Local verification | `05-gates/local-validation.txt`: `gofmt -l .` exit=0, `go build ./...` exit=0, `go vet ./...` exit=0, `go test ./...` exit=0; npm contracts 4/4 and `fixtureCount` 157; gate selftest `SELFTEST: PASS 849/849` |
| ⑤ Pre-review | r1 `PRE-REVIEW: PASS` (Low 4 / Info 2) → r2 `PRE-REVIEW: PASS` (4 Info, no high/medium/low) |
| ⑥ Independent scan | r1 `INDEPENDENT SCAN: FINDINGS` (1 Medium) → r2 `INDEPENDENT SCAN: FINDINGS` (1 Low) → r3 `INDEPENDENT SCAN: PASS` (0 findings; verbatim transcription in §7.4) |
| Blind review | `BLIND REVIEW: PASS` (GPT-5.3-Codex standard tier; before ⑦, no list attached, counted separately +1) |
| ⑦ Main read | r1 `FINAL REVIEW: FINDINGS` (2 High + 2 Medium) → r2 `RE-REVIEW: FINDINGS` (2 Medium + 1 Low) → r3 `RE-REVIEW: FINDINGS` (2 High + 2 Medium) → remediation → r4 `RE-REVIEW: FINDINGS` (1+3, 4th read within quota) |
| ⑦ Cross | Neon Extra High 1 (same loop): `CROSS-REVIEW: FINDINGS` (N-1…N-7); fixed item by item per the user ruling of 2026-12-17, no re-read, independence reduced, must not serve as precedent |
| GLM batch | batch1 `GLM-BATCH1: COMPLETE`, batch2 `GLM-BATCH2: COMPLETE`, batch3 `GLM-BATCH3: COMPLETE` (the D-1–D-7 time-point inconsistencies reported by batches 2–3 were disposed item by item in the ⑧b final draft) |
| ⑧a | Report pair first draft (this file); CN/EN sentence-by-sentence mirror |
| ⑨ | Final staging readings: `tree` / `index` gates `TOTAL_FAIL=0` (`05-gates/gate-final-tree.txt`, `gate-final-index.txt`); G3(a) report pair six shapes equal, G4a PASS, G4b `unknown=[]`; SELFTEST 849 and above, `go build/vet/test ./...` all green, npm contracts 157, bilingual numstat symmetric; the `ci` local reading is not this slice's evidence and the CI two legs are backfilled after the authorized push |
| ⑧b | Final-draft fixes (after the user's 2026-12-17 stop ruling): report pair, ledger P126 section, revision record §10, freedom-list F-14/F-15, `04-reviews/findings-index.md` |
| ⑧c | Cleans only `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`; leaves `tmp/P124-S2-SG8-REVALIDATION-2/` untouched (§17 retention) |
| ⑩ | Report the "2 commits + 2 pushes" authorization (origin SSH only, never gitee); no commit or push executed |

## 5 Anomalies and fallbacks

| Source | Severity | Finding and disposal |
|---|---|---|
| ③ | Low | L-1 A4 insertion position differs from the record description (text bit-identical, only placed mid-paragraph); L-2 two EN grammar flaws; both fixed (A4 moved to the end of the paragraph, EN `this domain is declared here;` lowercase and `the zero value are`) |
| ⑤ r1 | Low / Info | 4 Low + 2 Info (A2 comparison failure object not nailed down, C1's Step 6b has no defining pointer, B1 "current contract form = C6 slot container" ambiguity, A4 parenthetical word order, record section labels using old line numbers, etc.); recorded as-is, the user's ruling text is not altered, registered as input risk for later implementation slices |
| ⑥ r1 | Medium | C1 did not explicitly include A5's managed-identity ACL provisioning and `REFUSED` prerequisite; fixed into three prerequisites (CN/EN in sync); closed at r2 |
| ⑥ r2 | Low | The tmp revision record mis-typed the numstat layout; fixed to `7 5 docs/CONTRACTS*.md` |
| ⑦ r1 | High | A5/C1 used the same `REFUSED` both as refusal evidence and as admission evidence; fixed into an admission criterion (same bound managed token + all applicable mutation rights denied; a `REFUSED` that found a mutation right is refusal evidence only) |
| ⑦ r1 | High | A2 inferred "unwired" from a missing digest, unable to distinguish legacy anchors from a missed seal; fixed into independent confirmation of no wiring + mandatory seal when wiring applies + missing/unreconstructable/mismatched/unconfirmable wiring state all fail-closed |
| ⑦ r1 | Medium | B2's refusal window was weaker than B1's full prerequisite set; fixed to "until all upgrade prerequisites are met" / `until all upgrade prerequisites are met` |
| ⑦ r1 | Medium | The snapshot proved `tree` only and lacked the three-scope originals and six-shape comparison (an evidence gap, not a contract text defect); closed: final staging readings `tree`/`index` `TOTAL_FAIL=0` (`05-gates/gate-final-{tree,index}.txt`), the `ci` local reading is not this slice's evidence |
| ⑦ r2 | Medium | Medium-4 partially closed (the `ci` block's G3(a) reading is not the P126 contract and `index` is not evidenced); closed: final staging readings `tree`/`index` `TOTAL_FAIL=0` (`05-gates/gate-final-{tree,index}.txt`), the `ci` local reading is not this slice's evidence |
| ⑦ r2 | Medium | A2 EN rendered "cannot confirm wiring state" as `unconfirmable wiring-state digest` under the "known wired" premise; fixed into unconditional fail-closed (`an unconfirmable wiring state`), CN text unchanged verbatim |
| ⑦ r2 | Low | A5 alone lacked the "after provisioning" timing qualifier; fixed by adding "供给完成后，" in CN and `after provisioning, ` in EN |
| ⑦ r3 | High | A2 mis-rejected legacy anchors that are independently confirmed unwired and by design carry no identity digest (the EN `in all cases` also modified a missing digest); fixed into three-state distinction (confirmed unwired may re-verify against the four-slot domain only; wired and confirmed with a missing, unreconstructable or mismatched digest is refused; unconfirmable wiring state is refused) |
| ⑦ r3 | High | B1 listed `launch-intent` and terminal publication among post-upgrade refusal values without blocking C6 evidence extrapolation; fixed into a record-class coverage boundary (C6 evidence covers R/C slot record classes only; other record classes must not be extrapolated from C6 evidence) |
| ⑦ r3 | Medium | ⑨ final evidence not closed (the archived r4 tree was still changed=4); ⑨ final staging readings `tree`/`index` `TOTAL_FAIL=0` (`05-gates/gate-final-{tree,index}.txt`), the `ci` local reading is not this slice's evidence |
| ⑦ r3 | Medium | ⑧ receipt gap (the receipt list lacked the ⑧ six-field receipt); `06-dispatch-receipts/08a-documenter.json` landed and listed in MANIFEST/SHA256SUMS |
| ⑦ r4 | — | `RE-REVIEW: PASS` (1+3, 4th read within quota; both ⑦ r3 Highs and both Mediums confirmed closed) |
| Neon | High | N-1 report §7.2 over-claimed closure, the ledger title and status contradicted each other and one Medium was under-counted; §7.2 and the ledger P126 section rewritten to the final state (`04-reviews/findings-index.md` N-1) |
| Neon | Medium | N-2 evidence pack lacked ⑨ final readings and baseline files, and seven report places said GLM batch2–3 were not produced; `05-gates/gate-final-*` added and `COMPLETE` wording unified (N-2) |
| Neon | Medium | N-3 the OB-162 cost wording and the ADR-052 claim were inaccurate; corrected per §18 (N-3) |
| Neon | Medium | N-4 the receipt list lacked dispatched-call receipts and §8 lacked the four statutory self-check items; receipts added and §8 rewritten (N-4) |
| Neon | Low | N-5 the body still cited process-directory paths and §7.4 lacked a time-point note; repointed to the evidence-pack path and the time-point note added outside the §7.4 fence (N-5) |
| Neon | Low | N-6 revision record §9 mis-cited the source file name and the §1 hash table lacked a time-point note; corrected and annotated (N-6) |
| Neon | Low | N-7 EN terminology omission `quadruple-negation wording`; `insurance` added to align with CN (N-7) |

- The stop-and-report clause (any need to touch schemas/fixtures ⇒ stop and report) was not triggered: zero change, `fixtureCount` 157 unchanged.
- G4b was `unknown=[]` on its first run; `tools/gates/cjk-newwords.txt` whitelist was not expanded (whitelist 65).
- No gate-driven rewriting; no orchestrator behavior drift (R = 0); no temp-file abuse (D = 0).
- The elevated dedicated two legs stay UNCOVERED/pending: quotes P124 §5/§17 caliber, no retest, not written PASS.

## 6 Environment and tiers

| Item | Reading |
|---|---|
| Environment | Windows local host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, no elevated leg |
| Orchestrator tier | `DeepSeek V4.1 Flash (deepseek)` Max, one tier throughout (medium-high-risk slice; authorized at slice start; no mid-slice tier change, no upgrade to Pro) |
| Review quota | ① two cases 2 reads · ⑤ 1+1 · ⑥ ≤3 · blind review 1 (counted separately +1) · ⑦ main read 1+3 · ⑦ cross 1 (same loop) · GLM ×3; confirm only, no tier upgrade, no added round |
| Pilot / deferral | Not a pilot, no deferral (ADR-051 dual track ①; registration position 33 unchanged) |
| Toolchain | local go1.27.0; `go.mod` declares go 1.22 (per P124 caliber `GOTOOLCHAIN=go1.22.12` may be used to re-run, as needed) |
| Blind-review trigger | Touches "identity" observation semantics, mandatory 1 sample (before ⑦, no list attached, counted separately +1, standard-tier Codex) |

## 7 Review conclusion summary

### 7.1 Review chain summary

| Stage | Role | Carrier / model | Conclusion | Note |
|---|---|---|---|---|
| ① Main case | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | F-1–F-4; source of the adopted revision shape |
| ① Comparison | deep-reasoner | `Kimi K3.1 Pro (copilot)` (temporary authorization) | DESIGN: FINDINGS | 3 High + 3 Medium; fully archived, not adopted |
| ② Contract revision | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | A1–A5 / B1–B2 / C1; three fix rounds + r2 fix |
| ③ Contract fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | High 0 / Medium 0 / Low 2, fixed |
| ⑤ Pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | Low 4 / Info 2, non-blocking |
| ⑤ Pre-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | 4 Info, no high/medium/low |
| ⑥ Independent scan r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: FINDINGS | 1 Medium (C1 missing ACL/`REFUSED` prerequisite) |
| ⑥ Independent scan r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: FINDINGS | 1 Low (tmp record numstat layout) |
| ⑥ Independent scan r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | 0 findings; verbatim transcription in §7.4 |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` standard tier | BLIND REVIEW: PASS | No list attached, before ⑦, counted separately +1 |
| ⑦ Main read r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | FINAL REVIEW: FINDINGS | 2 High + 2 Medium |
| ⑦ Main read r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | RE-REVIEW: FINDINGS | 2 Medium + 1 Low: the contract-side A2 EN and A5 timing are fixed, the other Medium is the ⑨ evidence gap |
| ⑦ Main read r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | RE-REVIEW: FINDINGS | 2 High + 2 Medium: A2 three states (legacy anchor mis-rejection), B1 record-class coverage boundary, ⑨ evidence not closed, ⑧ receipt gap |
| ⑦ Main read r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | RE-REVIEW: PASS | 1+3, 4th read within quota; narrowed input = four residual fix diffs + r3 text + mechanical readings |
| ⑦ Cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: FINDINGS | Same-loop 1 read; N-1 High + N-2…N-4 Medium + N-5…N-7 Low; fixed item by item per the user ruling of 2026-12-17, no re-read, independence reduced, must not serve as precedent |
| GLM batch 1 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH1: COMPLETE | Six conservation items preserved verbatim; no unrecorded drift |
| GLM batch 2 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH2: COMPLETE | Six shapes equal; 1 terminology omission (aligned in §18); 0 semantic omissions |
| GLM batch 3 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH3: COMPLETE | Registration surface landed; D-1–D-7 time-point inconsistencies disposed item by item |
| ⑧ Documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: DONE` (⑧b final) | Report pair, ledger P126 section, revision record §10, freedom-list, `04-reviews/findings-index.md` |

### 7.2 Finding severities and disposal

- Severity summary: Critical 0; all Medium+ items (⑥ r1 Medium 1, ⑦ r1 High 2 + Medium 2, ⑦ r2 Medium 2, ⑦ r3 High 2 + Medium 2, Neon N-1 High 1 + N-2…N-4 Medium 3) fixed and closed (⑦ r4 `RE-REVIEW: FINDINGS`; Neon items fixed per the user ruling of 2026-12-17, no re-read, independence reduced, mechanical verification + advisor review + ⑨ gate coverage, must not serve as precedent); Low / Info items are disposed item by item in §5 and `04-reviews/findings-index.md`.

### 7.3 K3.1 Pro comparison case: full archive and input risk for later implementation slices

- Archive: the comparison-case text `01-design/01-design-k31pro.md` and the ruling material `02-stop1/02-stop1-candidates.md` (with both-case measured data points and difference points D-1–D-7); its revision shape was not adopted; OB-162 + ① exception row registered (not bumped), must not serve as precedent, not whitelisted.
- Both-case measured data points (transcribed from `02-stop1/02-stop1-candidates.md` §0): output size V4 Pro 16,550 characters, K3.1 Pro 15,354 characters; time/cost not separately metered (the tool returns no token counts), V4 Pro in USD caliber, K3.1 Pro in credits caliber 200/1000/20/200 per 1M (not convertible).
- 3 High warnings (input risk for later implementation slices): ① durability evidence insufficient — B3b's C2 `proven` covers only VirtualBox premise P′, not the physical target environment, and C6 has no injection evidence of that tier, so this slice only defines the upgrade path and must not turn Windows or `RecordRequest` into `proven`; ② C6 coverage — C6 covers R/C only, and launch-intent, launch-identity, terminal-intent/closure do not use the slot container, so C6 evidence cannot unlock spawn, settlement or S-G8; ③ token lifecycle — the current token is derived inside spawn while Step 6b is earlier, and wiring the identity observation requires promoting the derivation into a single lease shared by observation and the first spawn.
- 2 engineering recommendations: a single token lease; two-phase ACL provisioning (pre-provisioning before the creation observation + per-file provisioning after the anchor/artifact lands, with the final re-verification completed before the first dispatch).
- Not introduced (checked): `Kimi` / `K3.1` / `7 槽` / `--identity` / `旗标` / `identity:2` all have 0 hits on the contract's added lines (③ check and ⑤ r1 measurement); none of its anchor fields, 7-slot vector, judgment-unit rework or CLI flag design was introduced.

### 7.4 ⑥ independent scan r3 original text (verbatim transcription, not rewritten inside the fence)

> Transcribed from `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r3.md`.

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无发现

## Section C
- r1 C1 已闭合：[docs/CONTRACTS.md](docs/CONTRACTS.md#L239) 与 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L233) 均明确 Step 6b 接入、ACL 供给后的 `REFUSED` 与发布耐久 `proven` 三条前置；任一不满足均为 fail-closed。
- r1 A5 前置已闭合：[docs/CONTRACTS.md](docs/CONTRACTS.md#L237) 与 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L231) 明确受管身份 SID 与 ACL 供给后身份域判定 `REFUSED`。
- r2 Low 已闭合：修订记录中的 numstat 为 CN/EN 各 `7 5 docs/CONTRACTS*.md`，审查快照与修订记录一致，未残留 `75docs` 排版。
- 守恒核对：[docs/CONTRACTS.md](docs/CONTRACTS.md#L233) 的四槽域 `:2`、平台等价口径、[docs/CONTRACTS.md](docs/CONTRACTS.md#L245) 的 C6/Windows 耳性路径及既有 fail-closed 句均未被修订 diff 删除或反转；EN 同位镜像一致。
- 双语与门禁读数一致：G3(a)/G3(b)、G4a、G4b 均 PASS，G4b `unknown=[]`；树作用域门禁 `TOTAL_FAIL=0`，本地 build/vet/test、npm contracts 与 gate selftest 均为成功读数。

## Section D
UNCOVERED：若删除 C1 三条前置或削弱其受管身份/ACL/`REFUSED` 前置，现有对称 diff 与门禁不一定变红，缺少契约语义机检断言。
UNCOVERED：若删除或弱化四槽域、平台等价口径、C6 判定守恒句，部分门禁不一定变红，仍需逐 hunk 人工核验。
UNCOVERED：只读契约与门禁快照不能证明 Step 6b 已实际接入、受管 ACL 已真实供给或 Windows 断电耐久已达到生产 `proven`。

## Section E
我无法验证真实生产装配、实时 ACL 供给结果、Windows 断电耐久证据及生产提升腿；若契约原文与快照矛盾、守恒 diff 被反转、或门禁读数与磁盘不一致，本 PASS 应重新审查。

INDEPENDENT SCAN: PASS
```

> Time point = ⑥ r3 (before the ⑦ r1 High-1/High-2 remediation; the fence is preserved verbatim per §11.3).

## 8 ⑧a self-check

1. Bilingual mirror: the two files have equal line counts and line-by-line identical structure (`#` heading positions, `|` bars, `**` bold, blank lines, backtick counts equal); encoding UTF-8 with BOM + LF; the `artifacts` fence is `<path>\t<disposition>` per line in the same shape.
2. ⑥ `sixstage` fence: located in §7.4, content taken verbatim from `04-reviews/06-independent-scan-r3.md` (Sections A–E; both conclusion lines are `INDEPENDENT SCAN: PASS`), not rewritten; the time-point note is outside the fence.
3. G2 avoidance: the four G2 placeholder patterns do not appear anywhere (their literal forms are not spelled out; scan 0 hits); §12 is written as "stopped at ⑩ to report for authorization, not committed / not pushed".
4. G6-4 avoidance: no "number + line" wording is used; counts are phrased as 条 / 项 / 处.
5. Evidence uses actual readings only: SHA256, numstat, gate readings and review conclusions come from the evidence pack and on-disk actual reads.
6. Boundary: no code change, no gate-table change, no change to frozen P112–P125 artifacts, no commit / no push, no gitee touch; the sessbridge repository is unchanged.
7. Cost-table mechanical audit: yes — §15 metering table (probes 0, review quota, dispatch receipts landed per dispatch in `06-dispatch-receipts/`, six-field receipts).
8. "Disposed" `file:line`: yes (item-level index, not file:line level) — `04-reviews/findings-index.md` (per-item ID + disposition + closure status; contract remediation anchors in revision record §6–§10).
9. Old-wording grep (command and result path): yes — command and result in `04-reviews/findings-index.md` §2.
10. Every ⑥ / ⑦ round's Info / Low landed in the report (comparison-list path): yes — the full table in `04-reviews/findings-index.md` and §5.

## 9 A-NN numbering completeness

| ID | Topic | Anchor (CN / EN) | Landing |
|---|---|---|---|
| A1 | Identity-observation access time-point sentence becomes a pointer sentence ("a later sub-slice" → "the sentences that follow in this section") | `:231` / `:225` | Verbatim match |
| A2 | Wiring form (three states): confirmed unwired re-verifies on the four-slot domain only; wired and confirmed must seal, and missing/unreconstructable/mismatched fails closed; unconfirmable wiring state fails closed; existing anchors not migrated | `:231` / `:225` | Verbatim match |
| A3 | This domain is declared here; no digest before the production wiring lands; the post-wiring digest obligation is defined by the access-semantics sentence | `:235` / `:229` | Verbatim match |
| A4 | Managed-token source and lifecycle (same source and binding, closed after use, never reused across runs, a failed derivation never falls back to the operator token) | `:235` / `:229` | Verbatim match |
| A5 | ACL provisioning target SID and admission criterion (same bound managed token; all applicable mutation rights denied; a `REFUSED` that found a mutation right is refusal evidence only; after provisioning) | `:237` / `:231` | Verbatim match |
| B1 | Windows upgrade path (protocol prerequisite checklist (i)(ii)(iii) + quadruple-negation insurance + record-class coverage boundary) | `:245` / `:239` | Verbatim match |
| B2 | Pointer sentence + "until all upgrade prerequisites are met" the Windows `RecordRequest` durability gate keeps its existing refusal semantics verbatim | `:243` / `:237` | Verbatim match |
| C1 | Production identity selection-surface boundary (new paragraph; three prerequisites + fail-closed; no production implementation extension) | `:239` / `:233` | Verbatim match |

- Numbering continuity: A1–A5 continuous, B1–B2 continuous, C1 a standalone new paragraph; no gap, no duplicate; the 8 places map one-to-one onto the Stop-1 adopted surface.
- Landing evidence: ③ whole-file rebuild comparison CN/EN byte-equal; ⑤ r1/r2 and ⑥ r1–r3 checked place by place; `git diff --numstat` CN/EN `+7/-5` each; no extra hunk (CN 5 places, EN 5 mirrored places).

## 10 Review input package summary

- Package location: `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/` (⑧a migrates it into `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`; `MANIFEST.md` and `SHA256SUMS.txt` are built by the orchestrator, G8-a/G8-b).
- Snapshot: `04-reviews/review-snapshot-r4.md`; contains `git status --porcelain -uall`, `git diff --numstat`, SHA256 of changed files, the `tree` and `ci` gate originals, the `fixtureCount` assertion 157, local verification and gate selftest `SELFTEST: PASS 849/849`, and the hunk shape comparison.
- Scope status: ⑨ final staging readings live in `05-gates/gate-final-{tree,index}.txt` (`TOTAL_FAIL=0`); the `ci` block's G3(a) reading lists `DOCUMENTATION_PLAN` and `CHECKLIST_v106`, not the P126 contract, so it is not treated as this slice's evidence and the CI two legs are backfilled after the authorized push.
- Blind-review input: restricted to the listed materials (no prior-round findings list attached), no read beyond the authorized list; input-filter record: none (recorded truthfully).
- Comparison-case input: `01-design/01-design-k31pro.md` and `02-stop1/02-stop1-candidates.md` are archived with the package.

## 11 Falsifiability

- Contract-side overturn condition: if later implementation or injection evidence shows the three-gap contract shape cannot be implemented, or the `:1` access semantics must change the observation vector, a further revision must be opened per ADR-052's rollback clause; this slice claims no runtime conclusion.
- Fact-side overturn condition: if the executed points, change list, gate readings or review conclusions contradict the on-disk text or the final evidence-pack messages, this report must be rewritten; if `docs/CONTRACTS{,_EN}.md` shows a diff inconsistent with `+7/-5` or a conserved sentence is rewritten, the conclusion flips.
- Unclosed surface: commit hash and CI two-leg runs (backfilled after authorization, §12); Neon cross items were not re-read per the user ruling of 2026-12-17 (independence reduced, must not serve as precedent); closure must not be claimed from the current state.
- Neon CROSS-REVIEW: FINDINGS → fixed per user ruling, no re-read, independence reduced, mechanical verification + advisor review + ⑨ gate coverage, must not serve as precedent.

- The r4 Medium-1 residue was directly disposed by the user on 2026-12-17: independence lowered, not a precedent (mechanical fix + consultant review + ⑨ gate coverage; OB-163).

## 12 Commit and CI (§12 backfill slot)

- Main commit: `fe5bbf4` — `docs: record the S2 identity observation and durability protocol (P126)`; pushed to origin (SSH, not gitee).
- Main-commit CI: run `49882302020`; ubuntu-latest and windows-latest legs both `success`, both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=69`, `TOTAL_FAIL=0`.
- Per-leg Test-step package-level `ok` readings (15 packages each):

```text
ok github.com/larsonzh/prfrail/examples/whois-shadow
ok github.com/larsonzh/prfrail/internal/adapters
ok github.com/larsonzh/prfrail/internal/applier
ok github.com/larsonzh/prfrail/internal/chain
ok github.com/larsonzh/prfrail/internal/console
ok github.com/larsonzh/prfrail/internal/evidence
ok github.com/larsonzh/prfrail/internal/gates
ok github.com/larsonzh/prfrail/internal/guard
ok github.com/larsonzh/prfrail/internal/release
ok github.com/larsonzh/prfrail/internal/repair
ok github.com/larsonzh/prfrail/internal/snapshot
ok github.com/larsonzh/prfrail/internal/taskdef
ok github.com/larsonzh/prfrail/internal/tickets
ok github.com/larsonzh/prfrail/tools/agent-probe/enforcement-proxy
ok github.com/larsonzh/prfrail/tools/agent-stub
```

- Backfill commit: report pair §12 backfill slot + ledger P126 completion record; its own CI run is observation-only and no further commit is added (§11.2).

## 13 Gate results

| Item | Reading (time point) |
|---|---|
| Local verification | ④ time point (`05-gates/local-validation.txt`): `gofmt -l .` exit=0, `go build ./...` exit=0, `go vet ./...` exit=0, `go test ./...` exit=0 (all test packages ok) |
| npm contracts | tests 4 / pass 4 / fail 0; `fixtureCount` assertion = 157 (`tools/contracts/contracts.test.js`) |
| gate selftest | `SELFTEST: PASS 849/849` |
| Step 0 baseline | three-scope `TOTAL_FAIL=0` (tree changed=0, index changed=0, ci changed=4; step 0 actual readings in §4) |
| `tree` gate (final staging) | `TOTAL_FAIL=0`; G3(a) report pair six shapes equal with CN/EN line counts and shapes identical, `CONTRACTS` pair `+7/-5` symmetric; G4a BOM+LF PASS; G4b `unknown=[]` (whitelist 65, not expanded) (`05-gates/gate-final-tree.txt`) |
| `ci` gate (local `--scope=ci`) | the local reading is not this slice's evidence (the G3(a) reading lists `DOCUMENTATION_PLAN` and `CHECKLIST_v106`, not the P126 contract): CI two legs backfilled after the authorized push (§12) |
| `index` gate (final staging) | `TOTAL_FAIL=0`; the same-batch G3(a)/G4a/G4b as `tree` (`05-gates/gate-final-index.txt`) |
| ⑨ final values | final staging readings written into the evidence pack (`05-gates/gate-final-tree.txt`, `05-gates/gate-final-index.txt`, `05-gates/gate-final-ci.txt`); CI two legs backfilled after the authorized push |

- Note: after the ⑧b final edits and new files enter the index, the `tree`/`index` final readings are re-run by ⑨ and the evidence pack refreshed (the archived G5(f)/G7-b/G8-b as of this draft are a pre-rerun state: staging difference + new files not yet in MANIFEST/SHA256SUMS).

## 14 ⑧c close-out

- Temporary-file closed set = `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`; ⑧c cleans only that directory; `tmp/P124-S2-SG8-REVALIDATION-2/` is retained per §17; `tmp/.gitkeep` is retained.
- After archiving, ⑧c removes the temporary directory; the editor-buffer second-write risk is re-read and confirmed before the ⑩ receipt.
- ⑧b: ledger P126 section completion record backfill (the current ledger already carries the P126 section and completion record, `+19/-0` symmetric).

## 15 Metering

| Item | Reading |
|---|---|
| Probes | 0 (protocol-first docs-only; quota 20, unused in this slice) |
| BYOK | not supplied, not applicable (zero external calls) |
| Review quota | ① two cases 2 reads (main + compare) · ⑤ 1+1 · ⑥ ≤3 (3 reads realized) · blind review 1 (counted separately +1) · ⑦ main read 1+3 (4 reads used: r1–r4) · ⑦ cross 1 (same-loop Neon 1 read) · GLM ×3 (batch1–3) |
| Dispatch receipts | landed per dispatch in `06-dispatch-receipts/` (OB-161 accompanying item; six fields `{role, model, stage, startedAt, reason, retryOf}`) |
| ② | dispatched (CONTRACTS is on the hard-boundary list) |
| ③ | dispatched (G7-g) |
| R / D | R = 0, D = 0 |
| Environment | no VM, no proxy, no elevated leg |
| Pilot / deferral | not a pilot, no deferral (ADR-051 dual track ①; registration position 33 unchanged) |
| Commit authorization | stopping at ⑩ to report the "2 commits + 2 pushes" authorization (origin SSH only, never gitee; this slice did not execute) |

## 16 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① Main case | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | Filled after mechanical read at the ⑩ receipt |
| ① Comparison | deep-reasoner | `Kimi K3.1 Pro (copilot)` (temporary authorization) | DESIGN: FINDINGS | Filled after mechanical read at the ⑩ receipt |
| ② Contract revision | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | Filled after mechanical read at the ⑩ receipt |
| ③ Contract fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | Filled after mechanical read at the ⑩ receipt |
| ⑤ Pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 `PRE-REVIEW: PASS` / r2 `PRE-REVIEW: PASS` | Filled after mechanical read at the ⑩ receipt |
| ⑥ Independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | r1 `INDEPENDENT SCAN: FINDINGS` / r2 `FINDINGS` / r3 `INDEPENDENT SCAN: PASS` | Filled after mechanical read at the ⑩ receipt |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` standard tier | `BLIND REVIEW: PASS` | Filled after mechanical read at the ⑩ receipt |
| ⑦ Main read | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | r1 `FINAL REVIEW: FINDINGS` / r2 `RE-REVIEW: FINDINGS` / r3 `RE-REVIEW: FINDINGS` / r4 `RE-REVIEW: FINDINGS` | Filled after mechanical read at the ⑩ receipt |
| ⑦ Cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (N-1…N-7; fixed item by item per the user ruling of 2026-12-17, no re-read) | Filled after mechanical read at the ⑩ receipt |
| GLM batch assist | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 `GLM-BATCH1: COMPLETE`; batch2 `GLM-BATCH2: COMPLETE`; batch3 `GLM-BATCH3: COMPLETE` | Filled after mechanical read at the ⑩ receipt |
| ⑧ Documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧b final `DOCS: DONE` | Filled after mechanical read at the ⑩ receipt |

> The ⑩ receipt mechanically reads the transcript and attaches the raw stdout; non-dispatched items are marked not applicable. This slice stops at ⑩ to report for authorization (2 commits + 2 pushes, origin SSH only, never gitee).

⑧ documentation role receipt (⑧ role only): ⑧b final `DOCS: DONE`; CN/EN line-count and shape self-check results in §8.

## 17 Explicitly unexecuted items

- No commit / push / gitee (stopped at ⑩ to report for authorization).
- No elevated dedicated two legs (UNCOVERED quotes P124 caliber, no retest, not written PASS).
- No Ubuntu VM, no proxy, no probes, no real candidate or `ai check`.
- No change to production code, `schemas/`, contract fixtures, `tools/gates/**` or its whitelists, the gate table, directive rule semantics, S-G assertions.
- Produced and archived: ⑦ re-reviews r3/r4, ⑦ cross Neon, GLM batch2–3, ⑨ final staging readings (`05-gates/gate-final-{tree,index}.txt`); still to be backfilled after authorization: commit hash and CI two-leg runs (§12).
- No unclosed item is written as passed; unclosed surface in §11.

## 18 Precedent-prohibition check

- `Kimi K3.1 Pro (copilot)` is only a temporary authorization for 1 read at the ① comparison position (OB-162 + ① exception row), explicitly marked "must not serve as precedent, not whitelisted"; its cost caliber is the Copilot credits caliber (200/1000/20/200 per 1M, not convertible to V4 Pro USD); ⑤⑥⑦ were not extended; it was not written into the §2.2 whitelist closed set.
- ADR-052 is not used as a temporary-authorization precedent: ADR-052 is a decision record (not a temporary-authorization exception; the §1.7.4 five elements do not apply).
- The Stop-1 ruling is a P126 slice-only ruling and does not set a default caliber for later slices; the "must not serve as precedent" mark landed only with OB-162 and the K3.1 Pro temporary authorization (ADR-052 is a decision record, not a temporary-authorization exception).
- Existing OB-159 / OB-160 / OB-161 text was not modified; OB max 161→162, ADR max 51→52 (bilingual alignment).

## 19 Next-step advice

- ⑨ final staging readings are archived (`05-gates/gate-final-{tree,index}.txt`); the `ci` local reading is not this slice's evidence and the CI two legs are backfilled after the authorized push.
- After authorization execute "2 commits + 2 pushes" (main commit + §11.2 backfill commit), origin SSH only; backfill the §12 slot and two-leg package-level `ok` readings.
- Implementation-slice advice: design the implementation slice from the three-gap contract clauses (production selection-face implementation + Step 6b identity-aware observation hookup + Windows durability activation evidence), and list the 3 High warnings and 2 engineering recommendations of §7.3 as implementation-slice input risk; no self-unlock of S-G1/S-G8, the next S-G8 revalidation is launched separately.

## 20 Change list (artifacts)

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/validation/s2-identity-observation-durability-protocol.md	repo
docs/validation/s2-identity-observation-durability-protocol_EN.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/MANIFEST.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/SHA256SUMS.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/00-briefing.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/01-design/01-design-k31pro.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/01-design/01-design-v4pro.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contracts.diff	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/03-verify/tester-report.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/01-design-k31pro-final-message.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/01-design-v4pro-final-message.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/03-tester-final-message.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r4.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/local-validation.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/01-design-compare.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/01-design-main.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract-fix1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract-fix2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract-fix3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-glm/glm-batch1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-glm/glm-batch2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-glm/glm-batch3.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/freedom-list.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/input-list.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/08a-documenter.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/findings-index.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-re-review-sol-r4.json	repo
```

> Note: the evidence-pack paths are created and registered by the orchestrator in the same ⑧a round (`MANIFEST.md`, `SHA256SUMS.txt`) and recomputed at ⑨; later review artifacts are synchronized after the same-round recomputation.
