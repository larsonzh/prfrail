【P133 起跑消息 · 切片 S2-BYOK-ACL-ADMISSION（BYOK/ACL 供给与准入 · 实现类 ·
M 档中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，**Max 档**——本片为实现类
M 中高风险片，依据 = 2026-12-03 档位策略「中高风险片（代码/契约/并发/真实候选
类）⇒ 全程 Max」+ 2026-12-15 主控选型策略「主控全程 Flash、含中高风险片，质量
由 ①⑤⑦ 审查链吸收」；唯一安全阀 = Flash 连续 ≥2 次行为漂移 ⇒ 停报用户升
V4 Pro）。本片 = P133，片名 = S2-BYOK-ACL-ADMISSION，来源 = v113 快照 §四/§六
「主线 A2 起跑点名」+ 用户 2026-12-20 点名（本消息即点名与起跑授权）。本消息
自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P133；标识 S2-BYOK-ACL-ADMISSION；分级 [SLICE]；类型 = 实现类
  （ACL 供给与准入执行 + BYOK secret 腿供给；零门表/契约/准则改动）；
  规模 M；中高风险（触 ACL 安全语义 / 凭据 / 机器状态；同 P115/P116/
  P123/P127 类）。
- 目标（P132 方案书 A2 交接面，停点 1 裁定 b 已确认不含耐久证据生产）：
  复用 p116-acl-lib.ps1 唯一 ACL 写入路径 + 四槽 deny 矩阵实际施加 +
  准入证明采集 + BYOK 五键供给 + P127 三前置之② 转真；三段式顺序 =
  ① ACL 供给 → ② 准入证明 → ③ 解除 ②（**必要非充分**：② 真后三前置 =
  真/真/假，C1 门禁仍拒非 current，不宣称解锁）；P116 四条复用口径 =
  (a) icacls 合并改写根因（deny 不假定存活，enforcement 点 = guard 冻结
  观测）、(b) 四槽 deny 矩阵 + 继承纪律（deny 权利集 = installSource*
  MutationRights 文件 7 权/目录 7 权，不含 traverse/read）、(c) P117/P118
  DACL 存在性对等判定（不比完整 SDDL 恒等）、(d) 成对幂等 + 精确逆
  （restoral zero-difference）+ 残留零四类。验收断言候选：apply 幂等 /
  revert 精确逆 / 残留零四类 / 四槽观测 0 rights + `:1` 摘要封存 / 五键
  PRESENT=True + ProofRail MATCHES>0 / ② 结构式转真落盘。
- 步骤链：0 → ① 实现方案书 → 停点 1（方案裁定）→ ② 实现（触
  tools/agent-probe/s2-acl 与 internal 生产代码 ⇒ 必派）→ ③ 契约事实
  核对（必派 ≥1，G7-g）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审 1 → ⑦ →
  ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：
  a 实现方案（四槽 deny 施加顺序与成对纪律 / 准入证明采集与 `:1` 摘要
     封存口径 / BYOK 五键供给时点与方式（secret 腿先行 = P114 裁定 a）/
     ② 转真落盘形态与「必要非充分」表述）+ ⑦ 已锁定复核（Sol Max 深度档
     M 档 1+2 + Neon 交叉 1，本消息已授权，不重开除非用户另裁）；
  b 双语等价与守恒计划（G6-4/G4b 规避）；
  c 波及面与文档同步清单逐项核对（含 DEV_PLAN P1.9 回写 + 门表
     s1-exit 零改动声明 + ADR 按需 ADR-059）；
  d 环境确认（Windows 本机、不开 VM/代理、探针 0；A1 提升腿执行人 =
     用户本人、不并入 ACL 成对）；
  e 试点与轮次确认（是否对 A2 挂 [PILOT] 单轨——推荐不挂、试点候选推迟
     A3（P132 停点裁定口径）；本片默认非试点、无顺延；含 ⑦ 锁定确认）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 设计/实现出现 Medium+ 风险或与
  准则/契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；
  ④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定；停点 1 必须等用户
  真实裁定。

一 背景与判据输入（全部只读引用，磁盘为准）
- 背景：S2 前置全部收束（P114 选型 → P115 受管身份 → P116 供给资产（经
  P117/P118 收束）→ P120 身份证据 → P126 协议先行 → P127 三缺口实现 →
  P131 后重评 → P132 装配启动裁定）；P127 三前置现状 真/假/假；本片 =
  把 ②「ACL 供给纪律生效且准入经身份观测域证明」由假转真（P2/P3② 解除
  的第一段），不宣称解锁、不改门表。
