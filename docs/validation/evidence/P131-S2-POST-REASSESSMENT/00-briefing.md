【P131 起跑消息 · 切片 S2-POST-REASSESSMENT（S2 后重评 · 评估类 docs-only ·
M 档中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——S2 后重评片触
门禁判据验证语义 + 真实候选类判定，依据 = 2026-12-15 用户主控选型策略
「主控全程 Flash、质量由 ①⑤⑦ 审查链吸收、模型与档位解耦」+ 2026-12-03
档位策略「中高风险片 ⇒ 全程 Max」+ 用户 2026-12-19 起跑点名同轮授权；唯一
安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。本片 = P131，片名
= S2-POST-REASSESSMENT，来源 = v111 快照 §四/§六「S2 后重评项（S-G5 第二
步 + S-G7 + S-G8 复验面）」（磁盘为准）。本消息自包含：引用带仓库相对路径，
行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P131；标识 S2-POST-REASSESSMENT；分级 [SLICE]；类型 = 评估类
  （docs-only；重评建议 + 门禁判定式复验，零生产实现）；规模 M；中高风险
  （S-G8 门禁判据验证语义 + 真实候选类判定，同 P121 / P124 / P125）。
- 目标：按 P80 报告 §7 顺序推进 S2 后重评——① S-G5 第二步（S1 Exit 整体
  批准）备料与裁定建议；② S-G7 可达性重评；③ S-G8 复验面（P127 三缺口
  实现后重开：判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 复验 + 七项口径 +
  四反例，照 P121 / P124 口径）；门表零改动、不宣称解锁、不自行判。
- 步骤链：0 → ① 方案书（重评方案）→ 停点 1（方案裁定）→ ②（仅当停点 1
  含实现，预期不派）→ ③ 事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3
  必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 重评方案三子项（S-G5 第二步备料形态与批准前置逐门核对 / S-G7 可达性
    判定口径 / S-G8 复验面范围（判定式 + 七项口径 + 四反例；探针 0 默认，
    若需真实候选探针请同轮另裁）+ **⑦ 档位两案**：案 A = Sol Max 深度档
    1+4 + Neon Extra High 交叉 1（P124 / P125 同型高风险轮）；案 B = Codex
    常规档 1+4（P121 先例）；推荐 + 风险，裁定权在用户）；
  b 双语等价与守恒计划（G6-4/G4b 规避）；
  c 波及面与文档同步清单逐项核对（含 DEV_PLAN P1.9 回写核对 + 门表
    s1-exit 零改动声明）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、无提升腿）；
  e 试点确认（ADR-051 双轨① ⇒ 非试点、无顺延）+ 模型与轮次确认
    （只确认不升档，含 ⑦ 档位锁定确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与
  准则/契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；
  ④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：S2 七步路径全部收束（P115–P130）；P125 完成 S2 前重评（S-G1 维持
  「不通过」、S-G8 维持 blocked、判定线收口）；P126 协议先行、P127 三缺口
  实现（生产选择面门禁 + Step 6b 身份观测接入 + Windows 耐久证据驱动解析；
  三前置真值 真/假/假、生产构造保持 current、不宣称解锁）；P130 统一 §7.7
  抽样窗口口径（v1.99）。本片按 P80 §7 顺序做 S2 后重评，产出 S-G5 第二步
  备料 + S-G7 判定 + S-G8 复验结论（建议态，不构成门表更新）。
- 判据输入：
  1. v111 快照 §四/§六 docs/t027/CHECKLIST_v111{,_EN}.md；
  2. P125 报告 docs/validation/s2-gate-reassessment{,_EN}.md（S2 前重评、
     S-G1/S-G8 判定线、候选议题）；
  3. P124 报告 docs/validation/s2-sg8-revalidation-2{,_EN}.md §3/§7
     （判定式 + 七项口径 + 四反例 + 三缺口）；
  4. P121 报告 docs/validation/s2-sg8-revalidation{,_EN}.md（复验基线）；
  5. P127 报告 docs/validation/s2-assembly-identity-wiring-2{,_EN}.md
     （三缺口实现）；
  6. P80 报告 docs/validation/sg6-gatelevel-consolidate{,_EN}.md §7
     （S2 后重评顺序）；
  7. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
  8. ADR 背景 docs/ADR_REGISTER{,_EN}.md（ADR-044/045/049/051/052/053/
     054/055/056/057）；
  9. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §7.7（v1.99 盲审窗口口径）/
     §7.5（v1.98 额度行）/ §1.8.2（DEV_PLAN P1.9 登记口径）。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（漂移安全阀见上）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（方案书 + 停点整改后
  复核；单案，不双打）；
  ② = prfrail-implementer + Flash（仅当停点 1 含实现，预期不派）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；判定式与门表事实核对）；
  ⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  ⑦ 档位 = 停点 1 锁定两案（回执给推荐，裁定权在用户）：案 A =
  independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档 1+4 + Gemini 4
  Neon (copilot) Extra High 交叉复核 1 读（触门禁判据验证语义 = 高风险轮；
  §5.2 组合条款双腿同环，**选案 A 时由停点 1 裁定同轮授权**；额度 =
  §7.5 高风险行 1+4，v1.98 生效）；案 B = independent-reviewer +
  GPT-5.3-Codex (copilot) 常规档 1+4（P121 先例；§5.2 默认档；额度同
  §7.5 高风险行 1+4）；
  盲审 = **必抽 1 次**（触「身份」语义：S-G8 复验涉及身份观测，§7.7 三触发
  词；⑦ 前、不附清单、另计 +1、常规档 Codex；P121/P123/P124 同款）；
  按比例窗口不叠加（必抽覆盖；§7.7 v1.99 口径：P131 = 归零后新窗第 2 片
  未满 4）；
  ⑧ = prfrail-documenter + Flash 实派；
  批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) ×3（batch1 判定式与门表
  事实核对、batch2 报告对双语镜像比对、batch3 台账/DEV_PLAN 一致性）；
  探针 = 0。
