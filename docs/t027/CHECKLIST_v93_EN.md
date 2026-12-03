# Task checklist (cross-session snapshot v93 - after P109 closeout - queue empty)

Generated: 2026-12-03. HEAD = `be287b5`; directive = v1.93 (unchanged by this snapshot); P109 main commit `97ebc52` (run `47087628802`, both legs success) and backfill `be287b5` (run `47088996909`, both legs success, observational only).

**Supersession**: this version supersedes v92 (`docs/t027/CHECKLIST_v92{,_EN}.md` frozen, not rewritten).

**Structure note**: same as v84 (section 一 anchors -> section 二 fact pack -> section 三 completed slices -> section 四 execution queue -> section 五 watch items -> section 六 pending rulings -> sections 七 / 八 / 九 pointers -> section 十 opening -> section 十一 one-line status); the rule bodies of sections 七-九 already live in directive section 13 and are not copied here.

**Changes in this version (relative to v92)**:

- ① Section 一 anchors refreshed: HEAD `be287b5`; directive **v1.93** (unchanged by this snapshot); SELFTEST **820/820** (unchanged); the rolling window drops v90 and now holds v91 / v92 / v93, with v91 (229) recorded as-is, v92 (226) re-checked here, and the v93 own count left to v94.
- ② Section 二 becomes the P109 fact pack (`CLOSED`, behaviour-change implementation `[PILOT]`, size M; R = 0, D = 0; main commit `97ebc52` + backfill `be287b5`; **the pilot passes**, ruled by the user on 2026-12-03 with dual-track ① holding).
- ③ Section 三 appends the P109 row (v92 forty-five rows retained = forty-six rows).
- ④ Section 四 queue update: P109 discharged; **next item = none (queue empty, paused)**; "after that" = the verification slice `S2-SG8-VALIDATION` (its start must first handle the `CONTRACTS.md:230` residual duty) -> the pre-S2 re-evaluation (S-G1 / S-G8).
- ⑤ Section 五 watch items: watching 6 / under discussion 3 / to do 1 unchanged; mechanical readings ADR max 50 / OB max 156 / the 33rd deferral; **new note**: the DR-FIX reassessment has turned into a record item by the P109 pilot pass (the §12.4 OB-14 disposition cell is updated by a later governance slice).
- ⑥ Section 六 pending rulings: **none** (the pilot ruling is complete); expected = the naming of the verification slice.
- ⑦ Annex A: **one closed item** - the "DR-FIX reassessment merged-ruling obligation" is terminated by the P109 pilot pass (dual-track ① turns it into a record item); **one new item** = the `CONTRACTS.md:230` run-side argv-summary duty (registered by P109; carrying trigger = must be handled before the verification slice starts); Annex B verbatim.
- ⑧ Sections 十 / 十一 refreshed, and the `DOCUMENTATION_PLAN{,_EN}` pointer now names v93.

## §一 Current anchors (check these 7 numbers first)

**Rolling window = the latest 3 versions (v91 / v92 / v93)**; v90 has been evicted (same rule that evicted v52).

| Item | Value | Check command |
|---|---|---|
| HEAD | `be287b5` | `git rev-parse --short HEAD` |
| origin/main | `be287b5` | `git rev-parse --short origin/main` |
| Directive version | **v1.93** | head of `docs/DELIVERY_DIRECTIVE.md` |
| SELFTEST | **820/820** | `node tools/gates/gate.js --selftest` |
| Three scopes | **all TOTAL_FAIL=0** | `gate.js --all --skip-base --scope=index` / `tree` / `ci` |
| v91 whole-file lines | **229** (LF count, CN / EN symmetric; recorded as-is) | LF count of `docs/t027/CHECKLIST_v91{,_EN}.md` |
| v92 whole-file lines | **226** (LF count, CN / EN symmetric; **re-checked here**) | LF count of `docs/t027/CHECKLIST_v92{,_EN}.md` |

> The HEAD in this snapshot, `be287b5`, is the generation-time anchor after the P109 backfill commit; once v93 lands the HEAD moves on, so trust `git rev-parse --short HEAD` then. The v93 own line count is left to v94.

> Mechanical readings: ADR max = **50**; OB max = **156**; DR max = **20**; pilot deferral independent slot = the 33rd time (OB-156, registered at P108 step 0).

> Rolling window = the latest 3 versions (v91 / v92 / v93), with v90 evicted; if 2 or more items disagree, trust the repository and report the terminal readings before continuing.

`tmp` fixed assertion: top level = `.gitkeep` + `gates-cache` (with `base` and `g4b` underneath). **The P108 and P109 temp directories were cleared during ⑧c**, so this assertion does not include either.

## §二 P109 fact pack

