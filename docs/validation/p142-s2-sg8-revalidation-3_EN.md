# P142 报告：S2-SG8-REVALIDATION-3（S-G8 判定式第三次复验 + 环境前置登记 · 验证复验 + 条件实现类 · M · 中高风险 · 停于 ⑩ 报授权）

- Slice: `S2-SG8-REVALIDATION-3` (P142; source = v119 snapshot §4/§6 "next item = awaiting user naming of a new direction (S-G8 revalidation candidate)" + P131 report S-G8 revalidation surface pre-registration (reopen after the P127 three gaps are implemented) + P135 elevated leg achieved (user executed 2026-12-26) + user naming on 2026-12-26 (environment prerequisite registration merged into this slice)) · tier `[SLICE]` · validation revalidation + conditional implementation · scale M · medium-high risk (S-G8 gate-criteria validation semantics + real-candidate class judgment) · probes 0
- Date: started 2026-12-26, closed 2026-12-27 · main controller = `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout · ⑧ carrier = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD `b660943` (`b660943e4e19e48782f31918b234ff02da76feb3`) = origin/main · directive v1.99 (not bumped) · SELFTEST 849/849 · step-0 three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4) · rolling windows v117=279 / v118=303 / v119=327 · ADR 67→68 · OB 166→167 · DR 23 · deferrals 33 · P141 no-tail 470 · P140 316 · c6slot evidence entries 3 · sessbridge zero change · tmp top level = `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`
- Role chain: ① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 time (1+1 with 1 left) · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` mandatory 6 times (post-stop-point-1 registration + blindfix + fix-sol-r1 + fix-sol-r2 + fix-neon + fix-sol-r3); plus 1 ② remediation (fix-glm) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 time (G7-g) · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 time (r1; 1+1 with 1 left) · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 2 times (2/3) · blind `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 time (counted separately +1) · ⑦ main `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max depth tier 3 reads (M-tier 1+2 exhausted) · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 time · ⑧ actual dispatch a/b · GLM `deep-reasoner` + `GLM-5.3-Flash (glm)` 3 batches (batch1 PASS; batch2 FINDINGS 1 item closed via ② fix-glm + B2-F-1 corrected and closed by ⑧b; batch3 PASS) · probes 0 · R=0 D=0
- Boundaries: no S-G1/S-G8 unlock claim · zero gate-table change · directive rule body and version v1.99 unchanged (only the OB-167 record row appended under §12.4) · CONTRACTS unchanged · zero production code / gate criteria / schemas / fixtures (157) · frozen artifacts and tmp/P135 unchanged · stopped at ⑩ pending authorization · origin SSH only · never gitee

> Global caliber note: every conclusion in this report is a fact record or a user-ruling transcription; line anchors are locator hints only, disk text prevails; ⑧b final (⑨ final readings in §9); no gate-unlock claim.

## 1 结论摘要

