【P139 起跑消息 · 切片 S2-LT-DURABILITY-SLOT-EVIDENCE（L/T 槽取证 · 实现/验证类 ·
触机器状态/kill-crash 注入/生产判定面高风险 · 三要件硬口径 · 停点 1 真实停点 +
裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，**Max 档**——取证/验证类触
机器状态与生产判定面的中高风险片，依据 = 2026-12-03 档位策略「中高风险片
（代码/契约/并发/真实候选类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控
全程 Flash，质量由 ①⑤⑦ 吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒
停报用户升 V4 Pro）。
本片 = P139（台账顺延 P138→P139），片名 = S2-LT-DURABILITY-SLOT-EVIDENCE，
来源 = 台账 P137 段「P139 L/T 槽取证证据片候选登记（2026-12-24 送达；依赖 =
P138 接线 + 用户点名；五阶段允许集 × 区分力门 × 机制证据；三要件达标前 L/T
恒 unproven）」+ P138 报告「下一步建议：P139 取证片维持排队，待用户另行点名」
+ v117 快照 §四/§六「待用户点名新方向」+ 用户 2026-12-25 点名（本消息即点名
与起跑授权）。仓库硬规则见 .github/copilot-instructions.md，本消息不重复、有
冲突以准则为准。本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘
原文为准。

〇 切片标识与停点 1
- 编号 P139；标识 S2-LT-DURABILITY-SLOT-EVIDENCE；分级 [SLICE]；类型 = 实现/
  验证类（L/T 槽耐久证据生产 + 三要件满足性论证 + 达标后解析器接线 +
  提升腿阻断解除前置；零契约/准则/门表改动）；规模 M-L；**高风险**（kill/
  crash 注入 = 机器状态与停机语义 / 生产判定面 / 深水轮；P136/P134 先例 r4/r5
  额度例外连发）。
- 目标（契约 = P137 修订后的 CONTRACTS，本片只取证不改契约）：
  ① 按附件 C 五切点允许集表生产 L/T 槽耐久证据：L 槽矩阵 + T 槽矩阵，各自
    独立复算、禁止跨类混算；进程 kill（页缓存仍在）场景必做；断电恢复
    （页缓存丢失）场景是否覆盖 = 停点 1 方案书候选 + 用户裁定；
  ② 三要件逐项（同一（平台 × 前提）下）：(a) 可复现注入或对照证据（有效轮
    落在允许集内、证据包可由轮次记录与 journal 复算、无真孤儿）；(b) 区分力
    门（同一装置、同一写入器与同一记录级载荷下，负对照出现 ≥1 次丢失、正对
    照零丢失；门不成立即封顶 unresolved）；(c) 机制证据（该轮所主张的槽内头
    标志提交——payloadLen 0→len + 头 flush——确实执行过）；任一缺失即
    unresolved；
  ③ 达标后接线生产解析器：`publicationDurabilityProductionEvidence`
    （`agent_runner_replay_store.go:92` 声明、默认构建恒空集；c6slot 构建由
    `agent_runner_replay_store_c6_evidence.go` 注入恰好 1 条 request-
    completion（P134 证据）、L/T 无条目）增填 `{windows,"",L}` 与
    `{windows,"",T}` 两条（c6slot 构建 proven、默认构建恒 unproven 反外推
    守恒——B7 钉住测试随证据集同步）——接线形态与达标口径 = 停点 1 方案书
    候选 + 用户裁定；未达标 = honest unresolved 收口、解析器零改动（P136
    机制 D 先例）、不得外推；
  ④ 达标经裁定后解除 P135 提升腿阻断（`RecordLaunchReceipt` 放行、launch-
    intent 可发布并允许 spawn、终局发布可在结算之前进行——仅该平台该前提），
    提升腿由用户重跑、本片不代执行；不宣称 S-G1/S-G8 解锁、门表零改动；
  ⑤ P139 前置处置（P138 报告 §8 交接残余）：`p83_security_findings_test.go`
    L/T 升 proven 后 skip 解除将遇预建空 L 槽（L-3）；L/T 激活态并发碰撞环与
    publisher 端到端专测缺口（F-4）；`c6RunCommitWindowReadRace` 失败/超时
    路径协程回收（L-1）；M-2 旧 prebuild-set 跨版本重开 fail-closed 口径保持。
