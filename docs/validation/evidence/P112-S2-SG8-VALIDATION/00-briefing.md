# P112 00-briefing（用户起跑消息原文 · 2026-12-05）

切片：P112 S2-SG8-VALIDATION 受监督路径端到端验证片（真实候选验证
· 中高风险 · M 档 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩
不提交）
=====================================================================

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4 Pro (deepseek)，**Max 档**（本片中高
风险：真实候选 spawn / 进程树停机 / 计量，按 2026-12-03 档位策略
全程 Max；用户本轮点名即 §13.1.8 的同轮授权升级，本消息即授权，
不静默））。
本片 = P112，M 档验证 / 执行片，片名 = S2-SG8-VALIDATION。目标 =
在 Ubuntu VM 上以真实 pinned Copilot CLI 候选执行 S-G8 判据的受监督
路径端到端（P108 §4.3 七项验收口径），产出 S-G8 重评所需的证据。
前置已满足（装配 P109 + `:230` 义务 P111 闭环）。**停点 1 为真实
停点**（探针额度与口径裁定）；裁定后 ②→⑩ 无人值守；停止条件六条
全程生效；任何 commit/push 一律不执行（⑩ 停下、暂存、报授权请求）。

关键锚点（步骤 0 实测核对，以仓库实况为准）：
- HEAD / origin = b95b4be；porcelain = 0；准则 = v1.95（本片预计不改）
- SELFTEST = 820/820（不变）；三作用域 TOTAL_FAIL=0
- 机械读数 ADR 51 / OB 157 / DR 21 / 试点顺延登记位 33（序列终结）
- tmp 顶层两件：.gitkeep / gates-cache

〇 切片标识与停点 1
- 编号 P112；标识 S2-SG8-VALIDATION；分级 [SLICE]；类型 = 验证 /
  执行（真实候选端到端 + 证据产出；S-G8 判据更新本身留 S2 前重评
  片）；规模 = M（P108 §5 路线图口径）；中高风险（真实候选 /
  机器状态 / 计量）；
- 步骤链：0 → ① 验证方案书（七项验收口径 → 执行矩阵 + 探针额度
  估算）→ **停点 1（探针额度与口径裁定）** → ② 执行（VM 实测 +
  证据采集）→ ③ 核对 → ④ 门禁 → ⑤ 预审 → ⑥ 必做 → ⑦ 终审 →
  ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存，不提交）；
- 主控 = DeepSeek V4 Pro (deepseek) Max；①⑤ = deep-reasoner +
  DeepSeek V4 Pro (deepseek)（UI Max）1+1；② = prfrail-implementer
  + Flash；③ = prfrail-tester + Flash；⑧ = prfrail-documenter +
  Flash；⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3
  （必做，满额足量使用）；⑦ = independent-reviewer +
  **GPT-6.2 Sol (copilot) 深度档 Max 主读 + Gemini 4 Neon (copilot)
  Extra High 交叉复核，高风险额度 1+3（额度出处 §7.5；深度档选型
  §5.2：触机器状态 / 真实进程语义；Sol Max 取档 = 本消息同轮
  授权）**；GLM 可选不设下限；**盲审 = 停点 1 裁定（默认不抽，
  启动前判定并记录理由，§7.5 盲审行）**；**探针额度 = 停点 1
  裁定（默认建议 ≤10 次真实候选调用，含 BYOK 与负例；§7.6
  预先声明、额度用尽即停）**；
- 停点 1 五项候选：a 七项验收口径 → 执行矩阵（每项环境 / 命令 /
  验收读数 / 预期计量）；b 探针额度与真实候选调用清单（含 premium
  credit 预算上界）；c 三态注入与负例注入口径；d 规模与 ⑦ 档位
  确认（M 档取高风险额度 1+3 的确认）；e 模型与轮次（全档不得
  加轮）；
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计
  风险或与准则 / 契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后仍未
  清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续
  漂移 ≥2 次。

一 背景与目标
- 背景：P109 装配 + P111 `:230` 义务均已闭环；S-G8 判据（受监督
  路径真实 CLI 端到端）保持 blocked 至本片产出证据；P108 §4.3 已给
  七项验收口径（host-auth / BYOK / 端到端终态 / 三态注入 / 计量 /
  矩阵对照 / 负例）；S2 前重评（S-G1/S-G8）以本片为前置。
