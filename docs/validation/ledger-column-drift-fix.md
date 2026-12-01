# P105 LEDGER-COLUMN-DRIFT-FIX — 台账表格列数漂移修形报告

## 1. 结论摘要

本切片按行号级最小手术修形台账表格的列数漂移：只动分隔行、块边界、行内转义与重复格，不改任何单元格措辞。

- 底稿读数：命中 100 条 = 冻结件 15 条 + 活文档 85 条；活文档命中分布在 27 份文档。
- 修后重扫：残留 15 条且全部为冻结件；活文档残留 0 条。

## 2. 修形范围与 RC 处置映射

底稿 `docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/table-cols.csv` 按 CSV 行号口径计数；冻结内一列只作披露，不进入修形集。

| 组 | 全量 | 冻结内 | 活文档 | 修法 | 验收方式 |
|---|---|---|---|---|---|
| RC-1 | 55 | 7 | 48 | 删分隔行多余的分隔单元格 | 活文档重扫归零 |
| RC-2 | 8 | 0 | 8 | 删表内切块空行并补齐块首短格行 | 活文档重扫归零 |
| RC-3 | 34 | 8 | 26 | 行内裸竖线逐根转义 | 逆变换后与改动前逐字节相等 |
| RC-4 | 2 | 0 | 2 | 删行末重复单元格 | 去管道与空白后逐字节相等 |
| RC-5 | 1 | 0 | 1 | 双竖线处补换行拆回两条记录 | 去管道与空白后逐字节相等 |
| 合计 | 100 | 15 | 85 | — | — |

**9 vs 8 分隔行口径**：RC-1 根因下需要修的分隔行有 9 条，活文档侧只有 8 条——`directive-carrier-adjust{,_EN}` 与 `gates-ci-perf{,_EN}` 各 2 条；第 9 条位于冻结件 `docs/t027/CHECKLIST_v63_EN.md`，按冻结规则不修，其 7 条连带行因此成为重扫的预期残留之一。

合计行与逐文件清单一致：活文档侧 RC-1 的 48 条连带行零改动，RC-2 8 条、RC-3 26 条、RC-4 2 条、RC-5 1 条构成实际改动面。

## 3. 逐文件修形清单

「命中行」一列为 CSV 行号口径；「改动性质」一列用「直改」表示实际写入的行，用「连带」表示因块基准回归而自然清零的行。

