# P141 方案书（停点 1 前）——S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING（① 架构/实现方案书 · deep-reasoner）

> 口径：全部结论为**推荐 + 风险标注**，不代裁；行号锚仅作定位，以磁盘原文为准；本稿零文件改动、零构建、零子代理。L/T = launch-intent / terminal-intent（仅 intent 槽）；「五名闭集」= `request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`（CONTRACTS CN :245 / EN :239，P140 修订后）。

## 1 现状事实与锚点表

| # | 事实 | 锚点（磁盘现状） |
|---|---|---|
| F1 | 枚举 3 值：`RecordClassRequestCompletion` / `RecordClassLaunch`("launch") / `RecordClassTerminal`("terminal")；注释明示 launch=“launch-intent + process-identity”、terminal=“terminal-intent + terminal-closure + publisher gates” | `internal/adapters/agent_runner_replay_store.go:48-58` |
| F2 | 证据条目结构 `publicationDurabilityEvidence{Platform,Premise,RecordClass,InjectionEvidence,DiscriminatingGate,MechanismEvidence,Counterexample}`；共享声明恒空；resolver `resolvePublicationDurability` 按三元组精确匹配、counterexample 优先 | 同文件 `:64-71` / `:92` / `:103-125` |
| F3 | store 三字段 `publicationDurability` / `launchPublicationDurability` / `terminalPublicationDurability` + 三访问器；构造器由 `replayStoreInitial/Launch/TerminalPublicationDurability()` 初值 | 同文件 `:301-303` / `:338-340` / `:423-466` |
| F4 | Windows resolver：R/C 走 `PublicationDurabilityFor(GOOS,"",RecordClassRequestCompletion)`；launch/terminal 同型；`replayStoreC6SlotBuild` 置位时 R/C 初始 unproven（其余无特判，因无条目恒 unproven） | `agent_runner_replay_store_windows.go:8-49` |
| F5 | Unix：三类 resolver 恒 `PublishDurabilityProven`（本地 Unix 前提实例；行为守恒对象） | `agent_runner_replay_store_unix.go:7-27` |
| F6 | c6slot 激活：init 置 `replayStoreSlotEnabled` / `replayStorePrebuildSlotsFn` / `replayStoreC6SlotBuild`；`prebuildReplaySlots` 开头置 `publicationDurability=unproven`，成功且卷前提 P 满足时 `activateReplaySlotsLocked` 仅 lift `publicationDurability`（R/C）；失败/卷不符保持 unproven；四槽预建 R/C/L/T | `agent_runner_replay_store_c6_enable.go:69-72` / `:101-141` / `:148-165` |
| F7 | c6slot 证据仅 1 条 `{windows,"",RecordClassRequestCompletion,true,true,true,false}`，引用 P134 证据包 | `agent_runner_replay_store_c6_evidence.go:47-55` |
| F8 | `RecordLaunchReceipt` 与 `RecordLaunchIdentity` 共用 `LaunchPublicationDurability()` 门，拒绝串 "launch receipt publication" / "process identity publication" | `agent_runner_replay_store_launches.go:87` / `:205` |
| F9 | `RecordTerminalIntent` 与 `RecordTerminalClosure` 共用 `TerminalPublicationDurability()` 门，拒绝串 "terminal intent publication" / "terminal closure publication" | `agent_runner_replay_store_terminals.go:86` / `:206` |
| F10 | publisher 三门：(a) pre-settlement：`TerminalPublicationDurability()!=proven → "terminal publication"`，`PublicationDurability()!=proven → "terminal publication requires proven request/completion publication durability"`；(b) 完整链无写重放：`TerminalPublicationDurability()!=proven \|\| PublicationDurability()!=proven → Replayed=true 不 Settle`；(c) 不完整链恢复：`TerminalPublicationDurability()!=proven → "terminal recovery"`，`state!=TerminalReceiptPresent && PublicationDurability()!=proven → "terminal recovery requires proven request/completion publication durability"` | `agent_runner_terminal_publisher.go:140-148` / `:271-272` / `:293-305` |
| F11 | launch join：`RecordLaunchReceipt → Start → RecordLaunchIdentity`；identity 失败走 `reclaimUnprovenLaunch`（停止+回收），返回 `ErrAgentRunnerLaunchIdentityUnproven`；不重发 intent、不盲目 relaunch | `agent_runner_replay_dispatcher.go:299-338` / `:106` |
| F12 | P136/P139 rig **直写** `store.launchPublicationDurability` / `store.terminalPublicationDurability` 并读聚合访问器（冻结零改动硬约束） | `agent_runner_native_p136_windows_test.go:884-925/1456-1457`；`agent_runner_native_p139_windows_test.go:1065-1079/3390` |
| F13 | console 耐久探针 = 三聚合访问器 **AND**（全 proven 才 proven） | `internal/console/runtime_agent_e2e_test.go:536-545` |
| F14 | 共享 helper `replayStoreMustNew` 在 Windows 抬升三字段（publisher/dispatcher 等数十测试的底座） | `agent_runner_replay_store_test.go:59-72` |
| F15 | B7 四件钉住：default（`windows&&!c6slot`，断言证据集空 + 3 值 unproven）、p136（`windows`，resolver 矩阵 + store 反外推）、c6slot（`windows&&c6slot`，1 条条目 + 矩阵）、resolver 纯矩阵（`windows`） | 四文件，见 §6 |
| F16 | 契约锚：CN :245（五名闭集 + R2 兜底句「生产接线落地前解析器枚举与门控维持现状逐字不变，生产 L/T 恒 unproven」）、:257（launch 回执段，句尾「…两者都不允许任何盲目 relaunch。」）、:263（终局发布段，句尾「…postflight 接受不在本协议范围内。」）、:310（附件 C 表头注记）；EN :239 / :251 / :257 / :298 对应 | `docs/CONTRACTS{,_EN}.md` |

