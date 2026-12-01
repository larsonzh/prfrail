# P104 `STRATEGIC-READINESS` 战略就绪评估（评估类 · M 档）

> 切片：`STRATEGIC-READINESS`（P104）。日期：2026-11-30。分级：`[SLICE]`。主控：DeepSeek V4.1 Flash（High 档）；⑦：GPT-6.2 Sol Max（1+3）+ Gemini 4 Neon Extra High（交叉 1）+ Gemini 4 Carbon High（e2 = 1）。状态：评估完成（未提交）。

## 1. 结论摘要

- WP1：台账表格列数漂移体检只出方案——扫描口径与 G1-a 第 2 条逐条对齐，实跑给出漂移 100 条、命中 36 份文档与 OB-138 的 `4/7/+3` 复现，根因归为 RC-1–RC-5，全程不动任何行。
- WP2：首个 `[PILOT]` 试点首选候选为 OB-59（CLI 契约缺口），结论为「首选候选（待核）」，须先核清 N-1–N-4 方可立项；同时给出「无可起跑试点对象」的判定路径与复议 / 准入两清单。
- WP3：S2 衔接建议次序为「试点 → enforcement 前置验证 → S2 前重评」，硬约束仅 H-1 / H-2 / H-3 三条，排序建议 S-1–S-3 交用户裁定；门表零改动、只论证不实施。
- 停点 1 五项裁定（a–e）全采，e2 = 1；本片不改任何规则条文、判据、代码与漂移行。

## 2. WP1 台账表格列数漂移体检（只列方案）

**口径（G1-a 第 2 条）**：统计前先剔除转义 `\|`；表格块基准取块内首个分隔行（各单元格去空白后为 3+ 连字符、可带对齐冒号），无分隔行时取块首行；`~~~` 围栏与反引号围栏内以 `|` 起始的行不参与块识别；列数按 `cellCount`（剔除 `\|` 后按 `|` 切分、去掉首尾空段后的单元格数）与基准比对，不等即漂移。

**扫描范围与排除**：`docs/` 下活文档（`docs/` 根、`docs/t027/`、`docs/validation/*`）；排除 `docs/validation/evidence/**`（冻结历史包，OB-79）与 `tmp/**`（被忽略、非交付）。

**硬边界**：本片只列方案、不动任何行——对任何漂移行只给修形方案，既有存量行（含 OB-138）保持字节不变。

**实测读数**：扫描 505 份 Markdown（③ 首跑为 503，差 2 为本报告对自身），漂移 100 条，命中 36 份文档，分布 A=34 / B=58 / C=8，退出码 1（有漂移）。OB-138 在 CN / `_EN` 各 1 条：`baselineCols=4`、`rowCols=7`、`delta=+3`、`pipesRaw=8`、`pipesAfterUnescape=8`、`fixOption=A`。排除集命中 0 条。

**OB-138 口径定论**：以 G1-a `cellCount` 实测 `4/7/+3` 为准；`4/9/+5` 为已撤销的初始预期（「管道数 + 1」混算），不再作为判据参照。

**RC-1–RC-5 根因表**（照 Carbon 表一，去掉外链）：

| 组 | 条数 | 文档数 | 代表行 | 修法 |
|---|---|---|---|---|
| RC-1 分隔行列数多于表头（基准被分隔行取代，合规行被连带报出） | 55 | 5 | `docs/validation/directive-carrier-adjust.md:5`、`docs/validation/gates-ci-perf.md:9`、`docs/t027/CHECKLIST_v63_EN.md:136` | C：只修 9 条分隔行本身多余的 1 格；被连带的 55 条零改动 |
| RC-2 空行切块致无分隔行块首短格行成为基准 | 8 | 2 | `docs/DELIVERY_DIRECTIVE.md:1008-1011` | C：删表内切块空行并把块首短格行补齐（双语同改） |
| RC-3 code span 内裸竖线切裂单元格 | 34 | 28 | `docs/DELIVERY_DIRECTIVE.md:1264`（OB-138）、`docs/t027/B3A_RIG_DESIGN.md:128` | A：把越界竖线转义为 `\|`（`:128` 的成对双竖线逐根转义） |
| RC-4 数据行结构性多列 | 2 | 2 | `docs/validation/agentrunner-prod-patch.md:26`、`_EN:26` | C：删行末重复格 |
| RC-5 双竖线同行拼接 | 1 | 1 | `docs/t027/A6_PILOT_LAUNCH.md:269` | C：补换行拆回两条记录 |

**口径提示**：脚本行级 `fixOption` 为启发式，在 66 条（RC-1 55 + RC-2 8 + RC-4 2 + RC-5 1）上指向被连带行或误标 `B`；清账以根因修法为准，不得按 CSV 原列直接改合规行。

