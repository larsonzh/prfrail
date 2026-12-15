# P125 报告：S2-GATE-REASSESSMENT（S2 前重评 · S-G1/S-G8 最终判定建议 · 停于 ⑩ 不提交）

- 切片：`S2-GATE-REASSESSMENT`（P125；S-G1/S-G8 解锁路径第八步，前七步 P115/P116–P118/P120/P121/P122/P123/P124 已收束）· 分级 [SLICE] · 评估/重评类 docs-only · 规模 M · 中高风险
- 日期：2026-12-15 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `fbfa79f` · 准则 v1.96（未升版）· SELFTEST 849/849 · 三作用域 baseline `TOTAL_FAIL=0`（步骤 0 基线 changed=0）
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② 不派（零实现，台账/报告如实登记） · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 实派 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3 · ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1（同环） · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · 探针 0（纯评估 docs-only）· 非试点、无顺延（ADR-051 双轨①，登记位第 33 次不变）
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿
- 边界：零实现、零契约（`docs/CONTRACTS{,_EN}.md` 不改）、零门表（`docs/validation/s1-exit{,_EN}.md` 不改）、零准则（v1.96 不动）、零 schema、零 S-G 断言改写；不自行解锁 S-G1/S-G8；不宣称任何门解锁；停于 ⑩ 报「2 commit + 2 push」授权（未执行提交）

> **全文口径总注**：本报告全部逐门判定句与立项/处置句均为**建议、待用户裁定、不构成门表更新**；行号锚仅作定位提示，**以磁盘原文为准**；未执行项一律 fail-closed 归因，不冒充通过。

## 1 结论摘要

