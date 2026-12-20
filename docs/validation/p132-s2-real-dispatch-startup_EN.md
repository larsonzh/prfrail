# P132 Report: S2-REAL-DISPATCH-STARTUP (real-candidate assembly start-up · assessment-type docs-only · stopped at ⑩, not committed)

- Slice: `S2-REAL-DISPATCH-STARTUP` (P132; source = v112 snapshot §4/§6 "next item = pending user naming" + user naming on 2026-12-20) · classification [SLICE] · assessment-type docs-only · size S · low risk (does not touch production code / machine state / contracts; same class as P114 / P122)
- Date: 2026-12-20 · master = `DeepSeek V4.1 Flash (deepseek)` High one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `e50906e` · directive v1.99 (not bumped) · SELFTEST 849/849 · three scopes measured before edits `TOTAL_FAIL=0` (tree / index changed=0, ci changed=2)
- Role chain: ①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② not dispatched (zero implementation, recorded truthfully in ledger / report) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` mandatory ≥1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · blind review `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 (mandatory, touches "identity" semantics, before ⑦, no checklist, +1 separately) · ⑦ `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1+1 (option A; §7.5 "S tier / document type" row) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM batch assist `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · probes 0 · non-pilot, no deferral (ADR-051 dual-track ①) · K3.1 Pro not dispatched; Sol / Neon not enabled
- Environment: Windows host, no Ubuntu VM, no network proxy, probes 0, no elevated leg
- Bounds: zero implementation, zero contracts, zero gate table, zero directive change, zero schema, zero S-G assertion rewrite; no self unlock; stopped at ⑩ reporting the "2 commit + 2 push" authorization (not committed)

> **Global caliber note**: all conclusions and plan sentences in this report are advisory or transcripts of the user's ruling (stop point 1 was ruled by the user on 2026-12-20); line anchors are positioning hints only, disk text prevails; unexecuted items are attributed fail-closed and never passed off as passing.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | Assessment docs-only; zero implementation, zero contracts, zero gate table, zero directive change, zero schema, zero S-G assertion rewrite; ② not dispatched (zero implementation); probes 0; non-pilot, no deferral |
| Three sub-items | ① production selection surface enablement scope (`cli.go` zero change, production construction keeps zero value `current`; command surface / flag surface not added in this slice; enablement surface handed to A2/A3 and re-ruled then); ② BYOK provisioning execution plan (P114 direction 1 selection: A1 first / A2 fallback + B1 host-auth leg; three-stage order ACL provisioning → admission proof → clearing P127 prerequisite ②; P116 four reuse calibers); ③ real dispatch pilot caliber (conditional definition: permit claim + R publication + completed six distinct facts + auditable billing; rollback surface = ACL paired + baseline zero difference; fallback state = S1 current refusal state) |
| Sub-item 3 break-loop path | User ruling = b: separate independent protocol / assessment pre-slice (durability evidence production (A7 precedent form) + resolver wiring + ③ to `proven`), not merged into A2; main-line order = A2 (provisioning / admission implementation) → durability pre-slice → A3 (real dispatch pilot candidate, including production selection surface enablement form re-ruling) |
| `[PILOT]` dual-track | not named in this slice; single-track pilot candidate deferred until the relevant slice starts, to be ruled by the user per ADR-051 dual-track ① + §12.1 metrics; this slice's plan keeps candidate suggestions only, not a commitment |
| Stop point 1 | ruled by the user 2026-12-20 (all five adopted, a includes ⑦ option A); D = 1 (step 0 violation modified the frozen snapshot `docs/t027/CHECKLIST_v112.md`, restored via `git restore`) |
| Gate table handling | zero gate-table change (`docs/validation/s1-exit{,_EN}.md` read-only cited, zero rewrite); no gate unlock claim, no self S-G ruling |
| Environment / probes | Windows host, no VM, no proxy, probes 0, no elevated leg; elevated leg cites the P124 post-return final-state caliber (not re-run) |
| Closure | stop at ⑩ reporting the "2 commit + 2 push" authorization (main commit + directive §11.2 backfill commit, origin SSH only, never gitee); this slice did not commit or push |

