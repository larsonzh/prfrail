# P125 报告：S2-GATE-REASSESSMENT（S2 前重评 · S-G1/S-G8 最终判定建议 · 停于 ⑩ 不提交）

- 切片：`S2-GATE-REASSESSMENT`（P125；S-G1/S-G8 解锁路径第八步，前七步 P115/P116–P118/P120/P121/P122/P123/P124 已收束）· 分级 [SLICE] · 评估/重评类 docs-only · 规模 M · 中高风险
- 日期：2026-12-15 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `fbfa79f` · 准则 v1.96（未升版）· SELFTEST 849/849 · 三作用域 baseline `TOTAL_FAIL=0`（步骤 0 基线：tree/index changed=0、ci changed=4）
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② 不派（零实现，台账/报告如实登记） · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 实派 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3 · ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1（同环） · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · 探针 0（纯评估 docs-only）· 非试点、无顺延（ADR-051 双轨①，登记位第 33 次不变）
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿
- 边界：零实现、零契约（`docs/CONTRACTS{,_EN}.md` 不改）、零门表（`docs/validation/s1-exit{,_EN}.md` 不改）、唯一准则改动 = §12.4 新增 OB-161（v1.96 未升版）、零 schema、零 S-G 断言改写；不自行解锁 S-G1/S-G8；不宣称任何门解锁；停于 ⑩ 报「2 commit + 2 push」授权（未执行提交）

> **全文口径总注**：本报告全部逐门判定句与立项/处置句均为**建议、待用户裁定、不构成门表更新**；行号锚仅作定位提示，**以磁盘原文为准**；未执行项一律 fail-closed 归因，不冒充通过。

## 1 结论摘要

