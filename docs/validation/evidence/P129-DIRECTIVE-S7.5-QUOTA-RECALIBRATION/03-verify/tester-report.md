# P129 ③ 强制事实核对（只读）

**核对边界**：本次仅读取磁盘原文、已归档的 diff/记录与报告来源；未修改文件、未执行命令，未独立复算 SHA256、numstat 或门禁，相关结论以磁盘文本和证据包记录为准。

## 一、逐项核对结果

### 1. §7.5 表行、修订依据与修订触发段 — 主要事实通过

- **表行**：`docs/DELIVERY_DIRECTIVE.md:862` / `docs/DELIVERY_DIRECTIVE_EN.md:862` 已由 `1（终审）+ 3（复审）` 改为 `1（终审）+ 4（复审）`；v1.35「第 3 次复审只核上一轮 Medium+ 的闭合路径」原句保留；新增 v1.98「第 4 次复审只核第 3 次复审 Medium+ 的闭合路径（修复 diff + 前轮发现 + 机械读数）」。
- **架构师行**：`docs/DELIVERY_DIRECTIVE.md:857` / `_EN.md:857` 仍为 `≤ 1`，未改。
- **修订依据句**：`:869` 的 v1.98 句与停点 1 裁定一致：
  - P111 / P115 / P124 / P127 第 5 读均为收窄读；其中 P111 / P124 / P127 为残余 Medium+ 闭合路径读，P115 为 r4 通过后的修复轮复审；
  - P125 / P126 / P127 在 1+3 用尽后未达 `PASS`；
  - P115 r4 在 1+3 内 `PASS`。
  - 核实来源：`docs/validation/s2-argv-evidence.md:37,83`、`docs/validation/s2-managed-identity.md:45`、`docs/validation/s2-gate-reassessment.md:389`、`docs/validation/s2-identity-observation-durability-protocol.md:87`、`docs/validation/s2-assembly-identity-wiring-2.md:213-214,222`、`docs/validation/s2-sg8-revalidation-2.md:97,221`。
  - **P126 r4**：按 `docs/DELIVERY_DIRECTIVE.md:1314`（OB-163）及 `docs/validation/p128-candidate-topics-governance.md:124` 的裁决，权威口径为 `RE-REVIEW: FINDINGS`，不是 `PASS`；P126 报告自身 `:115/:159` 的 PASS 表格与 `:21/:87` 冲突，属既有历史文档冲突，P129 采用 FINDINGS 口径正确。
- **⑦ 额度外读**：P97 / P111 / P113 / P115 / P117 / P124 / P127 共 7 次，与各报告一致：`docs/validation/hydrogen-control-pilot.md:37`、`fix-agent-cli-exec-bound.md:42-49`、`s2-managed-identity.md:45`、`validation-report-P117.md:54`、`s2-sg8-revalidation-2.md:97,221`、`s2-assembly-identity-wiring-2.md:213-214`。C.0bj 保留「第 6–8 例待核」与停点 1 裁定一致。
- **修订触发段尾句**：`docs/DELIVERY_DIRECTIVE.md:871` / `_EN.md:871` 已写入：OB-157 首例链由 P129（v1.98）落地；§1.7.4 (ii) 窗口自 v1.98 整条归零重计、P129 为修订后首片；§12.4 块内 P124 / P126 / P127 / P128 四条挂账销项、条目保留不计数。与 `02-stop1-ruling.md` 一致。
- **CN/EN 等价**：§7.5 相关各段逐句对应，未发现语义漂移。

### 2. §12.4 同类额度例外块、销项行与抽查块 — 结构齐全，抽查理由有发现

- **同类额度块 P129 条目**：`docs/DELIVERY_DIRECTIVE.md:1349` / `_EN.md:1349` 已追加，包含 P124/P126/P127/P128 销项、窗口归零重计、P108 归因注记（记录态）；P108 归因说法与 `ADR_REGISTER.md:61`（ADR-050 为 ⑤ 类、⑦ 两读额度内）一致，`§1.7.4 (i)` 例外类别确为角色无关闭集，按 ⑦ 单角色重算在 P113 达阈（P97/P111/P113 三例）。
- **既有条目**：从 `02-directive/directive-changes.diff` 可见 §12.4 仅做加法，P124 / P126 / P127 / P128 / P127 表尾升级等既有行未被改写。
- **待修订挂账销项行**：`:1352-1353` / `_EN.md:1352-1353` 已追加「销项（v1.98，P129）」句，原待修订挂账行保留。
- **按比例抽查块 P129 行**：`:1333` / `_EN.md:1333` 已登记「抽 1」、三必抽不成立、非必抽切片 P119/P122/P128/P129 第 4 片、常规档 Codex、另计 +1；但「按『触及面最广者』抽中本片」缺少比较依据，见发现 M-1。

