已完成全部必读文件与磁盘基线的实读核对（HEAD=`fbfa79f`、步骤 0 台账改动与 P125 临时目录均已核），现输出方案书正文。

DESIGN: FINDINGS

# P125 `S2-GATE-REASSESSMENT` · ① 重评方案书（S-G1/S-G8 最终判定建议 · 评估类 docs-only · 只建议、不自行裁定）

> 角色 = ①（只读载体，`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`）。本片全程只读：未修改任何文件、未执行任何 git 写操作；每条锚点均为本次实读结果。首行标记 `FINDINGS` 的理由：存在停点 1 前必须用户确认的候选裁定面与证据缺口（同 P122 评估片先例的标记口径），逐条列于第 7 节；**并非存在阻断性设计缺陷**——停止条件 ① 未命中（见第 7 节对照表）。
>
> **行号口径**：本文所有 `file:line` 仅作定位提示，**以磁盘原文为准**；同一锚点在不同报告中的行号漂移（如 P121 的 `runtime_agent.go:376/:465` 与 P124 §4 的 `:380/:499`）照实并列，不擅改引用。

## 0 结论摘要

1. 本片 = 评估/重评类 docs-only（零生产实现、零契约、零门表、零准则、零 schema）；结论形态 = **S-G1/S-G8 逐门判定建议**，不自行裁定、不自行解锁、门表零改动。
2. **S-G1 建议维持「不通过」**：依据链 = Q2=(a) 判据字面（P76 §4、ADR-046）+ P121/P124 的 P2「真实 dispatch 面不可达」；重评触发条件（P122 §4）在新基线 `fbfa79f` 上仍未发生。
3. **S-G8 建议维持 blocked**：判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（P124 §3 复核成立）；解锁路径缺口三项（生产选择面 / Step 6b 身份感知观测接入 / Windows RecordRequest 耐久升级）与协议先行子片立项建议 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`、候选议题余项处置建议一并给出（均为建议态、待用户裁定）。
4. 环境：Windows 本机、非提升会话、不开 VM/代理、探针 0、无提升腿；提升腿 UNCOVERED 仅引用 P124 报告口径（不重测）。
5. 非试点、无顺延（ADR-051 双轨①、试点顺延序列终结）；模型与轮次照起跑只确认、不升档、不加轮。
6. 停于停点 1；五项候选（a–e）给推荐 + 风险标注，裁定权在用户；⑩ 停点的提交/推送授权不属本方案书裁定范围。

## 1 事实基线（v105 锚点 + P121–P124 结论实读核对）

### 1.1 v105 锚点（本片步骤 0 后磁盘实读，含两处修正注记）

| 项 | 值 | 证据锚 |
|---|---|---|
| HEAD / origin/main | `fbfa79f`（v105 快照提交；终端实读一致） | `git rev-parse --short HEAD` |
| 准则版本 | v1.96（本片不动） | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | 849/849 | P124 §16 / v105 §一 |
| 三作用域 | 全 `TOTAL_FAIL=0`（步骤 0 基线 changed=0） | `tmp/P125-S2-GATE-REASSESSMENT/gate-baseline-{tree,index,ci}.txt` |
| tmp 顶层 | `.gitkeep` + `gates-cache` + `P124-S2-SG8-REVALIDATION-2`（§17 ⑧c 保留，不得清理）+ `P125-S2-GATE-REASSESSMENT`（本片步骤 0 件） | 终端实读 + v105 §一 |
| 滚动窗口 | v103=252 / v104=253 / v105=252（LF 计数） | v105 §一 |
| 机械读数 | ADR max=51 / OB max=160 / DR max=22 / 试点顺延独立登记位=33 | v105 §一 |

- **修正注记 1（porcelain）**：任务基线称 porcelain 0，实读为 **2**——`docs/t027/REMAINING_SLICES{,_EN}.md` 各含步骤 0 新增的 P125 段（双语各 +17 条，未暂存、未提交）。属本片步骤 0 的既定台账登记，非漂移；⑧ 阶段仅在其上更新状态行与完成记录，**不得重复新增 P125 段**。
- **修正注记 2（tmp）**：任务基线未列 `P125-S2-GATE-REASSESSMENT`，实读已存在（步骤 0 六件：00-briefing / freedom-list / input-list / gate-baseline 三件）。本片临时件位置闭集成立（§5.1）。

### 1.2 判据链来源实读核对（逐项给证据锚）

| # | 事实 | 证据锚（以磁盘原文为准） |
|---|---|---|
| F1 | P114 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 与四反例（守恒 / 身份回归 / S1 同身份对照 / 平台等价）、推翻条件四条，经停点 1 裁定 b 采纳为复验判据输入 | `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md` §4；`docs/validation/s2-startup-ruling.md` §2 |
| F2 | P108 七项验收口径（§4.3 表：① ai check 可用性 / ② BYOK 禁闭与注入 / ③ run 端到端 completed+六事实+pid 对账 / ④ 三态注入 / ⑤ 计量可核 / ⑥ 矩阵对照 / ⑦ 负例注入） | `docs/validation/s2-enforcement-hookup.md` §4.2/§4.3 |
| F3 | P121 复验：判定式 false；P1 半面不成立（`agent_runner_pinned_cli.go:294` 零值 current）；P2 不可达（Step 6b 冻结 `runtime_agent.go:376` 先于 Step 8 `:465`、permit 0）；P3 = ① 通过 / ② R-1 / ③–⑦ 结构性不可执行；反例③ 跨实例摘要不恒等（FileID 根因件 ce3-03） | `docs/validation/s2-sg8-revalidation.md` §1/§3/§4/§5 |
| F4 | P122 重评建议：S-G1 维持不通过（P2 不可达直接否掉前件）+ 重评触发条件；S-G8 维持 blocked + 三步路径；接线片立项建议 `S2-ASSEMBLY-IDENTITY-WIRING`；三项候选议题处理建议（①② 固化准则 / ③ 固化契约或判据、须协议先行）；门表零改动五件机械证据 | `docs/validation/s2-pre-reassessment.md` §4/§5/§6/§7/§8 |
| F5 | P123 接线：方案 A 全链身份透传落地（CLIOptions → ProcessConfig → LaunchRequest → ProcessSpec，SID 每跳深拷贝）；零值 = current 向后兼容；无 CLI 旗标；Step 6b 观测未改（R-5 登记）；S-G8 维持 blocked | `docs/validation/s2-assembly-identity-wiring.md` §1/§3/§4 |
| F6 | P124 再次复验：判定式 false（P1 不成立——透传半面在库但观测 current-only、生产无选择面 `cli.go:721`；P2 不成立——双平台结构性不可达；P3 不成立——① 通过（探针 1/20 剩 19）/ ② R-1 / ③–⑦ 结构性不可执行）；七项四列表 §4；四反例 §5；推翻条件四条核查 §6；解锁路径缺口三项与协议先行子片立项建议 §7 | `docs/validation/s2-sg8-revalidation-2.md` §3–§7 |
| F7 | 门表现状（v105 §四 层 1 表）：S-G1 =「CLI 可真实启动经准入的 AI 候选并计费」**不通过**（Q2=(a) 判据字面；P76 §4；ADR-046）；S-G8 =「受监督路径可在真实 CLI 与真实候选下端到端运行」**blocked**（P75 A2 / ADR-045；P76 §6；P108–P111 未改；P112 方向 2 收口；P121 判定式 false；P122 重评建议；P123 接通 P1 装配半面；P124 判定式 false） | `docs/t027/CHECKLIST_v105.md` §四 |
| F8 | 队列与待裁定：v105 §四「下一项 = S2 前重评（S-G1 / S-G8）」；§六「下一裁定项 = S2 前重评片起跑点名」——本片起跑即该点名落地 | `docs/t027/CHECKLIST_v105.md` §四/§六 |
| F9 | ADR 背景：ADR-044（Sandbox 接口提前，附条件 (c) B 段不解锁）；ADR-045（S-G8 保持 blocked 至 S2 enforcement 接入、允许接入后重评）；ADR-046（Q2=(a) 判据字面）；ADR-049（S2 启动裁定、硬边界不触门表）；ADR-051（双轨① 试点通过、硬边界「试点通过不代表 S-G8 等通过」） | `docs/ADR_REGISTER.md` ADR-044/045/046/049/051 |
| F10 | 准则依据：§5.2 ⑦ 选型矩阵（深水轮 = Sol Max 主读 + Neon 必配交叉；适用域排除句）；§7.5 高风险行 1+3、盲审另计 +1；§7.7 盲审必抽三触发词（所有权/停机/身份）；§12.1 试点顺延条款（双轨① 已终结）；§13.1.8 主控模型策略；§1.7.5 停点代裁禁令 | `docs/DELIVERY_DIRECTIVE.md` §5.2/§7.5/§7.7/§12.1/§13.1.8/§1.7.5 |

### 1.3 P121–P124 结论在新基线的一致性复核

- 判定式 false 的结论链在 `fbfa79f` 上成立：P123 生产透传四件在库（`runtime_agent.go`、`agent_runner_replay_dispatcher.go`、`chain/agent_runner_launcher.go`、`agent_runner_pinned_cli.go:306`），P124 结构性归因锚未随 v105 快照（docs-only）改变——`cli.go:721` 无选择面、`agent_runner_policy.go:768/:775/:986/:987` current wrapper、`agent_runner_replay_store.go:382/:386-387` + `_windows.go:5-8` 耐久门、`process_linux.go:63-69` Linux 拒绝、`CONTRACTS.md:231` 协议先行——本片实读确认全部在位。
- v105 快照为 docs-only（P124 收束事实包），不改变任何代码锚与门表状态；故 P121–P124 结论可整体承继为本片判定输入。

## 2 结论形态与门表处置（停点候选 a）

### 2.1 S-G1 判定建议形态

- **建议 = 维持「不通过」**（不构成门表更新；建议 ≠ 落地）。
- 逐因子建议形态（供 ③ 核对、⑧ 成文）：
  - 因子「真实启动」：P121/P124 的 P2 不可达（Step 6b 冻结先于 Step 8 引擎；permit 认领 0、无 run 目录）⇒ 前件不成立。
  - 因子「经准入的 AI 候选」：真实 argv 与矩阵对照无对照对象（七项口径 ⑥ 结构性不可执行）；P124 ① host-auth `ai check` 通过仅证可用性，不替代 run 级准入证据。
  - 因子「计费」：无 `usage.json` 与 R/C 结算记录（七项口径 ⑤ 结构性不可执行）。
- **重评触发条件**（P122 §4 口径，本片复核仍成立）：装配身份接线片落地后真实 dispatch 出现（permit 认领、R 发布、launch-intent→identity）+ completed 与计费记录。当前该条件未发生。
- 证据链：P76 §4 → ADR-046 → P121 §5 → P122 §4 → P124 §3（P2 行）。

### 2.2 S-G8 判定建议形态

- **建议 = 维持 blocked**（不构成解锁；门表零改动）。
- 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（P124 §3 逐项结论照录，见 §3.2）。
- 解锁路径缺口三项与协议先行子片立项建议随建议一并呈报（§3.2.6）；候选议题余项处置建议一并呈报（§3.2.7）。
- 证据链：P75 A2 / ADR-045 → P76 §6 → P112 方向 2 → P121/P124 判定式 false → P122 重评建议 → P123 接线 → P124 三缺口。

### 2.3 门表处置

- **本片门表零改动**：不修改 `docs/validation/s1-exit{,_EN}.md` 与 v105 §四 门表行；不新增任何门级状态词。
- **不自行解锁**：S-G1/S-G8 判定建议仅为建议；若建议被用户裁定改向「解锁」，落地必须标注「**待用户裁定 + 独立片落地门表**」并由后续独立片执行门表更新——本片建议本身不触发该标注（两门均维持现状）。
- 门表零改动证明（沿用 P122 五件机械证据形态，⑧ 阶段重建）：① 提交范围声明不含门表路径；② `git diff`（工作区与暂存）不含两路径；③ name-only/numstat 不含两路径；④ 门表双文件前后 SHA256 与 LF 行数恒等（P122 §8 记录的哈希值 `07864149…E20A4FC` / `6CF72DCA…B4339C8A` 作参照，以本片 ⑨ 时点实读为准）；⑤ 边界零触清单。

### 2.4 推荐与风险标注

- **推荐**：采纳「S-G1 维持不通过 + S-G8 维持 blocked + 门表零改动 + 不自行解锁」的结论形态。
- **风险标注（Medium）**：判定建议承载 S-G1/S-G8 门判定语义，若报告成文时建议句与门表现状句混同，可能被误读为门表更新。处置 = 每处建议句显式写「建议、待用户裁定、不构成门表更新」（候选 a 即用户对结论形态的确认点）。

## 3 判据输入与逐门判定计划（停点候选 b）

### 3.1 判据输入（9 项，全部只读引用）

1. P114 方案书 §2/§4/§5 与停点 1 裁定（判定式、四反例、五子片路线图）：`docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md`、`docs/validation/s2-startup-ruling{,_EN}.md`。
2. P108 §4.2/§4.3 七项验收口径：`docs/validation/s2-enforcement-hookup{,_EN}.md`。
3. P121 基线：`docs/validation/s2-sg8-revalidation{,_EN}.md`。
4. P122 重评建议：`docs/validation/s2-pre-reassessment{,_EN}.md`。
5. P123 接线：`docs/validation/s2-assembly-identity-wiring{,_EN}.md`。
6. P124 复验：`docs/validation/s2-sg8-revalidation-2{,_EN}.md` §3/§4/§5/§6/§7。
7. v105 快照：`docs/t027/CHECKLIST_v105{,_EN}.md` §一/§二/§四/§六。
8. 门表（只读）与 ADR：`docs/validation/s1-exit{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`（ADR-044/045/046/049/051）。
9. 准则：`docs/DELIVERY_DIRECTIVE.md` §5.2/§7.5/§7.7/§12.1/§13.1.8。

### 3.2 S-G8 逐门判定计划（核心）

#### 3.2.1 判定式逐因子（引用 P124 §3 结论，逐锚实读）

| 因子 | 现状 | 证据锚（以磁盘原文为准） |
|---|---|---|
| P1 enforcement 真实接入落地 | **不成立**：装配身份透传半面在库（P123 四件，`runtime_agent.go:71/:1522/:1660`、`agent_runner_replay_dispatcher.go:50/:56/:212/:222`、`chain/agent_runner_launcher.go:42`、`agent_runner_pinned_cli.go:294/:306`）；但 Step 6b 观测仍 current-only、生产无选择面（`cli.go:721` 未设 Identity）⇒ P1 整体不成立 | P124 §3 P1 行 |
| P2 S1 同身份恒拒解除实证 | **不成立**：身份感知 guard 预检半面已由 restricted-token 测试实测（0 rights + nil；单条 `Everyone (OI)(CI)W` ACE 即 REFUSED，非逐权枚举），但「Step 6b 通过 + 真实 dispatch」双平台结构性不可达——`CONTRACTS.md:231` 后续子片协议先行、Windows `RecordRequest` 耐久门 unproven、Linux 非 current 一律拒绝；本片未提交 run、permit 0 | P124 §3 P2 行；`agent_runner_replay_store.go:382/:386-387`、`_windows.go:5-8`、`process_linux.go:63-69` |
| P3 七项验收口径 | **不成立**：① 通过；② R-1；③–⑦ 结构性不可执行（fail-closed 归因） | P124 §3 P3 行 + §4 表 |

#### 3.2.2 七项口径逐项现状（引用 P124 §4 四列表；未执行项如实归因，不冒充通过）

| # | 现状 | 证据锚 |
|---|---|---|
| ① host-auth `ai check` | **通过**（EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash=`sha256:a718e384...379a67c` 与 P112 C1-r2/P121 一致；availability.json SHA256=`251D87BE…F4FCEE`；探针 1/20，剩 19） | P124 §4 ① 行；`03-run/availability.json` |
| ② secret/BYOK 禁闭与注入 | **R-1 不可执行**（五键全 `PRESENT=False`；`ProofRail` MATCHES=0；不以可用性替代禁闭结论） | P124 §4 ② 行；`03-byok/00-byok-credential-recheck.txt` |
| ③ host-auth `prfrail run` 端到端 | **结构性不可执行**（Step 6b 冻结先于 Step 8 引擎——P121 锚 `runtime_agent.go:376`/`:465`、P124 §4 锚 `:380`/`:499`；`observeDomain` current wrapper；生产无选择面；即便接线 Windows 耐久门先拒；permit 0、无 run 目录） | P124 §4 ③ 行 |
| ④ 三态注入 | **结构性不可执行**（无 run 无产物；归因同③） | P124 §4 ④ 行 |
| ⑤ 计量可核 | **结构性不可执行**（无 `usage.json`；`ai check` 计量不替代 run 级契约） | P124 §4 ⑤ 行 |
| ⑥ 矩阵对照 | **结构性不可执行**（无真实 argv；窄替代只登记不判通过） | P124 §4 ⑥ 行 |
| ⑦ 否定三例 | **结构性不可执行**（需在途 run；KL-4 未观测、替代前提不成立） | P124 §4 ⑦ 行 |

#### 3.2.3 四反例现状（引用 P124 §5；提升腿 UNCOVERED 引用 P124 口径，不重测）

| 反例 | 现状 | 证据锚 |
|---|---|---|
| ① 守恒 | 非提升 restricted 面 2/2 PASS；提升 dedicated 面（`TestP116AclRehearsalWindows`、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`）命令包已备、**待用户执行回传**（UNCOVERED/pending，不虚报）；零 dispatch 以结构面固化（Step 6b 先于 Step 8 + 未提交 run / permit 0） | P124 §5 ① 行；`03-ce/ce1/ce1-restricted-conservation.raw`；`05-elevated/run-elevated.ps1` |
| ② 身份回归 | 非提升 30 PASS / 2 提升-only SKIP；`TestStartManagedDedicatedNeverFallsBackWindows` PASS；P123 7/7 PASS；绝不回落；提升 A1 双腿待回传 | P124 §5 ② 行；`03-ce/ce2/*.raw` |
| ③ S1 同身份对照 | name/handle 两形态 REFUSED；策略目录与父目录各 5 mutation rights；同实例复跑摘要逐字节恒等 `sha256:4185ae84...55694`；跨实例摘要逐字节恒等结构性不可行（观测行含 FileID，ce3-03 根因件）⇒ 判据 = 同实例确定性 + 拒因恒同（P124 裁定 b；候选议题③ 沿用） | P124 §5 ③ 行；`03-ce/ce3/ce3-03-digest-root-cause.md` |
| ④ 平台等价 | 全部证据为 Windows 本机面；无 VM 证据；Linux 仅 `GOOS=linux` vet/build 编译面；引 `CONTRACTS.md:228` | P124 §5 ④ 行；`03-ce/ce4/ce4-platform-check.md` |

#### 3.2.4 推翻条件核查（四条，引用 P124 §6）

| 推翻条件（P114 §4） | 核查结论 | 锚 |
|---|---|---|
| ① 受管进程实际以操作员令牌运行 | 不适用：本片零 dispatch、无运行中受管进程；身份感知入口绑定 spec/token、无回落放行证据 | P124 §6 ① |
| ② guard 观测判操作员令牌却返回 nil | 无触发证据：Step 6b 仍 current wrapper；未观察到操作员令牌被判 nil | P124 §6 ② |
| ③ ACL 供给后 REFUSED 且归因不可复现 | 无触发证据：restricted 密封域 ACCEPT；单条 ACE 即 REFUSED；S1 两形态 REFUSED 拒因恒同 | P124 §6 ③ |
| ④ Step 6b 通过但七项口径任一不可执行 | 前提不成立：Step 6b 未执行——结构性未达，不是运行失败 | P124 §6 ④ |

- 结论：四条均未命中 ⇒ 不构成断言推翻；S-G8 维持 blocked 的建议依据充分。

#### 3.2.5 解锁路径缺口三项（引用 P124 §7）

1. **生产选择面**：`prfrail run` 无设置 `AgentRunnerCLIOptions.Identity` 的入口（`internal/console/cli.go:721` 零值 current）；P123 R-2 已接受。需单独裁定是否重开 P123 R-2 并设计生产选择面（CLI 旗标/配置面），且与②③捆绑，否则单补选择面不推进 P2。
2. **Step 6b 身份感知观测接入**：`agent_runner_policy.go:768/:775/:986/:987` 仍 current wrapper；身份观测域 `:1` 仅声明未接入；`CONTRACTS.md:231` 明写接入由后续子片协议先行定义。
3. **Windows RecordRequest 耐久升级**：`agent_runner_replay_store.go:382/:386-387` 在 `PublicationDurability=unproven` 时拒绝首次派发（`_windows.go:5-8`）；Linux 有耐久但非 current 身份被拒（`process_linux.go:63-69`）。

#### 3.2.6 协议先行子片立项建议（建议态，本片不自行立项）

- 名称候选：`S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`（引用 P124 §7 建议）。
- 范围：CONTRACTS 身份观测域接入（冻结锚装配与复验、受管令牌来源/生命周期与 ACL 供给纪律）+ 发布耐久升级路径 + 生产选择面边界。
- 退出判据：契约修订获批 + 可实施的任务分解。
- 其后：独立实现片落地三缺口 → 下一次 S-G8 复验 → 再行 S2 后重评。

#### 3.2.7 候选议题余项处置建议（引用 P122 §7，建议态）

- 议题① ⑤⑥⑦ 整改主体三分类口径：建议固化进准则（精确化 §3.2/§3.3）。
- 议题② 主控脚本手段判定：建议固化进准则（附例举闭集）。
- 议题③ 反例③ 跨实例摘要口径修正：建议固化进契约或判据（须协议先行，可并入 §3.2.6 子片范围）；本片引用时以 P124 裁定 b 口径为准，P114 §4 原文仅作历史引用并加注记（防两口径并存误读）。

#### 3.2.8 S-G1 判定计划（判定式/依据链/逐因子/触发条件）

- 判定式/依据链：门表 S-G1 判据 =「CLI 可真实启动经准入的 AI 候选并计费」；状态 = 不通过，Q2=(a) 判据字面；依据 = P76 §4、ADR-046（否决 PARTIAL 折中口径）。
- 逐因子：真实启动 / 准入证据 / 计费记录三因子现状同 §2.1，各附 P124 §4 ③⑤⑥ 行与 P2 不可达锚。
- 推翻/重评触发条件：P122 §4 触发条件（真实 dispatch + completed + 计费记录）；当前未发生 ⇒ 维持不通过。
- 口径引用：`ai check` 可用性 ≠ run 级契约（P121 §3 ③ 行口径、P122 §4 口径）；「不通过」不附加任何 PARTIAL 类状态词（ADR-046 先例）。

#### 3.2.9 每门「本片若执行需要逐项核对」清单（③/⑧ 阶段）与「不得冒充通过」约束

S-G1 核对清单（③ 事实核对逐项）：
- [ ] v105 §四 门表 S-G1 行（判据句/状态/依据三列）与磁盘逐字比对；
- [ ] P76 §4、ADR-046 引用口径逐字核对；
- [ ] P2 不可达三锚（Step 6b 先于 Step 8、permit 0、无 run 目录）逐锚实读；
- [ ] P122 §4 触发条件在新基线仍不发生的判定（P124 判定式 false 未翻转）。

S-G8 核对清单（③ 事实核对逐项）：
- [ ] 判定式三因子各锚（P1 透传四件 + current wrapper 四锚 + `cli.go:721`；P2 guard 预检半面实测件 + `CONTRACTS.md:231` + 耐久门 + Linux 拒绝锚；P3 七项四列逐行）；
- [ ] 七项口径逐行对照 P124 §4 四列表（读数/判定列一字不改写）；
- [ ] 四反例逐行对照 P124 §5（提升腿标 UNCOVERED/pending）；
- [ ] 推翻条件四条对照 P124 §6；
- [ ] 缺口三项与协议先行子片建议对照 P124 §7 逐句。

⑧ 成文清单（两门共用）：
- [ ] 报告对 `docs/validation/s2-gate-reassessment{,_EN}.md` 章节结构 = 逐门判定建议 → 判定式逐因子 → 七项四列 → 四反例 → 推翻条件 → 缺口与立项建议 → 候选议题余项建议；CN/EN 逐行镜像（`**`/`|`/空行逐行相等）；
- [ ] 每处「未执行」项携带 fail-closed 归因 + 证据锚；每处建议句带「建议、待用户裁定、不构成门表更新」标注；
- [ ] 证据包 MANIFEST.md + SHA256SUMS.txt 同轮重算（G8-a/G8-b）；artifacts 围栏 CN/EN 逐字节相同。

不得冒充通过约束（硬性）：
- 七项口径 ②–⑦ 任一未执行项不得写「通过」或等效措辞；不得以「结构性不可执行」之外的口径把未执行伪装为结果；
- 提升 dedicated 双腿不得写 PASS，只能写 UNCOVERED/pending（引用 P124 §17 保留规则）；
- `ai check` 可用性不得被表述为 run 级端到端或计费证据；
- 「维持 blocked/不通过」不得附带任何解锁语义或门表更新暗示。

## 4 波及面与文档同步清单逐项核对（停点候选 c）

### 4.1 必改（⑧ 阶段，全部在本片授权范围内）

| 工件 | 改动形态 |
|---|---|
| `docs/validation/s2-gate-reassessment{,_EN}.md` | 新增报告对（双语逐行镜像；含 §12 回填槽） |
| `docs/validation/evidence/P125-S2-GATE-REASSESSMENT/` | 新增证据包（MANIFEST.md + SHA256SUMS.txt 同轮，G8-a/G8-b；00-briefing / 01-plan / 02-stop1 / 03-verify / 04-reviews / 05-gates 各件） |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | P125 段已由步骤 0 新增（工作区未提交，双语各 +17 条）——**仅状态行更新 + 完成记录**，不重复新增段 |
| `docs/DEV_PLAN{,_EN}.md` P1.9 | 追加 P125 条目（产品任务口径 §1.8.2；双语同形） |
| `tools/gates/cjk-newwords.txt` | 按需（G4b unknown 即停报，改写规避优先、绝不扩白名单） |
| 准则 §12.4 与 `docs/ADR_REGISTER{,_EN}.md` | 仅当停点裁定登记 OB/ADR——预计无，无则不写 |

### 4.2 不动清单（显式列全，⑧ 阶段逐件零触核验）

- `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.96 不动；无 §12.4 登记义务、无 ADR、无 OB 新增）
- 门表 `docs/validation/s1-exit{,_EN}.md`
- `docs/CONTRACTS{,_EN}.md`（协议先行子片仅给立项建议，不改契约本体）
- `schemas/` 与契约 fixtures
- `docs/SECURITY.md`、`README.md`
- `docs/t027/CHECKLIST_v105{,_EN}.md` 及更早快照（冻结）
- P112–P124 报告对与证据包（冻结不追改；仅只读引用）
- `tmp/P124-S2-SG8-REVALIDATION-2`（§17 ⑧c 保留，不得清理）
- sessbridge 仓库（多根工作区另一根，零触碰）
- 本片临时件 `tmp/P125-S2-GATE-REASSESSMENT/`（⑧c 前只增不删）

## 5 环境确认（停点候选 d）

- Windows 本机、非提升会话；不开 Ubuntu VM；不开网络代理。
- 探针 0（纯评估 docs-only，无外部真实调用；BYOK 未供给不适用）。
- 无提升腿：本片不执行任何提升命令；提升腿相关证据一律引用 P124 报告口径（UNCOVERED/pending，不重测）。
- ⑨ 验收面：三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + `go build/vet/test ./...` 全绿 + npm contracts 157 + 双语六形状 + numstat 对称。

## 6 试点确认 + 模型与轮次确认（停点候选 e）

- **试点**：ADR-051 双轨① ⇒ 试点通过已裁定、试点顺延序列终结 ⇒ 本片**非试点、无顺延**、不挂试点指标、不新增顺延登记位（机械读数第 33 次不变）。
- **模型与轮次（照起跑只确认，不升档、不加轮）**：
  - 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档；唯一安全阀 = 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro（§13.1.8，本片不触发）。
  - ①⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1；② = `prfrail-implementer` + Flash（仅当停点 1 裁定含实现，预计不派）；③ = `prfrail-tester` + Flash 实派 ≥1（G7-g 事实核对）；⑧ = `prfrail-documenter` + Flash 实派。
  - ⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` 必做 ≤3。
  - 盲审 = 必抽 1 次（触「身份」观测语义，§7.7 三触发词；⑦ 前、不附清单、另计 +1、常规档 `GPT-5.3-Codex (copilot)`）。
  - ⑦ = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档主读 1+3（§7.5 高风险行；§5.2 适用域排除句禁 Codex/Carbon 单独深水终审）+ `Gemini 4 Neon (copilot)` Extra High 交叉复核 1 读（§5.2 组合触发，起跑消息同轮已授权）。
  - 批量辅助 = `deep-reasoner` + `GLM-5.3-Flash (glm)` 实派 3 次（判据链核对 / 双语镜像比对 / 台账与快照一致性）。

## 7 风险清单与停止条件对照

| 风险 | 等级 | 描述 | 处置/缓解 | 是否触发停止条件 ① |
|---|---|---|---|---|
| A | Medium | 判定建议承载 S-G1/S-G8 门判定语义，成文时可能与门表现状句混同 | 每处建议句显式标注「建议、待用户裁定、不构成门表更新」；候选 a 即用户确认点 | 否（候选裁定面，非设计缺陷；P122 同口径先例） |
| B | Medium | 反例① 提升 dedicated 面 UNCOVERED（P124 §17 保留）——四反例① 仅非提升面成立 | 判定建议显式携带该缺口；引用 P124 §5/§17 口径、不重测；候选 d 用户知悉项 | 否（继承缺口，起跑已裁定处置方式） |
| C | Medium | 反例③ 双口径并存（P114 §4 原文「摘要不变」与 P124 裁定 b「同实例确定性 + 拒因恒同」） | 引用以 P124 裁定 b 为准、P114 原文仅作历史引用加注记；议题③ 移交协议先行子片 | 否（引用纪律项，有既定裁定口径） |
| D | Low | S-G1 重评触发条件措辞被自定义改写 | 成文时逐字引用 P122 §4；③ 核对 | 否 |
| E | Low | 行号锚漂移 / G4b 新字 / G6-4「数字 + 行」措辞 | 磁盘为准；预检改写规避、绝不扩白名单；落笔前自扫 `\d{2,}\s*行` 与未知字集合 | 否 |

**停止条件六条对照**：

| # | 停止条件（起跑消息） | 本片核对 |
|---|---|---|
| ① | 方案书出现 Medium+ 设计风险或与准则/契约冲突 | **未命中**：风险 A/B/C 均为「候选裁定面 / 继承缺口 / 引用纪律」项，均有既定裁定口径或即停点候选本身；本方案书不改准则、不改契约、无新设计实体 |
| ② | ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零 | 待后续环节（本片停于停点 1，⑤ 之后才进入） |
| ③ | R 达 2 | R=0 基线（步骤 0 无门禁/原生失败） |
| ④ | 临时件 D 达 3 | D=0 基线 |
| ⑤ | ⑦ 额度用尽 | 待后续环节 |
| ⑥ | 主控连续漂移 ≥2 次 | 待观察（起跑以来 0 次） |

## 8 停点 1 五项候选摘要（a–e 每项给推荐 + 风险标注；裁定权在用户，不得自行决定）

| 候选 | 内容 | 推荐 | 风险标注 |
|---|---|---|---|
| a 结论形态与门表处置 | S-G1/S-G8 逐门判定建议形态；门表零改动；不自行解锁 | 采纳 §2：S-G1 维持不通过、S-G8 维持 blocked；若建议解锁须「待用户裁定 + 独立片落地门表」（本片建议不解锁，该标注仅作形态约定） | Medium（判定建议承载门判定语义） |
| b 判据输入与逐门判定计划 | 逐门判定式/逐因子/七项口径/四反例/推翻条件/缺口与立项建议/候选议题余项 | 采纳 §3 全量；未执行项 fail-closed 归因、不冒充通过；协议先行子片仅给立项建议、不自行立项 | Medium（反例① 提升面 UNCOVERED；反例③ 双口径以 P124 裁定 b 为准） |
| c 波及面与文档同步清单 | 必改 7 类 + 不动清单 | 采纳 §4；台账 P125 段已存在（步骤 0），仅状态行与完成记录更新 | Low |
| d 环境确认 | Windows 本机、不开 VM/代理、探针 0、无提升腿 | 采纳 §5；提升腿 UNCOVERED 引用 P124 口径不重测 | Low（提升腿证据缺口已登记） |
| e 试点 + 模型与轮次确认 | 非试点无顺延；模型轮次照起跑 | 采纳 §6：ADR-051 双轨① 非试点；只确认不升档不加轮；盲审必抽 1（触「身份」语义） | Low |

> 五项候选的采纳权在用户；主控与 ① 不得自行决定（§1.7.5 停点代裁禁令）。裁定后按 ②（预计不派）→ ③ → ④ → ⑤ → ⑥ → 盲审 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 推进。

## 9 收尾声明

本片 ① 全程只读：未写任何文件、未执行任何 git 写操作、未改门表/准则/契约/schema/S-G 断言、未宣称解锁；以上全部判定建议仅为建议，最终裁定权在用户；协议先行子片立项与候选议题处置均为建议态，不构成任何义务。本片停于停点 1；提交/推送授权结论不属本方案书裁定范围（后续于 ⑩ 另行报请），本文件不含任何 commit/push 授权表述。