| 项 | 结论（均为建议、待用户裁定、不构成门表更新） |
|---|---|
| 切片性质 | 评估/重评类 docs-only；零实现、零契约、零门表、仅 §12.4 新增 OB-161 登记、零 schema、零 S-G 断言改写；② 不派（零实现）；探针 0 |
| S-G1 | **建议维持「不通过」**；依据链 = Q2=(a) 判据字面（P76 §4、ADR-046）+ P121/P124 的 P2 真实 dispatch 面不可达；重评触发条件（P122 §4）在当前基线仍未发生（建议、待用户裁定、不构成门表更新） |
| S-G8 | **建议维持 blocked**；判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（承继 P124 §3）；不宣称解锁（建议、待用户裁定、不构成门表更新） |
| 门表处置 | 门表零改动（两门均维持现状）；本片不自行解锁；如后续建议改向解锁，须由用户裁定并由独立片落地门表 |
| 解锁路径 | 缺口三项（生产选择面 / Step 6b 身份感知观测接入 / Windows `RecordRequest` 耐久升级）逐项列示（§4.5）；协议先行子片立项建议 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` 为建议态（§4.6） |
| 候选议题余项 | 脚本手段判定 与 Flash 1214 ①⑤ 对照评估：形态 = 「待用户裁定：立片或并入后续治理片」，本片不自裁（§5） |
| 环境 / 探针 | Windows 本机、非提升会话、不开 VM、不开代理、探针 0、无提升腿；提升 dedicated 双腿 UNCOVERED/pending（引用 P124 §5/§17 口径，不重测） |
| 停点 1 | 已由用户 2026-12-15 裁定（a–e 五项如实转录，§2） |
| 收口 | 停于 ⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填提交，仅 origin SSH，绝不 gitee）；本片未执行提交或推送 |

## 2 停点 1 裁定转录（用户 2026-12-15）

> 性质：用户直接裁定；本节照录 `docs/validation/evidence/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md` 原文要点，不再自判。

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
  1. 门表 S-G1 判据句 =「CLI 可真实启动经准入的 AI 候选并计费」，状态 = 不通过（Q2=(a) 判据字面），依据 = P76 §4、ADR-046（否决 PARTIAL 折中口径）——判据句与状态主锚 = `docs/t027/CHECKLIST_v105.md` §四 层 1 行（只读）与 `docs/ADR_REGISTER.md` ADR-046；`docs/validation/s1-exit.md` 仅作门表零改动范围与「S-G1 依据 = AT-23 阶段 1 条件闭合」字样出处（只读，该文件不引入 S-G 编号体系）。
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

### 3.4 重评触发条件（转述 P122 §4 口径，语义一致）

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

### 4.2 七项口径逐项表（承继 P124 §4 四列现状，逐项摘录，以 P124 原表为准；未执行项 fail-closed 归因）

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
| ① | 生产选择面 | `prfrail run` 无设置 `AgentRunnerCLIOptions.Identity` 的入口（`internal/console/cli.go:721` 零值 current）；P123 R-2 已接受该缺口 | 需用户裁定是否重开 P123 R-2 并设计生产选择面（CLI 旗标/配置面）；**须与 ②③ 捆绑**，否则单补选择面不推进 P2（建议、待用户裁定、不构成门表更新） |
| ② | Step 6b 身份感知观测接入 | `internal/console/agent_runner_policy.go:768/:775/:986/:987` 仍 current wrapper；身份观测域（`docs/CONTRACTS.md:235` 声明）仅声明未接入；`docs/CONTRACTS.md:231` 明写接入由后续子片协议先行定义 | 协议先行定义身份观测域接入（冻结锚装配与复验、受管令牌来源/生命周期与 ACL 供给纪律）（建议、待用户裁定、不构成门表更新） |
| ③ | Windows `RecordRequest` 耐久升级 | `internal/adapters/agent_runner_replay_store.go:382/:386-387` 在 `PublicationDurability=unproven` 时拒绝首次派发（`agent_runner_replay_store_windows.go:5-8`）；Linux 有耐久但非 current 身份被拒（`internal/guard/process_linux.go:63-69`） | 协议先行修订发布耐久条款/升级路径（建议、待用户裁定、不构成门表更新） |

> 缺口三项的处置形态均为建议、待用户裁定、不构成门表更新；本片不自行立项、不自行修改契约。

### 4.6 协议先行子片立项建议（建议态，本片不自行立项）

- **建议**：另立协议先行子片，名称候选 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`（建议、待用户裁定、不构成门表更新）。
- 范围（建议、待用户裁定、不构成门表更新）：CONTRACTS 身份观测域接入 + 发布耐久升级路径 + 生产选择面边界（覆盖 §4.5 缺口三项捆绑）。
- 退出判据（建议、待用户裁定、不构成门表更新）：契约修订获批 + 可实施的任务分解。
- 后续路径（建议、待用户裁定、不构成门表更新）：以独立实现片落地缺口三项 → 下一次 S-G8 复验 → 再行 S2 后重评；下一次复验不自动改门（建议、待用户裁定、不构成门表更新）。
- 注记：以上全部为建议态，不构成任何契约改动或门表改动；本片未改 `docs/CONTRACTS{,_EN}.md`。

## 5 候选议题余项处置建议

> **形态 = 「待用户裁定：立片或并入后续治理片」，本片不自裁；以下均为建议、待用户裁定、不构成门表更新。**

| 议题 | 现状来源 | 建议（待用户裁定：立片或并入后续治理片） |
|---|---|---|
| 脚本手段判定（主控只读查询与机械变换对语义创作的边界） | P122 §7 议题②；v105 §四/§六 候选议题余项 | 建议固化进准则条款（附例举闭集）；是否立片或并入后续治理片由用户裁定；本片不强推、不改准则（建议、待用户裁定、不构成门表更新） |
| Flash 1214 ①⑤ 对照评估（Flash 主控与 V4 Pro 1+1 的对照评估） | v105 §四/§六 候选议题余项 | 建议作为对照评估项，是否立片或并入后续治理片由用户裁定；本片不出评估结论（建议、待用户裁定、不构成门表更新） |
| （历史沿用）反例③ 跨实例摘要口径修正（议题③） | P122 §7 议题③；P124 裁定 b | 口径已按 P124 裁定 b 执行（同实例确定性 + 拒因恒同）；是否并入 §4.6 协议先行子片范围由用户裁定（建议、待用户裁定、不构成门表更新） |

