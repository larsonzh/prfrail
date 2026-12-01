# P106 起跑消息（逐字原文，§13.1.10）

切片：P106 S2-ENFORCEMENT-PREVALIDATION S2 enforcement 前置验证片
（M 档 · 评估类 docs-only · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）
=====================================================================

【〇·零】记忆唤醒（开场必读）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档——用户
2026-12-01 裁定回归默认；不取 Max；连续漂移 ≥2 次 ⇒ 停下报终态，
不静默换档；方案书等长输出按 §13.1.16 分批，单次 ≤10,000 字符）。
本片 = P106，M 档评估类 docs-only 片，片名 =
`S2-ENFORCEMENT-PREVALIDATION`。**停点 1 为真实停点**：① 产出五项
候选后停下报用户裁定（推荐方向仅供参照，主控不得自行决定）；裁定后
②→⑩ 无人值守执行；任一环命中停止条件 ⇒ 停下报终态；**任何
commit/push 一律不执行**（⑩ 停下、暂存、报提交授权请求）。目标 =
① 按 P104 报告 §4 六项前置清单逐项复核 S1 侧可执行部分并补齐缺口；
② 产出 OB-59 契约侧方案（真实 CLI 路径的报告三态形态、写入义务
归属、可证伪断言设计——**只设计不实施**，真实装配留 S2；D-1 裁定
已把 OB-59 转入本片输入，见 §12.4 OB-59 行 D-1 注记）。步骤 0
登记 OB-155（试点顺延第 32 次独立登记位，既定模式）。档位启动前
设定、不得中途升档（§8.3）。**预算口径（硬）**：模型环境无法读取
credits ⇒ 控制面 = 档位 × 轮次硬上限、不得加轮；credits 由
operator 侧计量。

关键锚点（步骤 0 实测核对，以仓库实况为准）：
- HEAD / origin = `19403cf`；porcelain = 0；准则 = v1.90（本片
  预计升 v1.91）；SELFTEST = 820/820（不变）；三作用域 TOTAL_FAIL=0
- 滚动窗口 v87 / v88 / v89 = 216 / 217 / 219（按磁盘 LF 计数，照
  v89 §一）
- 机械读数 ADR 48 / OB 154 / DR 20 / 顺延独立登记位 31（OB-154；
  本片步骤 0 登记第 32 次后 OB=155、顺延=32）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识与停点 1
- 编号 P106；标识 S2-ENFORCEMENT-PREVALIDATION；分级 [SLICE]；
  类型 = 评估类 docs-only（P104 WP3 六项前置清单的复核落地 +
  OB-59 契约侧方案设计）；规模 = M；
- 步骤链：0（含 OB-155 顺延登记）→ ① 方案书 → **停点 1（停下报
  用户裁定，主控不得自行决定）** → ② 复核与方案落稿（按裁定）→
  ③ 机械核对 → ④ 门禁 → ⑤ 预审 → ⑥ 独立扫描 → ⑦ 终审 →
  ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩（暂存 + 报授权请求，不
  commit/push）；
- 主控 = DeepSeek V4.1 Flash (deepseek) **High**；① 架构 =
  `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（UI 档 Max）；② =
  `prfrail-implementer` + Flash（报告与方案落稿）；③ =
  `prfrail-tester` + Flash（锚点实测 / 机械核对）；⑤ =
  `deep-reasoner` + V4 Pro（UI 档 Max）1+1；⑥ =
  `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤2（纯文档
  复核无脚本改动；若 §7.2 三条件成立可经 ⑦ 确认跳过并声明）；⑦ =
  `independent-reviewer` + `GPT-5.3-Codex (copilot)` **M 档 1 终审
  + 2 复审（1+2，§7.5）**（不触判据本体 ⇒ 深度档不适用、Sol 不
  出场）；⑧a/⑧b = `prfrail-documenter` + Flash；**GLM 可选、不设
  硬下限**（本片无批量机械任务；③ 若出现批量核对需求可按需 1–2 次
  并如实报）；盲审不抽；探针 0；
