TEST: PASS WITH FINDINGS

## 2. 必核项核验表

| # | 核验项 | 结论 | 证据（file:line / 命令读数） |
|---|---|---|---|
| 1 | `agent_runner_native_p139_windows_test.go` 实现事实 | PASS | `:1` build tag `p139native && windows && c6slot`；`:49` 起 `PROOFRAIL_P139_*`；`:535` helper；`:562-579` 真实 store + 四槽 `PrebuildReplaySlots`；`:585/:587` 仅 store 实例内存接缝；`:609-643` 既有 `replayStorePublishStageHook` 过滤 target L/T 路径、目标 stage 后原子写 marker 并阻塞；`:863` `cmd.Process.Kill()` + `cmd.Wait()` 回收；`:440-499` 重开核验 prebuild-set + 分类；`:730/:1021` journal 哈希链；`:130` 50 轮计划（L/T×5 切点×5）；`:104` 允许集逐字符合 CONTRACTS 附件 C 进程 kill 列；`:1273-1277` 机制证据只取 marker trace；`:1364` 矩阵测试；生产代码零 diff |
| 2 | `Get-P139Verdict.ps1` 独立复算 + `Test-P139Rig.ps1` | PASS WITH NOTE | 复算器不信任 verdict：`:219` 原始 slot.bin 分类（magic/长度/严格 JSON/类绑定 requestId）；`:308` journal 链；`:483-539` premise（含 `powerLossCovered=false`）；`:950` 允许集；`:1024-1034` 机制仅取 trace；`:1120+` cut 交叉；`:1185+` reconcile 交叉；`:1221-1283` verdict 逐字段比对；PS 5.1 与 pwsh 均 `CHECKS: 44/44`、exit 0、20 个负例全 PASS。注记见发现 F-1 |
| 3 | L-1 修复 + L-3 未动 + M-2 维持 | PASS | `c6_lt_windows_test.go:884-990`：`proceedOnce` 单次关闭、单 deferred 回收 writer→reader 后才恢复 `slotFlushFn`，超时保留接缝；`TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow` 等 `-count=3` PASS（5.254s）；`git diff --stat -- p83_security_findings_test.go` 空（L-3）；`TestC6PrebuildSetRecordFieldsAreExact` PASS、`TestC6PrebuildDeclaredSlotMissingIsCorruption`（含 launch-intent/terminal-intent 子测）PASS、`c6_enable.go` 零 diff（M-2） |
| 4 | 契约/生产不变量 | PASS | `agent_runner_replay_store_c6_evidence.go` 零 diff，`:44` 仍恰好 1 条 R/C 证据；`TestP134PublicationDurabilityWiringC6Slot`（c6slot）PASS：len==1、L/T 恒 unproven；`TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows`（默认）PASS：len==0；`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows` PASS；CONTRACTS/准则/门表/schemas/fixtures/tools/gates/**/P134 与 P136 rig/证据全部零 diff；`git status --porcelain -uall` 仅预期文件 |
| 5 | 证据裁决核对 | PASS | 新 50 轮矩阵 exit 0（`go test ... ok 9.966s`）；`Get-P139Verdict.ps1` PS5.1/pwsh 均 exit 0：`P139 VERDICT OK`；L/T 各 `rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 verdict=proven`；`discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；`VERDICT proven`；Go 生成 verdict 与 PS 复算字段一致；`premise.json` `powerLossCovered=false`；新增代码/脚本无断电安全措辞；生产 L/T 仍 unproven（H-1-A） |
| 6 | 其他发现 | PASS WITH NOTE | 仅 Info/Low 非阻断项，见 §4 |

## 3. F-4 专测收口清单

② 草稿已覆盖全部硬要求（L/T 同载荷 8 协程 barrier 碰撞环、分叉载荷 6×2 轮唯一赢家冲突/收敛、terminal intent→closure 端到端、重开收敛、接缝注释）；③ 独立复核后仅强化 4 处断言（只改 `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go`）：

| 强化点 | 位置 | 内容 |
|---|---|---|
| 同载荷环 | `:116-124` | 增 header magic 与总长度 = 16+payloadLen 断言 |
| 分叉载荷环 | `:184-190` | 增候选 payload 两两不同的前置断言（防退化为同载荷） |
| Active store 幂等 | `:291-296` | 增同 active store 第二次 `RecordTerminalIntent` → `AgentRunnerTerminalIntentDecisionPresent` |
| 重开收敛 | `:362-367` | 增重开 store `TerminalClosure` 读回与 closure hash 相等断言 |

命令与读数：
- `gofmt -l internal/adapters/agent_runner_native_p139_windows_test.go internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go` → 空
- `go test -count=1 -tags "p139native c6slot" -run '^$' ./internal/adapters` → `ok ... 0.396s`
- `go test -count=1 -tags "c6slot" -timeout 20m -run 'TestC6LTActive|TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow|TestC6PrebuildSetRecordFieldsAreExact' ./internal/adapters` → PASS 3.557s；再 `-count=2` → PASS 6.619s
- 全量 `TestC6LT|TestC6Prebuild`（c6slot）→ `ok ... 6.158s`
- 编辑后文件编码：Go 无 BOM + LF（BOM=False CR=False）

覆盖点：同载荷 L/T（8 goroutines + barrier，1 winner / 7 converge，payload 与字节稳定）；分叉载荷 L/T（6×2，唯一赢家，败者 conflict/convergence，payload 等于赢家且稳定）；terminal publisher e2e（intent 槽读回 → 第二 publisher Present → closure 普通 no-replace 路径非槽容器 → 重开 store 同 intent/closure 收敛）；接缝注释明确 `c6LTProvenStore` 仅测试内存提升、生产 L/T 恒 unproven。

## 4. 发现清单

| 编号 | 严重度 | file:line | 说明 / 影响 | 处置 |
|---|---|---|---|---|
| F-1 | Low | `tools/p139-rig/Test-P139Rig.ps1:526-700` | 负例夹具未覆盖 4 类变异：premise 篡改、slot payload requestId 绑定错配、journal markerSha 失配、reconcile 分类计数篡改（复算器代码已实现校验：`Get-P139Verdict.ps1:298` / `:488-539` / `:989` / `:1196-1213`）；不影响既有 44 检查结论 | 非阻断；建议后续补充负例（本片不改 ② 文件） |
| F-2 | Info | `internal/adapters/agent_runner_native_p139_windows_test.go:1065-1083` | Go 侧 `p139RecomputeVerdict` 的 premise 校验未查 `buildTags/classes/stages`；PS 独立复算器 `:513-522` 已强制校验并交叉比对 verdict | 非阻断；PS 复算器为准 |
| F-3 | Info | `internal/adapters/agent_runner_native_p139_windows_test.go:369-412` vs `tools/p139-rig/Get-P139Verdict.ps1:219-306` | 退化输入下分类细节差异：8–15B 含合法 magic 时 Go 记 `headerMagicOk=true`、PS 记 false；Go 经 `evidence.Canonicalize` 拒绝重复键/尾部数据，PS 用 `ConvertFrom-Json`；两者对退化输入均 fail-closed corruption，无假通过路径 | 非阻断；如实登记 |
| F-4 | Info | `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go:116-124,184-190,291-296,362-367` | ② F-4 草稿断言缺口：同载荷环缺 magic/总长断言、分叉环缺候选差异性前置断言、e2e 缺 active store 二次 publisher 与重开 closure 读回 | 已在 ③ 自有测试文件补齐并复跑通过 |

无 Critical / High / Medium 发现。

## 5. 读数汇总

| 命令 | 结果 |
|---|---|
| `gofmt -l`（3 个 Go 文件） | 空（exit 0） |
| `go test -count=1 -tags "p139native c6slot" -run '^$' ./internal/adapters` | `ok 0.396s` |
| `go test -count=1 -run '^$' ./internal/adapters` | `ok 0.518s` |
| `go test -count=1 ./internal/adapters`（默认构建全包） | `ok 380.739s`（exit 0） |
| F-4 聚焦（c6slot，`-count=1` / `-count=2`） | PASS 3.557s / PASS 6.619s |
| `TestC6LT|TestC6Prebuild`（c6slot） | `ok 6.158s` |
| commit-window 两测试 `-count=3` | PASS 5.254s |
| `go test -run 'Test.*PublicationDurability'`（默认 / c6slot） | PASS 0.632s / PASS 1.880s |
| `go test -tags "p136native c6slot" -run TestP136 ./internal/adapters` | `ok 10.136s` |
| `go vet`（默认 / c6slot / p139native c6slot） | 全部 exit 0 |
| `Test-P139Rig.ps1`（powershell.exe / pwsh） | 均 `CHECKS: 44/44`，exit 0（20 个 negative 全 PASS） |
| `Invoke-P139Matrix.ps1` 新 50 轮矩阵 | exit 0，`go test ok 9.966s`，50 轮 |
| `Get-P139Verdict.ps1`（PS5.1 / pwsh） | 均 exit 0：L/T 25/25 A/B/C=true neg 10/10 pos 5/5 mech 5/5 proven；gate true；50/0/0/50/premise true；`VERDICT proven` |
| `New-P139Evidence.ps1` + 归档复验 | exit 0，`files=157 bytes=155297`，storeDirs=0、roundDirs=50；归档 verifier exit 0 |
| 编码检查（编辑文件 + ② 新文件） | Go 无 BOM+LF；4 个 `.ps1` BOM+LF |
| 零 diff 断言（evidence.go / 生产 / CONTRACTS / 准则 / 门表 / schemas / fixtures / tools/gates / P134 / P136 / p83） | 空；`git diff --check` exit 0 |
| 临时目录 | 已清除 `tester-matrix`、`tester-archive`（未触碰既有 05-gates 等） |

未运行项：c6slot 全包 `./internal/adapters`（仅跑聚焦 C6LT/C6Prebuild/F-4/L-1/P136）；`go test ./...` 全仓；`GOOS=linux go vet`；README/npm contracts 157 门禁；三作用域门禁/SELFTEST（属 ⑨ 范围）；`-race`（本机无 gcc/cgo，P138 已知边界）。

TEST: DONE
