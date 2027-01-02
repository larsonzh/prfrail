# P149 · S2-IDENTITY-CLOSURE-EVIDENCE · ② 实现者 fix2 修复报告（对应 ⑦ Sol r1：1 High + 5 Medium + 2 Low）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer`（fix2）· 日期：2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 任务包：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix2-task.md`
- 输入：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-final-review-sol-r1.md`（1 High + 5 Medium + 2 Low）、修订后的 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md`
- 硬边界：只修改 `internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/Get-P149Verdict.ps1`、`tools/p149-rig/Test-P149Rig.ps1`、`tools/p149-rig/Invoke-P149Matrix.ps1`；未改 `New-P149Evidence.ps1`（保持 329 行 / 15680 B）、生产代码、`docs/CONTRACTS*`、准则、门表、`schemas/`、fixtures、`tools/gates/**`、P134/P136/P139 rig 或冻结证据、方案书；未 commit / push；未操作 gitee。

## 1 修复文件清单与行数

| 文件 | 修改前 | 修改后 | 变化 |
|---|---:|---:|---:|
| `internal/adapters/agent_runner_native_p149_windows_test.go` | 204556 B（fix1 基线） | 5231 行 / 231598 B | 修改 |
| `tools/p149-rig/Get-P149Verdict.ps1` | 2168 行 / 119779 B | 2370 行 / 128489 B | +202 行 / +8710 B |
| `tools/p149-rig/Test-P149Rig.ps1` | 1617 行 / 93145 B（fix1 基线） | 1784 行 / 107793 B | +167 行 / +14648 B |
| `tools/p149-rig/Invoke-P149Matrix.ps1` | 197 行 / 8554 B | 269 行 / 11295 B | +72 行 / +2741 B |
| `tools/p149-rig/New-P149Evidence.ps1` | 329 行 / 15680 B | 329 行 / 15680 B | 未改 |

- 编码/行尾（终端字节实测）：Go 文件 `bom=False cr=0`；三份 `.ps1` 均 `bom=True cr=0`（UTF-8 BOM + LF）；解析：pwsh 7.7.1 与 Windows PowerShell 5.1 的 `[System.Management.Automation.Language.Parser]::ParseFile` 均 `errors=0`；三脚本均无内联 `$(if ...)`。
- 注释/输出：新增/修改文本均为英文；PS 5.1 / pwsh 兼容。

## 2 逐条闭合证据（⑦ Sol r1）

### 2.1 H-1（High，闭合）：每轮补 `slot-create-executed` 机制令牌

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 机制令牌常量 | `internal/adapters/agent_runner_native_p149_windows_test.go:101` | 新增 `p149MechSlotCreate = "slot-create-executed"` |
| 目标槽创建成功后追加令牌 | `agent_runner_native_p149_windows_test.go:1533-1545` | 创建循环前按 class 确定 `targetSlotPath`（identity 或 closure）；循环中仅当 `path == targetSlotPath` 且 `createReplaySlotWindows` 成功返回后才 `append(mechanisms, p149MechSlotCreate)`；非目标槽不追加，创建失败 `t.Fatalf` 不产令牌；不从 trace 补造 |
| Go 期望令牌表 | `agent_runner_native_p149_windows_test.go:161-174` | `slot-created`/`slot-written`: `[slot-create-executed]`；`slot-data-synced`: `[slot-create-executed,flush-1-executed]`；`slot-header-written`: `[slot-create-executed,flush-1-executed,header-write-executed]`；`slot-header-synced`: 追加 `flush-2-executed` |
| PS 期望令牌表 | `tools/p149-rig/Get-P149Verdict.ps1:134-141` | `Get-P149ExpectedMechanisms` 与 Go 同步为创建令牌首位 |
| 夹具/负例同步 | `agent_runner_native_p149_windows_test.go:3578-3585,4380-4448`；`Test-P149Rig.ps1:224-231,922-960,1530-1555` | Go state-rule 反例、机制缺令牌/乱序样本、PS 合成夹具/缺令牌/乱序/缺创建令牌负例全部使用新令牌表；缺令牌/乱序仍被拒 |
| 降级臂令牌 | `agent_runner_native_p149_windows_test.go:4538` | helper 创建目标槽成功后追加 `slot-create-executed`，随后实际头写/flush-1 追加，缺 `flush-2-executed` |
| 新目录真实取证 | `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix` | 50 轮全部出现新 token；旧 `impl-matrix` 未改（聚合 SHA-256 仍 `294c106b0a906e64376b1ac81b3e389826b662bd62af2df1fb4b2fba485279cc`） |

