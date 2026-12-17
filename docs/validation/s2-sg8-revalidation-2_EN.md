# P124 report: `S2-SG8-REVALIDATION-2` (S-G8 revalidation again · predicate false · three unlock-path gaps · stopping at ⑩ without committing)

- Slice: `S2-SG8-REVALIDATION-2` (P124; S-G1/S-G8 unlock path step 7) · class [SLICE] · revalidation + conditional implementation (stop 1 ruling a1+a4, zero production implementation) · size M · medium-high risk
- Date: 2026-12-15 · orchestrator = `DeepSeek V4.1 Flash (deepseek)` Max, one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `da971f2` · directive v1.96 not bumped
- Role chain (by authorization): ①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ③⑧ `prfrail-tester` / `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · blind `independent-reviewer` + `GPT-5.3-Codex (copilot)` standard tier 1 (no list attached) · ⑦ main `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max deep tier 1+3 · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 (same round) · GLM batch helper `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · probes 20 quota
- Boundary: no claim of S-G8 unlock; no change to contracts, directive rule semantics, schema or gate table (§12.4 ledger registration (r5 charge account + OB-159 stop decision) is a non-version-bump registration, not a rule-semantics change); no commit / push; conclusion handed to the pre-S2 reassessment

## 1 Conclusion summary

- Stop 1 ruling: adopt a1 + a4 (current-state revalidation + test/experiment-face evidence strengthening; zero production implementation, zero contract, zero gate table); a2/a3 not implemented in this slice; the three Medium+ risks R-1/R-2/R-3 are truthfully recorded under the current-state revalidation caliber.
- Predicate `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false** (P1, P2, P3 all do not hold: P1 has only the assembly pass-through half in the codebase, observation is not switched and production has no selection surface).
- P2 structural attribution: the identity-aware guard precheck half is empirically tested by the existing restricted-token tests (0 rights + nil; granting a single `Everyone (OI)(CI)W` ACE on the policy directory already yields REFUSED—not per-right enumeration and not extrapolatable to the dedicated ACL provisioning surface), but "Step 6b passes + real dispatch" is structurally unreachable on both platforms—production has no identity selection surface, Step 6b observation stays current-only and `CONTRACTS.md:231` stipulates that a later sub-slice must define the protocol first, the Windows `RecordRequest` durability gate is unproven, and Linux refuses any non-current identity.
- P3: ① host-auth `ai check` passed (probe 1/20, 19 left); ② R-1 not executable; ③–⑦ structurally not executable (fail-closed attribution, never written as a pass).
- All four counterexamples: ① conservation (non-elevated restricted face PASS; elevated dedicated face awaits user execution and return); ② identity regression (non-elevated 30 PASS / 2 elevation-only SKIP; P123 7/7 PASS; never falls back); ③ S1 same-identity control (per-instance determinism + constant refusal cause; cross-instance byte-identical digest is structurally impossible, FileID root cause); ④ platform equivalence (all Windows local-host faces, no cross-host equivalence claim).
- Three remaining unlock-path gaps: **production selection surface / Step 6b identity-aware observation wiring / Windows RecordRequest durability upgrade**; R-2/R-3 are inputs for the subsequent protocol-first sub-slice.
- Review-chain terminal state (user 2026-12-15 rulings A/B): ⑦ main r5 `RE-REVIEW: FINDINGS` original text preserved; Neon cross `CROSS-REVIEW: FINDINGS` (3 Medium + 4 Low) → fixed per user 2026-12-15 ruling, no extra read, independence lowered (never a precedent), covered by mechanical verification + independent advisor review + ⑨ gates; this slice adds no further main/cross read; ⑧a completed (report pair + evidence pack + GLM batch 3 advisor receipt fixes), ⑨ three scopes `TOTAL_FAIL=0`, ⑧b written back, ⑧c stopped per the retention rule (elevated leg not executed/rollback unconfirmed, tmp and isolated recovery paths retained), ⑩ authorization granted in the same turn (main commit 017d862 pushed to origin; backfill see §23); elevated dedicated legs remain UNCOVERED (pending user execution and return).
- S-G8 stays blocked; no unlock claimed; conclusion handed to the pre-S2 reassessment.
- Metering: R = 0, D = 0; probes 1/20 (1 paid, 19 left); no VM, no proxy; after authorization only origin push (SSH), never gitee.

## 2 Stop-1 ruling transcription (user, 2026-12-15)

| Candidate | Ruling content |
|---|---|
| a P2/P3 execution path | adopt a1 + a4 (current-state revalidation + test/experiment-face evidence strengthening; zero production implementation, zero contract, zero gate table); a2/a3 not implemented; R-1/R-2/R-3 truthfully recorded under the current-state revalidation caliber; the report must list the three unlock-path gaps + a protocol-first sub-slice project proposal; hand to the pre-S2 reassessment, do not self-judge |
| b seven-item caliber + four counterexamples | adopt in full per plan §3/§4; ③–⑦ written as structural attribution (fail-closed), never disguised as a pass; all four counterexamples; counterexample ③ uses "per-instance determinism + constant refusal cause" and explicitly marks cross-instance byte-identical digest as structurally impossible (ce3-03 root cause, candidate topic ③ carried over) |
| c probe budget | ① `ai check` = 1; retry buffer 1 only for network jitter and only after registration; BYOK 0 (credentials not supplied); ③–⑦/ four counterexamples 0; the remaining 19 are not used on our own; over 20 stops and reports for an extension |
| d environment and elevated leg | Windows local host, no VM/proxy; elevated-leg command package ready (four s2-acl scripts + `TestP116AclRehearsalWindows` + both A1 legs + guard-a1), user runs once and returns; paired apply/revert, zero residue |
| e pilot and models | ADR-051 dual track ① ⇒ non-pilot, no deferral; models and rounds confirmed only, no tier upgrade, no extra round |
| Execution discipline | ② dispatched only when implementation/test code changes really occur (this ruling has zero production implementation; ② not dispatched in this slice); ③ mandatory (G7-g); ④⑤⑥⑦ (Sol Max 1+3 + Neon cross 1 same round + blind 1) ⑧a⑨⑧b⑧c as kicked off; ⑩ reports "2 commit + 2 push" authorization (main commit + §11.2 backfill), origin SSH only, never gitee |

## 3 Per-factor predicate conclusions