- **停点 1 五项候选的推荐方向（仅供用户裁定参照，不得作先例，
  主控不得自行决定）**：
  a. 片名 / 规模 / 类型 = `S2-ENFORCEMENT-PREVALIDATION` / M /
     评估类 docs-only（采纳否）；
  b. 复核与方案 = 六项前置清单（P104 §4）逐项结论（pass / blocked /
     note + 证据锚点；S1 侧可执行部分须补齐，S2 域部分如实标
     blocked）；OB-59 契约侧方案三方向对比 + 推荐（A 探针侧注入
     报告——实施点属 S1 可达域，但本片只出方案、不实施，实施须
     另立实现片并重新过 §1.6 分级 / B 消费侧口径调整（触契约语义，
     仅评估留 S2）/ C 维持 fail-closed 至 S2）；方案只进报告、不改
     任何契约条文；
  c. 升版 = MINOR v1.91（头部 + §0.3 新行 + §12.4 OB-155 行 +
     本片方案触发的 §12.4 OB-59 注记句；零规则语义变更、零判据
     改动）；
  d. OB-155 顺延登记（步骤 0，现象 = 试点继续顺延第 32 次，机械
     核对 = 独立登记位最大第 31 次（OB-154），四要素 + 不得作先例）；
  e. 模型与轮次（如上 ⑦ Codex 常规 1+2 / ⑥ ≤2 可跳过 / ⑤ 1+1 /
     GLM 可选 / 探针 0；全档不得加轮，用尽仍有关键缺口 ⇒ 按停止
     条件 ⑤ 停）；
- **停止条件（任一命中 ⇒ 停下报终态，不进入下一环）**：① 方案书
  出现 Medium+ 设计风险或与准则冲突；② ⑤⑥⑦ 报 Medium+ 且原位
  重跑后仍未清零（§5.3）；③ R 达 2（§9.2）；④ 临时件 D 达 3（§5.1
  累计上界）；⑤ ⑦ 额度用尽（§7.8.3）；⑥ 主控连续漂移 ≥2 次。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P106 段尚未登记 ⇒
步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P106 — `S2-ENFORCEMENT-PREVALIDATION`（S2 enforcement 前置验证 · 评估类）
| 字段 | 内容 |
|---|---|
| 标识 | `S2-ENFORCEMENT-PREVALIDATION`（台账编号 = P106；来源 = v89 快照 §六「下一裁定项 D-3」+ 用户 2026-12-01 点名） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | ① P104 §4 六项前置清单逐项复核（S1 侧可执行部分补齐、S2 域标 blocked + 证据锚点）；② OB-59 契约侧方案（三方向对比 + 推荐；只设计不实施）；步骤 0 登记 OB-155（顺延第 32 次） |
| 依赖 | D-1 裁定已落盘（`19403cf`）；`strategic-readiness{,_EN}` §3/§4；`agentrunner-pid-reader{,_EN}`；`contracts-quota-align{,_EN}`；ADR-044/045/047；无其它前置 |
| 规模 | M |
| 步骤 | 0 → ① → **停点 1（用户裁定）** → ② 落稿 → ③ 核对 → ④ → ⑤ → ⑥（可跳过）→ ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存，不提交） |
| 现状缺口 | 六项前置清单尚未逐项出结论与证据锚点；OB-59 契约侧方案未产出；顺延独立登记位待补第 32 次 |
| 交付物 | ① 方案书（六项前置复核口径 + OB-59 方案三方向）；② 报告对 `docs/validation/s2-enforcement-prevalidation{,_EN}.md`；③ 准则 v1.91（仅台账行）；④ 台账 P106 段与完成记录；⑤ 证据包 `docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/` |
| 验收证据 | ① 六项前置逐项结论 + 证据锚点；② OB-59 三方向对比 + 推荐留痕；③ 三作用域 TOTAL_FAIL=0 + CI 双腿 success；④ 双语六形状全等 + numstat 对称；⑤ SELFTEST 820/820 不变；⑥ diff 只含声明的 docs 文件 |
| 边界 | docs-only：不改规则条文、不改判据本体、不改 CONTRACTS / schemas / fixtures、不动门表（s1-exit S-G1…S-G8 零改动）、不动 `tools/gates/**` / `internal/**` / `ci.yml` / workflows / DEV_PLAN / ADR_REGISTER / G4b 白名单；真实 CLI 装配不做（ADR-045 域）；不新增 ADR；不做 gitee；不 commit/push |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P106-S2-ENFORCEMENT-PREVALIDATION/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `GPT-5.3-Codex (copilot)` M 档 1+2（不触判据本体 ⇒ 常规档）；⑥ = `MAI Code 2 Flash (copilot)` ≤2（§7.2 三条件成立可经 ⑦ 确认跳过并声明）；⑤ = V4 Pro 1+1（UI 档 Max）；GLM 可选不设下限；盲审不抽；主控 = Flash High；**预算控制 = 档位 × 轮次硬上限、不得加轮；credits 由 operator 侧计量** |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v89 快照闭环 |