`fix2-matrix` 逐切点机制令牌分布（50 个 marker）：

```text
slot-created=slot-create-executed x10
slot-written=slot-create-executed x10
slot-data-synced=slot-create-executed,flush-1-executed x10
slot-header-written=slot-create-executed,flush-1-executed,header-write-executed x10
slot-header-synced=slot-create-executed,flush-1-executed,header-write-executed,flush-2-executed x10
roundDirs=50 badMarkers=0
```

### 2.2 M-1（Medium，闭合）：PS 复算器包外基线锚定

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 脚本级固定基线常量 | `tools/p149-rig/Get-P149Verdict.ps1:66-72` | 390/519 B、SHA-256 `80e573c7…`/`a2a83c10…`、三条记录 hash `94675461…`/`f3f736a3…`/`f3e0ab26…` 全部按任务包冻结 |
| fixture 基线校验 | `Get-P149Verdict.ps1:1068-1095` | `payload/<class>.bin` 的 bytes、SHA-256、intentRecordHash（两类）与 completionHash（closure）必须等于基线；违例 `Add-P149Failure` 且 `premiseSatisfied=false` |
| premise 基线校验 | `Get-P149Verdict.ps1:1148-1166,1193-1208` | 两类 payload bytes/SHA-256 与三条记录 hash 必须等于基线；违例失败并置 `premiseSatisfied=false` |
| 自测改用真实基线 payload | `Test-P149Rig.ps1:46-50,245-271` | 将 `impl-matrix/payload/*.bin` 的真实字节以 Base64 常量嵌入自测（390B/519B），不运行期依赖 tmp；premise/夹具/round/slot 使用同一真实值；旧占位 hash 仅用于 off-baseline 负例 |
| 内部自洽但偏离基线负例 | `Test-P149Rig.ps1:982-988` | `New-P149SyntheticFixture -OffBaseline` 生成内部完全自洽（premise/夹具/round slot 一致）但偏离基线的合成夹具；`Get-P149Verdict.ps1` 必须 exit 1（命中 `does not match the fixed P149 baseline`，输出 `VERDICT unresolved`）；双 shell 均 PASS |

### 2.3 M-2（Medium，闭合）：直接 native 入口安全 + 独占创建

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 组件级 reparse + 空目录校验（可测函数） | `agent_runner_native_p149_windows_test.go:2131-2174` | `p149PrepareOutputDir`：先 `rejectUnsafeReplayPathComponents(out)`（out 及已存在父组件 symlink/junction 拒绝）；已存在必须是普通空目录（任何既有条目即拒绝，不动原件）；不存在才创建 |
| 直接入口使用校验与独占写 | `agent_runner_native_p149_windows_test.go:4953,4997-5019,5040-5052` | `TestP149NativeDurabilityMatrix` 改用 `p149PrepareOutputDir`；premise/payload/plan/journal/cut/reconcile/verdict 全部 O_CREATE|O_EXCL 独占创建；round `slot.bin`/`round.json` 独占创建（`p149WriteExclusive :380`）；journal 由调用方前置独占创建、round 仅 append（`:642-644,769-773`）；round 目录改用 `os.Mkdir`（`:1841-1850`） |
| 证据文件独占创建（不截断） | `agent_runner_native_p149_windows_test.go:380-465` | `p149WriteExclusive` 使用 `O_WRONLY|O_CREATE|O_EXCL`；marker 原子发布改为 temp + 生产 `moveReplaySlotWriteThrough`（MoveFileExW 无 REPLACE，目标存在即 `fs.ErrExist`，发布完成不留临时文件、被父进程 kill 也不会留 `.tmp`） |
| Invoke 只建空 Out、不预建 matrix | `tools/p149-rig/Invoke-P149Matrix.ps1:149` | 仅 `New-Item -ItemType Directory -Path $Out`；`matrixDir` 在 go test 结束后才创建（`:205-208`） |
| `run.log` 独占创建 | `Invoke-P149Matrix.ps1:211` | `[System.IO.File]::Open($runLogPath, [System.IO.FileMode]::CreateNew, ...)` |
| Go 新测试（拒绝且原件不变） | `agent_runner_native_p149_windows_test.go:4821-4943` | `TestP149DirectEntryRejectsUnsafeOutput` 4 子测：非空 out（payload keep 文件）拒绝且字节/SHA 不变；仅含 `matrix/run.log` 拒绝且内容不变；`mklink /J` junction 及 junction 下子路径拒绝且目标目录零新增；空/新建目录接受 |

