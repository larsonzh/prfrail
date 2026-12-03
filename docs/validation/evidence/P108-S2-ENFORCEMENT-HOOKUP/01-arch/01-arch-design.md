# P108 ① 架构方案书（S2-ENFORCEMENT-HOOKUP · 范围 a）

## 1 结论摘要

- **产出 ①**：真实候选装配链路已可精确命名——准入（探针）链与运行（Run 编排）链在 `runtime_agent.go:422` 与 `agent_runner_run.go:60` 收敛，enforcement 记录现为「校验+准入绑定」而未注入 argv；S2 挂接点候选 = 运行侧 `AgentRunnerProcessConfig` → `agentRunnerRunRequest`（`runtime_agent.go:1488`）接缝。
- **产出 ②**：S-G8 验证只设计不执行——harness 以 `prfrail run` 真实候选端到端 + A5/A6 对账为判定口径，验收表 7 行全部标注「执行片 = 后续子片」、本片探针额度 0。
- **产出 ③**：建议三子片「装配（M，可作试点候选）→ 验证（M）→ S2 前重评（S，不可试点）」，次序与依赖按 ADR-045 / H-1 / H-3 推演。
- **ADR-049 建议**：以决策记录体例立项「S2 启动裁定：R-3 由 (A) 转评估、范围 a、真实端到端留后续子片」，**待停点 1 b 裁定后才落盘**。

## 2 产出 ①：真实候选装配准备

### 2.1 准入路径梳理

| # | 环节 | 接缝 file:line | 现状（磁盘核实） |
|---|---|---|---|
| 1 | CLI 入口 | `internal/console/cli.go:433`、`:518/:521`、`:661` | `prfrail run` 经 `executeAgentRunnerRun` 调 `ExecuteAgentRunnerRun`；`--enforcement-record` 旗标在 `cli.go:300` |
| 2 | 探针构造（准入链） | `internal/console/ai.go:571` | `CopilotCLIProbe{Executable, WorkingDirectory, Executor, AuthMode, Model, MaximumRequests}`，绑定 `receiver.ExecutableHash` 与 `InstallSource` |
| 3 | 准入序（F6/F8/T8a） | `internal/adapters/ai_preflight.go:107-118` | 接收方绑定 → 安装源 → `agent-runner-cli`+secret 时 BYOK 禁闭证明 → 凭证解析 → `Probe` |
| 4 | 探针本体 | `internal/adapters/ai_probe_copilot.go:230`、`:326`、`:338` | `Probe` 拒绝 channel≠`agent-runner-cli`；argv 含 `--max-ai-credits ≥30`、`--deny-url`、`--available-tools=powershell`、`--deny-tool=shell` |
| 5 | 生产装配入口 | `internal/console/runtime_agent.go:189/:195` | `ExecuteAgentRunnerRun`：Step 0 readiness（`:211`）→ 记录校验（enforcement `:231-236`）→ Sandbox 前置 → 探针配额认领 |
| 6 | 冻结政策 | `internal/console/agent_runner_policy.go:326` | `agentRunnerFreezeRunPolicy` 派发前冻结，fail-closed |
| 7 | 运行编排装配 | `internal/console/runtime_agent.go:422` | `assemblyRuntime.waitRun = agentRunnerDispatchWaiter(&adapters.AgentRunnerPinnedCLIRun{Launcher, Store, Clock})` |
| 8 | 派发/准入绑定 | `internal/console/runtime_agent.go:1768/:1773`；`internal/adapters/agent_runner_admission.go:20` | 组合准入；`EnforcementRecord` 对兼容 capability **可选**，对非兼容能力为阻断输入 |
| 9 | Launch 请求构建（**S2 挂接候选点**） | `internal/console/runtime_agent.go:1488` | `agentRunnerRunRequest` 由 `adapters.AgentRunnerProcessConfig`（Command/Args/Env）构建 `chain.AgentRunnerLaunchRequest`——真实候选 argv 的注入面 |
| 10 | Run 编排与恒定写 | `internal/adapters/agent_runner_run.go:60`、`:105-114` | P107 注入点：spawn 后、等待前写 `stub-child.pid`（0 字节、O_EXCL、失败留缺失） |

