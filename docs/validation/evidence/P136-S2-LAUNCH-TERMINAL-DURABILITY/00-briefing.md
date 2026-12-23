【P136 起跑消息 · 切片 S2-LAUNCH-TERMINAL-DURABILITY（launch/terminal 类耐久
证据生产与解析器接线 · 实现/验证类 · 高风险 · 停点 1 真实停点 + 裁定后无人
值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，**Max 档**——实现/验证类
高风险片，依据 = 2026-12-03 档位策略「中高风险片（代码/契约/并发/真实候选
类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控全程 Flash，质量由 ①⑤⑦
吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。本片 =
P136（台账顺延 P135→P136），片名 = S2-LAUNCH-TERMINAL-DURABILITY，来源 =
v115 快照 §四/§六「下一项 = 待用户点名新方向」+ P135 真实 dispatch 提升腿
实证缺口（RecordLaunchReceipt 阻断：launch 类发布耐久恒 unproven）+ 用户
2026-12-22 点名（本消息即点名与起跑授权）。仓库硬规则（编码/行尾/Git 纪律/
授权）见 .github/copilot-instructions.md，本消息不重复、有冲突以准则为准。
本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P136；标识 S2-LAUNCH-TERMINAL-DURABILITY；分级 [SLICE]；类型 = 实现/
  验证类（launch/terminal 两类耐久证据生产 + 生产解析器接线；零门表/契约/
  准则规则正文改动）；规模 M-L；**高风险**（机器状态 / 崩溃注入 / 生产解析
  器深水轮 + ③ 覆盖扩展；P134 先例 r4/r5 额度例外连发）。
- 目标：
  ① 按 A7 先例形态（docs/validation/t027-b3b-durability{,_EN}.md：前提 P +
     kill 矩阵 + 允许集 + 五条件）生产 launch/terminal 两类（windows ×
     前提 × L/T 记录类）真实耐久证据；
  ② 接线生产解析器 publicationDurabilityProductionEvidence
     （agent_runner_replay_store.go:74-89 现仅 1 条 R-C），增填
     {windows,"",L} 与 {windows,"",T} 两条（c6slot 构建 proven、默认构建恒
     unproven 反外推守恒——B7 钉住测试随证据集同步）；
  ③ ③ 覆盖扩展落盘判定（机械可验 = PublicationDurabilityFor(windows,"",
     Launch)==proven 且 Terminal==proven，允许集可逐轮复算 + 无反例）；
  ④ 解除 P135 提升腿阻断（RecordLaunchReceipt 放行），试点腿由用户重跑、
     本片不代执行。不宣称解锁；门表零改动。
- 步骤链：0 → ① 实现方案书 → 停点 1（方案裁定）→ ② 实现（必派）→ ③ 契约
  事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审 1 → ⑦ →
  ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 方案书（L/T 两矩阵规模与五条件 / 解析器接线形态 / ③ 扩展落盘判定）+
    ⑦ 锁定复核（Sol Max 深度档 高风险 1+4 + Neon 交叉必配，本消息已授权、
    不重开除非用户另裁）；
  b 双语等价与守恒计划（G6-4/G4b 规避）；
  c 波及面与文档同步清单（DEV_PLAN P1.9 追加 P136 条目 + 门表 s1-exit 零改动
    声明 + 解析器接线面 + ADR 按需 ADR-063）；
  d 环境确认（Windows 本机、kill 矩阵本机执行、提升腿由用户执行（P135
    先例）、探针 0、不开 VM/代理）；
  e 轮次确认（⑦ 锁定；〇.5 承接项进度确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实现出现 Medium+ 风险或与准则/
  契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件
  D 达 3；⑤ ⑦ 额度用尽（例外 = 本消息预授权的 ② 整改角色临时升级条款，
  见「二」）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（P135 提升腿遗留；**本片仅登记与复用，不代执行、不代裁**）
- 复用 P135 提升腿保留的 tmp 工作集：tmp/P135-S2-REAL-DISPATCH-PILOT/
  （gen 生成器 / inputs 7 件输入 / bin 双 exe / acl-state 基线 / baseline-store
  / real-tree）——本片解析器接线落地后，同一命令序（见
  docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/09-elevated/README.md
  与 01-real-dispatch-transcript.txt）即可重跑；
