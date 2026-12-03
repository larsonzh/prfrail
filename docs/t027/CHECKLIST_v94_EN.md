# Task execution checklist (session snapshot v94 · after P110 closeout · queue empty)

Generated: 2026-12-04. HEAD = `88fe5b6`; directive = v1.94 (unchanged by this snapshot); P110's main commit `97fdb69` (run `47155521427` green on both legs) and backfill `88fe5b6` (run `47156380443` green on both legs, observation only).

**Supersession**: this version supersedes v93 (`docs/t027/CHECKLIST_v93{,_EN}.md` is frozen and is not retro-edited).

**Structure note**: same as v84 (§1 anchors → §2 fact pack → §3 completed slices → §4 execution queue → §5 observation items → §6 pending rulings → §7 / §8 / §9 pointer sections → §10 opening → §11 one-line status); the rule bodies of §7–§9 live in directive §13 and are not copied here.

**Changes in this version (relative to v93)**:

- ① §1 anchor refresh: HEAD `88fe5b6`; directive **v1.94** (unchanged by this snapshot); SELFTEST **820/820** (unchanged); the rolling window drops v91 and takes in v92 / v93 / v94, with v92 (226) recorded as read and v93 (227) re-verified here, while v94's own line count is left to v95.
- ② §2 becomes the P110 fact pack (`CLOSED`, governance record `[SLICE]`, tier S docs-only; R = 0, D = 0; main commit `97fdb69` + backfill `88fe5b6`; **four landing points + ADR-051**, directive v1.93 → v1.94).
- ③ §3 gains the P110 row (inheriting v93's forty-six rows = forty-seven rows in total).
- ④ §4 queue update: P110 leaves the queue; **next item = none (queue empty, paused)**; "after that" = the validation slice `S2-SG8-VALIDATION` (the `CONTRACTS.md:230` residual duty must be handled before it starts) → the pre-S2 re-assessment (S-G1 / S-G8).
- ⑤ §5 observation items: observing 6 / to discuss 3 / to do 1 unchanged; mechanical readings ADR max 51 / OB max 156 / DR max 20 / deferral 33; **updated here**: the DR-FIX re-evaluation has become a record item (P110 landed the note in the §12.4 OB-14 disposition cell); the pilot-deferral sequence has ended (OB-156 stays as the last registration slot).
- ⑥ §6 pending rulings: **none**; expected next = naming the validation slice.
- ⑦ Appendix A: **discharge recorded** - the "DR-FIX re-evaluation merged ruling" duty ended with the P109 pilot pass plus the P110 landing; recorded as-is = the `CONTRACTS.md:230` run-side argv-summary residual duty (carrying trigger = must be handled before the validation slice starts); Appendix B is unchanged.
- ⑧ §10 / §11 refreshed, and the `DOCUMENTATION_PLAN{,_EN}` pointer now points at v94.

## §1 Current anchors (check these 7 numbers first)

**Rolling-window caliber = the latest 3 versions (v92 / v93 / v94)**; v91 has been dropped (same rule as v52).

| Item | Value | Check command |
|---|---|---|
| HEAD | `88fe5b6` | `git rev-parse --short HEAD` |
| origin/main | `88fe5b6` | `git rev-parse --short origin/main` |
| Directive version | **v1.94** | header of `docs/DELIVERY_DIRECTIVE.md` |
| SELFTEST | **820/820** | `node tools/gates/gate.js --selftest` |
| Three scopes | **all TOTAL_FAIL=0** | `gate.js --all --skip-base --scope=index` / `tree` / `ci` |
| v92 whole-file line count | **226** (counted by LF, CN / EN symmetric; recorded as read) | `docs/t027/CHECKLIST_v92{,_EN}.md` counted by LF |
| v93 whole-file line count | **227** (counted by LF, CN / EN symmetric; **re-verified here**) | `docs/t027/CHECKLIST_v93{,_EN}.md` counted by LF |

> This snapshot's HEAD = `88fe5b6` is the anchor taken after P110's backfill commit; once v94 itself lands, HEAD moves on and the live `git rev-parse --short HEAD` governs. v94's own line count is left to v95.

> Mechanical readings: ADR max = **51**; OB max = **156**; DR max = **20**; pilot-deferral registration slot = the 33rd (OB-156, sequence ended, slot retained).

> Rolling window = the latest 3 versions (v92 / v93 / v94); v91 has been dropped; if 2 or more items disagree ⇒ the repository's live state governs, so report the terminal readings first and then continue.

`tmp` fixed assertion: top level = `.gitkeep` + `gates-cache` (with `base` and `g4b` beneath). **Both the P109 and the P110 temp directories were removed at ⑧c**, so this assertion does not include them.

## §2 P110 fact pack

- **Slice / size**: `PILOT-PASS-RECORD` (landing the P109 pilot pass into the directive · governance record · docs-only) / **S**; tier **[SLICE]**; the controller started on `DeepSeek V4.1 Flash` High and stayed there (no tier change); stop 1 adopted a–e in full on 2026-12-03.
- **Goal**: land the P109 pilot-pass ruling in the directive — a note appended to the OB-14 disposition cell in §12.4, an independent dual-track ① record sentence in §12.2, a pilot-pass note in §0.2 (claimability of "verified effective"), and a §0.3 change-log row, plus ADR-051; directive raised to v1.94 (MINOR, zero rule-semantics change, zero criterion change, no new OB / DR).
- **Verdict**: **`CLOSED`** (governance record). All four landing points landed verbatim (§0.2 `:39`, §0.3 `:142`, §12.2 `:1114`, and the OB-14 row at §12.4 `:1139` appended in place); the OB-14 existing text is byte-for-byte unchanged with its leading status word "已裁决" in place; ADR-051 is a **decision record** (not a §1.7.4 temporary-authorization exception) carrying the four elements, the nature note, the hard-boundary sentence verbatim ("a pilot pass does not mean the other S2 gates (S-G8 etc.) pass"), the effective date and the rollback.
- **Review chain**: ① one read `DESIGN: DONE`, ③ `DOCS: DONE`, ⑤ one read `PRE-REVIEW: PASS` (F-1 to F-3 all Low), ⑥ one read `INDEPENDENT SCAN: PASS`, ⑦ one read `FINAL REVIEW: PASS` (High/Medium/Low = 0/0/0); all first-pass, quotas not exceeded, no extra round; GLM 0 (optional, no floor), probe 0; R = 0, D = 0.
- **Deliverables**: the directive `DELIVERY_DIRECTIVE{,_EN}.md` (v1.94); `ADR_REGISTER{,_EN}.md` (ADR-051); the P110 ledger section and completion record; the report pair `docs/validation/pilot-pass-record{,_EN}.md` (both sides equal in length and section-by-section aligned); the evidence pack `docs/validation/evidence/P110-PILOT-PASS-RECORD/` (10 items, including `MANIFEST.md` and `SHA256SUMS.txt`).
- **Commit and CI**: main commit `97fdb69` (18 paths, +904/-4; run `47155521427` green on both legs, both legs `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=18`, `TOTAL_FAIL=0`) + backfill `88fe5b6` (4 paths; run `47156380443` green on both legs, observation only).
- **Boundary and untouched surfaces**: `CONTRACTS{,_EN}.md` / `schemas/**` / contract fixtures / gate tables / `tools/gates/**` / `ci.yml` / workflows / `DEV_PLAN` / `CHECKLIST_v93{,_EN}.md` all untouched; all three scopes with `--all --skip-base` report `TOTAL_FAIL=0` (one run before and one after the cleanup); SELFTEST 820/820 unchanged; G4b `unknown=[]` (no whitelist entry added).
- **tmp and residuals**: the P110 temp directory was removed at ⑧c (the `tmp` top level is back to two items); nothing left behind. Residual duty = the run-side argv summary at `CONTRACTS.md:230` (carrying trigger = must be handled before the validation slice starts).

### Appendix A: "Duty handover" section (this version: **1 discharge recorded + none added**)

- **Discharged here**: the **"DR-FIX re-evaluation merged ruling" duty ended** — the P109 pilot pass (dual-track ①) confirmed it, and P110 landed the note in the §12.4 OB-14 disposition cell ("P110 note: the DR-FIX re-evaluation becomes a record item, the §12.2 rollback is not triggered, and this row's pending obligation is discharged").
- **Recorded as-is**: the **run-side argv-summary record duty at `CONTRACTS.md:230`** (registered by P109; carrying trigger = must be handled before the validation slice starts, protocol first or folded into the validation slice); the receiving body = the validation slice `S2-SG8-VALIDATION`; the landing point = that slice's kickoff note and its report residual section.
- **Existing duties recorded as-is**: none (the 33rd-deferral registration duty was discharged at the P108 step 0, and the deferral sequence ended with the P109 pilot pass; historical duty tracing is in the v92 / v93 Appendix A).
- **Convention note**: in use since v59; an entry in the receiving slice must face its "admission condition".

### Appendix B: "AT-23 stage 2 status" section (unchanged)

- **Status**: ruled "not applicable" by A1 (user ruling 2026-11-09; not a permanent ban).
- **Executable objects before S2**: none (R-3 = (A); P108 moved it to assessment progress under ADR-049).
- **Restart path**: if the user later rules to restart stage 2, real enforcement must be wired in first (S2) or an alternative path must exist.
- **Natural restart point**: S2 start → real enforcement wired in → S-G8 unblocked → R-3 re-assessed.

## §3 Completed slices (recent baseline)

**v63 §3 already carried the sixteen P64–P80 rows; v64 added P81; v65 added P82; v66 kept v65 and added P79 (nineteen rows); v67 → P83 (twenty); v68 → P84 (twenty-one); v69 → P86 (twenty-two); v70 → P85 (twenty-three items); v71 → P87 (twenty-four rows); v72 → P88 (twenty-five rows); v73 → P89 (twenty-six rows); v74 → P90 (twenty-seven rows); v75 → P91 (twenty-eight rows); v77 → P93 (twenty-nine rows); v78 → P94 (thirty rows); v79 → P95 (thirty-one rows); v80 → P96 (thirty-two rows); v81 → P97 (thirty-three rows); v82 → P98 (thirty-four rows); v83 → P99 (thirty-five rows); v84 → P100 (thirty-six rows); v85 → P101 (thirty-seven rows); v86 → P102 (thirty-eight rows); v87 → P103 (thirty-nine rows); v88 → P104 (forty rows, forty-one rows); v89 → P105 (forty-two rows); v90 → P106 (forty-three rows); v91 kept v90's forty-three rows (readings recorded as-is, not retro-edited) and added the P107 row (forty-four rows); v92 kept v91's forty-four rows (readings recorded as-is, not retro-edited) and added the P108 row; v93 kept v92's forty-five rows (readings recorded as-is, not retro-edited) and added the P109 row; v94 kept v93's forty-six rows (readings recorded as-is, not retro-edited) and added the P110 row. Forty-seven rows in total.**

(Above is a compressed history; the verbatim wording of each version is in its frozen snapshot.)

| Version | Slice | Main commit | Outcome |
|---|---|---|---|
| v1.66 | P64 AT24-SUPERVISED-BLACK-BOX | `2dbc54a` | Closed (AT-24 conditions closed; R = 2; run `42948727363` green on the first try) |
| v1.66 | P65 GATE-PIT-26-LANDING | `0eda074` | Closed (appendix B.7.1 slot + A-part ledger to-do; R = 1; run `42969802819`) |
| v1.66 | P66 CHECKLIST-RULES-HOIST | `1650d5f` | Closed (§13 five sections + new snapshot structure; R = 3, D = 2; run `43022796716`) |
| v1.67 | P67 GATES-DEBT-CLEANUP | `18b6ef9` + `365a930` | Closed (g4b LRU + gate pitfalls 27–30 + §12.4 clear-out block + B.6 hardening; R = 3, D = 1; run `43124686702`) |
| v1.67 | P68 REMAINING-RULINGS | `e0d745c` + `665a31f` | Closed (assessment; R = 1, D = 1; ⑦ PASS; five R items ruled; ADR-042; run `43177025096`) |
| v1.67 | P69 T027B-E2E-WIRING | `759c934` | Closed (implementation; R = 0, D = 1; ⑦ PASS; E-1 registered; run `43264324421`) |
| v1.68 | P70 S1-STREAM-PROGRESS | `ca88fa3` | Closed (implementation; R = 1, D = 2; ⑦ PASS; DR-14; run `43400311736` → `43403891205` → `43408438643`) |
| v1.68 | P71 S1-SCOPE-ANNOTATE | `6ee2c61` + `16c98f7` | Closed (documentation; R = 0, D = 2; ⑦ blind PASS + final PASS; run `43463089586` + `43468806314`) |
| v1.68 | P72 REQ020-S2-RESTRICTION | `fb0ab57` + `406f4a0` | Closed (documentation; R = 0, D = 0; ⑥ skip confirmed by ⑦; ⑦ final PASS WITH FIXES; run `43566904684` + `43568186355`) |
| v1.69 | P73 T027B-ADMISSION | `8c59712` + `f834ce5` | Closed (assessment; R = 0, D = 0; ⑥ skip confirmed by ⑦; ⑦ final PASS; **directive raised to v1.69**; run `43622770750` + `43624661784`; OB-55 = option b) |
| v1.69 | P74 SANDBOX-INTERFACE | `3300364` + `150423d` | Closed (implementation; R = 3, D = 0; ⑥ mandatory PASS; ⑦ final PASS; **R=3 first case triggering §9.2 high-risk**; run `43669748483` + `43672994996`) |
| v1.69 | P75 R3-REAL-CLI-ASSESSMENT | `ed2e26e` + `70a04cd` + `60146c0` | Closed (assessment; R = 1, D = 1; ⑦ blind 1 + final 1; **R-3 = (A)**; ADR-045; run `43732384194` + `43734829063` + `43739409108`) |
| v1.69 | P76 S1-EXIT-CLOSEOUT-ASSESSMENT | `77f23d2` + `aca19af` + `0f80c1e` | Closed (assessment; R = 1, D = 1; ⑦ final PASS WITH FIXES; Q2=(a), Q10=(C); ADR-046 / ADR-047; run `43785603244` + `43787083404` + `43793273520`) |
| v1.69 | P77 ADR010-APPROVAL | `33272be` + `fc00c4b` | Closed (documentation; R = 1, D = 0; ADR-010 = `APPROVED`; S-G4 passed; run `43986942087` + `43997058549`) |
| v1.69 | P78 RELEASE-ZIP-BINDING | `c935713` + `0741fae` + `308b235` | Closed (implementation; R = 0, D = 0; ⑦ final FINDINGS → re-review PASS; GitHub Release `v0.1.0` bound; S-G3 passed; run `44043705691` + `44060224254`) |
| v1.69 | P80 SG6-GATELEVEL-CONSOLIDATE | `e00d79b` + `58c2794` | Closed (documentation; R = 2, D = 1; ⑦ narrow read `RE-REVIEW: PASS`; S-G6 gate-level side holds; run `44211368890` + `44213070006`) |
| v1.70 | P81 DIRECTIVE-MODEL-UPGRADE | `45590e8` + `fd4d8fb` + `9ca6576` | Closed (governance; ⑥ `MAI Code 2 Flash`, ⑦ `GPT-6.2 Sol`; SELFTEST 737 → 740; R = 1, D = 2; run `44281812336` + `44284200392` + `44392113028`) |
| v1.71 | P82 TMP-DISCIPLINE-OUT-OF-REPO | `0264bcd` + `adb8cb9` + `1015430` + `9d83089` + `9fd8cd6` | Closed (governance; §5.1 gains the out-of-repo self-heal sub-clause; OB-139 flipped to `已处置`; **directive raised to v1.71**; R = 2, D = 3; all five commits CI-green) |
| v1.71 | P79 S2-PRE-INDEPENDENT-SECURITY-REVIEW | `a464a44` + `1b7f9c6` | Closed (assessment; all three faces `FINDINGS`, F1–F8 handed to the fix slices; ADR-047 flipped to `COMPENSATED`; R = 2, D = 1; run `44585713851` + `44589887023`) |
| v1.71 | P83 SECURITY-FINDINGS-REMEDIATION | `ec532a4` + `c820743` + `4323503` | **Partially closed** (F2 / F5 / F7 + T9 closed narrowly; F1 / F4 partly implemented; F3 / F6 / F8 deferred to P84 / P85; R = 2, D = 0; DR-15; first run red `44795140136` → `44801690679` green → observation `44805856028`) |
| v1.71 | P84 BOUNDDIR-RESIDUAL | `d597f1e` + `32bf234` + `509b01b` | **Partially closed** (T5#4 fully closed, T4 mostly closed; the N13-UNC residual + evidence-attribution Low **were closed by P86**; R = 3, D = 0; DR-16 / DR-17; first run red `44877224368` → fix `44926215282` green → observation `44928363670`) |
| v1.71 | P86 BOUNDDIR-UNC-EQUIVALENCE | `f1ae821` + `a5ef122` + `1eb63d9` + `565fc9f` | **Closed** (N13-UNC + W10 closed, F1 fully closed; R = 0, D = 0; DR-18; first run `44962802936` green → guard round red `44965434402` → fix round `44967047189` green → observation `44969239294`) |
| v1.71 | P85 SECURITY-PROOF-SUBSYSTEM | `cc7d90f` + `6480bb1` + `18b2613` + `ef1e1f2` | **Closed** (T2 / T3 / T8a closed, F3 / F6 / F8 wrapped up, **F1–F8 all closed**; R = 8, D = 0; OB-140/141/142/143/144; first run `45201921016` had two environmental reds on the windows leg → R=8 fix `6480bb1` → `45208001981` green on both legs) |
| v1.72 | P87 DIRECTIVE-REVIEW-MODEL-POLICY | `8b64ce3` + `2782a09` | **Closed** (directive raised to **v1.72**; ⑦ four-tier selection matrix + severity-threshold consensus + new §5.4; G5-b closed set 11 members; ADR-048; R = 0, D = 0; run `45294006169` green on both legs + observation `45356014951`; the Hydrogen prerequisite gap was filled by P97 and the tier conflict fixed by P98) |
| v1.73 | P88 GATES-PERF-ASSESS | `03c45f7` + `9b44dbf` | **Closed** (tools; criterion bodies and decision logic untouched, same-input A/B byte-identical across five pairs; SELFTEST 744/744; three scopes 0; CI critical path 380.3→141.8 s; R = 0, D = 0; run `45523666470` green on the first try + observation `45524509376`) |
| v1.73 | P89 TMP-ARCHIVE-P84-P85 | `5b85f7a` + `a8eccc9` + `e15ad3d` + `9a784dc` | **Closed** (tools / evidence; 110 items archived as whole directories, three-way equality P84 58 / P85 95 / P89 14, residual hits 16 = whitelist 16; R = 0, **D = 1**; main run `45584959722` green on both legs → backfill run `45587252859` red at `Gates` (`G8-b` CRLF hashing) → fix run `45589128432` green → wrap-up run `45590253878` green) |
| v1.73 | P90 GATES-CI-PERF | `ec221f5` + `9ac8f6b` | **Closed** (tools; the `Gates` step takes `--skip-base` and a new `Format` step appears, criterion bodies untouched, ③ byte-identical after stripping base; SELFTEST 744/744; three scopes 0; `Gates` step windows 103→45 s / ubuntu 44→6 s; R = 1, D = 0; main run `45659843522` attempt 1 green on both legs + observation `45660930671`) |
| v1.74 | P91 DIRECTIVE-CI-INVOCATION-SYNC | `f963dd7` + `3232d57` | **Closed** (governance; directive raised to **v1.74**, the §6.3 CI-invocation sentence synced to `--all --skip-base --scope=ci` plus the base-coverage parenthetical; OB-145 disposed; criterion bodies untouched; SELFTEST 744/744; three scopes 0; R = 1, D = 0; main run `45688549781` attempt 1 green on both legs + observation `45689325140`) |
| v1.75 | P92 GATES-SELFTEST-SPLIT | `785115f` + `10a1f95` | **Closed** (tools; repo-root discovery memoized in `selftest`, 150.9 → 70.1 s (2.15×), stdout byte-identical; criterion bodies untouched; directive raised to **v1.75**; SELFTEST 744/744; three scopes 0; R = 3, D = 1; main run `45726904763` attempt 1 green on both legs + observation `45727490167`) |
| v1.76 | P93 DIRECTIVE-G6-4-TRANSCRIPT-EXEMPT | `23afa2d` + `04f2c0d` + `d4ae682` | **Closed** (governance; channel = b (a G6-4 scope sub-rule: a closed, in-order five-section `sixstage` fence body is exempt), decision logic untouched, reused G7 internals from one source, fail-closed on three faces; directive raised to **v1.76**; SELFTEST 744 → 757 (T133–T143); R = 4, D = 0; main run `45782329377` green on both legs + correction `04f2c0d` + backfill `d4ae682`) |
| v1.77 | P94 GATES-EXEMPT | `49f1609` + `afd9fb9` | **Closed** (governance; three-in-one assessment = exemption extended to G2+G4b / the generic registration slot not built / the whitelist threshold gets text only; criterion logic untouched; directive raised to **v1.77**; SELFTEST 757 → 770 (T144–T156); R = 6, D = 0; main run `45910223000` green on the first try + backfill `45910797198` observation) |
| v1.77 | P95 GATES-CRITERIA-ASYNC | `238e45c` + `bea554b` | **Closed** (assessment; ① benefit gate = do not build (ctx is fully synchronous ⇒ benefit ≈0); P88 recommendation 4 registered as "assessed, benefit not established, not implemented"; criteria untouched, no version bump; R = 1, D = 0; main run `45939437180` green on both legs + backfill `45940170692` observation) |
| v1.81 | P96 GATES-BASE-CACHE | `81a6794` + `90932ee` | **Closed** (tools; §6.1 base-conclusion cache clause; `gofmt` always runs for real and the cache covers only build / vet / test; directive v1.78 → v1.81 within one slice, four segments; SELFTEST 770 → 806 (T157–T165); R = 12, D = 0; main run `46053254410` changed=17 + backfill run `46056837161` changed=8, green on both legs) |
| v1.82 | P97 HYDROGEN-CONTROL-PILOT | `4f3af5f` + `c30b2de` | **Closed** (docs-only measurement; directive raised to **v1.82** + OB-146; one Hydrogen comparative read `FINDINGS` (1 High + 2 Medium + 2 Low, 184.3 credits); the P87 conclusion is not re-ruled and the prerequisite gap is filled; R = 0, D = 0; main run `46077231907` changed=18 + backfill run `46078089184` changed=4, green on both legs) |
| v1.83 | P98 DIRECTIVE-REVIEW-TIER-ALIGN | `a3fa412` + `6bb3e90` + `cf54aa2` + `edeb4e0` | **Closed** (governance; O-2..O-4 / O-5 all disposed: §5.2 tiers aligned with §8.2, §7.5 unit prices per operator-UI readings; directive raised to **v1.83**; SELFTEST 806/806 unchanged; R = 0, **temp-file D = 1**; **major deviation registered**: seven unauthorized commits retroactively acknowledged by the user and never to be taken as a precedent; runs `46093203794` / `46093550773` / `46095600247` / `46096087094` / `46097218281` all green on both legs) |
| v1.84 | P99 OB-TRIAGE-ASSESSMENT | `f498943` + `d5cdb55` | **Closed** (assessment; three-in-one: 7 flipped + 16 retained + OB-147 + the OB-14 re-evaluation at 3/5 not met (dual-track ③ merge, 26th-deferral ruling wording); directive raised to **v1.84**; SELFTEST 806/806 unchanged; R = 0, D = 0, probe 0; main run `46174278598` green on both legs + backfill `46175537103` observation) |
| v1.85 | P100 GATES-HYGIENE | `41c4eaa` + `1ac78fb` | **Closed** (tools; OB-105 = `--list` drops the manual base row, criterion bodies untouched + byte-identical A/B + selftest T166–T169; two table repairs (the DD note-row escaping + the ledger DR-9 five-cell re-split with cell 4 emptied and content preserved verbatim); the three causes of the G1-a blind spot registered in the OB-105 disposition cell + a proposed slice `GATES-G1A-COLUMN-COUNT`; directive raised to **v1.85**; SELFTEST 806 → 810; R = 0, §5.1 temp-file D = 0; main run `46198884143` changed=25 green on both legs + backfill `46200191335` observation) |
| v1.86 | P101 DIRECTIVE-OB53-OB135-SWEEP | `fbd7812` + `77d2693` | **Closed** (governance, three-in-one; the auto ban in three places (§2.4 ban sentence + probe argv fail-closed + one CONTRACTS sentence, with host-auth banned too and said so); OB-53 closed with zero numeric change + OB-135 closed without relaxation; OB-149 27th deferral, OB-150 to discuss; criterion bodies untouched; SELFTEST 810/810 unchanged; R = 0, **§5.1 temp-file D = 1**; main run `46262629280` changed=28 green on both legs + backfill `46265095318` observation) |
| v1.87 | P102 STATIC-ANALYSIS-UPGRADE-ASSESSMENT | `cf4cdf4` + `c79bd11` | **Closed** (assessment, three-in-one; OB-61: no AST upgrade, stay textual + semantic-equivalence tests; OB-99: accept the ⑧c record-only closure as the long-term answer; OB-100: no G9-d, keep the three-tier disposition frame; all three carry revival triggers; OB-151 28th deferral; directive raised to **v1.87**; SELFTEST 810/810 unchanged; R = 0, §5.1 temp-file D = 0; main run `46282697567` changed=18 green on both legs + backfill `46284112806` observation) |
| v1.88 | P103 GATES-AGENTPROBE-HYGIENE | `3be3b75` + `abf6c32` | **Closed** (tools, two-in-one; OB-150 probe model-source hygiene (`-Model` explicitly required + fail-closed + environment isolation) and scripted G1-a item-2 column counting (T170–T179); directive raised to **v1.88**; OB-152 29th deferral, DR-20 registered (observing); SELFTEST 810 → 820; R = 0, **§5.1 temp-file D = 1**; ⑦ Sol Max 1+3 + one Neon cross-check, all findings cleared; main run `46399673543` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=35`, `TOTAL_FAIL=0`) + backfill `46404051422` observation only) |
| v1.89 | P104 STRATEGIC-READINESS | `111afaf` + `751484f` | **Closed** (assessment, two-in-one; WP1 catalogs 100 drift items across 36 files attributed by RC-1…RC-5 with options only, WP2 ranks the OB-59 candidates (N-1…N-4 to verify), WP3 sequence and D-1…D-6; directive raised to **v1.89** (OB-153 30th deferral); SELFTEST 820/820 unchanged; R = 0, **§5.1 temp-file D = 3 (terminal ceiling)**; ⑥ 4/4 (OB-37 authorized round); main run `46553644017` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=26`, `TOTAL_FAIL=0`) + backfill `46555532545` observation only) |
| v1.90 | P105 LEDGER-COLUMN-DRIFT-FIX | `a9bea93` + `2184583` | **Closed** (docs-only repair slice; 85 items across 27 live documents cleared (RC-1 8 separator rows plus 48 collateral rows unchanged, RC-2 8, RC-3 26, RC-4 2, RC-5 1), a rescan finds 15 residual items all in frozen files and 0 in live documents; F-6 / F-8 registered as they stand; directive raised to **v1.90** (OB-154 31st deferral); SELFTEST 820/820 unchanged; R = 1, §5.1 temp-file D = 1; main run `46608115892` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=36`, `TOTAL_FAIL=0`) + backfill `2184583` observation only) |
| v1.91 | P106 S2-ENFORCEMENT-PREVALIDATION | `c2dda35` + `a8240e0` | **Closed** (assessment, docs-only; the six prerequisites ① `blocked`·H-1 / ② `pass` / ③ `pass` / ④ `pass` / ⑤ `blocked`·H-3 / ⑥ `blocked + note`; OB-59 three directions with C recommended as the landing point + A handed over, B excluded (design only, no implementation); directive raised to **v1.91** (OB-155 32nd deferral); SELFTEST 820/820 unchanged; R = 0, §5.1 temp-file D = 0; main run `46688760759` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=17`, `TOTAL_FAIL=0`) + backfill `46690018234` observation only) |
| v1.92 | P107 OB59-A-REPORT-INJECTION | `aa41791` + `d461ced` + `3a65397` | **Closed** (implementation `[PILOT]`; special shape = the pilot measurement was ruled invalid; direction A = the Run orchestrator always writes a zero-byte child report (`O_EXCL`, no truncation; a write failure leaves it missing and fails closed; A-pos turns green + A-neg1/A-neg2; the consumer side and the four harness readers are untouched; the contract coverage check finds no need to touch `CONTRACTS`); directive raised to **v1.92** (OB-59 flipped to "已处置" + the OB-14 closing ruling rewritten); R = 3 (①/②/③ carried by the controller, registered as it stands), §5.1 temp-file D = 0; ⑤ 2/2 (r1 `PASS WITH FIXES` 1 Low → r2 `RE-REVIEW: PASS`), ⑥ 1/3 (`PASS`), ⑦ 1/3 (`FINAL REVIEW: PASS`, 0 findings), GLM 0, probe 0; main run `46753997658` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=25`, `TOTAL_FAIL=0`) + backfill `46755320895` observation only + micro-fix run `46756799941` green; the pilot measurement was invalid and the deferral reached the 33rd time, OB-156) |
| v1.93 | P108 S2-ENFORCEMENT-HOOKUP | `42709cb` + `bfb6e31` | **Closed** (assessment / preparation, docs-only; three outputs (assembly preparation / S-G8 verification-preparation checklist / S2 roadmap refinement, design only and not executed, probe 0); ADR-049 (the S2 start ruling) + ADR-050 (a single-point narrowing-read quota exception with the orchestration-error registration, never a precedent); directive raised to **v1.93** (OB-156 33rd deferral + the ADR pointer sentence); SELFTEST 820/820 unchanged; R = 0, §5.1 temp-file D = 0; ⑤ 1+1+1 (the narrowing read authorized by ADR-050), ⑥ 2/2 (`FINDINGS` → `PASS`), ⑦ 2/3 (`PASS WITH FIXES` → `RE-REVIEW: PASS`), GLM 0, probe 0; main run `47021167354` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=15`, `TOTAL_FAIL=0`) + backfill `47021955422` observation only (`changed=4`)) |
| v1.93 | P109 S2-ENFORCEMENT-ASSEMBLY | `97ebc52` + `be287b5` | **Closed** (behavior-changing implementation `[PILOT]`; argv injection + enforcement matrix reconciled in both directions per side (before `requireProbePermit`) + the full run-side `FrozenSpawn` reconciliation + KL-1 registered as it stands + KL-4 process-level concurrency tests + the `--` terminator semantics + zero contract change; **pilot passed** (dual-track ①, self-capture 8/8, all five metrics met); R = 0, §5.1 temp-file D = 0; ⑤ 2/2, ⑥ 2/3, ⑦ 2/3 with no Medium+ left open; GLM 0, probe 0; main run `47087628802` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=21`, `TOTAL_FAIL=0`) + backfill `47088996909` observation only) |
| v1.94 | P110 PILOT-PASS-RECORD | `97fdb69` + `88fe5b6` | **Closed** (governance record, docs-only; four landing points (§0.2 pilot-pass note + §0.3 change-log row + §12.2 dual-track ① independent record sentence + the §12.4 OB-14 disposition cell appended in place) + ADR-051 (a decision record, hard-boundary sentence recorded verbatim: "a pilot pass does not mean the other S2 gates (S-G8 etc.) pass"); directive v1.93 → **v1.94** (MINOR, zero rule-semantics change, zero criterion change); SELFTEST 820/820 unchanged; R = 0, §5.1 temp-file D = 0; ①/③/⑤/⑥/⑦ all first-pass (⑦ 0/0/0), quotas not exceeded; main run `47155521427` green on both legs (both legs `SELFTEST: PASS 820/820`, `changed=18`, `TOTAL_FAIL=0`) + backfill `47156380443` observation only) |

> **§3 D caliber** (same as v61): "D = n" in this table is shorthand for the temp-file discipline violation count (§5.1); P98's **D = 1** was `build-pack-step0.js` reappearing after ⑧c through an editor buffer (cleaned exactly as the user ruled); P97's D-1 and P100's D-1~D-5 belong to the report deviation-table series and are not copied here; P101's **D = 1** was the ⑧a role dropping a check script into the system TEMP (outside the repository), accepted under the self-heal tier by the user ruling of 2026-11-29; P102's **D = 0**; P103's **D = 1** was the gate-output redirect file landing in the repository root at the pre-⑩ final check (removed at once and re-run from TEMP, all green, registered as it stands); **P104's D = 3** is the terminal ceiling (§5.1 cumulative count reached 3; all three were self-heal-tier and the user ruled registration only, see report §8); **P105's D = 1** was an executor writing its `git status` capture into the `tmp/` root (deleted and read back); **P106's D = 0** (no temp-file deviation); **P107's D = 0** (no temp-file deviation); **P108's D = 0** (no temp-file deviation; the ⑤ quota overrun is listed separately and not in this table); **P109's D = 0** (no temp-file deviation); **P110's D = 0** (no temp-file deviation). **The D count and the §9.2 R count are two independent series**.

---

## §4 Execution queue

### Tier 0 preliminary triage (✅ dequeued; nothing new here)

- P5 / P6 were closed by P57; tier 0 is fully dequeued with no residue.

### Tier 1 main hard gates

- Items 8–12: all ✅ dequeued (see v57 / v58 §4; to trace, walk back through the reference chain in v57 §4).
- **`T027-B` (defensive-refactor phase) = complete (partially not applicable)**: C1–C7 / N1–N4 / R-1 / R-2 / R-3 all handled (R-3 = (A); P108 moved it to assessment progress under ADR-049). **The main line is fully dequeued**.
- **`S1 Exit closeout` (gate-level side done; security remediation F1–F8 all wrapped up)**: P76 produced the closeout roadmap; P77 closed S-G4; P78 closed S-G3; P80 ruled the S-G6 gate-level side holds; the independent security review was backfilled by P79 and P83 / P84 / P86 / P85 completed the F1–F8 fixes. The eight gates are as follows (P87 / P88 / P89 / P96 / P97 / P98 / P99 / P100 / P101 / P102 / P103 / P104 / P105 / P106 / P107 / P108 / P109 / P110 left the gate table untouched):

| Gate | Criterion | Status | Basis |
|---|---|---|---|
| S-G1 | The CLI can really start an admitted AI candidate and meter it | **Not met** (Q2=(a) literal criterion) | P76 §4; ADR-046 |
| S-G2 | `supervised-black-box` implemented and AT-24 ruled to hold | **Met** (T028 `COMPLETED` + AT-24 conditions closed) | P76 §4; `0f80c1e`; ADR-046 |
| S-G3 | The final ZIP is bound to the release record and re-verified | **Met** (P78 closed) | P78 report §5 / §7 |
| S-G4 | ADR-010 approved by the product owner | **Met** (user approval 2026-11-16; P77 closed) | P77 report §5 |
| S-G5 | The product owner grants approval | **Release part approved (step one)** | ADR-046 Q10=(C); P76 §12 |
| S-G6 | Dependency fields satisfied and the four remaining gates closed | **Gate-level side holds** (P80 merged ruling) | P80 report §5 / §6 |
| S-G7 | All ATs pass, T018 done and §14 fully exited | Unreachable (composite gate) | `s1-exit.md:52` / `:56`–`:58` / `:60` |
| S-G8 | The supervised path runs end to end with a real CLI and a real candidate | blocked pending the real end-to-end run (P109 assembled it; end-to-end stays in the validation slice) | P75 A2 / ADR-045; P76 §6; P108 unchanged; P109 assembled; P110 unchanged |

**Next item = none (queue empty, paused)**

- Tier 1 / tier 2 are fully dequeued; P110 completed the governance landing of the pilot pass under the stop-1 ruling (governance record `[SLICE]`, docs-only; four landing points + ADR-051); tier 3 is an empty set recorded as-is; nothing is advanced here.
- The only way back into the queue: real S2 enforcement wired in ⇒ the pre-S2 re-assessment (S-G1 / S-G8) unlocks; or the user names a new slice.
- **Validation-slice reminder**: `S2-SG8-VALIDATION` (M, real-candidate end-to-end; **the `CONTRACTS.md:230` run-side argv-summary residual duty must be handled before it starts**, protocol first or folded into the validation slice; the user must name it, the controller never starts it on its own).

- After that = the pre-S2 re-assessment (S-G1 / S-G8) (the next stop on the T027 main line, unlocked once the validation slice completes):
  - Prerequisite = the validation slice `S2-SG8-VALIDATION` (the assembly slice P109 is done; **the `CONTRACTS.md:230` run-side argv-summary residual duty must be handled before the validation slice starts**, protocol first or folded into it); the independent-security-review prerequisite was met by P79 and P83 / P84 / P86 / P85 completed the F1–F8 fixes ⇒ the ADR-047 rollback clause no longer blocks; the S2 start ruling is registered in ADR-049;
  - `S-G8` stays blocked pending the real end-to-end run (P73 A2 / P75 A2 / ADR-044 / ADR-045 / ADR-049; P109 assembled it and end-to-end stays in the validation slice); the `s1-exit{,_EN}.md` gate table is untouched.


- **Post-S2 re-assessment items**: **S-G5 step two (overall S1 Exit approval) + S-G7**, in the order of P80 report §7.

### Tier 2 routine governance

- P72 / P73 / P74 / P75 / P76 / P77 / P78 / P80 / P81 / P82 / P79 / P83 / P84 / P86 / P85 / P87 / P88 / P89 / P90 / P91 / P92 / P93 / P94 / P95 / P96 / P97 / P98 / P99 / **P100** / **P101** / **P102** / **P103** / **P104** / **P105** / **P106** / **P107** / **P108** / **P109** / **P110** ✅ dequeued (tier 2 is **fully empty**).
- The full §1.2 field definitions of each slice live in the matching section of `docs/t027/REMAINING_SLICES{,_EN}.md`.

### Tier 3 low-priority candidates

| Field | Content |
|---|---|
| Identifier | `OB-50` / `OB-147` (spawnGit, observing) / `ci frozen cost` / `%TEMP% 22 historical leftovers` (empty set here: `OB-59` left its registration slot) |
| Current status (item by item) | OB-50 = **disposed** (§12.4, v1.41); `spawnGit` = **registered as OB-147** (observing, P99; source = P27 report §5 item 5 and §7.3), out of the slot; ci frozen cost = handled by P90; `%TEMP%` historical leftovers = OB-98 disposed, OB-99 / OB-100 ruled by P102 (accept the ⑧c record-only closure / keep the three-tier disposition frame); `OB-145` was handled by P91 (v1.74); `GATES-SELFTEST-SPLIT` / `GATES-EXEMPT` / `GATES-CRITERIA-ASYNC` / `GATES-BASE-CACHE` are all closed and out of the tier; `GATES-G1A-COLUMN-COUNT` = **consumed by P103** (v1.88) and out of the slot; **P105 consumption**: `LEDGER-COLUMN-DRIFT-FIX` cleared by P105 (v1.90) and out of the slot; **P106 consumption**: the contract-side option for `OB-59 [PILOT]` produced and out of the tier; **P107 consumption**: direction A of OB-59 landed (v1.92) and out of the slot; **P110 added no tier-3 item** |
| Contents | Item by item in the matching §12.4 rows; `GATES-PERF-ASSESS` (P88, v1.73) and `GATES-CI-PERF` (P90) are both closed and out of the tier; performance candidates are in the table below; `GATES-G1A-COLUMN-COUNT` = landed by P103 as `g1a.js` item 2 (v1.88); `LEDGER-COLUMN-DRIFT-FIX` cleared by P105 (report pair `docs/validation/ledger-column-drift-fix{,_EN}.md`); the contract-side option and direction A of `OB-59` were completed by P106 / P107. |
| Dependencies | Long-term parking applies only to undisposed items, none with a clear trigger; spawnGit moved to OB-147 observing; `GATES-G1A-COLUMN-COUNT` out of the slot (consumed by P103); `LEDGER-COLUMN-DRIFT-FIX` out of the slot (consumed by P105); `OB-59` out of the slot (consumed by P106 / P107) |
| Size | Varies (S through M-L) |
| ⑦ quota | none |
| Boundary | Nothing parked is advanced here and the registration slots stay; performance candidates are an empty set with nothing to initiate |
| Start condition | The user must name it explicitly. |

**Performance candidates (ascending risk; empty set here)**:

| Identifier | One-line scope | Relation to existing items / prerequisites |
|---|---|---|
| none | `GATES-BASE-CACHE` closed by P96 (v1.81) and out of the tier; no record-only performance candidate here | A future entry must still start with a directive clause |

**Queue discipline**: tier boundaries and numbering discipline are as in v60; this snapshot does not bump the version.

---

## §5 Observation items

- Observing (**6**): `OB-7 / 10 / 33 / 107 / 111 / 147`.
- To discuss (**3**): `OB-19 / 21 / 75`.
- To do (1): `OB-69`. Non-terminal total **10** (6 + 3 + 1), consistent with the state re-verified here.
- **DR registration**: DR max = **20** (DR-20 registered by P103, observing; DR-19 dates from the v83 snapshot).
- **O-1 (P96 recording slot, record only)**: P96's two out-of-quota narrow re-reviews were not registered independently in §12.4 per §1.7.4 ② (`freedom-list` / ledger have them, §12.4 does not); the user ruled on 2026-11-28 **not to retro-edit history, record only**.
- **Performance-candidate tier-3 registration (empty set recorded here)**: `GATES-BASE-CACHE` closed by P96 (v1.81); `GATES-CRITERIA-ASYNC` closed by P95 (assessed, not implemented); `GATES-SELFTEST-SPLIT` closed by P92; `GATES-CI-PERF` closed by P90; `GATES-EXEMPT` closed by P94.
- Mechanical readings: largest OB in §12.4 = **156**; ADR max = **51**; DR max = **20**; pilot-deferral registration slot = the 33rd (OB-156, registered at the P108 step 0; the sequence ended with the P109 pilot pass and the slot is retained).
- **Updated here**: the DR-FIX re-evaluation has become a record item (P110 landed the P110 note in the §12.4 OB-14 disposition cell); the pilot-deferral sequence has ended (OB-156 stays as the last registration slot).
- **Removed here**: none.

## §6 Pending user rulings

- **This table is currently empty** (P110's four landing points + ADR-051 are closed; the pilot pass is in the directive).
- **Next expected ruling item**: naming the validation slice (`S2-SG8-VALIDATION`); scheduling S2 and the pre-S2 re-assessment (S-G1 / S-G8).

## §7 / §8 / §9 Pointer sections

Same as v60: §7 kickoff and step-0 general rules → directive §13.1; §8 cross-slice collaboration discipline → §13.2; §9 checklist meta-rules and gate pitfalls → §13.3 / §13.4. **The rule bodies live in directive §13 and are not copied here.**

---

## §10 One-line opening for a new session

> Here is my project state snapshot (v94); check the 7 anchors in section 1 first, then continue with the queue in section 4, and if anything disagrees let the repository's live state win.

> [paste this checklist in full, v94]

> [supporting documents] `REMAINING_SLICES{,_EN}.md` (P110 is closed with a completion record; the queue is empty), `DELIVERY_DIRECTIVE.md` (**v1.94**), `pilot-pass-record{,_EN}.md` (the P110 report pair), `docs/validation/evidence/P110-PILOT-PASS-RECORD/` (the P110 evidence pack), `ADR_REGISTER{,_EN}.md` (**ADR-051**), `DOCUMENTATION_PLAN{,_EN}.md` (the handover pointer now points at v94), `CHECKLIST_v93{,_EN}.md` (frozen, superseded by v94).

> Current: P110 closed (governance record: four landing points + ADR-051; directive **v1.94**; R = 0, D = 0; main commit `97fdb69`, run `47155521427` green on both legs with `SELFTEST 820/820`, `changed=18`, `TOTAL_FAIL=0`); next step = none (queue empty, paused); next ruling item = naming the validation slice; tier 3 is an empty set here; the pre-S2 re-assessment (S-G1 / S-G8) unlocks once the validation slice completes.

## §11 One-line current status

P110 **closed** (main commit `97fdb69` → backfill `88fe5b6` pushed to origin; main run `47155521427` and backfill run `47156380443` green on both legs; both runs `SELFTEST 820/820`, `TOTAL_FAIL=0`; R = 0, D = 0; **directive v1.94**; ADR max 51; OB max 156; DR max 20; **the pilot pass is in the directive** and the 33rd-deferral sequence has ended; the `tmp` top level is back to two items); next step = **none (queue empty, paused)**; next ruling item = naming the validation slice; tier 3 is an empty set here; the pre-S2 re-assessment (S-G1 / S-G8) unlocks once the validation slice completes.