| 项 | 结论（均为建议、待用户裁定、不构成门表更新） |
|---|---|
| 切片性质 | 评估/重评类 docs-only；零实现、零契约、零门表、零准则、零 schema、零 S-G 断言改写；② 不派（零实现）；探针 0 |
| S-G1 | **建议维持「不通过」**；依据链 = Q2=(a) 判据字面（P76 §4、ADR-046）+ P121/P124 的 P2 真实 dispatch 面不可达；重评触发条件（P122 §4）在当前基线仍未发生 |
| S-G8 | **建议维持 blocked**；判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（承继 P124 §3）；不宣称解锁 |
| 门表处置 | 门表零改动（两门均维持现状）；本片不自行解锁；如后续建议改向解锁，须由用户裁定并由独立片落地门表 |
| 解锁路径 | 缺口三项（生产选择面 / Step 6b 身份感知观测接入 / Windows `RecordRequest` 耐久升级）逐项列示（§4.5）；协议先行子片立项建议 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` 为建议态（§4.6） |
| 候选议题余项 | 脚本手段判定 与 Flash 1214 ①⑤ 对照评估：形态 = 「待用户裁定：立片或并入后续治理片」，本片不自裁（§5） |
| 环境 / 探针 | Windows 本机、非提升会话、不开 VM、不开代理、探针 0、无提升腿；提升 dedicated 双腿 UNCOVERED/pending（引用 P124 §5/§17 口径，不重测） |
| 停点 1 | 已由用户 2026-12-15 裁定（a–e 五项如实转录，§2） |
| 收口 | 停于 ⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填提交，仅 origin SSH，绝不 gitee）；本片未执行提交或推送 |

## 2 停点 1 裁定转录（用户 2026-12-15）

> 性质：用户直接裁定；本节照录 `tmp/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md` 原文要点，不再自判。

| 候选 | 裁定内容（转录） |
|---|---|
| a 结论形态与门表处置 | 采纳方案书 §2——S-G1 维持「不通过」、S-G8 维持 blocked；结论形态 = 逐门判定建议（判定式逐因子 + 七项口径 + 四反例 + 推翻条件核查 + 证据锚引用）；每处建议句显式标注「建议、待用户裁定、不构成门表更新」；本片门表零改动并落盘机械证据（对 `docs/validation/s1-exit{,_EN}.md` 的 diff 为空）；不自行解锁 |
| b 判据输入与逐门判定计划 | 采纳方案书 §3 全量。七项口径 ① 通过 / ② R-1 / ③–⑦ 结构性不可执行（fail-closed 归因、不冒充通过）；四反例全量；推翻条件四条核查；解锁路径缺口三项 + 协议先行子片立项建议（建议态，本片不自行立项）+ 候选议题余项处置建议（脚本手段判定 / Flash 1214 ①⑤ 对照评估，形态 = 「待用户裁定：立片或并入后续治理片」，本片不自裁）；反例① 提升 dedicated 面 UNCOVERED 引用 P124 §5/§17 口径、不重测；反例③ 按 P124 裁定 b（同实例确定性 + 拒因恒同），P114 原文仅历史引用并加注记 |
| c 波及面与文档同步 | 采纳方案书 §4——必改 7 类 + 不动清单逐项零触核验；台账 P125 段 ⑧ 阶段仅更新状态行与完成记录，不得重复新增段 |
| d 环境 | 采纳方案书 §5——Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿 |
| e 试点与模型 | 采纳方案书 §6——ADR-051 双轨① ⇒ 非试点、无顺延、登记位第 33 次不变；模型轮次照起跑只确认、不升档、不加轮；盲审必抽 1 次（触「身份」，⑦ 前、不附清单、另计 +1、常规档 Codex） |

**执行裁定**：裁定后无人值守 ②→⑩。**② 预计不派（零实现，台账/报告如实登记）**；③ 必派（G7-g；报告事实核对）；⑤ 1+1；⑥ ≤3 必做；⑦ Sol Max 1+3 + Neon 交叉 1（双腿同环）+ 盲审 1；GLM ×3；⑧ 实派；⑨ 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + `go build/vet/test ./...` 全绿 + npm contracts 157 + 双语六形状 + numstat 对称；⑧c 仅清 `tmp/P125-S2-GATE-REASSESSMENT/`、不动 `tmp/P124-S2-SG8-REVALIDATION-2`（§17 ⑧c 保留）；⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）。停止条件与漂移安全阀持续有效。

## 3 逐门判定建议：S-G1

> **本节所有判定句均为建议、待用户裁定、不构成门表更新。**

### 3.1 建议结论（建议、待用户裁定、不构成门表更新）

- **建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）。建议不附加任何 PARTIAL 类中间状态词（ADR-046 先例口径）。
- 判定依据链（只读引用）：
  1. 门表 S-G1 判据句 =「CLI 可真实启动经准入的 AI 候选并计费」，状态 = 不通过（Q2=(a) 判据字面），依据 = P76 §4、ADR-046（否决 PARTIAL 折中口径）——`docs/validation/s1-exit.md` 门表行（只读）、`docs/t027/CHECKLIST_v105.md` §四 层 1 行（只读）、`docs/ADR_REGISTER.md` ADR-046。
  2. P121 复验（`docs/validation/s2-sg8-revalidation.md` §3–§5）：判定式 false；P2 真实 dispatch 面不可达（Step 6b 冻结先于 Step 8 引擎；permit 认领 0、无 run 目录）。
  3. P122 重评建议（`docs/validation/s2-pre-reassessment.md` §4）：P2 不可达直接否掉「真实启动并计费」的前件；给出重评触发条件与重评所需证据。
  4. P124 再次复验（`docs/validation/s2-sg8-revalidation-2.md` §3–§5）：判定式仍为 false；七项口径 ① 通过、② R-1、③–⑦ 结构性不可执行（fail-closed）。
  5. v105 快照（`docs/t027/CHECKLIST_v105.md` §四）：「下一项 = S2 前重评（S-G1 / S-G8）」——本片即该点名落地。

### 3.2 逐因子现状（三因子）

| 因子（S-G1 判据分解） | 现状读数（引用 P124 §3/§4，fail-closed，不冒充通过） | 证据锚（定位提示，磁盘为准） |
|---|---|---|
| 真实启动 | **不成立**：P2 真实 dispatch 面不可达——Step 6b 策略冻结先于 Step 8 引擎；`observeDomain` 仍 current wrapper；生产无身份选择面；即便接线 Windows `RecordRequest` 耐久门先拒（`PublicationDurability=unproven`）；permit 0、无 run 目录 | `internal/console/runtime_agent.go:376`/`:465`（P121 锚）与 `:380`/`:499`（P124 锚，行号漂移如实并列）；`internal/console/agent_runner_policy.go:768/:775/:986/:987`；`internal/console/cli.go:721`；`internal/adapters/agent_runner_replay_store.go:382/:386-387`；`internal/adapters/agent_runner_replay_store_windows.go:5-8` |
| 准入证据（经准入的 AI 候选） | **不成立**：无真实 argv 与矩阵对照对象（七项口径 ⑥ 结构性不可执行）；`ai check` 可用性记录不替代 run 级准入证据；窄替代（P109 单测 + 注入面实读）只登记不判通过 | P124 §4 ⑥ 行；`docs/validation/s2-sg8-revalidation-2.md` §4 |
| 计费记录 | **不成立**：无 `usage.json`、无 R/C 结算记录（七项口径 ⑤ 结构性不可执行）；`ai check` 计量不替代 run 级契约 | P124 §4 ⑤ 行；P121 §3 ③ 行口径；P122 §4 口径 |

### 3.3 现状读数（P124 §4 承继，只读引用）

- 唯一「通过」项 = ① host-auth `ai check`：EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash=`sha256:a718e384...379a67c`（与 P112 C1-r2/P121 一致）；`availability.json` SHA256=`251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE`、597 B；探针 1/20，剩 19。该读数**仅证可用性**，不构成 run 级启动/准入/计费证据。
- ②–⑦ 未执行项归因：② 为 R-1 不可执行（五键全 `PRESENT=False`；`ProofRail` MATCHES=0）；③–⑦ 为结构性不可执行（fail-closed 归因，详见 §4.2）。
- 依据链口径：「不通过」不改写为任何等效通过措辞（建议、待用户裁定、不构成门表更新）。

### 3.4 重评触发条件（逐字引用 P122 §4 口径）

- 触发条件：装配身份接线片落地后，S-G8 再次复验出现**真实 dispatch（permit 认领、R 发布、launch-intent→identity）**，并出现 **completed 与计费记录**时，S-G1 进入可重评面（P122 §4）。
- 重评所需证据：P3 七项口径全部可执行且通过，含正向 run 端到端 completed 与六事实、计量解码、矩阵对照、三负例；`ai check` 的可用性记录不替代 run 级契约（P122 §4）。
- 本片核查结论：**重评触发条件在当前基线 `fbfa79f` 仍未发生**（P123 仅补 P1 装配半面；P124 判定式仍 false；本片未提交 run、permit 0、无 run 目录）⇒ **建议维持「不通过」**（建议、待用户裁定、不构成门表更新）。

## 4 逐门判定建议：S-G8

> **本节所有判定句、立项建议与处置建议均为建议、待用户裁定、不构成门表更新；本片不自行解锁、不改写 S-G8 门表状态。**

### 4.1 判定式逐因子表（`S-G8-unlockable := P1 ∧ P2 ∧ P3` = false，承继 P124 §3）

| 因子 | 结论（建议、待用户裁定、不构成门表更新） | 现状与证据锚（定位提示，磁盘为准） |
|---|---|---|
| P1 enforcement 真实接入落地 | **不成立** | 装配身份透传半面在库（`internal/console/runtime_agent.go:71/:1522/:1660`、`internal/adapters/agent_runner_replay_dispatcher.go:50/:56/:212/:222`、`internal/chain/agent_runner_launcher.go:42`、`internal/adapters/agent_runner_pinned_cli.go:294/:306`），但 Step 6b 观测仍 current-only、生产无选择面（`internal/console/cli.go:721` 未设 `Identity`）⇒ P1 整体不成立 |
| P2 S1 同身份恒拒解除实证 | **不成立** | 身份感知 guard 预检半面已由 restricted-token 测试实测（0 rights + nil；对策略目录授单条 `Everyone (OI)(CI)W` ACE 即 REFUSED——非逐权枚举，不能外推到 dedicated ACL 供给面），但「Step 6b 通过 + 真实 dispatch」双平台结构性不可达：`docs/CONTRACTS.md:231` 后续子片协议先行、Windows `internal/adapters/agent_runner_replay_store.go:382/:386-387` + `agent_runner_replay_store_windows.go:5-8` 的 `PublicationDurability=unproven` 拒绝首次派发、`internal/guard/process_linux.go:63-69` 非 current 拒绝；生产无身份选择面；本片未提交 run、permit 0、无 run 目录 |
| P3 七项验收口径 | **不成立** | ① 通过；② R-1；③–⑦ 结构性不可执行（见 §4.2） |

判定式合取结果：`P1 ∧ P2 ∧ P3` = **false** ⇒ **建议维持 blocked**（建议、待用户裁定、不构成门表更新）。

### 4.2 七项口径逐项表（承继 P124 §4 四列现状，逐项照录；未执行项 fail-closed 归因）

| # | 项 | 现状（实测读数） | 判定（建议口径） | 证据锚 |
|---|---|---|---|---|
| ① | host-auth `ai check` | Windows 本机直连；预检五件全绿；EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash=`sha256:a718e384...379a67c`（与 P112 C1-r2/P121 一致）；`availability.json` SHA256=`251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE`、597 B；探针 1/20，剩 19 | **通过**（仅可用性面） | P124 §4 ① 行；`03-run/availability.json` |
| ② | secret/BYOK 禁闭与注入 | 五键全 `PRESENT=False`；`ProofRail` MATCHES=0 | **R-1 不可执行**（不以可用性替代禁闭结论） | P124 §4 ② 行；`03-byok/00-byok-credential-recheck.txt` |
| ③ | host-auth `prfrail run` 端到端 | Step 6b 冻结先于 Step 8 引擎——P121 锚 `runtime_agent.go:376`/`:465`、P124 §4 锚 `:380`/`:499`；`observeDomain` 仍 current wrapper；生产无选择面；即便接线 Windows `RecordRequest` 耐久门先拒；permit 0、无 run 目录 | **结构性不可执行（fail-closed）**，不写作通过 | P124 §4 ③ 行；`internal/console/cli.go:721`；`agent_runner_policy.go:768/:775/:986/:987` |
| ④ | 三态注入 | 无 run 无产物；归因同③ | **结构性不可执行** | P124 §4 ④ 行 |
| ⑤ | 计量可核 | 无 `usage.json`；`ai check` 计量不替代 run 级契约 | **结构性不可执行** | P124 §4 ⑤ 行 |
| ⑥ | 矩阵对照 | 无真实 argv；窄替代只登记不判通过 | **结构性不可执行** | P124 §4 ⑥ 行 |
| ⑦ | 否定三例 | 需在途 run；KL-4 未观测、替代前提不成立 | **结构性不可执行** | P124 §4 ⑦ 行 |

### 4.3 四反例表（承继 P124 §5；提升 dedicated 双腿 UNCOVERED/pending，引用口径、不重测）

| 反例 | 现状 | 判定与注记 | 证据锚 |
|---|---|---|---|
| ① 守恒 | 非提升 restricted 面 2/2 PASS（`03-ce/ce1/ce1-restricted-conservation.raw`）；提升 dedicated 面（`TestP116AclRehearsalWindows`、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`）命令包已备、**UNCOVERED/pending**（待用户执行回传，不虚报 PASS）；零 dispatch 以结构面固化（Step 6b 先于 Step 8 + 未提交 run / permit 0）；该旁证不覆盖 dedicated ACL 供给面 | 非提升面成立；提升面 **UNCOVERED**（引用 P124 §5/§17 口径，不重测、不写 PASS） | P124 §5 ① 行；`03-ce/ce1/ce1-restricted-conservation.raw`；`05-elevated/run-elevated.ps1` |
| ② 身份回归 | 非提升 30 PASS / 2 提升-only SKIP；`TestStartManagedDedicatedNeverFallsBackWindows` PASS；P123 7/7 PASS；绝不回落；提升 A1 双腿 UNCOVERED/pending | 成立（非提升面；提升面 UNCOVERED） | P124 §5 ② 行；`03-ce/ce2/*.raw` |
| ③ S1 同身份对照 | name/handle 两形态 REFUSED；策略目录与父目录各 5 mutation rights；同实例复跑摘要逐字节恒等 `sha256:4185ae84...55694`；跨实例摘要逐字节恒等**结构性不可行**（观测行含 FileID，ce3-03 根因件 `internal/adapters/agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849`） | 按 P124 裁定 b 口径：**判据 = 同实例确定性 + 拒因恒同**（候选议题③ 沿用）；P114 §4 原文仅作历史引用并加注记（防两口径并存误读）；P112 冻结值 `sha256:3bc7b850...7fe5eb` 仅历史记录 | P124 §5 ③ 行；`03-ce/ce3/ce3-03-digest-root-cause.md` |
| ④ 平台等价 | 全 Windows 本机面；无 VM 证据；无提交前 CI 证据；Linux 仅 `GOOS=linux` vet/build 编译面；引 `docs/CONTRACTS.md:228` | 成立（无跨主机等价声称） | P124 §5 ④ 行；`03-ce/ce4/ce4-platform-check.md` |