## 2 Stop point 1 ruling transcript

| Candidate | Ruling (user 2026-12-20) |
|---|---|
| a three sub-items + ⑦ tier two options | adopted: sub-item 1 = `cli.go` zero change, production construction keeps zero value current, command surface / flag surface not added in this slice, enablement surface handed to A2/A3 with form re-ruling then (including re-ruling after ADR-053 a-i prerequisite changes and the ADR-052 ③ conflict-resolution obligation); sub-item 2 = P114 direction 1 selection (A1 first, A2 fallback, B1 host-auth leg) + three-stage order (ACL provisioning → admission proof → clearing P127 ②, necessary not sufficient, no unlock claim) + P116 four reuse calibers; sub-item 3 = conditional pilot caliber (permit claim + R publication + completed six distinct facts + auditable billing; rollback surface = ACL paired + baseline zero difference; fallback state = S1 current refusal state); ⑦ = option A (`GPT-5.3-Codex (copilot)` regular tier 1+1; §7.5 "S tier / document type" row; set once before start, never upgraded) |
| Sub-item 3 break-loop path | ruling b: separate independent protocol / assessment pre-slice (duty = durability evidence production (A7 precedent form) + resolver wiring + ③ to `proven`), not merged into A2; new slice number and name determined by the follow-up start-up message in ledger order; main-line order adjusted to A2 (provisioning / admission implementation) → durability pre-slice → A3 (real dispatch pilot candidate, including production selection surface enablement form re-ruling) |
| `[PILOT]` naming | not named in this slice: the single-track pilot candidate is deferred until the relevant slice starts and is ruled by the user per ADR-051 dual-track ① + §12.1 metrics; this slice's plan keeps candidate suggestions only and must not be a commitment |
| b / c / d / e | b adopted (bilingual conservation: six shapes equal + numstat symmetry + G4b rewording avoidance + G6-4 avoidance); c adopted (blast radius and doc sync: DEV_PLAN P1.9 P132 entry (§1.8.2), ADR next number ADR-058 as needed, gate table `s1-exit{,_EN}.md` zero-change declaration); d confirmed (Windows host, no VM / proxy, probes 0, no elevated leg); e confirmed (non-pilot, no deferral; ⑦ locked option A; blind review mandatory 1 ("identity" trigger word, +1 separately, does not advance the window); K3.1 Pro not dispatched; Sol / Neon not enabled) |
| Elevated leg and stop-and-report | elevated-leg caliber confirmed (executor = user, P117 / P124 form; this slice cites P124 post-return final state, not re-run; BYOK five-key secret leg first = P114 ruling a); stop-and-report clause confirmed (any ruling touching directive v1.99 / CONTRACTS / schemas / fixtures 157 / `tools/gates/**` verbal surface ⇒ stop and report immediately; this plan is not a gate-table update or unlock claim) |
| Plan anchor correction | `PublicationDurabilityFor` is defined at `internal/adapters/agent_runner_replay_store.go:88`; `internal/adapters/agent_runner_replay_store_windows.go` function `:10-12`; the comment is `:7-9` per disk measurement (the user ruling parenthetical says `:5-10`, the difference is recorded truthfully in §11) |
| Violation handling | in step 0 `docs/t027/CHECKLIST_v112.md` was modified (numstat 3/3) ⇒ immediately `git restore` to the `e50906e` original; `git diff` empty; recorded as D = 1 (violating the do-not-touch list, modifying a frozen snapshot; no self-exemption); the restore does not authorize "v112 modifiable" |

## 3 Plan three sub-items (final)

### 3.1 Production selection surface enablement scope