**可复跑命令**：`node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js`；退出码 0 = 无漂移、1 = 有漂移（已写文件）、2 = 用法或环境错误；输出 `tmp/P104-STRATEGIC-READINESS/table-cols.csv`。该脚本为一次性体检件，不进入变更集。

## 3. WP2 首个 `[PILOT]` 试点选择评估

**8 维定义**（✓ 满足 / △ 部分满足 / ✗ 不满足 / — 不适用）：① 中等复杂度；② 行为变更类；③ 有真门禁；④ 真审查；⑤ 成本可控；⑥ 避开高风险；⑦ 避开纯文档；⑧ 可达性（前置依赖已解除）。第 ⑧ 维为本片新增：§12.1 未列该项，但 OB-21 的不可达与 v87 §四「重新排队入口 = 依赖解除」表明可达性是事实阻断项，与 §5.0 依赖校验同源。

**候选覆盖**：§12.4 的 11 项非终态条目逐条入表、无遗漏；OB-120 为已消费项（v1.61 已处置），层 3 遗留为空集（v87 §四），快照 §六 预判项按排期项 / 开放项 / 评估类分别判为不适用。

**打分结论**：首选候选 = OB-59（CLI 契约缺口：恒定写子报告），结论为「首选候选（待核）」；②④⑥⑦ 记 ✓，①③⑤⑧ 记 △。其余候选：OB-21（AT-23 真实候选腿）⑧ 记 ✗，OB-75 仓内无可落地判据，OB-19 命中纯文档排除，OB-69 属审查输入项，OB-7 / 10 / 33 / 107 / 111 / 147 属治理与判据类。

**N-1–N-4 待核清单**：N-1 剩余生产写入方（须指认 file:line 与失败后果，指认不出则缺口可能已被前置片实质闭合）；N-2 可执行验收（现有测试是否覆盖、缺口闭合后新增哪条可证伪断言）；N-3 范围与成本（是否动 CONTRACTS / schema / 夹具，是否触及 §12.1 的预算加倍条件）；N-4 可达性阻断判定（是否完全落入 ADR-045 的 S2 阻断域，若是则 ⑧ 改 ✗ 且不得立为试点）。

**裁定 b 的补充句**：§12.1 原文列举的「DR-2 + DR-3 修复切片」已过期、已处置，不再进入候选集（DR-2 已由 DR-FIX 于 2026-09-22 修复并验证）。

**DR-FIX 复评与合并判定**：DR-FIX 复评（2026-11-29）按固定分母实得自捕获率 3/5，未达 ≥ 3/4，回退暂不触发；按 §12.2 双轨③，复评结论并入顺延后新试点收尾时的一次判定——新试点全达标则准则视为通过试点、复评转记录项，未达标则执行 §12.2 回退并合并判定，不再二次豁免。

**若无可起跑对象的结论**：四项待核未清或第 ⑧ 维落为 ✗ 时，结论为「当前无可起跑试点对象」，第 30 次顺延登记（OB-153）继续有效；两清单分离如下。

- （i）复议触发（只重开评估，不等于准入）：T-1 S2 enforcement 真实接入；T-2 候选或装配出现实质进展；T-3 用户点名新候选或新片。
- （ii）试点准入证据（全部适用项满足，缺一不得立为 `[PILOT]`）：A-1 候选真实可启动（按候选类型取证）；A-2 有装配依赖者须闭合装配缺口；A-3 用户同轮授权并声明指标；A-4 §12.1 明示场景（如 B4 · AT-23）预算按档加倍；A-5 按 8 维重评并留痕。

## 4. WP3 S2 衔接路线图（论证稿）

**输入事实**：S-G1 不通过（Q2=(a) 判据字面，ADR-046）；S-G8 blocked 至 S2 enforcement 接入（ADR-045）；ADR-047 = `COMPENSATED`，F1–F8 闭合依据 = v87 §四 与 P85 的闭环断言（P83 报告为阶段性 `PARTIALLY CLOSED`）；S-G5 第一步已批、第二步在 S2 之后（ADR-046 Q10=(C)）；队列已清空（v87 §四）。

**硬约束（H 组）**：H-1（ADR-045）重评晚于 enforcement——S-G8 解锁与 S-G1 重评都依赖 enforcement 真实接入与候选装配；H-2（ADR-046 Q10=(C)）S-G5 第二步与 S-G7 晚于 S2，第一步的批准不得读作 S1 Exit 通过；H-3（§12.1 / §12.2）未过试点不得宣称准则已验证，顺延 ≥2 次须逐片升级用户裁决。

