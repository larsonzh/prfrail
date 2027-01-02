# P149 ② 实现任务包（prfrail-implementer，r1）

工作区 D:\LZProjects\prfrail，日期 2027-01-02。不得 commit/push，不得修改任何生产代码、CONTRACTS、准则、门表、schemas/fixtures、`tools/gates/**`、P134/P136/P139 rig 或冻结证据。

## 必读输入（磁盘为准）
1. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md`
2. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-stop1/02-stop1-ruling.md`
3. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/02-role1-r2.md`
4. 体例模板（只读，禁止改动）：`internal/adapters/agent_runner_native_p139_windows_test.go`、`tools/p139-rig/{Invoke-P139Matrix.ps1,Get-P139Verdict.ps1,New-P139Evidence.ps1,Test-P139Rig.ps1}`
5. 生产代码（只读）：`internal/adapters/agent_runner_replay_store_c6_windows.go`、`agent_runner_replay_store_c6_enable.go`、`agent_runner_replay_store_c6_windows_create.go`、`agent_runner_replay_store_c6_evidence.go`、`agent_runner_replay_store_launches.go`、`agent_runner_replay_store_terminals.go`、`agent_runner_replay_store_windows.go`、`agent_runner_replay_store.go`、`agent_runner_launch_receipt.go`、`agent_runner_terminal_record.go`；测试辅助：`agent_runner_launch_receipt_test.go`（`launchReceiptRecordFor`/`launchIdentityRecordFor`/`launchWire`）、`agent_runner_replay_store_terminals_test.go`（`terminalIntentRecordFor`/`terminalClosureRecordFor`）。
6. 契约：`docs/CONTRACTS.md`（C6/六槽/附件 C/三要件/三态/记录类互不外推）。

## 必须新增的文件（仅这 5 个；另可在 tmp 写实现报告，不写其它仓库文件）
1. `internal/adapters/agent_runner_native_p149_windows_test.go`
2. `tools/p149-rig/Invoke-P149Matrix.ps1`
3. `tools/p149-rig/Get-P149Verdict.ps1`
4. `tools/p149-rig/New-P149Evidence.ps1`
5. `tools/p149-rig/Test-P149Rig.ps1`

编码硬规则：`.go` / `.txt` / `.json` 无 BOM + LF；`.ps1` UTF-8 with BOM + LF；Go 代码 `gofmt`；PS 脚本注释、帮助、打印输出全英文；PS 5.1 与 pwsh 7.7 双兼容（禁止内联 `$(if...)`；JSON 日期用 `-DateKind String` 可用时检测，否则保持字符串的兼容处理可照 P139）。

## 实现规格（必须与 PS/Go 双复算器一致）

### 常量与身份
- build tag：`//go:build p149native && windows && c6slot`
- 环境前缀 `PROOFRAIL_P149_`：`HELPER` / `CLASS` / `STAGE` / `ROOT` / `MARKER` / `ROUND` / `REQUEST_ID` / `OUT` / `ROUNDS`；`ROUNDS` 必须恰为 `5`。
- 两类名：`launch-identity`、`terminal-closure`。
- 固定 requestId：`request-p149-li`（launch-identity）、`request-p149-tc`（terminal-closure）；identity 的 launchId = `launch-request-p149-li`（`launch-<requestId>` 派生且 `ValidID`）。
- 五个切点：`slot-created`、`slot-written`、`slot-data-synced`、`slot-header-written`、`slot-header-synced`。
- 允许集：前三个 `{absent}`，后两个 `{dispatched-unknown}`；state 闭集仅 `absent`/`dispatched-unknown`/`corruption`。
- schema：`proofrail.p149.premise.v1` / `proofrail.p149.marker.v1` / `proofrail.p149.round.v1` / `proofrail.p149.reconcile.v1` / `proofrail.p149.verdict.v1`；premise 名 `windows-local-ntfs-fixed-c6slot-process-kill-identity-closure`。
- 机制令牌：`flush-1-executed`、`header-write-executed`、`flush-2-executed`；期望：slot-data-synced=[flush1]；slot-header-written=[flush1,header]；slot-header-synced=[flush1,header,flush2]；前两切点空数组。令牌只在真实 `syscall.FlushFileBuffers` / 头写成功后追加。

