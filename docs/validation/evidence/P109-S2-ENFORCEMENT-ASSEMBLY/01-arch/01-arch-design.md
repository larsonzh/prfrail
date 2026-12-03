# P109 ① 架构方案书（`S2-ENFORCEMENT-ASSEMBLY` · 行为变更实现 · `[PILOT]` · M 档）

> 产出载体：① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（UI Max），单次派单，2026-12-03。
> 本文件为 ① 输出原文落盘；主控未改写结论，仅作两处文本层处置并已在下表登记：① 文末「主控锚点复核」两处行号更正；② §4 c 行「不因预算抠减」按 G4b 规避改写为「不因预算而缩减」（③ 预检发现 `抠` U+62A0 不在 HEAD 语料）。

## 0 结论摘要

- **`DESIGN: DONE`**。未发现 Medium+ 级设计阻塞或与准则 / 契约的必然冲突；存在两个必须交停点 1 裁定的设计分叉（prompt 来源、argv 记录落点），二者均可在「零契约改动」路径下闭环。
- 主控实测的两个事实已独立复核并给出行号（§1）。
- 推荐口径：argv 注入面 = 既有 `AgentRunnerCLIOptions.RunArgs/Env/EnvAllow`（零新类型）；enforcement 矩阵 ↔ argv 建立装配期机械校验（矩阵只作事实声明、argv 才是执法）；run 侧 FrozenSpawn 冻结对账全量落地；KL-1 如实记录、KL-4 进程级并发测试落地；真实候选端到端留验证片。
- 契约覆盖核查结论：本片**不必**修改 `docs/CONTRACTS{,_EN}.md`、`schemas/**`、契约 fixtures（推荐路径），论证见 §3。

## 1 主控实测事实的独立复核

**事实 1**：`cli.go` 的 `AgentCLI: AgentRunnerCLIOptions{...}` 只填 5 个字段。

- 装配处 `internal/console/cli.go:651-657`：仅 `Executable`、`Version`、`VersionArgs`、`Timeout`、`MaxLogBytes`；`RunArgs`、`Env`、`EnvAllow` 均零值 ⇒ 真实候选现以**空 argv** 启动、且**继承全量环境**。
- 空 argv 后果链：`agent_runner_pinned_cli.go:180-183`（`launch.Args` 优先、`config.RunArgs` 回落，两层皆空）⇒ `guard.StartManaged` 收到零 argv（`:220`）。
- 环境继承：`childEnv` 在 `len(env)==0` 时取 `os.Environ()`，`EnvAllow` 为空时不过滤（`:904-916`），仅追加 `PROOFRAIL_EVIDENCE_DIR`（`:222`）⇒ 无白名单。

**事实 2**：`agentRunnerRunRequest` 只是 `AgentRunnerProcessConfig` → `chain.AgentRunnerLaunchRequest` 的投影，全链路无 prompt / 指令来源。

- `agentRunnerRunRequest`（`internal/console/runtime_agent.go:1485-1507`）：`Launch.Args = process.Args`、`Launch.Env = process.Env`；`cli` 参数只贡献 `Timeout` / `MaxLogBytes` / `VerifyWait`。
- `process` 在 `agentRunnerBindTasks`（`runtime_agent.go:1621-1627`）由 `options.AgentCLI.RunArgs/Env` 派生，全任务共享同一值。
- prompt 来源穷尽核查：`chain.Step` 无文本字段（`internal/chain/models.go:30-38`）；`StepExecutionIntent` 仅 `ExecutionTarget + AgentRunnerFacts`（`models.go:88-92`）；`adapters.AgentRunnerRequest` 只有摘要字段（`internal/adapters/agent_runner.go:26-46`）；全库唯一 prompt 常量 = 探针 `copilotCLIProbePrompt`（`internal/adapters/ai_probe_copilot.go:15`）。
- 结论：运行链今天**没有任何位置**能向真实候选供给任务指令。

## 2 逐项回答

### 2.1 argv 注入面应在哪一层

**结论：注入面应落在 `AgentRunnerCLIOptions`（console 装配层），经既有 `AgentRunnerProcessConfig.Args` 与 `chain.AgentRunnerLaunchRequest.Args` 传导，无需在任何类型上新增字段。**

