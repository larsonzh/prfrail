# P111-S2-ARGV-EVIDENCE · ① 方案设计（deep-reasoner，Max 档）

> 结论行：**DESIGN: DONE**（无 Medium+ 设计风险；无停止条件命中；停点 1 五项候选决定权在用户）
> 角色边界：本文件只做设计分析；不实现、不改 `docs/CONTRACTS*.md`、不改 `schemas/`、不改任何 Go 文件、不 commit/push、不跑付费探针。
> 引用纪律：契约/代码引用一律 `file:line`，行号已用工具逐一坐实（附录 A 锚点总表）。

## 0 结论摘要

1. 义务对象：`docs/CONTRACTS.md:230` 的「ProofRail 记录启动 argv 的脱敏形式」是 run 侧独立义务实例（与探针侧 CN:214「实际传参以探测证据的 argv 摘要为准」同族纪律、不同义务），探针侧已实现、run 侧未实现。
2. 落点：P109 三条落点（launch-intent 字段、process-identity 字段、第三文件）全部触 `CN:251`/`EN:245` 描述性闭集 ⇒ 协议先行成立；第四条（`chain.AgentRunnerLaunchRequest/Result` 承载有效 argv）不触契约，属纯代码承载。
3. 推荐口径：**解法 α + 方案 A**——intent 记「请求 argv 摘要」、identity 记「实际 spawn argv 摘要」，摘要素 = 整条 argv 的 canonical JSON 摘要 + token 数 + 总字节数。
4. 摘要域：新增 `proofrail:agent-runner-launch-argv:1\n`；`agent-runner-launch-receipt`/`agent-runner-process-identity` 两域**不升版**（升版会使全部既有 launch 记录重放失败，违反 `CN:251` 单调协议）。
5. 兼容路径：新字段 `omitempty` + 「存在即齐整」校验 ⇒ 既有记录/既有 Go 单测零失效；未冻结 spawn 路径零值兼容。
6. schemas 与契约夹具：**零改动**（store-local 记录从来不在 schema/fixture 域内，有 ownership/prebuild-set 先例）；契约测试矩阵全落 Go 单测。
7. 假记录消解：单点同源（有效 argv 只在 `agent_runner_pinned_cli.go:227` 一处派生，同一 slice 喂对账、spawn、回传）+ α 双侧显式命名。
8. 失败路径：`ErrAgentRunnerLaunchIdentityUnproven` 触发集与 `reclaimUnprovenLaunch` 零改动；spawn 摘要缺失**不**触发回收（回收会销毁证据）。

## 1 义务解析

### 1.1 CN:230 原文与义务主体

`docs/CONTRACTS.md:230`（CLI Agent 段，§7）：

> ……ProofRail 记录启动 argv 的脱敏形式、cwd、环境白名单摘要、agent/config/version 摘要、session ID、进程身份、事件/日志、时间/调用/费用、停止证据以及前后 manifest/diff。……

- 义务主体 = ProofRail（产品侧）；对象 = 一次 CLI Agent 启动（launch），不是探测、不是会话。
- 记录项清单中与 argv 同列的三项：**启动 argv 的脱敏形式**、cwd、环境白名单摘要。
- 本片范围：仅 argv 一项（片名 `S2-ARGV-EVIDENCE`，台账 P111 边界「只做 `:230` 义务」）；cwd 与 env 白名单摘要不在本片，见 §3.3 边界登记。

### 1.2 「argv 的脱敏形式」最小充分集

1. **核心**：整条 argv（含 executable）的 RFC 8785 canonical JSON 摘要——不可逆、可复算、绑定实际传参；这正是探针先例的形态。
2. **旁证**：token 数与总字节数（Σ UTF-8 字节长度）——使摘要覆盖面可机械审查，且不泄露内容；空 argv 合法（token 数 0、字节数 0，摘要覆盖 `{"executable":"…","args":[]}`）。
3. **绑定**：摘要必须落在能证明「启动了什么」的 store-local 记录上（launch-intent 与 process-identity，§2）。
4. **判据**：明文 token 不得进入任何 ProofRail 写入的记录、日志、错误文本（§3.4 的机械验证判据）。

### 1.3 与探针侧 argv 摘要的关系：同族纪律、两条义务实例

- 探针侧义务句：`docs/CONTRACTS.md:214`「……实际传参以探测证据的 argv 摘要为准……」（可用性探测段，对象 = 探测调用）。
- run 侧义务句：`docs/CONTRACTS.md:230`「ProofRail 记录启动 argv 的脱敏形式」（CLI Agent 段，对象 = 正式启动）。
- 文本依据：两句位于不同段落、不同主语对象（探测 vs 启动），是**两条义务实例**；共享同一脱敏纪律（canonical JSON 整条摘要、环境只记键名）。
- 探针侧**已实现**：`copilotCLIProbeEvidence`（`internal/adapters/ai_probe_copilot.go:463` 起；`:493-501` 对 `{executable, workingDirectory, args, environmentNames, …}` 编码 canonical JSON；`:510` 以 `proofrail:copilot-cli-availability-probe:1\n` 计算摘要，明文 `args` 只存在于摘要输入、不落记录）。
- run 侧**未实现**：`AgentRunnerLaunchReceipt`（`agent_runner_launch_receipt.go:27-44`）与 `AgentRunnerLaunchIdentity`（`:54-62`）字段闭集无 argv 摘要；派发链未计算未写入（`agent_runner_replay_dispatcher.go:166-261`）。
- 结论：本片兑现的是 CN:230 的 run 侧义务；按探针同款纪律新建 run 侧证据，不是迁移探针义务。

