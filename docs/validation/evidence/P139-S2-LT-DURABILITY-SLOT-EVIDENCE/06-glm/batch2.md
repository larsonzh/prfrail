# P139 GLM Batch-2 — 报告对（CN/EN）双语镜像审计报告

- 审计角色：GLM batch-2 bulk assistant（只读审计；本文件为唯一写出件）
- 审计日期：2026-12-25
- 审计对象：`docs/validation/p139-s2-lt-durability-slot-evidence.md`（CN，601 行 / 76,993 B）与 `docs/validation/p139-s2-lt-durability-slot-evidence_EN.md`（EN，601 行 / 81,456 B）
- 审计输入：两份报告全文；`docs/CONTRACTS.md` / `_EN.md` 耐久等级与记录类覆盖边界句；`02-stop1/02-stop1-ruling.md`（38 行）、`02-stop1-ruling-r5.md`（22 行）；`05-evidence/premise.json`、`matrix/verdict.json`、`matrix/reconcile.json`、`journal.jsonl`、目录计数；`04-reviews/07-r5-closure.md`、`02-implement-fix7.md`（存在性）
- 方法：本轮独立实测——字节级比对（BOM/EOL 检测、标题序列扫描、`sixstage`/`artifacts` 围栏逐字节 diff、占位符逐处定位、禁用词逐行扫描含围栏状态标记）；证据侧独立复核（JSON 解析 + 行数/递归计数 + 数学复算），不采信报告自身转述；`G6-4` 形态按准则 v1.76 §6.3 作用域子规则口径判定
- 结论速览：**MIRROR PASS WITH 1 FINDING** —— 结构/编号/占位符/关键数字/禁用词/G6-4 全部通过且与证据相符；唯一实质发现 **F-B2-1**：EN 侧 `sixstage` 围栏 1 个词被翻译（3 字节差），违反「逐字转录」口径

## 1 结构与编码

