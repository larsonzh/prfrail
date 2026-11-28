# P100 GATES-HYGIENE 起跑消息原文（00-briefing）

切片：P100 GATES-HYGIENE 门禁入口卫生片（M 档 · 工具片 · 三合一）
=====================================================================

【〇·零】记忆唤醒（开场必读；起草惯例红线，未登入准则/OB/ADR）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档——用户 2026-11-29 裁定回默认档，P98/P99 的 V4 Pro Max 不得作先例；若本片漂移 ≥2 次按 §9.2 停下升级）。本片 = P100，M 档工具片，片名 = `GATES-HYGIENE`。目标 = 三合一：① OB-105 修复（gate.js 的 `--list`/`--check` 判据 id 集对齐 + `base` 只在 `--all` 下执行的口径固化，判定逻辑本体零改动）；② 表格 2 处真实结构缺陷修复（DELIVERY_DIRECTIVE :2328 未转义 `|`、台账 DR-9 行 3 格补 5 格，内容逐字保全）；③ G1-a 表格结构判据覆盖盲区评估（只登记结论，不修判据本体）。顺带在步骤 0 完成 OB-148（试点顺延第 26 次独立登记，用户 2026-11-29 已裁定「下一真实切片步骤 0 登记」）。档位启动前设定、不得中途升档（§8.3）。不预设临时授权——额度用尽按 §7.8.3 停。