## 2 落点确认

### 2.1 P109 三条落点逐一坐实

依据：`docs/validation/s2-enforcement-assembly.md:63-90`（§5 契约覆盖核查，`:70` 记录 argv 摘要是真义务、`:73` argv 摘要入 launch-intent 或 identity、`:76` 遗留项登记）；`docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/01-arch/01-arch-design.md:102-107`（§3.3 真会触契约的点）。

- **落点 1 = launch-intent 字段**：`docs/CONTRACTS.md:251`「launch-intent，含 `launchId`、`requestId` 与 `requestHash`、run/task/step/attempt、`adapterId`、重确认时刻与授权/预算绑定摘要」为描述性闭集；EN 对应 `docs/CONTRACTS_EN.md:245`。
- **落点 2 = process-identity 字段**：`docs/CONTRACTS.md:251`「process-identity，绑定 intent 摘要与不透明进程身份」；EN 对应 `docs/CONTRACTS_EN.md:245`。
- **落点 3 = 第三文件**：二文件协议本身是闭集，加第三文件同样必须先改该句。
- 结论：补 argv 摘要必然触 `CN:251`/`EN:245` ⇒ 协议先行成立，与本片「协议先行 + 实现一体」定位一致。

### 2.2 第四条落点检查（chain 端口结构体）

- `chain.AgentRunnerLaunchRequest` / `AgentRunnerLaunchResult`（`internal/chain/agent_runner_launcher.go:22-41`）需要承载「有效 argv 回传」——但这是**纯 Go 内部端口**：CONTRACTS 全文无任何句子描述该端口的 Go 字段；A6 段（`CN:263`）只描述行为与工件、不描述端口字段。
- 结论：**第四条落点存在但零契约成本**，推荐承载（launcher 经 `AgentRunnerLaunchResult` 回报 spawn argv 摘要）。这正与 P109 四项豁免第 1 条同型（`chain.AgentRunnerLaunchRequest` 加 prompt 字段不需改契约的理由——`Args` 已存在且被消费）。
- 其余候选（usage.json / completion record / enforcement record / request record）一律不承载：completion/request 是 wire record（触 `CN:212` 与 schema 严格闭集），enforcement 保持事实声明（P109 豁免第 2 条同型），usage 是 A6 工件（六事实口径，`CN:263`，超片界）。

## 3 字段口径候选

### 3.1 三方案对比

| 维度 | 方案 A（推荐） | 方案 B | 方案 C |
|---|---|---|---|
| 字段 | intent：`requestArgvDigest` + `requestArgvTokenCount` + `requestArgvBytes`；identity：`spawnArgvDigest` + `spawnArgvTokenCount` + `spawnArgvBytes` | intent/identity 各一个 `argvDigest` | 逐 token `[{len,digest}]` 数组 |
| 脱敏形态 | 整条 canonical JSON 摘要 + 旁证两数 | 纯摘要 | 逐 token 摘要 |
| 明文判据可验性 | 强（哈希串 + 非负整数，可断言无 token 子串、可核数量级） | 中（仅哈希串） | 中（长度阵列泄漏 token 边界） |
| 记录体积 | 每记录 +2 整数 | 最小 | 随 token 数线性 |
| 与探针先例一致性 | 高（同构整条 canonical JSON 摘要） | 高 | 低（先例无逐 token 形态） |
| 契约修订幅度 | `:251`/`:245` 两处字段清单各 +3 名 | 最小 | 需另述数组元素结构 |
| 变异检验力 | 摘要变 + 旁证数变均可断言 | 仅摘要变 | 同 A |

推荐 **A**。理由：① 台账 P111 验收证据第 ④ 条「明文 argv 不入记录的机械可验证断言（脱敏形态长度 + 摘要）」需要 token 数与字节数旁证；② 两记录字段名区分「请求/实际」（α 命名）直接防止假记录语义混淆；③ 与探针先例同构、评审成本最低。

### 3.2 摘要输入形态

- 域：`proofrail:agent-runner-launch-argv:1\n`（§4）。
- 输入：RFC 8785 canonical JSON `{"executable":"<exe>","args":["…","…"]}`（含 executable 以增强绑定，与探针先例 `copilotCLIProbeEvidence` 同构）。
- `tokenCount = len(args)`；`bytes = Σ UTF-8 字节长度(token)`；`args` 空 ⇒ tokenCount=0、bytes=0（摘要仍合法且可复算）。

### 3.3 放入 intent / identity / 双侧

- **双侧（推荐，= 解法 α）**：intent 记「请求 argv」摘要，identity 记「实际 spawn argv」摘要。
- 单侧不可取：intent 是 spawn **之前**唯一落盘的 launch 记录；若仅 identity 携带摘要，则 FrozenSpawn 失配拒 spawn、版本预检失败等「启动尝试失败」路径上，本次尝试的 argv 证据永久缺失（审计缺口）。identity 侧若缺席，则「实际 spawn 了什么」不可证——恰是假记录风险本尊。

