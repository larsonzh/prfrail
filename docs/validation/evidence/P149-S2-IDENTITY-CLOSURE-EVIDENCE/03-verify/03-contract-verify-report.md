# P149 · S2-IDENTITY-CLOSURE-EVIDENCE · ③ 契约事实核对报告

- 角色：③ 契约事实核对（prfrail-tester）；日期：2027-01-02；工作区：`D:\LZProjects\prfrail`。
- 性质：只核对与报告；未修改任何生产代码、测试实现、`docs/CONTRACTS*`、准则、门表、`schemas/`、fixtures、`tools/gates/**`、P134/P136/P139 rig 或冻结证据；未 commit / push / gitee。
- 输入（磁盘为准）：`01-plan/01-proposal-r1.md`、`02-stop1/02-stop1-ruling.md`、`04-reviews/02-role1-r2.md`、`02-implement/02-implementer-task.md`、`02-implement/02-implementer-report.md`、5 个新增实现文件、生产代码与 `docs/CONTRACTS.md`。
- 采集环境：`go1.27.0 windows/amd64`、`pwsh 7.7.1`、`Windows PowerShell 5.1.26100.9711`、`Python 3.13.2`。

## 1 结论

**`CONTRACT VERIFY: PASS`**

无 Critical / High / Medium 发现，无结构冲突；1 条 Low（文档字面口径，非阻断）与 5 条 Info 观察。所有必须核对的契约事实均以磁盘字节、实际命令输出与独立复算（不依赖 Go/PS 复算器）取证通过，**不阻断进入 ④**。

## 2 实际运行命令与关键输出

### 2.1 零越界与编码

| 命令 | 退出码 | 关键输出 |
|---|---:|---|
| `git status --porcelain` | 0 | `M docs/DEV_PLAN.md`、`M docs/DEV_PLAN_EN.md`、`M docs/t027/REMAINING_SLICES.md`、`M docs/t027/REMAINING_SLICES_EN.md`；未跟踪：`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE-freedom-list.md`、`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`、`internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/` |
| `git diff --stat HEAD -- internal docs/CONTRACTS.md docs/CONTRACTS_EN.md docs/DELIVERY_DIRECTIVE.md docs/DELIVERY_DIRECTIVE_EN.md docs/validation/s1-exit.md docs/validation/s1-exit_EN.md tools/gates schemas testdata` | 0 | 空（零改动） |
| `git status --porcelain -- tools docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION docs/validation/evidence/P136-S2-PLAIN-LINK-DURABILITY-EVIDENCE docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL docs/validation/evidence/P125-S2-REAL-DISPATCH-PILOT docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION` | 0 | 仅 `?? tools/p149-rig/`（P134/P136/P139 rig 与冻结证据零改动） |
| `git -C d:\LZProjects\sessbridge status --porcelain`；`git status --porcelain -- .github` | 0 | 均为空 |
| `gofmt -l internal\adapters\agent_runner_native_p149_windows_test.go` | 0 | 空输出 |

编码/行尾/行数（逐文件读取原始字节）：

```
internal\adapters\agent_runner_native_p149_windows_test.go len=204556 bom=False cr=False lines=4644
tools\p149-rig\Invoke-P149Matrix.ps1 len=8554 bom=True cr=False lines=208
tools\p149-rig\Get-P149Verdict.ps1 len=119779 bom=True cr=False lines=2240
tools\p149-rig\New-P149Evidence.ps1 len=15544 bom=True cr=False lines=330
tools\p149-rig\Test-P149Rig.ps1 len=86093 bom=True cr=False lines=1517
```

（4 个 `.ps1` 行数 208 / 2240 / 330 / 1517 与 ② 报告一致；Go 文件 4644 行与 ② 报告一致；4 个 `.ps1` 与 Go 文件均 0 个 CJK 字符。）

