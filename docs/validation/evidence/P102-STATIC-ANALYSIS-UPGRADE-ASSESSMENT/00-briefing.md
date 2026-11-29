切片：P102 STATIC-ANALYSIS-UPGRADE-ASSESSMENT 静态分析升级评估片
（S 档 · 评估类 · 三合一）
=====================================================================

【〇·零】记忆唤醒（开场必读；起草惯例红线，未登入准则/OB/ADR）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档——用户
2026-11-29 裁定默认档；预设升级触发：① 方案书 >10,000 字符或主控
连续漂移 ≥2 次 ⇒ 停下升级 V4 Pro，不得静默切换）。本片 = P102，
S 档评估类片，片名 = `STATIC-ANALYSIS-UPGRADE-ASSESSMENT`。目标 =
三合一评估（共享「静态分析 / 机械判据升级」主题）：① OB-61 源码级
不变量测试升级 AST 级结构断言的收益/成本论证；② OB-99 时序临时件
长期方案两案对照（AST 污点追踪可行性 vs ⑧c 记录态收口）；③ OB-100
未提交位置违规是否提升为 G9-d 机械判据的论证。**评估类：只产出
论证与处置建议，不改规则条文、不立实现**。步骤 0 顺带登记 OB-151
（试点顺延第 28 次独立登记位，既定模式）。档位启动前设定、不得
中途升档（§8.3）。不预设临时授权——额度用尽按 §7.8.3 停。

关键锚点（步骤 0 须实测核对，以仓库实况为准）：
- HEAD / origin = `c367cef`（实况）；准则 = v1.86（本片将升 v1.87）；
  SELFTEST = 810/810；三作用域 = TOTAL_FAIL=0
- 滚动窗口 v83 / v84 / v85 = 213 / 213 / 214（按磁盘 LF 计数；v85
  行数由 v86 复核）
- 机械读数 ADR 48 / OB 150 / DR 19 / 顺延独立登记位 27（OB-149；
  本片步骤 0 登记第 28 次后 OB=151、顺延=28）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识
- 编号 P102；标识 STATIC-ANALYSIS-UPGRADE-ASSESSMENT；分级 [SLICE]；
  类型 = 评估类（三合一：OB-61 / OB-99 / OB-100）；规模 = S；
- 步骤链：0（含 OB-151 顺延登记）→ ① 评估方案与逐项论证
  （**停点 1**）→ ②③ 处置落地（按裁定：处置列翻转 / 登记 / 建议
  立片）→ ④ → ⑤ → ⑥（跳过，经 ⑦ 确认）→ ⑦ → ⑧a 报告对 → ⑨ →
  ⑧b → ⑧c → ⑩；
- 主控 = DeepSeek V4.1 Flash (deepseek) **High**（用户 2026-11-29
  裁定；升级触发预设见 〇·零）；
- **停点 1 闸（硬）**：① 产出四件候选——a. OB-61 论证（AST 升级
  收益/成本两案：建议立片 / 不实施）；b. OB-99 长期方案两案对照
  （AST 污点追踪可行性 vs ⑧c 记录态收口，附各自前提与残留面）；
  c. OB-100 论证（G9-d 机械判据提升：建议立片 / 维持 §5.1 三段
  处置架）；d. OB-151 登记文本 + 升版确认（v1.87，§0.2）——主控
  在 ① 停下报用户裁定，**不得自行决定**；
- ⑦ 档位 = **已定**：`DeepSeek V4 Pro (deepseek)` **S 档 1 终审 +
  1 复审（1+1，§7.5）**（依据 = 预算策略「纯文档且不触 §7.2.1 ③
  语义 ⇒ V4 Pro」；本片只评估与登记，不改规则条文；P97/P99 先例）。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P102 段尚未登记 ⇒
