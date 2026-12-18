# P128 `CANDIDATE-TOPICS-GOVERNANCE` · ③ 只读事实核对报告

- 角色：③ 测试工程师 `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`
- 性质：**只读核对**；未修改、创建或删除任何仓库文件（收尾 `git status` 仍仅见本片既有 4 个已改文件 + P128 证据包未跟踪目录）
- 依据：停点 1 裁定 `tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md`、① 主案/对照案、P128 证据包 02-directive/03-eval/05-gates、台账、准则正文

## 0. 结论总览

| 核对域 | 结论 | 最高严重度发现 |
|---|---|---|
| A. 条款固化（7 修订点、加法式、双语六形状、G4b/G6-4/G6-3） | **全部落盘并与裁定一致；无新增 G 判据；`tools/gates/**` 零改动** | Medium（`pre-change-sha256.txt` 台账两行不可复算；可整改） |
| B. 评估数据（议题②③④） | **来源数据、回执计数、双案数据均可复核；无白名单结论/自动入场主张** | Low（若干证据注记/来源措辞不精确） |
| C. 台账与边界 | **台账状态 R=0、D=1 与裁定一致；DEV_PLAN 与不动清单全部零改动** | Low（证据包 `.txt`/回执 `.json` CRLF；台账 P1.9 旧字段待 ⑧b 回填） |

**发现计数**：Critical 0 / High 0 / Medium 1 / Low 9（详见 §5）。无阻塞项，均可整改。

---

## 1. A. 条款固化事实核对（a①）

### 1.1 七个修订点逐项核对（CN / EN 同位）

| # | 修订点 | CN 行号 | EN 行号 | 磁盘事实 | 与裁定 |
|---|---|---|---|---|---|
| R-1 | 头部版本行 v1.97 / 2026-12-18 | `docs/DELIVERY_DIRECTIVE.md:3` | `docs/DELIVERY_DIRECTIVE_EN.md:3` | 均为 `v1.97`、`2026-12-18` | 一致 |
| R-2 | §0.3 表尾 v1.97 行 | `docs/DELIVERY_DIRECTIVE.md:145` | `docs/DELIVERY_DIRECTIVE_EN.md:145` | `\| v1.97 \| 2026-12-18 \| ...` 紧随 v1.96 行，位于 §0.3 表尾 | 一致 |
| R-3 | §3.2「脚本手段判定（v1.97）」三分类 | `docs/DELIVERY_DIRECTIVE.md:425` | `docs/DELIVERY_DIRECTIVE_EN.md:425` | 位于「例外扩展」(`:424`) 之后、`### 3.3` (`:427`) 之前；工具类 / 语义创作类 / 入库脚本类齐全；含 §1.7.3 三支、§1.7.2 末项、C.0bi 指针 | 一致 |
| R-4 | 附录 C.0bi + 例举闭集表 | `docs/DELIVERY_DIRECTIVE.md:2705-2727` | `docs/DELIVERY_DIRECTIVE_EN.md:2705-2727` | 位于 C.0bh 之后、`### C.1` (`:2728`) 之前；表 4 行（工具类 / 语义创作类 / 入库脚本类 / 边界例） | 一致 |
| R-5 | §12.4 OB-164 行 | `docs/DELIVERY_DIRECTIVE.md:1314` | `docs/DELIVERY_DIRECTIVE_EN.md:1314` | 紧随 OB-163 (`:1313`)；含触发/裁决人/日期/理由/依据五要素、性质标注（超白名单字面、用户直裁、不得作先例、只评估不入白名单、不扩展⑤⑥⑦）、`OB max 163→164` | 一致 |
| R-6 | §12.4 按比例抽查记录块 P128 行 | `docs/DELIVERY_DIRECTIVE.md:1331` | `docs/DELIVERY_DIRECTIVE_EN.md:1331` | 位于 P119 判定 (`:1330`) 之后；写明必抽三触发词不成立、P119 新窗首片、P120–P127 已 7 次盲审、不抽及理由去向 | 一致 |
| R-7 | §12.4 同类额度例外处置块 P128 行 | `docs/DELIVERY_DIRECTIVE.md:1346` | `docs/DELIVERY_DIRECTIVE_EN.md:1346` | 位于 P127 (`:1344`) 之后；字段 = 片号 P128 / 角色 ① / 例外形态 = 双案对照 / 同类第 2 例 / 去向 = 本块挂账；P126 第 1 例在 `:1341` | 一致 |