## 6 门表零改动证明

门表两文件只读引用、零改写；下表为步骤 0 基线实读与定稿阶段（⑨）复读的机械读数。

### 6.1 门表两文件读数（步骤 0 基线实读；定稿阶段 ⑨ 复读同值）

| 文件 | SHA256 | 字节 | LF 计数 |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | LF 计数 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | LF 计数 76 |

### 6.2 五件机械证据

1. **提交范围声明**：本片 `artifacts` 清单（§13）不含 `docs/validation/s1-exit.md` 与 `docs/validation/s1-exit_EN.md`；零改动证明只声明工件清单不含两路径（正文引用不计入改动面）。
2. **diff 为空**：`git diff` 与 `git diff --cached` 对两路径输出均为空（证据件 `05-gates/08-gate-table-zero-change.txt`）。
3. **name-only / numstat 不含两路径**：`git diff --name-only` 与 `git diff --numstat` 均不含 `docs/validation/s1-exit.md`、`docs/validation/s1-exit_EN.md`。
4. **前后 SHA256 与 LF 计数恒等**：步骤 0 基线与定稿阶段 ⑨ 复读两文件的 SHA256、字节数、LF 计数前后相等；且与 P122 §8 记录参照值一致（CN `07864149…E20A4FC`、EN `6CF72DCA…B4339C8A`）。
5. **边界零触清单**：门表两文件列入本片边界零触清单（§10），定稿阶段 ⑨ 重跑门禁前机械复读确认无改动（复读记录见 `05-gates/08-gate-table-zero-change.txt`）；门表状态行仅只读引用、零改写。

### 6.3 门表现状只读引用（不改写）

- S-G1 行：判据 =「CLI 可真实启动经准入的 AI 候选并计费」，状态 = 不通过（Q2=(a) 判据字面），依据 = P76 §4；ADR-046（主锚 = `docs/t027/CHECKLIST_v105.md` §四 层 1 行只读 与 `docs/ADR_REGISTER.md` ADR-046；`docs/validation/s1-exit.md` 只作零改动范围与「S-G1 依据 = AT-23 阶段 1 条件闭合」字样出处，只读）。
- S-G8 行：判据 =「受监督路径可在真实 CLI 与真实候选下端到端运行」，状态 = blocked（依据链 P75 A2 / ADR-045、P76 §6、P108 未改、P109 已装配、P110/P111 未改、P112 方向 2 收口、P121 判定式 false、P122 重评建议、P123 接通 P1 装配半面、P124 判定式 false）。
- 本片结论：两门均建议维持现状 ⇒ 门表无需任何改动（建议、待用户裁定、不构成门表更新）。

## 7 审查链记录

> 各环节最终消息逐字归档于证据包 `04-reviews/` 与 `06-glm/`（主控不改写）；下表为结果汇总。

