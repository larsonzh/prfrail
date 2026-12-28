【P146 起跑消息 · 切片 S2-P133-RESIDUAL-CLOSEOUT（P133 残余收口 · 安全域
实现 + 收口混合 · 中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩
不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——安全域实现
片 M 中高风险，依据 = 2026-12-03 档位策略「中高风险片（代码/契约/并发/
真实候选类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控全程 Flash，质量
由 ①⑤⑦ 吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4
Pro）。本片 = P146，片名 = S2-P133-RESIDUAL-CLOSEOUT，来源 = v121/v122
快照 §四/层 3「P133 R-1 / R-8 记录在案指向、仅指向、不新造登记位」+ 用户
2026-12-28 点名转正（本消息即转正裁定与起跑授权，新造登记位）。仓库硬规
则见 .github/copilot-instructions.md，本消息不重复、有冲突以准则为准。
本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P146；标识 S2-P133-RESIDUAL-CLOSEOUT；分级 [SLICE]；类型 = 安全
  域实现 + 收口混合（② 必派）；规模 M；中高风险（触信任边界 / 身份语义）。
- 目标：
  ① **R-1 信任边界硬化**：`tools/agent-probe/s2-acl/Set-P133AdmissionState
     .ps1` 的 witness/state 来源可被普通调用方伪造、setter 不独立验证提升
     或受管令牌绑定（P133 报告 §7 R-1，⑥ r3 High Residual）——本片闭合该
     缺口；硬化方案选型 = 停点 1（预推荐：PS setter 侧增加提升/受管令牌
     绑定校验 + `internal/adapters/p133_admission_proof_windows_test.go`
     witness 加固钉，生产 Go 读取面零或极小改动；选型须呈列 A 仅 PS 侧 /
     B 仅生产侧 / C 双侧三案与风险标注）；
  ② **R-8 键名对齐收口**：`COPILOT_MODEL` 键名差异（P133 报告 §7 R-8 发
     现项）对齐判定——对齐工具/文档侧键名 vs 维持并登记销项（方案书呈列
     证据后推荐）；`runRoot` 不校验口径（P135 报告 §7 R-7-4 并入，C1 卷
     前提走 kernel32 探针）维持并登记，不新写校验；
  ③ **可机械核验的验收断言**（§7.5 修订触发段同款硬要求：本片 §1.2「目
     标」字段必须写明可机械核验断言）——如「PS setter 在非提升/非受管令
     牌下拒绝写入并输出既有拒绝串、提升令牌成功面守恒、既有
     `p133_admission_proof_windows_test.go` 断言全绿 + 新增伪造防护断言、
     SELFTEST 849/849 不变、schemas（38）/fixtures（17）/门表/CONTRACTS/
     准则 v1.100 零改动、P133 冻结报告对与证据包 SHA256 恒等」；
  ④ 零门表 / CONTRACTS / 准则 / INSTALLATION / schemas / fixtures（157
     为 npm fixtureCount 口径）/ `tools/gates/**` 判据本体改动（预判；若
     方案揭示连带 ⇒ 停点 1 呈列、越界即停报）；
  ⑤ P133 冻结报告对与证据包零改动（仅引用 §7 为输入，不追改历史）。
- 步骤链：0 → ① 方案书 → 停点 1（方案裁定）→ ②（必派，安全域实现）→
  ③ 事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审（§7.7
  窗口口径判定，见「二」）→ ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 方案书（R-1 硬化三案选型与实证依据 + R-8 对齐判定与推荐 + 验收断言
    清单 + ⑦ 锁定复核（本消息预设 = M 档行 1+4、实际取 1 终审 + 2 复审
    + Neon Extra High 交叉 1，如实标注系用户裁定、不得作先例；用户可同
    轮另裁）+ 盲审 §7.7 判定）；
  b 双语等价与守恒计划（报告对镜像 + numstat 对称 + G3(a.1)/G6-4/G4b
    规避）；
  c 波及面与文档同步清单（§七 全清单 + ADR-072 预登记位）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0）；
  e 轮次确认（② 必派 + 升级条款；GLM ×3；盲审判定；K3.1 不派确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实施出现 Medium+ 风险或触
  及门表/CONTRACTS/准则改动需求（越界，须停报转治理片）；② ⑤⑥⑦ 报
  Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽
  （例外 = 本消息预授权的 ② 升级条款，见「二」）；⑥ 主控连续漂移 ≥2 次
  （升 V4 Pro）；⑦ 方案被裁定为「R-1 维持 RESIDUAL、R-8 维持登记」⇒
  本片降为登记型收口并如实申报。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（仅登记与复用，不代执行、不代裁）