### 3.4 明文判据（可机械验证）

1. **判据 1（明文不入记录）**：intent/identity 序列化字节中，任意 argv token 不以子串出现（测试注入哨兵 token 断言）。
2. **判据 2（值域闭集）**：新增字段取值 = `sha256:<64hex>`（复用 `evidence.ValidHash`）或非负整数。
3. **判据 3（错误文本）**：ProofRail 构造的错误/失败分类不拼接 argv token（失败分类闭集先例 `ai_probe_copilot.go:455-468`）。
4. **范围限定**：判据只约束 ProofRail 写入的 store-local / wire 记录与 ProofRail 自身日志/错误；子进程自产 stdout/stderr（A6 工件 `stdout.log`/`stderr.log`）由子进程控制、不在本判据范围——该审计面暴露已在 P109 设计 §2.2 登记（prompt 明文经 argv 传递、host-auth 下接受），本片不改此结论。

## 4 摘要域设计

### 4.1 域字符串与命名纪律

- 新域常量 `agentRunnerLaunchArgvDomain = "proofrail:agent-runner-launch-argv:1\n"`。
- 与既有命名纪律一致：`proofrail:agent-runner-launch-receipt:1\n` / `proofrail:agent-runner-process-identity:1\n`（`agent_runner_launch_receipt.go:13-14`）、`proofrail:agent-runner-pid-reports:1\n`（`agent_runner_evidence.go:402`）等 `proofrail:agent-runner-<name>:<ver>\n` 形态。

### 4.2 是否升域版本号

- **新域从 `:1` 起；`agent-runner-launch-receipt` 与 `agent-runner-process-identity` 两域保持 `:1` 不升版；记录包装 `SchemaVersion`（`"1.0.0"`，`internal/evidence/event.go:14`）不动。**
- 理由：
  1. 升 `:2` 会使全部既有 launch 记录在重放校验时 recordHash 重算失败（`digestMessage` 以域为前缀，`internal/adapters/filequeue.go:824-830`）⇒ 直接违反 `CN:251` 单调协议（intent 已存在不得重发/relaunch、已发布文件不得删除替换）。
  2. receipt/identity 的 recordHash 只与自身 body 比较，不存在跨版本摘要等值需求；`proofrail:agent-runner-policy-write-guard:2\n` 升 `:2` 的理由（跨版本摘要不得比较为相等，`CN:232`）在本记录上不存在。
  3. 新字段以 `omitempty` 加入 body：旧记录（缺字段）经新代码校验与重放字节不变；新记录自然携带新字段，body 变化由各记录自身的 recordHash 覆盖，无需域版本参与。

### 4.3 兼容性影响表

| 对象 | 影响 |
|---|---|
| 既有 launch-intent / identity 记录 | **可重放**：`Decode*` + `Validate*` 通过（`omitempty` 零值路径）；recordHash 逐字节不变 |
| `ValidateAgentRunnerLaunch*` 对旧记录 | **接受**（新增校验仅在字段存在时生效，§8 #1） |
| 既有 fixture / 测试 | **零失效**：`testdata/contracts` 无 launch fixtures（grep 零命中）；Go 单测动态构造、无硬编码 launch recordHash（grep 零命中） |
| 旧二进制读新记录 | **拒绝**（`DecodeStrictJSON` 的 `DisallowUnknownFields`，`internal/evidence/event.go:247-259`）——登记为已知边界：跨版本二进制共读同一 live run root 本就不受支持（ownership/runRootHash 纪律同型），报告如实登记，不设 `SchemaVersion` 迁移 |

## 5 有效 argv 取值问题（关键）

### 5.1 现状事实链

- dispatcher 构造 `launchRequest.Args = dispatcher.Process.Args`（`agent_runner_replay_dispatcher.go:166-175`）。
- 生产装配 `process.Args = options.AgentCLI.RunArgs`（`internal/console/runtime_agent.go:1639-1643`）。
- launcher 有效 argv：`args := launch.Args; if len(args)==0 { args = launcher.config.RunArgs }`（`agent_runner_pinned_cli.go:227-229`），同一 slice 喂 spawn。
- FrozenSpawn 对账同口径（`:977-981`）；对账通过 ⇒ `args == frozen.Args`；失配在版本预检/槽位/日志/工件之前零工件拒 spawn（调用点 `:180`、函数 `:969` 起）。
- launcher 配置、FrozenSpawn、dispatcher 的 Process 三者同源 = `AgentCLI.RunArgs`（`runtime_agent.go:335-352`）。

⇒ 生产路径「dispatcher 所见 Args」=「实际 spawn argv」恒成立。假记录风险仅在 ① `Process.Args` 为空且 `config.RunArgs` 非空（非生产构造，如 A2 时代 dispatcher）或 ② 未来引入第二条 argv 派生路径时出现。

### 5.2 可选解法逐项评估

