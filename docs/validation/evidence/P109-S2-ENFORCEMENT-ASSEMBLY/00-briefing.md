切片：P109 S2-ENFORCEMENT-ASSEMBLY 真实候选装配片（行为变更实现 ·
[PILOT] 试点候选 · M 档 · 停点 1 真实停点 + 裁定后无人值守 · 停于
⑩ 不提交）
=====================================================================

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档）。本片 =
P109，M 档行为变更实现片，片名 = S2-ENFORCEMENT-ASSEMBLY，分级
[PILOT]（试点候选）。目标 = 在 runtime_agent.go:1488 的 launch 请求
构建接缝注入真实候选 argv，按真实候选 capability 重立 enforcement
矩阵，KL-1 / KL-4 重评，运行侧 FrozenSpawn 对账实测。**契约覆盖
核查前置**（P106 §4.4）：① 方案书须先判是否须动 CONTRACTS / schemas
/ 契约 fixtures——若须动 ⇒ 协议先行（§1.4）⇒ 按停止条件 ① 停下报
终态，不自行改契约。真实端到端与 S-G8 验证本体**留验证片**。**停点
1 为真实停点**：① 产出五项候选后停下报用户裁定（主控不得自行决定）；
裁定后 ②→⑩ 无人值守；任一环命中停止条件 ⇒ 停下报终态；**任何
commit/push 一律不执行**（⑩ 停下、暂存、报提交授权请求）。试点
纪律（P107 教训，硬）：**①②③ 必须派单指定载体，主控承接计 R 且
R 达 2 必须立即停下报终态**；试点测量有效性依赖全程按准则执行，
任何流程偏离都会污染测量（P107 裁定先例）。档位启动前设定、不得
中途升档（§8.3）。预算口径（硬）：控制面 = 档位 × 轮次硬上限、不得
加轮；credits 由 operator 计量。

关键锚点（步骤 0 实测核对，以仓库实况为准）：
- HEAD / origin = 33d9905；porcelain = 0；准则 = v1.93（本片预计不改）
- SELFTEST = 820/820（不变）；三作用域 TOTAL_FAIL=0
- 滚动窗口 v90 / v91 / v92 = 230 / 229 / 226（磁盘 LF）
- 机械读数 ADR 50 / OB 156 / DR 20 / 试点顺延独立登记位 33（OB-156；
  本片 [PILOT] 起跑不登记顺延（P107 先例））
- tmp 断言顶层两件：.gitkeep / gates-cache

〇 切片标识与停点 1
- 编号 P109；标识 S2-ENFORCEMENT-ASSEMBLY；分级 [PILOT]；类型 =
  行为变更实现（触 internal/console/runtime_agent.go、internal/adapters
  /agent_runner_enforcement.go 等生产装配路径）；规模 = M（候选 L）；
- 步骤链：0 → ① 方案书（含契约覆盖核查结论）→ **停点 1（停下报
  用户裁定）** → ② 实现 → ③ 核对 → ④ 门禁 → ⑤ 预审 → ⑥ 独立
  扫描 → ⑦ 终审 → ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩（暂存 + 报
  授权请求，不 commit/push）；
- 主控 = DeepSeek V4.1 Flash (deepseek) High；① 架构 = deep-reasoner
  + DeepSeek V4 Pro (deepseek)（UI Max）；② = prfrail-implementer +
  Flash；③ = prfrail-tester + Flash；⑤ = deep-reasoner + V4 Pro
  （UI Max）1+1；⑥ = independent-reviewer + MAI Code 2 Flash (copilot)
  ≤3（代码片必做）；⑦ = independent-reviewer + GPT-5.3-Codex
  (copilot) **常规档 M 档 1+2**（代码片 ⑦ 一律 Codex；不触判据本体
  ⇒ 不升深度档，P69 / P74 先例；若 ① 判定触及机器状态 / 协议语义
  高风险面 ⇒ 停点 1 提请用户裁定档位）；⑧a/⑧b = prfrail-documenter
  + Flash；GLM 可选不设下限；盲审不抽；**探针 0**（若 ① 论证装配
  必须真实探针读数 ⇒ 停点 1 提请裁定，不得自行起探针）；
- **停点 1 五项候选**（主控给推荐方向、不得自行决定）：
  a 范围与实现口径（argv 注入面 / enforcement 矩阵重立口径 / KL-1
    KL-4 处置 / FrozenSpawn 对账结论）；
  b 契约覆盖核查结论 = 是否须动 CONTRACTS / schemas / fixtures
    （须动 ⇒ 停止条件 ①，改契约按协议先行另列）；
  c 规模与 ⑦ 档位确认（M / Codex 常规 1+2，或提请升档）；
  d 探针额度（默认 0；装配若需真实 capability 读数 ⇒ 提请）；
  e 模型与轮次确认（如上，全档不得加轮）；
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计
  风险或与准则 / 契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后仍未
  清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续
  漂移 ≥2 次。

〇.5 权威输入（§1.2 全字段以本消息为唯一落地依据；台账 P109 段
尚未登记 ⇒ 步骤 0 按本消息先落台账「⬜ 未立项」再翻「执行中」）

一 背景与目标
- 背景：ADR-049（S2 启动）已立项；P108 三件产出就绪（装配准备方案
  = 01-arch/01-arch-design.md；S2 挂接点 = runtime_agent.go:1488）；
  P107 A 写入侧（三态恒定写）已就绪；ADR-047 COMPENSATED（安全评审
  已履行）。本片 = S2 路线图第 1 子片。
