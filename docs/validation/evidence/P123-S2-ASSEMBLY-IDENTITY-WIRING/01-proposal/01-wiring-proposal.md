# P123 · ① 架构接线方案书：`S2-ASSEMBLY-IDENTITY-WIRING`（装配身份接线）

- 切片：`S2-ASSEMBLY-IDENTITY-WIRING`（P123）· 分级 `[SLICE]` · 规模 M–L · 类型 = 实现（装配接线）
- 角色：① 架构（本件）· 日期 2026-12-15 · 仓库 `D:\LZProjects\prfrail`
- 输入：P122 立项建议（`docs/validation/s2-pre-reassessment.md` §6）、P121 判定式与 P1 半面缺口、P115 落地机制、用户起跑消息（四步范围 + 硬边界 + 五项停点候选）
- 性质：**只读设计件**——不编辑文件、不跑 go test/gofmt、不 commit/push；本件为唯一产出，② 可逐字落盘为 `01-arch-design.md`

---

## 1 结论摘要

**推荐设计 = 方案 A（身份经 `chain.AgentRunnerLaunchRequest` 全链透传，启动器在 `agent_runner_pinned_cli.go:294` 从 launch 读取并原样写入 `guard.ProcessSpec.Identity`）**，并采用**完整 `guard.ProcessIdentitySpec`**（而非仅 `IdentityKind`）作为接线字段类型。具体为四处加法字段：`AgentRunnerCLIOptions.Identity`（console 装配选项源）→ `AgentRunnerProcessConfig.Identity`（adapters 派发配置）→ `chain.AgentRunnerLaunchRequest.Identity`（跨包 launch 契约）→ `ProcessSpec.Identity`（`:294` 启动面）。`internal/chain` 因此进入波及面并新增 `internal/guard` 导入——方向与 `docs/ARCHITECTURE.md:21` 的 `C(chain) --> W(guard)` 一致、无环（guard 不导入 chain），但确属 P122 两包范围之外的扩展，须显式披露（见 §3.2 / 停点候选 a，判定权归用户）。

**边界**：零契约/schema/准则（v1.96 不动）/门表改动；零 S-G 断言改写；零 guard 派生/观测/拒绝语义改动；**不宣称解锁 S-G1 / S-G8**（S-G8 维持 blocked，P1 半面以装配单测 + 双平台回归 + B1 受限实跑确立，P2/P3 留待下一次复验片）；不加 CLI 旗标（`prfrail run` 生产默认恒为 current）；预检 `checkPinnedVersion` 与 Step 6b 观测保持 current；探针 0、无 Ubuntu VM、无网络代理、Windows 本机；A1 提升腿由用户执行（P115 先例）；不 commit/push，停于 ⑩。**五项停点 1 候选逐项给推荐 + 风险标注，全部由用户裁定，本件不自判。**

---

## 2 现状缺口与代码事实表

以下锚点均为本片实读核验（行号为定位提示，以磁盘原文为准）。**对 P122 措辞的三处校准见 2.2。**

### 2.1 事实表

