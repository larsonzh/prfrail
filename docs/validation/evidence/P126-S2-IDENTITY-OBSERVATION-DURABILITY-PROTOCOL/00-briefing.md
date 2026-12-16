【P126 起跑消息 · 切片 S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL（协议先行 · CONTRACTS 修订 · M 档中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——中高风险协议先行 /
契约修订片（触契约/身份/耐久语义 + 真实候选类），依据 = 2026-12-15 用户主控
选型策略「主控全程 Flash、质量由 ①⑤⑦ 审查链吸收、模型与档位解耦（深水片 =
Flash + Max）」+ 2026-12-03 档位策略「中高风险片 ⇒ 全程 Max」+ 用户
2026-12-16 起跑点名同轮授权；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报
用户升 V4 Pro）。本片 = P126，片名 =
S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL，来源 = P125 S2 前重评闭环后的
协议先行子片立项建议（P124 报告 §7 解锁路径缺口三项 + P125 报告立项建议段，
磁盘为准）。本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P126；标识 S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL；分级 [SLICE]；
  类型 = 协议先行（CONTRACTS 修订，docs-only；schemas 预计零改动，fixtures
  仅当停点 1 裁定含）；规模 M；中高风险（触契约语义 + 身份/耐久观测域）。
- 步骤链：0 → ① 方案书（双案对照）→ 停点 1（修订面 + 采用案裁定）→
  ② 契约修订（CONTRACTS 属硬边界清单 ⇒ 必派）→ ③ 契约事实核对（必派
  ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c →
  ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 契约修订面 + 双案采用裁定（核心：三缺口对应的修订形状——身份观测域
    :1 接入语义 / Windows 发布耐久升级路径（:241/:243 C6 判定路径段）/
    生产选择面边界；域版本是否升、既有锚不迁移、四槽域 :2 恒等；① 双案
    （V4 Pro 主 / K3.1 Pro 对照）差异点清单与采用推荐 + 风险标注，裁定权
    在用户）；
  b 双语等价与守恒计划（CN/EN 逐句等价；四槽域/身份域恒等句、跨版本摘要
     不等式、fail-closed 句逐字守恒；G6-4/G4b 规避）；
  c 波及面与文档同步清单逐项核对（含 fixtures 是否动、schemas 零改动声明）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、无提升腿）；
  e 试点确认（ADR-051 双轨① ⇒ 非试点、无顺延）+ 模型与轮次确认
     （含 ① 双案与 K3.1 Pro 临时授权确认，只确认不升档）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与
  准则/契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；
  ④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：P124 复验判定的解锁路径缺口三项（生产选择面 / Step 6b 身份感知
  观测接入 / Windows RecordRequest 耐久升级）与 P125 前重评的协议先行子片
  立项建议；本片按「协议先行」修订 CONTRACTS（获批后再开实现片）。
- 判据输入：
  1. P124 报告 docs/validation/s2-sg8-revalidation-2{,_EN}.md §3/§7；
  2. P125 报告 docs/validation/s2-gate-reassessment{,_EN}.md（立项建议段，
     磁盘定位）；
  3. CONTRACTS 现行段：docs/CONTRACTS{,_EN}.md :228（VM 等价句）/
     :231（身份观测域协议先行句）/:233（四槽域 :2）/:235（身份观测域 :1）/
     :237（ACL 叙述）/:241（replay store + C6 判定路径）/:243（耐久三态）；
  4. P120 契约先行先例：docs/validation/s2-identity-evidence{,_EN}.md
     （身份域 :1 声明四处 + fixtures 157 口径）；P111 协议先行先例：
     docs/validation/s2-argv-evidence{,_EN}.md；
  5. v106 快照 docs/t027/CHECKLIST_v106{,_EN}.md §四/§六；台账
     docs/t027/REMAINING_SLICES{,_EN}.md P125 段；
  6. ADR 背景 docs/ADR_REGISTER{,_EN}.md（ADR-044/045/049/051）；
  7. 准则 docs/DELIVERY_DIRECTIVE.md §2.2 / §2.4 / §5.2 / §7.5 / §7.7 /
     §12.1 / §13.1.8。

二 模型与审查链（启动前一次性设定，不得中途升档）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（漂移安全阀见上）；
  ① = 双案对照（用户 2026-12-16 同轮授权；各 1 读、独立产出、互不见对方
  输出）：①-主 = deep-reasoner + DeepSeek V4 Pro (deepseek) 1 读（安全基线，
  额度内）；①-对照 = deep-reasoner + Kimi K3.1 Pro (copilot) 临时授权
  1 读（§1.7.4 五要素——触发 = 用户提议对 K3.1 Pro 做真实能力与成本体验；
  裁决人 = 用户；日期 = 2026-12-16；理由 = K3.1 Pro 定价优于已弃用 K3、
  仅 ① 对照位 1 读评估；依据 = 本起跑消息。不得作为先例、不入白名单；
  不扩展 ⑤⑥⑦；若对照案输出出现格式偏离/事实错误/结构缺陷 ⇒ 如实记录、
  不重派，采用案以 ①-主为准；两案均不可用 ⇒ 停报）。① 合计 2 读 =
  §7.5 架构师行额度例外（升级用户裁决已由本起跑消息同轮授权；§12.4
  「同类额度例外处置记录」块登记一行：P126 / 角色 ① / 例外形态 = 双案
  对照（V4 Pro 主 + K3.1 Pro 对照）/ 同类第 1 例 / 去向 = 本块挂账）；
  准则 §12.4 登记 OB-162（Kimi 临时授权四要素 + 性质如实标注「超出
  §2.2 白名单闭集字面、系用户直接裁定、不得作为先例、只评估不入白名单」，
  OB-83 模板；OB max 161→162，v107 快照复核）；报告 §7/§8 记录两案实测
  数据点（质量/时耗/成本——V4 Pro USD 口径、K3.1 Pro credits 口径
  200/1000/20/200 per 1M，不可换算）与差异评估（候选议题④ 首个 ① 位
  对照数据）；
  ② = prfrail-implementer + DeepSeek V4.1 Flash (deepseek) 必派（CONTRACTS
  修订属硬边界清单）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；契约事实核对 + 双语等价核查）；
  ⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（只审被采用案；
  未采用案完整归档证据包、不丢弃）；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档主读 1+3
  （触契约/身份/耐久语义 = 高风险轮；§5.2 排除句禁 Codex/Carbon 单独深水
  终审；额度 = §7.5 高风险行 1+3，同 P124/P125 先例）+ Gemini 4 Neon
  (copilot) Extra High 交叉复核 1 读（§5.2 组合触发条款：本起跑消息即同轮
  授权；计数按两轮、双腿同环）；
  盲审 = 必抽 1 次（触「身份」观测语义，§7.7 三触发词；⑦ 前、不附清单、
  另计 +1、常规档 Codex）；
  ⑧ = prfrail-documenter + Flash 实派；
  批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) ×3（batch1 契约修订面与
  四槽/身份域守恒核对、batch2 报告对双语镜像比对、batch3 台账/快照一致性）；
  探针 = 0。

