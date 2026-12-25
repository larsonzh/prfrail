# P140 Report: S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT (L/T record-class granularity / coverage-sentence protocol amendment · protocol-amendment docs-only · stopped at ⑩ pending authorization)

- Slice: `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT` (P140; source = ledger P139 section P140 candidate registration (delivered 2026-12-25) + v118 snapshot §4/§6 "next item = awaiting user naming" + user naming on 2026-12-25) · tier `[SLICE]` · protocol-amendment docs-only · scale M · medium-high risk (touches contract semantics — record-class granularity and coverage boundary; ⑦ deep-water round)
- Date: 2026-12-26 · main controller = `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout · ⑧ carrier = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `886a206` · directive v1.99 (not bumped) · SELFTEST 849/849 · step-0 three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 2)
- Role chain: ① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 read (single case, no double dispatch) · ② not dispatched (main controller executes the amendment) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 time (G7-g) · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 time (1 left) · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 1 time (quota ≤3, 2 left) · blind `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 time (counted separately +1) · ⑦ main `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max depth tier 2 reads (M tier 1+2, 1 left) · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 time (independent input package) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM batch auxiliary `deep-reasoner` + `GLM-5.3-Flash (glm)` batch1 / batch2 / batch3 all dispatched · probes 0
- Boundaries: zero production code, zero resolver wiring, zero gate-table change, zero directive rule-body change (v1.99), zero schemas / fixtures (157) change, zero `tools/gates/**` criteria-body change, zero frozen report-pair / evidence-pack change; no S-G1 / S-G8 unlock claim, no Windows platform-tier upgrade claim; stopped at ⑩ pending authorization, not committed (origin SSH only, never gitee)

> Global caliber note: every conclusion in this report is a fact record or a user-ruling transcription; line anchors are locator hints only, disk text prevails; L/T stays always `unproven` (P139 conclusions stand), and this slice completes only the contract-layer protocol-first amendment, with no tier-upgrade or gate-unlock claim.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | protocol-amendment docs-only (`[SLICE]`); M medium-high risk; two CONTRACTS revisions (record-class coverage boundary whole replacement + Annex C header-note applicability sentence) + ⑦/Neon remediation; G1 granularity split with a five-name closed set; zero production code, zero resolver wiring |
| Stop point 1 | real user ruling of 2026-12-26: G1 adopted (five-name closed set + C6 coverage of three names + `launch-identity` / `terminal-closure` independently gated and refusing until each has its own evidence) + Annex C header-note applicability extension (table body unchanged, no new annex); G2 / G3a / G3b / G3c rejected; R1–R4, b, c, d, e landed; ADR-066 registered |
| Contract amendment | CN/EN each `+2/-2` symmetric; post SHA256 CN `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea`, EN `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad`; both revisions land at CN `:245` / `:310`, EN `:239` / `:298`; conservation sentences unchanged verbatim; zero production code |
| P139 conclusions | verbatim unchanged: H-1-A evidence-only and wiring deferred, three requirements met, production L/T always `unproven`, P135 elevated leg stays blocked, `launch-identity` / `terminal-closure` uncovered; no S-G1 / S-G8 unlock claim, no platform-tier upgrade claim, gate table zero change |
| Review chain | ③ 1 time (first line `TEST: PASS WITH FINDINGS`, last line `TEST: DONE`, 3 Low, all closed or recorded) · ⑤ 1 time (`PRE-REVIEW: PASS`, Medium+ 0, 2 Low and 2 Info; confirms ruling b coverage stands) · ⑥ 1 time (`INDEPENDENT SCAN: PASS`, 2 same-type Low, closed) · blind 1 time (`BLIND REVIEW: PASS`, 0 findings) · ⑦ Sol 2 reads (r1 `FINAL REVIEW: FINDINGS`, Medium 1 + Low 2 → r2 `RE-REVIEW: PASS`, Medium+ 0, all closed) · Neon 1 time (`CROSS-REVIEW: FINDINGS`, Medium 3 / Low 4 / Info 1, all closed or carried to ⑨) · GLM batch1 PASS (G1-1 Low recorded, G1-2 Info) · GLM batch2 MIRROR PASS (0 findings) · GLM batch3 FINDINGS (G3-1 Medium encoding, fixed and closed by ⑧b; G3-2 / G3-3 / G3-4 Info) |
| Gates | ⑨ full re-verification passed: `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `go test -count=1 ./...` all exit 0 (15 packages `ok`); npm contracts tests 4 / pass 4 / fail 0 (fixtures 157 unchanged); `SELFTEST: PASS 849/849`; tree / index / ci three scopes `TOTAL_FAIL=0`; G3(a) symmetric, G4a OK, G4b `unknown=[]`, G6-4 PASS, G7-a…G7-g / G8-a / G8-b / G9 PASS; logs `05-gates/` |
| Closeout | stopped at ⑩ pending authorization, not committed (main commit + §11.2 backfill if it happens, origin SSH only, never gitee); ⑧c cleaned the temp set; report pair / ledger / DEV_PLAN / MANIFEST + SHA256SUMS finalized; no commit or push executed in this round |
| Metering | probes 0; R = 0, D = 0; no quota exception; ① 1/2 · ② not dispatched · ③ 1 · ⑤ 1/2 · ⑥ 1/3 · blind 1 (counted separately +1) · ⑦ Sol 2/3 · ⑦ Neon 1 · GLM batch1 / batch2 / batch3 all dispatched · ⑧ dispatched (a / b) |

## 2 Stop point 1 ruling (user, 2026-12-26)

- Nature: real user ruling; transcript `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-stop1/02-stop1-ruling.md`.
- Mechanism choice: G1 granularity split (five-name closed set of record classes: `request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`; C6 slot-mechanism evidence coverage = `request-completion`, `launch-intent`, `terminal-intent`; `launch-identity` and `terminal-closure` independently gated and refusing until each has its own evidence) + Annex C header-note applicability extension (table body unchanged, no new annex); G2 rejected (patch-style mapping, P141 still needs gate separation = second amendment); G3a rejected (does not resolve H-1); G3b rejected (no identity/closure evidence and would overturn the P137 migration ban); G3c rejected (= G2 wiring form).
- R1: unlock-boundary sentence stays conserved (unchanged here); spawn/identity coupling = P141 contract obligation — ⑧ appended to the ledger P141 candidate registration "P141 must contractually define the coupling between launch-intent allowing spawn and launch-identity not yet proven (the identity publication gate stays independent and keeps refusing until each has its own evidence)", and records it in report §8 as a P141 carry-over; "after this amendment" wording kept; R2 fallback sentence lands with the amendment and stays consistent with the P139 conclusions (production L/T always `unproven`, P135 stays blocked); R3 the two B7 pin tests are re-pinned with P141, zero diff here; R4 ③ G7-g checks the five-name closed set and CN/EN sentence equivalence anchor by anchor.
- b adopted: conservation sentences verbatim; the window between the "publication gates stay independently gated" sentence and the current "same gate" implementation is covered by the R2 fallback sentence, ⑤ pre-review confirms the coverage stands, and report §8 records that sentence as a P141 implementation obligation; c adopted: ADR-066 mandatory (slice inception + stop-point-1 ruling G1; the ② upgrade clause also registered if triggered), the rest per the candidate list; d confirmed (Windows host, no VM / proxy, probes 0); e confirmed (⑦ locked Sol Max deep tier M tier 1+2 + Neon Extra High cross 1 same ring; ② not dispatched by default + upgrade clause requires ADR-066; ①⑤ 1+1; ③ Flash ≥1; ⑥ MAI ≤3; blind mandatory 1; GLM ×3 dispatched; no extra rounds in any tier).
- Registration: ADR-066 landed in `docs/ADR_REGISTER{,_EN}.md` (ADR max 65→66; includes the G1 ruling, G2/G3a/G3b/G3c rejection rationale, P141 launch/terminal symmetric coupling notes, and the ② temporary-upgrade clause not triggered as of this round).

## 3 Change summary

### 3.1 Contract pair `docs/CONTRACTS{,_EN}.md`

| File | Pre SHA256 | Post SHA256 | numstat |
|---|---|---|---|
| `docs/CONTRACTS.md` | `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190` | `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea` | `+2 / -2` |
| `docs/CONTRACTS_EN.md` | `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63` | `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad` | `+2 / -2` |

- Mirror anchors: CN `:245` (record-class coverage boundary sentence) and `:310` (Annex C header note); EN `:239` (corresponding coverage boundary sentence) and `:298` (Annex C header note); line anchors are locator hints only, disk text prevails.
- Revision 1 (record-class coverage boundary whole replacement): five-name closed set of record classes (`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`); record classes covered by C6 slot-mechanism evidence = `request-completion`, `launch-intent`, `terminal-intent`; record classes are mutually non-extrapolable, non-slot-path observations must not be credited as slot evidence; judgment is per record class; `launch-identity` / `terminal-closure` and any other record class added by future protocol amendment are outside this coverage, require their own evidence, their publication gates stay independently gated, and are not coupled to L/T slot evidence; the upgrade prerequisite checklist does not list uncovered record classes as post-upgrade refusal values; R2 fallback sentence: until production wiring lands, the resolver enumeration and gating keep their current implementation unchanged, and production L/T stays `unproven`.
- Revision 2 (Annex C header-note applicability sentence): this table applies to the publication gates of the R/C slots, the `launch-intent` slot (L slot) and the `terminal-intent` slot (T slot); `launch-identity` and `terminal-closure` are not covered by this table (their gating stays independent and keeps refusing until each has its own evidence); the existing sentence "This table applies to L/T slots cut point by cut point (allowed sets unchanged); L-slot rounds, T-slot rounds and R/C-slot rounds are each recomputed independently, and cross-record-class mixing is forbidden." stays verbatim; table body unchanged, no new annex.
- Post-⑦/Neon-remediation final readings: `git diff --numstat` CN/EN each `+2 / -2`; post SHA256 matches the revision record / diff (CN `0ae2baea…`, EN `2e4f6ac2…`); at ⑦ r2 remediation tree precheck `changed=36`, `TOTAL_FAIL=0`, G4b `newCjk=513 unknown=[]` (process reading, does not replace ⑨); ③ F-2, ⑦ Sol r1 M-1 / L-1 / L-2, Neon N-1…N-7 all closed; N-8 carried to ⑨.
- Conservation sentences (zero change): three-requirement body ((a)(b)(c)), three-state caliber (`proven` / `disproven` / `unresolved`), platform-level `unproven` default, unlock-boundary sentence (including "launch-intent may be published and a spawn allowed"), B3b tiering sentence, existing C6 sentences, existing launch-receipt and terminal-publication sentences (including "missing identity means launch identity unproven" and "a C without terminal-intent is an orphan"), Annex C table body and rule sentence, existing P139 conclusion sentences.
- Full diff: `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-contract/contracts.diff`.

### 3.2 Doc sync and registrations

- `docs/ADR_REGISTER{,_EN}.md`: ADR-066 (P140 inception + stop-point-1 ruling G1; explicitly lists the five names / C6 coverage of three names / identity and closure independently gated and refusing until each has its own evidence; P141 launch/terminal symmetric coupling notes; ② temporary-upgrade clause not triggered as of this round; ADR max 65→66).
- `docs/t027/REMAINING_SLICES{,_EN}.md`: P140 section (status row, stop-point-1 ruling section) + P141 wiring-candidate registration (launch-side spawn/identity coupling + terminal-side symmetric coupling; not started); CN/EN each `+28 / -0`.
- `docs/DEV_PLAN{,_EN}.md`: P1.9 appends the P140 entry (stop point 1 ruled G1, Annex C table body unchanged, zero production code, stopped at ⑩ pending authorization); CN/EN each `+1 / -0`.
- Evidence pack `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`: 51 files in total: step-0 artifacts, proposal, stop-point-1 candidates/ruling, contract revision record/diff, ③ report, review files, `05-gates/` re-verification logs 10 files, `06-glm/batch1.md`…`batch3.md`, `06-dispatch-receipts/` receipts 13 files, `MANIFEST.md` and `SHA256SUMS.txt` (rebuilt and verified by ⑧b).
- Report pair `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md`: ⑧b final; `tools/gates/cjk-newwords.txt` unchanged (whitelist 65 not expanded; G4b `unknown=[]`).

### 3.3 Explicit zero-change list

- Directive `docs/DELIVERY_DIRECTIVE{,_EN}.md` (v1.99 not bumped); gate table `docs/validation/s1-exit{,_EN}.md` (no S-G1 / S-G8 unlock claim).
- `schemas/` and fixtures (157, zero change); `tools/gates/**` criteria body; production code `internal/**` (resolver wiring is a separate P141, zero change here).
- v118 and earlier snapshots; P125–P139 report pairs and evidence packs (frozen, not modified; including P136 rig and P139 evidence); the two B7 pin tests `internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go`, `internal/adapters/agent_runner_publication_durability_p136_windows_test.go` (zero diff).
- README / INSTALLATION / OPERATIONS, `DOCUMENTATION_PLAN{,_EN}.md`, `S1_SUPPORT_MATRIX{,_EN}.md`, `S1_RELEASE_NOTES{,_EN}.md`, sessbridge, `tmp/P135-S2-REAL-DISPATCH-PILOT/` (working set read-only reuse).

## 4 Execution pipeline

- Step chain: 0 → ① amendment proposal → stop point 1 (user ruling) → ② contract amendment (main controller executes, ⑧ gates) → ③ contract fact check → ④ → ⑤ 1+1 → ⑥ → blind review → ⑦ (Sol Max deep tier 1+2 + Neon Extra High cross 1 same ring) → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ (staged, not committed).
- ② not dispatched by default (docs-only precedent); the ② temporary-upgrade clause triggers only when the ⑦ re-review quota is exhausted, residual gaps are large, and a ruling requires dispatch; it requires ADR-066 registration and is not a precedent; not triggered as of this round.
- Environment: Windows host; docs-only; no Ubuntu VM, no network proxy (`GOOS=linux go vet` covers the compile surface, CI ubuntu leg covers real tests); probes 0; the elevated leg is executed by the user, not here.
- Metering baseline: R = 0, D = 0; probes 0; GLM batch1 / batch2 / batch3 all dispatched.

## 5 Evidence pack and verification

- Evidence root: `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`; 51 files in total, including `00-briefing.md`, `input-list.md`, `freedom-list.md`, `00-step0/` (baseline summary and three-scope/SELFTEST logs), `01-plan/01-proposal-r1.md`, `02-stop1/` (candidates and ruling), `02-contract/` (revision record and `contracts.diff`), `03-verify/tester-report.md`, `04-reviews/` (⑤⑥blind⑦ Neon and r2 remediation, input package/diff), `05-gates/` (10 ⑨ full re-verification logs), `06-dispatch-receipts/` (13 receipts), `06-glm/batch1.md`…`batch3.md`, `MANIFEST.md` and `SHA256SUMS.txt`.
- Input package: `04-reviews/06-input-package.md` (⑥ read-only material and main-controller landed readings) and `04-reviews/06-input-changes.diff` (full diff of 8 tracked documents); all inputs read-only, P136 / P139 frozen files unchanged.
- Report pair and evidence-pack verification: `MANIFEST.md` and `SHA256SUMS.txt` have been rebuilt and verified by ⑧b (entry sets equal; G8-a / G8-b PASS); `05-gates/` is generated by the ⑨ full re-verification.
- Receipts: `06-dispatch-receipts/` landed per dispatch (OB-161 six fields `role` / `model` / `stage` / `startedAt` / `reason` / `retryOf`); 13 receipts in total, all with exact `startedAt`; `06-glm-batch3.json` and `08-docs-b.json` are on disk.

## 6 Review chain

| Stage | Carrier / model | Rounds | Conclusion |
|---|---|---|---|
| ① amendment proposal | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | proposal complete (G1 recommended; five-name closed set / C6 coverage of three / Annex C extension; three-requirement mapping and full amendment draft) |
| ③ contract fact check | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | formal conclusion `TEST: DONE` (first line `TEST: PASS WITH FINDINGS`); substance 3 Low (F-1 / F-2 / F-3), Medium+ 0, all closed or recorded |
| ⑤ pre-review | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS`; Medium+ 0; 2 Low (L-1 / L-2) + 2 Info; confirms ruling b coverage stands ("publication gates stay independently gated" is a P141 implementation obligation) |
| ⑥ independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS`; 2 Low (same type as ③ F-2 / F-3, closed with remediation); verbatim transcription below |
| Blind review | `independent-reviewer` · `GPT-5.3-Codex (copilot)` regular tier | 1 | `BLIND REVIEW: PASS`; 0 findings (Critical / High / Medium / Low all none, 1 Info controlled transition state) |
| ⑦ main | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 2 | r1 `FINAL REVIEW: FINDINGS` (Medium 1 M-1 + Low 2 L-1 / L-2) → r2 `RE-REVIEW: PASS` (Medium+ 0; all closed, including N-1…N-7 and ③ F-2; N-8 carried to ⑨) |
| ⑦ cross | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS` (Medium 3 N-1 / N-2 / N-3; Low 4 N-4…N-7; Info 1 N-8; all closed or carried to ⑨) |
| GLM batch1 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | PASS; G1-1 Low (`01-proposal-r1.md` lacks the `DESIGN: DONE` tail line, recorded state, ① original unchanged); G1-2 Info (⑨ full rerun) |
| GLM batch2 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | MIRROR PASS; 0 findings (report-pair CN/EN mirror and six shapes, sixstage fence consistent) |
| GLM batch3 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | FINDINGS; G3-1 Medium (`06-glm/batch1.md`, `batch2.md` no BOM + CRLF; transcoded to BOM + LF and closed at ⑧b); G3-2 / G3-3 / G3-4 Info |
| ⑧ documenter | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2 | ⑧a report-pair draft; ⑧b finalization backfill, ledger / DEV_PLAN completion sync and closeout |

### ⑥ r1 verbatim transcription (sixstage fence, original unchanged)

```sixstage
## Section A

INDEPENDENT SCAN: PASS

## Section B

LOW | docs/CONTRACTS.md:245 ; docs/CONTRACTS_EN.md:239 | “不受 L/T 槽证据联动” / "never lifted by L/T slot evidence" | 后续修订统一成同一等价措辞。
LOW | docs/CONTRACTS.md:245 ; docs/CONTRACTS_EN.md:239 | “记录类闭集 = 五名”与“及其它记录类不在本覆盖范围” / "and other record classes" | 明确“其它”仅作未来兜底，或删除使闭集字面严格一致。

## Section C

1. G1 五名闭集逐字落地：docs/CONTRACTS.md:245、docs/CONTRACTS_EN.md:239 含同一闭集；C6 仅覆盖 `request-completion`、`launch-intent`、`terminal-intent`，`launch-identity` 与 `terminal-closure` 独立门控、恒拒。
2. 附件 C 表头仅追加适用对象：docs/CONTRACTS.md:310、docs/CONTRACTS_EN.md:298；表体及既有规则句未在差异中。
3. 守恒核对成立：只变两处，三要件、三态、解锁句、spawn 句、B3b、C6、launch 回执、终局发布及附件 C 表体均保留；P139 的生产 L/T `unproven`、P135 阻断和 identity/closure 未覆盖口径一致。
4. CN/EN numstat 对称：CONTRACTS 两侧均 `+2/-2`；台账、ADR、DEV_PLAN 的双语行数分别均对称。
5. 台账、ADR-066、DEV_PLAN 与 P141 值一致：docs/t027/REMAINING_SLICES.md:3650、docs/ADR_REGISTER.md:77、docs/DEV_PLAN.md:245 已载入停点裁定和 P141 待接线义务。
6. 越界核对：04-reviews/06-input-changes.diff 仅含 8 个文档；准则、门表、schemas/fixtures、tools/gates、internal、P136/P139 冻结证据与 B7 测试均无改动。
7. R2 能覆盖当前三值枚举和共享门控窗口：internal/adapters/agent_runner_replay_store.go:51、agent_runner_replay_store_launches.go:87、agent_runner_replay_store_terminals.go:86；P141 前恒拒、P141 后须拆粒度和分门控。

## Section D

- 删除 R2 兜底句：③ G7-g 的过渡一致性检查会红；P136/P134 的 launch、terminal、R/C 不外推断言不会红。
- 删除独立门控句：镜像等价和覆盖边界锚点会红；现有 B7 测试不会红，因为它们不要求五名枚举拆分。
- 删除 C6 前三名覆盖句：G7-g/逐锚检查会红；P134 正好只断言 R/C 证据入口仍会绿。
- 删除五名闭集句：逐锚闭集核验会红；现有三值解析器测试不会红。
- 删除附件 C identity/closure 注记：表头锚点核验会红；附件 C 表体和现有 C6 测试不会红。
- 删除 P141 候选义务：台账追溯/G7-g 会红；现有实现和测试不会红。
- 改写 P139 P135/生产 L/T 守恒结论：冻结报告对齐检查会红；现有 P134/P136 断言仍可能绿。

未覆盖不变量：identity/closure 各自证据、解析器实际拆成五名、独立门控落地、P141 B7 改钉及 spawn/identity 耦合的运行时行为。

## Section E

无法验证：P141 接线后的真实门控行为、未来 P141 测试和未来 CI；本扫描未运行门禁或测试，也未把现有报告读数当作亲执行证据。证据件数报告存在时点差异，不改变修改面结论。

以下任一成立会推翻 PASS：五名闭集或 C6 前三名落错、守恒句或表体被改、CN/EN 不等价、numstat 不对称、R2 或 P141义务缺失、受保护路径出现 diff、P139/P135结论被改。

未发现凭据、IP、用户名、主机名或 SSH 路径；输入中的本地工作区绝对路径不构成敏感项。

INDEPENDENT SCAN: PASS
```

## 7 Findings and disposition

| ID | Source | Severity | Disposition |
|---|---|---|---|
| F-1 | ③ | Low | status lag (ledger/DEV_PLAN still said pending ruling); main controller synced the status row and DEV_PLAN, ⑤ recheck closed |
| F-2 | ③ | Low | EN `never lifted by` narrower than CN "not coupled"; unified to `are not coupled to L/T slot evidence` with N-3/remediation, ⑦ r2 closed |
| F-3 | ③ | Low | tension between "closed set of record classes" and "and other record classes"; qualified with N-3 as "and any other record class added by future protocol amendment", ⑦ r2 closed |
| L-1 | ⑤ | Low | same type as ③ F-2 (wording granularity); closed with N-3/remediation |
| L-2 | ⑤ | Low | same type as ③ F-3 (defensive wording); closed with N-3 qualification |
| I-1 | ⑤ | Info | G4b `changed=25` vs 23 difference was a review temp script; script removed, no action |
| I-2 | ⑤ | Info | fixtures (157) is the historical frozen caliber; `schemas/` + `testdata/` zero diff in this slice, no action |
| ⑥-L1 | ⑥ | Low | same type as ③ F-2; closed with N-3/remediation |
| ⑥-L2 | ⑥ | Low | same type as ③ F-3; closed with N-3 qualification |
| M-1 | ⑦ Sol r1 | Medium | ADR-066 omitted "until each has its own evidence" and used "first three slot classes"; fixed to explicitly list C6 coverage of three names + identity/closure independently gated and refusing until each has its own evidence; r2 closed |
| L-1 | ⑦ Sol r1 | Low | three EN registrations mistranslated `no table copy`; fixed to `table body unchanged`; r2 closed |
| L-2 | ⑦ Sol r1 | Low | EN registration wrote ⑩ as already reached; fixed to `will stop at ⑩`; r2 closed |
| N-1 | ⑦ Neon | Medium | CONTRACTS_EN R2 fallback `parser enumeration and gating keep their current wording verbatim` semantic drift; fixed to `resolver enumeration and gating keep their current implementation unchanged`; r2 closed |
| N-2 | ⑦ Neon | Medium | P141 contract obligation omitted the terminal-side symmetric coupling; ledger P141 candidate registration CN/EN appended + ADR-066 note + report §8 carry-over; r2 closed |
| N-3 | ⑦ Neon | Medium | tension between five-name closed set and "and other record classes" + ownership/prebuild-set misread risk; minimally qualified as "and any other record class added by future protocol amendment"; r2 closed |
| N-4 | ⑦ Neon | Low | CONTRACTS_EN Annex C note subject/object inversion; fixed to `this table does not apply to`; r2 closed |
| N-5 | ⑦ Neon | Low | three EN `no table copy` same as Sol L-1; fixed; r2 closed |
| N-6 | ⑦ Neon | Low | ADR-066 ② clause duplicated and prematurely final; duplicate removed and changed to "not triggered as of this round"; r2 closed |
| N-7 | ⑦ Neon | Low | revision record line anchors omitted EN; CN/EN anchors added on both sides; r2 closed |
| N-8 | ⑦ Neon | Info | ⑥ precheck `changed=26` vs evidence-file timing difference; carried to ⑨ full rerun and rebuild of manifest and checksums, report does not reuse intermediate readings; closed with the ⑨ re-verification |
| G1-1 | GLM batch1 | Low | `01-proposal-r1.md` lacks the `DESIGN: DONE` tail line; recorded state, ① original unchanged |
| G1-2 | GLM batch1 | Info | ⑨ full rerun + rebuild of manifest and checksums; closed with the ⑨ re-verification |
| b-confirm | ⑤ | Confirm | ruling b's window between the "independently gated" sentence and the current "same gate" implementation is covered by the R2 fallback sentence — ⑤ confirms coverage stands; report §8 records that sentence as a P141 implementation obligation |
| G3-1 | GLM batch3 | Medium | `06-glm/batch1.md` / `batch2.md` had no BOM + CRLF; ⑧b normalized encoding only (BOM + LF, content unchanged verbatim) and closed it |
| G3-2 | GLM batch3 | Info | report ⑧a time-point differences (file count / receipts / GLM wording / 44 artifacts); unified refresh at ⑧b finalization (§5 / §11 / §13 / §14) closed it |
| G3-3 | GLM batch3 | Info | gofmt log contains a single `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go` entry (P135 read-only working set; exit 0); recorded as-is |
| G3-4 | GLM batch3 | Info | sixstage fence equals `06-independent-scan-r1.md` byte-for-byte after BOM normalization; no action needed |

- Residual open risks (to P141 / later slices): `launch-identity` / `terminal-closure` uncovered without their own evidence; production L/T always `unproven`; the window between contract independent gating and current same-gate implementation is covered by the R2 fallback sentence (P141 implementation obligation and B7 re-pin); N-8 / G1-2 closed with the ⑨ re-verification.

## 8 Deviations / quota exception / ⑨ self-check

1. Deviations: R = 0, D = 0 (no deviation or temp-file violation as of this draft); technical consistency edits (N-1…N-7, M-1, L-1, L-2, ③ F-2) are each disclosed and closed by ⑦ r2 re-review; no quota exception.
2. Quota exception: none; the ② temporary-upgrade clause triggers only under its pre-authorized condition, not triggered as of this round, no ADR exception recorded.
3. ⑨ self-check: passed. tree / index / ci three scopes `TOTAL_FAIL=0`; `SELFTEST: PASS 849/849`; gofmt / go build ./... / go vet ./... / GOOS=linux go vet ./... / go test -count=1 ./... all exit 0 (15 packages `ok`); npm contracts tests 4 / pass 4 / fail 0 (fixtures 157 unchanged); G4b `unknown=[]`; report-pair mirror 0 mismatch; `MANIFEST.md` / `SHA256SUMS.txt` self-consistent (G8-a / G8-b PASS); no residue after ⑧c cleanup.
4. P141 carry-over a: contractualize the coupling between `launch-intent` allowing spawn and `launch-identity` not yet proven (identity publication gate stays independent and refuses until its own evidence); P141 is registered only, not started.
5. P141 carry-over b: contractualize the symmetric coupling between `terminal-intent` (C6 coverage) and `terminal-closure` (independently gated, refusing until its own evidence) in `AgentRunnerTerminalPublisher` (pre-settlement gate, complete-chain write-free replay gate, incomplete-chain recovery gate, and the no-unclosable-settlement invariant).
6. P141 carry-over c: the "publication gates stay independently gated" sentence is a P141 implementation obligation; its gap with the current "same gate" implementation is covered by the R2 fallback sentence (⑤ pre-review confirms coverage stands).
7. P141 carry-over d: the two B7 pin tests (`internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go`, `internal/adapters/agent_runner_publication_durability_p136_windows_test.go`) are re-pinned with P141; zero diff in this slice.
8. P79-type security review: not triggered. This is a protocol-amendment docs-only slice with zero production code, zero runtime behavior, and zero permission / ACL / trust-boundary / secret-supply change; it does not touch a security trust boundary ⇒ no P79-type review required, no stop-report.
9. P139 conclusions verbatim unchanged: H-1-A evidence-only and wiring deferred, three requirements met, production L/T always `unproven`, P135 elevated leg stays blocked, `launch-identity` / `terminal-closure` uncovered; P139 report pair and evidence pack frozen and unchanged.
10. Zero-production-code declaration: zero `internal/**` / resolver change; zero directive (v1.99) / gate table / schemas / fixtures (157) / `tools/gates/**` change; no S-G1 / S-G8 unlock claim, no Windows platform-tier upgrade claim.
11. Report-pair self-check: CN/EN line count, per-line backticks / pipes / bold markers and line-start structure are identical line by line; encoding UTF-8 with BOM + LF (self-checked by ⑧a, rechecked at ⑧b finalization).

## 9 Gate results

| Item | Criterion / content | Reading (time point) |
|---|---|---|
| Local validation | `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `go test -count=1 ./...` (still run fully for docs-only) | all exit 0; 15 packages `ok` (`internal/adapters` 296.979s); logs `05-gates/{gofmt,build,vet,vet-linux,test-default-all}-final.txt` |
| gofmt | empty output for repo Go files | no repository Go file output (log carries a single P135 working-set `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go` entry, not a change of this slice, exit 0); log `05-gates/gofmt-final.txt` |
| go build | exit 0 | exit 0; log `05-gates/build-final.txt` |
| go vet | exit 0 | exit 0; log `05-gates/vet-final.txt` |
| linux vet | `GOOS=linux go vet ./...` exit 0 (cross-compile coverage) | `GOOS=linux go vet ./...` exit 0 (opposite-direction compile coverage); log `05-gates/vet-linux-final.txt` |
| go test | exit 0, all packages `ok` | exit 0; 15 packages `ok`, 6 packages `[no test files]`, 0 FAIL; log `05-gates/test-default-all-final.txt` |
| npm contracts (157) | `node --test tools/contracts/contracts.test.js` (fixtures 157 unchanged) | tests 4 / pass 4 / fail 0; `fixtureCount` 157 unchanged (`schemas/` and `testdata/` zero diff); log `05-gates/contracts-final.txt` |
| gate selftest | `SELFTEST: PASS 849/849` or above (baseline 849/849) | `SELFTEST: PASS 849/849` (baseline 849/849); log `05-gates/selftest-final.txt` |
| Step-0 baseline | three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 2) | three scopes `TOTAL_FAIL=0` (index changed=0 / tree changed=0 / ci changed=2 on a clean detached HEAD worktree); logs `00-step0/gate-baseline-{index,tree,ci}.txt` |
| tree gate | three-scope final gate (tree) | `TOTAL_FAIL=0` (changed=61); G3(a) symmetric, G4a OK, G4b `unknown=[]`, G6-4 PASS, G7-a…G7-g PASS, G8-a/G8-b PASS, G9 PASS; log `05-gates/gate-final-tree.txt` |
| index gate | three-scope final gate (index) | `TOTAL_FAIL=0` (changed=61, pre-⑩ staged state); same criteria PASS; log `05-gates/gate-final-index.txt` |
| ci gate | three-scope final gate (ci) | `TOTAL_FAIL=0` (changed=2, pre-existing baseline); log `05-gates/gate-final-ci.txt`; CI dual-leg readings backfilled after authorized push (§12) |
| Bilingual six shapes / numstat / G4b | report-pair mirror; numstat symmetric for four document pairs; `G4b unknown=[]`; encoding BOM + LF | report-pair mirror 0 mismatch; four tracked doc pairs numstat symmetric; `G4b unknown=[]` (whitelist 65 not expanded); encoding BOM + LF |

- Note: the readings above are the final readings backfilled by ⑧b from the ⑨ re-verification logs (`05-gates/`); intermediate readings (⑦ r2 remediation `changed=36`, `newCjk=513`) do not replace final acceptance; `gate-final-tree.txt` / `gate-final-index.txt` / `gate-final-ci.txt` are ⑩ pre-commit staged-state final gate readings.

## 10 ⑧c closeout

- ⑧c closeout executed: `git worktree remove --force tmp/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/baseline-wt` + `git worktree prune`; `tmp/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/` removed entirely; `tmp/P135-S2-REAL-DISPATCH-PILOT/` and `tmp/gates-cache/` kept; after cleanup a re-read confirms tmp top level holds only `.gitkeep`, `gates-cache`, `P135-S2-REAL-DISPATCH-PILOT/`, and `git worktree list` shows only the main worktree.

## 11 Metering

- Probes 0; R = 0, D = 0; no quota exception; environment: Windows host, no VM, no proxy, no elevated leg.
- Review quotas: ① 1/2 (1+1, 1 left) · ② not dispatched (main controller executes the amendment; upgrade clause not triggered as of this round) · ③ 1 · ⑤ 1/2 (r1 PASS, 1 left) · ⑥ 1/3 · blind 1 (counted separately +1) · ⑦ Sol 2/3 (M tier 1+2, 1 left; r1 `FINAL REVIEW: FINDINGS` → r2 `RE-REVIEW: PASS`) · ⑦ Neon 1 · GLM batch1 / batch2 / batch3 all dispatched · ⑧ dispatched (a / b).
- Dispatch receipts: `06-dispatch-receipts/` landed per dispatch (OB-161 six fields; 13 receipts in total all with exact `startedAt`; `06-glm-batch3.json` and `08-docs-b.json` on disk).
- Submission authorization: stops at ⑩ with the same-turn "2 commit + 2 push" authorization request (main commit + §11.2 backfill if it happens, origin SSH only, never gitee); no commit or push executed in this slice.

## 12 Commit and CI (§12 backfill slot)

| Slot | Content |
|---|---|
| Commit / push | same-turn user authorization 2 commit + 2 push (main commit + §11.2 backfill); main push: `886a206..286ce37 main -> main`, origin only (SSH), never gitee |
| Commit id | `286ce37` (message `docs: P140 L/T record-class granularity and coverage boundary contract amendment (S2)`, staged set 61 items); §11.2 backfill commit: `docs: P140 closeout backfill CI evidence (§11.2)` (docs-only; hash and backfill CI run in the ⑩ final receipt) |
| CI run id | `51845424351` (head `286ce37`, https://github.com/larsonzh/prfrail/actions/runs/51845424351) |
| CI conclusion | **success**: Go ubuntu-latest / Go windows-latest both-leg success (Candidate build / Candidate probe / Bootstrap and release evidence three legs skipped as expected); both legs `GATE REPORT scope=ci changed=61`, `TOTAL_FAIL=0`; both legs `SELFTEST: PASS 849/849`; package-level `ok` evidence: ubuntu `internal/adapters 15.780s`, windows `internal/adapters 105.111s`; ubuntu **Race leg** success (6 packages `ok`: adapters 106.890s / chain 2.496s / console 28.206s / gates 4.351s / guard 4.939s / tickets 5.723s); windows Race and Contract fixtures legs skipped as expected |
| §11.2 backfill | docs-only backfill commit (message `docs: P140 closeout backfill CI evidence (§11.2)`), origin only; the backfill commit's CI run is observation-only and adds no further commit |
| §11.2 writeback check | report pair: written back (§12 table fully filled); ledger P140 section: note appended (main commit hash + CI run + both-leg readings); DEV_PLAN: not applicable; ADR: not applicable |

## 13 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① amendment proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | proposal complete (G1 recommended) | `06-dispatch-receipts/01-design.json` |
| ② contract amendment | main controller (not dispatched) | `DeepSeek V4.1 Flash (deepseek)` | two CONTRACTS revisions + registration sync executed per ruling; ② upgrade clause not triggered | — |
| ③ contract fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` (first line `TEST: PASS WITH FINDINGS`; 3 Low) | `06-dispatch-receipts/03-verify-r1.json` |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` (Medium+ 0; 2 Low / 2 Info) | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` (2 Low) | `06-dispatch-receipts/06-independent-scan-r1.json` |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: PASS` (0 findings) | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ main r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: FINDINGS` (Medium 1 + Low 2) | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ main r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `RE-REVIEW: PASS` (Medium+ 0; all closed) | `06-dispatch-receipts/07-re-review-sol-r2.json` |
| ⑦ cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (Medium 3 / Low 4 / Info 1; closed or carried to ⑨) | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | PASS; G1-1 Low (recorded, ① original unchanged) / G1-2 Info | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | MIRROR PASS (0 findings) | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | FINDINGS (G3-1 Medium encoding fixed; G3-2 / G3-3 / G3-4 Info) | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧ documenter | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a report-pair draft; ⑧b finalization backfill, ledger / DEV_PLAN completion sync | `06-dispatch-receipts/08-docs-a.json` / `06-dispatch-receipts/08-docs-b.json` |

> The ⑩ receipt mechanically reads the transcript and attaches raw stdout; this slice stops at ⑩ pending authorization (2 commit + 2 push same-turn authorization: main commit + §11.2 backfill if it happens, origin SSH only, never gitee).

## 14 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-briefing.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/baseline-summary.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-contract/contracts.diff	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/03-verify/tester-report.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/06-input-changes.diff	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/06-input-package.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-r2-remediation.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/build-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/contracts-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/selftest-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/vet-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-glm/batch1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-glm/batch2.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-glm/batch3.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/MANIFEST.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/SHA256SUMS.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/freedom-list.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/input-list.md	repo
docs/validation/p140-s2-lt-durability-class-granularity-contract.md	repo
docs/validation/p140-s2-lt-durability-class-granularity-contract_EN.md	repo
```

> This is the ⑧b final; the artifacts block holds 61 entries (8 tracked doc files + 2 report files + 51 evidence-pack files), mechanically rewritten by the controller from the final list; no commit or push executed in this round.