### Go native 测试（`TestP149*`）
- `TestP149NativeDurabilityHelper`：
  - 2 分钟 bounded self-exit 守卫；校验 env 与 `ROUNDS=5`。
  - `newAgentRunnerReplayStoreAt(root)` → `store.PrebuildReplaySlots([]string{requestID})`（生产四槽，slotsActive；断言 R/C、launch-intent、terminal-intent durability proven；断言 `LaunchIdentityPublicationDurability` / `TerminalClosurePublicationDurability` 恒 unproven）。
  - 取合同路径 `store.launchIdentityPath("launch-"+requestID)` 与 `store.terminalClosurePath(requestID)`；用生产 `createReplaySlotWindows` 各创建一次（已存在按错误处理）；验证六槽文件均为常规文件且 `inspectReplaySlot` 无错误（空槽 16B 头）。
  - 播种前置：`replayStoreRequestRecord(t, requestID)` → `RecordRequest`；`launch-identity` 类调用 `launchReceiptRecordFor(t, request)` 后 `RecordLaunchReceipt`；`terminal-closure` 类调用 `terminalIntentRecordFor(t, request, "completion-"+requestID)` 后 `RecordTerminalIntent`。
  - 目标载荷：`launchIdentityRecordFor(t, receipt)` / `terminalClosureRecordFor(t, intent)`；`evidence.EncodeCanonical` + `\n`；断言与生产 wire 字节（canonical JSON 无 LF 用 `launchWire` 同构；尾字节 LF）逐字节相同；断言两类载荷互异且 >16B。
  - 安装并 defer 恢复 `slotHeaderWriteFn` / `slotFlushFn` / `replayStorePublishStageHook`；stage hook 只对目标路径累积 trace；到达目标 stage 后原子写 marker（严格 schema/字段：schema, roundId, class, stage, cut, pid, trace, mechanisms, cutAt），再 `time.Sleep` 循环阻塞待父进程 kill。
  - 调用 `writeReplaySlotNoReplace(targetPath, targetPayload)`；若正常返回则 fatal（未命中切点）。
