# P135 `S2-REAL-DISPATCH-PILOT` — ① 实现提案（r1）

- 切片：P135 `S2-REAL-DISPATCH-PILOT`（真实候选派发试点）· 实现/试点类 · 分级 `[PILOT]` 单轨 · M-L 中高风险
- 本件：① 架构/实现提案 r1 · 2026-12-22 · **只读**（不改任何文件；由协调者落盘至 `docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/01-plan/01-proposal-r1.md`）
- 依据：v114 快照（HEAD `e4bda2b`）、准则 v1.99、P132/P133/P134 报告对、CONTRACTS C1/B1/B2、ADR-051/052/053、磁盘代码实读（行号仅定位提示，以磁盘为准）

**一句话摘要**：在 `windows && c6slot` 构建口径下（用户裁定：真实候选构建 = c6slot），以受管专用账户 `pfrail-agent`（准入状态 ② 真 + SeBatchLogonRight + 主体绑定）跑通一次真实生产装配链的端到端单 requestId 派发（permit Claimed → R `first-dispatch` → launch → terminal → usage 严格解码 + 可审计结算 → completed + 六事实互异），成对回滚归零、回退态 = S1 现拒绝态，产出 S-G1/S-G8 复验输入；生产选择面启用形态（`cli.go` 是否获得选择旗标）是本片停点 1 的核心裁定点，须同时履行 ADR-053 a-i 前提变化再裁定与 ADR-052 ③ 冲突消解义务；**不宣称任何门解锁**。

---

## A. 生产选择面启用形态再裁定提案

**现状（磁盘事实）**：

