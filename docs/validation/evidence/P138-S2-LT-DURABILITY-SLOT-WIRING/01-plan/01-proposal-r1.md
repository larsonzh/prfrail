# P138 实现方案书（r1）

> 切片：S2-LT-DURABILITY-SLOT-WIRING · 实现类 · 高风险 · ① 架构方案（只读研究，未写盘）。行号锚仅为定位提示，以磁盘原文为准。契约基准 = P137 修订后 `docs/CONTRACTS.md` C6 判定路径（:243/:245/:247/:257/:263/:310）；本片零契约改动。

## 1 接线点映射

**`internal/adapters/agent_runner_replay_store.go`（共享层，唯一新增面）**
- :249–255 hook 块：新增两读 hook `replayStoreSlotReadLaunchHook func(path, requestID string) (AgentRunnerLaunchReceiptRecord, bool, error)`、`replayStoreSlotReadTerminalHook func(path, requestID string) (AgentRunnerTerminalIntentRecord, bool, error)`（声明；赋值在 c6 文件，与 R/C 同构）。注释改 "three hooks"/"R/C"→"five hooks"/"R/C 与 L/T"。
- 新增两 store 级读分派（镜像 :749/:759）：`readLaunchIntentLocked` / `readTerminalIntentLocked`，三条件 `replayStoreSlotEnabled && store.slotsActive && hook != nil` → hook，否则回落 seam 变量 `replayStoreLoadLaunchReceipt` / `replayStoreLoadTerminalIntent`（:133/:135）——回落变量保 `agent_runner_launch_receipt_test.go:445/:486` 的 patch 兼容。
- :968 `publishReplayRCNoReplace` 不动；抽公共体 `publishReplaySlotOrPlain(path, record)`，新增 `publishReplayLTNoReplace` 走同一体（三条件 + hook；payload = canonical JSON + `'\n'`，与 `writeReplayRecordNoReplace` 逐字节一致）。:994 注释 "R/C-only by contract" 改为 R/C 与 L/T intent，identity/closure 禁迁。
- 零改动：`PublicationDurabilityFor` :103、`resolvePublicationDurability` :110–127（证据集零增填）、`PrebuildReplaySlots` :473–477。

**`internal/adapters/agent_runner_replay_store_c6_windows.go`（//go:build windows）**
- init :97–105 补 `replayStoreSlotReadLaunchHook = loadLaunchIntentSlot`、`replayStoreSlotReadTerminalHook = loadTerminalIntentSlot`。
- 新增 `loadLaunchIntentSlot`/`loadTerminalIntentSlot`，镜像 :231–263：`readReplaySlot`（:212 空槽/中间态 absent）→ `DecodeAgentRunnerLaunchReceiptRecord`/`DecodeAgentRunnerTerminalIntentRecord` → requestId 匹配；corruption 措辞与 plain 加载器逐字一致（"launch receipt decode failed"、"launch receipt requestId mismatch on disk (want %s, got %s)"；terminal 同构）。校验顺序沿用 `classifyReplaySlotFile` :306（magic→长度类→bound）→ `inspectReplaySlot` :267（严格 JSON）。原语/16B 头 :44/:419 零改动。

**`internal/adapters/agent_runner_replay_store_c6_enable.go`**
- `replayPrebuildSlotPaths` :194–205：追加 `launchReceiptPath(requestID)`、`terminalIntentPath(requestID)`，canonical 顺序固定 R、C、L、T。`firstReplayPrebuild` :215 / `verifyReplayPrebuildSetSlots` :237 循环自然覆盖，无控制流改动。
- `activateReplaySlotsLocked` :100–111 **零改动**：只动 `publicationDurability`，绝不触碰 `launchPublicationDurability`/`terminalPublicationDurability`（:306–308 字段，:418–458 accessor 恒 unproven）。

**`internal/adapters/agent_runner_replay_store_launches.go`**
- `RecordLaunchReceipt` :28–120：:44 与碰撞环 :112 的读 → `store.readLaunchIntentLocked`；:102 写 → `store.publishReplayLTNoReplace`。门禁顺序不动（先读已存在零写 → :91–93 durability gate 在写前；拒绝串 `%w: launch receipt publication` 逐字不变）。
- `LaunchReceipt` :123–143 读 → dispatch。`RecordLaunchIdentity` :146–236 仅 intent 读 :167 → dispatch；identity 写/读保持 `writeReplayRecordNoReplace`/`replayStoreLoadLaunchIdentity`（禁迁）。`LaunchIdentity` :238 零改动。

