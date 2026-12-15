# 00-briefing（P123 起跑消息逐字落盘）

> 性质：用户 2026-12-15 起跑消息原文（§13.1.10 起跑消息即工件）。本件为新增证据件，⑧c 前只增不删。

【P123 起跑消息 · 切片 S2-ASSEMBLY-IDENTITY-WIRING（装配身份接线 · 实现类 M–L · 中高风险深水片 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 思考档——中高风险深水片，
依据 = 2026-12-15 用户主控选型策略修订「主控全程 Flash、含中高风险片，模型与档位
解耦（深水片 = Flash + Max）」+ 2026-12-03 档位策略「中高风险片（代码/契约/并发/
真实候选类）⇒ 全程 Max」+ 用户 2026-12-15 起跑裁定同轮授权；唯一安全阀 = Flash
连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro，不得静默切换）。本片 = P123，片名 =
S2-ASSEMBLY-IDENTITY-WIRING，P122 立项建议采纳（P114 五子片路线图之后的新片）。
定位 = S-G1/S-G8 解锁路径第六步（子片 1–5 已收束 → 本片接通 P1「装配真实使用」
半面缺口 → 再次 S-G8 复验（下一片）→ S2 前重评）；本片**不宣称 S-G8 解锁**、探针
0。本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P123；标识 S2-ASSEMBLY-IDENTITY-WIRING；分级 [SLICE]；类型 = 实现
  （装配身份接线）；规模 M–L；中高风险（触身份 / 句柄 / 底层 spawn 语义，§13.1.8
  第 1 类）。