- **`cli.go` zero change**: production construction keeps zero value `current` (`internal/console/cli.go:721-722` has the `AgentCLI: AgentRunnerCLIOptions{` literal without an `Identity` field); this slice adds no command surface / flag surface.
- **Enablement boundary = the landed C1 gate + pipeline**: `internal/console/agent_runner_identity_selection.go:16` sentinel `ErrAgentRunnerIdentitySelectionRefused`; `internal/console/runtime_agent.go:220` call site `agentRunnerValidateIdentitySelection(options.AgentCLI.Identity, runtime.GOOS)`; non-current selections are evaluated item by item against the three prerequisites, missing lists concatenated in fixed order, refusal before Step 0, zero footprint, no silent downgrade, never fall back to current (P127 §3.1 / §3.2 C1).
- **Contract anchors**: CONTRACTS C1 CN `:239` / EN `:233`; ADR-052 ③ / ADR-053 a-i prerequisite = the three prerequisites are always false on this host (a refusing flag would mislead UX); that prerequisite may change once A2 lands ② and A3 lands ③ ⇒ the enablement surface form is handed to A2/A3 stop point 1 for re-ruling.

### 3.2 BYOK provisioning execution plan

- **Selection**: inherits P114 direction 1 (A primary: A1 dedicated local account first, A2 fallback; B1 carries the host-auth leg and hardening layer; C Linux comparison only; BYOK secret leg first).
- **Three-stage execution order**: ① ACL provisioning (four-slot deny matrix actually applied; paired apply / revert + baseline) → ② admission proof (guard per-slot per-right observation + `:1` identity observation domain digest sealing; A5 criterion = target SID + the same bound managed token + applicable mutation rights all refused; `REFUSED` because a mutation right was found is refusal evidence only, never admission evidence, CONTRACTS A5 CN `:237`) → ③ clearing P127 prerequisite ② (structural true, per the admission proof persisted). After ③, C1 three prerequisites = true / true / false ⇒ the gate still refuses non-current (prerequisite ③ durability `proven` still false) ⇒ ② is necessary not sufficient, no unlock claim.
- **P116 asset four reuse calibers**: (a) icacls merge rewrite root cause — `/grant *SID:M` against an explicit deny for the same SID is a merge rewrite (directory `0xD0146→0xC0040`, file `0xD0116→0xC0000`) ⇒ deny must not be assumed to survive in front of the subject authorized to rewrite the ACL; the enforcement point = guard frozen observation (`docs/validation/validation-report-P117.md:21` / `:100`); (b) four-slot deny matrix + inheritance discipline (run root deny has no `(OI)(CI)` at its own level, policy directory carries `(OI)(CI)`, artifact / anchor explicit, workspace explicit allow `(OI)(CI)M`; deny right sets map item by item to mutation rights, excluding traverse / read, P116 `01-arch/01-arch-design.md` §2.1 / §2.2); (c) P117 / P118 DACL existence-equivalence determination (based on existence + DACL existence equivalence + explicit DACL, full descriptor differences downgraded to `rawDiffLines`, no full-SDDL text identity comparison); (d) pairing discipline + idempotence (two applies byte-identical) + exact inverse (`restoral: zero-difference`) + residual zero four classes (P116 `mechanics-smoke.txt`).
- **Validation surface**: rehearsal tree first → real tree provisioning → provisioning error injection ⇒ guard refuses; four slots observed 0 rights + digest non-empty; BYOK leg = five keys `PRESENT=True` + `ProofRail` `MATCHES>0` (contrast P124 §4 ② current all False / 0); elevated leg cites the P124 post-return final-state caliber, not re-run (P131 §5.5).

### 3.3 Real dispatch pilot caliber (conditional)