| # | 锚点 | 现状（实读） | 本片角色 |
|---|---|---|---|
| F1 | `internal/adapters/agent_runner_replay_dispatcher.go:41` | `AgentRunnerProcessConfig` 仅 `Command/Args/Env/Grace`，无身份字段 | **新增 `Identity guard.ProcessIdentitySpec` 字段（加字段位置①）** |
| F2 | `internal/adapters/agent_runner_replay_dispatcher.go:191` | **真实在线派发路径**：`launchRequest := chain.AgentRunnerLaunchRequest{...}` 无 `Identity` | **补 `Identity: dispatcher.Process.Identity`（深拷贝，加字段位置②）** |
| F3 | `internal/console/runtime_agent.go:56` | `AgentRunnerCLIOptions` 无身份字段 | **新增 `Identity guard.ProcessIdentitySpec`（装配选项源，加字段位置③）** |
| F4 | `internal/console/runtime_agent.go:73` | `AgentRunnerAssemblyOptions` 无身份字段 | 不改（身份属「CLI 如何被执行」，归 `AgentCLI` 子结构，见 §3.2 论证） |
| F5 | `internal/console/runtime_agent.go:335` | Step 5 构造 `adapters.AgentRunnerPinnedCLIConfig{...}`（含 `FrozenSpawn`） | **不改**：方案 A 下启动器从 launch 读身份，PinnedCLIConfig 不加身份字段（见 2.2 校准③） |
| F6 | `internal/console/runtime_agent.go:376` | Step 6b 策略冻结 `agentRunnerFreezeRunPolicy` 先于 Step 8 引擎 | 不改（观测仍 current，见 §3.7） |
| F7 | `internal/console/runtime_agent.go:465` | Step 8 引擎 | 不改 |
| F8 | `internal/console/runtime_agent.go:583` | `agentRunnerRunRequest(task.record, task.process, ...)` 调用点（A′ 等待载具） | 不改（`task.process` 已含新字段） |
| F9 | `internal/console/runtime_agent.go:1502 / :1505` | `agentRunnerRunRequest` 构造 `chain.AgentRunnerLaunchRequest`（A′ 等待请求） | **补 `Identity: process.Identity`（深拷贝，加字段位置④）** |
| F10 | `internal/console/runtime_agent.go:1638-1641` | `agentRunnerBindTasks` 构造 `process := adapters.AgentRunnerProcessConfig{Command, Args, Env, Grace}` | **补 `Identity: options.AgentCLI.Identity`（深拷贝，加字段位置⑤）** |
| F11 | `internal/console/runtime_agent.go:21` | console **已导入 guard**（生产仅用 `InspectProcess`：`:1385/:2289/:2302/:2312`） | 无新导入成本（console 侧） |
| F12 | `internal/adapters/agent_runner_pinned_cli.go:102` | `AgentRunnerPinnedCLIConfig`（Executable/Version/VersionArgs/RunArgs/EnvAllow/CheckTimeout/Grace/FrozenSpawn） | 不改 |
| F13 | `internal/adapters/agent_runner_pinned_cli.go:80` | `AgentRunnerFrozenSpawn`（Executable/Args/EnvKeys/Grace） | 不改（见 §3.6） |
| F14 | `internal/adapters/agent_runner_pinned_cli.go:294` | `guard.StartManaged(ctx, guard.ProcessSpec{...})` **无 `Identity`** | **补 `Identity: launch.Identity`（深拷贝，加字段位置⑥）** |
| F15 | `internal/adapters/agent_runner_pinned_cli.go:998` | `checkPinnedVersion` → `guard.RunManaged` 的 `ProcessSpec{Command, Args, Stdout}` 无 Identity | 不改（预检保持 current，见 §3.5） |
| F16 | `internal/chain/agent_runner_launcher.go:26` | `AgentRunnerLaunchRequest` 无 `Identity`；chain 包仅导 stdlib + `internal/evidence`，**不导 guard** | **新增 `Identity guard.ProcessIdentitySpec` + 新增 guard 导入（加字段位置②④的来源）** |
| F17 | `internal/guard/process.go:47-59 / :62-87 / :96-136` | `IdentityKind` 闭集（current/dedicated/restricted/appcontainer）、`ProcessIdentitySpec{Kind, Account, DenyOnlySIDs, RestrictedSIDs}`、`ProcessSpec.Identity`；零值 = current | 复用，不改 |
| F18 | `internal/guard/process.go:89-94` | `managedCurrentIdentityOptionsRefused`：current 带 options 即拒（三平台同规则） | 复用，不改 |
| F19 | `internal/guard/process_linux.go:63-69` / `process_unsupported.go:25-30` | 非 current 一律 `ErrSpawnOwnership`，绝不回落 | 复用，不改 |
| F20 | `internal/adapters/agent_runner_pinned_cli.go:39-54 / :314` | `redactedLaunchFailure` 保 `Unwrap` | 复用（拒绝面经此脱敏） |
| F21 | `internal/console/agent_runner_policy.go:768`（调用点 `:456/:459/:530`） | `observeDomain` 生产走 current 身份 wrapper `VerifyManagedAgentCannotWritePolicyDomainHandles`（`agent_runner_policy_write_guard.go:132`，`spec.Kind=current, token=0`） | 不改（见 §3.7） |
| F22 | `internal/adapters/agent_runner_policy_write_guard_windows.go:95/:106` | 身份感知观测导出入口 `...ForIdentity` 存在，但主体令牌在生产面无来源 | 不改（P2 仍 blocked 的根因之一，如实登记） |
| F23 | `internal/console/cli.go:721` | 生产 `prfrail run` 直接构造 `AgentRunnerCLIOptions{...}`，无身份旗标 | 不改（零值 = current，见 §3.2 边界标注） |
| F24 | `docs/ARCHITECTURE.md:13-21` | mermaid：`C[chain] --> W[guard]`（chain→guard 为文档化依赖方向） | 方案 A 导入符合既有方向 |
| F25 | `docs/validation/s2-managed-identity.md:10`、`docs/validation/s2-sg8-revalidation.md:11` | P115/P121 已登记「生产装配仍以 current 调用」= P1 半面缺口 | 本片闭合点 |

### 2.2 对 P122 措辞的三处校准（如实披露）

1. **注入面不止 `:1502/:1505`**。P122 四步范围第 1 步只点名 `runtime_agent.go:1502/:1505`，但那只是 **A′ 等待请求**（`WaitAgentRunnerDispatched` 只据 `Launch.RequestID` 重派生 launchID 寻址在途 launch、**不重 spawn**，见 `agent_runner_postflight.go:669-701`）。**真实在线派发的 launch 构造点是 `agent_runner_replay_dispatcher.go:191`**，必须同接；漏接 `:191` 则装配「看起来接了、实际派发仍 current」，恰是 P1 半面假阳性。本片两处都接。
2. **复用完整 `ProcessIdentitySpec`，而非仅 `IdentityKind`**。dedicated 需要 `Account`、restricted 可带 `DenyOnlySIDs/RestrictedSIDs`；只透传 Kind 会在将来需要加字段时二次扩面，且把 P115 已闭集校验的 options 面丢在装配侧之外。零值 = current 语义由 `ProcessIdentitySpec` 自身保证。
3. **`AgentRunnerPinnedCLIConfig`（`:335`）在方案 A 下不需要身份字段**。启动器从 launch 请求读身份，launcher config 保持纯粹「pin 与冻结模板」语义；因此「launcher-config 构造点」不是变更点（P122 未点名它，但用户起跑消息把「两个 launch-request 构造点 + 两个 process-config/launcher-config 构造点」并列要求——事实为：launcher-config 构造点零改动，这是校准而非缺口）。

---

## 3 注入面设计

### 3.1 三方案比较

