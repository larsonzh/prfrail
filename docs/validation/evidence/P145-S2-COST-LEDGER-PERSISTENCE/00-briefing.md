【P145 起跑消息 · 切片 S2-COST-LEDGER-PERSISTENCE（磁盘成本账本持久化 ·
实现类 · 中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——本片为实现类
M 中高风险，依据 = 2026-12-03 档位策略「中高风险片（代码/契约/并发/真实
候选类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控全程 Flash，质量由
①⑤⑦ 吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4
Pro）。本片 = P145，片名 = S2-COST-LEDGER-PERSISTENCE，来源 = v121 快照
§四/§六「磁盘成本账本持久化候选（P135 停点 1 裁定『另立议题』、实现类
独立候选）」+ 用户 2026-12-28 点名（本消息即点名与起跑授权）。仓库硬
规则见 .github/copilot-instructions.md，本消息不重复、有冲突以准则为准。
本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P145；标识 S2-COST-LEDGER-PERSISTENCE；分级 [SLICE]；类型 = 实现
  类（生产代码接线，② 必派）；规模 M；中高风险（触计费/结算语义）。
- 目标：
  ① **结算回写持久化接线**：把 run 结算流程接入既有磁盘持久账本基础设
     施 `internal/tickets/durable_cost_ledger.go`（**P39-T027B-DURABLE-
     BUDGET 落地 C6**：跨进程共享锁 + `Reserve`/`Settle`/
     `RequireOutstandingReservation` 锁内重读后决策 + 提交失败不签发确认
     + unknown 占用重启后仍计入；**P40-T027B-LOCK-REAPER 补锁序守卫与
     `OpenDurableCostLedger(ctx, config)` 双参**；失败矩阵出处 =
     `durable_cost_ledger.go` 注释所指设计件（P38/P39 设计文档 §3 failure
     matrix，以磁盘原文为准）；**生产路径未接线**——P135 证据包
     `03-preimpl/03-precheck-r1.md` 现状：run 构造的 `CostLedger` 来自
     `cli.go:685-695` 磁盘加载的内存模型，结算后未见回写
     `cost-ledger.json`，console 生产代码无 `.Save`/DurableCostLedger
     引用），使 settlement 条目（复用 `schemas/cost-ledger.schema.json`
     既有 allocation/reservation/settlement 类型，零 schema 改动）在结算
     时**幂等回写**到盘上 canonical ledger（缺口原由 = P135 报告 §7
     R-7-3「结算未回写磁盘成本账本…盘账本持久化另立议题」）；接线形态与
     范围由 ① 方案书呈列、停点 1 用户裁定；
  ② **可机械核验的验收断言**（§7.5 修订触发段同款硬要求：本片 §1.2
     「目标」字段必须写明可机械核验断言）——如「结算后盘上 canonical
     ledger 含 settlement 条目、sequence 连续且重开 reload 验证通过、
     `cost report --ledger` 兼容不回归、SELFTEST 849/849 不变、schemas
     （38）/fixtures（17）/门表/CONTRACTS/准则零改动（SHA256 基线核对）」；
  ③ 零准则 / 门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157
     为 npm 契约测试 fixtureCount 口径）/ `tools/gates/**` 判据本体改动
     （预判；若方案揭示连带 ⇒ 停点 1 呈列、越界即停报）；
  ④ 括注残余（P133 R-1 / R-8）**不在本片**、维持挂账（不代立片、不并
     入、仅指向）。
- 步骤链：0 → ① 方案书 → 停点 1（方案裁定）→ ②（必派，实现片有生产
  代码）→ ③ 事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审
  （按 §7.7 窗口口径判定，见「二」）→ ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩
  （暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 方案书（接线选型与实证依据：复用 P39/P40 DurableCostLedger vs 其它；
     结算条目回写点与幂等键；scope/Root 绑定选型；崩溃一致语义；
     `cost report --ledger` 读取面兼容；c6slot 证据条目是否新增；波及面
     判定（CONTRACTS/schema/INSTALLATION 是否连带）；验收断言清单；⑦
     锁定复核（本消息预设 = M 档行 1+4、实际取 1 终审 + 2 复审 + Neon
     Extra High 交叉 1，如实标注系用户裁定、不得作先例；用户可同轮另
     裁）；
  b 双语等价与守恒计划（报告对镜像 + numstat 对称 + G3(a.1)/G6-4/G4b
     规避）；
  c 波及面与文档同步清单（§七 全清单 + ADR-071 预登记位）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0）；
  e 轮次确认（② 必派 + 升级条款；GLM ×3；盲审判定）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实施出现 Medium+ 风险或触
  及门表/CONTRACTS/准则改动需求（越界，须停报转治理片）；② ⑤⑥⑦ 报
  Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽
  （例外 = 本消息预授权的 ② 升级条款，见「二」）；⑥ 主控连续漂移 ≥2 次
  （升 V4 Pro）；⑦ 方案被裁定为「不接线、维持现状」⇒ 本片降为登记型收
  口并如实申报。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（仅登记与复用，不代执行、不代裁）
