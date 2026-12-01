# P105 LEDGER-COLUMN-DRIFT-FIX — Ledger Table Column-Count Drift Repair Report

## 1. Conclusion Summary

This slice repaired the column-count drift of ledger tables with minimal line-scoped surgery: only separator rows, block boundaries, inline escaping and duplicated cells were touched, never the wording of a cell.

- Baseline reading: 100 hits = 15 on frozen artefacts + 85 on live documents; the live-document hits are spread across 27 documents.
- Post-repair rescan: 15 residues, all of them frozen artefacts; live-document residue is 0.

## 2. Repair Scope and RC Disposition Mapping

The baseline `docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/table-cols.csv` counts by CSV line numbers; the frozen column is disclosed only and never enters the repair set.

| Group | Total | Frozen | Live | Repair method | Acceptance |
|---|---|---|---|---|---|
| RC-1 | 55 | 7 | 48 | Drop the surplus delimiter cells of a separator row | Live-document rescan is zero |
| RC-2 | 8 | 0 | 8 | Drop the in-table block blank line and widen the short lead row | Live-document rescan is zero |
| RC-3 | 34 | 8 | 26 | Escape each bare inline pipe one by one | Byte-identical to the pre-change line after the inverse transform |
| RC-4 | 2 | 0 | 2 | Drop the duplicated trailing cell | Byte-identical after stripping pipes and whitespace |
| RC-5 | 1 | 0 | 1 | Insert a line break at the double pipe to split back into two records | Byte-identical after stripping pipes and whitespace |
| Total | 100 | 15 | 85 | — | — |

**The 9 vs 8 separator-row distinction**: the RC-1 root cause covers 9 separator rows, but only 8 of them sit on the live-document side — 2 each in `directive-carrier-adjust{,_EN}` and `gates-ci-perf{,_EN}`; the ninth belongs to the frozen artefact `docs/t027/CHECKLIST_v63_EN.md`, is left untouched by the frozen rule, and its 7 collateral rows are therefore one of the expected rescan residues.

The total row agrees with the per-file inventory: the 48 RC-1 collateral rows stay untouched on the live-document side, while 8 RC-2, 26 RC-3, 2 RC-4 and 1 RC-5 rows form the actual change surface.

## 3. Per-File Repair Inventory

The "Hit lines" column uses CSV line numbers; the "Change nature" column marks rows actually written as "edit" and rows cleared automatically by the restored block baseline as "collateral".