- **Measurable definition**: under the managed identity, a single requestId end-to-end closure with a fully decodable evidence chain — ① permit claim (`Unused→Claimed`, linearization point = marker file `O_CREATE|O_EXCL`+Sync, CONTRACTS `:184`; Sandbox check precedes permit claim, refusal consumes no quota, `:352-354`); ② R publication (`RecordRequest` returns `first-dispatch`, launch-intent→identity two-file protocol); ③ completed (terminal-intent → settlement → C → terminal-closure chain + six frozen facts distinct, reconstructable via `evidence[2..7]`, `usage.json` strict JSON decode, any gap ⇒ uncertain and not completed, CONTRACTS A5 / A6 `:267-269`); ④ billing record (`usage.json` strict decode + settlement entries embed R / C recordHash for audit; `ai check` metering does not replace the run-level contract, P125 §3.3).
- **Rollback surface**: ACL paired apply / revert + baseline zero difference; fallback state = S1 current refusal state (security not lowered, availability unchanged, P122 §6); run directory isolated per requestId + residual zero four classes; R / C replay rules (a final R never launches).
- **Structural blocker and break-loop**: the pilot positive surface on the Windows host is blocked by C1 prerequisite ③ (`PublicationDurabilityFor` is defined at `internal/adapters/agent_runner_replay_store.go:88`; `agent_runner_replay_store_windows.go:10-12` `replayStorePublicationDurability` always calls with the empty evidence set ⇒ always `unproven`); B1 upgrade prerequisites require real (platform × premise) evidence + a per-round recomputable allowed set + no attributable counterexample (P126 §3.2 B1). The break-loop path ruled by the user is **b: separate independent protocol / assessment pre-slice** (durability evidence production + resolver wiring + ③ to `proven`), not merged into A2.

## 4 Subsequent slice order and handoff surface (advisory, pending user naming)

| Order | Slice | Scope (candidate) | Acceptance assertion (candidate) |
|---|---|---|---|
| 1 | A2 (provisioning / admission implementation slice, candidate name `S2-BYOK-ACL-ADMISSION`) | reuse the P116 single ACL write path, four-slot deny applied, admission proof collection, BYOK five-key provisioning, clearing P127 ② | apply idempotence / revert exact inverse / residual zero four classes / four slots observed 0 rights + `:1` digest sealed / five keys PRESENT + MATCHES>0 / ② structural true persisted |
| 2 | Durability pre-slice (separate independent protocol / assessment pre-slice) | durability evidence production (A7 precedent form) + resolver wiring + ③ to `proven` | evidence three elements + per-round recomputable allowed set + no attributable counterexample; only lifts the record-class refusal it covers, never extrapolates |
| 3 | A3 (real dispatch pilot candidate, candidate name `S2-REAL-DISPATCH-PILOT`) | production selection surface enablement form re-ruling, managed-identity real run, permit / R / launch / terminal / usage full-chain evidence, paired rollback; `[PILOT]` or not is ruled by the user at that slice's start | permit Claimed linearization, R `first-dispatch`, completed + six distinct facts, usage strict decode + auditable settlement, rollback residual zero; produces S-G1 / S-G8 revalidation inputs (P122 §4) |

- Common hard boundary for the three slices / pre-slice: directive v1.99, CONTRACTS (unless protocol-first), schemas / fixtures (157), `tools/gates/**`, gate table `s1-exit{,_EN}.md` zero change.

## 5 Gate-table zero-change proof

| File | SHA256 | Bytes | LF count |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | 76 |

Five mechanical evidences: ① this slice's `artifacts` list excludes both paths; ② `git diff` and `git diff --cached` output for both paths are empty (⑨ writes `05-gates/gate-table-zero-change.txt`); ③ `git diff --name-only` and `git diff --numstat` exclude both paths; ④ ⑨ recomputes SHA256 / bytes / LF identity against the fixed baseline (original output at capture time); ⑤ both paths are in the §9 zero-touch list and re-read at ⑨.

## 6 Review chain record