| 环节 | 角色 | 载体 / 模型 | 额定 | 结果 |
|---|---|---|---|---|
| ① 重评方案书 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `DESIGN: FINDINGS`（1 读） |
| 停点 1 裁定 | 用户 | — | — | 已裁定（a–e 五项全采，§2） |
| ③ 事实核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 实派 ≥1 | `TEST: DONE`（5 Low 备注，可按改项已修） |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `PRE-REVIEW: PASS WITH FIXES`（3 Low）→ r2 `PRE-REVIEW: PASS` |
| ⑥ 独立扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | r1 `INDEPENDENT SCAN: PASS`（1 读） |
| 盲审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` 常规档 | 1（不附清单，⑦ 前） | `BLIND REVIEW: FINDINGS`（2 High + 1 Medium；时点性缺口，逐项销项见 `04-reviews/findings-index.md`） |
| ⑦ 主读 | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max 深度档 | 1+3 | r1 `FINAL REVIEW: FINDINGS`（2 High + 3 Medium + 1 Low）→ r2/r3/r4 `RE-REVIEW: FINDINGS`（复审链见 `04-reviews/`） |
| ⑦ 交叉 | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1（同环） | 见 `04-reviews/07-cross-review-neon.md` |
| GLM 批量辅助 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×3 | batch1/2/3 均 `COMPLETE`（见 `06-glm/`） |
| ⑧ 文档 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 实派 | 报告对与证据包迁入；CN/EN 逐句镜像 |
| ② 实现 | — | — | 不派 | 不派（零实现，台账/报告如实登记） |

**审查链证据形态**：各环节最终消息逐字归档于证据包 `04-reviews/` 与 `06-glm/`；主控不改写。结果汇总见上表与 `04-reviews/findings-index.md`。

> ⑥ 独立扫描原文（r1，逐字转录，围栏内不改写）：

```sixstage
## Section A 范围

- 只读复核报告对、P125 证据包及指定只读基线，未读取或引用其他审查结论。
- 未修改文件、未提交、未推送；探针 0。

## Section B 发现

本轮结论：PASS；未发现需升为 FINDINGS 的实质缺陷。

## Section C 证据与推理

- 基线：HEAD 与 origin/main 均为 `fbfa79f`；准则 v1.96；门表两文件工作区与暂存 diff 均为空。
- 零改动范围成立：无实现、契约、准则、schema、S-G 断言或门表修改；状态仅有台账工作区修改及 P125 文档/证据包新增。
- 门表读数与报告一致：CN SHA256 `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`、10221 字节、LF 计数 76；EN SHA256 `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`、11792 字节、LF 计数 76，均无 CR。
- S-G1 建议维持“不通过”、S-G8 建议维持 blocked；判定式 `P1 ∧ P2 ∧ P3 = false`，均不构成门表更新。
- 七项口径核对为 ① 通过、② R-1、③–⑦ 结构性不可执行；四反例口径及四条推翻条件无新增反证。
- 双语形状逐项相等：行数 289、标题行号 1、加粗 126、竖线 480、空行 68、反引号 416；两份均为单 BOM、LF、CR 0。
- G2、G6-4、G4b 未知 CJK 均为零命中；G7-b 两份各 21 行且每行格式合格；G7-g 两份均命中 ③ `prfrail-tester` 派单。
- 包内已落盘前置工件；`MANIFEST.md` 与 `SHA256SUMS.txt` 未生成属后续定稿阶段说明，不据此升为 FINDINGS。

## Section D 可证伪性审计

- 若出现真实 dispatch、permit 认领、completed 与计费记录且七项全部可执行并通过，可证伪当前重评结论。
- 若四反例之一实际被推翻、四条推翻条件任一触发，或门表文件出现实质 diff，结论应重评。
- 当前证据仍不支持将提升 dedicated 面、③–⑦ 或未执行项改写为通过。

## Section E 无法验证与推翻条件

- 提升 dedicated 双腿、真实 run、最终 CI 与提交状态均未在本轮执行或提交。
- `09-gate-readings.txt` 头部仍标为阶段④，而报告正文按阶段⑨叙述；终值须在定稿阶段机械重跑。
- `MANIFEST.md`、`SHA256SUMS.txt` 与后续审查工件尚未生成，当前只能做阶段性核验。
- 四条推翻条件均未触发；未发现可支持门解锁或门表已更新的证据。