- 父进程 `TestP149NativeDurabilityMatrix`：
  - 输出目录：`PROOFRAIL_P149_OUT` 或默认 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/native-out`；检查 stale（premise/journal/rounds/matrix 非 run.log）；用 `probeP134VolumePremise`/`p134VolumePremiseSatisfied` 要求本地 fixed NTFS；计算 `classPayloads` 和期望 hash（`launchIdentityIntentRecordHash`、`terminalClosureIntentRecordHash`、`terminalClosureCompletionHash`）；写 `premise.json` 与 `payload/launch-identity.bin`、`payload/terminal-closure.bin`（字节精确、无 BOM）。
  - `premise.json` 字段：schema, platform="windows", premise, buildTags=["p149native","c6slot"], volume{satisfied,driveType,filesystem,local}, injection="process-kill", powerLossCovered=false, roundsPerCell=5, classes, stages, prebuildShape="six-slot-contract-prebuild-rig", productionWiring="not-wired-evidence-only", launchIdentityPayloadBytes, launchIdentityPayloadSha256, terminalClosurePayloadBytes, terminalClosurePayloadSha256, launchIdentityIntentRecordHash, terminalClosureIntentRecordHash, terminalClosureCompletionHash。
  - 50 轮：顺序 class × stage × 1..5；roundId 形如 `<class>-<stage>-<index>`；每轮新建 `rounds/<roundId>/store` 作为 ROOT；spawn 自身 test binary 作为 helper；轮询 marker → `Process.Kill()` → 回收；严格校验 marker（schema/绑定/pid/trace 前缀/mechanisms 精确顺序）；父进程重开 store 做预检与分类。
  - 重开 `p149InspectReopenedSlot`：先预检 `prebuild-set.jsonl` + 生产四槽 + 两新槽均存在且常规并记录 size/SHA；调 `store.PrebuildReplaySlots([]string{requestID})` 复验四槽且不得改写六槽/集合；用生产 `readReplaySlot` 分类目标槽；若已提交则必须用生产 `DecodeAgentRunnerLaunchIdentityRecord` / `DecodeAgentRunnerTerminalClosureRecord` 校验，并断言 payload 字节与 class payload 精确一致、类字段绑定（launchId/requestId/recordHash；closure requestId/recordHash/intentRecordHash/completionHash）与 premise 固定哈希一致；分类顺序必须按：magic→长度→总长→仅已提交才严格 JSON→类字段/字节一致（失败=corruption）→跨记录前置绑定（缺失/不符=orphan）。未提交中间态（payloadLen=0 且总长>16）一律 absent，不得因 payload 非 JSON 判 corruption。
  - `reopen` 字段：prebuildSetConsistent、sixSlotPrebuildComplete、prerequisiteIntentPresent、prerequisiteIntentRecordHash、state、found、decodeOk、corruption。前置读取用 `store.LaunchReceipt(requestID)` / `store.TerminalIntent(requestID)`（c6slot 槽读路径）；不得用 plain `LaunchIdentity()`/`TerminalClosure()` 读槽文件。
  - 每轮写 `rounds/<roundId>/slot.bin`（原始槽字节）、`marker.json`（helper 写）、`round.json`（严格 schema：schema, roundId, class, stage, cut, roundIndex, requestId, pid, killed, exitCode, markerFile, markerSha256, slotFile, slotSize, slotSha256, headerMagicOk, headerPayloadLen, reopen, recordedAt, error, killError, reapError），追加 `journal.jsonl`（seq, roundId, class, stage, pid, markerSha256, slotSha256, roundSha256, prev；prev 首行 64 个 '0'，后续为前一行字节 SHA-256）。
  - 独立复算 `p149RecomputeVerdict`：从磁盘 premise/plan/rounds/marker/slot/journal 计算；cross-check 磁盘 `matrix/plan.json`；严格校验字段（至少覆盖方案书 §D 的全部关键绑定与负例）；按类计算 A/B/C、neg/pos/mech、结构有效、可归属反例；三态优先级：全局 corruption>0 ⇒ unresolved；结构有效类有可归属反例 ⇒ disproven；两类结构有效且 A/B/C 全真 + gate true + totalRounds=50 + corruption=0 + orphans=0 + journalBindings=50 + premiseSatisfied=true ⇒ proven；否则 unresolved。写 `matrix/cut.json`、`matrix/reconcile.json`、`matrix/verdict.json`。
  - 不要把 `rounds/<id>/store` 写进任何最终复制；证据包只收 round/marker/slot（store 目录留在矩阵输出临时目录，之后由归档脚本排除）。
- `TestP149VerdictStateRules`：用 Go 合成 fixture（参考 P139 `p139BuildStateFixture`）至少覆盖 clean→proven、corruption→unresolved（不判 disproven）、可归属反例→disproven、gate failure→unresolved、缺轮/null 轮→total 49/结构失败、premise 篡改→premiseSatisfied=false、orphan（前置 present=false）→orphans>0/unresolved、trace/mechanism 篡改→结构失败。
- `TestP149MechanismDegradeFlushNotExecuted`：temp slot（`createReplaySlotWindows`）；安装 `slotFlushFn` 使第 2 次 flush 返回错误（第 1 次调用真实 `FlushFileBuffers` 或直接成功）；调用 `writeReplaySlotNoReplace` 应返回错误；断言 trace 止于 `slot-header-written`、机制令牌缺 `flush-2-executed`、未报 `slot-header-synced`。
- `TestP149ReopenPrecheckRejectsMissingPrebuild`：建立四槽+两新槽后删除六槽之一/`prebuild-set.jsonl`，调用重开预检/`PrebuildReplaySlots` 断言 fail-closed 且不补建（`prebuildSetConsistent` 或 `sixSlotPrebuildComplete` false；具体按可实现的稳定断言）。
- 矩阵测试最后 pin：plan=50、journal=50、totalRounds=50、corruption=0、orphans=0、journalBindings=50、premiseSatisfied=true、gate=true、verdict=proven、两类各 25/25、A/B/C=true、neg=10/10、pos=5/5、mech=5/5+5/5、50 轮 cell 各 5、每轮 raw state 等于允许集、prebuildSetConsistent=true、sixSlotPrebuildComplete=true、premise 载荷字段/夹具/哈希一致、store 下六槽与 prebuild-set 均存在。

### PS 四脚本
- 统一前缀 P149，注释/输出全英文；参考并改写 P139 四脚本，但不得遗漏 P149 差异：
  - `Invoke-P149Matrix.ps1`：参数 `-Out`、`-TestName`（默认 `^TestP149NativeDurabilityMatrix$`，仅允许安全正则/字母数字下划线锚点，参考 P139 白名单）；检查 ROUNDS 未设或 5；非空 out 拒绝；运行 `go test -count=1 -tags "p149native c6slot" -timeout 40m -run <test> ./internal/adapters`；`try/finally` 恢复 `PROOFRAIL_P149_*` 环境；把 test 输出写 `matrix/run.log`（UTF-8 无 BOM + LF）。
  - `Get-P149Verdict.ps1`：参照 P139 复算器，独立复算、不读 verdict 自证；解析 premise/plan/round/marker/slot/journal/payload 夹具；严格根形状/键集/类型；按上述分类顺序（仅 published 才严格 JSON；坏 magic/长度/总长/JSON/类字段/字节 fixture 不一致=corruption；前置 missing/hash 不一致=orphan）；校验 sixSlotPrebuildComplete、prebuildSetConsistent、prerequisiteIntentPresent/RecordHash、payload 夹具与 premise、trace/mechanisms、journal 链、gate/三态/与 stored verdict 比对；输出与 P139 同风格 `CLASS <name>: ...` / `GATE ...` / `VERDICT <proven|unresolved|disproven>`；结构失败 `VERDICT: FAIL (n failures)` exit 1；proven 且无失败 exit 0；disproven/unresolved 合法复算输出 `VERDICT ...` 并 exit 1；PS 5.1 与 pwsh 7.7 都需可跑；支持 `-Root`；PS 7.0-7.4 限制按 P139 头注登记。
  - `New-P149Evidence.ps1`：参数/行为照 P139（源输出目录 → 目标证据目录；staging + 双向 SHA-256 + 非覆盖发布 + 路径安全；只归档 premise.json/journal.jsonl/payload/*.bin/matrix/{plan,cut,reconcile,verdict}.json/matrix/run.log/rounds/*/{round.json,marker.json,slot.bin}；明确排除 `store` 目录；生成 MANIFEST.md + SHA256SUMS.txt 可选/按 P139 行为；多余参数拒绝；目标已存在拒绝）。
  - `Test-P149Rig.ps1`：自测合成 50 轮正例（含两类 payload 夹具、premise 新字段、six-slot 标志、prerequisite 字段、journal 链、matrix 四件）并断言 `Get-P149Verdict.ps1` exit 0；负例至少覆盖：premise 篡改、载荷夹具/SHA 篡改、launchId/requestId 绑定错配、journal 摘要/链失配、reconcile 计数篡改、越集状态、缺轮、null/数组根、键名大小写、字段类型、trace 缺段、mechanism 令牌缺失/乱序、sixSlotPrebuildComplete=false、prerequisiteIntentPresent=false（orphan）、corruption、可归属反例（exit 1 且输出 `VERDICT disproven`）、跨类混合；静态检查四脚本存在/BOM+LF/可解析/无内联 `$(if...)`；`New-P149Evidence.ps1` 额外参数拒绝、已存在目标拒绝、归档正例可被复算器验证、归档无 `store` 目录；`Invoke-P149Matrix.ps1` 拒绝 ROUNDS≠5、非空 out、unsafe TestName。临时夹具全部放系统 TEMP 并在结束清理。

## 验证要求（实际运行并报告输出）
- `gofmt -l internal\adapters\agent_runner_native_p149_windows_test.go` 为空；`go vet -tags "p149native c6slot" ./internal/adapters` 通过（或至少 `go test` 编译通过）。
- 聚焦测试：`go test -count=1 -tags "p149native c6slot" -run '^TestP149ReopenPrecheckRejectsMissingPrebuild$' ./internal/adapters`、`...-run '^TestP149MechanismDegradeFlushNotExecuted$'...`、`...-run '^TestP149VerdictStateRules$'...`。
- 运行 `tools\p149-rig\Invoke-P149Matrix.ps1 -Out tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\impl-matrix`，实际跑一遍 50 轮并报告结果。
- 用 pwsh 运行 `Get-P149Verdict.ps1 -Root <impl-matrix>`，并用 Windows PowerShell 5.1（`powershell.exe -NoProfile -ExecutionPolicy Bypass -File ...`）再跑一次，报告两条输出；二者必须一致且 `VERDICT proven`。
- 用 pwsh 与 PS 5.1 各跑 `Test-P149Rig.ps1`，报告 check 数与退出码。
- 清理 `impl-matrix` 之外的临时输出（例如 `native-out` 如有），但保留 `impl-matrix` 供主控复核；不要清理 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 其他步骤 0/方案/裁定/回执件。
- 不得执行 git add/commit/push；不得修改 `tmp/P149.../00-briefing.md`、`01-plan`、`02-stop1`、`04-reviews`、`06-dispatch-receipts`（除新建实现报告外）。

## 返回格式
简洁中文报告：
1. 创建/修改文件清单（含行数）；
2. 设计与实现要点（与 P139 差异、orphan/corruption 分类次序、payload 实测字节/SHA-256 与三类 intent/completion 固定 hash）；
3. 实际运行的命令与关键输出（聚焦测试、矩阵、双 shell 复算、双 shell 自测、gofmt/vet）；
4. 未解决/已知限制（若无写「无」）。
若发现方案书与磁盘代码冲突，停报并说明，不得自行修改生产代码或契约。
