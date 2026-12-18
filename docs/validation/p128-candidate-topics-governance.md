# P128 报告：CANDIDATE-TOPICS-GOVERNANCE（候选议题治理 · docs-only · 停于 ⑩ 不提交）

- 切片：`CANDIDATE-TOPICS-GOVERNANCE`（P128；来源 = v108 快照 §四/§六候选议题治理片选项：脚本手段判定 / Flash 1214 ①⑤ 对照评估 / OB-161 回执件机制 / GPT-6.3 Astra ① 位对照实测）· 分级 [SLICE] · 治理 + 评估混合（docs-only；准则改动按停点 1 裁定）· 规模 M-L · 中低风险（议题① 触准则语义）
- 日期：2026-12-18 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `32547bd` · 准则 v1.96 → v1.97（MINOR）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index / tree changed=0、ci changed=2）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 主案 1 读 + ① 对照 `deep-reasoner` + `GPT-6.3 Astra (copilot)` 临时授权 1 读（OB-164；合计 2 读）· 停点 1 真实停点（用户 2026-12-18 裁定 a–e 五项全采 + 三处补充）· ② 不派 · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3 · ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1（同环）· 盲审不抽 · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM ×3 批量辅助（batch1/2/3 均完成）· 探针 0 · 非试点、无顺延（ADR-051 双轨①）
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、无提升腿、探针 0
- 边界：准则改动面仅 §3.2 + §12.4 + 版本包 + 附录 C.0bi；零门表 / CONTRACTS / schemas / fixtures（157）/ `tools/gates/**` / 生产代码 / `docs/DEV_PLAN{,_EN}.md` 改动；停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）；本片未执行提交或推送

