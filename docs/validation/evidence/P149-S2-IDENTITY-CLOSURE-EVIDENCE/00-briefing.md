# P149 S2-IDENTITY-CLOSURE-EVIDENCE 起跑消息存档（00-briefing）

- 归档时点：2027-01-02
- 归档人：主控（DeepSeek V4.1 Flash (deepseek)，Max 档）
- 性质：用户本轮起跑消息原文存档（只读件，不追改）

---

【P149 起跑消息 · 切片 S2-IDENTITY-CLOSURE-EVIDENCE（解锁链第二环 ·
identity/closure 槽证据生产 · 实现/验证类 · M-L 高风险 · 停点 1 真实停点 +
裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，Max 档——M-L 高风险
实现/验证片（真实子进程 kill = 机器状态与停机语义 + 取证装置），依据 =
2026-12-03 档位策略「中高风险片（代码/契约/并发/真实候选类）⇒ 全程 Max」
+ 2026-12-15 主控选型策略「主控全程 Flash、质量由 ①⑤⑦ 吸收」；V4 Pro
不出场主控位；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。
本片 = P149，片名 = S2-IDENTITY-CLOSURE-EVIDENCE，来源 = 台账解锁链候选
登记位「第一环已启动（P148）」（剩余四环第二环 = identity/closure 证据生
产）+ 用户 2027-01-02 点名（本消息即转正裁定与起跑授权）。仓库硬规则见
.github/copilot-instructions.md，本消息不重复、有冲突以准则为准。本消息
自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P149；标识 S2-IDENTITY-CLOSURE-EVIDENCE；分级 [SLICE]；类型 = 实现
  /验证类（证据生产，照 P139 L/T 槽取证体例）；规模 M-L；高风险（真实子
  进程 kill 注入 = 机器状态与停机语义 / 身份语义 / 深水轮）。
- 目标：
  ① **证据方案书**：`launch-identity` / `terminal-closure` 两类槽取证方案
     （五切点 × 每类 N=5 矩阵、三要件 (a)(b)(c) 映射、区分力门负/正对照、
     机制证据（marker trace + 实际令牌）、载荷口径、premise 冻结、统计分
     辨率 45.1% 照录、独立复算器设计）；呈列 + 推荐 + 风险标注，供停点 1
     裁定（照 P139 `01-proposal-r1.md` 体例）；
  ② 停点 1 裁定后证据装置与实现（native 测试 `//go:build p149native &&
     windows && c6slot` + `tools/p149-rig/` 四脚本：矩阵驱动 / 独立复算器
     / 证据归档 / 装置自测）；
  ③ 独立复算与三态判定（verdict 不读自证、双 shell 复算一致、corruption
     fail-closed）；
  ④ 后续链节登记（P150 解析器接线片 + P151 S-G8 复验 + P152 S-G1 重评
     ——台账登记位照录、本片不启动）；
  ⑤ **只取证不接线**（P148 选项 A 已把两类迁入 C6 预建槽容器，本片对两
     类槽取证；生产解析器 / 判定面零改动、identity/closure 恒 unproven、
     不宣称任何门解锁、门表 s1-exit 零改动）。
- 步骤链：0 → ① 证据方案书 → 停点 1（方案裁定）→ ② 证据装置与实现（必
  派）→ ③ 契约事实核对（必派 ≥1，G7-g）→ ④ 主控集成 → ⑤ 1+1 → ⑥ ≤3
  必做 → 盲审（必抽 1，见「二」）→ ⑦ Sol 1+4 + Neon 交叉 1（同环）→
  （停点 r5：⑦ 用尽后仍余 Medium+ ⇒ 按 P139 r5 先例停报用户裁定）→ ⑧a
  → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 证据方案书（五切点矩阵 + 三要件映射 + 区分力门 + 载荷冻结口径 +
    premise 冻结 + ⑦ 锁定复核 + 盲审 §7.7 判定回执）；
  b 双语等价与守恒计划（报告对镜像；rig 脚本与注释全英文；G4b/G6-4 规避
    + 载荷 SHA-256 基线）；
  c 波及面与文档同步清单（§七全清单 + ADR-075 预登记位）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0）；
  e 轮次确认（① 1+1；② 必派 + 升级条款；⑦ 1+4 字面满额；GLM ×3；盲审
    必抽 1）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案揭示 Medium+ 风险或触及
  CONTRACTS / 门表 / 准则改动需求（越界，须停报）；② ⑤⑥⑦ 报 Medium+
  且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽（例外 =
  本消息预授权的 ② 升级条款，见「二」）；⑥ 主控连续漂移 ≥2 次（升 V4
  Pro）；⑦ 取证揭示结构性不可行（如区分力门在身份/终局载荷上不可建立）
  ⇒ 停报转协议片 / 登记型收口并如实申报。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（仅登记与复用，不代执行、不代裁）