关键锚点（步骤 0 须实测核对，以仓库实况为准）：
- HEAD / origin = `851fbe2`（实况）；准则 = v1.84（本片预计升 v1.85）；SELFTEST = 806/806（若新增断言则换代，以 ① 方案书为准）；三作用域 = TOTAL_FAIL=0
- 滚动窗口 v81 / v82 / v83 = 213 / 213 / 213（按磁盘 LF 计数；v83 行数由 v84 复核）
- 机械读数 ADR 48 / OB 147 / DR 19 / 顺延独立登记位 25（OB-128；本片步骤 0 登记第 26 次后 OB=148、顺延=26）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识
- 编号 P100；标识 GATES-HYGIENE；分级 [SLICE]；类型 = 工具片（三合一：OB-105 入口对齐 + 表格修复 + G1-a 盲区评估）；规模 = M；
- 步骤链：0（含 OB-148 顺延登记）→ ① 方案书（停点 1）→ ② 实现 → ③ 测试与 A/B 对照 → ④ 门禁 → ⑤ 预审 → ⑥ 独立扫描（必做）→ ⑦ 终审 → ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩；
- 主控 = DeepSeek V4.1 Flash (deepseek) High（用户 2026-11-29 裁定）；
- 停点 1 闸（硬）：① 产出——a. OB-105 修法方案书（候选：--list 摘除 base / --check 支持 base / 仅标注，附 A/B 判定不变证据方案与 selftest 新断言草案）、b. 表格修复方案（逐字内容保全清单，双语）、c. G1-a 盲区结论 + OB-148 登记文本 + 升版判定——主控在 ① 停下报用户裁定，不得自行决定；
- ⑦ 档位 = 已定：`GPT-5.3-Codex (copilot)` 常规档 M 档 1 终审 + 2 复审（1+2，§7.5）（依据 = 触 gate.js / selftest.js 判据实现文件 ⇒ ⑦ 分档硬规则取 Codex；Copilot 额度 2026-11-27 状态 81% 充足）。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P100 段尚未登记 ⇒ 步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P100 — `GATES-HYGIENE`（门禁入口卫生 · 工具片）
| 字段 | 内容 |
|---|---|
| 标识 | `GATES-HYGIENE`（台账编号 = P100；来源 = v83 快照 §五 OB-105 + 顾问挂账「表格 2 处缺陷 + G1-a 盲区」+ 用户 2026-11-29 点名） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | ① OB-105：`--list`/`--check` 判据 id 集对齐 + base 口径固化，判定逻辑本体零改动；② 表格修复：DD :2328 未转义 `|` 转义、台账 DR-9 行补足 5 格（内容逐字保全）；③ G1-a 盲区评估：为何两处缺陷未被判据捕获，结论登记（不修判据本体）；④ 步骤 0 登记 OB-148（顺延第 26 次独立登记位） |
| 依赖 | v83 快照闭环；OB-105 行（§12.4，现约 :1224，以实读为准）；P88/P90/P92/P94/P96 工具片先例（判据本体零改动 + A/B 对照）；无其它前置 |
| 规模 | M |
| 步骤 | 0 → ①（停点 1）→ ② 实现 → ③ 测试与 A/B → ④ → ⑤ → ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ |
| 现状缺口 | `--check=base` 返回 unknown criterion（base 只在 `--all` 下执行，OB-105 原文）；DD :2328 与台账 DR-9 行两处表格结构缺陷（G1-a 未捕获）；G1-a 覆盖盲区未评估 |
| 交付物 | ① 方案书（OB-105 修法 + 表格修复方案 + 盲区结论 + OB-148 文本 + 升版判定）；② gate.js / selftest.js 改动（判定本体零改动 + A/B 逐字一致）；③ 表格修复（双语镜像）；④ 准则 v1.85（若 ① 判定）；⑤ 报告对 `docs/validation/gates-hygiene{,_EN}.md`；⑥ 台账 P100 段与完成记录；⑦ 证据包 |
| 验收证据 | ① 修复后 `--list` 枚举集与 `--check` 可选取集一致（selftest 新断言可证伪）；② A/B 对照：同输入判定输出逐字节相同；③ 表格修复前后单元格内容逐字保全（diff 仅分隔符/转义符）；④ SELFTEST 全 PASS（总数与 ① 方案书一致）；⑤ 三作用域 TOTAL_FAIL=0 + CI 双腿 success；⑥ 双语六形状全等 + numstat 对称 |
| 边界 | 判据判定逻辑本体零改动（只动 gate.js 入口层与 selftest.js 断言）；G1-a/G9 等判据本体不动（盲区结论只登记，若需修判据仅列「建议立片」）；表格修复 = 纯格式（不增删内容字）；不改 internal/** / ci.yml / CONTRACTS / schema / fixtures / workflows；G5-b 闭集与模型白名单不动；不新增 ADR（① 判定）；不做 gitee |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P100-GATES-HYGIENE/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P100-GATES-HYGIENE/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `GPT-5.3-Codex (copilot)` **M 档 1 终审 + 2 复审（1+2，§7.5）**；⑥ = `MAI Code 2 Flash (copilot)` 1 轮必做（触判据实现文件；≤3 轮按 §7.2 判定）；盲审不抽；批量辅助 GLM-5.3-Flash ≥2（modelId `glm-5.3-flash`，禁 `glm-5.3`——其为 ⑤ 备用档，OB-83）；主控 = Flash High（用户裁定回档，不得作先例） |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v83 快照闭环 |

一 背景与目标
- 背景：OB-105（2026-10-20 登记，⑨ 追加事实）暴露 `--list` 自述与 `--check` 行为不一致；顾问 2026-11-29 诊断发现 DD :2328 未转义 `|` 与台账 DR-9 行缺列（G1-a 未捕获）；用户点名三合一 + 顺延登记。
- 目标：见权威输入「目标」字段。停点 1 闸为本片安全前提。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写 §2.2 限定名，以 operator UI 当前显示为准）
- ① 架构：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（单打；用户裁定 GPT-6.2 Sol 不参与、不双打——本片无并发/协议语义/崩溃类设计对象）；
- ② 实现：`prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`（§2.2 实现位；与主控同模型过渡态，R2.1 仍须显式传 model）；
- ③ 测试：`prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`（A/B 机械比对可派 GLM 辅助）；
- ⑤ 预审：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（首选档；调用隔离 R2.6：⑤ 不得收到 ① 的推理历史）；
- ⑥ 独立扫描：`independent-reviewer` + `MAI Code 2 Flash (copilot)` 1 轮必做（触 gate.js / selftest.js；≤3 轮按 §7.2 判定）；
- ⑦ 独立终审：`independent-reviewer` + `GPT-5.3-Codex (copilot)` 1 终审 + 2 复审（M 档 1+2，§7.5）；盲审不抽；
- ⑧a/⑧b 文档：`prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`；
- 批量辅助 GLM-5.3-Flash ≥2（`deep-reasoner` + `GLM-5.3-Flash (glm)`，modelId `glm-5.3-flash`，禁 `glm-5.3`，先例 = OB-83）；严格串行、禁 quick-researcher（载体校正 OB-116）；审查输入包消毒（§7.3）；计量以调用回执为单一真值源；探针 0；R 达 2 ⇒ §9.2 停下升级。

三 环境声明
- Ubuntu VM 不开、代理不开、不做 gitee；⑨ = 三作用域 `--all --skip-base` 全绿 + SELFTEST 全 PASS（总数与 ① 方案书一致）+ A/B 逐字一致 + 双语六形状；CI 双腿按 §11.2 观察记录。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v83{,_EN}.md §一）：HEAD 实况 `851fbe2`；准则 v1.84；SELFTEST 806/806；三作用域 0；v81/v82/v83 = 213/213/213（磁盘 LF）；机械读数 ADR 48 / OB 147 / DR 19 / 顺延独立登记位 25；tmp 断言两件。≥2 项不符 ⇒ 先报终态读数再继续；
- 台账 P100 段未登记 ⇒ 先按 〇.5 落「⬜ 未立项」（双语），再翻「执行中」并跑门禁（index/tree）；OB-148 顺延登记（§12.4，双语同位）：现象 = 「试点继续顺延第 26 次」+ 理由（队列清空、S2 前重评 blocked，无满足 §12.1 试点选择标准的可起跑对象）；机械核对实况 = §12.4 独立登记位最大第 25 次（OB-128）；「第 26 次」字样已随 OB-14 复评结论出现（裁定语、非独立登记位）⇒ 本行补登第 26 次独立登记位；处置列 = 已裁决（四要素：裁决人 = 用户；日期 = 2026-11-29；理由 = 同上；依据 = 本起跑消息原文）+ 不得作先例；
- R/D = 0 基线；临时件落点 = tmp/P100-GATES-HYGIENE/（⑧c 前只增不删；D 累计达 3 ⇒ 强制停片）；
- input-list.md + freedom-list.md；起跑消息原文落盘 00-briefing.md（§13.1.10，落 docs/validation/evidence/P100-GATES-HYGIENE/）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2 逐字机械读取；提交纪律（P98 纠正口径，硬）：片内任何 commit/push 必须逐次同轮授权；「等同轮授权」句仅指 ⑩ 停点后单次授权。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v83.md 及 _EN（§一 锚点 / §四 层 3 / §五 观察项）；
2. docs/DELIVERY_DIRECTIVE.md §2.2 角色—载体—模型三元组（R2.1 / R2.6 硬规则）/ §12.4 的 OB-105 行（现约 :1224，以实读为准）与 OB-119/OB-128 行（顺延登记范式）/ §6.3 的 G1-a 行 / §7.5 / §13.1.10 / §13.2.2；
3. tools/gates/gate.js 与 tools/gates/selftest.js（现状：--list 列 base 第 19 位、--check=base 报 unknown criterion）；
4. docs/t027/REMAINING_SLICES{,_EN}.md（P100 登记位；DR-9 行现位约 :2670，以实读为准）；
5. 工具片先例报告：docs/validation/gates-perf-assess{,_EN}.md / gates-ci-perf{,_EN}.md / gates-selftest-split{,_EN}.md / gates-exempt{,_EN}.md / gates-base-cache{,_EN}.md（判据本体零改动 + A/B 对照口径）；
6. docs/CODING_CONVENTIONS.md（.md = BOM + LF；.js = 无 BOM + LF）。

六 实现要点（缺一退回）
- OB-105：修法以 ① 方案书为准，验收 = --list 枚举集与 --check 可选取集一致（selftest 新断言）+ 判定输出 A/B 逐字节相同 + base 口径在 --help 与 §6.1 表述一致（若涉准则措辞以停点 1 裁定为准）；
- 表格修复：DD :2328 的 `-Force | Measure-Object` 中 `|` 转义为 `\|`（双语同位）；台账 DR-9 行按表头 5 格重拆（编号/载体/症状/证据/处置计划，内容逐字保全，拆分点以 diff 最小化为准）；
- G1-a 盲区：定位两处缺陷未被捕获的机制原因，结论只登记（OB-105 处置列注记或停点 1 裁定的登记位），不改 G1-a 判据本体；
- 停点 1 触发即停：报方案书候选取用户裁定，不等额用完；
- ②③ 只做裁定授权的动作；SELFTEST 总数变化必须与 ① 方案书一致并在报告如实记录（v84 快照吸收）。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. tools/gates/gate.js：OB-105 修复（入口层；判定逻辑本体零改动）；
2. tools/gates/selftest.js：新断言（--list/--check id 集一致；总数 806 → 新数，与 ① 方案书一致）；
3. docs/DELIVERY_DIRECTIVE{,_EN}.md：v1.85（头部 + §0.3 新行 + 受影响在飞切片列）+ OB-148 行（步骤 0）+ OB-105 处置列翻「已处置（P100）」+ :2328 转义修复 + G1-a 盲区结论登记（按停点 1 裁定）；
4. docs/t027/REMAINING_SLICES{,_EN}.md：DR-9 行 5 格重拆 + P100 段新增（⬜→🔄→✅）+ 完成记录；
5. docs/validation/gates-hygiene{,_EN}.md（报告对，新增，双语严格镜像 + artifacts 围栏）；
6. 证据包 docs/validation/evidence/P100-GATES-HYGIENE/（00-briefing、input-list、freedom-list、01-arch 方案书、A/B 对照件、审查原文、MANIFEST / SHA256SUMS）。
不动：
7. CHECKLIST_v83{,_EN}（v84 再吸收）；internal/**；ci.yml / workflows；CONTRACTS / schema / fixtures；G5-b 闭集与模型白名单；ADR_REGISTER（① 判定）；s1-exit / p57 门表；DEV_PLAN（① 按 §11.2 文档域判定）；G4b 白名单（若修复引入新 CJK 字须按既有白名单纪律，本片不扩白名单）。

八 边界
- 判据判定逻辑本体零改动（P88/P90/P92/P94/P96 先例口径）；只动 gate.js 入口层与 selftest.js 断言；G1-a 本体不动（盲区结论只登记，需修判据仅列「建议立片」）；表格修复 = 纯格式、内容逐字保全；不预设临时授权；不做 gitee。

九 回执要求
- 首行 P100: STARTED；四要素（裁决人=用户、日期=2026-11-29、理由=清 S2 前挂账（OB-105 + 表格缺陷 + G1-a 盲区）三合一、依据=本起跑消息 + v83 快照 §五 + §12.4 的 OB-105）；
- 锚点 + 模型/档位（主控 Flash High（用户裁定回档、不得作先例）/ ① V4 Pro 单打（Sol 不参与）/ ②③⑧ Flash / ⑤ V4 Pro / ⑥ MAI Code 2 Flash 必做 / ⑦ GPT-5.3-Codex M 档 1+2 / GLM-5.3-Flash ≥2）逐项复述；
- 停点 1 触发即停：报方案书候选取用户裁定，不得自行决定；
- 任一环报 Medium+ ⇒ 原位重跑至清零（§5.3），禁跳序；
- 提交纪律（P98 纠正口径）：片内任何 commit/push 必须逐次同轮授权；
- 单次输出 ≤ 10,000 字符（§13.1.16）；提交信息英文；完成后停于 ⑩，等同轮授权；仅 origin。