### 2.2 BYOK / 宿主认证形态

| 项 | 现状 | 锚点 |
|---|---|---|
| AuthMode 闭集 | 仅 `host` / `secret`，其余拒绝 | `internal/adapters/ai_provider.go:47/:57-65`；`ai_probe_copilot.go:32-36` |
| secret（BYOK） | 须 `secretRef` + `baseUrl`；env 注入 `COPILOT_PROVIDER_TYPE/BASE_URL/API_KEY/MODEL/WIRE_API`；argv 去 `-C`；先证禁闭再取凭证 | `ai_provider.go:61-71`；`ai_probe_copilot.go:326-373`；`ai_preflight.go:107-118` |
| host | 无 secretRef；argv 保留 `-C <workingDirectory>`；不受 BYOK 禁闭门 | `ai_provider.go:57-60`；`ai_probe_copilot.go:330-332` |
| 模型取值 | `model` 不得取 `"auto"`：契约句 `CONTRACTS.md:222`「自动路由使实际模型不可核查，host-auth 同样适用」；静态 profile 校验**不**拒绝、argv 层 fail-closed 拒绝 | `internal/adapters/ai_probe_copilot_executor.go:436-441`；测试 `ai_probe_copilot_test.go:442-459` |
| 声明一致性 | 已冻结模板的 probe 若 AuthMode/Model/MaximumRequests 与 profile 不一致 → 拒绝不复冻 | `ai_probe_copilot.go:250` |
| SessionBridge `auto` | 非正式通道，正式流程拒绝 | `CONTRACTS.md:268/:283` |

### 2.3 FrozenSpawn 现状

- 探针路径**已有**冻结模板语义：`CopilotCLIProbeInvocation.FrozenSpawn`（`ai_probe_copilot.go:41`）、`probe.frozen`（`:89`），由 `VerifyBYOKConfinement` 在凭证解析前构建并绑定平台写裁决（`:136-179`）；host 路径无声明输入时走兼容分支（`:149`）。
- **运行侧真实候选启动与冻结语义 = 未证实（需 ③ 复核）**：`runtime_agent.go:1488` 的 `AgentRunnerLaunchRequest` 由 `AgentRunnerProcessConfig` 派生，S1 代码未见与「冻结启动模板逐元素对账」同构的机制；FrozenSpawn 仅覆盖探针 spawn，不覆盖任务 run spawn。
- 竞态与多进程面未证：P107 KL-3（真实多进程 O_EXCL 交错未核验）、KL-4（未在真实多进程环境复现）——`docs/validation/ob59-a-report-injection.md` §7。

### 2.4 enforcement 约束映射

| 约束点 | 现有 stub 路径 | 真实 CLI 候选差异（S2 挂接清单） |
|---|---|---|
| A6 恒定写 | stub 自写 4 点（`tools/agent-stub/main.go:144-146/:183-187/:189-194/:268-272`）；P107 起 prfrail 编排注入 1 点（`agent_runner_run.go:105-114/:264-268`） | 真实 CLI 不写报告 ⇒ prfrail 只保证「自身无子进程」的 0 字节事实；CLI 自派子进程面不可注入（KL-1，S2 必须重评） |
| 三态消费 | 四读者一致（`agent_runner_evidence.go:36` 文件名、`agent_runner_run.go:302` 三值读取、缺失即证据缺口 fail-closed） | 语义不变（P107 契约覆盖核查判不须动 CONTRACTS）；空报告可能掩盖 CLI 下级进程 = 已知限制 |
| enforcement 记录 | 校验（`runtime_agent.go:231-236`）+ 组合准入绑定（`agent_runner_admission.go:20`），矩阵为 stub capability 事实声明 | S2 须按真实候选逐项重立 `AgentRunnerEnforcementMatrix`（ToolControl/NetworkControl verified findings，`internal/adapters/agent_runner_enforcement.go:20-46`），并与真实 argv（`ai_probe_copilot.go:348-351` 的 `--deny-url/--available-tools/--deny-tool`）对应 |
| Sandbox 检查层 | 接口已提前 S1（ADR-044，`ADR_REGISTER.md:55`，附条件 c「B 段不解锁 S-G1/S-G8」）；Windows 空实现 verdict unknown（`internal/guard/sandbox_windows.go:19`）；S1 触发 env `PRFRAIL_SANDBOX_CHECK` 默认 off（`internal/console/sandbox_preflight.go:15`） | S2 接入后 Sandbox 由「检查不可用」转「真实检查」，是 ADR-044 的兑现点；S-G8 解锁与 Sandbox 无直接因果，勿混 |
| 计量 | stub 无计费 | 真实候选走 premium credit：`--max-ai-credits` 下限 30（`ai_probe_copilot.go:20/:338`），`usage.json` 须可解析（`CONTRACTS.md:263` A6 证据集） |

