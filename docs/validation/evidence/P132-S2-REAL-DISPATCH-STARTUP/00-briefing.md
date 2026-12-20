# 00-briefing（P132 起跑消息原文）

【P132 起跑消息 · 切片 S2-REAL-DISPATCH-STARTUP（真实候选装配启动 · 评估类 docs-only ·
S 档低风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档——本片为评估/准备类
docs-only 低风险片，依据 = 2026-10-31 用户主控选型策略「默认主控 = Flash」+
2026-12-03 档位策略「低风险片（docs-only、评估/准备类）⇒ 全程 High」；唯一安全阀
= Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。本片 = P132，片名 =
S2-REAL-DISPATCH-STARTUP，来源 = v112 快照 §四/§六「待用户点名新方向」+ 用户
2026-12-20 点名（本消息即点名与起跑授权）。本消息自包含：引用带仓库相对路径，
行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P132；标识 S2-REAL-DISPATCH-STARTUP；分级 [SLICE]；类型 = 评估类
  （docs-only；真实候选装配启动方案书，零生产实现）；规模 S；低风险
  （不触生产代码 / 机器状态 / 契约；同 P114 / P122 类）。
- 目标：产出「真实候选装配启动方案书」，为 S2 首个真实执行子片做准备——
  ① 生产选择面启用范围（cli.go 改动边界：命令面 / 默认值与 fail-closed
    语义 / 零值 = current 保持）；② BYOK 供给执行方案（P114 方向 1 选型：
    A 为主（A1 专用本地账户优先、A2 备选）+ B1 host-auth 腿；供给与准入
    周期执行顺序与验证面；P116 资产（icacls 合并坑根因）复用口径）；③
    真实 dispatch 试点口径（试点候选面 / permit 认领 + completed + 计费
    记录的证据形态 / 回滚面 / 是否 [PILOT] 双轨）。门表零改动、不宣称
    解锁、不自行判；实现留 A2/A3 后续片。
- 步骤链：0 → ① 方案书 → 停点 1（方案裁定）→ ②（仅当停点 1 含实现，
  预期不派）→ ③ 事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 →
  ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 装配启动方案三子项（生产选择面启用范围 / BYOK 供给执行方案 /
     真实 dispatch 试点口径）+ **⑦ 档位两案**：案 A = Codex 常规档 1+1
     （P114 / P122 低风险评估先例；额度 = §7.5「S 档 / 文档型」行 1+1；
     推荐）；案 B = Sol Max 深度档 1+4 + Neon Extra High 交叉 1（若用户
     判定触及真实候选高风险面须从严；选案 B 由停点 1 同轮授权；额度 =
     §7.5 高风险行 1+4，v1.98 生效）；推荐 + 风险，裁定权在用户）；
  b 双语等价与守恒计划（G6-4/G4b 规避）；
  c 波及面与文档同步清单逐项核对（含 DEV_PLAN P1.9 回写 + 门表
     s1-exit 零改动声明）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、无提升腿）；
  e 试点与模型轮次确认（本片非试点、无顺延——ADR-051 双轨①；方案书对
     A2/A3 的 [PILOT] 双轨建议仅作候选输出；含 ⑦ 档位锁定确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与
  准则/契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；
  ④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定；停点 1 必须等用户
  真实裁定。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：S2 前置全部收束（P114 启动裁定与选型 / P115 受管身份 / P116 供给
  资产（终止、经 P117/P118 收束）/ P120 身份证据 / P121/P124 复验 /
  P122/P125 重评建议 / P126 协议先行 / P127 三缺口实现 / P131 S2 后重评）；
  P131 结论：S-G5 第二步维持第一步、S-G7 不可达、S-G8 判定式 false
  （P1「装配路径真实使用」子面仍假——生产构造保持 current、cli.go 零
  改动；P2 供给与准入周期不实现；P3 ② R-1、③–⑦ 结构性不可执行）。
  本片 = 把这些「仍假/不实现」面转化为 A2/A3 实现片的**裁定输入**。
- 判据输入：
  1. v112 快照 §四/§六 docs/t027/CHECKLIST_v112{,_EN}.md（队列已清空、
     下一项 = 待点名；本片即点名落点）；
  2. P114 报告 docs/validation/s2-startup-ruling{,_EN}.md（方向 1 选型
     A1/A2/B1 + C Linux 对照 + BYOK secret 腿先行 + S-G8 解锁断言）；
  3. P122 报告 docs/validation/s2-pre-reassessment{,_EN}.md §4（S-G1
     重评触发条件 = 真实 dispatch + permit 认领 + completed 与计费记录）；
  4. P125 报告 docs/validation/s2-gate-reassessment{,_EN}.md §5
     （候选议题余项处置建议）；
  5. P131 报告 docs/validation/p131-s2-post-reassessment{,_EN}.md §3/§5
     （S-G5 第二步批准前置清单 + S-G8 判定式逐因子现状）；
  6. P127 报告 docs/validation/s2-assembly-identity-wiring-2{,_EN}.md
     §3.1/§3.2（C1 生产选择面门禁 + 三前置 真/假/假 现状）；
  7. P126 报告 docs/validation/s2-identity-observation-durability-protocol
     {,_EN}.md（B1 记录类覆盖边界、协议先行修订面）；
  8. P116 证据包 docs/validation/evidence/P116-S2-ACL-PROVISION/
     （供给资产与 icacls 根因，A3 复用输入）；
  9. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
  10. ADR 背景 docs/ADR_REGISTER{,_EN}.md（ADR-044/045/049/051/052/053/
      054）；
  11. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2（DEV_PLAN P1.9 登记
      口径）/ §7.5 / §7.7（v1.99 窗口口径）/ §13.1。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) High（漂移安全阀见上）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（方案书 + 停点整改后
  复核；**单案，不双打**）；
  ② = prfrail-implementer + Flash（仅当停点 1 含实现，预期不派）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；方案书锚点与既有证据读数核对）；
  ⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  ⑦ 档位 = 停点 1 锁定两案（回执给推荐，裁定权在用户）：案 A =
  independent-reviewer + GPT-5.3-Codex (copilot) 常规档 1+1（P114 / P122
  低风险评估先例；额度 = §7.5「S 档 / 文档型」行 1+1）；案 B =
  independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档 1+4 + Gemini 4
  Neon (copilot) Extra High 交叉 1（§5.2 组合条款双腿同环；额度 = §7.5
  高风险行 1+4，v1.98 生效；选案 B 由停点 1 同轮授权）；
  盲审 = **必抽 1 次**（方案书触及受管身份选择 / 身份观测域语义，§7.7
  触发词「身份」；⑦ 前、不附清单、另计 +1、Codex 常规档；同 P131 口径）；
  按比例窗口不叠加（必抽覆盖；§7.7 v1.99 口径：P132 必抽另计 +1、不推进
  窗口）；
  ⑧ = prfrail-documenter + Flash 实派；
  批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) ×3（batch1 方案书事实
  核对、batch2 报告对双语镜像比对、batch3 台账/DEV_PLAN 一致性）；
  探针 = 0。
