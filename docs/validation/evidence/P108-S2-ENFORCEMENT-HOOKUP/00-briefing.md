切片：P108 S2-ENFORCEMENT-HOOKUP S2 enforcement 接入片（范围 a · 装配准备 +
S-G8 验证准备 · 真实端到端留后续子片）
（M 档 · 评估/准备类 docs-only · 停点 1 真实停点 + 裁定后无人值守 ·
停于 ⑩ 不提交）
=====================================================================

【〇·零】记忆唤醒（开场必读）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档；不取
Max；连续漂移 ≥2 次 ⇒ 停下报终态；方案书等长输出按 §13.1.16 分批，
单次 ≤10,000 字符）。本片 = P108，M 档评估/准备类 docs-only 片，片名
= `S2-ENFORCEMENT-HOOKUP`，范围 = **a（装配准备 + S-G8 验证准备）**
——真实候选端到端装配与 S-G8 验证本体**留后续子片**，本片只出准备
方案、清单与路线图细化，不改生产代码、不动契约与门表。**停点 1 为
真实停点**：① 产出五项候选后停下报用户裁定（推荐方向仅供参照，主控
不得自行决定）；裁定后 ②→⑩ 无人值守执行；任一环命中停止条件
⇒ 停下报终态；**任何 commit/push 一律不执行**（⑩ 停下、暂存、报
提交授权请求）。步骤 0 登记 **OB-156**（试点继续顺延第 33 次独立
登记位——本片为 S2 启动准备片、非行为变更实现片，不满足 §12.1
试点选择标准）。档位启动前设定、不得中途升档（§8.3）。**预算口径
（硬）**：模型环境无法读取 credits ⇒ 控制面 = 档位 × 轮次硬上限、
不得加轮；credits 由 operator 计量。

关键锚点（步骤 0 实测核对，以仓库实况为准）：
- HEAD / origin = `06dc62d`；porcelain = 0；准则 = v1.92（本片预计
  升 v1.93）；SELFTEST = 820/820（不变）；三作用域 TOTAL_FAIL=0
- 滚动窗口 v89 / v90 / v91 = 219 / 230 / 229（磁盘 LF，照 v91 §一）
- 机械读数 ADR 48 / OB 155 / DR 20 / 试点顺延独立登记位 32（OB-155；
  本片步骤 0 登记第 33 次后 OB=156、顺延=33）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识与停点 1
- 编号 P108；标识 S2-ENFORCEMENT-HOOKUP；分级 [SLICE]；类型 =
  评估/准备类 docs-only（S2 启动后的装配准备与验证准备）；规模 = M；
- 步骤链：0（含 OB-156 顺延登记）→ ① 方案书 → **停点 1（停下报
  用户裁定，主控不得自行决定）** → ② 准备方案与清单落稿（按裁定）
  → ③ 机械核对 → ④ 门禁 → ⑤ 预审 → ⑥ 独立扫描 → ⑦ 终审 →
  ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩（暂存 + 报授权请求，不
  commit/push）；
- 主控 = DeepSeek V4.1 Flash (deepseek) **High**；① 架构 =
  `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（UI 档 Max）；② =
  `prfrail-implementer` + Flash（方案与清单落稿）；③ =
  `prfrail-tester` + Flash（锚点实测 / 机械核对）；⑤ =
  `deep-reasoner` + V4 Pro（UI 档 Max）1+1；⑥ =
  `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤2（纯文档
  准备无脚本改动；§7.2 三条件成立可经 ⑦ 确认跳过并声明）；⑦ =
  `independent-reviewer` + `GPT-5.3-Codex (copilot)` **M 档 1 终审
  + 2 复审（1+2，§7.5）**（不触判据本体 ⇒ 常规档、Sol 不出场）；
  ⑧a/⑧b = `prfrail-documenter` + Flash；GLM 可选、不设硬下限；盲审
  不抽；探针 0；