### 4.4 推翻条件四条表（承继 P124 §6；四条均未命中）

| # | 推翻条件（P114 §4） | 核查结论 | 锚 |
|---|---|---|---|
| ① | 受管进程实际以操作员令牌运行 | **不适用**：本片零 dispatch、无运行中受管进程；身份感知入口绑定 spec/token，无回落放行证据 | P124 §6 ① |
| ② | guard 观测判操作员令牌却返回 nil | **无触发证据**：Step 6b 仍 current wrapper；未观察到操作员令牌被判 nil | P124 §6 ② |
| ③ | ACL 供给后 REFUSED 且归因不可复现 | **无触发证据**：restricted 密封域 ACCEPT；单条 ACE 即 REFUSED；S1 两形态 REFUSED 拒因恒同 | P124 §6 ③ |
| ④ | Step 6b 通过但七项口径任一不可执行 | **前提不成立**：Step 6b 未执行——结构性未达，不是运行失败 | P124 §6 ④ |

结论：四条均未命中 ⇒ 不构成断言推翻 ⇒ **建议维持 blocked**（建议、待用户裁定、不构成门表更新）。

### 4.5 解锁路径缺口三项（承继 P124 §7）

| # | 缺口 | 事实与锚（定位提示，磁盘为准） | 处理形态 |
|---|---|---|---|
| ① | 生产选择面 | `prfrail run` 无设置 `AgentRunnerCLIOptions.Identity` 的入口（`internal/console/cli.go:721` 零值 current）；P123 R-2 已接受该缺口 | 需用户裁定是否重开 P123 R-2 并设计生产选择面（CLI 旗标/配置面）；**须与 ②③ 捆绑**，否则单补选择面不推进 P2 |
| ② | Step 6b 身份感知观测接入 | `internal/console/agent_runner_policy.go:768/:775/:986/:987` 仍 current wrapper；身份观测域 `:1` 仅声明未接入；`docs/CONTRACTS.md:231` 明写接入由后续子片协议先行定义 | 协议先行定义身份观测域接入（冻结锚装配与复验、受管令牌来源/生命周期与 ACL 供给纪律） |
| ③ | Windows `RecordRequest` 耐久升级 | `internal/adapters/agent_runner_replay_store.go:382/:386-387` 在 `PublicationDurability=unproven` 时拒绝首次派发（`agent_runner_replay_store_windows.go:5-8`）；Linux 有耐久但非 current 身份被拒（`internal/guard/process_linux.go:63-69`） | 协议先行修订发布耐久条款/升级路径 |