> **全文口径总注**：本报告所有准则条款叙述以 `docs/DELIVERY_DIRECTIVE{,_EN}.md` 磁盘原文为准，行号仅作定位提示；本稿为 ⑧b 终稿（⑧a 初稿 + ⑧b 回填），读数与结论取自证据包 `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/` 与工作区实读；证据包终态 59 件载荷 / 61 件证据文件，MANIFEST 与 SHA256SUMS 按终态重建；本片不宣称任何门解锁或白名单结论。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 治理 + 评估混合（docs-only；停点 1 裁定议题① 固化 + ②③④ 只评估 / 归档）；② 不派（仅当停点 1 含实现）、③ 必派（G7-g）；门表零改动、CONTRACTS 零修订、schemas / fixtures 157 零改动、`tools/gates/**` 零改动、生产代码零改动；探针 0；非试点、无顺延 |
| 停点 1 | 已由用户 2026-12-18 裁定，a–e 五项全采 + 三处补充（§2）；① 双案 2 读（V4 Pro 主 1 + Astra 对照 1，OB-164 + §12.4 ① 例外块同类第 2 例）；⑦ 档位锁定为 Sol Max 1+3 + Neon Extra High 交叉 1；盲审不抽；D = 1 自愈接受（P119 D-1 先例） |
| 四议题处置 | ① 脚本手段判定固化（§3.2 加法式条款 + 附录 C.0bi 例举闭集，v1.96→v1.97 MINOR）；② Flash 1214 ①⑤ 对照只评估（基线 P120/P121，Flash 窗口 P122–P127 + P128 在飞；不出白名单结论）；③ OB-161 回执件机制只评估 + 数据点归档（案 A 即时落盘为主、案 B transcript 仅对账候选；不落工具、不改 R7.1，OB-161 维持待议）；④ Astra ① 对照数据点归档（不自动入场、不入白名单，成本口径 = 用户 UI 实读 + 实付 496.4 credits） |
| 审查链 | ③ `TEST: DONE`（Critical 0 / High 0 / Medium 1 / Low 9 / Info 1）→ ⑤ r1/r2 `PRE-REVIEW: PASS WITH FIXES` → ⑥ r1 `INDEPENDENT SCAN: FINDINGS`（2 Medium）→ r2 `INDEPENDENT SCAN: PASS` → ⑦ Sol r1 `FINAL REVIEW: FINDINGS`（7 Medium + 2 Low）→ r2 `RE-REVIEW: FINDINGS`（1 Medium + 2 Low）→ r3 `RE-REVIEW: PASS` → Neon `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）→ Sol r4 收窄 `RE-REVIEW: PASS`；盲审不抽 |
| 门禁 | ④ 本地验证：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0；`GOOS=linux` vet / build exit=0；npm contracts 4/4 且 `fixtureCount` 157；gate selftest `SELFTEST: PASS 849/849`；终态三作用域 `TOTAL_FAIL=0`、G4b `unknown=[]`（`05-gates/gate-final-{tree,index,ci}.txt`、`selftest-final.txt`）；证据包 59 件载荷 / 61 件证据文件（`SHA256SUMS` 0 失配） |
| 计量 | 探针 0；R = 0、D = 1；① 合计 2 读；派单回执件 P128 17 件（`retryOf` 非空 5 件，P126 22/9、P127 32/20，三片合计 71/34，最终审计时点见 `05-gates/receipt-audit.txt`）；GLM ×3 完成（batch1/2/3）；⑧ ⑧a + ⑧b |
| 收口 | 停于 ⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填；仅 origin SSH，绝不 gitee）；本片未执行提交或推送；§12 回填槽登记；证据包终态 59 件载荷 / 61 件证据文件（MANIFEST 与 SHA256SUMS 已重建）；GLM batch1/2/3 完成；⑧c 由主控在 ⑧b 后执行 |

## 2 停点 1 裁定转录

### 2.1 五项候选与补充（用户 2026-12-18）

| 候选 / 补充 | 裁定内容（转录） |
|---|---|
| a 四议题处置 | ① 脚本手段判定 = 固化：§3.2「例外扩展」之后、§3.3 之前加法式新增三分类条款（工具类 / 语义创作类 / 入库脚本类）+ 附录 C.0bi 例举闭集；升版 v1.96→v1.97（MINOR）+ §0.3 变更日志条目；不新增 G 判据；守恒句只加注不改写；每处修订附 hunk + 改前 / 改后 SHA256；② Flash 1214 ①⑤ 对照 = 只评估（基线 P120/P121，Flash 窗口 P122–P127 + P128 在飞；无记录写「历史缺失」；不出白名单结论）；③ OB-161 回执件机制 = 只评估 + 数据点归档（P126/P127/P128 三片即时回执件；案 A 即时落盘为主、案 B transcript 扩展仅作对账候选；不落工具、不改 R7.1；OB-161 维持待议；② 不派）；④ Astra ① 位对照 = 采用为对照数据点并完整归档；不自动入场、不入白名单；是否入场另行裁定（若入场另立治理片） |
| a 补充 · 成本口径 | 用户 2026-12-18 UI 实读单价：272K = 输入 800 / 输出 4000 / 缓存读 40 / 缓存写 1000；1M = 输入 1600 / 输出 6000 / 缓存读 80 / 缓存写 2000（Credits per 1M，UI 标「极高成本」）；本次实付 496.4 credits（来源 = 用户 UI 实读）；单列、不与 USD 换算、不估算；数据点入报告 §8 |
| b 双语守恒 | 采纳主案计划：CN/EN 逐句等价、六形状 + numstat 对称、G4b 预检改写规避绝不扩白名单、G6-4 规避、每处修订附 hunk + SHA256；§3.2 既有句逐字不动、判据本体零改动 |
| c 波及面 | 必改清单照候选 c 执行；P1.9 冲突裁定 = 不登记 `docs/DEV_PLAN{,_EN}.md` P1.9（§1.8.2 / §11.2 规范优先），冲突在报告 / 回执如实登记，不改变准则；显式不动清单逐项守住（CONTRACTS 对、门表、v108 及更早快照、P124–P127 报告 / 证据包、schemas / fixtures 157、README、SECURITY.md、`tools/gates/**`、sessbridge） |
| d 环境 | 确认（Windows 本机、无 VM / 代理 / 提升腿、探针 0；UNCOVERED 引 P124 口径；DR-23 同断言串只登记不修） |
| e 试点与模型轮次 | 确认非试点、无顺延（登记位 33 不变）；确认 ① 双案临时授权（OB-164 + §12.4 ① 例外块登记，同类第 2 例，四要素 + 性质标注，不得作先例）；其余轮次照起跑锁定、不加轮不升档；⑦ 档位锁定 = 含准则语义改动 ⇒ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1+3 + `Gemini 4 Neon (copilot)` Extra High 交叉复核 1 读（双腿同环、计数按两轮）；盲审 = 不抽（理由记入报告 §7 + §12.4 抽查记录块一行，不占 OB 号） |
| 三处补充 · 自愈与收口 | D = 1 自愈登记 = 接受（P119 D-1 先例口径，如实登记、不虚报）；裁定后无人值守推进 ②→⑩（按裁定面执行；② 不派、③ 必派 ≥1 含 G7-g）；⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填；仅 origin SSH，绝不 gitee） |

- 转录口径：照录 `02-stop1/02-stop1-ruling.md`；裁定 a④ 成本口径与 Astra 临时授权按原文登记。
- 盲审理由纠正：停点 1 裁定括注理由（P120–P127 已 7 次盲审超 1/4 比例）在实现阶段按 ⑦ r1 纠正为「必抽与按比例分列、7 次身份语义必抽不计入比例分子，最近四个已收尾切片 P124–P127 全属必抽、按比例候选为 0，非必抽 P119/P122/P128 第 3 片未满 4」；结论「不抽」保留，§12.4 抽查记录块 P128 条目按纠正后理由落盘。

## 3 变更概要

### 3.1 准则修订点 R-1–R-7

| 编号 | 位置 | 修订要点 | 对应裁定 |
|---|---|---|---|
| R-1 | 头部版本行（CN / EN 同位） | `v1.96` / `2026-12-10` → `v1.97` / `2026-12-18` | a① 升版 MINOR |
| R-2 | §0.3 变更日志表尾 | 新增 `v1.97` 行（四栏：版本 / 日期 / 变更要点 / 受影响的在飞切片） | a① |
| R-3 | §3.2「例外扩展」之后、§3.3 之前 | 加法式新增「脚本手段判定（v1.97）」段：工具类 / 语义创作类 / 入库脚本类；按是否新增或改写产品语义判定；既有编排工件例外与附录 C 例外保留；原样落盘可追溯子代理补丁仍属机械集成（须过三重校验）；三类归属与是否升级两轴分列（升级按 §1.7.3 三支、边界模糊按 §1.7.2 歧义项）；指向 C.0bi | a① 条款固化 |
| R-4 | 附录 C.0bh 之后、C.1 之前 | 新增 `### C.0bi P128 CANDIDATE-TOPICS-GOVERNANCE（v1.97）` 块：作用域声明（元信息表仅留痕无正文效力；例举闭集表为 §3.2 引用的分类示例闭集附表，不独立增设规则语义）+ 元信息表 + 例举闭集表（4 条：工具类 / 语义创作类 / 入库脚本类 / 边界例）+ 表注 | a① 例举闭集 |
| R-5 | §12.4 OB 表尾（OB-163 之后） | 新增 `OB-164`（`GPT-6.3 Astra (copilot)` ① 对照位临时授权；§1.7.4 五要素；性质标注；成本口径带标签 + 实付 496.4 credits；OB max 163→164） | a④ / e 临时授权 |
| R-6 | §12.4 按比例抽查记录块 | 新增 P128 判定行（不抽；强制 vs 按比例分列、必抽 7 次不计入分子、最近四个已收尾 P124–P127 全必抽、非必抽 P119/P122/P128 第 3 片未满 4） | e 盲审 |
| R-7 | §12.4 同类额度例外处置块 | 新增 P128 条目（① 双案对照，同类第 2 例；P126 为第 1 例；去向 = 本块挂账） | e 额度例外 |

### 3.2 守恒、形状与固化读数

| 项 | 读数 |
|---|---|
| CN 字节 / SHA256 | `597724` / `c4f3341a2d50de9265d21a115b48413d3ddce90d87234b6328971b6cb0da0742` |
| EN 字节 / SHA256 | `728428` / `3c3782bd079ba3e90baaaa08315ee96b6058f41217cc019ba16dc91dd199e1b4` |
| 六形状（CN / EN） | 内容行数 2797/2797；标题行号序列全等（163 个标题）；加粗 6728/6728；竖线 4852/4852；空行 633/633；反引号 7720/7720 |
| `git diff --numstat` | CN +33/-1、EN +33/-1 对称 |
| `directive-changes.diff` | 39376 字节；与 `git diff HEAD` 逐字一致 |
| 守恒与边界 | §3.2 既有各句逐字未改；唯一删除行为版本行；未新增 G 判据；`tools/gates/**` 零改动；SELFTEST 849/849；零门表 / CONTRACTS / schemas / fixtures 157 / 生产代码 / `DEV_PLAN` |
| 改前 / 改后哈希 | 改前 CN `909775f4e1303b3719b32127d319c7201228a023beaffec5e556a3896033a5ab`（589971）/ EN `d4d067cc30f5e8499c4d31f903e4934e3e9136d4daed42c3c9c87f2a2ff89c2b`（718622）；改后同上两行；记录见 `02-directive/directive-revision-record.md` |
| 改写规避 | CN 拟句计数尾词误用「行」触发 G6-4 ⇒ 改「P128 条目」；EN 拟句成本句误用 run 标识形态触发 G6-3 ⇒ 改写为 `actual charge = 496.4 credits (source = user UI reading)`；EN 的 v1.97 变更日志条目多一对反引号 ⇒ 去除；均改写规避、未扩白名单 |
| G4b | 新增 CN 文本按 `g4b.js` 算法复算 `unknown=[]`（白名单 65 不变） |

### 3.3 C.0bi 收紧、术语与一致性注记

- 相对 ①-主案拟句的收紧：C.0bi 入库脚本类移除「含议题③ 若裁定的回执件校验工具」假设（与裁定 a③ 不落工具一致）；边界例由「脚本改写文件内容属机械变换」收紧为「脚本对既有文件做编码 / 行尾归一属机械变换（须过三重校验）」，并补明「改写语义内容即越入创作类，不得因 stdout 或仅写 tmp/ 改判」「脚本生成报告新段落文字 = 创作类 ⇒ 派 ⑧」「脚本要入库 = 实现类 ⇒ 走 ②」。
- ⑤ r1 L-3：EN §3.2 落地句术语对齐为 `the master performs`（与本文件既有术语一致、语义不变），已并入本收紧注记。
- 一致性：最终形态与停点 1 裁定一致，并经 ⑦ r1–r4 与 Neon 交叉整改闭环（§7.3 / §7.4）。

### 3.4 文档同步与登记

| 文件 | 改动 | numstat |
|---|---|---|
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | R-1–R-7（版本包、§0.3、§3.2、C.0bi、§12.4 OB-164 / 抽查块 / 例外块） | `+33/-1` 对称 |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | P128 段新增（全字段；⑧b 完成记录追加；裁定后注不登记 P1.9 口径） | `+19/-0`（`+17/-0` + 完成记录；对称） |
| `docs/validation/p128-candidate-topics-governance{,_EN}.md` | 本报告对（新增；含 §12 回填槽） | 新增（行数对称） |
| `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/` | 证据包（MANIFEST + SHA256SUMS + 终态 59 件载荷 / 61 件证据文件；⑧b 重建） | 新增 |
| `docs/DEV_PLAN{,_EN}.md` | 按裁定不登记 P1.9；冲突登记于本报告 §2 / §5 / §17 | 0 |
| `docs/ADR_REGISTER{,_EN}.md` | 不新增 ADR（OB-164 + §12.4 ① 例外块已覆盖） | 0 |
| 不动清单 | CONTRACTS 对、门表、CHECKLIST_v108 及更早快照、P124–P127 报告 / 证据包、schemas / fixtures 157、README、SECURITY.md、`tools/gates/**`、生产代码、sessbridge | 0 |

### 3.5 议题②③④评估与数据点摘要

| 议题 | 要点 | 证据 |
|---|---|---|
| ② Flash 1214 ①⑤ 对照 | 基线 P120/P121（V4 Pro 主控）vs Flash 窗口 P122–P127 + P128 在飞；①⑤ 位均为 V4 Pro（P126 ① 另有 K3.1 Pro 对照、P128 ① 另有 Astra 对照）；P124 逐步骤时耗为唯一 transcript 实测样本；其余时耗 / 逐次成本「历史缺失」；USD 与 credits 不换算不估算；不出白名单结论 | `03-eval/flash-1214-1-5-comparison.md` |
| ③ OB-161 回执件 | P126 22 件（`retryOf` 非空 9）、P127 32 件（20）、P128 17 件（5，最终审计时点见 `05-gates/receipt-audit.txt`）；三片合计 71 件（34）；六键齐全、解析错误 0；案 A 即时落盘为主、案 B transcript 仅对账候选；不落工具、不改 R7.1，OB-161 维持待议 | `03-eval/ob161-receipt-artifact-assessment.md`、`05-gates/receipt-audit.txt` |
| ④ Astra ① 位对照 | ①-主 V4 Pro 1 读（17,368 字符 / 行数 290，`DESIGN: DONE`，约 7m57s）；①-对照 Astra 1 读（25,631 字符 / 行数 290，`DESIGN: NEEDS_CLARIFICATION`，约 25m17s，格式偏离如实记录不重派）；实付 496.4 credits（用户 UI 实读）、272K / 1M 单价带标签、标「极高成本」；不自动入场、不入白名单 | `03-eval/astra-comparison-data-point.md`、`01-design/*`、`04-reviews/01-design-*-final-message.md` |
| ① 读次数 | V4 Pro 主案 1 读 + Astra 对照 1 读，合计 2 读（§1.7.4 五要素、OB-164、§12.4 ① 例外块同类第 2 例；非先例） | `06-dispatch-receipts/01-design-main.json`、`01-design-compare.json` |

## 4 执行流水线

| 步骤 | 执行与产出 |
|---|---|
| 步骤 0 | 锚点实读：HEAD = origin/main = `32547bd`、porcelain 0、准则 v1.96、SELFTEST 849/849、三作用域基线 `TOTAL_FAIL=0`（index / tree changed=0、ci changed=2）；`00-briefing.md` / `input-list.md` / `freedom-list.md` 落盘；台账 P128 段双语新增（`+17/-0` 对称）；R/D 基线 0；D = 1 自愈登记（正式 `00-briefing.md` 步骤 0 缺失，由 ①-Astra 读发现，停点 1 前自愈补落并建初始 MANIFEST / SHA256SUMS） |
| ① 方案书（双案） | 主案 `DeepSeek V4 Pro (deepseek)` 1 读（`01-design/01-design-v4pro.md`，17,368 字符 / 行数 290，`DESIGN: DONE`）；对照案 `GPT-6.3 Astra (copilot)` 临时授权 1 读（`01-design/01-design-astra.md`，25,631 字符 / 行数 290，`DESIGN: NEEDS_CLARIFICATION`，格式偏离如实记录、不重派）；两份最终消息归档 `04-reviews/01-design-*-final-message.md`；停点材料 `02-stop1/02-stop1-candidates.md` |
| 停点 1 | 用户 2026-12-18 裁定五项全采与三处补充（§2）；D = 1 自愈接受；裁定后无人值守 ②→⑩ |
| ② 实现 | 不派（停点 1 裁定议题③ 只评估、议题① docs-only 不触发实现） |
| ③ 事实核对 | `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 读：`TEST: DONE`（Critical 0 / High 0 / Medium 1 / Low 9 / Info 1）；`03-verify/tester-report.md` 与 `04-reviews/03-tester-final-message.md` 同哈希 `ad2acda4…6463`；处置见 `03-verify/tester-findings-disposition.md` |
| ④ 本地验证 | `05-gates/local-validation.txt`：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0；`GOOS=linux` vet / build exit=0；npm contracts 4/4 且 `fixtureCount` 157；gate selftest `SELFTEST: PASS 849/849` |
| ⑤ 预审 | r1 `PRE-REVIEW: PASS WITH FIXES`（1 Medium + 4 Low + 1 Info）→ r2 `PRE-REVIEW: PASS WITH FIXES`（r1 M-1 闭合；新 N-1 Low = `05-pre-review-r1.json` CRLF；无新 Medium+） |
| ⑥ 独立扫描 | r1 `INDEPENDENT SCAN: FINDINGS`（2 Medium：台账 P1.9 残留；证据包缺 `01-design/` 与 `06-dispatch-receipts/`）→ r2 `INDEPENDENT SCAN: PASS`（两项闭合、无新 Medium+）；r2 最终消息逐字落盘并转录于 §7.6 |
| ⑦ 主读与交叉 | Sol Max r1 `FINAL REVIEW: FINDINGS`（7 Medium + 2 Low）→ r2 `RE-REVIEW: FINDINGS`（1 Medium + 2 Low）→ r3 `RE-REVIEW: PASS` → Neon Extra High 交叉 1 `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）→ Sol r4 收窄 `RE-REVIEW: PASS`（Neon M1–M3 闭合、无新 Medium+）；Sol 1+3 用满、Neon 1/1 |
| GLM batch1–3 | `deep-reasoner` + `GLM-5.3-Flash (glm)`：batch1 `GLM-BATCH1: COMPLETE`（议题条款与台账核对；0 High / 0 Medium）；batch2 `GLM-BATCH2: COMPLETE`（报告双语镜像比对；1 Medium + 3 Low，M-1 = Sol r1 计数按归档件改为 7 Medium + 2 Low，L-1 = ③ 源计数差一注记，L-2 / L-3 于 ⑧b 刷新）；batch3 `GLM-BATCH3: COMPLETE`（台账与快照一致性；无新 High / Medium） |
| ⑧a | 本报告对（⑧a 初稿，⑧b 回填为终稿）+ 证据包（终态 59 件载荷 / 61 件证据文件；MANIFEST + SHA256SUMS 重建）；读次数 ① = V4 Pro 主 1 + Astra 对照 1 = 2 |
| ⑨ | 已执行：三作用域终态 `TOTAL_FAIL=0`、G4b `unknown=[]`、SELFTEST 849/849、go / npm / SHA256SUMS 59 件载荷 0 失配；日志见 `05-gates/gate-final-{tree,index,ci}.txt` 与 `selftest-final.txt` |
| ⑧b | 回填（已执行）：台账 P128 完成记录、MANIFEST / SHA256SUMS 终态重建（59 件载荷 / 61 件证据文件）、GLM batch2/3 与 ⑧b 回执归档、§20 围栏 67 条、报告对终稿刷新；§12 槽保留至授权后主控回填 |
| ⑧c | 清理 `tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/`（未执行；仅清该目录、保留 `tmp/.gitkeep`） |
| ⑩ | 停于此并报「2 commit + 2 push」授权（主提交 + §11.2 回填；仅 origin SSH，绝不 gitee）；未执行提交或推送 |

## 5 异常与兜底

| 来源 | 级别 | 发现与处置 |
|---|---|---|
| D = 1 | 临时件偏差 | 正式 `00-briefing.md` 步骤 0 缺失（仅 tmp 副本；§13.1.10），由 ①-Astra 对照读以 `ENOENT` 发现；停点 1 前自愈补落（逐字原文、BOM+LF）并建初始 MANIFEST / SHA256SUMS；按停点 1 裁定接受（P119 D-1 先例口径），不虚报为 ① 前已完成；已登记于 `step0-baseline.md` 与台账（R = 0、D = 1） |
| R = 0 | 漂移 | 主控全程无行为漂移、无 R 事件 |
| P1.9 冲突 | 治理口径 | 起跑消息要求 `docs/DEV_PLAN{,_EN}.md` P1.9 追加 P128 条目；§1.8.2 / §11.2（OB-12）明写准则治理片不登记 DEV_PLAN；停点 1 裁定不登记并在报告 / 回执如实登记冲突（本节、§2、§17）；`docs/DEV_PLAN{,_EN}.md` 零 diff |
| Astra 格式偏离 | Low（格式偏离） | 对照案正式标题位于 L151；标题前 L3–L144 为一份完整 §0–§12 草稿，标题后以粗体 `**§N**` 续写 §0–§9、无 `##` 结构；超长行 7 条 >400（1 条 >500）；描述按 ③ F-3 修正；如实记录、不重派；采用案以 ①-主为准 |
| P126 报告内部冲突 | 评估口径冲突 | P126 报告 §7.1 表的 r4 条目写 `RE-REVIEW: PASS`，与 §7.2、OB-163 及原始复审件 `07-re-review-sol-r4.md` 的 `FINDINGS` 冲突；议题② 评估证据取 `FINDINGS` 口径并如实注记；P126 报告与证据包零改动 |
| ③ F-1–F-10 | Medium ×1 / Low ×9 / Info ×1 | F-1 Medium 已处置（`pre-change-sha256.txt` 收敛为 2 条准则行，与 `HEAD` blob 一致）；F-2 Low 已整改（全量编码归一并含 ⑤ r2 N-1）；F-3 Low 已整改（格式偏离描述修正）；F-4 Low 已整改（P126 冲突注记 + FINDINGS 口径）；F-5 Low 已整改（来源措辞改为角色链 / 审查链节）；F-6 Low 已整改（报告与证据取 §8 锚点）；F-7 Low 已处置（台账 P1.9 注记 + 本报告冲突登记）；F-8 Low 已记录（§3.3 收紧注记）；F-9 Low 已整改（⑧a 全量重算，⑧b 终态重建 MANIFEST / SHA256SUMS = 59 件载荷 / 61 件证据文件）；F-10 Info 记录在案（§17.3 为笔误，实际依据 §13.1.10 / §5.1 / §13.3.17）；计数注记 = ③ 报告与处置记录头部写 Low 9，但明细 / 处置表仅列 F-1 Medium + F-2–F-9（8 条 Low）+ F-10 Info，属源证据 off-by-one，本报告照录声明计数并如实登记差异、不改证据 |
| ⑤ r1 / r2 | Medium ×1 / Low ×5 / Info ×1 | ⑤ r1 M-1 已闭合（③ 报告与 04-reviews 归档、同哈希 `ad2acda4…6463`）；L-2 已闭合（成本带标签口径入 §2 / §3.5）；L-3 已闭合（EN 术语对齐注记见 §3.3）；L-4 记录在案（P120–P127 抽查登记欠账属历史欠账，本片不补行；去向 = 后续台账片）；L-5 已闭合（receipt-audit 终态为 P128 17 / 5、三片合计 71/34，最终审计时点见 `05-gates/receipt-audit.txt`）；Info 记录在案（EN:3 自指句为既有文本）；⑤ r2 N-1 Low 已整改（`05-pre-review-r1.json` 归一为 LF） |
| ⑥ r1 / r2 | Medium ×2 / 旁注 | r1-1 已闭合（台账 P128 授权源与文档同步字段双语加注「不登记 P1.9」）；r1-2 已闭合（`01-design/` 与 `06-dispatch-receipts/` 落盘，MANIFEST / SHA256SUMS 刷新）；r1 旁注（报告未落盘、MANIFEST 中间态、回执审计时点漂移、部分文件未读取）记录在案，均由 ⑧a 落地；r2 `INDEPENDENT SCAN: PASS` |
| ⑦ r1–r4 | Medium ×8 / Low ×4（合计） | 逐轮处置见 §7.2 / §7.3：r1 7 Medium + 2 Low 全数闭合；r2 1 Medium + 2 Low 全数闭合（r3 PASS）；Neon 3 Medium + 4 Low 由 Sol r4 与 ⑧a 闭合；r4 收窄 `RE-REVIEW: PASS` |
| Neon 交叉 | Medium ×3 / Low ×4 | M1–M3 由 Sol r4 收窄读确认闭合（C.0bi 作用域拆分、§3.2 两轴分列、freedom-list 同步停点 1 终态）；L1–L4 于 ⑧a 与 r4 闭合（receipt-audit 终值、EN `:268` 引文与术语统一、括注补「等」、修订记录引文更新）；Neon 1/1 额度已尽、未复跑，残余风险见 §11 |
| GLM batch1 | 0 High / 0 Medium / Low-Info ×2 | 观察 1：P1.9 冲突落点（台账保留起跑原文，报告须登记）⇒ 本报告 §2 / §5 / §17 已登记；观察 2：临时核验目录 `tmp/p128-batch1-verify/` 已当场清除 |
| GLM batch2 | Medium ×1 / Low ×3 | M-1 Sol r1 严重度计数与归档件不符（归档件实为 7 Medium + 2 Low）；L-1 ③ 源计数行与明细差一；L-2 中间态计数过时；L-3 §20 围栏缺 2 个现行文件；其余核对通过；M-1 按归档件改正并注记 Neon 早期汇总为误计；L-1 于 §5 / §7.1 注记；L-2 / L-3 于 ⑧b 刷新终态（59 件载荷 / 61 件证据文件、67 条围栏）（已闭合） |
| GLM batch3 | 0 High / 0 Medium | 台账 P128 段一致性、报告与台账一致性、保护面零 diff、G2 / G6-4 / G6-3 扫描全部通过；沿承 batch2 的 M-1 与 L-1–L-3 属 ⑧b 落点；沿承项由 ⑧b 处置（已闭合）；台账完成记录采用 7 Medium + 2 Low 口径（已闭合） |
| 盲审理由纠正 | 口径纠正 | 停点 1 裁定括注理由「P120–P127 已 7 次盲审超 1/4 比例」按 ⑦ r1 纠正为强制与按比例分列（7 次身份语义必抽不计入比例分子；最近四个已收尾 P124–P127 全属必抽、按比例候选为 0；非必抽 P119/P122/P128 第 3 片未满 4）；结论「不抽」保留；§12.4 抽查记录块 P128 条目按纠正后口径落盘；已处置 |
| DR-23 | 观察中 | 同断言串只如实登记、不主动修；不在本片范围 |

- 停报条款（schemas / fixtures 需动即停报）未触发：零改动，`fixtureCount` 157 不变。
- G4b 未扩白名单（whitelist 65）；G6-4 / G6-3 规避；无门禁驱动改写。
- 提升 dedicated 双腿 UNCOVERED：引用 P124 口径，不重测、不写 PASS。
- 无额度例外或加轮：Sol 1+3 与 Neon 1 均为正常深度档额度；无先例扩张。

## 6 环境与档位

| 项 | 读数 |
|---|---|
| 环境 | Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理（推送 SSH、gh 直连）、无提升腿、探针 0 |
| 主控档位 | `DeepSeek V4.1 Flash (deepseek)` Max 全程一档（中低风险片、议题① 触准则语义；起跑同轮授权；未中途改档、未升级） |
| ① | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读（主案）+ `deep-reasoner` + `GPT-6.3 Astra (copilot)` 临时授权 1 读（对照，OB-164）＝ 合计 2 读；§12.4 ① 例外块同类第 2 例 |
| ② | 未派（停点 1 裁定议题③ 只评估、议题① docs-only 不触发实现） |
| ③ | `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 读（`TEST: DONE`） |
| ④ | 本地验证（主控执行；`05-gates/local-validation.txt`） |
| ⑤ | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（r1、r2） |
| ⑥ | `independent-reviewer` + `MAI Code 2 Flash (copilot)` 2/3（r1 `INDEPENDENT SCAN: FINDINGS` → r2 `INDEPENDENT SCAN: PASS`；额度内剩 1 未用） |
| ⑦ 主读 | `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3 用满（4/4；r1 `FINAL REVIEW: FINDINGS` → r2 `RE-REVIEW: FINDINGS` → r3 `RE-REVIEW: PASS` → Neon 后 r4 收窄 `RE-REVIEW: PASS`；均在额度内） |
| ⑦ 交叉 | `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1/1（`CROSS-REVIEW: FINDINGS`；同环、计数按两轮） |
| ⑧ / GLM | ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`（⑧a + ⑧b）；GLM batch1 / batch2 / batch3 均完成 |
| 盲审 | 不抽（§7.7；理由见 §7.5；不占 OB 号） |
| 探针 / 档位变动 | 探针 0；无中途升档；无额度加轮；无先例扩张 |

## 7 审查结论摘要

### 7.1 审查链汇总

| 环节 | 角色 | 载体 / 模型 | 结论 | 备注 |
|---|---|---|---|---|
| ① 方案书（主） | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `DESIGN: DONE` | 17,368 字符 / 行数 290；识别 P1.9 冲突与 D-1；采用主案 |
| ① 方案书（对照） | deep-reasoner | `GPT-6.3 Astra (copilot)` 临时授权 | `DESIGN: NEEDS_CLARIFICATION` | 25,631 字符 / 行数 290；格式偏离、不重派；发现 D-1 与 P1.9 冲突 |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | Critical 0 / High 0 / Medium 1 / Low 9 / Info 1；报告与最终消息同哈希 |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | 1 Medium + 4 Low + 1 Info |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | r1 M-1 闭合；新 N-1 Low（CRLF）；无新 Medium+ |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 2 Medium（台账 P1.9 残留；证据包缺目录） |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | 两项 Medium 闭合；无新 Medium+ |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS` | 7 Medium + 2 Low |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: FINDINGS` | 1 Medium + 2 Low |
| ⑦ 主读 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: PASS` | r2 三项闭合；无新 Medium+ |
| ⑦ 交叉 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` | 3 Medium + 4 Low |
| ⑦ 主读 r4（收窄） | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: PASS` | Neon M1–M3 闭合；无新 Medium+；收窄范围 |
| 盲审 | — | — | 不抽 | 必抽三触发词不成立；按比例窗口判定不抽（§7.5） |
| ⑧ 文档（⑧a） | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCUMENTER: DONE`（⑧a 初稿） | 本报告对 + 证据包 + 台账 + 准则修订 |
| ⑧ 文档（⑧b） | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCUMENTER: DONE`（⑧b 回填） | 终稿回填：7 Medium + 2 Low 更正、59/61 终态、回执 17/5、67 条围栏、台账完成记录 |

> ③ 计数口径注：`03-verify/tester-report.md` 计数行写 Critical 0 / High 0 / Medium 1 / Low 9（处置记录头部同），但明细 / 处置表仅列 F-1 Medium + F-2–F-9（8 条 Low）+ F-10 Info；本报告照录声明计数并如实登记该源证据 off-by-one，不修改证据。

### 7.2 发现分级与处置

| 轮次 | 级别与计数 | 发现要点 | 处置 / 去向 |
|---|---|---|---|
| ③ r1 | Medium ×1 / Low ×9 / Info ×1 | F-1 Medium（`pre-change-sha256.txt` 台账两行不可复算）+ F-2–F-9 Low + F-10 Info | F-1 已处置；F-2–F-9 已整改或转 ⑧a；F-10 记录在案（已闭合） |
| ⑤ r1 | Medium ×1 / Low ×4 / Info ×1 | M-1 ③ 报告缺失与 04-reviews 空档；L-2 成本标签、L-3 EN 术语、L-4 抽查块历史欠账、L-5 receipt-audit 时点漂移；Info EN 自指句 | M-1 已闭合；L-2 / L-3 在本报告 §2 / §3.3 闭合；L-5 于 ⑧a 闭合；L-4 与 Info 记录在案（已闭合） |
| ⑤ r2 | Low ×1 | N-1 `05-pre-review-r1.json` 为 CRLF | ⑧a 归一为 LF（已整改） |
| ⑥ r1 | Medium ×2 / 旁注 | 台账 P128 P1.9 残留；证据包缺 `01-design/` 与 `06-dispatch-receipts/`；旁注：报告未落盘、MANIFEST 中间态、时点漂移 | 两项 Medium 于 r2 复核闭合（已闭合）；旁注记录在案 |
| ⑦ r1 | Medium ×7 / Low ×2 | 盲审比例、OB-164 预算断言、加法权限、升级边界、① 最终消息缺件、台账多计一读、原地行尾归一测试反例；评估时点、修订记录表形 | 全数闭合（r2 / r3 逐项复核）（已闭合） |
| ⑦ r2 | Medium ×1 / Low ×2 | 原样补丁误判、Flash 时耗表矛盾、step0 引用悬空 | 全数闭合（r3 复核 PASS）（已闭合） |
| ⑦ r3 | 0 | 无新 Medium+；r2 三项闭合 | 结论 `RE-REVIEW: PASS`（记录在案） |
| Neon | Medium ×3 / Low ×4 | C.0bi 效力矛盾、§3.2 轴线冲突、freedom-list 条件态；OB-161 时点滞后、EN 引文 / 术语、括注 4/6、修订记录引文滞后 | M1–M3 由 Sol r4 确认闭合；L1–L4 于 r4 / ⑧a 闭合（已闭合） |
| ⑦ r4 | 0 | 收窄复核 Neon M1–M3；无新 Medium+ | 结论 `RE-REVIEW: PASS`（记录在案） |
| GLM batch1 | 0 High / 0 Medium / Low-Info ×2 | P1.9 冲突落点观察；临时核验目录已清除 | 观察项记录在案；临时目录已处置（已处置） |
| GLM batch2 | Medium ×1 / Low ×3 | Sol r1 计数与归档件不符（7 Medium + 2 Low）；③ 源计数行与明细差一；中间态计数过时；§20 围栏缺件 | M-1 按归档件改正；L-1 注记；L-2 / L-3 于 ⑧b 刷新（已闭合） |
| GLM batch3 | 0 High / 0 Medium | 台账与报告一致性、保护面零 diff、G2 / G6-4 / G6-3 扫描通过；沿承 batch2 项属 ⑧b 落点 | 沿承项由 ⑧b 处置（已闭合） |

- 分级汇总：Critical 0、High 0；全部 Medium+ 已整改闭合；Info / Low 逐项见上表与 §5；无遗留 Medium+。
- 计数口径注：Neon 交叉件的早期汇总计数为误计；本报告按归档件 `04-reviews/07-final-review-sol-r1.md` 标签（「原地行尾归一」为 `**Medium｜**`）记为 7 Medium + 2 Low（合计 9 项不变）。

### 7.3 ⑦ 收敛轨迹与额度使用

- Sol 主读 1+3：r1 `FINAL REVIEW: FINDINGS`（7 Medium + 2 Low）→ r2 `RE-REVIEW: FINDINGS`（1 Medium + 2 Low）→ r3 `RE-REVIEW: PASS`（r2 三项闭合、无新 Medium+）→ Neon 交叉 `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）→ r4 收窄读 `RE-REVIEW: PASS`（Neon M1–M3 闭合、无新 Medium+）。
- 额度使用：Sol 主读 1+3 四读用满（r1–r4 全部在 1+3 额度内，无额外 read、无加轮）；Neon Extra High 1/1（同环、计数按两轮）；无先例扩张。
- r4 收窄范围 = 仅核 Neon M1–M3 闭环与新 Medium+ 检查，不重审全片、不附前轮清单；Neon 交叉整改后未复跑（1 读额度已尽），闭环由 Sol r4 收窄读单独确认，残余风险登记 §11。
- 轨迹定性：r1→r3 收敛至 PASS；Neon 新开 3 Medium 后由 r4 收窄闭合；最终两条腿结论分别为 Sol r3 / r4 `RE-REVIEW: PASS` 与 Neon `CROSS-REVIEW: FINDINGS`（已于 r4 闭合）。

### 7.4 Neon 交叉详情与 r4 复核

- Medium M1（C.0bi 效力自相矛盾）：整块「仅为留痕，无正文效力」与 §3.2 引用「例举闭集」冲突，且「本块不复述」与表注复述冲突 ⇒ r4 在 CN / EN `:2707` 拆分作用域：元信息表仅留痕无正文效力；例举闭集表为 §3.2 引用的分类示例闭集附表，不独立增设规则语义；已闭合。
- Medium M2（§3.2 轴线冲突）：三分类挂接 §1.7.3 三支与 §3.2 硬边界冲突 ⇒ r4 在 CN / EN `:425` 分列两轴：三类归属按「是否新增 / 改写产品语义」与「是否入库」判定；是否升级按 §1.7.3 三支、边界模糊按 §1.7.2 歧义项；已闭合。
- Medium M3（freedom-list 条件态）：F-2 仍列已否决的 `DEV_PLAN P1.9`，F-4 / F-10 / F-11 / F-14 停留在停点 1 前的条件态 ⇒ r4 确认 F-2 改为不登记 P1.9、F-4 / F-10 / F-11 / F-14 同步停点 1 终态；已闭合。
- Low L1（OB-161 审计时点滞后）：评估文「当前审计时点」落后于 `receipt-audit.txt` ⇒ ⑧a 重算后 ⑧b 终态为 P128 17 件 / `retryOf` 非空 5 件、三片合计 71 / 34（最终审计时点见 `05-gates/receipt-audit.txt`）；已闭合。
- Low L2（EN 引文与术语）：EN 两处未逐字照录 `:268` 歧义项且混用 `execution latitude` ⇒ 对齐 `:268` 原文并统一 `execution freedom`；已闭合。
- Low L3（括注 4/6 项）：§3.2 新段与 C.0bi 表注括注编排工件例外仅列 4/6 项且缺「等」⇒ 补 `等` / `etc.`；已闭合。
- Low L4（修订记录引文滞后）：`directive-revision-record.md` 一处 EN OB-164 引文与 R-3 摘要滞后终稿 ⇒ 按终稿实际文本更新；已闭合。
- r4 复核：Sol 收窄读确认 M1、M2、M3 均已闭合、未发现修订引入新 Medium+；Neon 交叉未复跑（1/1 额度已尽），闭环仅由 Sol r4 单独确认（残余风险见 §11）。

### 7.5 盲审判定

- 判定 = 不抽；必抽三触发词（所有权 / 停机 / 身份）不成立；按 §7.7「除必抽外，每 4 片抽 1 片」分列两类：P120 / P121 / P123–P127 的 7 次盲审均为身份语义必抽、不计入按比例分子；最近四个已收尾正式切片 P124–P127 全属必抽、按比例候选为 0；按 P119 新窗首片口径，非必抽切片 P119（不抽）、P122（不抽）、P128（本片第 3 片）未满 4 片 ⇒ 不抽。
- 停点 1 裁定括注理由「P120–P127 已 7 次盲审超 1/4 比例」按 ⑦ r1 纠正；结论「不抽」保留；§12.4 抽查记录块 P128 条目已按纠正后理由落盘，不占 OB 号。

### 7.6 ⑥ 独立扫描结论记录（逐字转录）

- ⑥ r2 最终消息逐字转录（CN 原文见 `04-reviews/06-independent-scan-r2.md`；EN 镜像为逐句翻译，结论行同形）。

```sixstage
## Section A
- r1-1 已闭合：中英台账授权源与文档同步字段均已按裁定加注“不登记 P1.9”，见 [CN 台账](docs/t027/REMAINING_SLICES.md#L3284)、[EN 台账](docs/t027/REMAINING_SLICES_EN.md#L3271)、[裁定原文](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md#L23)。
- r1-2 已闭合：`01-design/`、`06-dispatch-receipts/` 均已落盘，主案、对照案、回执件均可解析。

## Section B
- [MANIFEST.md](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/MANIFEST.md) 与 [SHA256SUMS.txt](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/SHA256SUMS.txt) 均为 31 payloads；缺项 0、多项 0、哈希不符 0、字节不符 0。
- 证据包全部 33 个文件的 BOM/LF 核验无违例。
- ③ 报告与其最终消息落盘件哈希一致：`ad2acda4…6463`。

## Section C
- [receipt-audit.txt](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/receipt-audit.txt#L1) 的审计时点为 `02:26:50`，P128 当时 6 件，确属 ⑥ 派单前快照；[⑥ 独立扫描回执](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/06-independent-scan-r1.json#L1) 于 `02:26:59` 派单落盘，最终现存 7 件。
- 7 件回执均可解析、六键齐全；P126=22、P127=32 均与审计一致。此时点漂移属已知的 ⑧a 刷新项，不单独定 Medium+。

## Section D
- 指定不动清单、P124-P127 报告证据包及 sessbridge 均未产生变更。
- 工作区仅保留准则对、台账对与 P128 证据包的既定改动，无新问题。
- 报告对尚未落盘属于已声明的 ⑧a 待办，不构成复扫新发现。

## Section E
r1 两项 Medium 均已闭合，证据包哈希、清单、时点与回执链均自洽；本轮未发现新 Medium+ 问题。

INDEPENDENT SCAN: PASS
```

## 8 ⑧b 自查

1. 双语镜像：两文件行数相等（492/492）、逐行结构全等（竖线 747/747、加粗 13/13、反引号 836/836、空行 78/78；`#` 标题位置、`|` 竖线、`**` 加粗、空行、反引号计数一致）；编码 `.md` = UTF-8 with BOM + LF；`artifacts` 围栏 67 条逐行 `<路径>\t<处置>` 同形。
2. 实际读数：SHA256、字节、六形状、numstat、门禁读数、审查结论均取自证据包与磁盘实读；证据包 `SHA256SUMS.txt` 终态 59 件载荷全量复算通过（61 件证据文件、0 失配），MANIFEST 按终态重建。
3. G2 规避：全文未出现 G2 四类占位模式；§12 按「停于 ⑩ 报授权」口径书写（不写占位语）。
4. G6-4 规避：未使用「数字 + 行」措辞；计数以「条 / 项 / 处 / 件」或「行数 N」表述。
5. 成本口径：§2 / §3.5 按带标签 UI 实读登记（272K 输入 800 / 输出 4000 / 缓存读 40 / 缓存写 1000；1M 输入 1600 / 输出 6000 / 缓存读 80 / 缓存写 2000；标「极高成本」）+ 实付 496.4 credits；不估算、不与 USD 换算。
6. 边界：⑧b 仅改本报告对与台账 P128 段；未改代码文件、未改门表、未改 CONTRACTS、未改 schemas / fixtures 157、未改 P124–P127 报告与证据包、未 commit / 未 push、未触碰 gitee；sessbridge 仓库零改动；证据包终态 59 件载荷 / 61 件证据文件。
7. 成本表机械审计：有 —— §15 计量表（探针 0、读次数、审查额度、派单回执件 17 件逐次落盘、六字段、`retryOf` 非空 5 件）。
8. 「已处置」定位：有（条级索引，非 `file:line` 级）—— §5 异常表与 §7.1 / §7.2；逐处 diff 与哈希见 `02-directive/directive-revision-record.md` 与 `directive-changes.diff`。
9. 旧口径 grep：全文未出现旧口径条目；Sol r1 计数按归档件统一为 7 Medium + 2 Low；P1.9 按裁定不登记并在 §2 / §3.4 / §5 / §17 登记冲突；P126 冲突按 `FINDINGS` 口径注记（§5）。
10. Info / Low 落入报告：有 —— §5 与 §7.2 / §7.3 / §7.4 逐条列出；证据包 MANIFEST / SHA256SUMS 终态 59 件载荷 / 61 件证据文件（0 失配）。

## 9 覆盖矩阵核对

| 项 | 落实 | 证据 |
|---|---|---|
| 议题① 条款固化 | §3.2 三分类 + C.0bi 例举闭集 + v1.97 + §0.3 条目 + OB-164 / 抽查块 / 例外块 | `02-directive/directive-changes.diff`；`02-directive/directive-revision-record.md`；准则 v1.97 |
| 议题② Flash 1214 对照 | 只评估：基线 P120/P121 vs Flash 窗口 P122–P127 + P128；历史缺失标注；不出白名单结论 | `03-eval/flash-1214-1-5-comparison.md` |
| 议题③ OB-161 | 只评估 + 数据点归档（P126 22/9、P127 32/20、P128 17/5，合计 71/34）；不落工具、不改 R7.1、维持待议 | `03-eval/ob161-receipt-artifact-assessment.md`；`05-gates/receipt-audit.txt` |
| 议题④ Astra 对照 | 1 读实测归档（行数 290 / 290、字符 17,368 / 25,631）、格式偏离不重派、不自动入场、不入白名单 | `03-eval/astra-comparison-data-point.md`；`01-design/*`；`04-reviews/01-design-*-final-message.md` |
| A1 双语对称 | 六形状全等（2797/2797、标题 163 序列、加粗 6728、竖线 4852、空行 633、反引号 7720）+ numstat +33/-1 对称 | §3.2 表；`02-directive/directive-revision-record.md` §3 |
| A2 G4b / G6-4 | G4b `unknown=[]`（whitelist 65 不变）；G6-4 / G6-3 新增行 0 命中 | ⑤ r1；③ 复核；`02-directive/directive-revision-record.md` §3 |
| A3 加法式守恒 | §3.2 既有句逐字未动；唯一删除 = 版本行；改前 / 改后 SHA256 + hunk | `02-directive/directive-changes.diff`；`02-directive/directive-revision-record.md` §1–§2 |
| A4 判据 / 版本 | 判据本体零改动；SELFTEST 849/849；v1.97 / G1-b 一致；零门表 / CONTRACTS / schemas / fixtures 157 | §13；`05-gates/local-validation.txt` |
| A5 门禁与转录 | 三作用域基线 TOTAL_FAIL=0（step0）；④ 本地全绿；停点 1 裁定逐条转录（§2） | `00-step0/step0-*.txt`；`05-gates/local-validation.txt`；§2 |

## 10 审查输入包摘要

- 包位置：`docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮；终态 59 件载荷 = 61 件证据文件减清单与校验件两件；⑧b 重建）。
- 证据内容：
  - `00-briefing.md`、`00-step0/*`（基线记录 + 三作用域门禁读数）
  - `01-design/01-design-v4pro.md`、`01-design/01-design-astra.md`
  - `02-stop1/02-stop1-candidates.md`、`02-stop1/02-stop1-ruling.md`
  - `02-directive/directive-changes.diff`、`directive-revision-record.md`、`pre-change-sha256.txt`
  - `03-eval/astra-comparison-data-point.md`、`flash-1214-1-5-comparison.md`、`ob161-receipt-artifact-assessment.md`
  - `03-verify/tester-report.md`、`tester-findings-disposition.md`
  - `04-reviews/`（① 双案最终消息、③ 最终消息、⑤ r1/r2、⑥ r1/r2、⑦ Sol r1–r4、Neon 交叉、⑧a documenter 记录）
  - `05-gates/local-validation.txt`、`npm-contracts.txt`、`receipt-audit.txt`、`gate-final-tree.txt`、`gate-final-index.txt`、`gate-final-ci.txt`、`selftest-final.txt`
  - `06-dispatch-receipts/`（17 件六字段回执）
  - `06-glm/glm-batch1.md`、`glm-batch2.md`、`glm-batch3.md`、`freedom-list.md`、`input-list.md`
- 过程脚本不归档：本地验证 / 清单生成等一次性脚本留在 `tmp/` 并已清理，不入包；步骤 0 原始门禁日志已归档于 `00-step0/`。

## 11 可证伪性

- 事实侧推翻条件：若执行点、改动清单、门禁读数或审查结论与磁盘原文、证据包实读矛盾，本报告应重写；若 `git diff --numstat` 与 §3.2 / §3.4 所列不对称，结论应翻转；若 SHA256 / 字节 / 六形状与 §3.2 实测不符，结论应翻转。
- 契约侧推翻条件：若实现需要改 `docs/CONTRACTS{,_EN}.md`、`schemas/`、门表或超出停点 1 裁定的规则语义才能成立，本片按停报条款应停报；实际这些路径零改动，准则改动仅 R-1–R-7。
- 未闭合面：commit hash 与 CI 双腿 run（授权后回填，§12）；Neon 交叉未复跑（1 读额度已尽），M1–M3 闭环仅由 Sol r4 收窄读确认（残余风险）；⑤ / ⑥ 的 Low 事项已在 ⑧a / ⑧b 闭合（L-4 历史欠账去向 = 后续台账片；清单终态 59 件载荷）；P1.9 冲突仅登记不登记 DEV_PLAN；不出白名单结论、不宣称任何门解锁。

## 12 提交与 CI（§12 回填槽）

- 主提交：`0eb9294` — `docs: codify P128 script-action triage and archive governance evidence`；已推送 origin（SSH，未推 gitee）。
- 主提交 CI：run `50229993993`；ubuntu-latest 与 windows-latest 双腿均 `success`，两腿均 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=67`、`TOTAL_FAIL=0`。
- 双腿 Test 步包级 `ok` 读数（各 15 包）：

```text
ok github.com/larsonzh/prfrail/examples/whois-shadow
ok github.com/larsonzh/prfrail/internal/adapters
ok github.com/larsonzh/prfrail/internal/applier
ok github.com/larsonzh/prfrail/internal/chain
ok github.com/larsonzh/prfrail/internal/console
ok github.com/larsonzh/prfrail/internal/evidence
ok github.com/larsonzh/prfrail/internal/gates
ok github.com/larsonzh/prfrail/internal/guard
ok github.com/larsonzh/prfrail/internal/release
ok github.com/larsonzh/prfrail/internal/repair
ok github.com/larsonzh/prfrail/internal/snapshot
ok github.com/larsonzh/prfrail/internal/taskdef
ok github.com/larsonzh/prfrail/internal/tickets
ok github.com/larsonzh/prfrail/tools/agent-probe/enforcement-proxy
ok github.com/larsonzh/prfrail/tools/agent-stub
```

- 回填提交：报告对 §12 回填槽 + 台账 P128 完成记录；其自身 CI run 仅观察记录、不再新增提交（§11.2）。
- 最终 R / D 与证据包：R = 0、D = 1；证据包 59 件载荷 / 61 件证据文件；派单回执件 17 件（`retryOf` 非空 5 件）。

## 13 门禁结果

| 项 | 读数 |
|---|---|
| 本地验证（④；`05-gates/local-validation.txt`） | `gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0（全包 ok）；`GOOS=linux` vet / build exit=0 |
| npm contracts（`05-gates/npm-contracts.txt`） | tests 4 / pass 4 / fail 0；`fixtureCount=157` 断言通过 |
| gate selftest（`05-gates/selftest-final.txt`） | `SELFTEST: PASS 849/849`（exit=0） |
| 步骤 0 基线（`00-step0/step0-{index,tree,ci}.txt`） | 三作用域 `TOTAL_FAIL=0`；index / tree changed=0、ci changed=2 |
| 终态三作用域门禁（`05-gates/gate-final-tree.txt`、`05-gates/gate-final-index.txt`、`05-gates/gate-final-ci.txt`） | 三作用域均 `TOTAL_FAIL=0`；G4b `unknown=[]`；G4b 白名单 65 不变；树门禁为 ⑧b 暂存后终态，原始日志在文件 |
| 证据包校验 | `MANIFEST.md` 的 59 条条目与 `SHA256SUMS.txt` 的 59 条记录一致（对应 59 件载荷；含清单与校验件的证据文件总数 61 件）；0 失配 |
| 作用域边界 | 无 commit、无 CI 读数声明；本报告不宣称任何门解锁 |

## 14 ⑧c 收尾

- 临时件闭集 = `tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/`；⑧c 仅清该目录；`tmp/.gitkeep` 保留。
- ⑧c 尚未执行（由主控在 ⑧b 后执行）。
- 编辑器缓冲二次落盘风险：⑩ 回执前二次回读确认；如有残留即精确清理并登记。

## 15 计量

| 项 | 读数 |
|---|---|
| 探针 | 0（额度未动用） |
| 读次数 | ① = V4 Pro 主 1 + Astra 对照 1 = 2；② 0；③ 1；⑤ 2（1+1）；⑥ 2（r1–r2，≤3 额度内、剩 1）；⑦ Sol 主读 4（1+3 用满）+ Neon 交叉 1；⑧ 2（⑧a + ⑧b）；盲审 0 |
| GLM 批量辅助 | ×3 全额使用（batch1 / batch2 / batch3 均 COMPLETE） |
| 派单回执件 | P128 17 件（`06-dispatch-receipts/`）— `retryOf` 非空 5 件；P126 22/9；P127 32/20；三片合计 71/34（最终审计时点见 `05-gates/receipt-audit.txt`）；六字段齐全、解析错误 0（`{role, model, stage, startedAt, reason, retryOf}`） |
| R / D | R = 0、D = 1（D-1 为 `00-briefing.md` 时序自愈，P119 D-1 先例口径，裁定接受） |
| 环境 | Windows 本机、无 VM、无代理、无提升腿、探针 0 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位 33 不变） |
| 提交授权 | 停于 ⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填；仅 origin SSH，绝不 gitee；本片未执行提交或推送） |
| 成本口径 | Astra 用户 UI 实读（带标签）+ 实付 496.4 credits，单列、不与 USD 换算；其余逐次成本 / 时耗历史缺失；不估算 |

## 16 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 方案书（主） | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `DESIGN: DONE`（主案） | ⑩ 回执机械读取后实填 |
| ① 方案书（对照） | deep-reasoner | `GPT-6.3 Astra (copilot)` 临时授权 | `DESIGN: NEEDS_CLARIFICATION`（格式偏离，不重派） | ⑩ 回执机械读取后实填 |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | ⑩ 回执机械读取后实填 |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | ⑩ 回执机械读取后实填 |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | ⑩ 回执机械读取后实填 |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: PASS` | ⑩ 回执机械读取后实填 |
| ⑦ 交叉 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 r4（收窄） | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: PASS` | ⑩ 回执机械读取后实填 |
| GLM 批量 1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: COMPLETE`（议题条款与台账核对） | ⑩ 回执机械读取后实填 |
| ⑧ 文档（⑧a） | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCUMENTER: DONE`（⑧a 初稿） | ⑩ 回执机械读取后实填 |
| GLM 批量 2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: COMPLETE`（报告双语镜像比对） | ⑩ 回执机械读取后实填 |
| GLM 批量 3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: COMPLETE`（台账与快照一致性） | ⑩ 回执机械读取后实填 |
| ⑧ 文档（⑧b 回填） | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCUMENTER: DONE`（⑧b 回填） | ⑩ 回执机械读取后实填 |

> ⑩ 回执机械读取 transcript 并附 stdout 原文；未派项标不适用。本片停于 ⑩ 报授权（2 commit + 2 push，仅 origin SSH，绝不 gitee）。

⑧ 文档角色回执（仅限 ⑧ 角色）：⑧a 初稿 + ⑧b 回填完成；CN/EN 行数与形状自检结果见 §8。

## 17 明确未执行事项

- 未执行 commit / push / gitee（停于 ⑩ 报授权）。
- 未执行 ⑧c 清理（由主控在 ⑧b 后执行）。
- 未派 ②（停点 1 裁定议题③ 只评估；议题① docs-only 不触发实现）；未落工具、未改 R7.1。
- 未修改 `docs/DEV_PLAN{,_EN}.md`（按裁定不登记 P1.9；冲突已在 §2 / §5 登记）。
- 未新增 ADR（OB-164 + §12.4 ① 例外块覆盖）；未扩白名单；未扩 G4b 白名单；未改 `tools/gates/**`。
- 未改生产代码、CONTRACTS、门表、schemas / fixtures 157、P124–P127 报告与证据包、`README.md`、`SECURITY.md`、sessbridge。
- 未开 Ubuntu VM、未开代理、未跑探针、未执行提升腿（UNCOVERED 引 P124 口径，不重测）。
- 未取得白名单结论、未对 Astra 入场作裁定；未宣称任何门解锁。
- 未把任何未闭合项写作已通过；未闭合面见 §11。

## 18 先例禁用核对

- OB-164（Astra ① 位临时授权）：超出 §2.2 白名单闭集字面、系用户 2026-12-18 直接裁定、仅本片 ①-对照 1 读、不得作为先例、只评估不入白名单、不扩展 ⑤⑥⑦；已登记于 §12.4 OB-164（OB max 163→164）。
- §12.4 ① 例外块 P128 条目：① 双案对照同类第 2 例（P126 为第 1 例）；仅本片、去向本块挂账；不改变 §2.2 闭集。
- OB-161：维持「待议」，未改规则、未落工具；本片仅评估 + 数据点归档。
- P1.9：按 §1.8.2 / §11.2 不登记；冲突记录在报告，不改变准则。
- ADR：未新增（OB-164 + §12.4 ① 例外块 + 抽查块已足够；无 ADR-055）。
- G4b 白名单：未扩（whitelist 65 不变）；`unknown=[]`。
- D = 1：P119 D-1 先例口径、裁定接受、不虚报、不作为先例。
- 额度：Sol 主读 1+3 与 Neon Extra High 1 均为 §7.5 正常深度档额度，非例外、无加轮；盲审不抽为 §7.7 正常判定（不占 OB 号）。
- 无 allowlist、门表、模型闭集改动。

## 19 下一步建议

- 授权后执行「2 commit + 2 push」（主提交 + §11.2 回填提交），仅 origin SSH，绝不 gitee；回填 §12 槽与双腿包级 `ok` 读数。
- 已收口：⑧b 已刷新 MANIFEST / SHA256SUMS（59 件载荷 / 61 件证据文件，含 GLM batch2/3 与 ⑧b 回执）、台账 P128 完成记录、报告对终稿；⑨ 三作用域终态 `TOTAL_FAIL=0`、G4b `unknown=[]`、SELFTEST 849/849、go / npm / 双语六形状（`05-gates/gate-final-*.txt`、`selftest-final.txt`）；⑧c 清理 tmp 由主控在 ⑧b 后执行。
- 后续独立切片：议题③ 回执件工具化 / OB-161 条款化（单独立项，走 ② + 审查链）；议题② Flash 1214 对照的后续样本与白名单决策由用户另行裁定；议题④ Astra 是否入场由用户另行裁定（若入场另立治理片修订 §2.2 / §5.2）；L-4（P120–P127 抽查登记欠账）由后续台账片处置。
- 不经本片对 Astra 入场、不自动扩白名单、不自行解锁门禁。

## 20 变更清单（artifacts）

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/00-briefing.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/00-step0/step0-baseline.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/00-step0/step0-ci.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/00-step0/step0-index.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/00-step0/step0-tree.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/01-design/01-design-astra.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/01-design/01-design-v4pro.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-changes.diff	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/pre-change-sha256.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/astra-comparison-data-point.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/flash-1214-1-5-comparison.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/ob161-receipt-artifact-assessment.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-verify/tester-findings-disposition.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-verify/tester-report.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/01-design-astra-final-message.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/01-design-v4pro-final-message.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/03-tester-final-message.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/07-final-review-sol-r4.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/08a-documenter.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/local-validation.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/npm-contracts.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/receipt-audit.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/selftest-final.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/01-design-compare.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/01-design-main.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/07-final-review-sol-r4.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/08a-documenter.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/08b-documenter.json	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-glm/glm-batch1.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-glm/glm-batch2.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/06-glm/glm-batch3.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/MANIFEST.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/SHA256SUMS.txt	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/freedom-list.md	repo
docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/input-list.md	repo
docs/validation/p128-candidate-topics-governance.md	repo
docs/validation/p128-candidate-topics-governance_EN.md	repo
```