| 维度 | A：身份进 `chain.AgentRunnerLaunchRequest`（推荐） | B：身份冻结进 `AgentRunnerPinnedCLIConfig`/`FrozenSpawn` | C：A + FrozenSpawn 冻结 + 逐 launch 对账 |
|---|---|---|---|
| 单一事实源 | 装配选项 → ProcessConfig → LaunchRequest → ProcessSpec，一条链 | launcher config 一份 + ProcessConfig 一份（后者无消费方） | 双份 + 对账规则 |
| `AgentRunnerProcessConfig.Identity` 是否有真实消费者 | **有**（`:191` 派发 + `:1505` A′） | **无**——`:1639` 写入后无任何读取点 = 死字段风险（P122 第 2 步名存实亡） | 有 |
| 冻结纪律 | 不冻结：身份无「装配决策→spawn 之间」的活解析漂移面（不像 Env/argv 来自环境或请求） | 冻结（与 executable/argv/envKeys/grace 同列） | 冻结 + 每 launch 深比较 |
| 分层/导入 | chain 新增 guard 导入（无环、方向已文档化）；console/adapters 已导 guard | **零 chain 改动**（两包范围守恒） | chain 改动 + 对账新逻辑 |
| 波及面 | 3 包（console/adapters/chain），chain 单字段加法 | 2 包（P122 字面范围），但第 2 步目标落空 | 3 包 + 比较语义 |
| 可测性 | 每跳可纯断言（recording stub / 纯字段对等） | 仅 launcher config 面可测；ProcessConfig 字段测不了传播 | 可测，但测试量最大 |
| 新增语义风险 | 仅字段透传，零新机制 | 零新机制，但**死字段**构成「接了但没用」的 P1 假阳性风险 | 需定义 `ProcessIdentitySpec` 相等语义 + 拒绝措辞（新逻辑） |

### 3.2 推荐设计（方案 A）——精确字段与变更点

**类型**：全部用 `guard.ProcessIdentitySpec`（F17 的既有闭集类型），不新造类型、不加别名。

**四个加法字段（均追加在结构体尾部、keyed literal 已全仓核验 → 编译零破坏）**：

1. `internal/console/runtime_agent.go:56` `AgentRunnerCLIOptions` 尾部：
   `Identity guard.ProcessIdentitySpec  // 零值 = current；装配侧选择受管身份的唯一来源`
   - **落在 `AgentRunnerCLIOptions` 而非 `AgentRunnerAssemblyOptions` 的论证**：身份是「受管 CLI 以什么身份执行」的属性，与 `Executable/Version/RunArgs/Env/EnvAllow` 同层；两个派生点（`:335` launcher 冻结模板、`:1639` process config）都从 `options.AgentCLI` 取数，字段放这里单源可达、不必在 `AgentRunnerAssemblyOptions` 的编排字段堆里另开一口；`AgentRunnerCLIOptions` 也被 P109 装配测试与 e2e fixture 直接构造，测试注入成本最低。
2. `internal/adapters/agent_runner_replay_dispatcher.go:41` `AgentRunnerProcessConfig` 尾部：
   `Identity guard.ProcessIdentitySpec  // 零值 = current；仅当装配显式供给时非零`
3. `internal/chain/agent_runner_launcher.go:26` `AgentRunnerLaunchRequest` 尾部（并入「Process parameters (additive, A6)」注释组）：
   `Identity guard.ProcessIdentitySpec  // 零值 = current；加法字段，不改变 replay/receipt 语义`
4. `internal/adapters/agent_runner_pinned_cli.go:294` `guard.ProcessSpec` 字面量内：
   `Identity: launch.Identity,`（含 SID 切片深拷贝，见 §3.3）

**五个传播点（深拷贝规则见 §3.3）**：

| 传播点 | 改动 |
|---|---|
| `runtime_agent.go:1639`（bind tasks → ProcessConfig） | `Identity: copyAgentRunnerProcessIdentity(options.AgentCLI.Identity)` |
| `agent_runner_replay_dispatcher.go:191`（ProcessConfig → 派发 launch） | `Identity: copyAgentRunnerProcessIdentity(dispatcher.Process.Identity)` |
| `runtime_agent.go:1505`（ProcessConfig → A′ 等待 launch） | `Identity: copyAgentRunnerProcessIdentity(process.Identity)` |
| `agent_runner_pinned_cli.go:294`（launch → ProcessSpec） | `Identity: launch.Identity`（guard 同步消费，切片不再外流，可浅引 + 就地防御性深拷） |
| `agent_runner_pinned_cli.go:998`（预检） | **不改**（保持 current，§3.5） |

**是否加 CLI 旗标**：**推荐不加**（`internal/console/cli.go` 零改动）。`prfrail run` 生产装配继续不设 `Identity` ⇒ 零值 ⇒ current，与 P122 范围字面一致（未点名 cli.go）。**后果与边界标注（不隐藏）**：本片之后生产 CLI 仍无任何选择非 current 身份的入口，「装配真实使用」由装配级测试（含 B1 受限实跑）确立，而 **P2 复验所需的「以受管身份实跑真实 dispatch」仍缺生产选择面**——这是下一复验片必须处理的输入（候选旗标/策略源），属本片范围边界风险 R-2（§6.2），不属本片 Medium+ 阻断。

**chain 导入 guard 的披露**：P122 §6 谓「若涉及 launch-intent 链路身份记录则偏 L」；本片只加**一个加法字段**（不写 launch-intent 持久记录、不动 identity record/receipt），故按 M–L 档、偏 M+ 申报，不按 L 处理；chain 新增 `import "github.com/larsonzh/prfrail/internal/guard"`。无环证明：guard 只导 `internal/evidence`（`process.go:13`、`lease.go:13`、`executable_binding.go:29`），不导 chain/adapters/console；chain 已导 evidence ⇒ 新增依赖合法。方向符合 `ARCHITECTURE.md:21`。

### 3.3 零值 = current 的字节级向后兼容 + 复制语义