INDEPENDENT SCAN: PASS
```

## 8 计量与账目

| 项 | 读数 |
|---|---|
| 探针 | **0**（纯评估 docs-only，无外部真实调用；额度 20，本片未动用） |
| BYOK | 未供给不适用（零外部调用） |
| 审查额度（按起跑口径） | ①⑤ 1+1 · ⑥ ≤3 · ⑦ 主读 1+3 · ⑦ 交叉 1（同环） · 盲审 1（另计 +1） · GLM ×3 |
| 成本审计 | **不具备**（R7.1 缺口；OB-161 待议）：本表仅作可数调用清单，汇总与派单表不能替代逐次会话调用回执；不推断为零 |
| ③ | 实派（G7-g 事实核对） |
| ② | **不派**（零实现；台账/报告如实登记） |
| R / D | **R = 0、D = 0** |
| 环境 | 无 VM、无代理、无提升腿 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位第 33 次不变） |
| 提交授权 | 停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee；本片未执行） |

## 9 机械读数与门禁

> 下表的时点为 ④ 本地验证时点；⑨ 终值由定稿阶段在最终变更集上重跑 tree/index/ci 并写入 `05-gates/09-gate-readings.txt`（本地 ci 作用域读数与推送后 CI 读数分别记录）。

| 项 | 读数（④ 时点；⑨ 重跑写入证据件） |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849`（④ 时点实读） |
| 三作用域 | 步骤 0 基线全 `TOTAL_FAIL=0`（tree/index changed=0、ci changed=4）；⑨ 终值在最终变更集上重跑后写入证据件 |
| 步骤 0 基线 | `TOTAL_FAIL=0`、tree/index changed=0、ci changed=4（证据包 `05-gates/` 基线件） |
| G3(a) 双语对称 | 报告对逐行镜像（六形状全等，已实测）；台账对与 DEV_PLAN 对的对称性在 ⑧b 回写后以 ⑨ 变更集 numstat 复核 |
| G4b | `unknown=[]`（改写规避、未扩白名单；⑨ 重跑） |
| G7-b / G7-f / G7-g | 结构已在位（工件行可解析、围栏合规、③ 派单行命中）；⑨ 重跑终值 |
| G8-a / G8-b | 证据包 MANIFEST 与 SHA256SUMS 同轮重算、自洽（⑧a 定稿生成，⑨ 复算） |
| 本地验证 | ④ 时点：gofmt 0、build/vet/test exit 0（测试包全 ok）、npm contracts tests 4 / pass 4 / fail 0；⑨ 重跑终值见读数件 |

## 10 边界零触声明

- **零门表**：`docs/validation/s1-exit{,_EN}.md` 零改动；不宣称任何门解锁（建议、待用户裁定、不构成门表更新）。
- **准则（仅 OB-161）**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅在 §12.4 新增 OB-161（用户 2026-12-16 裁定；双语 +1/-0，待议），版本仍为 v1.96；无其它准则改动，无新增 ADR / DR。
- **零契约**：`docs/CONTRACTS{,_EN}.md` 零改动（协议先行子片仅给立项建议）。
- **零 schema**：`schemas/` 与契约 fixtures 零改动。
- **零探针 / 零 VM / 零代理**；无提升腿。
- **P112–P124 冻结件零改动**：含报告对、证据包与台账完成记录。
- **`tmp/P124-S2-SG8-REVALIDATION-2` 保留**（§17 ⑧c 保留规则，不清理、不迁移）。
- **sessbridge 仓库零改动**（多根工作区另一根）。
- 本片临时件范围闭集 = `tmp/P125-S2-GATE-REASSESSMENT/`（⑧c 阶段按闭集清理）。

## 11 ⑧a 自查