- P135 §7 R-7-3 原文口径：terminal-intent 记录 + 结算条目内嵌 R/C
  recordHash + usage 严格解码构成审计面；本地结算面成立、真实付费面不成
  立；盘账本持久化另立议题（P135 §9 计费口径同源照录）；
- P39/P40 基础设施现状：`internal/tickets/durable_cost_ledger.go` +
  `durable_cost_lock_{windows,unix,shared}.go` + `durable_cost_fault.go`
  已实现且测试完备（P39 落地 C6、P40 补锁序守卫/Open 双参/Reclaim 收
  口），`OpenDurableCostLedger` 生产调用面 = 0（仅测试引用）——本片 = 接
  线而非重写；P39/P40 实现与测试为冻结件（除非方案书显式呈列并经停点 1
  裁定，否则零改动）；
- `schemas/cost-ledger.schema.json`（append-only；allocation/reservation/
  settlement 类型齐备）与 `internal/console/cost.go`（`cost report
  --ledger`）为既有读取面，零改动预判；
- P133 R-1（信任边界硬化）/ R-8（BYOK secret 键名对齐）维持挂账、本片
  不并入（v121 快照 §四「仅指向、不新造登记位」）；
- v121 快照冻结；v122 快照触发 = 本片后满 2 片时按 §13.3.2 另议；
  `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用（⑧c 不清除）；
  DR-24 观察中（再现同断言串仅如实登记）。

一 背景与判据输入（全部只读引用，磁盘为准）
1. v121 快照 §四/§六 `docs/t027/CHECKLIST_v121{,_EN}.md`（磁盘成本账本
   持久化候选已登记为下一项）；
2. P135 报告 `docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md` §7
   R-7-3 / §9 计费口径（缺口定义原文）+ P135 证据包
   `docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/
   03-precheck-r1.md`（cli.go:685-695 现状与「结算后未见回写」事实）；
3. P39 报告 `docs/validation/p39-durable-budget{,_EN}.md` + P40 报告
   `docs/validation/p40-lock-reaper{,_EN}.md`（DurableCostLedger 落地与
   补强先例）+ `docs/DEV_PLAN{,_EN}.md` P39 状态行（DEV_PLAN.md:167 区
   域）+ `internal/tickets/durable_cost_ledger.go` 及同目录 durable 系列
   （实现与测试现状）+ `schemas/cost-ledger.schema.json` +
   `internal/console/cost.go` / `runtime_agent.go`（结算与 ledger 路径现
   状）；
4. 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 §7.5（M 档行 1+4）
   §7.7（盲审窗口）§13.1（步骤 0）§13.3.2（快照节奏）§1.8.2
   （DEV_PLAN）；
5. CONTRACTS `docs/CONTRACTS{,_EN}.md`（cost-ledger schema 清单条目——
   零改动预判）；
6. `docs/ADR_REGISTER{,_EN}.md`（ADR max 70，下一可用编号 = ADR-071）；
   门表 `docs/validation/s1-exit{,_EN}.md`（零改动声明）+
   `docs/DEV_PLAN{,_EN}.md` P1.9 + 台账
   `docs/t027/REMAINING_SLICES{,_EN}.md`（P145 段现状）。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传递
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（全程一档；漂移安全阀见上）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（方案书 + 停点整改
  后复核；单案不双打；Sol 不出场 ① 位）；
  ② = prfrail-implementer + DeepSeek V4.1 Flash (deepseek) **必派**（实
  现片有生产代码）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；接线/幂等/崩溃一致事实核
  对）；
  ⑤ = deep-reasoner + V4 Pro 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = 按 §7.7 窗口口径由步骤 0 判定并回执申报（结算接线不直接触「所
  有权/停机/身份」三触发词 ⇒ 非必抽；若步骤 0 判定抽中或触及触发词 ⇒ 必
  抽 1、⑦ 前、不附清单、另计 +1、Codex 常规档）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max **额度行 = M 档
  1+4，实际预设取 1 终审 + 2 复审（第 2 次复审收窄输入）+ Gemini 4
  Neon (copilot) Extra High 交叉 1（§5.2 组合条款、双腿同环排期——P113
  教训；触计费语义 ⇒ 深度档，Codex/Carbon 不得单独承担；**如实标注「低
  于 M 档行 1+4 字面、系用户 2026-12-28 裁定（预算背景 = Copilot Max 已
  用 99% + 额外 0%）、不得作先例」**；用户可同轮另裁为 1+4）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3 实派（batch1 计费/结算语义与 schema 一致性、
  batch2 报告对双语镜像比对、batch3 台账/DEV_PLAN/ADR 一致性；未派如实
  登记）；
  探针 = 0。
- ② 整改角色临时升级授权（用户 2026-12-28 本消息预授权）：仅当 ⑦ 复审
  额度用尽（= 2 次复审已用完）且残余缺陷敞口较大且停点裁定需派 ② 时，
  ② 整改角色可由 Flash 临时升级为 DeepSeek V4 Pro——下不为例；须按
  ADR-061/063/064/065/066/067/068/069/070 先例登记 ADR（本片编号 =
  ADR-071）、回执如实标注、不得作为先例；其余角色与档位不变。
- K3.1 Pro 本片不派（红队位限高风险片）；任何启用须 §1.7.4 另授。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go
  vet` 对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试）；探针 0；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/build/vet/linux
  vet/`go test ./...` + `go vet -tags c6slot ./internal/console
  ./internal/adapters` + npm contracts（157）+ 双语六形状 + numstat 对称
  + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P145 段双语新增（候选转正全字段
  + 起跑登记）；R/D = 0 基线；临时件
  `tmp/P145-S2-COST-LEDGER-PERSISTENCE/`（⑧c 前只增不删）；三件落盘至证
  据包 `docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/`
  （00-briefing.md 本消息存档 + freedom-list.md + input-list.md）；OB-161
  六字段回执件逐次落盘至 `tmp/P145-*/06-dispatch-receipts/`（⑧a 归档进
  证据包）；DEV_PLAN P1.9 P145 行；ADR 顺延预告 = ADR-071（本片立项 +
  停点 1 裁定 + ② 升级条款如触发，比照 ADR-064/066/067/068/069/070 先
  例）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `7ce641b`；porcelain
  0；准则 v1.100；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed =
  步骤 0 实测值）；滚动窗口 v119=327 / v120=341 / v121=362（no-tail）；
  机械读数 ADR 70 / OB 167 / DR 24 / 顺延 33；P144 报告对 no-tail = 432
  / P143 = 378 / P142 = 509；c6slot 构建证据条目现状 = 3 条（P134
  request-completion + P139 launch-intent/terminal-intent）；sessbridge
  零改动；tmp 顶层 = `.gitkeep` + `gates-cache` +
  `P135-S2-REAL-DISPATCH-PILOT/`（工作集只读复用、⑧c 不清除）。