## 2 枚举拆分形态选型（目标 ①）

**形态 A（推荐）：五值枚举拆值。** 删除 `RecordClassLaunch`/`RecordClassTerminal`，新增：

```go
RecordClassLaunchIntent    AgentRunnerReplayRecordClass = "launch-intent"
RecordClassLaunchIdentity  AgentRunnerReplayRecordClass = "launch-identity"
RecordClassTerminalIntent  AgentRunnerReplayRecordClass = "terminal-intent"
RecordClassTerminalClosure AgentRunnerReplayRecordClass = "terminal-closure"
```

**形态 B：保留 3 值 + resolver 增子粒度键（证据条目增 SubScope 字段）。** P140 停点 1 已否决 G3c（“= G2 接线形态”），且 B 留下集合型名称与契约五名闭集字面不符、未来 identity/closure 取证片仍需二次迁移。

| 维度 | A（五值） | B（子粒度键） |
|---|---|---|
| 与 P140 五名闭集对齐 | 一一对应，证据键=拒绝对象 | “launch” 名实不符，须作用句解释 |
| resolver 改动 | 零（三元组精确匹配已支持） | 增第四匹配键 + 条目结构扩字段 |
| 编译期安全网 | 删除旧枚举名 ⇒ 所有引用点编译错，机械改动零遗漏 | 旧值保留 ⇒ 改动点只能靠 grep/评审发现 |
| 未来扩展（identity/closure 取证） | 直接增条目 | 需再拆枚举或继续打补丁 |
| 风险 | 一次性改动面略大（全在可控清单 §6） | 与 P140 G3c 否决结论相抵触；二次修订风险 |

**兼容层选型（P136/P139 rig 零改动，目标 ② 硬约束）：**

- **C1（推荐）：旧字段保留为 intent 字段 + 旧聚合访问器为双门 AND。** `launchPublicationDurability` 语义收窄为 **launch-intent 门**；`terminalPublicationDurability` 收窄为 **terminal-intent 门**；新增 `launchIdentityPublicationDurability`、`terminalClosurePublicationDurability` 两字段。新增五枚精确访问器 `LaunchIntentPublicationDurability()` / `LaunchIdentityPublicationDurability()` / `TerminalIntentPublicationDurability()` / `TerminalClosurePublicationDurability()`（+ 既有 `PublicationDurability()`）；旧聚合访问器 `LaunchPublicationDurability()` = intent AND identity、`TerminalPublicationDurability()` = intent AND closure。
  - 已验证零改动成立：P136 rig :923/:925 与 P139 rig :1077-1079/:3390 直写旧字段仍 lift 各自 intent 门 ⇒ `RecordLaunchReceipt` / `RecordTerminalIntent` 通过；:884-911、:1065-1068、:1456-1457 读聚合访问器：c6slot 下 identity 恒 unproven ⇒ AND 恒 unproven，与现断言「unproven」逐字一致；console 探针（F13）：c6slot 下恒 unproven（现亦 unproven）、Unix 下五字段 proven（守恒）。
- **C2（机械改 rig）：不可行。** 与「P136 rig 零改动、P139 证据包零改动」硬约束直接冲突，排除。

**结论句：推荐 A + C1。** 风险标注：旧字段语义收窄须在注释中显式改写（避免“名实不符”被 ⑥ 判 Low）；聚合访问器 AND 化后 `agent_runner_replay_store_c6_lt_active_windows_test.go:59-62`（P139 新增测试，非冻结 rig）的「lift 后聚合访问器 proven」断言会红，须机械改为新精确访问器（§6 清单）。

## 3 门控重映射表（目标 ① 与 ⑤）

### 3.1 四发布点（字段/访问器/生命周期/拒绝串）

