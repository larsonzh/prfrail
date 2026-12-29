# 归档件 — ① r1 方案书独立评审（deep-reasoner / DeepSeek V4 Pro）（逐字转录）

- 档案：`04-reviews/01-architect-r1.md`；回执：`06-dispatch-receipts/01-role1-r1.md`
- 来源：会话日志 `transcripts/4689b71f-….jsonl` 第 585 行（assistant.message，逐字转录、未改写）
- 说明：本件为评审轮次的原样输出；结论行与严重度口径以本件为准。

---

评审完成。以下为独立架构评审结论。

# P148 方案书独立评审 r1（① deep-reasoner）

## 发现清单

- **High | 草案 §7e「⑦ 低配复核」 | 「同类 v1.100 新窗口第 1 例」计数错误**：P145（ADR-071，2026-12-28）与 P146（ADR-072，2026-12-28）均已按 OB-37 元规则独立登记同型例外（⑦ 低于 M 档行 1+4 字面、§7.5 额度类、v1.100 归零后窗口内）⇒ 若 P148 同轮裁定低配 1 终审+2 复审，按 §1.7.4 (ii)（§12.4 台账与 ADR 登记表合并去重为唯一真值源）为同类**第 3 例** ⇒ 达 §1.7.4 ⑤ 阈值 + §7.5「额度分层被突破后的修订触发」段 ⇒ **不得再以临时授权处置**，必须另立 §7.5 修订片（或用户同轮裁满额 1+4 则不构成例外）。| 修法（可落笔）：「⑦ = M 档行满额 1 终审 + 4 复审（`GPT-6.2 Sol (copilot)` Max）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（主推）；如用户同轮裁定低配 1+2，按 §1.7.4 (ii) 如实登记『§7.5 M 档行低配 · v1.100 窗口同类第 3 例（P145 ADR-071 第 1 例、P146 ADR-072 第 2 例）』并触发 §7.5 修订片义务，不得仅以临时授权处置、不得作先例」。」
- **High | 草案 §7e「K3.1 双案对照裁定项」 | 「同类 v1.100 新窗口第 1 例」计数错误**：K3.1 Pro ① 对照位属「① 位角色-模型绑定外调用（§2.2）」类，同类计数真值源 = P126 OB-162（第 1 例）、P128 OB-164（第 2 例）⇒ P148 = 同类**第 3 例** ⇒ 达 §1.7.4 ⑤ 阈值 ⇒ 不得临时授权；且「v1.100 新窗口」只归零 §7.5 条款，不适用于 §2.2 类。| 修法：「K3.1 双案对照预设**不启用**（沿 P147『① Astra 对照不另加』先例）；若用户同轮启用，按 §1.7.4 (ii) 如实登记『① 位角色-模型绑定外调用 · 同类第 3 例（P126 OB-162、P128 OB-164）』并触发 §2.2 修订片义务，不得作先例、不入白名单」。
- **Medium | 草案 §3「推荐理由 3」 | 「不重开 P137 / P140 已裁事项」与选项 A 自身内容矛盾**：P137 停点 1 已裁「identity/closure 维持禁迁」、P140 已裁「C6 覆盖三名」，选项 A 的修订 1/2 正是经接缝范围句「停下升级用户裁决」出口推翻这两项裁定的落地——「不重开已裁事项」字面不成立，会被 ⑦/盲审直接判中。| 修法：理由 3 改为「经接缝范围句『停下升级用户裁决』出口的正式裁决演进（P147 解锁链候选转正 + 用户 2026-12-29 点名，本片为该出口第二落地）；不重开 P136 机制 D 结论、P140 G1 五名闭集本体、P141 三门粒度重映射结论」。
- **Medium | 草案 §4.3/§4.7 | C6 定义句未列入修订点**：现句 CN `:247`「（C6 定义）C6 指每 requestId 的 **R/C 与 L/T**（launch-intent、terminal-intent）记录文件作为槽文件在首次派发前预建」仍为四类，与同段新的预建全集句（六槽）自相矛盾；P137 有同型先例（盲审 Medium「C6 定义句扩为 R/C 与 L/T」）。| 修法（中英句）：CN 增「修订 3b（C6 定义）：`（C6 定义）C6 指每 requestId 的五名闭集（request-completion、launch-intent、launch-identity、terminal-intent、terminal-closure）记录文件作为槽文件在首次派发前预建：目录项一次性建立、此后永不重建或替换；…（余句逐字守恒）`」；EN「`(C6 definition) C6 means that, per requestId, the record files of the full five-name closed set (request-completion, launch-intent, launch-identity, terminal-intent, terminal-closure) are prebuilt as slot files before the first dispatch: … (the rest stays verbatim)`」；§4.7 守恒清单同步改「C6 定义句（除五名扩展）」。
- **Medium | 草案 §3/§4（激活语义段） | 「四槽观测域」句未列入修订点**：现句 CN `:247`「身份观测域（…）与**四槽**观测域按各自口径独立判定」/ EN `:241`「and the **four-slot** observation domain」，六槽激活后该受管身份写保护观测句与新全集矛盾，且不属守恒清单、不属修订点。| 修法：CN「与六槽观测域（R/C、L/T、`launch-identity`、`terminal-closure` 六槽）按各自口径独立判定」；EN「and the six-slot observation domain (the R/C, L/T, `launch-identity` and `terminal-closure` slots)」。
- **Medium | 草案 §4.6 | 附件 C 表头注记修订不可落笔**：只给「适用对象句」改写 + 「既有句按本修订扩展适用」的引用式描述，缺三处：① 首句括注「R 槽、C 槽与 L/T 槽各自适用」的五类扩展；②「本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算」的改写全文；③ 术语句「`dispatched-unknown` 在 L/T 槽轮次中表示」的五类扩展——停点裁定无法逐字批准。| 修法（最小改写、保留既有句结构）：CN ①「（按单槽自身写管道计，R 槽、C 槽与 L/T、`launch-identity`、`terminal-closure` 槽各自适用；…）」；②「本表对五类槽逐切点适用（允许集不变）；R/C 槽轮、L 槽轮、T 槽轮、`launch-identity` 槽轮、`terminal-closure` 槽轮各自独立复算，禁止跨记录类混算。」；③「表内 `dispatched-unknown` 在 L/T、`launch-identity`、`terminal-closure` 槽轮次中表示…」；EN 镜像同构。
- **Medium | 草案 §5 A-5 | 冻结件清单缺 P143/P144/P147 报告对**：草案 §1 只读输入列了 P143，A-5 却只列「P137/P140/P141/P136/P139/P142 报告对与证据包、v126 及更早快照、P36」；P143/P144/P147 报告对（含 `_EN`）与证据包同为冻结件，缺列会使 ⑨ 机械核验作用域不完整。| 修法：A-5 增「P143 / P144 / P147 报告对（含 `_EN`）与证据包」。
- **Medium | 草案 §7e | 轮次确认不完整**：缺 ③ / ⑤ / ⑥ 三行（P137/P140/P147 体例 e 项均为全量）。| 修法：补「③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派 ≥1（G7-g）；⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1；⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；」。
- **Low | 草案 §4.1 | 「升级前置清单不将未覆盖记录类列入升级后拒绝取值」被改为「未满足前置」却未在 §3 要点 4 列明**：系实际改句，停点授权范围不明确。| 修法：在 §3 要点 4 显式列出该改动并给理由（覆盖扩为五名后「未覆盖」只剩未来新增类，须同时排除「已覆盖但未满足前置」类），或保留原句不动。
- **Low | 草案 §2.2 | 照录 P139 漏限定语**：P139 行 29 原文为「独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%；不得跨格或跨类合并外推」；草案漏「独立同分布假设下」「丢失」「外推」，且前提 P 照录漏「`PrebuildReplaySlots` 四槽激活 + 单主机 + 探针 0」。| 修法：照录句逐字对齐 P139 原文。
- **Low | 草案 §4.5 | 证据门槛映射句缺「不得跨格合并」**：契约层现无「逐格独立判定、不得跨格合并」显式句（三要件句仅有「统计分辨率内」提法），映射句只覆盖跨类。| 修法：句尾补「证据按该记录类独立矩阵逐格逐单元判定，不得跨格或跨类合并；统计分辨率口径照 P139 结论（单格 N=5、0/5 的 95% 单侧上界约 45.1%，独立同分布假设下）」；EN「evidence is judged per cell and per unit of that record class's own matrix, without cross-cell or cross-class merging; the statistical-resolution wording follows the P139 conclusion」。
- **Low | 草案 §6 | 后续链节登记与 P147 台账登记位不一致**：P147 解锁链 =「P137 协议修订 → identity/closure 证据 → S-G8 复验 → S-G1 重评」三环；草案拆为四环并新造 `S2-IDENTITY-CLOSURE-WIRING` 等切片名，与「照录、不新造语义」自述冲突。| 修法：§6 首行改为「以下为候选细分登记（不启动），解锁链语义以台账 P147 段登记位为唯一源，落地时对齐三环形态」。
- **Low | 草案 §3 RA-2 | 遗漏既有 plain 文件槽化迁移场景**：旧 run 已存在的 `launches/identity.<launchId>.jsonl` / `terminals/terminal-closure.<requestId>.jsonl` 普通文件与新槽文件同路径（no-replace 一次性建立会撞存在文件），RA-2 只覆盖「旧 4 槽集被拒」，未覆盖此场景。| 修法：RA-2 补一条「旧 run 已存在 plain 格式 identity/closure 记录文件的槽化迁移口径（幂等核验 / 转换 / 拒绝）本片不定，显式移交接线片并呈列停点」。
- **Low | 草案 §3 要点 2 | 「四类新入槽槽位」措辞含糊**：L/T 槽系 P137 已入，本片新入仅 identity/closure 两类。| 修法：改「两类新入槽（`launch-identity`、`terminal-closure`）+ 既有 L/T 槽与 R/C 槽」。
- **Low | 草案 §3 要点 2 | 行号偏差与派生校验建议**：`agentRunnerLaunchID` 实位于 `agent_runner_replay_dispatcher.go:379-384`（非 378-385）。| 修法：契约句补「`launchId` 须通过 launchId 合法性校验（与 launch 回执段既有 `ValidID` 口径一致）」；行号改 `:379-384`。
- **Info | 草案 §4.2/§7c | ADR-074 为预登记位**：现 ADR max=73，P148 立项 = ADR-074 方向正确；落地时以停点 1 裁定后实际分配号为准，契约句中的 ADR 号由 ② 回填。| 无需改动，落地时核验。
- **Info | 草案 §5 A-6 | 建议补 G8-a/G8-b 与 `git diff --check`**：P137 门禁含「G8-a/G8-b 通过（MANIFEST≡SHA256SUMS 条目集合一致）」与 whitespace 检查，草案 A-6 未列。| 修法：A-6 补「G8-a/G8-b PASS；`git diff --check` 零输出」。
- **Info | 草案 §3 RA-4 | 空槽口径一致（核实通过）**：现句「已预建但从未发布（payloadLen 恒 0）的 L/T 槽恒读作 absent，不判 corruption」+「payloadLen=0 且总长>16 = 未提交中间态 ⇒ absent（不判 corruption）」，草案扩展口径与既有 L/T 口径一致，RA-4 描述准确。| 无。
- **Info | 草案 §4.3 | launchId 派生写入契约恰当**：预建全集须首次派发前可确定、identity 槽路径依赖 launchId；P137 先例已将 `PrebuildReplaySlots` 等生产符号写入契约，引 `agentRunnerLaunchID` 同构；磁盘实证 `launch-<requestId>` 与 `launchIdentityPath`/`terminalClosurePath` 路径构造均与草案一致。| 无。
- **Info | 草案 §4.2/§4.5/§3 要点 7 | 评审点 7（禁迁解除条件）已覆盖**：「停下升级用户裁决」句保留 + 裁决落地句（用户裁定 + 协议先行修订）+ §4.5 证据门槛 + RA-6/§8 不宣称解锁，要素齐全未遗漏。| 无。
- **Info | 草案 §3 | 选项完备性**：A/B/C 覆盖「入槽 / 另立机制 / 不修订」三支，无必列子变体缺失（A′ 仅迁其一与 P140 G1 五名闭集及 launch/terminal 双链对称性不兼容，不必列）。| 无。

