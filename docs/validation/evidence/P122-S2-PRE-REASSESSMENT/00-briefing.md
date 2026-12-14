# 00-briefing（P122 起跑消息逐字落盘）

> 性质：用户 2026-12-11 起跑消息原文（§13.1.10 起跑消息即工件）。本件为新增证据件，⑧c 前只增不删。

【P122 起跑消息 · 切片 S2-PRE-REASSESSMENT（S2 实现子片 5 · S-G1/S-G8 重评建议 · 评估类 S · 低风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）】

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4.1 Flash，High 档——低风险评估片，档位依据 =
2026-12-03 用户档位策略「低风险片（docs-only、评估/准备类）⇒ 全程 High」+
用户 2026-12-11 起跑裁定同轮授权；升级非降级无需 OB-37）。本片 = P122，片名
= S2-PRE-REASSESSMENT，P114 路线图子片 5（最后一子片）。定位 = S-G1/S-G8
解锁路径第五步（子片 1 P115 ✅ → 子片 2 P116–P118 ✅ → 子片 3 P120 ✅ →
子片 4 P121 现状复验 ✅（判定式 false）→ 本片重评建议 → 装配身份接线片
（候选立项）→ 再次 S-G8 复验 → S2 前重评）；本片**只出建议、不自行判**、门表
零改动。本消息自包含：引用带仓库相对路径，行号仅定位提示，以磁盘原文为准。

〇 切片标识与停点 1
- 编号 P122；标识 S2-PRE-REASSESSMENT；分级 [SLICE]；类型 = 评估（重评建议）；
  规模 S；低风险（docs-only 评估类；P114 路线图 L82「评估类，不可作试点」）。
- 步骤链：0 → ① 重评建议方案书（建议大纲 + 判定依据汇总 + 门表零改动证明
  形态）→ 停点 1（大纲裁定）→ ② 成文（⑧ 实派）→ ③ → ④ → ⑤ → ⑥ → ⑦ → ⑧a
  → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）：a 重评建议大纲
  （S-G1 建议 / S-G8 建议 / 装配身份接线片立项建议（规模·风险·⑦ 档位·步骤链）/
  P121 三项候选议题处理建议 / 门表零改动证明形态，逐条列）；b §7.7 盲审触发
  复核（默认不抽：评估片无改动面；若 ① 认定触「所有权/停机/身份」触发词则
  必抽、另计 +1、常规档 Codex）；c 环境确认（探针 0、不开 VM、不开代理）；
  d 试点确认（P114 L82 评估类不可作试点 + ADR-051 双轨① ⇒ 非试点、无顺延）；
  e 模型与轮次确认（起跑已定，只确认不升档）。
- 停止条件（任一命中 ⇒ 停下报终态）：① 大纲出现 Medium+ 设计风险或与准则/
  契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达
  3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次。

一 背景与判据输入
- 背景：P114 五子片路线图（1 身份 → 2 ACL 供给 → 3 身份证据进冻结锚 → 4
  S-G8 复验 → 5 本片重评建议）已走完前四片；P121 如实记录判定式
  S-G8-unlockable := P1∧P2∧P3 = false（P1「装配路径真实使用」半面不成立——
  装配零 Identity 接线，缺口 = internal/adapters/agent_runner_replay_dispatcher.go:41
  + internal/adapters/agent_runner_pinned_cli.go:294；P2 dispatch 面不可达；
  P3 ① 通过 / ② R-1 / ③–⑦ 结构性不可执行），S-G8 维持 blocked。
- 判据输入（全部只读引用）：
  1. P114 方案书 docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md
     §4（判定式/四反例/推翻条件）+ §5 路线图 L81–L82（子片 5 行：退出判据 =
     「重评建议（不自行判）+ 门表零改动证明」）；
  2. P121 报告 docs/validation/s2-sg8-revalidation{,_EN}.md（256/256；判定式
     false、七项口径四列证据、四反例全量、探针 1/20、子片 5 三项候选议题）；
  3. P112 报告 docs/validation/s2-sg8-validation{,_EN}.md（方向 2 收口、结构性
     blocked 归因）；
  4. P115/P116–P118/P120 报告对（身份机制 / ACL 供给 / 契约域现状）；
  5. v102 快照 docs/t027/CHECKLIST_v102{,_EN}.md §四/§五/§六；
  6. docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8。

二 模型与审查链（启动前一次性设定，不得中途升档）
- 主控 = DeepSeek V4.1 Flash (deepseek) High（用户裁定定死）；①⑤ =
  deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；③ = prfrail-tester + Flash
  实派 1 次（G7-g 派单存在性自合规；任务 = 建议书事实引用与锚点核对）；⑥ =
  independent-reviewer + MAI Code 2 Flash (copilot) 1 读（输出契约五段）；
- ⑦ = independent-reviewer + GPT-5.3-Codex (copilot) 常规档 1+1（§7.5 S 行
  额度；评估建议不触契约语义 ⇒ 常规档）；
- 盲审 = 默认不抽（停点 1 候选 b 复核后定）；批量辅助 = deep-reasoner +
  GLM-5.3-Flash (glm) 实派 2 次（batch1 P121 报告与 v102 快照事实核对、
  batch2 建议书与 P114 判据链一致性核对）；⑧ = prfrail-documenter + Flash
  实派（P119 注记不重演）；② = 无实现面、不派；探针 0。