- K3.1 Pro 本片不派（红队位限高风险片；任何启用须 §1.7.4 另授）。
- ⑦ 额度用尽仍余 Medium ⇒ 停报升级，不自行加轮。

三 环境：Windows 本机；不开 Ubuntu VM（Linux 半面结论引用既有证据）；不开
  网络代理（推送 SSH、gh 直连）；无提升腿；探针 0；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/go build/go vet/
  go test ./... 全绿 + npm contracts（fixtureCount=157）+ 双语六形状 +
  numstat 对称 + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P131 段双语新增
  （docs/t027/REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P131-S2-POST-REASSESSMENT/（⑧c 前只增不删）；input-list +
  freedom-list + 00-briefing 三件落盘；OB-161 连带执行项 = 每次
  runSubagent 后即时落盘六字段回执件 {role, model, stage, startedAt,
  reason, retryOf} 至 tmp/P131-*/06-dispatch-receipts/（⑧a 归档进证据包）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `e78f9c2`；porcelain
  0；准则 v1.99；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed =
  步骤 0 实测值，如实记录）；tmp 顶层 = .gitkeep + gates-cache 两件；滚动
  窗口 v109=253 / v110=255 / v111=256（no-tail 口径）；机械读数
  ADR max=57 / OB max=164 / DR max=23 / 试点顺延独立登记位=33。

五 必读清单：同「一 判据输入」9 项 + v111 快照 §二（P130 事实包）。

六 执行要点（缺一退回）
- 复验按停点 1 裁定方案执行；判定式复验只读既有证据、不新做实验（除非停点
  1 另裁探针）；每处结论附证据锚点（报告行 + 证据包路径）；
- 门表 s1-exit{,_EN}.md **零改动**（重评结论为建议态，不构成门表更新，
  P125 先例）；不宣称解锁、不自行判 S-G 门；
- 零准则规则语义（v1.99 不动；若发现需改准则 ⇒ 停报）、零 CONTRACTS、
  schemas/fixtures（157）零改动、`tools/gates/**` 判据本体零改动；
- G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」；
- DR-23 观察中：guard 时序测试再现同断言串仅如实登记、不主动修；
- 探针 0；提升腿 UNCOVERED 引用 P124 口径（不重测）。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对
  docs/validation/p131-s2-post-reassessment{,_EN}.md（双语镜像，含 §12
  回填槽）；证据包
  docs/validation/evidence/P131-S2-POST-REASSESSMENT/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P131 段 + 状态行 + 完成记录）；
  **docs/DEV_PLAN{,_EN}.md P1.9 追加 P131 条目**（§1.8.2 产品任务登记
  口径；S2 主线片，区别于治理片不登记）；docs/ADR_REGISTER{,_EN}.md
  （按需：若停点 1 裁定含决策记录，体例 ADR-052；预期零——重评建议不
  升版、不登记）；tools/gates/cjk-newwords.txt（按需，unknown 即停报）。
- 不动（显式列全）：docs/CONTRACTS{,_EN}.md；门表
  docs/validation/s1-exit{,_EN}.md（零改动）；docs/t027/CHECKLIST_v111
  {,_EN}.md 及更早快照（冻结）；P124–P130 报告对与证据包（冻结不追改）；
  准则 docs/DELIVERY_DIRECTIVE{,_EN}.md（零改动）；schemas/ 与 fixtures
  （157 不变）；README.md；SECURITY.md（若连带信任边界叙述 ⇒ 停报，不
  自行改）；tools/gates/**（判据本体）；sessbridge 仓库。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不 commit/push（停于 ⑩ 报授权）、
  不做 gitee、全档不得加轮、不得自动代裁（§1.7.5）。

九 回执：首行 P131: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-19；
  理由 = v111 §六 点名（S2 后重评项：S-G5 第二步 + S-G7 + S-G8 复验面）；
  依据 = 本起跑消息 + v111 快照 §六）；停点 1 五项候选回执（推荐 + 风险
  标注）；⑩ 报授权不提交（2 commit + 2 push 声明：主提交 + §11.2 回填，
  仅 origin SSH，绝不 gitee）。
