# P99 OB-TRIAGE-ASSESSMENT 起跑消息原文（00-briefing）

切片：P99 OB-TRIAGE-ASSESSMENT 观察项清账评估（S 档 · 评估类 · 三合一）

【〇·零】记忆唤醒（开场必读；起草惯例红线，未登入准则/OB/ADR）
你是 VS Code 主控（DeepSeek V4 Pro (deepseek)，Max 档——延续 P98 用户裁定，与 ①⑤ 的 V4 Pro 同档，不得作先例）。本片 = P99，S 档评估类片，片名 = `OB-TRIAGE-ASSESSMENT`。目标 = 三合一评估：① §12.4 的 23 项非终态 OB 逐行评估（观察中 13 + 待议 9 + 待办 1）；② 层 3 候选 spawnGit 诊断评估（P27 报告 §5 第 5 条出处、无 §12.4 条目）；③ DR-FIX 复评状态核（OB-14 复评时点 = GATES-G1G5 / GATES-TIGHTEN 完成时，均已到——核是否已执行，未执行则按 §12.2 复评条款产出执行方案）。评估类：只产出评估表与处置建议，不改准则条文。档位启动前设定、不得中途升档（§8.3）。不预设临时授权——额度用尽按 §7.8.3 停。

关键锚点（步骤 0 须实测核对，以仓库实况为准）：
- HEAD / origin = `d75987c`（实况）；准则 = v1.83；SELFTEST = 806/806；三作用域 = TOTAL_FAIL=0
- 滚动窗口 v80 / v81 / v82 = 210 / 213 / 213（按 LF 计数；v82 自身行数由 v83 复核）
- 机械读数 ADR 48 / OB 146 / DR 18 / 试点顺延 25
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）
- HEAD 特别说明：v82 快照 §一表的 `edeb4e0` 是 v82 生成时点锚点；其后 v82 快照提交 `d75987c` 已落盘，HEAD 前移至 `d75987c`——以 `git rev-parse --short HEAD` 实况为准，不同属预期，不判锚点不符。

〇 切片标识
- 编号 P99；标识 OB-TRIAGE-ASSESSMENT；分级 [SLICE]；类型 = 评估类（OB 清账 + spawnGit 诊断 + DR-FIX 复评状态核，三合一）；规模 = S；
- 步骤链：0 → ① 三合一评估（23 OB 逐行 + spawnGit + OB-14 复评状态；停点 1）→ ②③ 处置落地（按裁定：§12.4 处置列翻转 / 注记追加 / 建议立片登记）→ ④ 门禁 → ⑤ 预审 → ⑥（跳过，经 ⑦ 确认）→ ⑦ 终审 → ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩；
- 主控 = DeepSeek V4 Pro (deepseek) Max（延续 P98 用户裁定，不得作先例）；
- 停点 1 闸（硬）：① 产出——评估表（23 OB 逐项：维持现状 / 翻「已处置」/ 翻「待议」/ 建议立片四选一 + 理由）、spawnGit 结论（立 OB 行 / 不立）、OB-14 复评状态结论（已执行证据 / 未执行 ⇒ 执行方案）——主控在 ① 停下时报用户裁定，不得自行决定；
- ⑦ 档位 = 已定：`DeepSeek V4 Pro (deepseek)` S 档 1 终审 + 1 复审（1+1，§7.5）（依据 = 预算策略「纯文档且不触 §7.2.1 ③ 语义 ⇒ V4 Pro」；本片只翻处置列与登记注记，不改规则条文）；
- 用户裁定（均不得作先例；停点 1 产出待你回场裁定）：
  a. 停点 1 产出 = 待裁定（评估表 / spawnGit 结论 / 复评方案）；
  b. 盲审不抽（不触身份准入 / 所有权 / 停机）；
  c. 探针 0；
  d. 批量辅助 GLM-5.3-Flash 实派 ≥2 次（modelId `glm-5.3-flash`，与 §2.2 批量辅助首选一致；禁用 `glm-5.3`——那是 §2.2 的 ⑤ 预审备用档，两型号不得混用，先例 = OB-83）；严格串行、载体 deep-reasoner、禁 quick-researcher，仅限耗时数据整理 / 双语镜像，派单写明字符上限。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P99 段尚未登记 ⇒ 步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P99 — `OB-TRIAGE-ASSESSMENT`（观察项清账评估 · 评估类）