**证据形态（修订记录与 diff）**：
- `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md:12-13` 的改前/改后 SHA256 与磁盘逐字节一致：CN 改前 `909775f4…a5ab`（589971 B）→ 改后 `007879c0…721d`（595844 B）；EN 改前 `d4d067cc…9c2b`（718622 B）→ 改后 `50150c51…d52b`（725921 B）。改前哈希与 `HEAD` blob 一致，改后与工作区一致。
- `directive-changes.diff` 与 `git diff HEAD -- docs/DELIVERY_DIRECTIVE{,_EN}.md` **逐字节相等**（34,983 B / 166 行，无 BOM + LF）。
- `directive-revision-record.md:19-25` R-1–R-7 与 `:32` 六形状读数全部与实测一致。

### 1.2 守恒性与边界核对

| 检查项 | 结果 | 证据 |
|---|---|---|
| §3.2 既有句逐字未改（加法式） | **通过**：新旧 §3.2 块 8→9 行；旧行 missing=0；全文件删除行仅 1 行（即 R-1 版本行） | `docs/DELIVERY_DIRECTIVE.md:423-427`、`docs/DELIVERY_DIRECTIVE_EN.md:423-427`；`git diff -U0` |
| 未新增 G 判据 | **通过**：diff 未触及 §6.3；无新增 G 条款 | `git diff` 仅 7 处 hunk；§6.3 无改动 |
| `tools/gates/**` 零改动 | **通过**：`git status --porcelain -- tools/gates` 为空；`cjk-newwords.txt` 未改 | `tools/gates/cjk-newwords.txt`（whitelist 65 项） |
| CN/EN 六形状全等 | **通过**：行数 2794 / 2794；标题行号序列完全一致（各 163 个标题）；`**` 6726 / 6726；`\|` 4852 / 4852；空行 631 / 631；反引号 7718 / 7718 | 与 `directive-revision-record.md:32` 逐项一致 |
| numstat 对称 | **通过**：准则对 `+30/-1` 与 `+30/-1`；台账对 `+17/-0` 与 `+17/-0` | `git diff --numstat` |
| G3(b) 关键字段计数 | **通过**：新增行中 `OB-\d+` 6/6、`v1.\d+` 6/6、`P\d+` 24/24、日期 9/9、`C.0bi` 6/6、`SELFTEST`/`849/849`/`496.4`/`272K`/`1600`/`6000` 均 CN=EN | 两侧新增行机械计数 |
| G4b（新字未扩白名单） | **通过**：按 `g4b.js` 算法对 4 个变更 `.md` 的新增行复算：`newCjk=392`，`unknown=[]`（whitelist 65 项未扩） | `tools/gates/lib/criteria/g4b.js`；`docs/CODING_CONVENTIONS.md:17` |
| G6-4（数字 + 行等 4 形态） | **通过**：对 4 个变更文件新增行检查 `\d{2,}\s*行`、`\d{2,}/\d{2,}\s*行`、`\d{2,}\s*个?\s*文件`、`共\s*\d{2,}`，**0 命中** | `tools/gates/lib/criteria/g6.js:113-118` |
| G6-3（run-id 形态） | **通过**：对 7 条 `RUN_PATTERNS` 检查新增行，**0 命中** | `tools/gates/lib/criteria/g6.js:100-111` |
| 守恒句/既有条款只加注不改写 | **通过**：OB-161 行 (`:1311`)、§7.5/R7.1、§2.2 规则实体均未被修改（diff 中仅新增引用） | `git diff -U0` 仅 1 行删除（版本行） |
| 台账双语 numstat | **通过**：CN/EN 均 +17/-0；六形状不同属历史现状（§6.3 `docs/DELIVERY_DIRECTIVE.md:1430` 明确 G3 六形状仅限准则对） | `docs/DELIVERY_DIRECTIVE.md:1430` |

**A 域补充说明（Info/Low）**：C.0bi 表两处措辞相对 ①-主案拟句收紧/调整：`directive:2726` 移除「（含议题③ 若裁定的回执件校验工具）」（与裁定③不落工具一致）；`directive:2727` 将主案「脚本改写文件内容属机械变换仍可（归一）」收紧为「脚本对既有文件做编码 / 行尾归一属机械变换」（方向为收紧、符合 M2 缓解意图）。未改变三分类语义，但 `directive-revision-record.md` 未记该措辞收紧，建议在报告如实注记。

