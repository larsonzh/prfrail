# P101 — OB-53 / OB-135 governance merge closeout (governance slice)

> Slice: `DIRECTIVE-OB53-OB135-SWEEP` (P101); tier `[SLICE]`; size M; governance slice (three-in-one closeout). Date: 2026-11-29. Kickoff HEAD = `c994087`; directive v1.85 → **v1.86** (MINOR, raised in this slice). Lead = `DeepSeek V4.1 Flash (deepseek)` High. This report is the CN authoritative version and `_EN` is its strict positional mirror.
> Sources of truth: `docs/DELIVERY_DIRECTIVE.md` §2.4 / §5.1 / §5.2 / §7.5 / §12.4, `docs/CONTRACTS.md`, `internal/adapters/ai_probe_copilot_executor.go`, `docs/t027/REMAINING_SLICES.md`.
> Encoding: UTF-8 with BOM + LF. R = 0, D = 1 (temp artifact); probes 0.

## 1. Change summary

- Four rulings landed at once: a cost-cap re-estimate with zero numeric change; b `model: "auto"` ban adopting narrow option C; c OB-135 exclusion domain not widened; d directive raised to MINOR v1.86.
- Behavior surface: `case "--model"` in `internal/adapters/ai_probe_copilot_executor.go` now rejects `auto` before the character-class check (`strings.TrimSpace` + `strings.EqualFold`), and host-auth `auto` is banned as well, which is a **behavioral semantic change**.
- Documentation surface: the §2.4 ban sentence (with its execution boundary), one contract-first sentence in `docs/CONTRACTS.md` + `_EN` mirror, OB-53 / OB-135 disposition cells flipped to "Resolved", the §0.3 row, appendix C.0bg, and the ledger P101 block.
- Test surface: two new Go tests at value level and launch-spec level; the mutation-falsifiability experiment holds (deleting the guard turns the target tests red, and restoring yields the same SHA256 and turns them green).
- Step 0: the ledger P101 block moved from "⬜ Not started" to "🔄 In progress"; §12.4 registered OB-149 (the 27th deferral independent slot); the evidence pack was established.
- Untouched surface: §5.1 body, §7.5 numbers, §5.2 matrix, §2.2 roster, §6.3 criterion bodies, the G5-b closed set, `chain.schema.json`, `tools/gates/**`, `ci.yml`.

## 2. Execution pipeline

| Stage | Role / carrier | Status | Note |
|---|---|---|---|
| Step 0 | Lead | Done | ledger P101 block flipped to In progress; OB-149 registered; evidence pack established |
| ① Design | `deep-reasoner` + `DeepSeek V4 Pro` | Done | 6,688-character design; four ruling candidates |
| ② Implement | `prfrail-implementer` + `DeepSeek V4.1 Flash` | Done | directive / contracts / ledger / executor / tests |
| ③ Verify | `prfrail-tester` + `DeepSeek V4.1 Flash` | Done | `TEST: PASS` (Low 4) |
| ④ Gates | Lead | Done | three scopes `TOTAL_FAIL=0`; `SELFTEST: PASS 810/810` |
| ⑤ Pre-review | `deep-reasoner` + `DeepSeek V4 Pro` | Done | `PRE-REVIEW: PASS WITH FIXES` (Low 6, 0 Medium+) |
| ⑥ Scan r1 | `independent-reviewer` + `MAI Code 2 Flash` | Done | `INDEPENDENT SCAN: FINDINGS` (Medium 2) |
| ⑥ Scan r2 | `independent-reviewer` + `MAI Code 2 Flash` | Done | `INDEPENDENT SCAN: PASS` (0 findings) |
| ⑦ Final r1 | `independent-reviewer` + `GPT-5.3-Codex` | Done | `FINAL REVIEW: PASS` (0 findings) |
| ⑧a Report | `prfrail-documenter` + `DeepSeek V4.1 Flash` | Done | this report pair |

## 3. The four rulings as landed

### 3.1 a: cost-cap re-estimate (zero numeric change)

- Verdict: "no numeric revision needed" accepted; no unit price or cap is touched.
- The §7.5 tier-priced notes keep the P98 correction based on the 2026-11-28 operator UI reading; this slice has no new readings and estimates nothing.
- The "cost-gradient hint" line is retained with the note "no new readings; revise under §1.7.2 at the next reading"; the reference label resolves to the tier-decision rules block in §7.5 as read.
- The OB-53 disposition cell is flipped to "Resolved (P101)" with all four elements present.

