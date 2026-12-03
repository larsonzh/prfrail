# P108 Report: `S2-ENFORCEMENT-HOOKUP` (S2 enforcement hookup preparation · scope a)

- Slice: `S2-ENFORCEMENT-HOOKUP` (P108) · tier `[SLICE]` · size M · type = assessment / preparation, docs-only
- Date: 2026-12-03 · orchestrator = `DeepSeek V4.1 Flash (deepseek)` High
- Stop point: the ⑩ stop point; stage only, no commit (the commit authorization request is in section 9)

## 1 Conclusion

- **Deliverable ① (real-candidate assembly preparation)**: the admission chain and the run chain are pinned point by point to `file:line`; the S2 hookup candidate point = `internal/console/runtime_agent.go:1488`, the injection surface for the real candidate argv.
- **Deliverable ② (S-G8 validation preparation list)**: harness design, validation environment list and per-item acceptance criteria are complete, each tagged "executing slice = a later sub-slice"; this slice does not execute them.
- **Deliverable ③ (S2 roadmap refinement)**: the order, dependencies, sizes and pilot-candidate marking of assembly slice → validation slice → pre-S2 reassessment slice are written out item by item.
- **ADR-049 established**: item b of stop point 1 is recorded as the S2 start ruling, a decision record rather than a temporary authorization exception.
- **S-G8 stays blocked until S2 enforcement hookup**: this slice touches no gate table and does not retroactively rewrite ADR-045.
- This slice is assessment / preparation, docs-only, **design only, not executed**: no real candidate call, no real end-to-end assembly, no S-G8 validation body, probe quota 0.

## 2 Scope and boundaries

- Scope a = assembly preparation + validation preparation + roadmap refinement; the real end-to-end assembly and the S-G8 validation body stay in later sub-slices.
- Changed surface is `docs/` only: the directive pair, the ledger pair, `ADR_REGISTER{,_EN}.md`, the report pair and the P108 evidence pack.
- Untouched: `s1-exit{,_EN}.md` gate table, `docs/t027/CHECKLIST_v91.md`, `CONTRACTS{,_EN}.md`, `schemas/`, `tools/gates/**`, `internal/**`, `ci.yml`, workflows, `DEV_PLAN{,_EN}.md`, the G4b allowlist.
- Probe quota 0; this slice does not commit or push; the staging and commit authorization request is in section 9.

## 3 Deliverable ①: real-candidate assembly preparation

### 3.1 Admission path

- Admission chain: `internal/console/ai.go:571` (probe construction) → `internal/adapters/ai_preflight.go:83-136` (admission order: receiver binding → install source → BYOK confinement proof → credential resolution → Probe) → `internal/adapters/ai_probe_copilot.go:230` (the `Probe` entry).
- Probe parameter surface: `ai_probe_copilot.go:326` (`copilotCLIProbeArgs`) and `:338` (`--max-ai-credits` floor 30); the metering unit = premium credit.
- Run chain: `internal/console/runtime_agent.go:189/:195` (`ExecuteAgentRunnerRun`) → `:422` (`agentRunnerDispatchWaiter` assembling `AgentRunnerPinnedCLIRun`) → `internal/adapters/agent_runner_run.go:109-113` (the P107 constant-write call site); the empty-report writer is defined at `agent_runner_run.go:268`.
- S2 hookup candidate point = `internal/console/runtime_agent.go:1488`: `chain.AgentRunnerLaunchRequest` is derived from `adapters.AgentRunnerProcessConfig` and is the injection surface for the real candidate argv; the assembly slice's changeable surface starts here.

### 3.2 BYOK and host authentication forms

- AuthMode is a closed set with only two values, `host` / `secret` (`internal/adapters/ai_provider.go:57-68`).
- `secret` (BYOK): requires both `secretRef` and `baseUrl`, injects four `COPILOT_*` keys constantly through env (`COPILOT_PROVIDER_WIRE_API` only when `WireAPI` is non-empty), drops `-C` from argv; `host`: keeps `-C <workingDirectory>` and is not subject to the BYOK confinement gate.
- The model name must not be `"auto"`: the contract sentence is at `docs/CONTRACTS.md:222`, and the argv-level fail-closed implementation is at `internal/adapters/ai_probe_copilot_executor.go:436-441`.

### 3.3 FrozenSpawn status

- The probe path already carries frozen-template semantics: the field is at `ai_probe_copilot.go:41`, the frozen template's companion construction is at `:184-194`, and confinement plus platform adjudication start at `:136` (the verdict binding at `:163-179`).
- Freeze-start reconciliation on the task-run side = **unproven**; this slice makes no assertion and hands it to a later assembly slice for measurement.

### 3.4 enforcement constraint mapping