---

## 2. B. 评估数据核对（a②③④）

### 2.1 议题② · Flash 1214 ①⑤ 对照来源复核

| 核对项（证据文件位置） | 抽查来源与结果 | 结论 |
|---|---|---|
| 样本分组主控模型（`flash-1214-1-5-comparison.md:10-18`，均指 `docs/validation/*.md:4`） | P120/P121/P122/P123/P124/P125/P126/P127 八份报告第 4 行主控声明与表一致（V4 Pro Max ×2、Flash High ×1、Flash Max ×5） | **通过** |
| ①⑤ 位模型均为 V4 Pro（`:24`） | P121/P122/P123/P124/P125/P127 角色链行均写 ①⑤ V4 Pro；P126 角色链含 ①-双案；P120 报告头部无「角色链」行，但 `s2-identity-evidence.md:183,187` 列 ①、⑤ 均为 `DeepSeek V4 Pro (deepseek)` | 数据**通过**；来源措辞见 F-5 |
| P124 逐步骤时耗（`:25`） | `s2-sg8-revalidation-2.md:82`（§8 执行流水线）及 `:89,91,92,94-98,100`：297.8 / 249.1+443.4 / 321.0 / 496.1+310.8 / 1187.1 / 1762.2+968.3+629.4+521.0+234.7 / 628.1 / 414.8+194.1 / 759 s **全部一致** | **通过** |
| 其余片时耗「历史缺失」（`:26`） | 逐片检索 P120–P127：无其他片记录 ①⑤ 模型逐步骤耗时（P121/P125 命中项为测试/自测耗时，非模型耗时） | **通过** |
| 输出规模样本（`:27`） | P126 `s2-identity-observation-durability-protocol.md:173` 16,550 / 15,354 字符一致；P128 双案 17,368 / 25,631 字符、各 290 行与磁盘一致 | **通过** |
| 逐次成本「历史缺失」与不估算（`:28`） | P125 `s2-gate-reassessment.md:239`「不具备（R7.1 缺口；OB-161 待议）」一致；P124 `s2-sg8-revalidation-2.md:222`「credits 由 operator 侧计量，本报告不估算」一致；无换算/估算 | **通过** |
| 单价级对照（`:29`） | `docs/DELIVERY_DIRECTIVE.md:872`「Flash 0.15/0.6、V4 Pro 0.66/1.98」一致 | **通过** |
| R/D（`:30`） | P122 `:17`、P123 `:173`、P124 `:222`、P125 `:242`、P126 `:312`、P127 `:383` 均 R=0、D=0；P128 R=0、D=1 与裁定一致 | **通过** |
| 审查链拦截面（`:31`） | P124 `s2-sg8-revalidation-2.md:97` r5 残留 2 Medium 一致；P127 `s2-assembly-identity-wiring-2.md:213-214` r5 余 1 Medium（M2）一致；P126 r4 FINDINGS 有原文复审件 `04-reviews/07-re-review-sol-r4.md:5` 与 `DELIVERY_DIRECTIVE.md:1313`（OB-163）支持，但 P126 报告 §7.1 同处写 PASS（见 F-4） | 主结论**通过**；来源注记见 F-4 |
| P124 §19 派单表（设计/证据核对） | `s2-sg8-revalidation-2.md:240-241` `PRE-REVIEW: PASS WITH FIXES` → `RE-PREVIEW: PASS`；`:94` 一致 | **通过** |
| P126/P127 ⑤ r1/r2 PASS | `s2-identity-observation-durability-protocol.md:150-151`、`s2-assembly-identity-wiring-2.md:204-205` 均 PASS | **通过** |
| 不出白名单结论 / 不自动入场 | 三份证据均明示「不出白名单结论」「不自动入场、不入白名单」；§2.2 未改动 | **通过（无问题）** |

### 2.2 议题③ · 回执件机械复算