- 判据输入：
  1. v113 快照 §四/§六 docs/t027/CHECKLIST_v113{,_EN}.md（下一项 = 主线
     A2 起跑点名；本片即点名落点）；
  2. P132 报告 docs/validation/p132-s2-real-dispatch-startup{,_EN}.md
     （方案书子项 2 + A2 交接面：范围 / 验收断言 / 共同硬边界）；
  3. P114 报告 docs/validation/s2-startup-ruling{,_EN}.md §2（停点 1
     裁定转录：方向 1 选型 A1 优先/A2 备选 + B1 host-auth 腿 + C 仅
     Linux 对照 + BYOK secret 腿先行）；
  4. P116 证据包 docs/validation/evidence/P116-S2-ACL-PROVISION/
     （01-arch/01-arch-design.md §2/§3/§5、diag-sddl.txt 等：四槽 deny
     矩阵 / icacls 合并改写根因 / p116-acl-lib.ps1）；
  5. P117 报告 docs/validation/validation-report-P117{,_EN}.md 与 P118
     报告 docs/validation/p117-fix-revert-restoral{,_EN}.md（DACL 存在性
     对等判定 + 成对 revert/restoral 口径）；
  6. P127 报告 docs/validation/s2-assembly-identity-wiring-2{,_EN}.md
     §2 三前置真值表（真/假/假）+ §3.1 三缺口实现 / §3.2 覆盖矩阵（② 的
     解除形态）；
  7. CONTRACTS A5 CN `:237` / C1 CN `:239`（准入判据句 + 生产选择面边界）；
  8. P124 报告 docs/validation/s2-sg8-revalidation-2{,_EN}.md §4 ②
     （BYOK 五键口径与现状 PRESENT=False/0）；
  9. P131 报告 §5.5（提升腿回传终态口径：2026-12-17 全绿，不重测）；
  10. 门表 docs/validation/s1-exit{,_EN}.md（零改动声明）；
  11. 准则 docs/DELIVERY_DIRECTIVE{,_EN}.md §1.8.2 / §5.2（深度档 + 排除
      句）/ §7.5（M 档 1+2）/ §7.7（盲审触发词）/ §13.1；
  12. P126 报告 docs/validation/s2-identity-observation-durability-protocol
      {,_EN}.md（B1 记录类覆盖边界，准入证据采集面参照）。

二 模型与审查链（启动前一次性设定，不得中途升档；每次 runSubagent 传
  agentName + 限定名 model）
- 主控 = DeepSeek V4.1 Flash (deepseek) **Max**（漂移安全阀见上）；
  ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1（实现方案书 + 停点
  整改后复核；**单案，不双打**）；
  ② = prfrail-implementer + Flash 必派（触生产代码/ACL 脚本面）；
  ③ = prfrail-tester + Flash 必派 ≥1（G7-g）；
  ⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；
  ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
  盲审 = **必抽 1 次**（触「身份」触发词——供给目标 SID = 受管身份 SID +
  准入证据；是否叠加「所有权」触发词于 ⑦ 前判定并登记理由；⑦ 前、不附
  清单、另计 +1、Codex 常规档；不推进窗口）；
  ⑦ = independent-reviewer + GPT-6.2 Sol (copilot) Max 深度档（**M 档
  1+2** = 1 终审 + 2 复审，第 2 次复审收窄输入）+ Gemini 4 Neon (copilot)
  Extra High 交叉 1（§5.2 组合条款、**双腿同环排期**——P113 教训；本消息
  = 用户同轮授权）；触 ACL/凭据/机器状态 ⇒ §5.2 排除句（Codex/Carbon 不
  得单独承担触 ACL 语义深水轮终审）⇒ 深度档必选（P115/P123/P127 先例）；
  ⑧ = prfrail-documenter + Flash 实派；
  批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) ×3（batch1 实现锚点与
  既有证据读数核对、batch2 报告对双语镜像比对、batch3 台账/DEV_PLAN
  一致性）；
  探针 = 0。
- **K3.1 Pro 本片不派**（红队位限高风险片；任何启用须 §1.7.4 另授）。
- ⑦ 额度用尽仍余 Medium ⇒ 停报升级，不自行加轮。

三 环境：Windows 本机；**不开 Ubuntu VM**（ACL/guard 面全为 Windows 资产；
  Linux 对照引用 P114 方向 C 结论不重测）；**不开网络代理**（推送 SSH、gh
  直连）；探针 0；**A1 提升腿（专用本地账户创建/凭据轮换）= 用户本人执行**
  （P117/P124 形态，不并入 ACL 成对，P116 01-arch §3.1）；⑨ = 三作用域
  TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/go build/go vet/go test ./... 全绿
  + npm contracts（fixtureCount=157）+ 双语六形状 + numstat 对称 + G4b
  unknown=[]。