链路（写入 → 读取）：

- 写入侧唯一生产点：`internal/console/cli.go:651-657`。
- 读取侧：`runtime_agent.go:328-335`（launcher 构造透传 `RunArgs` / `EnvAllow`）；`runtime_agent.go:1621-1627`（ProcessConfig：`Command=Executable`、`Args=RunArgs`、`Env=Env`）；`runtime_agent.go:1485-1507`（launch 请求投影）；`agent_runner_replay_dispatcher.go:161-171`（dispatcher 组装 launchRequest）；`agent_runner_pinned_cli.go:180-183`（选择 argv）与 `:220-222`（spawn）。
- **缺参层只有一处**：`cli.go:651-657`。下游四层字段与读写均已存在且被消费（`chain/agent_runner_launcher.go:26-41` 注释明言 additive 进程参数不改变 replay/receipt 语义）。
- 否决替代：给 `chain.AgentRunnerLaunchRequest` 加 prompt 字段（`Args` 已存在且被消费，prompt 即 argv token）；给 `AgentRunnerProcessConfig` 加 prompt 字段（同理）。

### 2.2 prompt / 任务指令来源

核查结论：仓库中**不存在**任何可用的 prompt / 指令来源（§1 事实 2）。最小加法选项与契约成本：

| # | 选项 | 形态 | 契约成本 | 推荐 |
|---|---|---|---|---|
| A | `--agent-run-args` 可重复旗标（argv 逐 token，含 `-p <prompt>`；可再加 `--agent-prompt` 便捷旗标转发为 `-p`） | 仅改 `cli.go` 旗标面 + 填 `AgentCLI.RunArgs` | **零契约成本**：CONTRACTS 不枚举 `prfrail run` 旗标（`runUsage` 在 `cli.go:463` 属 CLI 自有文本）；argv 不是 wire 字段；不触 recordHash。风险 = prompt 明文进 argv，与 `CONTRACTS.md:230`「记录启动 argv 的脱敏形式」义务耦合 | **推荐（首选）** |
| B | request record 增字段（如 `promptHash` / `instruction`） | `adapters/agent_runner.go:26-46` 加字段 | **全级联**：① `CONTRACTS.md:212` 绑定句改写；② `schemas/agent-runner-request.schema.json` 为 strict（`additionalProperties:false` 在 `:6`、`required` 闭集在 `:21`）⇒ 必须加属性；③ `testdata/contracts/valid/agent-runner.json` 增 fixture；④ recordHash 域风险：`AgentRunnerRequest` 主体除 `priorSessionId` / `priorCompletionHash` 外无 `omitempty` ⇒ 新增字段无 `omitempty` 会让存量 record 的 recordHash 复算即破；有 `omitempty` 则新 record 绑定集扩张而域版本仍 `:1` | 不推荐 |
| C | 由 policy snapshot 携带 | `previewPolicy` 加字段 | 触 `plan-preview` schema ⇒ schema + fixtures + 契约文本全级联；且 policy 是 run 级而非 task 级，多任务每 task 不同 prompt 无法承载 | 不推荐 |
| D | 物化 context envelope（`contextHash` 指向实体） | 新建实体类型 | 契约新增实体，成本最高；与已冻结的 context envelope 形态兼容性未评估 | 不推荐 |

推荐 A 的配套要件：① run argv 必须走**单一构造函数**（对齐探针 `copilotCLIProbeArgs` 的「一个构造器」纪律，`ai_probe_copilot.go:326-354`），使「矩阵声明 ↔ 实际 argv」在构造层面不可能漂移；② prompt 值类校验（非空、去控制字符、长度上界），明文不入 store 记录；③ 风险标注：prompt 明文经 argv 传递意味着进程审计面暴露任务指令（host-auth 下可接受，探针同型），须在报告如实登记；若要求更高机密性，唯一路径是 B 并走协议先行。

### 2.3 enforcement 矩阵重立口径