### 2.5 P107 装配位置确认与剩余缺口

- **确认**：真实路径三态（缺失/空/非空）的 prfrail 侧写入方已就绪——`agent_runner_run.go:105-114` 恒定写点（spawn 后、等待前）、`:264-268` O_EXCL 不截断候选列表；A-pos 红转绿、A-neg1/A-neg2 通过（`docs/validation/ob59-a-report-injection.md` §3/§4）。
- **意义**：S2 接入真实 CLI 时，「无子进程写 0 字节、写失败留缺失、三态不互推」的 prfrail 半侧义务已履行，装配片只需解决 argv 注入与 enforcement 矩阵绑定，不必重构证据收集链。
- **剩余缺口**：① 真实 CLI 自写子 pid 列表义务名义仍在候选（A6 现文，`CONTRACTS.md:263`）——真实候选不写时 KL-1 生效；② 写入方换手由实现片先行契约覆盖核查（P106 §4.4 双重声明路径）；③ 写入前取证据目录失败的路径已由 P107 ⑤ Low 闭合（`ob59-a-report-injection.md` §6），但该结论依赖 reviewed path，S2 实机需回归；④ O_EXCL 真实多进程竞态未证（KL-4）。

## 3 产出 ②：S-G8 验证准备清单（只设计不执行）

### 3.1 harness 设计

- **被测面**：`prfrail run`（`cli.go:442` 用法）真实 CLI 候选 + `agent-runner-cli` 通道的**受监督路径端到端**；判定口径 = A5 postflight 六枚冻结事实（含 pid 报告腿重读重算对账，`CONTRACTS.md:261`）+ A6 三态 + `agentRunnerTerminalStatus` 终态映射（`agent_runner_run.go:239-246`：任一缺口不得 completed）。
- **驱动方式**：console CLI 命令 + 预置请求/能力/执法/可用性四记录；负例用 timeout / 外部 stop / 日志截断注入。
- **证据工件**：`<runRoot>/agent-runner-replay/runs/<requestId>/` 全工件（manifest×2、diff、logs×2、events、usage、stub.pid、stub-child.pid，`CONTRACTS.md:263`）+ 冻结事实对账读数。
- **判定口径**：completed ⇔ 干净退出 + 六事实齐 + 树验证 `stopped`；否则 uncertain/failed/cancelled（`agent_runner_run.go:239-246`）。
- **双重声明**：本片不执行任何真实候选调用（探针额度 0）；全部执行项属于后续验证片。

### 3.2 验证环境清单

| 要素 | 现状/来源 |
|---|---|
| Ubuntu VM | `10.0.0.199`（LZUbuntuLTS，Ubuntu 24.04，用户 larson；go1.22.12 @ `~/go1.22` 与 CI `GO_VERSION=1.22.12` 对齐；克隆 `~/LZProjects/prfrail`；SSH 须 `bash -lc`；goproxy.cn 可用）——仓库记忆 `prfrail-remote-validation.md` + P107 `vm-linux-leg.txt` |
| 真实候选 | GitHub Copilot CLI pinned（T026 固定摘要探测基线；`ai.go:571` 绑定 `ExpectedExecutableHash`）；模型显式 pin（禁 `auto`） |
| 计量通道 | premium credit（`--max-ai-credits` 下限 30；`ai_probe_copilot.go:20/:338`） |