**`internal/adapters/agent_runner_replay_store_terminals.go`**
- `RecordTerminalIntent` :24–131：:44/:126 读 → `store.readTerminalIntentLocked`；:108 写 → `store.publishReplayLTNoReplace`；gate :93–95 与 `%w: terminal intent publication` 逐字不变。`TerminalIntent` :134–156 读 → dispatch。`RecordTerminalClosure` :159–250 仅 intent 读 :176 → dispatch；closure 写/读不动。`TerminalClosure` :252 零改动。

**零改动**：`agent_runner_terminal_publisher.go`（全部经 store 方法，:108/:112/:140/:150/:186/:191…）、`agent_runner_replay_dispatcher.go`（:299/:336 走 store）、`agent_runner_replay_root.go`（bootstrap :84–85、`verifyPathSafetyLocked` :208、:529 已含 launches/terminals）、`runtime_agent.go:368` 调用点（签名不变；:361 注释可选改 "R/C/L/T"）、`c6_windows_create.go`、`c6_evidence.go`（仍仅 1 条 R/C 证据）。所有调用点持 store.mu，锁序 store.mu→槽文件锁不变（hook 内部取槽锁，与 R/C 同）。

## 2 预建全集扩展形态（F-4）

**推荐：保持 7 字段、requestIds 派生 4 槽，不升 schemaVersion。**
- `prebuild-set.jsonl` 字段形态不变（Kind/SchemaVersion/RunID/CreatedAt/Count/RequestIDs/RecordHash，`c6_enable.go:47–70`）。槽集合是 requestIds 的确定性函数（每 ID 恰 4 路径公式固定），显式 `slots` 字段会制造与 requestIds 的第二真值源（双源漂移风险）且无增量信息。
- schemaVersion 维持 `"1"`：字段形态未变；升级为 `"2"` 仅换得"schemaVersion is unknown"诊断（同样 corruption fail-closed），却引入双版本历史，收益不抵成本。
- **旧版仅含 R/C 的已存在 prebuild-set**：新二进制重开该 root 时 `verifyReplayPrebuildSetSlots` 按 4 槽核验，L/T 槽缺失 → `replayStoreCorruption("declared prebuilt slot is missing")` fail-closed。此为契约既有口径（"分配记录已持久化而槽缺失 = corruption"）直接推论且正确——补建即违反"永不重建"。现实风险≈0（run 级 store-local 记录，跨二进制重开旧 run root 非正常生命周期）。登记为已知边界，不写迁移代码。
- 空 L/T 槽（payloadLen 恒 0）→ `classifyReplaySlotFile` Empty → absent 不判 corruption（:318–336），零新增代码。
- fail-closed / 计划漂移 / 丢失降级语义全部沿用（`c6_enable.go:118–149` 实现零改动）。
- 既有测试影响：`TestC6PrebuildSetRecordFieldsAreExact`（`c6_windows_test.go:733`）7 键断言不动；`TestC6PrebuildCreatesFullSetAndIsIdempotent` :605（用 `c6SlotPaths` 2 槽 helper）扩展为 4 槽断言；:819 缺失槽测试 2 臂→4 臂；:668 创建失败注入补 L/T 臂；:848 目录删除列表补 launches/terminals；:911/:944/:877 语义不变仅槽数变化，不改。

## 3 读取分派与 F-7 共存储边界

- 激活判定 = 三条件（构建位 `replayStoreSlotEnabled` + 本 store `slotsActive` + hook 非 nil），与 R/C 同口径（:233–244）。
- 精确路径分派：仅 intent 路径走槽读；identity/closure 恒走普通加载器。所有路径由 `pathForRequestID`（:866–881）+ 类型化前缀唯一生成（`launchReceiptPath` "launches/intent."、`launchIdentityPath` "launches/identity."、`terminalIntentPath` "terminals/terminal-intent."、`terminalClosurePath` "terminals/terminal-closure."），**无目录扫描、无通配**——同目录混存天然无歧义。
- 槽头校验顺序沿用：magic→长度类→payloadLen bound→严格 JSON（`inspectReplaySlot`）→record 级 decode→requestId；空槽/未提交中间态 absent；其余 = corruption。
- 发布 payload = `EncodeCanonical(record)+'\n'`，与既有记录逐字节一致。