| 字段 | 内容 |
|---|---|
| 标识 | `OB-TRIAGE-ASSESSMENT`（台账编号 = P99；来源 = v82 快照 §五 观察项 23 项 + §四 层 3 spawnGit + OB-14 复评挂账 + 用户 2026-11-28 点名） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | ① §12.4 的 23 项非终态 OB 逐行评估（观察中 13 / 待议 9 / 待办 1，每项四选一：维持 / 翻已处置 / 翻待议 / 建议立片）；② spawnGit 诊断评估（是否立 OB 行）；③ OB-14 的 DR-FIX 复评状态核（复评时点已到：GATES-G1G5 v1.36 与 GATES-TIGHTEN v1.33 均完成——核是否已执行，未执行则按 §12.2 产出执行方案，交停点 1 裁定） |
| 依赖 | v82 快照闭环；§12.4 台账逐行可读；无其它前置 |
| 规模 | S |
| 步骤 | 0 → ①（停点 1）→ ②③ 处置落地 → ④ → ⑤ → ⑥ 跳过 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ |
| 现状缺口 | 23 项 OB 长期非终态；spawnGit 未定是否立 OB；DR-FIX 复评状态未核 |
| 交付物 | ① 评估表（23 行四选一 + 理由）+ spawnGit 结论 + 复评状态结论；② §12.4 处置列翻转 / 注记（按停点 1 裁定）；③ 台账 P99 段与完成记录；④ 报告对 `docs/validation/ob-triage-assessment{,_EN}.md`；⑤ 证据包 |
| 验收证据 | ① 评估表覆盖 23 OB 全量、每行有判据（现状列原文引用）；② spawnGit 结论有出处与依据；③ OB-14 复评状态有证据（已执行 ⇒ 引用执行记录；未执行 ⇒ §12.2 口径的执行方案）；④ 处置翻转双语严格镜像；⑤ 门禁 tree/index/ci TOTAL_FAIL=0 + CI 双腿 success + SELFTEST 806/806 不变 |
| 边界 | 评估类：不改任何准则条文与判据实现；只翻 §12.4 处置列状态词 + 追加注记（若某 OB 需准则修订，仅列「建议立片」交用户排期）；不改 tools/gates/** / internal/** / ci.yml / CONTRACTS / schema / fixtures / workflows；G5-b 闭集不动；不新增 ADR（① 判定）；不做 gitee |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P99-OB-TRIAGE-ASSESSMENT/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `DeepSeek V4 Pro` **1 终审 + 1 复审（S 档 1+1，§7.5）**；⑥ 跳过（不触判据实现文件，经 ⑦ 确认，P72 先例）；盲审不抽；批量辅助 GLM-5.3-Flash ≥2（modelId `glm-5.3-flash`，禁 `glm-5.3`） |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v82 快照闭环 |

一 背景与目标
- 背景：v82 快照 §五 列 23 项非终态 OB（观察中 13 / 待议 9 / 待办 1，多数登记于 2026-09 下旬、长期未评估）；§四 层 3 仅剩 spawnGit 候选（P27 出处、无 §12.4 条目）；§12.2 的 DR-FIX 复评时点（GATES-G1G5 或 GATES-TIGHTEN 完成时）早已到达，§12.4 的 OB-14 处置列未见「复评已执行」结论 ⇒ 待核挂账。用户 2026-11-28 裁定 S2 前清账，三合一评估（先例 = DIRECTIVE-OB-SWEEP v1.32 / DIRECTIVE-V21-OBS-SWEEP v1.55 / P58 OB-TRIAGE）。
- 目标：见权威输入「目标」字段。
- 停点 1 闸为本片安全前提：① 评估后停下报用户，不得自行决定任何处置。

二 模型与审查链（启动前一次性设定，不得中途升档）
- ① 架构师：deep-reasoner + DeepSeek V4 Pro (deepseek) Max（三合一评估表；单打即可，不需要 Sol 双打）；
- ②③ 文档：prfrail-documenter + DeepSeek V4.1 Flash（文档型退化，§13.1.9）；
- ⑤ 预审：deep-reasoner + DeepSeek V4 Pro (deepseek) Max；
- ⑥ 独立扫描：跳过（不触 gate.js / selftest.js 等判据实现文件；经 ⑦ 确认，P72 先例）；
- ⑦ 独立终审：DeepSeek V4 Pro (deepseek) 1 终审 + 1 复审（S 档 1+1，§7.5）；盲审不抽；批量辅助 GLM-5.3-Flash ≥2（modelId `glm-5.3-flash`，见裁定 d）；审查输入包消毒（§7.3）；计量以调用回执为单一真值源；探针 0；R 达 2 ⇒ §9.2 停下升级。

三 环境声明
- Ubuntu VM 不开、代理不开、不做 gitee；⑨ = 三作用域 `--all --skip-base` 全绿 + SELFTEST 806/806 不变；CI 双腿按 §11.2 观察记录。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v82{,_EN}.md §一）：HEAD 实况 `d75987c`（表值 `edeb4e0` 为生成时点锚点，前移属预期，见 〇·零）；准则 v1.83；SELFTEST 806/806；三作用域 0；v80/v81 = 210/213（v82 = 213 按 LF 计数，自身留 v83）；机械读数 ADR 48 / OB 146 / DR 18 / 顺延 25；tmp 断言两件。≥2 项不符 ⇒ 先报终态读数再继续；
- 台账 P99 段未登记 ⇒ 步骤 0 先按 〇.5 落台账「⬜ 未立项」（双语），再翻「执行中」并跑门禁（index/tree）；
- R/D = 0 基线；临时件落点 = tmp/P99-OB-TRIAGE-ASSESSMENT/（⑧c 前只增不删；D 累计达 3 ⇒ 强制停片）；
- input-list.md + freedom-list.md；起跑消息原文落盘 00-briefing.md（§13.1.10，落 docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2 逐字机械读取；提交纪律（P98 纠正口径，硬）：片内任何 commit/push 必须逐次同轮授权；「等同轮授权」句仅指 ⑩ 停点后单次授权。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v82.md 及 _EN（§一 锚点 / §四 层 3 / §五 观察项 23 项清单）；
2. docs/DELIVERY_DIRECTIVE.md §12.1（试点选择标准）/ §12.2（回退与复评条款，OB-14 复评挂账）/ §12.4（23 项 OB 逐行原文）/ §7.5（⑦ 分层额度）/ §13.1.10 / §13.2.2；
3. docs/t027/REMAINING_SLICES{,_EN}.md（P99 登记位）；
4. docs/validation/p58-ob-triage-assessment{,_EN}.md（OB 清账评估先例报告）；
5. docs/CODING_CONVENTIONS.md（.md = BOM + LF）。

六 实现要点（① 评估表须覆盖，缺一退回）
- 23 OB 逐行：每项引用现状列原文 + 处置建议（维持 / 翻已处置 / 翻待议 / 建议立片四选一）+ 理由与判据（处置仅限状态词翻转与注记追加，不改任何规则条文）；
- spawnGit：判定是否立 OB 行（诊断类）；结论给出处与依据；
- OB-14 复评状态：查 §12.4 处置列与历史报告是否有「复评已执行」结论——有 ⇒ 引用证据；无 ⇒ 按 §12.2 复评条款（判定主体 = ⑦、锚点 = 对 DR-FIX 提交实跑 G6/G7、可归类 2 条）产出执行方案，交停点 1 裁定（执行复评 / 继续挂账）；
- 停点 1 触发即停：报评估表三项候选取用户裁定，不等额用完；
- ②③ 只做裁定授权的处置（状态词翻转 / 注记 / 登记），不做裁定之外的动作；SELFTEST 806/806 必须不变。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. docs/DELIVERY_DIRECTIVE{,_EN}.md：§12.4 各 OB 处置列按裁定翻转 / 注记追加（预计升 MINOR v1.84：头部 + §0.3 新行；若 ① 判定仅台账类注记不升版，以停点 1 裁定为准）；
2. docs/t027/REMAINING_SLICES{,_EN}.md：P99 段新增（⬜→🔄→✅）+ 完成记录；
3. docs/validation/ob-triage-assessment{,_EN}.md（报告对，新增，双语严格镜像 + artifacts 围栏）；
4. 证据包 docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/（00-briefing、input-list、freedom-list、01-arch 评估表、审查原文、MANIFEST / SHA256SUMS）。
不动：
5. CHECKLIST_v82{,_EN}（v83 再吸收）；tools/gates/**；internal/**；ci.yml；CONTRACTS / schema / fixtures / workflows；G5-b 闭集与模型白名单；ADR_REGISTER（① 判定）；s1-exit / p57 门表；DEV_PLAN；DOCUMENTATION_PLAN（v83 时代换）。

八 边界
- 评估类：不改任何准则条文与判据实现；只做 §12.4 处置列状态词翻转与注记追加；需准则修订的 OB 仅列「建议立片」；不预设临时授权；不做 gitee；「已处置」翻转必须有依据（历史报告 / 条款落地证据），不得仅凭过期状态判定。

九 回执要求
- 首行 P99: STARTED；四要素（裁决人=用户、日期=2026-11-28、理由=S2 前清账（23 OB 存量 + spawnGit + DR-FIX 复评挂账）、依据=本起跑消息 + v82 快照 §五 + §12.2/§12.4）；
- 锚点 + 模型/档位（主控 V4 Pro Max（延续 P98 裁定、不得作先例）/ ①⑤ V4 Pro Max / ②③ 文档退化 / ⑥ 跳过经 ⑦ 确认 / ⑦ V4 Pro S 档 1+1 / GLM-5.3-Flash ≥2）逐项复述；
- 停点 1 触发即停：报评估表候选取用户裁定，不得自行决定；
- 任一环报 Medium+ ⇒ 原位重跑至清零（§5.3），禁跳序；
- 提交纪律（P98 纠正口径）：片内任何 commit/push 必须逐次同轮授权；
- 单次输出 ≤ 10,000 字符（§13.1.16）；提交信息英文；完成后停于 ⑩，等同轮授权；仅 origin。