- 目标：七项验收逐项执行并产出可审计证据（completed 终局 + 六枚
  冻结事实 + pid 腿对账 + usage + enforcement 对照 + 负例终局）；
  本片不改门表、不改判据本体（S-G8 状态更新留 S2 前重评片）。

二 模型与审查链（见 〇；启动前一次性设定，不得中途升档）

三 环境声明
- Ubuntu VM（10.0.0.199 / larson / id_rsa，go1.22.12）为执行环境；
  真实 pinned Copilot CLI + 显式模型名（禁 auto）；premium credit
  计量；每次真实调用先记账后执行；代理不开；不做 gitee；不
  commit/push；⑨ = 三作用域全绿 + SELFTEST 820/820 + 双语六形状 +
  numstat 对称。

四 步骤 0 必做（§13.1）
- 锚点核对（CHECKLIST_v95 §一）；台账 P112 段「⬜」→「执行中」
  （双语）；R/D = 0 基线；临时件落点 tmp/P112-S2-SG8-VALIDATION/；
  input-list + freedom-list；00-briefing；每次 runSubagent 传
  agentName + 限定名 model；①②③ 必须派单；不 commit/push。

五 必读清单
1. docs/t027/CHECKLIST_v95{,_EN}.md（§一 锚点 / §四 队列 / 附段 A）；
2. docs/validation/s2-enforcement-hookup{,_EN}.md（P108 报告对 §4
   验证准备清单：harness / 环境 / 七项验收口径）；
3. docs/validation/s2-enforcement-assembly{,_EN}.md（P109 报告对，
   装配现状与 KL-1/KL-4 遗留）；
4. docs/validation/s2-argv-evidence{,_EN}.md（P111 报告对，argv
   摘要现役形态——验证片证据的组成之一）；
5. docs/CONTRACTS{,_EN}.md A4/A5/A6（终局路由 / postflight 六事实
   / 离线运行口径）；docs/ADR_REGISTER{,_EN}.md（ADR-044/045/049/
   051）；DELIVERY_DIRECTIVE §1.4 / §12.1（历史）/ §13.1.10。

六 执行要点（缺一退回）
- 每项验收产出证据锚点（命令原文 + 读数 + 工件路径 + 六事实摘要）；
  计量与结算读数如实登记；负例（timeout / 外部 stop / 日志截断）
  终局必须落在非 completed 闭集；
- 只做验证与证据：不改门表、不改判据、不改 CONTRACTS / schemas；
  S-G8 状态更新与 S-G1/S-G8 重评留 S2 前重评片；
- ⑨ 三作用域全绿 + SELFTEST 820/820 + 双语六形状 + numstat 对称
  + G4b 新字预检；⑩ 报授权（2 commit + 2 push 显式声明，仅
  origin），不 commit/push。

七 文档同步更新（§13.1.18）
必改：台账 P112 段与完成记录；报告对 s2-sg8-validation{,_EN}.md
（新增）；证据包 P112-S2-SG8-VALIDATION/（含 VM 实测原始读数）。
不动：DELIVERY_DIRECTIVE（v1.95 不升版，除非停点 1 裁定）、
CHECKLIST_v95 及更早、门表（S-G8 状态保持 blocked 至 S2 前重评）、
CONTRACTS / schemas / fixtures、tools/gates/**、ci.yml / workflows /
DEV_PLAN。

八 边界：只做七项验收的执行与证据；不改生产代码（除非停点 1 裁定
的缺陷修复）；S2 前重评不执行；不 commit/push；不做 gitee；全档
不得加轮。

九 回执要求
- 首行 P112: STARTED；四要素（裁决人 = 用户；日期 = 2026-12-05；
  理由 = S-G8 判据证据产出，S2 主线关键路径；依据 = 本起跑消息 +
  v95 快照 §四 / §六）；
- 停点 1 回执：五项候选 a–e + 推荐方向与风险标注，不得自行决定；
- 裁定后每环简短进度回执；⑩ 报授权（2 commit + 2 push 显式声明）。