## 4 行为守恒论证

**逐字不变清单**：`PublicationDurabilityFor("windows","",Launch|Terminal)==unproven`（证据集零增填）；store 级 Launch/Terminal accessor 恒 unproven；拒绝串 `%w: launch receipt publication`（launches.go:92）、`%w: terminal intent publication`（terminals.go:94）、identity/closure publication 串、碰撞收敛串（launches.go:119 / terminals.go:130）、conflict 串；门禁顺序（读已存在零写 → gate → 绑定 → 写，gate 在任何写入前）。

**默认构建零行为变化**：`replayStoreSlotEnabled=false` → 新 dispatch 恒落普通路径；`PrebuildReplaySlots` no-op（`c6_noop_test.go` 钉住树级快照）；`publishReplayLTNoReplace` 未激活时 ≡ `writeReplayRecordNoReplace`。

**c6slot 构建 L/T unproven 时**：`RecordLaunchReceipt` 读空槽（absent，与普通路径 absent 不可区分）→ gate 拒绝，串逐字不变、零写入。P135 提升腿维持阻断。`activateReplaySlotsLocked` 不抬升 L/T（`TestC6GateActivationReportsEvidenceDrivenDurability` :1288 已钉）。

**p136native 臂（关键边界）**：接线后 helper（`agent_runner_native_p136_windows_test.go:882–970`）prebuild → slotsActive → 手动抬升 L/T durability → `RecordLaunchReceipt`/`RecordTerminalIntent` **将走槽路径**，触发 `replaySlotStage*` token 而非 plain `replayStorePublishStage*` token → helper 匹配不到 stage → 发布完成落 `t.Fatalf` → 该臂失败。**建议（不代裁）**：不改 P136 证据生产者语义，最小改造 helper——L/T 类**不 prebuild**，改用同包测试 seam `store.publicationDurability = PublishDurabilityProven`（`c6UnprovenStore` :62–72 同型先例）让 `RecordRequest` 走普通路径发布 R，随后 L/T 发布仍走 plain 路径，阶段 token 不变；矩阵/允许集/聚合器零改动。登记为已知边界：P136 装置继续测 plain-link 机制（冻结证据口径不变），生产 L/T 槽机制由 P139 取证。备选（改停 slot 阶段）僭越 P139 且污染冻结证据，不推荐。

## 5 钉住测试矩阵

保留：B7 反外推 `TestP134PublicationDurabilityWiringC6Slot`（:42–47）、`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows`（:19–48）、:1288、noop 测试；默认构建的 launch/terminal/publisher 全量测试零改动即守恒证明。

新增（建议新文件 `agent_runner_replay_store_c6_lt_windows_test.go`，//go:build windows && c6slot；新增 helper `c6LTSlotPaths`，不动 `c6SlotPaths`）：
1. `TestC6LTSlotPublishShapeMatchesPlainRecord`：槽字节 = 16B 头 + payload，payload 与未 prebuild 对照臂普通写入逐字节一致。
2. `TestC6LTEmptySlotReadsAbsentNotCorruption`：prebuild 后 `LaunchReceipt`/`TerminalIntent` → (zero,false,nil)。
3. `TestC6LTCommittedSlotRejectsSecondWrite`：同 payload 幂等、异 payload conflict；`writeReplaySlotNoReplace` 二次 → fs.ErrExist。
4. `TestC6LTPrebuildIncludesLTSlots`：每 ID 4 槽 16B/payloadLen=0，重开幂等不重写（扩 :605）。
5. `TestC6LTReopenMissingLTSlotIsCorruption`：删 L/T 槽 → "declared prebuilt slot is missing"（扩 :819 至 4 臂）。
6. `TestC6LTSlotCreateFailureIsFailClosed`：注入 "intent."/"terminal-intent." 失败 → 无记录、slotsActive=false、unproven（扩 :668）。
7. `TestC6LTSlotValidationOrder`：错 magic/长度/bound/非严格 JSON → corruption；payload 非该 record 类型 → decode failed；requestId 不匹配 → mismatch 串。
8. `TestC6LTUnprovenGateRejectsBeforeAnyWrite`：prebuild 后 L/T 仍 unproven → 拒绝串逐字、槽保持 16B。
9. F-7 `TestC6LTMixedStorageSameDirectoryIsolation`：identity 普通 + intent 槽并存互读；身份文件写入槽字节 → LaunchIdentity corruption；槽文件写入普通 JSONL → LaunchReceipt corruption；terminals 同构。
10. 默认构建补一条 `replayStoreSlotReadLaunchHook == nil` 断言（noop 文件内）。