- **Slice / size**: `S2-ENFORCEMENT-ASSEMBLY` (S2 enforcement real-candidate assembly · behaviour-change implementation) / **M**; tier **[PILOT]** (pilot candidate); controller `DeepSeek V4.1 Flash` High at launch, switching to `DeepSeek V4 Pro` High for ②→⑩ (the V4 Pro tier is an operator environment setting High→Max, see report §14); stop 1 adopted the whole batch a-e on 2026-12-03 (including the two e specials: GLM optional with no floor, F-7 / the controller is authorized to switch to Pro for ②→⑩).
- **Goal**: ① real-candidate argv injection (`--agent-run-args` filling `RunArgs`); ② the enforcement matrix re-established as "fact declaration ↔ argv enforcement" with an assembly-time per-side two-way check (before `requireProbePermit`); ③ full run-side `FrozenSpawn` reconciliation (single env snapshot); ④ KL-1 registered as it stands and KL-4 process-level concurrency tests; ⑤ the contract coverage check (zero contract change). The real end-to-end run and the S-G8 verification body stay in the verification slice.
- **Outcome**: **`CLOSED`** (behaviour-change implementation). Review chain ① one read `DESIGN: DONE`, ⑤ two reads (r1 `PASS WITH FIXES` 2 Medium -> r2 `RE-REVIEW: PASS`), ⑥ two reads (r1 `FINDINGS` 4 Medium + 1 Low -> r2 `INDEPENDENT SCAN: PASS`), ⑦ two reads (r1 `FINDINGS` 1 High + 1 Medium + 1 Info -> r2 `RE-REVIEW: PASS`), with no Medium+ left open; R = 0, D = 0 (①②③ all dispatched to their carriers); GLM 0, zero probes.
- **Pilot ruling (user ruling on 2026-12-03, dual-track ① holds)**: all five §12.1 metrics pass (self-capture rate 8/8 ≥ 3/4, rework ③1/④0 ≤2, ⑦ wasted rounds 0, controller fallback R=0 ≤3, user-found omissions 0) => this directive is deemed to pass the pilot; the DR-FIX reassessment turns into a record item, the §12.2 rollback path is not triggered, and the 33rd-deferral series ends.
- **Deliverables**: report pair `docs/validation/s2-enforcement-assembly{,_EN}.md` (207 lines, §10 pilot / §14 notes); evidence pack `docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/` (7 entries, including `MANIFEST.md` and `SHA256SUMS.txt`); the ledger P109 block and completion record.
- **Scope expansion (registered truthfully)**: the inert enforcement-surface flags in `tools/agent-stub/main.go` (driven by ⑦ H2, a test-tool parsing surface), ratified by the user after the fact and not a precedent (report §2/§14).
- **Contract boundary**: zero contract change (`CONTRACTS` / `schemas` / fixtures untouched); the `CONTRACTS.md:230` run-side argv-summary duty is registered as a residual item (carrying trigger = must be handled before the verification slice starts, protocol first or folded into the verification slice).
- **Commit and CI**: main commit `97ebc52` (21 paths, +2850/-5; run `47087628802` green on both legs, both legs `SELFTEST: PASS 820/820`, `changed=21`, `TOTAL_FAIL=0`, the Ubuntu leg including Race and FullChain) + backfill `be287b5` (4 paths; run `47088996909` green on both legs, observational only).
- **⑨ first-run failure (registered truthfully)**: a shared-terminal leftover `PROOFRAIL_EVIDENCE_DIR` environment variable -> 37 false failures; fully green after clearing it (an environment accident, not a code defect).
- **tmp and leftovers**: the P109 temp directory was cleared during ⑧c (the `tmp` top level is back to two entries); no leftovers.

### Annex A: obligation hand-over (this version: **one closed + one new**)

- **Closed item here**: **the "DR-FIX reassessment merged-ruling obligation" is terminated by the P109 pilot pass** (dual-track ① turns it into a record item; the §12.2 rollback is not triggered; landing point = the §12.4 OB-14 disposition cell, updated to "turned into a record item" by a later governance slice).
- **New item here**: **the `CONTRACTS.md:230` run-side argv-summary duty** (registered by P109; carrying trigger = must be handled before the verification slice starts, protocol first or folded into the verification slice); carrier = the verification slice `S2-SG8-VALIDATION`; landing point = that slice's start design and its report residual section.
- **Existing obligation copied**: none (the OB-156 33rd-deferral registration duty was honoured by P108 step 0; the historical hand-over trace lives in the v92 Annex A).
- **Convention**: in use since v59; a landing slice entry must carry the admission-condition face.

### Annex B: AT-23 stage 2 status (unchanged)

- **Status**: A1 ruled "not applicable" (user ruling on 2026-11-09; not a permanent ban).
- **Executable object before S2**: none (R-3 = (A)).
- **Restart path**: if the user later rules to restart stage 2, a real enforcement hookup (S2) or an alternative path must exist first.
- **Natural restart point**: S2 starts -> enforcement really hookup -> S-G8 unlocks -> R-3 re-evaluated.

## §三 Completed slices (recent baseline)

**v63 §三 already held sixteen P64-P80 rows; v64 appended P81; v65 appended P82; v66 kept v65 and appended P79 (nineteen); v67 -> P83 (twenty); v68 -> P84 (twenty-one); v69 -> P86 (twenty-two); v70 -> P85 (twenty-three); v71 -> P87 (twenty-four); v72 -> P88 (twenty-five); v73 -> P89 (twenty-six); v74 -> P90 (twenty-seven); v75 -> P91 (twenty-eight); v77 -> P93 (twenty-nine); v78 -> P94 (thirty); v79 -> P95 (thirty-one); v80 -> P96 (thirty-two); v81 -> P97 (thirty-three); v82 -> P98 (thirty-four); v83 -> P99 (thirty-five); v84 -> P100 (thirty-six); v85 -> P101 (thirty-seven); v86 -> P102 (thirty-eight); v87 -> P103 (thirty-nine); v88 -> P104 (forty, forty-one rows); v89 -> P105 (forty-two rows); v90 -> P106 (forty-three rows); v91 kept the v90 forty-three rows (readings copied, not rewritten) and appended P107 (forty-four rows); v92 keeps the v91 forty-four rows (readings copied, not rewritten) and appends P108; v93 keeps the v92 forty-five rows (readings copied, not rewritten) and appends P109. Forty-six rows in total.**

(Historical evolution compressed as above; the verbatim sentence of each version lives in the matching frozen snapshot.)

