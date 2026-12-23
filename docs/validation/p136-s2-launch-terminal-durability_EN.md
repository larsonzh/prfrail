# P136 Report: S2-LAUNCH-TERMINAL-DURABILITY (launch/terminal record-class durability evidence production and resolver wiring · implementation/validation-type · mechanism D = honest unresolved · stopped at ⑩ requesting commit authorization)

- Slice: `S2-LAUNCH-TERMINAL-DURABILITY` (P136; source = v115 snapshot §4/§6 "next = pending user naming of a new direction" + P135 elevated-leg empirical `RecordLaunchReceipt` blocker + user naming on 2026-12-22) · tier `[SLICE]` · implementation/validation-type · scale M-L · high risk (machine state / crash injection / production resolver deep-water round)
- Date: 2026-12-23 · coordinator = `DeepSeek V4.1 Flash (deepseek)` Max single tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `a91e256` · directive v1.99 (not bumped) · SELFTEST 849/849 · step 0 three scopes `TOTAL_FAIL=0` (tree changed=0 / index changed=0 / ci changed=3) · kickoff R = 0, D = 0
- Role chain: ①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` (one-off upgrade to `DeepSeek V4 Pro (deepseek)` from the remediation rounds) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 3/3 · blind review `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 3 times (authorized 1, exceeded 2) · ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` 4 reads (1+2 → quota exception 1) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM batch assistant 0 times (not dispatched, registered truthfully) · probes 0
- Environment: Windows host, no Ubuntu VM, no network proxy, probes 0; the P135 elevated leg is not executed here
- Boundary: zero gate-table change, zero CONTRACTS change, zero directive rule-text and version change (v1.99 untouched), zero schemas / fixtures (157) change, zero `tools/gates/**` criterion-body change, zero parser change; no unlock claim for S-G1 / S-G8; no commit / push executed (stopped at ⑩ requesting authorization, origin SSH only, never gitee)

> Global caliber note: every conclusion in this report is a factual record or a transcription of a user ruling; line anchors are positioning hints only, the on-disk text governs; uncovered items are attributed fail-closed and never pass by pretense; L/T publication durability stays unproven (mechanism D), the P135 elevated leg stays blocked, this report does not record a pass and does not claim an S-G1 / S-G8 unlock.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | implementation/validation-type (`[SLICE]`); M-L high risk; zero gate-table / contract / directive rule-text change; zero production resolver change; mechanism ruling = D (honest unresolved) |
| Stop point 1 | real user ruling of 2026-12-22: a = **D (honest unresolved)** (A rejected: CONTRACTS "Windows upgrade path" prerequisite (i) protocol-first revision is a hard precondition, the C6 seam-scope sentence admits only the R/C slots, Appendix C only holds the C6 slot table, the B3b C1 baseline arm is never proven); b / c adopted; d confirmed; e rounds re-ruled (⑦ Sol Max deep tier 1+2 + Neon cross optional) |
| Technical conclusion | full 50-round observation (2 classes × 5 stages × N=5): `verdict=unresolved`, `counterexamples=0`, `visibilityAnomalies=0`, `invalidRounds=0`, `gateOk=False` (A7 discriminating gate not established) |
| Resolver | zero change: `publicationDurabilityProductionEvidence` gains no L/T entry; c6slot build still carries only 1 `request-completion` entry; default build always unproven; L/T always unproven |
| P135 elevated leg | stays blocked (`RecordLaunchReceipt` not released), not executed here, no PASS written, no unlock claim |
| ⑦ final state | r1 FINDINGS (5 High + 5 Medium + 1 Low) → full remediation + 50-round rerun → r2 FINDINGS → r3 FINDINGS → user ruling for a narrowed r3 remediation → r4 conclusion `FINAL REVIEW: FINDINGS` (1 residual = the number-20 dispatch receipt not listed, a mechanical manifest gap, closed mechanically by the ⑧a post-archive manifest rebuild; no code / evidence-caliber residual); no further rounds after r4 |
| Deviation register | blind review authorized 1, actually 3 (exceeded, not retro-authorized); ⑦ 4th read quota exception; one-off ② remediation role upgrade to V4 Pro; ② r3 subagent connection timeout then coordinator took over the rerun (process deviation, not a precedent); all in ADR-063; ⑥ 3/3 exhausted |
| R / D | D = 0; final R to be settled before ⑩ per §9.2 (⑦ r3 stop-report ruling caliber); R = 3 confirmed at the r1 stop-report ruling; probes 0 |
| Unproven items | L/T publication durability always unproven (mechanism D); A7 discriminating gate not established; launch-identity / terminal-closure record classes UNCOVERED; cross-platform / power-loss / long-term durability outside premise P |
| Hard boundary | mechanism D does not unlock any gate; no S-G1 / S-G8 unlock claim |
| Close-out | main commit `e393c825` committed and pushed to origin (SSH); §12 backfill attached (CI run `51412993306`, both legs success) |

## 2 Stop-point-1 ruling (D) and its basis

| Path | Ruling | Basis |
|---|---|---|
| A (add `{windows,"",L}` / `{windows,"",T}` entries + ③ turns proven) | **rejected** | CONTRACTS "Windows upgrade path" prerequisite (i) protocol-first revision + independent review is a hard precondition; the C6 seam-scope sentence admits only the R/C slots and explicitly forbids migrating other records into the slot container; Appendix C only holds the C6 slot table (prerequisite (ii) literally unmet); B3b froze C1 (`os.Link` + Windows parent-directory step is a no-op) as never proven. Landing A inside this slice = code / evidence first, protocol later, outside the slice boundary |
| D (honest unresolved) | **adopted** | under the contract semantics the plain link path is not a persistence mechanism (the contract admits only slot flush / fsync class mechanisms), mechanism evidence is missing ⇒ unresolved; record-linked visibility is an observation-fact note only, never a durability grade |

- ① retained: produce the L/T two matrices under the A7 five conditions (option ii = 50 rounds: per-class first record receipt / intent × 5 stages × 5 rounds), identity / closure explicitly UNCOVERED, `verdict = unresolved`.
- ② entry addition withdrawn: zero parser change (`publicationDurabilityProductionEvidence` gains no L/T entry); the B7 pinning test stays or only gains L/T always-unproven negative assertions, reverse extrapolation conserved.
- ③ restated: machine verification = c6slot build `PublicationDurabilityFor(windows,"",Launch)==unproven` and `Terminal==unproven` + default build same caliber + no cross-class cross-platform extrapolation.
- ④ withdrawn: the P135 elevated leg stays blocked (`RecordLaunchReceipt` not released), not executed here, no PASS written, no unlock claim.
- Follow-up registration (not started): the protocol-revision candidate slice enters the ledger queue (suggested next number P137, identifier `S2-LT-DURABILITY-CONTRACT-AMENDMENT`).

## 3 Mechanism matrix design and readings (2 classes × 5 stages × N=5)

| Dimension | Value |
|---|---|
| Record classes | 2: `launch-intent` (L), `terminal-intent` (T) |
| Stages | 5: `temp-written`, `temp-synced`, `temp-closed`, `record-linked`, `parent-synced` |
| Rounds per cell | N = 5 (`-Rounds` must be exactly 5, `p136MaxRounds = 5` pinned) |
| Cells / rounds total | 10 cells × 5 rounds = 50 rounds (`rounds=50`, `cells=10`, `roundsPerCell=5`) |
| Premise P | Windows host, local NTFS volume, `windows && c6slot` build with C6 prebuilt slots active, plain no-replace link path (Windows parent-directory durability step is a no-op), injection = process kill (page cache retained, not power loss), single host |
| Payload sizes (measured per class) | request R = 1091 B; launch-intent L = 629 B; terminal-intent T = 2300 B |
| Explicit UNCOVERED | `launch-identity` and `terminal-closure` record classes not run; excludes power loss, physical hardware / firmware, other platforms, other filesystems, SMB / shared volumes, elevated runs, long-term guarantees |

| A7 five conditions | Reading |
|---|---|
| Allowed set recomputable per round | `allowedSetOk=True` (allowed set = `temp-written` / `temp-synced` / `temp-closed` absent; `record-linked` / `parent-synced` present-complete) |
| Decision-cell mechanism evidence | `decisionCellsMechanismOk=False` (`mechanismReason = plain-link-not-contract-recognized-persistence-mechanism`) |
| Discriminating gate | `ok=false` / `established=false`; visibility observation = negative control (`temp-written`) lost 10/10, positive control (`record-linked`) survived 10/10, which can only tell linked from not-yet-linked, never durable from visible |
| Global invariants | `corruption=0`, `partialReadable=0`; `prebuildReopenOk` / `requestSlotUnchanged` / `prebuildSetUnchanged` / `stateInspectConsistent` hold throughout; `reopenLaunchDurability=unproven`, `reopenTerminalDurability=unproven` |
| Full journal chain | `journalChainOk=True` (50 rows all `result=ok`) |

- Ruling caliber: under the contract semantics the plain link path is not a persistence mechanism (the contract admits only slot flush / fsync class mechanisms), mechanism evidence is missing ⇒ `unresolved`; record-linked visibility is an observation-fact note only, not a grade.
- Matrix facts (07-evidence re-check): `verdict=unresolved`, `counterexamples=0`, `visibilityAnomalies=0`, `invalidRounds=0`, `rounds=50`; every round `roundVerdict=ok`, `mechanismEvidence=false`.

## 4 Machine verification and negative-test inventory (including the four r4 items)

| Item | r4 verdict | Basis (file:line) |
|---|---|---|
| H1 pre-publication 1:1 non-empty correspondence | PASS | `tools/p136-rig/New-P136Evidence.ps1:465-523` (directory, non-empty record, `roundId` vs directory, missing / empty marker, round binding, empty `verdict.json` and empty `verdict` field all rejected); `tools/p136-rig/Test-P136Rig.ps1:1285-1300` (two negatives) |
| H3 Go aggregator filters failed rounds by `roundVerdict` | PASS | `internal/adapters/agent_runner_native_p136_windows_test.go:1751-1766` (failed rounds never enter counterexamples or visibility classification), `:2127-2155` (`verdict.json` written only after all assertions), `:2197-2224` (failed round carrying mechanism evidence negative) |
| M1 PID binding + marker / exit record comparison | PASS | `tools/p136-rig/Get-P136Verdict.ps1:1489-1495` (marker PID equals round-record PID and is positive), `:2163-2178` (`marker -> round -> cut` binding chain, digest and exit confirmation checked); `Test-P136Rig.ps1:1120-1127` (negative that changes only the exit-record PID) |
| Low `claimScope` derived from the round parameter | PASS | `agent_runner_native_p136_windows_test.go:200-202` (`%d/%d` and twice the round count derived, no hardcoded 5/5 or 10/10), `:88` / `:186-187` (cap pinned); `tools/p136-rig/Invoke-P136Matrix.ps1:94-95` (`-Rounds` must be exactly 5) |
| ③ r4 full run and P133 disposition | PASS | `04-local/go-test-c6slot-adapters-fullcheck-r4.txt` (exit 0, package-level `ok ... 251.291s`); P133 timeout not reproduced, DR-6 not triggered (`03-verify/03-verify-r4.md`) |
| Evidence pack consistency | closed by ⑧a | at ⑦ r4 the number-20 dispatch receipt was unlisted; ⑧a rebuilt the lists after archiving via `normalize.mjs` → `build-manifest.mjs`, entry count equals the on-disk payload set (G8-b self-consistent, see §9) |

| Negative test / self-check | Item | Reading |
|---|---|---|
| `negative-archive-missing-round-record-rejected` | H1 | PASS (both shells) |
| `negative-archive-empty-verdict-rejected` | H1 | PASS (both shells) |
| `negative-cut-child-pid-unbound-rejected` | M1 | PASS (both shells, exact reason `childPid is not bound to the round marker and exit evidence`) |
| `negative-matrix-rounds-above-premise-rejected` | Low | PASS (both shells) |
| Earlier-round negatives (semantic-miss negative fixture, out-of-set classification, stdout field mismatch, inventory over-read, descendant reparse, ...) | r1–r3 remediation items | PASS (covered by the full self-test) |
| Both-shell self-test | self-test reading | `checks=46 failures=0` / `P136-RIG-SELFTEST: PASS` |
| Both-shell verifier | archived recomputation | `GET-P136-VERDICT: PASS` (`rounds=50`, `counterexamples=0`, `visibilityAnomalies=0`, `gateOk=False`, `verdict=unresolved`) |

## 5 Parser zero-change evidence

- `publicationDurabilityProductionEvidence` gains no L/T entry; `agent_runner_replay_store_c6_evidence.go` is absent from the diff, the c6slot build still carries only 1 `{windows,"",request-completion}` entry (⑤ pre-review grep check).
- B7 pinning tests: `TestP134PublicationDurabilityWiringC6Slot` (c6slot build) PASS, `TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows` (default build) PASS (`04-local/b7-c6slot-named.txt` / `04-local/b7-default-named.txt`).
- Reverse extrapolation conserved: the default build evidence set is empty and always unproven; L/T always unproven; no cross-class, cross-platform extrapolation; P136 adds L/T always-unproven negatives in the standalone file `agent_runner_publication_durability_p136_windows_test.go` (resolver level + store seam level + linux / other-premise reverse extrapolation), consistent with B7 and without conflict.
- Zero production `.go` change: the diff holds no production code, only 2 new `*_p136_windows_test.go` files and the `tools/p136-rig/` evidence apparatus scripts.

## 6 P135 elevated-leg blocker and the P137 candidate

- The P135 elevated leg stays blocked (stop-point-1 ruling ④ withdrawn): `RecordLaunchReceipt` is not released; this slice does not execute it, writes no PASS, claims no S-G1 / S-G8 unlock; the pilot conclusion stays pending the user leg.
- P137 candidate `S2-LT-DURABILITY-CONTRACT-AMENDMENT` (not started, occupies no slice number): L/T publication durability protocol-first revision + independent review + landing of the CONTRACTS "C6 decision path" seam-scope sentence "stop and escalate to the user"; a wiring slice is opened only after the revision closes; depends on P136 closure + user naming.

## 7 ③ / ④ full readings

| Item | Reading | Evidence |
|---|---|---|
| c6slot full package (fresh foreground r4 run) | `go test -tags c6slot -count=1 ./internal/adapters/` → `ok .../internal/adapters 251.291s` (exit 0) | `04-local/go-test-c6slot-adapters-fullcheck-r4.txt` |
| P133 disposition | timeout not reproduced, full single pass, DR-6 not triggered | `03-verify/03-verify-r4.md` |
| P136 named (`p136native,c6slot`) | `PASS=8 FAIL=0` (`ok ... 7.280s`) | `04-local/go-test-p136native-adapters-r4.txt` |
| Default full run | `go test -count=1 ./...` → exit 0 | `04-local/go-test-default-all-r4.txt` |
| gofmt | reports only `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go` (gitignored temp directory, not this slice) | `04-local/gofmt.txt` |
| `go vet` / linux vet | both exit 0 | `04-local/go-vet.txt` / `04-local/go-vet-linux.txt` |
| Both-shell self-test | `checks=46 failures=0`; scratch cleanup `existsAfter=False` | `04-local/selftest-ps5-r4.txt` / `04-local/selftest-pwsh7-r4.txt` |
| Both-shell verifier | `GET-P136-VERDICT: PASS`; `rounds=50 cells=10 roundsPerCell=5 allowedSetOk=True decisionCellsMechanismOk=False gateOk=False visibilityAnomalies=0 invalidRounds=0 counterexamples=0 verdict=unresolved` | `04-local/verifier-evidence-ps5-r4.txt` / `04-local/verifier-evidence-pwsh7-r4.txt` |
| ③ contract check r1 | `TEST: PASS WITH FINDINGS` (stop-point-1 D conformance, parser zero change, L/T always unproven, matrix unresolved, red lines untouched) | `06-dispatch-receipts/03-verify-r1.json` |
| ⑨ close-out readings (⑧b measured) | three scopes tree / index / ci `TOTAL_FAIL=0`; `SELFTEST: PASS 849/849`; gofmt empty output; `go build ./...` / c6slot build / `go vet ./...` / c6slot vet / linux vet all exit 0; default full `go test -count=1 ./...` 15 packages all `ok` (`internal/adapters 278.678s`) exit 0; contracts npm `# tests 4` / `# pass 4` / `# fail 0` | `05-gates/final/`; ⑧b rerun logs `tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/gatecheck/`; §12 backfill slot |

## 8 Review chain and quota / deviation register

| Step | Carrier / model | Rounds | Conclusion |
|---|---|---|---|
| ⑤ pre-review | `deep-reasoner` · V4 Pro | r1 + 1 remediation re-check | `PRE-REVIEW: PASS` (r1 no Medium+ finding, only 4 Low record items) |
| ⑥ independent scan | `independent-reviewer` · MAI Code 2 Flash | 3/3 (quota exhausted) | r1 PASS; r2 / r3 FINDINGS (remediated) |
| Blind review | `independent-reviewer` · Codex regular tier | 3 times (authorized 1, exceeded 2) | r1 `PASS WITH FIXES` → r2 FINDINGS → r3 `PASS` |
| ⑦ final review | `independent-reviewer` · Sol Max deep tier | 4 reads (r1–r4) | r1 FINDINGS (5 High + 5 Medium + 1 Low) → r2 FINDINGS → r3 FINDINGS → r4 `FINDINGS (1)` |
| ② remediation | `prfrail-implementer` | r1 Flash → r2 / r3 / r4 V4 Pro | full remediation + 50-round rerun + r4 narrow changes (H1 / H3 / M1 / Low) |
| ③ verification | `prfrail-tester` · Flash | r1 contract check + r2 / r3 / r4 | r1 PASS WITH FINDINGS → r2 FINDINGS (F-1..F-5) → r3 `TEST: DONE` → r4 `VERIFY: PASS` |
| GLM batch assistant | `deep-reasoner` · GLM-5.3-Flash | 0 times | not dispatched (registered truthfully) |

| ID | Deviation | Registration |
|---|---|---|
| E-1 | Blind-review quota exceeded | authorized 1, actually 3 (r2 / r3 are re-reviews with substantive remediation content) ⇒ not retro-authorized as an in-place rerun, not re-labelled as a Sol re-review; ADR-063 ④ registered truthfully, not a precedent |
| E-2 | ⑦ 4th-read quota exception | after the stop-point-1 quota 1+2 was exhausted, the user ruling of 2026-12-23 authorized a 4th read (narrow check of H1 / H3 / M1 / Low + ③ full green + P133 disposition); registered in ADR-063 ⑤ with the §1.7.4 five elements, not a precedent |
| E-3 | One-off ② remediation role upgrade | from the r1 stop-report ruling onward the ② remediation rounds run on a one-off `DeepSeek V4 Pro (deepseek)` upgrade from Flash (advance exception, per ADR-061, not a precedent); ADR-063 ③ |
| E-4 | Coordinator takeover rerun | after the ② r3 subagent connection timeout the coordinator took over the rerun = process deviation, registered truthfully, not a precedent (not counted as D); ADR-063 ⑥ |
| E-5 | ⑥ quota exhausted | 3/3 exhausted (r1 PASS, r2 / r3 FINDINGS), no further rounds |
| E-6 | ⑦ r4 residual | r4 concluded with 1 residual = the number-20 dispatch receipt unlisted (mechanical manifest gap); per the r3 stop-report ruling "no further rounds after r4" it closes by registration and is closed by the ⑧a manifest rebuild; no code or evidence-caliber residual |

### ⑥ independent scan r1 verbatim transcript

```sixstage
## Section A

INDEPENDENT SCAN: PASS

## Section B

无

## Section C

- 读取 `02-stop1/02-stop1-ruling.md`：裁定明确为 `D（honest unresolved）`，要求解析器零改动、50 轮、L/T 恒 unproven。
- 读取 `internal/adapters/agent_runner_replay_store_c6_evidence.go:44`：仍仅注册 R/C 一条证据；读取 `agent_runner_replay_store.go:92-120` 确认解析器纯按 `(平台×前提×记录类)` 匹配，未增加 L/T。
- 读取 `internal/adapters/agent_runner_publication_durability_p136_windows_test.go:7-47`：同时钉住 Windows/c6slot 与默认窗口口径，验证 L/T 为 unproven，并验证 R/C proven seam 不外推。
- 读取 `internal/adapters/agent_runner_native_p136_windows_test.go:1682-1857` 与 `premise.json`：覆盖 10 cells、每类 5 阶段 ×5 轮，共 50 轮；launch-identity/terminal-closure 明确 UNCOVERED。
- 读取 `matrix/verdict.json`：`verdict=unresolved`、`decisionCellsMechanismOk=false`、negative 10/10 lost、positive 10/10 survived、counterexamples=0、journalChainOk=true。
- 读取 `tools/p136-rig/Get-P136Verdict.ps1:1685-1711`：独立复算器把机制证据缺失封顶为 unresolved，并拒绝 mechanismEvidence=true、允集越界、corruption、journal/矩阵交叉不一致。
- 读取 `tools/p136-rig/Invoke-P136Matrix.ps1:79-115` 与 `New-P136Evidence.ps1`：矩阵拒绝仓库根、rig、非空输出及 reparse；归档拒绝覆盖、源/目标重叠和替换。
- 读取 ④ 本地读数目录：gofmt/build/vet/c6slot/linux vet/P136 native/default/c6slot 测试及 contracts npm 均显示 exit=0 或 pass；读取 `docs/CONTRACTS.md:243-263` 确认接缝仍只覆盖 R/C，未发现生产协议迁入 L/T 的痕迹。

## Section D

- 若删 `mechanismEvidence=false` 守卫：Go 聚合可改出 proven，原生矩阵末尾断言及复算器都会红。
- 若向解析器生产证据集新增任一 L/T 条目：P134 R/C 单条钉住、P136 L/T always-unproven 测试都会红。
- 若删 L/T 恒 unproven store/accessor 断言：P136 publication test 会红。
- 若删 50 轮覆盖约束：native aggregate 的 `completeCoverage` 与复算器的 10×N/round 计数都会红。
- 若删允许集、corruption、partial-readable、prebuild 重开或 journal invariants：对应 round 断言及复算器都会红。
- 若删 discrimination gate：negative/positive 总数和覆盖约束失效，native/recomputer 都会红。
- 若删非空/仓库根/rig/reparse/档案 no-replace 护栏：P136 rig 自检的负面 fixture 会红。
- 未覆盖的不变量：P134/P136 之外的字节级 diff、P134 freeze 件哈希守恒、P135 提升腿未被本片触碰，以及实际 `Test-P136Rig.ps1` 的独立运行回执。

## Section E

无法验证：我未执行命令，也无法亲自核验工作区 diff、P134 freeze 件实际哈希、P135 提升腿状态或 P136 rig 的实时自检结果；当前结论仅基于读取的裁定、实现、证据原文、复算脚本和本地读数。

若解析器证据集出现 L/T 条目、任一结果不再 unresolved、任一真实轮机制证据变为 true、50 轮覆盖断裂、允许集或 journal 出现反例，或字节级 diff 触碰 CONTRACTS/准则/schemas/fixtures/gates/p134-rig/门表，即可推翻 PASS。

INDEPENDENT SCAN: PASS
```

### Dispatch table

| Step | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① proposal r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | proposal landed | `06-dispatch-receipts/01-proposal-r1.json` |
| ② implementation r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | implementation landed | `06-dispatch-receipts/02-implement-r1.json` |
| ③ contract fact check r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | `06-dispatch-receipts/03-verify-r1.json` |
| ⑤ pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ independent scan r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | `06-dispatch-receipts/06-scan-r1.json` |
| Blind review r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: PASS WITH FIXES` | `06-dispatch-receipts/07-blind-review-r1.json` |
| Blind review r2 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: FINDINGS` | `06-dispatch-receipts/07-blind-review-r2.json` |
| Blind review r3 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: PASS` | `06-dispatch-receipts/07-blind-review-r3.json` |
| ⑦ final review r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS` | `06-dispatch-receipts/08-final-review-r1.json` |
| ② remediation r1 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | eleven-item remediation + 50-round rerun | `06-dispatch-receipts/09-remediation-r1.json` |
| ③ re-verify r2 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: FINDINGS` | `06-dispatch-receipts/10-verify-r2.json` |
| ② remediation r2 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | F-1..F-5 remediation + rerun | `06-dispatch-receipts/11-remediation-r2.json` |
| ③ re-verify r3 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | `06-dispatch-receipts/12-verify-r3.json` |
| ⑤ pre-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 1 narrowed remediation closure read | `06-dispatch-receipts/13-pre-review-r2.json` |
| ⑥ independent scan r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | FINDINGS | `06-dispatch-receipts/14-scan-r2.json` |
| ⑥ independent scan r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | FINDINGS | `06-dispatch-receipts/15-scan-r3.json` |
| ⑦ re-review r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: FINDINGS` | `06-dispatch-receipts/16-final-review-r2.json` |
| ⑦ re-review r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: FINDINGS` | `06-dispatch-receipts/17-final-review-r3.json` |
| ② remediation r4 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | H1 / H3 / M1 / Low narrow changes | `06-dispatch-receipts/18-remediation-r4.json` |
| ③ re-verify r4 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS` | `06-dispatch-receipts/19-verify-r4.json` |
| ⑦ final review r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS` | `06-dispatch-receipts/20-final-review-r4.json` |
| ⑧a documentation r1 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | report pair + ledger + manifest + gate | `06-dispatch-receipts/21-docs-a-r1.json` |
| ⑧b documentation r1 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑨ readings backfill + fence completion + manifest rebuild | `06-dispatch-receipts/22-docs-b-r1.json` |

## 9 Evidence pack index

| Directory / file | Content |
|---|---|
| `00-step0/` | step 0 three-scope gate readings + SELFTEST baseline + baseline summary |
| `01-plan/` | ① implementation proposal (with the five stop-point-1 candidates) |
| `02-stop1/` | stop-point-1 candidates + three user ruling transcripts (stop point 1 / r1 stop report / r3 stop report) |
| `03-verify/` | ③ r2 / r3 / r4 re-verification reports |
| `04-local/` | local validation / self-test / verifier / remediation records (including the r4 full readings) |
| `04-reviews/` | ⑤ / ⑥ / blind / ⑦ review documents and addendum |
| `06-dispatch-receipts/` | OB-161 six-field dispatch receipts (22 in total) |
| `07-evidence/` | L/T matrix raw evidence: `premise.json`, `matrix/verdict.json`, `rounds/r001..r050`, `verifier/` |
| Root level | `00-briefing.md` (verbatim kickoff message), `freedom-list.md`, `input-list.md` |
| `MANIFEST.md` | archive-entry list (rebuilt by ⑧a, entry count equals the on-disk payload set) |
| `SHA256SUMS.txt` | per-file sha256 checksum list (same set as `MANIFEST.md`) |

- Manifest rebuild chain (⑧a measured): `node tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/normalize.mjs` (skips `07-evidence`) → `node tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/build-manifest.mjs` → `node tools/gates/gate.js --all --scope=tree --skip-base` (`TOTAL_FAIL=0`).
- The unlisted number-20 dispatch receipt (⑦ r4 sole residual) is now included in the list and hash chain by this rebuild; G8-b self-consistent.

## 10 Residual and unproven items

| ID | Item | Registration |
|---|---|---|
| U-1 | L/T publication durability mechanism evidence missing (mechanism D) | L/T always unproven; conclusions hold only under premise P, no cross-platform / long-term durability claim |
| U-2 | A7 discriminating gate not established | the visibility contrast (negative control lost 10/10, positive control survived 10/10) is recorded as observation only, never a durability grade |
| U-3 | `launch-identity` / `terminal-closure` record classes | explicitly UNCOVERED, not run |
| U-4 | P135 elevated leg | stays blocked (`RecordLaunchReceipt` not released), not executed here |
| R-10-1 | ⑦ r4 residual (number-20 dispatch receipt unlisted) | closed mechanically by the ⑧a manifest rebuild; no code / evidence-caliber residual |
| R-10-2 | P137 candidate | `S2-LT-DURABILITY-CONTRACT-AMENDMENT` not started, depends on P136 closure + user naming |
| R-10-3 | Deviation register | see §8 (E-1..E-6); all registered in ADR-063 or in this report |
| R-10-4 | Final R | to be settled before ⑩ per §9.2; D = 0, probes 0 |

## 11 Boundary zero-touch declaration

| Boundary | State |
|---|---|
| Directive rule text and version (v1.99) | zero change |
| CONTRACTS | zero change |
| Gate table `docs/validation/s1-exit{,_EN}.md` | zero change |
| schemas / fixtures (157) | zero change |
| `tools/gates/**` criterion body | zero change |
| Resolver / production Go code | zero change |
| P124–P135 report pairs and evidence packs | frozen, zero change |
| README / INSTALLATION / OPERATIONS | zero change |
| ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY | zero change |
| sessbridge | zero change |
| New in this slice | report pair (this file + `_EN`) + evidence pack + `tools/p136-rig/` (4 scripts) + 2 `*_p136_windows_test.go` |

## 12 Commit and CI backfill slot

| Slot | Content |
|---|---|
| Commit / push | one commit + one push authorized by the user in the same turn: committed and pushed to origin (SSH, `github.com:larsonzh/prfrail`), `a91e2565..e393c825 main -> main`; never gitee |
| Commit hash | `e393c825` (message `feat: P136 launch/terminal durability matrices (mechanism D, unresolved)`, staged set 486 entries = 480 A + 6 M) |
| CI run id | `51412993306` (head `e393c825`) |
| CI conclusion | **success**: Go windows-latest / Go ubuntu-latest both success (Candidate build / Candidate probe / Bootstrap and release evidence three legs skipped as expected, not failures); 15 packages all `ok` on each leg, `FAIL github.com/...` count 0; package-level ok evidence: windows `ok .../internal/adapters 139.196s`, ubuntu `ok .../internal/adapters 17.883s` (the other 14 packages carry the same class of `ok` line); both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=486`, `TOTAL_FAIL=0` |
| ⑨ close-out readings | ⑧b measured: three scopes tree / index / ci `TOTAL_FAIL=0` (`--skip-base`); `SELFTEST: PASS 849/849`; gofmt empty output; `go build ./...` / c6slot build / `go vet ./...` / c6slot vet / linux vet all exit 0; default full `go test -count=1 ./...` 15 packages all `ok` (`internal/adapters 278.678s`) exit 0; contracts npm `# tests 4` / `# pass 4` / `# fail 0` |
| ⑨ reading sources | ⑨/⑧b archived logs `05-gates/final/*.txt` (`gate-tree.txt` / `gate-index.txt` / `gate-ci.txt` are now the closing reruns after the ⑧b fence backfill, all three `TOTAL_FAIL=0`; the ⑨-moment snapshot showed `TOTAL_FAIL=1` only because `05-gates/final/*` were not yet in the §13 declaration fence, a G5(d) declaration gap closed by the ⑧b row-by-row backfill, registered truthfully) |
| Backfill caliber | per directive §11.2, fields taken from actual evidence; ⑨ readings taken from the archived logs and the ⑧b foreground rerun, the ⑨ original logs were not rewritten |

## 13 Change list (artifacts)

This slice's change set (per `git status --porcelain=v1 -uall` and `git diff --cached --name-only`; `tmp/` excluded; the ⑨-created `05-gates/final/` and `06-dispatch-receipts/22-docs-b-r1.json` are declared by ⑧b):

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-briefing.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/gate-ci.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/gate-index.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/gate-tree.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/selftest.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/step0-baseline.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-ruling-2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-ruling-3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/03-verify/03-verify-r2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/03-verify/03-verify-r3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/03-verify/03-verify-r4.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/b7-c6slot-named.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/b7-default-named.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/contracts-npm-test.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-build.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-c6slot-adapters-fullcheck-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-c6slot-adapters.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-default-all-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-default-all.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-p136native-adapters-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-p136native-adapters.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet-c6slot.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet-linux.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet-p136native-c6slot.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/gofmt.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r1.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r2.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r3.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-ps5-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-ps5.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-pwsh7-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-pwsh7.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/temp-p136-residue.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-ps5-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-ps5.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-pwsh7-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-pwsh7.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-raw-ps5.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-raw-pwsh7.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r3-addendum.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r4.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/c6slot-build.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/contracts-npm-test.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gate-ci.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gate-index.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gate-tree.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-build.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-test-default-all.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-vet-c6slot.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-vet-linux.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-vet.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gofmt.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/selftest.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/02-implement-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/06-scan-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/07-blind-review-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/07-blind-review-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/07-blind-review-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/08-final-review-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/09-remediation-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/10-verify-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/11-remediation-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/12-verify-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/13-pre-review-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/14-scan-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/15-scan-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/16-final-review-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/17-final-review-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/18-remediation-r4.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/19-verify-r4.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/20-final-review-r4.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/21-docs-a-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/22-docs-b-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/journal.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/cut.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/plan.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/reconcile.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/verdict.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/premise.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/completions/completion.p136-r001.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/launches/.intent.p136-r001.jsonl.2756849140.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/requests/request.p136-r001.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/completions/completion.p136-r002.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/launches/.intent.p136-r002.jsonl.2699414815.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/requests/request.p136-r002.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/completions/completion.p136-r003.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/launches/.intent.p136-r003.jsonl.1592016790.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/requests/request.p136-r003.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/completions/completion.p136-r004.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/launches/.intent.p136-r004.jsonl.1020273026.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/requests/request.p136-r004.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/completions/completion.p136-r005.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/launches/.intent.p136-r005.jsonl.2348254067.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/requests/request.p136-r005.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/completions/completion.p136-r006.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/launches/.intent.p136-r006.jsonl.2678362047.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/requests/request.p136-r006.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/completions/completion.p136-r007.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/launches/.intent.p136-r007.jsonl.4129160530.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/requests/request.p136-r007.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/completions/completion.p136-r008.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/launches/.intent.p136-r008.jsonl.957473035.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/requests/request.p136-r008.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/completions/completion.p136-r009.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/launches/.intent.p136-r009.jsonl.3555585544.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/requests/request.p136-r009.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/completions/completion.p136-r010.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/launches/.intent.p136-r010.jsonl.2530503211.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/requests/request.p136-r010.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/completions/completion.p136-r011.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/launches/.intent.p136-r011.jsonl.1490252393.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/requests/request.p136-r011.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/completions/completion.p136-r012.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/launches/.intent.p136-r012.jsonl.4200496362.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/requests/request.p136-r012.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/completions/completion.p136-r013.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/launches/.intent.p136-r013.jsonl.22163018.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/requests/request.p136-r013.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/completions/completion.p136-r014.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/launches/.intent.p136-r014.jsonl.2305294644.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/requests/request.p136-r014.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/completions/completion.p136-r015.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/launches/.intent.p136-r015.jsonl.3127015425.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/requests/request.p136-r015.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/completions/completion.p136-r016.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/launches/.intent.p136-r016.jsonl.736456506.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/launches/intent.p136-r016.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/requests/request.p136-r016.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/completions/completion.p136-r017.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/launches/.intent.p136-r017.jsonl.733008504.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/launches/intent.p136-r017.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/requests/request.p136-r017.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/completions/completion.p136-r018.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/launches/.intent.p136-r018.jsonl.3670569345.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/launches/intent.p136-r018.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/requests/request.p136-r018.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/completions/completion.p136-r019.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/launches/.intent.p136-r019.jsonl.3092550977.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/launches/intent.p136-r019.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/requests/request.p136-r019.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/completions/completion.p136-r020.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/launches/.intent.p136-r020.jsonl.3253790953.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/launches/intent.p136-r020.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/requests/request.p136-r020.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/completions/completion.p136-r021.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/launches/.intent.p136-r021.jsonl.3180131244.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/launches/intent.p136-r021.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/requests/request.p136-r021.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/completions/completion.p136-r022.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/launches/.intent.p136-r022.jsonl.3137001121.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/launches/intent.p136-r022.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/requests/request.p136-r022.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/completions/completion.p136-r023.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/launches/.intent.p136-r023.jsonl.2261973642.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/launches/intent.p136-r023.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/requests/request.p136-r023.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/completions/completion.p136-r024.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/launches/.intent.p136-r024.jsonl.1567097092.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/launches/intent.p136-r024.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/requests/request.p136-r024.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/completions/completion.p136-r025.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/launches/.intent.p136-r025.jsonl.1014757444.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/launches/intent.p136-r025.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/requests/request.p136-r025.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/completions/completion.p136-r026.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/requests/request.p136-r026.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/terminals/.terminal-intent.p136-r026.jsonl.287079336.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/completions/completion.p136-r027.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/requests/request.p136-r027.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/terminals/.terminal-intent.p136-r027.jsonl.1101398440.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/completions/completion.p136-r028.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/requests/request.p136-r028.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/terminals/.terminal-intent.p136-r028.jsonl.4232970447.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/completions/completion.p136-r029.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/requests/request.p136-r029.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/terminals/.terminal-intent.p136-r029.jsonl.2722867003.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/completions/completion.p136-r030.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/requests/request.p136-r030.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/terminals/.terminal-intent.p136-r030.jsonl.1229012970.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/completions/completion.p136-r031.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/requests/request.p136-r031.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/terminals/.terminal-intent.p136-r031.jsonl.3254361323.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/completions/completion.p136-r032.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/requests/request.p136-r032.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/terminals/.terminal-intent.p136-r032.jsonl.2178944875.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/completions/completion.p136-r033.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/requests/request.p136-r033.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/terminals/.terminal-intent.p136-r033.jsonl.5059872.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/completions/completion.p136-r034.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/requests/request.p136-r034.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/terminals/.terminal-intent.p136-r034.jsonl.2779439564.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/completions/completion.p136-r035.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/requests/request.p136-r035.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/terminals/.terminal-intent.p136-r035.jsonl.1372456617.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/completions/completion.p136-r036.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/requests/request.p136-r036.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/terminals/.terminal-intent.p136-r036.jsonl.2782277187.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/completions/completion.p136-r037.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/requests/request.p136-r037.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/terminals/.terminal-intent.p136-r037.jsonl.3483761533.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/completions/completion.p136-r038.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/requests/request.p136-r038.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/terminals/.terminal-intent.p136-r038.jsonl.1442831867.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/completions/completion.p136-r039.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/requests/request.p136-r039.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/terminals/.terminal-intent.p136-r039.jsonl.2494522225.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/completions/completion.p136-r040.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/requests/request.p136-r040.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/terminals/.terminal-intent.p136-r040.jsonl.2989493958.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/completions/completion.p136-r041.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/requests/request.p136-r041.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/terminals/.terminal-intent.p136-r041.jsonl.3762853296.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/terminals/terminal-intent.p136-r041.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/completions/completion.p136-r042.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/requests/request.p136-r042.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/terminals/.terminal-intent.p136-r042.jsonl.508783983.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/terminals/terminal-intent.p136-r042.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/completions/completion.p136-r043.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/requests/request.p136-r043.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/terminals/.terminal-intent.p136-r043.jsonl.2770987293.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/terminals/terminal-intent.p136-r043.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/completions/completion.p136-r044.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/requests/request.p136-r044.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/terminals/.terminal-intent.p136-r044.jsonl.51583105.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/terminals/terminal-intent.p136-r044.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/completions/completion.p136-r045.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/requests/request.p136-r045.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/terminals/.terminal-intent.p136-r045.jsonl.4098362700.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/terminals/terminal-intent.p136-r045.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/completions/completion.p136-r046.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/requests/request.p136-r046.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/terminals/.terminal-intent.p136-r046.jsonl.475978354.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/terminals/terminal-intent.p136-r046.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/completions/completion.p136-r047.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/requests/request.p136-r047.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/terminals/.terminal-intent.p136-r047.jsonl.324106783.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/terminals/terminal-intent.p136-r047.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/completions/completion.p136-r048.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/requests/request.p136-r048.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/terminals/.terminal-intent.p136-r048.jsonl.2673316269.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/terminals/terminal-intent.p136-r048.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/completions/completion.p136-r049.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/requests/request.p136-r049.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/terminals/.terminal-intent.p136-r049.jsonl.1846811065.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/terminals/terminal-intent.p136-r049.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/completions/completion.p136-r050.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/requests/request.p136-r050.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/terminals/.terminal-intent.p136-r050.jsonl.796538272.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/terminals/terminal-intent.p136-r050.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/verifier/invoke-matrix.exit.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/verifier/invoke-matrix.stderr.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/verifier/invoke-matrix.stdout.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/MANIFEST.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/SHA256SUMS.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/freedom-list.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/input-list.md	repo
docs/validation/p136-s2-launch-terminal-durability.md	repo
docs/validation/p136-s2-launch-terminal-durability_EN.md	repo
internal/adapters/agent_runner_native_p136_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_p136_windows_test.go	repo
tools/p136-rig/Get-P136Verdict.ps1	repo
tools/p136-rig/Invoke-P136Matrix.ps1	repo
tools/p136-rig/New-P136Evidence.ps1	repo
tools/p136-rig/Test-P136Rig.ps1	repo
```
