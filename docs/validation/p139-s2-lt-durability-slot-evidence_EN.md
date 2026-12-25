# P139 Report: S2-LT-DURABILITY-SLOT-EVIDENCE (L/T slot durability evidence production · implementation/validation type · high risk · stopped at ⑩ pending authorization)

- Slice: `S2-LT-DURABILITY-SLOT-EVIDENCE` (P139; source = ledger P137 section P139 candidate registration (delivered 2026-12-24) + P138 report next-step recommendation + v117 snapshot §4/§6 "next item = pending user naming" + user naming on 2026-12-25) · tier `[SLICE]` · implementation/validation type (L/T slot durability evidence production + three-requirement sufficiency argument + P138 hand-off residual closeout) · scale M-L · **high risk** (kill/crash injection = machine-state and shutdown semantics / production decision surface / deep-water round)
- Dates: kickoff 2026-12-25, closeout 2026-12-25 · main controller = `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout · ⑧ = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `5bd520c` · directive v1.99 (unchanged) · SELFTEST 849/849 · step 0 three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4 baseline)
- Role chain: ① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 read (1+1, 1 left) · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` mandatory (initial + fix1–fix7, ② upgrade clause **not triggered**) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` initial + fix1 + fix2 · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` twice (r1/r2, 1+1 exhausted) · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` once (quota ≤3) · blind `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier once · ⑦ main `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max deep tier 5 reads (1+4 exhausted) · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High once (independent input pack) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · batch assistant `deep-reasoner` + `GLM-5.3-Flash (glm)` batches 1 / 2 / 3 · probes 0
- Boundaries: zero CONTRACTS / directive / gate-table / schemas / fixtures (157) / `tools/gates/**` / P136 rig and frozen evidence change; under H-1-A the production resolver is unchanged and production L/T stays `unproven`; no S-G1/S-G8 unlock or platform-tier upgrade claim; power-loss recovery not covered; elevated leg stays blocked and is not executed here; no commit / push executed (stopped at ⑩ pending authorization, origin SSH only, never gitee)

> Caliber note for the whole report: all conclusions are factual records or transcriptions of user rulings; line anchors are locating hints only and the disk text prevails; this slice produces evidence only and does not wire anything under H-1-A — the evidence satisfies (a)(b)(c), but production resolver wiring is deferred due to the record-class coverage boundary conflict and production L/T stays `unproven`, and no tier upgrade or gate unlock is claimed.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | implementation/validation type (`[SLICE]`); M-L; high risk; L/T slot five-cut-point × N=5 real subprocess-kill evidence production + three-requirement sufficiency argument + P138 hand-off residual closeout; resolver unchanged under H-1-A |
| Stop point 1 | real user ruling 2026-12-25: adopt H-1-A (evidence only, no wiring for now); a = adopt the `01-proposal-r1.md` evidence proposal; power-loss recovery not covered; ⑦ lock re-check keeps the kickoff authorization without reopening; b/c/d/e adopted as candidates |
| Stop point r5 | real user ruling 2026-12-25 (option A): after the ⑦ 1+4 budget is exhausted no 6th read is added; ② minimal remediation (PS rejects empty `reopen.state` + negative fixture) + deterministic re-verification closure; the 5th same-class quota exception merged into ADR-065 (no precedent, §7.5 ledger +1) |
| Evidence result | evidence **satisfies (a)(b)(c)** (under premise P, per class independently recomputed); the discrimination gate holds; mechanism evidence comes from the marker trace plus actual tokens; corruption 0, orphans 0 |
| Wiring state | **not wired**: the evidence satisfies (a)(b)(c), but production resolver wiring is deferred due to the CONTRACTS record-class coverage boundary conflict and production L/T stays `unproven`; the P135 elevated leg stays blocked and was not executed here; no S-G1/S-G8 unlock claim |
| Review chain | ③ `TEST: PASS WITH FINDINGS` (last line `TEST: DONE`) · ⑤ r1 `PRE-REVIEW: PASS WITH FIXES` → r2 `PRE-REVIEW: PASS WITH NOTES` · ⑥ r1 `INDEPENDENT SCAN: PASS` (Low 1 / Info 1) · blind 1 `BLIND REVIEW: FINDINGS` (Medium archive batch mismatch closed) · ⑦ Sol r1–r5 `FINDINGS` (High 1 + Medium 9 + Low 2, closed round by round; the r5 residual closed by the user option-A ruling + ② fix7 + deterministic self-proof) · Neon 1 `CROSS-REVIEW: FINDINGS` (Medium 3 / Low 3 / Info 1, item-by-item closed) · GLM bulk audit batches 1 / 2 / 3 (batch 2 `MIRROR PASS WITH 1 FINDING`; batch 3 `PASS WITH FINDINGS`; findings all closed) |
| Gates | ⑨ final readings in §9 (backfilled from the `05-gates/` logs); the three-scope gate `TOTAL_FAIL=0` (tree / index: 255 items each; ci: current HEAD 4-item baseline segment), bilingual six shapes / numstat / G4b `unknown=[]` pass; the ⑧a-time pre-check is closed by the ⑨ final re-run |
| Metering | probes 0; R = 0, D = 0; ⑥ 1/3; ⑦ Sol 1+4 exhausted; ⑦ Neon 1; GLM batches 1 / 2 / 3 all dispatched (closure in §11); ② never upscaled |
| Closeout | stopped at ⑩ pending authorization (2 commits + 2 pushes authorized in the same turn: main commit + §11.2 backfill if any, origin SSH only, never gitee); §12 is the backfill slot |

**Mandatory conclusion caliber (H-1-A)**:

- Conclusion sentence: "under premise P, within this rig and statistical resolution, the evidence satisfies (a)(b)(c); but production resolver wiring is deferred due to the CONTRACTS record-class coverage boundary conflict and production L/T stays `unproven`".
- Premise P = Windows host + local fixed NTFS volume + `windows && c6slot` build + `PrebuildReplaySlots` four slots active + single host + probes 0 + injection = real subprocess kill (`TerminateProcess`, page cache retained, **not power loss**) + N=5 per cell; `powerLossCovered=false`.
- Statistical resolution: under an independent identically distributed assumption the 95% one-sided upper bound for 0/5 losses in a single cell is about 45.1%; merging cells or classes is not allowed.
- Payload freeze (measured in this slice, slot path): L slot 632 B (SHA-256 `9cae4ed9e1b9e984d1ad35fc924d14c8630cc8e80bbc7bc1e0159a6e3a15f3e8`), T slot 2312 B (SHA-256 `8b9f69fa5166eccbab0fc1db9b833151ce2fd546809b9339dd5bef37d4684541`); the P136 plain-link literals 629/2300 must not be reused.
- Terminology: `dispatched-unknown` (single slot header committed, payloadLen>0) is not the replay-store level `unknown-block`; `absent` = uncommitted / empty slot (an uncommitted tail freezes as absent and is not judged corruption); corruption is always fail-closed.
- Three requirements (per class): (a) 25/25 rounds all inside the allow-set; the discrimination gate negative control 20/20 absent (`slot-written` + `slot-data-synced`) and positive control 10/10 `dispatched-unknown` (`slot-header-synced`); (c) mechanism evidence given by the marker trace and the actual tokens 5/5 + 5/5.
- Anti-extrapolation: R/C, L, T are three classes that do not extrapolate to each other and are each independently recomputed; the P136 fifty-round plain-link evidence (R4) does **not** count toward L/T slot evidence; `launch-identity` / `terminal-closure` are out of coverage and not released (moved to the P140 candidate).
- Forbidden wording: power-loss safety, permanent durability, long-term guarantee, cross-premise universal durability, production L/T `proven`, S-G1/S-G8 unlock.

## 2 Stop rulings (2026-12-25)

- Stop point 1 transcript: `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling.md`; candidates: `02-stop1/02-stop1-candidates.md`; proposal: `01-plan/01-proposal-r1.md`.
- Stop point 1 key ruling H-1-A (quoted): adopt H-1-A (evidence only, no wiring for now); the H-1 claim is proven on disk (directly adding the two L/T entries would also release identity/closure, violating the CONTRACTS record-class coverage boundary sentence and breaking the B7 conservation pins); H-1-B rejected; H-1-C not executed in this slice and transferred to P140 = `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT` (not started).
- Goal adjustment (under H-1-A): ③ becomes resolver zero change, and the three-requirement conclusion plus the wiring-deferral reason are recorded truthfully in report §7/§8; ④ becomes elevated leg stays blocked, not released and not executed here; ⑤ done as ruled (F-4 covered by ③ dedicated tests, L-1 closed by ②; L-3 triggered only on the wiring path and untouched here; M-2 maintained).
- Stop point r5 transcript: `02-stop1/02-stop1-ruling-r5.md`; nature = real user ruling (not an automatic reply).
- Stop point r5 ruling (option A, quoted): no 6th ⑦ read is added; ② minimal remediation (`Get-P139Verdict.ps1` rejects an empty `reopen.state`, `Test-P139Rig.ps1` adds negative fixture `round-reopen-state-empty`); deterministic re-verification closure (dual-shell recomputation of the fix6 archive without regression + PS/Go alignment self-proof + PSScriptAnalyzer 0 findings); the 5th same-class quota exception merged into ADR-065 (no precedent, §7.5 ledger +1).
- Stop point r5 closure artifact: `04-reviews/07-r5-closure.md`; ② remediation artifact: `04-reviews/02-implement-fix7.md`.

## 3 Change summary

### 3.1 Code and rig

| File | Change |
|---|---|
| `internal/adapters/agent_runner_native_p139_windows_test.go` | new (`//go:build p139native && windows && c6slot`): `PROOFRAIL_P139_*` subprocess helper (real store + four-slot `PrebuildReplaySlots` + in-memory test seam elevation only + real `RecordLaunchReceipt` / `RecordTerminalIntent` + stage hook writing the marker then blocking for the kill) + 50-round matrix parent test + independent disk recomputation and three-state decision |
| `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go` | new (`//go:build windows && c6slot`; P138 residual F-4): independent-store real-slot collision rings (same payload / divergent payload) + real `AgentRunnerTerminalPublisher.PublishTerminal` end-to-end and reopen no-write idempotent replay |
| `internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go` | modified (P138 residual L-1): only the goroutine reclaim order of `c6RunCommitWindowReadRace` (`proceed` closed at most once → reclaim writer → reclaim reader → only then restore `slotFlushFn`) |
| `tools/p139-rig/Invoke-P139Matrix.ps1` | new: matrix driver (PS 5.1 / pwsh dual shell, `-TestName` validation and `try/finally` environment restore) |
| `tools/p139-rig/Get-P139Verdict.ps1` | new: independent recomputer (never reads the verdict as its own source; root shape, exact key sets, types, derived requestId, allow-set, gate, mechanism tokens, three-state decision) |
| `tools/p139-rig/New-P139Evidence.ps1` | new: evidence archiving (staging + bidirectional SHA-256 verification + non-overwriting publish + path safety) |
| `tools/p139-rig/Test-P139Rig.ps1` | new: rig self-test (positive cases + negative cases + archive / argument checks; dual-shell readings in §5) |

### 3.2 Evidence, documents and registrations

- Evidence pack: `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` (240 files = 238 payloads + the two metadata files `MANIFEST.md` / `SHA256SUMS.txt`); the final canonical batch is archived under `05-evidence/` (157 items, taken from the fix6 batch); ⑨ final gate logs `05-gates/` (15 items), dispatch receipts `06-dispatch-receipts/` (27 items, no 09 dispatch receipt — ⑨ is executed by the controller), GLM batch outputs `06-glm/` (3 items).
- Report pair: `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md` (this file and its mirror).
- Registrations: `docs/ADR_REGISTER{,_EN}.md` ADR-065 (stop point 1 ruling H-1-A + goal adjustment + P140 candidate + ⑦ r5 quota exception 5th case); `docs/t027/REMAINING_SLICES{,_EN}.md` P139 completed state + P140 candidate; `docs/DEV_PLAN{,_EN}.md` P1.9 P139 entry flipped to `[x]`.
- IDE warning hygiene (same-turn user request, no semantic change): removed the unused `$prebuildConsistent` assignment; `Flip-P139FirstHexChar` → `Convert-P139FirstHexChar` (approved verb); local gitignored `.vscode/settings.json` gopls buildFlags gained `p139native`.

### 3.3 Explicit zero-change list

- Production: `internal/adapters/agent_runner_replay_store_c6_evidence.go` zero diff, `publicationDurabilityProductionEvidence` still holds exactly one request-completion evidence entry (R/C); resolver body, L/T durability gate and B7 conservation pin tests zero diff; the default build evidence set stays empty.
- Criteria and frozen artifacts: `docs/CONTRACTS{,_EN}.md`, `docs/DELIVERY_DIRECTIVE{,_EN}.md` (v1.99), gate table `docs/validation/s1-exit{,_EN}.md`, `schemas/`, fixtures (157), `tools/gates/**`, `tools/p136-rig/` and P136 frozen evidence, P134 / P136 rig and evidence, `internal/console/p83_security_findings_test.go` (L-3 not triggered), P125–P138 report pairs and evidence packs, v117 and earlier snapshots, `sessbridge`, `tmp/P135-S2-REAL-DISPATCH-PILOT/` (read-only working set).

## 4 Execution pipeline

- Step chain: 0 → ① evidence proposal → stop point 1 (user ruling) → ② evidence rig and implementation (mandatory) → ③ contract fact check (mandatory ≥1) → ④ controller integration → ⑤ 1+1 → ⑥ once → blind 1 → ⑦ Sol 1+4 + Neon cross 1 (same ring) → stop point r5 (user ruling) → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ pending authorization.
- Roles and rounds: ① `DeepSeek V4 Pro (deepseek)` 1 read (r1); ② `DeepSeek V4.1 Flash (deepseek)` initial r1 + fix1–fix7 (**never upscaled**, the ② upgrade clause was not triggered); ③ `DeepSeek V4.1 Flash (deepseek)` r1 + fix1 + fix2; ⑤ `DeepSeek V4 Pro (deepseek)` r1 / r2 (1+1 exhausted); ⑥ `MAI Code 2 Flash (copilot)` r1; blind `GPT-5.3-Codex (copilot)` r1; ⑦ `GPT-6.2 Sol (copilot)` r1–r5 (1+4 exhausted); ⑦ `Gemini 4 Neon (copilot)` r1; ⑧a / ⑧b `DeepSeek V4.1 Flash (deepseek)`; batch assistant `GLM-5.3-Flash (glm)` batches 1 / 2 / 3 (all dispatched, outputs `06-glm/batch{1,2,3}.md`).
- Environment: Windows host; no Ubuntu VM, no network proxy (`GOOS=linux go vet` covers the compile surface in the opposite direction); probes 0; the elevated leg is executed by the user personally and not by this slice.
- Rework and temp files: R = 0, D = 0; fix1–fix7 are review remediation rounds inside this slice's authorization chain; temp-file closed set `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` (including the `baseline-wt/` detached worktree and the per-round matrix / archive directories).

## 5 Evidence pack and verification

- Evidence root `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`; `05-evidence/` is the final canonical batch (taken from the fix6 batch), structure = 50 rounds × {`round.json`, `marker.json`, `slot.bin`} + `premise.json` + `journal.jsonl` + `matrix/{plan.json, cut.json, reconcile.json, verdict.json, run.log}` = 157 items.
- Raw batch and archived copy agree item by item on SHA-256 **157/157** (archive log at `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/final-evidence-archive.txt`).
- `MANIFEST.md` / `SHA256SUMS.txt` have been rebuilt as final (`manifest entries=238 sha=238`; evidence tree 240 files = 238 payloads + the two metadata files; `MANIFEST.md` title "final, rebuilt by ⑧b"); the entry set ≡ checksum set ≡ in-pack payload set.
- Payloads (measured and frozen in this slice, recorded in `premise.json`): L `launchIntentPayloadBytes=632`, SHA-256 `9cae4ed9e1b9e984d1ad35fc924d14c8630cc8e80bbc7bc1e0159a6e3a15f3e8`; T `terminalIntentPayloadBytes=2312`, SHA-256 `8b9f69fa5166eccbab0fc1db9b833151ce2fd546809b9339dd5bef37d4684541`.
- Per-round state distribution (`matrix/reconcile.json`): L and T each `absent=15` / `dispatched-unknown=10` / `corruption=0` / `void=0`; 50 rounds in total (L 25 + T 25).
- Injection and bindings: 50 distinct PIDs; `killed=true`, `exitCode=1`, error fields all empty; `journal.jsonl` has 50 entries and the `prev` chain holds 50/50; `matrix/verdict.json` agrees with the dual-shell recomputation (`L/T 25/25`, `A/B/C=true`, `neg=10/10`, `pos=5/5`, `mech=5/5`, `counterexamples=0`, `discriminationGate=true`, `totalRounds=50`, `corruption=0`, `orphans=0`, `journalBindings=50`, `premiseSatisfied=true`; `VERDICT proven` is an **evidence-level** decision, not a production decision).
- Reading references: `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/` (including `final-evidence-archive.txt`, `final-evidence-verdict-ps51.txt`, `rig-selftest-*-fix2/fix3/fix4/idefix.txt`, `go-test-default-all.txt`, `go-test-c6slot-adapters.txt`, `go-test-p136native.txt`, `selftest.txt`, `contracts.txt`, `r5-empty-state-ps51.txt` / `-pwsh.txt`, `r5-go-state-rules.txt`) and `05-evidence/`; ⑨ final gate logs `05-gates/` (11 `final-*.txt` + `selftest-final.txt` + 3 `gate-final-*.txt`). Encoding: this round normalized 10 files with `normalize-evidence.mjs` (CRLF in 4 receipt JSON files + 6 `05-gates` txt files; JSON values unchanged, including `final-test-c6slot-adapters.txt` which was occupied and unread at the batch 3 audit); a full evidence-tree re-scan shows CR=0, all `.md` BOM + LF, all non-`.md` no BOM + LF.

## 6 Review chain and conclusion summary

| Stage | Carrier / model | Rounds | Conclusion |
|---|---|---|---|
| ① proposal | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `01-proposal-r1.md` (`DESIGN: DONE`): matrix, rig, recomputer, discrimination gate, mechanism evidence, H-1 contract conflict, elevated-leg caliber, residual handling, five stop-point-1 candidates |
| ② implementation | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 8 (initial + fix1–fix7) | rig and four scripts + L-1 closeout; fix1 ③ F-1 / F-2; fix2 ⑤ R-3 / R-4 / R-5 / R-6 / R-7; fix3 ⑦ F-1..F-6 + Neon N-2 / N-3 / N-4 / N-5; fix4 ⑦ R2-1..R2-3; fix5 ⑦ R3-1 / R3-2; fix6 ⑦ R4-1 / R4-2; fix7 stop point r5 option A |
| ③ contract fact check | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 3 (r1 + fix1 + fix2) | r1 `TEST: PASS WITH FINDINGS` (Low 1 / Info 3) → last line `TEST: DONE`; fix1 strengthens the F-4 assertions; fix2 clamps the real-slot collision |
| ⑤ pre-review | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 2 (1+1 exhausted) | r1 `PRE-REVIEW: PASS WITH FIXES` (Low 7 / Info 3) → r2 `PRE-REVIEW: PASS WITH NOTES` (0 new) |
| ⑥ independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 (≤3) | `INDEPENDENT SCAN: PASS` (Low 1: I-1; Info 1: I-2) |
| Blind review | `independent-reviewer` · `GPT-5.3-Codex (copilot)` regular tier | 1 | `BLIND REVIEW: FINDINGS`: Medium 1 (archive batch mismatch) → closed deterministically (`07-blind-review-closure.md`) |
| ⑦ main | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max deep tier | 5 (1+4 exhausted) | r1 `FINAL REVIEW: FINDINGS` (High 1 / Medium 6 / Low 2) → r2 `RE-REVIEW: FINDINGS` (Medium 4) → r3 `RE-REVIEW: FINDINGS` (Medium 2) → r4 `RE-REVIEW: FINDINGS` (Medium 1 / Low 1) → r5 `RE-REVIEW: FINDINGS` (Medium 1: R5-1); after r5 closed under the user option-A ruling |
| ⑦ cross | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`: Medium 3 (N-1 / N-2 / N-3), Low 3 (N-4 / N-5 / N-6), Info 1 (N-7); all closed or registered |
| ⑧ documentation | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2 (⑧a draft + ⑧b final) | ⑧a report-pair draft + ledger / DEV_PLAN completed-state sync; ⑧b final backfill (placeholders + 255 artifacts entries) |
| GLM batch assistant | `deep-reasoner` · `GLM-5.3-Flash (glm)` | batches 1 / 2 / 3 | batch 1 enumeration and number check PASS; batch 2 `MIRROR PASS WITH 1 FINDING` (F-B2-1: one EN fence word fixed to `已闭合的 R-1`); batch 3 `PASS WITH FINDINGS` (D-1 / D-2 CRLF normalized); outputs `06-glm/batch1.md` / `batch2.md` / `batch3.md` |

### ⑥ r1 verbatim transcript (sixstage fence, text unchanged)

```sixstage
## Section A

INDEPENDENT SCAN: PASS

P139（S2-LT-DURABILITY-SLOT-EVIDENCE）⑥ 独立扫描 r1：未发现 Medium+ 阻断项；Medium+ 数量 = **0**（Critical 0 / High 0 / Medium 0；Low 1 / Info 1）。

## Section B

### 发现清单（Medium+ 数量 = 0）

**I-1 · Low** — `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-independent-scan-r1.json:1-9`
- 证据：文件 413 字节，实测 `CR=8 / LF=8`（CRLF，UTF-8 无 BOM）。
- 影响：违反仓库硬规则「所有 `.json` = UTF-8 无 BOM + LF」；G4a 豁免 evidence tree，门禁不会报，但冻结进最终 pack 后会与 fix2 已闭合的 R-1 先例不一致，且影响 MANIFEST/SHA 重建。
- 必需处置：⑨ 重建 `MANIFEST.md`/`SHA256SUMS.txt` 之前归一为无 BOM + LF（不得改 JSON 值）；归一后复扫。本扫描未改动该文件。

**I-2 · Info** — 证据归档来源与旧格式 verifier 日志
- 证据：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/integration-evidence` 逐文件哈希与 `integration-matrix` **157/157 相同**，与 `integration-matrix2` 为 54 相同 / 103 不同；`04-integration/archived-verdict.txt`、`matrix-verdict-ps51.txt`、`matrix-verdict-pwsh.txt` 为 fix2 前输出格式（无 `counterexamples=` 字段）。用当前最终版 `Get-P139Verdict.ps1` 重跑归档包（PS 5.1 与 pwsh 各一次）均 exit 0、`counterexamples=0`、`VERDICT proven`。
- 影响：⑧a/⑨ 若直接引用旧日志或把 `integration-matrix2` 当作归档来源，会产生引用不一致。
- 必需处置：⑧a 明确哪一份矩阵是最终 pack 规范件；⑨ 在最终打包后用最终版 verifier 重跑并归档最终格式日志。

### 已核实要点

1. **H-1-A 边界 — PASS**
   - `internal/adapters/agent_runner_replay_store_c6_evidence.go` 零 diff，仍恰好 1 条 `RecordClassRequestCompletion`（R/C）条目；默认构建与 c6slot 钉住测试均 PASS（`ok 0.727s` / `ok 0.711s`），生产 L/T 保持 unproven。
   - 受保护面零 diff：`CONTRACTS{,_EN}`、`DELIVERY_DIRECTIVE{,_EN}`、`s1-exit{,_EN}`、`schemas/`、fixtures、`tools/gates/**`、`tools/p136-rig/`、P134/P136/P137/P138 证据包、`p83_security_findings_test.go`、生产 store 代码全部零 diff；`git status -uall` 仅 7 个允许的已跟踪修改 + 34 个允许的新增件；`sessbridge` 工作区干净。
   - 禁止句式检查：仅见禁止/裁定语句（「不宣称 S-G1/S-G8 解锁」「禁止断电安全」等），无生产 L/T proven、无提升腿解除、无门表解锁宣称。
   - 提升腿未解除、未代执行：无生产/gate 改动，`premise.json` 明确 `powerLossCovered=false`、`injection=process-kill`。

2. **L/T 槽 50 轮 kill 证据 — PASS**
   - 新跑 `scan-matrix`：`Invoke-P139Matrix.ps1` exit 0（`go test ok 12.925s`）；`Get-P139Verdict.ps1` PS 5.1 与 pwsh 均 exit 0：`L/T 25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven`；`GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；`VERDICT proven`。
   - 自写独立 Node 复算（新矩阵 + 归档包各一次）：`journal.jsonl` 50 行、`seq` 连续、`prev` 链与三件套 SHA-256 全部吻合；50 round 目录、L/T 各 25、每格 5；状态分布 L/T 各 `absent=15 / dispatched-unknown=10`；逐格与 CONTRACTS 附件 C 进程 kill 列完全一致；门负 20/20、正 10/10；机制 trace L/T 各 5/5 + 5/5；50 个 PID 互异；marker/journal/round/plan 绑定失败 0；corruption 0、orphan 0。
   - 实际字节核验：头 magic `5052534c4f543100`（`PRSLOT1\0`）+ LE uint64 payloadLen；样本尺寸 L：16 / 668（尾 652、plen 0）/ 676（尾 660、plen 0）/ 682（plen 666）/ 680（plen 664）；T：16 / 2358（尾 2342）/ 2370（尾 2354）/ 2379（plen 2363）/ 2376（plen 2360）。payload 为规范 JSON（尾部 LF）；L `receipt.requestId`（`agent-runner-launch-receipt`）、T `intent.requestId`（`agent-runner-terminal-intent`）全部等于派生值 `request-<roundId 小写>`；absent 态 payloadLen 均为 0（未提交尾不判 corruption）。
   - 可复现性：`premise.json` 哈希在 scan-matrix / integration-evidence / integration-matrix2 三者一致；两次独立运行的 50 个 `slot.bin` SHA-256 **50/50 相同**。
   - 归档包：`integration-evidence` 157 文件、50 round、0 `store` 目录、0 隐藏/临时项；与 `integration-matrix` 157/157 哈希一致；独立聚合读数与上述一致。

3. **独立 PS 复算器 — PASS**
   - `tools/p139-rig/Get-P139Verdict.ps1` 先由 `premise.json`、`plan.json`、round/marker/slot.bin、journal 独立复算并交叉核对 cut/reconcile，最后才比对 `matrix/verdict.json`（不回读 verdict 自证）。
   - 直接校验 `slot.bin`（magic/长度/严格 UTF-8/JSON 对象/类特定 requestId 绑定）；钉住派生 requestId（`:824-834`、槽绑定用派生值）；`disproven` 三态与 Go 同构且优先级一致（Go `:1082-1136`，PS `:1104-1109/:1197-1248/:1419-1437`）；`TestP139VerdictStateRules` PASS（`ok 1.761s`）。
   - 未发现绕过或信任可变字段：verdict 仅末段比对；void/越集/corruption/孤儿均 fail-closed；重复键与 `-DateKind` 兼容性限制已在脚本头 `:13-28` 登记（实测 PS 5.1 与 pwsh 对 `{"a":1,"a":2}` 均返回 `a=2`；PS 5.1 日期保持字符串）。

4. **⑤ r1 发现闭合 — PASS（残余均为报告/⑨义务）**
   - R-1：原 5 个违规文件已归一（全证据树 `.md` BOM+LF、`.json` 无 BOM+LF，仅新增 I-1 例外）。
   - R-3：PS 头注释已更正；`03-verify-r1.md` F-3 旧表述仍在 → ⑧a 按准确口径登记（不编辑冻结审查件）。
   - R-4 / R-5 / R-6 / R-7：均落地并有对应负例（`slot-requestid-derived-mismatch`、`attributable-counterexample-disproven`、隔离的 `slot-requestid-binding-mismatch`），双 shell `CHECKS: 50/50`。
   - R-2 / R-8 / R-9 / R-10：属合理 ⑧a/⑨ 义务，非代码阻断；R-8 双 shell 50/50 日志已在 `04-integration` 待打包；`contracts-157.txt` 已移除，`contracts.txt` 4/4；MANIFEST/SHA 仍为步骤 0 初步件（13 条，`freedom-list.md` 哈希过期，现 28 文件）待 ⑨ 重建。

5. **L-1 / F-4 / L-3 / M-2 — PASS**
   - L-1：diff 仅在 `c6RunCommitWindowReadRace`（`c6_lt_windows_test.go:887-1000`）：`proceedOnce` 单次释放、单 deferred 先回收 writer 再 reader 才恢复 `slotFlushFn`，回收超时保留接缝（fail-closed）；聚焦测试 PASS 且 `-count=3` PASS（`ok 3.457s`）。
   - F-4：`agent_runner_replay_store_c6_lt_active_windows_test.go` 覆盖同载荷 8 协程环、分叉载荷 6×2 环、terminal publisher 端到端、重开幂等；`-count=2` PASS（`ok 1.368s`）。
   - L-3：`p83_security_findings_test.go` 零 diff。M-2：`c6_enable.go` 零 diff，`TestC6Prebuild*` PASS（`ok 1.029s`）。

6. **编码/风格/Git 范围 — PASS（除 I-1）**
   - `gofmt -l` 三文件为空；3 个 Go 文件无 BOM + LF，新增代码无 CJK（`c6_lt_windows_test.go:5` 的 CJK 为未改动的既有行）；4 个 `.ps1` 均 BOM + LF + 纯英文；6 个修改文档 BOM+LF，numstat 逐对对称（1/1、1/1、28/28）；`git diff --check` exit 0；无 commit/push/gitee。

## Section C

实际执行命令与读数（独立运行）：
- `git status --porcelain -uall` / `git diff --numstat` / `git diff --check` / 受保护路径与 sessbridge status：仅允许文件；受保护零 diff；sessbridge 空；diff --check exit 0。
- `gofmt -l`（3 个 Go 文件）→ 空。
- `go test -count=1 -tags "c6slot" -timeout 20m -run 'TestC6LTActive|TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow|TestC6PrebuildSetRecordFieldsAreExact' ./internal/adapters` → `ok 1.941s`。
- `go test -count=1 -tags "p139native c6slot" -run '^TestP139VerdictStateRules$' ./internal/adapters` → `ok 1.761s`。
- `go test` 耐久钉住（默认 / c6slot）→ `ok 0.727s` / `ok 0.711s`；`TestC6Prebuild*` → `ok 1.029s`；L-1 `-count=3` → `ok 3.457s`；F-4 `-count=2` → `ok 1.368s`。
- `Test-P139Rig.ps1`：PS 5.1 → `CHECKS: 50/50` exit 0；pwsh 7.7.1 → `CHECKS: 50/50` exit 0。
- 新 50 轮矩阵：`Invoke-P139Matrix.ps1 -Out tmp\...\scan-matrix` → exit 0、`go test ok 12.925s`；`Get-P139Verdict.ps1` PS 5.1 & pwsh → 均 exit 0、`VERDICT proven`（读数见 B-2）。
- 归档包复验：`Get-P139Verdict.ps1` PS 5.1 & pwsh → 均 exit 0、`VERDICT proven`、`counterexamples=0`。
- Node 独立聚合（scan-matrix 与 integration-evidence）：journal 链/哈希、50 轮/25/25/5 格、允许集、门 20/20 与 10/10、机制 5/5、50 唯一 PID、槽字节与绑定、跨运行 slot SHA 50/50 一致、归档 157/157 哈希一致。
- 版本：`go1.27.0 windows/amd64`、Windows PowerShell `5.1.26100.9711`、pwsh `7.7.1`。
- 清理：`scan-matrix` 已删除（`SCAN_MATRIX_EXISTS=False`）；无残留 `adapters.test` 进程。

已检查日志（未重跑长套件，读数取自 ④/fix2 日志）：`04-integration/` 全部 21 件——`go-test-default-all.txt`（15 包全 `ok`，adapters `401.092s`）、`go-test-c6slot-adapters.txt`（`ok 336.029s`）、`go-test-p136native.txt`（`ok 7.785s`）、`go-test-p139-verdict-rules.txt`（`ok 1.975s`）、`matrix-invoke.txt`/`matrix2-invoke.txt`（exitCode=0，`ok 10.276s`/`8.829s`）、`matrix2-verdict-ps51/pwsh.txt`、`archived-verdict.txt`、`new-evidence.txt`（`files=157 bytes=155302`）、`contracts.txt`（4/4 pass）、`rig-selftest-ps51/pwsh-fix2.txt`（50/50）、`selftest.txt`（`SELFTEST: PASS 849/849`）；`build.txt`/`vet*.txt`/`gofmt.txt` 均 0 字节。

**未重跑**：全仓默认 `go test ./...`、c6slot 全包（336s）、`p136native` 矩阵、`GOOS=linux go vet`、npm contracts、三作用域门禁 / SELFTEST 849、Race 腿（本机无 cgo）、`New-P139Evidence.ps1` 重新归档。

## Section D

**UNCOVERED**
- 上述未重跑的长套件、CI ubuntu 腿与 Race 腿（以 ④ 日志与后续 ⑨ 为准）。
- 提升腿按裁定未执行（由用户本人执行）；⑧a 报告对尚未生成；盲审、⑦ Sol 1+4 + Neon 交叉、⑧ 尚未派发；GLM ×3 的实派/未派状态尚未在任何报告登记（起跑要求「未派如实登记」）；P140 未启动。

**剩余非阻断注记 / 报告义务**
1. R-2（⑧a）：`premise.json` 未冻结实测 payload 字节数，亦无「N=5 单侧统计边界」文字。实测值可直接引用：L 已提交 666B（header-written）/664B（header-synced）、T 2363B/2360B；未提交尾 L 652/660B（文件 668/676B）、T 2342/2354B（文件 2358/2370B）；created 16B；不得沿用 P136 的 629B/2300B。
2. R-3 残余（⑧a）：`03-verify-r1.md` F-3 的「两者均 fail-closed corruption」表述不准确；⑧a 须按准确口径登记（PS `ConvertFrom-Json` 接受重复键，Go `evidence.Canonicalize` 拒绝；Go 为严格权威；当前真实 payload 无重复键，无现状影响）。冻结审查件不追改。
3. R-6（⑧a）：注明支持矩阵 = PS 5.1 或 pwsh ≥7.5；pwsh 7.0–7.4 会 fail-closed 误拒时间戳字符串。
4. R-8（⑨）：把 `rig-selftest-{ps51,pwsh}-fix2.txt` 50/50 与最终 `Get-P139Verdict` 双 shell 输出打入 pack。
5. R-9（⑧a）：引用 `contracts.txt`（4/4）与 `tools/contracts/contracts.test.js:89` 的 157 断言，不得引用已删除的 `contracts-157.txt`。
6. R-10（⑨）：重建 `MANIFEST.md`/`SHA256SUMS.txt`，覆盖 pack 全部 payload；当前 13 条、`freedom-list.md` 哈希过期、证据树 28 文件；不得宣称证据包已定稿。
7. I-1（⑨）：归一 `06-dispatch-receipts/06-independent-scan-r1.json` 为无 BOM + LF 后再计算哈希。
8. I-2（⑧a/⑨）：明确规范矩阵件（当前归档 = `integration-matrix`；`integration-matrix2` 为 fix2 后复跑），并用最终版 verifier 重生成/归档最终格式日志，避免引用旧格式 `archived-verdict.txt`。
9. ⑧a 报告口径（H-1-A）：必须采用「证据满足 (a)(b)(c)，但生产解析器接线因 CONTRACTS 记录类覆盖边界冲突暂缓，生产 L/T 保持 `unproven`」；禁止断电安全/永久/长期/跨前提普遍性措辞；禁止暗示 S-G1/S-G8 解锁；明确 `dispatched-unknown` ≠ replay-store `unknown-block`；L/T/R/C 三类互不外推，P136 五十轮 plain-link 证据（R4）不外推 L/T；提升腿维持阻断、本片不代执行。
10. 已登记的可信度/parity 边界（非本片改动项）：PS/Go 槽分类仅做「严格 JSON + 类特定 requestId 绑定」原始校验，完整记录 schema/kind 由生成期 helper 复用生产 decoder 兜底；两复算器均未强制 PID 互异（实测 50/50 互异）；PS 重复键限制见上。

## Section E

只读声明：本次扫描未创建、修改或删除任何仓库文件；未执行 `git add/commit/push`；未触碰 `d:\LZProjects\sessbridge`。仅按指令在 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/scan-matrix` 生成一次 50 轮矩阵临时输出并已完整删除（确认不存在）。

INDEPENDENT SCAN: PASS
```

> Registration outside the fence: ⑥ r1 concluded `INDEPENDENT SCAN: PASS` (Low I-1: receipt file encoding CRLF, normalized before ⑨; Info I-2: archive-source and old-format verifier-log citation caliber, handled per the fix6 canonical batch and the final verifier caliber); see §7.

### ⑧a self-check

1. Cost / role count consistency: yes — the per-dispatch receipts in `06-dispatch-receipts/` agree with the §11 counts (① 1 / ② 8 / ③ 3 / ⑤ 2 / ⑥ 1 / blind 1 / ⑦ Sol 5 / Neon 1 / GLM 3 / ⑧ 2); ⑧b and ⑨ were not yet dispatched at ⑧a time and were registered as placeholders (executed later; final counts in §11).
2. "Disposed" `file:line`: yes — ③ F-1 → `tools/p139-rig/Test-P139Rig.ps1` negative-case section (fix1); ⑤ R-4 → `tools/p139-rig/Get-P139Verdict.ps1` derived requestId pin (fix2); ⑤ R-5 → Go / PS three-state (fix2); ⑦ F-1 → `internal/adapters/agent_runner_native_p139_windows_test.go` fixed payload and the `05-evidence/premise.json` payload fields (fix3); ⑦ F-5 → prebuild-set and four-slot pre-check before reopen (fix3); ⑦ F-6 → mechanism tokens + degrade arm (fix3); ⑦ F-7 / Neon N-1 → `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go` (③ fix1); ⑦ R2-1..R2-4 → root shape / on-disk plan structure gate / helper early-exit attribution / real slot collision (fix4 + ③ fix2); ⑦ R3-1 / R3-2 → exact key sets / bad-round and slot-corruption alignment (fix5); ⑦ R4-1 / R4-2 → required field types / auxiliary reads exact key sets (fix6); ⑦ R5-1 → `tools/p139-rig/Get-P139Verdict.ps1` empty `reopen.state` rejection (fix7).
3. Old-caliber grep: yes — searched `internal/adapters/agent_runner_native_p139_windows_test.go` and `tools/p139-rig/*.ps1` for "power-loss safety / powerLossCovered set to true / production proven" style literals (expected no output); `git diff --name-only HEAD` confirms zero contract / directive / gate-table change (output in §9 and the `04-integration` logs).
4. All Low / Info captured in the report: yes — checked against `04-reviews/05-pre-review-r1.md`, `05-pre-review-r2.md`, `06-independent-scan-r1.md`, `07-blind-review.md`, `07-final-review-sol-r1.md`, `07-re-review-sol-r2..r5.md`, `07-cross-review-neon.md`; item-by-item registration in §7.
5. A-NN identifier references: none (this report neither defines nor references A-NN).

### Review input pack summary (with blind-isolation proof)

- Review inputs: each stage was given disk source, the raw `git diff HEAD`, CONTRACTS and the stop rulings, raw evidence bytes and the `04-integration` logs, not summaries.
- Blind isolation: the blind review was dispatched independently before ⑦, with **no review list attached** and no prior ①⑤⑥ conclusion supplied; its input was only the final implementation diff plus the task goal; it returned 1 Medium (archive batch mismatch) plus "no other Low / Info"; closure used a deterministic loop (no extra blind round): delete the old batch, re-archive from the canonical batch after fix2, verify item-by-item SHA-256 157/157, dual-shell recomputation (`07-blind-review-closure.md`).
- Independent cross-review: the Neon input pack explicitly excludes prior review reports (`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/07-review/input-list-neon.md`) and it independently produced `CROSS-REVIEW: FINDINGS`.

### Falsifiability (mechanical checks + mutation testing)

- Positive/negative mapping: `Test-P139Rig.ps1` ships positive cases and per-round negative cases (premise tampering, binding mismatch, journal digest mismatch, reconcile count tampering, derived requestId mismatch, attributable counterexample, out-of-set, bad round, null root, array root, key-name case, field types, empty `reopen.state`, and more); on the Go side `TestP139VerdictStateRules` / `TestP139MechanismDegradeFlushNotExecuted` / `TestP139ReopenPrecheckRejectsMissingPrebuild` provide state and degrade-arm counterexamples.
- Regression guards: the degrade arm (`slotFlushFn` performs no real flush) reaches `slot-header-synced` but the mechanism token is missing ⇒ C does not hold (`TestP139MechanismDegradeFlushNotExecuted`); a missing prebuild piece ⇒ that round is void and nothing is recreated (`TestP139ReopenPrecheckRejectsMissingPrebuild`); the blind-review batch mismatch ⇒ per-item hash inequality (the 157/157 re-check is the closure evidence).
- Mutation / break testing: no automated mutation tool was run against production files (no such tool in this environment); key guards were checked by adversarial negative cases and independent review (⑦ r1–r5, Neon, ⑥ r1); local `-race` is unavailable (no gcc/cgo) and Windows `c6slot` files do not enter the Ubuntu Race leg (§8 boundary statement).
- Falsifiability boundary: `p139native` runs on this host only and does not enter CI; power-loss recovery, cross-platform and cross-record-class are outside premise P; the evidence-level `proven` does not leave the qualified sentence of §1.

## 7 Findings and disposition

| ID | Severity | Source | Finding summary | Disposition |
|---|---|---|---|---|
| F-1 | Low | ③ | `Test-P139Rig.ps1` negative cases did not cover 4 mutation classes (premise / binding / journal digest / reconcile count) | Fixed (fix1 adds 4 negative cases; dual shell passes) |
| F-2 | Info | ③ | Go-side premise check lacked `buildTags` / `classes` / `stages` | Fixed (fix1 aligns with PS) |
| F-3 | Info | ③ | Degenerate-input classification detail differs between Go / PS (short header containing magic); the earlier "both fail-closed corruption" wording was inaccurate | Fixed (fix1 unifies the length lower bound to false); Recorded (Go strict decoding is authoritative, PS `ConvertFrom-Json` accepts duplicate keys) |
| F-4 | Info | ③ | F-4 dedicated-test assertion gaps (magic / total length, candidate distinctness, active-store second publish, reopen closure read-back) | Fixed (③ fix1 strengthens, see `03-verify-r1.md`) |
| R-1 | Low | ⑤ r1 | 5 evidence files broke the encoding rule (no BOM + CRLF / JSON CRLF) | Fixed (normalized to `.md` BOM + LF, `.json` no BOM + LF; ⑥ I-1 is one later file, ⑨ re-scan CR=0; the same-class residue is registered as GLM-B3-D1 and normalized) |
| R-2 | Low | ⑤ r1 | the proposal required the measured payload freeze in premise; it was missing then, and no N=5 statistical boundary text existed | Closed (fix3 records `launchIntentPayloadBytes` / `terminalIntentPayloadBytes` + SHA-256 in premise and the recomputer verifies; §1 carries the N=5 one-sided statistical boundary) |
| R-3 | Low | ⑤ r1 | parity difference: PS `ConvertFrom-Json` accepts duplicate keys while Go `Canonicalize` rejects them strictly; the `strict JSON` wording was inaccurate | Fixed (PS header comment corrected); Recorded (Go is the strict authority) |
| R-4 | Low | ⑤ r1 | PS did not pin the derived `requestId` deterministic value | Fixed (fix2 pins `request-<lowercased roundId>` + negative case) |
| R-5 | Low | ⑤ r1 | the verdict lacked the `disproven` third state | Fixed (fix2 Go / PS isomorphic three-state + negative case) |
| R-6 | Low | ⑤ r1 | pwsh 7.0–7.4 without `-DateKind` fails closed and wrongly rejects | Recorded (script header registers the support matrix = PS 5.1 or pwsh ≥7.5; current environment 5.1 and 7.7.1 pass) |
| R-7 | Low | ⑤ r1 | the binding negative case was not isolated (it also changed reopen) | Fixed (fix2 isolated negative case + derived-pin negative case) |
| R-8 | Info | ⑤ r1 | the dual-shell `Test-P139Rig` raw output was not archived | Closed (`04-integration/rig-selftest-*-fix2/fix3/fix4/idefix.txt`; the fix7 dual-shell 89/89 reading is in `07-r5-closure.md`) |
| R-9 | Info | ⑤ r1 | `contracts-157.txt` was a usage-error pseudo log | Fixed (deleted; cite `contracts.txt` 4/4 and the 157 assertion in `tools/contracts/contracts.test.js`) |
| R-10 | Info | ⑤ r1 | MANIFEST / SHA256SUMS were step 0 preliminary artifacts | Closed (rebuilt as final: `manifest entries=238 sha=238`; `MANIFEST.md` title "final, rebuilt by ⑧b") |
| I-1 | Low | ⑥ r1 | new receipt file CRLF | Fixed (`normalize-evidence.mjs` normalized to no BOM + LF; full evidence-tree re-scan CR=0) |
| I-2 | Info | ⑥ r1 | archive-source caliber ambiguity (old batch vs fix2 batch; old-format verifier logs) | Closed (fix6 batch is the canonical archive; §5 caliber of this report) |
| BF-1 | Medium | Blind review | the archive copy did not match the latest batch (batch mismatch) | Closed (deleted the old batch, re-archived from the fix2 batch, item-by-item SHA-256 157/157, dual-shell recomputation passes) |
| F-1 | High | ⑦ r1 | the discrimination gate had no same-payload control (payload varied by cut point) | Fixed (fix3 per-class fixed payload 632 / 2312 B + premise freeze + same-payload control; r2 confirms closed) |
| F-2 | Medium | ⑦ r1 | PS skipped required cross-checks (`null` values passed) + case-insensitive comparison | Fixed (fix3 rejects null / empty values, ordinal exact comparison + negative cases; r2 confirms closed) |
| F-3 | Medium | ⑦ r1 | Go could persist a `proven` contradicting its own check | Fixed (fix3 makes structure validity constrain class and top verdict + broken-chain regression; r2 confirms closed) |
| F-4 | Medium | ⑦ r1 | exception paths could leave a helper, kill errors discarded | Fixed (fix3 reclaim and error retention; fix4 early-exit attribution and self-exit guard; r3 confirms closed) |
| F-5 | Medium | ⑦ r1 | reopen verification could prebuild first and then report agreement | Fixed (fix3 checks the set and four slots first, a missing piece voids the round + test; r2 confirms closed) |
| F-6 | Medium | ⑦ r1 | the degrade arm could not distinguish "returned success" from "really flushed" | Fixed (fix3 mechanism tokens are emitted only after a real `WriteAt` / `FlushFileBuffers`; the degrade arm has C false; r2 confirms closed) |
| F-7 | Medium | ⑦ r1 | F-4 did not run the real terminal publish chain and the collision rings shared one store | Fixed (③ fix1 real `PublishTerminal` end-to-end and reopen no-write idempotency; ③ fix2 independent-store real slot collision: same payload each entries=8 / collisions=7, divergent each round entries=6 / collisions=5; r3 confirms closed) |
| F-8 | Low | ⑦ r1 | negative-case logs could not prove the rejection reason | Fixed (fix3 key negative cases assert the specific diagnostic substring) |
| F-9 | Low | ⑦ r1 | two receipts contained CR | Fixed (normalized in the same batch as ⑥ I-1 / ⑤ R-1; ⑨ re-scan of the whole evidence tree CR=0) |
| R2-1 | Medium | ⑦ r2 | PS shape checks ran after the array was unrolled | Fixed (fix4 root-shape pre-check + negative cases; r3 confirms closed) |
| R2-2 | Medium | ⑦ r2 | the Go structure gate did not validate the on-disk plan and bad-round counting diverged | Fixed (fix4 item-by-item `matrix/plan.json` comparison + null-round counting; r3 partially confirms and transfers to R3-2) |
| R2-3 | Medium | ⑦ r2 | a helper self-exit could be misrecorded as a successful injection | Fixed (fix4 self-exit guard started at entry, `killed=true` only on a successful parent kill; r3 confirms closed) |
| R2-4 | Medium | ⑦ r2 | the collision rings did not assert a real slot-publish collision | Fixed (③ fix2 fixture asserts the real `fs.ErrExist` collision count; r3 confirms closed) |
| R3-1 | Medium | ⑦ r3 | a case-wrong plan key could bypass the Go structure gate | Fixed (fix5 exact key sets; r4 decision path closed, transferred to R4-2 for all reads; fix6 closes) |
| R3-2 | Medium | ⑦ r3 | a field-type error made Go skip the same-round slot corruption | Fixed (fix5 bad-round counting and raw slot corruption aligned between Go / PS, corruption takes precedence as unresolved; r4 confirms fixtures pass and transfers to R4-1; fix6 closes) |
| R4-1 | Medium | ⑦ r4 | required field type decisions still disagreed (`headerPayloadLen` null, `recordedAt`) | Fixed (fix6 strict type decoding and null rejection + negative cases; r5 confirms closed) |
| R4-2 | Low | ⑦ r4 | Go auxiliary reads did not all use exact key sets | Fixed (fix6 marker / round reads go through exact key sets; r5 confirms closed) |
| R5-1 | Medium | ⑦ r5 | PS failed to reject an empty `reopen.state` | Closed (user option-A ruling: fix7 empty-string rejection + negative case + dual-shell recomputation without regression + deterministic self-proof; `07-r5-closure.md`) |
| N-1 | Medium | Neon | `TestC6LTActiveTerminalPublisherEndToEnd` did not call the real `AgentRunnerTerminalPublisher` | Fixed (③ fix1 real `PublishTerminal` end-to-end + reopen no-write idempotency; r2 confirms closed) |
| N-2 | Medium | Neon | trace binding checked only a strictly increasing subsequence, not a contiguous prefix | Fixed (fix3 contiguous-prefix check + negative cases; r2 confirms closed) |
| N-3 | Medium | Neon | premise lacked measured payload sizes (proposal §B requirement) | Fixed (fix3 freezes 632 / 2312 B + SHA-256 into premise and the recomputation check; r2 confirms closed) |
| N-4 | Low | Neon | negative controls did not assert a real uncommitted payload tail (`slotSize > 16`) | Fixed (fix3 per-stage fixed slot-shape verification + negative cases) |
| N-5 | Low | Neon | failure-pack scoring divergence between Go / PS and the `rounds/` closed set | Fixed (fix3 / fix4 align counting and the closed set; r2 confirms closed) |
| N-6 | Low | Neon | `Invoke-P139Matrix.ps1` environment restore and `-TestName` validation | Fixed (fix3 `try/finally` + safe character validation) |
| N-7 | Info | Neon | hygiene items (`exitCode` / error field checks, BOM tolerance, reparse check, passed-through probe values) | Fixed (fix3 adds `exitCode != 0` and empty error field checks, source-leaf reparse check; the rest Recorded) |
| IDE-1 | Info | same-turn user request | IDE warnings (unused `$prebuildConsistent`, verb naming) | Fixed (removed the unused assignment, `Convert-P139FirstHexChar` naming, local gopls buildFlags; r4 / r5 confirm no behaviour change) |
| GLM-B2-1 | Medium | GLM batch 2 | one EN `sixstage` fence word was translated (`已闭合` → `Closed`), breaking the verbatim-transcript caliber | Fixed (EN fence line 13 changed to `已闭合的 R-1`; both fences byte-identical; re-checked by GLM batch 3) |
| GLM-B3-D1 | Low | GLM batch 3 | 4 receipt JSON files contained CRLF (`06-glm-batch1/2/3.json`, `08-docs-a.json`) | Fixed (`normalize-evidence.mjs` normalized to no BOM + LF; JSON values unchanged) |
| GLM-B3-D2 | Low | GLM batch 3 | 5 `05-gates` txt files contained CRLF (one more was occupied and unread) | Fixed (normalized to LF in the same round; 6 `05-gates` txt files normalized in fact) |

- ⑦ final state registered honestly: Sol r5 ended at `RE-REVIEW: FINDINGS` (Medium R5-1), **not PASS**; it was closed by the user r5 stop-point ruling option A + ② fix7 + controller deterministic self-proof (the 5th same-class quota exception, merged into ADR-065, no precedent).
- P138 hand-off residual final states: F-4 **Closed** (real `AgentRunnerTerminalPublisher.PublishTerminal` end-to-end + independent-store real slot collision: same payload L / T each entries=8 / collisions=7, divergent each round entries=6 / collisions=5, `03-verify-fix2.md`); L-1 **Closed** (`c6RunCommitWindowReadRace` reclaim order); L-3 **untouched** (H-1-A does not trigger the wiring path); M-2 **maintained** (schemaVersion `"1"`, 7 fields, old prebuild-set reopen fail-closed).
- Registered limitations (not defects of this slice, recorded as-is): PS `ConvertFrom-Json` accepts duplicate keys (Go strict decoding is authoritative); PowerShell 7.0–7.4 lacking `-DateKind` fails closed and wrongly rejects (support matrix = PS 5.1 or pwsh ≥7.5; current environment 5.1 and 7.7.1 pass); no local `-race` (Windows `c6slot` files do not enter the Ubuntu Race leg).

## 8 Deviations / quota exception / ⑨ self-check

1. Deviations and counts: R = 0, D = 0; no out-of-scope change; temp-file closed set `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` (removed by ⑧c).
2. Quota exception (registered item by item, no precedent, merged into ADR-065):
   - after the ⑦ Sol Max 1+4 budget was exhausted, closing ⑦ r5 Medium R5-1 under option A via minimal remediation and deterministic re-verification (no 6th read, no rerun of the fixed batch) constitutes the 5th same-class quota exception (first four = OB-165 / OB-166 / ADR-063 / ADR-064); §7.5 revision-slice ledger +1.
   - the ② remediation-role temporary upgrade clause was **not triggered** (② stayed `DeepSeek V4.1 Flash (deepseek)` throughout).
3. Boundaries and caliber registered by the stop point 1 ruling (ADR-065): H-1-A evidence only, no wiring for now; H-1-B rejected; H-1-C transferred to the P140 candidate (not started).
4. IDE warning hygiene (same-turn user request): removed the unused `$prebuildConsistent` assignment; `Convert-P139FirstHexChar` verb naming; local gitignored `.vscode/settings.json` gopls buildFlags gained `p139native`; no semantic change, confirmed by r4 / r5.
5. Known boundaries (registered as-is): N=5 statistical resolution (§1); payloads are slot-path measurements (632 / 2312 B), not mixed with the P136 plain-link literals (629 / 2300); injection = `TerminateProcess` (page cache retained), not power loss; `launch-identity` / `terminal-closure` not covered; local `-race` unavailable; `p139native` does not enter CI.
6. ⑧a self-check: see §6 (five items complete, no A-NN references).
7. ⑨ self-check: the 15 final gate logs are in `05-gates/` (gofmt / build / vet×4 all exit 0 with empty output; `contracts` tests 4 / pass 4 / fail 0; `selftest` 849/849; default-all exit 0; c6slot-adapters 413.458s; p136native 8.706s; p139-state 10.207s); dual-shell recomputation of the fix6 archive both exit 0 / `VERDICT proven`, `Test-P139Rig` fix7 dual shell 89/89, PSScriptAnalyzer 0 findings on both rules (`07-r5-closure.md`); `normalize-evidence.mjs` normalized 10 files; `build-manifest.mjs` rebuilt `MANIFEST.md` / `SHA256SUMS.txt` (`manifest entries=238 sha=238`).

## 9 Gate results

| Item | Reading (time point) |
|---|---|
| Step 0 baseline | three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4 baseline); SELFTEST 849/849; HEAD `5bd520c` (`00-step0/`) |
| gofmt (repository) | exit 0, empty output (`05-gates/final-gofmt.txt`) |
| `go build ./...` | exit 0, empty output (`05-gates/final-build.txt`) |
| `go vet ./...` | exit 0, empty output (`05-gates/final-vet.txt`) |
| `GOOS=linux go vet ./...` | exit 0, empty output (`05-gates/final-vet-linux.txt`) |
| `go vet -tags "c6slot" ./...` | exit 0, empty output (`05-gates/final-vet-c6slot.txt`) |
| `go vet -tags "p139native c6slot" ./...` | exit 0, empty output (`05-gates/final-vet-p139native.txt`) |
| `go test -count=1 ./...` (default build) | exit 0 (15 packages `ok`, 0 FAIL; adapters 343.171s; `05-gates/final-test-default-all.txt`) |
| `go test -tags "c6slot" ./internal/adapters` | `ok github.com/larsonzh/prfrail/internal/adapters 413.458s` (`05-gates/final-test-c6slot-adapters.txt`) |
| `go test -tags "p136native c6slot" -run TestP136 ./internal/adapters` (P136 no regression) | `ok github.com/larsonzh/prfrail/internal/adapters 8.706s` (`05-gates/final-test-p136native.txt`) |
| P139 native matrix / state / degrade / precheck | `ok github.com/larsonzh/prfrail/internal/adapters 10.207s` (`05-gates/final-test-p139-state.txt`) |
| npm contracts 4/4 + fixtures 157 assertion | `tests 4 / pass 4 / fail 0` (`05-gates/final-contracts.txt`) |
| `SELFTEST: PASS 849/849` | last line `SELFTEST: PASS 849/849` (`05-gates/selftest-final.txt`) |
| three-scope gate `TOTAL_FAIL=0` | tree / index: 255 items each, `TOTAL_FAIL=0`; ci: current HEAD 4-item baseline segment `TOTAL_FAIL=0` (the ci leg for P139 changes is to be re-checked by CI after commit); logs `05-gates/gate-final-{tree,index,ci}.txt` |
| bilingual six shapes / numstat / G4b `unknown=[]` | six shapes all true; numstat symmetric; G4b newCjk=627, `unknown=[]` (whitelist=65, fence-exempt=194); G7-b, G8-a/b/d and G9 all PASS |
| G8 manifest (MANIFEST ≡ SHA256SUMS ≡ payload set) | rebuilt (`manifest entries=238 sha=238`; evidence tree 240 files = 238 payloads + 2 metadata) |
| ⑧a-time pre-check (not the ⑨ final; tree scope) | closed by the ⑨ final re-run: tree and index 255 items each, `TOTAL_FAIL=0`; the ci current HEAD 4-item baseline segment is also `TOTAL_FAIL=0` |

## 10 ⑧c closeout cleanup

- ⑧c actual run (2026-12-25): temp-file closed set = `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` (including the `baseline-wt/` detached worktree, `fix6-matrix`, `fix6-evidence`, `04-integration/`, `05-gates/`, `07-review/` and the mechanical scripts); ran `git worktree remove --force` + `git worktree prune`, then precisely removed this slice's tmp directory.
- ⑧c/⑩ re-read: `git worktree list` shows only the main worktree; `Test-Path` on this slice's tmp = False; tmp top level keeps only `.gitkeep`, `gates-cache/`, `P135-S2-REAL-DISPATCH-PILOT/` (the one-time PS probe was deleted per the ⑩ closeout; the corresponding notes in archived reviews and GLM audits are historical and closed by this deletion); confirmed no editor-buffer re-write residue; `sessbridge` was never touched.

## 11 Cost and metering

- Probes 0; R = 0, D = 0; environment: Windows host, no VM, no network proxy, elevated leg not executed here.
- Review budget: ① 1 (V4 Pro 1+1, 1 left) · ② 8 (Flash mandatory; initial + fix1–fix7; **not upscaled**) · ③ 3 (Flash; r1 + fix1 + fix2) · ⑤ 2 (V4 Pro 1+1 exhausted) · ⑥ 1 (MAI, quota ≤3) · blind 1 (Codex regular tier, counted +1 separately) · ⑦ Sol 5 (Max deep tier 1+4 exhausted) · ⑦ Neon 1 (Extra High cross) · ⑧ 2 (⑧a draft + ⑧b final) · GLM batches 1 / 2 / 3 all dispatched.
- Receipts: `06-dispatch-receipts/` written per dispatch (27 items, including `08-docs-b.json`; no 09 dispatch receipt — ⑨ is executed by the controller); GLM batch 1 output `06-glm/batch1.md` (enumeration and number checks pass), batch 2 `06-glm/batch2.md` (`MIRROR PASS WITH 1 FINDING`, closed), batch 3 `06-glm/batch3.md` (`PASS WITH FINDINGS`, D-1 / D-2 closed by normalization).
- Quota exception: the option-A closure after the ⑦ 1+4 exhaustion = the 5th same-class quota exception (already merged into ADR-065, no precedent, §7.5 ledger +1).
- Commit authorization: stopped at ⑩ pending authorization (2 commits + 2 pushes authorized in the same turn: main commit + §11.2 backfill if any, origin SSH only, never gitee); this slice executed no commit / push.

## 12 Commit and CI (§12 backfill slot)

| Slot | Content |
|---|---|
| Commit / push | user-authorized 2 commits + 2 pushes in the same turn (main commit + §11.2 backfill); main-commit push: `5bd520c..3f70aed main -> main`, origin (SSH) only, never gitee |
| Commit id | `3f70aed` (message `feat: P139 L/T slot durability evidence (S2)`, staged set 255 items); §11.2 backfill commit: `docs: P139 closeout backfill CI evidence (§11.2)` |
| CI run id | `51793973253` (head `3f70aed`, https://github.com/larsonzh/prfrail/actions/runs/51793973253) |
| CI conclusion | **success**: Go windows-latest / Go ubuntu-latest both success (Candidate build / Candidate probe / Bootstrap and release evidence skipped as expected); both legs `GATE REPORT scope=ci changed=255`, `TOTAL_FAIL=0`; both legs `SELFTEST: PASS 849/849`; package-level `ok` evidence: windows `internal/adapters 128.127s` / `internal/console 57.734s`, ubuntu `internal/adapters 14.020s` / `internal/console 4.675s`; ubuntu **Race leg** success (6 packages `ok`: adapters 104.225s / chain 2.040s / console 24.125s / gates 4.229s / guard 4.346s / tickets 5.420s; `-race` machine check passed); windows Race and Contract fixtures legs skipped as expected |
| §11.2 backfill | docs-only backfill commit (message `docs: P139 closeout backfill CI evidence (§11.2)`), origin only; the backfill-commit CI is for observation only and triggers no further commit |
| §11.2 write-back check | report pair: backfilled (§12 table fully filled); ledger P139 section: not applicable (this authorization covers only the report §12 slot backfill, no semantic change); DEV_PLAN: not applicable; ADR: not applicable |

## 13 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified model | Count | Conclusion summary |
|---|---|---|---|---|
| ① evidence proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 1 | proposal complete `01-proposal-r1.md`; receipt `06-dispatch-receipts/01-design.json` (2026-12-25T08:26:06+08:00) |
| ② evidence rig and implementation | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 8 (initial + fix1–fix7) | rig and four scripts + L-1 closeout + round-by-round remediation; not upscaled; receipts `06-dispatch-receipts/02-implement*.json` |
| ③ contract fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 3 (r1 + fix1 + fix2) | r1 `TEST: PASS WITH FINDINGS` → `TEST: DONE`; fix1 strengthens the F-4 assertions; fix2 clamps the real-slot collision; receipts `03-verify*.json` |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 2 (r1 / r2) | r1 `PRE-REVIEW: PASS WITH FIXES`; r2 `PRE-REVIEW: PASS WITH NOTES`; receipts `05-pre-review-r1.json` / `r2.json` |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS` (Low 1 / Info 1); verbatim transcript in §6; receipt `06-independent-scan-r1.json` |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | 1 | `BLIND REVIEW: FINDINGS` (Medium 1, closed deterministically); receipt `07-blind-review.json` |
| ⑦ main | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | 5 (r1–r5, 1+4 exhausted) | r1–r5 all `FINDINGS`; the r5 residual closed under the user option-A ruling; receipts `07-final-review-sol-r1.json` / `07-re-review-sol-r2..r5.json` |
| ⑦ cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS` (Medium 3 / Low 3 / Info 1, all closed or registered); receipt `07-cross-review-neon.json` |
| ⑧ documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 2 (⑧a + ⑧b) | ⑧a report-pair draft + ledger / DEV_PLAN completed-state sync (receipt `08-docs-a.json`); ⑧b final backfill (placeholders + 255 artifacts entries; receipt `08-docs-b.json`) |
| GLM batch assistant | deep-reasoner | `GLM-5.3-Flash (glm)` | 3 (batches 1 / 2 / 3) | batch 1 enumeration and number check PASS; batch 2 `MIRROR PASS WITH 1 FINDING`; batch 3 `PASS WITH FINDINGS`; receipts `06-glm-batch1.json` / `06-glm-batch2.json` / `06-glm-batch3.json`; outputs `06-glm/batch{1,2,3}.md` |

> This slice stops at ⑩ pending authorization (2 commits + 2 pushes in the same turn: main commit + §11.2 backfill if any, origin SSH only, never gitee); the dispatch table comes from the per-dispatch receipts in `06-dispatch-receipts/`; ⑨ is executed by the controller and has no 09 dispatch receipt.

## 14 Explicitly not executed / precedent-ban check / next-step recommendation

- Explicitly not executed: resolver wiring (H-1-A); production L/T still `unproven`; elevated leg (P135) not released, not executed; power-loss recovery not covered; no S-G1/S-G8 unlock, no gate-table change; `p83_security_findings_test.go` (L-3) untouched; P140 not started; §7.5 revision-slice ledger maintained; gitee not pushed; commit / push not executed; CI not triggered.
- Precedent-ban check: every quota exception cited by this slice (ADR-063 / ADR-064 / this 5th case, merged into ADR-065) is marked "not a precedent"; the ② upgrade clause was not triggered and not used as a precedent; P136 frozen evidence (R4 hard caliber) does not count toward L/T evidence; the ADR-065 registration agrees with this slice's rulings (verified).
- Next-step recommendation: after the same-turn user authorization of commit / push (origin SSH only), observe the CI legs and the package-level `ok` evidence; a red Race leg ⇒ stop-report; the v118 snapshot follows §13.3.2 once the user names it; the P140 candidate (`S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`) awaits user naming; the §7.5 revision slice is to be raised separately.

## 15 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/p139-s2-lt-durability-slot-evidence.md	repo
docs/validation/p139-s2-lt-durability-slot-evidence_EN.md	repo
internal/adapters/agent_runner_native_p139_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go	repo
tools/p139-rig/Get-P139Verdict.ps1	repo
tools/p139-rig/Invoke-P139Matrix.ps1	repo
tools/p139-rig/New-P139Evidence.ps1	repo
tools/p139-rig/Test-P139Rig.ps1	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-briefing.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/baseline-summary.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling-r5.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/01-design-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix3.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix4.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix5.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix6.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix7.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/03-verify-fix1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/03-verify-fix2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/03-verify-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-blind-review-closure.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-r5-closure.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r5.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/journal.jsonl	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/cut.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/plan.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/reconcile.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/run.log	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/verdict.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/premise.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-build.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-contracts.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-gofmt.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-c6slot-adapters.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-default-all.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-p136native.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-p139-state.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet-c6slot.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet-linux.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet-p139native.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/selftest-final.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix7.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/03-verify-fix1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/03-verify-fix2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r4.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r5.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-glm/batch1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-glm/batch2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-glm/batch3.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/MANIFEST.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/SHA256SUMS.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/freedom-list.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/input-list.md	repo
```
