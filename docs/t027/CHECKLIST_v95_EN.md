# Task Execution Checklist (session snapshot v95 · after P111 closeout · queue empty)

Generated 2026-12-05. HEAD = `ff309ae`; directive = v1.95 (unchanged by this snapshot); P111's main commit `cb78927` (run `47349349524`, ubuntu leg red on the first attempt) → fix `131ebf1` (run `47370542581`, both legs success) → backfill `ff309ae` (run `47372033242`, both legs success, observation only).

**Supersession**: this version supersedes v94 (`docs/t027/CHECKLIST_v94{,_EN}.md` is frozen and is not rewritten).

**Structure**: same as v84 (section 1 anchors → section 2 fact pack → section 3 completed slices → section 4 execution queue → section 5 observations → section 6 pending rulings → sections 7 / 8 / 9 pointer sections → section 10 opening → section 11 one-line state); the rule bodies of sections 7–9 were hoisted into directive section 13, and this snapshot does not copy them.

**This version's changes (relative to v94)**:

- ① Section 1 anchor refresh: HEAD `ff309ae`; directive **v1.95** (unchanged by this snapshot); SELFTEST **820/820** (unchanged); the rolling window drops v92 and admits v93 / v94 / v95, with v93 (227) carried over and v94 (226) re-checked by this version, while v95's own line count waits for v96.
- ② Section 2 becomes the P111 fact pack (`CLOSED`, protocol-first plus implementation `[SLICE]`, tier M high risk · touches protocol semantics; R = 0, D = 0; three commits `cb78927` → `131ebf1` → `ff309ae`; **four contract edits + a new domain + six-field implementation + whole-chain error-surface redaction**; directive v1.94 → v1.95; DR-21).
- ③ Section 3 gains one P111 row (carrying over v94's forty-seven rows = forty-eight rows in total).
- ④ Section 4 queue update: P111 leaves the queue; **next item = none (queue cleared, paused)**; **new governance obligation** = the section 7.5 revision slice (triggered by OB-157, the third same-class case reaching the section 1.7.4 ⑤ threshold); "after that" = the verification slice `S2-SG8-VALIDATION` (the `:230` obligation is closed by P111, so its precondition holds) → the pre-S2 reassessment (S-G1 / S-G8).
- ⑤ Section 5 observations: observing 6 / to be discussed 3 / to do 1 unchanged; mechanical readings ADR max 51 / OB max 157 / DR max 21 / deferral 33; **added by this version**: the section 7.5 revision obligation (OB-157); the two observation-level flakes are carried over.
- ⑥ Section 6 pending rulings: **none**; forecast = naming the verification slice plus scheduling the section 7.5 revision slice.
- ⑦ Appendix A: **discharged** - the run-side argv digest obligation of `CONTRACTS.md:230` is closed by P111 (the verification-slice precondition holds); **added** = the section 7.5 revision obligation (triggered by OB-157, carried by a later governance slice); appendix B is carried over unchanged.
- ⑧ Sections 10 / 11 refreshed, and the `DOCUMENTATION_PLAN{,_EN}` pointer now targets v95.

## Section 1 current anchors (check these 7 values first)

**Rolling-window rule = the latest 3 versions (v93 / v94 / v95)**; v92 has been dropped (same rule as v52).

| Item | Value | Check command |
|---|---|---|
| HEAD | `ff309ae` | `git rev-parse --short HEAD` |
| origin/main | `ff309ae` | `git rev-parse --short origin/main` |
| Directive version | **v1.95** | header of `docs/DELIVERY_DIRECTIVE.md` |
| SELFTEST | **820/820** | `node tools/gates/gate.js --selftest` |
| Three scopes | **all TOTAL_FAIL=0** | `gate.js --all --skip-base --scope=index` / `tree` / `ci` |
| v93 whole-file line count | **227** (LF count, CN / EN symmetric; carried over) | `docs/t027/CHECKLIST_v93{,_EN}.md` by LF count |
| v94 whole-file line count | **226** (LF count, CN / EN symmetric; **re-checked by this version**) | `docs/t027/CHECKLIST_v94{,_EN}.md` by LF count |
| v95 whole-file line count | **left to v96** (the on-disk LF figure is authoritative once this version lands) | `docs/t027/CHECKLIST_v95{,_EN}.md` by LF count |

> This snapshot's HEAD = `ff309ae` is the generation anchor after the P111 backfill commit; once v95 itself lands the HEAD moves on, and the live `git rev-parse --short HEAD` is authoritative. v95's own line count is re-checked by v96.

> Mechanical readings: ADR max = **51**; OB max = **157**; DR max = **21**; independent deferral slot = the 33rd (OB-156, the sequence is closed and the slot is retained).

> Rolling window = the latest 3 versions (v93 / v94 / v95), with v92 dropped; if 2 or more values disagree, the repository is authoritative - report the terminal readings first and then continue.

`tmp` fixed assertion: the top level = `.gitkeep` + `gates-cache` (holding `base` and `g4b`). **The P110 and P111 temporary directories were both removed at ⑧c**, so this assertion excludes them.

## Section 2 P111 fact pack

- **Slice / size**: `S2-ARGV-EVIDENCE` (run-side argv digest evidence · protocol-first plus implementation) / **M**; tier **[SLICE]**, **high risk (touches protocol semantics)**; the controller `DeepSeek V4.1 Flash` High ran the whole slice without changing tier; stop 1 adopted a–e in full on 2026-12-04 (A for every item).
- **Goal**: discharge the run-side redacted argv digest obligation of `CONTRACTS.md:230` (a P109 leftover and the verification-slice precondition), following the section 1.4 protocol-first order: contract → schemas / fixtures → implementation → focused tests → documentation write-back.
- **Result**: **`CLOSED`**. Four contract edits (CN `:230` / `:251`, EN `:224` / `:245`) - the obligation wording (digest input `{"executable":…,"args":[…]}`; counts cover only `args`; bytes are UTF-8 byte lengths; the triple is all-absent or all-present; counts stay within `0..2^53-1`; plaintext, including undecodable bytes, never enters a record, log or error text) plus the new domain `proofrail:agent-runner-launch-argv:1`; six run-side fields (intent `requestArgv*` recorded only when the request explicitly carries argv, identity `spawnArgv*`) implemented with pointer presence, recursive null scanning, invalid-UTF-8 refusal and the count bound, together with single-source effective argv derivation and whole-chain error-surface redaction; `schemas/**` and `testdata/contracts/**` unchanged (both records are store-local).
- **Review chain**: ① one read `DESIGN: DONE`; ③ anchor check (PASS 36 / MOVED 11 / FAIL 1 = a mislabelled design anchor, corrected); ⑤ two rounds (r1 one Medium → r2 `PRE-REVIEW: PASS`); ⑥ three rounds (r1 one High + three Medium → r2 one Medium → r3 `INDEPENDENT SCAN: PASS`); ⑦ five reads (6 → 4 → 2 → 2 Medium → narrowed `RE-REVIEW: PASS`, the fifth read authorized by OB-157); Neon cross-check two reads (the remediation after the second read was waived from a third read by the user ruling of 2026-12-04, **not a precedent**); ⑧b carried by the controller (deviation recorded, not counted as R); GLM 0, probes 0; R = 0, D = 0.
- **Deliverables**: contracts `CONTRACTS{,_EN}.md`; implementation `internal/adapters/agent_runner_launch_receipt.go` / `agent_runner_pinned_cli.go` / `agent_runner_replay_dispatcher.go` / `agent_runner_run_args.go`, `internal/chain/agent_runner_launcher.go`, `internal/console/cli.go` and six test files; directive `DELIVERY_DIRECTIVE{,_EN}.md` (v1.95, a section 0.3 row plus OB-157 in section 12.4); the P111 ledger section and DR-21; the report pair `docs/validation/s2-argv-evidence{,_EN}.md` (equal line counts, line-by-line mirror); the evidence pack `docs/validation/evidence/P111-S2-ARGV-EVIDENCE/` (11 items including `MANIFEST.md` and `SHA256SUMS.txt`).
- **Commits and CI**: main commit `cb78927` (32 paths, +3623/-35; run `47349349524`: windows leg success, ubuntu leg red at `Test` => DR-21) + fix commit `131ebf1` (5 paths; run `47370542581` both legs success, both legs `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=5`, `TOTAL_FAIL=0`, ubuntu leg `internal/adapters ok`) + backfill `ff309ae` (4 paths; run `47372033242` both legs success, observation only, `changed=4`).
- **Boundaries and untouched surface**: `schemas/**`, `testdata/contracts/**`, the gate tables, `tools/gates/**`, `ci.yml`, workflows, `DEV_PLAN` and `CHECKLIST_v94{,_EN}.md` were not touched; the real-candidate end-to-end run, the S-G8 verification body and the pre-S2 reassessment were not executed; all three scopes with `--all --skip-base` are green, SELFTEST stays 820/820, and G4b reports `unknown=[]` (no whitelist additions).
- **tmp and leftovers**: the P111 temporary directory was removed at ⑧c (the `tmp` top level is back to two entries); **no leftover obligation** - `:230` is closed and OB-157's section 7.5 revision obligation moves to a later governance slice.

### Appendix A: "obligation hand-off" (this version: **one discharge + one addition**)

- **Discharged here**: **the run-side argv digest obligation of `CONTRACTS.md:230` is closed by P111** (contract + implementation + focused tests + evidence pack; the precondition for starting `S2-SG8-VALIDATION` is now satisfied).
- **Added here**: **the section 7.5 revision obligation** (triggered by OB-157: after the high-risk ⑦ budget 1+3 was spent the user ruled one extra fifth read; under the ADR-050 basis the same-class count starting at v1.72 is the third case => the section 1.7.4 ⑤ threshold is reached); carried by a later governance slice (drafted by the user); this snapshot preloads no revision text.
- **Existing obligations carried over**: none (the OB-156 33rd-slot registration duty was fulfilled at P108 step 0, and the deferral sequence was closed by the P109 pilot pass; for history see appendices A of v93 / v94).
- **Convention note**: in use since v59; a landing-slice entry must carry an "admission condition" aspect.

### Appendix B: "AT-23 stage 2 status" (unchanged)

- **Status**: A1 ruled "not applicable" (user ruling 2026-11-09; not a permanent prohibition).
- **Executable objects before S2**: none (R-3 = (A), and P108 moved it to assessment under ADR-049).
- **Restart path**: if the user later rules to restart stage 2, real enforcement access (S2) or an alternative path must exist first.
- **Natural restart point**: S2 starts → real enforcement access → S-G8 unlocks → R-3 re-assessment.

## Section 3 completed slices (recent baseline)

**v63 section 3 already held the sixteen P64–P80 rows; v64 added P81; v65 added P82; v66 carried v65 over and added P79 (nineteen rows); v67 → P83 (twenty); v68 → P84 (twenty-one); v69 → P86 (twenty-two); v70 → P85 (twenty-three); v71 → P87 (twenty-four); v72 → P88 (twenty-five); v73 → P89 (twenty-six); v74 → P90 (twenty-seven); v75 → P91 (twenty-eight); v77 → P93 (twenty-nine); v78 → P94 (thirty); v79 → P95 (thirty-one); v80 → P96 (thirty-two); v81 → P97 (thirty-three); v82 → P98 (thirty-four); v83 → P99 (thirty-five); v84 → P100 (thirty-six); v85 → P101 (thirty-seven); v86 → P102 (thirty-eight); v87 → P103 (thirty-nine); v88 → P104 (forty, forty-one); v89 → P105 (forty-two); v90 → P106 (forty-three); v91 carried v90's forty-three rows over (readings carried, not rewritten) and added P107 (forty-four); v92 carried v91's forty-four rows over (readings carried, not rewritten) and added P108; v93 carried v92's forty-five rows over (readings carried, not rewritten) and added P109; v94 carried v93's forty-six rows over (readings carried, not rewritten) and added P110; v95 carries v94's forty-seven rows over (readings carried, not rewritten) and adds P111. Forty-eight rows in total.**

(The above is a compressed history; the verbatim sentences of each version live in the corresponding frozen snapshot.)

| Version | Slice | Main commit | Result |
|---|---|---|---|
| v1.66 | P64 AT24-SUPERVISED-BLACK-BOX | `2dbc54a` | closed (AT-24 conditionally closed; R = 2; run `42948727363` green on both legs at the first attempt) |
| v1.66 | P65 GATE-PIT-26-LANDING | `0eda074` | closed (appendix B.7.1 slot + A-part ledger to-do; R = 1; run `42969802819`) |
| v1.66 | P66 CHECKLIST-RULES-HOIST | `1650d5f` | closed (section 13 five parts + new snapshot structure; R = 3, D = 2; run `43022796716`) |
| v1.67 | P67 GATES-DEBT-CLEANUP | `18b6ef9` + `365a930` | closed (g4b LRU + gate pitfalls 27–30 + section 12.4 clearing block + B.6 hardening; R = 3, D = 1; run `43124686702`) |
| v1.67 | P68 REMAINING-RULINGS | `e0d745c` + `665a31f` | closed (assessment type; R = 1, D = 1; ⑦ PASS; five rulings settled; ADR-042; run `43177025096`) |
| v1.67 | P69 T027B-E2E-WIRING | `759c934` | closed (implementation type; R = 0, D = 1; ⑦ PASS; E-1 recorded; run `43264324421`) |
| v1.68 | P70 S1-STREAM-PROGRESS | `ca88fa3` | closed (implementation type; R = 1, D = 2; ⑦ PASS; DR-14; run `43400311736` → `43403891205` → `43408438643`) |
| v1.68 | P71 S1-SCOPE-ANNOTATE | `6ee2c61` + `16c98f7` | closed (documentation type; R = 0, D = 2; ⑦ blind PASS + final PASS; run `43463089586` + `43468806314`) |
| v1.68 | P72 REQ020-S2-RESTRICTION | `fb0ab57` + `406f4a0` | closed (documentation type; R = 0, D = 0; ⑥ skipped with ⑦ confirmation; ⑦ final PASS WITH FIXES; run `43566904684` + `43568186355`) |
| v1.69 | P73 T027B-ADMISSION | `8c59712` + `f834ce5` | closed (assessment type; R = 0, D = 0; ⑥ skipped with ⑦ confirmation; ⑦ final PASS; **directive to v1.69**; run `43622770750` + `43624661784`; OB-55 = option b) |
| v1.69 | P74 SANDBOX-INTERFACE | `3300364` + `150423d` | closed (implementation type; R = 3, D = 0; ⑥ mandatory PASS; ⑦ final PASS; **R=3 first case triggering section 9.2 high risk**; run `43669748483` + `43672994996`) |
| v1.69 | P75 R3-REAL-CLI-ASSESSMENT | `ed2e26e` + `70a04cd` + `60146c0` | closed (assessment type; R = 1, D = 1; ⑦ blind 1 + final 1; **R-3 = (A)**; ADR-045; run `43732384194` + `43734829063` + `43739409108`) |
| v1.69 | P76 S1-EXIT-CLOSEOUT-ASSESSMENT | `77f23d2` + `aca19af` + `0f80c1e` | closed (assessment type; R = 1, D = 1; ⑦ final PASS WITH FIXES; Q2=(a), Q10=(C); ADR-046 / ADR-047; run `43785603244` + `43787083404` + `43793273520`) |
| v1.69 | P77 ADR010-APPROVAL | `33272be` + `fc00c4b` | closed (documentation type; R = 1, D = 0; ADR-010 = `APPROVED`; S-G4 passes; run `43986942087` + `43997058549`) |
| v1.69 | P78 RELEASE-ZIP-BINDING | `c935713` + `0741fae` + `308b235` | closed (implementation type; R = 0, D = 0; ⑦ final FINDINGS → re-review PASS; GitHub Release `v0.1.0` bound; S-G3 passes; run `44043705691` + `44060224254`) |
| v1.69 | P80 SG6-GATELEVEL-CONSOLIDATE | `e00d79b` + `58c2794` | closed (documentation type; R = 2, D = 1; ⑦ narrowed read `RE-REVIEW: PASS`; S-G6 holds at gate level; run `44211368890` + `44213070006`) |
| v1.70 | P81 DIRECTIVE-MODEL-UPGRADE | `45590e8` + `fd4d8fb` + `9ca6576` | closed (governance slice; ⑥ `MAI Code 2 Flash`, ⑦ `GPT-6.2 Sol`; SELFTEST 737 → 740; R = 1, D = 2; run `44281812336` + `44284200392` + `44392113028`) |
| v1.71 | P82 TMP-DISCIPLINE-OUT-OF-REPO | `0264bcd` + `adb8cb9` + `1015430` + `9d83089` + `9fd8cd6` | closed (governance slice; section 5.1 gains the out-of-repo self-healing clause; OB-139 flipped to `Resolved`; **directive to v1.71**; R = 2, D = 3; all five commits green in CI) |
| v1.71 | P79 S2-PRE-INDEPENDENT-SECURITY-REVIEW | `a464a44` + `1b7f9c6` | closed (assessment type; all three faces `FINDINGS`, F1–F8 handed to remediation slices; ADR-047 flipped to `COMPENSATED`; R = 2, D = 1; run `44585713851` + `44589887023`) |
| v1.71 | P83 SECURITY-FINDINGS-REMEDIATION | `ec532a4` + `c820743` + `4323503` | **partially closed** (F2 / F5 / F7 + T9 closed in a narrowed scope; F1 / F4 partly implemented; F3 / F6 / F8 deferred to P84 / P85; R = 2, D = 0; DR-15; first-attempt red `44795140136` → `44801690679` green → observation `44805856028`) |
| v1.71 | P84 BOUNDDIR-RESIDUAL | `d597f1e` + `32bf234` + `509b01b` | **partially closed** (T5#4 fully closed, T4 mostly closed; the N13-UNC residual and the evidence-attribution Low **were closed by P86**; R = 3, D = 0; DR-16 / DR-17; first-attempt red `44877224368` → fix `44926215282` green → observation `44928363670`) |
| v1.71 | P86 BOUNDDIR-UNC-EQUIVALENCE | `f1ae821` + `a5ef122` + `1eb63d9` + `565fc9f` | **closed** (N13-UNC + W10 closed, F1 fully closed; R = 0, D = 0; DR-18; first run `44962802936` green → guard round red `44965434402` → fix round `44967047189` green → observation `44969239294`) |
| v1.71 | P85 SECURITY-PROOF-SUBSYSTEM | `cc7d90f` + `6480bb1` + `18b2613` + `ef1e1f2` | **closed** (T2 / T3 / T8a closed, F3 / F6 / F8 settled, **F1–F8 all closed**; R = 8, D = 0; OB-140/141/142/143/144; first run `45201921016` had 2 environmental reds on the windows leg → R=8 fix `6480bb1` → `45208001981` both legs success) |
| v1.72 | P87 DIRECTIVE-REVIEW-MODEL-POLICY | `8b64ce3` + `2782a09` | **closed** (**directive to v1.72**; ⑦ four-tier selection matrix + grading-threshold consensus + new section 5.4; G5-b closed set of 11; ADR-048; R = 0, D = 0; run `45294006169` both legs success + observation `45356014951`; the Hydrogen precondition gap was filled by P97 and the tier conflict revised by P98) |
| v1.73 | P88 GATES-PERF-ASSESS | `03c45f7` + `9b44dbf` | **closed** (tool slice; the criteria bodies and decision logic are untouched, with five same-input A/B pairs byte-identical; SELFTEST 744/744; three scopes 0; CI critical path 380.3→141.8 s; R = 0, D = 0; run `45523666470` green at the first attempt + observation `45524509376`) |
| v1.73 | P89 TMP-ARCHIVE-P84-P85 | `5b85f7a` + `a8eccc9` + `e15ad3d` + `9a784dc` | **closed** (tool / evidence slice; 110 items archived as whole directories, the three-way package equality P84 58 / P85 95 / P89 14, residual hits 16 = whitelist 16; R = 0, **D = 1**; main run `45584959722` both legs success → backfill run `45587252859` `Gates` red (`G8-b` hashed CRLF) → fix run `45589128432` both legs success → wrap-up run `45590253878` both legs success) |
| v1.73 | P90 GATES-CI-PERF | `ec221f5` + `9ac8f6b` | **closed** (tool slice; the `Gates` step gains `--skip-base` and a new `Format` step, criteria bodies untouched, and ③ A/B is byte-identical after stripping base; SELFTEST 744/744; three scopes 0; `Gates` step windows 103→45 s / ubuntu 44→6 s; R = 1, D = 0; main run `45659843522` attempt 1 both legs success + observation `45660930671`) |
| v1.74 | P91 DIRECTIVE-CI-INVOCATION-SYNC | `f963dd7` + `3232d57` | **closed** (governance slice; **directive to v1.74**, the section 6.3 CI invocation sentence synchronised to `--all --skip-base --scope=ci` plus a base-coverage note; OB-145 disposed; criteria bodies untouched; SELFTEST 744/744; three scopes 0; R = 1, D = 0; main run `45688549781` attempt 1 both legs success + observation `45689325140`) |
| v1.75 | P92 GATES-SELFTEST-SPLIT | `785115f` + `10a1f95` | **closed** (tool slice; `selftest` repo-root discovery memoised 150.9 → 70.1 s (2.15×) with stdout byte-identical; criteria bodies untouched; **directive to v1.75**; SELFTEST 744/744; three scopes 0; R = 3, D = 1; main run `45726904763` attempt 1 both legs success + observation `45727490167`) |
| v1.76 | P93 DIRECTIVE-G6-4-TRANSCRIPT-EXEMPT | `23afa2d` + `04f2c0d` + `d4ae682` | **closed** (governance slice; channel = b (a G6-4 scope sub-rule: a closed, in-order five-part `sixstage` fence body is exempt), with the decision logic untouched, single-source reuse of G7 internals and fail-closed on three faces; **directive to v1.76**; SELFTEST 744 → 757 (T133–T143); R = 4, D = 0; main run `45782329377` both legs success + correction `04f2c0d` + backfill `d4ae682`) |
| v1.77 | P94 GATES-EXEMPT | `49f1609` + `afd9fb9` | **closed** (governance slice; a three-item merged assessment = exempt G2+G4b / no generic registration slot / whitelist threshold gains text only; criteria logic untouched; **directive to v1.77**; SELFTEST 757 → 770 (T144–T156); R = 6, D = 0; main run `45910223000` both legs green at the first attempt + backfill `45910797198` observation) |
| v1.77 | P95 GATES-CRITERIA-ASYNC | `238e45c` + `bea554b` | **closed** (assessment type; ① benefit gate = do not do it (ctx is fully synchronous => benefit ≈0); P88 recommendation 4 recorded as "assessed, benefit does not hold, not implemented"; criteria untouched and the directive not bumped; R = 1, D = 0; main run `45939437180` both legs success + backfill `45940170692` observation) |
| v1.81 | P96 GATES-BASE-CACHE | `81a6794` + `90932ee` | **closed** (tool slice; section 6.1 base-conclusion cache clause; `gofmt` always runs, the cache covers only build / vet / test; directive v1.78 → v1.81 in four segments within one slice; SELFTEST 770 → 806 (T157–T165); R = 12, D = 0; main run `46053254410` changed=17 + backfill run `46056837161` changed=8, both legs success) |
| v1.82 | P97 HYDROGEN-CONTROL-PILOT | `4f3af5f` + `c30b2de` | **closed** (docs-only measurement slice; **directive to v1.82** + OB-146; one Hydrogen control measurement `FINDINGS` (1 High + 2 Medium + 2 Low, 184.3 credits); the P87 conclusion is not re-ruled and the precondition gap is filled; R = 0, D = 0; main run `46077231907` changed=18 + backfill run `46078089184` changed=4, both legs success) |
| v1.83 | P98 DIRECTIVE-REVIEW-TIER-ALIGN | `a3fa412` + `6bb3e90` + `cf54aa2` + `edeb4e0` | **closed** (governance slice; O-2..O-4 / O-5 fully disposed: section 5.2 tiers aligned with section 8.2 and the section 7.5 unit price read from the operator UI; **directive to v1.83**; SELFTEST 806/806 unchanged; R = 0, **temp-file D = 1**; **major deviation recorded**: 7 unauthorised commits retrospectively ratified by the user, not a precedent; runs `46093203794` / `46093550773` / `46095600247` / `46096087094` / `46097218281` all green on both legs) |
| v1.84 | P99 OB-TRIAGE-ASSESSMENT | `f498943` + `d5cdb55` | **closed** (assessment type; a three-in-one 7 flips + 16 retained + OB-147 + the OB-14 re-assessment 3/5 not met (dual-track ③ merged, deferral 26 ruling wording); **directive to v1.84**; SELFTEST 806/806 unchanged; R = 0, D = 0, probes 0; main run `46174278598` both legs success + backfill `46175537103` observation) |
| v1.85 | P100 GATES-HYGIENE | `41c4eaa` + `1ac78fb` | **closed** (tool slice; OB-105 = drop the manual base row from `--list`, criteria untouched + byte-identical A/B + selftest T166–T169; two table repairs (a directive footnote row escaped + the ledger DR-9 five-cell split, fourth cell emptied, content preserved verbatim); the three G1-a blind spots recorded in the OB-105 disposition cell + a proposed `GATES-G1A-COLUMN-COUNT` slice; **directive to v1.85**; SELFTEST 806 → 810; R = 0, section 5.1 temp-file D = 0; main run `46198884143` changed=25 both legs success + backfill `46200191335` observation) |
| v1.86 | P101 DIRECTIVE-OB53-OB135-SWEEP | `fbd7812` + `77d2693` | **closed** (three-in-one governance slice; the auto ban in three parts (a section 2.4 ban sentence + probe argv fail-closed + one CONTRACTS sentence, with host-auth explicitly banned too); OB-53 settled with numbers untouched + OB-135 settled without loosening; OB-149 deferral 27, OB-150 pending; criteria untouched; SELFTEST 810/810 unchanged; R = 0, **section 5.1 temp-file D = 1**; main run `46262629280` changed=28 both legs success + backfill `46265095318` observation) |
| v1.87 | P102 STATIC-ANALYSIS-UPGRADE-ASSESSMENT | `cf4cdf4` + `c79bd11` | **closed** (three-in-one assessment; OB-61 no AST upgrade, keeping text-level checks plus semantic-equivalence tests; OB-99 accepts the ⑧c record-state wrap-up as the long-term option; OB-100 no G9-d, keeping the three-stage disposition frame; all three carry revival triggers; OB-151 deferral 28; **directive to v1.87**; SELFTEST 810/810 unchanged; R = 0, section 5.1 temp-file D = 0; main run `46282697567` changed=18 both legs success + backfill `46284112806` observation) |
| v1.88 | P103 GATES-AGENTPROBE-HYGIENE | `3be3b75` + `abf6c32` | **closed** (two-in-one tool slice; OB-150 probe model-source hygiene (`-Model` mandatory + fail-closed + environment isolation) and the G1-a second clause column-count comparison scripted (T170–T179); **directive to v1.88**; OB-152 deferral 29, DR-20 registered (observing); SELFTEST 810 → 820; R = 0, **section 5.1 temp-file D = 1**; ⑦ Sol Max 1+3 + Neon cross-check 1 cleared; main run `46399673543` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=35`, `TOTAL_FAIL=0`) + backfill `46404051422` observation) |
| v1.89 | P104 STRATEGIC-READINESS | `111afaf` + `751484f` | **closed** (two-in-one assessment; WP1 drift 100 items / 36 files attributed by RC-1…RC-5 with options only, WP2 the OB-59 preferred candidate (N-1…N-4 to be checked), WP3 ordering and D-1…D-6; **directive to v1.89** (OB-153 deferral 30); SELFTEST 820/820 unchanged; R = 0, **section 5.1 temp-file D = 3 (the terminal upper bound)**; ⑥ 4/4 (OB-37 authorised round); main run `46553644017` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=26`, `TOTAL_FAIL=0`) + backfill `46555532545` observation) |
| v1.90 | P105 LEDGER-COLUMN-DRIFT-FIX | `a9bea93` + `2184583` | **closed** (docs-only shape-fix slice; live documents cleared 85 items / 27 files (RC-1 separator rows 8 + 48 collateral untouched, RC-2 8, RC-3 26, RC-4 2, RC-5 1), with the re-scan residual 15 all in frozen files and zero in live documents; F-6 / F-8 recorded as-is; **directive to v1.90** (OB-154 deferral 31); SELFTEST 820/820 unchanged; R = 1, section 5.1 temp-file D = 1; main run `46608115892` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=36`, `TOTAL_FAIL=0`) + backfill `2184583` observation) |
| v1.91 | P106 S2-ENFORCEMENT-PREVALIDATION | `c2dda35` + `a8240e0` | **closed** (assessment-type docs-only; the six pre-checks ① `blocked`·H-1 / ② `pass` / ③ `pass` / ④ `pass` / ⑤ `blocked`·H-3 / ⑥ `blocked + note`; OB-59 recommends landing C across three directions plus A hand-off, with B excluded (design only, not implemented); **directive to v1.91** (OB-155 deferral 32); SELFTEST 820/820 unchanged; R = 0, section 5.1 temp-file D = 0; main run `46688760759` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=17`, `TOTAL_FAIL=0`) + backfill `46690018234` observation) |
| v1.92 | P107 OB59-A-REPORT-INJECTION | `aa41791` + `d461ced` + `3a65397` | **closed** (implementation slice `[PILOT]`; a special shape = the pilot measurement is ruled invalid; A implementation = the Run orchestration always writes a 0-byte child report (`O_EXCL`, no truncation, a write failure leaves it missing and fail-closed; A-pos red-to-green + A-neg1/A-neg2; the consumer side and the four harness readers untouched; the contract-coverage check finds `CONTRACTS` need not change); **directive to v1.92** (OB-59 flipped to "Resolved" + the OB-14 wrap-up wording rewritten); R = 3 (①②③ carried by the controller, recorded as-is), section 5.1 temp-file D = 0; ⑤ 2/2 (r1 `PASS WITH FIXES` 1 Low → r2 `RE-REVIEW: PASS`), ⑥ 1/3 (`PASS`), ⑦ 1/3 (`FINAL REVIEW: PASS`, 0 findings), GLM 0, probes 0; main run `46753997658` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=25`, `TOTAL_FAIL=0`) + backfill `46755320895` observation + micro-fix run `46756799941` both legs success; pilot measurement invalid, deferral 33 OB-156) |
| v1.93 | P108 S2-ENFORCEMENT-HOOKUP | `42709cb` + `bfb6e31` | **closed** (assessment / preparation docs-only; three outputs (assembly preparation / the S-G8 verification preparation list / S2 roadmap refinement, design only, probes 0); ADR-049 (the S2 start ruling) + ADR-050 (the ⑤ single-point narrowed-read quota exception, including the orchestration-error record, not a precedent); **directive to v1.93** (OB-156 deferral 33 + the ADR pointer sentence); SELFTEST 820/820 unchanged; R = 0, section 5.1 temp-file D = 0; ⑤ 1+1+1 (the narrowed read authorised by ADR-050), ⑥ 2/2 (`FINDINGS` → `PASS`), ⑦ 2/3 (`PASS WITH FIXES` → `RE-REVIEW: PASS`), GLM 0, probes 0; main run `47021167354` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=15`, `TOTAL_FAIL=0`) + backfill `47021955422` observation (`changed=4`)) |
| v1.93 | P109 S2-ENFORCEMENT-ASSEMBLY | `97ebc52` + `be287b5` | **closed** (behaviour-changing implementation `[PILOT]`; argv injection + enforcement-matrix bilateral reconciliation (before `requireProbePermit`) + run-side `FrozenSpawn` in full + KL-1 recorded as-is + KL-4 process-level concurrency tests + the `--` terminator semantics + zero contract edits; **pilot passed** (dual-track ①, self-capture rate 8/8, all five targets met); R = 0, section 5.1 temp-file D = 0; ⑤ 2/2, ⑥ 2/3, ⑦ 2/3 with no Medium+ left; GLM 0, probes 0; main run `47087628802` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=21`, `TOTAL_FAIL=0`) + backfill `47088996909` observation) |
| v1.94 | P110 PILOT-PASS-RECORD | `97fdb69` + `88fe5b6` | **closed** (governance-record docs-only; four landing points (a section 0.2 pilot-pass note + a section 0.3 change-log row + a section 12.2 dual-track ① record sentence + a tail append to the OB-14 disposition cell in section 12.4) + ADR-051 (a decision record quoting the hard boundary sentence "the pilot pass does not mean the other S2 gates (S-G8 and so on) pass"); directive v1.93 → **v1.94** (MINOR, zero rule-semantics change, zero criteria change); SELFTEST 820/820 unchanged; R = 0, section 5.1 temp-file D = 0; ①③⑤⑥⑦ all passed first time (⑦ 0/0/0), quotas not exceeded; main run `47155521427` both legs success (both legs `SELFTEST: PASS 820/820`, `changed=18`, `TOTAL_FAIL=0`) + backfill `47156380443` observation) |
| v1.95 | P111 S2-ARGV-EVIDENCE | `cb78927` + `131ebf1` + `ff309ae` | **closed** (protocol-first plus implementation `[SLICE]`, tier M high risk · touches protocol semantics; four contract edits (CN `:230`/`:251`, EN `:224`/`:245`) + the new domain `proofrail:agent-runner-launch-argv:1` + six run-side fields (pointer presence, recursive null scanning, invalid-UTF-8 refusal, count bound `0..2^53-1`) + single-source effective argv derivation + whole-chain error-surface redaction; directive v1.94 → **v1.95** (OB-157: the ⑦ fifth read narrowed authorization, the third same-class case reaching the section 1.7.4 ⑤ threshold => a separate section 7.5 revision obligation); DR-21 (a new test name red at the first attempt, section 6.4 and DR boundary ①); SELFTEST 820/820 unchanged; R = 0, section 5.1 temp-file D = 0; ③ FAIL 1 was a mislabelled design anchor (corrected); ⑤ 2/2, ⑥ 3/3, ⑦ 5 reads (6→4→2→2→narrowed PASS), Neon cross-check 2 reads (the remediation after the second read waived from a third read by the user ruling, not a precedent), ⑧b carried by the controller (deviation recorded); main run `47349349524` (windows leg success, ubuntu leg red => DR-21) → fix `131ebf1` (run `47370542581` both legs success, both legs `SELFTEST: PASS 820/820`, `changed=5`, `TOTAL_FAIL=0`) → backfill `ff309ae` (run `47372033242` both legs success, observation only, `changed=4`)) |

> **Section 3's D meaning** (same as v61): "D = n" in this table abbreviates the temp-file discipline violation count (section 5.1); P98's **D = 1** was a `build-pack-step0.js` residue that an editor buffer wrote back after ⑧c (precisely removed under a user ruling); P97's D-1 and P100's D-1~D-5 belong to the report's "deviation table" series and are not backfilled here; P101's **D = 1** was an ⑧a role writing a check script into the system TEMP (outside the repository), accepted under the self-healing tier by the user ruling of 2026-11-29; P102's **D = 0**; P103's **D = 1** was a gate-output redirect file landing in the repository root during the final pre-⑩ check (removed immediately and re-run green from TEMP, recorded as-is); **P104's D = 3** is the terminal upper bound (section 5.1 reaching 3; all three under the self-healing tier with a user ruling to record only, see report section 8); **P105's D = 1** was an execution role writing a `git status` capture into the `tmp/` root (deleted and re-read); **P106's D = 0** (no temp-file deviation); **P107's D = 0** (no temp-file deviation); **P108's D = 0** (no temp-file deviation; the ⑤ quota overrun is listed separately and not counted here); **P109's D = 0** (no temp-file deviation); **P110's D = 0** (no temp-file deviation); **P111's D = 0** (no temp-file deviation). **The D count and the section 9.2 R count are two independent series**.

---

## Section 4 execution queue

### Layer 0 preliminary work (✅ all dequeued; nothing new here)

- P5 / P6 were settled by P57; layer 0 is fully dequeued with nothing left.

### Layer 1 main hard gates

- Items 8–12: all ✅ dequeued (details in sections 4 of v57 / v58; for history, walk back through the v57 section 4 reference chain).
- **`T027-B` (defensive refactoring phase) = complete (partly not applicable)**: C1–C7 / N1–N4 / R-1 / R-2 / R-3 are all handled (R-3 = (A), and P108 moved it to assessment under ADR-049). **The main line is fully dequeued**.
- **`S1 Exit close-out` (gate-level side complete; security remediation F1–F8 all settled)**: P76 produced the close-out roadmap; P77 closed S-G4; P78 closed S-G3; P80 ruled that S-G6 holds at gate level; the independent security review was completed by P79, and P83 / P84 / P86 / P85 completed the F1–F8 remediation. The eight gates are listed below (P87 / P88 / P89 / P96 / P97 / P98 / P99 / P100 / P101 / P102 / P103 / P104 / P105 / P106 / P107 / P108 / P109 / P110 / P111 left the gate table unchanged):

| Gate | Criterion | Status | Basis |
|---|---|---|---|
| S-G1 | The CLI can really start an admitted AI candidate and bill it | **not passing** (Q2=(a) literal criterion) | P76 section 4; ADR-046 |
| S-G2 | `supervised-black-box` is implemented and AT-24 holds | **passing** (T028 `COMPLETED` + AT-24 conditionally closed) | P76 section 4; `0f80c1e`; ADR-046 |
| S-G3 | The final ZIP is bound to the release record and re-verified | **passing** (closed by P78) | P78 report sections 5 / 7 |
| S-G4 | ADR-010 is approved by the product owner | **passing** (user approval 2026-11-16; closed by P77) | P77 report section 5 |
| S-G5 | The product owner gives approval | **release part approved (step one)** | ADR-046 Q10=(C); P76 section 12 |
| S-G6 | The dependency fields hold and the four remaining gates close | **holds at gate level** (P80 merged ruling) | P80 report sections 5 / 6 |
| S-G7 | All ATs pass, T018 completes and section 14 fully exits | unreachable (synthetic gate) | `s1-exit.md:52` / `:56`–`:58` / `:60` |
| S-G8 | The supervised path can run end to end against a real CLI and real candidate | blocked until the real end-to-end run (P109 assembled it; the end-to-end run waits for the verification slice) | P75 A2 / ADR-045; P76 section 6; P108 unchanged; P109 assembled; P110 / P111 unchanged |

**Next item = none (queue cleared, scheduling paused)**

- Layers 1 / 2 are both dequeued; P111 completed the `:230` obligation's contract and implementation under the stop-1 ruling (protocol-first plus implementation `[SLICE]`, tier M high risk; four contract edits + six fields + whole-chain redaction); layer 3 is carried over as an empty set; this version advances nothing.
- **New governance obligation**: **the section 7.5 revision slice** (triggered by OB-157; the third case counting from v1.72 => the section 1.7.4 ⑤ threshold is reached); the user drafts the revision slice, and this snapshot neither schedules it nor preloads text.
- Re-queue entry: the only entry = real S2 enforcement access => the pre-S2 reassessment (S-G1 / S-G8) unlocks; or the user names a new slice.
- **Verification-slice note**: `S2-SG8-VALIDATION` (M, real-candidate end to end; **the `:230` obligation is closed by P111, so the precondition is satisfied**; the user must name it, and the controller does not start it on its own).

- Then: the pre-S2 reassessment (S-G1 / S-G8) (the next stop of the T027 main line, unlocked once the verification slice completes):
  - Precondition = the verification slice `S2-SG8-VALIDATION` (the assembly slice P109 is complete and the `:230` obligation is closed by P111); the independent security review precondition was fulfilled by P79 and P83 / P84 / P86 / P85 completed the F1–F8 remediation => the ADR-047 fallback clause no longer blocks; the S2 start ruling is recorded in ADR-049;
  - `S-G8` stays blocked until the real end-to-end run (P73 A2 / P75 A2 / ADR-044 / ADR-045 / ADR-049; P109 assembled it and the end-to-end run waits for the verification slice); `s1-exit{,_EN}.md` gate table unchanged.


- **Post-S2 reassessment items**: **S-G5 step two (overall S1 Exit approval) + S-G7**, in the order of P80 report section 7.

### Layer 2 routine governance

- P72 / P73 / P74 / P75 / P76 / P77 / P78 / P80 / P81 / P82 / P79 / P83 / P84 / P86 / P85 / P87 / P88 / P89 / P90 / P91 / P92 / P93 / P94 / P95 / P96 / P97 / P98 / P99 / **P100** / **P101** / **P102** / **P103** / **P104** / **P105** / **P106** / **P107** / **P108** / **P109** / **P110** / **P111** ✅ dequeued (layer 2 **fully cleared**).
- The complete section 1.2 field definitions of each slice live in the matching entries of `docs/t027/REMAINING_SLICES{,_EN}.md`.

### Layer 3 low-priority candidates

| Field | Content |
|---|---|
| Identifier | `OB-50` / `OB-147` (spawnGit, observing) / `ci freeze cost` / `%TEMP% legacy 22 items` (this version: empty set, `OB-59` left its slot) |
| Current state (checked item by item) | OB-50 = **resolved** (section 12.4, v1.41); `spawnGit` = **registered as OB-147** (observing, P99; source = P27 report section 5 item 5 and section 7.3), out of the slot; ci freeze cost = disposed by P90; `%TEMP%` legacy = OB-98 resolved, OB-99 / OB-100 ruled by P102 (accept the ⑧c record-state wrap-up / keep the three-stage disposition frame); `OB-145` disposed by P91 (v1.74); `GATES-SELFTEST-SPLIT` / `GATES-EXEMPT` / `GATES-CRITERIA-ASYNC` / `GATES-BASE-CACHE` are all closed and out of the layer; `GATES-G1A-COLUMN-COUNT` = **consumed by P103** (v1.88), out of the slot; **P105 consumption**: `LEDGER-COLUMN-DRIFT-FIX` was cleared by P105 (v1.90) and left the slot; **P106 consumption**: the contract-side option for `OB-59 [PILOT]` was produced and left the layer; **P107 consumption**: OB-59's direction A landed (v1.92) and left the slot; **P111 added no layer 3 item** |
| Contents | Item by item in the matching section 12.4 rows; `GATES-PERF-ASSESS` (P88, v1.73) and `GATES-CI-PERF` (P90) are both closed and out of the layer; performance candidates are in the table below; `GATES-G1A-COLUMN-COUNT` = landed by P103 as clause 2 of `g1a.js` (v1.88); `LEDGER-COLUMN-DRIFT-FIX` was cleared by P105 (report pair `docs/validation/ledger-column-drift-fix{,_EN}.md`); `OB-59`'s contract-side option and direction A implementation were completed by P106 / P107. |
| Dependencies | Long-term parking applies only to undisposed items and none has a clear trigger; spawnGit moved to OB-147 as an observation; `GATES-G1A-COLUMN-COUNT` left the slot (consumed by P103); `LEDGER-COLUMN-DRIFT-FIX` left the slot (consumed by P105); `OB-59` left the slot (consumed by P106 / P107) |
| Size | varies (S through M-L) |
| ⑦ quota | none |
| Boundary | This version advances no parked item and keeps the slots; the performance candidates are an empty set, so there is nothing to schedule |
| Start condition | The user must name it explicitly. |

**Performance candidates (ascending risk; this version: empty set)**:

| Identifier | One-line scope | Relation to existing items / precondition |
|---|---|---|
| none | `GATES-BASE-CACHE` was closed by P96 (v1.81) and left the layer; this version has no record-state performance candidate | any later addition must still start with a directive clause |

**Queue discipline**: layer boundaries and numbering discipline as in v60; this slice does not bump the version.

---

## Section 5 observations

- Observing (**6**): `OB-7 / 10 / 33 / 107 / 111 / 147`.
- To be discussed (**3**): `OB-19 / 21 / 75`.
- To do (1): `OB-69`. Non-terminal total **10** (6 + 3 + 1), consistent with this version's re-check.
- **DR register**: DR max = **21** (DR-21 registered by P111, observing; DR-20 was registered by P103).
- **O-1 (P96 record slot, record only)**: P96's two out-of-quota narrowed re-reviews were not independently recorded in section 12.4 under section 1.7.4 ② (they exist in `freedom-list` / the ledger but not in section 12.4); the user ruled on 2026-11-28 **not to rewrite history and only to record it**.
- **Performance candidates in layer 3 (this version carries over the empty set)**: `GATES-BASE-CACHE` was closed by P96 and left the layer (v1.81); `GATES-CRITERIA-ASYNC` was closed by P95 and left the layer (assessed, not implemented); `GATES-SELFTEST-SPLIT` was closed by P92 and left the layer; `GATES-CI-PERF` was closed by P90 and left the layer; `GATES-EXEMPT` was closed by P94 and left the layer.
- Mechanical readings: section 12.4 max OB = **157**; ADR max = **51**; DR max = **21**; independent deferral slot = the 33rd (OB-156, registered at P108 step 0; the sequence was closed by the P109 pilot pass and the slot is retained).
- **Added by this version**: **the section 7.5 revision obligation (OB-157)**; the two observation-level flakes are carried over (`TestP84T5h4C7HistoryDepthIsFailClosed` is the same-test recurrence of DR-17 and re-ran green; `TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir` hit one TempDir cleanup race and re-ran green, with no new DR number).
- **Removed by this version**: none.

## Section 6 pending user rulings

- **This table is empty** (P111's contract + implementation are closed and the `:230` obligation is discharged).
- **Next ruling items (forecast)**: naming the verification slice (`S2-SG8-VALIDATION`, precondition met); scheduling the section 7.5 revision slice (OB-157); scheduling S2 and the pre-S2 reassessment (S-G1 / S-G8).

## Sections 7 / 8 / 9 pointer sections

Same structure as v60: section 7 start-up and step 0 in general → directive section 13.1; section 8 cross-slice collaboration discipline → section 13.2; section 9 checklist meta-rules and gate pitfalls → sections 13.3 / 13.4. **The rule bodies were hoisted into directive section 13 and this snapshot does not copy them**.

---

## Section 10 one-sentence opening for a new session

> Here is my project state snapshot (v95); check the seven anchors in section 1 first, then continue with the section 4 queue if they agree, otherwise the repository is authoritative.

> [paste the full text of this v95 checklist]

> [supporting documents] `REMAINING_SLICES{,_EN}.md` (P111 is closed with a completion record; the queue is empty), `DELIVERY_DIRECTIVE.md` (**v1.95**), `s2-argv-evidence{,_EN}.md` (the P111 report pair), `docs/validation/evidence/P111-S2-ARGV-EVIDENCE/` (the P111 evidence pack), `ADR_REGISTER{,_EN}.md` (**ADR-051**), `DOCUMENTATION_PLAN{,_EN}.md` (the hand-off pointer now targets v95), `CHECKLIST_v94{,_EN}.md` (frozen, superseded by v95).

> Current: P111 closed (protocol-first plus implementation: four contract edits + six fields + whole-chain redaction; directive **v1.95**; OB-157; DR-21; R = 0, D = 0; main commit `cb78927` → fix `131ebf1` (run `47370542581`, both legs `SELFTEST 820/820`, `changed=5`, `TOTAL_FAIL=0`) → backfill `ff309ae`); next = none (queue cleared, paused) plus the section 7.5 revision slice (OB-157, drafted by the user); next ruling item = naming the verification slice; layer 3 is an empty set in this version; the pre-S2 reassessment (S-G1 / S-G8) unlocks after the verification slice completes.

## Section 11 one-line current state

P111 **closed** (main commit `cb78927` → fix `131ebf1` → backfill `ff309ae`, pushed to origin; three runs `47349349524` / `47370542581` / `47372033242`, the last two green on both legs with both legs `SELFTEST 820/820` and `TOTAL_FAIL=0`; R = 0, D = 0; **directive v1.95**; ADR max 51; OB max 157; DR max 21; the **`:230` leftover obligation is discharged** and the section 7.5 revision obligation is added; the `tmp` top level is back to two entries); next = **none (queue cleared, paused) plus the section 7.5 revision slice (OB-157)**; next ruling item = naming the verification slice; layer 3 is an empty set in this version; the pre-S2 reassessment (S-G1 / S-G8) unlocks after the verification slice completes.