### 2.4 M-3（Medium，闭合）：orphan 空值 + 跨类优先级（Go/PS 同构）

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| Go 字段有效性保留 | `agent_runner_native_p149_windows_test.go:249-256,757-775` | `p149ReopenObservation` 增加非序列化 validity 标志；`p149DecodeReopenStrict` 仅在字段类型解码成功时置位；inspect/error/fixture 构造器置真 |
| Go orphan 仅在字段有效时计算 | `agent_runner_native_p149_windows_test.go:2688-2702` | `rawState==dispatched-unknown && decodeOK && both valid && (!present || hash!=expected)`；null/类型错只记结构错，不按零值计 orphan |
| 跨类优先级 Go/PS 同构 | `agent_runner_native_p149_windows_test.go:2845-2851,2311`；`Get-P149Verdict.ps1:1813-1823,2067-2070,2290-2293` | `globalStructureOK`/`$globalStructOk` 移除 `totalOrphans==0`；保留 per-class `orphans==0`（class structurallyValid & requirementA）与顶层 `proven` 的 `global.Orphans==0`；corruption 仍全局最高优先（`p149TopVerdict` / PS topVerdict） |
| Go 负例 | `agent_runner_native_p149_windows_test.go:4290-4365` | committed 轮 `prerequisiteIntentPresent:null` → 结构失败、`Orphans==0` 且无 orphan 诊断；混合负例（li 可归属反例 + tc 真 orphan）→ 顶层 `disproven`、li disproven/tc unresolved、Orphans=1；既有 corruption + 反例仍 unresolved（`round-field-type-error-plus-slot-corruption` 通过） |
| PS 负例 | `Test-P149Rig.ps1:1429-1439,1490-1519`（双 shell PASS） | `orphan-null-present-committed-not-orphan`：`orphans=0`、无 orphan 失败、`VERDICT unresolved`；`negative-orphan-plus-counterexample-disproven`：`VERDICT disproven`、`orphans=1`、li disproven / tc unresolved；既有 corruption+反例负例更新为 `VERDICT unresolved` |

### 2.5 M-4（Medium，闭合）：Go 元数据严格 JSON（重复键）

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 原始 JSON 严格校验入口 | `agent_runner_native_p149_windows_test.go:505-524` | `p149RawJSONObject` 在 map 解码前先 `evidence.Canonicalize(trimmed)`（重复键/非法 UTF-8/非法转义/尾随数据全部失败）；覆盖 premise、round、marker、journal 行、plan 条目及嵌套 `reopen`/fixture 对象 |
| premise 重复键诊断 | `agent_runner_native_p149_windows_test.go:2461-2475` | strict 失败输出 `premise.json is not strict JSON: duplicate JSON object key ...` |
| 负例 | `agent_runner_native_p149_windows_test.go:3519-3545,4160-4215` | 单元覆盖 top-level/nested 重复键、非法 UTF-8、尾随数据；fixture 覆盖 premise 重复 `powerLossCovered`（前 true 后 false，末值不掩盖）与 round.json 重复 `killed`（前 false 后 true）→ 均失败（unresolved，premiseSatisfied=false） |

### 2.6 M-5（Medium，闭合）：Invoke-P149Matrix 零匹配防护

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 产物存在性核验 | `tools/p149-rig/Invoke-P149Matrix.ps1:221-269` | go test exit 0 时仍检查 `premise.json`、`journal.jsonl`、两 payload、`matrix/{plan,cut,reconcile,verdict}.json`、`rounds` 恰 50 轮且每轮 `round.json`/`marker.json`/`slot.bin` 为常规文件；任一缺失 `effectiveExit=1` 并输出 `INVOKE-P149-MATRIX FAIL: missing required matrix artifact: ...` |
| 自测负例 | `Test-P149Rig.ps1:1760-1771` | 合法但不匹配任何测试的 `-TestName '^TestP149NoSuchTest$'` 真实调用 `go test`，断言退出非零、无 `INVOKE-P149-MATRIX exitCode=0`、含 `missing required matrix artifact: premise.json`、`matrix\run.log` 存在、无 `premise.json`；双 shell PASS |