- **解法 α（推荐）**：intent 记「请求 argv」摘要（显式命名 `requestArgv*`，不声称是实际 argv）；identity 记「实际 argv」摘要（`spawnArgv*`），launcher 经 `AgentRunnerLaunchResult` 回报有效 argv 摘要——launcher 是唯一裁决 effective argv 的组件。
  - 契约修订幅度：`CN:251`/`EN:245` 两处字段清单各 +3 字段名（§7）；
  - 对 `ErrAgentRunnerLaunchIdentityUnproven`：**不新增触发**（摘要缺失不回收，§5.3）；
  - 对 `reclaimUnprovenLaunch`：**零影响**（触发集不变，`agent_runner_replay_dispatcher.go:243/:254/:258`）；
  - 分层：不破坏——launcher 回报自己的 spawn 事实属既有 result 通道（`ProcessID`/`StartedAt` 同型）。
- **解法 β（两侧都只记实际 argv，intent 留空/延迟）**：**拒绝**。intent 发布先于 spawn，「实际 argv」彼时尚未由 launcher 裁决（时序不可行，除非要求 launcher 提前暴露解析，等同 γ）；且 spawn 失败路径 argv 证据永久缺失（§3.3）。
- **解法 γ（dispatcher 侧解析有效 argv）**：**拒绝**。dispatcher 必须知道 launcher 的 `config.RunArgs` 回落规则，破坏 `chain.AgentRunnerLauncher` 端口分层（端口契约 `agent_runner_launcher.go:12-19` 未承诺该解析）；冻结后对账口径属 launcher 内部实现。
- **解法 δ（并入 α 的实现纪律）**：单点同源——有效 argv 只在 `agent_runner_pinned_cli.go:227` 一处派生，同一 slice 喂对账、spawn、回传，构造层面不可能漂移（对齐 P109「单一构造函数」纪律与 OB-150 argv/env 单点同源）。

### 5.3 对失败路径的影响

- `ErrAgentRunnerLaunchIdentityUnproven` 触发集不变：launchId 不符（`:243`）、identity 构造失败（`:254`）、identity 写失败（`:258`）。**spawn argv 摘要缺失不加入触发**——已证启动的进程因「证据不完整」被回收反而销毁证据（回收 = 停机），且 identity 缺失本身已由既有路径处理。
- `reclaimUnprovenLaunch`（`agent_runner_replay_dispatcher.go:85-106`）：零改动。
- launch-intent 已发布但 argv 摘要缺失（本修订前旧记录 / 非生产构造）：重放兼容（`omitempty`），不视为 conflict；不变式「intent 存在 ⇒ 不 relaunch」不受影响；**不设任何回填/补写路径**（store-local 协议单调，禁止替换已发布文件）。

## 6 schemas / fixtures 同步清单

### 6.1 逐文件判定

| 路径 | 判定 | 理由 |
|---|---|---|
| `schemas/**`（现存 38 个 .schema.json） | **零改动** | launch-intent/identity 是 store-local 记录（不进 wire、不参与 R/C recordHash，`CN:251`），从来无 schema 文件（目录清单无 launch/terminal/ownership schema，与 `ownership.json`/`prebuild-set.jsonl`/terminal-intent 先例一致）；wire schema（`agent-runner-request` 等）字段集不变 |
| `testdata/contracts/valid/` | **零改动** | grep `launch-receipt`/`process-identity`/`ownership`/`prebuild-set` 在 `testdata/**` 零命中——夹具只覆盖 wire 记录 |
| `testdata/contracts/invalid/` | **零改动** | 同上 |
| `testdata/contracts/vectors/` | **零改动** | 本片无新增 wire 记录、无新 canonical 向量 |
| `internal/adapters/agent_runner_launch_receipt_test.go` 等 3 个 Go 测试文件 | **修改/新增** | 契约测试矩阵全落 Go 单测（§6.2） |

### 6.2 契约测试矩阵（正例 / 反例 / 变异各 ≥1）

| 类型 | 落点文件 | 断言要点 |
|---|---|---|
| 正例 | `agent_runner_launch_receipt_test.go` | 携带三字段的 intent/identity 经 `New*/Validate*/Decode*` 往返通过；`argvDigest == evidence.Digest("proofrail:agent-runner-launch-argv:1\n", canonical{executable,args})` 独立重算等值 |
| 正例 | `agent_runner_pinned_cli_test.go` | 回落路径（`launch.Args` 空 → `config.RunArgs`）下 `result.SpawnArgvDigest` 覆盖 `config.RunArgs`；不回落路径覆盖 `launch.Args` |
| 正例 | `agent_runner_replay_dispatcher_test.go` | 派发成功后 intent 含 `requestArgv*`（覆盖 `Process.Command/Args`）、identity 含 `spawnArgv*`（覆盖 launcher 回报）；evidence 三元组 `[requestHash, receiptHash, identityHash]` 不变 |
| 反例 | `agent_runner_launch_receipt_test.go` | `argvDigest` 存在但非 `sha256:<64hex>` → `ErrInvalidAgentRunnerLaunchReceipt/Identity`；`tokenCount<0` / `bytes<0` / `tokenCount>0 && bytes<tokenCount` → invalid；三字段「存在即齐整」违例 → invalid |
| 变异 | `agent_runner_launch_receipt_test.go` | 改动 `args` 任一 token → digest 变；篡改 recordHash → recordHash mismatch；篡改 tokenCount（digest 不变）→ 记录本体仍可验（旁证不参与 digest 属诚实限制，§9 R3） |
| 明文判据 | `agent_runner_launch_receipt_test.go` | 序列化 intent/identity 字节，断言哨兵 token（如 `SECRET-SENTINEL-ARGV-TOKEN`）不以子串出现；错误文本不含 token |
| 兼容 | `agent_runner_launch_receipt_test.go`（既有用例） | 无新字段的旧形记录仍通过 Validate 与往返（既有测试保持通过即证） |