- P133 报告 §7 R-1 原文口径：witness/state 来源可被普通调用方伪造；
  setter 不独立验证提升或受管令牌绑定（记录在案：用户 A′ 裁定 RESIDUAL；
  operator 为受信执行方；正式状态写入面限提升；跨模型分歧保留在更严
  侧）——本片转正该残余为实现项，不改 P133 报告原文；
- P133 报告 §7 R-8 原文口径：BYOK secret 腿五键由用户验证；
  `COPILOT_MODEL` 键名差异为发现项（记录在案：用户执行；本片不改生产代
  码；秘密值不入库）——本片做对齐判定与登记销项；
- P135 报告 §7 R-7-4 原文口径：准入状态 `runRoot` 指向已删 P133 目录、
  维持不校验（C1 卷前提走 kernel32 探针）；并入 P133 §7 R-8 键名对齐候
  选——本片维持并登记；
- 资产定位（磁盘为准）：`tools/agent-probe/s2-acl/Set-P133AdmissionState
  .ps1` + `internal/adapters/p133_admission_proof_windows_test.go`；
- P145 闭环（磁盘成本账本持久化接线、ADR-071）；v122 快照闭环（378 行）；
  v123 快照触发 = 本片闭环构成「队列变化」时按 §13.3.2（须用户点名）；
  DR-24 观察中（再现同断言串仅如实登记）；`tmp/P135-S2-REAL-DISPATCH-
  PILOT/` 工作集只读复用（⑧c 不清除）。

一 背景与判据输入（全部只读引用，磁盘为准）
1. v122 快照 `docs/t027/CHECKLIST_v122{,_EN}.md` §四/层 3（P133 R-1/R-8
   仅指向登记位——本片转正销项）；
2. P133 报告 `docs/validation/p133-s2-byok-acl-admission{,_EN}.md` §7
   R-1/R-8（残余原文）与 §3.3（声明性持久状态）；
3. P135 报告 `docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md` §7
   R-7-4（runRoot 口径）；
4. 资产现状：`tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` +
   `internal/adapters/p133_admission_proof_windows_test.go` +
   `internal/console/agent_runner_admission_state.go`（读取面，预判零改
   动）；
5. 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 §7.5（M 档行 1+4）
   §7.7（盲审窗口；三触发词 = 所有权/停机/身份）§13.1（步骤 0）§13.3.2
   （快照节奏）§1.8.2（DEV_PLAN）；
6. `docs/ADR_REGISTER{,_EN}.md`（ADR max 71，下一可用编号 = ADR-072）；
   门表 `docs/validation/s1-exit{,_EN}.md`（零改动声明）+ `docs/DEV_PLAN
   {,_EN}.md` P1.9 + 台账 `docs/t027/REMAINING_SLICES{,_EN}.md`（P146
   段现状）。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传递
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max（全程一档；漂移安全阀见上）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（方案书 + 停点整改
  后复核；单案不双打；Sol 不出场 ① 位）；
  ② = prfrail-implementer + DeepSeek V4.1 Flash (deepseek) **必派**（安
  全域实现）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；令牌绑定/拒绝串/守恒事实核
  对）；
  ⑤ = deep-reasoner + V4 Pro 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = **步骤 0 按 §7.7 窗口口径严格判定并回执申报**——本片 setter 验
  证提升/受管令牌绑定属「身份」语义，**预判命中三触发词 ⇒ 必抽 1**（⑦
  前、不附清单、另计 +1、Codex 常规档）；若步骤 0 判定不命中须逐词陈述
  理由（§12.4 ⑬ 为 P135 起唯一权威口径）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max **额度行 = M 档
  1+4，实际预设取 1 终审 + 2 复审（第 2 次复审收窄输入）+ Gemini 4
  Neon (copilot) Extra High 交叉 1（§5.2 组合条款、双腿同环排期——P113
  教训；触信任边界/身份语义 ⇒ 深度档，Codex/Carbon 不得单独承担；
  **如实标注「低于 M 档行 1+4 字面、系用户 2026-12-28 裁定（预算背景 =
  Copilot Max 已用 99% + 额外 0%）、不得作先例」**；用户可同轮另裁为
  1+4）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3 实派（batch1 令牌绑定/拒绝串/schema 一致性、
  batch2 报告对双语镜像比对、batch3 台账/DEV_PLAN/ADR 一致性；未派如实
  登记）；
  探针 = 0。
