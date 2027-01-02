# P149《identity/closure 槽耐久证据方案书》（停点 1 供裁定）

> 口径：全案 `file:line` 仅定位提示、以磁盘原文为准；本片只取证、零 CONTRACTS / 准则 / 门表 / 生产解析器改动；`slot` 行号锚 = `internal/adapters/agent_runner_replay_store_c6_windows.go`。

## A. 结论摘要 + 推荐

在 P148 修订后的 CONTRACTS（C6 五名闭集 + 六槽/requestId + 附件 C 五类槽允许集 + 三要件）下，为 `launch-identity` 与 `terminal-closure` 两记录类各自独立生产 25 轮（5 切点 × N=5 × 2 类 = 50 轮）真实子进程 kill 证据：沿用 P139 体例，落点 `tools/p149-rig/` 四脚本 + `internal/adapters/agent_runner_native_p149_windows_test.go`（`//go:build p149native && windows && c6slot`），**生产解析器 / 判定面 / 默认构建零改动**；复用既有生产槽原语（`createReplaySlotWindows`、`writeReplaySlotNoReplace`、`readReplaySlot`、`inspectReplaySlot`）与既有测试接缝（`replayStorePublishStageHook`、`slotFlushFn`、`slotHeaderWriteFn`），不新增生产接缝。

**核心张力与处置（本片口径）**：
- P148 已把 `launch-identity` / `terminal-closure` 迁入合同层六槽容器，但生产端接线（`PrebuildReplaySlots` 六槽、`RecordLaunchIdentity` / `RecordTerminalClosure` 走槽、resolver 两条证据、六槽 `prebuild-set` 覆盖）属 P150；本片按用户裁定**只取证不接线**。
- 因此证据装置以**生产槽原语直写合同路径**：先在测试内以 `PrebuildReplaySlots` 建立 R/C/L/T 四槽，再用 `createReplaySlotWindows` 在两条合同路径预建 `launch-identity` / `terminal-closure` 槽（合成六槽预建前提）；记录级载荷仍由生产构造器（`NewAgentRunnerLaunchIdentityRecord` / `NewAgentRunnerTerminalClosureRecord`）生成，目标槽写入走生产 `writeReplaySlotNoReplace`，重开读取走生产 `readReplaySlot` 与生产解码器。证据覆盖 = **槽机制 + 合同路径 + 记录级载荷**；不覆盖端点接线、六槽 `prebuild-set` 持久化记录扩展与 resolver 放行（P150 承接）。
- **推荐一句话**：按 P139 形态生产两类各 25 轮独立矩阵，断电恢复不覆盖，**只取证不接线**；证据达标后报告以「在前提 P 下、该装置与统计分辨率内，证据满足 (a)(b)(c)；但生产解析器 / 判定面未接线，identity/closure 仍恒 `unproven`，不宣称任何门解锁」收口，交 P150 接线片消费。

**锚点口径澄清（步骤 0 磁盘实测）**：起跑消息「`publicationDurabilityProductionEvidence` 仍恰好 1 条 R-C 证据」按磁盘现状登记为：c6slot 构建证据集共 **3 条**（恰好 1 条 `request-completion` + 1 条 `launch-intent` + 1 条 `terminal-intent`；`launch-identity` / `terminal-closure` **0 条**）；默认构建恒空集。本片不新增、不删除、不改写任何条目。

## B. 前提 P 与场景矩阵

**前提 P（每记录类独立，冻结入 `premise.json`）**：
- Windows 本机 + 本地固定 NTFS 卷（复用 `probeP134VolumePremise` / `p134VolumePremiseSatisfied` 卷探针口径，要求 `driveType=fixed`、`filesystem=NTFS`、`local=true`）；
- `windows && c6slot` 构建且**生产四槽激活 + rig 以生产 `createReplaySlotWindows` 在合同路径预建两新槽合成六槽前提**（P148 扩展后口径；`prebuild-set.jsonl` 仍为现行四槽格式，六槽预建全集接线属 P150）；
- 注入 = 真实子进程 kill（`os.Process.Kill` = `TerminateProcess`；OS 页缓存保留，**非断电**）；每格 N=5；单主机；探针 0；无 VM / 无网络代理；
- 记录级实测载荷：`launch-identity` 与 `terminal-closure` 各自固定记录模板，本片实测字节数与 SHA-256 冻结入 `premise.json`；**不沿用 P139 L/T 的 632 / 2312 字节口径**；
- `powerLossCovered=false`；不覆盖物理断电、页缓存丢失、其它平台/文件系统、SMB/共享卷、长期保证。

**矩阵（两类各自独立、禁止跨类混算；`dispatched-unknown` = 单槽头已提交 `payloadLen>0`，`absent` = 单槽未提交/空槽，二者均不与 replay-store 级 `unknown-block` 混同）**：