> 缺口三项的处置形态均为建议、待用户裁定、不构成门表更新；本片不自行立项、不自行修改契约。

### 4.6 协议先行子片立项建议（建议态，本片不自行立项）

- **建议**：另立协议先行子片，名称候选 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`（建议、待用户裁定、不构成门表更新）。
- 范围（建议）：CONTRACTS 身份观测域接入 + 发布耐久升级路径 + 生产选择面边界（覆盖 §4.5 缺口三项捆绑）。
- 退出判据（建议）：契约修订获批 + 可实施的任务分解。
- 后续路径（建议）：以独立实现片落地缺口三项 → 下一次 S-G8 复验 → 再行 S2 后重评。
- 注记：以上全部为建议态，不构成任何契约改动或门表改动；本片未改 `docs/CONTRACTS{,_EN}.md`。

## 5 候选议题余项处置建议

> **形态 = 「待用户裁定：立片或并入后续治理片」，本片不自裁；以下均为建议、待用户裁定、不构成门表更新。**

| 议题 | 现状来源 | 建议（待用户裁定：立片或并入后续治理片） |
|---|---|---|
| 脚本手段判定（主控只读查询与机械变换对语义创作的边界） | P122 §7 议题②；v105 §四/§六 候选议题余项 | 建议固化进准则条款（附例举闭集）；是否立片或并入后续治理片由用户裁定；本片不强推、不改准则 |
| Flash 1214 ①⑤ 对照评估（Flash 主控与 V4 Pro 1+1 的对照评估） | v105 §四/§六 候选议题余项 | 建议作为对照评估项，是否立片或并入后续治理片由用户裁定；本片不出评估结论 |
| （历史沿用）反例③ 跨实例摘要口径修正（议题③） | P122 §7 议题③；P124 裁定 b | 口径已按 P124 裁定 b 执行（同实例确定性 + 拒因恒同）；是否并入 §4.6 协议先行子片范围由用户裁定 |

## 6 门表零改动证明

门表两文件只读引用、零改写；本片 ⑨ 时点机械读数如下。

### 6.1 门表两文件读数（⑨ 时点实读）

| 文件 | SHA256 | 字节 | LF 计数 |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | LF 计数 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | LF 计数 76 |

### 6.2 五件机械证据

1. **提交范围声明**：本片 `artifacts` 清单（§13）不含 `docs/validation/s1-exit.md` 与 `docs/validation/s1-exit_EN.md`；两路径仅在本节与 §10 以否定式提及。
2. **diff 为空**：`git diff` 与 `git diff --cached` 对两路径输出均为空（证据件 `05-gates/08-gate-table-zero-change.txt`）。
3. **name-only / numstat 不含两路径**：`git diff --name-only` 与 `git diff --numstat` 均不含 `docs/validation/s1-exit.md`、`docs/validation/s1-exit_EN.md`。
4. **前后 SHA256 与 LF 计数恒等**：步骤 0 基线与 ⑨ 时点两文件的 SHA256、字节数、LF 计数前后相等；且与 P122 §8 记录参照值一致（CN `07864149…E20A4FC`、EN `6CF72DCA…B4339C8A`）。
5. **边界零触清单**：门表两文件列入本片边界零触清单（§10），⑧b 前机械复读确认无改动；门表状态行仅只读引用、零改写。

### 6.3 门表现状只读引用（不改写）

- S-G1 行：判据 =「CLI 可真实启动经准入的 AI 候选并计费」，状态 = 不通过（Q2=(a) 判据字面），依据 = P76 §4；ADR-046（`docs/validation/s1-exit.md` 门表行只读；`docs/t027/CHECKLIST_v105.md` §四 层 1 行只读）。
- S-G8 行：判据 =「受监督路径可在真实 CLI 与真实候选下端到端运行」，状态 = blocked（依据链 P75 A2 / ADR-045、P76 §6、P108–P111 未改、P112 方向 2 收口、P121 判定式 false、P122 重评建议、P123 接通 P1 装配半面、P124 判定式 false）。
- 本片结论：两门均建议维持现状 ⇒ 门表无需任何改动（建议、待用户裁定、不构成门表更新）。

## 7 审查链记录

> 见证据包 `04-reviews/` 各工件；结果在 ⑧a 定稿时汇总。

| 环节 | 角色 | 载体 / 模型 | 额定 | 状态 |
|---|---|---|---|---|
| ① 重评方案书 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | 见 `04-reviews/` 工件（`DESIGN: FINDINGS` 已契期；是否加读见 ⑧a 汇总） |
| 停点 1 裁定 | 用户 | — | — | 已裁定（a–e 五项全采，§2） |
| ③ 事实核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 实派 ≥1 | 见 `04-reviews/` 与 `03-verify/03-tester-report.md` |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | 见证据包 `04-reviews/` 各工件 |
| ⑥ 独立扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | 见证据包 `04-reviews/` 各工件 |
| 盲审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` 常规档 | 1（不附清单，⑦ 前） | 见证据包 `04-reviews/07-blind-review.md` |
| ⑦ 主读 | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max 深度档 | 1+3 | 见证据包 `04-reviews/` 各工件 |
| ⑦ 交叉 | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1（同环） | 见证据包 `04-reviews/07-cross-review-neon.md` |
| GLM 批量辅助 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×3（判据链 / 双语镜像 / 台账与快照一致性） | 见证据包 `04-reviews/` 各工件 |
| ⑧ 文档 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 实派 | 本报告对与证据包迁入；CN/EN 逐句镜像 |