| 发布点 | 拆前门 | 拆后门（精确访问器） | 字段初值 | c6slot 激活（prebuild+卷 P） | 预建失败/卷不符 | 拒绝串 |
|---|---|---|---|---|---|---|
| `RecordRequest` / `RecordCompletion` | `PublicationDurability()` | 不变 | c6slot: unproven；默认 Win: resolver(空集)=unproven；Unix: proven | lift proven | 保持/降 unproven | "request publication" / "completion publication"（逐字不变） |
| `RecordLaunchReceipt`（launches.go:87） | `LaunchPublicationDurability()` | `LaunchIntentPublicationDurability()`（读旧字段 `launchPublicationDurability`） | c6slot: unproven；默认 Win: unproven；Unix: proven | **lift proven（唯一预期变化）** | 降 unproven | "launch receipt publication"（逐字不变） |
| `RecordLaunchIdentity`（launches.go:205） | `LaunchPublicationDurability()` | `LaunchIdentityPublicationDurability()`（读新字段） | 三构建恒 unproven（Windows resolver 无条目；c6slot 无条目） | **恒 unproven 不 lift、不因 intent proven 联动** | 恒 unproven | "process identity publication"（逐字不变） |
| `RecordTerminalIntent`（terminals.go:86） | `TerminalPublicationDurability()` | `TerminalIntentPublicationDurability()`（读旧字段 `terminalPublicationDurability`） | 同 launch-intent 行 | **lift proven（唯一预期变化）** | 降 unproven | "terminal intent publication"（逐字不变） |
| `RecordTerminalClosure`（terminals.go:206） | `TerminalPublicationDurability()` | `TerminalClosurePublicationDurability()`（读新字段） | 恒 unproven（无条目） | 恒 unproven 不联动 | 恒 unproven | "terminal closure publication"（逐字不变） |

实现要点：Windows resolver 从 3 个函数扩为 5 个——intent 两函数与 `replayStoreInitialPublicationDurability` 同型（c6slot 下初始 unproven），identity/closure 两函数直接 `PublicationDurabilityFor(runtime.GOOS,"",RecordClass…)`（无条目恒 unproven，无需 c6slot 特判）；另加两个不带 c6slot 特判的 resolver 值函数供 `activateReplaySlotsLocked` lift 使用（与 R/C 的 `replayStorePublicationDurability` 既有分层同构）。`activateReplaySlotsLocked`（c6_enable.go:131）扩为三字段 lift：卷前提 P 满足 ⇒ `publicationDurability` + `launchPublicationDurability` + `terminalPublicationDurability` 置 resolver 值；不满足 ⇒ 三者 unproven（identity/closure 不动，恒 unproven）。`prebuildReplaySlots` 开头降级从 1 字段扩为 3 字段（R/C + intent×2），对齐 P134「失败降级」语义（重开失败时已 lift 的 intent 门须同步降回）。

### 3.2 publisher 三门与「不得记录无法闭合的结算」不变式逐门对照

| 门 | 拆前 | 拆后（推荐顺序与文本） | 关键决策与不成立条件 |
|---|---|---|---|
| pre-settlement（terminal_publisher.go:140-148） | `Terminal!=proven → "terminal publication"`；`R/C!=proven → "terminal publication requires proven request/completion publication durability"` | **顺序 1** `TerminalIntent!=proven → "terminal publication"`（串逐字）；**顺序 2** `TerminalClosure!=proven → "terminal publication requires proven terminal closure publication durability"`（新串）；**顺序 3** `R/C!=proven →` 原串逐字 | 顺序 1 在前保证 `terminalPublisherFixture` 各「unproven 拒」测试的 `errors.Is` 与串断言逐字绿；closure 门必须在 pre-settlement：否则 settle 后 `RecordTerminalClosure` 恒拒 =「已结算未闭合」违反不变式。不成立条件：若漏 closure 门 ⇒ c6slot 下 intent proven 后 publisher 可结算但不能闭合，直接违契约终局段 |
| 完整链无写重放（:271-272） | `Terminal!=proven \|\| R/C!=proven → Replayed=true 不 Settle` | `TerminalIntent!=proven \|\| TerminalClosure!=proven \|\| R/C!=proven → Replayed=true` | closure 加入 AND 属对称收紧：三构建下均无观测行为变化（c6slot：closure 恒 unproven ⇒ 恒 Replayed，与现状聚合 unproven 同值；Unix/默认 Win 守恒），且使「任一侧未证不记账」覆盖全部待写类。不成立条件：若移除 closure 项，c6slot 下语义仍守恒但不变式覆盖不完整 |
| 不完整链恢复（:293-305） | `Terminal!=proven → "terminal recovery"`；`state!=TerminalReceiptPresent && R/C!=proven → "terminal recovery requires proven request/completion publication durability"` | **顺序 1** `TerminalIntent!=proven → "terminal recovery"`（串逐字）；**顺序 2** `TerminalClosure!=proven → "terminal recovery requires proven terminal closure publication durability"`（新串）；**顺序 3** R/C 原串逐字 | 恢复要补写 closure ⇒ closure 门必须。不成立条件：若漏 closure 门 ⇒ c6slot 下可 Settle 后 `RecordTerminalClosure` 拒 = 结算无法闭合 |
| 不变式「不得记录无法闭合的结算」 | 由 R/C+Terminal 聚合门近似覆盖 | 显式化为「intent + closure + R/C 三记录类任一未证 ⇒ 不写意图、不结算、不写 C、不写 closure」；closure 恒 unproven ⇒ c6slot 下 publisher **恒拒新终局发布**（即使 terminal-intent proven） | 这是目标 ④/⑤ 的核心：`Publisher` 在 c6slot 仍拒新终局发布的原因是 **terminal-closure 未证**，而非 terminal-intent 未证 |

