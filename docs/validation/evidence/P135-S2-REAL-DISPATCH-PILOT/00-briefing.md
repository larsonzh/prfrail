【P135 起跑消息 · 切片 S2-REAL-DISPATCH-PILOT（真实候选 dispatch 试点 · 实现/
试点类 · 高风险 · [PILOT] 单轨点名 · 停点 1 真实停点 + 裁定后无人值守 · 停于
⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，**Max 档**——真实候选试点
高风险片，依据 = 2026-12-03 档位策略「中高风险片（代码/契约/并发/真实候选
类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控全程 Flash，质量由 ①⑤⑦
吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。本片 =
P135（台账顺延 P134→P135），片名 = S2-REAL-DISPATCH-PILOT，来源 = v114 快照
§四/§六「下一项 = 主线 A3 待点名」+ P132 方案书 §3 子项 3（A3 = 真实
dispatch 试点候选）+ 〇.5 用户执行腿闭环（② 转真）+ P134 闭环（③ proven）+
用户 2026-12-22 点名（本消息即点名与起跑授权，含两项裁定）。仓库硬规则
（编码/行尾/Git 纪律/授权）见 .github/copilot-instructions.md，本消息不重复、
有冲突以准则为准。本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘
原文为准。

〇 切片标识与停点 1
- 编号 P135；标识 S2-REAL-DISPATCH-PILOT；分级 [PILOT]（单轨，ADR-051 双轨①
  + §12.1 指标）；类型 = 实现/试点类（生产选择面启用形态重裁 + 受管身份真实
  dispatch 试点；零门表/契约/准则改动）；规模 M-L；**高风险**（真实候选面 +
  身份/停机/所有权触发词全触 + 凭据/ACL/机器状态深水轮）。
- 目标（P132 方案书 §3 子项 3 + 用户两项裁定）：
  ① 生产选择面启用形态重裁（P132 停点裁定 a：cli.go 生产构造保持零值
     current、命令面/旗标面移交 A2/A3 届时重裁；含 ADR-053 a-i 前提变化后的
     再裁定与 ADR-052 ③ 冲突消解义务）——停点 1 核心裁定点；
  ② 受管身份真实 run：账户 pfrail-agent + 正式准入状态已安装（② 真）+
     批登录权已授（secedit 复核），dispatch 走受管凭据派生路径；
  ③ 全链证据：permit Claimed 线性化、R first-dispatch、launch、terminal、
     usage 严格解码 + 结算可审计、completed + 六事实互异；
  ④ 成对回滚：ACL 成对 + 基线零差异、回滚残留零；回退态 = S1 现拒绝态；
  ⑤ 产出 S-G1 / S-G8 复验输入（P122 §4 口径）；
  ⑥ 试点形态：单轨 [PILOT]（裁定二）；真实候选构建 = c6slot（裁定一）。
  不宣称解锁（试点通过 ≠ S-G8 解锁，ADR-051 硬边界句）；门表零改动。
- 步骤链：0 → ① 实现方案书 → 停点 1（方案裁定）→ ② 实现（必派）→ ③ 契约
  事实核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审 1 → ⑦ →
  ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 方案书 + 试点指标（§12.1：单轨形态/观察期/通过判据）+ ⑦ 锁定复核
    （Sol Max 深度档 高风险 1+4 + Neon 交叉必配，本消息已授权、不重开除非
     用户另裁）；
  b 双语等价与守恒计划（G6-4/G4b 规避）；
  c 波及面与文档同步清单（DEV_PLAN P1.9 追加 P135 条目 + 门表 s1-exit 零改动
     声明 + 生产选择面 cli.go 波及面 + ADR 按需 ADR-062）；
  d 环境确认（Windows 本机、真实候选 dispatch 执行面、是否需提升腿（用户
     执行）、探针 0、不开 VM/代理）；
  e 试点与轮次确认（[PILOT] 单轨指标锁定 + ⑦ 锁定 + c6slot 构建口径确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案/实现出现 Medium+ 风险或与准则/
  契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件
  D 达 3；⑤ ⑦ 额度用尽（例外 = 本消息预授权的 ② 整改角色临时升级条款，
  见「二」）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

〇.5 前置登记（2026-12-22 已闭环的〇.5 用户执行腿；**本片合法起跑前提，
  主控在步骤 0/③/⑩ 回执如实复述，不得改动**）
- 腿 1 BYOK secret：`secret status --json` exists=true；链配置
  tmp/byok-chain.json 经 `validate --chain` ok / runnableInCli=true（profileId
  byok、deepseek-flash、secretRef windows-credential:ProofRail/byok/
  copilot-api-key）。
- 腿 2 提升态证明：TestP133AdmissionProofWindows PASS 68.21s（真实执行非
  SKIP）。
- 腿 3 正式状态：`-Status` = {"ok":true,"exists":true,"valid":true,
  "subjectAccount":"pfrail-agent","kind":"dedicated"}；状态文件持久安装于
  %LOCALAPPDATA%\ProofRail\agent-runner-admission.json（② 转真）。
