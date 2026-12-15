【P124 起跑消息 · 切片 S2-SG8-REVALIDATION-2（再次 S-G8 复验 · 验证 + 条件实现 · M 档中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 思考档——中高风险验证/
执行片，依据 = 2026-12-15 用户主控选型策略修订「主控全程 Flash、含中高风险片，
模型与档位解耦（深水片 = Flash + Max）」+ 2026-12-03 档位策略「中高风险片 ⇒
全程 Max」+ 用户 2026-12-15 起跑裁定同轮授权；唯一安全阀 = Flash 连续 ≥2 次
行为漂移 ⇒ 停报用户升 V4 Pro）。本片 = P124，片名 = S2-SG8-REVALIDATION-2，
S-G1/S-G8 解锁路径第七步（子片 1–5 ✅ → P123 接线片 ✅（P1 装配半面接通）→
本片 P2/P3 判定面首次完整实测 → S2 前重评）；本片**不宣称 S-G8 解锁**（结论交
S2 前重评）。本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P124；标识 S2-SG8-REVALIDATION-2；分级 [SLICE]；类型 = 验证复验 +
  条件实现（若停点 1 裁定须补生产选择面）；规模 M；中高风险（触 S-G8 门禁
  判据验证语义 + 真实候选类）。
- 步骤链：0 → ① 复验方案书（P2/P3 执行途径 + 七项口径逐项计划 + 四反例计划
  + 探针预算分配 + 波及面）→ 停点 1（方案裁定）→ ② 执行 → ③ → ④ → ⑤ →
  ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：a P2/P3 执行途径
  （核心：P123 只接通透传管道、生产默认 current 无选择面——本片以何途径让
  装配以受管身份实跑（生产选择面 / 配置面 / 测试与实验面驱动），是否需本片内
  补实现，① 给候选与风险）；b 七项口径逐项执行计划（每项环境 + 命令形态 +
  实测读数 + 判定四列；未执行项如实归因）+ 四反例全量计划（守恒 / 身份回归 /
  S1 同身份对照 / 平台等价）；c 探针预算分配计划（额度 = 20，用户 2026-12-15
  已裁定；① 逐项分配，超 20 即停报追加）；d 环境与提升腿（Windows 本机为主、
  不开 VM / 代理；反例① 与 A1 面的提升执行由用户承担，P115/P121/P123 先例，
  命令包备好一次执行回传）；e 试点确认（ADR-051 双轨① ⇒ 非试点、无顺延）+
  模型与轮次确认（起跑已定，只确认不升档）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与准则/
  契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达
  3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（触发安全阀、升 V4 Pro）。

一 背景与判据输入
- 背景：P123 已把 P115 受管身份机制接通装配路径（AgentRunnerCLIOptions →
  ProcessConfig → chain.LaunchRequest → :294 ProcessSpec.Identity 全链透传、
  零值 current 向后兼容）；P1「装配路径真实使用」半面由「管道在库」成立，
  P2/P3 判定面首次可完整实测；P121 基线 = 判定式 false（① 通过 / ② R-1 /
  ③–⑦ 结构性不可执行）、四反例已全量证据；本片在接线后的新基线上复验。
- 判据输入（全部只读引用）：
  1. P114 方案书 §4（判定式 S-G8-unlockable := P1∧P2∧P3 + 四反例 + 推翻
     条件）与 §5 路线图；
  2. P108 §4.3 七项验收口径（docs/validation/s2-enforcement-hookup.md
     :70–:82）；
  3. P121 报告 docs/validation/s2-sg8-revalidation{,_EN}.md（七项四列基线、
     四反例证据、ce3 反例③ 根因——反例③ 跨实例摘要口径修正为候选议题）；
  4. P123 报告 docs/validation/s2-assembly-identity-wiring{,_EN}.md
     （255/255；接线面、测试面、T-L1/T-L2、A1 提升腿）；
  5. v104 快照 docs/t027/CHECKLIST_v104{,_EN}.md §四/§六；
  6. 准则 docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8。

二 模型与审查链（启动前一次性设定，不得中途升档）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（用户裁定定死；漂移安全阀见上）；
  ①⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；② = prfrail-implementer
  + Flash（仅当停点 1 裁定含实现）；③ = prfrail-tester + Flash（必派 ≥1，
  G7-g）；⑧ = prfrail-documenter + Flash（实派）；⑥ = independent-reviewer +
  MAI Code 2 Flash (copilot) 必做 ≤3（触 §7.2.1 ③ 门禁判据验证语义）；
- ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档主读 1+3（触
  门禁判据验证语义 + 真实候选 = 高风险轮；§5.2 适用域排除句禁 Codex/Carbon
  单独深水终审；额度 = §7.5 高风险行 1+3，同 P112/P113/P121 先例）+ Gemini 4
  Neon (copilot) Extra High 交叉复核 1 读（§5.2 组合触发条款：主读 + 交叉
  双腿、仅限硬门/高风险轮次且经用户同轮授权——本起跑消息即同轮授权；计数按
  两轮、双腿同环排期）；
- 盲审 = 必抽 1 次（触「身份」观测语义，§7.7 三触发词；⑦ 前、不附清单、另计
  +1、常规档 Codex）；批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) 实派 3
  次（batch1 七项口径与 P123 接线面现状核对、batch2 P114 §4 判据链与四反例
  核对、batch3 双语镜像比对）；
- 探针 = 20 次（用户 2026-12-15 裁定；P108 §4.2 口径：pinned CLI + 显式模型名
  禁 auto + --max-ai-credits 下限 30；逐次记账，剩额透明）。

