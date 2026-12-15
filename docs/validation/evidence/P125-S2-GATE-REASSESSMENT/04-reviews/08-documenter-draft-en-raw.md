# P125 Report: S2-GATE-REASSESSMENT (S2 pre-reassessment · final S-G1/S-G8 verdict recommendation · stopped at ⑩, not committed)

- Slice: `S2-GATE-REASSESSMENT` (P125; step 8 of the S-G1/S-G8 unlock path; the previous seven steps P115/P116–P118/P120/P121/P122/P123/P124 are closed) · class [SLICE] · assessment/reassessment docs-only · size M · medium-high risk
- Date: 2026-12-15 · orchestrator = `DeepSeek V4.1 Flash (deepseek)` Max, one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `fbfa79f` · directive v1.96 (not bumped) · SELFTEST 849/849 · three-scope baseline `TOTAL_FAIL=0` (step 0 baseline changed=0)
- Role chain: ①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② not dispatched (zero implementation, recorded truthfully in the ledger/report) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` dispatched · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · blind review `independent-reviewer` + `GPT-5.3-Codex (copilot)` standard tier 1 · ⑦ main read `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max deep tier 1+3 · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 (same loop) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM batch assist `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · probes 0 (pure assessment docs-only) · not a pilot, no deferral (ADR-051 dual track ①, registration position 33 unchanged)
- Environment: Windows local host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, no elevated leg
- Boundary: zero implementation, zero contract (`docs/CONTRACTS{,_EN}.md` not changed), zero gate table (`docs/validation/s1-exit{,_EN}.md` not changed), zero directive (v1.96 unchanged), zero schema, zero S-G assertion rewrite; no self-unlock of S-G1/S-G8; no claim of any gate unlock; stopping at ⑩ to report the "2 commits + 2 pushes" authorization (no commit executed)

> **Global caliber note for the whole document**: every gate-by-gate verdict sentence and every slice-launch/disposal sentence in this report is a **recommendation only, pending the user's ruling, does not constitute a gate-table update**; line-number anchors are locating hints only, and **the on-disk text governs**; every unexecuted item is attributed fail-closed and never passes itself off as passed.

## 1 Conclusion summary

| Item | Conclusion (all recommendation only, pending the user's ruling, does not constitute a gate-table update) |
|---|---|
| Slice nature | Assessment/reassessment docs-only; zero implementation, zero contract, zero gate table, zero directive, zero schema, zero S-G assertion rewrite; ② not dispatched (zero implementation); probes 0 |
| S-G1 | **Recommend maintaining "not passed"**; basis chain = the Q2=(a) criterion literal (P76 §4, ADR-046) + the P2 real dispatch face being unreachable per P121/P124; the reassessment trigger condition (P122 §4) has still not occurred at the current baseline |
| S-G8 | **Recommend maintaining blocked**; the predicate `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false (inherited from P124 §3); no unlock is claimed |
| Gate-table disposal | Gate table zero change (both gates keep their current state); this slice does not self-unlock; if a later recommendation turns toward an unlock, the user must rule and an independent slice must land the gate table |
| Unlock path | The three gaps (production selection face / Step 6b identity-aware observation hookup / Windows `RecordRequest` durability upgrade) are listed item by item (§4.5); the protocol-first sub-slice launch recommendation `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` is in advice state (§4.6) |
| Candidate-topic remainder | Script-means judgement and the Flash 1214 ①⑤ controlled assessment: form = "pending the user's ruling: launch a slice or merge into a later governance slice", this slice does not self-judge (§5) |
| Environment / probes | Windows local host, non-elevated session, no VM, no proxy, probes 0, no elevated leg; the elevated dedicated two legs UNCOVERED/pending (quoting P124 §5/§17 caliber, no retest) |
| Stop 1 | Ruled by the user on 2026-12-15 (items a–e transcribed truthfully, §2) |
| Close-out | Stopping at ⑩ to report the "2 commits + 2 pushes" authorization (main commit + §11.2 backfill commit, origin SSH only, never gitee); this slice executed no commit or push |

## 2 Stop-1 ruling transcription (user, 2026-12-15)

> Nature: the user's direct ruling; this chapter transcribes the key points of `tmp/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md` verbatim and does not self-judge.