### 2.7 L-1（Low，闭合）：PS 复算器 `unresolved` 输出区分

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 输入不足/不可解析标记 | `Get-P149Verdict.ps1:79,889-893,660-663,1310,1337,1418-1475,1649` | premise/plan/journal/rounds/round.json/marker.json/slot.bin 缺失或不可解析时置 `$script:P149InputIncomplete=$true` |
| 输出分支 | `Get-P149Verdict.ps1:2340-2360` | `topVerdict=='disproven'` 打印报告；`topVerdict=='unresolved' && !InputIncomplete` 打印失败诊断 + `Write-P149VerdictReport`（含 `VERDICT unresolved`）并 exit 1；输入不足仍打印 `VERDICT: FAIL (n failures)` 并 exit 1；`proven` 有失败仍 FAIL |
| 双 shell 断言 | `Test-P149Rig.ps1:1530-1555` | 缺机制令牌样本（header-synced 缺 `flush-2-executed`）经 pwsh 7.7.1 与 PS 5.1 双 shell：均 exit 1、stdout 逐字节一致、含 `FAIL: round terminal-closure-slot-header-synced-1: marker mechanisms do not match the expected stage mechanism tokens` 与 `VERDICT unresolved`、不含 `VERDICT: FAIL`；单 shell 相关期望同步更新 |

### 2.8 L-2（Low，闭合）：降级臂移入独立 helper 进程

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 独立 helper 子进程 | `agent_runner_native_p149_windows_test.go:4464-4605` | `TestP149MechanismDegradeHelper`（env `PROOFRAIL_P149_DEGRADE=flush2`，ROOT/MARKER/OUT/CLASS/STAGE/REQUEST_ID/ROUNDS 按 helper 契约设置）：预建四槽 + `createReplaySlotWindows` 目标槽并记 `slot-create-executed` + `slotFlushFn` 第 2 次返回错误 + `writeReplaySlotNoReplace`，将 trace/mechanisms/flushCalls/error 写入结果文件后正常退出；2 分钟 self-exit 守卫 |
| 父测试断言 | `agent_runner_native_p149_windows_test.go:4618-4675` | 父测试 spawn 同一 test binary helper（60s 超时 + kill 清理）；断言 trace 止于 `slot-header-written`、mechanisms 为 `[slot-create-executed,flush-1-executed,header-write-executed]`（缺 `flush-2-executed`）、`p149MechanismEvidenceOK(header-written)` 真、`p149MechanismEvidenceOK(header-synced)` 假、requirement C 假、slot header 已提交（payloadLen 非 0） |
| 缺令牌轮不能通过复算 | `agent_runner_native_p149_windows_test.go:4676-4715` | 把 helper 的缺令牌 mechanisms 注入干净 50 轮复算夹具（`launch-identity-slot-header-synced-1`），重算结果为 `unresolved`、该轮机制证据不通过、`MechanismHeaderSynced=4` 且 problems 含 mechanisms 不匹配诊断 |
| 运行结果 | 聚焦测试 | `TestP149MechanismDegradeFlushNotExecuted` PASS（0.81s） |

## 3 实际命令与关键输出

### 3.1 Go 静态与聚焦测试

```text
gofmt -l internal\adapters\agent_runner_native_p149_windows_test.go  -> 空
go vet -tags "p149native c6slot" ./internal/adapters                -> VET_EXIT=0
go build ./...                                                      -> BUILD_EXIT=0
go test -count=1 -tags "p149native c6slot" -timeout 10m -run '^(TestP149VerdictStateRules|TestP149MechanismDegradeFlushNotExecuted|TestP149ReopenPrecheckRejectsMissingPrebuild|TestP149DirectEntryRejectsUnsafeOutput)$' -v ./internal/adapters
--- PASS: TestP149VerdictStateRules (29.02s)
--- PASS: TestP149MechanismDegradeFlushNotExecuted (0.81s)
--- PASS: TestP149ReopenPrecheckRejectsMissingPrebuild (0.31s)
    --- PASS: .../prebuild-set
    --- PASS: .../production-slot
    --- PASS: .../identity-slot
    --- PASS: .../closure-slot
--- PASS: TestP149DirectEntryRejectsUnsafeOutput (0.28s)
    --- PASS: .../non-empty-output-untouched
    --- PASS: .../existing-run-log-rejected
    --- PASS: .../junction-reparse-rejected
    --- PASS: .../new-and-empty-accepted
ok      github.com/larsonzh/prfrail/internal/adapters   32.754s
TEST_EXIT=0
```

### 3.2 真实矩阵重取证（新目录 `fix2-matrix`）