- **停点 1 五项候选的推荐方向（仅供用户裁定参照，不得作先例，
  主控不得自行决定）**：
  a. 片名 / 规模 / 类型 = `S2-ENFORCEMENT-HOOKUP` / M / 评估/准备类
     docs-only（范围 a）（采纳否）；
  b. 准备范围与口径 = 三件产出：① 真实候选装配准备（AI 候选准入
     路径梳理（copilot CLI 探针 → 真实候选装配点；BYOK/宿主认证
     形态、FrozenSpawn、enforcement 约束映射）；P107 A 报告的装配
     位置确认（真实路径三态已由 prfrail 侧写入方就绪））；② S-G8
     验证准备清单（受监督路径端到端验证 harness 设计——只设计不
     执行；验证环境清单（Ubuntu VM 10.0.0.199 / 真实候选 / 计量
     通道）；逐项验收口径）；③ S2 路线图细化（P108 之后的子片拆分
     = 装配片 → 验证片 → S2 前重评片，与次序）；**是否立 ADR-049
     （S2 启动裁定：R-3 由 (A) 转评估、范围 a、真实端到端留后续）**
     ——推荐立，理由 = 启动 S2 是 ADR-045 域的重大裁定，须决策记录
     留痕（同 ADR-042…048 先例）；
  c. 升版 = MINOR v1.93（头部 + §0.3 新行 + §12.4 OB-156 行 + 按
     b 裁定的 ADR-049 指针句（若立）；零规则语义变更、零判据改动）；
  d. OB-156 顺延登记（步骤 0，现象 = 试点继续顺延第 33 次，机械
     核对 = 独立登记位最大第 32 次（OB-155），四要素 + 不得作先例）；
  e. 模型与轮次（如上 ⑦ Codex 常规 1+2 / ⑥ ≤2 可跳过 / ⑤ 1+1 /
     GLM 可选 / 探针 0；全档不得加轮，用尽仍有关键缺口 ⇒ 按停止
     条件 ⑤ 停）；
- **停止条件（任一命中 ⇒ 停下报终态，不进入下一环）**：① 方案书
  出现 Medium+ 设计风险或与准则冲突；② ⑤⑥⑦ 报 Medium+ 且原位
  重跑后仍未清零（§5.3）；③ R 达 2（§9.2）；④ 临时件 D 达 3（§5.1
  累计上界）；⑤ ⑦ 额度用尽（§7.8.3）；⑥ 主控连续漂移 ≥2 次。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P108 段尚未登记 ⇒
步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P108 — `S2-ENFORCEMENT-HOOKUP`（S2 enforcement 接入 · 装配与验证准备）
| 字段 | 内容 |
|---|---|
| 标识 | `S2-ENFORCEMENT-HOOKUP`（台账编号 = P108；来源 = v91 快照 §六「下一裁定项 S2 enforcement 排期」+ v91 附段 A「试点顺延第 33 次登记义务」+ 用户 2026-12-02 裁定「同意启动 S2（范围 a）」） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | 范围 a：① 真实候选装配准备（准入路径 / 约束映射 / P107 报告装配位置确认）；② S-G8 验证准备清单（harness 设计 + 环境清单 + 验收口径，只设计不执行）；③ S2 路线图细化（装配片 → 验证片 → S2 前重评片次序）；真实端到端装配与验证本体留后续子片；步骤 0 登记 OB-156（顺延第 33 次，履行附段 A 义务） |
| 依赖 | v91 快照闭环；P106 前置验证（六项结论）；P107 A 实施（真实路径三态写入方就绪）；ADR-044（Sandbox 接口已提前 S1）/ ADR-045（R-3 域）/ ADR-047（COMPENSATED）；用户 S2 启动裁定；无其它前置 |
| 规模 | M |
| 步骤 | 0 → ① → **停点 1（用户裁定）** → ② 落稿 → ③ 核对 → ④ → ⑤ → ⑥（可跳过）→ ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存，不提交） |
| 现状缺口 | S2 装配准备方案与 S-G8 验证准备清单未产出；S2 路线图未细化到子片级；顺延独立登记位待补第 33 次 |
| 交付物 | ① 方案书（三件产出口径 + ADR-049 立项建议）；② 报告对 `docs/validation/s2-enforcement-hookup{,_EN}.md`；③ 准则 v1.93；④ ADR-049（若停点 1 b 裁定立，ADR_REGISTER 双语）；⑤ 台账 P108 段与完成记录；⑥ 证据包 `docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/` |
| 验收证据 | ① 三件产出逐项结论 + 证据锚点（ADR/报告 file:line）；② S-G8 验证准备清单可执行性自检（每项有环境/命令/验收口径）；③ 三作用域 TOTAL_FAIL=0 + CI 双腿 success；④ 双语六形状全等 + numstat 对称；⑤ SELFTEST 820/820 不变；⑥ diff 只含声明的 docs 文件 |
| 边界 | docs-only：不改生产代码、不改判据本体、不改 CONTRACTS / schemas / fixtures、不动 s1-exit 门表、不动 `tools/gates/**` / `internal/**` / `ci.yml` / workflows / DEV_PLAN（除非停点 1 裁定）；真实端到端装配与 S-G8 验证不执行（留后续子片）；不新增 ADR（除非停点 1 b 裁定 ADR-049）；不做 gitee；不 commit/push |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P108-S2-ENFORCEMENT-HOOKUP/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `GPT-5.3-Codex (copilot)` M 档 1+2（不触判据本体 ⇒ 常规档）；⑥ = `MAI Code 2 Flash (copilot)` ≤2（§7.2 三条件成立可经 ⑦ 确认跳过并声明）；⑤ = V4 Pro 1+1（UI 档 Max）；GLM 可选不设下限；盲审不抽；主控 = Flash High；**预算控制 = 档位 × 轮次硬上限、不得加轮；credits 由 operator 侧计量** |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v91 快照闭环 |