三 环境：Windows 本机；不开 Ubuntu VM（Linux 半面结论引用既有证据）；不开
  网络代理（推送 SSH、gh 直连）；无提升腿；探针 0；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + go build/vet/test ./...
  全绿 + npm contracts（fixtureCount 以 ① 采用案口径）+ 双语六形状 +
  numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P126 段双语新增
  （docs/t027/REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/（⑧c 前只增不删）；
  input-list + freedom-list + 00-briefing 三件落盘；OB-161 连带执行项 =
  每次 runSubagent 后即时落盘六字段回执件 {role, model, stage, startedAt,
  reason, retryOf} 至 tmp/P126-*/06-dispatch-receipts/（⑧a 归档进证据包）；
  每次 runSubagent 传 agentName + 限定名 model。
  - 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `190e664`；porcelain
    0；准则 v1.96（本片不升版）；SELFTEST 849/849；三作用域 TOTAL_FAIL=0
    （ci changed=4）；tmp 顶层 = .gitkeep + gates-cache +
    P124-S2-SG8-REVALIDATION-2（§17 保留，不得清理）；滚动窗口 v104=253 /
    v105=252 / v106=253；机械读数 ADR max=51 / OB max=161 / DR max=22 /
    试点顺延独立登记位=33。

五 必读清单：同「一 判据输入」7 项 + v106 快照 §二（P125 事实包）。

六 执行要点（缺一退回）
- 契约修订按停点 1 裁定面与采用案执行；四槽域 :2 / 身份域 :1 的恒等句、
  跨版本摘要不等式、fail-closed 句、既有锚不迁移逐字守恒；域版本是否升由
  停点 1 裁定；
- 每处修订附固化证据（hunk + 改前/改后 SHA256，§11.3 审计证据形态段）；
  双语 CN/EN 逐句等价（G3(a) 六形状）；
- 零门表、零准则规则语义（v1.96 不动，仅 §12.4 OB-162 + ① 例外块登记）、
  零 S-G 断言改写、零生产代码；schemas 零改动（若 ① 判定需动 ⇒ 停报）；
  G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」；
- 探针 0；提升腿 UNCOVERED 引用 P124 口径（不重测）；本片不宣称解锁。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：CONTRACTS 对 docs/CONTRACTS{,_EN}.md（修订面按停点 1 裁定）；报告对
  docs/validation/s2-identity-observation-durability-protocol{,_EN}.md
  （双语镜像，含 §12 回填槽）；证据包
  docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P126 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md P1.9（追加 P126 条目，§1.8.2）；准则
  docs/DELIVERY_DIRECTIVE{,_EN}.md §12.4（双语 +2/-0：OB-162 登记行 +
  「同类额度例外处置记录」块 ① 例外行，不升版）；docs/ADR_REGISTER{,_EN}.md
  （仅当停点 1 裁定登记 ADR——立项/修订面裁定，预计有）；schemas/ 与合同
  fixtures（仅当停点 1 裁定含，预计 schemas 零、fixtures 按需）；
  tools/gates/cjk-newwords.txt（按需，unknown 即停报）。
- 不动（显式列全）：准则正文（v1.96）；门表 docs/validation/s1-exit{,_EN}.md；
  CHECKLIST_v106{,_EN}.md 及更早快照（冻结）；P112–P125 报告对与证据包
  （冻结不追改）；tmp/P124-S2-SG8-REVALIDATION-2（§17 保留）；README.md；
  SECURITY.md（若 ① 判定 CONTRACTS 修订需连带信任边界叙述 ⇒ 停报，不自行
  改）；sessbridge 仓库。

八 边界：不自行解锁 S-G1/S-G8、不改门表/生产代码、不 commit/push（停于
  ⑩ 报授权）、不做 gitee、全档不得加轮、不得自动代裁（§1.7.5）。

九 回执：首行 P126: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-16；
  理由 = P125 前重评后的协议先行子片立项（解锁路径缺口三项协议化）；
  依据 = 本起跑消息 + v106 快照 §四/§六 + P124 报告 §7 + P125 报告立项
  建议段）；停点 1 五项候选回执（推荐 + 风险标注）；⑩ 报授权不提交
  （2 commit + 2 push 声明：主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）。