| File | Hit lines | RC | Repair method | Change nature |
|---|---|---|---|---|
| `docs/validation/directive-carrier-adjust.md` | 5,7–13,72,74–79 | RC-1 | At line numbers 6 and 73 drop one separator cell each (3 cells to 2 cells) | 2 edited + 15 collateral |
| `docs/validation/directive-carrier-adjust_EN.md` | same | RC-1 | same | same |
| `docs/validation/gates-ci-perf.md` | 9,11–13,19,21–24 | RC-1 | At line numbers 10 and 20 drop one separator cell each (4 cells to 3 cells) | 2 edited + 9 collateral |
| `docs/validation/gates-ci-perf_EN.md` | same | RC-1 | same | same |
| `docs/DELIVERY_DIRECTIVE.md` | 1008–1011 | RC-2 + RC-3 | RC-2 drops the in-table block blank line and widens the short lead row to 3 cells; RC-3 escapes the inline pipes of the OB-138 row | 3 edited (one of them a deletion) |
| `docs/DELIVERY_DIRECTIVE_EN.md` | same | RC-2 + RC-3 | same | same |
| `docs/RFC-proofrail-unattended-ai-engineering-product.md` | 1518,1519,1520 | RC-3 | Escape each pipe inside the code spans | 3 edited |
| `docs/t027/A6_PRE_ANALYSIS.md` | 28 | RC-3 | same | 1 edited |
| `docs/t027/B3A_RIG_DESIGN.md` | 128,225,284 | RC-3 | same; at line number 128 both pipes of the double pipe are escaped (includes the R-1 rework) | 3 edited |
| `docs/t027/B3B_DESIGN.md` | 224 | RC-3 | same | 1 edited |
| `docs/t027/REMAINING_SLICES.md` | 2664 | RC-3 | same | 1 edited |
| `docs/t027/REMAINING_SLICES_EN.md` | 2651 | RC-3 | same | 1 edited |
| `docs/validation/directive-boundary-clarify.md` | 218 | RC-3 | same | 1 edited |
| `docs/validation/directive-boundary-clarify_EN.md` | 218 | RC-3 | same | 1 edited |
| `docs/validation/directive-g9c.md` | 187 | RC-3 | same | 1 edited |
| `docs/validation/directive-g9c_EN.md` | 187 | RC-3 | same | 1 edited |
| `docs/validation/directive-gates-patch.md` | 218 | RC-3 | same | 1 edited |
| `docs/validation/directive-gates-patch_EN.md` | 218 | RC-3 | same | 1 edited |
| `docs/validation/ob-triage-assessment.md` | 69,70 | RC-3 | same | 2 edited |
| `docs/validation/ob-triage-assessment_EN.md` | 69,70 | RC-3 | same | 2 edited |
| `docs/validation/s0-spikes.md` | 30 | RC-3 | same; the `artifacts` fence is appended as well (F-6) | 1 edited + fence appended |
| `docs/validation/s0-spikes_EN.md` | 30 | RC-3 | same | same |
| `docs/validation/strategic-review-2026-11-02.md` | 163 | RC-3 | same | 1 edited |
| `docs/validation/strategic-review-2026-11-02_EN.md` | 163 | RC-3 | same | 1 edited |
| `docs/validation/agentrunner-prod-patch.md` | 26 | RC-4 | Drop the duplicated trailing cell (5 cells to 4 cells) | 1 edited |
| `docs/validation/agentrunner-prod-patch_EN.md` | 26 | RC-4 | same | 1 edited |
| `docs/t027/A6_PILOT_LAUNCH.md` | 269 | RC-5 | Insert a line break at the double pipe to split back into two records (M7 also gains the quotation marker, F-8) | 1 edited + 1 added |

The document count is the list above; live-document coverage is RC-1 4, RC-2 2, RC-3 20, RC-4 2, RC-5 1, whose de-duplicated union agrees with the total row.

## 4. Verbatim Preservation and Mechanical Checks

- Class A (escape): after the inverse transform (removing the inserted escape backslash) all 26 class-A lines are byte-identical to the same anchored line of `git show HEAD:<path>`, 26/26 equal.
- Class C (normalisation): the differences sit only on separator cells, block boundaries, the duplicated trailing cell and the split point; after stripping pipes and whitespace the line is byte-identical to the pre-change line.
- RC-4 duplicated trailing cell: the removed cell text repeats the preceding cell of the same row, so the row semantics are unchanged.
- RC-5 split equivalence: joining the two halves back into one line and restoring the single separator yields a byte-identical pre-change line.
- Double-pipe residue: the added lines of `git diff -U0 -- '*.md'` carry no unescaped double-pipe splice.
- Frozen artefacts untouched: `git diff` prints nothing for `docs/t027/CHECKLIST_v5*.md` and `docs/t027/CHECKLIST_v63_EN.md`.
- Encoding: every changed `.md` is UTF-8 with BOM + LF, with 0 violations.

## 5. Non-Pipe Changes and Deviations

Apart from the pipe-related bytes this slice has only the three non-pipe change or deviation entries below; every other change belongs to class A escaping or class C normalisation.

| Id | Fact | Basis | Out of scope | User confirmation |
|---|---|---|---|---|
| R-1 | In `docs/t027/B3A_RIG_DESIGN.md` at line number 128 the first pass escaped only one pipe of the double pipe; ③ rework escaped both. | The ③ mechanical check agrees with the ⑥ section C item 5 record. | No, it is a rework inside the repair set. | No confirmation needed; R count = 1. |
| F-6 | An `artifacts` fence is appended at the end of `docs/validation/s0-spikes{,_EN}.md`; append only, existing bytes untouched, declaring its own path. | Gate G7-a requires every touched `docs/validation/*.md` to carry an artifacts fence. | No, it is a structural gate duty with zero semantic change. | Registered as F-6 in the freedom list; no separate confirmation needed. |
| F-8 | The RC-5 split row M7 of `docs/t027/A6_PILOT_LAUNCH.md` gains the quotation marker, a non-pipe byte change on a historical line. | That row is a historical quotation; the whitelist channel is closed by the boundary and rewording is forbidden by verbatim preservation. | Yes, it is an authorised exception to the verbatim-preservation rule. | The controller decided autonomously while the user was offline and obtained the user's confirmation afterwards; this must not be treated as a precedent. |