五 必读清单：同「一 判据输入」6 项 + v121 快照 §二（P144/P143/P142 事实
  包）。

六 执行要点（缺一退回）
- 接线方案先过 ①/⑤ 独立评审再落盘（协议先行纪律的同款）；**「目标」字
  段的可机械核验验收断言为硬要求**（缺任一即按结构缺陷判）；
- 复用 P39/P40 DurableCostLedger（生产调用面 0 → 本片首次接线）：P39/
  P40 实现与测试为冻结件，**零改动**（除非方案书显式呈列并经停点 1 裁
  定）；结算条目幂等（idempotencyKey）与崩溃一致语义以既有 commit 序列
  为唯一真值；失败矩阵以 P38/P39 设计件磁盘原文为准（CONTRACTS 无失败
  矩阵专章，勿凭空引用）；
- 零门表 / CONTRACTS / 准则 / INSTALLATION / schemas（38）/ fixtures
  （17）/ `tools/gates/**` 判据本体改动；SELFTEST 849/849 不变；判据本体
  SHA256 基线核对；
- c6slot 构建证据条目现状 = 3 条；本片若需新增证据条目 ⇒ 停点 1 呈列、
  用户裁定；
- P125–P144 报告对与证据包冻结不追改；tmp 工作集零改动；G4b/G6-4 规
  避；DR-24 观察中（再现同断言串仅如实登记）；探针 0；提交信息英文、
  `git add <具体文件>` 禁 `-A`。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷——本清单逐项覆盖）