一 背景与目标
- 背景：P106 已完成 S2 enforcement 前置验证（六项前置结论）；P107
  已把真实 CLI 路径的报告三态写入方就绪（A 实施）；用户 2026-12-02
  裁定启动 S2（范围 a）；P104 冻结点前提（回退触发）已因 P107 裁定
  不成立 ⇒ S2 可推进。
- 目标：见权威输入「目标」字段。停点 1 五项候选与停止条件见 〇。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写
§2.2 限定名，以 operator UI 当前显示为准）
- 见 〇 的模型清单；②③ 载体按 §2.2 三元组；⑤ 调用隔离 R2.6；审查
  输入包消毒（§7.3）；计量以轮次与档位为单一可执行真值源（credits
  数值不在回执要求内）。

三 环境声明
- Ubuntu VM **已开启、按需使用**（地址 10.0.0.199、用户 larson、
  密钥 c:\Users\妙妙呜\.ssh\id_rsa；代码同步与目录纪律按
  b3a-vm-environment 既定惯例）；用途 = ①③ 的 Linux 侧路径核对
  （探针路径 / 真实 CLI 形态 / 验证环境清单实测）；VM 读数不替代
  CI 双腿硬证据；验证后清理临时件；
- 代理不开；不做 gitee；**不 commit/push**；⑨ = 三作用域
  `--all --skip-base` 全绿 + SELFTEST 820/820（不变）+ 双语六形状。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v91{,_EN}.md §一）：HEAD
  实况 `06dc62d`；准则 v1.92；SELFTEST 820/820；三作用域 0；窗口
  219/230/229（磁盘 LF）；机械读数 ADR 48 / OB 155 / DR 20 / 顺延
  独立登记位 32；tmp 断言两件。≥2 项不符 ⇒ 先报终态读数再继续；
- 台账 P108 段「⬜ 未立项」→「执行中」（双语）；OB-156 顺延登记
  （§12.4 双语，按推荐方向 d）；R/D = 0 基线；临时件落点；input-list
  + freedom-list；00-briefing 落盘（§13.1.10）；
- 每次 runSubagent 传 agentName + 限定名 model；**硬约束（P107 教训，
  本片起即生效）**：①②③ 必须派单指定载体，主控承接计 R 且 **R 达
  2 必须立即停下报终态**（不得继续任何后续环）；⑩ 派单表按 §13.2.2
  逐字机械读取并附脚本 stdout 原文（若本会话 debug 日志不含
  transcript 须显式标注「未机械校验」并作为已知事实登记，不得引用
  任何未留痕先例）；**提交纪律（P98 纠正口径，硬）**：本片任何
  commit/push 一律不执行，⑩ 停下报授权请求。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v91.md 及 _EN（§一 锚点 / §四 / §六 / 附段 A）；
2. docs/validation/s2-enforcement-prevalidation{,_EN}.md（P106 报告
   对：六项前置结论 + OB-59 方案）；
3. docs/validation/ob59-a-report-injection{,_EN}.md（P107 报告对：
   A 实施与真实路径三态现状）；
4. docs/ADR_REGISTER{,_EN}.md（ADR-044 / ADR-045 / ADR-047；ADR
   编号 max 48 ⇒ ADR-049 候选）；
5. docs/CONTRACTS.md 的 A6 段（:263）与 DELIVERY_DIRECTIVE §6.3 /
   §11.1 / §12.1 / §12.2 / §13.1.10 / §13.2.2；