- **零值守恒**：四字段全零时，`guard.start` 的 `switch spec.Identity.Kind { case "", IdentityCurrent: }`（`process_windows.go:293`、`process_linux.go:64`）走与今日逐字节相同的 `CreateProcessW`/exec 路径；`managedCurrentIdentityOptionsRefused` 对全零 spec 不拒绝。**不存在任何默认值变更**。
- **keyed literal 全仓核验**：`AgentRunnerProcessConfig{`（4 处：dispatcher_test:136/190/234 + runtime_agent:1639）、`chain.AgentRunnerLaunchRequest{`（4 处：pinned_cli_test:229、replay_dispatcher:191、concurrent_e2e_test:50、runtime_agent:1505）、`AgentRunnerPinnedCLIConfig{`（8 处）全部使用字段名 ⇒ 追加字段不破坏既有构造。
- **切片复制**：`ProcessIdentitySpec` 含 `DenyOnlySIDs/RestrictedSIDs []string`。要求：console→adapters（`:1639`）与 adapters 内部（`:191`、`:1505`）每跳深拷贝两切片；`:294` 进 `guard.StartManaged` 为调用期同步消费、spec 不逃逸，可就地浅引，但为防御性一致仍建议深拷。禁止任何一处 `Identity: options.AgentCLI.Identity` 直接别名传递（源被改则 launch 同步漂移）。
- **不加装配侧身份校验**：任何非 current 组合的合法性由 guard 每 spawn 校验（G-6/闭集/R2/R3 规则），装配侧**不复制**这些判据——否则判据漂移风险。字段仅透传。

### 3.4 fail-closed 守恒（零回落、零新 guard 逻辑）

- `:294` 唯一新增产物是 `Identity: launch.Identity`；guard 对非 current 无法派生时返回 `errors.Is(ErrSpawnOwnership)`，launcher 既有 `redactedLaunchFailure{err}`（`:314`）包裹且 `Unwrap` 保留 ⇒ 上层 `errors.Is` 与既有分类（`ErrAgentRunnerLaunchVersion` 之外的 spawn 失败分类、`reclaimUnprovenLaunch` 不触及——此路径根本不会 spawn）全部不变。
- **绝不回落操作员令牌**由 guard 保证（`process_windows.go:288-310` 注释明示「NONE of them falls back」），本片不写任何 catch/fallback 代码。新增 launcher 测试 T-L3（§4）专门钉住该守恒面。
- 零新 guard 机制、零新导出、零观测/派生语义改动——符合硬边界。

### 3.5 `checkPinnedVersion`（`:998`）身份决策：**保持 current，不改**

理由：① 预检证明的是「pinned 可执行文件报告了声明版本」，不是「代码步可执行」；预检由操作员装配期执行，语义与 run 不同；② 若预检改跑 dedicated，无凭据主机（如 A1 缺席环境）直接 `ErrSpawnOwnership` 使 `prfrail run` 全线拒绝，破坏既有 UX；若跑 restricted，受限令牌可能读不了可执行文件或行为漂移，引入新语义与新测试；③ P122 范围与起跑消息均未点名 `:998`。**风险登记 R-4**：预检身份 ≠ run 身份的非对称性保留（今日已如此），若未来片要求预检与 run 同身份，另行立项。

### 3.6 `AgentRunnerFrozenSpawn` / `reconcileFrozenSpawn`：**不冻结身份**

理由：冻结模板的存在价值是钳制「装配决策→spawn 之间」的**活解析漂移面**——env 值来自继承环境（活）、argv 来自请求/config 回退（半活）。而身份从 `options.AgentCLI` 一次取值后沿值传递链走到底，**没有任何环境/存储/请求的活解析介入**，`reconcileFrozenSpawn` 无物可对账；加入身份对账还需定义 `ProcessIdentitySpec` 相等语义与拒绝措辞（C 方案的新逻辑面）。**残留风险登记 R-5**：若未来出现活解析身份源（如按请求从台账取身份），则必须回头在 FrozenSpawn 冻结 + 对账——建议在 `:294` 处加一行注释义务固化此约束。

### 3.7 Step 6b `observeDomain`：**本片保持 current，不改**（明确登记后果）

P122 范围与起跑消息均未列出 `internal/console/agent_runner_policy.go`。本片不改 `:768` 观测（仍走 `VerifyManagedAgentCannotWritePolicyDomainHandles` current wrapper，`:456/:459/:530` 调用点不变）。**后果（不隐藏）**：
- Step 6b 写域证明仍判定**操作员身份**；本片之后，即使操作员配置了 restricted/dedicated，冻结面证明仍是 current——**P2 判据中的「以受管身份跑 guard 预检得 0 rights 且返回 nil」依然不可执行**；
- 身份感知观测所需的**主体令牌来源**（受管进程 primary token）在生产面无出处（`agent_runner_policy_write_guard_windows.go:106` 的 `ForIdentity` 入口无人调用）；
- 即本片闭合 P1 半面后，S-G8 判定式仍为 false，**下一次 S-G8 复验片必然仍是「部分结构性不可执行」**——这是预期路径，不是本片失败。

### 3.8 数据流图（紧凑）

```text
cli.go:721  AgentRunnerCLIOptions{...}                ← 零值 = current（不加旗标，生产恒 current）
   │
   ▼
runtime_agent.go:335  AgentRunnerPinnedCLIConfig{...}  ← 无身份字段（方案 A：启动器从 launch 读）
runtime_agent.go:1639 AgentRunnerProcessConfig{
                        ..., Identity: options.AgentCLI.Identity }   ← 加字段①+深拷
   │
   ├─ 实时派发（生产唯一 spawn 路径）:
   │    AgentRunnerReplayDispatcher.Process
   │    └─ replay_dispatcher.go:191
   │         chain.AgentRunnerLaunchRequest{..., Identity: Process.Identity}  ← 加字段②+深拷
   │              └─ pinned_cli.go:147 StartAgentRunnerProcess
   │                   └─ pinned_cli.go:294 guard.StartManaged(ProcessSpec{
   │                        ..., Identity: launch.Identity })                  ← 加字段③
   │                        └─ guard.start → deriveManagedIdentityToken
   │                             └─ 失败 = ErrSpawnOwnership（redactedLaunchFailure 包裹，绝不回落）
   └─ A′ 等待载具（只寻址，不 spawn）:
        runtime_agent.go:583 → :1502/:1505
             chain.AgentRunnerLaunchRequest{..., Identity: process.Identity}  ← 加字段④+深拷
             └─ WaitAgentRunnerDispatched（postflight.go:669，重派生 launchID，不重 spawn）
```