一 背景与目标
- 背景：P104 WP3 定次序「试点 → enforcement 前置验证 → S2 前重评」；
  D-1 已裁定 OB-59 不立试点（N-4 阻断域）、转本片输入（v89 已落盘
  `19403cf`）；队列清空暂停；下一裁定项 = D-3 已由本片承接。
- 目标：见权威输入「目标」字段。停点 1 五项候选与停止条件见 〇。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写
§2.2 限定名，以 operator UI 当前显示为准）
- 见 〇 的模型清单；②③ 载体按 §2.2 三元组；⑤ 调用隔离 R2.6；审查
  输入包消毒（§7.3）；计量以轮次与档位为单一可执行真值源（credits
  数值不在回执要求内）。

三 环境声明
- Ubuntu VM 不开、代理不开、不做 gitee、**不 commit/push**；⑨ =
  三作用域 `--all --skip-base` 全绿 + SELFTEST 820/820（不变）+
  双语六形状。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v89{,_EN}.md §一）：HEAD
  实况 `19403cf`；准则 v1.90；SELFTEST 820/820；三作用域 0；窗口
  216/217/219（磁盘 LF）；机械读数 ADR 48 / OB 154 / DR 20 / 顺延
  独立登记位 31；tmp 断言两件。≥2 项不符 ⇒ 先报终态读数再继续；
- 台账 P106 段「⬜ 未立项」→「执行中」（双语）；OB-155 顺延登记
  （§12.4 双语，按推荐方向 d）；R/D = 0 基线；临时件落点；input-list
  + freedom-list；00-briefing 落盘（§13.1.10）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2
  逐字机械读取并附脚本 stdout 原文（若本会话 debug 日志不含
  transcript 须显式标注「未机械校验」并作为已知事实登记，不得引用
  任何未留痕先例）；**提交纪律（P98 纠正口径，硬）**：本片任何
  commit/push 一律不执行，⑩ 停下报授权请求。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v89.md 及 _EN（§一 锚点 / §四 队列 / §五 /
   §六 D-3 已裁定指向）；
2. docs/validation/strategic-readiness{,_EN}.md（P104 报告：§3 的
   8 维与 N-1…N-4、§4 的 WP3 六项前置清单与 D-1…D-6）；
3. docs/validation/agentrunner-pid-reader{,_EN}.md（A6 三态契约现状）；
4. docs/validation/contracts-quota-align{,_EN}.md（P46：agent-stub
   恒定写落地 + 路径 D 零改动事实）；
5. docs/DELIVERY_DIRECTIVE.md §6.3 的 G1-a 行 / §11.1 / §12.1 /
   §12.4 的 OB-59 行（已带 D-1 注记）/ §13.1.10 / §13.2.2；
6. docs/ADR_REGISTER{,_EN}.md（ADR-044 / ADR-045 / ADR-047）；
7. docs/CODING_CONVENTIONS.md（.md = BOM + LF；.json = 无 BOM + LF）。

六 复核与方案要点（缺一退回）
- 六项前置清单逐项结论必须带证据锚点（file:line / run 号 / ADR 号），
  禁止无锚点断言；S2 域项标 blocked + 解锁条件（H-1/H-2 口径）；