### 3. 版本包、ADR-055 与台账 — 存在 2 处 Low 级偏差

- **头部/§0.3**：`docs/DELIVERY_DIRECTIVE.md:3` 与 `_EN.md:3` 为 v1.98 / 2026-12-19；`:146` 新增 v1.98 行且与头部日期一致，G1-b 文本自洽；§0.3 列明的改动面与实际 diff 基本一致。
- **附录 C.0bj**：`docs/DELIVERY_DIRECTIVE.md:2735-2748` / `_EN.md:2735-2748` 已存在，实证、范围、版本等字段与 P129 事实一致；但缺少前序 C 块均有的「交付物」行，见发现 L-2；P108 注记仅指针化，见 Info。
- **ADR-055**：`docs/ADR_REGISTER.md:66` / `docs/ADR_REGISTER_EN.md:67` 已追加，编号为 ADR-055、ADR max 54→55、性质为决策记录，四要素与硬边界完整；但 CN「连续 5 片额度边界停报」与事实及 EN 文本不一致，见发现 L-1。
- **台账 P129 段**：`docs/t027/REMAINING_SLICES.md:3295-3317` 与 `docs/t027/REMAINING_SLICES_EN.md:3282-3304` 字段双语镜像一致，状态仍为 `🔄 起跑`、无完成记录（符合 ⑧b 前状态）；但状态行与起跑登记行仍写「停点 1 待裁定」，与 2026-12-19 已裁定事实不符，见发现 L-3。

### 4. 证据包与停点材料 — 文件齐全，存在归档标注与门禁证据边界

- `tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/` 与证据包均包含：停点 1 裁定、五项候选、① 方案书、`01-proposal-batch1-corrections.md`、`02-directive` diff/修订记录/改前哈希、步骤 0 五件读数、回执件与 GLM batch1。
- `02-stop1-ruling.md` 与磁盘裁定一致（五项全采、本片在飞 1+3、不得援引 1+4、盲审抽 1、P126 FINDINGS / P115 r4 PASS / 7 次额度外读）。
- `02-stop1-candidates.md` 已将 C-1–C-5 批次更正纳入附录 A；`01-proposal.md` 按归档原则保留原文（含更正前的 P126 PASS、5 次计数表述），由 corrections 文件显式覆盖，不应在最终报告引用原始方案书时脱离更正件。
- 证据包 `MANIFEST.md` 列 18 个归档条目，`SHA256SUMS.txt` 列出 18 条对应路径（哈希值未在只读条件下复算）；当前尚无 P129 报告对与改后门禁输出，符合 ③ 阶段状态。

### 5. 收敛实证来源 — 全部对得上，P128 事实为 ADR 措辞提供反证

- P97：Hydrogen 1 次额度外试水（`hydrogen-control-pilot.md:37`）。
- P108：⑦ 为常规档 1+2 两读且 r2 PASS，⑤ 为 ADR-050 的三读收窄例外（`s2-enforcement-hookup.md:101-102`）。
- P111：r1–r4 额度内、r5 额度外收窄 `RE-REVIEW: PASS`（`s2-argv-evidence.md:37,83`）。
- P113：Sol 四读用尽、Neon 补 1 读 `CROSS-CHECK: PASS`（`fix-agent-cli-exec-bound.md:42-49`），属第 4 例。
- P115：r4 在 1+3 内 PASS，r5 为额度外收窄读（`s2-managed-identity.md:45`）。
- P117：⑦ +1 收窄追加读、同类第 9 例（`validation-report-P117.md:54`）。
- P124：r1–r4 均在 1+3 内，r5 额度外收窄 FINDINGS（`s2-sg8-revalidation-2.md:97,221`）。
- P125：r1–r4 全 FINDINGS，1+3 用满未达 PASS（`s2-gate-reassessment.md:389`）。
- P126：r4 FINDINGS、OB-163（`:87`；历史表格冲突见 `:115/:159`）。
- P127：r1–r4 全 FINDINGS，r5 额度外收窄仍 FINDINGS（`s2-assembly-identity-wiring-2.md:213-214,222`）。
- P128：Sol r1–r4 均在 1+3 内、r4 收窄 `RE-REVIEW: PASS`，无额外读/加轮（`p128-candidate-topics-governance.md:153,206`）；因此 P128 **并未停报**。
- P119：新窗首片、盲审不抽（`directive-review-dispatch.md:105`）；P122：评估片、盲审不抽（`s2-pre-reassessment.md:25,152`）。

