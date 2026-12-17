# P127 00-briefing — 起跑消息原文（逐字留痕）

【P127 起跑消息 · 切片 S2-ASSEMBLY-IDENTITY-WIRING（实现类 · internal 生产代码
· M 档中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——中高风险实现片
（触生产代码/身份观测域/Windows 平台原语），依据 = 2026-12-15 用户主控选型
策略「主控全程 Flash、质量由 ①⑤⑦ 审查链吸收、模型与档位解耦（深水片 =
Flash + Max）」+ 2026-12-03 档位策略「中高风险片 ⇒ 全程 Max」+ 用户
2026-12-17 起跑点名同轮授权；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报
用户升 V4 Pro）。本片 = P127，片名 = S2-ASSEMBLY-IDENTITY-WIRING，来源 =
P126 协议先行闭环后的实现片立项建议（P126 报告 §19 下一步建议 + P124 报告
§7 解锁路径缺口三项，磁盘为准）。本消息自包含：引用带仓库相对路径，行号仅
定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P127；标识 S2-ASSEMBLY-IDENTITY-WIRING；分级 [SLICE]；类型 = 实现类
  （internal 生产代码 + Windows 平台原语证据；CONTRACTS 零修订）；规模 M；
  中高风险（触生产代码 + 身份观测域 + 平台原语）。
- 步骤链：0 → ① 方案书（三缺口实现方案）→ 停点 1（实现方案裁定）→
  ② 实现（internal 生产代码属硬边界清单 ⇒ 必派）→ ③ 契约事实核对（必派
  ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c →
  ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 三缺口实现方案（生产选择面 / Step 6b 接线 / Windows 耐久证据路径；
    A1–A5/B1–B2/C1 覆盖矩阵；3 High + 2 建议逐条应对；裁定权在用户）；
  b 守恒与测试计划（契约零修订的守恒证明；Windows 实机证据设计；DR-23
    观察口径）；
  c 波及面与文档同步清单逐项核对（含 schemas/fixtures 157 不动声明）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、无提升腿）；
  e 试点确认（ADR-051 双轨① ⇒ 非试点、无顺延）+ 模型与轮次确认
    （只确认不升档）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与
  准则/契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；
  ④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：P126 协议先行已落契约三缺口形状（A1–A5 身份观测域 :1 接入 /
  B1–B2 Windows 耐久升级路径 / C1 生产选择面边界；ADR-052）；本片按该修订
  面实现落地；完成后 S-G8 复验另行立项。
- 判据输入：
  1. P126 报告 docs/validation/s2-identity-observation-durability-
     protocol{,_EN}.md §7.3（3 High + 2 建议）/§19（立项建议）；
  2. P124 报告 docs/validation/s2-sg8-revalidation-2{,_EN}.md §7（解锁路径
     缺口三项）；
  3. CONTRACTS 现行段：docs/CONTRACTS{,_EN}.md :231（身份观测域接入三态）/
     :235（身份观测域 :1）/:237（ACL 供给纪律）/:239（生产选择面边界 C1）/
     :241（replay store + C6 判定路径）/:243（Windows 耐久三态 + 升级路径）/
     :247（预建生命周期）；
  4. 先例：P120 身份证据实现 docs/validation/s2-identity-evidence{,_EN}.md；
     P111 argv 实现 docs/validation/s2-argv-evidence{,_EN}.md；B3b 结论账本
     docs/validation/t027-b3b-durability.md §4；
  5. v107 快照 docs/t027/CHECKLIST_v107{,_EN}.md §四/§六；台账
     docs/t027/REMAINING_SLICES{,_EN}.md P126 段；
  6. ADR 背景 docs/ADR_REGISTER{,_EN}.md（ADR-044/045/049/051/052）；
  7. 准则 docs/DELIVERY_DIRECTIVE.md §2.2 / §2.4 / §5.2 / §7.5 / §7.7 /
     §12.1 / §13.1.8。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（漂移安全阀见上）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（方案书 + 停点整改后
  复核）；
  ② = prfrail-implementer + Flash 必派（internal 生产代码属硬边界清单）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；契约事实核对 + 覆盖矩阵核查）；
  ⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档主读 1+3
  （触生产代码/身份/平台原语 = 高风险轮；§5.2 排除句禁 Codex/Carbon 单独
  深水终审；额度 = §7.5 高风险行 1+3，同 P124/P125/P126 先例）+ Gemini 4
  Neon (copilot) Extra High 交叉复核 1 读（§5.2 组合触发条款：本起跑消息
  即同轮授权；计数按两轮、双腿同环）；
  盲审 = 必抽 1 次（触「身份」观测语义，§7.7 三触发词；⑦ 前、不附清单、
  另计 +1、常规档 Codex）；
  ⑧ = prfrail-documenter + Flash 实派；
  批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) ×3（batch1 覆盖矩阵与守恒
  核对、batch2 报告对双语镜像比对、batch3 台账/快照一致性）；
  探针 = 0。
