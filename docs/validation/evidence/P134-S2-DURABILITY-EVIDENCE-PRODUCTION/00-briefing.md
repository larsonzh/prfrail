【P134 起跑消息 · 切片 S2-DURABILITY-EVIDENCE-PRODUCTION（耐久证据生产与解析器
接线 · 实现/验证类 · M 档中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于
⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，**Max 档**——实现/验证类
M 中高风险片，依据 = 2026-12-03 档位策略「中高风险片 ⇒ 全程 Max」+
2026-12-15 主控选型策略「主控全程 Flash，质量由 ①⑤⑦ 吸收」；唯一安全阀 =
Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。本片 = P134，片名 =
S2-DURABILITY-EVIDENCE-PRODUCTION，来源 = v114 快照 §四/§六「主线耐久前片
起跑点名」+ P132 停点裁定 b（另立独立协议/评估前片，不并入 A2）+ 用户
2026-12-21 点名（本消息即点名与起跑授权）。本消息自包含：引用带仓库相对路径，
行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P134；标识 S2-DURABILITY-EVIDENCE-PRODUCTION；分级 [SLICE]；类型 =
  实现/验证类（耐久证据生产 + 生产解析器接线；零门表/契约/准则改动）；规模
  M；中高风险（真实机器状态 / 崩溃注入 / 生产解析器面）。
- 目标（P132 停点裁定 b）：① 按 A7 先例形态（docs/validation/t027-b3b-durability
  {,_EN}.md：前提 P + kill 矩阵 + 允许集 + 五条件）生产（windows × 前提 ×
  R/C 记录类）真实耐久证据；② 接线生产解析器
  publicationDurabilityProductionEvidence（agent_runner_replay_store.go:74-89，
  反 C6 外推）；③ ③ 转 proven 落盘判定（机械可验 =
  PublicationDurabilityFor(windows, "", 类) == proven，B1 允许集可逐轮复算 +
  无反例）。不宣称解锁（③ 真后三前置 = 真/假/真（② 仍待用户执行腿）⇒ C1
  仍拒非 current）；门表零改动。
- 步骤链：0 → ① 实现方案书 → 停点 1（方案裁定）→ ② 实现（必派）→ ③ 契约
  事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审 1 → ⑦ →
  ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 实现方案（证据生产装置与矩阵规模（A7 形态五条件）/ 解析器接线形态
     （productionEvidence 填充 + 反 C6 外推 + B1 允许集复算）/ ③ 转真落盘
     判定与机械可验口径）+ ⑦ 锁定复核（Sol Max 深度档 M 档 1+2 + Neon 交叉
     1 同环，本消息已授权、不重开除非用户另裁）；
  b 双语等价与守恒计划（G6-4/G4b 规避）；
  c 波及面与文档同步清单（DEV_PLAN P1.9 追加 P134 条目 + 门表 s1-exit 零改动
     声明 + ADR 按需 ADR-061）；
  d 环境确认（Windows 本机、真实崩溃注入面、是否需提升腿、探针 0、不开
     VM/代理——kill 矩阵本机执行，A7 先例）；
  e 试点与轮次确认（本片非试点、无顺延；⑦ 锁定；〇.5 用户执行腿并行进度
     确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实现出现 Medium+ 风险或与准则/
  契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件
  D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 用户执行腿承接项（P133 遗留给用户本人的并行项；**非本片流水线步骤，
  主控仅登记完成状态、不代执行**）
- 顺序（P114 裁定 a secret 腿先行）：
  ① BYOK secret 腿：用户在本机无回显终端执行
     `prfrail secret set --ref windows-credential:ProofRail/byok/copilot-api-key`
     （禁 argv/重定向/管道），并按 P133 报告 §3.3 口径核验
     `prfrail secret status … exists=true` + `cmdkey` 匹配专属前缀
     `ProofRail/byok/` 计数 >0 + `prfrail validate --chain <config>` 通过
     （探针 0，不做 ai check）；
  ② 提升态 ACL/准入证明腿：用户按证据包
     `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/README.md`
     以提升会话执行 `run-elevated.ps1`（`go test -count=1 -run
     TestP133AdmissionProofWindows ./internal/adapters/`），要求转录含
     `--- PASS` 且 `skipFound=false`；
  ③ 两条腿完成后，用户以提升会话执行 `Set-P133AdmissionState.ps1 -Set
     -Proof <证明记录>` 安装正式准入状态（② 转真；`-Clear` 为精确逆）。
- 失败口径：任一条腿缺失/失败 ⇒ 如实登记 R-1、正式状态不落盘、② 保持
  false、fail-closed，绝不冒充通过；本片回执如实记录各腿进度（完成/未完成/
  用户执行中）。
- 该承接项的执行时点 = 本片期间任意时刻（可并行），不影响本片流水线；主控
  在 ③ 事实核对与 ⑩ 回执中如实登记最新状态。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：P132 停点裁定 b = 另立独立协议/评估前片；本片 = 该前片落地（耐久
  证据生产 + 解析器接线），P133 已闭环（② 机制在库、生产仍 false、两条用户
  执行腿 UNCOVERED——见 〇.5 承接项）；③ 仍结构性为假（productionEvidence
  空集 ⇒ 恒 unproven）。本片闭环 + 〇.5 两腿闭环 ⇒ 三前置 真/真/真，为 A3
  起跑条件。
