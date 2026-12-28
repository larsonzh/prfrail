**GLM-BATCH2: FINDINGS**

## Findings

| ID | Sev | Location | Issue | Closure |
|---|---|---|---|---|
| M-1 | Medium | `docs/validation/p145-s2-cost-ledger-persistence_EN.md` L5 | EN mirror self-description inverted: reads "this file (CN authoritative) and `docs/validation/p145-s2-cost-ledger-persistence_EN.md` (EN mirror…)" — the EN file claims CN-authoritative status for itself and names itself as the mirror (classic 1:1 header-translation trap; CN L5 「本件（CN 权威）与 …_EN.md（EN 镜像…）」 is correct only for the CN side). Only occurrence of "authoritative" outside L56 (pair-level, correct). | ⑧a/⑧b controller rewrites EN L5 to "this file (EN mirror, line-for-line same shape) and `docs/validation/p145-s2-cost-ledger-persistence.md` (CN authoritative)." preserving line shape (bold 0 / backticks 2 / pipes 0). CN side unchanged; no gate impact (G2/G3(a.1)/G7-f unaffected). |
| L-1 | Low | `docs/t027/REMAINING_SLICES_EN.md` added stop-point-1 row (EN line 3764, c-clause) | CN circled `⑦ 全清单` rendered as "§7 full list" — circled-number symbol form not preserved (mirror discipline: 圈号 ①–⑩ must not be re-formed). No numeric drift (7 = ⑦). All other circled symbols in the same line are preserved (e.g., "⑦ locked review"). | Controller checks the original kickoff wording; align EN to `⑦` (keep shape). If the CN transcription itself deviates from the kickoff original, hand to batch3 (ledger-consistency scope). |

## Brief metrics

**1. Report pair (`p145-s2-cost-ledger-persistence{,_EN}.md`)**
- Line count CN 396 = EN 396; headings 30 = 30; **per-line structural shape mismatch 0/396** (heading level+number, pipe count, bold `**`, backticks, list marker, blockquote, blank-line pattern, fence info strings all equal at every line).
- Fact-diff adjudication: 72 lines with token-only diffs — all benign (EN sentence-final ASCII `.` where CN uses `。`; CJK-adjacent `/` rendered as EN ASCII compounds: `VM/代理`→`VM/proxy`, `路径/别名`→`path/alias`, `硬链接/类型`→`hard-link/type`, `读写/锁`→`read/write/lock`); 3 lines with digit diffs — all same-fact numeral renderings: L20 `§九`→`§9`; L88 `§十一`→`§11`, `§十三.4`→`§13.4`; L230 `两`→`2`. No numeric/date/path drift.

**2. `sixstage` fences** — PASS: exactly 1 fence per report, both closed; sections A–E exactly once in order; conclusion `INDEPENDENT SCAN: FINDINGS` = block-final **and** first nonblank after Section A (both); no `HIGH`/`MEDIUM` in fence; **CN fence body == EN fence body == `06-independent-scan-r3.md` body (`## Section A` → final conclusion, 31 lines) byte-identical after BOM strip**; severity markers normalized (`High`/`High`/`Medium` in Section B; header "2 High + 1 Medium").

**3. `artifacts` fences** — PASS: CN == EN byte-identical; 94 rows, each `<path>`+TAB+`repo` (0 malformed); 94/94 paths exist on disk; declared set == `git status -uall` non-tmp change set (94/94; 0 missing, 0 extra — report pair, 13 code files, 6 doc-pair files, 73 evidence paths incl. MANIFEST/SHA256SUMS). Future `06-glm/*`/`08-docs-*.json` correctly absent (declared 草稿后).

**4. G2 placeholders** — 0 hits on added lines of report pair (sixstage fence exempted), ledger P145 pair, ADR pair, DEV_PLAN pair.

**5. Encoding & symmetry** — PASS: all 9 touched `.md` = BOM + LF (CRLF=0). numstat: ADR `+1/-0`‖`+1/-0`; DEV_PLAN `+1/-0`‖`+1/-0`; REMAINING `+29/-0`‖`+29/-0`; report pair 396‖396. REMAINING added-line parity: 29‖29 with 0 structural mismatch; 7 digit diffs adjudicated benign (`§四/§六`→`§4/§6` ×2 lines, `〇.5`→`§0.5` ×2, `第 2 次`→"the second", `§九`→`§9`, EN "rule 1+4" explicitation where CN 另裁). ADR-071 row: pipes 5/5, backticks 42/42, bold 12/12, digits equal (§九→§9 only). DEV_PLAN row: pipes 0/0, backticks 4/4, bold 0/0, digits identical.

**6. G3/G4b/G6-4 risks** — G4b: added CJK 595 chars; corpus 2391 HEAD `.md` (1537 unique CJK) + whitelist ⇒ **unknown = []** (clean). G6-4 expiring literals: 0 hits (`NN 行`/`NN 个文件`/`共 NN`/ratio absent from added lines). Bare verdict/problem phrases: 0 hits. No whitelist expansion needed.

Read-only compliance: no repo file edited/staged/committed/pushed. Verification scripts + outputs kept under `tmp/P145-S2-COST-LEDGER-PERSISTENCE/` (`glm-batch2-verify2/3.js`, `glm-batch2-tokdiff.js`, `glm-batch2-final.js` + outputs; append-only per ⑧c discipline).