现状：`AgentRunnerEnforcementMatrix` = `ToolControl` / `NetworkControl` 两枚 `AgentRunnerCapabilityFinding`（`agent_runner_enforcement.go:20-31`）；`ValidateAgentRunnerAdmission`（`:149-175`）只做平台与 binding 哈希对齐、时效与 `verified` 判定，**与 run argv 零接触**；真实候选 argv 的执法旗标仅存在于**探针**（`ai_probe_copilot.go:348-351`：`--deny-url` / `--available-tools` / `--deny-tool`），run 侧 argv 今天为空，全库无「矩阵 → run argv」校验。

重立口径（推荐）：

1. 语义区分写入代码注释与报告：矩阵 = **事实声明**；argv = **执法本身**。声明 `verified` 不改变子进程行为。
2. 对应关系：`ToolControl=verified` ⇔ run argv 携带 `--available-tools` 与 `--deny-tool`；`NetworkControl=verified` ⇔ run argv 携带两条 `--deny-url`（`https://*` / `http://*`）。允许 argv 强于声明，禁止弱于声明。
3. 装配层新增 `agentRunnerValidateEnforcementArgv(matrix, runArgs)`（fail-closed）：矩阵 verified 而 argv 缺旗标 ⇒ 拒绝；argv 带 enforcement 旗标而矩阵未 verified ⇒ 同样拒绝（执法面超出已声明事实 = 不可证）。调用点必须**先于探针额度认领**（`requireProbePermit` 在 `runtime_agent.go:291-300`），与既有 sandbox 预检同序。
4. argv 摘要绑定义务：义务落点 = **`docs/CONTRACTS.md:230`**（§7 的 CLI Agent 段，非 A6）；探针侧**已实现**（`copilotCLIProbeEvidence`，`ai_probe_copilot.go:463-508`），**run 侧未实现**（launch-intent / identity 字段闭集无 argv 摘要，`agent_runner_replay_dispatcher.go:200-247`）。推荐本片**暂不补**，理由见 §3.3；若停点裁定要补，三条落点全部触 `CONTRACTS.md:251` 的二文件协议字段清单 ⇒ 必须协议先行。

### 2.4 KL-1 重评

① 真实候选不写子 pid 列表时的准确后果：prfrail 恒定写点在 spawn 后、等待前以 `O_EXCL` 写空报告（`agent_runner_run.go:105-114`、`:268-280`）⇒ 报告**存在且为空（0 字节）**，落在三态第二态「确实无子进程」（`CONTRACTS.md:263`）；消费侧 `readAgentRunnerChildPIDs` 返回 `present=true, pids=[]`（`:356-379`），`collectAgentRunnerPidReports` 判 `PidReportsComplete=true`（`agent_runner_evidence.go:346-362`），树验证对空列表 trivially `gone=true`（`:298-324`），终态映射**不进入 `uncertain`**（`agent_runner_run.go:207-246`）。⇒ 后果 = CLI 自派下级进程被「无子进程」事实**掩盖**，仍可能判 `completed`。唯一补救面 = guard 停机证据与运行侧 stop 链，对真实 CLI 的派生态覆盖未证（属验证片）。

② 本片能否不改契约地「如实记录该已知限制」：**能**。落点 = 本片报告对 + 证据包；`CONTRACTS.md:263` 已有同向句（pid 报告文件名「接入真实 CLI 候选时必须重新评估文件名，恒定写与空文件语义不变」），本片把「真实候选当前不实现自写义务（若经验证片证实）」登记为该句的兑现结果。

③ 若要补「CLI 未写 ⇒ 显式 uncertain」的机械可证路径：**必须协议先行**（现文明定「文件存在且为空 = 确实无子进程」；按写入方区分等于新增第四种可判状态）。文件级顺序：`CONTRACTS{,_EN}.md:263` → `agent_runner_run.go:268-280`（写作者标记）→ `agent_runner_evidence.go:346-362`（读标记入判定）→ `agent_runner_run.go:207-246`（新 uncertain 分支）→ postflight pid 腿（`agent_runner_postflight.go`）与 `runtime_agent.go` 的 `readAgentRunnerEvidencePIDs`/`proveTaskStopped` → fixtures + 聚焦测试。结论：**这是本片唯一必然触 CONTRACTS 的选项**，推荐不选。

### 2.5 KL-4 重评（`O_EXCL` 真实多进程竞态）

