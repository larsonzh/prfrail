【P130 起跑消息 · 切片 DIRECTIVE-S7.7-WINDOW-CLARIFICATION（§7.7 盲审抽样
窗口口径澄清治理片 · docs-only · S-M 低-中风险 · 停点 1 真实停点 + 裁定后
无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——治理片触准则
语义（§7.7 计数锚点口径修正），依据 = 2026-12-15 用户主控选型策略「主控
全程 Flash、质量由 ①⑤⑦ 审查链吸收、模型与档位解耦（深水片 = Flash +
Max）」+ 2026-12-03 档位策略「中高风险片 ⇒ 全程 Max」+ 用户 2026-12-19
起跑点名同轮授权；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升
V4 Pro）。本片 = P130，片名 = DIRECTIVE-S7.7-WINDOW-CLARIFICATION，来源 =
v110 快照 §六 候选②（P128 注记口径 vs §7.7 字面计数锚点差异，磁盘为准）。
本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P130；标识 DIRECTIVE-S7.7-WINDOW-CLARIFICATION；分级 [SLICE]；类型 =
  治理片（docs-only；§7.7 计数锚点口径修正，触规则语义）；规模 S-M；低-中
  风险（触 §7.7 规则语义）。
- 目标：统一 §7.7 按比例抽查窗口的计数锚点口径——现行字面「只计已收尾
  的正式切片」（§7.7 OB-82 句）与 P128 注记「含在飞片计数」存在差异
  （P129 报告 §7 盲审小节 + ADR-056）；按停点 1 裁定修正 §7.7 计数锚点句
  与 §12.4 抽查块字段句，升 v1.98→v1.99 MINOR；ADR-056 归类已由用户 ⑩
  裁定（主动抽取、不得作先例），本片不追改、只在统一口径后加注记；不新增
  判据、不出白名单结论。
- 步骤链：0 → ① 方案书（口径方案）→ 停点 1（口径方案裁定）→ ②（仅当
  停点 1 含实现，预期不派）→ ③ 事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 →
  ⑥ ≤3 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 口径方案（候选 a1 = 维持只计已收尾（§7.7 现行字面）；a2 = 含在飞片
    计数（P128 注记）；a3 = 混合（计数含在飞、抽样从已收尾选触及面最广
    者）；逐案给历史窗口重算表（P119–P130）+ 推荐 + 风险；裁定权在用户）；
  b 双语等价与守恒计划（§7.7 改动面逐句等价；G6-4/G4b 规避）；
  c 波及面与文档同步清单逐项核对（含 schemas/fixtures 157 不动声明 +
    §13.3.9 治理片不回写 DEV_PLAN）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、无提升腿）；
  e 试点确认（ADR-051 双轨① ⇒ 非试点、无顺延）+ 模型与轮次确认
    （只确认不升档，含 ⑦ 档位锁定确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与
  准则/契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；
  ④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：P129 盲审（ADR-056）暴露两口径张力——主控按 §7.7 字面「只计已
  收尾正式切片」判定 P129 未满 4（已收尾非必抽 P119/P122/P128 共 3 片），
  而 P128 注记曾以「含在飞片」计 P128 为第 3 片；用户 ⑩ 已裁定 ADR-056
  归类（主动抽取、不属必抽、不累计、不得作先例），口径统一留给本片。本片
  修正后自 v1.99 生效；本片自身盲审判定按 v1.98 现行字面执行。
- 判据输入：
  1. 准则 §7.7 全文（L900–L907 一带：必抽盲审三触发词 + 「每 4 片抽 1 片
     （从最近 4 片中选触及面最广者）」+ OB-82 计数锚点句）
     docs/DELIVERY_DIRECTIVE{,_EN}.md；
  2. §12.4 按比例抽查记录块（块头字段句含「只计已收尾」同形措辞 + P128
     条目 + P129 判定行）docs/DELIVERY_DIRECTIVE{,_EN}.md；
  3. ADR-056 docs/ADR_REGISTER{,_EN}.md（P129 一次盲审实录）；
  4. P129 报告 §7 盲审小节 docs/validation/p129-directive-s7.5-quota-
     recalibration{,_EN}.md；
  5. v110 快照 §六 候选② docs/t027/CHECKLIST_v110{,_EN}.md；台账
     docs/t027/REMAINING_SLICES{,_EN}.md P129 段；
  6. §5.2 分档表 / §7.5 额度行（v1.98 治理片行 1+4）——零改动预期。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（漂移安全阀见上）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（方案书 + 停点整改后
  复核；单案，不双打）；
  ② = prfrail-implementer + Flash（仅当停点 1 含实现，预期不派）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；条款事实核对 + 历史窗口重算
  表核对）；
  ⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  ⑦ = independent-reviewer + GPT-5.3-Codex (copilot) 常规档 1+4（§5.2 选型
  矩阵为选档判据唯一权威：常规档 = 默认档、其余四档判据均不满足时使用；
  本片不触安全 / 机器状态 / 协议语义、非硬门 / 高风险轮 ⇒ 深度档不触发、
  Sol / Neon 不派；区别于 P128 / P129 的 Sol 深度档系该两片用户停点 1
  裁定的从严档位、本片不援引；额度 = §7.5 治理片行 1 终审 + 4 复审
  （v1.98 生效，第 4 次复审只核第 3 次复审 Medium+ 闭合路径）——**本片为
  v1.98 治理片行 1+4 新额度的首个适用片，如实登记**）；
  盲审 = 启动前按 §7.7 现行字面判定并记录理由：三触发词（所有权/停机/
  身份）不成立；按「只计已收尾正式切片」字面，已收尾非必抽 P119/P122/
  P128 共 3 片未满 4 ⇒ 预期不抽（本片修正后的口径自 v1.99 生效，本片
  自身按 v1.98 字面执行）；判定与理由随报告 §7 + §12.4 抽查块登记一行；
  ⑧ = prfrail-documenter + Flash 实派；
  批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) ×3（batch1 条款与台账
  核对、batch2 报告对双语镜像比对、batch3 台账/快照一致性）；
  探针 = 0。