归因说明：4 个修改的 `.md`（DEV_PLAN ±1 行、REMAINING_SLICES +28/-1 行，均为 P149 台账/解锁链登记）与 `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（step-0 简报/基线，MANIFEST 自注「步骤 0 初步，⑧a/⑧b 重建」）时间戳为 03:05–03:39，属步骤 0 脚手架；5 个实现文件时间戳为 04:17–05:08。② 实现增量为且仅为上述 5 个文件，未触及任何禁止路径。

### 2.2 静态与构建

| 命令 | 退出码 | 关键输出 |
|---|---:|---|
| `go build ./...` | 0 | 无输出 |
| `go vet ./...` | 0 | 无输出 |
| `go vet -tags "p149native c6slot" ./internal/adapters` | 0 | 无输出 |
| `go test -list 'TestP149' ./internal/adapters` | 0 | 无测试列出（默认构建排除 P149） |
| `go test -tags "p149native c6slot" -list 'TestP149' ./internal/adapters` | 0 | 列出 5 个：`TestP149NativeDurabilityHelper`、`TestP149VerdictStateRules`、`TestP149MechanismDegradeFlushNotExecuted`、`TestP149ReopenPrecheckRejectsMissingPrebuild`、`TestP149NativeDurabilityMatrix` |

### 2.3 Go 聚焦测试（`-count=1 -tags "p149native c6slot" ./internal/adapters`）

| 命令（`-run`） | 退出码 | 关键输出 |
|---|---:|---|
| `^TestP149VerdictStateRules$` | 0 | `--- PASS: TestP149VerdictStateRules (15.70s)`；`ok github.com/larsonzh/prfrail/internal/adapters 16.011s` |
| `^TestP149MechanismDegradeFlushNotExecuted$` | 0 | `--- PASS: TestP149MechanismDegradeFlushNotExecuted (0.01s)`；`ok ... 0.257s` |
| `^TestP149ReopenPrecheckRejectsMissingPrebuild$` | 0 | 4 子例（prebuild-set / production-slot / identity-slot / closure-slot）全 PASS；`ok ... 0.391s` |
| 三者合并 `-run`，`-v` | 0 | 3 个顶层测试全 `--- PASS`（15.85s / 0.01s / 0.20s）；`ok ... 16.396s` |

既有生产门禁回归测试（验证「只取证不接线」）：

| 命令 | 退出码 | 关键输出 |
|---|---:|---|
| `go test -count=1 -v -tags "c6slot" -run '^(TestP134PublicationDurabilityWiringC6Slot|TestP141C6SlotIntentGatesProvenIdentityClosureRefuse)$' ./internal/adapters` | 0 | 两测试 PASS；`ok ... 0.350s`。前者钉住 c6slot 证据集恰 3 条且顺序 = request-completion / launch-intent / terminal-intent、identity/closure 解析为 unproven；后者钉住 `RecordLaunchIdentity` / `RecordTerminalClosure` 拒绝串逐字（`...: process identity publication` / `...: terminal closure publication`）且不创建文件 |
| `go test -count=1 -v -run '^(TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows|TestAgentRunnerReplayStoreProductionRecordRequestRefusesWindows)$' ./internal/adapters` | 0 | 两测试 PASS；`ok ... 0.628s`（默认构建证据集 = 0 条） |

### 2.4 双 shell 独立复算（`impl-matrix`）

脚本签名：`Get-P149Verdict.ps1` 仅接受 `-Root`（`Get-P149Verdict.ps1:44-47`）；② 任务包与方案书 §C.2 均要求支持 `-Root`。

| 命令 | 退出码 | 关键输出 |
|---|---:|---|
| `pwsh -NoProfile -File tools\p149-rig\Get-P149Verdict.ps1 -Root tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\impl-matrix` | 0 | 见下方 4 行输出；379 字节 |
| `powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Get-P149Verdict.ps1 -Root tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\impl-matrix` | 0 | 与 pwsh **逐字节一致**（379 字节；两者 SHA-256 均 `AD1460F52D4F3B0D2E12D3C1D2D8447C7DC6A436F5A3CAEDF7F0B7BFC9D30C57`） |

```
P149 VERDICT OK
CLASS launch-identity: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
CLASS terminal-closure: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true
VERDICT proven
```

（另测 `-EvidenceDir <impl-matrix>`：报「找不到与参数名称 'EvidenceDir' 匹配的参数」，退出 1；见发现 I-1。任务包要求 `-Root`，脚本符合权威规格。）

### 2.5 双 shell 装置自测（`Test-P149Rig.ps1`）

| 命令 | 退出码 | 关键输出 |
|---|---:|---|
| `pwsh -NoProfile -File tools\p149-rig\Test-P149Rig.ps1` | 0 | 耗时 264.2s；`PASS: 107`、`FAIL: 0`；末行 `CHECKS: 107/107` |
| `powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Test-P149Rig.ps1` | 0 | 耗时 523.2s；`PASS: 107`、`FAIL: 0`；末行 `CHECKS: 107/107`；`Compare-Object` 行差异 = 0 |

自测覆盖（抽查 + 输出清单）：正例合成 50 轮夹具 → 复算器 exit 0；约 60 个负例/变异（缺轮/多轮、null/数组根、键大小写、字段类型、premise 篡改、payload 字节/SHA、launchId/requestId/completionHash/recordHash 绑定、越集状态、区间/阶段形状、trace 缺段/跳段、机制令牌缺失/乱序、sixSlotPrebuildComplete=false、prebuildSetConsistent=false、orphan present=false / hash 错配、corruption、可归属反例 → `VERDICT disproven`、跨类混合 → disproven、gate 失败、journal 摘要/链断、cut/reconcile/verdict 篡改）；静态检查（4 脚本存在 / BOM+LF / 可解析 / 无内联 `$(if...)`）；`New-P149Evidence` 正反例（多余参数拒绝、既有目标拒绝、归档 159 件、无 store、归档可复算）；`Invoke-P149Matrix` 参数拒绝（`-Rounds≠5`、环境 ROUNDS≠5、空/非空 Out、不安全 TestName）。

### 2.6 独立复算（Python，不依赖 Go/PS 复算器）

脚本 `tmp/.../03-verify/_independent_check.py` 直接读取 `impl-matrix` 字节并独立复算（严格 JSON 含重复键拒绝、magic/长度/总长/仅已提交严格 JSON/类字段/fixture 字节与 SHA、阶段允许集与形状、marker trace/令牌、journal prev 链、cut/reconcile/verdict 逐字段比对）：

```
inventory: non-store files = 159
fixture launch-identity: bytes=390 sha256=80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10 recordHash=sha256:30a4fe4ce7fdb834484180fe0299d24202c8cbfa07a34d41cc4394676d72a84c
fixture terminal-closure: bytes=519 sha256=a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca recordHash=sha256:d35af2f1a165c1bd083eaafa06a5e61ca66870c4fa9d4e0911c70d27b4267ac1
class stats:
  launch-identity: rounds=25 cells={'slot-created': 5, 'slot-written': 5, 'slot-data-synced': 5, 'slot-header-written': 5, 'slot-header-synced': 5} states={'absent': 15, 'dispatched-unknown': 10, 'corruption': 0} neg=10/10 pos=5/5 mechW=5 mechS=5 corruption=0 orphans=0 counterexamples=0 journalBindings=25
  terminal-closure: rounds=25 cells={'slot-created': 5, 'slot-written': 5, 'slot-data-synced': 5, 'slot-header-written': 5, 'slot-header-synced': 5} states={'absent': 15, 'dispatched-unknown': 10, 'corruption': 0} neg=10/10 pos=5/5 mechW=5 mechS=5 corruption=0 orphans=0 counterexamples=0 journalBindings=25