- 判据输入：
  1. v114 快照 §四/§六 docs/t027/CHECKLIST_v114{,_EN}.md（下一项 = 主线耐久
     前片起跑点名；本片即点名落点）；
  2. P132 报告 docs/validation/p132-s2-real-dispatch-startup{,_EN}.md
     （停点裁定 b + 方案书子项 3 结构性发现）；
  3. A7 先例 docs/validation/t027-b3b-durability{,_EN}.md（前提 P / 矩阵 /
     允许集 / 五条件：5 格×N=5 有效轮落允许集、决定格机制证据、区分力门、
     全局不变量、journal 全链）；
  4. 解析器现状 internal/adapters/agent_runner_replay_store.go:74-89
     （publicationDurabilityProductionEvidence 空集 + resolve 语义 +
     CONTRACTS B1 unresolved/disproven ≡ unproven）；
  5. CONTRACTS B1/B2（CN `:243`/`:245`）：升级前置 (i)(ii)(iii) + 四重否定
     保险 + 记录类覆盖边界；
  6. P126 报告 docs/validation/s2-identity-observation-durability-protocol
     {,_EN}.md（B1 记录类覆盖边界、协议先行修订面）；
  7. P127 报告 §3.1 Gap 3（证据驱动解析器与记录类分档现状）；
  8. P121/P124 证据包 docs/validation/evidence/P121-S2-SG8-REVALIDATION/、
     P124-S2-SG8-REVALIDATION-2/（A7 测试腿与反例形态参照）；
  9. P133 报告 §3.3（提升态 ACL/准入证明与用户腿）+ §7（残余 R-1…R-10，
     含 R-7/R-8）+ 证据包 05-elevated/README.md（〇.5 执行指引出处）；
  10. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
  11. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2 / §5.2 / §7.5 / §7.7 /
      §13.1。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max；① = deep-reasoner + DeepSeek
  V4 Pro (deepseek) 1+1（方案书 + 停点整改后复核；单案不双打）；
  ② = prfrail-implementer + Flash 必派；③ = prfrail-tester + Flash 必派 ≥1
  （G7-g）；⑤ = deep-reasoner + V4 Pro 1+1；⑥ = independent-reviewer +
  MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = 必抽 1 次（触「停机」触发词——kill/崩溃矩阵 = 停机语义；⑦ 前、不附
  清单、另计 +1、Codex 常规档；不推进窗口）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档（M 档 1+2 =
  1 终审 + 2 复审，第 2 次复审收窄输入）+ Gemini 4 Neon (copilot) Extra
  High 交叉 1（§5.2 组合条款、双腿同环排期——P113 教训；本消息 = 用户同轮
  授权）；触机器状态/崩溃/生产解析器 ⇒ 深水轮 ⇒ 深度档必选；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3；探针 = 0。
- K3.1 Pro 本片不派（红队位限高风险片）；⑦ 额度用尽仍余 Medium ⇒ 停报升级。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（kill 矩阵本机执行，
  A7 先例）；探针 0；是否需提升腿由停点 1 d 裁定（默认无提升腿；〇.5 用户腿
  除外）；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/build/vet/
  linux vet/go test ./... + npm contracts（157）+ 双语六形状 + numstat 对称 +
  G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P134 段双语新增（全字段）；R/D = 0
  基线；临时件 tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/（⑧c 前只增不
  删）；三件落盘；OB-161 六字段回执件逐次落盘。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `7d626bf`；porcelain 0；
  tmp 顶层两件；sessbridge 零改动；准则 v1.99；SELFTEST 849/849；三作用域
  TOTAL_FAIL=0（ci changed = 步骤 0 实测值）；滚动窗口 v112=257 / v113=258 /
  v114=259（no-tail）；机械读数 ADR 60 / OB 164 / DR 23 / 顺延 33。

五 必读清单：同「一 判据输入」11 项 + v114 快照 §二（P133 事实包）。

六 执行要点（缺一退回）
- 证据生产按 A7 五条件（允许集可逐轮复算）；结论只在前提 P 下成立、不作跨
  平台/长期耐久声明；解析器接线只填充 productionEvidence（严格平台/前提/
  记录类匹配），不改 resolve 判定逻辑本体；③ 转真 = 机械判定 proven、不自行
  宣称解锁；
- 门表 s1-exit{,_EN}.md 零改动；零准则（v1.99）/ CONTRACTS / schemas /
  fixtures（157）/ tools/gates/** 判据本体改动；
- G4b/G6-4 规避；DR-23 观察中（再现同断言串仅如实登记）；探针 0；
- 〇.5 用户执行腿：主控仅登记进度（③/⑩ 回执如实记录），不代执行、不代裁。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对 docs/validation/p134-s2-durability-evidence-production
  {,_EN}.md（双语镜像，含 §12 回填槽）；证据包
  docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/
  （MANIFEST + SHA256SUMS 同轮）；台账 P134 段 + 状态行 + 完成记录；
  docs/DEV_PLAN{,_EN}.md P1.9 追加 P134 条目（§1.8.2）；ADR 按需 ADR-061
  （体例 ADR-052）；cjk-newwords 按需（unknown 即停报）。
- 不动（显式列全）：准则、CONTRACTS、门表 s1-exit、v114 及更早快照（冻结）、
  P124–P133 报告对与证据包、schemas/fixtures（157）、README、SECURITY（若
  连带信任边界 ⇒ 停报）、tools/gates/**、sessbridge。
- 预告：P134 闭环后按 §13.3.2 触发 v115 快照（每 2 片 = P134+P135 或事件
  触发，须用户另行点名）。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不 commit/push（停于 ⑩ 报授权）、
  不做 gitee、全档不得加轮、不得自动代裁。

九 回执：首行 P134: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-21；
  理由 = v114 §四/§六 待点名 + P132 停点裁定 b + 本起跑消息；依据 = 本起跑
  消息 + v114 快照 §六）；停点 1 五项候选回执（推荐 + 风险标注）；〇.5 用户
  腿进度如实登记；⑩ 报授权不提交（2 commit + 2 push：主提交 + §11.2 回填，
  仅 origin SSH）；回执附 v115 快照触发预告。