| 切点 | `launch-identity` 槽 25 轮 | `terminal-closure` 槽 25 轮 | 允许集（附件 C 进程 kill 列） |
|---|---|---|---|
| `slot-created` | N=5 | N=5 | `{absent}` |
| `slot-written` | N=5 | N=5 | `{absent}`（payload 已写、头未提交；不判 corruption） |
| `slot-data-synced` | N=5 | N=5 | `{absent}`（flush #1 完成、头未提交） |
| `slot-header-written` | N=5 | N=5 | `{dispatched-unknown}`（头写完成、flush #2 未执行；机制观测格） |
| `slot-header-synced` | N=5 | N=5 | `{dispatched-unknown}`（flush #2 完成；正对照） |

总 50 轮；corruption 不在允许集，一律 fail-closed；每轮先定场景（本片恒为进程 kill）再选允许集，同轮不混用进程 kill 与断电列。**断电恢复不覆盖**：只产出进程 kill 证据，逐句声明非断电安全，不得写「断电安全 / 永久耐久 / 长期保证 / 跨前提普遍耐久」。

**记录类身份与合同路径（冻结、独立复算器钉住）**：
- `launch-identity`：每类固定 `requestId = request-p149-li`；`launchId = launch-request-p149-li`（`launch-<requestId>` 派生且 `ValidID`）；槽路径 = `launches/identity.launch-request-p149-li.jsonl`；目标载荷 = `NewAgentRunnerLaunchIdentityRecord` 产物（绑定固定 launch-intent 记录 `IntentRecordHash`）的 canonical JSON + LF。
- `terminal-closure`：每类固定 `requestId = request-p149-tc`；槽路径 = `terminals/terminal-closure.request-p149-tc.jsonl`；目标载荷 = `NewAgentRunnerTerminalClosureRecord` 产物（绑定固定 terminal-intent 记录 `IntentRecordHash` / `CompletionHash` / 结算键）的 canonical JSON + LF。
- 每类每轮使用同一记录级载荷字节；轮次仅以 `roundId`、独立 store root、PID 区分；两类载荷互异且均大于 16 字节槽头。

## C. 装置形态与落点

- **落点**：`tools/p149-rig/` 四脚本 + `internal/adapters/agent_runner_native_p149_windows_test.go`（`//go:build p149native && windows && c6slot`）；不新增生产文件、不改生产接口。
- **四脚本**（PS 5.1 / pwsh 7.7 双 shell；脚本注释与输出全英文；`.ps1` UTF-8 BOM + LF）：
  1. `Invoke-P149Matrix.ps1`：矩阵驱动；设置 `PROOFRAIL_P149_*` 环境、`try/finally` 恢复；运行 `go test -count=1 -tags "p149native c6slot" -timeout 40m -run '^TestP149NativeDurabilityMatrix$' ./internal/adapters`；校验输出目录；在返回 0 前核验 `premise.json`/`journal.jsonl`/50 轮目录三件/`matrix/{plan,cut,reconcile,verdict}.json` 确已产出（不得仅以 go test 退出码 0 判定，补零匹配负例）；`matrix/run.log` 以独占创建写入。
  2. `Get-P149Verdict.ps1`：独立复算器（不信任 `verdict.json` 自证；双 shell 同判；支持 `-Root`；`corruption` fail-closed；退出码 0 = 结构自洽且三态判定为 `proven` 且无失败，1 = 结构/绑定/重算失败或合法复算得到 `unresolved` / `disproven`——按 P139 先例，仅 `proven` 且无失败 exit 0，`unresolved` / `disproven` 打印判定并 exit 1）。
  3. `New-P149Evidence.ps1`：证据归档（staging + 双向 SHA-256 校验 + 非覆盖发布 + 路径安全；不覆盖既有冻结证据）。
  4. `Test-P149Rig.ps1`：装置自测（正例 + 负例 + 变异；双 shell 同判；不写仓库正式工件）。
- **native 测试（Go）**：
  - `TestP149NativeDurabilityHelper`：子进程 helper（由父进程以同一 test binary 带环境变量启动）。
  - `TestP149NativeDurabilityMatrix`：父进程 50 轮矩阵 + 独立复算 + 钉住断言。
  - `TestP149VerdictStateRules`：三态判定规则与结构/绑定/允许集/门/机制反例（对齐 PS 复算器）。
  - `TestP149MechanismDegradeFlushNotExecuted`：降级臂（跳过 flush #2）证明机制令牌缺失时 C 不成立。
  - `TestP149ReopenPrecheckRejectsMissingPrebuild`：重开预检缺件（五/六槽或 `prebuild-set` 缺失）拒绝，不得先补建后记一致。
  - 直接入口安全：`TestP149NativeDurabilityMatrix` 对输出路径做组件级 reparse 拒绝、输出目录必须为新建或空（任何既有条目即拒绝且不改原件）、证据文件独占创建；降级臂在独立 helper 进程内注入 flush #2 失败并断言缺令牌轮不能通过证据复算。