- 台账解锁链候选登记段「第一环已启动（P148）」+ 剩余四环口径（identity/
  closure 证据生产 → 解析器接线 → S-G8 复验 → S-G1 重评；依赖 = 用户点
  名；本片转正启动第二环，不改台账原文、尾部追加注记）；
- P148 方案书 §6 四链节候选参照名（`S2-IDENTITY-CLOSURE-EVIDENCE` /
  `S2-IDENTITY-CLOSURE-WIRING` / `S2-SG8-REVALIDATION-4` /
  `S2-SG1-REASSESSMENT-2`）；P148 移交项 = RA-2 旧 plain 文件槽化迁移口
  径与 `runtime_agent.go:148→:181` 陈旧引用（P150 接线片处理、本片只登
  记不执行）；
- P139 取证体例（前提 P、三要件、载荷冻结、45.1%、H-1-A 只取证不接线、
  rig 四脚本、⑥⑦ 链）——本片逐项沿用；P139 冻结 rig 与证据零改动；
- P148 契约修订结果（六槽 / requestId；identity 槽
  `launches/identity.<launchId>.jsonl`（launchId = `launch-<requestId>`
  派生 + `ValidID`）；closure 槽 `terminals/terminal-closure.<requestId>
  .jsonl`；附件 C 五类槽各自独立复算）——本片取证输入；
- P140 五名闭集 + 独立门控恒拒；P141 三门粒度重映射 + identity/closure
  恒 unproven 不联动；P136 机制 D；P142 判定式 false——只读引用；
- v127 快照闭环（HEAD = 步骤 0 实测值）；DR-24 观察中（再现同断言串仅如
  实登记）；tmp 顶层四件（`.gitkeep` + `gates-cache` +
  `P135-S2-REAL-DISPATCH-PILOT/` + `P133-S2-BYOK-ACL-ADMISSION/`，工作集
  只读复用、⑧c 不清除）。

一 背景与判据输入（全部只读引用，磁盘为准）
1. v127 快照 `docs/t027/CHECKLIST_v127{,_EN}.md` §四（解锁链「第一环已启
   动」+ 剩余四环照录）、§五、§六；