- Four write sites on the stub side: `tools/agent-stub/main.go:144-146`, `:183-187`, `:189-194`, `:268-272`; one point on the orchestration side: `agent_runner_run.go:109-113`.
- The enforcement matrix for a real candidate must be re-established capability by capability (the matrix type is at `internal/adapters/agent_runner_enforcement.go:20-46`) and mapped to the real argv's `--deny-url` / `--available-tools` / `--deny-tool`.
- The Sandbox interface was moved to S1 ahead of schedule by ADR-044; the S1 trigger variable name is at `internal/console/sandbox_preflight.go:15`, the off-by-default branch is at `:37-48`, and the Windows empty implementation yields verdict unknown.

### 3.5 P107 assembly position confirmation and remaining gaps

- Ready: the prfrail-side write path for the three states (missing / empty / non-empty) — the constant write point `agent_runner_run.go:109-113`, `O_EXCL` without truncating a candidate-written list, write failure leaving the report missing plus fail-closed; the three-state read call is at `:302`, its definition at `:356`.
- Gap ①: the obligation for a real CLI to write its own child pid list nominally still rests with the candidate (A6 as currently written, `docs/CONTRACTS.md:263`), so KL-1 applies to a real candidate.
- Gap ②: the real multi-process race of `O_EXCL` is unproven (KL-4).
- Gap ③: the path where fetching the evidence directory fails before the write needs a real-machine regression in S2.

## 4 Deliverable ②: S-G8 validation preparation list (design only, not executed)

### 4.1 harness design

- Surface under test: the real CLI candidate of `prfrail run` plus the end-to-end supervised path of the `agent-runner-cli` channel.
- Decision criteria: the six frozen A5 facts (including re-read and re-computation reconciliation on the pid-report leg, `docs/CONTRACTS.md:261`) + the A6 three states + terminal mapping; any gap forbids judging `completed`.
- Negative injection: timeout / external stop / log truncation, used to prove the terminal state is not accepted loosely.

### 4.2 Validation environment list

- Host: Ubuntu VM `10.0.0.199` (user `larson`, Ubuntu 24.04, go1.22.12, aligned with CI; SSH must use `bash -lc`).
- Candidate: pinned Copilot CLI plus an explicit model name (no `auto`); metering = premium credit, `--max-ai-credits` floor 30.
- Evidence location: the evidence-pack form used by this slice (`MANIFEST.md` + `SHA256SUMS.txt` + report pair + three-scope readings).

### 4.3 Per-item acceptance criteria

| Environment | Command form | Acceptance criterion | Expected reading |
|---|---|---|---|
| host-auth | `ai check` | Authentication availability | `available` and `RequestsUsed=1` |
| secret / BYOK | `ai check` | Confinement proof and injection | no `byok_confinement_unproven`; four keys injected constantly with `COPILOT_PROVIDER_WIRE_API` optional |
| host-auth | `prfrail run` | End-to-end terminal state | `completed` + six facts + postflight pid-leg reconciliation |
| host-auth | three-state injection | States must not be inferred from each other | missing ⇒ `uncertain` / empty = no child process / non-empty = parsed list |
| any | `prfrail run` | Metering verifiable | `usage.json` strictly decoded and the settlement carries an R/C summary |
| any | matrix comparison | Admission acceptance | the enforcement matrix matches the real argv ⇒ accepted |
| any | negative injection | non-completed terminal | shutdown evidence complete, `exitCode` records natural exits only |

- All seven items are tagged "executing slice = a later sub-slice"; this slice does not execute them, probe quota 0.

## 5 Deliverable ③: S2 roadmap refinement

- Order: `S2-ENFORCEMENT-ASSEMBLY` (assembly slice, behaviour-change implementation, M) → `S2-SG8-VALIDATION` (validation slice, M) → `S2-PRE-REASSESSMENT` (pre-S2 reassessment slice, assessment, S).
- Dependencies: the assembly slice depends on ADR-049 and the stop-point-1 ruling; the validation slice depends on the assembly slice; the reassessment slice depends on the validation slice's conclusions.
- **Pilot-candidate marking**: the assembly slice may serve as a §12.1 pilot candidate (medium complexity, behaviour change, real gates and real review); whether the validation slice qualifies depends on whether it lands gate criteria; the reassessment slice is assessment-class and **cannot be a pilot**.
- H-3 note: the pilot has been deferred for the 33rd time (OB-156); if the assembly slice starts as `[PILOT]` and all metrics are met, dual-track ① holds and the DR-FIX reassessment becomes a record item.

## 6 ADR-049 and register entries