| Version | Slice | Main commit | Verdict |
|---|---|---|---|
| v1.66 | P64 AT24-SUPERVISED-BLACK-BOX | `2dbc54a` | closed (AT-24 conditions closed; R = 2; run `42948727363` green on both legs first try) |
| v1.66 | P65 GATE-PIT-26-LANDING | `0eda074` | closed (appendix B.7.1 slot plus A-part ledger todo; R = 1; run `42969802819`) |
| v1.66 | P66 CHECKLIST-RULES-HOIST | `1650d5f` | closed (§13 five subsections plus the new snapshot structure; R = 3, D = 2; run `43022796716`) |
| v1.67 | P67 GATES-DEBT-CLEANUP | `18b6ef9` + `365a930` | closed (g4b LRU, gate pits 27-30, §12.4 clearing block, B.6 hardening; R = 3, D = 1; run `43124686702`) |
| v1.67 | P68 REMAINING-RULINGS | `e0d745c` + `665a31f` | closed (assessment class; R = 1, D = 1; ⑦ PASS; five R items ruled; ADR-042; run `43177025096`) |
| v1.67 | P69 T027B-E2E-WIRING | `759c934` | closed (implementation class; R = 0, D = 1; ⑦ PASS; E-1 recorded; run `43264324421`) |
| v1.68 | P70 S1-STREAM-PROGRESS | `ca88fa3` | closed (implementation class; R = 1, D = 2; ⑦ PASS; DR-14; runs `43400311736` -> `43403891205` -> `43408438643`) |
| v1.68 | P71 S1-SCOPE-ANNOTATE | `6ee2c61` + `16c98f7` | closed (documentation class; R = 0, D = 2; ⑦ blind PASS plus final PASS; runs `43463089586` + `43468806314`) |
| v1.68 | P72 REQ020-S2-RESTRICTION | `fb0ab57` + `406f4a0` | closed (documentation class; R = 0, D = 0; ⑥ skip confirmed by ⑦; ⑦ final PASS WITH FIXES; runs `43566904684` + `43568186355`) |
| v1.69 | P73 T027B-ADMISSION | `8c59712` + `f834ce5` | closed (assessment class; R = 0, D = 0; ⑥ skip confirmed by ⑦; ⑦ final PASS; **directive rises to v1.69**; runs `43622770750` + `43624661784`; OB-55 = option b) |
| v1.69 | P74 SANDBOX-INTERFACE | `3300364` + `150423d` | closed (implementation class; R = 3, D = 0; mandatory ⑥ PASS; ⑦ final PASS; **R=3 triggers the §9.2 high-risk mark for the first time**; runs `43669748483` + `43672994996`) |
| v1.69 | P75 R3-REAL-CLI-ASSESSMENT | `ed2e26e` + `70a04cd` + `60146c0` | closed (assessment class; R = 1, D = 1; ⑦ one blind plus one final; **R-3 = (A)**; ADR-045; runs `43732384194` + `43734829063` + `43739409108`) |
| v1.69 | P76 S1-EXIT-CLOSEOUT-ASSESSMENT | `77f23d2` + `aca19af` + `0f80c1e` | closed (assessment class; R = 1, D = 1; ⑦ final PASS WITH FIXES; Q2=(a), Q10=(C); ADR-046 / ADR-047; runs `43785603244` + `43787083404` + `43793273520`) |
| v1.69 | P77 ADR010-APPROVAL | `33272be` + `fc00c4b` | closed (documentation class; R = 1, D = 0; ADR-010 = `APPROVED`; S-G4 passes; runs `43986942087` + `43997058549`) |
| v1.69 | P78 RELEASE-ZIP-BINDING | `c935713` + `0741fae` + `308b235` | closed (implementation class; R = 0, D = 0; ⑦ FINDINGS then re-review PASS; GitHub Release `v0.1.0` bound; S-G3 passes; runs `44043705691` + `44060224254`) |
| v1.69 | P80 SG6-GATELEVEL-CONSOLIDATE | `e00d79b` + `58c2794` | closed (documentation class; R = 2, D = 1; ⑦ narrow read `RE-REVIEW: PASS`; S-G6 holds on the gate level; runs `44211368890` + `44213070006`) |
| v1.70 | P81 DIRECTIVE-MODEL-UPGRADE | `45590e8` + `fd4d8fb` + `9ca6576` | closed (governance slice; ⑥ `MAI Code 2 Flash`, ⑦ `GPT-6.2 Sol`; SELFTEST 737 -> 740; R = 1, D = 2; runs `44281812336` + `44284200392` + `44392113028`) |
| v1.71 | P82 TMP-DISCIPLINE-OUT-OF-REPO | `0264bcd` + `adb8cb9` + `1015430` + `9d83089` + `9fd8cd6` | closed (governance slice; §5.1 gains the out-of-repo self-healing clause; OB-139 flipped to `handled`; **directive rises to v1.71**; R = 2, D = 3; all five CI runs green) |
| v1.71 | P79 S2-PRE-INDEPENDENT-SECURITY-REVIEW | `a464a44` + `1b7f9c6` | closed (assessment class; all three faces `FINDINGS`, F1-F8 handed to the fix slices; ADR-047 flipped to `COMPENSATED`; R = 2, D = 1; runs `44585713851` + `44589887023`) |
| v1.71 | P83 SECURITY-FINDINGS-REMEDIATION | `ec532a4` + `c820743` + `4323503` | **partially closed** (F2 / F5 / F7 plus the narrowed T9; F1 / F4 partly implemented; F3 / F6 / F8 deferred to P84 / P85; R = 2, D = 0; DR-15; first run red `44795140136` -> `44801690679` green -> observation `44805856028`) |
| v1.71 | P84 BOUNDDIR-RESIDUAL | `d597f1e` + `32bf234` + `509b01b` | **partially closed** (T5#4 fully closed, T4 mostly closed; the residual N13-UNC plus the evidence-attribution Low **were closed by P86**; R = 3, D = 0; DR-16 / DR-17; first run red `44877224368` -> fix `44926215282` green -> observation `44928363670`) |
| v1.71 | P86 BOUNDDIR-UNC-EQUIVALENCE | `f1ae821` + `a5ef122` + `1eb63d9` + `565fc9f` | **closed** (N13-UNC and W10 closed, F1 fully closed; R = 0, D = 0; DR-18; first run `44962802936` green -> guard round red `44965434402` -> fix round `44967047189` green -> observation `44969239294`) |
| v1.71 | P85 SECURITY-PROOF-SUBSYSTEM | `cc7d90f` + `6480bb1` + `18b2613` + `ef1e1f2` | **closed** (T2 / T3 / T8a closed, F3 / F6 / F8 settled, **F1-F8 all closed**; R = 8, D = 0; OB-140/141/142/143/144; first run `45201921016` had two environmental reds on the windows leg -> R=8 fix `6480bb1` -> `45208001981` both legs green) |
| v1.72 | P87 DIRECTIVE-REVIEW-MODEL-POLICY | `8b64ce3` + `2782a09` | **closed** (directive rises to **v1.72**; ⑦ four-tier selection matrix plus the grading-threshold consensus plus the new §5.4; G5-b closed set of 11; ADR-048; R = 0, D = 0; run `45294006169` both legs green plus observation `45356014951`; the Hydrogen pre-gap was filled by P97 and the tier conflict was revised by P98) |
| v1.73 | P88 GATES-PERF-ASSESS | `03c45f7` + `9b44dbf` | **closed** (tooling slice; criterion bodies and decision logic untouched, five same-input A/B pairs byte-equal; SELFTEST 744/744; three scopes 0; CI critical path 380.3 -> 141.8 s; R = 0, D = 0; run `45523666470` green first try plus observation `45524509376`) |
| v1.73 | P89 TMP-ARCHIVE-P84-P85 | `5b85f7a` + `a8eccc9` + `e15ad3d` + `9a784dc` | **closed** (tooling / evidence slice; 110 items archived whole, three packs three-way equal at P84 58 / P85 95 / P89 14, residual hits 16 = the 16-entry whitelist; R = 0, **D = 1**; main run `45584959722` both legs green -> backfill run `45587252859` `Gates` red (`G8-b` CRLF hashing) -> fix run `45589128432` both legs green -> closing run `45590253878` both legs green) |
| v1.73 | P90 GATES-CI-PERF | `ec221f5` + `9ac8f6b` | **closed** (tooling slice; `Gates` runs `--skip-base` plus a new `Format` step, criterion bodies untouched, ③ A/B byte-equal after stripping base; SELFTEST 744/744; three scopes 0; `Gates` 103->45 s on windows and 44->6 s on ubuntu; R = 1, D = 0; main run `45659843522` green on both legs at attempt 1 plus observation `45660930671`) |
| v1.74 | P91 DIRECTIVE-CI-INVOCATION-SYNC | `f963dd7` + `3232d57` | **closed** (governance slice; the directive is bumped to **v1.74**, the §6.3 CI-invocation sentence now reads `--all --skip-base --scope=ci` plus the base-coverage clause; OB-145 handled; criterion bodies untouched; SELFTEST 744/744; three scopes 0; R = 1, D = 0; main run `45688549781` green on both legs at attempt 1 plus observation `45689325140`) |
| v1.75 | P92 GATES-SELFTEST-SPLIT | `785115f` + `10a1f95` | **Closed** (tool slice; repo-root discovery memo in `selftest` 150.9 -> 70.1 s (2.15x) with byte-identical stdout; zero criterion-body change; directive bumped to **v1.75**; SELFTEST 744/744; three scopes 0; R = 3, D = 1; main run `45726904763` both legs green on attempt 1 plus observation `45727490167`) |
| v1.76 | P93 DIRECTIVE-G6-4-TRANSCRIPT-EXEMPT | `23afa2d` + `04f2c0d` + `d4ae682` | **Closed** (governance slice; channel = b (a G6-4 scope sub-rule: a CLOSED `sixstage` fence whose five sections are in order is exempt), zero change to the decision logic, single-source reuse of the G7 internals, three fail-closed faces; directive bumped to **v1.76**; SELFTEST 744 -> 757 (T133-T143); R = 4, D = 0; main run `45782329377` green on both legs plus correction `04f2c0d` and backfill `d4ae682`) |
| v1.77 | P94 GATES-EXEMPT | `49f1609` + `afd9fb9` | **Closed** (governance; the three merged verdicts = the exemption extends to G2 + G4b / no generic registry slot / whitelist threshold text only; zero change to the decision logic; directive **v1.77**; SELFTEST 757 -> 770 (T144-T156); R = 6, D = 0; main run `45910223000` green first try + backfill `45910797198` observation) |
| v1.77 | P95 GATES-CRITERIA-ASYNC | `238e45c` + `bea554b` | **Closed** (assessment class; the ① benefit gate = do not do it (ctx fully synchronous => benefit ≈0); P88 recommendation 4 registered as "assessed, benefit does not hold, not implemented"; zero code change, no directive bump; R = 1, D = 0; main run `45939437180` both legs green + backfill `45940170692` observation) |
| v1.81 | P96 GATES-BASE-CACHE | `81a6794` + `90932ee` | **Closed** (tooling slice; the §6.1 base verdict cache clause; `gofmt` always runs for real and the cache covers build / vet / test only; directive v1.78 -> v1.81 in four amendments; SELFTEST 770 -> 806 (T157-T165); R = 12, D = 0; main run `46053254410` changed=17 + backfill run `46056837161` changed=8, both legs green) |
| v1.82 | P97 HYDROGEN-CONTROL-PILOT | `4f3af5f` + `c30b2de` | **Closed** (docs-only measurement slice; directive bumped to **v1.82** plus OB-146; one Hydrogen comparative review round returned `FINDINGS` (1 High + 2 Medium + 2 Low, 184.3 credits); P87 is never re-adjudicated and its pre-gap is filled; R = 0, D = 0; main run `46077231907` changed=18 + backfill run `46078089184` changed=4, both legs green) |
| v1.83 | P98 DIRECTIVE-REVIEW-TIER-ALIGN | `a3fa412` + `6bb3e90` + `cf54aa2` + `edeb4e0` | **Closed** (governance slice; O-2..O-4 / O-5 all handled: the §5.2 tier column aligned with §8.2 and the §7.5 prices read from the operator UI; directive bumped to **v1.83**; SELFTEST 806/806 unchanged; R = 0, **temp-artifact D = 1**; **major deviation registered**: seven unauthorised commits retroactively ratified by the user, not a precedent; runs `46093203794` / `46093550773` / `46095600247` / `46096087094` / `46097218281` all both legs green) |
| v1.84 | P99 OB-TRIAGE-ASSESSMENT | `f498943` + `d5cdb55` | **Closed** (assessment class; the three-in-one seven flips + 16 keeps + OB-147 + the OB-14 reassessment 3/5 not reached (dual-track ③ merge, the 26th-deferral ruling wording); directive bumped to **v1.84**; SELFTEST 806/806 unchanged; R = 0, D = 0, zero probes; main round `46174278598` both legs green + backfill `46175537103` observation) |
| v1.85 | P100 GATES-HYGIENE | `41c4eaa` + `1ac78fb` | **Closed** (tooling slice; OB-105 = `--list` drops the hand-appended base row with zero change to the criterion bodies plus byte-equal A/B plus selftest T166-T169; the two table fixes (DD footnote escaping plus the ledger DR-9 row re-cut to five cells with the 4th cell empty and the content preserved byte for byte); the G1-a blind spot's three causes registered on the OB-105 disposition cell plus the suggested slice name `GATES-G1A-COLUMN-COUNT`; directive bumped to **v1.85**; SELFTEST 806 -> 810; R = 0, §5.1 temp-artifact D = 0; main round `46198884143` changed=25 both legs green + backfill `46200191335` observation) |
| v1.86 | P101 DIRECTIVE-OB53-OB135-SWEEP | `fbd7812` + `77d2693` | **closed** (governance slice, three-in-one; the three-part auto ban (§2.4 sentence + probe argv fail-closed + one CONTRACTS sentence, with the host-auth ban made explicit); OB-53 closed with zero numeric change and OB-135 closed as not relaxed; OB-149 the 27th deferral and OB-150 under discussion; zero change to criterion bodies; SELFTEST 810/810 unchanged; R = 0, **§5.1 temp-artifact D = 1**; main round `46262629280` changed=28 both legs success plus backfill `46265095318` observation) |
| v1.87 | P102 STATIC-ANALYSIS-UPGRADE-ASSESSMENT | `cf4cdf4` + `c79bd11` | **closed** (assessment class, three-in-one; OB-61 does not adopt the AST upgrade and keeps the text-level invariant plus the semantic twin; OB-99 accepts the ⑧c record-only close-out as the long-term plan; OB-100 does not open G9-d and keeps the three-tier framework; all three carry reactivation triggers; OB-151 the 28th deferral; directive bumped to **v1.87**; SELFTEST 810/810 unchanged; R = 0, §5.1 temp-artifact D = 0; main round `46282697567` changed=18 both legs success plus backfill `46284112806` observation) |
| v1.88 | P103 GATES-AGENTPROBE-HYGIENE | `3be3b75` + `abf6c32` | **closed** (tooling slice, two-in-one; the OB-150 probe model-source hygiene (mandatory `-Model` + fail-closed + environment isolation) and the G1-a second-clause column-count scripting (T170-T179); directive bumped to **v1.88**; OB-152 the 29th deferral and DR-20 registered (observing); SELFTEST 810 -> 820; R = 0, **§5.1 temp-artifact D = 1**; the ⑦ Sol Max 1+3 plus Neon cross-review 1 fully remediated; main round `46399673543` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=35`, `TOTAL_FAIL=0`) + backfill `46404051422` observation) |
| v1.89 | P104 STRATEGIC-READINESS | `111afaf` + `751484f` | **closed** (assessment class, two-in-one; WP1 100 drift entries / 36 documents grouped as RC-1..RC-5 with proposals only, WP2 OB-59 as the preferred pending candidate (N-1..N-4), WP3 ordering and D-1..D-6; directive bumped to **v1.89** (OB-153 the 30th deferral); SELFTEST 820/820 unchanged; R = 0, **§5.1 temp-artifact D = 3 (final upper bound)**; ⑥ 4/4 (the OB-37 authorized round); main round `46553644017` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=26`, `TOTAL_FAIL=0`) + backfill `46555532545` observation) |
| v1.90 | P105 LEDGER-COLUMN-DRIFT-FIX | `a9bea93` + `2184583` | **Closed** (docs-only reshaping; 85 live entries across 27 documents cleared (RC-1: 8 separator rows with 48 carried rows untouched, RC-2: 8, RC-3: 26, RC-4: 2, RC-5: 1), all 15 rescan residues frozen with 0 live drift; F-6 / F-8 registered; directive bumped to **v1.90** (OB-154, the 31st deferral); SELFTEST stays 820/820; R = 1, §5.1 temp-artifact D = 1; main run `46608115892` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=36`, `TOTAL_FAIL=0`) + backfill `2184583` observational only) |
| v1.91 | P106 S2-ENFORCEMENT-PREVALIDATION | `c2dda35` + `a8240e0` | **closed** (docs-only assessment; six prerequisites ① `blocked`·H-1 / ② `pass` / ③ `pass` / ④ `pass` / ⑤ `blocked`·H-3 / ⑥ `blocked + note`; the three-direction OB-59 recommendation is C as landing point plus A as hand-over and excludes B (design only, no implementation); directive bumps to **v1.91** (OB-155, the 32nd deferral); SELFTEST 820/820 unchanged; R = 0, §5.1 temp-artifact D = 0; main run `46688760759` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=17`, `TOTAL_FAIL=0`) plus backfill `46690018234` observational only) |
| v1.92 | P107 OB59-A-REPORT-INJECTION | `aa41791` + `d461ced` + `3a65397` | **closed** (implementation slice `[PILOT]`; special shape = the pilot-measurement-invalid ruling; implementation A = the Run orchestration writes a 0-byte child report at its constant write point (`O_EXCL` never truncates, a failed write leaves the report missing and fails closed; A-pos turns red then green + A-neg1/A-neg2; the consumer side and the four harness readers carry zero change; the contract coverage check finds no `CONTRACTS` change needed); directive rises to **v1.92** (OB-59 flipped to "handled" + the rewritten OB-14 closing ruling); R = 3 (①②③ carried by the controller, registered truthfully), §5.1 temp-artifact D = 0; ⑤ 2/2 (r1 `PASS WITH FIXES` 1 Low → r2 `RE-REVIEW: PASS`), ⑥ 1/3 (`PASS`), ⑦ 1/3 (`FINAL REVIEW: PASS` 0 findings), GLM 0, zero probes; the main run `46753997658` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=25`, `TOTAL_FAIL=0`) + backfill `46755320895` observational only + the micro-fix run `46756799941` green on both legs; the pilot measurement is invalid and the 33rd deferral is OB-156) |
| v1.93 | P108 S2-ENFORCEMENT-HOOKUP | `42709cb` + `bfb6e31` | **closed** (assessment / preparation docs-only; three deliverables (assembly preparation / the S-G8 verification preparation checklist / the S2 roadmap refinement, design only with zero probes); ADR-049 (the S2 start ruling) + ADR-050 (the ⑤ single-point narrowing-read quota exception, including the orchestration-error registration, not a precedent); directive rises to **v1.93** (OB-156 the 33rd deferral + the ADR pointer sentence); SELFTEST 820/820 unchanged; R = 0, §5.1 temp-artifact D = 0; ⑤ 1+1+1 (the narrowing read authorized by ADR-050), ⑥ 2/2 (`FINDINGS` -> `PASS`), ⑦ 2/3 (`PASS WITH FIXES` -> `RE-REVIEW: PASS`), GLM 0, zero probes; the main run `47021167354` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=15`, `TOTAL_FAIL=0`) + backfill `47021955422` observational only (`changed=4`)) |
| v1.93 | P109 S2-ENFORCEMENT-ASSEMBLY | `97ebc52` + `be287b5` | **closed** (behaviour-change implementation `[PILOT]`; argv injection + the enforcement matrix reconciled in both directions per side (before `requireProbePermit`) + full run-side `FrozenSpawn` + KL-1 registered as it stands + KL-4 process-level concurrency tests + the `--` terminator semantics + zero contract change; **the pilot passes** (dual-track ①, self-capture rate 8/8, all five metrics); R = 0, §5.1 temp-artifact D = 0; ⑤ 2/2, ⑥ 2/3, ⑦ 2/3 with no Medium+ left open; GLM 0, zero probes; the main run `47087628802` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=21`, `TOTAL_FAIL=0`) + backfill `47088996909` observational only) |

> **§三 D caliber** (same as v61): "D = n" here abbreviates the temp-artifact discipline violation count (§5.1); the P98 **D = 1** is `build-pack-step0.js` being re-flushed by the editor buffer after ⑧c (precisely cleaned per the user ruling); the P97 D-1 and the P100 D-1..D-5 belong to the report deviation-table series and are not written into this table; P101's **D = 1** is the ⑧a role leaving a check script in the system TEMP (outside the repository), accepted under the self-healing tier by the user ruling on 2026-11-29; P102's **D = 0**; P103's **D = 1** is the gate-output redirect files mistakenly landing on the repository root during the pre-⑩ final verification (removed at once and re-run green from TEMP, registered truthfully); **P104's D = 3** is the final upper bound (§5.1 cumulative 3; all three self-healed and registered only by the user ruling, see the report §8); **P105 has D = 1**, an executing role writing a `git status` capture to the `tmp/` root (deleted with a readback); **P106 has D = 0** (no temp-artifact deviation); **P107 has D = 0** (no temp-artifact deviation); **P108 has D = 0** (no temp-artifact deviation; the ⑤ quota overrun is listed separately and does not enter this table); **P109 has D = 0** (no temp-artifact deviation). **The D count and the §9.2 R count are two independent series**.

---

## §四 Execution queue

### Tier 0 pre-work (✅ discharged; nothing new here)

- P5 / P6 were closed by P57; tier 0 is empty with no residue.

### Tier 1 main-line hard gates

- Items 8-12: all ✅ discharged (see v57 / v58 §四; trace back through that reference chain if needed).
- **`T027-B` (defensive-refactor phase) = done (partly not applicable)**: C1-C7 / N1-N4 / R-1 / R-2 / R-3 are all handled (R-3 = (A), and P108 moved it to assessment progress under ADR-049). **The main line is fully discharged**.
- **`S1 Exit closeout` (gate level done; security remediation F1-F8 fully settled)**: P76 produced the closeout roadmap; P77 closed S-G4; P78 closed S-G3; P80 judged S-G6 to hold at the gate level; the independent security review was completed by P79 and P83 / P84 / P86 / P85 delivered the F1-F8 fixes. Gate table below (P87 / P88 / P89 / P96 / P97 / P98 / P99 / P100 / P101 / P102 / P103 / P104 / P105 / P106 / P107 / P108 left it unchanged):

| Gate | Criterion | Status | Basis |
|---|---|---|---|
| S-G1 | the CLI can really start an admitted AI candidate and bill it | **not passing** (Q2=(a) literal criterion) | P76 §4; ADR-046 |
| S-G2 | `supervised-black-box` implemented and AT-24 holds | **passing** (T028 `COMPLETED` plus AT-24 conditions closed) | P76 §4; `0f80c1e`; ADR-046 |
| S-G3 | the final ZIP is bound to the release record and re-verified | **passing** (closed by P78) | P78 report §5 / §7 |
| S-G4 | ADR-010 is approved by the product owner | **passing** (user approval 2026-11-16; closed by P77) | P77 report §5 |
| S-G5 | the product owner grants approval | **release part approved (step one)** | ADR-046 Q10=(C); P76 §12 |
| S-G6 | the dependency fields hold and the four remaining gates close | **holds at the gate level** (P80 combined verdict) | P80 report §5 / §6 |
| S-G7 | every AT passes, T018 is done and §14 fully exits | unreachable (composite gate) | `s1-exit.md:52` / `:56`-`:58` / `:60` |
| S-G8 | the supervised path runs end to end against a real CLI and a real candidate | blocked until the real end-to-end (P109 assembled, the end-to-end left to the verification slice) | P75 A2 / ADR-045; P76 §6; P108 left it unchanged; P109 assembled |

**Next item = none (queue empty, queued work paused)**

- Tiers 1 and 2 are both cleared; P109 completed the real-candidate assembly under the stop-1 ruling (behaviour-change implementation `[PILOT]`, named by the user on 2026-12-03 who ruled a-e; the pilot passes); tier 3 is copied here as the empty set; this version advances nothing.
- Ways back into the queue: the only entry is real S2 enforcement landing, which unlocks the pre-S2 re-evaluation (S-G1 / S-G8); or the user names a new slice.
- **Verification slice hint**: `S2-SG8-VALIDATION` (M, the real-candidate end-to-end; **its start must first handle the `CONTRACTS.md:230` run-side argv-summary residual duty**, protocol first or folded into the verification slice; the user must name it to start, the controller does not start it on its own).

- After that = the pre-S2 re-evaluation (S-G1 / S-G8) (the next T027 main-line stop, unlocking once the verification slice is done):
  - Prerequisite = the verification slice `S2-SG8-VALIDATION` (the assembly slice P109 is done; **the verification slice must first handle the `CONTRACTS.md:230` run-side argv-summary residual duty**, protocol first or folded into the verification slice); the independent security review prerequisite was discharged by P79 and P83 / P84 / P86 / P85 delivered the F1-F8 fixes, so the ADR-047 rollback clause no longer blocks; the S2 start ruling was registered by ADR-049;
  - `S-G8` stays blocked until the real end-to-end (P73 A2 / P75 A2 / ADR-044 / ADR-045 / ADR-049; P109 assembled, the end-to-end left to the verification slice); the `s1-exit{,_EN}.md` gate table is untouched.


- **Post-S2 re-evaluation items**: **S-G5 step two (overall S1 Exit approval) plus S-G7**, in the order of P80 report §7.

### Tier 2 routine governance

- P72 / P73 / P74 / P75 / P76 / P77 / P78 / P80 / P81 / P82 / P79 / P83 / P84 / P86 / P85 / P87 / P88 / P89 / P90 / P91 / P92 / P93 / P94 / P95 / P96 / P97 / P98 / P99 / **P100** / **P101** / **P102** / **P103** / **P104** / **P105** / **P106** / **P107** / **P108** ✅ left the queue (tier 2 is **fully cleared**).
- Each slice's full §1.2 field set lives in `docs/t027/REMAINING_SLICES{,_EN}.md`.

### Tier 3 low-priority candidates

| Field | Content |
|---|---|
| Identifier | `OB-50` / `OB-147` (spawnGit, observing) / `ci frozen cost` / `22 historical %TEMP% items` (this version has the empty set: `OB-59` left the slot) |
| Current state (each verified) | OB-50 = **disposed** (§12.4, v1.41); spawnGit = **now OB-147** (observing, P99; source = the P27 report §5 item 5 and §7.3), out of the registration slot; the ci frozen cost = disposed by P90; %TEMP% leftovers = OB-98 disposed, OB-99 / OB-100 adjudicated by P102 (accepting the ⑧c record-only close-out / keeping the three-tier framework); `OB-145` disposed by P91 (v1.74); `GATES-SELFTEST-SPLIT` / `GATES-EXEMPT` / `GATES-CRITERIA-ASYNC` / `GATES-BASE-CACHE` all closed and left the tier; `GATES-G1A-COLUMN-COUNT` = **consumed by P103** (v1.88) and leaves the registration slot; **consumed by P105**: `LEDGER-COLUMN-DRIFT-FIX` left the slot after P105 reshaped it to zero (v1.90); **consumed by P106**: the contract-side design for `OB-59 [PILOT]` was produced and leaves the tier; **consumed by P107**: the direction-A implementation of OB-59 landed (v1.92) and leaves the registration slot; **P108 added no tier-3 entry** |
| Contents | See the matching §12.4 rows; `GATES-PERF-ASSESS` (P88, v1.73) and `GATES-CI-PERF` (P90) both closed and left the tier; the performance candidates are in the table below; `GATES-G1A-COLUMN-COUNT` = landed as the `g1a.js` second clause by P103 (v1.88); `LEDGER-COLUMN-DRIFT-FIX` was cleared by P105 (report pair `docs/validation/ledger-column-drift-fix{,_EN}.md`); the contract-side design and the direction-A implementation of `OB-59` were completed by P106 / P107 respectively. |
| Dependency | the long suspension covers only the undisposed items, none with a defined trigger; spawnGit has become OB-147 and is observing; `GATES-G1A-COLUMN-COUNT` has left the slot (consumed by P103); `LEDGER-COLUMN-DRIFT-FIX` has left the slot (consumed by P105); `OB-59` has left the slot (consumed by P106 / P107) |
| Size | Varies (S through M-L) |
| ⑦ quota | none |
| Boundaries | This version advances no suspended item and keeps the registrations; the performance set is empty, so no slice can be opened from it |
| Start condition | the user must name it explicitly. |

**Performance candidates (risk ascending; this version has the empty set)**:

| Identifier | One-line scope | Relation to existing items / preconditions |
|---|---|---|
| none | `GATES-BASE-CACHE` left the tier when P96 closed (v1.81); this version holds no record-only performance candidate | any later addition still requires a directive clause first |

**Queue discipline**: tier boundaries and numbering follow v60; this version does not bump the directive.

---

## §五 Watch items

- Watching (**6**): `OB-7 / 10 / 33 / 107 / 111 / 147`.
- Under discussion (**3**): `OB-19 / 21 / 75`.
- To do (1): `OB-69`. Non-terminal total **10** (6 + 3 + 1), matching this version re-check.
- **DR registry**: DR max = **20** (P103 registered DR-20, observing; DR-19 was registered during the v83 snapshot window).
- **O-1 (the P96 record slot, record only)**: the two P96 out-of-quota narrow re-reviews were not registered in §12.4 as an independent record against §1.7.4 ② (present in `freedom-list` / the ledger, absent from §12.4); the user ruled on 2026-11-28 to **record only and not retro-fix**.
- **Tier-3 performance candidates (copied as the empty set here)**: `GATES-BASE-CACHE` left the tier when P96 closed (v1.81); `GATES-CRITERIA-ASYNC` left the tier when P95 closed (assessed and not implemented); `GATES-SELFTEST-SPLIT` left the tier when P92 closed; `GATES-CI-PERF` left it when P90 closed; `GATES-EXEMPT` left it when P94 closed.
- Mechanical readings: the largest OB in §12.4 = **156**; ADR max = **50**; DR max = **20**; trial-deferral registration slot = the 33rd time (OB-156, registered at P108 step 0).
- **Added here**: the DR-FIX reassessment has turned into a record item by the P109 pilot pass (the §12.4 OB-14 disposition cell is updated by a later governance slice).
- **Removed here**: none. **Added here (above)**: the DR-FIX record-item note.

## §六 Pending user rulings

- **This table is empty** (the P109 pilot-pass ruling is complete; the five stop-1 rulings plus ADR-049 / ADR-050 are all closed).
- **Expected next ruling**: the naming of the verification slice (`S2-SG8-VALIDATION`); the S2 schedule and the pre-S2 re-evaluation (S-G1 / S-G8) schedule.

## §七 / §八 / §九 Pointer sections

Same structure as v60: section 七 start-up and step 0 general rules -> directive §13.1; section 八 cross-slice collaboration discipline -> §13.2; section 九 checklist meta-rules and gate pits -> §13.3 / §13.4. **The rule bodies live in directive §13 and are not copied here**.

---

## §十 One-line opening for a new session

> The following is my project state snapshot (v93); check the seven anchors of section 1 first, continue with the section 4 queue if they match, and trust the repository otherwise.

> [paste this checklist in full, v93]

> [supporting documents] `REMAINING_SLICES{,_EN}.md` (P109 closed with a completion record; the queue is empty), `DELIVERY_DIRECTIVE.md` (**v1.93**), `s2-enforcement-assembly{,_EN}.md` (the P109 report pair), `docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/` (the P109 evidence pack), `ADR_REGISTER{,_EN}.md` (**ADR-049 / ADR-050**), `DOCUMENTATION_PLAN{,_EN}.md` (the hand-over pointer now names v93), `CHECKLIST_v92{,_EN}.md` (frozen, superseded by v93).

> Now: P109 closed (behaviour-change implementation `[PILOT]`: argv injection + the enforcement per-side two-way reconciliation + full FrozenSpawn + KL-1/KL-4 + zero contract change; **the pilot passes with dual-track ① holding**; R = 0, D = 0; the main commit `97ebc52` run `47087628802` shows both legs `SELFTEST 820/820`, `changed=21`, `TOTAL_FAIL=0`); next step = none (queue empty, paused); next ruling = the naming of the verification slice; tier 3 is empty here; the pre-S2 re-evaluation (S-G1 / S-G8) unlocks once the verification slice is done.

## §十一 One-line current status

P109 **closed** (main commit `97ebc52` -> backfill `be287b5` pushed to origin; the main run `47087628802` and the backfill run `47088996909` green on both legs; both rounds `SELFTEST 820/820`, `TOTAL_FAIL=0`; R = 0, D = 0; **directive v1.93**; ADR max 50; OB max 156; DR max 20; **the pilot has passed** and the 33rd-deferral series has ended; the `tmp` top level back to two entries); next step = **none (queue empty, paused)**; next ruling = the naming of the verification slice; tier 3 is empty here; the pre-S2 re-evaluation (S-G1 / S-G8) unlocks once the verification slice is done.