- **子进程 helper 流程**（环境前缀 `PROOFRAIL_P149_`：`HELPER=1` / `CLASS` / `STAGE` / `ROOT` / `MARKER` / `ROUND` / `REQUEST_ID` / `OUT` / `ROUNDS=5`）：
  1. 入口启动 2 分钟 bounded self-exit 守卫（防漏杀孤儿 helper；与 30s 父超时分离）；校验 `ROUNDS=5`、`CLASS` 与 `STAGE` 闭集。
  2. `newAgentRunnerReplayStoreAt(root)` 真实构造；`store.PrebuildReplaySlots([]string{requestID})` 建立 R/C/L/T 四槽并激活 store；断言 R/C、launch-intent、terminal-intent durability 为 `proven`（前提 P 满足），`LaunchIdentityPublicationDurability()` / `TerminalClosurePublicationDurability()` 恒 `unproven`（生产门禁零改动）。
  3. 以 `store.launchIdentityPath(launchId)` / `store.terminalClosurePath(requestID)` 取合同路径；用生产 `createReplaySlotWindows` 分别建立两新槽（已存在则按 no-replace 拒绝）；目标槽创建原语成功返回后立即追加机制令牌 `slot-create-executed`（仅目标槽；创建失败即 fatal 且不产令牌）；校验六槽文件均为常规文件、槽头合法（16B 或合法已提交）；合成「六槽预建完成」前提。
  4. 播种前置记录：`RecordRequest` 建立 R；`launch-identity` 类调用 `RecordLaunchReceipt` 完整发布 L 槽（固定 `launchReceiptRecordFor`）；`terminal-closure` 类调用 `RecordTerminalIntent` 完整发布 T 槽（固定 `terminalIntentRecordFor`）。前置记录发布阶段不进入目标轨迹（钩子按目标路径过滤）。
  5. 构造目标载荷：`launch-identity` 用 `launchIdentityRecordFor(t, receipt)`；`terminal-closure` 用 `terminalClosureRecordFor(t, intent)`；均经 `evidence.EncodeCanonical` + `\n`；断言与生产 wire 字节（与 `launchWire` 同构的 canonical JSON + LF）逐字节相同、两类载荷互异且长度 > 16；将两份载荷归档为 `payload/launch-identity.bin` 与 `payload/terminal-closure.bin` 作为独立复算夹具。
  6. 安装既有测试接缝：`mechanisms` 以目标槽创建成功后追加的 `slot-create-executed` 起始；`slotHeaderWriteFn` 实际写头成功后追加 `header-write-executed`；`slotFlushFn` 实际 `FlushFileBuffers` 成功后按调用序追加 `flush-1-executed` / `flush-2-executed`；`replayStorePublishStageHook` 仅对目标路径累积 `trace`，到达目标 stage 后原子写 `marker.json`（含 trace / mechanisms / pid / roundId / class / stage / cut / cutAt）并阻塞待父进程 kill（裸 `time.Sleep`，不触发 runtime deadlock 检测）。
  7. 调用生产 `writeReplaySlotNoReplace(targetPath, targetPayload)`；正常返回即视为未命中目标切点（父进程记失败；该轮无效，不得计入有效轮）。
  8. 父进程轮询 marker → `Process.Kill()`（`TerminateProcess`）→ 回收子进程 → 读取 marker → 重开 store：先预检 `prebuild-set.jsonl` 与六槽存在且为常规文件并记录 size/SHA-256 → 调 `PrebuildReplaySlots` 复验四槽且不得改写六槽/集合 → 用生产 `readReplaySlot` 与生产解码器分类目标槽 → 用生产 `LaunchReceipt()` / `TerminalIntent()`（c6slot 下走槽读取）回读播种的前置 L/T 槽并记录其 `recordHash` → 复制原始 `slot.bin` 至 `rounds/<roundId>/slot.bin`、写 `round.json`、追加 `journal.jsonl`（含 `prev` 链）。不得用 plain `LaunchIdentity()` / `TerminalClosure()` 读槽文件（plain 读路径会把 16B 头+payload 当 JSONL 读并报 corruption）。
- **round 观测字段**：`reopen` 记 `prebuildSetConsistent`（生产四槽预建集合一致且复验零变化）、`sixSlotPrebuildComplete`（两新槽存在、槽头合法、复验零变化）、`prerequisiteIntentPresent`、`prerequisiteIntentRecordHash`、`state`（`absent`/`dispatched-unknown`/`corruption`）、`found`、`decodeOk`、`corruption`；`round.json` 另记 `class`/`stage`/`cut`/`roundIndex`/`requestId`/`pid`/`killed`/`exitCode`/`markerSha256`/`slotSize`/`slotSha256`/`headerMagicOk`/`headerPayloadLen`/`error`/`killError`/`reapError` 等。
- **不污染 P139**：新目录、新环境变量前缀、新 build tag；P134/P136/P139 rig 与冻结证据零改动。

## D. 允许集逐轮复算器