三 环境：Windows 本机（纯读报告写建议，零机器状态改动、零执行）；不开 Ubuntu
  VM；不开网络代理（推送 SSH、gh 直连）；⑨ = 三作用域 TOTAL_FAIL=0 +
  SELFTEST 849 起 + 双语六形状 + numstat 对称。

四 步骤 0 必做（§13.1）：锚点核对；台账 P122 段双语新增（docs/t027/
  REMAINING_SLICES{,_EN}.md 全字段）；R/D = 0 基线；临时件
  tmp/P122-S2-PRE-REASSESSMENT/（⑧c 前只增不删）；input-list + freedom-list +
  00-briefing 三件落盘；每次 runSubagent 传 agentName + 限定名 model。
  - 锚点（磁盘实测，漂移先登记）：HEAD = origin/main = a2fd2a5；porcelain 0；
    准则 v1.96（本片不改）；SELFTEST 849/849；三作用域 TOTAL_FAIL=0；tmp 顶层
    = .gitkeep + gates-cache；滚动窗口 v100=253 / v101=249 / v102=251；机械
    读数 ADR max=51 / OB max=158 / DR max=22 / 试点顺延独立登记位=33。

五 必读清单
1. v102 快照 docs/t027/CHECKLIST_v102{,_EN}.md §二（P121 事实包）/§四（队列）/
   §五（观察项）/§六（待裁定）；
2. P121 报告 docs/validation/s2-sg8-revalidation{,_EN}.md（判定式 false 结论、
   七项口径四列、四反例证据、候选议题清单节）；
3. P114 方案书 §4/§5 + P114 报告对 docs/validation/s2-startup-ruling{,_EN}.md
   （停点 1 裁定 a–e，尤其 b 四反例与 c 路线图）；
4. P112 报告 docs/validation/s2-sg8-validation{,_EN}.md + P115/P116–P118/P120
   报告对（S2 四子片现状）；
5. docs/DELIVERY_DIRECTIVE.md §5.2 / §7.5 / §7.7 / §12.1 / §13.1.8；
6. 台账 docs/t027/REMAINING_SLICES{,_EN}.md P121 段（完成记录）与已知缺陷表。

六 执行要点（缺一退回）
- 重评建议**只出建议、不自行判**：不得改写 S-G1/S-G8 门表状态，不得宣称任何
  门解锁；判定式 false 结论逐字如实引用（P121 报告原文口径）；
- 门表零改动证明 = 提交范围不含 docs/validation/s1-exit{,_EN}.md +
  git diff 对门表两文件为空（机械证据落盘）；
- 接线片立项建议须含：名称候选、范围（装配注入面 :1502/:1505 + ProcessConfig
  身份字段 + ProcessSpec 字面量传 Identity）、规模（预计 M–L）、⑦ 档位建议
  （触身份/句柄语义 ⇒ 深度档候选）、探针面与步骤链建议——均标注「建议、
  待用户点名裁定」；
- 三项候选议题（⑤⑥⑦ 整改主体三分类 / 主控脚本手段判定 / 反例③ 跨实例摘要
  口径修正）各给处理建议（固化进准则条款 vs 记录态维持），不本片改准则；
- 零门表、零准则（v1.96 不动）、零契约、零 schema；G4b 新字预检改写规避、
  绝不扩白名单；G6-4 规避「数字+行」措辞。

七 文档同步（§13.1.18，⑧ 把关，漏写即结构缺陷）
- 必改：报告对 docs/validation/s2-pre-reassessment{,_EN}.md（核心产物，双语
  镜像、含 §12 回填槽）；证据包 docs/validation/evidence/P122-S2-PRE-REASSESSMENT/
  （MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b）；台账
  docs/t027/REMAINING_SLICES{,_EN}.md（P122 段 + 状态行 + 完成记录）；
  docs/DEV_PLAN{,_EN}.md P1.9（追加 P122 行，产品任务口径）；tools/gates/
  cjk-newwords.txt（按需，unknown 即停报）；准则 §12.4 与
  docs/ADR_REGISTER{,_EN}.md（仅当登记 OB/额度例外/ADR——预计无，无则不写）。
- 不动（显式列全）：docs/DELIVERY_DIRECTIVE{,_EN}.md（v1.96）；门表
  docs/validation/s1-exit{,_EN}.md（零改动 + 证明）；docs/CONTRACTS{,_EN}.md；
  docs/SECURITY.md；README.md；CHECKLIST_v102{,_EN}.md 及更早快照（冻结）；
  schemas/；P112–P121 报告对与证据包（冻结不追改）；sessbridge 仓库。

八 边界：不自判 S-G1/S-G8、不改门表/准则/契约/schema、不立项（接线片仅建议）、
  不 commit/push（停于 ⑩ 报授权）、不做 gitee、探针 0、全档不得加轮、不得
  自动代裁（§1.7.5）。

九 回执：首行 P122: STARTED + 四要素（裁决人 = 用户；日期 = 2026-12-11；理由
  = P114 路线图子片 5、S-G1/S-G8 解锁路径第五步、2026-12-03 档位策略低风险片
  High；依据 = 本起跑消息 + v102 快照 §四队列 + P114 方案书 §5 L82）；停点 1
  五项候选回执（推荐 + 风险标注，不得自行决定）；⑩ 报授权不提交（2 commit +
  2 push 声明：主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）。

## 事实包（P122 起跑消息的机械转载）

- 起跑消息文件名 `P122 起跑消息`，内容全量转载；无删节。
- 与 P121 的衔接：子片 4 已闭环，本片为子片 5，产物是重评建议而非门改判。