top verdict=proven gate=True totalRounds=50 corruption=0 orphans=0 journalBindings=50
problems=0
EXIT=0
```

文件构成（`impl-matrix`）：全量 509 文件 = 非 store 159 + store 350（50 轮 × 7）；159 = `premise.json` + `journal.jsonl` + `matrix/{plan,cut,reconcile,verdict}.json` + `matrix/run.log`（5）+ `payload/{launch-identity,terminal-closure}.bin`（2）+ 50 轮 × `{round.json,marker.json,slot.bin}`（150）。`matrix/run.log`：59 字节、无 BOM、无 CR，内容 `ok github.com/larsonzh/prfrail/internal/adapters   19.576s`。

逐轮 store 独立核对（50 轮）：每轮 store 恰 7 文件（`prebuild-set.jsonl` + 生产 R/C/L/T 四槽 + 两合同槽）；`rounds/<id>/slot.bin` 与 store 目标槽字节完全相同；前置播种记录（`launches/intent.request-p149-li.jsonl` / `terminals/terminal-intent.request-p149-tc.jsonl`）槽头已提交，其 `recordHash` 分别为 `sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e` / `sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824`，terminal-intent 内嵌 `intent.completion.recordHash = sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c`，均与 premise 三条固定 hash 一致；`bad=0`。

### 2.7 可重复性复跑（`03-verify/matrix-recheck`，不覆盖 `impl-matrix`）

| 命令 | 退出码 | 关键输出 |
|---|---:|---|
| `pwsh -NoProfile -File tools\p149-rig\Invoke-P149Matrix.ps1 -Out tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\03-verify\matrix-recheck` | 0 | `INVOKE-P149-MATRIX exitCode=0 rounds=5 out=...\matrix-recheck`；`ok github.com/larsonzh/prfrail/internal/adapters 9.694s`；总耗时 12s |
| 双 shell `Get-P149Verdict.ps1 -Root …\matrix-recheck` | 0 / 0 | 输出与 `impl-matrix` 相同且两 shell 逐字节一致（`VERDICT proven`） |
| `python _independent_check.py …/matrix-recheck` | 0 | 非 store 159 文件；`problems=0`；两类各 25/25、neg 10/10、pos 5/5、mech 5+5；`top verdict=proven` |

语义对比（`impl-matrix` vs `matrix-recheck`）：`premise.json`、两 payload、`matrix/plan.json`、`matrix/verdict.json`、`matrix/reconcile.json` SHA-256 全部相同；`matrix/cut.json` 仅 `pid` 与 `markerSha256` 不同（50/50 条 PID 不同，非 pid/hash 语义字段差异 = 0）；`journal.jsonl` 随 PID/摘要不同属预期。

### 2.8 归档真实数据试跑（`03-verify/archive-recheck`）

| 命令 | 退出码 | 关键输出 |
|---|---:|---|
| `pwsh -NoProfile -File tools\p149-rig\New-P149Evidence.ps1 -Root …\impl-matrix -Out …\03-verify\archive-recheck` | 0 | `NEW-P149-EVIDENCE OK files=159 bytes=132814 out=...\archive-recheck`；归档 159 文件、`store` 目录 = 0 |
| 双 shell `Get-P149Verdict.ps1 -Root …\archive-recheck` | 0 / 0 | 均 `VERDICT proven`（归档产物可被复算器验证） |

## 3 事实核对表

| # | 核对项 | 结果 | 证据 |
|---|---|---|---|
| 1.1 | 实现增量仅 5 个新文件；生产代码/CONTRACTS/准则/门表/schemas/fixtures/`tools/gates/**`/P134/P136/P139 rig/冻结证据零改动 | PASS | `git status`/`git diff` 见 §2.1；4 个被改 `.md` 为 step-0 登记、evidence 目录为 step-0 简报（MANIFEST 自注 ⑧a/⑧b 重建） |
| 1.2 | 编码/行尾/行数：`.go` 无 BOM+LF；4 个 `.ps1` 有 BOM+LF；208/2240/330/1517；`gofmt -l` 空 | PASS | §2.1 字节统计；`gofmt -l` 空、退出 0 |
| 2.1 | c6slot `publicationDurabilityProductionEvidence` 恰 3 条，顺序 = request-completion / launch-intent / terminal-intent；identity/closure 0 条 | PASS | `agent_runner_replay_store_c6_evidence.go:74-113`；`TestP134PublicationDurabilityWiringC6Slot` PASS（逐索引钉住 3 条与顺序） |
| 2.2 | 默认构建证据集 0 条（恒 unproven） | PASS | `agent_runner_replay_store.go:98` 共享声明为 nil；`TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` PASS（len=0，五名闭集全 unproven） |
| 2.3 | 预建后 identity/closure 仍恒 `unproven`；既有拒绝语义与拒绝串逐字不变 | PASS | `agent_runner_replay_store_c6_enable.go:118-134`（`activateReplaySlotsLocked` 只提升 3 类）；helper 断言 `LaunchIdentityPublicationDurability()`/`TerminalClosurePublicationDurability()` 为 `unproven`（`agent_runner_native_p149_windows_test.go:1425-1439`）；`TestP141C6SlotIntentGatesProvenIdentityClosureRefuse` PASS（精确串 `AgentRunner replay store publication durability unproven: process identity publication` / `...: terminal closure publication`） |
| 2.4 | `PrebuildReplaySlots` 仍只建/核四槽；`prebuild-set.jsonl` 现行格式不变 | PASS | `agent_runner_replay_store_c6_enable.go:236-260`（`replayPrebuildSlotPaths` 返回 R/C/L/T 4 路径）；`agent_runner_replay_store_c6_enable.go:50-75`（6 字段结构）；store 实测 `{"count":1,"createdAt":...,"kind":"agent-runner-replay-prebuild-set","recordHash":...,"requestIds":["request-p149-li"],"runId":"","schemaVersion":"1"}`（240 字节） |
| 2.5 | rig 以生产 `createReplaySlotWindows` 预建两合同槽（六槽前提）；premise 两字段如实 | PASS | `agent_runner_native_p149_windows_test.go:1441-1474`；50 轮 store 各含 6 槽 + prebuild-set（`bad=0`）；`premise.json`: `prebuildShape=six-slot-contract-prebuild-rig`、`productionWiring=not-wired-evidence-only` |
| 3.1 | 槽路径 `launches/identity.<launchId>.jsonl`（launchId=`launch-<requestId>` 且 `ValidID`）与 `terminals/terminal-closure.<requestId>.jsonl` | PASS | `agent_runner_replay_store_launches.go:282-284`（`pathForRequestID(launchID,"launches","identity.")`，校验 `ValidID`）；`agent_runner_replay_store_terminals.go:257-259`；store 实际路径；`CONTRACTS.md:247` |
| 3.2 | 固定 requestId/launchId；五切点与允许集（前 3 `{absent}`、后 2 `{dispatched-unknown}`）；corruption 不在允许集 | PASS | premise/fixtures/store 路径显式 `request-p149-li`/`launch-request-p149-li`/`request-p149-tc`；`CONTRACTS.md:310` 附件 C 表；`Get-P149Verdict.ps1:340-345` 与 Go `p149AllowedState`；独立 Python 复算全部 50 轮落允许集 |
| 3.3 | 载荷由生产构造器生成（canonical JSON + LF）；实测 390 / 519 字节；SHA-256 与 premise 一致；与生产 wire 字节同构；两类互异且 >16B；非 P139 632/2312 | PASS | `p149ClassPayloadFor`（`agent_runner_native_p149_windows_test.go:985-1045`）经 `launchIdentityRecordFor`/`terminalClosureRecordFor` → 生产 `NewAgentRunnerLaunchIdentityRecord`/`NewAgentRunnerTerminalClosureRecord`，`evidence.EncodeCanonical` + `\n` 与 `launchWire` 逐字节断言；独立 Python 验证 fixture 为 canonical JSON + LF、390/519、SHA 匹配、字节互异；≠632/2312 |
| 3.4 | 三类固定 hash 与固定播种记录一致；目标载荷与前置记录交叉绑定一致 | PASS | 50 轮 store 逐轮核对（§2.6）：launch-intent `sha256:94675461…`、terminal-intent `sha256:f3f736a3…`、completion `sha256:f3e0ab26…` 全部等于 premise；目标载荷 `intentRecordHash`/`completionHash`/`launchId`/`requestId` 与 premise/fixture 一致（Go 严格解码 + PS 分类 + Python 独立分类） |
| 4.1 | `impl-matrix` 159 件规范载荷（排除 store）、50 轮、premise/journal/payload/matrix 五件齐备 | PASS | §2.6 文件构成；`matrix/run.log` 存在；每轮 `round.json`/`marker.json`/`slot.bin` 恰 3 件 |
| 4.2 | 50 轮计数：2 类×5 切点×5；每类 25/25；neg 10/10 absent、pos 5/5 dispatched-unknown、mech 5/5+5/5；corruption=0、orphans=0、journalBindings=50、premiseSatisfied=true、discriminationGate=true；两态各自 proven | PASS | §2.4 双 shell 输出；§2.6 独立 Python 复算 `problems=0`；`verdict.json`/`reconcile.json`/`cut.json` 与独立重算逐字段相等 |
| 4.3 | 双 shell `Get-P149Verdict.ps1` 输出逐字节一致、退出 0、`VERDICT proven` | PASS | §2.4（379 字节同 SHA-256；exit 0/0） |
| 4.4 | 复算器不读 verdict 自证；分类次序（magic/长度/总长/仅已提交严格 JSON/类字段与字节 fixture → corruption；跨记录前置绑定 → orphan）；未提交中间态（payloadLen=0 且总长>16）一律 absent；corruption fail-closed 不判 disproven | PASS | `Get-P149Verdict.ps1:13-27,472-625`（分类与次序），`2162-2210`（stored verdict 最后才读）；Go `p149ClassifySlotBytes:1076-1138`、`p149RecomputeVerdict:2536-2548`（orphan）、`p149TopVerdict:2148-2177`（corruption 优先 → unresolved）；`TestP149VerdictStateRules` 与 `Test-P149Rig.ps1` 对应负例全过 |
| 4.5 | `Test-P149Rig.ps1` 双 shell 107/107 退出 0 | PASS | §2.5 |
| 4.6 | `New-P149Evidence.ps1` 排除 store、非覆盖、双向 SHA-256、归档产物可复算 | PASS | 代码 `New-P149Evidence.ps1:1-36,230-320`（白名单、staging 卫生、双向指纹、`Directory.Move` 非覆盖）；自测 107/107 含归档正反例；§2.8 真实数据 159 件/0 store/双 shell proven |
| 4.7 | Go 聚焦测试三项通过；50 轮可重复性复跑语义一致 | PASS | §2.3；§2.7 |
| 5.1 | 45.1% 统计分辨率注记（N=5 单格 0/5 的 95% 单侧上界）与「不得跨格/跨类合并外推」口径 | PASS | `CONTRACTS.md:247` 照录；`01-proposal-r1.md:121,149,186`；复算值 `1-0.05^(1/5)=0.4507`；复算器按类独立统计、门按类独立；无跨类合并计数 |
| 5.2 | 无禁止句式进入交付文本（断电安全/永久耐久/长期保证/跨前提普遍耐久/生产 identity·closure proven/S-G1·S-G8 解锁/平台等级升级） | PASS | 扫描 01-plan、02-implement（task+report）、4 个 `.ps1`、Go 测试文件：命中仅出现在方案书的禁止/边界声明（`01-proposal-r1.md:23,35,122,149`）；脚本与 Go 测试 0 命中禁止句式、0 CJK；② 报告 `proven` 均为证据级 |

## 4 A-1…A-10 支持度清单

| 断言 | 当前证据支持度 | 依据 / 备注 |
|---|---|---|
| A-1 零越界 | **支持（PASS）** | 5 个新文件；禁止路径零 diff；c6slot 证据 3 条（顺序 R-C/launch-intent/terminal-intent）、默认 0 条；identity/closure 恒 unproven；拒绝串由既有测试逐字钉住；`PrebuildReplaySlots` 仍四槽、prebuild-set 格式不变。备注：工作区含 step-0 的 4 个台账/计划 `.md` 修改与 P149 证据包脚手架（非实现改动，时间戳与内容可归因） |
| A-2 矩阵 | **支持（PASS）** | plan 恰 50 条且顺序/roundId/class/stage/index 精确；journal 50 条、seq 连续、prev 链 50/50；两类独立复算、无跨类合并 |
| A-3 允许集与结构 | **支持（PASS）** | 50/50 落允许集；corruption=0、orphans=0；prebuildSetConsistent=true、sixSlotPrebuildComplete=true；prerequisiteIntentPresent=true 且交叉绑定一致（50 轮 store 独立核对）；载荷逐字节匹配 premise 与 fixture；killed=true、exitCode≠0、错误字段空（omitempty，见 L-1）、PID 绑定一致 |
| A-4 区分力门 | **支持（PASS）** | 每类 neg 10/10 absent、pos 5/5 dispatched-unknown；全局 20/20 与 10/10；`discriminationGate=true`（双复算器 + 独立 Python 一致） |
| A-5 机制证据 | **支持（PASS）** | 每类 mechWritten=5、mechSynced=5；trace 精确前缀、令牌顺序精确（50 轮逐轮核对）；降级臂（flush #2 失败）C=false → unresolved（`TestP149MechanismDegradeFlushNotExecuted` PASS） |
| A-6 载荷冻结 | **支持（PASS）** | premise 含两类 payloadBytes/SHA-256 与三类固定 hash；fixture 与生产 wire 字节同构并逐字节断言；每轮已提交槽 payload 与 fixture 逐字节/摘要一致；两类互异且 >16B；390/519（非 632/2312） |
| A-7 独立复算 | **支持（PASS）** | 不读 verdict 自证；PS 5.1 与 pwsh 7.7.1 输出逐字节一致、退出 0、`VERDICT proven`；`Test-P149Rig.ps1` 107/107 双 shell；corruption fail-closed。备注：具体命令用 `-Root`（见 I-1）；PS 重复键限制已登记（I-2） |
| A-8 归档 | **机制已证；最终归档未到（部分支持）** | `New-P149Evidence.ps1` 在真实 `impl-matrix` 上产出 159 件、0 store、132,814 字节，归档产物双 shell 可复算为 proven；最终 `docs/validation/evidence/P149-.../` 全包 MANIFEST/SHA256SUMS 与逐件一致属 ⑧a/⑧b（当前该目录仅 step-0 初步件，MANIFEST 自注 ⑧a/⑧b 重建） |
| A-9 门禁 | **本步未评价（未执行）** | 属 ⑧ 门禁阶段：三作用域、SELFTEST 849/849 重跑、contracts 4/4、双语六形状 + numstat、G4b/G6-4、冻结件 SHA-256 恒等本步未跑；本步已证 `gofmt`/`go build`/`go vet`（默认+p149）/聚焦测试绿；step-0 基线 `.../00-step0/selftest-baseline.txt` 为 `SELFTEST: PASS 849/849` |
| A-10 收口与登记 | **本步未到（未执行）** | 报告对 `docs/validation/p149-s2-identity-closure-evidence{,_EN}.md`、台账完成段、ADR-075 尚未落盘（属 ⑧/⑨/⑩）；当前未 commit/push（符合）；P149 台账/DEV_PLAN 注册已在 step-0 落盘 |

## 5 覆盖矩阵（角色输出契约）

测试 diff：无（③ 角色只核对与报告，未改任何实现/测试/契约文件；新增实现 diff 归 ②）。

| 编号 | 测试 / 核对名 | 类型 | 对应测试点 |
|---|---|---|---|
| C-1 | `TestP149VerdictStateRules`（干净→proven；缺失/篡改/null/类型/键集/前提/绑定/孤儿/机制/反例等约 40 例） | 正例 + 反例 + 边界 | 方案 §D / A-2、A-3、A-4、A-5、A-7 |
| C-2 | `TestP149MechanismDegradeFlushNotExecuted`（flush #2 失败、令牌缺 `flush-2-executed`） | 崩溃/降级 | 方案 §F / A-5 |
| C-3 | `TestP149ReopenPrecheckRejectsMissingPrebuild`（缺 prebuild-set / 生产槽 / identity 槽 / closure 槽，4 子例） | 反例 + 边界 | 方案 §C.8 / A-3 |
| C-4 | `TestP149NativeDurabilityMatrix` 实跑 50 轮（2 类×5 切点×N=5，真实子进程 kill，页缓存保留） | 正例 + 崩溃注入 | 方案 §B/§E/§F / A-2、A-3、A-4、A-5、A-6 |
| C-5 | `Test-P149Rig.ps1` 107 项（正例夹具 + 约 60 负例/变异 + 静态 + 归档 + 参数拒绝） | 正例 + 反例 + 边界 | 方案 §D.8 / A-7、A-8 |
| C-6 | 双 shell `Get-P149Verdict.ps1`（`impl-matrix`、`matrix-recheck`、`archive-recheck`） | 正例 + 独立复算 | 方案 §D / A-7 |
| C-7 | 独立 Python 复算（不依赖 Go/PS 复算器；严格 JSON + 逐轮分类 + journal 链 + 三件 matrix 比对） | 正例 + 外部锚点 | 方案 §K 证据包自证 / A-2、A-3、A-4、A-6、A-7 |
| C-8 | 50 轮 store 独立核对（六槽 + prebuild-set + 前置记录 hash + `slot.bin` ≡ store 目标槽） | 正例 | 方案 §B/§C / A-1、A-3、A-6 |
| C-9 | 并发写入场景 | **不可测/不适用** | rig 为串行单写者（与 C6 单写者语义一致），本片无并发写入测试点 |
| C-10 | 真实数据归档试跑 `New-P149Evidence.ps1` → `archive-recheck`（159 件、0 store、双 shell proven） | 正例 | 方案 §C.3 / A-8（最终包待 ⑧b） |

不可测项（显式标注）：

- 最终证据包全包归档（全包 MANIFEST/SHA256SUMS 与逐件 SHA-256 一致、编码/CR=0 全树）：本步未执行，属 ⑧a/⑧b；本步仅以真实 `impl-matrix` 试跑归档脚本（159 件、0 store、可复算）。
- A-9 全部门禁与冻结件恒等校验：本步未执行，属 ⑧ 门禁阶段（本步仅 `gofmt`/`build`/`vet`/聚焦测试 + step-0 基线引用）。
- A-10 报告对/台账完成段/ADR-075/⑩ 授权停点：未到，属 ⑧/⑨/⑩。
- 物理断电、页缓存丢失、其它平台/文件系统、SMB/共享卷、长期行为：premise 明确不覆盖（`powerLossCovered=false`），不属于本片证据主张（也不得作此类宣称）。

## 6 发现清单

**Critical：无。High：无。Medium：无。** 均不阻断进入 ④。

### Low（非阻断，文档口径）

- **L-1 | `round.json` 的空错误字段以 `omitempty` 省略**
  - 位置：`internal/adapters/agent_runner_native_p149_windows_test.go:266-268`（`error`/`killError`/`reapError` 均 `omitempty`）；`tools/p149-rig/Get-P149Verdict.ps1:1378,1449`（作为可选键，缺省视空、出现须空字符串）；Go `p149RoundOptionalKeys` 同。
  - 事实：全部 50 轮 `round.json` 均不含这三个键（等价「错误字段空」）；② 任务包「严格 schema」字面列出该三键；两套复算器均接受缺省并在出现时要求空字符串。
  - 最小修复：仅文档口径登记（本片不建议改码）；若要求字面存在键，另片去掉 `omitempty` 并同步复算器。
  - 是否阻断 ④：否。

### Info（非阻断观察）

- **I-1 | 复算器参数名为 `-Root`，③ 任务包/② 报告写作 `-EvidenceDir`**
  - 位置：`tools/p149-rig/Get-P149Verdict.ps1:44-47`（仅 `-Root`）；`02-implement/02-implementer-report.md:85-86`（记为 `-EvidenceDir` 运行）。
  - 事实：`-EvidenceDir` 实跑报「找不到与参数名称 'EvidenceDir' 匹配的参数」，退出 1；② 任务包与方案书 §C.2 均明确要求支持 `-Root`，脚本符合权威规格；以 `-Root` 双 shell 复跑逐字节一致、退出 0、`VERDICT proven`。
  - 最小修复：仅更正报告/任务包中的命令写法（无需改脚本）。
  - 是否阻断 ④：否。
- **I-2 | PS 复算器 `ConvertFrom-Json` 不拒绝重复对象键**
  - 位置：`tools/p149-rig/Get-P149Verdict.ps1:32-42`（头注登记）。
  - 事实：Go `evidence.Canonicalize` 为严格权威；PS 侧以严格键集与类型校验补齐，重复键严格性不由 PS 判定；已在 ② 报告登记。
  - 是否阻断 ④：否（已知限制）。
- **I-3 | 归档件不含 `store/`，前置 L/T 槽字节无法从归档独立重读**
  - 位置：方案 §C.8/§D.4；`New-P149Evidence.ps1:1-14,230-244`。
  - 事实：PS 复算器核对 `round.reopen.prerequisiteIntentPresent/RecordHash` 与 premise/round/journal 绑定（round.json 受 journal `roundSha256` 约束）；现场运行由 Go rig 经生产 `LaunchReceipt()`/`TerminalIntent()` 回读；我已对 `impl-matrix` 全部 50 个 store 逐轮核对前置记录 hash 与 premise 一致（`bad=0`）。属已披露设计边界。
  - 是否阻断 ④：否。
- **I-4 | 方案 §D.7 的「规范摘要行」示例与实际 P139 风格多行输出形式不同**
  - 位置：`01-proposal-r1.md:105-106`；实际输出见 §2.4。
  - 事实：实际为 `P149 VERDICT OK` + 每类 `CLASS …` + `GATE …` + `VERDICT …`，字段内容等价、双 shell 逐字节一致；② 任务包明确要求 P139 风格。
  - 是否阻断 ④：否。
- **I-5 | ② 实现报告未重述 45.1% 与「不得跨格/跨类合并外推」边界句**
  - 位置：`CONTRACTS.md:247`、`01-proposal-r1.md:121,149,186` 有照录；`02-implementer-report.md` 未重复。
  - 事实：方案与契约口径正确；最终报告对（A-10）必须照录该统计分辨率与范围边界句。
  - 是否阻断 ④：否（提示 ⑧/⑩ 落盘时补齐）。

## 7 临时产物清单

路径均在 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/`（未写仓库其它位置）：

| 路径 | 说明 | 状态 |
|---|---|---|
| `03-contract-verify-report.md` | 本报告（UTF-8 BOM + LF） | 保留（交付件） |
| `_independent_check.py` | 独立 Python 复算脚本（不依赖 Go/PS 复算器） | 保留给主控复核 |
| `matrix-recheck/` | 50 轮可重复性复跑（509 文件，含 store；不覆盖 `impl-matrix`） | 保留给主控复核 |
| `archive-recheck/` | `New-P149Evidence.ps1` 真实数据归档试跑（159 文件，0 store） | 保留给主控复核 |
| `verdict-pwsh.txt` / `verdict-ps51.txt` | 双 shell 复算 `impl-matrix` 原始输出 | 保留给主控复核 |
| `verdict-recheck-pwsh.txt` / `verdict-recheck-ps51.txt` | 双 shell 复算 `matrix-recheck` 原始输出 | 保留给主控复核 |
| `rig-selftest-pwsh.txt` / `rig-selftest-ps51.txt` | 双 shell 自测 107/107 原始输出 | 保留给主控复核 |
| `invoke-matrix-recheck.log` | 矩阵复跑驱动日志 | 保留给主控复核 |

未改动 `impl-matrix`（只读）；未清理上述保留件（供主控复核；⑧c 统一清理）。

TEST: DONE