三 环境：Windows 本机（复验与本地测试；机器状态改动须成对 apply/revert 且经
  停点 1 裁定）；不开 Ubuntu VM（Linux 半面守恒由 CI ubuntu 腿 + GOOS=linux
  编译面覆盖）；不开网络代理（推送 SSH、gh 直连；探针 API 直连不可达时停点 1
  报用户裁定）；提升腿由用户执行；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849
  起 + go build/vet/test ./... 全绿 + npm contracts 157 + 双语六形状 +
  numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P124 段双语新增（docs/t027/
  REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P124-S2-SG8-REVALIDATION-2/（⑧c 前只增不删）；input-list +
  freedom-list + 00-briefing 三件落盘；每次 runSubagent 传 agentName + 限定名
  model。
  - 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = da971f2；porcelain 0；
    准则 v1.96（本片不改）；SELFTEST 849/849；三作用域 TOTAL_FAIL=0；tmp 顶层
    = .gitkeep + gates-cache；滚动窗口 v102=251 / v103=252 / v104=253；机械
    读数 ADR max=51 / OB max=158 / DR max=22 / 试点顺延独立登记位=33。

五 必读清单
1. v104 快照 docs/t027/CHECKLIST_v104{,_EN}.md §二（P123 事实包）/§四/§六；
2. P114 方案书 §2/§4/§5 + P114 报告对 docs/validation/s2-startup-ruling{,_EN}.md
   （停点 1 裁定 a–e）；
3. P108 报告 docs/validation/s2-enforcement-hookup{,_EN}.md §4.2/§4.3（七项
   口径表 :70–:82）；
4. P121 报告 docs/validation/s2-sg8-revalidation{,_EN}.md（七项四列基线、
   四反例证据、ce3 根因件）+ P123 报告
   docs/validation/s2-assembly-identity-wiring{,_EN}.md（接线面与测试面）；
5. 代码面：internal/console/runtime_agent.go（:56 选项源 / :1502/:1505 /
   :1639 绑定）、internal/adapters/agent_runner_replay_dispatcher.go（:41 /
   :191 真实派发点）、internal/adapters/agent_runner_pinned_cli.go:294、
   internal/chain/agent_runner_launcher.go:26、guard identity-aware 观测入口
   internal/adapters/agent_runner_policy_write_guard_windows.go:95/:106；
6. 准则 docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8。

六 执行要点（缺一退回）
- P2/P3 每步证据固化（hunk + SHA256，§11.3 审计证据形态段）：guard 预检 0
  rights 与 nil、Step 6b 通过、permit 认领 / R 发布 / launch-intent→identity、
  七项口径四列证据行；未执行项如实归因（fail-closed 引用），不得冒充通过；
- 四反例全量（裁定口径），反例③ 按「同实例确定性 + 拒因恒同」口径执行并显式
  标注跨实例摘要恒等结构性不可行（候选议题③ 沿用）；
- 守恒回归：给受管主体任一 mutation right ⇒ REFUSED、零 dispatch；派生失败
  绝不回落操作员令牌；零值 current 路径回归全绿（P123 向后兼容约束延续）；
- 零契约、零准则（v1.96 不动）、零门表、零 schema、零 S-G 断言改写；G4b 新字
  预检改写规避、绝不扩白名单；G6-4 规避「数字+行」措辞；
- 不宣称 S-G8 解锁；结论形态 = 判定式逐项证据 + 四反例 + 推翻条件核查，交
  S2 前重评（不自判）；探针逐次记账，20 次用尽仍有项未跑 ⇒ 停下报用户追加。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对 docs/validation/s2-sg8-revalidation-2{,_EN}.md（双语镜像，
  含 §12 回填槽）；证据包 docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P124 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md P1.9（追加 P124 行）；tools/gates/cjk-newwords.txt
  （按需，unknown 即停报）；Go 实现（仅当停点 1 裁定含生产选择面，预计面
  internal/console 或 adapters 一处）；准则 §12.4 与
  docs/ADR_REGISTER{,_EN}.md（仅当登记 OB/额度例外/ADR——预计无，无则不写）。
- 不动（显式列全）：docs/DELIVERY_DIRECTIVE{,_EN}.md（v1.96）；门表
  docs/validation/s1-exit{,_EN}.md；docs/CONTRACTS{,_EN}.md；schemas/ 与
  合同 fixtures；docs/SECURITY.md；README.md；CHECKLIST_v104{,_EN}.md 及更早
  快照（冻结）；P112–P123 报告对与证据包（冻结不追改）；sessbridge 仓库。

八 边界：不做 S2 前重评（不自判 S-G1/S-G8）、不宣称 S-G8 解锁、不改契约与
  准则、不 commit/push（停于 ⑩ 报授权）、不做 gitee、全档不得加轮、不得自动
  代裁（§1.7.5）。

九 回执：首行 P124: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-15；理由
  = S-G1/S-G8 解锁路径第七步（P1 已接通、P2/P3 首次完整实测）、2026-12-15
  主控选型策略（Flash 全程 + 深水片 Max）与 2026-12-03 档位策略中高风险片
  Max；依据 = 本起跑消息 + v104 快照 §四队列 + P114 方案书 §4/§5 + P121/P123
  报告）；停点 1 五项候选回执（推荐 + 风险标注，不得自行决定）；⑩ 报授权不
  提交（2 commit + 2 push 声明：主提交 + §11.2 回填，仅 origin SSH，绝不
  gitee）。
