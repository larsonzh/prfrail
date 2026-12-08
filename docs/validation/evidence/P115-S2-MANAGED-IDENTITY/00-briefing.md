# 00-briefing：P115 起跑消息（用户原文逐字转录）

切片：P115 S2-MANAGED-IDENTITY S2 受管身份落地片（guard 令牌派生与观测受管身份化 · 实现/行为变更 · 中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4 Pro (deepseek)，Max 档——中高风险实现片，按 2026-12-03 档位策略全程 Max；升档依据 = §13.1.8 第 1 类（底层 spawn/令牌/句柄语义），本起跑消息即同轮授权，升级非降级无需 OB-37）。本片 = P115，实现片（行为变更），片名 = S2-MANAGED-IDENTITY，P114 路线图子片 1。目标 = 落地受管身份/令牌形态（ProcessSpec 身份描述 + Windows 令牌派生 A1/B1 + guard 观测受管身份化），是 S-G1/S-G8 解锁（P112 方向 1）的第一步。本片零契约改动（契约修订留子片 3）、探针 0、不装配真实候选 run（留子片 4）。

关键锚点（步骤 0 实测核对，以仓库实况为准）：
- HEAD / origin = b4a20f1；porcelain = 0；准则 = v1.95（本片不改）
- SELFTEST = 820/820；三作用域 TOTAL_FAIL=0
- 机械读数 ADR 51 / OB 157 / DR 21 / 顺延 33（序列终结）
- tmp 顶层两件：.gitkeep / gates-cache
- 快照 v97 (docs\t027\CHECKLIST_v97{,_EN}.md) 刚闭环（滚动窗口 v95/v96/v97 = 229/243/236）

〇 切片标识与停点 1
- 编号 P115；标识 S2-MANAGED-IDENTITY；分级 [SLICE]；类型 = 实现（行为变更）；规模 M；中高风险（安全语义 guard / 机器状态 / 底层 spawn 与句柄传递 = §13.1.8 第 1 类）；
- 步骤链：0 → ① 实现方案书（令牌派生选型 + guard API 形态 + 观测切换 + 测试夹具纪律 + §12.1 试点逐条评估）→ 停点 1（方案裁定）→ ② 实现 → ③ → ④ → ⑤ → ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）；
- 模型：主控 = DeepSeek V4 Pro (deepseek) Max（§13.1.8 第 1 类同轮授权升档，全程一档）；①⑤ = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；② = prfrail-implementer + Flash；③ = prfrail-tester + Flash；⑧ = prfrail-documenter + Flash；⑥ = independent-reviewer + MAI Code 2 Flash (copilot) 必做 ≤3（代码片，§7.2 三条件不成立）；⑦ = independent-reviewer + GPT-6.2 Sol (copilot) 深度档 Max 主读 1+3 + Gemini 4 Neon (copilot) Extra High 交叉复核 1 读（本片触句柄/ACL/安全语义 ⇒ §5.2 适用域排除句禁止 Codex 常规档单独终审，深度档为必选；组合双腿同环排期——P113 教训，硬；额度 = 高风险行 §7.5 1+3，同 P112/P113 先例；Sol Max 取档 + 组合双腿经本起跑消息同轮授权）；盲审 = 必抽 1 次（触「身份」语义 §7.7 三触发词；⑦ 前、不附清单、另计 +1、常规档 GPT-5.3-Codex）；批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) 实派 ≥2 次（§13.1.7 下限；枚举/长文档摘录/数字核对/diff 提取/双语镜像检查，建议 3–4 次）；探针 0；
- 停点 1 五项候选：a 令牌派生方案（A1 专用账户令牌来源选型 = LogonUser+凭据 / 服务令牌 / S4U 对比；A1 与 B1 同片落地或拆片；BYOK 先行下的凭据路径）；b guard API 与观测切换形态（ProcessSpec 身份描述字段闭集 current/dedicated/appcontainer/restricted；StartManaged 派生失败 fail-closed、绝不回落操作员令牌；观测函数「本进程令牌 → 受管身份」切换 = 真实令牌 impersonate 逐项探测 vs SID 求值的取舍）；c 测试夹具与机器状态纪律（测试用专用账户的创建 / 清理、成对 apply/revert、Windows 本机预检）；d §12.1 试点逐条判定（[PILOT] 与否）+ ⑦ 档位确认（起跑已定深度档 1+3，停点 1 只确认不改）；e 模型与轮次（不得中途升档）；
- 停止条件（任一命中 ⇒ 停下报终态）：① 方案书出现 Medium+ 设计风险或与准则 / 契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次。

