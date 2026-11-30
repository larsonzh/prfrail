切片：P103 GATES-AGENTPROBE-HYGIENE 门禁与探针卫生片（M 档 · 工具片 ·
停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）
=====================================================================

【〇·零】记忆唤醒（开场必读；起草惯例红线，未登入准则/OB/ADR）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档——用户
2026-11-30 裁定默认档；**升级触发预设**：① 方案书 >10,000 字符或
主控连续漂移 ≥2 次 ⇒ 停下升级 V4 Pro，不得静默切换）。本片 = P103，
M 档工具片，片名 = `GATES-AGENTPROBE-HYGIENE`。**停点 1 为真实
停点**：① 产出四件候选后**停下报用户裁定**（下方「推荐方向」仅供
裁定参照，主控不得自行决定）；用户裁定后，你按裁定继续 ②→⑩
**无人值守执行**（不等待用户），任何一环命中「停止条件」⇒ 停下报
终态、不进入下一环；**任何 commit/push 一律不执行**（⑩ 停下、暂存、
报提交授权请求）。目标 = 二合一：① OB-150（`tools/agent-probe` 两个
PS 探针的 `auto` 默认值与 `-Run` 绕过面收口）；② 层 3 候选
`GATES-G1A-COLUMN-COUNT`（g1a.js 按 §6.3 G1-a 第 2 条脚本化）。
步骤 0 顺带登记 OB-152（试点顺延第 29 次独立登记位，既定模式）。
档位启动前设定、不得中途升档（§8.3）。不预设临时授权——额度用尽按
§7.8.3 停。

关键锚点（步骤 0 须实测核对，以仓库实况为准）：
- HEAD / origin = `f62f06a`（实况）；准则 = v1.87（本片预计升 v1.88）；
  SELFTEST = 810/810（新增断言则换代，以 ① 方案书为准）；三作用域
  = TOTAL_FAIL=0
- 滚动窗口 v84 / v85 / v86 = 213 / 214 / 215（按磁盘 LF 计数；v86
  行数由 v87 复核）
- 机械读数 ADR 48 / OB 151 / DR 19 / 顺延独立登记位 28（OB-151；
  本片步骤 0 登记第 29 次后 OB=152、顺延=29）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识与停点 1
- 编号 P103；标识 GATES-AGENTPROBE-HYGIENE；分级 [SLICE]；类型 =
  工具片（二合一：OB-150 + GATES-G1A-COLUMN-COUNT）；规模 = M；
- 步骤链：0（含 OB-152 顺延登记）→ ① 方案书 → **停点 1（停下报
  用户裁定，主控不得自行决定）** → ② 实现（按裁定）→ ③ 测试与
  A/B 对照 → ④ 门禁 → ⑤ 预审 → ⑥ 独立扫描（必做）→ ⑦ 终审 →
  ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩（暂存 + 报授权请求，**不
  commit/push**）；