本片可做（不依赖真实候选）：① 写模式竞态矩阵（进程级）：对同一 `stub-child.pid` 并发「prfrail 侧 `O_WRONLY|O_CREATE|O_EXCL`」×「模拟 CLI 写方（`O_TRUNC` / `O_APPEND` / `O_CREATE|O_EXCL`）」，断言 prfrail 永不截断既有列表、内容要么完整候选字节要么完整空字节；既有基线 `TestAgentRunnerChildReportEmptyAndMissingStayDistinct`（`agent_runner_run_test.go:140-170`）。② 并发 Start 槽位竞态：两并发 `StartAgentRunnerProcess` 同 run root，断言仅一赢家 spawn、败者无日志工件、身份镜像不被覆盖（`agent_runner_pinned_cli.go:130-146`）。③ 可测性接缝：`writeChildReport` 已是注入缝（`agent_runner_run.go:51-54`、`:109-113`）。必须留验证片：真实候选自身的写模式（open 旗标、写时点）未知，真实多进程交错与崩溃半写实测只能落 VM 验证片。

### 2.6 运行侧 FrozenSpawn 对账

现状：探针侧已有冻结模板（`CopilotCLIProbeInvocation.FrozenSpawn`，`ai_probe_copilot.go:37-43`；构造 `ai_probe_copilot_executor.go:350-383`；逐元素比对 `:944-992`）；运行侧无同构机制。

对账定义（推荐）：**冻结什么** = 装配期由单一构造函数产出 `AgentRunnerRunSpawnTemplate{Executable, Args, EnvKeys(闭集), Dir, Grace}`，env 键闭集 = `EnvAllow` ∪ {`PROOFRAIL_EVIDENCE_DIR`}；**在哪里冻结** = console 装配层构造后即不可变，经 `AgentRunnerPinnedCLIConfig` 传入 launcher；**何处比对** = `StartAgentRunnerProcess` 内、`guard.StartManaged` 之前（`agent_runner_pinned_cli.go:217` 前，应放在日志文件创建 `:205-213` 之前以避免半件）；**不一致落点** = `ErrInvalidAgentRunnerLauncher` 包装错误、零工件、槽位由既有 defer 释放（`:167-173`）。本片可**全量落地**（纯代码 + 单元测试）；真实候选实机对账留验证片。

## 3 契约覆盖核查结论（本片最重要）

**结论：推荐口径下不需要修改 `docs/CONTRACTS{,_EN}.md`、`schemas/**`、契约 fixtures。**

### 3.1 为什么可以不改契约

1. argv 注入只填**既有未用字段**（`runtime_agent.go:56-68`），A6 已把 `Args/Env` 定为 additive 进程参数。
2. 矩阵 ↔ argv 校验 = 纯校验增强：不新增 record、不新增字段、不改变任何 recordHash 输入集；fail-closed 校验在 `CONTRACTS.md:224`（required 能力不可验证即 preflight 阻断）已有依据。
3. FrozenSpawn 对账 = 纯进程侧机制，模板不落盘，不改 A2 的 launch-intent 先行语义。
4. KL-1 = 文档侧登记（§2.4②）。
5. KL-4 = 测试侧，不改生产语义。

### 3.2 「看似要改、其实不需要」

| 看似要改 | 实际不需要的理由 |
|---|---|
| 给 `chain.AgentRunnerLaunchRequest` 加 prompt 字段 | `Args` 已存在且被消费，prompt 是 argv token（`chain/agent_runner_launcher.go:32-33`） |
| 给 enforcement schema 加 argv 字段 | 矩阵保持事实声明；argv 属 run 侧装配产物，不进 enforcement record |
| 改 pid 报告文件名 | A6 已预留「接入真实 CLI 候选时必须重新评估」；本片不换名（换名才触 `:263` + `agent_runner_evidence.go:34-37` + 六事实域 `:364-374`） |
| 记录 argv 摘要（`:230` 义务） | 是**真义务**，但不是「本片实现 argv 注入」的前置；可如实登记为遗留项转验证片 / 后续契约片 |

### 3.3 真会触契约的点（若停点选择走它们）