| 证据包 | 文件数（复算） | JSON 解析错误 | 六键缺失（精确 6 键集） | 空值 | `retryOf` 非空 | 与 `receipt-audit.txt` 对比 |
|---|---|---|---|---|---|---|
| P126 | 22 | 0 | 0 | 0 | 9 | 一致（`05-gates/receipt-audit.txt:1`） |
| P127 | 32 | 0 | 0 | 0 | 20 | 一致（`:2`） |
| P128（当前 tmp，在飞） | 3（01-design-main / 01-design-compare / 06-glm-batch1） | 0 | 0 | 0 | 0 | 一致（`:3`） |
| 合计 | 57 | 0 | 0 | 0 | 29 | 与 `ob161-receipt-artifact-assessment.md:16-19` 一致 |

- 复算结果与 `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/ob161-receipt-artifact-assessment.md:16-19`、`05-gates/receipt-audit.txt:1-4` **完全一致**（P126=22、P127=32、P128=3，缺失=0，retryOf 非空 9/20/0）。
- P126 22 件覆盖 ① 双案、②（含 3 整改）、③、⑤×2、⑥×3、盲审、⑦主读×4、⑦交叉、GLM×3、⑧a；P127 32 件覆盖 ②×10、③×4、⑦×5 读、Neon 等，与说明一致。
- **补充数据点（Info/Low）**：P126 两件 ① 回执共用 `stage = "01-design"`（`01-design-main.json` / `01-design-compare.json`）；P127/P128 无重复。证据文件未宣称 stage 唯一，但若未来案 A 工具按 ①-主案 `01-design-v4pro.md:148` 的「stage 唯一」校验，P126 历史包会命中；建议归档说明中补注。
- P128 回执件目前位于 `tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/`，证据文件 `:21` 已注明 ⑧a 迁入并重算清单，符合当前流程阶段。

### 2.3 议题④ · 双案数据复核

| 数据项 | ①-主 V4 Pro | ①-对照 Astra | 核对结果 |
|---|---|---|---|
| 字符 / 行数 | 17,368 字符 / 290 行 | 25,631 字符 / 290 行 | 与磁盘实算一致（按无 BOM 文本长度 + `splitlines`）；含 BOM 原始字节计数则各 +1 字符 |
| 时间戳差 | 00:47:15 → 00:55:12 ≈ 7m57s | 00:55:22 → 01:20:39 ≈ 25m17s | 与回执 `startedAt`（`01-design-main.json:4`、`01-design-compare.json:4`）及文件 mtime 一致 |
| 结论行 | 末行 `DESIGN: DONE`（L290） | 末行 `DESIGN: NEEDS_CLARIFICATION`（L290） | 一致 |
| 格式偏离 | 规范 `#`/`##`/`###` 结构 | 前 150 行重复草稿、粗体 `**§N**` 节标题、无 `##`；但「两份 §0–§12」说法不准确（见 F-3） | 偏离事实成立；描述有一处不准确 |
| 实付成本 | 逐次历史缺失；USD 单价 0.66/1.98 | **496.4 credits**（来源用户 UI 实读）；272K 输入 800 / 输出 4000 / 缓存读 40 / 缓存写 1000；1M 1600 / 6000 / 80 / 2000 Credits per 1M，「极高成本」 | 与 `02-stop1-ruling.md` 及 `03-eval/astra-comparison-data-point.md:17-18` 一致；报告 §8 待 ⑧ 落盘（见 §4） |
| 授权/性质 | OB-164 + §12.4 ① 例外块（同类第 2 例）；不得作先例、不入白名单 | 同左 | 与裁定一致 |
| 白名单结论/自动入场 | 无 | 无 | **通过（无问题）** |

---

## 3. C. 台账与边界核对