- C1 门禁与管道已落地：`internal/console/agent_runner_identity_selection.go` 的 `agentRunnerValidateIdentitySelectionForRoot`（哨兵 `ErrAgentRunnerIdentitySelectionRefused`；current 零值短路零读、非 current 三前置缺一即拒、绝不静默降级）；调用点 `internal/console/runtime_agent.go`（`ExecuteAgentRunnerRun` 开头，Step 0 前）传 `options.AgentCLI.Identity`。
- `AgentRunnerCLIOptions.Identity guard.ProcessIdentitySpec` 字段存在且注释明写 "no CLI flag sets it"；`internal/console/cli.go` 的 `AgentCLI: AgentRunnerCLIOptions{...}` 生产构造（约 `:721`，以磁盘为准）**不含** `Identity` ⇒ 生产选择面当前结构性不可达，任何非 current 只能由代码级调用方注入。
- ADR-053 a-i（P127）：选择面形态 = 门禁 + 管道，**不加 CLI 旗标**、`cli.go` 零改动——当时前提 = 本机三前置恒假，恒拒绝旗标会误导 UX。
- ADR-052 ③（P126）：协议修订形状**不引入** K3.1 Pro 对照案的锚字段/7 槽向量/判定单元改造/**CLI 旗标设计**。
- P132 停点裁定 a：命令面/旗标面移交 A2/A3 届时重裁（含 ADR-053 a-i 前提变化后与 ADR-052 ③ 冲突消解义务）。A2（P133）未动选择面；本片（A3）是重裁点。

**前提变化事实（重裁的触发依据）**：② 已转真（正式准入状态 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`，subjectAccount=`pfrail-agent`、kind=dedicated、valid=true，主体绑定；secedit 证实 SeBatchLogonRight）；③ 在 `windows && c6slot` 构建为 `proven`（P134：`PublicationDurabilityFor("windows","",RecordClassRequestCompletion)==proven`，共享证据集默认构建仍空、fail-closed）。三前置在 c6slot 构建 + 状态在位 + run root 卷前提满足时可**同时为真** ⇒ ADR-053 a-i 的「恒拒绝 ⇒ 旗标误导 UX」论据失效。默认构建下三前置仍不可能齐真（③ 恒 unproven），故旗标在默认构建仍恒拒绝——该安全性质不变。

**候选形态**：

| 案 | 形态 | 改动面 | 评价 |
|---|---|---|---|
| A1（**推荐**） | `cli.go` `run` 命令新增显式 opt-in 旗标（建议 `--agent-identity dedicated:<account>` 单旗标，解析器复用 C1 闭集词汇：kind ∈ {dedicated, restricted}、dedicated 必带短名且禁 `\`/`@`、restricted 禁带账户），填入 `AgentRunnerCLIOptions.Identity` | `internal/console/cli.go` + 新解析/回归测试（如 `cli_agent_identity_test.go`）；门禁/guard/adapters/`runtime_agent.go` 调用点零改动 | 唯一能产出 S-G1 口径证据的形态（S-G1 = 「CLI 可真实启动经准入的 AI 候选并计费」须经真实 CLI 面）；默认构建恒拒绝、行为与今天逐字节一致；零值缺省 = current 不变 |
| A2 | `cli.go` 零改动，另立 c6slot 门控试点入口（`cmd/prfrail` 试验子命令或独立 main，仅 `-tags c6slot` 编译）注入 `Identity` | 新入口文件；`cli.go` 不动 | 保住 `cli.go` 零改动记录，但「生产选择面」未真正启用，S-G1 输入口径打折（非正式 CLI 面），且留下第二入口的长期治理负担 |
| A3 | 仅测试缝：包内测试直调 `ExecuteAgentRunnerRun` 设 `Identity` | 仅 `_test.go` | 证据口径最低，不产出 S-G1/S-G8 复验输入（P122 §4 口径要求真实 dispatch 面），**不推荐作为主证据面** |

**推荐与 ADR 义务**：

1. **推荐 A1**。理由：S-G1 字面判据锚定真实 CLI；旗标默认零值 = current、行为守恒；拒绝仍发生在 Step 0 前零足迹（C1 门禁不动）；默认构建恒拒绝（③ unproven）⇒ 不降低安全、不改变可用性。A2 仅在用户裁定「`cli.go` 继续零改动」时作为退路；A3 只作补充证据，不作主面。
2. **ADR-053 a-i 前提变化再裁定**：明确登记「本机三前置恒假」前提在 c6slot 构建下不再成立，故 P127 的「不加 CLI 旗标」结论仅约束当时形态；再裁定须由用户停点 1 作出，不得自裁。
3. **ADR-052 ③ 冲突消解义务**：若采纳 A1，须在 ADR-062（决策记录，体例同 ADR-052/053）写明：ADR-052 ③ 的「不引入 CLI 旗标设计」系 P126 协议修订形状范围内的决策，不构成对本片选择面的永久禁令；本次由用户直接裁定替代。若采纳 A2/A3 则不触该冲突，但须登记「ADR-053 a-i 结论在 `cli.go` 上继续成立」。
4. **改与不改**：改 = `cli.go` 选择面接线（若 A1）；不改 = C1 门禁、`runtime_agent.go` 调用点、guard/adapters、CONTRACTS、准则、门表、schemas/fixtures、判据。**延后** = 默认生产构建启用 c6slot（P134 关键决策 B 延续，另立议题单独裁决）、CONTRACTS 对 CLI 面措辞（C1 已声明边界形状，具体旗标属实现面）、README/INSTALLATION/OPERATIONS（硬边界零改动，旗标文档化走本片验证报告 + ADR）。

---

## B. 受管身份真实派发试点计划

**口径**：真实候选 = 生产 CLI 真实路径 + 真实受管身份 + 真实 guard/replay store/账本全链；候选可执行体 = 离线 pinned CLI（CONTRACTS A6 形态，探针 0 与环境裁定一致）；计费/结算走成本账本（金额来自 usage.json 严格解码后的结算计划，可审计；是否构成「真实计费」口径见 §G）。

**前置链路（逐环可证伪）**：

1. **构建口径**：`go build -tags c6slot`（c6slot 证据 init 填充 1 条 request-completion 证据；`agent_runner_replay_store_c6_enable.go` 激活 C6 预建槽；`replayStoreC6SlotBuild=true`；store 初始 unproven，`PrebuildReplaySlots` 成功后转 proven）。默认构建不编入、维持 fail-closed（P134 关键决策 B）。
2. **② 准入状态**：`agentRunnerAdmissionStateAuthorizes`（`agent_runner_admission_state_windows.go`）——spec.Kind=dedicated、Account=`pfrail-agent`（短名，无 `\`/`@`）、状态文件严格解码（BOM/多顶层/重复键拒绝）、subjectSid = 本地用户 SID ≠ 操作员、subjectAccount 与 `spec.Account` 解析同 SID（主体绑定）、tokenBinding 有效；任一失败 ⇒ false（零读泄漏、fail-closed）。
3. **特权**：CLI 进程需持有 SeAssignPrimaryTokenPrivilege / SeIncreaseQuotaPrivilege 等派生特权（P115 A1 提升腿先例；P122 风险清单），且 `pfrail-agent` 持 SeBatchLogonRight（〇.5 已证实）⇒ **是否需提升腿 = 停点 1 d 裁定点**。
4. **C1 三前置**（`agentRunnerIdentitySelectionPrerequisitesForRoot`）：① windows 接线恒真；② 准入状态在位且匹配；③ `PublicationDurabilityFor(...)==proven` 且 `PublicationDurabilityPremiseSatisfiedForRoot(runRoot)` 真（kernel32 卷探针：本地 fixed + NTFS；缺省/相对/不可探 ⇒ false）。
5. **全链**：门禁过 → Step 0 探针许可就绪 → Step 1 前置 → `PrebuildReplaySlots(全集)` 成功（否则 run fail-closed）→ dispatch 先发 R、`RecordRequest` 返 `first-dispatch`（仅 proven 时可达）→ 窄重确认（授权未撤销 + reservation outstanding）→ 受管令牌派生 spawn（`Identity` 经 `AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `guard.StartManaged` `ProcessSpec.Identity`，P123 方案 A 全链深拷贝透传）→ launch-intent / launch-identity 二文件回执 → Step 6b 身份观测（`:1` 域 kind=dedicated 同源同绑定）→ terminal-intent → `Settle`（幂等键）→ C → terminal-closure → postflight 六事实 → completed。

**验收断言（机械可判）**：

- B-1 门禁准入：c6slot 构建 + 状态在位 + 卷前提真 ⇒ `agentRunnerValidateIdentitySelectionForRoot` 返 nil；三反例各自拒绝且错误命名缺失前置（固定顺序）、零足迹；current 短路零状态读（seam 计数 0）。
- B-2 permit：`Require` 线性化 = 标记文件 `O_CREATE|O_EXCL`+`Sync`，`Unused→Claimed`；重复 Require ⇒ `ErrProbePermitConsumed`。
- B-3 R：`RecordRequest` 返 `first-dispatch` 恰一次；R 以 C6 槽发布（payload 写 + flush + 槽头 `payloadLen 0→len` 提交），目录项预建一次、不重建。
- B-4 launch：intent+identity 两回执存在且绑定一致；guard 观测身份域摘要 kind=dedicated、与 spawn 令牌同源同绑定；R 终局后永不 relaunch。
- B-5 terminal：intent → Settle（结算条目内嵌 R/C recordHash）→ C → closure 链完整；usage.json **严格 JSON 解码**通过、`UsageComplete=true`；events 严格解码；日志完整性标记收尾。
- B-6 completed：`evidence[2..7]` 六枚事实（ManifestHash/DiffHash/LogHash/UsageHash/ProcessStopEvidenceHash/ProcessPidReportsHash）互异、与请求/完成摘要互异、`postflightFactsCount=6`；pid 报告重读重算对账通过；任何缺口 ⇒ uncertain，不得 completed。
- B-7 反外推钉住：launch/terminal/linux 恒 unproven；默认构建 `PublicationDurabilityFor(...)==unproven` 定向测试 PASS。
- B-8 负例：状态缺失/主体不匹配/非 NTFS 卷（注入 seam）/默认构建 ⇒ 全部拒绝且错误可 `errors.Is` 识别。

---

## C. 成对回滚与回退

- **ACL 成对纪律**：复用 P116 唯一 ACL 写入路径（`p116-acl-lib.ps1`）+ 四槽 deny 矩阵（策略目录双 deny、run root 非继承 deny、workspace 显式 allow `(OI)(CI)M`）；每 apply 必有配对 revert；两次 apply 逐字节同（幂等）；revert 后 **restoral: zero-difference**（判定 = 存在性 → DACL 存在性对等 → 显式 DACL（含 `P`/`D:`）全等；完整 SDDL 差异降级 `rawDiffLines`；空白/非法 SDDL throw）。
- **基线**：apply 前采集基线快照（apply 前/后 SHA256 + DACL 对等记录）；回滚后与基线逐项比对零差异。
- **残留零四类**：① ACL 残留（无遗留 deny ACE，DACL 对等）；② run 工件残留（run 目录按 requestId 隔离、清除后回读）；③ 进程残留（无 `pfrail-agent` 名下进程）；④ 令牌/句柄残留（借用句柄已关、租约释放；current + 非零句柄拒绝不变）。
- **回退态 = S1 现拒绝态**：默认构建（无 c6slot）+ 无准入状态 ⇒ 非 current 选择在 Step 0 前拒绝、current 行为不变；安全不降（门禁/guard 零改动）、可用性不变（默认构建行为逐字节守恒）。回滚证明 = 上述三类机械读数落盘 + revert 前后 `git`/ACL 快照对证。
- **触发**：正常路径 = run 完成后清理回滚；中断/失败路径 = 按失败即回滚（R 终局保留审计、绝不重 launch）。

---

## D. 试点指标（§12.1 · 单轨 `[PILOT]`）

单轨试点、无对照轨；P135 为独立试点测量（P109 已由 ADR-051 终结 §12.1 首试义务与顺延序列，顺延登记位第 33 次不变、本片不新增顺延）。观察窗口 = 步骤 0 起跑至 ⑦ 终审闭环；分母固定 = `总发现 = 我方发现 + 审查方发现 + 用户发现`（按条计，同根因合并）。

| 指标 | 目标 | 机械口径 |
|---|---|---|
| 缺陷自捕获率 | **≥ 3/4** | 我方发现 ÷ 总发现（我方 = 主控自检/门禁/①②③④⑧ 提交前自报已修；审查方 = ⑤⑥⑦/盲审/GLM；用户 = 用户指出且未先报） |
| 返工 ③ | **≤ 2** | ③ tester 轮次（含 `TEST: BLOCKED/FINDINGS` 触发的修复复验轮） |
| 返工 ④ | **≤ 2** | ④ 本地验证/门禁（gofmt/build/vet/test）修复重跑轮 |
| ⑦ 无效轮次 | **0** | 因证据/格式问题作废的 ⑦ 读 |
| 主控兜底（R 兜底部） | **≤ 3** | 与 §9.2 R 同口径；R 阈值动作按 §9.2 |
| 用户发现遗漏 | **0** | §6.3 自检兜住 |

**通过判据** = 五项全达标；任一未达标 ⇒ 试点未达标，按 §12.1 双轨与用户裁决处置（不自裁）。

**硬边界句（逐字含于报告与台账）**：*试点通过不代表 S2 其余门禁（S-G8 等）通过*（ADR-051 硬边界句）；本片不宣称 S-G1/S-G8 解锁；默认生产构建的 c6slot 启用另立议题单独裁决，本片不裁、不预告结论。

---

## E. 停点 1 五候选（各附建议与风险注记；**不自裁**）

| 候选 | 内容（照起跑消息） | ① 建议 | 风险注记 |
|---|---|---|---|
| **a** | 提案 + 试点指标 + ⑦ 锁定复核（Sol Max 深度档高风险 1+4 + Neon 交叉 1 同环，已预授权） | 建议整包采纳（A 节 A1 形态、B/C/D 计划）；⑦ 锁定为 §7.5 高风险行 1+4（ADR-055 校准）+ Neon 交叉必配（深水轮适用域） | A 节选择面形态是核心裁定点；⑦ 若偏离锁定额度 = 例外须同轮授权 + OB/§12.4 登记；`[PILOT]` 挂名与单轨由 e 合并裁定 |
| **b** | 双语等价与守恒计划（G6-4/G4b 规避） | 建议采纳：报告对/台账/ADR-062/DEV_PLAN 逐行镜像、六形状全等、numstat 对称；不扩白名单、unknown 即停报 | 触及 CN/_EN 任何一处不对称即 G3(a) 红；sixstage 围栏仅用于审查件转录，不主张 G6-4 豁免 |
| **c** | 波及面与文档同步（DEV_PLAN P1.9 追加 P135 条目 + 门表 s1-exit 零改动声明 + 生产选择面 `cli.go` 波及半径 + ADR 按需 ADR-062） | 建议采纳：`cli.go`（若 A1）波及半径 = 仅选择面接线，门禁/guard/adapters/调用点零改动；DEV_PLAN P1.9 与 ADR-062 按需 | `cli.go` 是 P132/P133 连续三片的零改动记录点——若采纳 A1，该记录在 P135 终结，须如实登记为「裁定使然」而非漂移 |
| **d** | 环境确认（Windows 本机、真实候选派发执行面、是否需提升腿（用户执行）、探针 0、无 VM/代理） | 建议确认 + 由用户裁定**是否需提升腿**：派生特权（SeAssignPrimaryTokenPrivilege 等）与 ACL 施加面决定 CLI 会话是否提升；〇.5 机器状态（准入文件在位、SeBatchLogonRight、BYOK 链）由 ③ 在磁盘复核 | 若状态文件实际不在位 ⇒ ② 回假、试点无法过门禁（须先由用户补装）；提升腿执行人恒为用户 |
| **e** | 试点与轮次确认（`[PILOT]` 单轨指标锁定 + ⑦ 锁定 + c6slot 构建口径确认） | 建议确认（ruling 1 = c6slot、ruling 2 = 单轨 `[PILOT]` 落锁）；候选口径（离线 pinned CLI、探针 0）与「真实计费」关系见 §G-3，供 e 一并裁定 | c6slot 构建 = 生产代码 + 标签变体（非发布二进制）；默认构建逐字节不变是守恒判据的一部分 |

---

## F. 波及面 / 零改动声明

**计划触碰面（依赖停点 1 a 裁定）**：`internal/console/cli.go`（若 A1：旗标解析 + `AgentRunnerCLIOptions.Identity` 填充）+ 配套测试文件；`docs/validation/p135-...{,_EN}.md` 报告对；`docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/` 证据包；`docs/ADR_REGISTER{,_EN}.md`（ADR-062 按需）；`docs/DEV_PLAN{,_EN}.md` P1.9 条目；`docs/t027/REMAINING_SLICES{,_EN}.md` 台账 P135 段；`tmp/P135-S2-REAL-DISPATCH-PILOT/`（闭集）。

**显式零改动清单**：`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99 不动）；`docs/CONTRACTS{,_EN}.md`；门表 `docs/validation/s1-exit{,_EN}.md`（SHA256 五件机械证据照 P132/P133/P134 体例）；`schemas/` 与契约 fixtures（157）；`tools/gates/**` 判据本体；P124–P134 报告对与证据包（冻结件）；`README/INSTALLATION/OPERATIONS{,_EN}.md`；`docs/t027/CHECKLIST_v114{,_EN}.md` 及更早冻结快照；sessbridge 仓库（多根另一根）；`internal/console/agent_runner_identity_selection.go`、`internal/console/runtime_agent.go`、`internal/guard/**`、`internal/adapters/**`（除新增测试外）零改动。

---

## G. 风险与待决问题（停点 1 须裁或可阻断）

1. **`cli.go` 是否必须改**（核心）：若裁定维持 `cli.go` 零改动，只能退 A2/A3，S-G1 复验输入口径降级——必须由用户在 a 明确。
2. **提升腿**：派生特权与 ACL 施加是否要求 CLI 提升会话（用户执行）——d 裁定；未裁定前 ② 不执行。
3. **「真实计费」口径**：探针 0 + 离线 pinned CLI ⇒ usage.json 与结算金额来自本地 stub 运行；该结算是否满足 P122 §4 的「计费记录」口径，还是须另排 BYOK 真实付费腿（不属本片）——e 裁定并如实登记。
4. **机器状态在位性**：`%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`、SeBatchLogonRight、`tmp/byok-chain.json` 的磁盘实态由 ③ 复核（起跑事实称 ②/③ 已备，以磁盘为准）。
5. **§7.7 按比例抽查窗口**：P130 为新窗首片后 P131–P134 已满 4 片，P134 抽位是否已消费、P135 是否触发按比例抽——**待 ②/③ 核对台账 §12.4 抽查块**；P135 触「身份」语义 ⇒ 必抽盲审 1 次（Codex 常规档）无论如何成立。
6. **c6slot 生产 CLI 可运行性**：c6slot 构建的 CLI 是否可直接在本机执行真实装配（P134 仅证测试面与 rig）——② 实现前先预跑现有 c6slot 测试面作环境自证（P134 停点 d 先例）。
7. **usage/settlement 路径现状**：终局发布与结算协议（terminal-intent → Settle → C → closure）是否已有生产调用链（P127 Gap 3 之后）——③ 核实；若结算链未接通，试点范围需用户再裁（不得静默扩实现）。

---

## H. 可证伪验收判据（汇总）

1. 选择面：A 节裁定形态落盘且与 ADR-062 登记一致；默认构建 `cli.go` 行为逐字节守恒（零旗标时与今同）；非 current 在默认构建恒拒。
2. 门禁：B-1..B-8 全部机械可判（拒绝清单固定顺序、零足迹、current 零读、反外推 unproven）。
3. 全链：permit Claimed 线性化、R `first-dispatch` 恰一次、launch 双回执绑定、`:1` 域同源观测、C 含 R/C recordHash 结算、usage 严格解码、completed 六事实互异可重建。
4. 回滚：成对 apply/revert、restoral zero-difference、基线零差异、残留零四类、回退态 = S1 拒绝态（默认构建守恒）。
5. 指标：D 表五项全达标（固定分母按条合并同根因）；硬边界句逐字含于报告与台账。
6. 零改动：F 清单逐件 SHA256/LF 对证（门表五件机械证据体例）；`go build/vet/test ./...`（默认 + c6slot 变体）全绿、SELFTEST 849/849、三作用域 TOTAL_FAIL=0、fixtures 157、探针 0。

---

DESIGN: DONE