**建议排序（S 组，须用户裁定）**：S-1 试点先于 S2——S2 是行为变更大阶段，按 §12.1 应避免作为试点对象，故建议由独立业务片先完成试点；S-2 不建议的排序与后果——试点放 S2 之后则回退代价最高、enforcement 之前做重评则 S-G8 不可判，但独立中等风险业务片排在 S2 之后仍在 §12.1 允许范围内；S-3 建议次序 = 试点 → enforcement 前置验证 → S2 前重评，硬约束仅 H-1 / H-2 / H-3。

**S2 前重评前置清单（六项）**：① enforcement 真实接入（ADR-044 Sandbox 接口已提前至 S1，验证留 S2）；② P79 + P83 / 84 / 86 / 85 安全整改已闭、F1–F8 闭合（依据 = v87 §四 与 P85 的闭环断言）；③ ADR-047 = `COMPENSATED` 维持；④ `s1-exit{,_EN}.md` 门表零改动；⑤ 试点已收尾且双轨③ 合并判定已执行（建议项）；⑥ evidence 形态（报告对 + 证据包 + 三作用域读数）。

**风险与 S2 冻结点**：试点未达标会触发 §12.2 回退并连锁冲击 S2，故预置「试点未达标时的 S2 冻结点」——S2 只保留已完成的 enforcement 前置验证产物、不展开重阶段，等待用户裁决；若用户选择把试点排在 S2 之后，冻结点改为「试点判定未达标即冻结 S2 后续重阶段」，且不把 S2 自身当试点。

**决策点（D-1–D-6）**：D-1 先核 N-1–N-4 再决定是否立 OB-59 并声明指标；D-2 试点与 DR-FIX 合并判定的承接；D-3 S2 enforcement 前置验证片的立项与范围；D-4 S2 前重评排期；D-5 试点未达标时的 S2 冻结 / 回退点；D-6 S-G5 第二步与 S-G7 排期。

**边界**：门表零改动，本稿只论证不实施，不新增 ADR、不改 §12 条文。

## 5. 边界与合规

- 评估类边界：只出方案与论证，不改任何规则条文、判据、代码与漂移行。
- 未触碰 `tools/gates/**`、`internal/**`、`ci.yml`、workflows、`docs/CONTRACTS.md`、`schemas/` 与 fixtures。
- 未修任何漂移行（含 OB-138）。
- 评估执行阶段未执行 commit 与 push；本片提交与 CI 事实登记于 §7 与 §9。
- 临时件只落 `tmp/P104-STRATEGIC-READINESS/`，不进入变更集。
- S2 只论证不实施；`s1-exit{,_EN}.md` 门表零改动。

## 6. 审查与扫描记录

- ⑤ 预审 r1（DeepSeek V4 Pro）：`PRE-REVIEW: PASS`，4 项 Low（OB-138 期望值口径、修法优先级表述、分隔行归因、排除集大小写），已逐条整改。
- ⑥ 独立扫描（MAI Code 2 Flash）四轮：r1 与 r2 判 FINDINGS，r3 收敛为通过；前三轮分别报排除判据大小写、ADR-047 混写与三态证据、两项 Low（`hasEscape` 判定偏宽、验证记录保留整改前读数）。第 4 轮为用户 2026-12-01 同轮授权的机械复核轮（授权范围仅本片、不得作先例），输出 ⑥ 独立扫描结论行 PASS 且无 SEVERITY 行；前一轮 r3 的最终消息含 2 条 Low 却结论 PASS，属 §7.2.2 结论行一致性契约冲突，故按授权补一轮。
- ⑦ Sol 四盘（GPT-6.2 Sol Max）：r1 至 r3 判 FINDINGS（r1 = 4 Medium + 4 Low），r4 判 `RE-REVIEW: PASS`。
- ⑦ Neon 交叉（Gemini 4 Neon Extra High）：交叉复核给出 FINDINGS（4 Medium + 1 Low），已整改。
- ⑦ Carbon 文档档（Gemini 4 Carbon High，e2 = 1）：长读判定通过，给出 WP1 根因分组表与 WP2 结论强度判定。
- GLM 批量辅助两批：BATCH-1 判 PASS；BATCH-2 唯一缺口（草稿缺实测读数）已回填并复读一致。

## 7. 机械读数与门禁

- WP1 扫描基数：505 份 Markdown（③ 首跑 503，差 2 = 本报告对自身），漂移 100 条、命中 36 份、分布 A=34 / B=58 / C=8。
- SELFTEST：`820/820`（本片不动 `selftest.js`）。
- 三作用域：`--all --scope=index` / `tree` / `ci` 均 `TOTAL_FAIL=0`。
- 准则对六形状全等；numstat 对称：准则对 3/1 对 3/1、台账对 22/0 对 22/0。
- 提交与 CI：主提交 `111afaf`；CI run `46553644017` 双腿 success，硬证据 = 两腿 `SELFTEST: PASS 820/820`、`changed=26`、`TOTAL_FAIL=0`。
- 证据包载 18 件载荷，哈希与 `SHA256SUMS.txt` 一致。
- OB-153 与 v1.89 在 CN / `_EN` 同位、均 4 列结构，首状态词属 G6-6 闭集。