---

## 4 测试面设计

### 4.1 新增/修改测试精确清单（最小充分集 7 项）

| ID | 位置（新文件建议 `internal/console/p123_s2_identity_wiring_test.go`、`internal/adapters/agent_runner_identity_wiring_test.go`） | 测试函数 | 钉住内容 |
|---|---|---|---|
| T-C1 | console 新件 | `TestP123IdentityZeroValueStaysCurrentThroughAssembly` | 零值兼容：零值 `AgentCLI` 经 `agentRunnerBindTasks` → `process.Identity == guard.ProcessIdentitySpec{}`；经 `agentRunnerRunRequest` → `Launch.Identity` 零；对 `agentRunnerRunRequest` 的既有断言面（P109 `TestP109S2RunArgsReachTheLaunchIntroduction:290` 同形）可合并扩展 |
| T-C2 | console 新件 | `TestP123IdentityPropagatesToProcessConfigAndRunRequest` | 非零传播：`AgentCLI.Identity = {Kind: guard.IdentityRestricted, DenyOnlySIDs: []string{...}}` → `tasks[0].process.Identity` 深等（含切片逐元素相等）；`agentRunnerRunRequest` 的 `Launch.Identity` 深等 |
| T-C3 | console 新件（可选强化，见 4.4） | `TestP123AssemblyRefusesUnsupportedIdentityFailClosed` | 装配级 fail-closed：`AgentCLI.Identity = {Kind: guard.IdentityAppContainer}` → `ExecuteAgentRunnerRun` 不产生 completed、错误链 `errors.Is(guard.ErrSpawnOwnership)`（经 `redactedLaunchFailure`） |
| T-D1 | adapters 新件 | `TestP123DispatcherCarriesIdentityIntoLaunch` | 派发传播 + 切片隔离：dispatcher `Process.Identity = {Kind: guard.IdentityRestricted, ...}` → `recordingLaunchStub.requests[0].Identity` 深等；**变异源 SID 切片后重断言记录不受影响**（钉深拷贝） |
| T-D2 | adapters 新件 | `TestP123DispatcherZeroIdentityLaunchesCurrent` | 零值兼容：不设 `Process.Identity` → 记录 `launch.Identity` 为全零 |
| T-L1 | adapters 新件（Windows 实跑，B1） | `TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows` | **`:294` 真实接线**：`NewAgentRunnerPinnedCLILauncher`（可执行文件 = `identityTestCommand()` 即 ComSpec/cmd.exe；`VersionArgs = []string{"/c","echo","p123-vtest"}`、`Version = "p123-vtest"` 供预检通过；`RunArgs = []string{"/c","echo","restricted-ok"}`）+ `StartAgentRunnerProcess(ctx, launch)`，`launch.Identity = {Kind: guard.IdentityRestricted}`（空附加 SID，P115 已证可用）→ 断言 started、stdout 日志含 `restricted-ok`、Stop 后树空。语义（受限令牌形状）由 guard 套件钉，本测试钉「非零身份穿过完整 launcher 不破启动/停止/证据」。**注意：`restricted-ok` 回声本身不判别身份（operator 亦能 echo），判别力由 T-L2 承担，如实标注** |
| T-L2 | adapters 新件（**双平台、无提升、无机器状态**） | `TestP123PinnedCLILauncherAppliesTheLaunchIdentity` | **接线判别 + 守恒**：`launch.Identity = {Kind: guard.IdentityDedicated, Account: "<不存在的随机本地短名>"}` → `StartAgentRunnerProcess` 必返回错误且 `errors.Is(err, guard.ErrSpawnOwnership)`（经 `redactedLaunchFailure`，`redactedLaunchFailure` 保 Unwrap，`pinned_cli_test.go:752` 同形）；断言 registry 无 live 句柄（不 spawn）。**判别力**：若 `:294` 漏接 Identity，子进程将以操作员令牌正常启动 → 测试失败；Windows 走「dedicated 无凭据拒绝」、Linux 走「非 current 全拒」（`process_linux.go:63-69`），两平台同断言 ⇒ **同时充当 GOOS=linux CI 腿的接线判别**。随机账户名复用 P115 `identityTestRandomAccount` 模式，零机器改动 |

### 4.2 既有套件回归（必须全绿，零改动运行）

- console：`go test ./internal/console/...`（含 `p109_s2_enforcement_assembly_test.go` 14 项、`runtime_agent_e2e_test.go`、`runtime_agent_concurrent_e2e_test.go`）；
- adapters：`go test ./internal/adapters/...`（launcher/dispatcher/run/postflight/native_a6 全量）；
- guard：`go test ./internal/guard/...`。

### 4.3 P115 A1/B1 回归复用（精确函数名单，Windows 本机）