2. P139 报告 `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}
   .md`（L/T 槽取证体例：前提 P、三要件、区分力门、载荷冻结、rig 四脚
   本、审查链 ⑦ 1+4 + Neon、停点 r5 先例）+ P139 证据包
   `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（冻结、
   只读引用）；
3. P148 报告 `docs/validation/p148-s2-identity-closure-protocol{,_EN}.md`
   （选项 A 契约修订结果）与方案书 §6 四链节登记；台账 P148 段完成记录
   （RA-2 / 陈旧引用移交接线片）；
4. P140 报告（G1 五名闭集）/ P141 报告（三门粒度）/ P136 报告（机制 D）/
   P142 报告（判定式 false）——只读引用；
5. 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 §7.5（高风险行 1+4）
   §7.7（盲审三触发词）§12.4 ⑬ §13.1（步骤 0）§1.8.2（DEV_PLAN）§5.2
   （深度档组合条款）；
6. 契约 `docs/CONTRACTS{,_EN}.md`（P148 修订后六槽/附件 C 五类槽——本片
   只读取证输入、零改动）+ 门表 `docs/validation/s1-exit{,_EN}.md` + 台账。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传递
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) **Max**（全程一档；漂移安全阀见
  上；V4 Pro 不出场主控位）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) **1+1**（证据方案书 +
  停点整改后复核；单案不双打；GPT-6.2 Sol 不出场 ① 位；Kimi K3.1 Pro
  不派——§1.7.4「模型名单扩列」已 2 例（OB-162/OB-164）、再扩列即达 ⑤
  阈值须立项 §2.2 修订片，照 P148 e-1 裁定）；
  ② = prfrail-implementer + DeepSeek V4.1 Flash (deepseek) **必派**（证
  据装置：native 测试 + rig 四脚本；升级条款见下）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g；矩阵数字与判定独立核对）；
  ⑤ = deep-reasoner + V4 Pro 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = **必抽 1**（Codex 常规档，⑦ 前、不附清单、另计 +1）——本片触
  「停机」语义（真实子进程 kill / 进程回收）且涉「身份」记录类证据；
  步骤 0 逐词判定回执（§12.4 ⑬ 为 P135 起唯一权威口径）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max **高风险 1+4 字面
  满额**（1 终审 + 4 复审；按 §7.5 高风险行字面：v1.35 起第 3 次复审只
  核上一轮 Medium+ 的闭合路径、v1.98 起第 4 次复审只核第 3 次复审
  Medium+ 的闭合路径（修复 diff + 前轮发现 + 机械读数），不得重审全文；
  档位启动前一次性设定、不得中途升档）+ Gemini 4 Neon (copilot) Extra
  High 交叉 1（§5.2 组合条款、双腿同环排期；本片触真实 kill / 机器状态 /
  并发语义 = 深水轮 ⇒ Neon 必配（§5.2 适用域排除句）；本消息 = 用户同轮
  授权 Max 取档）；**不低配**（照 P139 先例 1+4 字面）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3 实派（batch1 证据矩阵与数字核对、batch2 报告对
  双语镜像比对、batch3 台账/DEV_PLAN/ADR 一致性；未派如实登记）；
  探针 = 0。
- ② 整改角色临时升级授权（用户 2027-01-02 本消息预授权）：仅当 ⑦ 复审
  额度用尽（= 4 次复审已用完）且残余缺陷敞口较大且停点裁定需派 ② 时，
  ② 整改角色可由 Flash 临时升级为 DeepSeek V4 Pro——下不为例；须按
  ADR-061/063/064/065/066/067/068/069/070/071/072/073/074 先例登记 ADR
  （本片编号 = ADR-075）、回执如实标注、不得作为先例；其余角色与档位不
  变。

三 环境：Windows 本机；**不开 Ubuntu VM、不开网络代理**（取证前提 P =
  Windows 本机 + 本地固定 NTFS 卷；`GOOS=linux go vet` 对向覆盖编译面，CI
  ubuntu 腿（含 Race 腿）补真实测试）；探针 0；⑨ = 三作用域 TOTAL_FAIL=0
  + SELFTEST 849/849 + gofmt/build/vet/linux vet/`go test ./...` +
  contracts 4/4（`node --test`）+ 双语六形状 + numstat 对称 + G4b
  unknown=[] + G6-4 零命中。

四 步骤 0 必做（§13.1）：锚点核对；台账 P149 段双语新增（候选转正全字段
  + 起跑登记；解锁链段尾部追加「第二环已启动（P149）」注记）；R/D = 0 基
  线；临时件 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（⑧c 前只增不删）；
  三件落盘至证据包 `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-
  EVIDENCE/`（00-briefing.md + freedom-list.md + input-list.md）；OB-161
  六字段回执件逐次落盘至 `tmp/P149-*/06-dispatch-receipts/`（⑧a 归档进
  证据包）；DEV_PLAN P1.9 P149 行；ADR 顺延预告 = ADR-075（本片立项 + 停
  点 1 裁定 + ② 升级条款如触发，比照 ADR-061/063–074 先例）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = 步骤 0 实测值（当前
  `23b158e`）；porcelain 0（含 sessbridge）；准则 v1.100；SELFTEST 849/849；
  三作用域 TOTAL_FAIL=0（ci changed = 步骤 0 实测值）；滚动窗口 v125=410
  / v126=423 / v127=437（no-tail）；机械读数 ADR 74 / OB 167 / DR 24 /
  顺延 33；P148 报告对 no-tail = 360（带尾行 361）、P147 = 195、P146 =
  335、P145 = 422；c6slot 证据 3 条；schemas 38 / fixtures 17；tmp 顶层
  四件（见 〇.5）。

五 必读清单：同「一 判据输入」6 项 + v127 快照 §二（P148 事实包）+
  P139 报告 §1–§6（取证口径与结论句式）。

六 执行要点（缺一退回）
- 方案书先过 ① 评审再落盘；**「目标」字段的可机械核验验收断言为硬要
  求**（缺任一即按结构缺陷判）；
- 取证纪律（照 P139）：前提 P 逐字照录（六槽激活 = P148 扩展后口径；注入
  = 真实子进程 kill（`TerminateProcess`、页缓存保留、非断电）、每格
  N=5）；两类记录**各自独立矩阵、互不外推**（既有「记录类互不外推、非槽
  路径观测不得折抵槽取证」句）；载荷按本片实测冻结（不得沿用 P139 L/T
  632/2312 口径——identity/closure 载荷须本片实测并 SHA-256 入
  premise）；45.1% 统计分辨率照录；三态口径照 CONTRACTS 既有句；
- **只取证不接线（硬）**：生产解析器 / 判定面零改动（
  `publicationDurabilityProductionEvidence` 仍恰好 1 条 R-C 证据）、默认
  构建证据集恒空、identity/closure 恒 unproven、拒绝串逐字不变；
- 零 CONTRACTS / 准则 v1.100 / 门表 / schemas（38）/ fixtures（17）/
  `tools/gates/**` 判据本体改动；SELFTEST 849/849 不变；P134/P136/P139
  rig 与冻结证据零改动；P125–P148 报告对与证据包冻结不追改；
- ⑨ 前检：matrix verdict 双 shell 复算一致、corruption 0、孤儿 0、
  journal 链全成立、归档逐件 SHA-256 一致；G4b/G6-4 规避；DR-24 观察中
  （再现同断言串仅如实登记）；探针 0；提交信息英文、`git add <具体文件>`
  禁 `-A`；
- IDE 告警清洁（如触发，照 P139 先例）：gopls buildFlags 加
  `p149native`（本机 gitignored `.vscode/settings.json`、不入库）；批准
  动词命名、PS 脚本零 PSScriptAnalyzer 告警。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷——本清单逐项覆盖）
- 必改：
  报告对 `docs/validation/p149-s2-identity-closure-evidence{,_EN}.md`
  （双语镜像，含 §12 回填槽）；
  证据包 `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`
  （MANIFEST + SHA256SUMS 同轮）；
  台账 `docs/t027/REMAINING_SLICES{,_EN}.md`（P149 段候选转正 + 状态行 +
  完成记录；解锁链段尾部追加「第二环已启动（P149）」注记）；
  `docs/DEV_PLAN{,_EN}.md` P1.9 追加 P149 条目（§1.8.2）；
  `docs/ADR_REGISTER{,_EN}.md` ADR-075（本片立项 + 停点 1 裁定 + ② 升级
  条款如触发，比照 ADR-061/063–074 先例）；
  `tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- 可能改（停点 1 呈列裁定，预判零改动）：
  `docs/CONTRACTS{,_EN}.md`（预判零改动——只取证不接线；若取证揭示协议
  形状 / 覆盖边界冲突 ⇒ 停报转协议片，不得就地扩范围）；
  `docs/DELIVERY_DIRECTIVE{,_EN}.md`（预判零改动）；
  `docs/validation/s1-exit{,_EN}.md` 门表（预判零改动、越界停报）；
  `docs/INSTALLATION{,_EN}.md` / `docs/OPERATIONS{,_EN}.md` /
  `docs/SECURITY{,_EN}.md` / `docs/PRODUCT_REQUIREMENTS{,_EN}.md`（预判
  零改动）；
  `docs/ARCHITECTURE{,_EN}.md` / `docs/BUSINESS_WORKFLOWS{,_EN}.md`
  （若裁定连带架构/流程语义 ⇒ 停报）。
- 不动（显式列全）：准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.100 零改
  动）、门表、`tools/gates/**` 判据本体、`internal/**` 生产代码（解析器 /
  判定面 / 默认构建——native 测试 `*_p149_windows_test.go` 与
  `tools/p149-rig/` 除外）、schemas（38）/ fixtures（17）、P36 与 v127 及
  更早快照（冻结）、P125–P148 报告对与证据包（冻结不追改）、
  P134/P136/P139 rig 与冻结证据、README、DOCUMENTATION_PLAN{,_EN}（本片
  不动——v128 快照届时更新指针）、S1_SUPPORT_MATRIX / RELEASE_NOTES、
  sessbridge、tmp 工作集（只读复用）、.github（含 copilot-instructions）。
- 预告：本片闭环后解锁链剩余三环（P150 解析器接线 → P151 S-G8 复验 → P152
  S-G1 重评）在台账登记位照录、不启动；§13.3.2「每 2 片」触发 v128 快照
  （预计 P150 闭环后，须用户点名）。

八 边界：不改门表、不改准则、不改 CONTRACTS、不改 P36（越界停报）；只取
  证不接线（生产解析器 / 判定面零改动）；不追改冻结件（SHA256 恒等）；不
  commit/push（停于 ⑩ 报授权）；不做 gitee；全档不得加轮（② 升级条款为
  唯一例外且须 ADR-075 登记）；不得自动代裁。

九 回执：首行 P149: STARTED + 四要素（裁决人 = 用户；日期 = 2027-01-02；
  理由 = 台账解锁链候选登记位「第一环已启动（P148）」第二环转正 + 用户
  2027-01-02 点名；依据 = 本起跑消息 + v127 快照 §四 + P148 报告/方案书
  §6 + P139 报告 + 台账解锁链段）；〇.5 承接照录；步骤 0 锚点实测读数 →
  ① 证据方案书 → 停点 1 五项候选回执（推荐 + 风险标注，含 ⑦ 锁定复核 +
  盲审判定）→ ⑩ 报授权不提交（N commit + N push 同轮授权：主提交 +
  §11.2 回填（如发生）+ 台账补记（如 self-hash 无法并入回填，须在授权中
  显式声明），仅 origin SSH）。