- 步骤链：0 → ① 证据方案书 → 停点 1（方案裁定）→ ② 证据装置与实现（必派）
  → ③ 契约事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审 1 →
  ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 证据方案书（场景矩阵与装置形态（进程 kill 必做 / 断电恢复取舍）/ 允许集
    逐轮复算器形态 / 区分力门正负对照装置 / 机制证据采集口径 / 解析器接线形
    态与达标口径 / 提升腿解除口径）+ ⑦ 锁定复核（Sol Max 深度档高风险 1+4 +
    Neon 交叉必配，本消息已授权、不重开除非用户另裁）；
  b 双语守恒计划（报告对 G6-4/G4b 规避）；
  c 波及面与文档同步清单（§七 全清单 + 零 CONTRACTS 改动声明 + ADR 按需
    ADR-065）；
  d 环境确认（Windows 本机、kill/crash 注入本机执行、不开 VM/代理、探针 0、
    提升腿由用户执行）；
  e 轮次确认（⑦ 锁定；② 条款；GLM ×3；盲审必抽 1）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实现出现 Medium+ 风险或触及
  契约/门表改动需求（契约改动 = 越界，须停报转协议片）；② ⑤⑥⑦ 报 Medium+
  且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽（例外 =
  本消息预授权的 ② 升级条款，见「二」）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）；
  ⑦ 三要件任一缺失且用户未裁定接线 ⇒ honest unresolved 收口（机制 D 先例）。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（仅登记与复用，不代执行、不代裁）
- P138 残余输入照录：F-4（L/T 激活态并发碰撞环与 publisher 端到端专测缺口）、
  L-1（c6RunCommitWindowReadRace 失败/超时路径协程回收）、L-3（p83_security_
  findings_test.go skip 解除前置）、M-2（旧 prebuild-set 跨版本重开 fail-closed
  口径保持、不升 schemaVersion）——本片收口；
- P136 冻结证据与 rig 零改动、不重建（M-1 口径维持）；五十轮 plain-link 证据
  不得外推为 L/T 槽证据（R4 硬口径）；
- P135 提升腿维持阻断（本片取证达标且经用户裁定前不解除）；
- §7.5 修订片挂账候选维持（同类额度例外 4 例；不属本片，修订另立片）；
- v118 快照 = 本片闭环后 §13.3.2 触发（须用户点名）；
- tmp/P135-S2-REAL-DISPATCH-PILOT/ 工作集只读（转录件 SHA256 `1069F539…`）。

一 背景与判据输入（全部只读引用，磁盘为准）
1. v117 快照 §四/§六 docs/t027/CHECKLIST_v117{,_EN}.md（下一项待点名；
   P139 候选登记）；
2. CONTRACTS{,_EN}.md（P137 修订后）：C6 判定路径 + 三要件本体（可复现注入
   或对照证据 / 区分力门 / 机制证据）+ Windows 升级路径前置清单（协议先行 +
   允许集逐轮可复算且无真孤儿 + 无可归属反例）+ 附件 C 五切点允许集表（slot-
   created / slot-written / slot-data-synced / slot-header-written /
   slot-header-synced × 进程 kill / 断电恢复）+ 记录类覆盖边界句（R/C、L、T
   三类互不外推）——本片取证按此逐句执行、零契约改动；
3. P137 报告对 docs/validation/p137-s2-lt-durability-contract-amendment
   {,_EN}.md + 停点 1 裁定转录（S1 六处修订 + R4 硬口径 + 各记录类独立复算）；
4. P138 报告对 docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md
   （行为守恒口径 + §8 交接残余 F-4/L-1/L-3/M-2 + p136native helper 口径）；
5. P136 报告对（A7 五条件证据生产形态 + 机制 D honest unresolved 先例 +
   解析器零改动）+ tools/p136-rig（冻结只读）；
6. 解析器现状 internal/adapters/agent_runner_replay_store*.go（P138 接线后槽
   发布/预建/读取分派；publicationDurabilityProductionEvidence 默认构建恒空
   集、c6slot 构建仍仅 1 条 request-completion（P134 证据）、L/T 无条目）；
7. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
8. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2 / §5.2 / §7.5 / §7.7 /
   §13.1.6（GOOS=linux vet 对向）+ ADR_REGISTER{,_EN}.md（ADR max 64，下一
   可用编号 = ADR-065）。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) **Max**（全程一档）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（单案不双打；Sol 不出
  场 ① 位、K3.1 Pro 不派——红队位限高风险片且启用须 §1.7.4 另授）；
  ② = prfrail-implementer + Flash **必派**（证据装置/复算器/接线实现）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；矩阵轮次执行与复算核验）；
  ⑤ = deep-reasoner + V4 Pro 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = 必抽 1 次（触「停机」触发词——kill/崩溃矩阵 = 停机语义；⑦ 前、不附
  清单、另计 +1、Codex 常规档；不推进窗口）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档 高风险 1+4
  （1 终审 + 4 复审；第 2、3 次复审收窄输入，第 4 次只核第 3 次 Medium+
  闭合路径）+ Gemini 4 Neon (copilot) Extra High 交叉 1（§5.2 组合条款、
  双腿同环排期——P113 教训；触机器状态/kill-crash 注入/生产判定面 ⇒ 深水轮
  ⇒ 深度档必选、Codex/Carbon 不得单独承担；本消息 = 用户同轮授权 Max）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3（按需实派、建议实派——矩阵轮次/双语镜像/数字核对
  负担大，P136/P137 先例均实派；未派如实登记）；探针 = 0。
- **② 整改角色临时升级授权（用户 2026-12-25 本消息预授权）**：仅当 ⑦ 复审
  额度用尽且残余问题缺口较大时，② 整改角色可由 Flash 临时升级为
  DeepSeek V4 Pro——下不为例；须按 ADR-061 / ADR-063 / ADR-064 先例登记
  ADR（本片编号 = ADR-065）、回执如实标注、不得作为先例；其余角色与档位不变。