## 6 F-3 / F-7 落地口径（不改契约）

- F-3：契约零改动（P137 已裁定括注留实现面）。落地 = 同一控制流承载双侧行为（激活判定函数 + 测试 8/9 钉两侧）；报告显式写明"激活条件行为由 C6 三条件判定承载，语义与 CONTRACTS A-1/C6 句一致"，避免被读作契约漂移。
- F-7：以精确路径分派实现（§3）+ 双向负测（测试 9）；报告写明"混存隔离源于类型化路径前缀唯一性，无扫描/通配"。

## 7 风险与开放问题

- **M-1（中）**：p136native 臂破坏——必须裁定 helper 处置方案（§4），SELFTEST/CI 不允许带失败。缓解：停点 1 第一项裁定 + 改造后跑 `-tags "p136native windows c6slot"` 全量。
- **M-2（中）**：旧 prebuild-set 跨版本 fail-closed——现实风险低；备选升 schemaVersion "2"。裁定点。
- **M-3（低）**：`c6SlotPaths` 语义仍为 2 槽易漏断言——新测试统一走 `c6LTSlotPaths`。
- **M-4（低）**：launch receipt 测试 patch 变量兼容——dispatch 回落变量设计已保证。
- **停点 1 裁定点**：① p136native helper 处置（改/不改、改动方案）；② prebuild-set 旧记录与 schemaVersion 口径；③ 是否允许改 P136 测试文件（证据生产者维护边界）；④ 测试文件组织（新文件 vs 扩 c6_windows_test.go）；⑤ 双语（本片零文档正文修订 → 无 CN/EN 负担；代码注释按偏好保持英文）。

## 8 停点 1 五项候选（只推荐，不代裁）

- **a 实现方案书 + ⑦ 锁定复核**：采纳本方案书（通用槽发布包装 + 双读 hook + 4 槽派生预建）。⑦ 按 §7.5 高风险行 1+4；触并发/锁序/句柄语义 ⇒ §5.2 深水轮 `GPT-6.2 Sol (copilot)` Max 主读 + `Gemini 4 Neon (copilot)` Extra High 交叉必配；第 3/4 读按 v1.98 收窄。风险：深水轮消耗高（单价 Sol 200/1000、Neon 300/1500），但适用域排除句强制。
- **b 双语守恒计划**：零文档正文修订 → 无双语负担；代码/测试注释英文。风险：无。
- **c 波及面与文档同步**：DEV_PLAN P1.9 无新增（P138 为既有任务切片）、REMAINING_SLICES 由 ⑧ 回填；ADR 仅在裁决例外时登记；schemas/fixtures（157）零改动、触及即停报。风险：低。
- **d 环境确认**：Windows 本机；默认构建 CI 三命令 + 本机 `go test -tags c6slot` 与 `-tags "p136native windows c6slot"` 腿（P136 04-local 先例）；无需 VM/代理。风险：低。
- **e 轮次确认**：① 本方案书 1 读（V4 Pro）；③ 实派 ≥1（Flash）；⑤ 1+1（V4 Pro）；⑥ MAI ≤3 必做；⑦ 1+4（Sol Max 主读 + Neon 交叉，第 4 读收窄）；盲审必抽（触停机/身份语义，§7.7）；GLM 可选；探针 0；全档不加轮。风险：⑦ 深水轮上限内须收敛——建议启动前锁定收窄策略。