- ② 整改角色临时升级授权（用户 2026-12-28 本消息预授权）：仅当 ⑦ 复审
  额度用尽（= 2 次复审已用完）且残余缺陷敞口较大且停点裁定需派 ② 时，
  ② 整改角色可由 Flash 临时升级为 DeepSeek V4 Pro——下不为例；须按
  ADR-061/063/064/065/066/067/068/069/070/071 先例登记 ADR（本片编号 =
  ADR-072）、回执如实标注、不得作为先例；其余角色与档位不变。
- K3.1 Pro 本片不派（红队位限高风险片；本片 M 中高风险；若 ① 方案书揭
  示令牌伪造攻击面扩大、须升高风险档 ⇒ 停报另行裁定）；任何启用须
  §1.7.4 另授。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go
vet` 对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试）；探针 0；
  ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/build/vet/linux
  vet/`go test ./...` + `go vet -tags c6slot ./internal/console
  ./internal/adapters` + npm contracts（157）+ 双语六形状 + numstat 对称
  + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P146 段双语新增（候选转正全字段
  + 起跑登记；v122 快照层 3 括注「P133 R-1 与 R-8」的销项留 v123 快照处
  理，本片不改 v122 快照）；R/D = 0 基线；临时件
  `tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/`（⑧c 前只增不删）；三件落盘至证
  据包 `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/`
  （00-briefing.md 本消息存档 + freedom-list.md + input-list.md）；OB-161
  六字段回执件逐次落盘至 `tmp/P146-*/06-dispatch-receipts/`（⑧a 归档进
  证据包）；DEV_PLAN P1.9 P146 行；ADR 顺延预告 = ADR-072（本片立项 +
  停点 1 裁定 + ② 升级条款如触发，比照 ADR-064/066/067/068/069/070/071
  先例）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `b9ad665`；porcelain
  0；准则 v1.100；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed =
  步骤 0 实测值）；滚动窗口 v120=341 / v121=362 / v122=378（no-tail）；
  机械读数 ADR 71 / OB 167 / DR 24 / 顺延 33；P145 报告对 no-tail = 422
  （带尾行 423）；c6slot 构建证据条目 = 3 条；sessbridge 零改动；tmp 顶层
  = `.gitkeep` + `gates-cache` + `P135-S2-REAL-DISPATCH-PILOT/`（工作集
  只读复用、⑧c 不清除）。

五 必读清单：同「一 判据输入」6 项 + v122 快照 §二（P145 事实包）。

六 执行要点（缺一退回）
- 硬化方案先过 ①/⑤ 独立评审再落盘（协议先行纪律的同款）；**「目标」字
  段的可机械核验验收断言为硬要求**（缺任一即按结构缺陷判）；
- R-1 硬化最小化原则：只闭合「伪造防护 + 令牌绑定验证」缺口，不重构
  P133 既定形态（状态文件严格校验 + current 短路零读 + 句柄绑定保持逐
  字节语义）；既有拒绝串逐字守恒；
- R-8 对齐判定以证据为准：不得以「对齐」为由改动任何冻结件（P133 报告
  对/证据包 SHA256 恒等为硬断言）；runRoot 维持不校验并登记；
- 零门表 / CONTRACTS / 准则 v1.100 / INSTALLATION / schemas（38）/
  fixtures（17）/ `tools/gates/**` 判据本体改动；SELFTEST 849/849 不变；
  判据本体 SHA256 基线核对；
- P125–P145 报告对与证据包冻结不追改；tmp 工作集零改动；G4b/G6-4 规
  避；DR-24 观察中（再现同断言串仅如实登记）；探针 0；提交信息英文、
  `git add <具体文件>` 禁 `-A`。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷——本清单逐项覆盖）
- 必改：
  报告对 `docs/validation/p146-s2-p133-residual-closeout{,_EN}.md`（双语
  镜像，含 §12 回填槽）；
  证据包 `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/`
  （MANIFEST + SHA256SUMS 同轮）；
  台账 `docs/t027/REMAINING_SLICES{,_EN}.md`（P146 段候选转正 + 状态行 +
  完成记录）；
  `docs/DEV_PLAN{,_EN}.md` P1.9 追加 P146 条目（§1.8.2）；
  `docs/ADR_REGISTER{,_EN}.md` ADR-072（本片立项 + 停点 1 裁定 + ② 升级
  条款如触发，比照 ADR-064/066/067/068/069/070/071 先例）；
  `tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- 可能改（停点 1 呈列裁定，预判零改动）：
  `docs/CONTRACTS{,_EN}.md`（若方案触及准入/令牌绑定语义——P133 已在准
  入叙述段、预判零改动）；
  `docs/INSTALLATION{,_EN}.md`（若新增 setter 使用说明——预判零改动）；
  `docs/OPERATIONS{,_EN}.md`（若操作流程变化——预判零改动）；
  `docs/SECURITY{,_EN}.md`（若信任边界模型描述变化——R-1 硬化不改变既
  有信任边界模型、预判零改动；**若连带信任边界 ⇒ 停报**）。
- 不动（显式列全）：门表 `docs/validation/s1-exit{,_EN}.md`、准则
  `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.100 零改动）、`tools/gates/**`
  判据本体、`internal/**` 超出本片方案书范围的路径、P133 冻结报告对与
  证据包（SHA256 恒等硬断言）、v122 及更早快照（冻结）、P125–P145 报告
  对与证据包（冻结不追改）、README、ARCHITECTURE / BUSINESS_WORKFLOWS
  （若连带波及 ⇒ 停报）、DOCUMENTATION_PLAN{,_EN}（本片不动——v123 快
  照片届时更新指针）、S1_SUPPORT_MATRIX / RELEASE_NOTES（未到发布，不
  涉）、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT`（工作集只读复
  用）、.github（含 copilot-instructions）。
- 预告：P146 闭环后 = 层 3 括注残余（P133 R-1/R-8）销项、队列完全清
  空；§13.3.2「队列变化」触发 v123 快照（须用户点名）。

八 边界：不改门表、不改准则、不改 CONTRACTS（越界停报）、不追改 P133
  冻结报告/证据包（SHA256 恒等）、不扩范围到 R-2–R-7 / R-9 / R-10（均
  已登记处置、不在本片）、不 commit/push（停于 ⑩ 报授权）、不做 gitee、
  全档不得加轮（② 升级条款为唯一例外且须 ADR-072 登记）、不得自动代裁。

九 回执：首行 P146: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-28；
  理由 = v121/v122 快照「P133 R-1 / R-8 记录在案指向」转正（新造登记位
  裁定）+ 用户 2026-12-28 点名；依据 = 本起跑消息 + v122 快照 §四/层 3
  + P133 报告 §7 R-1/R-8 + P135 报告 §7 R-7-4 + 资产现状）；〇.5 承接照
  录；停点 1 五项候选回执（推荐 + 风险标注，含 ⑦ 锁定复核 + 盲审 §7.7
  判定）；⑩ 报授权不提交（N commit + N push 同轮授权：主提交 + §11.2
  回填（如发生；回填范围须含台账完成记录注记——P139/P140 教训）+ 台账
  补记（如 self-hash 无法并入回填，须在授权中显式声明），仅 origin
  SSH）。