步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P102 — `STATIC-ANALYSIS-UPGRADE-ASSESSMENT`（静态分析升级评估 · 评估类）
| 字段 | 内容 |
|---|---|
| 标识 | `STATIC-ANALYSIS-UPGRADE-ASSESSMENT`（台账编号 = P102；来源 = v85 快照 §五 OB-61 / OB-99 / OB-100 + 顾问 S2 前排片合并方案 + 用户 2026-11-29 点名） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | ① OB-61：源码级不变量测试升级 AST 级结构断言——收益/成本论证（建议立片 / 不实施）；② OB-99：时序临时件长期方案两案对照（AST 污点追踪可行性 vs ⑧c 记录态收口）；③ OB-100：未提交位置违规是否提升为 G9-d 机械判据——论证（建议立片 / 维持三段处置架）；④ 步骤 0 登记 OB-151（顺延第 28 次） |
| 依赖 | v85 快照闭环；OB-61 行（§12.4，现约 :1184，以实读为准）、OB-99 行（现约 :1222）、OB-100 行（现约 :1223）；P95 / P99 评估类先例；无其它前置 |
| 规模 | S |
| 步骤 | 0 → ①（停点 1）→ ②③ 处置落地 → ④ → ⑤ → ⑥ 跳过 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ |
| 现状缺口 | 三项 OB 长期非终态（待议 1 + 观察中 2），升级论证均未执行；顺延独立登记位待补第 28 次 |
| 交付物 | ① 评估方案（三 OB 逐项论证 + 处置建议）；② 处置列翻转 / 注记（按停点 1 裁定）；③ 台账 P102 段与完成记录；④ 报告对 `docs/validation/static-analysis-upgrade-assessment{,_EN}.md`；⑤ 证据包 |
| 验收证据 | ① 三项论证各有收益/成本与前提、残留面；② 每项结论四选一（建议立片 / 不实施 / 维持 / 接受记录态）且有判据；③ 处置翻转双语严格镜像；④ 门禁 tree/index/ci TOTAL_FAIL=0 + CI 双腿 success + SELFTEST 810/810 不变 |
| 边界 | 评估类：不改任何规则条文与判据实现；只翻处置列状态词 + 注记；若某 OB 需实现仅列「建议立片」交用户排期；不改 tools/gates/** / internal/** / ci.yml / CONTRACTS / schema / fixtures / workflows；G5-b 闭集不动；不新增 ADR（① 判定）；不做 gitee |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `DeepSeek V4 Pro (deepseek)` **S 档 1 终审 + 1 复审（1+1，§7.5）**；⑥ 跳过（不触判据实现文件，经 ⑦ 确认，P72 先例）；盲审不抽；批量辅助 GLM-5.3-Flash ≥2（modelId `glm-5.3-flash`，禁 `glm-5.3`）；主控 = Flash High（用户裁定，不得作先例） |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v85 快照闭环 |

一 背景与目标
- 背景：OB-61（2026-10-03，⑦ 复审新增 Low）与 OB-99 / OB-100
  （2026-10-19，⑨ 追加事实）长期非终态，升级论证均未执行；顾问
  S2 前排片整合为评估类合并片，用户 2026-11-29 点名。
- 目标：见权威输入「目标」字段。**停点 1 闸为本片安全前提**。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写
§2.2 限定名，以 operator UI 当前显示为准）
- ① 架构：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（单打；
  Sol 不参与、不双打——本片为评估类，无并发/崩溃类设计对象）；
- ②③ 文档：`prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
  （文档型退化，§13.1.9）；
- ⑤ 预审：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（调用隔离
  R2.6）；
- ⑥ 独立扫描：跳过（不触 gate.js / selftest.js 判据实现文件，经 ⑦
  确认，P72 先例）；
- ⑦ 独立终审：`independent-reviewer` + `DeepSeek V4 Pro (deepseek)`
  **1 终审 + 1 复审（S 档 1+1，§7.5）**；盲审不抽；
- ⑧a/⑧b 文档：`prfrail-documenter` + `DeepSeek V4.1 Flash
  (deepseek)`；
- 批量辅助 GLM-5.3-Flash ≥2（`deep-reasoner` + `GLM-5.3-Flash
  (glm)`，modelId `glm-5.3-flash`，禁 `glm-5.3`）；严格串行、禁
  quick-researcher；审查输入包消毒（§7.3）；计量以调用回执为单一
  真值源；探针 0；R 达 2 ⇒ §9.2 停下升级。

三 环境声明
- Ubuntu VM 不开、代理不开、不做 gitee；⑨ = 三作用域 `--all
  --skip-base` 全绿 + SELFTEST 810/810 不变 + 双语六形状；CI 双腿
  按 §11.2 观察记录。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v85{,_EN}.md §一）：HEAD
  实况 `c367cef`；准则 v1.86；SELFTEST 810/810；三作用域 0；v83 /
  v84 / v85 = 213 / 213 / 214（磁盘 LF）；机械读数 ADR 48 / OB 150 /
  DR 19 / 顺延独立登记位 27；tmp 断言两件。≥2 项不符 ⇒ 先报终态
  读数再继续；
- **台账 P102 段未登记 ⇒ 先按 〇.5 落「⬜ 未立项」（双语），再翻
  「执行中」并跑门禁（index/tree）**；**OB-151 顺延登记（§12.4，
  双语同位）**：现象 = 「试点继续顺延第 28 次」+ 理由（评估类片
  不改规则语义、不满足 §12.1 试点选择标准；队列清空、S2 前重评
  blocked）；机械核对实况 = §12.4 独立登记位最大第 27 次（OB-149）
  ⇒ 本片取第 28 次；处置列 = 已裁决（四要素：裁决人 = 用户；日期 =
  2026-11-29；理由 = 同上；依据 = 本起跑消息原文）+ 不得作先例；
- R/D = 0 基线；临时件落点 = tmp/P102-STATIC-ANALYSIS-UPGRADE-
  ASSESSMENT/（⑧c 前只增不删；D 累计达 3 ⇒ 强制停片）；
- input-list.md + freedom-list.md；起跑消息原文落盘 00-briefing.md
  （§13.1.10，落 docs/validation/evidence/
  P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2
  逐字机械读取；**提交纪律（P98 纠正口径，硬）**：片内任何
  commit/push 必须逐次同轮授权；「等同轮授权」句仅指 ⑩ 停点后
  单次授权。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v85.md 及 _EN（§一 锚点 / §四 队列 / §五
   观察项）；
2. docs/DELIVERY_DIRECTIVE.md §12.4 的 OB-61 行（现约 :1184）、
   OB-99 行（现约 :1222）、OB-100 行（现约 :1223）、OB-119 /
   OB-149 行（顺延登记范式）/ §5.1 三段处置架（v1.45）与 §6.3 的
   G9 行「已知边界」段 / §7.5 / §13.1.10 / §13.2.2；
3. docs/t027/REMAINING_SLICES{,_EN}.md（P102 登记位）；
4. 评估类先例报告：docs/validation/gates-criteria-async{,_EN}.md
   （P95，收益论证闸）/ ob-triage-assessment{,_EN}.md（P99，评估类
   三合一）；
5. docs/CODING_CONVENTIONS.md（.md = BOM + LF）。

六 实现要点（缺一退回）
- OB-61：收益/成本论证含攻击面列举（等价改写形态）、AST 工具链
  依赖与维护成本、现有文本判据的失效边界；结论四选一；
- OB-99：两案对照各自前提、覆盖/残留面与触发口径（AST 污点追踪的
  可行性证据 vs ⑧c 记录态收口的既有架子）；不得宣称 v1.39 已覆盖
  时序形态（OB-99 行明文）；
- OB-100：G9-d 提升论证含形态闭集 / 未跟踪检测面 / 与 §5.1 三段
  处置架的关系；结论四选一；
- **停点 1 触发即停**：报四件候选候用户裁定，不等额用完；
- ②③ 只做裁定授权的处置（状态词翻转 / 注记 / 登记）；SELFTEST
  810/810 必须不变。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. docs/DELIVERY_DIRECTIVE{,_EN}.md：**升 MINOR v1.87**（头部 +
   §0.3 新行 + 受影响在飞切片列）+ OB-151 行（步骤 0）+ OB-61 /
   OB-99 / OB-100 处置列翻转或注记（按停点 1 裁定；若裁定仅报告
   登记不触准则，仍因 OB-151 行升版——§0.2 每次变更必须更新版本
   号）；
2. docs/t027/REMAINING_SLICES{,_EN}.md：P102 段新增（⬜→🔄→✅）+
   完成记录；
3. docs/validation/static-analysis-upgrade-assessment{,_EN}.md
   （报告对，新增，双语严格镜像 + artifacts 围栏）；
4. 证据包 docs/validation/evidence/
   P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/（00-briefing、
   input-list、freedom-list、01-arch 评估方案、审查原文、
   MANIFEST / SHA256SUMS）。

不动：
5. CHECKLIST_v85{,_EN}（v86 再吸收）；tools/gates/**；internal/**；
   ci.yml / workflows；CONTRACTS / schema / fixtures；G5-b 闭集与
   模型白名单；ADR_REGISTER；s1-exit / p57 门表；DEV_PLAN；G4b
   白名单。

八 边界
- 评估类：不改任何准则条文与判据实现；只做处置列状态词翻转与注记；
  需实现的 OB 仅列「建议立片」；不预设临时授权；不做 gitee。

九 回执要求
- 首行 P102: STARTED；四要素（裁决人=用户、日期=2026-11-29、理由=
  S2 前清账评估合并（OB-61 + OB-99 + OB-100 静态分析升级论证）、
  依据=本起跑消息 + v85 快照 §五 + §12.4 的 OB-61/OB-99/OB-100）；
- 锚点 + 模型/档位（主控 Flash High（升级触发预设）/ ①⑤ V4 Pro
  单打（Sol 不参与）/ ⑥ 跳过经 ⑦ 确认 / ⑦ V4 Pro S 档 1+1 /
  GLM-5.3-Flash ≥2）逐项复述；
- **停点 1 触发即停**：报四件候选候用户裁定，不得自行决定；
- 任一环报 Medium+ ⇒ 原位重跑至清零（§5.3），禁跳序；
- 提交纪律（P98 纠正口径）：片内任何 commit/push 必须逐次同轮授权；
- 单次输出 ≤ 10,000 字符（§13.1.16）；提交信息英文；完成后停于 ⑩，
  等同轮授权；仅 origin。