四 步骤 0 必做（§13.1）：锚点核对；台账 P133 段双语新增
  （docs/t027/REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P133-S2-BYOK-ACL-ADMISSION/（⑧c 前只增不删）；input-list +
  freedom-list + 00-briefing 三件落盘；OB-161 连带执行项 = 每次
  runSubagent 后即时落盘六字段回执件 {role, model, stage, startedAt,
  reason, retryOf} 至 tmp/P133-*/06-dispatch-receipts/（⑧a 归档进证据包）。
- 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = `7b6c7d8`；porcelain
  0；tmp 顶层 = .gitkeep + gates-cache 两件；sessbridge 零改动；准则 v1.99；
  SELFTEST 849/849；三作用域 TOTAL_FAIL=0（ci changed = 步骤 0 实测值，
  如实记录）；滚动窗口 v111=256 / v112=257 / v113=258（no-tail 口径）；
  机械读数 ADR 58 / OB 164 / DR 23 / 试点顺延独立登记位 = 33。

五 必读清单：同「一 判据输入」12 项 + v113 快照 §二（P132 事实包）。

六 执行要点（缺一退回）
- 实现面硬边界：p116-acl-lib.ps1（tools/agent-probe/s2-acl/）= **唯一 ACL
  写入路径**（不新增 icacls 调用面）；四槽 deny 矩阵按 P116 01-arch
  §2.1/§2.2（run root 本层无 (OI)(CI)、策略目录带 (OI)(CI)、制品/锚显式
  施加、workspace 显式 allow (OI)(CI)M）；deny 主体仅 dedicated SID
  （restricted 不施加，防连坐操作员 P116 01-arch §3.2）；成对 apply/revert
  + 幂等 + 精确逆 + 残留零四类；准入证明 = guard 逐槽逐权观测 + `:1`
  身份观测域摘要封存，A5 判据 = 目标 SID + 同一绑定受管令牌 + 适用
  mutation rights 均被拒绝；mutation right 判 REFUSED 仅作拒绝证据不作
  准入证据（CONTRACTS `:237`）；② 转真 = 以准入证明落盘为准、必要非充分，
  不宣称解锁；
- 门表 s1-exit{,_EN}.md **零改动**；零准则规则语义（v1.99 不动）、零
  CONTRACTS（若实现面触及契约语义 ⇒ 停报按协议先行另裁）、schemas/
  fixtures（157）零改动、`tools/gates/**` 判据本体零改动；
- G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」；
- DR-23 观察中：guard 时序测试再现同断言串仅如实登记、不主动修；
- 探针 0；提升腿引用 P124/P131 回传终态口径（不重测）。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对 docs/validation/p133-s2-byok-acl-admission{,_EN}.md
  （双语镜像，含 §12 回填槽）；证据包
  docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P133 段 + 状态行 + 完成记录）；
  **docs/DEV_PLAN{,_EN}.md P1.9 追加 P133 条目**（§1.8.2 产品任务登记口径；
  P133 为 S2 主线片）；
  docs/ADR_REGISTER{,_EN}.md（按需：若停点 1 裁定含供给/准入决策记录，
  体例 ADR-052，编号顺延 ADR-059；预期按需）；
  tools/gates/cjk-newwords.txt（按需，unknown 即停报）。
- 不动（显式列全）：准则 docs/DELIVERY_DIRECTIVE{,_EN}.md（v1.99）；
  docs/CONTRACTS{,_EN}.md；门表 docs/validation/s1-exit{,_EN}.md（零改动）；
  docs/t027/CHECKLIST_v113{,_EN}.md 及更早快照（冻结）；P124–P132 报告对
  与证据包（冻结不追改）；schemas/ 与 fixtures（157 不变）；README.md；
  SECURITY.md（若连带信任边界叙述 ⇒ 停报，不自行改）；tools/gates/**
  （判据本体）；sessbridge 仓库。
- 预告（不属本片范围）：P133 闭环后按 §13.3.2 触发 v114 快照（每 2 片 =
  P133+P134 或事件触发，须用户另行点名）。

八 边界：不自行解锁 S-G1/S-G8、不改门表、不 commit/push（停于 ⑩ 报授权）、
  不做 gitee、全档不得加轮、不得自动代裁（§1.7.5）。

九 回执：首行 P133: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-20；
  理由 = v113 §四/§六 待点名 + 本起跑消息（主线 A2 供给/准入实现）；
  依据 = 本起跑消息 + v113 快照 §六）；停点 1 五项候选回执（推荐 + 风险
  标注）；⑩ 报授权不提交（2 commit + 2 push 声明：主提交 + §11.2 回填，
  仅 origin SSH，绝不 gitee）；回执附 v114 快照触发预告。