### 3.2 b: `model: "auto"` ban (narrow option C)

- Directive: §2.4 gains the ban sentence — the chain-config `ai.profiles[].model` must not take `"auto"`; the host-auth path is equally covered, operators must always pin the model explicitly, and the **behavioral semantic change** is stated.
- Code: `case "--model"` first rejects via `strings.EqualFold(strings.TrimSpace(value), "auto")` and only then runs the existing character-class check; the rejection reason is an unpinned model value.
- Contract: one sentence at `docs/CONTRACTS.md:222` + `_EN` mirror (`docs/CONTRACTS_EN.md:216`), stating that the static profile validator does not reject the value and that the rejection point is the probe argv layer.
- Tests: `TestCopilotCLIProbeRejectsAutoModel` and `TestCopilotCLIProbeLaunchSpecRejectsAutoModel`.
- Boundary: only the argv layer changes; the static validator and `chain.schema.json` are untouched.

### 3.3 c: OB-135 exclusion domain (not widened)

- Ruling: not widened; the exclusion domain keeps its original text.
- The §5.1 body is unchanged and byte-identical to HEAD.
- The disposition cell is flipped to "Resolved (P101, not widened)" with the four elements and the "must not serve as precedent" note.
- G9 is not implicated: the two domains are uncoupled and the criterion caliber is untouched.

### 3.4 d: OB-149 / OB-150 and the version package

- Version: v1.85 → v1.86 (MINOR); header version line + new §0.3 row + appendix C.0bg.
- The §0.3 row carries seven elements: ban sentence / argv fail-closed / CONTRACTS sync / OB-53 / OB-135 / appendix C / OB-150.
- OB-149: the 27th deferral independent slot, "Adjudicated" (four elements) with the "must not serve as precedent" note.
- OB-150: the out-of-scope surface from ⑥ r1 M-2, registered independently with status "Pending discussion" (four elements).
- In-flight slice affected: P101.

## 4. Review chain

- ① `deep-reasoner` + `DeepSeek V4 Pro`, 1 run: the 6,688-character design with four candidates submitted at stop point 1.
- ② `prfrail-implementer` + `DeepSeek V4.1 Flash`, 1 run: every authorized change landed with no functional deviation.
- ③ `prfrail-tester` + `DeepSeek V4.1 Flash`, 1 run: `TEST: PASS`, Low 4; mutation falsifiability holds — deleting the guard turns `TestCopilotCLIProbeRejectsAutoModel` red, and restoring yields the same SHA256 and turns it green.
- ⑤ `deep-reasoner` + `DeepSeek V4 Pro`, 1 run (1/1): `PRE-REVIEW: PASS WITH FIXES`, Low 6, 0 Medium+.
- ⑥ `independent-reviewer` + `MAI Code 2 Flash`, 2/3: r1 `INDEPENDENT SCAN: FINDINGS` (Medium 2), where M-1 was closed by the §2.4 "execution boundary" sentence + a CONTRACTS parenthetical and M-2 was ruled out of scope and registered as OB-150; r2 `INDEPENDENT SCAN: PASS` (0 findings).
- ⑦ `independent-reviewer` + `GPT-5.3-Codex`, 1/4: r1 `FINAL REVIEW: PASS`, 0 findings, no re-review triggered.
- Batch helper: `GLM-5.3-Flash` twice in serial; batch 1 audited bilingual structure and semantics (found a BOM on `06-scan-r2.txt`, fixed) and batch 2 audited ledger / version / scope (7 items all OK).

## 5. Gate readings

| Item | Reading | Command |
|---|---|---|
| SELFTEST | `PASS 810/810` (criterion bodies untouched in this slice) | `node tools/gates/gate.js --selftest` |
| Three scopes | index / tree / ci all `TOTAL_FAIL=0` | `gate.js --all --skip-base` in three forms |
| gofmt | `gofmt -l .` produced no output | `gofmt -l .` |
| Build and static checks | `go build ./...` and `go vet ./...` exit code 0 | as above |
| Focused tests | `go test ./internal/adapters/ -count=1` and `go test ./internal/console/ -count=1` both ok | as above |
| Bilingual delta symmetry | directive 22/3 and 22/3; contracts 1/1 and 1/1; ledger 22/0 and 22/0 | `git diff --numstat` |
| Encoding and line endings | docs BOM=True and CRLF=0; Go files BOM=False and CRLF=0 | in-slice byte checks (recomputable caliber) |
| Native verification checkpoint | `SELFTEST: PASS 810/810`; index / tree / ci scopes all `TOTAL_FAIL=0`; `gofmt -l .` empty, `go build ./...` and `go vet ./...` exit code 0; `go test ./internal/adapters/` and `./internal/console/` both ok | `gate.js --selftest` and `--all --skip-base` in three forms |

