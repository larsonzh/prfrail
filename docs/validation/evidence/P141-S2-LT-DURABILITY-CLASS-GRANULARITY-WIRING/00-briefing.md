【P141 起跑消息 · 切片 S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING（L/T 记录类
粒度解析器接线 · 实现类 · 触生产 replay-store 写路径高风险 · 停点 1 真实
停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，**Max 档**——触生产
写路径的实现类高风险片，依据 = 2026-12-03 档位策略「中高风险片（代码/
契约/并发/真实候选类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控全程
Flash，质量由 ①⑤⑦ 吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒
停报用户升 V4 Pro）。
本片 = P141（台账顺延 P140→P141），片名 = S2-LT-DURABILITY-CLASS-GRANULARITY-
WIRING，来源 = 台账 P140 段「P141 接线片候选登记（2026-12-26 送达；依赖 =
P140 协议修订闭环 + 用户点名；不启动）」+ v118 快照 §四/§六「下一项 = 待
用户点名新方向」+ 用户 2026-12-26 点名（本消息即点名与起跑授权）。
仓库硬规则见 .github/copilot-instructions.md，本消息不重复、有冲突以准则
为准。本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P141；标识 S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING；分级 [SLICE]；
  类型 = 实现类（解析器枚举拆五值 + 门控按粒度重映射 + c6slot 构建证据条目
  增填 + B7 钉住改钉 + P140 遗留耦合契约小额修订——协议先行）；规模 M-L；
  **高风险**（触生产 replay-store 写路径 / 发布耐久门控 / no-replace 并发
  语义；⑦ 深水轮）。
- 目标（P138 同型，按 P140 修订后契约接线）：
  ① 解析器枚举按 P140 五名闭集拆分：`request-completion` / `launch-intent`
    / `launch-identity` / `terminal-intent` / `terminal-closure`（拆五值或
    resolver 增子粒度键——① 方案书呈列、停点 1 用户裁定）；门控按粒度
    重映射：`RecordLaunchReceipt`（launch-intent）与 `RecordLaunchIdentity`
    （launch-identity）分用独立门控、`RecordTerminalIntent`（terminal-intent）
    与 `RecordTerminalClosure`（terminal-closure）分用独立门控；
    `AgentRunnerTerminalPublisher` 三门（pre-settlement 门、完整链无写重放门、
    不完整链恢复门）与「不得记录无法闭合的结算」不变式按粒度重映射（映射表
    由 ① 方案书呈列）；
  ② c6slot 构建证据条目按新粒度增填 `{windows,"",launch-intent}` 与
    `{windows,"",terminal-intent}` 两条（三要件映射 = P140 报告 §五：P139
    前提 P 下 L/T 各 25 轮证据按新粒度归位；仅引用 P139 证据包
    `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`，原包
    零改动、不重建）；`launch-identity` / `terminal-closure` 无条目 ⇒ 恒
    unproven ⇒ `RecordLaunchIdentity` / `RecordTerminalClosure` 恒拒
    （fail-closed，拒绝串与拆分前逐字一致）；
  ③ P140 遗留耦合契约小额修订（协议先行）：launch 侧「launch-intent 可发布
    并允许 spawn」与 launch-identity 未证之间的耦合句、terminal 侧
    terminal-intent（C6 覆盖）与 terminal-closure（独立门控恒拒）在
    AgentRunnerTerminalPublisher 上的耦合句（修订形态 = 单片内协议先行 /
    拆片，① 方案书呈列、停点 1 用户裁定；修订面仅 CONTRACTS{,_EN}.md 相关
    既有句的最小扩展）；
  ④ **行为守恒（核心验收）**：默认构建（无证据条目）判定值与拒绝行为与
    P138/P139 后逐字不变（默认构建守恒钉住 =
    `agent_runner_publication_durability_default_windows_test.go`，
    `windows && !c6slot`）；c6slot 构建 R/C 路径与 request-completion 条目
    零变化；**唯一预期变化 = c6slot 构建 launch-intent / terminal-intent 门
    由 unproven 拒绝 → proven 通过**（仅（platform=windows × 前提 P）且
    引用 P139 证据）；identity/closure 恒 unproven、不因 intent proven 联动；
  ⑤ B7 反外推守恒两件钉住测试改钉（
    `agent_runner_publication_durability_p136_windows_test.go`
    `TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows`、
    `agent_runner_publication_durability_c6slot_windows_test.go`
    `TestP134PublicationDurabilityWiringC6Slot`；对象 3 值 → 5 值 + 补
    identity/closure 恒拒臂）+ 新钉住臂（c6slot 构建 L/T intent proven 正例、
    identity/closure 恒拒反例、默认构建恒 unproven 反例）；
  ⑥ P135 提升腿维持阻断、本片不代执行；不宣称 S-G1/S-G8 解锁、不改门表、
    不宣称 Windows 平台等级升级（L/T intent proven 仅限（platform × 前提 P）
    表述，identity/closure 不宣称）。