- P135 试点结论维持 = pending 用户腿、不写 PASS、不宣称 S-G1/S-G8 解锁；
  本片闭环解除 launch 类阻断后，重跑时点由用户裁定。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：P134 生产 R-C 类耐久证据（③ proven 仅 c6slot 构建）→ P135 真实
  dispatch 试点（A1 旗标落地）→ 提升腿实证 RecordLaunchReceipt 阻断
  （launch 类无证据、fail-closed）→ 本片补 L/T 两类证据并接线 ⇒ 解除阻断。
- 判据输入：
  1. v115 快照 §四/§六 docs/t027/CHECKLIST_v115{,_EN}.md（下一项 = 待用户
     点名新方向；本片即点名落点）；
  2. P135 报告 docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md + 提升腿
     转录 docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/09-elevated/
     01-real-dispatch-transcript.txt（launch 类阻断实证）；
  3. P134 报告 docs/validation/p134-s2-durability-evidence-production
     {,_EN}.md（A7 装置 + R-C 证据生产先例 + c6slot 机制 + 反外推 +
     OB-165/166 例外登记）；
  4. A7 先例 docs/validation/t027-b3b-durability{,_EN}.md（前提 P / 矩阵 /
     允许集 / 五条件）；
  5. 解析器现状 internal/adapters/agent_runner_replay_store.go:74-89
     （productionEvidence 仅 1 条 R-C）+ agent_runner_replay_store_windows.go
     （Launch/Terminal 恒 unproven 注释）+ agent_runner_replay_store_c6_evidence.go；
  6. CONTRACTS C1/B1/B2（CN/EN 行号以磁盘为准）：升级前置 + 记录类覆盖边界；
  7. P126 报告（B1 记录类覆盖边界）与 P127 报告（Windows 耐久证据驱动解析）；
  8. P121/P124 证据包 docs/validation/evidence/P121-S2-SG8-REVALIDATION/、
     P124-S2-SG8-REVALIDATION-2/（A7 测试腿参照）；
  9. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
  10. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2 / §5.2 / §7.5 / §7.7 /
     §13.1。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max；① = deep-reasoner + DeepSeek
  V4 Pro (deepseek) 1+1（方案书 + 停点整改后复核；单案不双打；Sol/Neon 不
  出场 ① 位）；
  ② = prfrail-implementer + Flash 必派；③ = prfrail-tester + Flash 必派 ≥1
  （G7-g）；⑤ = deep-reasoner + V4 Pro 1+1；⑥ = independent-reviewer +
  MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = 必抽 1 次（触「停机」触发词——kill/崩溃矩阵 = 停机语义；⑦ 前、不附
  清单、另计 +1、Codex 常规档；不推进窗口）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档（高风险行
  1+4 = 1 终审 + 4 复审，第 2、3 次复审收窄输入，第 4 次只核第 3 次 Medium+
  闭合路径）+ Gemini 4 Neon (copilot) Extra High 交叉 1（§5.2 组合条款、
  双腿同环排期——P113 教训；组合计数按两轮；触机器状态/崩溃/生产解析器 ⇒
  深水轮 ⇒ 深度档必选、Codex/Carbon 不得单独承担；本消息 = 用户同轮授权
  Max）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3（按需实派、未派如实登记）；探针 = 0。