- K3.1 Pro 本片不派（红队位限高风险片；任何启用须 §1.7.4 另授）。
- ⑦ 额度用尽仍余 Medium ⇒ 停报升级，不自行加轮。

三 环境：Windows 本机；不开 Ubuntu VM（Linux 半面结论引用既有证据）；不开
  网络代理（推送 SSH、gh 直连）；无提升腿；探针 0；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/go build/go vet/
  go test ./... 全绿 + npm contracts（fixtureCount=157）+ 双语六形状 +
  numstat 对称 + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P130 段双语新增
  （docs/t027/REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/（⑧c 前只增不删）；input-list
  + freedom-list + 00-briefing 三件落盘；OB-161 连带执行项 = 每次
  runSubagent 后即时落盘六字段回执件 {role, model, stage, startedAt,
  reason, retryOf} 至 tmp/P130-*/06-dispatch-receipts/（⑧a 归档进证据包）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `1eda20c`；porcelain
  0；准则 v1.98；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed=2 =
  当前实测，步骤 0 复测、漂移先登记）；tmp 顶层 = .gitkeep + gates-cache
  两件；滚动窗口 v108=253 / v109=253 / v110=255（no-tail 口径）；机械读数
  ADR max=56 / OB max=164 / DR max=23 / 试点顺延独立登记位=33。

五 必读清单：同「一 判据输入」6 项 + v110 快照 §二（P129 事实包）。

六 执行要点（缺一退回）
- §7.7 修正按停点 1 裁定方案执行；OB-82 句与 §12.4 抽查块字段句同改
  （两处同形措辞不得单边）；§11.1 历史不改写原则：只改现行口径句、变更
  记录走 §0.3；每处修订附固化证据（hunk + 改前/改后 SHA256）；
- ADR-056 不追改（归类已由用户 ⑩ 裁定），统一口径后在 §12.4 抽查块加注记；
- 零门表、零 CONTRACTS、schemas/fixtures（157）零改动、`tools/gates/**`
  判据本体零改动（若发现判据引用 §7.7 句 ⇒ 停报，不自行改）；§2.2 / §2.4
  白名单零改动；
- 升版 v1.98→v1.99 MINOR + §0.3 行 + 附录 C 新条目 C.0bk（按停点 1 裁定）；
- G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」；
- DR-23 观察中：guard 时序测试再现同断言串仅如实登记、不主动修；
- 探针 0；本片不宣称解锁、不改门表。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对
  docs/validation/p130-directive-s7.7-window-clarification{,_EN}.md（双语
  镜像，含 §12 回填槽）；证据包
  docs/validation/evidence/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P130 段 + 状态行 + 完成记录）；准则
  docs/DELIVERY_DIRECTIVE{,_EN}.md（§7.7 计数锚点句 + §12.4 抽查块字段句
  + 版本包 v1.98→v1.99 + §0.3 行 + 附录 C.0bk + 抽查块口径注记，按停点 1
  裁定）；docs/ADR_REGISTER{,_EN}.md（按需：停点 1 裁定决策记录，体例
  ADR-052；预期零——若裁定无需登记则不新增）；tools/gates/cjk-newwords.txt
  （按需，unknown 即停报）。
- 不动（显式列全）：docs/CONTRACTS{,_EN}.md；门表
  docs/validation/s1-exit{,_EN}.md；docs/t027/CHECKLIST_v110{,_EN}.md 及
  更早快照（冻结）；P124–P129 报告对与证据包（冻结不追改）；schemas/ 与
  fixtures（157 不变）；README.md；SECURITY.md（若连带信任边界叙述 ⇒
  停报，不自行改）；tools/gates/**（判据本体）；docs/DEV_PLAN{,_EN}.md
  （§13.3.9 治理片不回写 DEV_PLAN）；sessbridge 仓库。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不 commit/push（停于 ⑩ 报授权）、
  不做 gitee、全档不得加轮、不得自动代裁（§1.7.5）。

九 回执：首行 P130: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-19；
  理由 = v110 §六 候选② 点名（§7.7 口径澄清片）；依据 = 本起跑消息 + v110
  快照 §六）；停点 1 五项候选回执（推荐 + 风险标注）；⑩ 报授权不提交
  （2 commit + 2 push 声明：主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）。