- 步骤链：0 → ① 实现方案书（含耦合契约修订草案全文）→ 停点 1（方案裁定）→
  ② 实现（必派：契约修订按裁定先行 + 接线）→ ③ 契约事实核对（必派 ≥1，
  G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审 1 → ⑦ → ⑧a → ⑨ → ⑧b →
  ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 实现方案书（枚举拆分形态选型 + 门控重映射表（四发布点 + publisher 三门
    + 结算不变式）+ 证据条目形态 + 行为守恒论证与钉住测试矩阵（B7 改钉 +
    恒拒臂）+ 耦合契约修订形态选型（单片内协议先行 / 拆片）+ 修订草案全文
    CN/EN + 独立评审计划）+ ⑦ 锁定复核（Sol Max 深度档高风险 1+4 + Neon
    交叉必配，本消息已授权、不重开除非用户另裁）；
  b 双语等价与守恒计划（若含契约修订：CN/EN 逐句等价、numstat 对称、
    G3(a.1) 镜像、G6-4/G4b 规避、守恒句逐字不动——P140 五名闭集句与 R2
    兜底句 = 守恒对象）；
  c 波及面与文档同步清单（§七 全清单 + ADR-067 必登记）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、提升腿由用户执行）；
  e 轮次确认（⑦ 锁定；② 必派 + 升级条款；GLM ×3；盲审必抽 1）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实现出现 Medium+ 风险或触及
  准则/门表改动需求（越界，须停报转治理片）；② ⑤⑥⑦ 报 Medium+ 且原位
  重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽（例外 = 本消息
  预授权的 ② 升级条款，见「二」）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）；
  ⑦ 行为守恒破坏（默认构建判定值意外变化 / R/C 路径行为变化 /
  identity-closure 拒绝串变化 / 外推出现）即停报；⑧ 耦合契约修订被裁定
  触及安全信任边界 ⇒ 停报另立评审。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（仅登记与复用，不代执行、不代裁）
- P140 协议修订生效（五名闭集 + C6 覆盖三名 + R2 兜底句「生产接线落地前，
  解析器枚举与门控维持现状逐字不变」——本片接线即其解除条件）；
- P139 取证结论与证据包冻结不追改（三要件满足、L/T 各 25 轮、载荷 L 632 B /
  T 2312 B、统计分辨率 N=5 单格 95% 单侧上界约 45.1%、报告对 623/623；本片
  仅按 P140 §五 映射引用，不重建不重跑）；
- P138 接线/行为守恒基线、P136 rig 与冻结证据零改动；
- B7 现状两件钉住（见目标 ⑤ 文件名）随本片改钉；
- P140 裁定 R1 与 Neon N-2 = 本片耦合契约修订对象；P135 提升腿维持阻断
  （本片不代执行，接线完成后由用户裁定时点 + 新 permit marker + 生成器
  重生成 inputs）；
- §7.5 修订片挂账维持（同类额度例外 5 例）；tmp/P135-S2-REAL-DISPATCH-
  PILOT/ 工作集只读（转录件 SHA256 `1069F539…`）。

一 背景与判据输入（全部只读引用，磁盘为准）
1. v118 快照 §四/§六 docs/t027/CHECKLIST_v118{,_EN}.md（下一项待点名；
   P141 候选已登记）；
2. CONTRACTS{,_EN}.md（**P140 修订后**）：记录类覆盖边界句（五名闭集 +
   C6 覆盖 request-completion / launch-intent / terminal-intent +
   identity/closure 独立门控恒拒 + R2 兜底句）+ 附件 C 表头注记（适用对象 =
   R/C 槽 + L/T intent 槽；identity/closure 不适用）+ C6 判定路径 + 三要件
   本体 + 解锁边界句（「launch-intent 可发布并允许 spawn」）+ launch 回执段
   （「identity 缺失表示 launch 身份未证」不变式）+ 终局发布段——本片耦合
   修订面与守恒面；
3. P140 报告对 docs/validation/p140-s2-lt-durability-class-granularity-
   contract{,_EN}.md（G1 裁定 + §五 三要件映射 + R1/N-2 承接）+ 停点 1 裁定
   转录（docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-
   CONTRACT/02-stop1/02-stop1-ruling.md）；
4. P139 报告对与证据包（三要件结论 + H-1-A + 50 轮取证——本片证据归位参照；
   冻结不追改）；