新增拒绝串共两条（拆分前无对应独立串，须呈列停点 1）：`"terminal publication requires proven terminal closure publication durability"`、`"terminal recovery requires proven terminal closure publication durability"`，均以 `ErrAgentRunnerReplayStoreDurabilityUnproven` 包装（`errors.Is` 兼容）。

## 4 c6slot 证据条目形态（目标 ②）

`agent_runner_replay_store_c6_evidence.go`（build tag `windows && c6slot` 不变）init 由 1 条扩为 3 条，**顺序固定**：

```go
func init() {
	publicationDurabilityProductionEvidence = []publicationDurabilityEvidence{
		{Platform: "windows", Premise: "", RecordClass: RecordClassRequestCompletion, InjectionEvidence: true, DiscriminatingGate: true, MechanismEvidence: true, Counterexample: false},
		{Platform: "windows", Premise: "", RecordClass: RecordClassLaunchIntent,     InjectionEvidence: true, DiscriminatingGate: true, MechanismEvidence: true, Counterexample: false},
		{Platform: "windows", Premise: "", RecordClass: RecordClassTerminalIntent,   InjectionEvidence: true, DiscriminatingGate: true, MechanismEvidence: true, Counterexample: false},
	}
}
```

注释要点：第 1 条既有注释（含 P134 traceability needle：「Premise P」「Windows host」「NTFS」「process kill」「page cache」「~1 KiB」「N=5」「NOT power loss」「//go:build windows && c6slot」）**逐字保留**（保证 `TestP134C6EvidenceSourceTraceability` 绿）；第 2/3 条注释**仅引用 P139 证据包** `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（原包零改动不重建），写明 P139 前提 P（Windows 本机 + 本地固定 NTFS 卷 + windows&&c6slot 构建 + `PrebuildReplaySlots` 四槽激活 + 真实子进程 kill（页缓存保留，非断电）+ L 载荷 632 B / T 载荷 2312 B + N=5 单格（95% 单侧上界约 45.1%）+ 负对照 20/20 absent / 正对照 10/10 dispatched-unknown / 机制 5/5+5/5 + corruption 0 / orphans 0）；新增 `p139EvidenceBundlePath` 常量并配 traceability 钉住（同 P134 模式）。`launch-identity` / `terminal-closure` 无条目 ⇒ resolver 恒 unproven（反外推矩阵：R/C 证据不外推 L/T；launch-intent 条目不覆盖 launch-identity；terminal-intent 条目不覆盖 terminal-closure；其它平台/前提无条目）。默认构建证据集恒空（共享声明不变）。

## 5 行为守恒论证（目标 ④）

**build × platform × recordClass 判定矩阵（拆后）**

| 构建 | request-completion | launch-intent | launch-identity | terminal-intent | terminal-closure |
|---|---|---|---|---|---|
| 默认 Windows（!c6slot） | unproven（守恒） | unproven（守恒） | unproven（守恒=现聚合值） | unproven（守恒） | unproven（守恒=现聚合值） |
| c6slot Windows | 不变（prebuild+卷 P 后 proven） | **unproven → proven（唯一预期变化，仅 prebuild 激活 + 卷前提 P 满足）** | unproven 恒拒 | **unproven → proven（同上）** | unproven 恒拒 |
| Unix（本地前提） | proven（守恒） | proven（守恒） | proven（守恒=现 identity 可发布） | proven（守恒） | proven（守恒=现 closure 可发布） |

**拒绝串逐字对照**：§3.1 表右列全部逐字不变；新增仅 publisher 两条 closure 串（拆分前无独立串）。**Unix 守恒**：五字段全 proven = 现状（unix.go 恒 proven）的字段化转写，不新增任何拒绝；契约附件 C 注记「identity/closure 恒拒」语境限于 C6 槽证据覆盖面（Windows），Unix 是本地文件系统前提的既有 proven 实例——此为停点 1 需确认的守恒口径（用户起跑消息已裁「Unix 维持本地 Unix 文件系统前提 proven」）。**默认构建守恒**：证据集空 ⇒ 五类 unproven ⇒ 全部拒绝行为与拆分前逐字一致（拆分前 launch/terminal 聚合门亦 unproven）。**publisher 在 c6slot 仍拒新终局发布**：terminal-intent proven 但 terminal-closure 未证 ⇒ pre-settlement 顺序 2 拒（新串）⇒ 不写意图、不结算、不写 C、不写 closure，满足「不得记录无法闭合的结算」。

