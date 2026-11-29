# P101 `DIRECTIVE-OB53-OB135-SWEEP` — 起跑消息原文（§13.1.10）

> 本文件逐字转录用户 2026-11-29 起跑消息。落盘时间 = 步骤 0。

切片：P101 DIRECTIVE-OB53-OB135-SWEEP 治理合并片（M 档 · 治理片 · 三合一）
=====================================================================

【〇·零】记忆唤醒（开场必读；起草惯例红线，未登入准则/OB/ADR）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档——用户
2026-11-29 裁定默认档；**预设升级触发**：① 方案书 >10,000 字符或
主控连续漂移 ≥2 次 ⇒ 停下升级 V4 Pro，不得静默切换）。本片 = P101，
M 档治理片，片名 = `DIRECTIVE-OB53-OB135-SWEEP`。目标 = 三合一
清账：① OB-53 未闭两项（成本上限重估 + `model:"auto"` 透传禁令）；
② OB-135（§5.1 同命令建删特例排除域是否放宽）；③ 步骤 0 顺带登记
OB-149（试点顺延第 27 次独立登记位，既定模式）。档位启动前设定、
不得中途升档（§8.3）。不预设临时授权——额度用尽按 §7.8.3 停。

关键锚点（步骤 0 须实测核对，以仓库实况为准）：
- HEAD / origin = `c994087`（实况）；准则 = v1.85（本片预计升 v1.86）；
  SELFTEST = 810/810（若裁定涉代码新增断言则换代，以 ① 方案书为准）；
  三作用域 = TOTAL_FAIL=0
- 滚动窗口 v82 / v83 / v84 = 213 / 213 / 213（按磁盘 LF 计数；v84
  行数由 v85 复核）
- 机械读数 ADR 48 / OB 148 / DR 19 / 顺延独立登记位 26（OB-148；
  本片步骤 0 登记第 27 次后 OB=149、顺延=27）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识
- 编号 P101；标识 DIRECTIVE-OB53-OB135-SWEEP；分级 [SLICE]；类型 =
  治理片（三合一清账）；规模 = M；