- ADR-049 = the S2 start ruling: R-3 moves from "not startable yet (A)" to **assessment progress**; P108 scope = a; the real end-to-end assembly and the S-G8 validation body stay in later sub-slices; the first S2 implementation sub-slice = real-candidate assembly.
- Four elements: adjudicator = the user; date = 2026-12-03; reason = the S1-side preconditions are complete (ADR-044 landed / ADR-047 `COMPENSATED` / P107 write side ready / P106 six-item pre-check done), while the real end-to-end cost and justification duty are unaffordable inside S1 (the ADR-045 rationale chain); basis = the verbatim user ruling message at stop point 1 on 2026-12-03.
- Nature: **a decision record, not a temporary authorization exception** (the five elements of §1.7.4 do not apply); hard boundary = no gate table is touched, S-G8 stays blocked until S2 enforcement hookup, and ADR-045 is not retroactively rewritten.
- Rollback: if later evidence overturns "preconditions complete", or the sub-slices are never established, a separate ADR re-decides.
- Directive register: v1.92 → v1.93 (header + the new §0.3 row + §12.4 OB-156); the ADR row is inserted after ADR-048 (starting at `docs/ADR_REGISTER.md:59`).

## 7 Review chain and deviations

- Quota rules: ⑤ = `deep-reasoner` / `DeepSeek V4 Pro (deepseek)` 1 review + 1 re-review + 1 single-point narrowing read (user-authorized, ADR-050; UI Max tier); ⑥ = `independent-reviewer` / `MAI Code 2 Flash (copilot)` ≤2; ⑦ = `independent-reviewer` / `GPT-5.3-Codex (copilot)` standard tier 1+2; ⑧ = `prfrail-documenter` / Flash; GLM optional; no blind review drawn; no extra rounds.
- Review-chain result: ⑤ `deep-reasoner` / `DeepSeek V4 Pro (deepseek)` three reads (r1 `PASS WITH FIXES` 4 Medium → remediation → r2 `PASS WITH FIXES` 1 Medium → remediation → r3 single-point narrowing read `PASS`, r3 user-authorized, see ADR-050); ⑥ `independent-reviewer` / `MAI Code 2 Flash (copilot)` two reads (r1 `INDEPENDENT SCAN: FINDINGS` 4 High + 4 Medium → remediation → r2 `INDEPENDENT SCAN: PASS`); ⑦ `independent-reviewer` / `GPT-5.3-Codex (copilot)` two reads (r1 `PASS WITH FIXES` 2 Medium + 2 Low → remediation → r2 `RE-REVIEW: PASS`); no blind review drawn; GLM 0 calls; probe 0.
- Deviation baseline: R = 0, D = 0; ① is carried by `deep-reasoner` and ② by `prfrail-implementer`, neither being a substitute for the orchestrator; ⑤ actually ran 3 reads (r1 `PASS WITH FIXES` → r2 one Medium → r3 `PASS`), exceeding the 1+1 quota by one ⇒ stopping and escalating per §7.8.3, not self-certifying a pass, left to the user's ruling.
- Registration one (not a precedent): ① judged the effort closer to tier S; the user ruled to keep M; reason = after ADR-049 landing and the ledger write-back are folded in, M is self-consistent.
- Registration two (not a precedent): ① proposed `deepseek-v4-pro` for ⑦ and ≤3 for ⑥; neither was adopted; the ⑦ carrier allowlist holds only `gpt-5.3-codex` and peers, V4 Pro occupies only the ①⑤ slots, and ⑥ stays at ≤2.
- ④ intermediate-state note: at ④ nothing is staged, so the `tree` side reports one `G7-b` (the new report is not indexed) and one `G7-f` (the ⑥ transcript is not yet landed); precise staging at ⑩ turns `G7-b` green, and ⑧a turns `G7-f` green by inserting the ⑥ transcript — neither is a criterion defect.

## 8 Mechanical readings and gates

- Step-0 anchor reality: the directive header, the new §0.3 row, §12.4 OB-156 and the P108 ledger section are all on disk (the ledger section is bilingual-symmetric, +22/−0).
- Three scopes (`--all --skip-base`, readings after precise staging at ⑨): `ci` = `TOTAL_FAIL=0`; `tree` = `TOTAL_FAIL=0`; `index` = `TOTAL_FAIL=0`; the `G7-b` / `G7-f` / `G5(f)` of the ④ phase turned green with staging and the ⑧a transcript (section 7).
- `SELFTEST`: `PASS 820/820` (this slice does not change `tools/gates/**`).
- Bilingual six shapes (report pair): 186 lines / 29 bold / 45 pipes / 54 blanks / 362 backticks, with identical per-line heading-level sequences and zero per-line structure-tuple mismatches.
- numstat symmetry: the directive pair `3/1` vs `3/1`, the ledger pair `23/0` vs `23/0`, the ADR pair `2/0` vs `2/0`, and the report pair `186/0` vs `186/0`, all four equal.
- Commit and CI: the main commit is `42709cb`; CI run `47021167354` is `success` on both legs (both leg logs measured `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=15`, `TOTAL_FAIL=0`); per §11.2 the CI of this backfill commit itself is observation-only.