| Factor | Conclusion | Evidence anchor |
|---|---|---|
| P1 assembly path really used | **does not hold**: the assembly identity pass-through half is in the codebase (`AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `ProcessSpec.Identity`, deep-copied at every hop; zero-value current regression and the 7 P123 tests all green); but P114 P1 also requires "observation switched to the managed identity and the assembly path really used"—Step 6b observation stays current-only and production has no selection surface (`cli.go:721` sets no `Identity`) ⇒ P1 does not hold as a whole; only the assembly half holds | `runtime_agent.go:71/:1522/:1660`; `agent_runner_replay_dispatcher.go:50/:56/:212/:222`; `chain/agent_runner_launcher.go:42`; `agent_runner_pinned_cli.go:294/:306`; `agent_runner_policy.go:768/:775/:986/:987`; `cli.go:721`; `03-ce/ce2/*` |
| P2 managed-identity guard precheck 0 rights and nil; Step 6b passes; real dispatch | **does not hold**: the guard precheck half is measured (restricted token ACCEPT nil + valid digest; same-domain process identity judged REFUSED; granting a single `Everyone (OI)(CI)W` ACE on the policy directory already yields REFUSED—not per-right enumeration); but Step 6b remains current-only with no production caller, production has no identity selection surface, `CONTRACTS.md:231` defines the protocol-first boundary, the Windows durability gate is unproven, and Linux refuses non-current ⇒ Step 6b pass + real dispatch is unreachable; this slice submitted no `prfrail run`, permits 0, no run directory | `03-ce/ce1/*`; `03-ce/ce3/*`; `agent_runner_policy.go:768/:775/:986/:987`; `agent_runner_replay_store.go:382/:386-387`; `_windows.go:5-8`; `process_linux.go:63-69`; `CONTRACTS.md:231` |
| P3 seven acceptance items | **does not hold**: ① passed; ② R-1; ③–⑦ structurally not executable (see §4) | `03-run/seven-items.md`, `03-run/availability.json`, `03-byok/00-byok-credential-recheck.txt` |

## 4 Per-item seven-item results (four columns)

| # | Environment | Command shape | Measured reading | Verdict |
|---|---|---|---|---|
| ① host-auth `ai check` | Windows local host direct connection; five prechecks green | `prfrail-p124.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json` (explicit `gpt-6-luna`, no auto) | EXIT=0, ok=true, status=available, requestsUsed=1, DURATION_MS=19985, profileConfigHash=`sha256:a718e384...379a67c` (consistent with P112 C1-r2/P121); availability.json SHA256=251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE, 597 B | **Passed** (probe 1/20, 19 left) |
| ② secret/BYOK confinement and injection | Windows local host; read-only precheck, zero probes | five-key `[Environment]::GetEnvironmentVariable(<KEY>,'Process')` existence + `cmdkey /list` ProofRail match count | all five keys `PRESENT=False`; `ProofRail` MATCHES=0 | **R-1 not executable** (user did not supply credentials; availability is not substituted for the confinement verdict) |
| ③ host-auth `prfrail run` end-to-end | not applicable (this slice submitted no run) | not applicable | structurally not executable: Step 6b freeze `runtime_agent.go:380` precedes the Step 8 engine `:499`; `observeDomain` remains the current wrapper; production has no selection surface; even if wired, the Windows `RecordRequest` durability gate refuses first; permits 0, no run directory | **Structurally not executable (fail-closed)**, never written as a pass |
| ④ three-state injection | not applicable | not applicable | no run, no artifact | structurally not executable (same attribution as ③) |
| ⑤ metering checkable | not applicable | not applicable | no `usage.json`; `ai check` metering does not replace the run-level contract | structurally not executable (same attribution as ③) |
| ⑥ matrix comparison | not applicable | not applicable | no real argv; narrow substitute (P109 unit tests + injection-surface read) registered only, never judged a pass | structurally not executable (same attribution as ③) |
| ⑦ three negative cases | not applicable | not applicable | needs a run in flight; KL-4 unobserved, substitute premise does not hold | structurally not executable (same attribution as ③) |

Structural attribution anchors: `internal/console/cli.go:721` (no selection surface); `agent_runner_policy.go:768/:775/:986/:987` (current wrapper); `agent_runner_replay_store.go:382/:386-387` + `_windows.go:5-8` + `_unix.go:7-14`; `internal/guard/process_linux.go:63-69`; `docs/CONTRACTS.md:231` (later sub-slice defines the protocol first).

## 5 Four counterexample results

| Counterexample | Execution and evidence | Verdict |
|---|---|---|
| ① conservation | Non-elevated restricted face: `TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows` (`agent_runner_policy_write_guard_identity_windows_test.go:959`) and `TestManagedPolicyProofRefusedForRestrictedSubjectWindows` (`:478`; `:497` grants a single `Everyone (OI)(CI)W` ACE on the policy directory, not per-right enumeration) 2/2 PASS (`03-ce/ce1/ce1-restricted-conservation.raw`); this corroboration covers only the restricted face, not the dedicated ACL provisioning face; the elevated dedicated face (`TestP116AclRehearsalWindows`, `TestManagedPolicyProofRefusedForDedicatedSubjectWindows`) command package `05-elevated/run-elevated.ps1` is ready, **pending user execution and return** (the non-elevated SKIP cause and the script exit 2 are on record); "zero dispatch" is fixed by the structural face `runtime_agent.go:380` preceding `:499` + no submitted run / permits 0 | non-elevated face holds; elevated face pending execution (not overstated; P121/P123 historical elevated PASS is reference only, never passed off as this slice's measurement) |
| ② identity regression | Non-elevated 30 PASS / 2 elevation-only SKIP (guard 14+1, adapters 9+1, console P123 3, adapters P123 4); `TestStartManagedDedicatedNeverFallsBackWindows` PASS; P123 T-L1 restricted real run and T-L2 identity discrimination PASS; `TestP123*` 7/7 PASS; both elevated A1 legs await user execution | holds (non-elevated face; elevated face pending execution) |
| ③ S1 same-identity control | both the name and handle forms REFUSED; the policy directory and its parent each report 5 mutation rights; same-instance rerun digest byte-identical `sha256:4185ae84...55694`; different-path fresh build `sha256:57e835cc...49db`; the P112 frozen value `sha256:3bc7b850...7fe5eb` is historical record only. Root cause: the observation line carries the object FileID (`agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849`) ⇒ cross-instance byte-identical digest is structurally impossible; criterion = per-instance determinism + constant refusal cause (candidate topic ③ carried over) | holds (per ruling caliber with the impossible face explicitly marked) |
| ④ platform equivalence | all evidence is Windows local-host; no VM evidence; no pre-commit CI evidence; Linux is only the `GOOS=linux` vet/build compile face; cites `docs/CONTRACTS.md:228` | holds (no cross-host equivalence claim) |

- Ledger reading: the OB-159 registration moves the §12.4 mechanical reading OB max from 158 to 159 (v105 snapshot recheck); this slice changes no rule semantics and does not bump the directive.

## 6 Overturn-condition check

| Overturn condition (P114 §4) | This slice's check |
|---|---|
| ① the managed process still runs with the operator token | not applicable: this slice has zero dispatch and no running managed process; identity-aware observation follows the managed subject in the restricted tests (same-domain process identity judged REFUSED while restricted ACCEPT), with no evidence of operator-token fallback admission |
| ② it judges the operator token yet returns nil | no triggering evidence: the identity-aware entry binds spec/token (kind/token mismatch refuses, test PASS); Step 6b remains the current wrapper; no operator token was observed judged nil |
| ③ it still refuses after ACL provisioning and the attribution is not reproducible | no triggering evidence: the restricted seal domain ACCEPTs; granting a single `Everyone (OI)(CI)W` ACE on the policy directory already yields REFUSED with a non-empty digest (not per-right enumeration); S1 both forms REFUSED, refusal cause constant (5 mutation rights), same-instance digest deterministic |
| ④ Step 6b passes yet any of the seven items is not executable | premise does not hold: Step 6b was not executed (this slice submitted no run; production has no selection surface + current-only observation + Windows durability gate)—this is a structural non-achievement, not a runtime failure |

## 7 Three remaining unlock-path gaps and protocol-first sub-slice project proposal

1. **Production selection surface**: `prfrail run` still has no entry that sets `AgentRunnerCLIOptions.Identity` (`internal/console/cli.go:721` zero value current); P123 R-2 already accepted this gap. A separate ruling is needed on whether to reopen P123 R-2 and design a production selection surface (CLI flag/config face), bundled with ②③; otherwise supplementing only the selection surface does not advance P2.
2. **Step 6b identity-aware observation wiring**: `agent_runner_policy.go:768/:775/:986/:987` remains the current wrapper; the identity observation domain `:1` was only declared by P120 and never wired; `docs/CONTRACTS.md:231` explicitly states that wiring is defined by a later sub-slice protocol first. The protocol must first define identity observation domain wiring freeze anchors and revalidation, managed token source/lifecycle and ACL provisioning discipline (R-2 project input).
3. **Windows RecordRequest durability upgrade**: `agent_runner_replay_store.go:382/:386-387` refuses the first dispatch when Windows `PublicationDurability=unproven` (`_windows.go:5-8`; c6slot activation does not change durability); Linux has durability but refuses non-current identity (`process_linux.go:63-69`). The protocol must first revise the publication durability clause/upgrade path (R-3 project input).

**Protocol-first sub-slice project proposal (proposal only, awaiting user ruling; this slice does not start a project on its own)**: it is suggested to open a protocol-first sub-slice after the pre-S2 reassessment (candidate name `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`), scope = CONTRACTS identity observation domain wiring + publication durability upgrade path + production selection surface boundary; exit = contract revision approved + implementable task breakdown; then land the three gaps in an independent implementation slice and run the next S-G8 revalidation.

## 8 Change summary and execution pipeline (step / role / status / duration / rework count)

- Change summary: zero production implementation, zero contract, zero schema, zero gate table, zero test change; tracked changes = bilingual directive §12.4 ledger (r5 charge-account line + OB-159 stop-decision line, each +2/-0), bilingual ledger P124 section (status update + completion record, each +19/-0), `docs/DEV_PLAN{,_EN}.md` P1.9 P124 entry (each +1/-0); new report pair (each +399/-0) and evidence pack (101 payload + MANIFEST/SHA256SUMS); precise staging is listed in §23 artifacts.

| Step | Role / carrier and model | Status | Duration (transcript measured) | Rework count (R caliber) |
|---|---|---|---|---|
| Step 0 anchors / ledger P124 registration | orchestrator (`DeepSeek V4.1 Flash` Max) | done | not separately metered | 0 |
| ① revalidation plan | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | done (`DESIGN: FINDINGS`) | 297.8 s (L303) | 0 |
| Stop 1 ruling | user | adopt a1 + a4; ② not dispatched | same-turn ruling 2026-12-15 | 0 |
| ③ test evidence | `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` | done (`TEST: PASS WITH FINDINGS`) | 321.0 s (L741) | 0 |
| GLM batch 1 / 2 | `deep-reasoner` + `GLM-5.3-Flash (glm)` | done (batch1 / batch2) | 414.8 s / 194.1 s | 0 |
| ④ local validation | orchestrator | done (Go 1.22.12 and 1.27.0 double run; gofmt/build/vet/test/Linux vet-build/npm) | subcommand timings see `05-gates/04-local-validation*.txt` | 0 |
| ⑤ pre-review r1 / r2 | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | r1 `PASS WITH FIXES` → remediation → r2 `PASS` | 249.1 s + 443.4 s | 0 (review loop) |
| ⑥ independent scan r1 / r2 | `independent-reviewer` + `MAI Code 2 Flash (copilot)` | r1 `FINDINGS` → remediation → r2 `PASS` | 496.1 s + 310.8 s | 0 (review loop) |
| blind review | `independent-reviewer` + `GPT-5.3-Codex (copilot)` standard tier | `PASS WITH FIXES` (2 Low, registered/explained) | 1187.1 s | 0 |
| ⑦ main r1–r5 | `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max | r1–r5 all `FINDINGS` (`FINAL REVIEW: FINDINGS` / `RE-REVIEW: FINDINGS` ×4; r5: M1/M2/L1 closed, 2 Medium residual README-only → ruling B main-controller fix, independence lowered) | 1762.2 s / 968.3 s / 629.4 s / 521.0 s / 234.7 s (L1914, L2549, L2812, L2997, L3119) | 0 (review loop) |
| ⑦ cross Neon | `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (3 Medium + 4 Low) → fixed per user 2026-12-15 ruling, no extra read | 628.1 s (L3270) | 0 (review loop / user-ruling independent exception) |
| Advisor independent review (GLM batch 3) | `independent-reviewer` + `GLM-5.3-Flash (glm)` | `ADVISOR REVIEW: FINDINGS` (Medium 1 + Low 1; fixed per receipt: remediation-record time labels + §19 mechanical header refresh; GLM batch 3 is an in-slice recheck (the original bilingual-mirror-comparison use was adjusted); the user-side advisor independent review completed before the ⑩ authorization with conclusion = authorization approved) | 475.3 s (L4012) | 0 (advisor review) |
| ⑧a / ⑨ / ⑧b / ⑧c / ⑩ | ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`; the rest orchestrator | ⑧a completed (report pair + evidence-pack migration; fixed per GLM batch 3 advisor receipt); ⑨ three scopes `TOTAL_FAIL=0` (tree/index changed=111, ci changed=4); ⑧b written back; ⑧c stopped per the retention rule (elevated leg UNCOVERED, tmp/isolated recovery paths retained); ⑩ authorization granted (main commit 017d862 pushed to origin; backfill see §23) | ⑧a 759 s (L3653); the rest see §19 / §23 | 0 |

## 9 Exception and fallback record

| Item | Fact | Disposition / evidence | D / R counted |
|---|---|---|---|
| Stop 1 ruling | user adopted a1 + a4 (current-state revalidation + test/experiment-face evidence strengthening; zero production implementation, zero contract, zero gate table) | ② not dispatched with a basis; tmp ledger only adds the P124 section; `02-stop1/02-stop1-ruling.md` | 0 / 0 |
| P1 wording correction | ⑦ r1 High: the draft §1/§3 mis-recorded P1 as holding (based only on the P123 assembly half), inconsistent with P114 "observation switched to the managed identity" | corrected to P1 not holding as a whole (assembly half proven; observation current-only; production has no selection surface), see §1/§3; the original review record stays in `04-reviews/09-final-review-sol-r1.md` | 0 (review remediation) |
| P116 rehearsal path aligned with README | existing test hard-codes `tmp/P116-S2-ACL-PROVISION/rehearsal-guard` (`internal/adapters/p116_acl_rehearsal_windows_test.go:207`); this slice has zero test-code change | test not changed; `05-elevated/run-elevated.ps1` changed to **pre-run isolation**: the verified baseline commit is strictly limited to `da971f294fe15f30b6d263e84313f25f70528d78` (`git archive <BaselineCommit>`; checks existence, HEAD ancestry, source area consistency with baseline, else exit 6), extracted to `05-elevated/isolated-repo` and the three elevated legs run there (the hard-coded path lands inside P124; the real workspace `tmp/P116-S2-ACL-PROVISION` is untouched); only after the guard leg is confirmed passing is `rehearsal-guard` moved to `05-elevated/rehearsal-guard` and the isolated copy cleaned; on failure the isolated copy is retained at its original path, `ok=false`; any of `isolated-repo`/`isolated-repo.zip`/`rehearsal-guard`/four prior outputs existing ⇒ exit 5 without overwrite; **rollback confirmed ⇒ archive and move old outputs out of the run directory to unblock exit 5; rollback unconfirmed ⇒ stop ⑧a/⑧c and keep the original absolute path**; the summary records `baselineCommitFull` and `headAtRun`; the script walks up to `go.mod` for the repo root, so after ⑧c cleans `tmp` it can run from the evidence-pack copy; see `05-elevated/README.md` | 0 |
| elevated runner cleanup error handling | ⑦ r1 Medium: enumeration exceptions were silently written as zero residue, `cmdkey` exit code unchecked, directory enumeration silently ignored errors | added `cleanupErrors` / `rehearsalCaptured` / `rehearsalRelocationError` / `isolatedCleaned` / `isolatedRetained`; any check failure makes `ok=false` and preserves readings; non-elevated recheck parse passes with exit 2 (parse and non-elevated readings carried over from the same-hash r4 capture, noted as `R4_CARRIED_READINGS` in `elevated-runner-hardening-check.txt`); see `05-elevated/run-elevated.ps1`, `05-gates/elevated-runner-hardening-check.txt` | 0 |
| run-elevated known boundary | `run-elevated.ps1:239-260`: if `$rehearsalCaptured` is `$true` but all 5 isolated-copy deletions fail, `$cleanupErrors` is non-empty and `$ok=$false` correctly triggers the ⑧c stop, but `$isolatedRetained` is assigned only in the else branch and stays `$false` | no actual risk (`cleanupErrors` non-empty already forces the ⑧c stop); the script stays frozen unchanged per ruling B this round, noted only (Neon Low) | 0 |
| run-elevated check-semantics micro-adjustment (2026-12-17) | User ruling 2026-12-17: the repository legitimately advanced (HEAD=e3137c4, P127 landed internal/** 118 files) and the old L148 criterion (working tree vs baseline da971f2 diff on internal/tools/go.mod/go.sum must be empty) fired; its protective purpose is fully covered by the L118-121 baseline hard check | criterion changed to working tree equals current HEAD (`git diff --quiet HEAD -- internal tools go.mod go.sum`); L118-121 baseline hard check, L129-132 ancestor check, L136-141 worktree-clean check unchanged verbatim; Parser 0 errors; execution body still the da971f2 isolated copy and the evidence target is unchanged; script SHA256 old `28037FEE...A300E4` → intermediate `7AC5FF8C...3D85BB` → final `ED7FBB67...2A401D` (including the L367 isolatedSource wording aligned to HEAD, wording only, execution body unchanged); 2026-12-17 elevated leg returned all green: ok=true, three legs exit 0/0/0, guardA1Pass=7, skipFound=false, residue/residualCreds/cleanupErrors all empty, isolatedRetained=false/isolatedCleaned=true, baseline da971f2…528d78, elevated=true; ⑧c cleaned tmp/P124-S2-SG8-REVALIDATION-2 (rollback confirmed) | 0 |
| ⑦ r2 / r3 remediation | ⑦ r2 FINDINGS (3 Medium + 1 Low): P116 needs pre-run isolation, failure retains original path, scope baseline consistency, BYOK `cmdkey` counting; ⑦ r3 FINDINGS (3 Medium + 1 Low): old outputs may be overwritten, ⑧c may delete the recovery tree of a failed rollback, archive baseline not fixed/recorded, staged normalization by wrong file type | changed to a pre-run isolated copy from `git archive` of baseline commit `da971f2` (retained on failure, moved + cleanup retried only on success); refuses to overwrite seven paths before running (including four prior outputs, exit 5); ⑧c stops when `isolatedRetained=true`/relocation or cleanup error occurs, keeping the original path with no migration/deletion and returning to the stop point; the summary records `baselineCommitRequested`/`baselineCommitFull`/`headAtRun`; `make-scope-evidence.js` review unifies HEAD vs worktree and `--staged` unifies HEAD vs index, normalized by extension; the `precheck.ps1` BYOK branch counts only; see `04-reviews/11-sol-r1-remediation.md` §6/§7 | 0 |
| ⑦ r4/r5 and ruling B | user 2026-12-15 ruling A authorized the out-of-quota narrowed re-review r5; r4 FINDINGS (2 Medium + 1 Low, M1/M2/L1); r5 confirmed M1/M2/L1 closed but added 2 Medium (README backup/unblocking wording conflict, single code block with two commands); under the ruling r5 still left Medium+, which should stop; user 2026-12-15 ruling B let the main controller fix the README directly and waived r6 | README fixed: old-log archiving distinguishes backup from unblocking (after rollback confirmation archive and move out of the run directory to let exit 5 pass; if unconfirmed stop ⑧a/⑧c and keep the original absolute path), command block split into two independent Option A/B code blocks with only one chosen; `run-elevated.ps1` unchanged (SHA256 `28037FEE...A300E4`; after the 2026-12-17 check-semantics micro-adjustment, `ED7FBB67...2A401D`, see the row below); evidence `05-gates/r5-readme-fix-check.txt`, `elevated-runner-hardening-check.txt`; freedom-list F-13; independence lowered, never a precedent, covered by the single Neon cross read | 0 (review loop / user-ruling independent exception) |
| Neon cross remediation (ruling B) | Neon `CROSS-REVIEW: FINDINGS` (3 Medium + 4 Low): M-1 scope evidence missing the directive pair and script hard-coded, M-2 §18 quota count contradicting §8 pipeline, M-3 r4 finding count mis-recorded; 4 Low (README handoff history and wording, report-side self-check/wording, check-script reading annotation, run-elevated known boundary) | main controller fixed all per user 2026-12-15 ruling B: M-1 `make-scope-evidence.js` review mode dynamically derives from actual `trackedChanged` and regenerates (recheck-time changed=4; terminal tree/index changed=111, ci changed=4 see §23); report M-2/M-3 and report-side Low fixed by ⑧a in this draft; README-side Low fixed by the main controller; the check script notes the carried same-hash r4 capture; OB-159 registered in both languages (no version bump); no extra read, independence lowered, never a precedent; after fixes covered by independent advisor review (GLM batch 3: `ADVISOR REVIEW: FINDINGS` Medium 1 + Low 1, fixed) + mechanical verification + ⑨ gates; evidence `05-gates/scope-evidence.md`, `dispatch-audit-stdout.txt`, `gate-readings-{tree,index,ci}.txt`, `04-reviews/20-advisor-glm-batch3.md` | 0 (user-ruling independent exception) |
| Go toolchain wording | local go1.27.0; `go.mod` declares go 1.22; CI `GO_VERSION=1.22.12` | re-ran local validation with the offline cache `GOTOOLCHAIN=go1.22.12`: 15 packages ok, Linux vet/build green, contracts 4/0; see `05-gates/04-local-validation-go1.22.12.txt`, `04-local-validation-go1.27.0.txt`, `04b-go-toolchain-evidence.txt` | 0 |
| precheck 02 sanitization | ⑦ r1 Medium: `cmdkey /list` output contains account/target identifiers; r2 Low: the BYOK branch could still print matching lines | changed both the host-auth and BYOK branches of `03-precheck/02-host-auth-credential-recheck.{raw,txt}` and `precheck.ps1` to keep only match counts (no account/target strings transcribed); see §14 | 0 |
| scope evidence | ⑦ r1 Medium: the draft "tracked only" lacked the before/after text and SHA256 evidence required by §11.3; r2 noted the baseline mixed the index; r3 Low noted staged normalization used the wrong file type; Neon M-1 noted the scope evidence omitted the directive pair and the script was hard-coded | generated `05-gates/scope-evidence.md` (review-time dynamic derivation of 4 docs: bilingual directive pair + bilingual ledger, same-baseline before/after text + unified diff + normalized/raw SHA256); `make-scope-evidence.js` supports ⑨ `--staged` to refresh `scope-evidence-final.md` from all modified tracked docs derived dynamically on HEAD vs index (6 docs: + DEV_PLAN pair); normalization by extension (`.md`/`.ps1` BOM+LF, `.txt`/`.json` etc no BOM+LF, `.raw` untouched) | 0 |
| Review header mixed writing | ⑦ r1 Medium: the draft wrote both blind review and ⑦ main as Sol | separated by authorization: blind `GPT-5.3-Codex (copilot)` standard tier; ⑦ main `GPT-6.2 Sol (copilot)` Max; ⑦ cross `Gemini 4 Neon (copilot)` Extra High | 0 |
| Report section gaps | ⑦ r1 Medium: the draft lacked the §11.3 pipeline, exception, input-isolation, ⑧a self-check, falsifiability, cleanup, precedent-check and five-column dispatch table | added as §8–§23 in this report; the final ⑧a fills in measured readings (this draft) | 0 |
| chain-host naming drift | blind review Low #1: `03-run/chain-host.json` task/step/workspace labels still say p121 | did not rerun the probe (the remaining 19 are not used on our own); `03-run/README.md` records cause and impact; readings bind to this input | 0 |
| gate snapshot timing | blind review Low #2: `gate-readings-index.txt` pre-staging snapshot was once `TOTAL_FAIL=1` | §16 explains the timing: that snapshot predates staging; at the Neon M-1 recheck all three scopes reran with changed=4 and `TOTAL_FAIL=0`; the ⑨ terminal precisely staged readings are tree/index changed=111, ci changed=4, `TOTAL_FAIL=0` (see §23) | 0 |
| ③ finding 4 | capture-time `gofmt -l .` listed the tmp probe `guardprobe/main.go` (pre-CRLF state) | normalized and rerun (`gofmt -l .` empty output); the evidence file keeps a note; no production code involved | 0 |
| ③ finding 5 | pinned CLI file metadata VERSION=1.0.83, `--version` self-reports 1.0.85 | SHA256/size still hit the pin; recorded truthfully, probe conclusion unchanged | 0 |
| ③ finding 6 / 7 | `02-stderr.txt` is a 661 B wrapper, raw 0 B; `03-precheck/03` and `04` duplicate `-Section install` | recorded truthfully; conclusion unaffected | 0 |
| elevated leg pending | non-elevated session (`IsInRole(Administrator)=False`) | non-elevated SKIP/REFUSED on record; the elevated-leg command package is run once by the user and returned per ruling, never written as PASS; UNCOVERED | 0 |
| counterexample ③ caliber revision | P114 §4 original "digest unchanged" coexists with this slice's ruling-b "per-instance determinism + constant refusal cause" | this slice does not rewrite P114; recorded as input for the pre-S2 reassessment / protocol revision (to prevent the two calibers being misread together); anchor see §7 | 0 |

## 10 Environment and tiers

- Environment: Windows local host, non-elevated session (`IsInRole(Administrator)=False`; account identifiers not transcribed); no Ubuntu VM; no network proxy.
- pinned CLI: `C:\Program Files\prfrail-copilot\copilot.exe`; SHA256 `D3F3BB7B8BBF68357AD29F514A179D09F76135483D8BFB643131B8600F671EE2` (144,796,448 B); file metadata 1.0.83, `--version` self-reports 1.0.85.
- Toolchain: local go1.27.0; `go.mod` declares go 1.22; CI aligned to `GO_VERSION=1.22.12`; this slice re-ran validation under `GOTOOLCHAIN=go1.22.12`. Node v24.17.0; PowerShell 7.
- Tiers: orchestrator `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout; ①⑤ `DeepSeek V4 Pro (deepseek)` 1+1; ③⑧ `DeepSeek V4.1 Flash (deepseek)`; ⑥ `MAI Code 2 Flash (copilot)` ≤3; blind `GPT-5.3-Codex (copilot)` standard tier 1 (no list attached); ⑦ main `GPT-6.2 Sol (copilot)` Max 1+3 + cross `Gemini 4 Neon (copilot)` Extra High 1; GLM `GLM-5.3-Flash (glm)` ×3 (2 dispatched). No tier upgrade, no extra round.
- Time and baseline: 2026-12-15; HEAD = origin/main = `da971f2`; directive v1.96 (not bumped).

## 11 Review conclusion summary (⑤⑥⑦)

- ⑤ pre-review r1: `PRE-REVIEW: PASS WITH FIXES` (1 INFO: missing the "overturn-condition check + protocol-first sub-slice project proposal" sections → added as §6/§7 of this report); r2: `RE-PREVIEW: PASS` (2 LOW: §6 spacing, plan F1 `:1661`→`:1660` both fixed). Originals in `04-reviews/04-pre-review-r1.md`, `05-pre-review-r2.md`.
- ⑥ independent scan r1: `INDEPENDENT SCAN: FINDINGS` (2 MEDIUM: the bilingual ledger status was still "stop 1 pending ruling" → synced in both languages to the ruled state, mirror and G3(a) re-verified); r2: `INDEPENDENT SCAN: PASS` (no findings; UNCOVERED: elevated leg not returned, treated as pending). Originals in `04-reviews/06-independent-scan-r1.md`, `07-independent-scan-r2.md`; the r2 final message is transcribed verbatim below:

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
(no findings)

## Section C
- 双语台账状态与停点 1 已闭合 r1：[中文 3204/3208](docs/t027/REMAINING_SLICES.md#L3204) 、[英文 3191/3195](docs/t027/REMAINING_SLICES_EN.md#L3191)；a1+a4、零生产实现、② 未派逐项对应。
- 包、报告、七项口径均明确 P1/P2/P3 状态；报告维持 S-G8 blocked，不宣称解锁。
- CE1 为 2 PASS；CE2 为 30 PASS/2 elevation-only SKIP；CE3 标注同实例确定性且跨实例不可比；CE4 限定 Windows 本机。[提升腿说明](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md)明确 pending，无越权执行。

## Section D
- 可证伪性：若状态/停点行回退或双语不镜像，或提升腿、七项口径被虚报为 PASS，结论应翻为 FINDINGS。
- UNCOVERED 独立句：提升腿回传产物尚未出现，只读审查无法核验真实 elevated 执行；仍按 pending 对待。

## Section E
无法验证：用户环境中的提升腿执行、网络探针重跑及真实门禁/提交结果；本次按只读约束未执行命令。若后续证据出现提升 PASS/SKIP 混报、正向解锁声明或双语台账漂移，则推翻本次 PASS。

INDEPENDENT SCAN: PASS
```

- Blind review (`GPT-5.3-Codex (copilot)` standard tier, first round with no list attached): `BLIND REVIEW: PASS WITH FIXES`; 2 LOW (chain-host naming drift, gate snapshot timing) both registered and explained in §9/§16 and `03-run/README.md`; no Medium+. Original in `04-reviews/08-blind-review-codex.md`.
- ⑦ main r1 (`GPT-6.2 Sol (copilot)` Max): `FINAL REVIEW: FINDINGS` (1 High + 7 Medium + 2 Low); r2: `RE-REVIEW: FINDINGS` (3 Medium + 1 Low); r3: `RE-REVIEW: FINDINGS` (3 Medium + 1 Low); r4: `RE-REVIEW: FINDINGS` (2 Medium + 1 Low, M1/M2/L1); user 2026-12-15 ruling A authorized out-of-quota narrowed re-review r5: `RE-REVIEW: FINDINGS` (M1/M2/L1 closed; 2 Medium residual: README old-log archive/exit 5 conflict, single code block with two executable commands)—r5 is **out-of-quota, user-ruled, never a precedent** (first instance in the new window, counted in r5 metering; registered in §12.4 same-class quota exception record block). **⑦ main terminal conclusion keeps the r5 original `RE-REVIEW: FINDINGS` (never rewritten as PASS)**; the 2 Medium residual from r5 were fixed directly by the main controller per user 2026-12-15 ruling B, with r6 waived and independence lowered (never a precedent; freedom-list F-13), covered by the single Neon cross read. Originals archived in `04-reviews/09-final-review-sol-r1.md`, `12`–`16`.
- Neon cross read 1 (`Gemini 4 Neon (copilot)` Extra High, authorized within quota): Neon CROSS-REVIEW: FINDINGS (3M+4L) → fixed per user 2026-12-15 ruling, no extra read, independence lowered, covered by mechanical verification + independent advisor review + ⑨ gates (all 3 Medium + 4 Low: M-1 scope evidence dynamic derivation/regeneration + README-side Low main-controller fix + report-side Low in this draft; original `04-reviews/18-neon-cross-review.md`); ⑦ main terminal conclusion keeps the r5 `RE-REVIEW: FINDINGS` original (never rewritten as PASS); this slice adds no further main/cross read, ⑧a completed.
- Advisor independent review (GLM batch 3, `independent-reviewer` + `GLM-5.3-Flash (glm)`, within the original GLM x3 authorization quota; not an extra ⑦/Neon read): `ADVISOR REVIEW: FINDINGS` (Medium 1 + Low 1: `04-reviews/11-sol-r1-remediation.md` r1-time labels and §19 mechanical-header timing drift); the orchestrator fixed the former and refreshed the §19 table/header to close the latter; original `04-reviews/20-advisor-glm-batch3.md`.
- §7.8.5 stop-decision five fields: object = stop of the ⑦ Neon cross-review round; round = 1; basis = §7.8.5 + user 2026-12-15 ruling B; conclusion line = `CROSS-REVIEW: FINDINGS` (3 Medium + 4 Low); quota count = R7.1 field by field (main reads r1–r4 = 1+3 within quota; r5 = out-of-quota narrowed re-review, first instance in the new window; Neon cross = 1 within quota).
- All ⑤⑥⑦ final messages are archived verbatim in `04-reviews/` (not rewritten by the orchestrator; the ⑥ r2 fence holds the verbatim transcription).

## 12 ⑧a self-check (four items)

- ① Cost-table mechanical audit: yes—`04-reviews/dispatch-audit.js` mechanically parses `runSubagent` from the transcript (currently 17 dispatches, including ⑧ 1 and GLM batch 3 advisor 1); stdout original saved as `05-gates/dispatch-audit-stdout.txt`; §18 metering and the §19 dispatch table match item by item.
- ② "Disposed" `file:line`: none—this slice cites or adds no ledger "disposed" entries; the ledger only adds the P124 section (with status and completion record), and directive §12.4 only adds the r5 charge-account line and the OB-159 stop-decision line (`05-gates/scope-evidence.md`, `scope-evidence-final.md`).
- ③ Old-wording grep: yes—command and result in `05-gates/old-wording-grep.txt` (searched live report/plan/ledger for four old wordings: the old P1 assertion, the old line anchor `:1661`, the missing-space form, the single-right wording; hits 0; before the report was written the paths were SKIP_MISSING, and the ⑨ final rerun takes the final result; historical review archives keep the original wording unchanged).
- ④ Per-round ⑥ / ⑦ Info / Low all landed in the report: yes—checklist `04-reviews/11-sol-r1-remediation.md` (§1 is an r1-time record, §6 r2, §7 r3, §8 r4/r5 and ruling B): ⑤ r1 1 INFO, ⑤ r2 2 LOW, ⑥ r1 2 MEDIUM, ⑥ r2 UNCOVERED, blind 2 LOW, ⑦ r1 1 High + 7 Medium + 2 Low, ⑦ r2 3 Medium + 1 Low, ⑦ r3 3 Medium + 1 Low, ⑦ r4 2 Medium + 1 Low (M1/M2/L1), ⑦ r5 (M1/M2/L1 closed + 2 Medium README-only → ruling B main-controller fix), Neon `CROSS-REVIEW: FINDINGS` 3 Medium + 4 Low (M-1 scope evidence, M-2 metering consistency, M-3 r4 count; 4 Low: README handoff history and wording, report-side self-check/wording, check-script reading annotation, run-elevated known boundary), advisor GLM batch 3 `ADVISOR REVIEW: FINDINGS` (Medium 1 + Low 1, all fixed) all have corresponding disposition and evidence paths (`05-gates/r5-readme-fix-check.txt`, `05-gates/elevated-runner-hardening-check.txt`, `05-gates/scope-evidence.md`, `04-reviews/11-sol-r1-remediation.md`, `04-reviews/20-advisor-glm-batch3.md`).

## 13 A-NN numbering completeness

- This slice is a new report; the full text cites no A-NN-shaped number and has no missing entity definition.

## 14 Review input-package summary (including blind-review isolation proof)

- Shared input package: `04-reviews/input-package-shared.md` (facts and anchors only, no ⑤/⑥/⑦ conclusions); ① plan `01-plan/01-revalidation-plan.md`; evidence `02-stop1/`, `03-precheck/`, `03-byok/`, `03-run/`, `03-ce/ce1..ce4/`, `05-elevated/`, `05-gates/`.
- Blind-review isolation proof: the blind review is an independent first round with no review checklist attached and no ⑤/⑥ conclusions attached (see transcript L1631 dispatch prompt "this stage is blind review: no review checklist attached"; archive `04-reviews/08-blind-review-codex.md`); the blind review ran before ⑦.
- Input sanitization: both the host-auth and BYOK branches of `03-precheck/02-host-auth-credential-recheck.{raw,txt}` and `precheck.ps1` have removed account/target identifiers, keeping only match counts; no credential values in the evidence (BYOK five keys only record `PRESENT=False`); `04b-go-toolchain-evidence.txt` holds version info only, no user directory path.
- Input scope: the evidence pack `MANIFEST.md` and `SHA256SUMS.txt` were mechanically generated by the orchestrator after the ⑧a report pair was ready (101 payload + 2 manifest/SHA); `tmp/P124-S2-SG8-REVALIDATION-2/` is retained in place because the elevated leg was not executed and rollback is unconfirmed, so ⑧c stops under the §17 retention-first rule (no migration/deletion).

## 15 Falsifiability (mechanical check + mutation test)

- Mechanical check: local `go test -count=1 ./...` 15 packages ok / 0 FAIL (Go 1.22.12 and 1.27.0 double run); ce1 2/2 PASS; ce2 30 PASS / 2 elevation-only SKIP; P123 7/7 PASS; ce3 same-instance two digests byte-identical, different path differs, refusal cause 5+5 mutation rights; ce4 all Windows local-host faces; `npm --prefix tools/contracts test` 4 pass / 0 fail (`fixtureCount` assertion 157).
- Mutation test: no code mutation executed (stop 1 ruling a1 + a4 forbids production/test code changes; ② not dispatched); deletion/mutation reasoning over existing guards and tests serves as the falsifiability criterion:
  - if the `PublicationDurability() != Proven` guard at `agent_runner_replay_store.go:386-387` is removed, or `_windows.go:5-8` is changed to proven, the Windows first-dispatch durability gate tests (such as `agent_runner_replay_store_c6_windows_test.go:1250` and its group) turn red; this slice's "Windows `RecordRequest` refuses first" attribution fails.
  - if `agent_runner_policy.go:768/:775/:986/:987` is rewired to the identity-aware entry and the production selection surface is connected, the P1/P2 conclusion "observation not switched, production has no selection surface" must flip and a real-run reassessment is required.
  - if the 0 rights + nil assertion of `TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows` is removed, or the single `Everyone (OI)(CI)W` grant at `agent_runner_policy_write_guard_identity_windows_test.go:497` is removed, the counterexample ① ACCEPT/REFUSED dual loses one side and the ce1 2/2 PASS fails.
  - if the P123 identity pass-through/zero-value current assertions (`TestP123*` 7 items) are removed, the P1 assembly-half evidence fails; if `TestStartManagedDedicatedNeverFallsBackWindows` is removed, the counterexample ② "never falls back" evidence fails.
  - if the FileID is removed from the observation line at `agent_runner_policy_write_guard_windows.go:848-849`, the ce3-03 root cause "cross-instance byte-identical digest is structurally impossible" fails; if the same-instance digest is no longer identical, the counterexample ③ determinism criterion is overturned.
- Uncovered invariants: both elevated dedicated legs, real `prfrail run` ③–⑦, secret injection, run-level metering, argv matrix, three negative cases, Linux native run, cross-instance digest equality, post-commit CI.

## 16 Gate results (time-point caliber)

- Local validation (Go 1.22.12, `05-gates/04-local-validation.txt` / `04-local-validation-go1.22.12.txt`): `gofmt -l .` empty output, `go build ./...` and `go vet ./...` exit 0, `go test -count=1 ./...` 15 packages ok / 0 FAIL, `GOOS=linux go vet/build ./...` exit 0, `npm --prefix tools/contracts test` 4 pass / 0 fail (`fixtureCount` assertion 157).
- Local Go 1.27.0 rerun also green (`05-gates/04-local-validation-go1.27.0.txt`); toolchain version evidence `05-gates/04b-go-toolchain-evidence.txt`.
- SELFTEST: `SELFTEST: PASS 849/849` (`05-gates/gate-selftest.txt`; `tools/gates/**` zero change).
- tree scope (terminal precise staging): `GATE REPORT scope=tree changed=111`, `TOTAL_FAIL=0` (`05-gates/gate-readings-tree.txt`).
- ci scope (terminal): `GATE REPORT scope=ci changed=4`, `TOTAL_FAIL=0` (`05-gates/gate-readings-ci.txt`).
- index scope (terminal precise staging): `GATE REPORT scope=index changed=111`, `TOTAL_FAIL=0` (`05-gates/gate-readings-index.txt`; G5(f) index equals worktree, no untracked path).
- G3(a) bilingual symmetry: PASS (directive pair +2/-0, ledger pair +19/-0, DEV_PLAN pair +1/-0, report pair +399/-0; report pair six shapes all equal); G4b `unknown=[]` (newCjk=622 whitelist=65; ci newCjk=613).
- Time-point note: the pre-staging index failure snapshot mentioned by blind review Low #2 (changed=0, `TOTAL_FAIL=1`) is superseded by the Neon M-1 recheck (changed=4); terminal precise-staging readings are in §23 (G5(d) 111 declared, G7-b 222 rows OK, G8-b 1 pack self-consistent).

## 17 ⑧c closing cleanup record (§5.1)

- Execution plan: after ⑧a migrates the evidence into `docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/` and before ⑩, delete `tmp/P124-S2-SG8-REVALIDATION-2/`; read back to confirm `tmp/` keeps only `.gitkeep` and the allowed `gates-cache`; confirm the editor buffer did not write files back; rerun encoding checks and gates and record readings in §23.
- Retention-first rule (⑦ r3): if the elevated leg has not confirmed rollback success (`ok=false`, `guardExit!=0`, guard lacks PASS or has SKIP), or `elevated-summary.json` shows `isolatedRetained=true`, non-empty `rehearsalRelocationError`, or non-empty `cleanupErrors` (recovery tree/isolated copy retained), **stop ⑧c**—do not migrate and do not delete `05-elevated/isolated-repo` or its original-path recovery tree (`revert-policy-acl.ps1:66` validates the original absolute path); keep the original path and return to the stop point for handling; clean only after success is confirmed and no copy is retained.
- Current state (terminal): the evidence pack is migrated to `docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/` (MANIFEST + SHA256SUMS in the same round, G8-b self-consistent); both elevated dedicated legs were not executed in this session and rollback is unconfirmed, so under the retention-first rule **⑧c stops**: `tmp/P124-S2-SG8-REVALIDATION-2/` is retained as-is (neither cleaned nor deleted), awaiting one Option A execution by the user in an elevated PowerShell and return of outputs (`elevated-summary.json` etc.) before confirmation and closing under §17; this slice does not falsely claim cleanup completed.

## 18 Cost and metering

- Probes: total 20; this slice issued 1 (① host-auth `ai check`), 1 paid, 19 left; no retry; per-item ledger `03-run/probe-ledger.md` (registered before execution, settled after execution).
- BYOK: 0 probes (five keys `PRESENT=False` ⇒ R-1); permits claimed 0 (no run submitted).
- Subagent dispatches (transcript mechanical count): 17 (① 1, ③ 1, GLM 1–2 = 2, ⑤ 2, ⑥ 2, blind 1, ⑦ main r1–r5 = 5, Neon = 1, ⑧ 1, GLM batch 3 advisor = 1); stdout original `05-gates/dispatch-audit-stdout.txt`, durations see §19 mechanical readings.
- Quota: ① 1 used of 1; ⑤ 1+1 used 2; ⑥ ≤3 used 2; ⑦ main reads r1–r4 = 1+3 within quota; r5 = out-of-quota narrowed re-review (first instance in the new window); Neon = cross 1 within quota; GLM ≤3 used 3 (batch1/2 + batch3 advisor independent review); probes 20 used 1; blind counted separately 1.
- Ledger: `R = 0, D = 0` (review-chain remediation is treated as a normal review loop per existing precedent, not separately counted as R/D); no VM, no proxy; credits metered on the operator side, not estimated in this report.
- Non-pilot, no deferral (ADR-051 dual track ①); model rounds as kicked off, no tier upgrade; no extra round beyond the out-of-quota narrowed re-review r5 authorized by user 2026-12-15 ruling A (out-of-quota, user-ruled, never a precedent; first instance in the new window, counted in r5 metering; registered as one line in the `docs/DELIVERY_DIRECTIVE{,_EN}.md` §12.4 "same-class quota exception disposition record" block per F-12, no version bump).
- Independence registration (user 2026-12-15 ruling B): the 2 Medium residual from r5 were fixed directly by the main controller in the README with r6 waived, independence lowered (never a precedent; freedom-list F-13); after the Neon cross read 1 returned `CROSS-REVIEW: FINDINGS` (3 Medium + 4 Low) and ruling B stopped the round terminally, the main controller fixed directly + ⑧a wrote the report, with no extra read and no further main/cross read, independence lowered (never a precedent; freedom-list F-14); ⑧a completed; advisor independent review (GLM batch 3) returned FINDINGS (Medium 1 + Low 1) and was fixed; ⑨ gates cover by mechanical verification; ⑦ main terminal conclusion keeps the r5 `RE-REVIEW: FINDINGS` original.
- §7.8.5 stop-decision five fields (OB-159 bilingual registration): object = stop of the ⑦ Neon cross-review round; round = 1; basis = §7.8.5 + user 2026-12-15 ruling B; conclusion line = `CROSS-REVIEW: FINDINGS` (3 Medium + 4 Low); quota count = R7.1 field by field (main reads r1–r4 = 1+3 within quota; r5 = out-of-quota narrowed re-review, first instance in the new window; Neon cross = 1 within quota).
- Ledger reading: the OB-159 registration moves the §12.4 mechanical reading OB max from 158 to 159 (v105 snapshot recheck); this slice changes no rule semantics and does not bump the directive.
- Neon cross read 1 (`Gemini 4 Neon (copilot)` Extra High, authorized within quota): `CROSS-REVIEW: FINDINGS` (3 Medium + 4 Low; original `04-reviews/18-neon-cross-review.md`) → fixed per user 2026-12-15 ruling, no extra read, independence lowered, covered by mechanical verification + independent advisor review + ⑨ gates; this slice adds no main/cross read, ⑧a completed.
- Elevated leg: treated as UNCOVERED / pending user execution and return, never written as PASS.

## 19 Dispatch record

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① revalidation plan | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | L303/b338029 |
| ③ test report | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: PASS WITH FINDINGS | L741/b906637 |
| GLM batch 1 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH1: COMPLETE | L955/b1198806 |
| GLM batch 2 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH2: COMPLETE | L1051/b1323563 |
| ⑤ pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS WITH FIXES | L1121/b1387585 |
| ⑤ pre-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | RE-PREVIEW: PASS | L1259/b1513056 |
| ⑥ independent scan r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: FINDINGS | L1395/b1663842 |
| ⑥ independent scan r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | L1537/b1737197 |
| blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` standard tier | BLIND REVIEW: PASS WITH FIXES | L1631/b1782163 |
| ⑦ main r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | FINAL REVIEW: FINDINGS | L1914/b1913187 |
| ⑦ main r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L2549/b2475060 |
| ⑦ main r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L2812/b2749899 |
| ⑦ main r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L2997/b2947109 |
| ⑦ main r5 (out-of-quota narrowed) | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L3119/b3081477 |
| ⑦ cross Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: FINDINGS | L3270/b3276517 |
| ⑧a report pair | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 已完成 ⑧a 双语报告对初稿。 | L3653/b3608711 |
| GLM batch 3 advisor independent review | independent-reviewer | `GLM-5.3-Flash (glm)` | ADVISOR REVIEW: FINDINGS | L4012/b4195273 |

- Mechanical read header: `TRANSCRIPT_SHA256=E5E1E6EDAF20F85EAC39D45E7A50160898C64091C041C1177E255C1EA4EE88AC`, `TRANSCRIPT_LINES=4138`, `RUN_SUBAGENT_COUNT=17`.
- (This table lists the mechanical readings of 17 dispatches; stdout original attached in `05-gates/dispatch-audit-stdout.txt`.)

## 20 Explicitly unexecuted items

- No claim of S-G8 unlock; S-G8 stays blocked; the pre-S2 reassessment is not performed in this slice (conclusion handed over).
- a2/a3 of the stop 1 ruling not implemented: no production selection surface, no Step 6b identity observation wiring, no Windows durability upgrade; the protocol-first sub-slice gets a project proposal only.
- ③–⑦ `prfrail run` real runs not executed (structural fail-closed attribution); ② BYOK not executed (R-1); no run artifacts, permits 0.
- Both elevated dedicated legs not executed inside the session (non-elevated session; command package and README ready, run once by the user and returned per ruling, never written as PASS); still UNCOVERED.
- No code mutation test executed (zero production/test code change); no VM, no proxy, no native Linux run.
- After the ⑩ authorization the main commit was pushed to origin (SSH; never gitee); the backfill commit and CI evidence are in §23; this slice adds no further commit beyond the authorized backfill commit.
- ⑧a/⑨/⑧b are completed by the orchestrator (report pair, evidence-pack migration, precisely staged three-scope gates, ledger/DEV_PLAN write-back); ⑧c stops per the §17 retention rule (elevated leg not executed, rollback unconfirmed), retaining `tmp/P124-S2-SG8-REVALIDATION-2/` as-is; ⑩ authorization granted in the same turn; main commit 017d862 pushed to origin, backfill commit in §23.

## 21 Precedent-ban check

- This slice cites no §12.4 OB or `ADR_REGISTER` exception row marked "must not be cited as a precedent" as an authorization basis; it cites no §1.7.4 ④ / §7.8.4 OB-37 meta-rule as authorization.
- This slice cites the ADR-051 pilot-pass decision (dual track ①, a decision record, not a temporary authorization exception); the clause in that row about P107 measurement invalid "never a precedent" is not cited by this slice.
- This slice cites P114/P121/P123 reports only as fact and criterion baselines; no historical exception (such as probe quota/model downgrade/extra round) is used as a precedent.
- This slice uses no model whitelist exception; ⑦ Sol Max 1+3 + Neon Extra High 1 and GLM ×3 are all within the kickoff authorization; user 2026-12-15 ruling A's out-of-quota narrowed re-review r5 (first instance in the new window), ruling B's r5 residual main-controller fix with r6 waived (independence lowered), and the Neon cross 3 Medium + 4 Low fixed directly by the main controller per ruling B + ⑧a report draft with no extra read (independence lowered; freedom-list F-14) are all direct user rulings, valid for this slice only and **never a precedent**, registered respectively in the §12.4 same-class quota exception record block, the OB-159 stop-decision registration and freedom-list F-12/F-13/F-14.

## 22 Next-step recommendations (with per-role tier recommendations)

- S-G8 stays blocked; conclusion handed to the pre-S2 reassessment; the three unlock-path gaps (production selection surface / Step 6b identity-aware observation wiring / Windows `RecordRequest` durability upgrade) are inputs for the subsequent protocol-first sub-slice.
- Recommend starting a protocol-first sub-slice (candidate name `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`): first revise `docs/CONTRACTS{,_EN}.md` identity observation domain wiring, publication durability upgrade path and production selection surface boundary, then open an implementation slice after approval; this round starts no project on its own.
- Role and tier recommendations (next slice): ①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`; ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3; ⑦ main `GPT-6.2 Sol (copilot)` Max 1+3 + cross `Gemini 4 Neon (copilot)` Extra High 1; blind `GPT-5.3-Codex (copilot)` standard tier 1; ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`; GLM ×3; orchestrator `DeepSeek V4.1 Flash (deepseek)` Max (touches contract/identity observation semantics; if the safety valve triggers, upgrade to V4 Pro per policy); probe quota per user ruling.

## 23 Commit and CI / backfill / artifacts

- Commit status: the ⑩ authorization (2 commits + 2 pushes, origin SSH only, never gitee) was granted in the same turn; main commit `017d862fe8a58f8a7a0f802cc0ee4effa57baa65` (`docs: record the second S-G8 revalidation (P124)`, 111 files) was pushed to origin/main; this backfill commit writes the backfill slot, the §8 advisor parenthetical and fixes the raw normalization hash mismatch found by CI; no gitee push.
- Main commit CI run `49547711798`: both legs `SELFTEST: PASS 849/849`, Tests both legs 15 packages ok / 0 FAIL (package-level ok lines: examples/whois-shadow, internal/adapters, internal/applier, internal/chain, internal/console, internal/evidence, internal/gates, internal/guard, internal/release, internal/repair, internal/snapshot, internal/taskdef, internal/tickets, tools/agent-probe/enforcement-proxy, tools/agent-stub), Gates both legs `GATE REPORT scope=ci changed=111`, `TOTAL_FAIL=1` (only G8-b: 6 `.raw` worktree CRLF vs committed/CI LF normalization hash mismatch).
- Backfill commit (§11.2, this commit): normalizes the 6 `.raw` files to LF (matching committed blobs/CI; 17 raw files follow the P121 precedent), regenerates `MANIFEST.md`/`SHA256SUMS.txt`; pre-commit tree/index gates `TOTAL_FAIL=0`; its own CI run is recorded as observation only, with no further commit.
- Backfill-commit CI run `49550557600` (head `d9433ca`) both legs success: both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=6`, `TOTAL_FAIL=0`; Tests both legs 15 packages ok / 0 FAIL (package list same as the main commit); green CI evidence for this slice's final state; the G8-b failure of main-commit run `49547711798` was fixed in the backfill commit, and the final HEAD is proven green by this run.
- Terminal gate readings (after ⑨ precise staging): tree/index/ci all `TOTAL_FAIL=0` (tree/index changed=111; ci changed=4 is the ⑨ staging-time local reading; after push the main-commit CI scope=ci changed=111 (see above)); `SELFTEST: PASS 849/849`; G3(a) CN/EN symmetry PASS (directive pair +2/-0 vs +2/-0, ledger pair +19/-0 vs +19/-0, report pair +399/-0 vs +399/-0); G4b `unknown=[]`; G5(d) 111 path(s) declared; G7-b 222 artifact row(s) OK; G8-b 1 pack self-consistent; per-item readings `05-gates/gate-readings-{tree,index,ci}.txt`, `gate-selftest.txt`.
- Change list (artifacts fence): the full precise staging list (docs pair + evidence pack) for ⑨ review.

```artifacts
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/s2-sg8-revalidation-2.md	repo
docs/validation/s2-sg8-revalidation-2_EN.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/00-briefing.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/01-plan/01-revalidation-plan.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-byok/00-byok-credential-recheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-byok/00-byok-credential-recheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce1/ce1-conservation.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce1/ce1-restricted-conservation.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-adapters-leg.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-adapters-p123.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-console-p123.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-guard-leg.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-nonElevated.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-00-guard-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-00b-guard-precheck-rerun.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-00c-guard-precheck-altpath.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-03-digest-root-cause.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/guardprobe/main.go	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce4/ce4-platform-check.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/01-pinned-cli-recheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/01-pinned-cli-recheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/02-host-auth-credential-recheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/02-host-auth-credential-recheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/03-install-source-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/03-install-source-precheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/04-admin-install-dir-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/04-admin-install-dir-precheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/05-connectivity-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/05-connectivity-precheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/compose.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/precheck.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/01-stdout.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/01-stdout.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/02-stderr.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/02-stderr.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/03-tester-report.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/ai-install-source-proof.json	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/availability.json	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/chain-host.json	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/compose-run.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/probe-ledger.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/run-probe.cmd	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/seven-items.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/01-arch-design-raw.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/03-glm-batch1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/03-glm-batch2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/04-pre-review-r1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/07-independent-scan-r2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/08-blind-review-codex.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/09-final-review-sol-r1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/11-sol-r1-remediation.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/12-final-review-sol-r2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/13-final-review-sol-r3.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/14-final-review-sol-r4.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/15-r4-remediation-package.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/16-final-review-sol-r5.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/17-neon-cross-input.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/18-neon-cross-review.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/19-docs-8a.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/20-advisor-glm-batch3.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/dispatch-audit.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/input-package-shared.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/make-r4-package.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/make-r5-check.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/run-elevated.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r5-before/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r5-before/run-elevated.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/elevated-refused-non-elevated.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/non-elevated-skip.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04-local-validation-go1.22.12.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04-local-validation-go1.27.0.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04-local-validation.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04b-go-toolchain-evidence.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/08-step0-baseline-ci.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/08-step0-baseline-index.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/08-step0-baseline-tree.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/dispatch-audit-stdout.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/elevated-runner-hardening-check.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-readings-ci.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-readings-index.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-readings-tree.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-selftest.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/make-neon-remediation-check.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/make-scope-evidence.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/migrate-pack.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/neon-remediation-check.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/old-wording-grep.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/old-wording-grep.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/r5-readme-fix-check.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/run-gate-readings.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/run-local-validation.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence-final.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/MANIFEST.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/SHA256SUMS.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/freedom-list.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/input-list.md	repo
```