1. **成本表机械审计**：**不具备（R7.1 缺口；OB-161 待议）**——§8 计量与账目仅作可数调用清单（汇总探针 0 与派单/归档调用：⑤ 2 读、⑥ 1 读、盲审 1、⑦ 主读 r1–r4、⑦ 交叉 1、GLM 3、⑧ 5 次，均见 `04-reviews/` 与派单表）；会话调用回执未提供，`{role, model, stage, startedAt, reason, retryOf}` 六字段无法逐次登记，也无法区分重发与整改复审；故不称机械审计、不推断为零，按 R7.1 登记 OB-161（待议；用户 2026-12-16 裁定接受现状，不补录、不自行加轮）。
2. **「已处置」`file:line`**：有——本片按用户 2026-12-16 裁定在准则 §12.4 新增 OB-161（待议；`docs/DELIVERY_DIRECTIVE.md:1309` / `docs/DELIVERY_DIRECTIVE_EN.md:1309`）；无新增 ADR / DR；既有 OB-159 / OB-160 未改。
3. **旧口径 grep**：有——命令与结果路径 `05-gates/old-phrasing-grep.txt`（G2 占位符与 G6-4 计数型措辞扫描 0 命中，`sixstage` 围栏按 §6.3 子规则豁免）。
4. **⑥ / ⑦ 每轮 Info / Low 全部落入报告**：有——对照清单 `04-reviews/findings-index.md`（覆盖 ⑤ r1/r2、⑥ r1、盲审、⑦ r1/r2/r3/r4、⑦ 交叉（Neon）、GLM 1–3）。盲审隔离与输入说明：盲审原文仅证两份预审件当时可见（不证随盲审派单交付），并声明未把前轮结论正文作为判定依据（`04-reviews/07-blind-review.md`），未附清单；输入过滤记录：无——不据此判定已消毒或未消毒（如实标注）。

## 12 提交与 CI（§11.2 回填槽）