| Candidate | Ruling content (transcription) |
|---|---|
| a Conclusion form and gate-table disposal | Adopt plan §2 — S-G1 maintains "not passed", S-G8 maintains blocked; conclusion form = gate-by-gate verdict recommendation (predicate factor by factor + seven-item caliber + four counterexamples + overturn-condition check + evidence-anchor reference); every recommendation sentence explicitly marked "recommendation only, pending the user's ruling, does not constitute a gate-table update"; this slice makes zero gate-table change and lands mechanical evidence (an empty diff against `docs/validation/s1-exit{,_EN}.md`); no self-unlock |
| b Criteria input and gate-by-gate verdict plan | Adopt plan §3 in full. Seven-item caliber ① passed / ② R-1 / ③–⑦ structurally not executable (fail-closed attribution, never passed off as passed); all four counterexamples; the four overturn conditions checked; the three unlock-path gaps + the protocol-first sub-slice launch recommendation (advice state, this slice does not launch a slice) + the candidate-topic remainder disposal recommendation (script-means judgement / Flash 1214 ①⑤ controlled assessment, form = "pending the user's ruling: launch a slice or merge into a later governance slice", this slice does not self-judge); counterexample ① elevated dedicated face UNCOVERED quoting P124 §5/§17 caliber, no retest; counterexample ③ per P124 ruling b (same-instance determinism + constant refusal reason), the P114 text is a historical reference only with an added note |
| c Blast radius and documentation sync | Adopt plan §4 — the 7 must-change classes + the no-touch list with item-by-item zero-touch verification; in the ledger P125 section the ⑧ stage updates only the status line and the completion record and must not add a duplicate section |
| d Environment | Adopt plan §5 — Windows local host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, no elevated leg |
| e Pilot and models | Adopt plan §6 — ADR-051 dual track ① ⇒ not a pilot, no deferral, registration position 33 unchanged; model rounds confirmed as at slice start only, no tier upgrade, no added round; blind review must be sampled once (touches "identity", before ⑦, no list attached, counted separately +1, standard-tier Codex) |

**Execution ruling**: after the ruling, unattended ②→⑩. **② is expected not to be dispatched (zero implementation, recorded truthfully in the ledger/report)**; ③ mandatory dispatch (G7-g; report fact check); ⑤ 1+1; ⑥ ≤3 mandatory; ⑦ Sol Max 1+3 + Neon cross 1 (both legs in the same loop) + blind review 1; GLM ×3; ⑧ dispatched; ⑨ three-scope `TOTAL_FAIL=0` + SELFTEST 849 and above + `go build/vet/test ./...` all green + npm contracts 157 + bilingual six shapes + numstat symmetry; ⑧c cleans only `tmp/P125-S2-GATE-REASSESSMENT/`, leaves `tmp/P124-S2-SG8-REVALIDATION-2` untouched (§17 ⑧c retention); ⑩ reports the "2 commits + 2 pushes" authorization (main commit + §11.2 backfill, origin SSH only, never gitee). Stop conditions and drift safety valves remain in force.

## 3 Gate-by-gate verdict recommendation: S-G1

> **Every verdict sentence in this chapter is a recommendation only, pending the user's ruling, does not constitute a gate-table update.**

### 3.1 Recommended conclusion (recommendation only, pending the user's ruling, does not constitute a gate-table update)