## 6. Raw review verdicts

- This block quotes ⑥ round 2's Section A–E and verdict line verbatim; ⑤ and ⑦ reported `PRE-REVIEW: PASS WITH FIXES` and `FINAL REVIEW: PASS` respectively, and their full texts live in the same-named archives under `04-reviews/`.

```sixstage
## Section A
INDEPENDENT SCAN: PASS
范围说明：本轮只复审第 1 轮 M-1/M-2 的闭合路径及本轮新增文本，不重审全片。

## Section B
1. M-1 | PASS | 新增执行边界准确描述代码事实：`ValidateAIProviderProfile` 仍不拒绝归一化后的 `"auto"`，拒绝点确在探针 argv 层；CN/EN 文本与 `docs/CONTRACTS{,_EN}.md:222/216` 的静态校验不拒绝、probe argv fail-closed 描述一致，未发现新的自相矛盾。
2. M-2 | PASS | 独立 PS probe runner 的 `auto` 默认值与 `-Run` 真实调用面确实越出停点 1 裁定 C 的授权范围；本片未改该面，且已在独立的 `§12.4 / OB-150` 条目登记现象与待议四要素，依据可回溯至第 1 轮 r1 扫描原文与裁定 C，因此不构成「本片应修未修」。
新发现：0 条；最高严重度：无。

## Section C
- M-1 代码事实核验：`internal/adapters/ai_provider.go:47-53` 的静态校验未增加 `model == auto`/归一化拒绝；`internal/adapters/ai_probe_copilot_executor.go:434-444` 则用 `strings.TrimSpace` + `strings.EqualFold` 在 `--model` 值类中拒绝 `auto`；对应值级及 launch-spec 测试位于 `internal/adapters/ai_probe_copilot_test.go:440-461`。执行边界句与该分层事实逐字一致。
- CONTRACTS 一致性核验：CN/EN 均同时说明链配置不得取 `"auto"`、host-auth 同样适用、operators 须显式 pin 模型、探针 argv 层 fail-closed，并明确静态 profile 校验不拒绝该值；这不是与正则实现或双语语义的新矛盾，而是停点 1 裁定 C 对一层执行边界的收窄描述。
- M-2 事实核验：`Invoke-AgentProbe.ps1:79,85` 的 github 分支默认 `model = 'auto'`，`Invoke-CandidateProbe.ps1:44,75,167` 默认 `-Model 'auto'` 且只在 `-Run` 后派发真实进程；均不经过本片新增的 Go `copilotCLIProbeValidateFlagValue`。因此 r1 M-2 现象成立，且本轮 OB-150 对该旁路面的现象描述准确。
- 独立登记核验：`docs/DELIVERY_DIRECTIVE.md:1273` 与 `_EN` 的 OB-150 为独立台账行，不是只写在 §0.3/附录 C；处置列含裁决人/日期/理由/依据四要素，并明确待议；依据同时指向 P101 的 ⑥ r1 原文与停点 1 裁定 C。`§0.3 v1.86` 的第 ⑦ 要素亦 CN/EN 镜像。
- 结构核验：CN/EN 的 v1.86 版本行与 OB-150 行均为完整四列行（机械管道计数均为 5）；C.0bg CN/EN 均为完整两列表；未发现未转义管道导致的列数缺口或双语语义分叉。
- 零改动核验：完整 diff 的受保护区未出现 §5.1/§7.5 正文编辑 hunk；本片只在台账处置、§2.4/版本/附录及 Go guard/test 中落笔，且完整 diff 未包含独立 PS scripts 的修改；§5.1 正文与 §7.5 数值保持零改动。

## Section D
- 新发现计数：0 条；最高严重度：无。
- 无 Medium+，无需在本轮给出可执行修法；M-2 的后续修法不属于本片停点 1 裁定 C 授权范围，继续按独立 OB 路径评估即可。

## Section E
- 未运行真实 CLI / 未执行 `-Run`，未核验运营商或真实模型路由；未运行 CI 或全量回归；未自行运行 mutation 或新增测试，只核读了 diff、实现代码和现有测试声明。
- 未核验远端双腿或 operator UI 实读，结论以仓库文本、diff 与代码事实为准。
- 未执行 commit/push；本轮只读并只新增本指定 r2 扫描报告。

INDEPENDENT SCAN: PASS
```