1. request record 增字段：`CONTRACTS.md:212` → `agent-runner-request.schema.json`（strict）→ fixture → recordHash 域语义。
2. argv 摘要入 launch-intent / identity：`CONTRACTS.md:251` 二文件协议字段清单为描述性闭集；加字段或加第三文件均须先改该句。
3. KL-1「代写 ⇒ uncertain」：改 `CONTRACTS.md:263` 三态语义。
4. pid 报告文件名变更：改 `:263` + `agent_runner_evidence.go:34-37` + `AgentRunnerPidReportsDigest`（`:364-374`）+ postflight 腿。

### 3.4 协议先行顺序（若 3.3 任一项被选定）

按 §1.4：CONTRACTS 双语 → schema / fixtures → 代码 → 聚焦测试 → 文档回写；且该部分必须单独成环。推荐口径零触发。

## 4 停点 1 五项候选（推荐方向 + 风险标注）

| 项 | 推荐方向 | 风险标注 |
|---|---|---|
| a 范围与实现口径 | argv 注入（旗标 + 填充 `RunArgs/Env/EnvAllow`）+ 矩阵重立与装配期校验 + KL-1 如实登记（不选「代写 ⇒ uncertain」）+ KL-4 进程级并发测试 + run 侧 FrozenSpawn 全量；**不含**真实候选调用、不含 S-G8 执行、不含 pid 文件名变更、不含 argv 摘要落盘 | 若裁定并入 KL-1③ 或 argv 摘要落盘 ⇒ 本片升级为「触契约」片，须重排 §3.4 并重估规模（M→L 风险）；主控不得自行并入 |
| b 契约覆盖核查结论 | 采纳 §3 的「零契约改动」：`CONTRACTS{,_EN}.md`、`schemas/**`、契约 fixtures **本片零触碰**；`:230` argv 记录义务登记为遗留项转验证片 / 后续契约片 | 「零触碰」≠「零论证」：报告须附 §3.2 逐项豁免论证与 §3.3 触契约条件清单，防后续片误读为已授权扩契约 |
| c 规模与 ⑦ 档位 | 规模 **M**（旗标 + 校验 + FrozenSpawn + 并发测试，约 4–6 个文件 + 双语报告）；⑦ = `gpt-5.3-codex` 常规 1+2（代码 / 进程 / spawn 语义类，按 §7.2.1 属 Codex 域；非纯文档，不适用 V4 Pro 降档） | 若并入契约改动，⑦ 输入含契约语义 ⇒ 仍 Codex 且可能需升档；⑥ 本片按满额 ≤3，不因预算而缩减 |
| d 探针额度 | **0**。装配与全部测试用 stub / 模拟 CLI，不调用真实候选 | 若要求装配后做一次真实 capability 读数（不建议——矩阵是 declared 记录，真实读数属验证片）⇒ 须按 §7.6 提请 |
| e 模型与轮次 | 主控 Flash High；①⑤ = V4 Pro；⑥ = MAI Code 2 Flash ≤3；⑦ = Codex 常规 1+2；⑧ = documenter + Flash；轮次 ⑤1+1 / ⑥≤3 / ⑦1+2 | 本片触及 spawn / 进程语义 ⇒ 按 §13.1.8 第 1 类触发条件，主控应**主动提示**「建议升级主控模型」或获同轮授权后切换，不静默 |

## 5 改动点清单（文件级）

**本片必做**：

