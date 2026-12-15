【P125 起跑消息 · 切片 S2-GATE-REASSESSMENT（S2 前重评 · S-G1/S-G8 最终判定建议 · 评估类 docs-only · M 档中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——中高风险评估 /
判定片（结论承载 S-G1/S-G8 门判定语义 + 真实候选类），依据 = 2026-12-15 用户
主控选型策略「主控全程 Flash、质量由 ①⑤⑦ 审查链吸收、模型与档位解耦
（深水片 = Flash + Max）」+ 2026-12-03 档位策略「中高风险片 ⇒ 全程 Max」+
用户 2026-12-15 起跑点名同轮授权；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒
停报用户升 V4 Pro）。本片 = P125，片名 = S2-GATE-REASSESSMENT，
S-G1/S-G8 解锁路径第八步（前七步 = 五子片 + P123 接线 + P124 复验均已闭环）；
本片**不自行解锁**（结论形态 = 逐门判定建议，交用户裁定）。本消息自包含：
引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P125；标识 S2-GATE-REASSESSMENT；分级 [SLICE]；类型 = 评估 / 重评类
  docs-only（无生产实现）；规模 M；中高风险（结论承载 S-G1/S-G8 门判定
  语义 + 真实候选类；零实现、零契约、零门表改动）。
- 步骤链：0 → ① 重评方案书 → 停点 1（方案裁定）→ ②（仅当裁定含实现，
  预计不派）→ ③ 事实核对 → ④ 集成 → ⑤ 1+1 → ⑥ 必做 ≤3 → ⑦ → ⑧a →
  ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 结论形态与门表处置（核心：S-G1/S-G8 逐门判定建议形态；本片门表零改动、
     不自行解锁，若建议解锁须用户后续裁定 + 独立片落地门表）；
  b 判据输入与逐门判定计划（每门证据链 + 口径引用 + 四反例/推翻条件核查）；
  c 波及面与文档同步清单逐项核对；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、无提升腿）；
  e 试点确认（ADR-051 双轨① ⇒ 非试点、无顺延）+ 模型与轮次确认
     （只确认不升档）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与
  准则/契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；
  ④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：S-G1/S-G8 解锁路径前七步已闭环（P115 身份 → P116–118 ACL → P120
  身份证据 → P121 复验判定式 false → P122 重评建议 → P123 接线 P1 半面 →
  P124 复验判定式 false + 解锁路径缺口三项）；本片在新基线（v105，
  HEAD=origin/main=`fbfa79f`）上对 S-G1/S-G8 做最终判定建议。
- 判据输入：
  1. P114 方案书 §2/§4/§5 + 停点 1 裁定：
     docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md
     与 docs/validation/s2-startup-ruling{,_EN}.md（判定式
     S-G8-unlockable := P1∧P2∧P3、四反例、推翻条件）；
  2. P108 §4.2/§4.3 七项验收口径：docs/validation/s2-enforcement-hookup{,_EN}.md；
  3. P121 基线：docs/validation/s2-sg8-revalidation{,_EN}.md（七项四列基线、
     四反例证据、ce3 根因件）；
  4. P122 重评建议：docs/validation/s2-pre-reassessment{,_EN}.md（接线片
     立项建议 + 三项候选议题建议）；
  5. P123 接线：docs/validation/s2-assembly-identity-wiring{,_EN}.md；
  6. P124 复验：docs/validation/s2-sg8-revalidation-2{,_EN}.md（§3 判定式
     逐项结论 / §7 解锁路径缺口三项与协议先行子片立项建议
     `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`）；
  7. v105 快照：docs/t027/CHECKLIST_v105{,_EN}.md §四/§六；台账
     docs/t027/REMAINING_SLICES{,_EN}.md P124 段；
  8. 门表现状：docs/validation/s1-exit{,_EN}.md（S-G1 不通过 / S-G8 blocked
     行）；ADR 背景 docs/ADR_REGISTER{,_EN}.md（ADR-044/045/049/051）；
  9. 准则：docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8。