**Mechanism attribution**: the line-level quotation exclusion marker is an existing implementation-layer mechanism (`g6.js`), not an exemption channel written into §6.3 (that text names only the whitelist and the `sixstage` fence); this slice used it to clear the two historical quotations under G6-4, so it is registered as an out-of-scope change rather than as a compliant repair.

Deviation counts: R = 1, D = 1; D-1 is an executing role writing a `git status` capture to the `tmp/` root (`p105-status.txt`), deleted with a readback during ⑧c and never staged.

## 6. Review Chain Record

- ⑤ Pre-review: `PRE-REVIEW: PASS WITH FIXES`; 0 findings at Medium or above, 3 Low findings disposed.
- ⑥ Independent scan: `INDEPENDENT SCAN: PASS`; the verbatim text is in the fence below.
- ⑦ Final review: `FINAL REVIEW: PASS WITH FIXES`; the only Low is the ⑧a G5(d) closure duty, discharged by the §9 artefact list.

The fence below is the verbatim ⑥ transcript, including both conclusion lines (the v1.48 rule allows this positional pair).

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无

## Section C
1. 逐字保全：`impl.diff` 中 26 条 RC-3 行仅插入转义反斜杠；RC-1、RC-2、RC-4 分别仅删分隔格、动块边界或删重复末格。B3A 双竖线已为 `\|\|`。A6 的 RC-5 只拆为 M6/M7，并在 M7 增加已登记的「（引文）」门禁标记；依据是该行实际为历史引文，且 G6-4 明确将此标记设为不判，引文义务无其余可行解。
2. RC 映射：战略口径与重扫一致——`rescan.csv` 剩余恰 15 条冻结快照、活文档零残留；`impl.numstat` 的改动亦未落在 56 条连带行。
3. 边界：27 个已跟踪修改文件无 `tools/gates/**`、`internal/**`、`schemas/`、fixtures、workflows、冻结快照命中；P105 证据包是新建未跟踪包，不是既有证据树载荷修改。
4. 双语：11 对 CN/EN 文件逐处 numstat 与形状对称；另外 5 份单语文件为 RFC、A6_PRE、B3A、B3B、A6_PILOT，无一侧漏改误判。
5. 登记：基线 R=0/D=0，自由度清单如实记录 F-6、F-7、F-8；R=1 为已整改的 B3A 首轮仅转义 1 根，当前磁盘为两根均转义；D=0 无临时件偏离。
6. 门禁：`TOTAL_FAIL=1`，唯一 FAIL 为 G5(d)。判据仅在报告存在时要求变更集为声明集子集；P105 报告对尚未生成、⑧a 尚未落盘并声明 artifacts，因此红色为阶段顺序产物。报告落盘后声明 27 个路径且不漏改即应转绿，`SELFTEST` 与其余门禁均未暴露实现缺陷。

## Section D
- 若任一 A 行逆转义后与 `git show HEAD:<file>` 不等，或 C/RC-4 的差异含文本改写，即推翻逐字保全结论。
- 若重扫活文档残留非 0、冻结件之外出现漂移，或冻结快照出现字节 diff，即推翻 RC 映射结论。
- 若受保护目录或冻结快照进入修改集，即推翻边界结论。
- 若任一 CN/EN 成对文件 numstat、形状或锚点不对称，即推翻双语结论。
- 若发现未登记偏离，或 F-8 被裁定为不允许的例外，或 R/D 计数与事实不符，即推翻登记结论。
- 若 P105 报告落盘并声明完整后 G5(d) 仍命中新路径，或恢复报告后仍为实现阶段恒红，即推翻阶段性解释。

## Section E
无法验证最终 CI、提交后暂存状态以及用户是否对 F-8 的引文标记例外另行裁定；已验证的是当前磁盘、`git show HEAD` 的关键锚点、重扫快照和 gate 快照。
若撤销引文标记后 G6-4 可转绿且不需改文字，或用户明确禁止该例外，则仍需重估逐字保全结论；若证明仍漏改活文档、受保护边界被触碰、双语一侧漏改或最终 G5(d) 非阶段性红，PASS 即被推翻。

