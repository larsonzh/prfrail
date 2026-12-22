# P134 Report: S2-DURABILITY-EVIDENCE-PRODUCTION (durability evidence production and resolver wiring · implementation/validation-type · stopped at ⑩ requesting commit authorization)

- Slice: `S2-DURABILITY-EVIDENCE-PRODUCTION` (P134; source = v114 snapshot §4/§6 "main-line durability pre-slice kickoff naming" + P132 stop-1 ruling b (a separate protocol / assessment pre-slice, not merged into A2) + user naming on 2026-12-21) · classification [SLICE] · implementation/validation-type · size M · medium-high risk (real machine state / crash injection / production resolver surface)
- Date: 2026-12-21 to 2026-12-22 · master = `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `7d626bf` · directive v1.99 (not bumped) · SELFTEST 849/849 · three scopes measured before edits `TOTAL_FAIL=0` (tree / index changed=0, ci changed=4)
- Role chain: ①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` mandatory (fix8 temporarily raised to `DeepSeek V4 Pro (deepseek)`, ADR-061) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` mandatory ≥1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · blind review `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 (mandatory, +1 separately) · ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1+2 (plus one narrowed re-review r4 / r5 each by user ruling, OB-165 / OB-166; the last was r5; no re-read after fix8) + `Gemini 4 Neon (copilot)` Extra High cross-review 1 (not dispatched, recorded truthfully) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` dispatched · GLM batch assist `deep-reasoner` + `GLM-5.3-Flash (glm)` batch1 ×1 · probes 0
- Environment: Windows host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, 〇.5 user execution legs unfinished
- Bounds: zero gate-table change, zero CONTRACTS change, zero directive rule-text change (v1.99 untouched; `docs/DELIVERY_DIRECTIVE{,_EN}.md` record-state additions only), zero schemas / fixtures (157) change, zero `tools/gates/**` criterion-body change; no unlock claim for S-G1/S-G8; no commit / push executed (stopped at ⑩ requesting the "2 commit + 2 push" authorization, origin SSH only, never gitee)

> **Global caliber note**: all conclusions in this report are factual records or transcripts of user rulings; line anchors are positioning hints only and disk text prevails; unexecuted items are attributed fail-closed and never passed off as passing; **⑦ r5 FINDINGS (2M+1L) closed by fix8 (② V4 Pro remediation (ADR-061) + ③⑤ re-check, no ⑦ re-read); no pass claim and no unlock claim**.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | Implementation/validation-type (durability evidence production + production resolver wiring; zero gate table / contract / directive change); M medium-high risk; `[SLICE]`; non-pilot, no deferral |
| Implementation landed | 30 code / test / script paths (15 new + 15 modified; including `agent_runner_replay_store_c6_evidence.go`, `agent_runner_replay_store_c6_enable.go`, `agent_runner_replay_store_windows.go`, `publicationDurabilityProductionEvidence` test split files, `tools/p134-rig/` 4 scripts, etc.); default build fail-closed; anti-C6 extrapolation `launch` / `terminal` / `linux` stays `unproven` |
| Evidence production | C6 prebuilt-slot real process-kill matrix 50 rounds (R/C × 5 stages × N=5), `verdict=proven`, negative control 20/20 lost, positive control 10/10 survived, `counterexamples=0`; the conclusion holds only under premise P |
| Resolver wiring | `publicationDurabilityProductionEvidence` fills exactly 1 `{windows,"",request-completion}` evidence entry only in the `windows && c6slot` build; shared declaration stays empty by default; `resolvePublicationDurability` logic body unchanged; default build fail-closed |
| ③ decision | Mechanically verifiable `PublicationDurabilityFor("windows","",RecordClassRequestCompletion)==proven` (c6slot build only); ② production remains false; no unlock claim (after ③ turns true the three prerequisites are true / false / true ⇒ C1 still refuses non-current) |
| Stop point 1 | User real ruling 2026-12-21: plan X (evidence set init in a `windows && c6slot` build-tag file, zero behaviour change in the default build); key decision B: this slice and the current production build do not enable c6slot; ⑦ locked; the five items a / b / c / d / e are in §2 |
| Review chain | ① V4 Pro → ② fix1–fix8 → ③ r1–r3 → ⑤ r1–r4 → ⑥ MAI 2 reads → blind review 1 → ⑦ Sol r1–r5 (r4 / r5 are quota exceptions) + Neon cross-review (not dispatched); GLM batch1 ×1; after fix8 a ③⑤ re-check ran with no ⑦ re-read |
| r5 and fix8 closure | ⑦ r5 reported `FINAL REVIEW: FINDINGS` (r4 six items all CLOSED; 2 MEDIUM + 1 LOW new); closed by fix8 (② V4 Pro remediation (ADR-061) + ③⑤ re-check, no ⑦ re-read); no pass claim and no unlock claim |
| Post-fix8 re-check | ③ `PASS WITH FINDINGS` (0 C/H/M, 4 LOW non-blocking); ⑤ `PRE-REVIEW: PASS WITH NOTES` (0 C/H/M, 1 LOW non-blocking); neither triggers a stop-report |
| Uncovered legs | 〇.5 user execution legs unfinished (BYOK secret leg, elevated ACL / admission proof leg, `Set-P133AdmissionState -Set`); formal admission state not installed; ② production remains false |
| Gate table handling | zero gate-table change (`docs/validation/s1-exit{,_EN}.md` read-only cited, zero rewrite); no gate unlock claim, no self S-G ruling |
| Closure | stop at ⑩ requesting the "2 commit + 2 push" authorization (main commit + directive §11.2 docs-only backfill commit); this slice did not commit or push |

## 2 Stop point 1 ruling transcript

| Candidate | Ruling (user 2026-12-21) |
|---|---|
| a implementation plan | **Plan X**: evidence-set init in a `windows && c6slot` build-tag file, zero behaviour change and fail-closed in the default build; plan Y forbidden; C6 prebuilt-slot real process-kill matrix 50 rounds + round-by-round allowed-set recomputation + discriminating gate + journal + PS recomputer; the resolver fills exactly 1 `{windows, "", R-C}` evidence entry with `launch` / `terminal` / `linux` anti-extrapolation; ③ mechanical verification caliber per the proposal section C; anchor correction: `replayStorePublishStageHook` is a test-only hook; ⑦ lock confirmed (Sol Max deep tier M 1+2 + Neon cross-review 1 in the same ring) |
| Key decision B | this slice and the current production build **do not enable c6slot** (the production binary keeps the fail-closed status quo with zero behaviour change); "enable c6slot in the production release build" becomes a separate candidate topic (layer 3 note; ADR-061 records only the ② temporary V4 Pro upgrade and does not occupy that topic), to be ruled separately by the user before A3 kickoff |
| b bilingual conservation | adopted: bilingual mirror + G4b / G6-4 avoidance + stop and report on unknown |
| c doc sync | adopted: DEV_PLAN P1.9 P134 entry; plan X and Key decision B recorded in this report and the ledger (ADR-061 is used for the ② temporary V4 Pro upgrade per the user ruling of 2026-12-22; no additional ADR row); gate-table zero-change declaration |
| d environment | confirmed: Windows host, no elevated leg by default, probes 0, no VM / proxy; pre-run the existing `-tags c6slot` test surface on this host before ② implementation as environment self-proof |
| e pilot and rounds | confirmed: non-pilot, no deferral; ⑦ locked; degraded arm skipped by default; 〇.5 user legs unfinished — the master only records progress and never executes or rules on them |
| Stop-and-report boundary | any ruling touching the literal text of directive v1.99 / CONTRACTS / schemas / fixtures 157 / `tools/gates/**` stops and reports at once; this plan is neither a gate-table update nor an unlock claim |

## 3 Implementation plan and landing

### 3.1 Evidence apparatus and resolver wiring

- `internal/adapters/agent_runner_replay_store_c6_evidence.go` (`//go:build windows && c6slot`): `init()` fills exactly 1 `{Platform:"windows", Premise:"", RecordClass:RequestCompletion, InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}` evidence entry; the shared `publicationDurabilityProductionEvidence` is empty by default; `resolvePublicationDurability` logic body unchanged; `launch` / `terminal` / `linux` carry no entry ⇒ always `unproven`.
- `internal/adapters/agent_runner_replay_store_c6_enable.go`: the c6slot store starts `publicationDurability=unproven` (initial durability / activation gate / volume premise) and becomes `proven` only after `PrebuildReplaySlots` first succeeds or the reopen check passes; prebuild failure / no call keeps `unproven` and refuses writes (zero write).
- `internal/adapters/agent_runner_replay_store_windows.go`: `replayStoreC6SlotBuild` runtime flag (c6slot init sets true; default build false); default build and Unix behaviour unchanged.
- Mechanically verifiable: `PublicationDurabilityFor("windows","",RecordClassRequestCompletion)==proven` holds in the c6slot build only; the default build fails closed; `TestP134...` dual-variant targeted tests and pin tests pin the wiring; `premise.json` is the single authority for premise P, and the evidence-source comment / constant `p134EvidenceBundlePath` is pinned by traceability tests.

### 3.2 fix1–fix6 remediation and class-level sweep

- fix1 (③ r1 seven Low): rig negative isolation, Go-side verifier pin, c6slot console slot-header check, comment, verifier premise fields, Invoke `-Out` ancestor refusal; the full test run was supplied in stage ④.
- fix2 (⑤ r1 Low) → ⑤ r2 `PRE-REVIEW: PASS`; fix3 (⑥ r1 1 Medium + 2 Low: un-prebuild proven bound to the activation gate) → ⑥ r2 independent scan conclusion `PASS`.
- fix4 (⑦ r1: 1 Critical + 2 High + 3 Medium) and fix5 (⑦ r2: 1 Critical + 2 High + 3 Medium + 1 Low) remediated item by item; after ⑥ r1 the "store-level proven bound to successful PrebuildReplaySlots / slotsActive" activation gate was added (c6slot build only; default Windows / Unix behaviour unchanged).
- fix6 (⑦ r3 class-level sweep): class A delete / replace safety (C1/H1/M4) + class B recompute truth (H2/M3) + class C path determination (M1/M2) + LOW header comment; coordinator follow-up: `Move-P134StagingIntoPlace` bounded retry (non-overwriting preserved), IDE warning cleanup (gopls local tag adds `p134native`, default / c6slot tests compile in both variants with runtime skip, `replayStoreC6SlotBuild` runtime flag merges the initial durability function), dead-code cleanup.

### 3.3 fix7 (plan A′)

- `tools/p134-rig/New-P134Evidence.ps1` deletes the `-Replace` and rollback-rename branch (including the whitelist function and handle rename / delete P/Invoke) → clean `-Out` only, any pre-existing target (empty directory included) refused before staging / parent creation, publish only via non-overwriting `Directory.Move`, single-writer discipline documented; `Test-P134Rig.ps1` adds the static `archive-replace-surface-removed` check and counterexamples.
- M1 default-build fail-closed tests are split by build tag (`windows && !c6slot` / `!windows || !c6slot`) and explicitly assert `unproven` (no `t.Skip` based on the tested result); M2 an independent kernel32 volume probe (explicit SKIP on non-fixed NTFS); L1 the verifier checks raw outputs per the declared list (stdout / stderr / exit, the exit line `rounds=` compared to `roundsPerCell`); L2 integer range tightened to Int32 with a structured failure for wide integers.

### 3.4 fix8 (ADR-061)

- M1: the archive entry checks `$args` / `UnboundArguments` and refuses any switch parameter (before path resolution and filesystem operations) + static 15-token zero-residue scan + fresh-target `-Replace` / unknown-switch counterexamples (exit=1, target not created, source journal hash unchanged, stderr carries the guard message).
- M2: leftover scan becomes `Get-P134RecursiveItems` full-tree recursion (does not follow reparse points) + nested staging detection counterexample; L1: verifier stdout / exit reads are wrapped in try/catch with a structured summary + `FileShare.None` double counterexamples.

## 4 Local validation and mechanical readings

| Item | Reading |
|---|---|
| Format / build / static checks | `gofmt -l internal cmd` empty; `go build ./...` exit 0; `go vet ./...` (default / `-tags c6slot` / `-tags "p134native,c6slot"`) exit 0; `GOOS=linux go vet ./...` (default / `-tags c6slot`) exit 0 (⑨ final readings `05-gates/final/gofmt.txt`, `go-build.txt`, `go-vet-*.txt`; historical `05-gates/fix6/40-gofmt-build-vet.txt`) |
| Targeted tests (dual variant) | default `TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` PASS; c6slot 8 `TestP134...` tests PASS; `p134native,c6slot` 2 tests (`TestP134VerdictVerifierPin` / `TestP134WaitOutcomeClassification`) PASS (`05-gates/final/targeted-default-adapters.txt` / `targeted-c6slot-adapters.txt` / `targeted-native-adapters.txt`) |
| Dual-shell `Test-P134Rig.ps1` | PS5.1 `checks=75 failures=0`, pwsh 7 `checks=75 failures=0` (`05-gates/fix8/10-rig-ps51.txt` / `11-rig-pwsh.txt` / `04-selftest-ps51.txt`; ③ r3 independent rerun `checks=75 failures=0 exit=0`) |
| Fixture first-run history | the first 3 failures in `04-build-fix7/01-rig-ps51.txt` were a fixture misuse of `rounds=` vs `roundsPerCell`, corrected (historical log kept) |
| Matrix `05-evidence-fix8` | 50 rounds: `verdict=proven`, `rounds=50`, `cells=10`, `roundsPerCell=5`, `allowedSetOk=true`, `decisionCellsMechanismOk=true`, `gateOk=true`, negative 20/20, positive 10/10, `corruption=0`, `orphan=0`, `prebuildReopenOk=true`, `slotBytesUnchanged=true`, `stateInspectConsistent=true`, `journalChainOk=true`, `counterexamples=0` (`05-gates/fix8/20-matrix-fix8.txt`) |
| Dual-shell verdict | `21/22` (`05-evidence-fix8`) and `24/25` (archived `05-evidence`) both `GET-P134-VERDICT: PASS` + `verdict=proven` |
| Clean `-Out` archive | explicit rename of old `05-evidence` → `05-evidence-fix7-final`, `New-P134Evidence.ps1` creates a fresh `05-evidence` (309 entries, no `replacedIdentity`); `05-gates/fix8/23-archive-fix8.txt` |
| Three-scope gates | ⑨ final staged set (531 paths): index / tree changed=531, ci changed=4, all `TOTAL_FAIL=0` (`05-gates/final/gate-index.txt` / `gate-tree.txt` / `gate-ci.txt`; fix8 historical `05-gates/fix8/30/31/32`) |
| SELFTEST / contracts | `SELFTEST: PASS 849/849` (`05-gates/final/selftest.txt`); `npm test` 4/4 pass / 0 fail with the fixtureCount=157 assertion (`05-gates/final/contracts-npm-test.txt`) |
| `git diff --cached --check` | non-evidence paths exit 0; whole staged set exit 2, only trailing whitespace in archived raw historical diff / log evidence (69 evidence paths), no code / document path affected; preserved verbatim (`05-gates/final/git-diff-cached-check.txt` / `git-diff-cached-check-non-evidence.txt`; historical fix6 reading `05-gates/fix6/103-git-diff-cached-check.txt`) |
| Full Go tests | default `go test -count=1 -timeout 30m ./...` exit 0 (adapters 320.564s, console 37.298s, all packages ok; `05-gates/final/go-test-default.txt`); c6slot first run exit 1 only the `internal/gates` known DR-6 flake (not changed by this slice; `go-test-c6slot.txt`), isolated rerun 3/3 PASS (`gates-flake-rerun-1..3.txt`), c6slot full rerun exit 0 (adapters 291.876s, console 35.736s, internal/gates 8.542s; `go-test-c6slot-rerun.txt`) |
| Formal machine state / user legs | formal admission state file not installed; BYOK secret leg and elevated ACL / admission proof leg unfinished; ② production remains false |

## 5 Gate-table zero-change proof

| File | SHA256 | Bytes | LF count |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | 76 |

Five mechanical evidences: ① this slice `artifacts` list excludes both paths; ② `git diff` and `git diff --cached` output for both paths are empty; ③ `git diff --name-only` and `git diff --numstat` exclude both paths; ④ SHA256 / bytes / LF identity with this table (recomputed against the fixed baseline); ⑤ both paths are in the §10 zero-touch list and re-read at ⑨.

Directive-text zero-change declaration: `docs/DELIVERY_DIRECTIVE{,_EN}.md` received record-state additions only (1 record each for OB-165 / OB-166 + 1 each for the same-class quota-exception charge-account P134 r4 / r5, +4 lines per file); rule text and version number stay at v1.99.

## 6 Review chain record

| Stage | Role | Carrier / model | Quota | Result |
|---|---|---|---|---|
| ① architecture plan | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: DONE` (implementation plan + stop point 1 five candidates) |
| Stop point 1 ruling | User | — | — | ruled (2026-12-21, plan X + key decision B; §2) |
| ② implementation | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` (fix8 temporarily `DeepSeek V4 Pro (deepseek)`, ADR-061) | mandatory | r1 + fix1–fix8 (fix7 landed by the coordinator under plan A′) |
| ③ fact check r1 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | mandatory ≥1 | 7 Low (F-1..F-7); disposed by fix1 |
| ③ re-verify r2 (fix7) | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | mandatory ≥1 | `TEST: DONE` (r4 six items all CLOSED; 3 LOW non-blocking) |
| ③ re-verify r3 (fix8) | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | mandatory ≥1 | `TEST: DONE` (conclusion `PASS WITH FINDINGS`; 0 C/H/M, 4 LOW non-blocking; independent rig rerun 75/75) |
| ⑤ pre-review r1 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH FIXES` (3 Low + 4 Info; disposed by fix2) |
| ⑤ pre-review r2 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS` (3 Low closed, no regression) |
| ⑤ precheck r3 (fix7) | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS` (C1/H1 removal complete; HIGH none) |
| ⑤ precheck r4 (fix8) | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH NOTES` (M1/M2/L1 all CLOSED; 0 C/H/M, 1 LOW non-blocking) |
| ⑥ independent scan r1 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | independent scan conclusion `FINDINGS` (1 Medium + 2 Low; disposed by fix3) |
| ⑥ independent scan r2 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 (2/3 used) | independent scan conclusion `PASS` (Medium / Low closed) |
| Blind review r1 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` regular tier | 1 (+1 separately) | `BLIND REVIEW: PASS WITH FIXES` (1 Low: gate snapshot changed=23 vs 26 timing drift → rerun on final staged set) |
| ⑦ final review r1 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `FINAL REVIEW: FINDINGS` (1 Critical + 2 High + 3 Medium; remediated by fix4) |
| ⑦ re-review r2 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `FINAL REVIEW: FINDINGS` (1 Critical + 2 High + 3 Medium + 1 Low; remediated by fix5) |
| ⑦ re-review r3 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 (exhausted) | `FINAL REVIEW: FINDINGS` (1 Critical + 2 High + 4 Medium + 1 Low; quota exhausted, stopped and reported; fix6 class-level sweep) |
| ⑦ re-review r4 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | user ruling +1 (OB-165, new-window case 3) | `FINAL REVIEW: FINDINGS` (r3 C1/H1 NOT CLOSED counted as 2 High + 2 Medium + 2 Low; r3 H2/M1–M4/LOW CLOSED; remediated by fix7) |
| ⑦ re-review r5 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | user ruling +1 (OB-166, new-window case 4, last) | `FINAL REVIEW: FINDINGS` (r4 C1/H1/M1/M2/L1/L2 all CLOSED; 2 Medium + 1 Low new; closed by fix8) |
| ⑦ cross-review Neon | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1 (not dispatched) | not dispatched (recorded truthfully; the optional cross-review was not invoked in this slice) |
| GLM batch assist batch1 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×1 | `GLM BATCH1: DONE` (fix6 diff + residual list; 0 C/H/M; 3 residual Low non-blocking) |
| ⑧ documentation | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | dispatched | `DOCS: DONE` (report pair + evidence pack + ledger + DEV_PLAN; see `04-reviews/09-documenter-input-final.md` and the dispatch receipt) |

- r4 conclusion: r3 C1/H1 NOT CLOSED counted as 2 HIGH + 2 MEDIUM (M1/M2) + 2 LOW (L1/L2); r3 H2/M1–M4/LOW CLOSED.
- r5 conclusion after fix7: r4 C1/H1/M1/M2/L1/L2 all CLOSED; 2 MEDIUM new (M1 argument counterexample / static symbols; M2 non-recursive leftover scan) + 1 LOW (raw output read not caught).
- re-check after fix8: ③ `PASS WITH FINDINGS` (0 C/H/M, 4 LOW non-blocking); ⑤ `PRE-REVIEW: PASS WITH NOTES` (0 C/H/M, 1 LOW non-blocking); no ⑦ re-read (user ruling).
- r1 / r2 / r3 history: all `FINAL REVIEW: FINDINGS` (r1 1C + 2H + 3M; r2 1C + 2H + 3M + 1L; r3 1C + 2H + 4M + 1L; counts from the contemporaneous input packages); remediated and closed by fix4 / fix5 / fix6.
- the ⑥ Section A–E body was not saved under the slice tmp directory (`06-input-r1.md`, `06-input-r2.md` and the dispatch receipts remain), so this report neither transcribes nor rewrites it; the conclusion lines and finding dispositions are in the table above and `04-reviews/findings-index.md`.
- ⑥ skipped: ⑤ / ⑥ / ⑦ Section A–E transcripts were not saved under the slice tmp directory (`06-input-r1.md`, `06-input-r2.md` and dispatch receipts remain), so verbatim transcription is impossible; waived per §7.2.1 with a non-empty reason, no rewrite.

## 7 Residuals, uncovered items and boundaries

| Id | Severity | Location / item | Fact | Disposition |
|---|---|---|---|---|
| R-1 | Low ×3 (GLM batch1) | `tools/p134-rig/` | backup cleanup not transactional; wide integer `[int]` cast diagnostic not structured; out-of-scope notes (marker file name constraint, UNC canonical, unreachable catch) | recorded (non-blocking; see `04-reviews/08-glm-batch1-findings.md`) |
| R-2 | Medium ×2 + Low ×1 (r5, closed) | `tools/p134-rig/` | r5 findings M1 argument counterexample / static symbols, M2 non-recursive leftover scan, L1 raw output read not caught | Closed (fix8, ADR-061; ③⑤ re-check, no ⑦ re-read; no pass claim) |
| R-3 | Low ×4 (③ r3, non-blocking) | `tools/p134-rig/` | guard log 12 lacks exit / created fields; new counterexamples run on the primary shell only; no extra positional argument counterexample; static token scan is case-sensitive | recorded (non-blocking; see `04-reviews/03-verify-r3-findings.md`) |
| R-4 | Low ×1 (⑤ r4, non-blocking) | `tools/p134-rig/Test-P134Rig.ps1` | `Get-P134RecursiveItems` uses `Get-ChildItem -ErrorAction SilentlyContinue`, so an unreadable subtree is silently excluded from the self-test scan | recorded (non-blocking; see `04-reviews/05-pre-review-r4-findings.md`) |
| R-5 | Known limit | `go test -race` | no gcc on this host, so the race test did not run; the path is covered by a concurrency regression test and in-lock re-check | recorded (never passed off as passing) |
| R-6 | Known limit | Native Go tests | changed tags `p134native && windows && c6slot` do not enter the default CI; the linux-leg vet covers the compile surface | recorded (A7 precedent) |
| R-7 | UNCOVERED | 〇.5 user execution legs | BYOK secret leg, elevated ACL / admission proof leg and `Set-P133AdmissionState -Set` unfinished; formal admission state not installed | recorded (② production remains false; no unlock claim) |
| R-8 | Premise boundary | Evidence conclusion | holds only under premise P (process-level kill, not power loss, single-host Windows 24H2 / local NTFS volume); never extrapolated to `launch` / `terminal` / other platforms / filesystems / shared volumes / elevated state / long-term guarantees | recorded (no cross-platform or long-term durability claim) |
| R-9 | Charged obligation | §7.5 revision-slice candidate | OB-165 / OB-166: new-window cases 3 / 4 ⇒ the §7.5 revision-slice candidate obligation stays charged | recorded (before A3 or with a governance slice; this slice does not change the §7.5 literal text; not a precedent) |

- Explicitly not claimed: a ⑦ pass, ⑦ cleared, ⑥ cleared, S-G1/S-G8 unlock, ② production true, or the user legs covered.

## 8 Accounting and ledger

| Item | Reading |
|---|---|
| Probes | **0** (no real model / network call; the kill matrix runs locally per the A7 precedent) |
| Review quota (actual) | ①⑤ `DeepSeek V4 Pro` 1+1 · ② Flash mandatory (fix8 temporarily V4 Pro, ADR-061) · ③ Flash r1–r3 · ⑤ V4 Pro r1–r4 · ⑥ MAI 2 reads · blind Codex regular 1 (+1 separately) · ⑦ Sol Max r1–r3 (exhausted) + r4 (OB-165) + r5 (OB-166, last) · Neon not dispatched · ⑧ Flash dispatched · GLM batch1 ×1 |
| Cost audit | per the OB-161 accompanying item, six-field dispatch receipts are written for every dispatch under `06-dispatch-receipts/` (`{role, model, stage, startedAt, reason, retryOf}`) |
| ③ | dispatched (G7-g fact check; r1–r3) |
| ② | dispatched (production code / apparatus mandatory; r1 + fix1–fix8) |
| R / D | **R = 0, D = 3** (D-1 = v114 unstaged modification, restored, blob `57e32e38cd093020e6ae1f6799feaa2f226749dc`; D-2 = %TEMP% diagnostic leftovers 4 items, evidenced and cleaned; D-3 = ⑧c cleanup omission `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/freedom-list.md` 1 item, deleted; no out-of-bounds change, no frozen-file rewrite) |
| Quota disclosure | includes the 2026-12-22 temporary upgrade of ② to `DeepSeek V4 Pro (deepseek)` (ADR-061) for fix8 only; an upgrade not a downgrade, not charged to the Copilot budget, not a precedent; after fix8 the ② whitelist caliber resumes |
| Environment | Windows host, non-elevated, no VM, no proxy, no elevated-leg execution, no formal admission state |
| Pilot / deferral | non-pilot, no deferral (ADR-051 dual-track ①; registration slot unchanged) |
| Commit authorization | stop at ⑩ requesting the "2 commit + 2 push" authorization (origin SSH only, never gitee; not executed by this slice) |

## 9 Mechanical readings and gates

| Item | Reading |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849` (`05-gates/final/selftest.txt`; consistent with step 0 and fix8 `05-gates/fix8/33-selftest.txt`) |
| Three scopes | ⑨ final staged set (531 paths): tree changed=531 / index changed=531 / ci changed=4, all `TOTAL_FAIL=0` (`05-gates/final/gate-index.txt` / `gate-tree.txt` / `gate-ci.txt`; fix8 historical `05-gates/fix8/30/31/32`) |
| Full tests | default `go test -count=1 -timeout 30m ./...` exit 0 (adapters 320.564s, console 37.298s, all packages ok; `05-gates/final/go-test-default.txt`); c6slot first run only the `internal/gates` DR-6 known flake (`go-test-c6slot.txt`), isolated rerun 3/3 PASS (`gates-flake-rerun-1..3.txt`), c6slot full rerun exit 0 (adapters 291.876s, console 35.736s, internal/gates 8.542s; `go-test-c6slot-rerun.txt`) |
| G3(a) bilingual symmetry | report pair, ledger pair and DEV_PLAN pair have symmetric added / deleted line counts (`05-gates/final/gate-*.txt` final re-read); this report is line-mirrored (line count / `**` / pipes / backticks equal) |
| G4b | `unknown=[]` (rewording avoided new characters, the whitelist was not widened; `05-gates/final/gate-*.txt` re-read) |
| G7-a/b/c/d/e/f/g | ⑨ re-runs on the final staged change set (artifacts fence 531 paths, ③ `prfrail-tester` dispatch row, ⑥ skip declaration all PASS; `05-gates/final/gate-index.txt`) |
| G8-a / G8-b | evidence pack `MANIFEST.md` and `SHA256SUMS.txt` generated in the same round (491 items / 489 payload), self-consistency recomputation passed after ⑨ rebuild (`05-gates/final/gate-*.txt`) |
| Local validation | ⑨ wrote `05-gates/final/local-validation.txt` (present) |
| ⑧a self-check result | after ⑨ rebuild the evidence pack has 491 items (489 payload + `MANIFEST.md` + `SHA256SUMS.txt`, including 25 files under `05-gates/final/`); payload 1,705,813 B; no `.log` / `.tmp` / `.bak` paths; encoding scan 0 violations |

## 10 Zero-touch boundary declaration

- **Zero gate table**: `docs/validation/s1-exit{,_EN}.md` zero change; no gate unlock claim.
- **Zero directive rule-text change**: `docs/DELIVERY_DIRECTIVE{,_EN}.md` record-state additions only (OB-165 / OB-166 + charge-account lines, +4 lines per file; v1.99 rule text and version untouched).
- **Zero contracts**: `docs/CONTRACTS{,_EN}.md` zero change.
- **Zero schema**: `schemas/` and contract fixtures (157) zero change; `tools/gates/**` criterion body zero change.
- **Zero probes / zero VM / zero proxy**; no elevated-leg execution; formal admission state file absent; v114 unchanged (restored).
- **Frozen items zero change**: `docs/t027/CHECKLIST_v114{,_EN}.md` and earlier snapshots, P124–P133 report pairs and evidence packs.
- **sessbridge repo zero change** (the other root of the multi-root workspace); this slice tmp closed set = `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/` (⑧c cleans by closed set).

## 11 ⑧a self-check and exception registration

1. **Cost-table mechanical audit**: six-field dispatch receipts are written for every dispatch under `06-dispatch-receipts/` (26 items, including r4 / r5, fix8, ③ r3, ⑤ r4).
2. **Disposed `file:line`**: ADR-061 was written by the coordinator under the user ruling of 2026-12-22 (② temporarily raised to V4 Pro for fix8; not a precedent; ADR max 60→61), with no ADR-062 added; OB-165 / OB-166 conclusion lines are backfilled in `docs/DELIVERY_DIRECTIVE{,_EN}.md` (record state).
3. **Old-phrasing grep**: ⑨ generated `05-gates/final/old-phrasing-grep.txt` (0 hits across the final report pair and the P134 completion record).
4. **Every Info / Low lands in the report**: `04-reviews/findings-index.md` (generated by ⑧a) and `04-reviews/review-chain-index.md`.
5. **No-precedent check**: this slice cites decision records only as a factual baseline (ADR-044 / 045 / 049 / 051 / 052 / 053 / 054 / 055 / 057 / 058 / 059 / 060 / 061); the r4 / r5 quota exceptions are registered with the §1.7.4 five elements + §7.8.5 five fields (OB-165 / OB-166), all marked "not a precedent".
6. **r4 / r5 quota exceptions and ADR-061**: r4 = new-window case 3 after the v1.98 reset (reaches the §1.7.4 ⑤ threshold ⇒ triggers the §7.5 revision-slice obligation); r5 = new-window case 4 (last; obligation stays charged); ADR-061 = temporary ② upgrade to `DeepSeek V4 Pro` (an upgrade not a downgrade, not charged to the Copilot budget, not a precedent, fix8 three items only).

## 12 Anomalies and fallback record

| Id | Item | Fact | Disposition / evidence | D / R count |
|---|---|---|---|---|
| — | ③ / ⑤ / ⑥ / blind / ⑦ rounds | r1–r5 findings were fixed or registered per `findings-index.md`; r4 six items closed by fix7; r5 three items closed by fix8 | inputs and conclusions archived under `04-reviews/`; no further round (no ⑦ re-read after fix8) | 0 |
| — | First full-test timeout observation | the first fix6 default full run hit the adapters package default 10m timeout under concurrent rig load; an isolated 30m-timeout rerun passed (`05-gates/fix6/100-failed-default-full-contended-timeout.txt`, `107-readings-summary.md`) | observation (same type as P133); no code / test change | 0 |
| — | Archive `-Replace` transient access denied | the workspace watcher caused a transient access denied when moving the staging directory | fix6 added a publish retry helper; fix7 removed the `-Replace` surface (single-writer discipline) | 0 |
| — | IDE warning cleanup | gopls local tag, default / c6slot dual test variants, runtime flag merge, dead-code cleanup | see §3.2; default / c6slot behaviour unchanged, dual-variant tests and rig reruns passed | 0 |
| — | r5 → fix8 closure caliber | r5 reported 2 Medium + 1 Low; the user ruled plan C′+ (no extra ⑦, ② temporarily raised to V4 Pro) | fix8 closed three items; ③ `PASS WITH FINDINGS`, ⑤ `PRE-REVIEW: PASS WITH NOTES`; no ⑦ re-read | 0 |
| — | c6slot first full-test DR-6 known flake | `internal/gates` `TestGuardExecutorCleansDescendantsAfterParentExit` red in the first full c6slot run (`descendant identity was not observed`); this is the registered DR-6 flake (first seen 2026-09-22, not changed by this slice) | isolated rerun 3/3 PASS; c6slot full rerun exit 0 (`05-gates/final/go-test-c6slot.txt` / `gates-flake-rerun-1..3.txt` / `go-test-c6slot-rerun.txt`) | 0 (observation, not charged to D / R) |
| — | User ruling transcripts | 2026-12-21 stop point 1 ruling; 2026-12-21 stop-state ruling (D-1, r4, fix6 class sweep); 2026-12-22 plan A′ (r5, fix7); 2026-12-22 plan C′+ (fix8, ADR-061) | transcripts and registrations in `08-ruling/02-stop-ruling-notes.md`, the ledger P134 section (`docs/t027/REMAINING_SLICES{,_EN}.md`) and `docs/DELIVERY_DIRECTIVE{,_EN}.md` (OB-165 / OB-166) | 0 |
| D-1 | v114 unstaged modification | frozen snapshot `docs/t027/CHECKLIST_v114.md` had unstaged changes while the coordinator receipt disagreed with fact (same type as P132 v112) | `git restore` to HEAD = `7d626bf`; blob `57e32e38cd093020e6ae1f6799feaa2f226749dc`; 5 evidence items under `08-ruling/` | **D = 1** |
| D-2 | %TEMP% diagnostic leftovers | diagnostic probes archived into system `%TEMP%` (4 items) | evidenced and cleaned; before / after lists in `05-gates/fix6/108` / `109` (same type as the P101 self-heal class) | **D = 2** (part of this slice D = 3; D-3 in the R / D summary) |

## 13 Commit and CI (directive §11.2 backfill slot)

- this slice pushed to origin only (SSH, never gitee); no action was taken on gitee by this slice.
- Backfill (2026-12-22): main commit `d24621b915f45de21553efccdc9226d91a19d399` (`docs: P134 S2-DURABILITY-EVIDENCE-PRODUCTION evidence and resolver wiring`) pushed to origin (SSH, never gitee); CI run `50948091074` both legs `completed success` (Go ubuntu-latest / Go windows-latest); Ubuntu Test package-level `ok internal/adapters 15.806s`, `ok internal/console 6.871s`, Race `ok internal/adapters 104.615s`, `ok internal/console 25.336s`, Gates `SELFTEST: PASS 849/849`, `TOTAL_FAIL=0`; Windows Test package-level `ok internal/adapters 156.697s`, `ok internal/console 79.126s`, Gates `SELFTEST: PASS 849/849`, `TOTAL_FAIL=0`; this §11.2 docs-only backfill commit changes only the report pair §13 and its CI is observed only with no further commit.
- R / D summary: `R = 0`, `D = 3` (D-1 = v114, D-2 = %TEMP%, D-3 = ⑧c cleanup omission `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/freedom-list.md` 1 item deleted; §12 D-1 / D-2 rows unchanged).

## 14 Change list (artifacts)

This slice change set (finally 531 staged paths; ⑧a adds the report pair, evidence pack, ledger P134 section and DEV_PLAN P1.9 entry, ⑨ adds final logs under `05-gates/final/`; `git diff --cached --name-only` is final):

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-briefing.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/step0-baseline.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-preimpl/c6slot-pretest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-get-verdict.ps5.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-get-verdict.pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-go-vet-c6slot-windows.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-gofmt.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-rerun-get-verdict.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-rerun-matrix.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-c6slot-adapters-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-c6slot-console-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-default-adapters-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-default-console-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-rig.ps5.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-rig.pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r2-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r2-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r3-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r3-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-input-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-input-r2.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r3-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r3-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r4-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r4-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-r1.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-r2.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/06-input-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/06-input-r2.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/06-r2.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-blind-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r2.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r3.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r4.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r5.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r2.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r3-review-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r3.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4-review-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r5-review-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r5.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r5.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-fix8.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-fix8.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-glm-batch1-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-glm-batch1-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/09-documenter-input-final.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/findings-index.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/review-chain-index.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/journal.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/cut.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/plan.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/reconcile.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/verdict.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/premise.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/root/completions/completion.p134-r001.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/root/requests/request.p134-r001.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/root/completions/completion.p134-r002.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/root/requests/request.p134-r002.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/root/completions/completion.p134-r003.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/root/requests/request.p134-r003.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/root/completions/completion.p134-r004.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/root/requests/request.p134-r004.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/root/completions/completion.p134-r005.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/root/requests/request.p134-r005.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/root/completions/completion.p134-r006.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/root/requests/request.p134-r006.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/root/completions/completion.p134-r007.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/root/requests/request.p134-r007.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/root/completions/completion.p134-r008.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/root/requests/request.p134-r008.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/root/completions/completion.p134-r009.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/root/requests/request.p134-r009.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/root/completions/completion.p134-r010.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/root/requests/request.p134-r010.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/root/completions/completion.p134-r011.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/root/requests/request.p134-r011.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/root/completions/completion.p134-r012.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/root/requests/request.p134-r012.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/root/completions/completion.p134-r013.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/root/requests/request.p134-r013.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/root/completions/completion.p134-r014.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/root/requests/request.p134-r014.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/root/completions/completion.p134-r015.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/root/requests/request.p134-r015.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/root/completions/completion.p134-r016.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/root/requests/request.p134-r016.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/root/completions/completion.p134-r017.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/root/requests/request.p134-r017.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/root/completions/completion.p134-r018.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/root/requests/request.p134-r018.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/root/completions/completion.p134-r019.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/root/requests/request.p134-r019.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/root/completions/completion.p134-r020.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/root/requests/request.p134-r020.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/root/completions/completion.p134-r021.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/root/requests/request.p134-r021.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/root/completions/completion.p134-r022.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/root/requests/request.p134-r022.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/root/completions/completion.p134-r023.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/root/requests/request.p134-r023.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/root/completions/completion.p134-r024.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/root/requests/request.p134-r024.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/root/completions/completion.p134-r025.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/root/requests/request.p134-r025.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/root/completions/completion.p134-r026.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/root/requests/request.p134-r026.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/root/completions/completion.p134-r027.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/root/requests/request.p134-r027.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/root/completions/completion.p134-r028.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/root/requests/request.p134-r028.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/root/completions/completion.p134-r029.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/root/requests/request.p134-r029.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/root/completions/completion.p134-r030.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/root/requests/request.p134-r030.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/root/completions/completion.p134-r031.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/root/requests/request.p134-r031.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/root/completions/completion.p134-r032.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/root/requests/request.p134-r032.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/root/completions/completion.p134-r033.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/root/requests/request.p134-r033.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/root/completions/completion.p134-r034.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/root/requests/request.p134-r034.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/root/completions/completion.p134-r035.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/root/requests/request.p134-r035.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/root/completions/completion.p134-r036.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/root/requests/request.p134-r036.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/root/completions/completion.p134-r037.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/root/requests/request.p134-r037.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/root/completions/completion.p134-r038.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/root/requests/request.p134-r038.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/root/completions/completion.p134-r039.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/root/requests/request.p134-r039.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/root/completions/completion.p134-r040.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/root/requests/request.p134-r040.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/root/completions/completion.p134-r041.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/root/requests/request.p134-r041.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/root/completions/completion.p134-r042.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/root/requests/request.p134-r042.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/root/completions/completion.p134-r043.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/root/requests/request.p134-r043.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/root/completions/completion.p134-r044.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/root/requests/request.p134-r044.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/root/completions/completion.p134-r045.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/root/requests/request.p134-r045.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/root/completions/completion.p134-r046.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/root/requests/request.p134-r046.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/root/completions/completion.p134-r047.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/root/requests/request.p134-r047.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/root/completions/completion.p134-r048.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/root/requests/request.p134-r048.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/root/completions/completion.p134-r049.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/root/requests/request.p134-r049.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/root/completions/completion.p134-r050.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/root/requests/request.p134-r050.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/verifier/invoke-matrix.exit.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/verifier/invoke-matrix.stderr.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/verifier/invoke-matrix.stdout.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gates-flake-rerun-1.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gates-flake-rerun-2.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gates-flake-rerun-3.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/git-diff-cached-check-non-evidence.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/git-diff-cached-check.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-build.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-test-c6slot-rerun.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-test-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-test-default.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-default.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-linux-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-linux-default.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-p134native-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gofmt.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/local-validation.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/old-phrasing-grep.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/targeted-c6slot-adapters.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/targeted-default-adapters.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/targeted-native-adapters.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/100-console-default-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/100-failed-default-full-contended-timeout.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/100-test-default-adapters-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/101-console-c6slot-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/101-test-c6slot-adapters-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/102-contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/103-git-diff-cached-check.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/104-pin-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/107-readings-summary.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/108-system-temp-leftovers-before-cleanup.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/109-system-temp-leftovers-after-cleanup.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/40-gofmt-build-vet.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/41-tagged-vet-and-pin.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/80-matrix-rerun-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/81-verdict-fix6b-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/82-verdict-fix6b-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/98-rig-final-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/99-rig-final-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/01-rig-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/02-rig-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/03-rig-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/10-matrix-fix7.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/11-verdict-fix7-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/12-verdict-fix7-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/13-archive-fix7.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/14-verdict-archive-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/15-verdict-archive-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/20-gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/21-gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/22-gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/23-selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/24-contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/01-parse-bom-lf.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/02-tokens.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/03-guard-quick.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/04-selftest-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/10-rig-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/11-rig-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/12-guard-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/20-matrix-fix8.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/21-verdict-fix8-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/22-verdict-fix8-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/23-archive-fix8.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/24-verdict-archive-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/25-verdict-archive-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/30-gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/31-gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/32-gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/33-selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/34-contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/09-r4-final-gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/10-selftest-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/11-r4-final-gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/12-r4-final-gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-build.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-test-all.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-vet-linux-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-vet-linux.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-vet.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/gofmt.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/npm-contracts.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix8.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/03-verify-r3.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r3.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r4.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r1-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r2-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r3-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r4-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r5-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/08-documenter.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/08-glm-batch1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/00-v114-status-before-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/00-v114-violation-before-restore.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-blob-after-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-diff-after-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-status-after-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/02-stop-ruling-notes.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/MANIFEST.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/SHA256SUMS.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/freedom-list.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/input-list.md	repo
docs/validation/p134-s2-durability-evidence-production.md	repo
docs/validation/p134-s2-durability-evidence-production_EN.md	repo
internal/adapters/agent_runner_native_p134_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_default_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_windows_test.go	repo
internal/adapters/agent_runner_replay_root_test.go	repo
internal/adapters/agent_runner_replay_store.go	repo
internal/adapters/agent_runner_replay_store_a7_test.go	repo
internal/adapters/agent_runner_replay_store_c6_enable.go	repo
internal/adapters/agent_runner_replay_store_c6_evidence.go	repo
internal/adapters/agent_runner_replay_store_c6_noop_test.go	repo
internal/adapters/agent_runner_replay_store_c6_windows_test.go	repo
internal/adapters/agent_runner_replay_store_test.go	repo
internal/adapters/agent_runner_replay_store_unix.go	repo
internal/adapters/agent_runner_replay_store_windows.go	repo
internal/adapters/p134_volume_premise_other.go	repo
internal/adapters/p134_volume_premise_windows.go	repo
internal/adapters/p134_volume_premise_windows_test.go	repo
internal/console/agent_runner_admission_state_windows_test.go	repo
internal/console/agent_runner_identity_selection.go	repo
internal/console/agent_runner_identity_selection_root_c6slot_windows_test.go	repo
internal/console/agent_runner_identity_selection_root_default_windows_test.go	repo
internal/console/agent_runner_identity_selection_test.go	repo
internal/console/agent_runner_p134_durability_common_test.go	repo
internal/console/agent_runner_p134_durability_default_test.go	repo
internal/console/runtime_agent.go	repo
internal/console/runtime_agent_e2e_test.go	repo
tools/p134-rig/Get-P134Verdict.ps1	repo
tools/p134-rig/Invoke-P134Matrix.ps1	repo
tools/p134-rig/New-P134Evidence.ps1	repo
tools/p134-rig/Test-P134Rig.ps1	repo
```

## 15 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① implementation proposal r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `DESIGN: DONE` | see `06-dispatch-receipts/01-proposal-r1.json` |
| ② implementation r1 + fix1–fix8 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` (fix8 temporarily `DeepSeek V4 Pro (deepseek)`, ADR-061) | `IMPLEMENT: DONE` | see `06-dispatch-receipts/02-implement-*.json` |
| ③ fact check r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` (7 Low) | see `06-dispatch-receipts/03-verify-r1.json` |
| ③ re-verify r2 (fix7) | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | see `06-dispatch-receipts/03-verify-r2.json` |
| ③ re-verify r3 (fix8) | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` (`PASS WITH FINDINGS`) | see `06-dispatch-receipts/03-verify-r3.json` |
| ⑤ pre-review r1–r4 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` / `PRE-REVIEW: PASS` / `PRE-REVIEW: PASS` / `PRE-REVIEW: PASS WITH NOTES` | see `06-dispatch-receipts/05-pre-review-r1..r4.json` |
| ⑥ independent scan r1–r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | conclusion `FINDINGS` / conclusion `PASS` | see `06-dispatch-receipts/06-independent-scan-r1/r2.json` |
| blind review r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: PASS WITH FIXES` | see `06-dispatch-receipts/07-blind-review.json` |
| ⑦ final / re-review r1–r5 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS` (r1–r5 all FINDINGS; r4 / r5 are quota exceptions) | see `06-dispatch-receipts/07-final-review-r1..r5-sol.json` |
| ⑦ cross-review Neon | — | `Gemini 4 Neon (copilot)` Extra High | not dispatched | no receipt (recorded truthfully) |
| GLM batch assist batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM BATCH1: DONE` | see `06-dispatch-receipts/08-glm-batch1.json` |
| ⑧ documentation ⑧a | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: DONE` | see `06-dispatch-receipts/08-documenter.json` |