| 文件 | 命中行 | RC | 修法 | 改动性质 |
|---|---|---|---|---|
| `docs/validation/directive-carrier-adjust.md` | 5,7–13,72,74–79 | RC-1 | 行号 6、73 处各删一个分隔单元格（3 格 → 2 格） | 直改 2 条 + 连带 15 条 |
| `docs/validation/directive-carrier-adjust_EN.md` | 同上 | RC-1 | 同上 | 同上 |
| `docs/validation/gates-ci-perf.md` | 9,11–13,19,21–24 | RC-1 | 行号 10、20 处各删一个分隔单元格（4 格 → 3 格） | 直改 2 条 + 连带 9 条 |
| `docs/validation/gates-ci-perf_EN.md` | 同上 | RC-1 | 同上 | 同上 |
| `docs/DELIVERY_DIRECTIVE.md` | 1008–1011 | RC-2 + RC-3 | RC-2 删表内切块空行并把块首短格行补至 3 格；RC-3 转义 OB-138 所在行的竖线 | 直改 3 条（含 1 行删除） |
| `docs/DELIVERY_DIRECTIVE_EN.md` | 同上 | RC-2 + RC-3 | 同上 | 同上 |
| `docs/RFC-proofrail-unattended-ai-engineering-product.md` | 1518,1519,1520 | RC-3 | code span 内竖线逐根转义 | 直改 3 条 |
| `docs/t027/A6_PRE_ANALYSIS.md` | 28 | RC-3 | 同上 | 直改 1 条 |
| `docs/t027/B3A_RIG_DESIGN.md` | 128,225,284 | RC-3 | 同上；行号 128 处双竖线逐根转义（含 R-1 整改） | 直改 3 条 |
| `docs/t027/B3B_DESIGN.md` | 224 | RC-3 | 同上 | 直改 1 条 |
| `docs/t027/REMAINING_SLICES.md` | 2664 | RC-3 | 同上 | 直改 1 条 |
| `docs/t027/REMAINING_SLICES_EN.md` | 2651 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/directive-boundary-clarify.md` | 218 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/directive-boundary-clarify_EN.md` | 218 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/directive-g9c.md` | 187 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/directive-g9c_EN.md` | 187 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/directive-gates-patch.md` | 218 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/directive-gates-patch_EN.md` | 218 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/ob-triage-assessment.md` | 69,70 | RC-3 | 同上 | 直改 2 条 |
| `docs/validation/ob-triage-assessment_EN.md` | 69,70 | RC-3 | 同上 | 直改 2 条 |
| `docs/validation/s0-spikes.md` | 30 | RC-3 | 同上；另追加 `artifacts` 围栏（F-6） | 直改 1 条 + 追加围栏 |
| `docs/validation/s0-spikes_EN.md` | 30 | RC-3 | 同上 | 同上 |
| `docs/validation/strategic-review-2026-11-02.md` | 163 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/strategic-review-2026-11-02_EN.md` | 163 | RC-3 | 同上 | 直改 1 条 |
| `docs/validation/agentrunner-prod-patch.md` | 26 | RC-4 | 删行末重复单元格（5 格 → 4 格） | 直改 1 条 |
| `docs/validation/agentrunner-prod-patch_EN.md` | 26 | RC-4 | 同上 | 直改 1 条 |
| `docs/t027/A6_PILOT_LAUNCH.md` | 269 | RC-5 | 在双竖线处补换行拆回两条记录（M7 另加「（引文）」标记，F-8） | 直改 1 条 + 新增 1 条 |

文档数即本表清单；活文档侧覆盖 RC-1 4 份、RC-2 2 份、RC-3 20 份、RC-4 2 份、RC-5 1 份，去重后与合计行一致。

## 4. 逐字保全与机械核验

- A 类（转义）：26 条 A 行做逆变换（去掉插入的转义反斜杠）后，与 `git show HEAD:<path>` 的同锚点行逐字节相等，全等 26/26。
- C 类（归一）：差异只发生在分隔单元格、块边界、重复末格与拆行处；去掉管道与空白后与改动前逐字节相等。
- RC-4 重复末格：被删单元格的文本与同一行前一格重复，删除后行内语义不变。
- RC-5 拼回等价：在双竖线处把两段拼回一行并还原为单个分隔后，与改动前逐字节相等。
- 双竖线残留：`git diff -U0 -- '*.md'` 的新增行中不含未转义的双竖线拼接形态。
- 冻结件零改动：`git diff` 对 `docs/t027/CHECKLIST_v5*.md` 与 `docs/t027/CHECKLIST_v63_EN.md` 无输出。
- 编码：改动 `.md` 全部为 UTF-8 with BOM + LF，违规计数为 0。

## 5. 非管道改动与偏离登记

除管道相关字节外，本片只有下表三条非管道改动或偏离登记项；其余改动均属 A 类转义与 C 类归一。

| 编号 | 事实 | 依据 | 是否越界 | 用户追认状态 |
|---|---|---|---|---|
| R-1 | `docs/t027/B3A_RIG_DESIGN.md` 行号 128 的双竖线首轮只转义一根，③ 复核后整改为两根都转义。 | ③ 机械核对与 ⑥ C 段第 5 条登记一致。 | 否，属修形集合内的整改。 | 无需追认；R 计数 = 1。 |
| F-6 | 对 `docs/validation/s0-spikes{,_EN}.md` 末尾追加 `artifacts` 围栏，仅追加、既有字节零改动，只声明自身路径。 | 门禁 G7-a 要求被碰到的 `docs/validation/*.md` 携带 artifacts 围栏。 | 否，属门禁结构义务，语义零变更。 | 已在自由度清单 F-6 登记，无需另行追认。 |
| F-8 | `docs/t027/A6_PILOT_LAUNCH.md` 的 RC-5 拆分行 M7 追加「（引文）」标记，属对历史行的非管道字节改动。 | 该行为历史引文；白名单通道被边界封死，改写措辞被逐字保全禁止。 | 是，属逐字保全口径的授权例外。 | 用户离线期间主控自主决策，事后获用户追认，不得作先例。 |