| 路径 | 新增/修改 | 描述 | 影响范围 |
|---|---|---|---|
| `internal/console/cli.go` | 修改 | 新增 `--agent-run-args`（可重复，argv 逐 token）；可选 `--agent-env-allow`；`AgentCLI` 装配（`:651-657`）填 `RunArgs` / `EnvAllow`；`runUsage`（`:463`）同步 | CLI 面；不触 adapters |
| `internal/console/runtime_agent.go` | 修改 | `agentRunnerValidateCLI`（`:1827`）扩展：RunArgs 非空且含 prompt 旗标且值非空；新增 `agentRunnerValidateEnforcementArgv` 并在 Step 1 预条件（`:226-245` 区域）调用，先于 `requireProbePermit`（`:291-300`） | 装配预条件；fail-closed |
| `internal/adapters/agent_runner_run_args.go`（新） | 新增 | run argv 单一构造函数 + 值类校验（镜像 `copilotCLIProbeValidateFlagValue` 的闭集纪律，`ai_probe_copilot_executor.go:438-481`）；run 允许旗标白名单逐项列出交由 ⑦ 审 | 新文件；零 wire 面 |
| `internal/adapters/agent_runner_pinned_cli.go` | 修改 | `AgentRunnerPinnedCLIConfig` 加冻结模板字段；`StartAgentRunnerProcess` 在 `guard.StartManaged` 前逐元素比对 | launcher spawn 路径；失败零工件 |
| `internal/adapters/agent_runner_run_test.go` 等 | 修改/新增 | O_EXCL 竞态矩阵 + 并发 Start 槽位 + FrozenSpawn 失配 + 矩阵 ↔ argv 正反例 | 测试面 |
| `internal/console/runtime_agent_*_test.go` | 修改/新增 | 装配级断言：注入后 `launch.Args` 端到端一致 | 测试面 |
| `docs/validation/s2-enforcement-assembly{,_EN}.md` + `docs/validation/evidence/P109-.../` | 新增 | 报告对 + 证据包（`00-briefing.md` / `MANIFEST.md` / `SHA256SUMS.txt`） | 文档面；双语六形状 |

**留验证片（本片不动）**：`docs/CONTRACTS{,_EN}.md:230/:263`；`schemas/**` 与 `testdata/contracts/**`（仅当 §3.3 被选定）；`tools/agent-stub/main.go`；真实候选端到端 / S-G8 harness / premium credit / BYOK run（P108 §4.3 七项验收口径全部留验证片）。

## 6 断言矩阵

**A-pos**：

| # | 断言（可执行描述） |
|---|---|
| A-pos1 | argv 注入端到端：`Launch.Args == 声明的 RunArgs` 且 `Command == Executable`（`cli.go:651` → `runtime_agent.go:1485` → `agent_runner_replay_dispatcher.go:161` → `agent_runner_pinned_cli.go:180`） |
| A-pos2 | 矩阵 verified ⇔ argv 旗标：两枚 verified + argv 含 `--deny-url` 双条 / `--available-tools` / `--deny-tool` ⇒ 校验返回 nil |
| A-pos3 | 冻结对账一致：模板与 spawn 逐元素相等 ⇒ 正常 spawn（假 launcher 进程） |
| A-pos4 | EnvAllow 生效：`EnvAllow=["PATH"]` + `launch.Env` 含多余键 ⇒ 只保留 PATH 且 `PROOFRAIL_EVIDENCE_DIR` 恒在 |
| A-pos5 | O_EXCL 不截断：既有基线保持绿；并发版新增通过 |
| A-pos6 | 空报告仍是事实：候选写空 / 代写空 ⇒ `PidReportsComplete=true` 且 `ProcessPidReportsHash` 合法 |

**A-neg**：

| # | 断言（应 fail-closed） |
|---|---|
| A-neg1 | 矩阵 verified 但 argv 缺对应旗标 ⇒ 装配预条件拒绝，且在 `requireProbePermit` 之前（额度未烧） |
| A-neg2 | argv 带 enforcement 旗标但矩阵未 verified ⇒ 拒绝 |
| A-neg3 | FrozenSpawn 失配（差 1 token）⇒ 拒绝 spawn、日志与镜像零工件、槽位已释放 |
| A-neg4 | env 键溢出白名单 ⇒ `childEnv` 过滤后不含该键 |
| A-neg5 | 缺失报告 ≠ 空报告：删除报告 ⇒ `PidReportsComplete=false` ⇒ 终态 `uncertain`，不得互推 |
| A-neg6 | 并发 Start 仅一赢家：败者错误可 `errors.Is` 识别、无日志工件、镜像不被覆盖 |

## 7 风险表