`Get-P149Verdict.ps1`（与 Go 复算器同构；独立于 `verdict.json`）：
1. 根形状/键集/类型严格校验：`premise.json`、`matrix/plan.json`、`rounds/*/round.json`、`marker.json`、`slot.bin`、`journal.jsonl`；拒绝 null/数组/标量根、键名大小写漂移、字段类型错、缺件；Go 端对 premise/round/marker/journal 原始 JSON 先以 `evidence.Canonicalize` 做重复键/UTF-8/尾随数据严格校验再解 map（补重复键负例）；`ConvertFrom-Json` 重复键限制与 PS 版本支持矩阵在脚本头登记（Go 为严格权威）。
2. 前提校验：`schema=proofrail.p149.premise.v1`；`platform=windows`；`premise=windows-local-ntfs-fixed-c6slot-process-kill-identity-closure`；`buildTags=["p149native","c6slot"]`；卷 `fixed/NTFS/local=true`；`injection=process-kill`；`powerLossCovered=false`；`roundsPerCell=5`；`classes=["launch-identity","terminal-closure"]`；`stages` 恰为五切点；`prebuildShape=six-slot-contract-prebuild-rig`；`productionWiring=not-wired-evidence-only`；两类载荷字节数 / SHA-256 与 `payload/*.bin` 夹具及磁盘实测一致且互异、均 > 16；并以脚本内固定基线（390/519 B、SHA-256 `80e573c7…` / `a2a83c10…` 与三条记录 hash `94675461…` / `f3f736a3…` / `f3e0ab26…`）锚定 premise 与夹具，禁止仅包内自洽而偏离基线；`launchIdentityIntentRecordHash` / `terminalClosureIntentRecordHash` / `terminalClosureCompletionHash` 与固定播种记录一致。
3. 计划校验：恰 50 条，顺序 = 类 × 五切点 × 1..5；`roundId`/`class`/`stage`/`index` 精确匹配；`requestId` 按类固定；`launchId` = `launch-<requestId>` 且 `ValidID`；禁止跨类。
4. 逐轮复算（不读 round 自报状态作为真值）：
   - 直接解析 `slot.bin`：头 magic `PRSLOT1\0`、payloadLen uint64 LE、总长、payload 严格 UTF-8/JSON 对象、类特定字段（identity：`launchId/requestId/recordHash`；closure：`requestId/recordHash`）与 `payload/*.bin` 夹具及 premise 的字节/SHA-256 精确匹配；坏 magic/长度/JSON/绑定 ⇒ **corruption（fail-closed）**；
   - 计算 state：`absent`（16B 空槽或 payload 尾 + payloadLen=0）、`dispatched-unknown`（payloadLen>0 且总长精确）、否则 `corruption`；round 状态闭集仅 `absent`/`dispatched-unknown`/`corruption`；
   - **orphan 口径**：orphan 仅定义为「目标槽已提交（payloadLen>0 且 payload 解码成功）但其绑定的播种前置 L/T 记录缺失或 `intentRecordHash` 与 `round.reopen.prerequisiteIntentRecordHash` / premise 固定值不一致」的跨记录缺口；前置布尔/字符串字段为 null 或类型非法时仅记结构错误、不计 orphan（Go 端须保留字段有效性，不得以零值计 orphan）；一类真 orphan 只使本类失效并阻止全局 `proven`，不压掉另一类有效反例（corruption 仍全局覆盖）；rig 恒播种前置 L/T 记录，故期望 `orphans=0`；解码/绑定失败一律只计 corruption，不计 orphan；
   - 逐轮核对 stage 允许集（`slot-created`/`slot-written`/`slot-data-synced` ⇒ `absent`；`slot-header-written`/`slot-header-synced` ⇒ `dispatched-unknown`）；越集不判 corruption 但使 requirement A / 结构有效失败；
   - 交叉绑定：`round.reopen` 与原始分类一致；`prebuildSetConsistent=true`；`sixSlotPrebuildComplete=true`；`reopen.prerequisiteIntentPresent=true`；`reopen.prerequisiteIntentRecordHash` 与 premise 固定值一致；目标 payload 的 `intentRecordHash`（closure 另含 `completionHash`）与之交叉一致；`round.headerMagicOk` / `headerPayloadLen` / `slotSize` / `slotSha256` / `markerSha256` 与原始字节一致；`marker.pid == round.pid`；`killed=true`；`exitCode≠0`；`error/killError/reapError` 空；trace 为五切点前缀且止于 `cut`；mechanisms 等于该切点期望令牌；`journal` 50 条、`seq` 连续、`prev` 链全成立、逐轮 marker/slot/round SHA-256 绑定。