| 项 | CN | EN | 结果 |
| --- | --- | --- | --- |
| 编码 / EOL | UTF-8 BOM + LF（CRLF=0） | UTF-8 BOM + LF（CRLF=0） | ✅ |
| 行数 | 601 | 601 | ✅ 一致 |
| 标题数量与编号序列 | 23（15 个数字节 + 3.1/3.2/3.3 + 5 个非编号子节） | 23 | 数字序列逐位相等；非编号子节（⑥ r1 转录 / ⑧a 自查 / 审查输入包 / 可证伪性 / 派单表）位置对齐 ✅ |
| 围栏配对 | `sixstage` ×1、`artifacts` ×1（``` 标记共 4，闭合无孤儿） | 同 | ✅ |

## 2 围栏逐字节比对

| 围栏 | CN 字节 | EN 字节 | 结果 |
| --- | --- | --- | --- |
| `artifacts` | 25,065 | 25,065 | ✅ 逐字节一致；235 条目全部 `repo` 尾标；235 个路径在磁盘全部存在（缺失 0） |
| `sixstage` | 13,089 | 13,086 | ⚠️ **F-B2-1**：唯一差异 = 围栏第 13 行列 92：CN「…与 fix2 **已闭合**的 R-1 先例不一致…」vs EN「…与 fix2 **Closed**的 R-1 先例不一致…」；除该词外逐字节相同 |

- **F-B2-1（Medium）**：EN 镜像把 ⑥ r1 原文中的「已闭合」译成「Closed」，破坏两报告均声称的「⑥ r1 逐字转录（原文不改写 / text unchanged）」口径。语义等价（差 3 字节 = UTF-8 下「已闭合」9 B −「Closed」6 B），但逐字围栏要求字节一致。建议：⑧/⑨ 责任人将 EN 围栏第 13 行改回 CN 原词（其余 12,000+ 字节不动）后复跑 G3-a / G6 组。

## 3 关键数字与主张 vs 证据（本轮独立实测）

| # | 报告主张 | 证据实测 | 结果 |
| --- | --- | --- | --- |
| 1 | H-1-A 口径句：证据满足 (a)(b)(c)；接线因 CONTRACTS 记录类覆盖边界冲突暂缓；生产 L/T 恒 `unproven`；不宣称 S-G1/S-G8 解锁 | `02-stop1-ruling.md` 含 H-1-A / 仅取证暂不接线 / 覆盖边界 / B7 / H-1-B 否决 / H-1-C / P140 全名，全部命中；`CONTRACTS.md` L245 与 `CONTRACTS_EN.md` L239 均有「记录类覆盖边界 / record-class coverage boundary」原句（三态等级 + 判定单元 =（平台 × 前提 P）+ R/C 与 L/T 互不外推） | ✅ |
| 2 | N=5 单格 0/5 的 95% 单侧上界 ≈45.1%（iid、单格、不合并） | 数学复核 1 − 0.05^(1/5) ≈ 45.07% ✓；CN/EN 各恰 1 处；iid 假设与「不得跨格或跨类合并」两侧齐备 | ✅ |
| 3 | 载荷 L=632 B / T=2312 B + SHA-256 | `premise.json`：632 / 2312、SHA `9cae4ed9…f3e8` / `8b9f69fa…4541` 逐字一致；CN/EN 各 2 处（§1/§5）；P136 字面 629/2300 仅出现在「不得沿用」句 | ✅ |
| 4 | 50 轮（L/T 各 25；5 stages × N=5） | `premise.json`：`roundsPerCell=5`、`classes=[L,T]`、stages 恰 5 个；`verdict.json`：L/T `roundsPlanned=25`、`roundsObserved=25`、`totalRounds=50` | ✅ |
| 5 | 区分力门 neg 20/20、pos 10/10 | `verdict.json`：每类 `negativeControls 10/10`、`positiveControls 5/5` ⇒ 合计 20/20 与 10/10；`discriminationGate=true` | ✅ |
| 6 | 机制证据 5/5 + 5/5 | `verdict.json`：每类 `mechanismHeaderWritten=5`、`mechanismHeaderSynced=5` | ✅ |
| 7 | journal 50/50 | `journal.jsonl` 实测 50 行；`journalBindings=50` | ✅ |
| 8 | 归档 157 件 | `05-evidence/` 递归计数 157；`rounds/` 目录 50 | ✅ |
| 9 | 状态分布 L/T 各 absent=15 / dispatched-unknown=10 / corruption=0 / void=0 | `reconcile.json` 逐字段一致（total=50） | ✅ |
| 10 | `dispatched-unknown` ≠ store 级 `unknown-block` | CN/EN 各 2 处对照句（§1 术语条） | ✅ |
| 11 | P135 提升腿维持阻断、未解除、未代执行 | CN/EN 各 4 处 P135 陈述（§1/§4/§14 等） | ✅ |
| 12 | 其余对称计数 | 25/25 ×4、20/20 ×3、10/10 ×5、5/5 ×10、50/50 ×10、`unproven` ×7、`powerLossCovered` ×3、`TerminateProcess` ×2、`reopen.state` ×5、PID ×4 —— CN/EN 完全对称 | ✅ |

停点裁定引文核对：r5 裁定（22 行）含「不追加第 6 读 / `reopen.state` / `round-reopen-state-empty` / PSScriptAnalyzer / ADR-065 / 第 5 例 / 双 shell」全部关键词；r5 收口件 `07-r5-closure.md` 与 ② 整改件 `02-implement-fix7.md` 在盘。✅

## 4 禁用句式扫描（区分否定 / 边界 / 禁止清单语境）

逐行扫描（含围栏状态标记）。**全部命中均为否定、前提边界或「禁止句式」清单语境，无任何成就式断言**：

| 词 | CN 命中 | EN 命中 | 语境归类 |
| --- | --- | --- | --- |
| 断电 | 10（L7/L16 边界、L28「非断电」、L34 禁止清单、L131F/L194F 围栏、L210 ⑧a 自查检索描述、L225 边界、L287「非断电」、L358 未覆盖） | 围栏中文 2（L131F/L194F，与 CN 同句）+ 正文 "power loss" 8（L7/L16/L28 not power loss/L34/L210/L225/L287/L358） | 全部否定/边界 ✅ |
| 永久 / permanent | 2（L34 禁止清单、L194F 围栏禁止清单） | L34 英文清单 + L194F 围栏中文（同句） | ✅ |
| 长期 / long-term | 2（同上两行） | 同上 | ✅ |
| 跨前提 / cross-premise | 2（同上两行） | 同上 | ✅ |
| 解锁 / unlock | 7（L7、L9「门解锁」、L19、L34、L131F、L194F、L358） | 7（L7/L9 "gate unlock"/L19/L34/L358 英文 + L131F/L194F 围栏中文） | 均为「不宣称…解锁」/禁止清单 ✅ |
| S-G1 / S-G8 | 6（L7/L19/L34/L131F/L194F/L358） | 6（同分布） | ✅ |
| 裸 `proven`（排除 `unproven`） | 13（L34 禁止清单、L85/L122F/L135F/L143F/L149F/L169F/L170F 围栏内证据级 `VERDICT proven`、L210 检索描述、L225 可证伪边界、L239/L250 审查发现条目） | 14（同语境 + L39 "H-1 claim is proven on disk"= 裁定引文「实证成立」的译词） | 无生产 L/T `proven` 断言；`VERDICT proven` 均限定「证据级、非生产判定」 ✅ |

- MANIFEST 定稿断言：CN「已定稿」仅 2 处且均为否定（「未定稿」「不得宣称证据包已定稿」）；EN 对应 "not final" / "must not be claimed final"。✅
- ⑨ 通过断言：无（⑨ 相关 24 处全部为 `[⑨ 回填]` 占位）。commit / push 执行断言：无（§1/§11/§14 均为「未执行」表述）。✅

## 5 G6-4「数字 + 行」形态

| 文件 | 命中 | 定性 |
| --- | --- | --- |
| CN | 1 处（L136F，围栏内：「`journal.jsonl` 50 行」） | 事实计数且与证据一致（journal 实测 50 行）；位于已闭合且五段按序的 `sixstage` 围栏体，按准则 v1.76 §6.3 G6-4 作用域子规则豁免。非问题 |
| EN | 0 处（正文用 "50 entries" 表述） | ✅ |

## 6 占位符清单与状态

| 槽 | 行号（CN = EN 完全一致） | 数量 | 状态 |
| --- | --- | --- | --- |
| `[⑨ 回填]` | 21, 82, 242, 244, 245, 256, 289, 295–311 | 24 | 未回填；无定稿断言。L82 明示 MANIFEST「未定稿」；L256 为「⑧a 时点预检（非 ⑨ 定稿）」且 G7-b/G8-b 留空待复跑 |
| `[⑧b 回填]` | 22, 100, 101, 321（×2）, 322, 351, 352 | 8 | 未回填（GLM 输出收口、⑧b 状态） |
| `[⑧c 回填]` | 315, 316 | 2 | 未回填（§10 清洁两条） |
| `[⑩ 回填]` | 330–335 | 6 | 未回填（§12 六槽；仅登记「预期请求」＝计划，非执行断言） |

## 7 前序审查义务覆盖核对（无缺项）

| 义务项 | CN | EN | 结果 |
| --- | --- | --- | --- |
| ⑦ Sol r5 FINDINGS 由用户方案 A 闭合（非 PASS 终态如实登记） | 「方案 A」×10（§1/§6/§7/§8/§11/§13/§14） | option A ×5 + option-A ×5 = 10 | ✅ |
| Neon 交叉发现 N-1..N-7（Medium 3 / Low 3 / Info 1，逐项闭合或登记） | Neon ×21 | ×21 | ✅ |
| ⑤ R-1..R-10 / ⑥ I-1、I-2 / 盲审 BF-1 逐条登记 | §7 表逐条 | §7 表逐条 | ✅ |
| P138 残余 L-1 / F-4 / L-3 / M-2 终态 | F-4 ×12、L-3 ×6、M-2 ×4（§6/§7 终态段） | 同 | ✅ |
| ADR-065 额度例外第 5 例（不得作先例、§7.5 挂账 +1） | ADR-065 ×9、「第 5 例」×7 | ×9、"5th" ×7 | ✅ |
| P140 候选（未启动） | P140 ×8 + 全名 ×2 | ×8 + 全名 ×2 | ✅ |
| GLM 批次状态（批次 1 实派、批次 2/3 未派如实登记、输出收口 `[⑧b 回填]`） | GLM ×12 | ×12 | ✅（见 I-B2-1） |

## 8 信息性注记（非缺陷）

- **I-B2-1（时序）**：`06-dispatch-receipts/` 现盘面 25 件，含本批次 `06-glm-batch2.json`；报告 §11「24 件」系 ⑧a 时点快照（本批次回执在其后落盘）。非报告错误；⑧b 收口时应把计数更新为 25 并补登记 GLM 批次 2 状态。
- **I-B2-2（译法对称）**：EN 对「方案 A」采用 option A / option-A 两种连字变体（5+5=10，与 CN 对称）；仅风格差异，无内容缺漏。

## 9 审计声明

- 本批次为只读审计：除写出本文件外未创建、修改或删除任何仓库文件；未执行 `git add` / `commit` / `push`；未触碰 `d:\LZProjects\sessbridge`。
- 全部读数为本轮独立实测（字节 diff、JSON 解析、行数与递归计数、逐行模式扫描、数学复算），与既有报告及 GLM 批次 1 读数互相独立。
- 遗留：F-B2-1（EN 围栏 1 词）交 ⑧/⑨ 责任人处置；`[⑨/⑧b/⑧c/⑩ 回填]` 按报告自身计划待回填。

GLM-BATCH2: DONE