## 6 钉住测试矩阵（目标 ⑤）

### 6.1 B7 两件改钉（逐断言前后对照）

**`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows`**（windows 双构建）：
- 前：resolver 矩阵对象 = {launch, terminal} 二值 × {windows "", windows other-premise, linux local-unix} 全 unproven；store：fresh 聚合访问器 unproven + R/C proven seam 后聚合仍 unproven。
- 后：对象 = 五值（request-completion 也纳入 windows 双构建全 unproven——注意本测试运行于 c6slot 构建时 request-completion 有条目 ⇒ 不得在本测试断言 request-completion unproven；**仅四新值**：launch-intent / launch-identity / terminal-intent / terminal-closure，三平台前提全 unproven）；store：四个**新精确访问器**全 unproven + R/C proven seam 后仍 unproven（新增 identity/closure 恒拒臂）；旧聚合访问器断言保留（AND 语义下恒 unproven）。
- 关键风险标注：本测试在 c6slot 构建下运行时 launch-intent/terminal-intent 有条目（windows "" proven）——旧测试对象不含二者故绿；**改钉后若把 launch-intent 纳入“恒 unproven”循环会红**。改钉必须精确：仅 identity/closure 保留“恒 unproven”臂，intent 两值在本文件只断言 `other-premise` 与 `linux` unproven（windows "" 留 c6slot 测试文件的正例）。呈列停点 1。

**`TestP134PublicationDurabilityWiringC6Slot`**（windows&&c6slot）：
- 前：`len==1` + `[0]=={windows,"",request-completion,…}` + R/C proven + other-premise unproven + launch/terminal 二值 unproven + linux unproven。
- 后：`len==3`；`[0]` 结构断言不变；`[1]`/`[2]` 精确结构断言（§4 字面量）；R/C proven 不变；`launch-intent`/`terminal-intent` windows "" proven；`launch-identity`/`terminal-closure` windows "" **unproven（恒拒反例臂）**；other-premise 全 unproven；linux 全 unproven。

### 6.2 新钉住臂（建议新增测试名）

| 测试 | 断言要点 |
|---|---|
| `TestP141C6SlotStoreIntentDurabilityAfterPrebuild`（windows&&c6slot，扩展自 `TestP134C6SlotStoreDurabilityAndFirstDispatch`） | prebuild 前 `LaunchIntent/TerminalIntent` unproven；prebuild 后 proven（卷 P 满足）；`LaunchIdentity/TerminalClosure` 恒 unproven；预建失败降级把 intent 门同步降 unproven |
| `TestP141C6SlotIdentityClosureAlwaysRefused`（windows&&c6slot） | prebuild + 真实 `RecordRequest` + 真实 `RecordLaunchReceipt`（intent proven 通过）后：`RecordLaunchIdentity` 拒（串 "process identity publication" 逐字）；`RecordTerminalIntent` 通过后 `RecordTerminalClosure` 拒（串 "terminal closure publication" 逐字）——证明 identity/closure 不因 intent proven 联动 |
| `TestP141C6SlotPublisherRejectsWhileClosureUnproven`（windows&&c6slot） | prebuild + intent 两门 proven + R/C proven 后 `PublishTerminal` 新终局被 closure 门拒（新串）、零 intent/C/closure/账本条目 |
| `TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows`（default 扩展） | 循环对象 3 值 → 5 值 |
| `TestResolvePublicationDurabilityFalsifiableMatrix`（纯 resolver 扩展） | 增 launch-intent proven 正例、launch-identity 无条目反例、terminal-intent proven 正例、terminal-closure 反例、counterexample 优先级跨类 |
| `TestAgentRunnerReplayStoreLaunchAndTerminalDoNotInheritRequestCompletionDurabilityWindows`（扩展） | R/C seam 后四新访问器 unproven；resolver 级 R/C 证据不覆盖四新值 |
| publisher 三门测试（terminal_publisher_test.go 扩展） | closure 门新串逐字断言；完整链重放门 closure 未证仍 Replayed 不 Settle；恢复门 closure 未证拒 |

### 6.3 既有测试 helper 机械更新清单（影响面枚举）

