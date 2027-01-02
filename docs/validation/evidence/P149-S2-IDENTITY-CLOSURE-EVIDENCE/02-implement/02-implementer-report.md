# P149 · S2-IDENTITY-CLOSURE-EVIDENCE · ② 实现者报告（r1）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer`（初始实现 r1）· 日期：2027-01-02
- 工作区：`D:\LZProjects\prfrail` · 任务包：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-task.md`
- 边界声明：仅新增 5 个文件；未修改任何生产代码 / `docs/CONTRACTS.md` / 准则 / 门表 / `schemas/` / fixtures / `tools/gates/**` / P139 产物；未 commit / push。
- 证据留存：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/impl-matrix`（供主控复核）。

## 1 新增文件清单（含行数）

| 文件 | 行数 | 编码/行尾 |
|---|---:|---|
| `internal/adapters/agent_runner_native_p149_windows_test.go` | 4644 | UTF-8 无 BOM + LF（`//go:build p149native && windows && c6slot`） |
| `tools/p149-rig/Invoke-P149Matrix.ps1` | 208 | UTF-8 有 BOM + LF |
| `tools/p149-rig/Get-P149Verdict.ps1` | 2240 | UTF-8 有 BOM + LF |
| `tools/p149-rig/New-P149Evidence.ps1` | 330 | UTF-8 有 BOM + LF |
| `tools/p149-rig/Test-P149Rig.ps1` | 1517 | UTF-8 有 BOM + LF |

## 2 设计与实现要点

### 2.1 Go 原生测试文件（`internal/adapters/agent_runner_native_p149_windows_test.go`）

- 构建标签：`p149native && windows && c6slot`；运行标签 `-tags "p149native c6slot"`，不影响默认 `go build ./...` / `go test ./...`。
- 5 个测试入口：
  - `TestP149NativeDurabilityHelper`：真实子进程 helper（2 分钟自退护栏）。断言预建后 `PublicationDurability` / `LaunchIntentPublicationDurability` / `TerminalIntentPublicationDurability` 已证，而 `LaunchIdentityPublicationDurability` / `TerminalClosurePublicationDurability` 及遗留聚合 `LaunchPublicationDurability` / `TerminalPublicationDurability` 未证；经生产 `createReplaySlotWindows` 建立两份合约槽（`launches/identity.<launchId>.jsonl`、`terminals/terminal-closure.<requestId>.jsonl`），核验六槽（4 生产槽 + 2 合约槽）+ `prebuild-set.jsonl` 均为常规文件且空槽可解；播种 R/C（launch receipt / terminal intent）后，在目标阶段原子写 marker 并 `Sleep`，被杀点由 `slotHeaderWriteFn` / `slotFlushFn` / `replayStorePublishStageHook` 精确注入；若 `writeReplaySlotNoReplace` 意外返回则直接 fail。
  - `TestP149NativeDurabilityMatrix`：前提门（`probeP134VolumePremise`）→ 写 `premise.json`、`payload/*.bin`、`plan.json` → 50 轮（每类 25 轮：负对照 10、正对照 5、机制 5，叠加 5 个切点）逐轮 spawn 自身测试二进制 `-test.run=^TestP149NativeDurabilityHelper$` → 轮询 marker → `Kill`（`TerminateProcess`，非断电）→ reap → 严格校验 marker → 重开检查 → 写 `slot.bin` / `round.json` / `journal.jsonl`；随后 `p149RecomputeVerdict` 从磁盘回读 payload fixtures + premise + plan + journal + rounds 独立复算并写 `cut.json` / `reconcile.json` / `verdict.json`。末段全部计数钉住（50 轮 / 50 绑定 / 0 corruption / 0 orphan / 每类各 25/25·10/10·5/5·5/5 / 双类 proven / 区分力门 true / 六槽 + prebuild-set 齐备 / 每轮 7 条必查路径）。
  - `TestP149VerdictStateRules`：裁定函数单元+夹具表（干净、计划缺失/篡改、round 缺失（49）、键大小写、字段类型、+L 反例 disproven、槽 corruption、R4-1 严格 null/类型、reopen 六槽/前提字段、未被杀、journal 链断、多轮/缺轮、门失败、前提篡改（`powerLoss`/`prebuildShape`/`productionWiring`/payload 字节与 sha/三条记录 hash）、payload fixture 篡改、`launchId`/`requestId` 绑定错位、`sixSlotPrebuildComplete=false`、`prebuildSetConsistent=false`、孤槽前提缺失与 hash 错配、trace 篡改、机制令牌缺/乱序等约 40 例）。
  - `TestP149MechanismDegradeFlushNotExecuted`：第 2 次 flush 返回错误 → trace 止于 `slot-header-written` → 机制令牌缺 `flush-2-executed`（退化臂不产生伪机制证据）。
  - `TestP149ReopenPrecheckRejectsMissingPrebuild`：4 子例（prebuild-set / 生产槽 / identity 槽 / closure 槽缺失 → 判 corruption，不触发自愈写入）。

### 2.2 与 P139 的差异

| 维度 | P139（L/T 槽） | P149（identity/closure 槽） |
|---|---|---|
| 目标类 | `report-store`-side L/T 槽（`launch-receipt` 等） | `launch-identity`、`terminal-closure`（P148 合约拆分的两类） |
| requestId / launchId | 沿用 P139 | `request-p149-li`、`request-p149-tc`；`launch-request-p149-li` |
| 槽路径 | 生产 4 槽 | 2 份合约槽由装置经生产 `createReplaySlotWindows` 预建（**六槽前提**，`prebuildShape=six-slot-contract-prebuild-rig`），**不接线**（`productionWiring=not-wired-evidence-only`） |
| 耐久查询 | 遗留聚合 | 断言 `LaunchIntentPublicationDurability` / `TerminalIntentPublicationDurability` 已证、`LaunchIdentityPublicationDurability` / `TerminalClosurePublicationDurability` 及遗留聚合 `LaunchPublicationDurability` / `TerminalPublicationDurability` 仍 `unproven` |
| 状态集 | absent / dispatched-unknown / corruption | 同左；**闭合三态，无 `void`** |
| premise 字段 | P139 字段 | 新增 `buildTags` / `volume` / `injection=process-kill` / `powerLossCovered=false` / `roundsPerCell=5` / `classes` / `stages` / `prebuildShape` / `productionWiring` / payload 字节+SHA-256 / 三条记录 hash（共 19 字段） |
| payload 固化 | L=632 B / T=2312 B | `launch-identity`=390 B、`terminal-closure`=519 B；两 fixture 恒等断言 payload == wire+LF、互不相等、>16 B、hash 引用闭合 |
| 机制令牌 | P139 三切点令牌 | `flush-1-executed` / `header-write-executed` / `flush-2-executed`，按阶段期望集：created/written=[]、data-synced=[flush1]、header-written=[flush1,header]、header-synced=[flush1,header,flush2] |

### 2.3 orphan 与 corruption 的分类次序

reopen 观察（每轮）与独立复算（`Get-P149Verdict.ps1`）共用同一判序，先定素材完整性、再分类：

1. **前提完整性前置**：七条路径（`prebuild-set.jsonl` + 4 生产槽 + identity 槽 + closure 槽）任一缺失、或 `prebuild-set.jsonl` 不一致、或六槽预建不完整 → 直接记 `corruption`（全局结构失败，fail-closed，绝不就地修复）。
2. **前提 intent 槽（R/C）存在性**：若目标槽已提交且非空（`dispatched-unknown`），但对应的前提 intent 记录缺失或其哈希与 premise 不一致 → 记为**孤儿（orphan）**；孤儿计入 `globalStructureOK=false`，但不并入 corruption 计数（二者分别计数、分别列示）。
3. **目标槽原始字节分类**（严格次序）：magic 不符 → corruption；payloadLen 字段 `< 16`（未提交/空槽）→ `absent`；`payloadLen == 0` → `absent`；payloadLen 与文件总长不自洽 → corruption；严格 UTF-8 + 严格 JSON 对象解析失败（含重复键/未知键）→ corruption；记录字段绑定（`launchId`/`requestId`/`intentRecordHash`/`completionHash`）与 premise/fixture 不符 → corruption；payload 字节或 SHA-256 与 premise/fixture 不符 → corruption；阶段形状不合法（阶段与令牌期望集不符、机制乱序/缺失）→ corruption；合法且落在允许状态集 → `absent` 或 `dispatched-unknown`。
4. **journal 绑定**：轮次与 journal 行必须一一对应（序号/prev 链/record hash 绑定）；断链或数量不符 → corruption（全局失败）。
5. **反例/门禁**：若出现 +L 反例则 disproven；若 corruption 或 orphan 非零或门失败则 unresolved；仅当三要件 (a)(b)(c) + 结构有效 + 门成立 + 三类计数闭合才为 `proven`。

即：**orphan 在「前提缺失但目标已提交」时先于目标槽内容判定被捕获；corruption 为 fail-closed 终判，且二者不互相吸收。**

### 2.4 载荷实测与固定 hash（本机 2027-01-02 实测，写入 `impl-matrix/premise.json`）

| 项 | 值 |
|---|---|
| `launch-identity` payload | 390 字节，SHA-256 `80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10` |
| `terminal-closure` payload | 519 字节，SHA-256 `a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca` |
| `launchIdentityIntentRecordHash` | `sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e` |
| `terminalClosureIntentRecordHash` | `sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824` |
| `terminalClosureCompletionHash` | `sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c` |

（`launch-identity` 记录无 completion 字段，故仅三类固定记录 hash。）

### 2.5 四个 PowerShell 脚本

- `Invoke-P149Matrix.ps1`：参数 `-Out` / `-Rounds`（仅允许 5）/ `-RepoRoot` / `-TestName`（默认 `^TestP149NativeDurabilityMatrix$`）；拒绝预置非 5 的 `PROOFRAIL_P149_ROUNDS`；`-Out` 安全路径检查（非空、无 `..`、非 reparse）；执行 `go test -count=1 -tags "p149native c6slot" -timeout 40m -run "<TestName>" ./internal/adapters`；`try/finally` 还原 `PROOFRAIL_P149_OUT` / `PROOFRAIL_P149_ROUNDS`；写 `matrix/run.log`（UTF-8 无 BOM + 归一 LF）；末行 `INVOKE-P149-MATRIX exitCode=... rounds=5 out=...`。
- `Get-P149Verdict.ps1`：独立复算器（不依赖 Go 裁定函数）。校验 premise（19 键 + payload fixture 解析 + 字节/SHA-256 一致 + premise 三条记录 hash 与 fixture 闭合 + `prebuildShape` / `productionWiring`）、plan（50 条精确）、journal（50 行/序号/prev 链）、rounds 清单；逐轮做严格键集、字段类型、marker（trace 前缀 + 机制令牌精确）、原始槽分类、阶段形状、允许态判定、孤儿计数（已提交 + 前提缺口）、journal 绑定、负/正对照与机制/反例计数，汇总 reconcile（absent/dispatched-unknown/corruption）、cut、A/B/C 与结构有效/门/顶判三态；交叉校验 `cut.json` / `reconcile.json` / 落盘 `verdict.json`；输出 P139 风格 `CLASS <name>: ...` / `GATE ...` / `VERDICT <...>`；`VERDICT: FAIL (n failures)` 退出 1，disproven 分支打印报告并退出 1，仅 proven+干净则 `P149 VERDICT OK` 退出 0。
- `New-P149Evidence.ps1`：白名单归档（`premise.json`、`journal.jsonl`、`payload\*.bin`、`matrix\{plan,cut,reconcile,verdict}.json` + 可选 `run.log`、`rounds\*\{round.json,marker.json,slot.bin\}`），**排除 store 目录**；staging + 双向大小/SHA-256 校验 + staging 卫生检查（无 store、无点文件/.tmp、无 reparse）+ 非覆盖 `Directory.Move`；拒绝多余参数/已存在目标/受保护路径；输出 `NEW-P149-EVIDENCE OK files=N bytes=B out=...`。
- `Test-P149Rig.ps1`：合成 50 轮夹具（payload fixtures、19 字段 premise、含 8 键 reopen 的 rounds、2 轮假 store 哨兵目录、`matrix/run.log`）做正面 + ~60 个负例自测；静态检查（4 脚本存在 / BOM+LF / 可解析 / 无内联 `$(if`）；`New-P149Evidence` 正反例（多参数、目标已存在、归档正例、无 store 目录、规范文件数 159、归档复核）；`Invoke-P149Matrix` 参数拒绝例（`-Rounds≠5`、环境 `ROUNDS≠5`、空 Out、不安全 TestName）；`finally` 清理 TEMP 工作目录；末行 `CHECKS: n/n`。

## 3 实际运行的命令与关键输出

| 项 | 命令 | 关键输出 |
|---|---|---|
| 格式化 | `gofmt -l internal\adapters\agent_runner_native_p149_windows_test.go` | 无输出（已格式化） |
| 静态检查 | `go vet -tags "p149native c6slot" ./internal/adapters` | 退出码 0，无告警 |
| 默认构建 | `go build ./...` | 退出码 0 |
| 聚焦测试 · precheck | `go test -count=1 -tags "p149native c6slot" -run "^TestP149ReopenPrecheckRejectsMissingPrebuild$" ./internal/adapters` | `ok github.com/larsonzh/prfrail/internal/adapters 2.409s` |
| 聚焦测试 · 退化臂 | `go test -count=1 -tags "p149native c6slot" -run "^TestP149MechanismDegradeFlushNotExecuted$" ./internal/adapters` | `ok github.com/larsonzh/prfrail/internal/adapters 2.261s` |
| 聚焦测试 · 裁定表 | `go test -count=1 -tags "p149native c6slot" -run "^TestP149VerdictStateRules$" ./internal/adapters` | `ok github.com/larsonzh/prfrail/internal/adapters 25.629s` |
| 50 轮矩阵 | `pwsh -NoProfile -File tools\p149-rig\Invoke-P149Matrix.ps1 -Out tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\impl-matrix` | 退出码 0；`ok github.com/larsonzh/prfrail/internal/adapters 19.576s`；`INVOKE-P149-MATRIX exitCode=0 rounds=5 out=...`（50 轮 = 10 切点 × 每格 N=5） |
| 双 shell 复算 · pwsh 7.7 | `pwsh -NoProfile -File tools\p149-rig\Get-P149Verdict.ps1 -EvidenceDir tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\impl-matrix` | 退出码 0，`VERDICT proven` |
| 双 shell 复算 · PS 5.1 | `powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Get-P149Verdict.ps1 -EvidenceDir tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\impl-matrix` | 退出码 0，输出与 pwsh **完全一致**，`VERDICT proven` |
| 双 shell 自测 · pwsh 7.7 | `pwsh -NoProfile -File tools\p149-rig\Test-P149Rig.ps1` | 退出码 0，`CHECKS: 107/107` |
| 双 shell 自测 · PS 5.1 | `powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Test-P149Rig.ps1` | `exit=0`，`CHECKS: 107/107` |

双 shell 复算一致输出（两种 shell 逐字节一致）：

```
CLASS launch-identity: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
CLASS terminal-closure: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true
VERDICT proven
```

落盘 `impl-matrix/matrix/verdict.json`：`verdict=proven`、`discriminationGate=true`、`totalRounds=50`、`corruption=0`、`orphans=0`、`journalBindings=50`、`premiseSatisfied=true`，两类均为 `roundsPlanned=25 / roundsObserved=25 / A=B=C=true / neg=10/10 / pos=5/5 / mech=5/5`。

落盘 `impl-matrix/matrix/reconcile.json`：两类各 25 轮，`absent=15 / dispatched-unknown=10 / corruption=0`。

证据文件计数（`impl-matrix` 排除 store）：159 个文件（含 `matrix/run.log`）。

## 4 未解决 / 已知限制

无。

（附注：`Get-P149Verdict.ps1` 头注已登记两处 PowerShell 宿主限制：① `ConvertFrom-Json` 不拒绝重复对象键（与 Go `evidence.Canonicalize` 严格解码不同），重复键严格性以 Go 裁定函数为准，PS 复算器不做自定义 JSON 解析；② 时间戳字段依赖 `-DateKind String`，仅 PS 5.1 与 PowerShell 7.5+ 支持，7.0–7.4 缺该参数时会 fail-closed。当前环境 pwsh 7.7 与 PS 5.1 实测通过。`Test-P149Rig.ps1` 自测 107/107 覆盖脚本参数、归档、分类与负例，不含 JSON 重复键例。）