## 7 契约文本修订草案（可直接落稿）

### 7.1 CN:230 改写句

原文（`docs/CONTRACTS.md:230` 句内义务片段）：

> ……ProofRail 记录启动 argv 的脱敏形式、cwd、环境白名单摘要、agent/config/version 摘要、session ID、进程身份、事件/日志、时间/调用/费用、停止证据以及前后 manifest/diff。

改为（只在义务句内插入口径括注，句内其余部分逐字不变）：

> ……ProofRail 记录启动 argv 的脱敏形式（整条 argv 的 RFC 8785 canonical JSON 摘要，域 `proofrail:agent-runner-launch-argv:1\n`，附 token 数与总字节数；argv 明文不得进入任何 ProofRail 写入的记录、日志或错误文本）、cwd、环境白名单摘要、agent/config/version 摘要、session ID、进程身份、事件/日志、时间/调用/费用、停止证据以及前后 manifest/diff。

### 7.2 CN:251 改写句（两处）

- intent 处原文：

> ……（launch-intent，含 `launchId`、`requestId` 与 `requestHash`、run/task/step/attempt、`adapterId`、重确认时刻与授权/预算绑定摘要；碰撞后有界重读收敛……

改为：

> ……（launch-intent，含 `launchId`、`requestId` 与 `requestHash`、run/task/step/attempt、`adapterId`、重确认时刻与授权/预算绑定摘要，以及请求 argv 摘要 `requestArgvDigest`/`requestArgvTokenCount`/`requestArgvBytes`（摘要口径见本节 CLI Agent 段）；碰撞后有界重读收敛……

- identity 处原文：

> ……spawn 成功后必须以同样规则发布 `launches/identity.<launchId>.jsonl`（process-identity，绑定 intent 摘要与不透明进程身份）。……

改为：

> ……spawn 成功后必须以同样规则发布 `launches/identity.<launchId>.jsonl`（process-identity，绑定 intent 摘要、不透明进程身份与实际 spawn argv 摘要 `spawnArgvDigest`/`spawnArgvTokenCount`/`spawnArgvBytes`）。……

### 7.3 EN:224 改写句

原文（`docs/CONTRACTS_EN.md:224` 句内义务片段）：

> ……ProofRail records redacted launch argv, cwd, environment-allowlist digest, agent/config/version digests, session ID, process identity, events/logs, time/call/cost usage, stop evidence and before/after manifests/diff.

改为：

> ……ProofRail records the redacted launch argv (the RFC 8785 canonical JSON digest of the whole argv under the `proofrail:agent-runner-launch-argv:1\n` domain, plus the token count and the total byte length; plaintext argv tokens must never enter any ProofRail-written record, log or error text), cwd, environment-allowlist digest, agent/config/version digests, session ID, process identity, events/logs, time/call/cost usage, stop evidence and before/after manifests/diff.

### 7.4 EN:245 改写句（两处）

- intent 处原文：

> ……(launch-intent, carrying `launchId`, `requestId` and `requestHash`, run/task/step/attempt, `adapterId`, the reconfirmation timestamp, and the authorization/budget binding digests)……

改为：

> ……(launch-intent, carrying `launchId`, `requestId` and `requestHash`, run/task/step/attempt, `adapterId`, the reconfirmation timestamp, the authorization/budget binding digests, and the requested-argv digest `requestArgvDigest`/`requestArgvTokenCount`/`requestArgvBytes` per the CLI Agent paragraph of this section)……

- identity 处原文：

> ……(process-identity, binding the intent digest and an opaque process identity)……

改为：

> ……(process-identity, binding the intent digest, an opaque process identity and the actual-spawn argv digest `spawnArgvDigest`/`spawnArgvTokenCount`/`spawnArgvBytes`)……

### 7.5 双语等价性与风格核对

- 6 个字段标识符双语逐字一致；括注结构镜像；域字符串一致；「记录、日志或错误文本」↔"record, log or error text"。
- 不新增未定义术语：RFC 8785 / canonical JSON 已在 `CN:212` 使用；域内联定义；token 数/总字节数为自明计量。
- 不改与义务无关语义：durability、槽位、replay 处置、结算句逐字不动（替换仅限括注与字段清单两处）。

## 8 实现要点（文件级改动清单）