| 风险 | 等级 | 缓解 |
|---|---|---|
| argv 注入导致既有离线测试回归（stub 路径依赖空 argv / 空 env） | High | stub 路径不经 `cli.go` 装配（测试走 `testInMemoryLedgers` 装配），改动集中生产装配与 launcher 比对；落地后全量回归 `go test ./internal/console/... ./internal/adapters/...`；比对逻辑对「无冻结模板」保留兼容路径（对齐探针 `FrozenSpawn=nil` 兼容分支） |
| 矩阵与 argv 对应不可证 | Medium | 单一 argv 构造器 + 装配期校验把「对应」固化为构造不变量；报告区分「事实声明」与「执法」；残留面登记验证片 |
| 契约被顺手改动 | High | §3.3 白名单 + freedom-list 显式「不改 CONTRACTS / schemas / fixtures」+ ⑨ diff 路径集断言 `docs/CONTRACTS*`、`schemas/`、`testdata/contracts/` 零出现 |
| prompt 缺失被静默当作空串 | High | `agentRunnerValidateCLI` 增加「RunArgs 非空且含 prompt 旗标且值非空」fail-closed；prompt 值类校验；A-neg 覆盖 |
| 冻结模板与 spawn 之间 TOCTOU | Low | 模板构造即拷贝、不可变；比对紧贴 `guard.StartManaged`；与探针 Element 0 同构 |
| KL-1 空报告掩盖 CLI 下级进程被误读为「已解决」 | Medium | 如实登记 + 报告显著位置声明三态口径未变、掩盖风险仍存在、由验证片实测定性 |
| 并发 O_EXCL 测试无法完全代表真实 CLI 写模式 | Low | 边界显式声明；真实交错留验证片 |
| `--agent-run-args` 与既有旗标组合引入新误用 | Low | `agentRunnerRunInputs` / `executeAgentRunnerRun` 前置校验；usage 文本同步 |
| prompt 明文进进程审计面 | Medium | 探针 host-auth 先例；报告如实登记；如需升级走选项 B 协议先行 |

## 8 证据锚点汇总（现盘校准值）

| 结论 | 锚点 |
|---|---|
| AgentCLI 装配只填 5 字段 | `internal/console/cli.go:651-657` |
| `AgentRunnerCLIOptions` 定义（含 RunArgs / Env / EnvAllow） | `internal/console/runtime_agent.go:56-68` |
| launcher 构造 / ProcessConfig 派生 / runRequest 投影 | `runtime_agent.go:328-335`、`:1621-1627`、`:1485-1507` |
| argv 回落 + childEnv 白名单 | `agent_runner_pinned_cli.go:180-183`、`:904-916` |
| 恒定写点 / 三态读 / 终态映射 | `agent_runner_run.go:105-114`、`:268-280`、`:356-379`、`:207-246` |
| 六事实 pid 腿 | `agent_runner_evidence.go:346-374`；文件名 `:34-37` |
| 矩阵与 admission | `agent_runner_enforcement.go:20-31`、`:149-175` |
| request 域与严格解码 | `agent_runner.go:13`、`:73-102`；`evidence/event.go:247-260`（`DisallowUnknownFields` 在 `:252`） |
| request schema strict | `schemas/agent-runner-request.schema.json:6`（`additionalProperties:false`）、`:21`（`required`） |
| 探针 argv 与 model 拒绝 | `ai_probe_copilot.go:326-354`；`ai_probe_copilot_executor.go:436-441` |
| FrozenSpawn（探针侧） | `ai_probe_copilot.go:37-43`；`ai_probe_copilot_executor.go:350-383`、`:944-992` |
| launch-intent / identity 字段 | `agent_runner_replay_dispatcher.go:200-247` |
| argv 记录义务 | `docs/CONTRACTS.md:230` |
| A4 / A5 / A6 | `docs/CONTRACTS.md:259`、`:261`、`:263` |
| §1.4 / §12.1 / §12.2 / §13.1.10 | `docs/DELIVERY_DIRECTIVE.md:176`、`:1082`、`:1104`、`:1344` |

## 主控锚点复核（2026-12-03）

| 项 | ① 原值 | 主控实测 | 结论 |
|---|---|---|---|
| `agentRunnerValidateCLI` | `:1827` | `:1827` | 一致 |
| `writeEmptyAgentRunnerChildPIDReport` | `:268-280` | `:268`（`O_EXCL` 在 `:270`） | 一致（区间可读） |
| `DisallowUnknownFields` | `event.go:247-260` | `:252` | 一致 |
| request schema `additionalProperties` / `required` | `:5` / `:26` | `:6` / `:21` | **已更正** |
| `writeChildReport` 注入缝 | `:51-57` | `:51-54`、`:109-113` | 一致 |