## 8. 偏离与计量

- R = 0：⑤ / ⑥ / ⑦ 各轮均在既定额度内，属审查环轮次，不计 R。
- §5.1 临时件 D = 3（终局上界；用户 2026-12-01 裁定：三件均自愈档、仅登记、不追加处置）：
  - D-1：`%TEMP%\p104-scan.txt`（扫描退出码取证，读后同轮删除并回读）；
  - D-2：⑧b 角色临时脚本落 `tmp/` 根（自报并在同轮删除、回读不存在）；
  - D-3：`%TEMP%\p104-ci.log`（CI 日志取证，读后删除、回读不存在）。
  三者均未入库、未污染暂存集；自该裁定起，本片第 4 次违规不再适用自愈档。
- 探针 0。
- OB-37 元规则登记（⑥ 第 4 轮）：裁决人 = 用户；日期 = 2026-12-01；理由 = ⑥ r3 输出违反 §7.2.2「有 SEVERITY 行 ⇔ 结论 FINDINGS」的一致性契约，需一次机械复核轮收口；依据 = 用户 2026-12-01 停片裁定原文（选 A）。性质：超出 §7.5「⑥ ≤3」字面标准、同时突破 e3「不得加轮」字面，系用户直接裁定、不得作先例，按 OB-37 元规则登记。
- 逐环轮次：① 1、② 1、③ 1、⑤ 1/1、⑥ 4/4（授权轮）、⑦ Sol 1+3、Neon 1、Carbon 1、GLM 2、⑧a 1。

## 9. 下一步

- 提交与 CI：主提交 `111afaf` 已推 origin（`fca728a..111afaf`，仅 SSH）；CI run `46553644017` 双腿 success（硬证据见 §7）。
- 回填：本提交即 §11.2 的 docs-only 回填（写入提交号、run 号与 D=3）。
- 试点承接：若用户裁定立项 OB-59，起跑片须以 `[PILOT]` 起跑并预先声明量化指标（自捕获率 ≥ 3/4、③ ≤ 2、④ ≤ 2、⑦ 无效轮 0、主控兜底 ≤ 3、用户遗漏 0）。

**证据包载荷（`artifacts`）**：

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/strategic-readiness.md	repo
docs/validation/strategic-readiness_EN.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/00-briefing.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/input-list.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/freedom-list.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/01-arch/01-arch-design.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/01-arch/02-assessment-draft.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/02-stop1-candidates.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/03-ruling-stop1.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/06-scans-all-rounds.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/06-scan-r4.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/07-sol-all-rounds.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/07-neon-cross.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/07-carbon-long.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/04-reviews/batch-glm.txt	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/scan-table-cols.js	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/table-cols.csv	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/table-cols.json	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/03-verify.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/MANIFEST.md	repo
docs/validation/evidence/P104-STRATEGIC-READINESS/SHA256SUMS.txt	repo
```

**⑥ 独立扫描末轮逐字转录（`sixstage`）**：

```sixstage
## Section A 扫描范围与方法
只核验指定的 `pickFixOption`、Low#2 更正段和 §7.2.2 原文，依据已提供的机械读数复核。

## Section B
无

## Section C 与准则条款的对照
Low#1 已整改：仅 `line.includes('\\|')`置位转义，并附加 `info.delta > 0`；行内代码管道另有独立判定。Low#2 已补齐 `exit 0` 清洁夹具证据，且分布未变。格式、结论闭集和严重度口径均符合契约。

## Section D 边界与越界风险
若删掉 `delta > 0` 守卫，短行可被误归 A；若恢复任意反斜杠判定，旧逻辑可引入假阳性。未覆盖运行态并发、脚本后台落盘及报告外其他文件。

## Section E 我无法验证的部分
未自行重跑，也无法验证本轮之外的运行时波动。若清洁夹具实际退出非零、代码恢复旧判定或机械读数不一致，即推翻 PASS。

INDEPENDENT SCAN: PASS
```

> 门禁说明：§7 的读数为 ⑥ 扫描时点快照；第 4 轮授权复核后，`sixstage` 围栏体不含严重度行、结论为 PASS，G7-f 的「严重度行 ⇔ FINDINGS」面据此一致；G7-b 的暂存前置仍要求 `artifacts` 围栏声明的路径先 `git add`。