- K3.1 Pro 本片不派（其 3 High + 2 建议已作输入风险；任何启用须 §1.7.4
  另授）。
- ⑦ 额度用尽仍余 Medium ⇒ 停报升级，不自行加轮。

三 环境：Windows 本机；不开 Ubuntu VM（Linux 半面结论引用既有证据）；不开
  网络代理（推送 SSH、gh 直连）；无提升腿；探针 0；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + go build/vet/test ./...
  全绿 + npm contracts（fixtureCount=157）+ 双语六形状 + numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P127 段双语新增
  （docs/t027/REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/（⑧c 前只增不删）；input-list +
  freedom-list + 00-briefing 三件落盘；OB-161 连带执行项 = 每次 runSubagent
  后即时落盘六字段回执件 {role, model, stage, startedAt, reason, retryOf}
  至 tmp/P127-*/06-dispatch-receipts/（⑧a 归档进证据包）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `86a4905`；porcelain
  0；准则 v1.96（本片不升版）；SELFTEST 849/849；三作用域 TOTAL_FAIL=0
  （ci changed=6 = v107 提交集）；tmp 顶层 = .gitkeep + gates-cache +
  P124-S2-SG8-REVALIDATION-2（§17 保留，不得清理）；滚动窗口 v105=252 /
  v106=253 / v107=250；机械读数 ADR max=52 / OB max=163 / DR max=23 /
  试点顺延独立登记位=33。

五 必读清单：同「一 判据输入」7 项 + v107 快照 §二（P126 事实包）。

六 执行要点（缺一退回）
- 实现按停点 1 裁定方案执行；契约零修订（A1–A5/B1–B2/C1 覆盖矩阵逐条对证；
  守恒句/既有锚不迁移/fail-closed 句只引用不改写）；
- 每处代码修订附固化证据（hunk + 改前/改后 SHA256，§11.3 审计证据形态段）；
  Windows 实机证据逐项落包；
- 零门表、零准则规则语义（v1.96 不动）、零 S-G 断言改写、零契约/schemas/
  fixtures（157）；生产构造三前置成立前保持 current；不宣称 Windows/
  RecordRequest proven（3 High ①）；
- G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」；
- DR-23 观察中：guard 时序测试再现同断言串仅如实登记、不主动修；
- 探针 0；提升腿 UNCOVERED 引用 P124 口径（不重测）；本片不宣称解锁。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：internal/console/**（cli.go / runtime_agent.go /
  agent_runner_policy.go 等 + 测试）；internal/adapters/**
  （replay_store_windows.go / policy_write_guard_windows.go 等 + 测试）；
  internal/guard/**（按需）；报告对
  docs/validation/s2-assembly-identity-wiring{,_EN}.md（双语镜像，含 §12
  回填槽）；证据包
  docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P127 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md P1.9（追加 P127 条目，§1.8.2）；
  docs/ADR_REGISTER{,_EN}.md（仅当停点 1 裁定登记，预计有）；准则
  docs/DELIVERY_DIRECTIVE{,_EN}.md §12.4（按需 OB，预期零，有则如实标注
  不升版）；tools/gates/cjk-newwords.txt（按需，unknown 即停报）。
- 不动（显式列全）：CONTRACTS 对（本体零改动，只引用锚点做覆盖矩阵）；
  准则正文（v1.96）；门表 docs/validation/s1-exit{,_EN}.md；
  CHECKLIST_v107{,_EN}.md 及更早快照（冻结）；P124–P126 报告对与证据包
  （冻结不追改）；schemas/ 与 fixtures（157 不变）；
  tmp/P124-S2-SG8-REVALIDATION-2（§17 保留）；README.md；SECURITY.md
  （若 ① 判定实现需连带信任边界叙述 ⇒ 停报，不自行改）；tools/gates/**
  （判据零改动）；sessbridge 仓库。

八 边界：不自行解锁 S-G1/S-G8、不改门表/契约/生产行为默认值（三前置成立前
  current）、不 commit/push（停于 ⑩ 报授权）、不做 gitee、全档不得加轮、
  不得自动代裁（§1.7.5）。

九 回执：首行 P127: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-17；
  理由 = P126 协议先行闭环后的实现片立项（三缺口实现落地：生产选择面 +
  Step 6b 身份感知接线 + Windows 耐久激活证据）；依据 = 本起跑消息 +
  v107 快照 §四/§六 + P126 报告 §19 + P124 报告 §7）；停点 1 五项候选回执
  （推荐 + 风险标注）；⑩ 报授权不提交（2 commit + 2 push 声明：主提交 +
  §11.2 回填，仅 origin SSH，绝不 gitee）。