- 主控 = DeepSeek V4.1 Flash (deepseek) **High**；① 架构 =
  `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（单打，Sol 不
  参与）；② = `prfrail-implementer` + Flash；③ = `prfrail-tester`
  + Flash；⑤ = `deep-reasoner` + V4 Pro；⑥ =
  `independent-reviewer` + `MAI Code 2 Flash (copilot)` **必做**
  （触 g1a.js 判据实现文件）；⑦ = `independent-reviewer` +
  `GPT-5.3-Codex (copilot)` **M 档 1 终审 + 2 复审（1+2，§7.5）**；
  ⑧a/⑧b = `prfrail-documenter` + Flash；批量辅助 GLM-5.3-Flash ≥2
  （`deep-reasoner` + `GLM-5.3-Flash (glm)`，禁 `glm-5.3`）；盲审
  不抽；探针 0；
- **停点 1 四件候选的推荐方向（仅供用户裁定参照，不得作先例，
  主控不得自行决定）**：
  a. OB-150 修法方向 = 两个探针脚本的默认 `auto` 去除 + 显式 pin
     要求（默认值改「无默认显式必填」或「默认显式固定模型」，由 ①
     方案书二选一；`-Run` 路径与默认路径同受显式 pin 约束）；若 ①
     判定需改 §2.4 / CONTRACTS / 白名单 ⇒ 列为候选风险并停；
  b. GATES-G1A-COLUMN-COUNT = 按 §6.3 G1-a 第 2 条「逐表格块比对
     列数」脚本化（变更行作用域 + 剔除转义 + 表头列数基准 + T 系列
     夹具 + A/B 逐字对照）；只补实现、不放宽不收窄判据文本语义；若
     需扩大豁免 / 白名单面 ⇒ 列为候选风险并停；
  c. 升版 = MINOR v1.88（§0.2 必然：OB-152 行 + OB-150 处置列翻转
     + §6.3 G1-a 注记「已脚本化」+ §0.3 新行）；
  d. OB-152 顺延登记（步骤 0，现象 = 试点继续顺延第 29 次，机械
     核对 = 独立登记位最大第 28 次（OB-151），四要素 + 不得作先例）；
- **停止条件（任一命中 ⇒ 停下报终态，不进入下一环）**：① 方案书
  出现 Medium+ 设计风险或与准则冲突；② ⑤⑥⑦ 报 Medium+ 且原位
  重跑后仍未清零（§5.3）；③ R 达 2（§9.2）；④ 临时件 D 达 3；⑤
  ⑦ 额度用尽（§7.8.3）；⑥ 主控漂移 ≥2 次或 ① 方案书 >10,000
  字符（升级触发预设命中即停，不静默切换）。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P103 段尚未登记 ⇒
步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P103 — `GATES-AGENTPROBE-HYGIENE`（门禁与探针卫生 · 工具片）
| 字段 | 内容 |
|---|---|
| 标识 | `GATES-AGENTPROBE-HYGIENE`（台账编号 = P103；来源 = v86 快照 §五 OB-150 + §四 层 3 候选 GATES-G1A-COLUMN-COUNT + 用户 2026-11-30 点名合并） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | ① OB-150：两个 PS 探针（Invoke-AgentProbe.ps1 / Invoke-CandidateProbe.ps1）去除 auto 默认 + 显式 pin，-Run 路径同约束，探针 argv 禁令覆盖面无旁路；② GATES-G1A-COLUMN-COUNT：g1a.js 按 §6.3 G1-a 第 2 条脚本化（T 系列夹具 + A/B 逐字对照）；③ 步骤 0 登记 OB-152（顺延第 29 次） |
| 依赖 | v86 快照闭环；OB-150 行（§12.4，现约 :1274，以实读为准）；§6.3 G1-a 行与 tools/gates/lib/criteria/g1a.js；P88/P90/P92/P94/P96/P100 工具片先例；无其它前置 |
| 规模 | M |
| 步骤 | 0 → ① → **停点 1（用户裁定）** → ② 实现（按裁定）→ ③ 测试与 A/B → ④ → ⑤ → ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存，不提交） |
| 现状缺口 | 两探针默认 auto 且 -Run 可绕过统一 argv 禁令；g1a.js 列数比对从未脚本化（G1-a 文本第 2 条实现缺口）；顺延独立登记位待补第 29 次 |
| 交付物 | ① 方案书两份（探针修法二选一 + 列数比对设计）；② PS 脚本改动 + 测试；③ g1a.js + selftest.js 改动（T170+ 断言）；④ 准则 v1.88（OB-152 + OB-150 处置列 + §6.3 注记）；⑤ 报告对 `docs/validation/gates-agentprobe-hygiene{,_EN}.md`；⑥ 台账 P103 段与完成记录；⑦ 证据包 |
| 验收证据 | ① 两探针任何入口路径（默认 / -Model / -Run）不再出现 auto（测试可证伪）；② G1-a 列数比对：列数不符行判红（夹具正反例）+ 修复后 A/B 判定输出逐字一致（既有 PASS 面不变）+ 新增断言与 ① 方案书一致；③ SELFTEST 810 → 新数（与方案书一致）；④ 三作用域 TOTAL_FAIL=0 + CI 双腿 success；⑤ 双语六形状全等 + numstat 对称 |
| 边界 | 只动 tools/agent-probe/ 的 Invoke-AgentProbe.ps1 / Invoke-CandidateProbe.ps1 及其 Test 脚本（Test-AgentProbe.ps1 / Test-CandidateProbe.ps1）；CopilotCli.ps1 与 appcontainer-b2/ 不动（除非停点 1 裁定明确，否则按停止条件 ① 停下）；另动 tools/gates/lib/criteria/g1a.js + selftest.js + 准则版本包与 §12.4/§6.3 注记 + 台账与报告；不改 §2.4/CONTRACTS/schema（推荐方向 a）；G1-a 只补实现不放宽收窄（推荐方向 b）；不改 internal/** / ci.yml / workflows / fixtures；G5-b 闭集不动；不新增 ADR；不做 gitee；不 commit/push |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P103-GATES-AGENTPROBE-HYGIENE/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `GPT-5.3-Codex (copilot)` **M 档 1 终审 + 2 复审（1+2，§7.5）**（触判据实现 + PS 代码 ⇒ Codex 硬规则）；⑥ = `MAI Code 2 Flash (copilot)` 必做（触 g1a.js；≤3 轮按 §7.2 判定）；盲审不抽；GLM-5.3-Flash ≥2；主控 = Flash High |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v86 快照闭环 |

一 背景与目标
- 背景：OB-150（2026-11-29 登记，P101 ⑥ r1 发现）与层 3 候选
  GATES-G1A-COLUMN-COUNT（P100 盲区结论建议立片）为剩余可执行
  挂账；用户 2026-11-30 裁定合并为 P103 长任务（停点 1 真实停点，
  裁定后无人值守）。
- 目标：见权威输入「目标」字段。停点 1 四件候选与停止条件见 〇。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写
§2.2 限定名，以 operator UI 当前显示为准）
- 见 〇 的模型清单；②③ 载体按 §2.2 三元组；⑤ 调用隔离 R2.6；审查
  输入包消毒（§7.3）；计量以调用回执为单一真值源。

三 环境声明
- Ubuntu VM 不开、代理不开、不做 gitee、**不 commit/push**；⑨ =
  三作用域 `--all --skip-base` 全绿 + SELFTEST（新数，与 ① 方案书
  一致）+ A/B 逐字一致 + 双语六形状。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v86{,_EN}.md §一）：HEAD
  实况 `f62f06a`；准则 v1.87；SELFTEST 810/810；三作用域 0；v84/
  v85/v86 = 213/214/215（磁盘 LF）；机械读数 ADR 48 / OB 151 /
  DR 19 / 顺延独立登记位 28；tmp 断言两件。≥2 项不符 ⇒ 先报终态
  读数再继续；
- 台账 P103 段「⬜ 未立项」→「执行中」（双语）；OB-152 顺延登记
  （§12.4 双语，按推荐方向 d）；R/D = 0 基线；临时件落点；input-list
  + freedom-list；00-briefing 落盘（§13.1.10）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2
  逐字机械读取；**提交纪律（P98 纠正口径，硬）**：本片任何
  commit/push 一律不执行，⑩ 停下报授权请求。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v86.md 及 _EN（§一 锚点 / §四 队列 / §五
   观察项）；
2. docs/DELIVERY_DIRECTIVE.md §12.4 的 OB-150 行（现约 :1274，以
   实读为准）与 OB-151 行（顺延登记范式）/ §6.3 的 G1-a 行 / §7.5 /
   §13.1.10 / §13.2.2；
3. tools/agent-probe/Invoke-AgentProbe.ps1、Invoke-CandidateProbe.ps1
   与 tools/gates/lib/criteria/g1a.js、tools/gates/selftest.js；
4. docs/t027/REMAINING_SLICES{,_EN}.md（P103 登记位）；
5. 工具片先例报告：docs/validation/gates-base-cache{,_EN}.md（P96）/
   gates-hygiene{,_EN}.md（P100）；
6. docs/CODING_CONVENTIONS.md（.md = BOM + LF；.ps1 = BOM + LF；
   .js = 无 BOM + LF）。

六 实现要点（缺一退回）
- OB-150：① 方案书二选一（无默认显式必填 / 默认显式固定模型），
  附 -Run 路径约束与测试正反例；改动限 Invoke-AgentProbe.ps1 /
  Invoke-CandidateProbe.ps1 与 Test-AgentProbe.ps1 /
  Test-CandidateProbe.ps1；
- GATES-G1A-COLUMN-COUNT：① 方案书含列数基准口径（表头列数 /
  剔除转义 / 变更行作用域 / 空行与表格块边界）+ T170+ 夹具正反例 +
  A/B 对照方案（既有 PASS 面逐字不变）；
- **停点 1 裁定落地核对**：收到用户裁定后逐条核对 a/b 方向，严格
  按裁定执行 ②③；裁定超出本片边界 ⇒ 停下报终态；
- 停止条件六条全程生效（见 〇）；
- ⑩：门禁全绿 + 精确暂存 + 报告终态四连 + 提交授权请求（含建议
  提交信息），**不 commit/push**。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. tools/agent-probe/Invoke-AgentProbe.ps1 + Invoke-CandidateProbe.ps1
   （+ Test-AgentProbe.ps1 / Test-CandidateProbe.ps1，按停点 1 裁定）；
2. tools/gates/lib/criteria/g1a.js + tools/gates/selftest.js
   （T170+ 断言；SELFTEST 810 → 新数）；
3. docs/DELIVERY_DIRECTIVE{,_EN}.md：v1.88（头部 + §0.3 新行 +
   受影响在飞切片列）+ OB-152 行 + OB-150 处置列翻转（按停点 1
   裁定）+ §6.3 G1-a 注记「已脚本化」；
4. docs/t027/REMAINING_SLICES{,_EN}.md：P103 段新增（⬜→🔄→✅）+
   完成记录；
5. docs/validation/gates-agentprobe-hygiene{,_EN}.md（报告对，新增，
   双语严格镜像 + artifacts 围栏）；
6. 证据包 docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/
   （00-briefing、input-list、freedom-list、01-arch 方案书、A/B
   对照件、审查原文、MANIFEST / SHA256SUMS）。

不动：
7. CHECKLIST_v86{,_EN}（v87 再吸收）；internal/**；ci.yml /
   workflows；CONTRACTS / schema / fixtures；G5-b 闭集与模型白名单；
   ADR_REGISTER；s1-exit / p57 门表；DEV_PLAN；G4b 白名单（不扩）；
   CopilotCli.ps1 与 appcontainer-b2/（除非停点 1 裁定明确，否则按
   停止条件 ① 停下）。

八 边界
- 只做本片声明范围与停点 1 裁定方向内的改动；判定语义只补实现、
  不放宽收窄；不 commit/push；不预设临时授权；不做 gitee。

九 回执要求
- 首行 P103: STARTED；四要素（裁决人=用户、日期=2026-11-30、理由=
  清 S2 前剩余可执行挂账（OB-150 + 层 3 候选）合并、依据=本起跑
  消息 + v86 快照 §四/§五）；
- **停点 1 回执**：① 完成后停下报四件候选（a/b/c/d 逐项：修法二选一
  与理由 / 列数比对设计要点 / 升版判定 / OB-152 文本），附推荐方向
  与风险标注，**不得自行决定**；单次输出 ≤ 10,000 字符；
- 裁定后每环完成出简短进度回执（② DONE → ③ DONE → … → ⑩ STOP）；
  停止条件命中时回执说明命中条款与终态读数；
- ⑩ 回执含：终态四连 + 派单表机械读取口径 + 偏离登记（R/D）+ 暂存
  清单 + 提交授权请求（建议提交信息英文）；
- **任何 commit/push 一律不执行**；仅 origin 口径在授权后适用。