**机制归属**：「引文」行级排除标记属实现层既有机制（`g6.js`），非 §6.3 正文载明的豁免通道（正文仅白名单与 `sixstage` 围栏）；本片以它关掉 G6-4 的两处历史引文命中，故按越界登记，而非按合规修形登记。

偏离计数：R = 1、D = 1；D-1 为执行角色把 `git status` 捕获件写到 `tmp/` 根（`p105-status.txt`），⑧c 删除并回读不存在，未进入暂存集。

## 6. 审查链记录

- ⑤ 预审：`PRE-REVIEW: PASS WITH FIXES`；Medium 及以上 0 条，3 条 Low 已处置。
- ⑥ 独立扫描：`INDEPENDENT SCAN: PASS`；逐字原文见下方围栏。
- ⑦ 终审：`FINAL REVIEW: PASS WITH FIXES`；唯一 Low 是 ⑧a 的 G5(d) 闭环义务，本报告以 §9 工件清单履行。

围栏内为 ⑥ 原文逐字转录，含首尾两处结论行（v1.48 起允许这种位置对形态）。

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

## 7. 机械读数

- 重扫：沿用 P104 扫描件对 `docs` 重跑，残留 15 条且全部为冻结件，活文档残留 0 条。
- 门禁：`node tools/gates/gate.js --all --skip-base` 在授权暂存后复跑，tree 与 index 两作用域均 `TOTAL_FAIL=0`（G7-b 随暂存转绿；G5(d) 由 §9 工件清单清零）。
- 自检：`SELFTEST: PASS 820/820`。
- 双语：CN/EN 六形状（行数、标题位、加粗、竖线、空行、反引号）全等。
- numstat：`REMAINING_SLICES{,_EN}` 两侧增删对称。
- ⑨ 口径：以 tree 门禁、SELFTEST 与重扫三项为读数；`index` 与 `ci` 两腿于 ⑩ 授权后由提交与 CI 给出。

## 8. ⑧a 自查

- ① 成本表机械审计：无，credits 由 operator 侧计量；本片无付费调用计量要求。
- ② 「已处置」落点：L-1 = `docs/validation/s0-spikes.md:76`（`_EN` 同号）的 artifacts 围栏；L-2 = `docs/t027/A6_PILOT_LAUNCH.md:270` 的「（引文）」标记。
- ③ 旧口径 grep：对报告对执行 `Select-String -Pattern '36 份'`，命中 0。
- ④ 每轮 Info 与 Low 落位：⑥ 与 ⑦ 的 Info 与 Low 逐条对照本报告 §4 至 §5，缺口 0。

## 9. 工件清单

下列清单逐行给出仓库相对路径与归属；`repo` 表示随本次变更集入库。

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

## 10. 提交与 CI

- 主提交：`a9bea93`（36 条路径，+940/−45；信息 = `docs: reshape the live-document table column drift (P105 ledger-column-drift-fix, v1.90)`），推送 `origin/main`（`733d3c5..a9bea93`，SSH，未推 gitee）。
- CI：run `46608115892`（head `a9bea93`，首跑）双腿 success（Go ubuntu-latest / Go windows-latest）；两腿 Gates 步日志实测 `SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=36`、`TOTAL_FAIL=0`。
- 本节由 CI 双绿后的 docs-only 回填提交补入（§11.2）；该回填提交自身的 run 只作观察记录，不为其新增提交。