一 背景与目标
- 背景：P114 已裁定 A 为主（A1 专用本地账户优先、A2 备选）+ B1 承担 host-auth 腿 + C 仅对照，附加 BYOK secret 腿先行；本片落地身份 / 令牌机制（A1/B1），ACL 供给留子片 2、冻结锚契约修订留子片 3、S-G8 复验留子片 4；P112 同身份恒拒实证与 C1-r2 环境为对照基线。
- 目标：guard.StartManaged 具备受管身份派生能力且观测按受管身份判定；双平台测试绿；本片不解锁 S-G1/S-G8（ADR-044 附条件 (c) 延续，实施报告明写）。

二 模型与审查链（见 〇；启动前一次性设定，不得中途升档）

三 环境：Windows 本机（实现 + 本地测试夹具；机器状态改动须成对 apply/revert 且经停点 1 裁定）；不开 Ubuntu VM、不开网络代理（Linux 半面守恒由 CI ubuntu 腿覆盖；探针 0 无外部调用）；不 commit/push；⑨ = 三作用域全绿 + SELFTEST 820/820 + go build/vet/test ./... 全绿 + 双语六形状 + numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P115 段双语新增；R/D = 0 基线；临时件 tmp/P115-S2-MANAGED-IDENTITY/；input-list + freedom-list；00-briefing；每次 runSubagent 传 agentName + 限定名 model。

五 必读清单
1. P114 报告对 docs/validation/s2-startup-ruling{,_EN}.md 与方案书 docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md（§2 三方向 / §4 可证伪断言 / §5 子片 1 定义）；
2. 现状代码：internal/adapters/agent_runner_policy_write_guard*.go、agent_runner_policy.go、agent_runner_pinned_cli.go（:294 调用面）、internal/guard/process.go、process_windows.go；
3. docs/CONTRACTS.md :229-:233（本片零契约改动，改动面判据）；
4. ADR-044 / ADR-045 / ADR-049 / ADR-051（ADR_REGISTER :55/:56/:60）；SECURITY.md §1 信任边界；
5. P112 报告对（同身份恒拒实证 + 管理员只读安装目录环境）；DELIVERY_DIRECTIVE §12.1/§12.2/§7.5/§7.7/§13.1.8/§5.2。

六 执行要点（缺一退回）
- 回归测试必须覆盖：派生成功路径、派生失败 fail-closed 拒绝、回落操作员令牌禁止、观测按受管身份判定、双平台（Windows 实测 + Linux 既有半面守恒）；§13.1.2 回归测试义务；
- A-neg 守恒反例（给受管主体任一 mutation right ⇒ REFUSED）落地为单测；
- 零契约、零 schema、零门表、零准则改动；G4b 新字预检。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
必改：台账 P115 段与完成记录（双语）；报告对 s2-managed-identity{,_EN}.md（新增）；证据包 docs/validation/evidence/P115-S2-MANAGED-IDENTITY/。
不动（显式列全）：DELIVERY_DIRECTIVE（v1.95）；门表 s1-exit{,_EN}.md；CONTRACTS / schemas（契约修订留子片 3）；ADR_REGISTER{,_EN}.md（本片无新 ADR）；SECURITY.md（信任边界条文待 enforcement 真实接入后由子片 4 / S2 前重评片统一更新，本片机制落地不改条文，实施报告如实声明）；DEV_PLAN{,_EN}.md（S2 片不回写）；CHECKLIST_v97 及更早；P114 / P112 / P113 报告对与证据包、B2 报告（冻结不追改）。

八 边界：不做 ACL 供给（子片 2）、不做契约修订（子片 3）、不装配真实候选 run（子片 4）、不 commit/push、不做 gitee、探针 0、全档不得加轮。

九 回执：首行 P115: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-08；理由 = P114 路线图子片 1、S-G1/S-G8 解锁第一步、§13.1.8 第 1 类升档；依据 = 本起跑消息 + v97 快照 §四队列 + P114 报告对）；停点 1 五项候选回执（推荐 + 风险标注，不得自行决定）；⑩ 报授权不提交。