| 项 | 结论 |
|---|---|
| Slice nature | validation revalidation + conditional implementation (`[SLICE]`); M medium-high risk; S-G8 formula third revalidation + environment prerequisite registration (option B) + P122 risk fulfilment closure (OB-167) + report pair / evidence pack; zero production code, zero gate criteria, zero gate-table and contract change, no unlock claim |
| Stop point 1 | real user ruling of 2026-12-26, a–e all adopted; a = adopt the proposal (formula false: P1 true / P2 false / P3 false; overturn condition ④ first hit ⇒ assertion overturned, S-G8 stays blocked, no unlock claim); ① landing = option B (`INSTALLATION` §1.2, `+3/-0` each; option A not landed ⇒ `CONTRACTS` unchanged); ② `OB-167` (measured fulfilled scope only `SeAssignPrimaryTokenPrivilege`); ③ ⑦ option B = `Sol Max` M-tier 1+2 + `Neon Extra High` cross 1 same ring + wording correction (not a quota exception, not registered as an OB-37 downgrade, not a precedent); ④ ⑥ unified by ③; ⑤ transcript defects recorded in reconciliation artifact; b/c/d/e confirmed |
| Formula result | `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false (P1 = true, P2 = false, P3 = false); overturn condition ④ first hit (Step 6b passed and ② R-1 not executable) ⇒ assertion overturned per the P114 §4 text, S-G8 stays blocked, no S-G1/S-G8 unlock claim, zero gate-table change; even an all-true factor set only enters the re-assessment surface |
| Environment prerequisite registration | option B landed in `docs/INSTALLATION{,_EN}.md` §1.2 (CN/EN `+3/-0` each); option A not landed ⇒ `docs/CONTRACTS{,_EN}.md` zero change (machine-checked by ⑨) |
| P122 closure | `OB-167` landed in `docs/DELIVERY_DIRECTIVE{,_EN}.md` §12.4 (CN/EN `+1/-0` each); measured fulfilled scope only `SeAssignPrimaryTokenPrivilege`; other privileges not measured, no closure claimed |
| Evidence integrity | 34 items (32 copies + 2 derived); slot payloadLen 1125/815/0/0; final JSON verbatim; tmp/P135 unchanged; disclosures: four transcript defects + rerun6 residue + probe rename + 34→32 dedup |
| ③ verification | `VERIFY: PASS`; ⑥ unified position = partial (comparison gate ran and passed on real argv; record source is gen offline declaration, not a real matrix comparison ⇒ not passed, P3 = false unchanged) |
| Review chain | ⑤ PASS WITH FIXES (Medium+ 0) → ⑥ r1 FINDINGS (Low 1) → ⑥ r2 PASS → blind PASS WITH FIXES (Medium 2 + Low 1) → ② blindfix → ⑦ Sol r1 FINDINGS (High 2 / Medium 4 / Low 4) → ② fix-sol-r1 → Sol r2 FINDINGS (H-1/M-1 input-package residues + L-5) → ② fix-sol-r2 → Neon CROSS-REVIEW FINDINGS (Medium 4 / Low 2 / Info 1) → ② fix-neon → Sol r3 PASS WITH FIXES (H-1/M-1/N-1..N-6 closed; 3 Low left) → ② fix-sol-r3 closure → GLM batch1 PASS → GLM batch2 FINDINGS (B2-F-1 Medium corrected and closed by ⑧b; B2-O-1 / B2-O-2 revised by ⑧b; B2-O-4 closed by ② fix-glm) → GLM batch3 PASS (F-1 closed by ② fix-glm) |
| Gates | ⑨ final three scopes `TOTAL_FAIL=0` (index / tree / ci; including G8-a / G8-b PASS, G4b unknown=[]); ⑨ final readings in §9 (logs `05-gates/gate-final-{index,tree,ci}.txt`) |
| Closeout | ✅ Complete: ⑧a draft → ⑧b final → ⑧c cleanup; stopped at ⑩ awaiting authorization (not committed, not pushed) |
| Metering | probes 0; R = 0, D = 0; no quota exception; 22 receipts (final) |

## 2 停点 1 裁定（用户 2026-12-26）

- Nature: real user ruling; transcript `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-ruling.md`.
- a: adopt the revalidation proposal — formula `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false (P1 = true, P2 = false, P3 = false); overturn condition ④ first hit ⇒ per the P114 §4 text "assertion overturned, S-G8 stays blocked"; the report explicitly states "stays blocked, no unlock claim"; three anchors (flag parsing + anchor fields + transcript argv) handed to ③ for anchor-by-anchor checking.
- ①: landing = option B (`docs/INSTALLATION{,_EN}.md` §1.2, full CN/EN draft per proposal §7.2, numstat `+3/-0` each); option A not landed ⇒ `docs/CONTRACTS{,_EN}.md` zero change (machine-checked by ⑨).
- ②: P122 risk fulfilment closure = `OB-167` (§12.4 row, four elements per proposal §8; measured fulfilled scope only `SeAssignPrimaryTokenPrivilege`, other privileges explicitly stated as not measured and no closure claimed).
- ③: ⑦ = keep locked option B (`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max M-tier 1+2, second re-review with narrowed input + `Gemini 4 Neon (copilot)` Extra High cross 1, §5.2 combination clause, same-ring legs); wording correction = the §7.5 stratified M-tier row literally reads 1+2 ⇒ taking the M-tier row is not a quota exception and is not registered as an OB-37 downgrade; ADR-068 records truthfully "prior same-class slices (P124/P131/P141) ran at high-risk row 1+3/1+4; this slice per user ruling of 2026-12-26 runs at M-tier row 1+2 (budget background = this month Copilot Max 99% used, 0% extra budget), not a precedent".
- ④: the ⑥ interpretation ambiguity (proposal "not executed" vs controller note "comparison gate passed on real argv") handed to ③ for a unified position; the report follows the ③ conclusion without prejudging.
- ⑤: transcript defects acknowledged and handled — ② landed the slot reconciliation artifact `03-p135-elevated/slot-payloadlen-reconciliation.md` + the report §Residual truthfully records three defects (§0/§11 over-claim, §1 missing verbatim first-round C2 output, §12 note; ⑦ cross added the fourth ordering defect); tmp transcript unchanged, citations follow the on-disk slot table and final JSON.
- b: adopt §11 (option B ⇒ INSTALLATION pair mirror + symmetric numstat + G3(a.1)/G6-4/G4b avoidance).
- c: adopt the full §12 list; ADR-068 mandatory; CONTRACTS zero change machine-checked by ⑨; the explicit zero-change list verified item by item.
- d: confirmed (Windows host, no VM/proxy, probes 0, no new elevated leg, P135 evidence cited read-only).
- e: confirmed (② Flash mandatory + upgrade clause must go into ADR-068, no further instance, not a precedent; ③ Flash ≥1 (G7-g); ⑤ V4 Pro 1+1; ⑥ MAI ≤3 mandatory; blind review drawn 1 (touches "identity", before ⑦, no checklist attached, counted separately +1); ⑦ option B; ⑧ actual dispatch; GLM ×3 actual dispatch; probes 0; no extra rounds across tiers).
- Execution requirements: after the ruling run unattended through ② → ③ → ④ → ⑤ → ⑥ → blind → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩; stop at ⑩ reporting the authorization request without committing; origin SSH only, never gitee; no S-G1/S-G8 unlock claim, zero gate-table change, no directive change (v1.99), zero production code `internal/**`, P135 elevated leg not rerun, the formula conclusion may not modify the gate-table state by itself.
- Registration: ADR-068 landed in `docs/ADR_REGISTER{,_EN}.md` (ADR max 67→68); `OB-167` landed in §12.4 (OB max 166→167).

## 3 判定式复验结论

### 3.1 P1 / P2 / P3 逐因子

| 因子 | 结论 | 依据摘要 |
|---|---|---|
| P1 (real enforcement wiring landed) | **true** | three anchors hold: flag parsing `cli.go:350` / `:364-376` / `:421` / `:535` / `:664` / `:806` and `cli_agent_identity_test.go:259`; anchor `identityWiring=dedicated` / `identityWriteProof` 71 chars / `managedWriteProofShape=creation` / SHA `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333` / 533 B; transcript §9 `:453` argv contains `--agent-identity dedicated:pfrail-agent`; §8 four legs OK |
| P2 (S1 same-identity always-refuse removal evidence) | **false** | guard precheck and Step 6b passed: acl apply ok=true / 5 items true / revert zero-difference (only relative to the rerun7 baseline, see §5 disclosure); real dispatch three events = partial: permit claimed, R payloadLen 1125, launch-intent payloadLen 815, spawn pid 3060, child process ran; no `identity.*`, no `terminal-closure.*`; state-events 11 rows ending FAILED; final string verbatim = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`; S1 comparison sub-face not met: probes 0, P124 ruling b caliber, cross-instance FileID infeasible |
| P3 (seven acceptance criteria executable and passed) | **false** | none of the seven criteria can be judged passed as a whole (item by item in 3.4): ① passed (availability surface only), ② R-1 not executable, ③ not passed, ④ not executed, ⑤ partial, ⑥ partial, ⑦ not executed |

Conjunction: `S-G8-unlockable := P1 ∧ P2 ∧ P3` = true ∧ false ∧ false = false ⇒ S-G8 stays blocked; this slice claims no unlock, changes no gate table, and does not judge any S-G gate itself.

### 3.2 四反例

| 反例 | 结论 | 依据 |
|---|---|---|
| ① conservation | **holds (original criterion kept)** | conservation criterion = any mutation right granted in the protected domain ⇒ REFUSED, zero dispatch (P114 §4 text); historical restricted negative example P124 ce1 2/2 PASS; P135 is a dedicated positive dispatch after protected-domain observation passed (not a dispatch after a mutation right was granted); no new same-condition negative example in this slice (probes 0); supplementary measurements (1314 always-refused, identity always-refused + reclaim) do not replace the original negative example; the proposal §3 ① wording "criterion rewrite / zero-dispatch clause invalidated" was corrected per ⑦ H-1 |
| ② identity regression | **holds** | 1314 always-refused, current leg OK; `TestStartManagedDedicatedNeverFallsBackWindows` exists + P124 PASS citation |
| ③ S1 same-identity comparison | **holds** | same-instance determinism + identical refusal cause; cross-instance infeasibility recorded truthfully; `sha256:3bc7b850…7fe5eb` is historical record only |
| ④ platform equivalence | **holds** | Windows host; no VM/proxy; `GOOS=linux go vet` compile surface + CI ubuntu leg |

### 3.3 四推翻条件

| # | 条件 | 核查 | 依据 |
|---|---|---|---|
| ① | managed process actually runs under the operator token | **not hit** | no fallback to the operator token: anchor `identityWiring=dedicated` + `managed-process.identity.json` + pre-grant 1314 evidence of the dedicated path |
| ② | guard observation still judges the operator token yet returns nil | **not hit** | observation uses the identity observation domain + `identityWriteProof` non-empty; no evidence of an operator token judged nil |
| ③ | REFUSED after ACL supply with non-reproducible attribution | **not hit** | apply ok=true, 5 verification items true, revert zero-difference (relative to the rerun7 baseline caliber), attribution reproducible |
| ④ | Step 6b passed yet any of the seven criteria is not executable | **hit (first hit)** | Step 6b passed and ② R-1 not executable ⇒ per the P114 §4 text the assertion is overturned, S-G8 stays blocked; other results belong to P3 only and never serve as the basis of ④ |

Condition ④ is the first hit (at P124 / P131 the premise did not hold); this slice does not alter the gate table by itself, the conclusion was handed to the user at stop point 1 (already ruled, see §2); the report carries no unlock wording.

### 3.4 P108 §4.3 七项口径

| 项 | 判定 | 依据 |
|---|---|---|
| ① availability | **passed (availability surface only)** | P124 readings cited; P135 `inputs/availability.json` is a gen offline declaration (`doDigest(..., "declared")`), cannot serve as a real probe |
| ② confinement proof and injection | **R-1 not executable** | credentials not supplied (P124 caliber); no new evidence in this slice |
| ③ end-to-end final state | **not passed (fail-closed)** | C2 is a real dispatch of the production assembly path to the offline `agent-stub.exe` (not a real host-auth candidate end-to-end); the run stopped at the launch-identity refusal and never reached terminal-closure; the real host-auth candidate was not verified; no completed / no postflight |
| ④ three-state injection | **not executed (partial observation)** | `stub.pid` 5 B non-empty, `stub-child.pid` 0 B empty; the missing state was not injected |
| ⑤ metering verifiable | **partial (not passed)** | `usage.json` strictly decodes `{"calls":2,"tokens":123,"durationMs":5}`; `cost-ledger` `settledAmountMicros=0` / `unknownReservedAmountMicros=1000`, no R/C summary settlement entry |
| ⑥ matrix comparison admission acceptance | **partial (not passed)** | ③ unified position: the comparison gate ran and passed on real argv; the record source is gen offline declaration, not a real matrix comparison; P3 = false unchanged |
| ⑦ negative-example injection | **not executed** | `stopped` is the identity-refusal reclaim path, not a negative-example injection |

Conclusion: `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false ⇒ S-G8 stays blocked, no S-G1/S-G8 unlock claim, zero gate-table change; even an all-true factor set only enters the re-assessment surface (the re-assessment conclusion is ruled separately); the conclusion is supported by the current gate-table `BLOCKED` (`s1-exit.md:52`) (the gate table has no standalone S-G8 row).

## 4 变更概要与登记

### 4.1 文档登记

| 文件对 | numstat CN/EN | 落点 |
|---|---|---|
| `docs/INSTALLATION{,_EN}.md` | `+3/-0` / `+3/-0` | §1.2 title `:58` / blank `:59` / paragraph `:60`, directly followed by `:61` `## 2.`; verbatim identical to proposal §7.2 option B draft (⑧a note: this adjacency is inherent in the fixed +3/-0 ruling form) |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | `+1/-0` / `+1/-0` | §12.4 `OB-167` `:1319`, immediately after OB-166; CN `**已登记**` / EN `**Registered**`; OB max 166→167; includes the archived copy path; rule body and version v1.99 unchanged |
| `docs/ADR_REGISTER{,_EN}.md` | `+1/-0` / `+1/-0` | ADR-068 (CN `:79` / EN `:80`); ADR max 67→68; includes the wording correction + hard boundaries (including CONTRACTS zero change and directive rule body and version v1.99 unchanged with only the OB-167 record row `+1/-0` appended under §12.4) |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | `+26/-0` / `+26/-0` | ledger P142 section (24 at inception + 2 stop-point-1 rows; stop-point-1 ruling CN `:3706` / EN `:3693`) |
| `docs/DEV_PLAN{,_EN}.md` | `+1/-0` / `+1/-0` | P142 entry CN `:247` / EN `:248`; `- [x]` complete state (⑧b final) |

### 4.2 环境前置登记（案 B）

- Landing: new section `docs/INSTALLATION{,_EN}.md` §1.2 (CN/EN `+3/-0` each, title + blank + paragraph; paragraph directly followed by `## 2.`).
- Key points: elevated runs under `dedicated` require `SeAssignPrimaryTokenPrivilege`; by default granted only to LOCAL SERVICE / NETWORK SERVICE, Administrators do not hold it by default; when missing, `CreateProcessAsUserW` error 1314 fails closed and never falls back to the current operator token; environment remediation = LSA authorization + sign-out/sign-in; other managed-identity privileges not measured and not asserted here.
- Boundary: option A (CONTRACTS) not landed ⇒ `docs/CONTRACTS{,_EN}.md` zero change (machine-checked by ⑨).

### 4.3 P122 风险兑现闭环（OB-167）

- Measured fulfilled scope: **only** `SeAssignPrimaryTokenPrivilege` (LSA authorization for Administrators + sign-out/sign-in + `secedit` confirmation + four probe legs OK + real dispatch advancing to launch-identity always-refused and reclaim).
- Unclaimed surface: other privileges not measured and no closure claimed; `SeIncreaseQuotaPrivilege` is an existing observation only and is not written into the closure scope (after ⑦ Sol r1 H-2 remediation `OB-167` keeps only `SeAssignPrimaryTokenPrivilege`).
- Closure basis: tmp original SHA256 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1` + archived copy `03-p135-elevated/03-transcript-20261226.txt` (both paths listed in the `OB-167` row, ⑦ cross N-6 closed).

### 4.4 证据包与输入概览

- Evidence root: `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`; `03-p135-elevated` 34 items (32 copies + 2 derived); `04-reviews/` (input package, diff snapshots, ⑤/⑥/blind/⑦ Sol r1–r3/Neon reports); `06-dispatch-receipts/` 22 items; `06-glm/` `batch1.md` / `batch2.md` / `batch3.md`; `05-gates/` 9 items of 04 logs + 12 items of final logs (8 command re-checks + 3 three-scope gate-final + 1 encoding-final); `MANIFEST.md` + `SHA256SUMS.txt`.
- Input package: `04-reviews/05-input-package.md` (shared read-only review material, finalized after remediation rounds) and 5 diff snapshots (`05-input-docs.diff`, `05-input-changes.diff`, `07-input-changes.diff`, `07-input-changes-r2.diff`, `07-input-changes-r3.diff`).
- Evidence integrity: tmp/P135 working set unchanged (34/34 original items rechecked identical); `slot-payloadlen-reconciliation.md` is the permanent reconciliation basis for slots and defects.

### 4.5 显式零改动清单

- `docs/CONTRACTS{,_EN}.md`: CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`.
- `docs/validation/s1-exit{,_EN}.md`: CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`.
- directive rule body and version (v1.99, only the OB-167 record row appended under §12.4); schemas and fixtures (157); `tools/gates/**`; production code `internal/**`.
- frozen report pairs and evidence packs (P114 / P121 / P124 / P125 / P131 / P140 / P141 etc.); `tmp/P135-S2-REAL-DISPATCH-PILOT/` (read-only reuse, zero change).
- sessbridge; README / OPERATIONS / ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY / DOCUMENTATION_PLAN / S1_SUPPORT_MATRIX / RELEASE_NOTES; `.github`.

## 5 证据包与校验

- Evidence root: `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`; payload count in `MANIFEST.md` (106 items), forming the complete pack (108 items) together with `MANIFEST.md` and `SHA256SUMS.txt`; each `SHA256SUMS.txt` line is `<64 lowercase hex>  <relative path>` (relative paths ascending, raw-byte hashes, including the CRLF bytes of `probe-main.raw.txt`).
- Input package and diff snapshots: `04-reviews/05-input-package.md` and 5 diff snapshots `05-input-docs.diff` / `05-input-changes.diff` / `07-input-changes.diff` / `07-input-changes-r2.diff` / `07-input-changes-r3.diff`.
- ⑥ sixstage fences: the r1/r2 bodies are byte-identical to `04-reviews/06-independent-scan-r1.md` / `06-independent-scan-r2.md` after BOM removal (see the two fences in §6).
- Encoding and receipts: `06-dispatch-receipts/` 22 items, all carrying the OB-161 six fields (`role` / `model` / `stage` / `startedAt` / `reason` / `retryOf`) and exact `startedAt`; each passed JSON.parse; `06-glm-batch1.json` source carried CRLF (8 occurrences) and was normalized to no-BOM + LF (content unchanged); `06-glm/batch1.md` normalized to BOM + LF; other copies are byte-identical.
- Resolvable direct links (from `docs/validation/`): [evidence pack MANIFEST](evidence/P142-S2-SG8-REVALIDATION-3/MANIFEST.md), [SHA256SUMS](evidence/P142-S2-SG8-REVALIDATION-3/SHA256SUMS.txt), [③ fact-check report](evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md), [⑥ r1 independent scan](evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r1.md), [⑦ Sol r1 final review](evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r1.md), [⑦ Neon cross review](evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-cross-review-neon.md), [GLM batch2](evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch2.md).

### 5.1 证据披露要点

- Four transcript defects (items (i)–(iv), details in `03-p135-elevated/slot-payloadlen-reconciliation.md` §3): (i) §0/§11 over-claim "R+C+terminal-intent landed" contradicts the empty on-disk slots; (ii) §1 lacks the verbatim first-round C2 output; (iii) §12 note "does not touch repository files" is the archival-time caliber; (iv) §0/§9 write the order as spawn → launch receipt, opposite to the real contract/dispatcher order.
- rerun6 residue: `acl-state-rerun6` did not run revert, so at `acl-state-rerun7` baseline capture the run-root already held the `pfrail-agent` explicit deny ACE; `zero-difference` holds only relative to the rerun7 baseline; this slice does not re-run revert and records it as an associated cleanup item for the later P135 working-set cleanup.
- probe rename: `probe/main.go` → `03-p135-elevated/probe-main.raw.txt` (5023 B, 144 CRLF occurrences; preserved by the existing `.gitattributes` `docs/validation/evidence/**/*.raw.txt -text` rule; SHA256 `2E08FB5F0F9BA75269743A66E707D983775A868D9AAB9A3D7C19045AEAF732F6`).
- 34→32 dedup: `inputs/authorization.json` and `inputs/cost.json` are byte-identical to `run-root/authorization-ledger.jsonl` and `run-root/cost-ledger.json`, so they were not copied twice (`inputs/` in the pack has no such two files).
- The `11453 B` reading of the reconciliation artifact inside `03-verify/03-fact-check-report.md` is the initial-verification-time (2026-12-26T23:24) reading; the final post-remediation bytes follow `MANIFEST.md`.
- Errata for one hash paraphrase corruption (`…CBV?`) in Section C of the ⑥ r2 report: the correct 64-char value is `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`; verification uses that value (archived files keep historical text unchanged).
- The inception-era OB-37 wording in `freedom-list.md` F-11 was superseded by the stop-point-1 ruling (pointing to `02-stop1/02-stop1-ruling.md` and ADR-068): not a quota exception, not registered as an OB-37 downgrade, not a precedent.
- ⑥ interpretation difference: the proposal §5 text "not executed" yields to the ③ unified position "partial" (comparison gate passed on real argv; record source gen offline declaration); P3 = false unchanged.
- the real host-auth candidate was not verified, terminal-closure was not reached, and the terminal state was not settled (`settledAmountMicros=0`).

## 6 审查链

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① proposal | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | proposal complete (formula false + four counterexamples + four overturn conditions + seven criteria + two option drafts + ⑦ lock recheck; `DESIGN: DONE`) |
| ② post-stop-point-1 registration | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | option B §1.2 + OB-167 + ADR-068 + ledger stop-point-1 section + `03-p135-elevated/` 34 items; symmetric numstat per pair |
| ③ fact check | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | `VERIFY: PASS` (three anchors + ⑥ unified position = partial; Medium+ 0) |
| ④ local validation | controller | 1 | gofmt / build / vet / linux vet / go test default and c6slot / contracts 4/4 / SELFTEST 849/849 (see §9) |
| ⑤ r1 pre-review | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS WITH FIXES` (Medium+ 0; Low 1 L-1 / Info 2 I-1, I-2); 1+1 with 1 left |
| ⑥ r1 independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: FINDINGS` (Low 1, same type as ⑤ L-1); 2/3 |
| ⑥ r2 independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS` (0 findings); 2/3 |
| blind review | `independent-reviewer` · `GPT-5.3-Codex (copilot)` regular tier | 1 | `BLIND REVIEW: PASS WITH FIXES` (Medium 2 + Low 1; counted separately +1) |
| ② blindfix | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | blind Medium 2 (ledger wording conflict / DEV_PLAN status conflict) + Low 1 (A2 expected-hash text) remediation |
| ⑦ Sol r1 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: FINDINGS` (High 2 H-1/H-2 / Medium 4 M-1..M-4 / Low 4 L-1..L-4) |
| ② fix-sol-r1 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | Sol r1 remediation (restore the P114 conservation criterion, narrow OB-167, narrow condition ④, distinguish C2, execution order, ledger status, L-1/L-4 etc.) |
| ⑦ Sol r2 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: FINDINGS` (H-1/M-1 input-package residues + L-5; H-2/M-2/M-3/M-4/L-1/L-4 closed; L-2/L-3 carried) |
| ② fix-sol-r2 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | shared input package §3 two lines synced (H-1/M-1 residues closed) |
| ⑦ cross (Neon) | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS` (Medium 4 N-1..N-4 / Low 2 N-5..N-6 / Info 1 N-7) |
| ② fix-neon | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | Neon N-1..N-6 remediation (rename disclosure, fourth ordering defect, rerun6 residue disclosure, ADR/ledger boundary wording, anchor calibration, OB-167 archived copy path) |
| ⑦ Sol r3 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: PASS WITH FIXES` (H-1/M-1/N-1..N-6 closed; 3 Low R3-1..R3-3 left; M-tier 1+2 exhausted) |
| ② fix-sol-r3 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | Sol r3 R3-1..R3-3 closed (four-defect summary unified, directive boundary, dacl quote precision) |
| GLM batch1 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH1: PASS` (27 checks PASS; observation O-1) |
| GLM batch2 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH2: FINDINGS` (B2-F-1 Medium; observations B2-O-1..B2-O-4) |
| GLM batch3 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH3: PASS` (14 checks all PASS; Info F-1..F-3) |
| ② fix-glm | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | GLM batch2/batch3 Info minor fixes (reconciliation artifact and ③ report dacl quote; input-package ledger anchor) |
| ⑧ documentation | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | a / b | ⑧a report pair draft; ⑧b finalization backfill and completion-state sync |

### ⑥ r1 verbatim transcription (sixstage fence, text not rewritten)

```sixstage
## Section A 扫描范围与方法

基于基线 `HEAD=b660943e4e19e48782f31918b234ff02da76feb3`，只读复核共享输入包、三份裁定材料、差异快照、③ 报告、关键派生件、生产装配代码、台账、门表及双语登记原文；逐锚核对 P114 判定式、三锚证据、暂存范围、编码保真与硬边界。

## Section B 发现表

| # | SEVERITY | 位置 | 说明 |
|---|---|---|---|
| 1 | Low | docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/01-plan/01-proposal-r1.md:183；docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md:52 | 方案书复制清单将 `probe/main.go` 写作目标名 `probe-main.go`，实际入库名为 `probe-main.raw.txt`；对账件和③报告已说明字节保真，但该源→目标更名尚缺少报告对单一锚点，⑧a 的清单若未保留映射仍可能造成重检歧义。 |

## Section C 核验细节

- 判定式 `P1=true ∧ P2=false ∧ P3=false` 经三锚复核成立：旗标声明、装配流和真实 argv 在位；anchor 字段与真实 `dedicated:pfrail-agent` 一致；P2 因 launch-identity 未达成且 S1 同身份摘要未满足而假；P3 因七项仍有不可执行、未通过、部分或未执行项而假。
- ⑥统一裁定成立：门在真实 C2 argv 上运行并放行，`enforcement.json/capability.json` 的记录源为 `gen` 离线声明；因此只记为部分，不判通过，不改变 P3=false。
- 推翻条件④首命中成立，报告口径必须维持 blocked；门表无独立解锁证据，未见解锁宣称或门表修改。
- 案 B 文本落点、OB-167、ADR-068 和台账 P142段均与裁定转录对应；CN/EN numstat 分别对称，OB 状态闭集合法，未宣称其他特权已闭环。
- 槽位 payloadLen 与字节数逐槽相符；completion/terminal-intent 均为16字节空槽；三处转录瑕疵和终局 JSON 均已保真登记。
- 暂存快照未显示生产代码、门禁、schema、fixtures、冻结报告对、CONTRACTS或门表改动；P135工作集原件复核口径为34/34相等。

## Section D 可证伪性

- 若三锚中的任一锚失配、真实摘要无法绑定 dedicated身份，或P135 evidence可被证明不是该run的原始产物，P1结论应反转。
- 若 launch-identity发布成功、S1同身份实证补齐且P3七项全部可执行通过，P2/P3可能反转，但任一因子反转不足以推翻当前整体 false。
- 若后续真实矩阵探针取代离线声明并证明⑥通过，只改变P3的⑥子项和 P3整体可重评面，不单独改变当前P2=false。
- L-1可通过⑧a清单明确源→目标映射并与方案书目标名一致而闭合。

## Section E 未验证部分与推翻条件

- 本轮未重跑P135提升腿、未执行VM或代理探针、未改生产代码，未提交或推送。
- MANIFEST与SHA256SUMS尚按既定阶段预告在⑧a补齐，当前G8-a红态属未闭合阶段，不作为本轮额定缺陷。
- P142报告对和其最终双语镜像尚未落盘；⑧a前不得作已归档完成声明。
- 当前证据的编码与SHA256逐项以③及对账件机读结果为依据，本轮未额外启动终端重算字节；若源件重命名后哈希或字节数变化，L-1将升级为保真问题。

INDEPENDENT SCAN: FINDINGS
```

### ⑥ r2 verbatim transcription (sixstage fence, text not rewritten)

```sixstage
## Section A 扫描范围与方法
基于基线 `HEAD=b660943e4e19e48782f31918b234ff02da76feb3` 的 r2 盲审复核，只读核验共享输入、整改后快照、停点裁定、③ 报告及工作区原文。硬约束复述：不宣称 S-G1/S-G8 解锁；门表、CONTRACTS、准则 v1.99 零改动；生产代码、门禁、Schema、fixtures、冻结证据包、P135 tmp 工作集零改动；探针 0、提升腿未重跑、不提交、不推送、不做 gitee。

## Section B 发现表
| # | SEVERITY | 位置 | 说明 |
|---|---|---|---|
(no findings)

## Section C 核验细节
- 台账旧口径在工作区原文已闭合：[docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3691)、[docs/t027/REMAINING_SLICES_EN.md](docs/t027/REMAINING_SLICES_EN.md#L3678)；中英文均为 M 档 1+2、无额度例外、无 OB-37 降档登记。四份实际文件中未检出旧口径残留。
- DEV_PLAN 状态已改为停点 1 已裁定、进行中：[docs/DEV_PLAN.md](docs/DEV_PLAN.md#L247)、[docs/DEV_PLAN_EN.md](docs/DEV_PLAN_EN.md#L248)，双语状态一致。
- A2 哈希已订正：[③ 报告](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L15)期望与实测均为 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CBV?`? 实际64字符为 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`，与原件及 tmp 原件 SHA256 相等，未检出其他66字符误串。被冻结快照中保留的旧66字符串只存在于 [05-input-changes.diff](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-changes.diff)，属于原样保留的整改前快照，live报告与整改后快照均无此串。
- numstat 对称：ADR/OB/DEV 各 CN/EN `+1/-0`，INSTALLATION 各 `+3/-0`，台账各 `+26/-0`。双语表格扫描未发现列数破损，`〔〕` 无管道字符影响。
- 编码核验：主文档及新增 `.md` 均 BOM+LF；`03-transcript` 等 txt 与 JSON 无 BOM+LF。`probe-main.raw.txt` 的 CRLF 与源件逐字相同，由既有 raw.txt保真规则处理，源/目标 SHA256 相等；不构成新编码缺陷。
- Node UTF-8 对账检出未知新 CJK 字符数为 0；仓库 G6 门 `TOTAL_FAIL=0`，其中 G6-4 PASS。
- P1 真、P2 假、P3 假保持不变；⑥ 裁定为部分；推翻条件④首命中仍成立，公式 `S-G8-unlockable := P1 ∧ P2 ∧ P3 = false`，维持 S-G8 blocked、不宣称解锁。
- 暂存范围未命中 CONTRACTS、门表、准则、生产代码、门禁、Schema、fixtures、冻结切片报告或 P135 tmp 工作集；HEAD 与基线一致，未执行提交或推送。

## Section D 可证伪性
- 若工作区四份改动行重新出现旧口径、或 DEV_PLAN 对 P142 的状态被改回待裁定，即本轮口径同步结论反转。
- 若 policy-anchor 实测、③ 期望与 live 原文任何一处哈希不一致，A2 结论反转。
- 若新提交流中出现禁止目录、冻结报告或门表改动，或 G3/G4b/G6 门禁失败，PASS 结论反转。
- 若 launch-identity/同身份实证补齐且 P3 七项口径全部可执行通过，P2/P3 可重评；当前仍不改变整体公式 false。

## Section E 未验证部分与推翻条件
- P135 提升腿未重跑，VM/代理、网络探针及真实矩阵均未新增；仅复核既有证据。
- MANIFEST 与 SHA256SUMS 仍待 ⑧a 收口；其缺失不转为本轮新增缺陷。
- r1 probe 复制件更名的 Low 映射由既定 ⑧a 残余与清单收口，本轮不要求改文件。
- 推翻条件①②③未命中，④仍首命中；未发现可维持解锁的新证据。
- 未验证部分不得被用于宣称解锁、门表解锁或 S-G1/S-G8 重判。

INDEPENDENT SCAN: PASS
```

## 7 发现与处置

| 编号 | 来源 | 级别 | 处置 |
|---|---|---|---|
| ⑤-L-1 | ⑤ r1 | Low | probe copy target name differs from the proposal list (`.raw.txt` preservation) → explicit source→target mapping disclosed in report §5.1 / MANIFEST; closed |
| ⑤-I-1 | ⑤ r1 | Info | style note on §1.2 paragraph directly followed by `## 2.` (fixed +3/-0 numstat form, CommonMark semantic correct) → noted in report §4.1; recorded |
| ⑤-I-2 | ⑤ r1 | Info | two ③ report side notes (existing production comment drift, gate table has no standalone S-G8 row) acknowledged → recorded |
| ⑥-r1-Low | ⑥ r1 | Low | probe source→target mapping lacks a single report-pair anchor → disclosed in report §5.1 + MANIFEST archive note mapping (including the existing `-text` rule); closed |
| BLIND-M-1 | blind | Medium | conflicting ⑦ wording across ledger / ADR → ② blindfix unified to the stop-point-1 ruling (M-tier 1+2, not a quota exception, not an OB-37 registration, not a precedent); Sol r1 recheck passed |
| BLIND-M-2 | blind | Medium | DEV_PLAN still said pending ruling → ② blindfix updated to "stop point 1 ruled, in progress"; `[x]` set at ⑧b final; closed |
| BLIND-L-1 | blind | Low | ③ report A2 expected-hash text had extra characters → ② blindfix corrected to the 64-char true value; closed |
| Sol-r1-H-1 | ⑦ Sol r1 | High | conservation criterion was rewritten as "zero-dispatch clause invalidated" → ② fix-sol-r1 restored the P114 text (any mutation right granted in the protected domain ⇒ REFUSED, zero dispatch); Sol r2/r3 closed |
| Sol-r1-H-2 | ⑦ Sol r1 | High | `OB-167` named `SeIncreaseQuotaPrivilege`, exceeding the hard boundary → ② fix-sol-r1 removed the side note in both languages (keeps only `SeAssignPrimaryTokenPrivilege`); Sol r2 closed |
| Sol-r1-M-1 | ⑦ Sol r1 | Medium | condition ④ basis also listed "not passed" → ② fix-sol-r1 narrowed to ② R-1 with the rest under P3; r2 found an input-package residue → ② fix-sol-r2 synced; Sol r3 closed |
| Sol-r1-M-2 | ⑦ Sol r1 | Medium | C2 is an offline `agent-stub.exe` dispatch, not a real host-auth candidate → ② fix-sol-r1 explicitly distinguished them; ③ not passed kept; Sol r2 closed |
| Sol-r1-M-3 | ⑦ Sol r1 | Medium | Step 6b execution order and transcript order wrong → ② fix-sol-r1 calibrated the full ③ order; ⑦ cross added the fourth defect → reconciliation artifact (iv); Sol r3 (N-2) closed |
| Sol-r1-M-4 | ⑦ Sol r1 | Medium | ledger status still said pending user ruling → ② fix-sol-r1 synced to "ruled, in progress"; Sol r2 closed |
| Sol-r1-L-1 | ⑦ Sol r1 | Low | comparison gate "no products at all" was too strong → ② fix-sol-r1 narrowed to "does not claim this round permit, produces no new dispatch artifacts"; Sol r2 closed |
| Sol-r1-L-2 | ⑦ Sol r1 | Low | inception-era `freedom-list.md` F-11 old OB-37 wording → report §5.1 disclosure points to the stop-point-1 ruling and ADR-068 (not a quota exception, not an OB-37 registration, not a precedent); Sol r2 carried → closed |
| Sol-r1-L-3 | ⑦ Sol r1 | Low | `…CBV?` hash paraphrase corruption in Section C of the ⑥ r2 report → report §5.1 errata (correct 64-char value); Sol r2 carried → closed |
| Sol-r1-L-4 | ⑦ Sol r1 | Low | input package miscounted no-test packages as 5 → ② fix-sol-r1 fixed; final report follows the log: 15 packages ok, 4 `[no test files]`; Sol r2 closed |
| Sol-r2-H-1 | ⑦ Sol r2 | High | shared input package §3 still had "zero-dispatch clause invalidated" → ② fix-sol-r2 synced to the P114 text; Sol r3 closed |
| Sol-r2-M-1 | ⑦ Sol r2 | Medium | shared input package condition ④ basis residue → ② fix-sol-r2 synced to ② R-1; Sol r3 closed |
| Sol-r2-L-5 | ⑦ Sol r2 | Low | r1 report workspace-relative links do not resolve from the evidence directory → this report §5 adds 7 evidence anchor links resolvable from `docs/validation/` (`evidence/...` paths); ⑧b closed |
| Neon-N-1 | ⑦ cross Neon | Medium | probe rename disclosure insufficient + reconciliation self-claim mismatched the machine draft → ② fix-neon added rename / CRLF / dedup / residue to reconciliation §4 and corrected the last sentence; Sol r3 closed |
| Neon-N-2 | ⑦ cross Neon | Medium | transcript §0/§9 inverted execution order not recorded as the fourth defect → ② fix-neon added (iv) to reconciliation §3 and calibrated the full ③ order; Sol r3 closed |
| Neon-N-3 | ⑦ cross Neon | Medium | rerun6 un-reverted residue undisclosed → ② fix-neon disclosed truthfully in reconciliation §4 and the ③ report (`zero-difference` only relative to the rerun7 baseline); Sol r3 closed |
| Neon-N-4 | ⑦ cross Neon | Medium | ADR-068 / ledger "directive zero change" wording conflicted with OB-167 → ② fix-neon calibrated to "rule body and version v1.99 unchanged, only the OB-167 row appended under §12.4"; Sol r3 closed |
| Neon-N-5 | ⑦ cross Neon | Low | four citation / wording precision defects in the ③ report → ② fix-neon calibrated (counterexample ① column 2 restored, `:73-75` / `:212`, P133 admission-file note, full execution order); Sol r3 closed |
| Neon-N-6 | ⑦ cross Neon | Low | `OB-167` closure basis listed only the tmp path → ② fix-neon added the archived copy path; Sol r3 closed |
| Neon-N-7 | ⑦ cross Neon | Info | 34→32 dedup note / DEV_PLAN deferred to ⑧b / historical input-package remediation trace → ② fix-neon added the dedup note to reconciliation §4; DEV_PLAN `[x]` at ⑧b finalization; recorded |
| Sol-r3-R3-1 | ⑦ Sol r3 | Low | summary still said "three" and the reconciliation `11453 B` initial-time reading → ② fix-sol-r3 synced "four" and marked the initial time; report §5.1 uses four defects + final bytes; closed |
| Sol-r3-R3-2 | ⑦ Sol r3 | Low | input package "directive zero change" was blanket → ② fix-sol-r3 unified to "rule body and version v1.99 unchanged, only the OB-167 row appended under §12.4"; closed |
| Sol-r3-R3-3 | ⑦ Sol r3 | Low | `dacl` quote lacked the `D:` prefix → ② fix-sol-r3 changed to "the first ACE is that deny ACE, the original starts with the `D:` prefix"; closed |
| GLM-O-1 | GLM batch1 | Info | ③ report cited `runtime_agent.go:2022-2046` with an over-wide line range; logic consistent, not a FAIL → recorded (the anchor is in the ③ report §3; the report pair §3.4 does not cite that line range) |
| GLM-B2-F-1 | GLM batch2 | Medium | report-pair §3.1 P1 line anchor SHA written as 66 hex chars (extra 2A) → ⑧b corrected to the 64-char true value `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`; closed |
| GLM-B2-O-1 | GLM batch2 | Info | §7 GLM-O-1 row parenthetical locator attribution inaccurate → ⑧b rewritten as "the anchor is in the ③ report §3"; closed |
| GLM-B2-O-2 | GLM batch2 | Info | relative links stated in the Sol-r2-L-5 row not fulfilled literally → ⑧b adds 7 resolvable evidence anchor links in §5 and syncs that row wording; closed |
| GLM-B2-O-3 | GLM batch2 | Info | conservation-criterion header paraphrase differs in wording from the P114 §4 text (operational criterion kept verbatim) → recorded |
| GLM-B2-O-4 | GLM batch2 | Info | reconciliation-artifact dacl quote had a D: prefix typo (report pair correct) → ② fix-glm removed the backslash; closed |
| GLM-B3-F-1 | GLM batch3 | Info | shared input package §4.1 ledger anchor off by one line → ② fix-glm corrected to startup section CN :3704 / EN :3691, ruling section CN :3706 / EN :3693; closed |
| GLM-B3-F-2 | GLM batch3 | Info | ledger stop-point-1 ruling line is a faithful abbreviation (transcript and ADR-068 keep the full text) → recorded |
| GLM-B3-F-3 | GLM batch3 | Info | conservation-criterion subject-noun paraphrase differs (operational criterion kept verbatim, ③ and the input package use the same paraphrase) → recorded |

Residual open risks (for later slices): identity/closure always unproven, real host-auth candidate not verified, terminal state not settled, later cleanup of P135 working-set residue (rerun6 revert and tmp/P135 cleanup), ⑥ r2 paraphrase corruption already corrected (correct value in §5.1); GLM batch2 (1 Medium corrected and closed by ⑧b; 4 observations handled/recorded) and GLM batch3 (PASS; 3 Info items handled/recorded) conclusions are in the table above; no gate-unlock claim.

## 8 偏离 / 额度例外 / ⑨ 自检

1. Deviations: R = 0, D = 0; no quota exception; ② upgrade clause not triggered (all 7 ② dispatches were Flash); ⑦ M-tier 1+2 is the stop-point-1 user ruling locked option B + wording correction, not a quota exception, not registered as an OB-37 downgrade, not a precedent.
2. Quota exceptions: none. Quotas: ① 1/2 (1+1 with 1 left) · ② 7 dispatches (6 mandatory + 1 fix-glm; upgrade clause not triggered) · ③ 1 · ⑤ 1/2 (1+1 with 1 left) · ⑥ 2/3 · blind 1 (counted separately +1) · ⑦ Sol 3/3 (M-tier 1+2 exhausted) · ⑦ Neon 1/1 · GLM 3 batches (batch1 PASS, batch2 FINDINGS, batch3 PASS) · ⑧ a/b.
3. ⑨ self-check: ④ actually measured passing — `gofmt` / `go build ./...` / `go vet` (scoped) / `GOOS=linux go vet` (scoped) / default and c6slot `go test` all exit 0 (15 packages ok, 4 `[no test files]`) / contracts 4/4 / `SELFTEST: PASS 849/849`; ⑨ full re-verification and final gate readings measured passing (logs `05-gates/*-final.txt`; three scopes `TOTAL_FAIL=0`, logs `05-gates/gate-final-*.txt`; encoding scan violations=0, log `05-gates/encoding-final.txt`), see §9.
4. Behaviour / evidence integrity statement: formula false; conservation criterion keeps the P114 text (any mutation right granted in the protected domain ⇒ REFUSED, zero dispatch); ⑥ = partial; tmp/P135 unchanged; four transcript defects and rerun6 residue disclosed; probe rename and CRLF preservation; no gate-table / contract / production code / directive body change.
5. Hard boundaries item by item: same as §4.5 (CONTRACTS / gate table / directive rule body and version v1.99 / schemas / fixtures 157 / `tools/gates/**` / `internal/**` / frozen report pairs and evidence packs / tmp/P135 / sessbridge / README etc. / `.github` zero change; only the OB-167 record row appended under §12.4).
6. P79-type security review: not triggered (no change to trust boundaries / secrets / permission definitions; only environment prerequisite and measured privilege scope are registered).
7. Frozen artifacts zero change: P114 / P121 / P124 / P125 / P131 / P140 / P141 report pairs and evidence packs zero diff; v119 and earlier snapshots unchanged; P134 / P136 / P139 rigs and evidence unchanged.
8. Zero-overreach statement: zero directive rule body/version change, zero gate table, zero schemas/fixtures (157), zero `tools/gates/**` criteria body, zero production code, zero commit/push, zero gitee, zero probes, elevated leg not rerun, no automatic ruling.
9. Report-pair self-check: CN/EN line counts and per-line shapes 0 mismatch (programmatic check); ⑥ r1/r2 `sixstage` fences byte-identical to the source files after BOM removal; the `artifacts` fence covers every staged modified/added repo file and its row count matches `git status --porcelain -uall` (measured after ⑧b finalization, covering all staged paths).
10. Final state: ⑧b final (report pair, MANIFEST, SHA256SUMS, 22 receipts, 21 05-gates logs landed and staged; ⑧c cleaned up this slice's tmp directory; stopped at ⑩ awaiting authorization, not committed, not pushed).
11. Review cost and quota: 22 receipts (`06-dispatch-receipts/`), receipts are authoritative; no extra rounds.

## 9 门禁结果

| 项 | 判据 / 内容 | 读数 |
|---|---|---|
| Local validation | `gofmt` / `go build ./...` / `go vet` (scoped) / `GOOS=linux go vet` (scoped) / `go test` default / `go test` c6slot (full implementation-class run) | all green (exit 0; default and c6slot each 15 packages `ok`, 4 `[no test files]`; logs `05-gates/*-final.txt`) |
| gofmt | empty output over repository Go files | exit 0, empty output; `05-gates/gofmt-final.txt` |
| go build | exit 0 | exit 0; `05-gates/build-final.txt` |
| go vet | `go vet ./cmd/... ./internal/... ./tools/... ./examples/...` exit 0 | exit 0; `05-gates/vet-final.txt` |
| linux vet | `GOOS=linux go vet` (same scope) exit 0 (compile-surface coverage) | exit 0; `05-gates/vet-linux-final.txt` |
| go test default build | exit 0, all packages `ok` | exit 0; 15 packages `ok`, 4 `[no test files]` (`internal/adapters 271.158s`, `internal/console 32.582s`); `05-gates/test-default-all-final.txt` |
| go test c6slot | `go test -count=1 -tags c6slot` (same scope, Windows host c6slot build surface) exit 0, all packages `ok` | exit 0; 15 packages `ok`, 4 `[no test files]` (`internal/adapters 277.157s`, `internal/console 33.615s`); `05-gates/test-c6slot-all-final.txt` |
| npm contracts (157) | `node --test tools/contracts/contracts.test.js` (fixtures 157 unchanged) | tests 4 / pass 4 / fail 0 (duration_ms 915.335); `05-gates/contracts-final.txt` |
| gate selftest | starting from `SELFTEST: PASS 849/849` (baseline 849/849) | `SELFTEST: PASS 849/849` (exit 0); `05-gates/selftest-final.txt` |
| Step-0 baseline | three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4) | three scopes `TOTAL_FAIL=0` (index changed=0 / tree changed=0 / ci changed=4); logs `00-step0/gate-baseline-{index,tree,ci}.txt` |
| tree gate | ⑨ final three-scope gate (tree) | `TOTAL_FAIL=0` (G1-a / G2 / G3(a) / G4a / G4b / G5 / G6 / G7-a..G7-g / G8-a / G8-b / G9 PASS; G4b unknown=[]); log `05-gates/gate-final-tree.txt` |
| index gate | ⑨ final three-scope gate (index) | `TOTAL_FAIL=0` (G1-a / G2 / G3(a) / G4a / G4b / G5 / G6 / G7-a..G7-g / G8-a / G8-b / G9 PASS; G4b unknown=[]); log `05-gates/gate-final-index.txt` |
| ci gate | ⑨ final three-scope gate (ci) | `TOTAL_FAIL=0` (ci scope; G4b unknown=[]); log `05-gates/gate-final-ci.txt` |
| Bilingual mirror / numstat / G4b / encoding | report-pair mirror; registration document pairs symmetric numstat; `G4b unknown=[]`; encoding BOM + LF | report-pair mirror 0 mismatch (CN/EN equal line counts, per-line shapes equal); symmetric per pair (`INSTALLATION` `+3/-0`, `DELIVERY_DIRECTIVE` / `ADR_REGISTER` / `DEV_PLAN` each `+1/-0`, ledger `+26/-0`); all three scopes `TOTAL_FAIL=0`; G3(a) PASS; G4a PASS; G4b PASS (`unknown=[]`); G6-4 PASS; G5(d) PASS; G9 PASS; final encoding scan violations=0 (`05-gates/encoding-final.txt`) |

- Note: the ⑨ final readings in this table follow `05-gates/*-final.txt` / `gate-final-*.txt` / `encoding-final.txt`; `*-04.txt` are the ④-time readings kept for comparison.

## 10 ⑧c 收尾

- ⑧c cleanup executed: removed the entire `tmp/P142-S2-SG8-REVALIDATION-3/` directory; kept `tmp/P135-S2-REAL-DISPATCH-PILOT/` (read-only working set) and `tmp/gates-cache/`; after cleanup, a second read-back confirmed tmp top level holds only `.gitkeep`, `gates-cache/`, `P135-S2-REAL-DISPATCH-PILOT/` and rechecked that staged matches worktree (`git diff --name-only` empty).

## 11 计量

- probes 0; R = 0, D = 0; environment (Windows host, no VM, no proxy, elevated leg not rerun).
- Review quota summary: ① 1/2 · ② 7 dispatches (6 mandatory + 1 fix-glm) · ③ 1 · ⑤ 1/2 · ⑥ 2/3 · blind 1 (counted separately +1) · ⑦ Sol 3/3 (1+2 exhausted) · ⑦ Neon 1/1 · GLM 3 batches (batch1 PASS, batch2 FINDINGS, batch3 PASS) · ⑧ a/b.
- Dispatch receipts: 22 items (OB-161 six fields, exact `startedAt`).
- Commit authorization: stopped at ⑩ reporting the same-turn "N commit + N push" authorization (main commit + §11.2 backfill (if any) + ledger note (if needed), origin SSH only, never gitee); no commit or push executed in this slice.

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| Commit / push | User-authorized in the same turn: 2 commit + 2 push (main commit + §11.2 backfill); main-commit push: `b660943..fbf28cd main -> main`, origin only (SSH), never gitee |
| Commit hash | `fbf28cd` (`fbf28cd4e8d03a05c2a4b93eea0e2641e5186781`; message `docs: revalidate S-G8 formula and register SeAssignPrimaryTokenPrivilege prerequisite (P142)`, 120 staged entries); §11.2 backfill commit: `docs: P142 closeout backfill CI evidence (§11.2)` (docs-only; hash and backfill CI run see the ⑩ final receipt) |
| CI run id | `52002867692` (head `fbf28cd`, https://github.com/larsonzh/prfrail/actions/runs/52002867692) |
| CI conclusion | **success**: Go ubuntu-latest / Go windows-latest both legs success (Candidate build / Candidate probe / Bootstrap and release evidence three legs skipped as expected); both legs `GATE REPORT scope=ci changed=120`, `TOTAL_FAIL=0`; both legs `SELFTEST: PASS 849/849`; package-level `ok` evidence: ubuntu `internal/adapters 15.598s` / `internal/console 7.428s`, windows `internal/adapters 107.099s` / `internal/console 56.959s` (15 packages `ok` per leg); ubuntu **Race leg** success (6 packages `ok`: adapters 107.033s / chain 2.459s / console 28.594s / gates 4.296s / guard 4.801s / tickets 5.759s), ubuntu **Contract fixtures leg** success (npm test); windows Race and Contract fixtures legs skipped as expected |
| §11.2 backfill | docs-only backfill commit (message `docs: P142 closeout backfill CI evidence (§11.2)`), origin only; backfill commit CI serves as observation record only, no further commit added |
| §11.2 write-back check | Report pair: written back (§12 table fully filled); ledger P142 section: note appended (main commit hash + CI run + both-leg readings + ⑩ receipt line-count errata registration); DEV_PLAN: not applicable; ADR: not applicable |

## 13 派单记录（五列）

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① revalidation proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | proposal complete (`DESIGN: DONE`; formula false + two option drafts + ⑦ lock recheck) | `06-dispatch-receipts/01-design.json` |
| ② post-stop-point-1 registration | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | option B §1.2 + OB-167 + ADR-068 + ledger + 34 evidence items; symmetric numstat per pair | `06-dispatch-receipts/02-stop1-docs.json` |
| ② blindfix | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | blind Medium 2 + Low 1 remediation | `06-dispatch-receipts/02-blindfix.json` |
| ② fix-sol-r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r1 H-1/H-2/M-1..M-4/L-1/L-4 etc. remediation | `06-dispatch-receipts/02-fix-sol-r1.json` |
| ② fix-sol-r2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | shared input package §3 two lines synced (H-1/M-1 residues closed) | `06-dispatch-receipts/02-fix-sol-r2.json` |
| ② fix-neon | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Neon N-1..N-7 remediation | `06-dispatch-receipts/02-fix-neon.json` |
| ② fix-sol-r3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r3 R3-1..R3-3 remediation closure | `06-dispatch-receipts/02-fix-sol-r3.json` |
| ③ fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS` (three anchors + ⑥ unified position = partial) | `06-dispatch-receipts/03-fact-check.json` |
| ⑤ r1 pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` (Medium+ 0; Low 1 + Info 2) | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ r1 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (Low 1) | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` (0 findings) | `06-dispatch-receipts/06-independent-scan-r2.json` |
| blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: PASS WITH FIXES` (Medium 2 + Low 1) | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ main r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: FINDINGS` (High 2 / Medium 4 / Low 4) | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ main r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: FINDINGS` (H-1/M-1 input-package residues + L-5) | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ main r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: PASS WITH FIXES` (3 Low left; M-tier 1+2 exhausted) | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ cross Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (Medium 4 / Low 2 / Info 1) | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS` (27 checks; observation O-1) | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: FINDINGS` (B2-F-1 Medium; observations B2-O-1..B2-O-4) | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS` (14 checks all PASS; F-1..F-3 Info) | `06-dispatch-receipts/06-glm-batch3.json` |
| ② fix-glm | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | GLM batch2/batch3 Info minor fixes (reconciliation artifact / ③ report dacl quote + input-package ledger anchor) | `06-dispatch-receipts/02-fix-glm.json` |
| ⑧a report draft | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a report-pair draft + MANIFEST/SHA256SUMS + receipt/log archive (index / tree `TOTAL_FAIL=0`) | `06-dispatch-receipts/08-docs-a.json` |
| ⑧b report final | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧b final (final readings, GLM findings tabled, completion-state sync; ⑧c cleanup record) | `06-dispatch-receipts/08-docs-b.json` |

> The ⑩ receipt mechanically reads the transcript and attaches the raw stdout (dispatch table 22 entries and 22 receipts match one to one); this slice stops at ⑩ reporting the authorization request (same-turn N commit + N push authorization: main commit + §11.2 backfill (if any) + ledger note (if needed), origin SSH only, never gitee).

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/INSTALLATION.md	repo
docs/INSTALLATION_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-briefing.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/baseline-summary.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/02-transcript-20261224.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/03-transcript-20261226.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-apply-result.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-baseline.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-revert-diff.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-revert-result.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/final-error.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/availability.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/capability.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/chain.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/enforcement.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/probe-permit6.marker	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/request.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/probe-main.raw.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/authorization-ledger.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/completion.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/cost-ledger.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/launch-intent.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/lease.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/managed-process.identity.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/ownership.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/policy-anchor.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/policy-body.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/prebuild-set.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/request.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/events.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/logs/stderr.log	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/logs/stdout.log	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/stub-child.pid	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/stub.pid	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/usage.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/state-events.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/terminal-intent.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-changes.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-docs.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-package.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes-r2.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes-r3.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/build-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/build-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/contracts-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/contracts-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/encoding-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-index-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gofmt-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/selftest-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/selftest-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-c6slot-all-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-c6slot-all-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-default-all-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-linux-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-blindfix.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-glm.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-neon.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-sol-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-sol-r2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-sol-r3.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-stop1-docs.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/03-fact-check.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch2.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch3.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/MANIFEST.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/SHA256SUMS.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/freedom-list.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/input-list.md	repo
docs/validation/p142-s2-sg8-revalidation-3.md	repo
docs/validation/p142-s2-sg8-revalidation-3_EN.md	repo
```

> This is the ⑧b final; the artifacts block is machine-generated from the final stage set (including the ⑧b new receipt and final log paths); no commit or push executed in this round.
