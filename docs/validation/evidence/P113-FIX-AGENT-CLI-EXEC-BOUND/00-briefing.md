# P113 00-briefing（用户起跑消息原文 · 2026-12-05）

切片：P113 FIX-AGENT-CLI-EXEC-BOUND 可执行体绑定上限修复片（64 MiB →
参数化/提高 · 中高风险 · M 档 · 停点 1 真实停点 + 裁定后无人值守 ·
停于 ⑩ 不提交）
=====================================================================
（本片与 P112 同会话接力，承接 P112 挂起上下文；挂起点 = P112 证据件
`02-vm/04-blocked-2-adjudication.md`；P112 挂起件 27 件不动。）

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4 Pro (deepseek)，Max 档（本片中高风险：
触安全语义 executable binding 守卫 / 机器状态；按 2026-12-03 档位
策略全程 Max；用户本轮点名即 §13.1.8 同轮授权升级，不静默））。
本片 = P113，M 档修复 / 实现片，片名 = FIX-AGENT-CLI-EXEC-BOUND。
目标 = 修复 64 MiB 可执行体绑定上限对真实 pinned Copilot CLI
（144,796,448 B，2.16×超限）的结构性阻断，使 S-G1/S-G8 真实候选
探针路径重新可跑。前置 = P112 二次 BLOCKED 根因已核验（三处常量 +
一处显式测试断言，CONTRACTS 无该上限措辞）。同会话接力 P112 挂起
上下文：即使上下文已含相关事实，仍须照常执行步骤 0 锚点核对，不得
跳过。

关键锚点（步骤 0 实测核对，以仓库实况为准）：
- HEAD / origin = b95b4be；porcelain = 29（P112 挂起件：2 台账 M +
  27 证据件 U，本片不动）；准则 = v1.95
- SELFTEST = 820/820（本片将变）；三作用域基线 TOTAL_FAIL=0
- 机械读数 ADR 51 / OB 157 / DR 21 / 顺延 33；R/D = 0 基线
- tmp 顶层三件：.gitkeep / gates-cache / P112-S2-SG8-VALIDATION

〇 切片标识与停点 1
- 编号 P113；标识 FIX-AGENT-CLI-EXEC-BOUND；分级 [SLICE]；类型 =
  修复 / 实现；规模 M；中高风险（安全语义 / 机器状态 / 探测路径）；
- 步骤链：0 → ① 修复方案书（上限取值或参数化方案 + 契约先行判定 +
  回归测试设计）→ **停点 1（真实停点）** → ② 实现 → ③ 核对 →
  ④ 门禁 → ⑤ 预审 → ⑥ 必做 → ⑦ 终审 → ⑧a → ⑨ → ⑧b → ⑧c →
  ⑩（暂存，不提交）；
- 主控 = DeepSeek V4 Pro (deepseek) Max；①⑤ = deep-reasoner +
  DeepSeek V4 Pro (deepseek)（UI Max）1+1；② = prfrail-implementer +
  Flash；③ = prfrail-tester + Flash；⑧ = prfrail-documenter + Flash；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) 深度档 Max 主读 +
  Gemini 4 Neon (copilot) Extra High 交叉复核，高风险 1+3（额度出处
  §7.5；深度档选型 §5.2；Sol Max 取档 = 本消息同轮授权）；GLM 可选
  不设下限；盲审 = 不抽（理由：P112 已裁定「抽 1 次盲审」但尚未
  执行，将随 P112 复跑履行——其同时覆盖 §7.7 必抽（P112 停机 +
  身份双语义）与按比例抽查窗口义务（最近 4 片触及面最广者）；本片
  为修复片、⑦ 已配 Sol 主读 + Neon 交叉复核；若 ① 判本片自身命中
  §7.7 必抽触发词（所有权 / 停机 / 身份），则停点 1 交用户裁定）；
  探针额度 = 0（本片无真实候选调用）；
- 停点 1 五项候选：a 上限方案（固定 ≥256 MiB vs 参数化 + 默认值 +
  fail-closed 保留）；b 三处常量与断言同步面（`ai_probe_copilot_
  executor.go:29` / `ai_install_proof.go:431` / `guard/executable_
  binding.go:35` + `ai_test.go:486` + §13.1.2 回归）；c 契约先行判定
  （CONTRACTS / schemas 零改动的论证）；d 规模与 ⑦ 档位确认；e 模型
  与轮次；
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险
  或与准则 / 契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；
  ③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次。

一 背景与目标
- 背景：P112 二次 BLOCKED 实测暴露：64 MiB 上限（P83/P85 安全整改
  引入）阻断 144 MiB 真实 CLI 绑定；DR-1 后真实候选探针无人跑通；
  S-G1/S-G8 双判据受阻。
- 目标：解除阻断且不退化防 DoS / fail-closed 语义；修复后 P112 从
  C1 复跑（a–e 原裁定、盲审抽 1、8 次付费/190 沿用）。

二 模型与审查链（见 〇；启动前一次性设定，不得中途升档）

三 环境：Windows 本机（生产原生路径）；不 commit/push；⑨ = 三作用域
全绿 + SELFTEST（新值）+ go build/vet/test 全绿 + 双语六形状 +
numstat 对称 + G4b 新字预检。

四 步骤 0 必做（§13.1）：锚点核对；台账 P113 段双语新增；R/D = 0
基线；临时件落点 tmp/P113-FIX-AGENT-CLI-EXEC-BOUND/；input-list +
freedom-list；00-briefing；每次 runSubagent 传 agentName + 限定名
model；①②③ 必须派单；不 commit/push。

五 必读：DELIVERY_DIRECTIVE §1.4（协议先行）/ §7.5 / §13.1.2（回归
测试）/ §13.3.18；P112 证据 `02-vm/04-blocked-2-adjudication.md`（挂
起点全文）；CONTRACTS A6；`internal/guard/executable_binding.go` 与其
测试。

六 执行要点：修复必须保留 fail-closed 拒绝路径与防 DoS 语义；上限
取值须覆盖当前 144 MiB 并留增长余量；§13.1.2 回归测试（超限拒绝 +
正常绑定两向）；不改 CONTRACTS / schemas（由 ① 论证并留痕）；P112
挂起件 27 件与台账 P112 段不动。

七 文档同步（§13.1.18）：必改 = 台账 P113 段与完成记录 + 报告对
fix-agent-cli-exec-bound{,_EN}.md + 证据包；不动 = DELIVERY_DIRECTIVE
（v1.95）、门表、CHECKLIST_v95 及更早、P112 挂起件。

八 边界：只修上限与断言；不顺手改其他；S2 前重评不执行；不 commit/
push；不做 gitee；全档不得加轮。

九 回执：首行 P113: STARTED + 四要素（裁决人 = 用户；日期 =
2026-12-05；理由 = P112 结构性阻断修复，S2 主线关键路径；依据 =
本起跑消息 + P112 二次 BLOCKED 裁定）；停点 1 五项候选回执（推荐 +
风险标注，不得自行决定）；⑩ 报授权不提交。
