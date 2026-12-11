# 00-briefing（P121 起跑消息逐字落盘）

> 性质：用户 2026-12-11 起跑消息原文（§13.1.10 起跑消息即工件）。本件为新增证据件，⑧c 前只增不删。

【P121 起跑消息 · 切片 S2-SG8-REVALIDATION（S2 实现子片 4 · S-G8 复验 · 验证 + 条件实现 · 中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4 Pro (deepseek)，Max 档——S-G8 判据验证语义 +
真实候选类中高风险片，升档依据 = 2026-12-03 用户档位策略「中高风险片
（代码/契约/并发/真实候选类）⇒ 全程 Max」+ 用户 2026-12-11 起跑裁定同轮授权
（Max 档 + ⑦ Codex 常规档 1+2 + 探针 20 次三项已定死）；升级非降级无需 OB-37）。
本片 = P121，片名 = S2-SG8-REVALIDATION，P114 路线图子片 4。定位 = S-G1/S-G8
解锁路径第四步（子片 1 P115 身份机制 ✅ → 子片 2 P116–P118 ACL 供给 ✅ →
子片 3 P120 身份进冻结锚 ✅ → 本片 S-G8 复验 → 子片 5 S2-PRE-REASSESSMENT）；
本片**不宣称 S-G8 解锁**（退出 = 证据包交子片 5 重评建议）。本消息自包含：
引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P121；标识 S2-SG8-REVALIDATION；分级 [SLICE]；类型 = 验证复验 + 条件
  实现（死代码删除必改）；规模 M；中高风险（触 S-G8 门禁判据验证语义 +
  真实候选类）。
- 步骤链：0 → ① 复验执行计划书（七项口径逐项执行计划 + 四反例计划 + 探针
  预算分配 + 环境/波及面）→ 停点 1（计划裁定）→ ② 执行（实跑 + 死代码删除）
  → ③ → ④ → ⑤ → ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：a 七项口径逐项执行
  计划（每项环境 + 命令形态 + 实测读数 + 判定四列；预算内不可执行项如实归因）；
  b 四反例执行计划与口径确认（P114 停点 1 裁定 b 定「四反例 = 守恒 / 身份回归 /
  S1 同身份对照 / 平台等价」；方案书 §4 原文写「反例（至少 3 个）」、路线图表写
  「三反例」——以裁定四反例为准全量执行，计划书明确列全四条）；c 探针预算分配
  计划（额度 = 20 次，用户 2026-12-11 已裁定；① 逐项分配，计划书预算超 20 即停
  报用户追加）；d 环境（Windows 本机为主；Ubuntu VM 默认不开、C 对照由 CI ubuntu
  腿 + 平台等价反例文书核对覆盖；不开网络代理——若真实候选 API 直连不可达，
  停点 1 报用户裁定）；e 死代码删除实现面 + 试点确认（§12.1 逐条 + ADR-051
  双轨① ⇒ 非试点、无顺延登记）+ 模型与轮次确认（起跑已定，只确认不升档）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 计划书出现 Medium+ 设计风险或与准则/
  契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；
  ⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次。

一 背景与判据输入
- 背景：P114 已裁定 A 为主（A1 优先）+ B1 host-auth 腿 + C 仅对照、BYOK 先行；
  子片 1/2/3 已收束（受管身份机制 / ACL 供给 / 身份证据进冻结锚均已入库，v101
  快照 §二事实包）；P112 按用户 2026-12-05 方向 2 收窄收口（Windows S1 同身份
  主机结构性 blocked，fail-closed 为预期设计，裁定原文 =
  docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md）。