- B1 非提升（常跑，零机器改动）：`TestStartManagedRestrictedIdentityWindows`（`process_identity_windows_test.go:459`）、`TestStartManagedDedicatedNeverFallsBackWindows`（`:415`）、`TestStartManagedCurrentIdentityZeroValueWindows`（`:439`）、`TestDeriveManagedIdentityTokenRestrictedCustomSIDsWindows`（`:159`）、`TestManagedIdentitySpawnPlanKindBasedWindows`（`:330`）、`TestDeriveManagedIdentityTokenCurrentRejectsOptionsWindows`（`:287`）、`TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows`（`:381`）、`TestManagedSidAndAttributesDeduplicatesWindows`（`:247`）。
- 观测面（adapters）：`TestManagedPolicyProofIdentityAndTokenMustAgreeWindows`、`TestManagedPolicyProofRefusesUnboundSubjectTokensWindows`、`TestManagedPolicyProofRefusedForRestrictedSubjectWindows`、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`、`TestManagedPolicyProofRefusesWhenSubjectCannotBeImpersonatedWindows`、`TestManagedPolicyProofRefusesWhenSubjectDuplicationIsDeniedWindows`、`TestManagedPolicyProofRefusesWhenSubjectIsNotATokenWindows`、`TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows`（`agent_runner_policy_write_guard_identity_windows_test.go` 8 项）。
- Linux 半面（本地不可执行，交 CI ubuntu 腿）：`TestStartRejectsManagedIdentityKindsLinux`、`TestStartRejectsCurrentIdentityOptionsLinux`、`TestStartManagedNonCurrentRefusesBeforeOnSpawnLinux`（`process_identity_linux_test.go:18/:41/:70`）。

### 4.4 A1 dedicated 提升腿方案（候选 d 的命令包）

- **不新增 dedicated 装配级测试**：接线判别已由 T-L2（dedicated 不存在账户 → 拒绝）零提升覆盖；dedicated **成功**派生语义由 P115 guard 套件覆盖；restricted 实跑由 T-L1 覆盖。三面合起来覆盖 `:294` 的两种非 current 分支与成功/拒绝两向，无需新的提升装配测试。若用户裁定需要，追加项列为未决 Q5。
- 用户一次性执行（P115 先例，`05-elevated/run-elevated.ps1` 形态）：
  1. 提升 PowerShell 中运行：`go test -count=1 ./internal/guard -run "TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestStartManagedDedicatedNeverFallsBackWindows|TestDeriveManagedIdentityTokenDedicatedAccountPinMismatchWindows|TestDeriveManagedIdentityTokenDedicatedLogonFailureWindows|TestDeriveManagedIdentityTokenDedicatedUnusableSecretWindows|TestDeriveManagedIdentityTokenDedicatedWithoutCredentialWindows|TestDeriveManagedIdentityTokenDedicatedRejectsQualifiedAccountWindows" -v`
  2. 期望输出/PASS 判据：`elevated-summary.json` 为 `ok=true`、零 SKIP（夹具成对 apply/revert 后）、exit 0/0、`pfrail_t_` 账户残留 0、凭据残留 0（P115 §6 六绿标准全中）。
  3. **无机器状态副作用**：夹具使用 NetUserAdd+删除、CredWrite+CredDelete 成对纪律（P115 修复轮已定型）。
  4. **证明什么/不证明什么（如实）**：证明 guard A1 语义在接线片后仍绿（本片不触 guard，属守恒复证）；**不**证明「装配路径以 dedicated 身份端到端跑真实代码步」——该能力既无生产选择面（R-2）、亦不在本片范围。

### 4.5 双平台面与本地 skips 的诚实声明

- 本地 Windows 必跑：T-C1/C2、T-D1/D2、T-L1/L2、4.2 三包全量、4.3 B1 名单。
- 本地不可执行：Linux 执行面（guard linux 三测 + T-L2 的 linux 分支）**只能在 CI ubuntu Test/Race 腿跑**，而 CI 依赖授权提交 ⇒ 本片停于 ⑩ 时 Linux 执行证据缺失，**如实登记「待授权提交后 CI 补证」**；本地可先行 `GOOS=linux go vet ./...`（P115 先例）与 `GOOS=linux go build ./...` 交叉编译证可编译性（chain 新导 guard 在 linux 面由 `process_linux.go` 支撑，可移植）。
- 不跑、不改 guard 测试语义（除 4.3 名单复跑外零 guard 测试改动）。

---

## 5 波及面

### 5.1 生产文件闭集（5 件，3 包）

| 文件 | 改动 | 理由 |
|---|---|---|
| `internal/console/runtime_agent.go` | `:56` 加字段；`:1639`、`:1505` 深拷传播 | 装配选项源 + 两传播点 |
| `internal/adapters/agent_runner_replay_dispatcher.go` | `:41` 加字段；`:191` 深拷传播 | 派发配置 + 真实派发 launch |
| `internal/chain/agent_runner_launcher.go` | `:26` 加字段 + 导入 guard | **仅当方案 A 被裁定**；单字段加法，非持久记录 |
| `internal/adapters/agent_runner_pinned_cli.go` | `:294` `Identity: launch.Identity` | 启动面闭合点 |
| `internal/console/cli.go` | **零改动** | 不加旗标，生产默认 current（边界标注 R-2） |

**规模口径**：3 包（console/adapters/chain）、5 生产文件 + 3 测试文件（新 2 件 + dispatcher_test/pinned_cli_test 按需并入）。P122 判 M–L「涉及 launch-intent 链路身份记录则偏 L」——本片**不落** launch-intent 持久身份记录（replay store/identity record/receipt/契约域全不动），故报 **M–L（偏 M+，不上浮 L）**，不虚报为 M。

### 5.2 测试文件闭集

- 新增 `internal/console/p123_s2_identity_wiring_test.go`（T-C1/C2/C3）；
- 新增 `internal/adapters/agent_runner_identity_wiring_test.go`（T-D1/D2、T-L1/L2）；
- 若 T-C1 合并进 `p109_s2_enforcement_assembly_test.go` 则后者微扩（推荐合并，少一个文件）；
- `chain` 侧不需要新测试（结构体纯数据，传播面由两处构造点测试覆盖）。

### 5.3 显式零改动文件清单

`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.96）、`docs/CONTRACTS{,_EN}.md`、`schemas/` 全树、契约 fixtures、`docs/validation/s1-exit{,_EN}.md`（门表）、`docs/SECURITY.md`、`README.md`、`docs/t027/CHECKLIST_v103{,_EN}.md` 及 v102 及更早快照、P112–P122 全部报告与证据包、`docs/ADR_REGISTER{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`（后续片回写另计，本片实现阶段不动）、`tools/gates/`、`.github/`、`go.mod`、sessbridge 仓库（多根工作区另一根，全程不触）。