- 用户 2026-12-16 授权：2 commit + 2 push，仅 origin（SSH），绝不 gitee；R4-02 接受现状并登记 OB-161（待议；准则 §12.4）。
- 主提交：`1f283ff` — `docs: record the S2 gate reassessment (P125)`（46 件：44 件既有暂存 + 准则对 OB-161 登记）。
- 主提交 CI：run `49645982804`（workflow `CI`）；ubuntu-latest 与 windows-latest 双腿均 `success`，两腿均 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=46`、`TOTAL_FAIL=0`。
- 双腿 Test 步包级 ok 读数（各 15 包，逐条提取）：
  - ubuntu-latest：
    - `ok github.com/larsonzh/prfrail/examples/whois-shadow` (0.006s)
    - `ok github.com/larsonzh/prfrail/internal/adapters` (15.847s)
    - `ok github.com/larsonzh/prfrail/internal/applier` (0.289s)
    - `ok github.com/larsonzh/prfrail/internal/chain` (0.513s)
    - `ok github.com/larsonzh/prfrail/internal/console` (7.760s)
    - `ok github.com/larsonzh/prfrail/internal/evidence` (0.133s)
    - `ok github.com/larsonzh/prfrail/internal/gates` (0.252s)
    - `ok github.com/larsonzh/prfrail/internal/guard` (2.140s)
    - `ok github.com/larsonzh/prfrail/internal/release` (1.606s)
    - `ok github.com/larsonzh/prfrail/internal/repair` (0.004s)
    - `ok github.com/larsonzh/prfrail/internal/snapshot` (0.079s)
    - `ok github.com/larsonzh/prfrail/internal/taskdef` (0.017s)
    - `ok github.com/larsonzh/prfrail/internal/tickets` (2.077s)
    - `ok github.com/larsonzh/prfrail/tools/agent-probe/enforcement-proxy` (0.234s)
    - `ok github.com/larsonzh/prfrail/tools/agent-stub` (0.511s)
  - windows-latest：
    - `ok github.com/larsonzh/prfrail/examples/whois-shadow` (0.028s)
    - `ok github.com/larsonzh/prfrail/internal/adapters` (75.596s)
    - `ok github.com/larsonzh/prfrail/internal/applier` (6.284s)
    - `ok github.com/larsonzh/prfrail/internal/chain` (5.760s)
    - `ok github.com/larsonzh/prfrail/internal/console` (56.890s)
    - `ok github.com/larsonzh/prfrail/internal/evidence` (1.615s)
    - `ok github.com/larsonzh/prfrail/internal/gates` (1.454s)
    - `ok github.com/larsonzh/prfrail/internal/guard` (9.767s)
    - `ok github.com/larsonzh/prfrail/internal/release` (6.278s)
    - `ok github.com/larsonzh/prfrail/internal/repair` (0.031s)
    - `ok github.com/larsonzh/prfrail/internal/snapshot` (4.075s)
    - `ok github.com/larsonzh/prfrail/internal/taskdef` (0.048s)
    - `ok github.com/larsonzh/prfrail/internal/tickets` (5.013s)
    - `ok github.com/larsonzh/prfrail/tools/agent-probe/enforcement-proxy` (0.932s)
    - `ok github.com/larsonzh/prfrail/tools/agent-stub` (1.371s)
- 回填提交：本回填提交（报告对 §12 + 台账 P125 状态行/完成记录与 R4-02 处置指向 OB-161）；其自身 CI run 仅观察记录、不再新增提交。

另注：P124 提交链的最终事实以 v105 快照 §二/§十 为准（P124 台账记录止于 d9433ca；快照已登记补录腿 1ae1437）。P125 基线 HEAD = fbfa79f 为 v105 快照提交（作为本片基线单列，非 v105 正文已登记事实）。

## 13 变更清单（artifacts）

```artifacts
docs/validation/s2-gate-reassessment.md	repo
docs/validation/s2-gate-reassessment_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/01-plan/01-reassessment-plan.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/03-verify/03-tester-report.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/01-reassessment-final-message.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/03-tester-final-message.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-final-review-sol-r4.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/08-documenter-draft-cn-raw.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/08-documenter-draft-en-raw.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/08-documenter-final-message-r1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/08-documenter-final-message-r2.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/findings-index.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/09-gate-readings.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-baseline-ci.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-baseline-index.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-baseline-tree.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/local-validation-final.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/old-phrasing-grep.txt	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/06-glm/glm-batch1.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/06-glm/glm-batch2.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/06-glm/glm-batch3.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/input-list.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P125-S2-GATE-REASSESSMENT/SHA256SUMS.txt	repo
```

> 注：以上 artifacts 清单由 ⑧a 定稿同轮与磁盘实际目录、MANIFEST、SHA256SUMS 对账生成；后续追加审查件在同轮重算后同步。

## 14 派单记录

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 重评方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | ⑩ 回执机械读取后实填 |
| ② 实现 | （不派 — 零实现） | — | 不派（台账/报告登记） | 不适用（未派） |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | ⑩ 回执机械读取后实填 |
| GLM 批量辅助 1–3 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH1/2/3: COMPLETE | ⑩ 回执机械读取后实填 |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 PASS WITH FIXES / r2 PASS | ⑩ 回执机械读取后实填 |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | ⑩ 回执机械读取后实填 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | r1 `FINAL REVIEW: FINDINGS` / r2 `RE-REVIEW: FINDINGS` / r3/r4 `RE-REVIEW: FINDINGS`（复审见 04-reviews；r4 R4-02 用户 2026-12-16 裁定接受现状并登记 OB-161（待议）） | ⑩ 回执机械读取后实填 |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 初稿 DOCS: DONE（`08-documenter-draft-*`）；定稿核对 r1/r2 DOCS: FINDINGS（`04-reviews/08-documenter-final-message-r1/r2.md`，已逐项整改闭环） | ⑩ 回执机械读取后实填 |

> ⑩ 回执机械读取 transcript 并附 stdout 原文；未派项标不适用。本片停于 ⑩ 报授权（2 commit + 2 push，仅 origin SSH，绝不 gitee）。

⑧ 文档角色回执（仅限 ⑧ 角色）：初稿 DOCS: DONE；定稿核对记录见 `04-reviews/08-documenter-final-message-r1/r2.md`