- 判据输入（P114 方案书 §4，全部只读引用）：
  判定式 S-G8-unlockable := P1 ∧ P2 ∧ P3
  - P1（enforcement 真实接入落地）：guard StartManaged 身份派生 + 观测切换为
    受管身份、装配路径真实使用——子片 1/2/3 已落地，本片核验证据锚
    （internal/guard、runtime_agent.go:1502/:1505 注入面、identity-aware 观测
    入口 :89–:104）。
  - P2（S1 同身份恒拒解除实证）：以受管身份跑 guard 预检得 0 rights 且返回
    nil；Step 6b 通过；真实 dispatch 发生（探针 20 次内执行）；S1 对照件摘要
    仍为 sha256:3bc7b850…7fe5eb。
  - P3（七项验收口径可执行且通过）：P108 §4.3 表逐行（docs/validation/
    s2-enforcement-hookup.md :70–:82：host-auth 认证可用性 / BYOK 禁闭与注入 /
    正向 run 端到端 completed+六事实+pid 对账 / 三态注入 / 计量解码 / 矩阵对照 /
    负例注入非 completed 终局）。
  - 四反例（P114 停点 1 裁定 b）：守恒（给受管主体任一 mutation right ⇒
    REFUSED、零 dispatch）/ 身份回归（受管令牌不可派生 ⇒ 启动与 guard 均拒、
    绝不回落操作员令牌）/ S1 同身份对照（同布局操作员令牌复测 ⇒ 仍 REFUSED 且
    摘要不变）/ 平台等价（C 宿主证据写作 Windows 面证据 ⇒ 断言整体作废）。
  - 推翻条件（§4）：受管进程实际以操作员令牌运行；guard 观测仍判操作员令牌却
    返回 nil；ACL 供给后 REFUSED 归因不可复现；Step 6b 通过但七项任一不可执行。
    任一成立 ⇒ 断言推翻、S-G8 维持 blocked（复验如实记录，不虚报不粉饰）。

二 模型与审查链（启动前一次性设定，不得中途升档）
- 主控 = DeepSeek V4 Pro (deepseek) Max（用户裁定定死）；①⑤ = deep-reasoner
  + DeepSeek V4 Pro (deepseek) 1+1；② = prfrail-implementer + Flash；③ =
  prfrail-tester + Flash（必派 ≥1，G7-g）；⑧ = prfrail-documenter + Flash
  （实派，P119 注记不重演）；⑥ = independent-reviewer + MAI Code 2 Flash
  (copilot) 必做 ≤3（触 §7.2.1 ③ 门禁判据语义）；
- ⑦ = independent-reviewer + GPT-5.3-Codex (copilot) 常规档 1+2（§7.5 M 行
  额度；触门禁判据验证语义、不触契约语义 ⇒ 常规档；用户裁定定死）；
- 盲审 = 必抽 1 次（触「身份」观测语义，§7.7 三触发词；⑦ 前、不附清单、另计
  +1、常规档 Codex）；批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) 实派 3 次
  （batch1 七项口径与 P108 §4.3 表现状核对、batch2 P114 §4/§5 判据链与四反例
  核对、batch3 双语镜像比对）；
- 探针 = **20 次**（用户 2026-12-11 裁定（先 10 后加至 20）；P108 §4.2 口径：
  pinned CLI + 显式模型名（禁 auto）+ `--max-ai-credits` 下限 30；逐项分配见
  停点 1 候选 c）。

三 环境：Windows 本机（复验与本地测试；机器状态改动须成对 apply/revert 且经
  停点 1 裁定）；不开 Ubuntu VM（Linux 半面守恒由 CI ubuntu 腿覆盖）；不开网络
  代理（推送 SSH、gh 直连；探针 API 直连不可达时停点 1 报用户裁定）；⑨ =
  三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + go build/vet/test ./... 全绿 +
  npm contracts 157 + 双语六形状 + numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P121 段双语新增（docs/t027/
  REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P121-S2-SG8-REVALIDATION/（⑧c 前只增不删）；input-list + freedom-list +
  00-briefing 三件落盘；每次 runSubagent 传 agentName + 限定名 model。
  - 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = 9ee38b7；porcelain 0；
    准则 v1.96（本片不改）；SELFTEST 849/849；三作用域 TOTAL_FAIL=0；tmp 顶层
    = .gitkeep + gates-cache；滚动窗口 v99=280 / v100=253 / v101=249；机械读数
    ADR max=51 / OB max=158 / DR max=22 / 试点顺延独立登记位=33。