### 6. 边界零触 — 内容级核对通过，无法复算 git 状态与哈希

- 未在 `docs/CONTRACTS{,_EN}.md`、`docs/validation/s1-exit{,_EN}.md`、`docs/t027/CHECKLIST_v*.md`、P124–P128 报告对与证据包、`schemas/**`、`testdata/**`、`README.md`、`SECURITY.md`、`docs/DEV_PLAN{,_EN}.md`、`tools/gates/**` 中检索到 P129 / v1.98 / ADR-055 新增内容。
- P128 报告中的 `docs/validation/p128-candidate-topics-governance.md:409`（及 EN 同行）有「无 ADR-055」的历史表述，并非 P129 改动。
- `tools/contracts/contracts.test.js:89` 仍保留 `fixtureCount === 157` 断言；`tools/gates/cjk-newwords.txt` 未出现 P129 新增词条；`tools/gates/**` 未检索到 §7.5 额度数字硬编码。
- 由于本次未执行命令，无法独立验证工作区 `git status`、diff numstat 与文件 SHA256；上述为磁盘内容与归档记录层面核对。

### 7. 附带检查

- §2.2 / §2.4 / §5.2 / §8.2：未出现 §7.5 额度数字硬编码；§2.2、§5.2、§8.2 为指针句，§2.4 无 §7.5 引用。
- §6.3 与 `tools/gates/**` 判据本体：未发现额度数值；`tools/gates` 中对 §7.5 的引用仅为节号解析自测/夹具文本。
- G6-4：静态扫描 `directive-changes.diff` 新增行，未发现「2 位以上数字 + 行」字面量（预检脚本口径一致）。
- G4b：未发现新增白名单词条；但证据包当前没有改后 G4b 的原始 PASS 读数，无法在只读条件下独立复算，列为 Info。

## 二、发现清单

**Critical：无；High：无。**