**审查链证据形态**：各环节最终消息逐字归档于证据包 `04-reviews/`；主控不改写。结果汇总在 ⑧a 定稿时完成，本节不预写结论行。

## 8 计量与账目

| 项 | 读数 |
|---|---|
| 探针 | **0**（纯评估 docs-only，无外部真实调用；额度 20，本片未动用） |
| BYOK | 未供给不适用（零外部调用） |
| 审查额度（按起跑口径） | ①⑤ 1+1 · ⑥ ≤3 · ⑦ 主读 1+3 · ⑦ 交叉 1（同环） · 盲审 1（另计 +1） · GLM ×3 |
| ③ | 实派（G7-g 事实核对） |
| ② | **不派**（零实现；台账/报告如实登记） |
| R / D | **R = 0、D = 0** |
| 环境 | 无 VM、无代理、无提升腿 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位第 33 次不变） |
| 提交授权 | 停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee；本片未执行） |

## 9 机械读数与门禁

| 项 | 读数 |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849` |
| 三作用域（⑨ 终值） | 全 `TOTAL_FAIL=0`；逐项终值见证据包 `05-gates/09-gate-readings.txt` |
| 步骤 0 基线 | `TOTAL_FAIL=0`、changed=0（证据包 `05-gates/` 基线件） |
| G3(a) 双语对称 | 报告对与台账对、DEV_PLAN 对逐行镜像（六形状全等；终值见 ⑨ 门禁读数） |
| G4b | `unknown=[]`（改写规避、未扩白名单） |
| G7-b / G7-f / G7-g | 均见 ⑨ 终值（工件行可解析、围栏合规、③ 派单行命中） |
| G8-a / G8-b | 证据包 MANIFEST 与 SHA256SUMS 同轮重算、自洽（见 ⑨ 终值） |
| 本地验证 | `go build ./...`、`go vet ./...`、`go test ./...`、`npm --prefix tools/contracts test` 全绿（终值见 ⑨ 读数） |

## 10 边界零触声明

- **零门表**：`docs/validation/s1-exit{,_EN}.md` 零改动；不宣称任何门解锁（建议、待用户裁定、不构成门表更新）。
- **零准则**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 零改动，版本仍为 v1.96；无新增 ADR / OB / DR。
- **零契约**：`docs/CONTRACTS{,_EN}.md` 零改动（协议先行子片仅给立项建议）。
- **零 schema**：`schemas/` 与契约 fixtures 零改动。
- **零探针 / 零 VM / 零代理**；无提升腿。
- **P112–P124 冻结件零改动**：含报告对、证据包与台账完成记录。
- **`tmp/P124-S2-SG8-REVALIDATION-2` 保留**（§17 ⑧c 保留规则，不清理、不迁移）。
- **sessbridge 仓库零改动**（多根工作区另一根）。
- 本片临时件范围闭集 = `tmp/P125-S2-GATE-REASSESSMENT/`（⑧c 阶段按闭集清理）。

## 11 ⑧a 自查

1. **证据形态固化**：是——报告对与证据包（MANIFEST.md + SHA256SUMS.txt 同轮重算）路径固定、读数取 ⑨ 时点实读，未以估算替代读数。
2. **建议句标注全覆盖**：是——§1/§3/§4/§5/§6.3 的判定与立项句均带「建议、待用户裁定、不构成门表更新」标注（全文总注另置开头）。
3. **未执行项 fail-closed**：是——七项口径 ②–⑦ 均写未执行归因（R-1 / 结构性不可执行），提升 dedicated 双腿写 UNCOVERED/pending，未冒充通过；`ai check` 可用性未表述为 run 级证据。
4. **双语镜像**：CN/EN 逐句对齐核在 ⑧b 执行（本节仅 CN 成文自查；EN 镜像与六形状核验见 ⑧b 结果）。

## 12 提交与 CI（§11.2 回填槽）

本节为 §11.2 回填槽。本片停于 ⑩ 报授权（2 commit + 2 push：主提交 + §11.2 回填，仅 origin SSH，绝不 gitee）；提交与 CI 事实由授权后的回填提交补入。

## 13 变更清单（artifacts）

```artifacts
docs/validation/s2-gate-reassessment.md	repo
docs/validation/s2-gate-reassessment_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/input-list.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/01-plan/01-reassessment-plan.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/03-verify/03-tester-report.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/09-gate-readings.txt	repo
```

> 注：证据包 `04-reviews/` 下各工件的最终文件名与件数，以 ⑧a 定稿迁入后的实际目录清单与 MANIFEST 为准；上列为已确定的工件基线名。

## 14 派单记录

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 重评方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | ⑩ 回执机械读取后实填 |
| ② 实现 | （不派 — 零实现） | — | 不派（台账/报告登记） | ⑩ 回执机械读取后实填 |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: 见 `03-verify/03-tester-report.md` | ⑩ 回执机械读取后实填 |
| GLM 批量辅助 1–3 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH: 见 `04-reviews/` 工件 | ⑩ 回执机械读取后实填 |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: 见 `04-reviews/` 工件 | ⑩ 回执机械读取后实填 |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: 见 `04-reviews/` 工件 | ⑩ 回执机械读取后实填 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | BLIND REVIEW: 见 `04-reviews/07-blind-review.md` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | FINAL/RE-REVIEW: 见 `04-reviews/07-final-review-sol-r1.md` | ⑩ 回执机械读取后实填 |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: 见 `04-reviews/07-cross-review-neon.md` | ⑩ 回执机械读取后实填 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 报告对与证据包迁入 | ⑩ 回执机械读取后实填 |

> 结论列的最终结论行与 transcript 偏移由 ⑩ 回执机械读取后实填；本片停于 ⑩ 报授权（2 commit + 2 push，仅 origin SSH，绝不 gitee）。

DOCS: DONE