5. P138 报告对 docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md
   （行为守恒 + 槽接线基线 + 错误路径例外口径）；
6. 解析器现状：agent_runner_replay_store.go（AgentRunnerReplayRecordClass
   三粒度定义 + resolvePublicationDurability 三元组匹配）、
   agent_runner_replay_store_launches.go:87/:205（intent/identity 共用
   LaunchPublicationDurability 门）、agent_runner_replay_store_terminals.go
   :86/:206（intent/closure 共用 TerminalPublicationDurability 门）、
   agent_runner_terminal_publisher.go:140/:271/:293（三门）——
   agent_runner_replay_store_c6_evidence.go（`windows && c6slot` 构建，1 条
   `{windows,"",request-completion}`；L/T/identity/closure 无条目）——
   本片改动面；
7. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
8. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2 / §5.2 / §7.5 / §7.7 /
   §13.1.6（GOOS=linux vet 对向）+ ADR_REGISTER{,_EN}.md（ADR max 66，
   下一可用编号 = ADR-067）。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) **Max**（全程一档）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（单案不双打；Sol 不出
  场 ① 位、K3.1 Pro 不派——红队位限高风险片且启用须 §1.7.4 另授）；
  ② = prfrail-implementer + DeepSeek V4.1 Flash (deepseek) 必派（实现片）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g）；
  ⑤ = deep-reasoner + V4 Pro 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = 必抽 1 次（触「身份」与「停机」触发词——launch-identity /
  terminal-closure 门控重映射 + 发布耐久门控语义；⑦ 前、不附清单、另计 +1、
  Codex 常规档；不推进窗口）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档高风险 1+4
  （1 终审 + 4 复审；第 2、3 次复审收窄输入，第 4 次只核第 3 次 Medium+
  闭合路径）+ Gemini 4 Neon (copilot) Extra High 交叉 1（§5.2 组合条款、
  双腿同环排期——P113 教训；触生产写路径/门控语义 ⇒ 深水轮 ⇒ 深度档必选、
  Codex/Carbon 不得单独承担；本消息 = 用户同轮授权 Max）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3 实派（枚举/门控映射表核对、双语镜像与数字核对、
  B7 改钉矩阵复核；未派如实登记）；探针 = 0。
- **② 整改角色临时升级授权（用户 2026-12-26 本消息预授权）**：仅当 ⑦ 复审
  额度用尽且残余问题缺口较大且裁定需派 ② 时，② 整改角色可由 Flash 临时升级
  为 DeepSeek V4 Pro——下不为例；须按 ADR-061 / ADR-063 / ADR-064 / ADR-065
  / ADR-066 先例登记 ADR（本片编号 = ADR-067）、回执如实标注、不得作为先例；
  其余角色与档位不变。