| 核对项 | 结果 | 证据 |
|---|---|---|
| `REMAINING_SLICES.md` P128 段状态行 | **一致**：`🔄 进行中（2026-12-18；停点 1 五项全采，②–⑩ 执行中；R = 0、D = 1）` | `docs/t027/REMAINING_SLICES.md:3276,3281` |
| `REMAINING_SLICES_EN.md` P128 段状态行 | **一致**：`🔄 in progress (2026-12-18; stop point 1 five-candidate adoption, ②–⑩ executing; R = 0, D = 1)` | `docs/t027/REMAINING_SLICES_EN.md:3263,3268` |
| R=0 / D=1 与裁定、step0 基线一致 | **一致**：裁定接受 D=1；`step0-baseline.md:5-6` 记 R=0/D=0 基线 + D=1 偏差；台账记 R=0、D=1；证据 `00-briefing.md` 存在且 `SHA256SUMS.txt:1` 哈希复算通过 | `tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/00-step0/step0-baseline.md:5-6`、`02-stop1-candidates.md:81` |
| `docs/DEV_PLAN{,_EN}.md` 零改动（按裁定不登记 P1.9） | **通过**：`git status --porcelain -uall` 无 DEV_PLAN；裁定依据 `docs/DELIVERY_DIRECTIVE.md:305`（§1.8.2 准则治理片不登记 DEV_PLAN）与 `:1075`（§11.2 不回写 DEV_PLAN）在位 | `git status`；`docs/DELIVERY_DIRECTIVE.md:305,1075` |
| 不动清单（CONTRACTS 对、门表、CHECKLIST_v108 及更早、P124–P127 报告/证据包、schemas/fixtures 157、README、SECURITY.md、`tools/gates/**`、sessbridge） | **全部零改动**：仓库 `git status --porcelain -uall` 仅 4 个修改文件（准则对 + 台账对）与 P128 证据包未跟踪目录；对 P124–P127 报告/证据包、ADR_REGISTER 等指定路径 `git status` 为空；sessbridge 工作区干净 | `git status --porcelain -uall`；`git -C d:\LZProjects\sessbridge status --porcelain` 空 |
| 报告对 `docs/validation/p128-candidate-topics-governance{,_EN}.md` | 当前**尚未落盘**（`Test-Path` 均 False）——按流程为 ⑧a 交付物，非 ③ 阻塞 | 证据文件 `flash-1214-1-5-comparison.md:43`、`astra-comparison-data-point.md:42` 已预留落点 |
| 证据包 MANIFEST / SHA256SUMS | **当前仅覆盖步骤 0 初始 2 件**（`MANIFEST.md:10-13`、`SHA256SUMS.txt:1-2`）；包内现有 8 个载荷件（另 `03-verify/`、`04-reviews/` 为空目录）；已列 2 件哈希复算均匹配；待 ⑧a 按 G8-a/G8-b 全量刷新 | `MANIFEST.md:10-13`、`SHA256SUMS.txt:1-2` |

---

## 4. 发现与待整改项