- **Recommendation: S-G1 maintains "not passed"** (recommendation only, pending the user's ruling, does not constitute a gate-table update). The recommendation attaches no PARTIAL-class intermediate status word (ADR-046 precedent caliber).
- Verdict basis chain (read-only references):
  1. Gate-table S-G1 criterion sentence = "the CLI can really start an admitted AI candidate and bill it", status = not passed (Q2=(a) criterion literal), basis = P76 §4, ADR-046 (rejects the PARTIAL compromise caliber) — the `docs/validation/s1-exit.md` gate-table row (read-only), the `docs/t027/CHECKLIST_v105.md` §4 tier-1 row (read-only), `docs/ADR_REGISTER.md` ADR-046.
  2. P121 revalidation (`docs/validation/s2-sg8-revalidation.md` §3–§5): predicate false; the P2 real dispatch face is unreachable (Step 6b freeze precedes the Step 8 engine; 0 permits claimed, no run directory).
  3. P122 reassessment advice (`docs/validation/s2-pre-reassessment.md` §4): P2 unreachable directly negates the antecedent "really start and bill"; gives the reassessment trigger condition and the evidence needed for reassessment.
  4. P124 revalidation again (`docs/validation/s2-sg8-revalidation-2.md` §3–§5): the predicate is still false; seven-item caliber ① passed, ② R-1, ③–⑦ structurally not executable (fail-closed).
  5. v105 snapshot (`docs/t027/CHECKLIST_v105.md` §4): "next item = reassessment before S2 (S-G1 / S-G8)" — this slice is the landing of that named item.

### 3.2 Current state factor by factor (three factors)

| Factor (S-G1 criterion decomposition) | Current reading (quoting P124 §3/§4, fail-closed, never passed off as passed) | Evidence anchor (locating hint, the on-disk text governs) |
|---|---|---|
| Real launch | **Does not hold**: the P2 real dispatch face is unreachable — the Step 6b policy freeze precedes the Step 8 engine; `observeDomain` is still the current wrapper; production has no identity selection face; even if wired, the Windows `RecordRequest` durability gate refuses first (`PublicationDurability=unproven`); 0 permits, no run directory | `internal/console/runtime_agent.go:376`/`:465` (P121 anchor) and `:380`/`:499` (P124 anchor, line drift listed truthfully side by side); `internal/console/agent_runner_policy.go:768/:775/:986/:987`; `internal/console/cli.go:721`; `internal/adapters/agent_runner_replay_store.go:382/:386-387`; `internal/adapters/agent_runner_replay_store_windows.go:5-8` |
| Admission evidence (an admitted AI candidate) | **Does not hold**: no real argv and no matrix comparison subject (seven-item caliber ⑥ structurally not executable); the `ai check` availability record does not substitute for run-level admission evidence; the narrow substitute (P109 unit test + injection-face real read) is registered only and not judged passed | P124 §4 ⑥ row; `docs/validation/s2-sg8-revalidation-2.md` §4 |
| Billing record | **Does not hold**: no `usage.json`, no R/C settlement record (seven-item caliber ⑤ structurally not executable); the `ai check` metering does not substitute for the run-level contract | P124 §4 ⑤ row; P121 §3 ③ row caliber; P122 §4 caliber |

### 3.3 Current reading (inherited from P124 §4, read-only reference)

- The only "passed" item = ① host-auth `ai check`: EXIT=0, ok=true, status=available, requestsUsed=1, DURATION_MS=19985, profileConfigHash=`sha256:a718e384...379a67c` (consistent with P112 C1-r2/P121); `availability.json` SHA256=`251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE`, 597 B; probes 1/20, 19 remaining. This reading **proves availability only** and does not constitute run-level launch/admission/billing evidence.
- Attribution of the unexecuted items ②–⑦: ② is R-1 not executable (all five keys `PRESENT=False`; `ProofRail` MATCHES=0); ③–⑦ are structurally not executable (fail-closed attribution, see §4.2 in detail).
- Basis-chain caliber: "not passed" is not rewritten into any equivalent pass wording (recommendation only, pending the user's ruling, does not constitute a gate-table update).

### 3.4 Reassessment trigger condition (quoting the P122 §4 caliber verbatim)

- Trigger condition: after the assembly-identity wiring slice lands, when a further S-G8 revalidation shows a **real dispatch (permit claimed, R published, launch-intent→identity)** and also shows **completed and a billing record**, S-G1 enters the reassessable face (P122 §4).
- Evidence needed for reassessment: all seven P3 items executable and passing, including a forward run end-to-end completed with the six facts, metering decoding, matrix comparison, and the three negative cases; the `ai check` availability record does not substitute for the run-level contract (P122 §4).
- This slice's check conclusion: **the reassessment trigger condition has still not occurred at the current baseline `fbfa79f`** (P123 filled only the P1 assembly half; P124 predicate still false; this slice submitted no run, 0 permits, no run directory) ⇒ **recommend maintaining "not passed"** (recommendation only, pending the user's ruling, does not constitute a gate-table update).

## 4 Gate-by-gate verdict recommendation: S-G8

> **Every verdict sentence, slice-launch recommendation and disposal recommendation in this chapter is a recommendation only, pending the user's ruling, does not constitute a gate-table update; this slice does not self-unlock and does not rewrite the S-G8 gate-table status.**

### 4.1 Predicate factor-by-factor table (`S-G8-unlockable := P1 ∧ P2 ∧ P3` = false, inherited from P124 §3)

| Factor | Conclusion (recommendation only, pending the user's ruling, does not constitute a gate-table update) | Current state and evidence anchor (locating hint, the on-disk text governs) |
|---|---|---|
| P1 enforcement real hookup landed | **Does not hold** | The assembly identity pass-through half is in the repository (`internal/console/runtime_agent.go:71/:1522/:1660`, `internal/adapters/agent_runner_replay_dispatcher.go:50/:56/:212/:222`, `internal/chain/agent_runner_launcher.go:42`, `internal/adapters/agent_runner_pinned_cli.go:294/:306`), but Step 6b observation is still current-only and production has no selection face (`internal/console/cli.go:721` does not set `Identity`) ⇒ P1 does not hold as a whole |
| P2 proof that the S1 same-identity constant refusal is lifted | **Does not hold** | The identity-aware guard precheck half has been measured by a restricted-token test (0 rights + nil; granting a single `Everyone (OI)(CI)W` ACE on the policy directory yields REFUSED — not a per-right enumeration, cannot be extrapolated to the dedicated ACL provisioning face), but "Step 6b passes + real dispatch" is structurally unreachable on both platforms: `docs/CONTRACTS.md:231` requires protocol first in a later sub-slice, Windows `internal/adapters/agent_runner_replay_store.go:382/:386-387` + `agent_runner_replay_store_windows.go:5-8` refuses the first dispatch with `PublicationDurability=unproven`, `internal/guard/process_linux.go:63-69` refuses non-current; production has no identity selection face; this slice submitted no run, 0 permits, no run directory |
| P3 seven acceptance items | **Does not hold** | ① passed; ② R-1; ③–⑦ structurally not executable (see §4.2) |

Predicate conjunction result: `P1 ∧ P2 ∧ P3` = **false** ⇒ **recommend maintaining blocked** (recommendation only, pending the user's ruling, does not constitute a gate-table update).

### 4.2 Seven-item caliber table (inherited from the P124 §4 four-column current state, transcribed item by item; unexecuted items attributed fail-closed)

| # | Item | Current state (measured reading) | Verdict (recommendation caliber) | Evidence anchor |
|---|---|---|---|---|
| ① | host-auth `ai check` | Windows local host direct connection; all five prechecks green; EXIT=0, ok=true, status=available, requestsUsed=1, DURATION_MS=19985, profileConfigHash=`sha256:a718e384...379a67c` (consistent with P112 C1-r2/P121); `availability.json` SHA256=`251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE`, 597 B; probes 1/20, 19 remaining | **Passed** (availability face only) | P124 §4 ① row; `03-run/availability.json` |
| ② | secret/BYOK confinement and injection | All five keys `PRESENT=False`; `ProofRail` MATCHES=0 | **R-1 not executable** (availability does not substitute for a confinement conclusion) | P124 §4 ② row; `03-byok/00-byok-credential-recheck.txt` |
| ③ | host-auth `prfrail run` end-to-end | Step 6b freeze precedes the Step 8 engine — P121 anchors `runtime_agent.go:376`/`:465`, P124 §4 anchors `:380`/`:499`; `observeDomain` is still the current wrapper; production has no selection face; even if wired, the Windows `RecordRequest` durability gate refuses first; 0 permits, no run directory | **Structurally not executable (fail-closed)**, not written as passed | P124 §4 ③ row; `internal/console/cli.go:721`; `agent_runner_policy.go:768/:775/:986/:987` |
| ④ | three-state injection | No run, no artifacts; attribution as in ③ | **Structurally not executable** | P124 §4 ④ row |
| ⑤ | metering verifiable | No `usage.json`; the `ai check` metering does not substitute for the run-level contract | **Structurally not executable** | P124 §4 ⑤ row |
| ⑥ | matrix comparison | No real argv; the narrow substitute is registered only and not judged passed | **Structurally not executable** | P124 §4 ⑥ row |
| ⑦ | three negative cases | Needs an in-flight run; KL-4 unobserved, the substitution premise does not hold | **Structurally not executable** | P124 §4 ⑦ row |

### 4.3 Four-counterexample table (inherited from P124 §5; elevated dedicated two legs UNCOVERED/pending, caliber quoted, no retest)

| Counterexample | Current state | Verdict and note | Evidence anchor |
|---|---|---|---|
| ① conservation | Non-elevated restricted face 2/2 PASS (`03-ce/ce1/ce1-restricted-conservation.raw`); the elevated dedicated face (`TestP116AclRehearsalWindows`, `TestManagedPolicyProofRefusedForDedicatedSubjectWindows`) has its command package ready and is **UNCOVERED/pending** (awaits user execution and return, no false PASS); zero dispatch fixed by the structural face (Step 6b precedes Step 8 + no committed run / 0 permits); the side evidence does not cover the dedicated ACL provisioning face | Non-elevated face holds; elevated face **UNCOVERED** (quoting P124 §5/§17 caliber, no retest, not written PASS) | P124 §5 ① row; `03-ce/ce1/ce1-restricted-conservation.raw`; `05-elevated/run-elevated.ps1` |
| ② identity regression | Non-elevated 30 PASS / 2 elevated-only SKIP; `TestStartManagedDedicatedNeverFallsBackWindows` PASS; P123 7/7 PASS; never falls back; elevated A1 two legs UNCOVERED/pending | Holds (non-elevated face; elevated face UNCOVERED) | P124 §5 ② row; `03-ce/ce2/*.raw` |
| ③ S1 same-identity control | name/handle both forms REFUSED; policy directory and parent directory each 5 mutation rights; same-instance rerun digest byte-identical `sha256:4185ae84...55694`; cross-instance digest byte-identity **structurally infeasible** (the observation line carries the FileID, ce3-03 root-cause file `internal/adapters/agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849`) | Per P124 ruling b caliber: **criterion = same-instance determinism + constant refusal reason** (candidate topic ③ continues); the P114 §4 text is a historical reference only with an added note (prevents misreading of two coexisting calibers); the P112 frozen value `sha256:3bc7b850...7fe5eb` is a historical record only | P124 §5 ③ row; `03-ce/ce3/ce3-03-digest-root-cause.md` |
| ④ platform equivalence | All Windows local-host face; no VM evidence; no pre-commit CI evidence; Linux is only a `GOOS=linux` vet/build compile face; quotes `docs/CONTRACTS.md:228` | Holds (no cross-host equivalence claim) | P124 §5 ④ row; `03-ce/ce4/ce4-platform-check.md` |

### 4.4 Four overturn condition table (inherited from P124 §6; all four unhit)

| # | Overturn condition (P114 §4) | Check conclusion | Anchor |
|---|---|---|---|
| ① | The managed process actually runs under the operator token | **Not applicable**: this slice has zero dispatch and no running managed process; the identity-aware entry binds spec/token, no evidence of a fallback release | P124 §6 ① |
| ② | guard observation judges the operator token yet returns nil | **No triggering evidence**: Step 6b is still the current wrapper; no operator token observed being judged nil | P124 §6 ② |
| ③ | REFUSED after ACL provisioning with irreproducible attribution | **No triggering evidence**: restricted sealed domain ACCEPT; a single ACE yields REFUSED; S1 both forms REFUSED with constant refusal reason | P124 §6 ③ |
| ④ | Step 6b passes but any of the seven-item caliber is not executable | **Premise does not hold**: Step 6b was not executed — structurally not reached, not a run failure | P124 §6 ④ |

Conclusion: all four unhit ⇒ does not constitute an assertion overturn ⇒ **recommend maintaining blocked** (recommendation only, pending the user's ruling, does not constitute a gate-table update).

### 4.5 Three unlock-path gaps (inherited from P124 §7)

| # | Gap | Fact and anchor (locating hint, the on-disk text governs) | Disposal form |
|---|---|---|---|
| ① | production selection face | `prfrail run` has no entry that sets `AgentRunnerCLIOptions.Identity` (`internal/console/cli.go:721` is the zero value current); P123 R-2 already accepted this gap | The user must rule whether to reopen P123 R-2 and design the production selection face (CLI flag / configuration face); **must be bundled with ②③**, otherwise filling the selection face alone does not advance P2 |
| ② | Step 6b identity-aware observation hookup | `internal/console/agent_runner_policy.go:768/:775/:986/:987` is still the current wrapper; the identity observation domain `:1` is declared only and not hooked up; `docs/CONTRACTS.md:231` states explicitly that the hookup is defined first by a later sub-slice protocol | The protocol first defines the identity observation domain hookup (frozen anchor assembly and revalidation, managed token source/lifecycle and ACL provisioning discipline) |
| ③ | Windows `RecordRequest` durability upgrade | `internal/adapters/agent_runner_replay_store.go:382/:386-387` refuses the first dispatch when `PublicationDurability=unproven` (`agent_runner_replay_store_windows.go:5-8`); Linux has durability but a non-current identity is refused (`internal/guard/process_linux.go:63-69`) | The protocol first revises the publication durability clause / upgrade path |

> The disposal form of all three gaps is a recommendation only, pending the user's ruling, does not constitute a gate-table update; this slice does not launch a slice and does not modify contracts by itself.

### 4.6 Protocol-first sub-slice launch recommendation (advice state, this slice does not launch a slice)

- **Recommendation**: launch a separate protocol-first sub-slice, name candidate `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` (recommendation only, pending the user's ruling, does not constitute a gate-table update).
- Scope (advice): CONTRACTS identity observation domain hookup + publication durability upgrade path + production selection face boundary (covering the bundle of the three gaps in §4.5).
- Exit criterion (advice): contract revision approved + an implementable task breakdown.
- Follow-up path (advice): land the three gaps in an independent implementation slice → the next S-G8 revalidation → the S2 post-reassessment afterwards.
- Note: all of the above is in advice state and constitutes no contract change or gate-table change; this slice did not modify `docs/CONTRACTS{,_EN}.md`.

## 5 Candidate-topic remainder disposal advice

> **Form = "pending the user's ruling: launch a slice or merge into a later governance slice", this slice does not self-judge; all of the following is a recommendation only, pending the user's ruling, does not constitute a gate-table update.**

| Topic | Current-state source | Advice (pending the user's ruling: launch a slice or merge into a later governance slice) |
|---|---|---|
| Script-means judgement (the boundary between orchestrator read-only queries and mechanical transforms versus semantic authoring) | P122 §7 topic ②; v105 §4/§6 candidate-topic remainder | Recommended to be fixed as a directive clause (with an enumerated closed set); whether to launch a slice or merge into a later governance slice is for the user to rule; this slice does not push it and does not change the directive |
| Flash 1214 ①⑤ controlled assessment (controlled assessment of the Flash orchestrator versus V4 Pro 1+1) | v105 §4/§6 candidate-topic remainder | Recommended as a controlled-assessment item; whether to launch a slice or merge into a later governance slice is for the user to rule; this slice issues no assessment conclusion |
| (Historical continuation) Counterexample ③ cross-instance digest caliber fix (topic ③) | P122 §7 topic ③; P124 ruling b | The caliber is already executed per P124 ruling b (same-instance determinism + constant refusal reason); whether to merge into the §4.6 protocol-first sub-slice scope is for the user to rule |

## 6 Gate-table zero-change proof

The two gate-table files are referenced read-only, zero rewrite; the mechanical readings of this slice at the ⑨ point are as follows.

### 6.1 Readings of the two gate-table files (actually read at the ⑨ point)

| File | SHA256 | Bytes | LF count |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | LF count 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | LF count 76 |

### 6.2 Five mechanical evidence items

1. **Commit-scope declaration**: this slice's `artifacts` list (§13) does not contain `docs/validation/s1-exit.md` or `docs/validation/s1-exit_EN.md`; both paths appear in this chapter and §10 only in negative form.
2. **Empty diff**: `git diff` and `git diff --cached` both output nothing for the two paths (evidence file `05-gates/08-gate-table-zero-change.txt`).
3. **name-only / numstat free of both paths**: `git diff --name-only` and `git diff --numstat` both do not contain `docs/validation/s1-exit.md` or `docs/validation/s1-exit_EN.md`.
4. **SHA256 and LF count identical before and after**: the SHA256, byte count and LF count of the two files are equal between the step 0 baseline and the ⑨ point; and they match the reference values recorded in P122 §8 (CN `07864149…E20A4FC`, EN `6CF72DCA…B4339C8A`).
5. **Boundary no-touch list**: the two gate-table files are listed in this slice's boundary no-touch list (§10), and a mechanical re-read before ⑧b confirmed no change; the gate-table status rows are referenced read-only, zero rewrite.

### 6.3 Gate-table current state read-only reference (not rewritten)

- S-G1 row: criterion = "the CLI can really start an admitted AI candidate and bill it", status = not passed (Q2=(a) criterion literal), basis = P76 §4; ADR-046 (`docs/validation/s1-exit.md` gate-table row read-only; `docs/t027/CHECKLIST_v105.md` §4 tier-1 row read-only).
- S-G8 row: criterion = "the supervised path can run end-to-end under a real CLI and a real candidate", status = blocked (basis chain P75 A2 / ADR-045, P76 §6, P108–P111 unchanged, P112 direction 2 close-out, P121 predicate false, P122 reassessment advice, P123 P1 assembly half hooked up, P124 predicate false).
- This slice's conclusion: both gates are recommended to keep their current state ⇒ the gate table needs no change at all (recommendation only, pending the user's ruling, does not constitute a gate-table update).

## 7 Review-chain record

> See the artifacts under the evidence package `04-reviews/`; results are summarized when ⑧a is finalized.

| Stage | Role | Carrier / model | Quota | Status |
|---|---|---|---|---|
| ① reassessment plan | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | See the `04-reviews/` artifact (`DESIGN: FINDINGS` already due; whether to add a read is summarized at ⑧a) |
| Stop-1 ruling | User | — | — | Ruled (all five items a–e adopted, §2) |
| ③ fact check | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | dispatched ≥1 | See `04-reviews/` and `03-verify/03-tester-report.md` |
| ⑤ pre-review | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | See the artifacts under the evidence package `04-reviews/` |
| ⑥ independent scan | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | See the artifacts under the evidence package `04-reviews/` |
| Blind review | `independent-reviewer` | `GPT-5.3-Codex (copilot)` standard tier | 1 (no list attached, before ⑦) | See the evidence package `04-reviews/07-blind-review.md` |
| ⑦ main read | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max deep tier | 1+3 | See the artifacts under the evidence package `04-reviews/` |
| ⑦ cross | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1 (same loop) | See the evidence package `04-reviews/07-cross-review-neon.md` |
| GLM batch assist | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×3 (criteria chain / bilingual mirror / ledger and snapshot consistency) | See the artifacts under the evidence package `04-reviews/` |
| ⑧ documentation | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | dispatched | This report pair and evidence package migrated in; CN/EN sentence-by-sentence mirror |

**Review-chain evidence form**: the final message of each stage is archived verbatim under the evidence package `04-reviews/`; the orchestrator does not rewrite it. The result summary is completed when ⑧a is finalized; this chapter does not pre-write a conclusion line.

## 8 Metering and accounting

| Item | Reading |
|---|---|
| Probes | **0** (pure assessment docs-only, no real external call; quota 20, unused in this slice) |
| BYOK | Not supplied, not applicable (zero external calls) |
| Review quota (per start-of-slice caliber) | ①⑤ 1+1 · ⑥ ≤3 · ⑦ main read 1+3 · ⑦ cross 1 (same loop) · blind review 1 (counted separately +1) · GLM ×3 |
| ③ | Dispatched (G7-g fact check) |
| ② | **Not dispatched** (zero implementation; recorded truthfully in the ledger/report) |
| R / D | **R = 0, D = 0** |
| Environment | No VM, no proxy, no elevated leg |
| Pilot / deferral | Not a pilot, no deferral (ADR-051 dual track ①; registration position 33 unchanged) |
| Commit authorization | Stopping at ⑩ to report the "2 commits + 2 pushes" authorization (origin SSH only, never gitee; this slice did not execute) |

## 9 Mechanical readings and gates

| Item | Reading |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849` |
| Three scopes (⑨ final values) | All `TOTAL_FAIL=0`; item-by-item final values in the evidence package `05-gates/09-gate-readings.txt` |
| Step 0 baseline | `TOTAL_FAIL=0`, changed=0 (evidence package `05-gates/` baseline artifact) |
| G3(a) bilingual symmetry | Report pair, ledger pair, DEV_PLAN pair line-by-line mirrored (all six shapes equal; final values in the ⑨ gate readings) |
| G4b | `unknown=[]` (rewrite evasion, whitelist not expanded) |
| G7-b / G7-f / G7-g | All see the ⑨ final values (artifact rows parseable, fences compliant, ③ dispatch row hit) |
| G8-a / G8-b | Evidence package MANIFEST and SHA256SUMS recomputed in the same round, self-consistent (see the ⑨ final values) |
| Local verification | `go build ./...`, `go vet ./...`, `go test ./...`, `npm --prefix tools/contracts test` all green (final values in the ⑨ readings) |

## 10 Boundary no-touch declaration

- **Zero gate table**: `docs/validation/s1-exit{,_EN}.md` zero change; no gate unlock is claimed (recommendation only, pending the user's ruling, does not constitute a gate-table update).
- **Zero directive**: `docs/DELIVERY_DIRECTIVE{,_EN}.md` zero change, version still v1.96; no new ADR / OB / DR.
- **Zero contract**: `docs/CONTRACTS{,_EN}.md` zero change (the protocol-first sub-slice is a launch recommendation only).
- **Zero schema**: `schemas/` and contract fixtures zero change.
- **Zero probes / zero VM / zero proxy**; no elevated leg.
- **P112–P124 frozen artifacts zero change**: including the report pair, evidence packages and ledger completion records.
- **`tmp/P124-S2-SG8-REVALIDATION-2` retained** (§17 ⑧c retention rule, not cleaned, not migrated).
- **sessbridge repository zero change** (the other root of the multi-root workspace).
- The closed set of this slice's temporary files = `tmp/P125-S2-GATE-REASSESSMENT/` (cleaned per the closed set at the ⑧c stage).

## 11 ⑧a self-check

1. **Evidence form fixed**: yes — the report pair and evidence package (MANIFEST.md + SHA256SUMS.txt recomputed in the same round) paths are fixed, readings are actually read at the ⑨ point, no estimate substitutes for a reading.
2. **Full coverage of recommendation-sentence marking**: yes — the verdict and launch sentences in §1/§3/§4/§5/§6.3 all carry the "recommendation only, pending the user's ruling, does not constitute a gate-table update" mark (the global note is placed at the top separately).
3. **Unexecuted items fail-closed**: yes — seven-item caliber ②–⑦ all carry their unexecuted attribution (R-1 / structurally not executable), the elevated dedicated two legs are written UNCOVERED/pending, none passed off as passed; the `ai check` availability is not expressed as run-level evidence.
4. **Bilingual mirror**: the CN/EN sentence-by-sentence alignment check is executed at ⑧b (this chapter is only the CN drafting self-check; the EN mirror and six-shape verification see the ⑧b results).

## 12 Commit and CI (§11.2 backfill slot)

This chapter is the §11.2 backfill slot. This slice stops at ⑩ to report for authorization (2 commits + 2 pushes: main commit + §11.2 backfill, origin SSH only, never gitee); the commit and CI facts are filled in by the backfill commit after authorization.

## 13 Change list (artifacts)

```artifacts
docs/validation/s2-gate-reassessment.md	repo
docs/validation/s2-gate-reassessment_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/input-list.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/01-plan/01-reassessment-plan.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/03-verify/03-tester-report.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/09-gate-readings.txt	repo
```

> Note: the final file names and counts of the artifacts under `04-reviews/` in the evidence package follow the actual directory listing and MANIFEST after the ⑧a finalization migration; the list above is the confirmed artifact baseline names.

## 14 Dispatch record

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① reassessment plan | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | Filled after mechanical read at the ⑩ receipt |
| ② implementation | (not dispatched — zero implementation) | — | Not dispatched (ledger/report record) | Filled after mechanical read at the ⑩ receipt |
| ③ fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: see `03-verify/03-tester-report.md` | Filled after mechanical read at the ⑩ receipt |
| GLM batch assist 1–3 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH: see the `04-reviews/` artifact | Filled after mechanical read at the ⑩ receipt |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: see the `04-reviews/` artifact | Filled after mechanical read at the ⑩ receipt |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: see the `04-reviews/` artifact | Filled after mechanical read at the ⑩ receipt |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` standard tier | BLIND REVIEW: see `04-reviews/07-blind-review.md` | Filled after mechanical read at the ⑩ receipt |
| ⑦ main read | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | FINAL/RE-REVIEW: see `04-reviews/07-final-review-sol-r1.md` | Filled after mechanical read at the ⑩ receipt |
| ⑦ cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: see `04-reviews/07-cross-review-neon.md` | Filled after mechanical read at the ⑩ receipt |
| ⑧ documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | This report pair and evidence package migrated in | Filled after mechanical read at the ⑩ receipt |

> The final conclusion line of the conclusion column and the transcript offset are filled after the mechanical read at the ⑩ receipt; this slice stops at ⑩ to report for authorization (2 commits + 2 pushes, origin SSH only, never gitee).

DOCS: DONE