五 必读清单
1. P114 报告对 docs/validation/s2-startup-ruling{,_EN}.md（停点 1 裁定 a–e，
   尤其 b「四反例」与 c「路线图」）+ 方案书
   docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md
   §2 三方向 / §4 判定式与反例与推翻条件 / §5 路线图子片 4 行（L81）；
2. P108 报告 docs/validation/s2-enforcement-hookup{,_EN}.md §4.2 验证环境 /
   §4.3 七项验收口径表（:70–:82）；
3. P112 报告 docs/validation/s2-sg8-validation{,_EN}.md（方向 2 收口、七项
   逐项状态、结构性 blocked 归因）+ 裁定原文
   docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md；
4. P115 报告 docs/validation/s2-managed-identity{,_EN}.md；P116 证据包
   docs/validation/evidence/P116-S2-ACL-PROVISION/（17 件）+ P117/P118 报告对
   + tools/agent-probe/s2-acl/ 四脚本；P120 报告
   docs/validation/s2-identity-evidence{,_EN}.md（:1 域与四槽守恒口径）；
5. docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8；v101
   快照 docs/t027/CHECKLIST_v101{,_EN}.md §四/§五/§六；
6. 死代码现场 internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go
   :231（identityTestSealDirectory，全包零调用）。

六 执行要点（缺一退回）
- 七项口径每项落「环境 + 命令形态 + 实测读数 + 判定」四列证据行，未执行项
  写明结构性归因（fail-closed 引用），不得以「未执行」冒充「通过」；
- 四反例全量执行（裁定口径），每反例的 REFUSED/摘要证据固化（hunk + SHA256，
  §11.3 审计证据形态段）；
- 死代码删除：identityTestSealDirectory（:231）删除 + 连带检查
  （identityTestSealDirectoryForDedicatedSubject 被 A1 测试调用、identityTestRunICACLS /
  identityTestCleanupResetACL 多函数共用——均不得删）；删除后 go test ./...
  全绿 + 改动范围声明附固化 hunk + SHA256；
- 零门表、零准则（v1.96 不动）、零 S-G 断言改写、零 CONTRACTS 改动（子片 3 已
  完成）；G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字+行」措辞；
- 不宣称 S-G8 解锁；探针逐次记账（消耗数/剩额），20 次用尽仍有项未跑 ⇒ 停下
  报用户追加，不得超支。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：死代码删除（internal/adapters 1 件）；报告对
  docs/validation/s2-sg8-revalidation{,_EN}.md（双语镜像，含 §12 回填槽）；
  证据包（MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P121 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md P1.9（若波及）；tools/gates/cjk-newwords.txt（按需）。
- 不动（显式列全）：docs/DELIVERY_DIRECTIVE{,_EN}.md；门表
  docs/validation/s1-exit{,_EN}.md；docs/SECURITY.md；docs/CONTRACTS{,_EN}.md；
  README.md；CHECKLIST_v101{,_EN}.md 及更早快照（冻结）；P112–P120 报告对与
  证据包（冻结不追改）；sessbridge 仓库。

八 边界：不做子片 5 重评（不自判 S-G8）、不宣称 S-G8 解锁、不改契约与准则、
  不 commit/push（停于 ⑩ 报授权）、不做 gitee、全档不得加轮、不得自动代裁
  （§1.7.5）。

九 回执：首行 P121: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-11；理由
  = P114 路线图子片 4、S-G1/S-G8 解锁路径第四步、2026-12-03 档位策略中高风险
  片升 Max；依据 = 本起跑消息 + v101 快照 §四队列 + P114 报告对/方案书 §4/§5 +
  用户三项裁定（Max / ⑦ Codex 常规档 1+2 / 探针 20））；停点 1 五项候选回执
  （推荐 + 风险标注，不得自行决定）；⑩ 报授权不提交（2 commit + 2 push 声明：
  主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）。