- 步骤链：0（含 OB-149 顺延登记）→ ① 方案书（**停点 1**）→ ② 实现
  （文档 / 文档+代码，按裁定）→ ③ 一致性核对 → ④ 门禁 → ⑤ 预审 →
  ⑥（按停点 1 裁定：涉 internal/** 或 schema ⇒ 必做；纯文档 ⇒ 跳过
  经 ⑦ 确认）→ ⑦ 终审 → ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩；
- 主控 = DeepSeek V4.1 Flash (deepseek) **High**（用户 2026-11-29
  裁定；升级触发预设见 〇·零）；
- **停点 1 闸（硬）**：① 产出四件候选——a. OB-53 成本上限重估方案
  （§5.2 / §7.5 现价与上限口径重估，修订文本或「无需修订」结论，附
  依据）；b. `auto` 禁令深度三案对照（A 仅准则 §2.4 禁令句 / B 准则
  + 代码 fail-closed（`ai_probe_copilot.go` 拒绝 `model:"auto"`，
  触 internal/**）/ C 准则 + 代码 + schema 禁止（触 CONTRACTS /
  schema / fixtures 契约域），各案附边界与 ⑥ 需求）；c. OB-135 排除
  域两案对照（放宽：§5.1 文本修订 + 是否连带 G9 判据口径——若连带
  属判据本体改动须明示；不放宽：翻处置或维持 + 注记）；d. OB-149
  登记文本 + 升版判定——主控在 ① 停下报用户裁定，**不得自行决定**；
- ⑦ 档位 = **已定**：`GPT-5.3-Codex (copilot)` **治理片档 1 终审 +
  3 复审（1+3，§7.5）**（触规则语义修订 ⇒ Codex 硬规则；Copilot
  额度 2026-11-27 状态 81% 充足）。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P101 段尚未登记 ⇒
步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P101 — `DIRECTIVE-OB53-OB135-SWEEP`（治理合并 · 治理片）
| 字段 | 内容 |
|---|---|
| 标识 | `DIRECTIVE-OB53-OB135-SWEEP`（台账编号 = P101；来源 = v84 快照 §五 OB-53 / OB-135 + 顾问 S2 前排片合并方案 + 用户 2026-11-29 点名） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | ① OB-53 两项：成本上限重估（§5.2/§7.5）+ `model:"auto"` 透传禁令（§2.4；`internal/adapters/ai_probe_copilot.go:114` 现原样透传）；② OB-135：§5.1 同命令建删特例排除域是否放宽（两案对照）；③ 步骤 0 登记 OB-149（顺延第 27 次） |
| 依赖 | v84 快照闭环；OB-53 行（§12.4，现约 :1173，以实读为准）与 OB-135 行（现约 :1255）；P98 / P91 治理片先例；无其它前置 |
| 规模 | M |
| 步骤 | 0 → ①（停点 1）→ ② 实现（按裁定）→ ③ 核对 → ④ → ⑤ → ⑥（按裁定）→ ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ |
| 现状缺口 | OB-53 两项未闭（成本上限重估无落地记录、auto 透传无禁令句）；OB-135 排除域方向未裁；顺延独立登记位待补第 27 次 |
| 交付物 | ① 方案书四件（重估方案 / 禁令三案 / 排除域两案 / OB-149 文本 + 升版判定）；② 准则修订 v1.86（按裁定）+ 条件代码/schema 改动（按裁定 B/C）；③ OB-53 / OB-135 处置列翻转或注记；④ 报告对 `docs/validation/directive-ob53-ob135-sweep{,_EN}.md`；⑤ 台账 P101 段与完成记录；⑥ 证据包 |
| 验收证据 | ① 修订文本逐字锚定 §2.4 / §5.1 / §5.2 / §7.5 实读位置；② 成本上限重估附 operator UI 实读或既有条款依据（P98 先例口径）；③ 若裁定 B/C：auto fail-closed 测试（变异可证伪）+ SELFTEST 新断言与 ① 方案书一致；④ 三作用域 TOTAL_FAIL=0 + CI 双腿 success；⑤ 双语六形状全等 + numstat 对称 |
| 边界 | 不改判据实现（除非停点 1 裁定明确含 G9 口径 / 代码 / schema，则严格按裁定范围）；不改 ci.yml / workflows；G5-b 闭集与模型白名单不动（auto 禁令是准则文本，不扩闭集）；不新增 ADR（① 判定）；不做 gitee |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P101-DIRECTIVE-OB53-OB135-SWEEP/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `GPT-5.3-Codex (copilot)` **治理片档 1 终审 + 3 复审（1+3，§7.5）**；⑥ = 视停点 1 裁定（涉 internal/** / schema ⇒ `MAI Code 2 Flash (copilot)` 必做 1 轮；纯文档 ⇒ 跳过经 ⑦ 确认）；盲审不抽；批量辅助 GLM-5.3-Flash ≥2（modelId `glm-5.3-flash`，禁 `glm-5.3`）；主控 = Flash High（用户裁定，不得作先例） |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v84 快照闭环 |

一 背景与目标
- 背景：OB-53（2026-09-29 立项预留，四项已落三项，剩成本上限重估与
  auto 透传禁令）；OB-135（2026-11-02 判定更正，§5.1 排除域方向待
  裁）；顾问 S2 前排片整合为治理合并片，用户 2026-11-29 点名。
- 目标：见权威输入「目标」字段。**停点 1 闸为本片安全前提**。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写
§2.2 限定名，以 operator UI 当前显示为准）
- ① 架构：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（单打；
  Sol 不参与、不双打——本片无并发/崩溃类设计对象；升级触发预设见
  〇·零）；
- ② 实现：按停点 1 裁定——纯文档 = `prfrail-documenter`；含代码 =
  `prfrail-implementer`（均 + `DeepSeek V4.1 Flash (deepseek)`，
  R2.1 显式传 model）；
- ③ 核对：`prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`
  （或主控集成，按裁定范围）；
- ⑤ 预审：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（调用隔离
  R2.6）；
- ⑥ 独立扫描：按停点 1 裁定（必做 = `independent-reviewer` +
  `MAI Code 2 Flash (copilot)` 1 轮；否则跳过经 ⑦ 确认）；
- ⑦ 独立终审：`independent-reviewer` + `GPT-5.3-Codex (copilot)`
  **1 终审 + 3 复审（治理片档 1+3，§7.5）**；盲审不抽；
- ⑧a/⑧b 文档：`prfrail-documenter` + `DeepSeek V4.1 Flash
  (deepseek)`；
- 批量辅助 GLM-5.3-Flash ≥2（`deep-reasoner` + `GLM-5.3-Flash
  (glm)`，modelId `glm-5.3-flash`，禁 `glm-5.3`）；严格串行、禁
  quick-researcher；审查输入包消毒（§7.3）；计量以调用回执为单一
  真值源；探针 0；R 达 2 ⇒ §9.2 停下升级。

三 环境声明
- Ubuntu VM 不开、代理不开、不做 gitee；⑨ = 三作用域 `--all
  --skip-base` 全绿 + SELFTEST 810/810 不变（若裁定含新断言则总数与
  ① 方案书一致）+ 双语六形状；CI 双腿按 §11.2 观察记录。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v84{,_EN}.md §一）：HEAD
  实况 `c994087`；准则 v1.85；SELFTEST 810/810；三作用域 0；v82/
  v83/v84 = 213/213/213（磁盘 LF）；机械读数 ADR 48 / OB 148 /
  DR 19 / 顺延独立登记位 26；tmp 断言两件。≥2 项不符 ⇒ 先报终态
  读数再继续；
- **台账 P101 段未登记 ⇒ 先按 〇.5 落「⬜ 未立项」（双语），再翻
  「执行中」并跑门禁（index/tree）**；**OB-149 顺延登记（§12.4，
  双语同位）**：现象 = 「试点继续顺延第 27 次」+ 理由（治理片改规则
  语义，不满足 §12.1 试点选择标准；队列清空、S2 前重评 blocked）；
  机械核对实况 = §12.4 独立登记位最大第 26 次（OB-148）⇒ 本片取
  第 27 次；处置列 = 已裁决（四要素：裁决人 = 用户；日期 =
  2026-11-29；理由 = 同上；依据 = 本起跑消息原文）+ 不得作先例；
- R/D = 0 基线；临时件落点 = tmp/P101-DIRECTIVE-OB53-OB135-SWEEP/
  （⑧c 前只增不删；D 累计达 3 ⇒ 强制停片）；
- input-list.md + freedom-list.md；起跑消息原文落盘 00-briefing.md
  （§13.1.10，落 docs/validation/evidence/
  P101-DIRECTIVE-OB53-OB135-SWEEP/）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2
  逐字机械读取；**提交纪律（P98 纠正口径，硬）**：片内任何
  commit/push 必须逐次同轮授权；「等同轮授权」句仅指 ⑩ 停点后
  单次授权。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v84.md 及 _EN（§一 锚点 / §四 队列 / §五
   观察项）；
2. docs/DELIVERY_DIRECTIVE.md §2.2（三元组与 R2.1/R2.6）/ §2.4
   （模型白名单，auto 禁令落点）/ §5.1（同命令建删特例，OB-135
   落点）/ §5.2 与 §7.5（成本上限与单价，OB-53 重估落点）/ §12.4
   的 OB-53 行（现约 :1173）、OB-135 行（现约 :1255）、OB-119 /
   OB-128 / OB-148 行（顺延登记范式）/ §13.1.10 / §13.2.2；
3. internal/adapters/ai_probe_copilot.go（:114 附近，auto 透传现状）；
4. docs/t027/REMAINING_SLICES{,_EN}.md（P101 登记位）；
5. 治理片先例报告：docs/validation/directive-review-tier-align
   {,_EN}.md（P98）/ directive-ci-invocation-sync{,_EN}.md（P91）；
6. docs/CODING_CONVENTIONS.md（.md = BOM + LF；.go = 无 BOM + LF）。

六 实现要点（缺一退回）
- OB-53 成本上限重估：以 ① 方案书为准，依据 = operator UI 实读或
  既有条款，落 §5.2 / §7.5 修订文本（或「无需修订」结论如实登记）；
- auto 禁令：深度以停点 1 裁定为准；A 案只加 §2.4 禁令句；B/C 案按
  裁定范围同步代码 / schema 与 fail-closed 测试（变异可证伪）；
- OB-135：以停点 1 裁定为准；「放宽」案若连带 G9 判据口径须在方案
  书中明示属判据本体改动（按边界仅列建议或按裁定执行）；「不放宽」
  案翻处置或维持 + 注记；
- **停点 1 触发即停**：报四件候选候用户裁定，不等额用完；
- ②③ 只做裁定授权的动作；SELFTEST 总数变化（如有）必须与 ① 方案
  书一致并在报告如实记录（v85 快照吸收）。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. docs/DELIVERY_DIRECTIVE{,_EN}.md：v1.86（头部 + §0.3 新行 +
   受影响在飞切片列）+ OB-149 行（步骤 0）+ OB-53 / OB-135 处置列
   翻转或注记 + §2.4 / §5.1 / §5.2 / §7.5 修订（按停点 1 裁定）；
2. （条件）internal/adapters/ai_probe_copilot.go 与 CONTRACTS /
   schemas / fixtures（仅当停点 1 裁定 B/C，严格按裁定范围）；
3. docs/t027/REMAINING_SLICES{,_EN}.md：P101 段新增（⬜→🔄→✅）+
   完成记录；
4. docs/validation/directive-ob53-ob135-sweep{,_EN}.md（报告对，
   新增，双语严格镜像 + artifacts 围栏）；
5. 证据包 docs/validation/evidence/P101-DIRECTIVE-OB53-OB135-SWEEP/
   （00-briefing、input-list、freedom-list、01-arch 方案书、审查
   原文、MANIFEST / SHA256SUMS）。
不动：
6. CHECKLIST_v84{,_EN}（v85 再吸收）；tools/gates/**（除非停点 1
   裁定明确含 G9 口径，则按裁定）；ci.yml / workflows；G5-b 闭集与
   模型白名单；ADR_REGISTER（① 判定）；s1-exit / p57 门表；DEV_PLAN
   （① 按 §11.2 文档域判定）；G4b 白名单。

八 边界
- 治理片：只改 §2.4 / §5.1 / §5.2 / §7.5 相关行 + 版本包 + 台账与
  报告；不改判据实现（除非停点 1 裁定明确含 G9 口径 / 代码 / schema，
  则严格按裁定范围执行）；不新增 ADR（① 判定）；不预设临时授权；
  不做 gitee。

九 回执要求
- 首行 P101: STARTED；四要素（裁决人=用户、日期=2026-11-29、理由=
  S2 前清账治理合并（OB-53 两项 + OB-135 排除域）、依据=本起跑消息
  + v84 快照 §五 + §12.4 的 OB-53/OB-135）；
- 锚点 + 模型/档位（主控 Flash High（升级触发预设）/ ① V4 Pro 单打
  （Sol 不参与）/ ⑤ V4 Pro / ⑥ 按裁定 / ⑦ GPT-5.3-Codex 治理档
  1+3 / GLM-5.3-Flash ≥2）逐项复述；
- **停点 1 触发即停**：报四件候选候用户裁定，不得自行决定；
- 任一环报 Medium+ ⇒ 原位重跑至清零（§5.3），禁跳序；
- 提交纪律（P98 纠正口径）：片内任何 commit/push 必须逐次同轮授权；
- 单次输出 ≤ 10,000 字符（§13.1.16）；提交信息英文；完成后停于 ⑩，
  等同轮授权；仅 origin。