- ③ = proven（P134：50 轮 kill 矩阵 verdict=proven，仅 c6slot 构建；默认
  构建恒 unproven、fail-closed）。
- 三前置 = 真/真/真（仅 c6slot 构建口径），A3 起跑条件满足。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：P127 C1 三前置 → P133 落地 ② 机制（生产仍 false、两条用户腿
  UNCOVERED）→ P134 落地 ③ proven（仅 c6slot）→ 〇.5 腿闭环 ② 转真 →
  本片 = 主线 A3 真实 dispatch 试点（含生产选择面启用形态重裁 + 两项裁定）。
- 判据输入：
  1. v114 快照 §四/§六 docs/t027/CHECKLIST_v114{,_EN}.md（下一项 = 主线 A3
     待点名；本片即点名落点）；
  2. P132 报告 docs/validation/p132-s2-real-dispatch-startup{,_EN}.md
     （方案书 §3 子项 3 试点口径 + 停点裁定 a/b + ADR-058）；
  3. P134 报告 docs/validation/p134-s2-durability-evidence-production
     {,_EN}.md（③ proven 口径 + c6slot 反外推 + OB-165/166 例外登记）；
  4. P133 报告 docs/validation/p133-s2-byok-acl-admission{,_EN}.md
     （② 机制 + C1 主体绑定 + 残余 R-1…R-10）+ 证据包
     docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/
     README.md；
  5. CONTRACTS C1（CN `:239` / EN `:233`）、B1/B2（CN `:243`/`:245`）：
     升级前置 (i)(ii)(iii) + 四重否定保险 + 记录类覆盖边界 + C1 三前置判定
     （行号以磁盘为准）；
  6. P127 报告 docs/validation/s2-assembly-identity-wiring-2{,_EN}.md
     （三缺口实现：生产选择面门禁 + Step 6b + Windows 耐久证据驱动解析）与
     P123 报告 docs/validation/s2-assembly-identity-wiring{,_EN}.md
     （P1 装配半面）；
  7. P122 报告 docs/validation/s2-pre-reassessment{,_EN}.md §4（S-G1 重评
     触发条件与 S-G8 复验输入口径）与 P121/P124 证据包
     docs/validation/evidence/P121-S2-SG8-REVALIDATION/、
     P124-S2-SG8-REVALIDATION-2/（复验输入形态参照）；
  8. ADR_REGISTER{,_EN}.md 内 ADR-051（双轨① 试点口径）/ ADR-052 ③
     （不引入 K3.1 Pro 对照案 + 冲突消解）/ ADR-053 a-i（选择面形态 = 门禁 +
     管道、cli.go 零改动）；
  9. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
  10. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2 / §5.2 / §7.5 / §7.7 /
     §12.1 / §13.1。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) Max；① = deep-reasoner + DeepSeek
  V4 Pro (deepseek) 1+1（方案书 + 停点整改后复核；单案不双打；Sol/Neon 不
  出场 ① 位）；
  ② = prfrail-implementer + Flash 必派；③ = prfrail-tester + Flash 必派 ≥1
  （G7-g）；⑤ = deep-reasoner + V4 Pro 1+1；⑥ = independent-reviewer +
  MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = 必抽 1 次（触「身份」+「所有权」+「停机」触发词——受管身份真实
  run / 凭据 / 成对回滚全触；⑦ 前、不附清单、另计 +1、Codex 常规档；不推进
  窗口）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档（高风险行
  1+4 = 1 终审 + 4 复审，第 2、3 次复审收窄输入，第 4 次只核第 3 次 Medium+
  闭合路径）+ Gemini 4 Neon (copilot) Extra High 交叉 1（§5.2 组合条款、
  双腿同环排期——P113 教训；组合计数按两轮；触凭据/ACL/机器状态/身份 ⇒
  深水轮 ⇒ 深度档必选、Codex/Carbon 不得单独承担；本消息 = 用户同轮授权
  Max）；
  ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) ×3（按需实派、未派如实登记）；探针 = 0。
- K3.1 Pro 本片不派（红队位限高风险片；任何启用须 §1.7.4 另授）。
- **② 整改角色临时升级授权（用户 2026-12-22 本消息预授权）**：仅当 ⑦ 复审
  额度用尽且残余问题缺口较大时，② 整改角色可由 Flash 临时升级为
  DeepSeek V4 Pro——下不为例；须按 ADR-054 / ADR-061 先例登记 ADR（比照
  条款）、回执如实标注、不得作为先例；其余角色与档位不变。