- 目标：① 真实候选 argv 注入（launch 请求构建接缝）；② enforcement
  矩阵按真实候选重立（ToolControl / NetworkControl 与真实 argv
  --deny-url / --available-tools / --deny-tool 对应）；③ KL-1（真实
  CLI 自写子 pid 义务）与 KL-4（O_EXCL 竞态）重评；④ 运行侧
  FrozenSpawn 对账实测；⑤ 契约覆盖核查。真实端到端留验证片。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串写 §2.2
限定名）——见 〇；②③ 载体按 §2.2 三元组；⑤ 调用隔离 R2.6；审查
输入包消毒（§7.3）；轮次与档位为单一可执行真值源。

三 环境声明
- Ubuntu VM 已开启、按需（10.0.0.199 / larson / id_rsa；按
  b3a-vm-environment 惯例）；用途 = Linux 侧路径与行为核对；
  代理不开；不做 gitee；**不 commit/push**；⑨ = 三作用域
  --all --skip-base 全绿 + SELFTEST 820/820（不变）+ 双语六形状 +
  numstat 对称。

四 步骤 0 必做（§13.1）
- 锚点核对（CHECKLIST_v92 §一）；台账 P109 段「⬜ 未立项」→「执行中」
  （双语）；R/D = 0 基线；临时件落点 tmp/P109-S2-ENFORCEMENT-ASSEMBLY/
  ；input-list + freedom-list；00-briefing 落盘；
- 每次 runSubagent 传 agentName + 限定名 model；**①②③ 必须派单**；
  ⑩ 派单表按 §13.2.2 机械读取并附 stdout 原文（无 transcript 须标注）；
  提交纪律：本片任何 commit/push 一律不执行，⑩ 停下报授权请求。

五 必读清单
1. docs/t027/CHECKLIST_v92{,_EN}.md（§一 锚点 / §四 队列）；
2. docs/validation/s2-enforcement-hookup{,_EN}.md（P108 报告对，§3
   装配准备 / §5 路线图）；
3. docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/01-arch/01-arch-
   design.md（装配方案书：准入链 / BYOK / FrozenSpawn / enforcement
   映射 / 缺口清单）；
4. docs/ADR_REGISTER{,_EN}.md（ADR-044 / ADR-045 / ADR-047 / ADR-049）；
5. docs/CONTRACTS{,_EN}.md A4/A5/A6 段（终局路由 / postflight / 离线
   运行口径）；
6. internal/console/runtime_agent.go（:1488 接缝）、internal/adapters/
   agent_runner_enforcement.go（矩阵）、ai_probe_copilot.go（argv）；
7. DELIVERY_DIRECTIVE §1.4（协议先行）/ §12.1（试点标准）/ §12.2
   （回退与双轨）/ §13.1.10 / §13.2.2；docs/CODING_CONVENTIONS.md。

六 实现要点（缺一退回）
- 契约覆盖核查先行：任何 CONTRACTS / schema / fixtures 改动需求 ⇒
  停下（协议先行），不得边改边实现；
- 每个实现结论带证据锚点（代码 file:line + 测试名）；gofmt、go build、
  go vet、go test ./... 全绿；
- A-pos / A-neg 断言矩阵扩展（真实候选形态）；KL-1 结论如实（空报告
  可能掩盖 CLI 下级进程 = 已知限制，不虚报）；
- G4b 新字预检；停点 1 裁定落地核对；停止条件六条全程生效；
  ⑩：门禁全绿 + 精确暂存 + 报告终态四连 + 提交授权请求（英文
  提交信息），不 commit/push。

七 文档同步更新（§13.1.18 硬规则）
必改：
1. docs/t027/REMAINING_SLICES{,_EN}.md：P109 段新增（⬜→🔄→✅）+
   完成记录（含试点评估：§12.1 缺陷自捕获率 + DR-FIX 复评合并判定
   口径（§12.2 双轨③））；
2. docs/validation/s2-enforcement-assembly{,_EN}.md（报告对，新增，
   双语严格镜像 + artifacts 围栏 + sixstage 围栏）；
3. 证据包 docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/；
4. CONTRACTS / schemas / 契约 fixtures：仅当契约覆盖核查判须动且
   经用户裁定后（协议先行），否则零改动。
不动：
5. DELIVERY_DIRECTIVE{,_EN}（准则 v1.93 不升版，除非停点 1 裁定）；
6. CHECKLIST_v92 及更早（冻结）；s1-exit 门表；ADR_REGISTER（除非
   停点 1 裁定新 ADR）；tools/gates/**；ci.yml / workflows / DEV_PLAN。

八 边界
- 只做装配（argv 注入 + enforcement 矩阵 + KL-1/KL-4 + FrozenSpawn
  对账 + 契约覆盖核查）；真实端到端、S-G8 验证本体、S2 前重评
  **不执行**（后续子片）；不 commit/push；不预设临时授权；不做
  gitee；档位 × 轮次硬上限、不得加轮。

九 回执要求
- 首行 P109: STARTED；四要素（裁决人 = 用户；日期 = 2026-12-03；
  理由 = S2 路线图第 1 子片、真实候选装配、试点候选；依据 = 本
  起跑消息 + v92 快照 §四 / §六）；
- 停点 1 回执：五项候选 a–e 逐项 + 推荐方向与风险标注，**不得自行
  决定**；单次 ≤10,000 字符；
- 裁定后每环简短进度回执；停止条件命中说明条款与终态读数；
- ⑩ 回执：终态四连 + 派单表机械读取 + R/D + 逐环轮次与档位明细 +
  暂存清单 + 提交授权请求（2 commit + 2 push 显式声明，仅 origin）；
- 试点收尾：报告含 §12.1 缺陷自捕获率统计 + DR-FIX 复评合并判定
  建议（§12.2 双轨③，仅建议、由用户判定）。
