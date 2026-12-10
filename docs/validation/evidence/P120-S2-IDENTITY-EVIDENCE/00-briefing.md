【P120 起跑消息 · 切片 S2-IDENTITY-EVIDENCE（S2 实现子片 3 · 受管身份进冻结锚，契约先行 · 中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4 Pro (deepseek)，Max 档——中高风险契约语义片，升档依据 =
2026-12-03 用户档位策略「中高风险片（代码/契约/并发/真实候选类）⇒ 全程 Max」+ 用户
2026-12-10 起跑裁定同轮授权；升级非降级无需 OB-37）。本片 = P120，契约先行 + 条件实现片，
片名 = S2-IDENTITY-EVIDENCE，P114 路线图子片 3。定位 = S-G1/S-G8 解锁路径第三步
（子片 1 P115 身份机制 ✅ → 子片 2 P116–P118 ACL 供给 ✅ → 本片身份进冻结锚 → 子片 4
S-G8 复验）；本片不宣称 S-G8 解锁、探针 0。本消息自包含：所有引用带仓库相对路径，行号
仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P120；标识 S2-IDENTITY-EVIDENCE；分级 [SLICE]；类型 = 契约修订 + 条件实现；
  规模 M；中高风险（触契约/协议语义 = 子片 1/3 同类，P114 裁定 d 明言）；