INDEPENDENT SCAN: PASS
```

## 7. Mechanical Readings

- Rescan: the P104 scanner is replayed over `docs`; 15 residues remain, all of them frozen artefacts, and live-document residue is 0.
- Gate: `node tools/gates/gate.js --all --skip-base` re-run after the authorised staging prints `TOTAL_FAIL=0` on both the tree and index scopes (G7-b turns green with staging; G5(d) is cleared by the §9 artefact list).
- Selftest: `SELFTEST: PASS 820/820`.
- Bilingual: the six CN/EN shapes (lines, heading positions, bold, pipes, blank lines, backticks) are all equal.
- numstat: the two sides of `REMAINING_SLICES{,_EN}` are symmetric in additions and deletions.
- ⑨ readings: the tree gate, SELFTEST and the rescan are the three readings; the `index` and `ci` legs are supplied by the commit and CI after the ⑩ authorisation.

## 8. ⑧a Self-Check

- ① Cost table mechanical audit: none; credits are metered on the operator side; this slice has no paid-call metering requirement.
- ② "Disposed" anchors: L-1 = the artifacts fence at `docs/validation/s0-spikes.md:76` (same line number in `_EN`); L-2 = the quotation marker at `docs/t027/A6_PILOT_LAUNCH.md:270`.
- ③ Stale-wording grep: `Select-String -Pattern '36 份'` over the report pair returns 0 hits.
- ④ Info and Low placement per round: the Info and Low items of ⑥ and ⑦ are checked one by one against §4 and §5 of this report, with 0 gaps.

## 9. Artefact List

The list below gives one repository-relative path and its disposition per line; `repo` means it lands with this change set.

```artifacts
docs/validation/directive-carrier-adjust.md	repo
docs/validation/directive-carrier-adjust_EN.md	repo
docs/validation/gates-ci-perf.md	repo
docs/validation/gates-ci-perf_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/RFC-proofrail-unattended-ai-engineering-product.md	repo
docs/t027/A6_PRE_ANALYSIS.md	repo
docs/t027/B3A_RIG_DESIGN.md	repo
docs/t027/B3B_DESIGN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/directive-boundary-clarify.md	repo
docs/validation/directive-boundary-clarify_EN.md	repo
docs/validation/directive-g9c.md	repo
docs/validation/directive-g9c_EN.md	repo
docs/validation/directive-gates-patch.md	repo
docs/validation/directive-gates-patch_EN.md	repo
docs/validation/ob-triage-assessment.md	repo
docs/validation/ob-triage-assessment_EN.md	repo
docs/validation/s0-spikes.md	repo
docs/validation/s0-spikes_EN.md	repo
docs/validation/strategic-review-2026-11-02.md	repo
docs/validation/strategic-review-2026-11-02_EN.md	repo
docs/validation/agentrunner-prod-patch.md	repo
docs/validation/agentrunner-prod-patch_EN.md	repo
docs/t027/A6_PILOT_LAUNCH.md	repo
docs/validation/ledger-column-drift-fix.md	repo
docs/validation/ledger-column-drift-fix_EN.md	repo
docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/00-briefing.md	repo
docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/input-list.md	repo
docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/freedom-list.md	repo
docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/01-arch/01-arch-design.md	repo
docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/02-stop1-candidates.md	repo
docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/MANIFEST.md	repo
docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/SHA256SUMS.txt	repo
```

## 10. Commit and CI

- Main commit: `a9bea93` (36 paths, +940/−45; message = `docs: reshape the live-document table column drift (P105 ledger-column-drift-fix, v1.90)`), pushed to `origin/main` (`733d3c5..a9bea93`, SSH, no gitee).
- CI: run `46608115892` (head `a9bea93`, first attempt) green on both legs (Go ubuntu-latest / Go windows-latest); the Gates step logs of both legs show `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=36` and `TOTAL_FAIL=0`.
- This section is added by the docs-only backfill commit after the double-green CI (§11.2); that backfill commit's own run is observational only and gets no further commit.
