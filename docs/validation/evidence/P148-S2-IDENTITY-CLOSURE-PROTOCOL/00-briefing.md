# P148 S2-IDENTITY-CLOSURE-PROTOCOL 起跑消息存档（00-briefing）

- 归档时点：2026-12-29
- 归档人：主控（DeepSeek V4.1 Flash (deepseek)，Max 档）
- 性质：用户本轮起跑消息原文存档（只读件，不追改）

---

【P148 起跑消息 · 切片 S2-IDENTITY-CLOSURE-PROTOCOL（解锁链第一环 · 新协议
修订片（identity/closure 记录类，照 P137 体例）· 协议修订类 docs-only ·
中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——协议修订片
M 中高风险（触契约 + 身份语义），依据 = 2026-12-03 档位策略「中高风险片
（代码/契约/并发/真实候选类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控
全程 Flash、质量由 ①⑤⑦ 吸收」；V4 Pro 不出场主控位；唯一安全阀 = Flash
连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。本片 = P148，片名 =
S2-IDENTITY-CLOSURE-PROTOCOL，来源 = P147 停点 1 裁定选项 D 所立「解锁链
候选登记位」（台账 P147 段「解锁链候选登记（未启动，2026-12-29 送达）」：
解锁链 = 新协议修订（照 P137 体例）→ identity/closure 证据 → S-G8 复验 →
S-G1 重评）+ 用户 2026-12-29 点名「解锁链候选启动」（本消息即转正裁定与
起跑授权，启动第一环）。仓库硬规则见 .github/copilot-instructions.md，
本消息不重复、有冲突以准则为准。本消息自包含：引用带仓库相对路径，行号
仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P148；标识 S2-IDENTITY-CLOSURE-PROTOCOL；分级 [SLICE]；类型 = 协议
  修订（docs-only，② 预判不派、契约改动由主控承担——照 P137/P140 先例）；
  规模 M；中高风险（触 CONTRACTS 契约语义 + identity/closure 身份语义）。