6. internal/adapters/ai_probe_copilot.go（真实候选探针路径现状）；
7. docs/CODING_CONVENTIONS.md（.md = BOM + LF；.json = 无 BOM + LF）。

六 准备要点（缺一退回）
- 三件产出（装配准备 / S-G8 验证准备清单 / 路线图细化）逐项结论
  必须带证据锚点（ADR 号 / 报告 file:line / 代码 file:line），禁止
  无锚点断言；
- S-G8 验证准备清单只设计不执行：每项含环境（VM 10.0.0.199 / 真实
  候选 / 计量通道）、命令形态、验收口径、预期读数；真实端到端
  执行留后续子片，清单中显式标注「执行片 = 后续子片」；
- 路线图细化：装配片 → 验证片 → S2 前重评片的次序、依赖与规模
  预估；每片标注是否可作试点候选（§12.1 标准）——若有满足标准的
  子片，在停点 1 b 附提示供用户考虑；
- ADR-049 立项建议（若立）：按 ADR 模板草拟（决策记录、非临时
  授权例外），停点 1 b 裁定后双语落 ADR_REGISTER；
- G4b 新字预检（新报告对）；停点 1 裁定落地核对；停止条件六条
  全程生效；⑩：门禁全绿 + 精确暂存 + 报告终态四连 + 提交授权
  请求（含建议提交信息），**不 commit/push**。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. docs/DELIVERY_DIRECTIVE{,_EN}.md：v1.93（头部 + §0.3 新行 +
   §12.4 OB-156 行 + ADR-049 指针句（若 b 裁定立））；
2. docs/t027/REMAINING_SLICES{,_EN}.md：P108 段新增（⬜→🔄→✅）+
   完成记录；
3. docs/validation/s2-enforcement-hookup{,_EN}.md（报告对，新增，
   双语严格镜像 + artifacts 围栏 + sixstage 围栏）；
4. docs/ADR_REGISTER{,_EN}.md：ADR-049（若 b 裁定立，双语）；
5. 证据包 docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/
   （00-briefing、input-list、freedom-list、01-arch 方案书、02-stop1、
   审查原文、MANIFEST / SHA256SUMS）。
不动：
6. docs/t027/CHECKLIST_v91{,_EN}（当前快照；换代留 v92 快照片）；
   CHECKLIST_v90 及更早（冻结）；DOCUMENTATION_PLAN{,_EN}（指针留
   v92 改）；
7. docs/CONTRACTS{,_EN}.md、schemas/、契约 fixtures；s1-exit 门表
   （S-G1…S-G8 零改动）；
8. tools/gates/**、internal/**、.github/workflows/**、ci.yml、
   DEV_PLAN{,_EN}（除非停点 1 裁定）；G4b 白名单、g6-whitelist.txt；
   evidence/** 既有证据包；tmp/**。

八 边界
- 只做本片声明范围（a）与停点 1 裁定方向内的准备与路线图；docs-only、
  不改规则语义、不改判据、不改生产代码与契约；真实端到端不执行；
  不 commit/push；不预设临时授权；不做 gitee；档位 × 轮次按 〇 清单
  硬上限、不得加轮。

九 回执要求
- 首行 P108: STARTED；四要素（裁决人=用户、日期=2026-12-02、理由=
  启动 S2（范围 a）：装配准备 + S-G8 验证准备 + 路线图细化，为 S2
  前重评铺路、依据=本起跑消息 + v91 快照 §六）；
- **停点 1 回执**：① 完成后停下报五项候选（a/b/c/d/e 逐项，附推荐
  方向与风险标注；b 项须给出三件产出口径摘要 + ADR-049 立项建议 +
  路线图中可作试点的子片提示），**不得自行决定**；单次输出 ≤
  10,000 字符；
- 裁定后每环完成出简短进度回执（② DONE → ③ DONE → … → ⑩ STOP）；
  停止条件命中时回执说明命中条款与终态读数；
- ⑩ 回执含：终态四连 + 派单表机械读取口径（§13.2.2，附 stdout
  原文或未机械校验标注）+ 偏离登记（R/D）+ 逐环轮次与档位明细 +
  暂存清单 + 提交授权请求（建议提交信息英文）；
- **任何 commit/push 一律不执行**；仅 origin 口径在授权后适用。