5. 区分力门与机制计数：按类计算 neg/pos/mech；门按类独立成立，再合并全局；禁止跨类合并。
6. 三态判定（照 CONTRACTS 既有句）：结构有效类存在可归属反例 ⇒ `disproven`；任一 corruption 覆盖全部 ⇒ `unresolved`（fail-closed）；两类结构有效且 (a)(b)(c) 全真 + 门成立 + 全局干净 ⇒ `proven`；其余 ⇒ `unresolved`（只表未建立主张，不读作不耐久/证伪）。最后才与 `matrix/verdict.json` 语义字段比对，不一致即 FAIL。PS 输出须区分「已复算为 `unresolved`」与「输入不足、无法复算」：前者保留失败诊断与 exit 1 并打印 `VERDICT unresolved`，后者打印 `VERDICT: FAIL (n failures)` 并 exit 1。
7. 双 shell 输出一致：PS 5.1 与 pwsh 7.7.1 均输出同一规范摘要行（`classes=..., A/B/C=..., neg=20/20, pos=10/10, mech=5/5+5/5, corruption=0, orphans=0, journalBindings=50, gate=true, totalRounds=50, premiseSatisfied=true, VERDICT proven|unresolved|disproven`）。
8. `Test-P149Rig.ps1` 负例/变异清单：premise 篡改、载荷字节/SHA 篡改、`launchId`/`requestId` 绑定错配、journal 摘要/链失配、reconcile 计数篡改、越集状态、缺轮/多轮、null/数组根、键名大小写、字段类型、trace 缺段、mechanism 令牌缺失/乱序、`sixSlotPrebuildComplete=false`、空 `reopen.state`、前置绑定缺口（orphan）、corruption、可归属反例（应判 disproven）；双 shell 均通过。

## E. 区分力门

同装置（同一 rig / host / store 构造路径）、同写入器（`writeReplaySlotNoReplace`）、同记录级载荷：
- **负对照**：`slot-written` + `slot-data-synced` × 2 类 × 5 = **20 轮**，必须全部 `absent`（≥1 次丢失且全丢失；同时钉住中间态冻结为 `absent` 不判 corruption）；按类 10/10。
- **正对照**：`slot-header-synced` × 2 类 × 5 = **10 轮**，必须全部 `dispatched-unknown`；按类 5/5。
- 判定式：每类 `neg 10/10 ∧ pos 5/5` ⇒ 该类门成立；两类均成立 ⇒ `discriminationGate=true`。门不成立 ⇒ 该类封顶 `unresolved`（顶层按三态规则取 `unresolved`）。`slot-created`（平凡 absent）与 `slot-header-written`（kill 下观察态与 synced 等价，机制证据只由轨迹给出）不入门。
- 门按记录类独立成立，不改变逐格允许集判定；不得以一类门成立替代另一类。

## F. 机制证据

机制 = 槽创建原语成功（`slot-create-executed`）+ 槽内头标志提交（`payloadLen 0→len`）+ 两次数据/flush 步骤；`writeReplaySlotNoReplace` 顺序报告 `slot-created` → `slot-written` → `slot-data-synced` → `slot-header-written` → `slot-header-synced`。机制证据**只由 marker trace 与实际令牌给出**，绝不读 kill 后最终状态（`slot-header-written` 与 `slot-header-synced` 在页缓存保留下最终态同为 `dispatched-unknown`）。

| 切点 | 期望 trace 前缀 | 期望实际令牌（顺序） |
|---|---|---|
| `slot-created` | 止于 `slot-created` | `[slot-create-executed]` |
| `slot-written` | 止于 `slot-written` | `[slot-create-executed]` |
| `slot-data-synced` | 止于 `slot-data-synced` | `[slot-create-executed, flush-1-executed]` |
| `slot-header-written` | 止于 `slot-header-written` | `[slot-create-executed, flush-1-executed, header-write-executed]` |
| `slot-header-synced` | 止于 `slot-header-synced` | `[slot-create-executed, flush-1-executed, header-write-executed, flush-2-executed]` |

- 令牌只在真实系统操作成功后追加（`createReplaySlotWindows` / `FlushFileBuffers` / 头写成功）；错误返回不追加令牌，且不得从 trace 补造槽创建令牌。
- per class `mechanismHeaderWritten=5`（header-written 轮的 trace+令牌命中）与 `mechanismHeaderSynced=5`（header-synced 轮的 trace+令牌命中）；任一不足 ⇒ (c) 不成立。
- 降级臂（默认不参与主矩阵）：`slotFlushFn` 在 flush #2 返回错误（模拟 flush 失败）⇒ 轨迹止于 `slot-header-written`、缺少 `flush-2-executed` ⇒ 该臂不得兑现机制证据（verdict 保持 `unresolved`），仅证明机制令牌在把关；运行于 helper 进程内，生产恒 nil。

## G. 三要件汇总与判定

| 要件 | `launch-identity` 槽读数要求 | `terminal-closure` 槽读数要求 |
|---|---|---|
| (a) 可复现注入/对照 | 25/25 轮全落允许集、corruption=0、orphans=0、六槽预建完成且预建集合一致、journal 25/25 绑定、载荷精确匹配 | 同左 25 轮 |
| (b) 区分力门 | 负 10/10 absent ∧ 正 5/5 dispatched-unknown | 同左 |
| (c) 机制证据 | `mechanismHeaderWritten=5` ∧ `mechanismHeaderSynced=5`（trace+令牌完整） | 同左 |