三 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（真实候选 dispatch 与
  试点执行面本机完成，A7/P134 先例）；探针 0；是否需提升腿由停点 1 d 裁定
  （提升腿由用户本人执行）；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 +
  gofmt/build/vet/linux vet/go test ./... + npm contracts（157）+ 双语六形状
  + numstat 对称 + G4b unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P135 段双语新增（全字段）；R/D = 0
  基线；临时件 tmp/P135-S2-REAL-DISPATCH-PILOT/（⑧c 前只增不删）；三件落盘
  （00-briefing.md 本消息存档 + freedom-list.md + input-list.md，比照 P134
  证据包骨架）；OB-161 六字段回执件逐次落盘；DEV_PLAN P1.9 P135 行；ADR
  顺延预告 = ADR-062（停点 1 裁定后登记）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `9af1840`；porcelain 0；
  准则 v1.99；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed = 步骤 0
  实测值）；滚动窗口 v112=257 / v113=258 / v114=259（no-tail）；机械读数
  ADR 61 / OB 166 / DR 23 / 顺延 33；sessbridge 零改动。
- tmp 顶层实测照录：基线参考 = `.gitkeep` + `byok-chain.json`（〇.5 腿 1
  产出，本片消费、⑧c 清理）+ `gates-cache/`（§5.1 运行时缓存例外集，不
  动）；若 `P133-S2-BYOK-ACL-ADMISSION/`（〇.5 腿 2 执行产物）仍在 ⇒ 如实
  照录并提请用户处置，不计本片 D；⑩ 前终态回读按 §5.1 五条读数执行（含
  例外集排除口径，byok-chain.json 须已清理、tmp 恢复单件 `.gitkeep`）。

五 必读清单：同「一 判据输入」10 项 + v114 快照 §二（P133 事实包）。

六 执行要点（缺一退回）
- 试点单轨 [PILOT]：指标按 §12.1、观察期/通过判据由停点 1 锁定；试点通过
  ≠ S-G8 解锁（ADR-051 硬边界句）；通过后默认构建是否启用 c6slot 另行裁定，
  不随本片；
- 生产选择面：cli.go 启用形态重裁（停点 1 b 锁定命令面/旗标面/c6slot 接线
  面）；生产默认构建保持 fail-closed unproven 不动；试点候选构建 = c6slot；
- 受管身份真实 run：pfrail-agent + 正式准入状态（② 真）+ SeBatchLogonRight
  已授；permit Claimed 线性化、R first-dispatch、completed 六事实互异、
  usage 严格解码 + 结算可审计；成对回滚 = ACL 成对 + 基线零差异 + 回滚残留
  零；失败绝不冒充通过、如实登记 R；
- 门表 s1-exit{,_EN}.md 零改动；零准则（v1.99）/ CONTRACTS / schemas /
  fixtures（157）/ tools/gates/** 判据本体改动（生产选择面改动面仅限停点 1
  裁定范围）；
- G4b/G6-4 规避；DR-23 观察中（再现同断言串仅如实登记）；探针 0；提交信息
  英文 `<type>: <summary>`、git add <具体文件> 禁 -A。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对 docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md（双语
  镜像，含 §12 回填槽 + 试点指标章 §12.1 口径）；证据包
  docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/（MANIFEST +
  SHA256SUMS 同轮）；台账 P135 段 + 状态行 + 完成记录
  （docs/t027/REMAINING_SLICES{,_EN}.md）；docs/DEV_PLAN{,_EN}.md P1.9
  追加 P135 条目（§1.8.2）；ADR 按需 ADR-062（体例 ADR-052：生产选择面启用
  形态重裁 + c6slot 决策 + [PILOT] 裁定；若触发 ② 升级条款另按 ADR-054/061
  比照登记）；生产选择面代码（cli.go 等，仅停点 1 裁定面）；cjk-newwords
  按需（unknown 即停报）。
- 不动（显式列全）：准则、CONTRACTS、门表 s1-exit、v114 及更早快照（冻结）、
  P124–P134 报告对与证据包、schemas/fixtures（157）、README、INSTALLATION
  {,_EN}、OPERATIONS{,_EN}、ARCHITECTURE/BUSINESS_WORKFLOWS（若连带波及 ⇒
  停报）、SECURITY（若连带信任边界 ⇒ 停报）、tools/gates/**、sessbridge。
- 预告：P135 闭环后按 §13.3.2 触发 v115 快照（每 2 片 = P134+P135 或事件
  触发，须用户另行点名）。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不 commit/push（停于 ⑩ 报授权）、
  不做 gitee、全档不得加轮（② 升级条款为唯一例外且须 ADR 登记）、不得自动
  代裁、试点通过不宣称解锁。

九 回执：首行 P135: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-22；
  理由 = v114 §四/§六 待点名主线 A3 + 〇.5 腿闭环（② 真）+ P134 闭环（③
  proven）+ 本起跑消息两项裁定；依据 = 本起跑消息 + v114 快照 §六）；〇.5
  前置读数复述（②/③ 各一条）；停点 1 五项候选回执（推荐 + 风险标注）；⑩
  报授权不提交（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生），
  仅 origin SSH）；回执附 v115 快照触发预告。