- 步骤链：0 → ① 契约修订方案书（域/向量扩法草案 + 实现波及面 + schema/fixtures 波及面）
  → 停点 1（方案裁定）→ ② 实现（若裁定含）→ ③ → ④ → ⑤ → ⑥ 必做 → ⑦ →
  ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）；
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：a 域/向量扩法草案
  （docs/CONTRACTS.md :233 四槽域段与 :241 C6 判定路径段各扩什么、域版本号升不升、
  与 :228 VM 等价句的口径关系）；b 实现波及面（是否触 internal/**、触哪些文件；
  现状代码面 = internal/adapters/agent_runner_policy*.go、internal/guard/
  process{,_windows}.go 等，① 自行补全）；c schema/ 与合同 fixtures 波及面；
  d 试点确认（非试点，P114 路线图子片 3 无标注，逐条引 §12.1 复核）；e 模型与轮次
  （起跑已定，停点 1 只确认不改、不得中途升档）；
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与准则/契约冲突；
  ② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽；
  ⑥ 主控连续漂移 ≥2 次。

一 背景与目标
- 背景：P114 已裁定 A 为主（A1 优先、A2 备选）+ B1 host-auth 腿 + C 仅对照，BYOK 先行；
  子片 1/2 已收束（受管身份机制 + ACL 供给已入库）；本片把受管身份事实写入冻结锚
  （P114 方案书 §7 第 7 问已裁归入本片协议先行评审）。
- 目标：对 docs/CONTRACTS.md「受管身份写保护观测摘要域」段（四槽域
  policy-write-guard:2；现磁盘 :233，P114 裁定时 :231，已因 P111/P115 修订漂移）与
  「C6 判定路径」段（现磁盘 :241，P114 裁定时 :233）做域/向量扩法，把 P115 的
  IdentityKind/令牌观测证据与 P116–P118 的 ACL 写保护证据域纳入机器契约；
  协议先行：CONTRACTS 双语 → schema/合同 fixtures → 实现（已裁定含实现，若 ① 认定
  必须触 internal/**，P111 协议先行+实现一体先例）；本片不解锁 S-G1/S-G8
  （ADR-044 附条件 (c) 延续，报告明写）。

二 模型与审查链（启动前一次性设定，不得中途升档）
- 主控 = DeepSeek V4 Pro (deepseek) Max（已裁定定死）；①⑤ = deep-reasoner +
  DeepSeek V4 Pro (deepseek) 1+1；② = prfrail-implementer + Flash；③ = prfrail-tester
  + Flash（必派 ≥1，§6.3 G7-g 机械判据自本片适用）；⑧ = prfrail-documenter + Flash
  （本片起跑消息附加纪律：⑧ 须实派，避免 P119「⑧ 零派单、主控自执行」注记重演；
  无机械判据，靠 ⑩ 派单表必附约束）；⑥ = independent-reviewer + MAI Code 2 Flash
  (copilot) 必做 ≤3（触 §7.2.1 ③ 契约语义，不可跳过）；
- ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档主读 1+3（触协议语义 ⇒
  §5.2 适用域排除句禁止 Codex/Carbon 单独承担深水轮终审，深度档必选；额度 = §7.5
  高风险行 1+3，同 P111/P112/P113 先例）+ Gemini 4 Neon (copilot) Extra High 交叉
  复核 1 读（§5.2 组合触发条款：主读 + 交叉双腿，仅限硬门/高风险轮次且经用户同轮
  授权——本片触协议语义 = 高风险轮 ⇒ 组合成立，本起跑消息即同轮授权；计数按两轮）；
- 盲审 = 必抽 1 次（触「身份」语义，§7.7 三触发词；⑦ 前、不附清单、另计 +1、
  常规档 GPT-5.3-Codex）；批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) 实派 4 次
  （batch1 CONTRACTS 四段锚点现状核对、batch2 双语镜像比对、batch3 证据域清单核对、
  batch4 MANIFEST 草案）；探针 0。

三 环境：Windows 本机（契约/实现与本地测试；机器状态改动须成对 apply/revert 且经停点 1
  裁定）；不开 Ubuntu VM（Linux 半面守恒由 CI ubuntu 腿覆盖）、不开网络代理（推送 SSH、
  gh 直连；探针 0 无外部调用）；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 +
  go build/vet/test ./... 全绿 + 双语六形状 + numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对（见下）；台账 P120 段双语新增（docs/t027/
  REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P120-S2-IDENTITY-EVIDENCE/（⑧c 前只增不删）；input-list + freedom-list +
  00-briefing 三件落盘；每次 runSubagent 传 agentName + 限定名 model。
  - 锚点（磁盘实测核对，漂移先登记）：HEAD = origin/main = 04a0661；porcelain 0；
    准则 docs/DELIVERY_DIRECTIVE.md = v1.96（本片不改）；SELFTEST 849/849；三作用域
    TOTAL_FAIL=0；tmp 顶层 = .gitkeep + gates-cache；滚动窗口 v98=236 / v99=280 /
    v100=253；机械读数 ADR max=51 / OB max=158 / DR max=21 / 试点顺延独立登记位=33。

五 必读清单
1. P114 报告对 docs/validation/s2-startup-ruling{,_EN}.md + 方案书
   docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md
   （§4 可证伪断言 L62 / §5 子片 3 定义 / §7 第 7 问 / §8 裁定）与
   docs/validation/evidence/P114-S2-STARTUP-RULING/03-stop1-ruling.md（裁定 c/d）；
2. docs/CONTRACTS.md 关键段：:228 VM 等价句、:233 四槽域段、:237 replay store R/C
   canonical JSONL 段、:241 C6 判定路径段（docs/CONTRACTS_EN.md 同位约
   :227/:231/:243；grep policy-write-guard / replay store / C6 定位）；
3. P115 报告 docs/validation/s2-managed-identity{,_EN}.md（IdentityKind 闭集、
   CreateProcessAsUserW 受管令牌、观测面）；P116 证据包
   docs/validation/evidence/P116-S2-ACL-PROVISION/（17 件）+ P117/P118 报告对
   docs/validation/p117-fix-revert-restoral{,_EN}.md + tools/agent-probe/s2-acl/
   四脚本（显式 DACL 裁决口径）；
4. docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8；
5. docs/t027/CHECKLIST_v100{,_EN}.md §四/§六；docs/ADR_REGISTER{,_EN}.md
   ADR-044/045/049/051 行；docs/SECURITY.md §1（信任边界，本片不改条文）。

六 执行要点（缺一退回）
- 契约扩法不得弱化守恒语义：给受管主体任一 mutation right ⇒ 仍 REFUSED 的表述保持
  fail-closed（A-neg 守恒反例在契约与 fixtures 中保真）；
- 回归覆盖：契约 fixtures 双侧 + 若含实现则 Go 回归（派生成功/失败 fail-closed/
  不回落操作员令牌/观测按受管身份判定；回归义务按 §13.1.2 修复片条款类比适用）；
  改动范围声明必须附固化 hunk + SHA256 形态（§11.3 审计证据形态段）；
- 零门表、零准则（v1.96 不动）、零 S-G 断言改写；G4b 新字预检改写规避、绝不扩白名单；
  G6-4 规避「数字+行」措辞。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：docs/CONTRACTS{,_EN}.md（核心，域/向量扩法，双语镜像）；schemas/ 与合同
  fixtures（若波及）；Go 实现（若停点 1 确认触及，预计面 internal/guard 证据侧）；
  台账 docs/t027/REMAINING_SLICES{,_EN}.md（P120 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md（P1.9 段落追加 P120 行，v1.96 产品任务口径；REQ 映射如波及）；
  报告对 docs/validation/s2-identity-evidence{,_EN}.md + 自由度清单；证据包
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；tools/gates/cjk-newwords.txt
  （按需）；docs/ADR_REGISTER{,_EN}.md（按需）；准则 §12.4（若登记 OB/额度例外）。
- 不动（显式列全）：docs/DELIVERY_DIRECTIVE{,_EN}.md（v1.96；若 ① 认定必须触 ⇒
  停点 1 升级用户裁定）；门表 docs/validation/s1-exit{,_EN}.md；docs/SECURITY.md
  （信任边界条文待子片 4/S2 前重评统一更新，本片不改条文）；README.md；
  docs/t027/CHECKLIST_v100{,_EN}.md 及更早快照（冻结）；P114/P115/P116-P118/P112/P113
  报告对与证据包（冻结不追改）；sessbridge 仓库。

八 边界：不做 ACL 供给（子片 2 已完成）、不做 S-G8 复验（子片 4）、不宣称 S-G8 解锁、
  不 commit/push（停于 ⑩ 报授权）、不做 gitee、探针 0、全档不得加轮、不得自动代裁
  （§1.7.5）。

九 回执：首行 P120: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-10；理由 =
  P114 路线图子片 3、S-G1/S-G8 解锁路径第三步、2026-12-03 档位策略中高风险片升 Max；
  依据 = 本起跑消息 + v100 快照 §四队列 + P114 报告对）；停点 1 五项候选回执（推荐 +
  风险标注，不得自行决定）；⑩ 报授权不提交（2 commit + 2 push 声明：主提交 + §11.2
  回填，仅 origin SSH，绝不 gitee）。
