# P100 — Gate-entry hygiene and table-structure fixes (tooling slice)

> Slice: `GATES-HYGIENE` (P100); tier `[SLICE]`; size M. Date: 2026-11-29. Kickoff HEAD = `851fbe2`; directive v1.84 → **v1.85** (upgraded in this slice). Lead = `DeepSeek V4.1 Flash (deepseek)` High. This report is the CN authoritative version and `_EN` is its strict positional mirror.
> Sources of truth: `tools/gates/gate.js`, `tools/gates/selftest.js`, `docs/DELIVERY_DIRECTIVE.md` §6.1 / §6.3 / §12.4, `docs/t027/REMAINING_SLICES.md` known defects table.
> Encoding: UTF-8 with BOM + LF.

## 1. Change summary

- Three deliverables: (1) OB-105 fix (`--list` drops the hand-appended `base` row so the entry self-description matches entry behavior); (2) two real table-structure defect fixes (pipe escaping on the footnote line, the DR-9 row completed to five cells with the evidence cell left empty); (3) G1-a table-structure criterion coverage-blind-spot assessment (the blind spot holds; registered as an in-cell note on the OB-105 disposition cell).
- Alongside: step 0 completed the OB-148 registration (`spawnGit` silent stderr; 26th deferral); the ledger gained a P100 block; the directive was raised to MINOR v1.85.
- All five stop-1 rulings (2026-11-29) were adopted: fix option A / assertions include T169 (SELFTEST 806 → 810) / table fix per the ① plan (4th cell left empty) / blind-spot registration as an in-cell note with no OB-149 / raise to MINOR v1.85.
- Behavioral change is limited to two intentional spots: `--list` drops from 19 items to 18 (the base row is removed); the `--check=base` error enumeration no longer shows a base row (the criterion bodies, the `--all` path and the base execution scope are unchanged).

## 2. Execution pipeline

| Stage | Role / carrier | Status | Note |
|---|---|---|---|
| Step 0 | Lead | Done | all anchors match; OB-148 registered; P100 block added |
| ① Design | `deep-reasoner` + `DeepSeek V4 Pro` | Done | three candidates → A recommended; A/B plan; T166–T169 draft |
| ② Implement | `prfrail-implementer` + `DeepSeek V4.1 Flash` | Done | criterion entry + assertions + bilingual docs |
| ③ Verify | `prfrail-tester` + `DeepSeek V4.1 Flash` | Done | `TEST: PASS` (3 Low) |
| ④ Gates | Lead | Done | three scopes `TOTAL_FAIL=0`; SELFTEST 810/810 |
| ⑤ Pre-review | `deep-reasoner` + `DeepSeek V4 Pro` | Done | `PRE-REVIEW: PASS` (0 findings) |
| ⑥ Scan | `independent-reviewer` + `MAI Code 2 Flash` | Done | `INDEPENDENT SCAN: PASS` (0 findings) |
| ⑦ Final review | `independent-reviewer` + `GPT-5.3-Codex` | Done | `FINAL REVIEW: PASS` (0 findings, no re-review) |
| ⑧a Report | Lead | Done | this report pair |
| ⑨ Verify | Lead | Done | three scopes + SELFTEST, see §5 |
| ⑧b / ⑧c / ⑩ | Lead | Done | commit `41c4eaa` pushed to origin; CI both legs success |

## 3. Three deliverables and results

### 3.1 OB-105: entry self-description matches entry behavior

- Defect: `listCriteria()` hand-appended a `base` note line while `main()`'s `--check` only accepts `CRITERIA` keys ⇒ `--list` advertised 19 items but `--check=base` reported `unknown criterion id: base` (exit code 2), so self-description contradicted behavior.
- Fix (ruling A): delete that hand-appended line so `--list` lists only the 18 `CRITERIA` keys; the unknown-id error enumeration shares the same source as `--list` and therefore follows automatically.
- Unchanged: `base` still runs on the `--all` (without `--skip-base`) path and the §6.1 base scope is untouched; the `listCriteria` export surface is unchanged.
- Guards: T166 (`--list` set equals the `CRITERIA` set with no base), T167 (every key is selectable and never exit code 2), T168 (`--check=base` gives exit code 2 with no base row in the enumeration), T169 (the error enumeration is byte-equal to `--list`).

### 3.2 Two table-structure fixes