| 严重度 | 位置 / 锚点 | 发现 | 修法建议 |
|---|---|---|---|
| **Medium** | `docs/DELIVERY_DIRECTIVE.md:1333` / `docs/DELIVERY_DIRECTIVE_EN.md:1333` | §12.4 P129 抽查行断言「按『触及面最广者』抽中本片」，但现有材料只给出了 P119 / P122 / P128 / P129 的窗口累计理由，没有跨片触及面比较；从更改面看，P119（v1.96，`DELIVERY_DIRECTIVE.md:144` 列明 §7.5 + §11.3 + §6.3 G7-g + selftest + §1.8.2/DEV_PLAN P1.9 + §1.7.5 + §12.4 + C.0bh）明显比 P129（docs-only，`:146`）更广。报告 §7 尚未给出比较依据，故「最广者」当前无法成立。 | 在本片报告 §7 给出可核验的跨片触及面比较指标并证明 P129 入选；若不能证明，应在 ⑦ 盲审前纠正抽中片号/判定行与相关回执，而非继续沿用该断言。 |
| **Low** | `docs/ADR_REGISTER.md:66` / `docs/ADR_REGISTER_EN.md:67` | ADR-055 理由句 CN 写「连续 5 片额度边界停报」，与事实不符：P128 的 Sol r1–r4 全部在 1+3 额度内且 r4 收窄 `RE-REVIEW: PASS`，无加轮、未停报（`docs/validation/p128-candidate-topics-governance.md:153,206`）；EN 写「hit the quota boundary」较 CN 宽松，二者也不逐句等价。 | CN 拟改「连续 5 片触及额度边界（用满或例外/停报）」，EN 对齐为「five consecutive slices hit the quota boundary (filled or exception/stop)」；避免把仅有背景转述的「停报」当决策依据写入 ADR。 |
| **Low** | `docs/DELIVERY_DIRECTIVE.md:2739-2748` / `docs/DELIVERY_DIRECTIVE_EN.md:2739-2748` | C.0bj 表缺少前序 C.0bg/C.0bh/C.0bi 均有的「交付物」行（C.0bi 见 `:2718`；① 方案书 `01-proposal.md:97` 也列明交付物 = 准则对修订 + 报告对 + 证据包）；现表仅有切片/触发/目标/实证/范围/审查/版本/附注。 | 在 C.0bj CN/EN 补「交付物」行：准则对修订 + 报告对 `docs/validation/p129-directive-s7.5-quota-recalibration{,_EN}.md` + 证据包（按需含台账/ADR 更新）。 |
| **Low** | `docs/t027/REMAINING_SLICES.md:3300,3317` / `docs/t027/REMAINING_SLICES_EN.md:3287,3304` | 台账 P129 状态行仍写「停点 1 待裁定」、起跑登记仍写「停点 1 待用户裁定」，但 2026-12-19 停点 1 已五项全采且 v1.98/ADR-055 已落地；当前仅完成记录按约定待 ⑧b。 | ⑧b 回填（或现在）改为「🔄 起跑（停点 1 已裁定 2026-12-19，五项全采；完成记录待 ⑧b）」，起跑登记句同步为「停点 1 已由用户 2026-12-19 裁定」；CN/EN 同步。 |
| **Info** | `docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/freedom-list.md:7-8` | F-3/F-4 的 `Approved by` 仍为 `pending`，为步骤 0 时点状态；2026-12-19 停点 1 裁定已批准对应范围。 | ⑧a/⑧b 定稿时更新批准来源为停点 1 裁定日期，或在证据包中明确标注为步骤 0 初始快照。 |
| **Info** | `docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-stop1/02-stop1-candidates.md:4` | 候选包头写「裁定日期：2026-12-18（起跑消息）」，容易被读成停点 1 裁定日期；实际停点 1 裁定文件日期为 2026-12-19（`02-stop1-ruling.md:1`）。 | 改为「起跑授权日期：2026-12-18；停点 1 裁定：2026-12-19（见 `02-stop1-ruling.md`）」。 |
| **Info** | `docs/DELIVERY_DIRECTIVE.md:2748` / `docs/DELIVERY_DIRECTIVE_EN.md:2748` | C.0bj 附注只写「P108 归因注记为记录态、不追溯改史」，未复述 §12.4 `:1349` 中的具体差异（本块首条将 P108 计为 ⑦ 第 2 例，ADR-050 实为 ⑤ 类）。 | 若按停点 1 裁定 a-2 要求「写入 C.0bj」作实质解释，补一句「§12.4 首条的 ⑦ 标签与 ADR-050 的 ⑤ 类不一致，记录态不改史」；若维持「只做指针」，可在报告 §7 明确此为主动指针化。 |
| **Info** | `docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/01-proposal/01-proposal.md` 与 `01-proposal-batch1-corrections.md` | 归档方案书保留原文，仍含更正前的 P126 r4 PASS / 5 次额度外读表述；更正件 C-1/C-2 已明确覆盖，最终准则未沿用错误。 | 报告 §7 与证据索引引用时以 `01-proposal-batch1-corrections.md` 为准；不要单独引用未更正方案书作为事实来源。 |
| **Info** | `docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-revision-record.md` | 归档记录记载 G1-b / G3(a) / G6-4 / G6-5，但当前证据包没有改后 G4b 的原始 PASS 输出；`tools/gates/cjk-newwords.txt` 无 P129 新词条，静态文本未见明显新造字。 | ④ 运行门禁后把 G4b（及 G6-4/G6-5）原始读数纳入 ⑧a 归档与 MANIFEST/SHA256SUMS。 |
| **Info** | `docs/validation/s2-identity-observation-durability-protocol.md:21,87,115,159` | P126 报告内部存在 r4 FINDINGS（`:21/:87`）与 r4 PASS（`:115/:159` 表格）的历史冲突；P128 报告 `:124` 已裁决以 `FINDINGS` 为准，P129 采用口径正确，无需改 P126（冻结）。 | 仅在 P129 报告引用 P126 时注明「以 OB-163 / P128 裁决口径为准」，避免再次引用冲突表格。 |

## 三、总评

P129 v1.98 的 §7.5 主条款、修订触发段、§12.4 加法条目、版本包与收敛实证主体均与磁盘一致，双语主体等价，P108 归因与 7 次 ⑦ 额度外读可复核；但按比例抽查的「触及面最广者」依据不足，且 ADR-055 有一处事实措辞偏差，另有 C.0bj 交付物缺行、台账停点状态滞后等 Low/Info 项，建议修订后再进入 ⑤/⑦。

TEST: FINDINGS