- OB-59 方案三方向对比：A 探针侧注入报告（写入方 = prfrail 探针；
  实施点属 S1 可达域，本片只出方案，实施须另立实现片并重新过
  §1.6 分级）/ B 消费侧口径调整（触 A6 三态语义，仅评估、留 S2）/
  C 维持 fail-closed 至 S2；每方向给出改动面（file:line）、可证伪
  断言设计与风险；推荐方向 + 理由；**只设计不实施**；
- 重扫/机械核对：本片不产生表格改动，核对 = 双语六形状 + numstat
  对称 + 边界零触（git diff 只含声明的 docs 文件）；
- G4b 新字预检（新增报告对可能引入未登记汉字 ⇒ 预检 + 规避或按
  2026-10-25 裁定登记 cjk-newwords）；
- 停点 1 裁定落地核对：收到用户裁定后逐条核对 a–e，严格按裁定执行
  ②③；裁定超出本片边界 ⇒ 停下报终态；
- 停止条件六条全程生效（见 〇）；
- ⑩：门禁全绿 + 精确暂存 + 报告终态四连 + 提交授权请求（含建议
  提交信息），**不 commit/push**。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. docs/DELIVERY_DIRECTIVE{,_EN}.md：v1.91（头部 + §0.3 新行 +
   §12.4 OB-155 行；仅台账行，零规则语义/判据改动）；
2. docs/t027/REMAINING_SLICES{,_EN}.md：P106 段新增（⬜→🔄→✅）+
   完成记录；
3. docs/validation/s2-enforcement-prevalidation{,_EN}.md（报告对，
   新增，双语严格镜像 + artifacts 围栏 + sixstage 围栏（⑥ 最终消息
   逐字转录））；
4. §12.4 的 OB-59 行处置列补 P106 方案引用句（按停点 1 b 裁定方向，
   双语）；
5. 证据包 docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/
   （00-briefing、input-list、freedom-list、01-arch 方案书、02-stop1、
   审查原文、MANIFEST / SHA256SUMS）。
不动：
6. CHECKLIST_v89{,_EN}（当前快照；换代留 v90 快照片）；CHECKLIST_v88
   及更早（冻结，§11.1）；DOCUMENTATION_PLAN{,_EN}（指针留 v90 改）；
7. docs/CONTRACTS{,_EN}.md、schemas/、契约 fixtures（方案只建议）；
8. docs/validation/s1-exit{,_EN}.md 门表（S-G1…S-G8 零改动）；
9. docs/DEV_PLAN{,_EN}.md、docs/ADR_REGISTER{,_EN}.md（不新增 ADR）；
10. tools/gates/**、internal/**、.github/workflows/**、ci.yml；
    G4b 白名单、g6-whitelist.txt；evidence/** 既有证据包；tmp/**。

八 边界
- 只做本片声明范围与停点 1 裁定方向内的复核与方案；docs-only、
  不改规则语义、不改判据、不改契约条文与代码；不做真实 CLI 装配
  （ADR-045 域）；不 commit/push；不预设临时授权；不做 gitee；
  档位 × 轮次按 〇 清单硬上限、不得加轮。

九 回执要求
- 首行 P106: STARTED；四要素（裁决人=用户、日期=2026-12-01、理由=
  履行 D-3：六项前置复核 + OB-59 契约侧方案，为 S2 前重评铺路、
  依据=本起跑消息 + v89 快照 §六）；
- **停点 1 回执**：① 完成后停下报五项候选（a/b/c/d/e 逐项，附推荐
  方向与风险标注；b 项须给出六项前置逐项结论摘要与 OB-59 三方向
  对比），**不得自行决定**；单次输出 ≤ 10,000 字符；
- 裁定后每环完成出简短进度回执（② DONE → ③ DONE → … → ⑩ STOP）；
  停止条件命中时回执说明命中条款与终态读数；
- ⑩ 回执含：终态四连 + 派单表机械读取口径（§13.2.2，附 stdout
  原文或未机械校验标注）+ 偏离登记（R/D）+ 逐环轮次与档位明细 +
  暂存清单 + 提交授权请求（建议提交信息英文）；
- **任何 commit/push 一律不执行**；仅 origin 口径在授权后适用。