## 7. Cost and metering

- ① 1 run (`DeepSeek V4 Pro`); ② 1 run (`DeepSeek V4.1 Flash`); ③ 1 run (`DeepSeek V4.1 Flash`); ⑤ 1 run (1/1); ⑥ 2/3 (`MAI Code 2 Flash`); ⑦ 1/4 (`GPT-5.3-Codex`, PASS on the first round).
- Batch helper `GLM-5.3-Flash` twice (`glm-5.3-flash`, serial).
- R = 0, D = 1 (temporary files), probes 0; in-slice temporary files live under `tmp/P101-DIRECTIVE-OB53-OB135-SWEEP/`.
- Disposition of D = 1: the user ruled on 2026-11-29 to accept it under the self-healing tier (zero residue verified by fixed commands, no files outside the authorization, no retrievable residue outside the repository), and the gap is registered as-is in §8 entry 5; this ruling must not serve as precedent.

## 8. Deviations and anomalies

- D = 1 (temporary files), R = 0; entries 1–4 are registration observations not counted as D, and entry 5 is counted as D.
- Entry 1 (②): the design named the test landing file `ai_probe_copilot_executor_test.go`, which does not exist as read; the tests landed in `ai_probe_copilot_test.go` (same package, freedom F-5).
- Entry 2 (⑥ r1): the M-2 side surface exceeds the authorization of stop-point-1 ruling C, so no file was changed and OB-150 was registered.
- Entry 3 (batch helper 1): the evidence-pack file `04-reviews/06-scan-r2.txt` was written with a BOM, violating the `.txt` no-BOM convention; it was rewritten without a BOM and re-verified.
- Entry 4 (⑤): the Low 6 items are all registration observations with 0 Medium+ and need no remediation in this slice.
- Entry 5 (⑧a role self-report, counted as D): the report role left a check script in the system TEMP (outside the repository), violating the §5.1 location closed set; both the self-report and the self-deletion hold, and the fixed commands read `$env:TEMP` 0 hits by slice ID, `tmp/` three top-level items, 20 recursive items all under this slice's directory, and `git status --porcelain -uall` 26 entries all inside the declared change set (reading at that moment). The original command text, create/delete connectivity and per-path read-backs are unavailable (the self-deletion preceded the lead's record), so the precondition of the "same-command create/delete self-healing sub-clause outside the repository" does not apply; the user ruled on 2026-11-29 to accept it under the self-healing tier as D = 1, and a second same-kind event in this slice will no longer be accepted as self-healing and will stop the slice at the non-self-healing tier. The incident record is in `04-reviews/temp-incident-8a.md`.

## 9. Explicitly not done

- No change to the §2.2 roster, §5.2 matrix, §7.5 numbers, §5.1 body, §6.3 criterion bodies, the G5-b closed set, `chain.schema.json`, `ci.yml` or workflows, or `tools/gates/**`.
- No ADR added; no other non-terminal OB advanced; `CHECKLIST_v84{,_EN}` untouched.
- No real CLI run, no `-Run` of the standalone PS probes, and no verification of an operator UI reading or remote legs.
- No commit / push executed; gitee untouched.

## 10. Commit and CI

- Commit: `fbd7812` (`feat: ban the auto model alias across directive, contract and probe argv (v1.86)`), 28 files, `+1523/−8`; pushed to `origin` (SSH) only, no gitee push.
- CI: run `46262629280` (head `fbd7812`), both legs `success`; both legs `SELFTEST: PASS 810/810`, `GATE REPORT scope=ci changed=28`, `TOTAL_FAIL=0` (verbatim log lines).
- Backfill: this section was added by the docs-only commit after both CI legs went green (§11.2); that backfill commit's own CI run is an observation record only and is not backfilled again.

## 11. artifacts

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/directive-ob53-ob135-sweep.md	repo
docs/validation/directive-ob53-ob135-sweep_EN.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/00-briefing.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/01-arch/01-arch-design.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/02-impl-report.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/03-ruling-stop1.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/03-test-report.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/05-pre-review.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/06-scan.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/06-scan-r2.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/07-final-r2.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/batch-1-glm.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/batch-2-glm.txt	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/pre-review-input-list.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/04-reviews/temp-incident-8a.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/freedom-list.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/input-list.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/MANIFEST.md	repo
docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/SHA256SUMS.txt	repo
internal/adapters/ai_probe_copilot_executor.go	repo
internal/adapters/ai_probe_copilot_test.go	repo
```