- 判定单元 = 每（平台 × 前提 × 记录类）独立；两类各自判定，**禁止跨类合并/外推**；R/C 与 L/T 既有证据、P136 plain-link 五十轮证据均**不折抵**本片两类证据。
- **proven**（仅证据级）= (a)∧(b)∧(c)∧无结构缺陷∧无可归属反例∧全局干净；结论句式限「在前提 P 下、该装置与统计分辨率内未观测到反例，且机制确已执行，且装置具备区分力」。
- **unresolved** = 任一要件缺失或结构缺陷或 corruption；只表未能建立主张，不得读作「不耐久」或「已被证伪」。
- **disproven** = 可归属反例（`slot-header-written` / `slot-header-synced` 阶段命中、机制确已执行，但重开观测为 `absent`）；corruption 一律 fail-closed，且不作为 disproven 反例。
- 统计分辨率照录：独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 **45.1%**；不得跨格或跨类合并外推。
- 禁止句式：断电安全、永久耐久、长期保证、跨前提普遍耐久、生产 identity/closure `proven`、S-G1/S-G8 解锁、平台等级升级。

## H. 只取证不接线边界与 P150 交接

- **硬边界**：`docs/CONTRACTS{,_EN}.md`、准则 v1.100、门表 `docs/validation/s1-exit{,_EN}.md`、`internal/**` 生产代码（仅新增 `*_p149_windows_test.go`）、schemas（38）、fixtures（17）、`tools/gates/**` 判据本体零改动；`publicationDurabilityProductionEvidence` 仍 3 条（R-C / launch-intent / terminal-intent），identity/closure 0 条；默认构建证据集恒空；`RecordLaunchIdentity` / `RecordTerminalClosure` 生产路径与拒绝串逐字不变；identity/closure 恒 `unproven`。
- **生产预建器零改动**：`PrebuildReplaySlots` 仍只验证/建立四槽，`prebuild-set.jsonl` 格式不变；本片装置的两新槽由生产 `createReplaySlotWindows` 直接预建，属 rig 侧六槽前提，不是生产六槽预建全集实现。
- **P150（不启动）**：`S2-IDENTITY-CLOSURE-WIRING` 承接六槽预建全集 + `prebuild-set` 覆盖/重开核验 + `RecordLaunchIdentity` / `RecordTerminalClosure` 槽发布与读取分派 + `loadLaunchIdentitySlot` 的 `launchId` 校验对齐 + resolver 两条证据（仅当本片证据经用户裁定接受）+ RA-2 旧 plain 文件槽化迁移口径 + `runtime_agent.go:148→:181` 陈旧引用修正；须独立切片与用户点名。
- **边界如实声明**：本片证据覆盖槽机制、合同路径与记录级载荷；不证明 P150 端点接线、六槽预建集合持久化或 resolver 放行。报告口径必须同时写明该范围边界与「生产 identity/closure 恒 `unproven`」。

## I. 后续链节登记（照录、不启动）

- P150 `S2-IDENTITY-CLOSURE-WIRING`（解析器接线片，含 RA-2 / 陈旧引用；本片只登记不执行）；
- P151 `S2-SG8-REVALIDATION-4`（S-G8 复验；本片不启动）；
- P152 `S2-SG1-REASSESSMENT-2`（S-G1 重评；本片不启动）；
- v128 快照按 §13.3.2「每 2 片」预计 P150 闭环后触发，须用户点名；本片不动 DOCUMENTATION_PLAN 指针。

## J. 测试与验证矩阵

- 新增：`internal/adapters/agent_runner_native_p149_windows_test.go`（`p149native && windows && c6slot`；helper + 矩阵 + 状态规则 + 降级臂 + 重开预检）；`tools/p149-rig/` 四脚本；证据包；报告对 `docs/validation/p149-s2-identity-closure-evidence{,_EN}.md`；台账 / DEV_PLAN P1.9 / ADR-075（按需）。
- 本地跑：`go test -count=1 -tags "p149native c6slot" -timeout 40m -run '^TestP149NativeDurabilityMatrix$' ./internal/adapters`；聚焦状态/降级/预检测试；默认 `go test -count=1 ./...`；c6slot 构建面回归（含 P134/P139 既有测试，`-timeout 30m`）；gofmt / build / vet / `GOOS=linux go vet`；`node tools/contracts` / `node --test` 4/4；`node tools/gates/gate.js --selftest` 849/849；三作用域门禁。
- 双 shell：`Invoke-P149Matrix.ps1` / `Get-P149Verdict.ps1` / `Test-P149Rig.ps1` 在 PS 5.1 与 pwsh 7.7.1 各跑；输出一致。
- 归档：50 轮 ×3 件 + premise + journal + `matrix/{plan,cut,reconcile,verdict}.json` + `matrix/run.log` + `payload/launch-identity.bin` + `payload/terminal-closure.bin` = **159 件规范证据载荷**（157 轮次/matrix 件 + 2 载荷夹具），加过程/审查/门禁/回执件；`MANIFEST.md` + `SHA256SUMS.txt` 同轮；归档逐件 SHA-256 一致；证据树编码归一。
- CI：p149native 不入 CI（先例）；CI ubuntu 腿补真实测试 / Race 腿；推送后观察，不代执行。