### 5.4 零改动机械证明计划

1. 起手对 5.3 保护件各记 SHA256（重点：门表 `s1-exit{,_EN}`、`CONTRACTS{,_EN}`、`DELIVERY_DIRECTIVE{,_EN}`、`schemas/` 递归）；
2. 收尾重算 SHA256 恒等 + `git diff --name-only` 闭集 = 5.1+5.2 精确集合（台账/报告对在 ⑧b 回写轮次，实现轮不含）；
3. 对门表与契约两文件另留 `git diff -- <path>` 空输出证据件；
4. `GOOS=linux go vet ./...` + `GOOS=linux go build ./...` 通过（chain→guard 导入的 linux 可移植性证据），Linux 执行面待 CI。

---

## 6 风险清单

### 6.1 P122 六候选风险逐条适用性

| P122 候选风险 | 本片适用性 | 定性 | 缓解 |
|---|---|---|---|
| 权限/特权缺失 | A1 提升腿环境相关（本机四特权全缺，P115 §6 已登记） | **环境/用户腿风险**（非设计面） | B1 走全链实跑（无需特权）；A1 由用户提升执行，缺席即 skip + 如实登记 |
| 令牌生命周期/孤儿 | guard 内建（Job 锚、创建即关、绝不回落），本片零新增令牌代码 | **环境/既有语义**（非设计面） | 复用 P115 审查结论；T-L1 后强制 Stop 断言树空 |
| 回滚/机器变更 | 仅 A1 提升腿夹具（成对 apply/revert） | **环境/用户腿风险** | P115 修复轮夹具纪律；用户一次执行、带回 zero-residue 证据 |
| 证据可回溯性 | 本片不新增证据域/记录字段；**应用的身份不落 launch-intent**，但 spawn 后的真实身份已由既有 identity mirror + PID 证据固化（比配置声明更强） | **低**（设计面） | 无需新契约；如实登记「配置身份 vs 实际身份以 mirror 为准」 |
| 装配回归面 | 字段全 keyed literal、零值路径逐字节等价 | **低**（设计面） | 4.2 三包全量回归 + T-C1/T-D2 零值钉 |
| fail-closed 回归 | 唯一新生产行是 `Identity: launch.Identity`，无任何 catch/fallback | **低**（设计面） | T-L2 双平台拒绝面 + 4.3 guard 回归 |

### 6.2 接线专有风险（逐条标注严重度）

| ID | 风险 | 严重度/定性 | 缓解 |
|---|---|---|---|
| R-1 | chain 包耦合/新导入（方案 A 特有）——P122 两包范围之外，导入方向正确且无环，但确属架构边界外扩 | **中**·设计风险（已披露；即停点候选 a 的决策载荷） | 无环证明 + ARCHITECTURE.md:21 方向引用；⑤ 预审专读该 diff |
| R-2 | **CLI 旗标缺失 ⇒ 生产选择面缺失**：接线后生产仍无入口选非 current，P2 复验「真实受管身份 dispatch」需下一片补选择面 | **中**·范围边界风险（本片明确接受，不隐藏） | 方案书登记为下一复验片输入；本片 P1 半面以装配级测试确立 |
| R-3 | 预检身份 ≠ run 身份（`:998` current、`:294` 受管）的非对称性 | 低·设计风险（既有形状保留） | §3.5 记录；不改 |
| R-4 | FrozenSpawn 不冻结身份 ⇒ 未来活解析身份源的漂移面 | 低·残留风险 | §3.6 注释义务固化 |
| R-5 | 观测仍 current ⇒ Step 6b 证明与受管 run 身份脱节；P2 判据持续不可执行 | 中·**范围外已知缺口**（非本片引入） | §3.7 显式登记；S-G8 复验片必列输入 |
| R-6 | `ProcessIdentitySpec` 切片别名/浅拷 | 低·设计风险 | 3.3 深拷规则 + T-D1 变异隔离断言 |
| R-7 | 零值兼容被破坏（默认值/字面量改动） | 低·设计风险 | keyed literal 核验 + 4.2/4.3 全绿 |
| R-8 | release/precheck 双 spawn 身份不同（预检 current、run 受管） | 低·设计风险 | 两 spawn 无共享状态；预检失败分类中性（`:998` 不变） |
| R-9 | 测试抖动/权限（B1 实跑、A1 提升） | 低·环境风险 | B1 P115 实证每机可跑；A1 skip 门 + 用户执行 |

### 6.3 「Medium+ 设计风险触发停点 ①」判定口径（诚实）

- **无隐藏 Medium+ 阻断**：R-1 为**中**且属候选 a 的待裁事项（其是否构成「边界外扩需裁定」正是停点 1 的职责，本件已照章呈报）；R-2/R-5 为**中**，但 R-5 是范围外已知缺口（P121/P122 已登记）、R-2 是 P122 立项时即知的边界（「不加旗标」= 用户起跑消息硬边界之一，非新发现）。三者均**不构成本片内无法推进的阻断**，亦不得由 ① 自行消解——全部移交停点 1 候选与未决清单。
- 环境/用户腿风险（6.1 前四行）按 P122 追加裁定口径标注为「接线片候选路径风险、待裁定」，不触发停止条件 ①。

---

## 7 停点 1 五项候选（a–e；判定权属用户，本件仅呈推荐 + 风险标注）

### a 接线设计形态