- K3.1 Pro 本片不派；任何启用须 §1.7.4 另授。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet`
对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试）；探针 0；⑨ =
三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/build/vet/linux vet/
go test ./...（默认构建）+ `go test -tags c6slot`（Windows 本机 c6slot 构建
面聚焦）+ npm contracts（157）+ 双语六形状 + numstat 对称 + G4b unknown=[]
+ 行为守恒钉住矩阵全绿。

四 步骤 0 必做（§13.1）：锚点核对；台账 P141 段双语新增（候选转正全字段 +
起跑登记）；无其它新候选登记（若停点 1 裁定拆片形态，届时另登契约补丁片
候选）；R/D = 0 基线；临时件
tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/（⑧c 前只增不删）；三件
落盘（00-briefing.md 本消息存档 + freedom-list.md + input-list.md）；OB-161
六字段回执件逐次落盘；DEV_PLAN P1.9 P141 行；ADR 顺延预告 = ADR-067
（必登记：本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064 /
ADR-066 先例）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `fd66f08`；porcelain 0；
  准则 v1.99；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed = 步骤 0
  实测值）；滚动窗口 v116=267 / v117=279 / v118=303（no-tail）；机械读数
  ADR 66 / OB 166 / DR 23 / 顺延 33（试点顺延独立登记位第 33 次）；P140
  报告对 no-tail = 316；c6slot 构建证据条目现状 = 1 条
  （request-completion）；sessbridge 零改动；tmp 顶层 = `.gitkeep` +
  `gates-cache` + `P135-S2-REAL-DISPATCH-PILOT/`（工作集只读复用、⑧c
  不清除）。

五 必读清单：同「一 判据输入」8 项 + v118 快照 §二（P139 事实包）+ P140
报告 R1/N-2/§五 + P138 报告行为守恒节。

六 执行要点（缺一退回）
- **协议先行（硬）**：耦合契约修订（按停点 1 裁定形态）先落地并通过独立
  评审，再谈接线；修订面仅 CONTRACTS{,_EN}.md 相关既有句的最小扩展，P140
  五名闭集句与 R2 兜底句逐字不动（本片接线即 R2 兜底句解除条件，措辞如需
  调整须停点 1 裁定、不得擅改）；
- **行为守恒（硬）**：默认构建判定值与拒绝行为与 P138/P139 后逐字不变；
  c6slot 构建 R/C 路径零变化；唯一预期变化 = c6slot 构建 launch-intent /
  terminal-intent 门 unproven → proven（仅（platform=windows × 前提 P）、
  引用 P139 证据）；identity/closure 恒 unproven、拒绝串逐字不变；任何判定
  值意外变化 = 越界停报；
- 零准则（v1.99）/门表/schemas/fixtures（157）/`tools/gates/**` 判据本体
  改动；P139/P140 报告对与证据包/P136 rig 冻结不追改；G4b/G6-4 规避；
  DR-23 观察中（再现同断言串仅如实登记）；探针 0；提交信息英文、
  `git add <具体文件>` 禁 `-A`；不代执行提升腿。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷——本清单逐项覆盖）
- 必改：`docs/CONTRACTS{,_EN}.md`（按停点 1 裁定：launch spawn/identity
  耦合句 + terminal publisher 三门/结算不变式耦合句的最小扩展）；生产代码
  `internal/adapters/**`（枚举拆分 + 门控重映射 + c6slot 构建证据条目增填 +
  B7 改钉与新钉住测试；仅接线面，c6slot 构建面）；报告对
  `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md`
  （双语镜像，含 §12 回填槽）；证据包
  `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`
  （MANIFEST + SHA256SUMS 同轮）；台账 P141 段（候选转正 + 状态行 + 完成
  记录；`docs/t027/REMAINING_SLICES{,_EN}.md`）；`docs/DEV_PLAN{,_EN}.md`
  P1.9 追加 P141 条目（§1.8.2）；`docs/ADR_REGISTER{,_EN}.md` ADR-067
  （本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064 / ADR-066
  先例）；cjk-newwords.txt 按需（unknown 即停报）。
- 不动（显式列全）：准则（v1.99）、门表 s1-exit、schemas 与 fixtures（157）、
  `tools/gates/**` 判据本体、v118 及更早快照（冻结）、P125–P140 报告对与
  证据包（冻结不追改；含 P136 rig、P139 证据、P140 证据）、README、
  INSTALLATION{,_EN}、OPERATIONS{,_EN}、ARCHITECTURE / BUSINESS_WORKFLOWS
  （若连带波及 ⇒ 停报）、SECURITY（若连带信任边界 ⇒ 停报）、
  DOCUMENTATION_PLAN{,_EN}（本片不动——v119 快照片届时更新指针）、
  S1_SUPPORT_MATRIX / RELEASE_NOTES（未到发布，不涉）、sessbridge、
  P135-S2-REAL-DISPATCH-PILOT（工作集只读复用）、.github（含
  copilot-instructions）。
- 预告：P141 闭环且 L/T intent proven 后 = P135 提升腿重跑（须用户另行裁定
  时点 + 新 permit marker + 生成器重生成 inputs）；再后 = S-G8 复验 →
  S-G1 重估；§7.5 修订片挂账维持；v119 快照按 §13.3.2 触发（须用户点名，
  修订清单须把 P140/P141 一并入册）。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不改准则、不代执行提升腿、
不 commit/push（停于 ⑩ 报授权）、不做 gitee、全档不得加轮（② 升级条款为
唯一例外且须 ADR 登记）、不得自动代裁、不宣称 Windows 平台等级升级、不宣称
identity/closure proven、L/T intent proven 仅限（platform=windows × 前提 P）
表述且以 ⑨ 全绿为准。

九 回执：首行 P141: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-26；
理由 = P140 闭环 + 台账 P140 段 P141 候选（依赖 = P140 协议修订闭环 + 用户
点名）+ v118 §六 待点名新方向 + 用户 2026-12-26 点名；依据 = 本起跑消息 +
v118 快照 §四/§六 + P140 报告与停点 1 裁定 + CONTRACTS（P140 修订后））；
〇.5 承接照录；停点 1 五项候选回执（推荐 + 风险标注）；⑩ 报授权不提交
（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生；回填范围须含
台账完成记录注记——P139/P140 教训）+ 台账补记（如 self-hash 无法并入回填，
须在授权中显式声明），仅 origin SSH）；回执附 P135 提升腿维持阻断与 §7.5
挂账维持。