## K. 风险与开放问题

- **Critical**：无（P148 已解决协议覆盖边界；本片零生产/契约改动）。
- **High**：统计分辨率（N=5、单格 0/5 的 95% 单侧上界约 45.1%；结论必须限「该前提下、该装置与统计分辨率内」）；非断电（killed 注入 ≠ 断电安全）；证据包自证（Go + PS 双语言 + 逐件 SHA-256 + 外部锚点声明）。
- **Medium**：rig 侧六槽预建（生产 `prebuild-set` 未覆盖两新槽，P150 必须接线；本片证据不覆盖端点接线——属已授权范围边界，停点 1 请确认接受）；kill 时序竞态（marker 到 kill 窗口；无 marker 轮作废重跑，不计有效轮）；native 测试不进 CI（仅本机 Windows）；测试时长与 PowerShell 子测慢（`-timeout 40m` 口径）；如实现触发 gopls 告警，按先例本机 gitignored `.vscode/settings.json` 加 `p149native` buildFlags。
- **Low**：载荷字节/ SHA 实测冻结（禁沿用 P139 632/2312）；PS `ConvertFrom-Json` 重复键限制（Go 严格权威）；编码 / 双语 / G4b / G6-4 门禁；PSScriptAnalyzer 零告警。

## L. 停点 1 五项候选（推荐 + 风险，不代裁）

| 项 | 推荐 | 风险 |
|---|---|---|
| a 证据方案书 | 采纳本方案：50 轮独立矩阵 + 三要件 + 区分力门 + 机制证据 + 载荷实测冻结 + 独立复算器；只取证不接线（停点 1 明确确认接受 rig 侧六槽预建边界：生产四槽 + rig 两新槽，P150 端点接线）；⑦ 锁定复核 = Sol Max 1+4 + Neon Extra High 交叉 1（双腿同环，不重开）；盲审 §7.7 判定 = 必抽 1（停机 + 身份触发词；Codex 常规档、⑦ 前、不附清单、另计 +1） | 低（范围边界已披露；无契约冲突） |
| b 双语等价与守恒计划 | 报告对镜像 + rig 脚本/注释全英文 + G4b/G6-4 规避 + 载荷 SHA-256 基线 + 台账/DEV_PLAN/ADR 双语镜像 | 低 |
| c 波及面与文档同步清单 | §七全清单 + ADR-075 预登记位 + 严格零生产/契约/门表/schemas/fixtures/判据本体改动 | 低 |
| d 环境确认 | Windows 本机、真实子进程 kill 矩阵本机执行、不开 VM/代理、探针 0；提升腿不执行 | 低 |
| e 轮次确认 | ① V4 Pro 1+1；② Flash 必派 + 升级条款；③ Flash 必派 ≥1（G7-g）；⑤ V4 Pro 1+1；⑥ MAI ≤3；盲审必抽 1；⑦ Sol Max 1+4 字面满额 + Neon 交叉 1；⑧ Flash 实派；GLM ×3 实派；探针 0；全档不加轮（② 升级条款唯一例外且须 ADR-075 登记） | 低（⑦ 深水轮按收窄规则收敛） |

## M. 零改动清单