### 3.3 逐项验收口径表（执行片 = 后续子片）

| # | 环境 | 命令形态 | 验收口径 | 预期读数 |
|---|---|---|---|---|
| 1 | Ubuntu VM | `prfrail ai check`（host-auth、pinned model） | `Probe` 判定字段（`ai_probe_copilot.go:50-54`） | `available`；`Reply=PONG`、`RequestsUsed=1`、`UsageSeen=true`、`ToolCalls=0` |
| 2 | 同上 | `ai check`（secret/BYOK） | BYOK 禁闭门先行（`ai_preflight.go:107-118`） | 无 `byok_confinement_unproven`；env 五键注入（`ai_probe_copilot.go:355-373`） |
| 3 | 同上 | `prfrail run` 真实候选端到端（S-G8 判据，`CHECKLIST_v91.md:152`） | completed 终局 + 六枚冻结事实 + postflight pid 腿重读对账（`CONTRACTS.md:261`） | task 全链 PASSED；S-G8 判据达成 |
| 4 | 同上 | 三态注入（候选不写/空/写非空列表） | 缺失→`uncertain`、空→无子进程、非空→解析列 表，不互推（`CONTRACTS.md:263`） | 三态分离；`agent_runner_run.go:302` 读数一致 |
| 5 | 同上 | premium credit 真实运行 | `usage.json` 严格 JSON 解码 + `RequestsUsed`；结算条目带 R/C hash（CONTRACTS A4 终局结算句） | `UsageComplete=true`；计量与结算自洽 |
| 6 | 同上 | enforcement 矩阵 + 真实 argv 对照 | `AgentRunnerEnforcementMatrix` 逐项 verified 与 `--deny-url/--available-tools/--deny-tool` 对应（`ai_probe_copilot.go:348-351`） | 准入接受； 无 unsupported 类拒绝 |
| 7 | 同上 | 负例：timeout / 外部 stop / 日志缺口 | 非 completed 终局 + 停机证据，`exitCode` 仅自然退出记录（`CONTRACTS.md:263`） | `uncertain/cancelled/failed`；fail-closed |

## 4 产出 ③：S2 路线图细化

| 次序 | 子片（建议名） | 类型 | 规模 | 依赖 | §12.1 试点候选 |
|---|---|---|---|---|---|
| 1 | `S2-ENFORCEMENT-ASSEMBLY`（装配片：真实候选 argv 注入 + enforcement 矩阵重立 + KL-1 重评 + 契约覆盖核查） | 行为变更实现 | **M**（候选 L：触及 admission/launch 接缝） | 停点 1 裁定 + ADR-049 落盘；P79 安全评审已履行（ADR-047 `COMPENSATED`） | **可作试点候选**——中等复杂度、行为变更类、有真门禁真审查（§12.1，`DELIVERY_DIRECTIVE.md:1084`）；且可承接试点顺延评估 |
| 2 | `S2-SG8-VALIDATION`（验证片：§3 harness 执行） | 验证/执行（含判据落地则混行为变更） | **M** | 装配片 | 视内容：纯执行验证不满足；含代码/判据落地则可作试点候选（主控不自行决定，推荐装配片为试点） |
| 3 | `S2-PRE-REASSESSMENT`（S2 前重评片：S-G1/S-G8 重评、R-3 重判、evidence 形态自产） | 评估 | **S** | 装配+验证两片；H-1 与 H-3 双解锁后（P106 §9） | **不可作试点**——评估类不满足 §12.1（纯文档/评估不落在「行为变更类」） |

- H-3 注记：试点顺延已 33 次（OB-156，`DELIVERY_DIRECTIVE.md:1285`）；装配片若以 `[PILOT]` 起跑且指标全达标，双轨① 成立、DR-FIX 复评转记录项（§12.2 双轨，`:1110`）。

## 5 ADR-049 立项建议（草案，待裁定）