| # | 文件 | 改动 | fail-closed / 零值兼容路径 |
|---|---|---|---|
| 1 | `internal/adapters/agent_runner_launch_receipt.go` | 新域常量 + 共享构造器 `newAgentRunnerLaunchArgvSummary(executable string, args []string) (digest string, tokens int, bytes int, err error)`；两个 struct 各 +3 `omitempty` 字段；validate 增加「存在即齐整」规则（三字段任一存在 ⇒ 三者均须存在且 digest 为合法 hash、tokens/bytes 为非负且 bytes≥tokens（tokens>0 时）） | 字段缺失 = 零值兼容（旧记录重放）；存在但格式非法 → `ErrInvalidAgentRunnerLaunchReceipt/Identity` |
| 2 | `internal/chain/agent_runner_launcher.go` | `AgentRunnerLaunchResult` +3 字段 `SpawnArgvDigest/SpawnArgvTokenCount/SpawnArgvBytes`（零值 = 旧 launcher 未填） | 纯附加；端口契约句（error ⇒ 未 spawn / result ⇒ 已 spawn）不变 |
| 3 | `internal/adapters/agent_runner_pinned_cli.go` | `:227` 派生 `args` 后立即经共享构造器计算摘要，成功返回路径填入 result | 单点同源（同一 slice 喂对账/spawn/回传）；spawn 失败无 result；FrozenSpawn 失配在摘要计算前已拒（`:180` 调用点早于一切可观测副作用） |
| 4 | `internal/adapters/agent_runner_replay_dispatcher.go` | intent 构造前（`:210-222` 区间）用 `dispatcher.Process` 计算请求 argv 摘要并填入 receipt；identity 构造（`:246-252`）复制 result 摘要 | result 摘要缺失 → identity 字段留空（接受；不触发 reclaim、不新增 identity-unproven 分支）；evidence 三元组（`:261`）不变 |
| 5 | 测试 3 文件（§6.2 矩阵） | 全量落 §6.2 | 未冻结 spawn 的既有测试保持通过（omitempty + 旧形记录可验） |
| 6 | `docs/CONTRACTS{,_EN}.md` | §7 四处改写 | ②a 协议部分单独成环（`docs/DELIVERY_DIRECTIVE.md:541` ②a/②b 两段产物）；②b 代码在其后 |
| 7 | 台账/报告 | P111 行回写、`docs/validation/s2-argv-evidence{,_EN}.md` | §11.2 义务；⑧c 收尾 |

- **已发布但摘要缺失的处置**：重放兼容（§6.1）；新写入路径恒填充（生产装配恒有 `RunArgs`，`runtime_agent.go:1639-1643`）；不设回填路径（§5.3）。
- **验证门禁**：`go build/vet/test ./...` + 聚焦测试（§6.2）+ `SELFTEST: PASS 820/820` + 三作用域 `--all --skip-base` 全绿 + 双语六形状全等/numstat 对称 + G4b 新字预检。

## 9 风险判定

| # | 项 | 判定 | 说明 |
|---|---|---|---|
| R1 | 契约修订范围 | 无冲突 | 本片即「协议先行 + 实现一体」授权片（台账 P111 目标①）；§1.4 顺序与 ②a 职权（`DELIVERY_DIRECTIVE.md:483`）吻合 |
| R2 | 旧二进制严格解码新记录 | Low（已知边界） | `DecodeStrictJSON` 的 `DisallowUnknownFields`（`internal/evidence/event.go:247-259`）；跨版本二进制共读同一 live run root 本就不受支持；报告如实登记 |
| R3 | 旁证数不可从 digest 复算 | Low（诚实限制） | `tokenCount/bytes` 与 digest 由同一点派生，防漂移靠单点同源 + 测试；验证器不假装可交叉校验；本设计明示 |
| R4 | 明文判据范围 | Low | 已限定为 ProofRail 写入面（§3.4）；子进程 stdout/stderr 不在范围（P109 已登记，host-auth 接受） |
| R5 | 双语等价 | 流程控制 | ⑧a numstat 对称 + 六形状全等（既有门禁）；§7 句式镜像 |
| R6 | `:230` 与 `:251` 文本冲突 | 无 | `:230` 是义务句、`:251` 是实现清单句，属「义务未入清单」的缺口而非矛盾，本片缝合；`CN:263`（A6 六事实口径）与本片无交集（不改 A6 工件/三态语义） |

- 结论：**无 Medium+ 设计风险** ⇒ 无 `DESIGN: RISK` 条目。

## 10 停点 1 五项候选（a–e；决定权在用户）

### a 字段口径
- A（推荐）：α 命名 + 六字段（§3 方案 A）。
- B：每记录仅一个 `argvDigest`。
- C：逐 token 摘要数组。
- 风险：A 契约句略长 + 旁证不可交叉校验（R3）；B 缺旁证、④ 验收判据机械验证力弱；C 体积/边界泄漏/偏离先例（不推荐）。

### b 域版本决策
- A（推荐）：新域 `proofrail:agent-runner-launch-argv:1`；receipt/identity 域保持 `:1`、`SchemaVersion` 不动（§4.2）。
- B：receipt/identity 域升 `:2`。
- C：复用探针域。
- 风险：B 使既有 launch 记录全部重放失败、违反 `CN:251` 单调协议（不可取）；C 跨义务复用摘要域、语义污染（不可取）。

### c schemas-fixtures 同步清单与契约测试矩阵
- A（推荐）：`schemas/**` 与 `testdata/contracts/**` 零改动，矩阵全落 Go 单测（§6）。
- B：为两记录新建 schema + fixtures。
- C：只建 fixtures 不建 schema。
- 风险：B 扩范围、误读 store-local 边界（需另触 wire 边界句）；C 半套不完整、无 schema 对照（均不推荐）。