- 步骤链：0 → ① 接线方案书（注入面设计 + 测试面 + 波及面 + 风险）→ 停点 1
  （方案裁定）→ ② 实现 → ③ → ④ → ⑤ → ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b →
  ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：a 接线设计形态
  （AgentRunnerProcessConfig 新增身份字段形态 + agent_runner_pinned_cli.go:294
  的 ProcessSpec 字面量传 Identity + 零值 current 行为不变的向后兼容保证与
  单测形态）；b 测试面（A1 dedicated / B1 restricted 回归复用 P115 件 + 装配
  单测 + guard 双平台 + GOOS=linux 编译面）；c 波及面（CONTRACTS / schemas /
  准则 / 门表零改动证明；internal/** 波及文件闭集）；d 提升腿（A1 dedicated
  测试提升执行由用户承担，P115 先例；命令包备好、用户一次执行回传）；e 试点
  确认（ADR-051 双轨① ⇒ 非试点、无顺延）+ 模型与轮次确认（起跑已定，只确认
  不升档）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与准则/
  契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达
  3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（触发安全阀、升 V4 Pro）。

一 背景与判据输入
- 背景：P121 如实记录判定式 S-G8-unlockable := P1∧P2∧P3 = false，根因 = P1
  「装配路径真实使用」半面不成立——装配零 Identity 接线（缺口 =
  internal/adapters/agent_runner_replay_dispatcher.go:41 的
  AgentRunnerProcessConfig 无身份字段 + internal/adapters/agent_runner_pinned_cli.go:294
  的 guard.StartManaged ProcessSpec 字面量不传 Identity，零值 = current =
  操作员令牌；P115 报告 :10 早已登记「生产装配仍以 current 调用」）。P122 立项
  建议本片（范围 / M–L / ⑦ 深度档候选 / 探针 0 / 风险 6 行标注「待本片起跑时
  逐条裁定」）。
- 目标：把 P115 已落地的受管身份机制接入装配路径——AgentRunnerProcessConfig
  增身份字段、装配以受管身份调用 StartManaged（Identity 零值仍 current，行为
  向后兼容）；guard 派生 / 观测机制复用不改写；P1「装配真实使用」半面成立
  （装配单测 + 双平台回归）。
- 判据输入（全部只读引用）：
  1. P122 报告 docs/validation/s2-pre-reassessment{,_EN}.md（接线片立项建议
     节：范围 / 风险 6 行 / ⑦ 深度档候选）；
  2. P114 方案书 docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md
     §2 三方向 / §4 判定式与四反例 / §5 路线图；
  3. P121 报告 docs/validation/s2-sg8-revalidation{,_EN}.md（判定式 false、
     七项口径四列、ce3 根因件）；
  4. P115 报告 docs/validation/s2-managed-identity{,_EN}.md（IdentityKind
     闭集、令牌派生、观测受管身份化、A1/B1 测试件）；
  5. v103 快照 docs/t027/CHECKLIST_v103{,_EN}.md §四/§六；
  6. 准则 docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8。

二 模型与审查链（启动前一次性设定，不得中途升档）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（用户裁定定死；漂移安全阀见上）；
  ①⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；② = prfrail-implementer
  + Flash；③ = prfrail-tester + Flash（必派 ≥1，G7-g）；⑧ = prfrail-documenter
  + Flash（实派，P119 注记不重演）；⑥ = independent-reviewer + MAI Code 2
  Flash (copilot) 必做 ≤3（触 §7.2.1 ③ 身份/句柄语义）；
- ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档主读 1+3（触
  身份/句柄语义 ⇒ §5.2 适用域排除句禁 Codex/Carbon 单独深水终审，深度档必选；
  额度 = §7.5 高风险行 1+3，同 P111–P113 先例）+ Gemini 4 Neon (copilot)
  Extra High 交叉复核 1 读（§5.2 组合触发条款：主读 + 交叉双腿、仅限硬门/高
  风险轮次且经用户同轮授权——本片触身份/句柄实现语义 = 高风险轮 ⇒ 组合成立，
  本起跑消息即同轮授权；计数按两轮、双腿同环排期）；
- 盲审 = 必抽 1 次（触「身份」实现面，§7.7 三触发词；⑦ 前、不附清单、另计
  +1、常规档 GPT-5.3-Codex）；批量辅助 = deep-reasoner + GLM-5.3-Flash (glm)
  实派 3 次（batch1 接线面现状核对（:1502/:1505、ProcessConfig、:294 字面量、
  guard 身份缝）、batch2 P114 §4/P122 建议判据链核对、batch3 双语镜像比对）；
  探针 0。

三 环境：Windows 本机（实现与本地测试；机器状态改动须成对 apply/revert 且经
  停点 1 裁定；A1 dedicated 提升测试由用户执行）；不开 Ubuntu VM（Linux 半面
  守恒由 CI ubuntu 腿 + GOOS=linux go vet 编译面覆盖）；不开网络代理（推送
  SSH、gh 直连）；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + go build/vet/
  test ./... 全绿 + npm contracts 157 + 双语六形状 + numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P123 段双语新增（docs/t027/
  REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/（⑧c 前只增不删）；input-list +
  freedom-list + 00-briefing 三件落盘；每次 runSubagent 传 agentName + 限定名
  model。
  - 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = 58f9298；porcelain 0；
    准则 v1.96（本片不改）；SELFTEST 849/849；三作用域 TOTAL_FAIL=0；tmp 顶层
    = .gitkeep + gates-cache；滚动窗口 v101=249 / v102=251 / v103=252；机械
    读数 ADR max=51 / OB max=158 / DR max=22 / 试点顺延独立登记位=33。

五 必读清单
1. P122 报告 docs/validation/s2-pre-reassessment{,_EN}.md（接线片立项建议节
   + 三项候选议题处理建议）；
2. P114 方案书 §2/§4/§5 + P114 报告对 docs/validation/s2-startup-ruling{,_EN}.md
   （停点 1 裁定 a–e）；
3. P121 报告 docs/validation/s2-sg8-revalidation{,_EN}.md（判定式 false 结论、
   七项口径四列、反例③ ce3 根因）+ P115 报告
   docs/validation/s2-managed-identity{,_EN}.md（identity 机制与测试件）；
4. 代码面：internal/adapters/agent_runner_replay_dispatcher.go:41
   （AgentRunnerProcessConfig）、internal/adapters/agent_runner_pinned_cli.go:294
   （StartManaged 字面量）、internal/console/runtime_agent.go:1502/:1505
   （注入面）、internal/guard/process{,_windows,_unix,_other}.go
   （IdentityKind / 派生 / 拒绝语义）、identity-aware 观测入口
   internal/adapters/agent_runner_policy_write_guard_windows.go:95/:106；
5. 准则 docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8；
   v103 快照 §四/§六。

六 执行要点（缺一退回）
- **向后兼容硬约束**：Identity 零值 = current，装配默认行为逐字不变（既有
  current 路径回归全绿为最低门槛）；受管身份路径仅在显式配置身份时启用；
- 复用 P115 机制不重写：guard 派生 / 观测 / 拒绝语义零改动；本片只做装配侧
  接线（字段 + 字面量 + 装配单测）；
- 守恒回归：A-neg 守恒反例（给受管主体任一 mutation right ⇒ REFUSED）在
  契约与测试中保真；派生失败绝不回落操作员令牌；
- 零契约、零准则（v1.96 不动）、零门表、零 schema、零 S-G 断言改写；G4b 新字
  预检改写规避、绝不扩白名单；G6-4 规避「数字+行」措辞；
- 改动范围声明附固化 hunk + 改前/改后 SHA256（§11.3 审计证据形态段）；对向
  GOOS=linux 编译面复核（§13.1.6）；
- 不宣称 S-G8 解锁；报告明写「本片只接通 P1 装配半面，S-G8 维持 blocked，
  复验留待下一片」（ADR-044 附条件 (c) 延续）。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：internal/adapters 接线件（AgentRunnerProcessConfig 字段 +
  agent_runner_pinned_cli.go 字面量 + 装配单测与回归测试）；报告对
  docs/validation/s2-assembly-identity-wiring{,_EN}.md（双语镜像，含 §12
  回填槽）；证据包 docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P123 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md P1.9（追加 P123 行，产品任务口径）；tools/gates/
  cjk-newwords.txt（按需，unknown 即停报）；准则 §12.4 与
  docs/ADR_REGISTER{,_EN}.md（仅当登记 OB/额度例外/ADR——预计无，无则不写）。
- 不动（显式列全）：docs/DELIVERY_DIRECTIVE{,_EN}.md（v1.96）；门表
  docs/validation/s1-exit{,_EN}.md；docs/CONTRACTS{,_EN}.md（P120 已声明
  :1 域，本片不新增契约）；schemas/ 与合同 fixtures；docs/SECURITY.md；
  README.md；CHECKLIST_v103{,_EN}.md 及更早快照（冻结）；P112–P122 报告对
  与证据包（冻结不追改）；sessbridge 仓库。

八 边界：不做再次 S-G8 复验（下一片）、不宣称 S-G8 解锁、不改契约与准则、
  不 commit/push（停于 ⑩ 报授权）、不做 gitee、探针 0、全档不得加轮、不得
  自动代裁（§1.7.5）。

九 回执：首行 P123: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-15；理由
  = P122 立项建议采纳、S-G1/S-G8 解锁路径第六步（接通 P1 装配半面）、2026-12-15
  主控选型策略（Flash 全程 + 深水片 Max）与 2026-12-03 档位策略中高风险片 Max；
  依据 = 本起跑消息 + v103 快照 §四队列 + P122 报告立项建议 + P114 方案书 §4/
  §5）；停点 1 五项候选回执（推荐 + 风险标注，不得自行决定）；⑩ 报授权不提交
  （2 commit + 2 push 声明：主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）。