`docs/CONTRACTS{,_EN}.md`；`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.100）；门表 `docs/validation/s1-exit{,_EN}.md`；`tools/gates/**` 判据本体；`internal/**` 生产代码（除 `agent_runner_native_p149_windows_test.go`）；schemas（38）；fixtures（17）；P36 与 v127 及更早快照（冻结）；P125–P148 报告对与证据包（冻结不追改）；P134/P136/P139 rig 与冻结证据；README；DOCUMENTATION_PLAN{,_EN}；S1_SUPPORT_MATRIX / RELEASE_NOTES；sessbridge；`tmp/P135-S2-REAL-DISPATCH-PILOT/` 与 `tmp/P133-S2-BYOK-ACL-ADMISSION/`（只读复用）；`.github`。

## N. 可机械核验验收断言（硬要求）

- **A-1 零越界**：`git diff --name-only HEAD` 与工作区状态证明生产代码（除新增 `*_p149_windows_test.go`）、CONTRACTS、准则 v1.100、门表、schemas、fixtures、`tools/gates/**`、P134/P136/P139 rig/冻结证据、P125–P148 证据包零改动；`publicationDurabilityProductionEvidence` 仍 3 条（R-C / launch-intent / terminal-intent），identity/closure 0 条；默认构建证据集空；identity/closure 恒 `unproven`；拒绝串逐字不变。
- **A-2 矩阵**：50 轮 = 2 类 × 5 切点 × N=5；`plan.json` 恰 50 条且顺序/roundId/class/stage/index 精确；`journal.jsonl` 50 条且 seq 连续、prev 链 50/50；两类独立，无跨类合并。
- **A-3 允许集与结构**：每轮状态 ∈ 允许集（前 3 切点 `absent`、后 2 切点 `dispatched-unknown`）；corruption=0、orphans=0（orphans 仅指前置绑定缺口；解码/绑定失败归 corruption）；`prebuildSetConsistent=true` 且 `sixSlotPrebuildComplete=true`；`prerequisiteIntentPresent=true` 且交叉绑定一致；载荷精确匹配 premise 与 payload 夹具；`killed=true`、exitCode≠0、错误字段空、PID 绑定一致。
- **A-4 区分力门**：每类 neg 10/10 absent、pos 5/5 dispatched-unknown；全局 20/20 与 10/10；`discriminationGate=true`。
- **A-5 机制证据**：每类 `mechanismHeaderWritten=5`、`mechanismHeaderSynced=5`；trace 精确前缀、令牌顺序精确；降级臂跳过 flush #2 时 C 不成立（不兑现 proven）。
- **A-6 载荷冻结**：`premise.json` 含两类实测 `payloadBytes` 与 `payloadSha256`、`launchIdentityIntentRecordHash` / `terminalClosureIntentRecordHash` / `terminalClosureCompletionHash`；`payload/launch-identity.bin` / `payload/terminal-closure.bin` 与生产 wire 字节一致；每轮已提交槽 payload 与夹具逐字节/摘要一致；两类载荷互异且 > 16B；不沿用 P139 632/2312。
- **A-7 独立复算**：`Get-P149Verdict.ps1` 不读 verdict 自证；PS 5.1 与 pwsh 7.7.1 输出一致（`VERDICT proven`，证据级）；`Test-P149Rig.ps1` 正例 + 负例全过；corruption fail-closed。
- **A-8 归档**：证据包 159 件规范载荷（157 轮次/matrix 件 + 2 载荷夹具；另加过程/审查/门禁/回执件）；`MANIFEST.md` ≡ `SHA256SUMS.txt` ≡ 包内载荷；逐件 SHA-256 一致；编码：`.md` BOM+LF、`.json`/`.txt`/`.go` 无 BOM+LF；全证据树 CR=0。
- **A-9 门禁**：三作用域 `TOTAL_FAIL=0`；`SELFTEST: PASS 849/849`；gofmt/build/vet/`GOOS=linux go vet`/`go test -count=1 ./...` 全绿；contracts 4/4；双语六形状 + numstat 对称；G4b `unknown=[]`；G6-4 零命中；冻结件 SHA-256 恒等。
- **A-10 收口与登记**：报告对 `docs/validation/p149-s2-identity-closure-evidence{,_EN}.md`（双语镜像，含 §12 回填槽）；台账 P149 段 / 解锁链段注记 / DEV_PLAN P1.9 / ADR-075（按需）齐备；停于 ⑩ 报授权，未 commit / 未 push（仅 origin SSH；绝不 gitee）；探针 0。

## O. 证据包与归档计划

`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`：`00-briefing.md`、`freedom-list.md`（固定路径副本 `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE-freedom-list.md`）、`input-list.md`、`00-step0/`、`01-plan/`、`02-stop1/`、`03-verify/`、`04-reviews/`、`05-gates/`、`06-dispatch-receipts/`、`06-glm/`、`05-evidence/`（premise.json + journal.jsonl + rounds/<roundId>/{round.json,marker.json,slot.bin} + `matrix/{plan,cut,reconcile,verdict}.json` + `matrix/run.log` + `payload/launch-identity.bin` + `payload/terminal-closure.bin`）、`MANIFEST.md`、`SHA256SUMS.txt`。临时件 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 在 ⑧c 清理并二次回读；`tmp` 顶层保留 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/`、`P133-S2-BYOK-ACL-ADMISSION/`。

## P. 结论

本方案满足起跑消息「〇 目标 ①」与「六 执行要点」：两类独立 50 轮矩阵、三要件 (a)(b)(c) 映射、区分力门负/正对照、机制证据（marker trace + 实际令牌）、载荷本片实测冻结、premise 冻结、45.1% 统计分辨率照录、独立复算器设计、只取证不接线与 P150 交接。**停点 1 已裁定（2027-01-02）采纳本方案；① r2 复核结论 `DESIGN: OK`；⑦ r1 发现的方案书同步修订（§C.1/C.2/C.6、§D.1/2/4/6、§F）已落入本件。本方案作为 ② 实现与 ⑦ r2 复审依据。**