| 位置 | 现状 | 更新 |
|---|---|---|
| `replayStoreMustNew`（store_test.go:59-72） | Windows 抬升 3 字段 | 补 `launchIdentityPublicationDurability` / `terminalClosurePublicationDurability` = Proven（5 字段；等价拆分前“closure/identity 可发布”语义） |
| `c6LTProvenStore`（c6_lt_windows_test.go:58-66） | 抬升 2 旧字段 | 视该文件是否发 closure：不需（仅 L/T intent 槽测试）⇒ 零改动；若测 closure 则补新字段 |
| `c6LTProvenReopenedStore`（c6_lt_active_windows_test.go:42-68） | 抬升 2 旧字段 + 断言聚合访问器 proven | 断言 `LaunchPublicationDurability()/TerminalPublicationDurability()` 改 `LaunchIntent…/TerminalIntent…`；补 `terminalClosurePublicationDurability=Proven`（publisher 端到端需要）；`:648-651` 同 |
| `TestAgentRunnerReplayStoreTerminalUnprovenReplayOnly`（terminals_test.go:272-300） | closure 段复用 `terminalPublicationDurability` | closure 两处 lift 改 `terminalClosurePublicationDurability`（intent 两处保持旧字段） |
| `agent_runner_replay_dispatcher_test.go:864` | 仅 lift `launchPublicationDurability` 走完整 launch | 补 `launchIdentityPublicationDurability=Proven`（否则 identity 恒拒 ⇒ dispatcher 红） |
| `terminalPublisherFixture` 系（publisher_test.go:451-999 的「Unproven」直写点） | 设旧字段 Unproven 测拒绝 | **零改动**（pre-settlement 顺序 1 读旧字段 ⇒ 串逐字）；成功路径经 helper 补全自动绿 |
| P136/P139 native rig、console 探针 | 直写/读旧字段与聚合访问器 | **零改动**（§2 C1 论证） |
| `agent_runner_replay_store_c6_windows_test.go:1314-1317` | 聚合访问器 unproven 断言 | 零改动（AND 语义恒 unproven） |
| `agent_runner_replay_store_c6_evidence.go` 与 `TestP134C6EvidenceSourceTraceability` | 1 条 + needle | 证据扩 3 条；**P134 注释逐字保留 ⇒ traceability 测试零改动** |

⑨ 执行命令（接线后全量）：`gofmt -l`（空）、`go build ./...`、`go vet ./...`、`GOOS=linux go vet ./...`、`go test -count=1 ./...`、`go test -count=1 -tags c6slot ./internal/adapters`、`go test -count=1 -tags "p136native c6slot" -run '^TestP136' ./internal/adapters`、`go test -count=1 -tags "p139native c6slot" -run '^TestP139' ./internal/adapters`、npm contracts、SELFTEST 849、三作用域门禁。

## 7 耦合契约修订形态选型（目标 ③）

**形态 A（推荐）：单片内协议先行，分段子门。** P140 同型流程刚验证过；修订面仅 2 文件 × 2 追加句（CN/EN 各 +2/-2），拆片反而引入 P142 等待链与本片「契约已修订、代码未接线」的窗口管理成本。分段子门：

- **②a 契约修订落盘**：CONTRACTS{,_EN} 4 处追加句落盘；冻结改前/改后 SHA256 + 差异快照（`tmp/P141-*/02-contract/`）。
- **门 A1**：③ 契约事实核对（G7-g：追加句与磁盘原文锚逐字比对、守恒句 diff 核、CN/EN 逐句等价 + numstat 对称 + G4b）+ ⑤ r1 + ⑥ r1（仅修订 diff 输入包）——三审无 Medium+ 未闭合 ⇒ 进入 ②b；任一 Medium+ ⇒ 停在 ②a 整改，不触接线。
- **②b 接线**：§2/§3/§4/§6 全部落地（枚举/字段/访问器/门控/证据条目/测试）。
- **门 A2**：③ r2（接线事实核对）→ ⑤ r2 → ⑥（余量 ≤2）→ 盲审 → ⑦ Sol 1+4 + Neon 1 同环 → ⑨。
- 配额可行性：③ 2 次、⑤ 1+1、⑥ ≤3、盲审 1、⑦ 1+4、Neon 1、GLM ×3、② 必派（初始+fix 轮）——覆盖两段无缺口。风险：实现片内嵌契约修订，② 须先执行 docs 改动；若停点 1 裁定修订文本有分歧，方案书回炉。

**形态 B：拆片（新立 P142 契约补丁片，P141 等待）。** 优点：契约与实现输入包分离、各自审查更纯。缺点：多一片全审查链成本与 R2 窗口延长；P140 已验证单片内协议先行可行。**推荐 A**；B 仅在停点 1 裁定「本片不得混 docs 与代码」时启用。

## 8 修订草案全文 CN/EN（推荐文本，呈列裁定）

> 既有句逐字不动；P140 五名闭集句（CN :245 / EN :239）与 R2 兜底句**逐字不动**（其「生产接线落地前」时间条件因本片接线自然到期，不改措辞、不追加说明）；预期 numstat CN/EN 各 +2/-2（追加句并入既有段末，不加行）。