- 目标：
  ① **协议修订方案书**：identity/closure 记录类纳入槽容器 / 发布点协议的
     修订案（呈列 A/B/C + 推荐 + 风险标注，供停点 1 裁定；照 P137 S1 槽
     容器扩展 + P140 G1 五名闭集 + P141 三门粒度重映射体例）；核心张力须
     逐条陈述：P136 机制 D（honest unresolved）、P139 统计分辨率（N=5 单
     格 0/5 的 95% 单侧上界约 45.1%、不得跨格跨类合并）、P142 判定式
     `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false——协议层如何表述
     identity/closure 的证据门槛与禁迁解除条件；
  ② 停点 1 裁定后契约落地（CONTRACTS CN/EN 对称；五名闭集句 / R2 兜底句
     / 附件 C 表头注记扩展适用（表体不改）逐字守恒）；
  ③ **可机械核验验收断言**（§1.2「目标」字段硬要求）：CONTRACTS CN/EN
     numstat 对称 + 改动行 SHA256 基线、零生产代码 / 解析器 / 门表 /
     准则 v1.100 / schemas（38）/ fixtures（17）/ `tools/gates/**` 判据
     本体改动、SELFTEST 849/849 不变、冻结件 SHA256 恒等；
  ④ 后续链节登记（identity/closure 证据生产片 + 解析器接线片 + S-G8 复验
     + S-G1 重评——台账候选登记位照录、本片不启动）；
  ⑤ 不宣称任何门解锁、门表 s1-exit 零改动。
- 步骤链：0 → ① 方案书 → 停点 1（修订案裁定）→ ② 契约落地（主控承担，
  docs-only）→ ③ 事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 →
  盲审（三触发词「身份」命中 ⇒ 必抽 1，见「二」）→ ⑦ → ⑧a → ⑨ → ⑧b
  → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 方案书（修订案 A/B/C + 推荐与风险标注 + 验收断言清单 + ⑦ 锁定复核
    （本消息预设见「二」）+ 盲审 §7.7 判定回执）；
  b 双语等价与守恒计划（报告对镜像 + CONTRACTS 守恒句 + numstat 对称 +
    G3(a.1)/G6-4/G4b 规避）；
  c 波及面与文档同步清单（§七 全清单 + ADR-074 预登记位）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0）；
  e 轮次确认（② 预判不派 + 升级条款；K3.1 双案对照裁定项（预设推荐启用
    、合规口径见「二」）；⑦ 低配复核（可同轮另裁 1+4 满额）；GLM ×3；
    盲审必抽 1）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案揭示 Medium+ 风险或触及门表
  / 准则改动需求（越界，须停报）；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清
  零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽（例外 = 本消息预授权的
  ② 升级条款，见「二」）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）；⑦ 方案被
  裁定为「维持禁迁、不修订」⇒ 本片降为登记型收口并如实申报。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（仅登记与复用，不代执行、不代裁）
- 台账 P147 段「解锁链候选登记（未启动，2026-12-29 送达）」原文口径：解
  锁链 = 新协议修订（照 P137 体例）→ identity/closure 证据 → S-G8 复验 →
  S-G1 重评；依赖 = 用户点名；输入 = P142 判定式 `S-G8-unlockable :=
  P1 ∧ P2 ∧ P3` = false + P143 S-G1 维持「不通过」建议 + P131 后重评 +
  v125 快照 §四门表；体例照 P137 候选段；不新造语义、不改冻结件——本片
  转正启动第一环，不改台账原文；
- P140 报告五名闭集与 identity/closure 独立门控恒拒原文；P141 报告三门粒
  度重映射与「identity/closure 恒 unproven 不联动」原文；
- P136 报告机制 D（honest unresolved）与 P139 报告统计分辨率口径——本片
  只读引用；
- P147 报告 §4.1（四条解锁路径盘点）与 §5（选项 D 裁定）——本片输入；
- 资产定位（磁盘为准）：`docs/CONTRACTS{,_EN}.md`（本片唯一必改生产面）、
  `docs/ADR_REGISTER{,_EN}.md`（ADR max 73，下一可用 = ADR-074）、台账
  `docs/t027/REMAINING_SLICES{,_EN}.md`（P148 段现状）；
- v126 快照闭环（HEAD = 步骤 0 实测值）；DR-24 观察中（再现同断言串仅如
  实登记）；tmp 顶层四件（`.gitkeep` + `gates-cache` +
  `P135-S2-REAL-DISPATCH-PILOT/` + `P133-S2-BYOK-ACL-ADMISSION/`，工作集
  只读复用、⑧c 不清除）。

一 背景与判据输入（全部只读引用，磁盘为准）
1. v126 快照 `docs/t027/CHECKLIST_v126{,_EN}.md` §四（门表八行 + 解锁链
   候选照录）、§五（观察项）、§六（待裁定）；
2. P147 报告 `docs/validation/p147-s1-strategic-direction{,_EN}.md` §4.1
   / §5（解锁路径盘点 + 选项 D 裁定原文）+ 台账 P147 段解锁链候选登记段；
3. P137 报告 `docs/validation/p137-s2-lt-durability-contract-amendment
   {,_EN}.md`（S1 槽容器扩展体例，identity/closure 禁迁原文）+ P140 报告
   `docs/validation/p140-s2-lt-durability-class-granularity-contract
   {,_EN}.md`（G1 五名闭集 + 独立门控恒拒）+ P141 报告
   `docs/validation/p141-s2-lt-durability-class-granularity-wiring
   {,_EN}.md`（三门粒度重映射）；
4. P136 报告 `docs/validation/p136-s2-launch-terminal-durability{,_EN}
   .md`（机制 D）+ P139 报告 `docs/validation/p139-s2-lt-durability-slot-
   evidence{,_EN}.md`（统计分辨率）+ P142 报告（判定式 false）；
5. 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 §7.5（M 档行 1+4）
   §7.7（盲审三触发词 = 所有权/停机/身份）§12.4 ⑬（盲审唯一权威口径）
   §13.1（步骤 0）§13.3.2（快照节奏）§1.8.2（DEV_PLAN）；
6. 契约 `docs/CONTRACTS{,_EN}.md`（本片唯一必改生产面；守恒句与附件 C 现
   状）+ `docs/ADR_REGISTER{,_EN}.md`（ADR max 73）+ 门表
   `docs/validation/s1-exit{,_EN}.md`（零改动声明）+ 台账。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传递
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) **Max**（全程一档；漂移安全阀见
  上；V4 Pro 不出场主控位）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 主 1+1（方案书 + 停点整
  改后复核；单案不双打）；**GPT-6.2 Sol 不出场 ① 位**（照 P138/P146 先
  例）；
  `Kimi K3.1 Pro (copilot)` ① 对照位 1 读 = **停点 1 e 候选裁定项**（本
  消息预设推荐启用；须用户停点 1 裁定确认后方可出场）。合规口径（若启
  用）：按 §1.7.4 五要素**新**临时授权 + OB-83 模板独立登记（OB 或
  ADR）；**OB-162 载明 P126 授权「不得作为先例」⇒ 本片不得以 P126 为先
  例、须作全新授权登记并如实标注「不得作先例、不入白名单」**；同类计数
  = ① 双案对照 v1.100 新窗口第 1 例（P126/P128 挂账条目已随 P129 销项、
  不计数；被突破条款 = §7.5 ① 行，§12.4 同类额度例外处置块口径）⇒ 未
  达 §1.7.4 ⑤ 阈值、临时授权可行；近期 P132/P133/P137/P138/P147 均裁定
  K3.1 Pro 不派（每片独立、不构成本片约束，仅如实提示）；
  ② = prfrail-implementer + DeepSeek V4.1 Flash (deepseek) **预判不派**
  （docs-only 契约改动由主控承担——照 P137/P140 先例；升级条款见下）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；CONTRACTS 改动逐条对称与守
  恒句事实核对）；
  ⑤ = deep-reasoner + V4 Pro 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = **必抽 1**（Codex 常规档，⑦ 前、不附清单）——本片触「身份」语
  义，§7.7 三触发词命中（§12.4 ⑬ 为 P135 起唯一权威口径；步骤 0 判定回
  执须逐词陈述，含是否联动「停机」触发词）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max **1 终审 + 2 复审
  + Gemini 4 Neon (copilot) Extra High 交叉 1**（§5.2 组合条款、双腿同环
  排期；触契约语义 ⇒ 深度档；本消息预设 = 用户转发即转正）；**如实标注
  ：低于 M 档行 1+4 字面（实际取 1+2 + Neon 交叉 1）、沿 P145/P146 同型
  低配（2026-12-28 裁定款）、不得作先例；停点 1 e 复核、用户可同轮另裁
  为 1+4 满额**；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3 实派（batch1 修订案与既有契约一致性、batch2 报
  告对双语镜像比对、batch3 台账/DEV_PLAN/ADR 一致性；未派如实登记）；
  探针 = 0。
- ② 整改角色临时升级授权（用户 2026-12-29 本消息预授权）：仅当 ⑦ 复审
  额度用尽（= 2 次复审已用完）且残余缺陷敞口较大且停点裁定需派 ② 时，
  ② 整改角色可由 Flash 临时升级为 DeepSeek V4 Pro——下不为例；须按
  ADR-061/063/064/065/066/067/068/069/070/071/072/073 先例登记 ADR
  （本片编号 = ADR-074）、回执如实标注、不得作为先例；其余角色与档位不
  变。
- `Kimi K3.1 Pro (copilot)` 仅 ① 对照位出场且须停点 1 裁定确认（见上）；
  任何额外启用须 §1.7.4 另授。

三 环境：Windows 本机；**不开 Ubuntu VM、不开网络代理**（`GOOS=linux go
vet` 对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试）；探针 0；
⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849/849 + gofmt/build/vet/linux
vet/`go test ./...` + contracts 4/4（`node --test`）+ 双语六形状 +
numstat 对称 + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P148 段双语新增（候选转正全字段
 + 起跑登记；解锁链候选段销项留 v127 快照处理，本片不改 v126 快照）；
  R/D = 0 基线；临时件 `tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/`（⑧c 前只
  增不删）；三件落盘至证据包
  `docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/`
  （00-briefing.md 本消息存档 + freedom-list.md + input-list.md）；OB-161
  六字段回执件逐次落盘至 `tmp/P148-*/06-dispatch-receipts/`（⑧a 归档进
  证据包）；DEV_PLAN P1.9 P148 行；ADR 顺延预告 = ADR-074（本片立项 +
  停点 1 裁定 + ② 升级条款 / K3.1 对照如触发，比照 ADR-061/063–073 先
  例）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = 步骤 0 实测值（当前
  `93e8630`）；porcelain 0（含 sessbridge）；准则 v1.100；SELFTEST 849/849；
  三作用域 TOTAL_FAIL=0（ci changed = 步骤 0 实测值）；滚动窗口 v124=401
  / v125=410 / v126=423（no-tail）；机械读数 ADR 73 / OB 167 / DR 24 /
  顺延 33；P147 报告对 no-tail = 195（带尾行 196）、P146 = 335、P145 =
  422；c6slot 证据 3 条；schemas 38 / fixtures 17；tmp 顶层四件（见 〇.5）。

五 必读清单：同「一 判据输入」6 项 + v126 快照 §二（P147 事实包）。

六 执行要点（缺一退回）
- 方案书先过 ①/⑤ 独立评审再落盘（协议先行纪律）；**「目标」字段的可机
  械核验验收断言为硬要求**（缺任一即按结构缺陷判）；
- 修订案最小化：只处理 identity/closure 记录类协议表述（槽容器 / 发布点
  / 证据门槛），不重开 P137/P140 已裁事项；五名闭集句 / R2 兜底句 / 附件
  C 表体逐字守恒为硬断言；
- 零生产代码 / 解析器 / 门表 / 准则 v1.100 / schemas（38）/ fixtures
  （17）/ `tools/gates/**` 判据本体改动；SELFTEST 849/849 不变；冻结件
  SHA256 恒等；
- P125–P147 报告对与证据包冻结不追改；tmp 工作集零改动；G4b/G6-4 规避；
  DR-24 观察中（再现同断言串仅如实登记）；探针 0；提交信息英文、`git
  add <具体文件>` 禁 `-A`。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷——本清单逐项覆盖）
- 必改：
  报告对 `docs/validation/p148-s2-identity-closure-protocol{,_EN}.md`
  （双语镜像，含 §12 回填槽）；
  证据包 `docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/`
  （MANIFEST + SHA256SUMS 同轮）；
  契约 `docs/CONTRACTS{,_EN}.md`（停点 1 裁定后的修订案本体，CN/EN 对称
  + 守恒句）；
  台账 `docs/t027/REMAINING_SLICES{,_EN}.md`（P148 段候选转正 + 状态行 +
  完成记录；解锁链候选段更新为「第一环已启动」）；
  `docs/DEV_PLAN{,_EN}.md` P1.9 追加 P148 条目（§1.8.2）；
  `docs/ADR_REGISTER{,_EN}.md` ADR-074（本片立项 + 停点 1 裁定 + ② 升级
  条款 / K3.1 对照如触发，比照 ADR-061/063–073 先例）；
  `tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- 可能改（停点 1 呈列裁定，预判零改动）：
  `docs/DELIVERY_DIRECTIVE{,_EN}.md`（若修订触准则语义——预判零改动）；
  `docs/validation/s1-exit{,_EN}.md` 门表（预判零改动、越界停报）；
  `docs/INSTALLATION{,_EN}.md` / `docs/OPERATIONS{,_EN}.md` /
  `docs/SECURITY{,_EN}.md` / `docs/PRODUCT_REQUIREMENTS{,_EN}.md`（预判
  零改动）；
  `docs/ARCHITECTURE{,_EN}.md` / `docs/BUSINESS_WORKFLOWS{,_EN}.md`
  （若裁定连带架构/流程语义 ⇒ 停报）。
- 不动（显式列全）：准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.100 零改
  动）、门表、`tools/gates/**` 判据本体、`internal/**` 全部、schemas（38）
  / fixtures（17）、P36 与 v126 及更早快照（冻结）、P125–P147 报告对与证
  据包（冻结不追改）、README、DOCUMENTATION_PLAN{,_EN}（本片不动——v127
  快照届时更新指针）、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、
  tmp 工作集（只读复用）、.github（含 copilot-instructions）。
- 预告：本片闭环后解锁链剩余环（identity/closure 证据生产片 → 解析器接
  线片 → S-G8 复验 → S-G1 重评）在台账登记位照录、不启动；§13.3.2
  「队列变化」触发 v127 快照（须用户点名）。

八 边界：不改门表、不改准则、不改 P36（越界停报）；CONTRACTS 只改停点 1
  裁定授权的修订案；不追改冻结件（SHA256 恒等）；不 commit/push（停于 ⑩
  报授权）；不做 gitee；全档不得加轮（② 升级条款为唯一例外且须 ADR-074
  登记）；不得自动代裁。

九 回执：首行 P148: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-29；
  理由 = P147 选项 D 所立「解锁链候选登记位」转正启动第一环（新协议修订
  片，照 P137 体例）+ 用户 2026-12-29 点名；依据 = 本起跑消息 + v126 快照
  §四 + P147 报告 §4.1/§5 + 台账解锁链候选登记段 + P137/P140/P141/P136/
  P139 报告）；〇.5 承接照录；停点 1 五项候选回执（推荐 + 风险标注，含 ⑦
  锁定复核 + K3.1 对照裁定项 + 盲审判定）；⑩ 报授权不提交（N commit +
  N push 同轮授权：主提交 + §11.2 回填（如发生；回填范围须含台账完成记
  录注记——P139/P140 教训）+ 台账补记（如 self-hash 无法并入回填，须在授
  权中显式声明），仅 origin SSH）。