- K3.1 Pro 本片不派（红队位限高风险片；任何启用须 §1.7.4 另授）。
- **② 整改角色临时升级授权（用户 2026-12-22 本消息预授权）**：仅当 ⑦ 复审
  额度用尽且残余问题缺口较大时，② 整改角色可由 Flash 临时升级为
  DeepSeek V4 Pro——下不为例；须按 ADR-054 / ADR-061 先例登记 ADR（比照
  条款）、回执如实标注、不得作为先例；其余角色与档位不变。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（kill 矩阵本机执行，
  A7/P134 先例）；探针 0；提升腿由用户本人执行（P135 先例，时点由用户定）；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/build/vet/linux
  vet/go test ./... + npm contracts（157）+ 双语六形状 + numstat 对称 +
  G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P136 段双语新增（全字段）；R/D = 0
  基线；临时件 tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/（⑧c 前只增不删）；
  三件落盘（00-briefing.md 本消息存档 + freedom-list.md + input-list.md，
  比照 P135 证据包骨架）；OB-161 六字段回执件逐次落盘；DEV_PLAN P1.9 P136
  行；ADR 顺延预告 = ADR-063（停点 1 裁定后登记）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `a91e256`；porcelain 0；
  准则 v1.99；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed = 步骤 0
  实测值）；滚动窗口 v113=258 / v114=259 / v115=269（no-tail）；机械读数
  ADR 62 / OB 166 / DR 23 / 顺延 33；sessbridge 零改动；tmp 顶层 =
  `.gitkeep` + `gates-cache` + `P135-S2-REAL-DISPATCH-PILOT/`（〇.5 工作集
  保留、本片复用，不属本片临时件、⑧c 不清除）。

五 必读清单：同「一 判据输入」10 项 + v115 快照 §二（P134+P135 事实包）。

六 执行要点（缺一退回）
- 证据生产按 A7 五条件（L/T 两矩阵：允许集可逐轮复算、决定格机制证据、
  区分力门、全局不变量、journal 全链）；结论只在前提 P 下成立、不作跨平台/
  长期耐久声明；
- 解析器接线只增填 publicationDurabilityProductionEvidence 两条
  {windows,"",L} 与 {windows,"",T}（严格平台/前提/记录类匹配），不改 resolve
  判定逻辑本体；反外推守恒（默认构建恒 unproven；B7 钉住测试随证据集同步
  扩展为 L/T/launch/terminal 全反例）；③ 扩展 = 机械判定 proven、不自行宣称
  解锁；
- 门表 s1-exit{,_EN}.md 零改动；零准则（v1.99）/ CONTRACTS / schemas /
  fixtures（157）/ tools/gates/** 判据本体改动；
- G4b/G6-4 规避；DR-23 观察中（再现同断言串仅如实登记）；探针 0；提交信息
  英文 `<type>: <summary>`、git add <具体文件> 禁 -A。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对 docs/validation/p136-s2-launch-terminal-durability{,_EN}.md
  （双语镜像，含 §12 回填槽）；证据包
  docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/（MANIFEST +
  SHA256SUMS 同轮）；台账 P136 段 + 状态行 + 完成记录
  （docs/t027/REMAINING_SLICES{,_EN}.md）；docs/DEV_PLAN{,_EN}.md P1.9
  追加 P136 条目（§1.8.2）；ADR 按需 ADR-063（体例 ADR-052；若触发 ② 升级
  条款另按 ADR-054/061 比照登记）；解析器代码（仅证据接线面，停点 1 裁定
  面）；cjk-newwords 按需（unknown 即停报）。
- 不动（显式列全）：准则、CONTRACTS、门表 s1-exit、v115 及更早快照（冻结）、
  P125–P135 报告对与证据包（含 P135 09-elevated 转录件，冻结不追改）、
  schemas/fixtures（157）、README、INSTALLATION{,_EN}、OPERATIONS{,_EN}、
  ARCHITECTURE/BUSINESS_WORKFLOWS（若连带波及 ⇒ 停报）、SECURITY（若连带
  信任边界 ⇒ 停报）、tools/gates/**、sessbridge、tmp/P135-S2-REAL-DISPATCH-
  PILOT/（〇.5 工作集，只读复用）。
- 预告：P136 闭环后按 §13.3.2 触发 v116 快照（每 2 片或事件触发，须用户
  另行点名）。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不 commit/push（停于 ⑩ 报授权）、
  不做 gitee、全档不得加轮（② 升级条款为唯一例外且须 ADR 登记）、不得自动
  代裁、P135 提升腿不代执行、不宣称试点通过。

九 回执：首行 P136: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-22；
  理由 = v115 §六 待点名新方向 + P135 提升腿实证 launch 类阻断 + 本起跑
  消息；依据 = 本起跑消息 + v115 快照 §六）；〇.5 承接照录（工作集复用 +
  试点 pending 口径）；停点 1 五项候选回执（推荐 + 风险标注）；⑩ 报授权不
  提交（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin
  SSH）；回执附 v116 快照触发预告。