**CN 改动 1（launch 侧，:257 段末「……两者都不允许任何盲目 relaunch。」之后追加）：**
> 等级升级按记录类分别生效：某（平台 × 前提）的 `launch-intent` 发布耐久等级为 `proven` 仅解除该记录类的 pre-write 拒绝——launch-intent 可发布并允许 spawn；`launch-identity` 独立门控、在取得各自证据覆盖前恒拒，launch-intent proven 不解除 launch-identity 的拒绝、不宣称 launch 身份已证；dispatch 的 spawn 后 identity 发布失败路径维持本节既有回收纪律（停止并回收、不重发 intent、不盲目 relaunch），launch 身份未证缺口如实记录。

**CN 改动 2（terminal 侧，:263 段末「……postflight 接受不在本协议范围内。」之后追加）：**
> 等级升级按记录类分别生效：某（平台 × 前提）的 `terminal-intent` 发布耐久等级为 `proven` 仅解除该记录类的 pre-write 拒绝；`terminal-closure` 独立门控、在取得各自证据覆盖前恒拒。`AgentRunnerTerminalPublisher` 的 pre-settlement 拒绝、完整链无写重放与不完整链恢复三门，及「不得记录无法闭合的结算」不变式，按各记录类自身等级判定：结算前终端侧任一待写记录类（`terminal-intent`、`terminal-closure`）或 R/C 记录类未证即按相应拒绝执行——terminal-intent proven 不解除 terminal-closure 的拒绝、不允许结算无法闭合的终局。

**EN 改动 1（:251 段末 "…neither permits any blind relaunch." 之后追加）：**
> A tier upgrade takes effect per record class: a `launch-intent` publication-durability tier of `proven` for a (platform × premise) lifts only that record class's pre-write refusal — launch-intent may be published and may allow spawn; `launch-identity` is gated independently and keeps refusing until its own evidence covers it, a proven launch-intent lifts neither the launch-identity refusal nor any claim that the launch identity is proven; the post-spawn identity-publication failure path keeps the existing reclaim discipline of this section (stop and reclaim, no intent republish, no blind relaunch), and the unproven-launch-identity gap is recorded truthfully.

**EN 改动 2（:257 段末 "…postflight acceptance is outside this protocol." 之前段落句尾追加）：**
> A tier upgrade takes effect per record class: a `terminal-intent` publication-durability tier of `proven` for a (platform × premise) lifts only that record class's pre-write refusal; `terminal-closure` is gated independently and keeps refusing until its own evidence covers it. The three `AgentRunnerTerminalPublisher` gates — the pre-settlement refusal, the write-free replay of a complete chain and the incomplete-chain recovery — and the invariant that no settlement that cannot be closed may be recorded, are judged per record class by its own tier: before settlement, any terminal-side record class still to be written (`terminal-intent`, `terminal-closure`) or the R/C record class being unproven executes the corresponding refusal — a proven terminal-intent lifts neither the terminal-closure refusal nor any settlement of a terminal that cannot be closed.

插入位置锚点：CN 追加于「…都不允许任何盲目 relaunch。」句号后、下一段「dispatch 的 replay 处置规则」前；CN :263 追加于「postflight 接受不在本协议范围内。」句号后、下一段「chain terminal 路由（A4）」前；EN 同构（:251 段句尾 "blind relaunch."、:257 段句尾 "postflight acceptance is outside this protocol."）。CN/EN 逐句等价、无新 CJK 字（G4b `unknown=[]`）、无反引号/竖线结构变化。

## 9 独立评审计划（分阶段审查链与配额映射）

| 阶段 | 环节 | 载体/模型 | 轮次 | 输入包 | 通过条件 | 停报条件 |
|---|---|---|---|---|---|---|
| 门 A1（②a 后） | ③ 契约事实核对 | prfrail-tester · Flash | 1（必派 ≥1） | 修订 diff + SHA256 快照 + 磁盘原文 | `TEST: DONE`、Low 闭合、numstat +2/-2 对称、守恒句零 diff | Medium+ 未清零 |
| 门 A1 | ⑤ 预审 | deep-reasoner · V4 Pro | 1（1+1 余 1） | 同上 | `PRE-REVIEW: PASS`，Medium+ 0 | 同左 |
| 门 A1 | ⑥ 独立扫描 | independent-reviewer · MAI Code 2 Flash | 1（≤3 余 2） | 仅修订 diff | `INDEPENDENT SCAN: PASS` | 同左 |
| 门 A2（②b 后） | ③ 接线事实核对 | prfrail-tester · Flash | 1 | 全量 diff + §3/§4 表 | `TEST: DONE` | Medium+ 未清零 |
| 门 A2 | ⑤ r2 | deep-reasoner · V4 Pro | 1（余量用尽） | 全量 diff | `PRE-REVIEW: PASS` | 同左 |
| 门 A2 | ⑥ | independent-reviewer · MAI Flash | ≤2（额度 ≤3 必做） | 全量 diff | `INDEPENDENT SCAN: PASS` | 额度用尽且未清零 ⇒ 停报 |
| 门 A2 | 盲审 | independent-reviewer · GPT-5.3-Codex 常规档 | 必抽 1（另计 +1；⑦ 前、不附清单；触发词=「process identity publication」「terminal closure publication」恒拒语义 + 停机/回收路径） | 仅最终 diff + 目标，无前序清单 | `BLIND REVIEW: PASS` | 任何 Medium+ |
| 门 A2 | ⑦ 主读 | independent-reviewer · GPT-6.2 Sol Max 深度档 | 高风险 1+4（初始+复审 ≤4） | 全量 | Medium+ 清零 | 1+4 用尽未清零 ⇒ 停报 |
| 门 A2 | ⑦ 交叉 | independent-reviewer · Gemini 4 Neon Extra High | 1（同环排期） | 独立输入包（不含前序报告） | `CROSS-REVIEW: PASS` 或 Medium 全闭合 | 同左 |
| 门 A2 | ⑧ | prfrail-documenter · Flash | 实派（a/b） | 全量 | DOCS 复查零 Blocker | — |
| 辅助 | GLM | deep-reasoner · GLM-5.3-Flash | ×3 实派（镜像/数字/枚举核对） | 分批 | 无未闭合 Medium | 未派如实登记 |
| ② | 实现 | prfrail-implementer · Flash | 初始 + fix 轮（必派） | 方案书 + 停点裁定 | 全绿 | ② 临时升级条款：仅当 ⑦ 复审额度用尽且残余缺口大且裁定需派 ⇒ 升级并 **ADR-067 登记**（不得作先例）；ADR-067 亦登记本片立项与停点 1 裁定 |