| Stage | Role | Carrier / model | Quota | Result |
|---|---|---|---|---|
| ① architecture plan | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: FINDINGS` (7 items for ruling merged into stop point 1) |
| Stop point 1 ruling | User | — | — | ruled (2026-12-20, all five adopted; §2) |
| ③ fact check | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | mandatory ≥1 | `TEST: PASS WITH FINDINGS` (1 Low + 2 Info, see `03-verify/03-tester-report.md`) |
| ② implementation | — | — | not dispatched | not dispatched (zero implementation, recorded in ledger / report) |
| ⑤ pre-review r1 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH FIXES` (1 Low + 3 Info, rectified, see `04-reviews/05-pre-review-r1.md`) |
| ⑤ pre-review r2 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `RE-PREVIEW: PASS` (see `04-reviews/05-pre-review-r2.md`) |
| ⑥ independent scan r1 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: FINDINGS` (1 Medium: doc sync not landed ⇒ landed ADR-058 and DEV_PLAN entry) |
| ⑥ independent scan r2 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: PASS` |
| ⑥ independent scan r3 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: PASS` (format re-emission, see the fence below) |
| Blind review | `independent-reviewer` | `GPT-5.3-Codex (copilot)` regular tier | 1 (mandatory, before ⑦, no checklist) | `BLIND REVIEW: FINDINGS` (1 Medium + 1 Low, rectified, see `04-reviews/07-blind-review.md`) |
| ⑦ final review r1 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` regular tier | 1+1 | `FINAL REVIEW: PASS` (0 findings, 3 Info, see `04-reviews/07-final-review-codex-r1.md`) |
| GLM batch assist 1–3 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×3 | batch1 `FINDINGS` (confirms the ruled-inaccurate anchors) / batch2 `COMPLETE` / batch3 `FINDINGS` (1 Low rectified) |
| ⑧ documentation | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | dispatched | `DOCS: FINDINGS` (3 gaps handled, see `04-reviews/08-documenter.md`) |

> ⑥ independent scan r3 transcript (verbatim, not rewritten inside the fence):

```sixstage
## Section A 范围
INDEPENDENT SCAN: PASS
范围：复核 P132 切片磁盘基线及 r2 后未提交变更，不扩展至已停止的真实 dispatch。

## Section B 发现
无发现。

## Section C 证据与推理
磁盘仅有双语台账、报告与 P132 文档变动；未发现生产代码、契约或机器状态改动。报告明确停于 ⑩、未提交，门禁读数与分级界面一致。未发现应推翻 PASS 的新事实。

## Section D 可证伪性审计
若出现生产代码或契约改动、门禁失败、双语内容不对称、台账与报告矛盾，或提交后验证暴露差异，PASS 可证伪并改判。

## Section E 无法验证与推翻条件
未执行提交后 CI、真实 dispatch 或产物落盘验证；若要求落盘的证据包缺失且无法由报告替代，则应推翻本结论并转为 FINDINGS。

INDEPENDENT SCAN: PASS
```

## 7 Accounting and budget

| Item | Reading |
|---|---|
| Probes | **0** (pure assessment docs-only, no real external call) |
| Review quota (per start-up) | ①⑤ 1+1 · ⑥ ≤3 · blind review 1 (+1 separately) · ⑦ option A regular tier 1+1 · GLM ×3 · ⑧ dispatched |
| Cost audit | per the OB-161 companion item, six-field dispatch receipts are written each time under `06-dispatch-receipts/` (`{role, model, stage, startedAt, reason, retryOf}`) |
| ③ | dispatched (G7-g fact check) |
| ② | **not dispatched** (zero implementation; recorded truthfully in ledger / report) |
| R / D | **R = 0, D = 1** (D-1 step 0 violation modified the frozen snapshot `docs/t027/CHECKLIST_v112.md`, restored via `git restore`; non-temp-workdir discipline; see §11) |
| Environment | no VM, no proxy, no elevated leg |
| Pilot / deferral | non-pilot, no deferral (ADR-051 dual-track ①; slot 33 unchanged) |
| Commit authorization | stop at ⑩ reporting the "2 commit + 2 push" authorization (origin SSH only, never gitee; this slice did not execute) |

## 8 Mechanical readings and gates