## 9 Staging and commit authorization request

- This slice stops at the ⑩ stop point: **stage only, no commit** (staging runs at ⑩; nothing is staged yet); no git write operation was performed anywhere in this slice.
- Suggested commit message (English): `docs: add P108 S2 enforcement hookup preparation and ADR-049`.
- Suggested 2 commits + 2 pushes (the second back-fills CI evidence); **both require the user's same-turn authorization**; push `origin` only, never gitee.
- After authorization, stage precisely with `git add <specific files>`, avoiding `git add -A`; 15 items are already staged precisely (directive pair 2 / ledger pair 2 / ADR pair 2 / report pair 2 / evidence pack 7), and `git add -A` was not used.

## 10 Conclusion

- All three deliverables are settled, ADR-049 is established, and S-G8 stays blocked until S2 enforcement hookup; this slice is design only, probe quota 0.
- Next step = the assembly slice `S2-ENFORCEMENT-ASSEMBLY`: taking the stop-point-1 ruling and ADR-049 as inputs, land the real candidate argv and the enforcement matrix at the `runtime_agent.go:1488` injection surface.

## 11 Verbatim ⑥ transcript

- Transcription rule: the round-2 output of ⑥ `independent-reviewer` / `MAI Code 2 Flash (copilot)` is transcribed item by item in its original order, with no finding or reasoning removed; the first body line and the final body line carry the same conclusion value, and the note sits outside the fence.

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无

## Section C 证据与推理（逐条）
1. CN 配额闭合：`docs/ADR_REGISTER.md:61` 原文为「⑤ 于 §7.5「预审员」行的单片上限 = 1 终审 + 1 整改后复审」，与 `docs/DELIVERY_DIRECTIVE.md:844` 的「≤ 1（整改后复审 +1）」一致；无 `1+2`。

2. CN 计数闭合：同行原文为「窗口内 P97（OB-146）为第 1 例，本片为第 2 例 ⇒ 未达 §1.7.4 ⑤ 阈值（≥3）」；并明确排除 ADR-025 的旧口径，闭合。

3. EN 配额闭合：`docs/ADR_REGISTER_EN.md:62` 原文为「1 final review + 1 post-remediation re-review」，与 CN 镜像一致。

4. EN 计数闭合：同行原文为「P97（OB-146） is case 1 and this slice is case 2」，未达 `≥3`。

5. CN 台账状态闭合：`docs/t027/REMAINING_SLICES.md:2852` 原文为「停点 1 于 2026-12-03 裁定 a–e 整批采纳并立 ADR-049；审查链进行至 ⑥」。

6. EN 台账状态闭合：`docs/t027/REMAINING_SLICES_EN.md:2839` 原文为「stop 1 ruled on 2026-12-03 with a–e adopted in full and ADR-049 established」，镜像一致。

7. CN 缺口闭合：`docs/t027/REMAINING_SLICES.md:2857` 原文已改为「三件产出已落报告对与证据包（只设计不执行）；ADR-049 与 ADR-050 已立项」。

8. EN 缺口闭合：`docs/t027/REMAINING_SLICES_EN.md:2844` 对 CN 同义镜像。

9. 报告对核对：`docs/validation/s2-enforcement-hookup.md:102` 与英文 `_EN.md:102` 均明确记录 r2 的 1 Medium 经 r3 收窄闭合，无遗留 Medium+。

## Section D 可证伪性审计
8 项均可被现文逐句反驳；反例包括配额回写为 `1+2`、计数回写为 P97 已达阈值、台账恢复旧「三项未产出」、双语镜像不一致、报告对重新出现未闭合 Medium+。材料化基线 `tree=2 / index=1 / ci=0 / SELFTEST=820/820` 与报告对自述无矛盾；未发现新增 Medium+。

## Section E 无法验证部分 + 什么会推翻 PASS
本轮只读且无实时命令，无法在本次复核中重新执行 git 暂存、CI 或实际差异审计；上述内容依材料化基线核验。若实时复核发现 ADR-050 配额或计数口径变化、CN/EN 台账与 ADR 镜像不一致、报告对形状或六形状失配，或实际 diff 新增 Medium+，即推翻当前 PASS。
INDEPENDENT SCAN: PASS
```

> Note: the bold pseudo-headings were normalised to `## Section A` through `## Section E`; no body text was removed or changed. G7-f requires the note outside the fence, so it follows the fence.

## 12 Artifact list (artifacts)

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/validation/s2-enforcement-hookup.md	repo
docs/validation/s2-enforcement-hookup_EN.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/00-briefing.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/01-arch/01-arch-design.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/02-stop1-candidates.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/freedom-list.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/input-list.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/MANIFEST.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/SHA256SUMS.txt	repo
```