环境确认：Windows 本机、不开 VM/代理、探针 0、提升腿维持阻断不代执行；`p136native`/`p139native` 仅本机聚焦运行不进 CI。

## 10 停点 1 五项候选（a–e）

- **a 枚举拆分形态**：推荐 **A 五值 + C1 兼容层**（§2）。风险：旧字段语义收窄注释须显式；`c6_lt_active_windows_test.go:59-62` 断言须机械改（非冻结件）；若裁定 C2（改 rig）⇒ 与 P136/P139 冻结约束冲突，回炉。
- **b 门控重映射表 + publisher 三门映射**：推荐 **§3 表（顺序 TerminalIntent→TerminalClosure→R/C）**。风险：两条新 closure 拒绝串为新增文本（拆分前无独立串），须裁定认可；顺序必须 intent 在前以守恒既有测试串。
- **c c6slot 证据条目形态**：推荐 **§4 三条目 + P139 仅引用**。风险：P134 注释 needle 必须逐字保留；`TestP134PublicationDurabilityWiringC6Slot` 的 `len==1` 断言改 `len==3` 属预期改钉。
- **d 耦合契约修订形态**：推荐 **形态 A 单片内协议先行（§7 分段子门）+ §8 修订草案文本**。风险：实现片内嵌 docs 修订；若裁定形态 B ⇒ P142 立项、本片等待；若裁定修订文本差异 ⇒ 仅 ②a 段回炉。
- **e 测试与审查链计划**：推荐 **§6 矩阵 + §9 配额**。风险：`TestP136…AlwaysUnprovenWindows` 改钉不得把 intent 两值纳入“恒 unproven”循环（c6slot 构建下有条目）；helper 清单若遗漏（dispatcher:864、terminals_test:272-300）⇒ 测试红即回 ② fix。

## 11 残余风险、停止条件与越界点

- **残余风险**：Unix 下 identity/closure 五字段 proven 与契约附件 C 注记「恒拒」的语境边界（§5 已注明：注记语境=C6 槽证据覆盖面/Windows）；旧聚合访问器 AND 化使任何读聚合访问器断言 proven 的既有测试红（清单 §6.3，P136/P139 rig 除外）；publisher 两条新拒绝串未在拆分前存在，属契约行为扩展（fail-closed 方向、三构建下无放行变化）。
- **停止条件**：③/⑤/⑥/⑦ 任一轮 Medium+ 在原位重跑未清零 ⇒ 停报；⑦ 1+4 用尽未清零 ⇒ 停报；⑥ ≤3 用尽未 PASS ⇒ 停报；② 升级条款触发须 ADR-067，无授权不得升档。
- **越界点（发现即停报）**：若整改涉及修改准则（DELIVERY_DIRECTIVE v1.99）、门表 `s1-exit`、`schemas/` 与 fixtures（157）、`tools/gates/**` 判据本体、P136/P139 冻结 rig/证据包、CONTRACTS 的 P140 五名闭集句或 R2 兜底句措辞、SECURITY 信任边界、sessbridge，或宣称 S-G1/S-G8 解锁 / Windows 平台等级升级 / identity/closure proven / P135 提升腿解除——一律停报，不得静默越界。
- 本片不宣称 S-G1/S-G8 解锁、不改门表、不宣称 Windows 平台等级升级、不宣称 identity/closure proven、P135 提升腿维持阻断不代执行。

DESIGN: DONE