### d 规模与 ⑦ 档位确认
- A（推荐）：M（高风险·触协议语义）维持台账定级；⑦ = Sol Max 主读 + Neon Extra High 交叉（高风险 1+3，Sol Max 取档 = 起跑消息同轮授权）；全档不得加轮。
- B：降档执行。
- C：扩范围（顺带补 cwd/env 摘要）。
- 风险：B 违反「高风险片全档 Max、不得中途改档」；C 超片界（台账边界「只做 `:230` 义务」），需另立片。

### e 模型与轮次
- A（推荐）：按台账额度口径推进（①/⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` UI Max 1+1；②③ Flash；⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3；⑦ = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 主读 + `Gemini 4 Neon (copilot)` Extra High 交叉；⑧ Flash；GLM 可选不设下限；主控 Flash High）。
- B：⑦ 增轮。
- C：⑦ 换非白名单模型承担。
- 风险：B 违反台账「全档不得加轮」；C 违反高风险片 ⑦ 深度档裁定（均不可取）。

## 附录 A：行号锚点总表（供机械核验）

| 锚点 | 内容 |
|---|---|
| `docs/CONTRACTS.md:212` | request 绑定闭集句（wire 层，本片不动） |
| `docs/CONTRACTS.md:214` | 探针 argv 摘要义务句（已实现侧） |
| `docs/CONTRACTS.md:230` | run 侧记录义务句（本片目标） |
| `docs/CONTRACTS.md:233` | policy-write-guard 域 `:2` 升版先例（⑤ 核对更正：原标 232 差 1 行） |
| `docs/CONTRACTS.md:251` | launch 二文件 store-local 协议（描述性闭集） |
| `docs/CONTRACTS.md:263` | A6 离线运行六事实口径（本片不触碰） |
| `docs/CONTRACTS_EN.md:224` | EN 版 run 侧义务句 |
| `docs/CONTRACTS_EN.md:245` | EN 版 launch 二文件协议 |
| `docs/CONTRACTS_EN.md:251` | EN 版 terminal 二文件协议（**不是** launch，勿混） |
| `docs/DELIVERY_DIRECTIVE.md:178` | §1.4 协议先行（硬规则） |
| `docs/DELIVERY_DIRECTIVE.md:250` | §1.7 执行自由度与升级边界 |
| `docs/DELIVERY_DIRECTIVE.md:483` | 实现者职权（CONTRACTS/schema/fixtures 归实现者 ②a） |
| `docs/DELIVERY_DIRECTIVE.md:541` | ②a 契约 / ②b 代码两段产物 |
| `docs/DELIVERY_DIRECTIVE.md:614` | §5.3 闭环纪律 |
| `docs/validation/s2-enforcement-assembly.md:63` | §5 契约覆盖核查 |
| `docs/validation/s2-enforcement-assembly.md:70` | 「记录 argv 摘要是真义务」 |
| `docs/validation/s2-enforcement-assembly.md:73` | 「argv 摘要入 launch-intent 或 identity 触 :251」 |
| `docs/validation/s2-enforcement-assembly.md:76` | 遗留项登记（承接触发） |
| `docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/01-arch/01-arch-design.md:63` | argv 摘要绑定义务（探针已实现/run 未实现） |
| `docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/01-arch/01-arch-design.md:102-107` | §3.3 真会触契约的四点 |
| `docs/t027/REMAINING_SLICES.md:2918-2936` | P111 台账行（规模/额度/边界） |
| `internal/adapters/agent_runner_launch_receipt.go:13-14` | 两域常量（`:1`） |
| `internal/adapters/agent_runner_launch_receipt.go:27-44` | `AgentRunnerLaunchReceipt` 字段闭集 |
| `internal/adapters/agent_runner_launch_receipt.go:54-62` | `AgentRunnerLaunchIdentity` 字段闭集 |
| `internal/adapters/agent_runner_replay_dispatcher.go:41-47` | `AgentRunnerProcessConfig`（③ 核对更正：原标 60-66 错标，HEAD 即为 41-47） |
| `internal/adapters/agent_runner_replay_dispatcher.go:85-106` | `reclaimUnprovenLaunch` |
| `internal/adapters/agent_runner_replay_dispatcher.go:166` | `launchRequest` 构造（Args = Process.Args） |
| `internal/adapters/agent_runner_replay_dispatcher.go:231` | `RecordLaunchReceipt` |
| `internal/adapters/agent_runner_replay_dispatcher.go:238` | `StartAgentRunnerProcess` |
| `internal/adapters/agent_runner_replay_dispatcher.go:246` | `NewAgentRunnerLaunchIdentityRecord` |
| `internal/adapters/agent_runner_replay_dispatcher.go:261` | evidence `[requestHash, receiptHash, identityHash]` |
| `internal/adapters/agent_runner_pinned_cli.go:180` | 对账调用点（早于预检/槽位/日志） |
| `internal/adapters/agent_runner_pinned_cli.go:227-229` | 有效 argv 派生（空回落 `config.RunArgs`） |
| `internal/adapters/agent_runner_pinned_cli.go:969` | `reconcileFrozenSpawn` 起点 |
| `internal/adapters/agent_runner_pinned_cli.go:977-981` | 对账侧同口径回落 |
| `internal/chain/agent_runner_launcher.go:12-19` | launcher 端口契约 |
| `internal/chain/agent_runner_launcher.go:22-41` | `AgentRunnerLaunchRequest/Result` 字段 |
| `internal/adapters/ai_probe_copilot.go:455-468` | 失败分类闭集 |
| `internal/adapters/ai_probe_copilot.go:463` | `copilotCLIProbeEvidence` 起点 |
| `internal/adapters/ai_probe_copilot.go:493-501` | canonical 结构（args + environmentNames） |
| `internal/adapters/ai_probe_copilot.go:510` | 域 `proofrail:copilot-cli-availability-probe:1\n` |
| `internal/console/runtime_agent.go:56-68` | `AgentRunnerCLIOptions` |
| `internal/console/runtime_agent.go:335-352` | launcher 配置 + FrozenSpawn（与 Process 同源） |
| `internal/console/runtime_agent.go:1639-1643` | `process := adapters.AgentRunnerProcessConfig{...}`（= AgentCLI.RunArgs） |
| `internal/evidence/event.go:14` | `SchemaVersion = "1.0.0"` |
| `internal/evidence/event.go:247-259` | `DecodeStrictJSON`（`DisallowUnknownFields`） |
| `internal/adapters/filequeue.go:824-830` | `digestMessage`（域前缀 + canonical） |
| `internal/adapters/agent_runner_replay_store_launches.go:25-29` | `RecordLaunchReceipt`（先验证后 no-replace） |

## 附录 B：方案 A 记录形态示例（脱敏后，无明文）

launch-intent（`launches/intent.<requestId>.jsonl`，新增字段示意）：

```json
{
  "schemaVersion": "1.0.0",
  "receipt": {
    "kind": "agent-runner-launch-receipt",
    "launchId": "<id>",
    "requestId": "<id>",
    "requestHash": "sha256:<64hex>",
    "runId": "<id>",
    "taskId": "<id>",
    "stepId": "<id>",
    "attempt": 1,
    "adapterId": "<id>",
    "reconfirmedAt": "2026-12-04T00:00:00Z",
    "authorizationHash": "sha256:<64hex>",
    "budgetHash": "sha256:<64hex>",
    "requestArgvDigest": "sha256:<64hex>",
    "requestArgvTokenCount": 4,
    "requestArgvBytes": 87
  },
  "recordHash": "sha256:<64hex>"
}
```

process-identity（`launches/identity.<launchId>.jsonl`，新增字段示意）：

```json
{
  "schemaVersion": "1.0.0",
  "identity": {
    "kind": "agent-runner-process-identity",
    "launchId": "<id>",
    "requestId": "<id>",
    "intentRecordHash": "sha256:<64hex>",
    "processId": "<opaque>",
    "startedAt": "2026-12-04T00:00:01Z",
    "spawnArgvDigest": "sha256:<64hex>",
    "spawnArgvTokenCount": 4,
    "spawnArgvBytes": 87
  },
  "recordHash": "sha256:<64hex>"
}
```

其中 `requestArgvDigest` / `spawnArgvDigest` = `evidence.Digest("proofrail:agent-runner-launch-argv:1\n", RFC8785Canonical({"executable":"<exe>","args":["…","…","…","…"]}))`；`<64hex>` 与 `<id>` 为占位符，记录中不出现任何 argv 明文。

## 附录 C：③ 核对偏差登记（主控确认，2026-12-04）

| 编号 | 偏差 | 判定 | 处置 |
|---|---|---|---|
| FAIL-1 | 附录 A 的 `agent_runner_replay_dispatcher.go:60-66` 错标为 `AgentRunnerProcessConfig`（实际 `:41-47`） | 方案书锚点错标，非实现缺陷 | 已在本文件更正锚点；报告如实登记 |
| FAIL-2 | 附录 A 的 `docs/CONTRACTS.md:232` 差 1 行（实际 `:233`） | ⑤ 复核发现，非实现缺陷 | 已更正 |
| DEVIATION-1 | 设计 §8 #1 的「`tokens>0` 时 `bytes ≥ tokens`」未实施 | Low，设计条不可执行（token 可为空串） | 采纳实现口径：`tokenCount==0 ⇒ bytes==0` |
| DEVIATION-2（已终结） | 设计「三字段任一存在 ⇒ 三者均须存在」与 `omitempty` 在空 argv 场景互斥 | ⑥ 第 1 轮 Medium 指出 | **已终结**：六字段改为指针（presence），全缺=旧形、部分缺失必拒、全在齐整；空 argv 显式写 `0/0` |
| DEVIATION-3 | 原 §5.2 认为 intent 可记录「空 argv 摘要」 | ⑥ 第 1 轮 High 指出 | **已终结**：契约加「仅当请求显式携带 argv 时记录」；dispatcher 仅在 `len(Process.Args)>0` 时填充 |
| OBS-1 | δ 单点同源的表述以行号锚定不精确（`args := launch.Args` 在 spawn 与对账两处各一次） | Low，单点性在「摘要与 spawn 共用同一 slice」层面成立 | 报告如实登记 |
| OBS-2 | ⑧b 前：附录 C 与台账 P111 状态行（「停点 1 待裁定」）属过程态 | Info | ⑧b 统一收口 |

> 说明：`omitempty` 是旧记录重放兼容的必要条件（对旧记录重新序列化若补出 `0` 计数会改变 canonical body、导致 recordHash 失配）；因此以**指针 presence** 区分「缺失」与「零值」。