| ID | 严重度 | 位置 | 事实与建议 |
|---|---|---|---|
| F-1 | **Medium** | `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/pre-change-sha256.txt:3-4` | 该文件记录的台账两行哈希 `01be41cb…`（616582 B）/ `cae19d00…`（701097 B）与 `HEAD` blob（`08910272…`/610928 B、`f88f9c32…`/694620 B）及当前工作区（`bf311653…`/616565 B、`358db6a1…`/701077 B）**均不一致**；仅第 1-2 行准则哈希与 HEAD/当前一致（且 `directive-revision-record.md:12-13` 的哈希正确）。请 ⑧a 前刷新该快照或加注其记录时点/适用范围（说明只覆盖准则对，或重算台账当前基线）。 |
| F-2 | Low | `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/pre-change-sha256.txt:1-4`、`05-gates/receipt-audit.txt:1-4`、`SHA256SUMS.txt:1-2`、`tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/06-glm-batch1.json:1-8` | 4 个文件含 CRLF（`.txt` 应 UTF-8 without BOM + LF，`.json` 应 without BOM + LF；见 `docs/CODING_CONVENTIONS.md:16-17`）。注意 `SHA256SUMS.txt` CRLF 可能让标准 `sha256sum -c` 读取路径带 `\r`；建议 ⑧a 归档前统一转 LF 并重算。 |
| F-3 | Low | `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/astra-comparison-data-point.md:15`；`tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-candidates.md:18` | 格式偏离描述称「正式标题前出现两份 §0–§12 片段」不实：正式标题在 L151，标题前 L3–L144 为**一份** §0–§12 草稿，标题后 L153–L290 为 §0–§9（共 23 个 `**§` 节标题，无 §10–§12）。另「超长行多」实测仅 1 行 >500 字符（7 行 >400）。建议报告改写为「正式标题前 150 行为一份完整 §0–§12 草稿，正式标题后正文以 `**§N**` 续写 §0–§9、无 `##`」。 |
| F-4 | Low | `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/flash-1214-1-5-comparison.md:31` | 该行断言 P126 ⑦ r4 为 FINDINGS（正确，原始复审件 `…/P126-…/04-reviews/07-re-review-sol-r4.md:5` 与 OB-163 `DELIVERY_DIRECTIVE.md:1313` 支持），但未注明 `docs/validation/s2-identity-observation-durability-protocol.md:159`（§7.1 表）仍写 `RE-REVIEW: PASS` 的内部冲突（该报告 `:21`、`:168`、`:330` 写 FINDINGS）。建议补上冲突注记并引用 OB-163/原始复审件，避免「按所指报告复核」出现反例。 |
| F-5 | Low | `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/flash-1214-1-5-comparison.md:24` | 来源列写「各片报告头部『角色链』行」；P120 报告头部（`docs/validation/s2-identity-evidence.md:3-4`）无角色链行，①⑤ 模型信息实际在 `:183,187`。数据本身正确，建议来源改为「各片角色链/审查链节（P120 见 §… 表）」。 |
| F-6 | Low | `tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/01-design/01-design-v4pro.md:47,112-113` | 两处把 P124 执行流水线时耗来源写成「P124 §4」；实际为 `docs/validation/s2-sg8-revalidation-2.md:82` 的 **§8**（`## 8 变更概要与执行流水线`，数据在 `:88-100`；§4 是「七项口径逐项结果」）。证据文件 `:25` 已正确写 §8；报告转录时请采用 §8 锚点。 |
| F-7 | Low | `docs/t027/REMAINING_SLICES.md:3287`、`docs/t027/REMAINING_SLICES_EN.md:3274` | 台账 P128 段「文档同步」字段仍含 `docs/DEV_PLAN{,_EN}.md` P1.9（起跑时文本），与裁定「不登记 DEV_PLAN P1.9」在字面上不一致；按裁定该冲突应在报告/回执登记，请 ⑧b 在完成记录或报告如实回填该裁定去向。 |
| F-8 | Low | `docs/DELIVERY_DIRECTIVE.md:2726-2727`；`docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md:22` | C.0bi 两处措辞相对 ①-主案拟句收紧（见 §1.2 补充）；语义与裁定一致，但修订记录只在 R-4 写「4 行闭集表」，未记录相对 ①-主拟句的收紧，建议报告如实注记。 |
| F-9 | Low | `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/MANIFEST.md:10-13`；`SHA256SUMS.txt:1-2` | 证据包已含 02-directive/03-eval/05-gates 共 8 个载荷件，但 MANIFEST/SHA256SUMS 仅覆盖 2 件（已验证这 2 件哈希正确）。属 ⑧a 待刷新事项；若 ⑧a 遗漏将触发 G8-a/G8-b 缺件。 |
| F-10 | Info | `docs/DELIVERY_DIRECTIVE.md`（全篇） | 题述核依据「§17.3」在 `DELIVERY_DIRECTIVE.md` 全篇未检出（grep 无 `17.3`）；D=1 相关现行条文为 §13.1.10 (`docs/DELIVERY_DIRECTIVE.md:1393`)、§13.3.17 指针 (`:1456`) 及 §5.1 临时件 D 计数/自愈 (`:571-581`)。请确认题述编号是否为笔误（可能指 §13.3.17）。 |

其余核对项（A 域 7 修订点、加法式守恒、六形状、numstat、G4b/G6-3/G6-4、B 域 ②③④ 数据与计数、C 域状态与零改动边界）均**未发现问题**，不另列。

---

## 5. 不可测项与只读限制

- 未运行 `node tools/gates/gate.js --selftest`（避免向 `tmp/gates-cache` 写缓存）；改以 `tools/gates/**` 零 diff + G4b/G6 判据源码只读复算支撑，SELFTEST 仍待 ⑨ 实测。
- 未运行 `go build/vet/test`、`npm contracts`（本片 docs-only、无 Go/契约/schema 改动；只读约束下不触发构建）。
- `docs/validation/p128-candidate-topics-governance{,_EN}.md` 报告对尚未生成（⑧a 交付物），故报告 §7/§8 的实际文字（含盲审理由、UI 单价完整标签与「极高成本」）**当前不可测**；证据包已具备相应数据（`astra-comparison-data-point.md:17-18`、`flash-1214-1-5-comparison.md:3-4`）。
- ⑧a 证据包全量 MANIFEST/SHA256SUMS 尚未刷新（F-9），待 ⑧a 复核。
- 本轮未改写任何文件；收尾 `git status --porcelain=v1` 结果与核对对象一致（4 个 ` M` 文档 + `?? docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/`）。

TEST: DONE