- **推荐：方案 A**——`AgentRunnerProcessConfig` 加 `Identity guard.ProcessIdentitySpec`（完整 spec，非仅 Kind）；`:294` ProcessSpec 字面量补 `Identity: launch.Identity`；零值 = current 以「keyed literal + 零值路径测试 + 三包全绿」三重保证。导入后果：chain 新增 guard 导入（无环、方向文档化）。备选 B（冻结进 PinnedCLIConfig/FrozenSpawn）风险标注：`AgentRunnerProcessConfig.Identity` 无消费者 = 死字段 = P1 假阳性风险，不推荐；C（A+冻结对账）风险标注：新增相等语义与拒绝逻辑，超 P122 四步范围，不推荐。
- 风险标注：R-1（中·已披露）+ R-6/R-7（低·已缓解）。**裁定要求：是否接受 `internal/chain` 进入波及面（方案 A 前提）；是否接受用完整 `ProcessIdentitySpec`（P122 字面为 Kind 闭集，属校准②）。**

### b 测试面

- **推荐：最小充分集 = T-C1/C2 + T-D1/D2 + T-L1/L2 七项** + 4.2 三包回归 + 4.3 P115 名单复跑 + `GOOS=linux go vet ./...`/`go build ./...`。A1 提升腿复用 P115 命令包（候选 d），**不新增** dedicated 装配测试。
- 风险标注：T-L1 的 `restricted-ok` 回声不判别身份（判别力在 T-L2），已如实标注，避免假 PASS；Linux 执行面待 CI 补证（停于 ⑩ 期间缺失，如实登记）。**裁定要求：测试清单与数量确认；是否接受 T-L1/T-L2 的可执行文件形态（cmd.exe echo，零 harness 改动）。**

### c 波及面

- **推荐：生产闭集 5 件 / 3 包（console、adapters、chain）**，测试 2 新 + ≤2 微扩；CONTRACTS/schemas/准则 v1.96/门表/README/SECURITY/快照/P112–P122/sessbridge 零改动（5.3 清单 + 5.4 SHA256+空 diff 机械证明）。
- 风险标注：规模按 M–L（偏 M+）申报，不按 L——本片无 launch-intent 持久身份记录。**裁定要求：确认 `internal/chain/agent_runner_launcher.go` 进入闭集（与 a 联动）；确认 5.3 零改动清单完整性。**

### d 提升腿（A1 dedicated，用户执行）

- **推荐：命令包就绪后由用户一次性执行**（§4.4 命令与判据：`elevated-summary.json` ok=true、零 SKIP、exit 0/0、`pfrail_t_` 残留 0；P115 先例）。证明 = guard A1 语义守恒；不证明 = 装配路径 dedicated 端到端（无生产选择面，如实标注）。
- 风险标注：环境/用户腿风险（特权缺失、成对夹具纪律），非设计面。**裁定要求：确认命令包内容与执行时机（实现轮完成后、⑧b 前）。**

### e 试点确认 + 模型/轮次

- **推荐：非试点、不延期**——ADR-051 双轨 ①（P122/P114 同类口径：S2 实现子片 1 承接 P115 路线，无试点测量指标，顺延计数器不占用）；模型与角色链起跑即定、本片不升档（⑦ 深度档是否动用依 §13.1.8 触发规则 + 用户同轮授权，不在本件决定）。
- 风险标注：无。**裁定要求：逐字确认「非试点、不延期、不升档」。**

---

## 8 未决问题清单（不自决）

- Q1（=候选 a）：方案 A/B/C 与 `internal/chain` 波及面，待用户裁定。
- Q2：T-L1/T-L2 可执行文件形态（ComSpec echo vs agent-stub 新模式），推荐前者，实现轮③⑤可定。
- Q3：新测试文件命名与合并策略（p123 新件 vs 并入 p109 件），实现轮定。
- Q4：是否加「identity 非零则装配级一致性断言」（推荐不加——guard 每 spawn 校验已覆盖，装配仅透传）。
- Q5：是否追加 dedicated 装配级测试（推荐否，理由见 §4.4；若用户要求则纳入候选 d 命令包）。

---

## 附：锚点表（file:line → 设计角色）

| 锚点 | 设计角色 |
|---|---|
| `internal/console/runtime_agent.go:56` | 加字段①（选项源） |
| `internal/console/runtime_agent.go:335` | 零改动（launcher config 无身份字段） |
| `internal/console/runtime_agent.go:583` | 零改动（A′ 调用点透传 task.process） |
| `internal/console/runtime_agent.go:1502/:1505` | 加字段②（A′ launch 深拷） |
| `internal/console/runtime_agent.go:1638-1641` | 加字段③（ProcessConfig 构造深拷） |
| `internal/adapters/agent_runner_replay_dispatcher.go:41/:191` | 加字段④⑤（派发配置 + 真实派发 launch） |
| `internal/chain/agent_runner_launcher.go:26` | 加字段⑥（跨包 launch 契约 + guard 导入） |
| `internal/adapters/agent_runner_pinned_cli.go:147/:294` | 启动面闭合点（`Identity: launch.Identity`） |
| `internal/adapters/agent_runner_pinned_cli.go:998` | 零改动（预检 current，R-3） |
| `internal/adapters/agent_runner_pinned_cli.go:1046` | 零改动（不对账身份，R-4） |
| `internal/guard/process.go:47-136` | 复用类型（F17/F18） |
| `internal/guard/process_linux.go:63-69`、`process_unsupported.go:25-30` | 复用 fail-closed（F19） |
| `internal/adapters/agent_runner_pinned_cli.go:39-54/:314` | 复用脱敏包裹（F20） |
| `internal/console/agent_runner_policy.go:768` | 零改动（观测 current，R-5） |
| `internal/console/cli.go:721` | 零改动（无旗标，R-2） |
| `docs/ARCHITECTURE.md:13-21` | chain→guard 方向依据（F24） |
| `docs/validation/s2-managed-identity.md:10`、`s2-sg8-revalidation.md:11`、`s2-pre-reassessment.md` §6 | 缺口与立项依据（F25） |
| `internal/guard/process_identity_windows_test.go:159-1027`、`process_identity_linux_test.go:18-83`、`internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:311-959` | 4.3 回归名单 |

---

PROPOSAL: READY