- Footnote line: the bare pipe in `-Force | Measure-Object` made the Markdown table gain one cell ⇒ escaped to `\|`; one spot each in CN/EN, and reversing the escape reproduces HEAD byte for byte.
- DR-9 row: it had three cells (id + carrier + everything else crammed into one), misaligned with the five-column header ⇒ a single ` | | ` was inserted after `暴露。` / `full chain.`, leaving the evidence cell empty and yielding five cells; after removing pipes and whitespace the content is byte-equal to HEAD (CN 603 / EN 1086).
- Note: of the two cut points in the ① plan the first was a no-op (the old row already carried a separator) and only the second insertion took effect; the result matches the ruling "five cells, 4th cell empty" (see §8).

### 3.3 G1-a table-structure criterion coverage-blind-spot assessment

- Verdict: the blind spot holds, with three causes: (1) G1-a's scope only judges lines changed by the current slice, so historical rows are out of view; (2) the form check runs after unescaping, so bare and escaped pipes look identical; (3) column-count comparison was never scripted, so a five-column header paired with three-cell data rows goes unnoticed.
- Disposition: registered per the ruling as an in-cell note on the OB-105 disposition cell together with the suggested slice name `GATES-G1A-COLUMN-COUNT`; no OB-149 is opened.

### 3.4 OB-148 registration

- `spawnGit` silently swallowing stderr (missing diagnostics when the git child process fails) was registered as OB-148 with initial status "Observing", all four elements present and marked "must not serve as precedent"; the pilot rollback path stays deferred, making this the 26th deferral.

## 4. Review chain

- ⑤ Pre-review (`deep-reasoner` + `DeepSeek V4 Pro`): `PRE-REVIEW: PASS`, 0 findings; the three Lows from ③ were independently recomputed and confirmed real yet none requires remediation in this slice.
- ⑥ Independent scan (`independent-reviewer` + `MAI Code 2 Flash`): `INDEPENDENT SCAN: PASS`, 0 findings; it explicitly states `--selftest` was not run, so 810/810 rests on the self-evidence of ②③④.
- ⑦ Final review (`independent-reviewer` + `GPT-5.3-Codex`): r1 `FINAL REVIEW: PASS`, 0 findings, no re-review triggered (the M-tier 1+2 quota used only the first final round); its independent hash recomputation found "after vs before-replay differ in two files only".
- All three raw texts are archived verbatim as `04-reviews/05-pre-review.txt`, `04-reviews/06-scan.txt` and `04-reviews/07-final-r1.txt`.

## 5. Gate readings

| Item | Reading | Command |
|---|---|---|
| SELFTEST | `PASS 810/810` (+4 assertions this slice) | `node tools/gates/gate.js --selftest` |
| Three scopes | index / tree / ci all `TOTAL_FAIL=0` | `gate.js --all --skip-base` plus `--scope=index` and the other two forms |
| Table fidelity | footnote line reverses to HEAD byte for byte; DR-9 gives 603/603 and 1086/1086 after removing pipes and whitespace | in-slice script (removed at ⑧c, recomputable caliber) |
| Bilingual delta symmetry | DD 5/3 and 5/3; REM 23/1 and 23/1 | `git diff --cached --numstat` |
| A/B sole difference surface | after vs before-replay differ in `b5-list.txt` and `b5-check-base.stderr.txt` only | hash comparison under `05-ab/` (scripts archived alongside) |
| CI both legs | `success`; both legs `SELFTEST: PASS 810/810`, `changed=25`, `TOTAL_FAIL=0` | run `46198884143` (head `41c4eaa`) |

## 6. Raw review verdicts

- This block quotes ⑥'s Section A–E and verdict line verbatim; ⑤ and ⑦ reported `PRE-REVIEW: PASS` and `FINAL REVIEW: PASS` respectively, and their full texts live in the same-named archives under `04-reviews/`.

