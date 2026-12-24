# P137 Report: S2-LT-DURABILITY-CONTRACT-AMENDMENT (L/T publication-durability protocol-first amendment · protocol-amendment docs-only · stopped at ⑩ pending authorization)

- Slice: `S2-LT-DURABILITY-CONTRACT-AMENDMENT` (P137; source = v116 snapshot §4/§6 "next item = pending user naming of a new direction" + P136 stop-point-1 ruling (mechanism D) registered P137 candidate + user naming on 2026-12-24) · tier `[SLICE]` · protocol-amendment docs-only · scale M · medium-high risk (touches contract semantics — publication-durability tiers and upgrade conditions, C6 seam scope, Annex C; ⑦ deep-water round)
- Date: 2026-12-24 · main controller = `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout · ⑧ carrier = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `78f8354` · directive v1.99 (not bumped) · SELFTEST 849/849 · step-0 three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4)
- Role chain: ① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 read (single case, no double dispatch) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 real dispatch (G7-g) · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 2 times (quota ≤3, 1 left) · blind `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 time · ⑦ main `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max depth tier 4 reads (within 1+2 quota + 4th read user-authorized quota exception) · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 time (independent input package) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM batch auxiliary `deep-reasoner` + `GLM-5.3-Flash (glm)` 3 times · probes 0
- Boundaries: zero production code, zero resolver wiring, zero gate-table change, zero directive rule-body change (v1.99), zero schemas / fixtures (157) change, zero `tools/gates/**` criteria-body change; no S-G1 / S-G8 unlock claim, no platform-tier upgrade claim; no commit / push executed (stopped at ⑩ pending authorization, origin SSH only, never gitee)

> Global caliber note: every conclusion in this report is a fact record or a user-ruling transcription; line anchors are locator hints only, disk text prevails; L/T stays always unproven (P136 mechanism D stands), and this slice completes only the contract-layer protocol-first amendment, with no tier-upgrade or gate-unlock claim.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | protocol-amendment docs-only (`[SLICE]`); M medium-high risk; six CONTRACTS changes + A-1 consistency edit + C6 definition fix + per-record-class qualification + Neon N-1…N-6 fixes + r3 N-3 wording qualification; zero production code, zero resolver wiring |
| Stop point 1 | real user ruling of 2026-12-24: a = adopt S1 (slot-container extension), six changes executed per the `01-proposal-r1.md` draft; b bilingual-equivalence and conservation adopted; c impact and doc-sync adopted (step-0 artifacts relocated into the evidence pack; schemas/fixtures stopping on touch); d environment confirmed; e rounds locked |
| Contract amendment | CN/EN each `+4/-4` symmetric; post SHA256 CN `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190`, EN `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63`; conservation sentences unchanged verbatim |
| Review chain | ③ 1 (formal conclusion `TEST: DONE`, substance 7 Low) · ⑤ 2 (r1 `PASS WITH FIXES` → r2 `PASS`) · ⑥ 2 (both with Low in Section B yet labelled `PASS` = format deviation, not declaring pass, registered outside the fence) · blind 1 (1 Medium + 1 Low) · ⑦ 4 reads (r1 `FINDINGS` → r2 `FINDINGS` → r3 `FINDINGS` → r4 `RE-REVIEW: PASS`, 4th read quota exception) · Neon 1 (`CROSS-REVIEW: FINDINGS`, N-1…N-4 Medium, N-5/N-6 Low, all fixed) · GLM 3 |
| Gates | ⑨ measured: tree / index / ci three scopes `TOTAL_FAIL=0`; `SELFTEST: PASS 849/849`; G3(a) symmetric, G4a BOM+LF, G4b `unknown=[]`, G8-a/G8-b pass; `go build/vet/test` 15 packages ok, npm contracts 4/4, fixtureCount 157 |
| Metering | probes 0; R = 0, D = 0; ⑥ format deviation registered as-is with no extra round; ⑦ 4th read quota exception (4th same-class case) in ADR-064 |
| Closeout | stopped at ⑩ pending authorization (main commit + §11.2 backfill if it happens, origin SSH only); this slice executed no commit or push; §12 is the §11.2 backfill slot (this section is a declaration for now) |

## 2 Stop point 1 ruling (user, 2026-12-24)

- Nature: real user ruling; transcript `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md`.
- a amendment proposal = adopt S1 (slot-container extension), six changes executed per the `01-proposal-r1.md` draft text; consequential rulings: migration scope = L/T two classes into the C6 slot container (launch-identity, terminal-closure and other store-local records keep the migration ban); empty-slot caliber = prebuilt-never-published (payloadLen stays 0) L/T slots always absent, never corruption; allowed set = Annex C header applicability extension (no table copy) + independent per-record-class recomputation, no cross-class mixing; R4 hard caliber = P136 fifty-round plain-link evidence must not be extrapolated to L/T slot evidence, L/T stays always unproven until each class's own slot evidence meets the three requirements; new candidate registrations (not started) = P138 wiring slice + P139 L/T slot evidence slice; ⑦ lock re-check keeps the original authorization.
- b bilingual-equivalence and conservation plan = adopted; c impact and doc-sync = adopted (step-0 artifacts relocated into the evidence pack before ②; schemas and fixtures stopping on touch); d environment confirmed; e rounds locked (⑦ 1+2 + Neon cross mandatory; ② default not dispatched; the ② temporary-upgrade clause only on the pre-authorized trigger and requires ADR registration, no precedent; ①⑤ V4 Pro 1+1 single case; ③ Flash ≥1; ⑥ MAI ≤3 mandatory; blind mandatory 1; GLM ×3; probes 0; preset zero quota exception; no extra rounds in any tier).
- Stop-report ruling (2026-12-24): authorize ⑦ 4th read (quota exception, narrowed, one-time); §1.7.4 five elements merged into ADR-064 (one-time quota exception, not a precedent, same-class exception count +1 → §7.5 revision-slice input); the main controller's in-place fixes of N-3 / N-4 are ruled compliant, no D; report §7 notes "the r3 fixes are provisional until the 4th read passes".

## 3 Change summary

### 3.1 Contract pair `docs/CONTRACTS{,_EN}.md`

| File | Pre SHA256 | Post SHA256 | numstat |
|---|---|---|---|
| `docs/CONTRACTS.md` | `35213e9be1c9bc6392fd39936facc3616ab872916badab48c96b1c267dad7e39` | `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190` | `+4 / -4` |
| `docs/CONTRACTS_EN.md` | `e37bd9e03998295c9a8422650cbc0a3aabef17eb8efff427d13aff1dd0b49f06` | `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63` | `+4 / -4` |

- Mirror anchors: CN `:243` ↔ EN `:237` (A-1 record-class extension); `:245` ↔ `:239` (coverage boundary sentence + per-record-class qualification + three-class non-extrapolation); `:247` ↔ `:241` (C6 definition, seam scope, prebuild full set, slot-container format, L/T slot evidence mapping, Neon N-1…N-6, r3 N-3 wording); `:310` ↔ `:298` (Annex C header note and single-slot state mapping).
- Six changes (per the ① proposal): seam-scope sentence (R/C and L/T into the slot container; identity/closure and others keep the migration ban; "stop and escalate to the user for a ruling" landed); prebuild full set of L/T slots and empty-slot caliber; slot-container format L/T slot paths and reader rule; L/T slot evidence mapping; record-class coverage boundary sentence; Annex C header note.
- Additional consistency edits (each disclosed): A-1 (`该平台**仅 R/C 记录文件**` → `该平台**R/C 与 L/T 记录文件**`; explicitly ratified by ⑦ r1); C6 definition extended to R/C and L/T (blind-review Medium fix); coverage boundary adds "judged separately per relevant record class" (⑦ r1 R1-01); Neon N-1 single-slot state mapping, N-2 activation premise, N-3 launch/terminal scope and terminals discipline, N-5 wording, N-6 trace anchor and non-extrapolation; r3 N-3 scope qualification (`在 launch/terminal 记录中仅 L 与 T 记录走槽内头标志提交（既有 R/C 槽行为不变）`, provisional until the 4th read passes).
- Conservation (zero change): three-requirement body, upgrade unlock-boundary sentences, `unresolved` / `disproven` behave-as-`unproven` sentence, C2 premise P′ full parenthetical discipline, C6 arbitration / failure retry / prerequisites / tier layering / non-Windows zero-impact sentences, launch-receipt and terminal-publication existing refusal sentences, Annex C table body and rule sentence.
- Full diff: `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff`.

### 3.2 Doc sync and registrations

- `docs/ADR_REGISTER{,_EN}.md`: ADR-064 (P137 stop-point-1 ruling + ⑦ 4th-read quota exception five elements; ADR max 63→64).
- `docs/t027/REMAINING_SLICES{,_EN}.md`: P137 section (all fields + stop-point-1 ruling + P138/P139 candidates + r3 stop report + completion record); CN/EN each `+33/-1`.
- `docs/DEV_PLAN{,_EN}.md`: P1.9 appends the P137 entry; CN/EN each `+2/-0`.
- `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`: evidence pack (with `MANIFEST.md` + `SHA256SUMS.txt`, entry sets identical).
- `tools/gates/cjk-newwords.txt`: unchanged (G4b `unknown=[]`, rewriting avoidance, no allowlist extension).

## 4 Execution pipeline

- Step chain: 0 → ① amendment proposal → stop point 1 (user ruling) → ② contract amendment (main controller executes, ⑧ gates) → ③ contract fact check (real dispatch) → ④ → ⑤ 1+1 → ⑥ 2 times → blind 1 → ⑦ 4 reads (including 4th-read quota exception) → Neon cross 1 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩.
- ② default not dispatched (docs-only precedent); execution by the main controller, gated by ⑧.
- Environment: Windows local; docs-only; no Ubuntu VM, no network proxy; probes 0; elevated leg executed by the user, not here.
- Metering: R = 0, D = 0; probes 0.

## 5 Evidence pack and verification

- Evidence root: `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`; contains step-0 artifacts (00-briefing / freedom-list / input-list), 01-plan / 02-contract / 02-stop1, 03-verify, 04-reviews (③⑤⑥blind⑦Neon), 05-gates, 06-dispatch-receipts (OB-161 six-field), 06-glm, MANIFEST, SHA256SUMS.
- Pack self-consistency: `MANIFEST.md` entry set ≡ `SHA256SUMS.txt` entry set; G8-a / G8-b pass.
- Receipts landed per dispatch in `06-dispatch-receipts/` (OB-161 six fields); only `06-glm-batch2.json` / `06-glm-batch3.json` are date-only and registered as-is, not fabricated; all others (including ⑧a / ⑧b) carry exact `startedAt`.

## 6 Review chain

| Stage | Carrier / model | Rounds | Conclusion |
|---|---|---|---|
| ① proposal | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | proposal (S1/S2/S3 comparison, allow-set table form, three-requirement mapping, full amendment draft) |
| ③ contract fact check | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | formal conclusion `TEST: DONE`; substance 7 Low (F-1…F-7) |
| ⑤ pre-review | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 2 | r1 `PRE-REVIEW: PASS WITH FIXES` (all Low/Info) → r2 `PRE-REVIEW: PASS` |
| ⑥ independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 2 | r1 / r2 Section B has Low yet labelled `INDEPENDENT SCAN: PASS` = format deviation; not declaring pass, original kept, registered outside the fence, no extra round |
| Blind review | `independent-reviewer` · `GPT-5.3-Codex (copilot)` regular tier | 1 | 1 Medium (C6 definition) + 1 Low (A-1 authorization); Medium fixed |
| ⑦ main | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 4 | r1 `FINAL REVIEW: FINDINGS` → r2 `RE-REVIEW: FINDINGS` → r3 `RE-REVIEW: FINDINGS` → r4 `RE-REVIEW: PASS` (4th-read quota exception) |
| ⑦ cross | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS` (N-1…N-4 Medium, N-5/N-6 Low; all fixed) |
| GLM batch auxiliary | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 3 | batch1 bilingual sentence-level equivalence `BILINGUAL:PASS`; batch2 conservation/scope 8 items pass; batch3 doc-sync check pass |
| ⑧ documenter | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2 | ⑧a read-only review 16 findings; ⑧b 1 Major closed + finalized |

### ⑥ r2 verbatim transcription (sixstage fence, original unchanged)

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
1. I1 已闭合：CN C6 定义已扩展为 R/C 与 L/T，见 [docs/CONTRACTS.md](docs/CONTRACTS.md#L247)；EN 镜像见 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)。旧 R/C-only 短语清零，盲审 Medium 同点已关闭。
2. I2 仍为 Low：激活语义与 L/T 構段括注分散在 C6 与 launch/terminal 两段，但表达一致，无等级或门判据矛盾，可作为接线片输入。
3. I3 仍为 Low：`prebuild-set.jsonl` 已覆盖持久化、重开核验和丢失降级，但条目字段形态仍依赖后续实现片冻结，不属于当前契约错误。
4. I4 仍为 Low：同目录槽/identity/closure 混存边界已有禁迁句、payloadLen absent 和独立读取口径；精确实现边界仍需 P138 接线。
5. I5 仍为 Low：改动 4/5 的压缩表述与草案语义等价，未发现歧义到可阻断的程度。
盲审 A-1 为 Low治理项，A-1 一致性修正与停点 1 的迁移范围及双语等价目标一致；⑦ 未提供相反裁定时，保留为后续记录，不构成阻断。

## Section C
- 磁盘实际 numstat：CN `+4/-4`、EN `+4/-4`。
- CN/EN 实际 SHA256 与修订记录一致：`e586b813…`、`a26f25fd…`。
- 合同差异仅落于授权锚点；附件 C 表体、三要件本体、守恒规则、门表、准则及判据正文未改。
- 差异面未触及 `v1.99`、门表、`schemas/`、157 fixtures、生产代码或 `tools/gates/**`；剩余文档同步位于 ADR、DEV_PLAN 与 P137 台账。
- C6 已明确禁止 R/C/L/T 证据互推、禁止迁移 identity/closure、L/T 恒 `unproven`，且未宣称等级升级或门解锁。
- EN 附件 C 注记及句号修复已落盘。
- 文件编码为 UTF-8 with BOM、LF；`git diff --check` 无输出。

## Section D
- I2-I5 的实现细节均未进入本契约修订期，仍应由后续接线或取证片完成。
- P136 plain-link 证据未外推为 L/T 槽证据；P138 接线、P139取证及真实断电验证均未在此片发生。
- `launch-identity`、`terminal-closure` 与未覆盖记录类仍保持独立证据要求。

## Section E
本次仅复核磁盘、完整差异、修订记录、停点裁定及既有评审原文，不写文件；I1 已闭合，I2-I5 均保持 Low 干预余量且无新契约内部矛盾或越界。

INDEPENDENT SCAN: PASS
```

> Registered outside the fence (per ⑦ r1 R1-02): both actual ⑥ outputs carry Section B findings yet their conclusion line says `INDEPENDENT SCAN: PASS`, a §7.2.2 / Annex B.6 output-contract deviation; the original is kept unchanged, **⑥ does not declare pass**, no extra round; the valid leads (I2…I5) are handed to P138 inputs and open risks, closed by ⑦.

## 7 Findings and disposition

| ID | Severity | Source | Disposition |
|---|---|---|---|
| F-1 | Low | ③ | changes 4/5 are semantic-equivalent compression; registered and accepted by ⑦ (predecessor of R1-01), non-blocking |
| F-2 | Low | ③ / ⑥ I1 / ⑤ R-3 / blind | C6 definition not closed; blind Medium triggered in-place fix (C6 definition extended to R/C and L/T); closed |
| F-3 | Low | ③ / ⑤ R-4 / ⑥ I2 | L/T protocol paragraph activation-condition note; to P138 input; also Neon N-2 added the activation premise |
| F-4 | Low | ③ / ⑤ R-5 / ⑥ I3 | prebuild-set field form; to P138 input |
| F-5 | Low | ③ | EN Annex C note missing period; fixed (same sentence, numstat unchanged) |
| F-6 | Low | ③ / ⑤ R-2 | A-1 authorization; explicitly ratified by ⑦ r1 (mechanical corollary of ruling a.1) |
| F-7 | Low | ③ / ⑤ R-6 / ⑥ I4 / Neon N-3 | same-directory coexistence read boundary; to P138 input; Neon N-3 added terminals discipline |
| R-1 | Low | ⑤ r1 | changes 4/5 compression; accepted by ⑦ |
| R-7 | Info | ⑤ r1 | R4 naming; report §7 states P136 evidence must not be extrapolated to L/T slot evidence |
| R-8 | Info | ⑤ r1 | ③ report first/last conclusion lines differ; transcribed as-is with closed-set last line `TEST: DONE` as formal conclusion |
| R-9 | Info | ⑤ r1 | L/T bracket definition unambiguous in context; no action |
| I-1…I-5 | Low | ⑥ r1/r2 | I1 closed (definition fix); I2…I5 to P138 input |
| R1-01 | Medium | ⑦ r1 | coverage boundary adds "judged separately per relevant record class"; closed at r2 |
| R1-02 | Medium | ⑦ r1 | ⑥ format deviation; registered outside the fence, ⑥ does not declare pass, closed by ⑦; no extra round |
| R1-03 | Low | ⑦ r1 | ③ formal conclusion is closed-set `TEST: DONE`; record wording corrected |
| R1-04 | Low | ⑦ r1 | GLM batch2/3 `startedAt` registered as-is, not fabricated (all other receipts carry exact times) |
| R1-05 | Low | ⑦ r1/r2 | F-3 / F-4 / F-7 explicitly to P138 inputs (revision record §5 + ledger P138 entry); closed at r3 |
| N-1 | Medium | Neon | Annex C single-slot state mapping; fixed |
| N-2 | Medium | Neon | Change 3 activation premise; fixed |
| N-3 | Medium | Neon / ⑦ r3 | launch/terminal scope qualification + terminals discipline; r3 wording fixed; 4th read `RE-REVIEW: PASS` |
| N-4 | Medium | Neon / ⑦ r3 | evidence-pack encoding normalized (at r4: 22 `.md` with BOM + LF, 14 `.json` without BOM + LF; final-pack encoding re-verified compliant); 4th read `RE-REVIEW: PASS` |
| N-5 | Low | Neon | preceding-clause reference, `measured payload size`, backtick alignment; fixed |
| N-6 | Low | Neon | trace anchor (P137, 2026-12-24, ADR-064) and three-class non-extrapolation; fixed |

- Residual open risks (to P138 / later slices): non-slot-path read boundary beyond C6 definition (old sentences not rewritten beyond Neon N-3); compatibility evolution of an old two-slot `prebuild-set.jsonl` (F-4); `launch-identity` / `terminal-closure` independent evidence uncovered; L/T always unproven; physical power loss, cross-platform, long-term durability outside premise P.
- Note (user stop-report ruling 3): the main controller's in-place fixes of N-3 / N-4 fall under stop-point-1 e "execution by the main controller, ⑧ gates", ruled compliant, no D; **the r3 fixes are provisional until the 4th read passes**.

## 8 Deviations / quota exception / ⑨ self-check

1. Deviation: none (R = 0, D = 0); technical consistency edits (A-1, C6 definition, per-record-class qualification, Neon N-1…N-6, r3 N-3) are each disclosed, reviewed by ⑤⑥⑦ and ratified/closed by ⑦.
2. Quota exception: ⑦ 4th read is a §1.7.4 five-element quota exception, in ADR-064 (4th same-class case, not a precedent, §7.5 revision-slice input).
3. ⑥ format deviation: registered outside the fence as-is, not declaring pass, no extra round (⑦ R1-02 disposition).
4. Bilingual self-check: CN/EN sentence-by-sentence equivalent, `git diff --numstat` each `+4/-4` (CONTRACTS); report pair strictly mirrored (line count, headings, `**`, `|`, blank lines, backticks equal); encoding UTF-8 with BOM + LF.
5. ⑨ readings: three scopes `TOTAL_FAIL=0` (tree / index changed=63; ci changed=4 pre-existing baseline); `SELFTEST: PASS 849/849`; G3(a) symmetric, G4a BOM+LF, G4b `unknown=[]`, G8-a/G8-b self-consistent; `go build/vet/test` 15 packages ok, contracts 4/4.

## 9 Gate results

| Item | Reading (time point) |
|---|---|
| Local validation | `go build ./...` / `go vet ./...` / `go test -count=1 ./...` all exit 0; 15 packages all `ok` (`internal/adapters` 257.408s); gofmt empty for repo Go files; logs `05-gates/local-validation.txt`, `05-gates/local-test.txt` |
| npm contracts | `node --test tools/contracts/contracts.test.js` exit 0; tests 4 / pass 4 / fail 0; `fixtureCount` 157 (unchanged); log `05-gates/local-contracts.txt` |
| gate selftest | `SELFTEST: PASS 849/849` (`05-gates/selftest-final.txt`) |
| Step-0 baseline | three scopes `TOTAL_FAIL=0` (index changed=0, tree changed=0, ci changed=4) |
| `tree` gate | `TOTAL_FAIL=0` (changed=63); G3(a) symmetric, G4a OK, G4b `unknown=[]`, G6-4 PASS, G7-a…G7-g PASS, G8-a/G8-b PASS, G9 PASS; log `05-gates/gate-final-tree.txt` |
| `index` gate | `TOTAL_FAIL=0` (changed=63, staged state before ⑩); same criteria PASS; log `05-gates/gate-final-index.txt` |
| `ci` gate | `TOTAL_FAIL=0` (changed=4, pre-existing baseline); log `05-gates/gate-final-ci.txt`; CI legs backfilled after authorized push (§12) |

## 10 ⑧c closeout

- Temp-file closed set = `tmp/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`; ⑧c cleared only that directory (step-0 artifacts already relocated into the evidence pack); `tmp/P135-S2-REAL-DISPATCH-PILOT/` and `tmp/gates-cache/` kept.
- After cleanup, a second read confirmed no residue; the pre-authorization recheck found one editor-buffer re-persisted file `build-manifest.mjs` (P70 precedent), deleted and re-read to confirm the three tmp top-level entries (`.gitkeep`, `gates-cache`, `P135-S2-REAL-DISPATCH-PILOT/`), registered as-is, no D.

## 11 Metering

- Probes 0; R = 0, D = 0; environment: Windows local, no VM, no proxy, no elevated leg.
- Review quotas: ① 1 (single case, no double dispatch) · ③ 1 · ⑤ 1+1 (2) · ⑥ 2/3 (two format deviations, not declaring pass) · blind 1 (counted separately +1) · ⑦ main 4 (within 1+2 quota + 4th-read quota exception) · ⑦ cross 1 · GLM 3 · ⑧ real dispatch.
- Dispatch receipts: `06-dispatch-receipts/` landed per dispatch (OB-161 six fields; GLM batch2/3 exact times unavailable and registered as-is).
- Submission authorization: stopped at ⑩ pending "2 commit + 2 push" authorization (main commit + §11.2 backfill if it happens, origin SSH only, never gitee; not executed in this slice).

## 12 Commit and CI (§12 backfill slot)

| Slot | Content |
|---|---|
| Commit / push | same-turn user authorization of 1 commit + 1 push (main commit): `78f8354..85fb0a1 main -> main`, origin (SSH) only, never gitee |
| Commit id | `85fb0a1` (message `feat: P137 L/T slot-durability contract amendment (S1)`, staged set 63 files) |
| CI run id | `51542083194` (head `85fb0a1`) |
| CI conclusion | **success**: Go windows-latest / Go ubuntu-latest both legs success (Candidate build / Candidate probe / Bootstrap and release evidence three legs skipped as expected); both legs 15 packages all `ok`, `FAIL github.com/...` count 0; package-level ok evidence: windows `internal/adapters 123.829s`, ubuntu `internal/adapters 16.955s`; both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=63`, `TOTAL_FAIL=0` |
| §11.2 backfill | docs-only backfill commit (message `docs: P137 closeout backfill CI evidence (§11.2)`), origin only; the backfill commit's CI run is observation-only and adds no further commit |
| §11.2 writeback check | Report pair: written back (§12 table fully filled + §10 records ⑧c editor-buffer re-persistence); ledger P137 section: written back (status row CI evidence + completion record backfill note); DEV_PLAN: not applicable (P137 entry tracks slice completion only, no commit/CI slot); ADR: not applicable (ADR-064 records project kickoff and stop-point ruling, no commit/CI slot) |

## 13 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① amendment proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | proposal done (S1 recommended) | `06-dispatch-receipts/01-design.json` |
| ③ contract fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | formal `TEST: DONE`; substance 7 Low | `06-dispatch-receipts/03-verify.json` |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 `PRE-REVIEW: PASS WITH FIXES` / r2 `PRE-REVIEW: PASS` | `06-dispatch-receipts/05-pre-review-r1.json` / `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | r1 / r2 `INDEPENDENT SCAN: PASS` (format deviation, not declaring pass) | `06-dispatch-receipts/06-independent-scan-r1.json` / `06-dispatch-receipts/06-independent-scan-r2.json` |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | 1 Medium + 1 Low | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ main | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | r1 / r2 / r3 `FINDINGS` / r4 `RE-REVIEW: PASS` (quota exception) | `06-dispatch-receipts/07-final-review-sol-r1.json` / `06-dispatch-receipts/07-re-review-sol-r2.json` / `06-dispatch-receipts/07-re-review-sol-r3.json` / `06-dispatch-receipts/07-re-review-sol-r4.json` |
| ⑦ cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (N-1…N-6 all fixed) | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch auxiliary | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1–3 done | `06-dispatch-receipts/06-glm-batch1.json` / `06-dispatch-receipts/06-glm-batch2.json` / `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧ documenter | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a read-only review (16 findings); ⑧b 1 Major closed + finalization | `06-dispatch-receipts/08-docs-a.json` / `06-dispatch-receipts/08-docs-b.json` |

> The ⑩ receipt mechanically reads the transcript and attaches raw stdout; this slice stops at ⑩ pending authorization (2 commit + 2 push, origin SSH only, never gitee).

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
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/00-briefing.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/03-verify/tester-report.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/03-tester-final-message.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-baseline-ci.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-baseline-index.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-baseline-tree.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/local-contracts.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/local-test.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/local-validation.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/selftest-baseline.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/selftest-final.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-re-review-sol-r4.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-glm/batch1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-glm/batch2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-glm/batch3.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/MANIFEST.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/freedom-list.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/input-list.md	repo
docs/validation/p137-s2-lt-durability-contract-amendment.md	repo
docs/validation/p137-s2-lt-durability-contract-amendment_EN.md	repo
```