- **K3.1 Pro 本片不派**（红队位限高风险片；任何启用须 §1.7.4 另授）；
  Sol / Neon 仅案 B 出场，案 A 不启用。
- ⑦ 额度用尽仍余 Medium ⇒ 停报升级，不自行加轮。

三 环境：Windows 本机；**不开 Ubuntu VM**（Linux 对照面引用 P114 方向 C
  结论与既有证据）；**不开网络代理**（推送 SSH、gh 直连）；无提升腿；
  探针 0；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/go build/
  go vet/go test ./... 全绿 + npm contracts（fixtureCount=157）+ 双语六
  形状 + numstat 对称 + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P132 段双语新增
  （docs/t027/REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P132-S2-REAL-DISPATCH-STARTUP/（⑧c 前只增不删）；input-list +
  freedom-list + 00-briefing 三件落盘；OB-161 连带执行项 = 每次
  runSubagent 后即时落盘六字段回执件 {role, model, stage, startedAt,
  reason, retryOf} 至 tmp/P132-*/06-dispatch-receipts/（⑧a 归档进证据包）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `e50906e`；porcelain
  0；tmp 顶层 = .gitkeep + gates-cache 两件；sessbridge 零改动；准则 v1.99；
  SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed = 步骤 0 实测值，
  如实记录）；滚动窗口 v110=255 / v111=256 / v112=257（no-tail 口径）；
  机械读数 ADR 57 / OB 164 / DR 23 / 试点顺延独立登记位 = 33。

五 必读清单：同「一 判据输入」11 项 + v112 快照 §二（P131 事实包）。

六 执行要点（缺一退回）
- 方案书三部分按停点 1 裁定范围执行；每处结论附证据锚点（报告行 + 证据包
  路径）；不新做实验、只读既有证据；
- 门表 s1-exit{,_EN}.md **零改动**（方案书为建议态，不构成门表更新）；
  不宣称解锁、不自行判 S-G 门；
- 零准则规则语义（v1.99 不动；若发现需改准则 ⇒ 停报）、零 CONTRACTS、
  schemas/fixtures（157）零改动、`tools/gates/**` 判据本体零改动；
- G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」；
- DR-23 观察中：guard 时序测试再现同断言串仅如实登记、不主动修；
- 探针 0；提升腿引用 P124 回传终态口径（不重测）。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对
  docs/validation/p132-s2-real-dispatch-startup{,_EN}.md（双语镜像，含
  §12 回填槽）；证据包
  docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P132 段 + 状态行 + 完成记录）；
  **docs/DEV_PLAN{,_EN}.md P1.9 追加 P132 条目**（§1.8.2 产品任务登记
  口径；P132 为 S2 主线片，区别于治理片不登记）；
  docs/ADR_REGISTER{,_EN}.md（按需：若停点 1 裁定含装配启动决策记录，
  体例 ADR-052，编号顺延 ADR-058；预期按需）；
  tools/gates/cjk-newwords.txt（按需，unknown 即停报）。
- 不动（显式列全）：docs/CONTRACTS{,_EN}.md；门表
  docs/validation/s1-exit{,_EN}.md（零改动）；docs/t027/CHECKLIST_v112
  {,_EN}.md 及更早快照（冻结）；P124–P131 报告对与证据包（冻结不追改）；
  准则 docs/DELIVERY_DIRECTIVE{,_EN}.md（零改动）；schemas/ 与 fixtures
  （157 不变）；README.md；SECURITY.md（若连带信任边界叙述 ⇒ 停报，不
  自行改）；tools/gates/**（判据本体）；sessbridge 仓库。
- 预告（不属本片范围）：P132 闭环后按 §13.3.2 触发 v113 快照。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不 commit/push（停于 ⑩ 报授权）、
  不做 gitee、全档不得加轮、不得自动代裁（§1.7.5）。

九 回执：首行 P132: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-20；
  理由 = v112 §六 待点名 + 本起跑消息（真实候选装配启动方案书）；
  依据 = 本起跑消息 + v112 快照 §六）；停点 1 五项候选回执（推荐 + 风险
  标注）；⑩ 报授权不提交（2 commit + 2 push 声明：主提交 + §11.2 回填，
  仅 origin SSH，绝不 gitee）；回执附 v113 快照触发预告。