## 总体结论

方案骨架成立，**推荐维持选项 A**：核心张力三条（P136 机制 D / P139 统计分辨率 / P142 判定式 false）陈述准确且不宣称解锁；锚点引用（CN `:245`/`:247`/`:310`、EN `:239`/`:241`/`:298`）与磁盘现句一致；「五名闭集句 / R2 兜底句 / 附件 C 表体逐字守恒」清单准确；launchId 派生、六槽全集、空槽口径、RA-2 描述均经磁盘实现实证核对成立；A-1…A-8 验收断言骨架完备。

**存在 2 High + 6 Medium，须修订后方可进入 ② 落笔，且 High 项须停点 1 由用户同轮裁定口径**：

- **停报事项 1（High）**：§7e ⑦ 低配的「同类 v1.100 新窗口第 1 例」计数错误——P145/P146 已构成第 1/2 例，P148 低配即达 §1.7.4 ⑤ 阈值，须主推满额 1+4 或由用户同轮裁「低配 + 触发 §7.5 修订片义务」。
- **停报事项 2（High）**：§7e K3.1 双案对照同为「同类第 3 例」（P126/P128 已计），达阈值不得临时授权，预设应不启用。
- **落笔前必修（Medium）**：M-1 推荐理由与「不重开已裁事项」自相矛盾；M-2 C6 定义句、M-3 四槽观测域句、M-4 附件 C 三句（首句/逐切点句/术语句）未列入修订点或不可落笔；M-5 冻结清单缺 P143/P144/P147；M-6 轮次确认缺 ③⑤⑥。

其余为 Low/Info 编辑级修订（照录限定语、跨格合并句、RA-2 迁移场景、措辞与行号等），不构成方案性障碍。

DESIGN: NEEDS_CLARIFICATION