二 模型与审查链（启动前一次性设定，不得中途升档）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（用户裁定定死；漂移安全阀见上）；
  ①⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；
  ② = prfrail-implementer + Flash（仅当停点 1 裁定含实现，预计不派）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；本片职责 = 报告事实核对：
  数字/锚点/口径引用与证据包逐项）；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) 必做 ≤3；
  ⑧ = prfrail-documenter + Flash 实派（报告对成文）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档主读 1+3
  （触 S-G8 门禁判定语义 + 真实候选类 = 高风险轮；§5.2 适用域排除句禁
  Codex/Carbon 单独深水终审；额度 = §7.5 高风险行 1+3，同 P124 先例）+
  Gemini 4 Neon (copilot) Extra High 交叉复核 1 读（§5.2 组合触发条款：
  主读 + 交叉双腿、仅限硬门/高风险轮次且经用户同轮授权——本起跑消息即
  同轮授权；计数按两轮、双腿同环排期）；
  盲审 = 必抽 1 次（触「身份」观测语义，§7.7 三触发词 = 所有权/停机/身份；
  ⑦ 前、不附清单、另计 +1、常规档 Codex，P123/P124 先例）；
  批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) 实派 3 次（batch1 判据链
  与证据锚核对、batch2 报告对双语镜像比对、batch3 台账/队列与 v105 快照
  一致性核对）；
  探针 = 0（纯评估 docs-only；额度 20 若停点 1 裁定需实跑再报分配）。

三 环境：Windows 本机；不开 Ubuntu VM（Linux 面结论引用既有 P112–P124 证据
  与 CI 记录）；不开网络代理（推送 SSH、gh 直连）；无提升腿；探针 0；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + go build/vet/test ./...
  全绿 + npm contracts 157 + 双语六形状 + numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P125 段双语新增
  （docs/t027/REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P125-S2-GATE-REASSESSMENT/（⑧c 前只增不删）；input-list +
  freedom-list + 00-briefing 三件落盘；每次 runSubagent 传 agentName +
  限定名 model。
  - 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `fbfa79f`；porcelain
    0；准则 v1.96（本片不改）；SELFTEST 849/849；三作用域 TOTAL_FAIL=0；
    tmp 顶层 = .gitkeep + gates-cache + P124-S2-SG8-REVALIDATION-2（§17 ⑧c
    保留，不得清理）；滚动窗口 v103=252 / v104=253 / v105=252；机械读数
    ADR max=51 / OB max=160 / DR max=22 / 试点顺延独立登记位=33。

五 必读清单：同「一 判据输入」9 项 + v105 快照 §二（P124 事实包）。

六 执行要点（缺一退回）
- 结论形态：S-G1/S-G8 逐门判定建议（每门 = 判定式逐因子 + 七项口径 +
  四反例 + 推翻条件核查 + 证据锚引用），未执行项如实归因（fail-closed 引用、
  不得冒充通过）；**不自行解锁、门表零改动**；若建议解锁，标注「待用户裁定
  + 独立片落地」；协议先行子片立项建议与候选议题余项处置建议一并给出；
- 每项关键结论附固化证据（hunk + SHA256，§11.3 审计证据形态段）；
- 零契约、零准则（v1.96 不动）、零门表、零 schema、零 S-G 断言改写；
  G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」措辞；
- 探针 0 口径如实登记；提升腿 UNCOVERED 引用 P124 报告口径（不重测）。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对 docs/validation/s2-gate-reassessment{,_EN}.md（双语镜像，
  含 §12 回填槽）；证据包 docs/validation/evidence/P125-S2-GATE-REASSESSMENT/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P125 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md P1.9（追加 P125 条目，产品任务口径 §1.8.2）；
  tools/gates/cjk-newwords.txt（按需，unknown 即停报）；准则 §12.4 与
  docs/ADR_REGISTER{,_EN}.md（仅当停点裁定登记 OB/ADR——预计无，无则不写）。
- 不动（显式列全）：docs/DELIVERY_DIRECTIVE{,_EN}.md（v1.96）；
  门表 docs/validation/s1-exit{,_EN}.md；docs/CONTRACTS{,_EN}.md；
  schemas/ 与合同 fixtures；docs/SECURITY.md；README.md；
  CHECKLIST_v105{,_EN}.md 及更早快照（冻结）；P112–P124 报告对与证据包
  （冻结不追改）；tmp/P124-S2-SG8-REVALIDATION-2（§17 ⑧c 保留）；
  sessbridge 仓库。

八 边界：不自行解锁 S-G1/S-G8、不改门表/契约/准则、不 commit/push（停于
  ⑩ 报授权）、不做 gitee、全档不得加轮、不得自动代裁（§1.7.5）。

九 回执：首行 P125: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-15；
  理由 = S-G1/S-G8 解锁路径第八步（前七步闭环、进入最终判定建议）、
  2026-12-15 主控选型策略与 2026-12-03 档位策略中高风险片；依据 = 本起跑
  消息 + v105 快照 §四队列 + P114 方案书 §4/§5 + P121–P124 报告）；停点 1
  五项候选回执（推荐 + 风险标注，不得自行决定）；⑩ 报授权不提交
  （2 commit + 2 push 声明：主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）。