- 必改：
  报告对 `docs/validation/p145-s2-cost-ledger-persistence{,_EN}.md`（双
  语镜像，含 §12 回填槽）；
  证据包 `docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/`
  （MANIFEST + SHA256SUMS 同轮）；
  台账 `docs/t027/REMAINING_SLICES{,_EN}.md`（P145 段候选转正 + 状态行 +
  完成记录）；
  `docs/DEV_PLAN{,_EN}.md` P1.9 追加 P145 条目（§1.8.2）；
  `docs/ADR_REGISTER{,_EN}.md` ADR-071（本片立项 + 停点 1 裁定 + ② 升级
  条款如触发，比照 ADR-064/066/067/068/069/070 先例）；
  `tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- 可能改（停点 1 呈列裁定，预判零改动）：
  `docs/CONTRACTS{,_EN}.md`（若方案触及结算/计费语义正文——cost-ledger
  现仅 schema 清单条目，预判零改动）；
  `schemas/` 与契约 fixtures（若方案需新条目类型/字段——预判复用既有
  allocation/reservation/settlement 零改动）；
  `docs/INSTALLATION{,_EN}.md`（若新增 CLI 旗标或默认路径行为——预判零
  改动）；
  `docs/OPERATIONS{,_EN}.md`（若成本操作/结算流程说明变化——`cost
  report --ledger` 兼容则零改动）。
- 不动（显式列全）：门表 `docs/validation/s1-exit{,_EN}.md`、准则
  `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.100 零改动）、`tools/gates/**`
  判据本体、`internal/**` 超出本片方案书范围的路径、v121 及更早快照
  （冻结）、P125–P144 报告对与证据包（冻结不追改）、README、
  ARCHITECTURE / BUSINESS_WORKFLOWS（ARCHITECTURE §4.1 既有
  DurableCostLedger 章节预判零改动——仅接线不改架构描述；若连带波及 ⇒
  停报）、SECURITY（若连带信任边界 ⇒ 停报）、DOCUMENTATION_PLAN{,_EN}
  （本片不动——v122 快照片届时更新指针）、S1_SUPPORT_MATRIX /
  RELEASE_NOTES（未到发布，不涉）、sessbridge、
  `tmp/P135-S2-REAL-DISPATCH-PILOT`（工作集只读复用）、.github（含
  copilot-instructions）。
- 预告：P133 R-1 / R-8 维持挂账（仅指向）；P145 闭环后 v122 快照触发条
  件 = 再满 2 片按 §13.3.2（须用户点名）。

八 边界：不改门表、不改准则、不改 CONTRACTS（越界停报）、不并入 P133
  R-1/R-8、不改 P39/P40 冻结件（除非停点 1 显式裁定）、不 commit/push
  （停于 ⑩ 报授权）、不做 gitee、全档不得加轮（② 升级条款为唯一例外且须
  ADR-071 登记）、不得自动代裁。

九 回执：首行 P145: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-28；
  理由 = P144 闭环 + v121 快照 §四/§六「磁盘成本账本持久化候选」+ P135
  停点 1 裁定「另立议题」+ 用户 2026-12-28 点名；依据 = 本起跑消息 +
  v121 快照 §四/§六 + P135 报告 §7 R-7-3 / §9 + P135 证据包 03-precheck
  + P39/P40 报告与 DEV_PLAN 状态行）；〇.5 承接照录；停点 1 五项候选回执
  （推荐 + 风险标注，含 ⑦ 锁定复核 + 盲审 §7.7 判定）；⑩ 报授权不提交
  （N commit + N push 同轮授权：主提交 + §11.2 回填（如发生；回填范围须
  含台账完成记录注记——P139/P140 教训）+ 台账补记（如 self-hash 无法并
  入回填，须在授权中显式声明），仅 origin SSH）。