| Item | Reading |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849` (read at step 0; ⑨ re-run writes to `05-gates/`) |
| Three scopes | pre-edit baseline `TOTAL_FAIL=0` (tree / index changed=0, ci changed=2); ⑨ final state re-run on the staged change set writes to `05-gates/` |
| G3(a) bilingual symmetry | report pair and ledger pair mirrored line by line (six shapes equal); numstat symmetric (⑨ final read) |
| G4b | `unknown=[]` (rewording avoidance, whitelist not widened; ⑨ re-read) |
| G7-b / G7-f / G7-g | ⑨ re-run confirmed on the staged change set |
| G8-a / G8-b | ⑧a finalization generates MANIFEST and SHA256SUMS in the same round; ⑨ recomputes |
| Local validation | written to `05-gates/local-validation.txt` after ⑨ |

## 9 Zero-touch boundary statement

- **Zero gate table**: `docs/validation/s1-exit{,_EN}.md` zero change; no gate unlock claim.
- **Zero directive change**: `docs/DELIVERY_DIRECTIVE{,_EN}.md` zero change (v1.99 untouched).
- **Zero contracts**: `docs/CONTRACTS{,_EN}.md` zero change.
- **Zero schema**: `schemas/` and contract fixtures (157) zero change; `tools/gates/**` criterion body zero change.
- **Zero probes / zero VM / zero proxy**; no elevated leg.
- **Frozen files zero change**: `docs/t027/CHECKLIST_v112{,_EN}.md` and earlier snapshots (step 0 violation restored, see §11), P124–P131 report pairs and evidence packs.
- **sessbridge repo zero change** (the other root of the multi-root workspace).
- This slice's temp workdir closed set = `tmp/P132-S2-REAL-DISPATCH-STARTUP/` (cleaned by closed set at ⑧c).

## 10 ⑧a self-check

1. **Cost table mechanical audit**: six-field dispatch receipts are written each time (OB-161 companion item); the summary is generated at ⑨ (`05-gates/receipt-audit.txt`).
2. **"Disposed" `file:line`**: ADR adds ADR-058 (decision record); no new OB / DR.
3. **Old-phrasing grep**: generated at ⑨ into `05-gates/old-phrasing-grep.txt`.
4. **Every ⑥ / ⑦ round Info / Low is in the report**: checklist `04-reviews/findings-index.md` (generated at ⑧a).
5. **Precedent prohibition check**: this slice cites only decision records (ADR-044 / 045 / 049 / 051 / 052 / 053 / 054) as factual baseline and does not use any exception clause marked "must not be a precedent" as an authorization basis.

## 11 Anomalies and fallback record

| ID | Item | Fact | Handling / evidence | Counted as D / R |
|---|---|---|---|---|
| D-1 | Step 0 violation modified the frozen snapshot | `docs/t027/CHECKLIST_v112.md` was modified (numstat 3/3, reverting three v112 amendment spots; the EN mirror was untouched) | user 2026-12-20 ruling: immediately `git restore` to the `e50906e` original; `git diff` empty; tree gate re-run `TOTAL_FAIL=0` after restore (`05-gates/restore-v112.txt`); no self-exemption | **D = 1** (non-temp-workdir discipline) |
| — | ③ findings | `TEST: PASS WITH FINDINGS` (1 Low + 2 Info) | Low-1 (`_windows.go` comment anchor parenthetical `:5-10` vs disk `:7-9` difference) recorded per disk text and disclosed truthfully; Info-1 (old plan anchors kept) corrected in this report body; Info-2 recorded | 0 |
| — | Plan line-anchor correction | user 2026-12-20 correction: `PublicationDurabilityFor` is defined at `agent_runner_replay_store.go:88`; `_windows.go` comment measured on disk `:7-9`, function `:10-12` | final report references corrected (§3.1 / §3.3) | 0 |
| — | ⑤ pre-review findings | `PRE-REVIEW: PASS WITH FIXES` (1 Low + 3 Info, r1) → r2 `RE-PREVIEW: PASS` | Low-1 ledger anchor alignment (fixed); Info-2/3/4 future landing actions closed at ⑧a/⑧b | 0 |
| — | ⑥ independent scan findings | r1 `FINDINGS` (Medium-1: DEV_PLAN P1.9 / ADR-058 not landed) → r2 `PASS` → r3 format re-emission `PASS` | landed ADR-058 and the DEV_PLAN P132 entry; sixstage fence transcribed from r3 (§6) | 0 |
| — | Blind review findings | `BLIND REVIEW: FINDINGS` (Medium-1: §12 push tense conflict; Low-1: ledger authorization-source "expected zero") | §12 changed to "planned two pushes"; ledger authorization source changed to "expected zero at start, ADR-058 registered as needed after stop point 1" (later backfilled per fact); see `04-reviews/07-blind-review.md` | 0 |
| — | ⑦ final review | r1 `FINAL REVIEW: PASS` (0 findings, 3 Info) | no rectification needed; ⑦ quota 1+1 used 1 read, 1 left unused, no round added | 0 |
| — | GLM batch assist | batch1 `FINDINGS` (confirms the ruled-inaccurate anchors) / batch2 `COMPLETE` (shapes equal) / batch3 `FINDINGS` (1 Low: ledger "expected zero" wording) | batch3 Low backfilled bilingually with the "actual: …" phrasing; batch1 agrees with the user ruling | 0 |

## 12 Commit and CI (directive §11.2 backfill slot)

- Both pushes in this slice go to origin only (SSH, never gitee); no action on gitee.
- Main commit (2026-12-20): `1149b87` (docs, 57 paths, +2620/−0) pushed to origin (SSH, not gitee); CI run `50609217006` both legs `success` (`Go ubuntu-latest` 2m52s / `Go windows-latest` 3m6s) — both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=57`, `TOTAL_FAIL=0`; package-level ok: ubuntu Test 15 packages + Race 6 packages, windows Test 15 packages, `FAIL` 0; ubuntu `Contract fixtures` npm test 4/4 (fail 0); conditional jobs skipped by design.
- Backfill (2026-12-20): this section is filled by the directive §11.2 docs-only backfill commit; the backfill commit's own CI run is an observation record only, no further commit is created.

## 13 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-briefing.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-baseline.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-ci.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-index.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-tree.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/03-verify/03-tester-report.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/03-verify/tester-findings-disposition.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/07-final-review-codex-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/08-documenter.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/findings-index.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-table-zero-change.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/local-validation.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/npm-contracts.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/old-phrasing-grep.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/receipt-audit.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/restore-v112.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/selftest-final.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/07-final-review-codex-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/08-documenter.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-glm/glm-batch1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-glm/glm-batch2.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-glm/glm-batch3.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/MANIFEST.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/SHA256SUMS.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/freedom-list.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/input-list.md	repo
docs/validation/p132-s2-real-dispatch-startup.md	repo
docs/validation/p132-s2-real-dispatch-startup_EN.md	repo
```

## 14 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① architecture plan | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | see `06-dispatch-receipts/01-proposal-r1.json` |
| ② implementation | (not dispatched — zero implementation) | — | not dispatched (ledger / report record) | not applicable (not dispatched) |
| ③ fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | see `06-dispatch-receipts/03-verify.json` |
| ⑤ pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | see `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑤ pre-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `RE-PREVIEW: PASS` | see `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ independent scan r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | see `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ independent scan r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | see `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ independent scan r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | see `06-dispatch-receipts/06-independent-scan-r3.json` |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: FINDINGS` | see `06-dispatch-receipts/07-blind-review.json` |
| ⑦ final review r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `FINAL REVIEW: PASS` | see `06-dispatch-receipts/07-final-review-codex-r1.json` |
| GLM batch assist 1–3 | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 `FINDINGS` / batch2 `COMPLETE` / batch3 `FINDINGS` | see `06-dispatch-receipts/06-glm-batch1..3.json` |
| ⑧ documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: FINDINGS` | see `06-dispatch-receipts/08-documenter.json` |
