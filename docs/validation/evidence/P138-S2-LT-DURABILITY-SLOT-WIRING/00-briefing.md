【P138 起跑消息 · 切片 S2-LT-DURABILITY-SLOT-WIRING（L/T 槽容器接线 · 实现类 ·
触生产写路径高风险 · 行为守恒 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩
不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，**Max 档**——实现类触生产
写路径的中高风险片，依据 = 2026-12-03 档位策略「中高风险片（代码/契约/并发/
真实候选类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控全程 Flash，质量由
①⑤⑦ 吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。
本片 = P138（台账顺延 P137→P138），片名 = S2-LT-DURABILITY-SLOT-WIRING，
来源 = 台账 P137 段「P138 接线片候选登记（2026-12-24 送达；依赖 = P137 修订
闭环 + 用户点名；输入 = F-3/F-4/F-7）」+ v117 快照 §四/§六「待用户点名新方向」
+ 用户 2026-12-24 点名（本消息即点名与起跑授权）。仓库硬规则见
.github/copilot-instructions.md，本消息不重复、有冲突以准则为准。本消息自包含：
引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P138；标识 S2-LT-DURABILITY-SLOT-WIRING；分级 [SLICE]；类型 = 实现类
  （槽发布函数族扩展 + 预建全集扩展 + 读取按槽头分派；零契约/准则/门表改动）；
  规模 M-L；**高风险**（触生产 replay-store 写路径 / 平台原语 / 并发 no-replace
  语义）。
- 目标（契约 = P137 修订后的 CONTRACTS，本片只实现不改契约）：
  ① 槽发布函数族扩展到 L/T 发布点：`RecordLaunchReceipt`（`launches/intent.
    <requestId>.jsonl`）与 `AgentRunnerTerminalPublisher`（`terminals/
    terminal-intent.<requestId>.jsonl`）的 intent 发布走槽容器（16B PRSLOT1
    头 + payload 与既有记录逐字节一致），槽实现构建面 = c6slot；
  ② 预建全集扩展：`PrebuildReplaySlots` 全集含 L/T 槽，`prebuild-set.jsonl`
    按 F-4 字段形态记录、重开核验覆盖 L/T 槽路径，口径与 R/C 槽相同；已预建
    但未发布（payloadLen 恒 0）的 L/T 槽恒 absent、不判 corruption；
  ③ 读取路径按槽头 payloadLen 分派（launch replay 处置、终局发布恢复）；
    F-7 同目录混存读取互不影响边界落地；
  ④ **行为守恒（本片核心验收）**：接线前后所有外部可观测行为与判定值不变——
    默认构建逐字节不变；c6slot 构建 `PublicationDurabilityFor(windows,"",
    Launch/Terminal)` 仍恒 unproven（P139 取证前无证据）、`RecordLaunchReceipt`
    仍 fail-closed 拒绝、P135 提升腿维持阻断；F-3 协议段激活条件括注照实现。
- 步骤链：0 → ① 实现方案书 → 停点 1（方案裁定）→ ② 实现（必派）→ ③ 契约
  事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审 1 → ⑦ →
  ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 实现方案书（接线点映射 / 预建全集扩展形态（F-4）/ 读取分派点 / 行为守恒
    论证与钉住测试矩阵 / F-3/F-7 落地口径）+ ⑦ 锁定复核（Sol Max 深度档
    高风险 1+4 + Neon 交叉必配，本消息已授权、不重开除非用户另裁）；
  b 双语守恒计划（报告对 G6-4/G4b 规避）；
  c 波及面与文档同步清单（§七 全清单 + 零 CONTRACTS 改动声明 + ADR 按需
    ADR-065）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0、提升腿由用户执行）；
  e 轮次确认（⑦ 锁定；② 条款；GLM ×3；盲审必抽 1）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实现出现 Medium+ 风险或触及
  契约/门表改动需求（契约改动 = 越界，须停报转协议片）；② ⑤⑥⑦ 报 Medium+
  且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽（例外 =
  本消息预授权的 ② 升级条款，见「二」）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）；
  ⑦ 行为守恒被破坏（任何判定值/拒绝串改变即停报）。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 承接项（仅登记与复用，不代执行、不代裁）