> **待停点 1 b 裁定后才落盘**（落盘前本段仅为草案，不写入 `ADR_REGISTER`）。

- **决策**：S2 启动裁定——R-3 由「暂不可起跑 (A)」转为**评估推进**；P108 范围 = a（装配准备 + S-G8 验证准备）；**真实端到端装配与 S-G8 验证本体留后续子片**；S2 首个实现子片 = 真实候选装配（§4 第 1 行）。
- **四要素**：裁决人 = 用户；日期 = 停点 1 裁定日；理由 = S1 侧前置已齐（ADR-044 Sandbox 接口落地、ADR-047 补偿履行、P107 A 方向写入侧就绪、P106 六项前置复核完成），真实端到端成本与论证义务在 S1 内不可承受（ADR-045 理由链）；依据 = 用户同轮停点 1 裁定原文。
- **性质标注**：决策记录，非临时授权例外（同 ADR-042/043/044/045/046 体例；§1.7.4 五要素不适用）。
- **影响面**：`ADR_REGISTER` 新行；`DELIVERY_DIRECTIVE` v1.93 头部/§0.3 与台账行；`CHECKLIST_v92` 层 1 行更新；不触门表（S-G8 保持 blocked 至 enforcement 真实接入）。
- **回退**：若后续子片未立项、或 S2 前重评证据推翻「前置已齐」，另立 ADR 重判；本 ADR 不追溯改写 ADR-045。

## 6 停点 1 五项候选与推荐

| 项 | 推荐方向 | 风险标注 |
|---|---|---|
| a 片名/规模/类型 | `S2-ENFORCEMENT-HOOKUP` · 评估/准备类 docs-only · **S 档**（方案书+双语镜像+证据包；若 ADR-049 落盘+台账回写并入则升 M） | 若按 M 档报规模，须如实登记工作量；主控不自行升档 |
| b 准备范围与口径 | 三件产出 + ADR-049 草案（不落盘）+ 本五项 + 双语镜像 + 证据包；**ADR-049 推荐立**（停点 1 b 裁定通过后落盘） | 未裁定即落盘 = 越权（伪造授权前科参照 ADR-031）；落盘须同轮 v1.93 与台账同步 |
| c 升版 | **推荐升 v1.93**（若 ADR-049 立：头部 + §0.3 + 台账行）；不立 ADR 则不升版 | 升版触发双语六形状 + numstat 对称核对（P106 机械清单口径） |
| d OB-156 顺延登记 | **已登记**（`DELIVERY_DIRECTIVE.md:1285`，P108 步骤 0，第 33 次）；推荐**维持现登记、不重登**，收尾报告引用锚点；`CHECKLIST_v92` 更新 OB max = 156 | 重复登记会制造双登记位；CHECKLIST_v91「OB-156 待登记」措辞须随 v92 翻转 |
| e 模型与轮次 | 主控 `DeepSeek V4.1 Flash` High；①⑤ `DeepSeek V4 Pro`；⑥ `MAI Code 2 Flash` ≤3；⑦ 纯文档方案书不触 §7.2.1 ③ ⇒ `deepseek-v4-pro`；⑧ `prfrail-documenter`；轮次 ⑤1+1 / ⑥≤3 / ⑦1+1；批量辅助 0（不设下限，如实登记） | 若方案书被认定触及规则语义/门禁判据 ⇒ ⑦ 须按 §7.2.1 换 `gpt-5.3-codex` 并请用户裁定；不静默降级（§13.1.8） |

## 7 风险与机械核对清单