```text
pwsh -NoProfile -File tools\p149-rig\Invoke-P149Matrix.ps1 -Out D:\LZProjects\prfrail\tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\fix2-matrix
INVOKE-P149-MATRIX exitCode=0 goTestExit=0 rounds=5 out=D:\LZProjects\prfrail\tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\fix2-matrix
ok      github.com/larsonzh/prfrail/internal/adapters   11.182s
INVOKE_EXIT=0
```

矩阵核验：

```text
roundDirs=50 badMarkers=0
tmpLeft=0 canonicalFiles=159
fix2AggSha256=c53b4746a393bd9ec78e59815626413e4e41a785651f95f967f118e2a6602a51
implFiles=159 implAggSha256=294c106b0a906e64376b1ac81b3e389826b662bd62af2df1fb4b2fba485279cc   (旧目录未改)
fix2-matrix\matrix: cut.json 17764 B, plan.json 7093 B, reconcile.json 397 B, run.log 59 B, verdict.json 1150 B
fix2-matrix totalFiles=509 (159 规范 + 50 store 目录内 350 文件)
```

双 shell `Get-P149Verdict.ps1 -Root fix2-matrix`（输出逐字节一致 `identical=True`，`pwshExit=0 ps51Exit=0`）：

```text
P149 VERDICT OK
CLASS launch-identity: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
CLASS terminal-closure: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true
VERDICT proven
```

`fix2-matrix` premise 基线字段核验：

```text
li=390/80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10
tc=519/a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca
liIntent=sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e
tcIntent=sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824
tcCompletion=sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c
```

归档（`New-P149Evidence.ps1` 未改）：

```text
pwsh -NoProfile -File tools\p149-rig\New-P149Evidence.ps1 -Root tmp\...\fix2-matrix -Out tmp\...\06-independent-scan\fix2-archive-test
NEW-P149-EVIDENCE OK files=159 bytes=133944 out=D:\LZProjects\prfrail\tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\06-independent-scan\fix2-archive-test
ARCHIVE_EXIT=0
archiveFiles=159 storeDirs=0
srcCount=159 arcCount=159 equal=True
archiveVerify pwshExit=0 ps51Exit=0 identical=True last=VERDICT proven
```

### 3.3 `Test-P149Rig.ps1` 双 shell

pwsh 7.7.1：

```text
pwsh -NoProfile -File tools\p149-rig\Test-P149Rig.ps1
...
PASS: invoke-matrix-zero-match-artifact-guard
CHECKS: 115/115
RIG_PWSH_EXIT=0
failLines=0
```

Windows PowerShell 5.1：

```text
powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Test-P149Rig.ps1
...
PASS: invoke-matrix-zero-match-artifact-guard
CHECKS: 115/115
RIG_PS51_EXIT=0
failLines=0
```

### 3.4 编码 / 解析

```text
internal\adapters\agent_runner_native_p149_windows_test.go  bom=False cr=0 lines=5231 bytes=231598
tools\p149-rig\Get-P149Verdict.ps1   bom=True cr=0 parseErrors=0 lines=2370 bytes=128489
tools\p149-rig\Test-P149Rig.ps1      bom=True cr=0 parseErrors=0 lines=1784 bytes=107793
tools\p149-rig\Invoke-P149Matrix.ps1 bom=True cr=0 parseErrors=0 lines=269 bytes=11295
tools\p149-rig\New-P149Evidence.ps1  bom=True cr=0 lines=329 bytes=15680 (未改)
PS 5.1 parser: Get-P149Verdict.ps1 ps51ParseErrors=0; Test-P149Rig.ps1 ps51ParseErrors=0; Invoke-P149Matrix.ps1 ps51ParseErrors=0
```

### 3.5 临时件纪律

- 本轮所有命令的 `TEMP`/`TMP` 均进程内重定向到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/.gotmp`，用后删除；系统 `$env:TEMP` 无任何 `p149*` 新增（仅见 2026-12-25 的 P139 既有目录，未触碰）。
- `Test-P149Rig.ps1` 自测工作目录已从系统 TEMP 改为仓库 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/rig-selftest-*`（`Test-P149Rig.ps1:604-607`），运行结束清理（本轮残留空目录已手工清除）。
- `fix2-matrix` 与 `06-independent-scan/fix2-archive-test` 按任务要求保留供复核；未在 tmp 外写任何临时文件。

## 4 未解决项

无。

IMPLEMENT: DONE