- P137 残余输入照录：F-3（L/T 协议段激活条件括注）、F-4（prebuild-set L/T
  字段形态）、F-7（同目录混存读取互不影响边界）——本片落地；
- P139 取证片候选维持排队（本片**不取证、不加证据**；L/T 恒 unproven）；
- P135 提升腿维持阻断（本片接线不改变判定值 ⇒ RecordLaunchReceipt 仍拒绝）；
- tmp/P135-S2-REAL-DISPATCH-PILOT/ 工作集只读（转录件 SHA256 `1069F539…`）。

一 背景与判据输入（全部只读引用，磁盘为准）
1. v117 快照 §四/§六 docs/t027/CHECKLIST_v117{,_EN}.md（下一项待点名；
   P138/P139 候选）；
2. CONTRACTS{,_EN}.md（P137 修订后）：C6 判定路径（接缝范围句 = R/C 与 L/T
   槽、槽容器格式句、预建生命周期句、逐项取证句）+ 发布耐久升级路径 +
   附件 C 表头注记——本片实现按此逐句落地、零契约改动；
3. P137 报告对 docs/validation/p137-s2-lt-durability-contract-amendment
   {,_EN}.md + 停点 1 裁定转录（S1 六处修订 + F-3/F-4/F-7 输入）；
4. 解析器现状 internal/adapters/agent_runner_replay_store*.go（c6slot 槽实现
   R/C 面 + c6_evidence + launches/terminals 发布点）+ agent_runner_replay_
   store_c6_enable.go（激活门）；
5. P136 报告对（B7 反外推守恒钉住形态）+ tools/p136-rig（冻结只读）；
6. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
7. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2 / §5.2 / §7.5 / §7.7 /
   §13.1.6（GOOS=linux vet 对向）；
8. ADR_REGISTER{,_EN}.md（ADR-052/053/062/063/064；ADR max 64）。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) **Max**（全程一档）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（单案不双打；Sol 不出
  场 ① 位、K3.1 Pro 不派——红队位限高风险片且启用须 §1.7.4 另授）；
  ② = prfrail-implementer + Flash **必派**；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g）；
  ⑤ = deep-reasoner + V4 Pro 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = 必抽 1 次（触「停机」触发词——发布/槽写入语义；⑦ 前、不附清单、
  另计 +1、Codex 常规档；不推进窗口）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档 高风险 1+4
  （1 终审 + 4 复审；第 2、3 次复审收窄输入，第 4 次只核第 3 次 Medium+
  闭合路径）+ Gemini 4 Neon (copilot) Extra High 交叉 1（§5.2 组合条款、
  双腿同环排期——P113 教训；触生产写路径/并发/平台原语 ⇒ 深水轮 ⇒ 深度档
  必选、Codex/Carbon 不得单独承担；本消息 = 用户同轮授权 Max）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3（按需实派、未派如实登记）；探针 = 0。
- **② 整改角色临时升级授权（用户 2026-12-24 本消息预授权）**：仅当 ⑦ 复审
  额度用尽且残余问题缺口较大时，② 整改角色可由 Flash 临时升级为
  DeepSeek V4 Pro——下不为例；须按 ADR-061 / ADR-063 / ADR-064 先例登记
  ADR（比照条款）、回执如实标注、不得作为先例；其余角色与档位不变。