```sixstage
## Section A

审查暂存变更集、方案书/停点裁定、判据本体及保护边界；未执行写操作。

## Section B

(no findings)

## Section C

- `tools/gates/gate.js` [line216]：仅删除手工 `base` 行并补注释，差异为 `4+/1-`，无判据逻辑分支改动；API 实测 `18` 键、无 `base`，`--check=base` code=2、枚举字节一致。
- `tools/gates/selftest.js` [line8352]：仅新增 T166–T169，差异 `60+/0-`，既有断言无改动。
- 表格：C.0al CN/EN 在 line2330 完成管道转义，归一化逐字相等；DR-9 CN/EN 从三格修为五格，第 4 格为空，归一化逐字相等。
- 台账：v1.85 [line132]、OB-105 [line1225]、OB-148 [line1268] 声明与事实一致；G6-6 状态词分别为已处置与已裁决，镜像闭集一致。
- 边界：`internal/**`、CI、CONTRACTS、schema、fixtures、workflows、`tools/gates/lib/**` 均无暂存差异。

## Section D

- `git diff HEAD` 与 `git show HEAD:` 逐一复核 gate/selftest 与四份文档。
- 直接调用 gate API 机械复核 18 键、`base` 不可选及两枚举表逐字相等。
- 对目标行剔除管道与空白或规范化转义后逐字比较。
- `git diff --cached --name-only` 及判据目录差异核验边界。

## Section E

未运行 `--selftest`，因此未机械复核运行时 806→810 及全部 T167；仓外脚本对 `--list` 输出的依赖无法枚举核验。若出现 protected 目录差异、目标行归一化不等、T166–T169 失败或第 19 项外部依赖证据，即可推翻当前结论。

INDEPENDENT SCAN: PASS
```

## 7. Cost and metering

- ① 1 run (`DeepSeek V4 Pro`); ② 1 run (`prfrail-implementer` + `DeepSeek V4.1 Flash`); ③ 1 run (`prfrail-tester` + `DeepSeek V4.1 Flash`); ⑤ 1 run (within 1+1); ⑥ 1/3 (`MAI Code 2 Flash`); ⑦ 1/3 (first final round already PASS within the M-tier 1+2).
- Batch helper GLM-5.3-Flash 2 passes (modelId `glm-5.3-flash`, serial): the first checked the version number, ledger counts, numstat, bilingual shape, evidence-pack self-consistency and the two literal rules; the second checked the A/B evidence chain and the three Lows from ③.
- R = 0, D = 0 (no rework or deviation counter entries inside this slice; the entries below are not counted as D).

## 8. Deviations and anomalies

- D-1 (②, registered honestly): the first cut point on the DR-9 row was a no-op (the old row already carried a separator) and only the second insertion took effect; the five-cell result with an empty evidence cell matches the ruling, while the plan wording drifted from the actual cut point.
- D-2 (②, registered honestly): the v1.85 entry wording was adjusted three times under gate pressure (to avoid expiring literals and bare pipes) without semantic change.
- D-3 (②, registered honestly): the EN disposition word moved from the draft `Disposed` to the closed-set word `Resolved`.
- D-4 (②, registered honestly): a third capture group `before-replay` (old code × current tree) was added, because tree-scope criteria vary with the change set and a `before` comparison alone cannot isolate the code variable.
- D-5 (③, registered honestly): the "net whitespace difference 4/3" noted in the ③ report measures 3/2; the conclusion that equality holds after removing pipes and whitespace is unaffected and the archived text is not edited.
- Observation O-1 (pre-existing, not introduced here): the `REMAINING_SLICES` CN/EN pair carries a baseline shape gap (line counts and emphasis markers, among others) whose delta is unrelated to this slice's increment; the DD pair matches on all six shape measures.

## 9. Explicitly not done

- No change to criterion bodies (`tools/gates/lib/**`), `internal/**`, `ci.yml`, CONTRACTS, schema, fixtures, workflows, the G5-b closed set or the ADR register.
- No OB-149 opened; no other non-terminal OB advanced; the 27th pilot deferral is left to the next slice's step 0.
- gitee untouched; the readings for commit `41c4eaa` and CI run `46198884143` are in §2 and §5.

## 10. artifacts

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/00-briefing.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/01-arch/01-arch-design.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/02-impl-report.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/03-ruling-stop1.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/03-test-report.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/05-pre-review.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/06-scan.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/ab-report.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/capture.js	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/compare.js	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/proof.js	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/proof.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/MANIFEST.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/SHA256SUMS.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/freedom-list.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/input-list.md	repo
docs/validation/gates-hygiene.md	repo
docs/validation/gates-hygiene_EN.md	repo
tools/gates/gate.js	repo
tools/gates/selftest.js	repo
```