- K3.1 Pro 本片不派；任何启用须 §1.7.4 另授。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（kill/crash 注入矩阵本机
执行；`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿补真实测试）；探针 0；
提升腿由用户本人执行（P135 先例，时点由用户定）；⑨ = 三作用域 TOTAL_FAIL=0 +
SELFTEST 849 起 + gofmt/build/vet/linux vet/go test ./... + npm contracts（157）
+ 双语六形状 + numstat 对称 + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P139 段双语新增（全字段）；R/D = 0
基线；临时件 tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/（⑧c 前只增不删）；三件
落盘（00-briefing.md 本消息存档 + freedom-list.md + input-list.md）；OB-161
六字段回执件逐次落盘；DEV_PLAN P1.9 P139 行；ADR 顺延预告 = ADR-065（按需）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `5bd520c`；porcelain 0；
  准则 v1.99；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed = 步骤 0
  实测值）；滚动窗口 v115=269 / v116=267 / v117=279（no-tail）；机械读数
  ADR 64 / OB 166 / DR 23 / 顺延 33（试点顺延独立登记位 = 第 33 次）；P138
  报告对 no-tail = 360；sessbridge 零改动；tmp 顶层 = `.gitkeep` +
  `gates-cache` + `P135-S2-REAL-DISPATCH-PILOT/`（工作集只读复用、⑧c 不清除）。

五 必读清单：同「一 判据输入」8 项 + v117 快照 §二（P138 事实包）+ P138 报告
§8 边界声明与 §12。

六 执行要点（缺一退回）
- **三要件硬口径（硬）**：任一缺失即 unresolved（unresolved 只表示未能建立
  主张，不得读作「不耐久」或「已被证伪」）；存在可归属反例（阶段命中且机制
  确已执行仍丢失）即 disproven；不得以「未观测到丢失」或「某轮成功」兑现
  proven；禁止「永久耐久 / 长期保证 / 已验证断电安全 / 跨前提普遍耐久」类
  句式；
- 允许集按附件 C 逐轮可复算：验收器先定场景（进程 kill vs 断电模拟）再选表、
  同轮不混用；corruption 不在允许集，一律 fail-closed；
- L 槽、T 槽、R/C 槽三类互不外推、各自独立复算；R4 = P136 五十轮 plain-link
  证据不得外推为 L/T 槽证据；
- 解析器接线门：三要件达标且经用户裁定后才接线（增填 L/T 两条、c6slot 构建
  proven、默认构建恒 unproven）；未达标 = honest unresolved 收口、解析器零
  改动（P136 机制 D 先例）；
- 提升腿阻断解除仅当达标且经裁定；本片不代执行提升腿、不宣称 S-G1/S-G8
  解锁；
- 零契约/准则/门表/schemas/fixtures（157）/tools/gates/** 判据本体改动；
- G4b/G6-4 规避；DR-23 观察中（再现同断言串仅如实登记）；探针 0；提交信息
  英文 `<type>: <summary>`、git add <具体文件> 禁 -A。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷——本清单逐项覆盖）
- 必改：证据装置/复算器/钉住测试代码（形态由停点 1 方案书定，候选落点 =
  harnesses/ 新装置目录 + internal/adapters 配套钉住测试）；生产解析器
  `internal/adapters/agent_runner_replay_store_c6_evidence.go`
  （`publicationDurabilityProductionEvidence` 增填 L/T 两条——仅当三要件达标
  且经裁定）；报告对 docs/validation/p139-s2-lt-durability-slot-evidence
  {,_EN}.md（双语镜像，含 §12 回填槽）；证据包
  docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/
  （MANIFEST + SHA256SUMS 同轮）；台账 P139 段 + 状态行 + 完成记录
  （docs/t027/REMAINING_SLICES{,_EN}.md；§7.5 挂账候选维持、v118 快照预告）；
  docs/DEV_PLAN{,_EN}.md P1.9 追加 P139 条目（§1.8.2）；
  docs/ADR_REGISTER{,_EN}.md 按需（ADR-065：② 升级条款触发 / 停点 1 裁定
  偏离 / ⑦ 额度例外，比照登记）；tools/gates/cjk-newwords.txt 按需
  （unknown 即停报）。
- 不动（显式列全）：CONTRACTS{,_EN}.md（P137 已修订，本片零契约改动——取证
  按既有契约）、准则（v1.99）、门表 s1-exit、schemas 与 fixtures（157）、
  tools/gates/** 判据本体、v117 及更早快照（冻结）、P125–P138 报告对与证据包
  （冻结不追改；含 P136 rig 与冻结证据零改动、不重建）、README、
  INSTALLATION{,_EN}、OPERATIONS{,_EN}、ARCHITECTURE / BUSINESS_WORKFLOWS
  （若连带波及 ⇒ 停报）、SECURITY（若连带信任边界 ⇒ 停报）、
  DOCUMENTATION_PLAN{,_EN}（本片不动——v118 快照片届时更新指针）、
  S1_SUPPORT_MATRIX / RELEASE_NOTES（未到发布，不涉）、sessbridge、
  tmp/P135-S2-REAL-DISPATCH-PILOT/（工作集只读复用）。
- 预告：P139 闭环后 v118 快照按 §13.3.2 触发（须用户点名）；S1 全链 = 提升腿
  重跑（用户本人）→ S-G8 复验 → S-G1 重估；§7.5 修订片挂账候选维持。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不改 CONTRACTS/准则、未达标不宣称
proven、不接线、不外推、不 commit/push（停于 ⑩ 报授权）、不做 gitee、全档
不得加轮（② 升级条款为唯一例外且须 ADR 登记）、不得自动代裁、提升腿不代
执行、不改 §7.5（修订另立片）。

九 回执：首行 P139: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-25；
理由 = P138 闭环 + v117 §六 待点名新方向 + 台账 P139 候选（依赖 = P138 接线
闭环 + 用户点名）；依据 = 本起跑消息 + v117 快照 §四/§六 + P138 报告 P139
承接）；〇.5 承接照录；停点 1 五项候选回执（推荐 + 风险标注）；⑩ 报授权不
提交（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin
SSH）；回执附 v118 快照预告与 §7.5 挂账维持。