- K3.1 Pro 本片不派；任何启用须 §1.7.4 另授。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet`
对向覆盖编译面，CI ubuntu 腿补真实测试）；探针 0；提升腿由用户本人执行
（P135 先例，时点由用户定）；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 +
gofmt/build/vet/linux vet/go test ./... + npm contracts（157）+ 双语六形状 +
numstat 对称 + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P138 段双语新增（全字段）；R/D = 0
基线；临时件 tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/（⑧c 前只增不删）；三件
落盘（00-briefing.md 本消息存档 + freedom-list.md + input-list.md）；OB-161
六字段回执件逐次落盘；DEV_PLAN P1.9 P138 行；ADR 顺延预告 = ADR-065（按需）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `82c5913`；porcelain 0；
  准则 v1.99；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed = 步骤 0
  实测值）；滚动窗口 v115=269 / v116=267 / v117=279（no-tail）；机械读数
  ADR 64 / OB 166 / DR 23 / 顺延 33；P137 报告对 no-tail = 274；sessbridge
  零改动；tmp 顶层 = `.gitkeep` + `gates-cache` +
  `P135-S2-REAL-DISPATCH-PILOT/`（工作集只读复用、⑧c 不清除）。

五 必读清单：同「一 判据输入」8 项 + v117 快照 §二（P137 事实包）。

六 执行要点（缺一退回）
- **行为守恒（硬）**：本片只接槽、不加证据、不改判定值——接线前后 c6slot
  构建 `PublicationDurabilityFor(windows,"",Launch/Terminal)` 恒 unproven、
  `RecordLaunchReceipt` 失败串逐字不变、默认构建逐字节不变；钉住测试 =
  B7 反外推守恒 + 新 L/T 槽接线钉住（正反例）；任何判定值改变 = 越界停报；
- 零契约/准则/门表/schemas/fixtures（157）/tools/gates/** 判据本体改动；
  F-3/F-4/F-7 按 P137 报告口径落地；
- 槽实现仅在 c6slot 构建面启用；默认构建逐字节不变（反外推守恒）；
- G4b/G6-4 规避；DR-23 观察中（再现同断言串仅如实登记）；探针 0；提交信息
  英文 `<type>: <summary>`、git add <具体文件> 禁 -A。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷——本清单逐项覆盖）
- 必改：生产代码 internal/adapters/**（仅槽接线面：槽发布函数族扩展 +
  预建全集 + 读取分派；c6slot 构建面）+ 配套钉住测试（守恒 + 正反例）；
  报告对 docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md（双语
  镜像，含 §12 回填槽）；证据包 docs/validation/evidence/P138-S2-LT-
  DURABILITY-SLOT-WIRING/（MANIFEST + SHA256SUMS 同轮）；台账 P138 段 +
  状态行 + 完成记录（docs/t027/REMAINING_SLICES{,_EN}.md；P139 候选维持
  排队不启动）；docs/DEV_PLAN{,_EN}.md P1.9 追加 P138 条目（§1.8.2）；
  ADR_REGISTER{,_EN}.md 按需（ADR-065：② 升级条款触发时比照登记）；
  tools/gates/cjk-newwords.txt 按需（unknown 即停报）。
- 不动（显式列全）：CONTRACTS{,_EN}.md（P137 已修订，本片零契约改动——
  实现按既有契约）、准则（v1.99）、门表 s1-exit、schemas 与 fixtures（157）、
  tools/gates/** 判据本体、v117 及更早快照（冻结）、P125–P137 报告对与证据
  包（冻结不追改）、README、INSTALLATION{,_EN}、OPERATIONS{,_EN}、
  ARCHITECTURE / BUSINESS_WORKFLOWS（若连带波及 ⇒ 停报）、SECURITY（若连带
  信任边界 ⇒ 停报）、sessbridge、tmp/P135-S2-REAL-DISPATCH-PILOT/（工作集
  只读复用）。
- 预告：P138 闭环后 P139 取证片为下一候选（须用户另行点名）；v118 快照按
  §13.3.2 于 P139 闭环后触发（须用户点名）。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不改 CONTRACTS/准则、不取证不加
证据、不 commit/push（停于 ⑩ 报授权）、不做 gitee、全档不得加轮（② 升级
条款为唯一例外且须 ADR 登记）、不得自动代裁、提升腿不代执行、不宣称 L/T
proven。

九 回执：首行 P138: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-24；
理由 = v117 §六 待点名新方向 + 台账 P138 候选（依赖 P137 闭环 + 用户点名）；
依据 = 本起跑消息 + v117 快照 §四/§六）；〇.5 承接照录；停点 1 五项候选回执
（推荐 + 风险标注）；⑩ 报授权不提交（N commit + N push 同轮授权：主提交 +
§11.2 回填（如发生），仅 origin SSH）；回执附 P139 候选维持与 v118 快照预告。