| 风险 | 等级 | 缓解 |
|---|---|---|
| 「只设计不执行」被执行（后续子片把方案书读作已授权实施） | High | 方案书 §1 起即双重声明；freedom-list 列「不实施」；子片立项须重新走停点与 §1.6 分级 |
| 门表被连带触碰 | Medium | ⑨ diff 路径集 `s1-exit{,_EN}.md` 零出现；本片不动任何门表行 |
| 新 CJK 字触发 G4b | Medium | 落稿前 gate 预检；命中即改写规避，不扩白名单（OB-3 先例） |
| 双语六形状 / numstat 不对称 | Medium | 每轮落稿后镜像比对六形状 + numstat 逐对相等 |
| S-G8 被读作已解锁 | High | 全文只写「验证准备」；显式保留「S-G8 保持 blocked 至 S2 enforcement 接入（`ADR_REGISTER.md:56`；`CHECKLIST_v91.md:152`）」；不出现解锁措辞 |
| 锚点漂移（行号随版本前移） | Low | 落稿前逐锚重读复核；P106 校准值（1082/1100/1108/1133/1186）已过期的事实如实登记，本方案书用现盘值（1084/1104/1110/1285） |
| 探针/真实候选调用被误执行 | High | 本片全程只读；探针额度 0 声明 + ⑨ diff 零代码文件；任何 `ai check`/`run` 实跑均属后续子片 |

## 8 证据锚点汇总

| 结论 | 锚点（现盘） |
|---|---|
| ADR-044 Sandbox 提前 S1（附条件 a/b/c） | `docs/ADR_REGISTER.md:55` |
| ADR-045 R-3=(A)、S-G8 blocked 至 S2 | `docs/ADR_REGISTER.md:56` |
| ADR-047 已 COMPENSATED（P79 履行） | `docs/ADR_REGISTER.md:58` |
| ADR max = 048（ADR-049 为下一编号） | `docs/ADR_REGISTER.md:59` |
| A5 pid 报告腿重读重算对账 | `docs/CONTRACTS.md:261` |
| A6 恒定写 / 三态 / 六事实口径 | `docs/CONTRACTS.md:263` |
| `model`≠`auto` 契约句 | `docs/CONTRACTS.md:222` |
| SessionBridge auto 非正式 | `docs/CONTRACTS.md:268/:283` |
| §12.1 试点选择标准 / 顺延配套 | `docs/DELIVERY_DIRECTIVE.md:1082/:1084/:1102` |
| §12.2 回退 / 复评 / 双轨 | `docs/DELIVERY_DIRECTIVE.md:1104/:1108/:1110` |
| §13.1.10 起跑消息即工件 | `docs/DELIVERY_DIRECTIVE.md:1344` |
| OB-156 第 33 次顺延（已登记） | `docs/DELIVERY_DIRECTIVE.md:1285` |
| 准则现版本 v1.93（v1.92 为上一版本行） | `docs/DELIVERY_DIRECTIVE.md:3` |
| S-G8 判据与状态行 | `docs/t027/CHECKLIST_v91.md:152` |
| §一 / 附段 A / 附段 B / §六 / S2 重启路径 | `docs/t027/CHECKLIST_v91.md:21/:56/:64/:69/:205` |
| P106 六项前置 + OB-59 C 落点 | `docs/validation/s2-enforcement-prevalidation.md:7/:28/:36` |
| P107 A 实施与 KL-1/KL-4 | `docs/validation/ob59-a-report-injection.md` §2/§3/§7 |
| 探针 probe / argv / 计量下限 | `internal/adapters/ai_probe_copilot.go:230/:326/:338` |
| AuthMode 闭集与模型拒绝 | `internal/adapters/ai_provider.go:47/:57`；`ai_probe_copilot_executor.go:436-441` |
| P107 恒定写点 / 三态读取 | `internal/adapters/agent_runner_run.go:109-113/:268/:302` |
| 生产装配入口 / 运行编排 / Launch 构建 | `internal/console/runtime_agent.go:189/:422/:1488` |
| 探针构造 / enforcement 旗标 | `internal/console/ai.go:571`；`internal/console/cli.go:300/:442` |
| Sandbox S1 触发默认 off | `internal/console/sandbox_preflight.go:15` |
| stub 侧四处写入点（P106 校准值） | `tools/agent-stub/main.go:144-146/:183-187/:189-194/:268-272` |
| Ubuntu VM 环境（10.0.0.199 / go1.22.12） | 仓库记忆 `prfrail-remote-validation.md`；P107 `03-red-green/vm-linux-leg.txt` |
