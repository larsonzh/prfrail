# P149 · S2-IDENTITY-CLOSURE-EVIDENCE · ② 实现者 fix4 修复报告（Go 严格 JSON 非 JSON 空白 + PS 缺夹具输入不足）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer`（fix4）· 日期：2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 任务包：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix4-task.md`
- 输入：⑦ r2 复审报告 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r2.md`（1 Medium + 1 Low，`RE-REVIEW: FINDINGS`）
- 硬边界：仅修改 `internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/Get-P149Verdict.ps1`、`tools/p149-rig/Test-P149Rig.ps1` 三文件；未改 `Invoke-P149Matrix.ps1`、`New-P149Evidence.ps1`、生产代码、`docs/**`、`fix2-matrix` 或既有报告/日志/矩阵；未 commit / push；未操作 gitee；未使用系统 `$env:TEMP`（子进程 TEMP/TMP 仅在进程内重定向至切片 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/.gotmp`，运行后已复验为空）。

## 1 改动摘要（逐文件）

| 文件 | 修改前行数 | 修改后行数 | 修改前字节 | 修改后字节 | 修改后 SHA-256 |
|---|---:|---:|---:|---:|---|
| `internal/adapters/agent_runner_native_p149_windows_test.go` | 5231 | 5324 | 231598 | 236260 | `db23e7b890af41c581db4b0d31f98281e503e9adb51f1dcec09208ac053d1b79` |
| `tools/p149-rig/Get-P149Verdict.ps1` | 2370 | 2426 | 128489 | 131961 | `c0bbabadaae10ff6a64611048ea2290ec268848e5f641df334a3367306ca2d78` |
| `tools/p149-rig/Test-P149Rig.ps1` | 1784 | 1825 | 107793 | 111394 | `820349b3d343efa0c783adb6ed3225e6de39835e5bb0e92284e646c2d675a6b6` |

- 行数为 LF 字节计数（= `ReadAllLines` 行数），字节为磁盘原始字节数；修改前读数取自 fix4 起跑时实测（与 r2 报告所列 fix3 行数一致：5231 / 2370 / 1784）。
- 编码：Go 无 BOM + LF；两份 PS BOM + LF；解析见 §4.5。

## 2 Medium 闭合 — Go 严格 JSON 不再吞掉非 JSON 空白

发现：`p149TrimJSON` / `p149RawJSONObject` 在 `evidence.Canonicalize` 之前用 `bytes.TrimSpace` 吞掉 0x0B 等非 JSON 空白，导致合法 JSON 后附 0x0B 仍通过 Go 元数据严格校验。

改动（`internal/adapters/agent_runner_native_p149_windows_test.go`）：

- `p149TrimJSON`（`:505-507`）：改为**仅** `bytes.TrimPrefix(raw, []byte{0xEF,0xBB,0xBF})`，不再做任何空白裁剪；注释明确 0x0B 必须原样到达 `evidence.Canonicalize`（`:500-504`）。
- 新增 `p149IsJSONSpace`（`:509-513`，仅 0x20/0x09/0x0A/0x0D）与 `p149JSONSpaceCopy`（`:515-530`）；后者仅供根形状检查使用（判断副本），不改变传入 `Canonicalize` / `json.Unmarshal` 的原始字节。
- `p149RawJSONObject`（`:532-557`）：`body := p149TrimJSON(raw)` 直接作为 `evidence.Canonicalize(body)` 与 `json.Unmarshal(body, &object)` 的输入；`shape := p149JSONSpaceCopy(body)` 仅用于对象根 `{...}` 形状判断。重复键、非法 UTF-8、尾随数据/对象仍由 `Canonicalize` 拒绝。
- 同文件其余严格 JSON 路径一并去除 `bytes.TrimSpace`（审计结果全文件 0 处）：
  - `p149RawStrict`（`:643`）、`p149StrictField`（`:664`）、`p149StrictStringArrayField`（`:685`）、`p149StrictObjectField`（`:719`）、`p149DecodeRoundStrict` 可选字段（`:851`）改用 `p149JSONSpaceCopy`；
  - `p149ValidateDiskPlan`（`:2356-2361`）：BOM 剥离后原始字节入 `json.Unmarshal`，根形状/内部首字符检查改用 `p149JSONSpaceCopy` 副本；
  - `p149RecomputeVerdict` premise 失败分支（`:2456-2467`）：仅剥 BOM 后把原始字节交 `Canonicalize`，0x0B 直接报 `premise.json is not strict JSON`；
  - `p149ReadPlanEntriesStrict`（`:3150-3153`）：`p149TrimJSON` 仅剥 BOM，原始字节入 `json.Unmarshal`。
- 负例与保留项：
  - `rawJSONCases`（`:3553-3571`）新增 `valid object trailing newline` / `valid object trailing json whitespace` / `valid object with bom`（正例）及 `trailing vertical tab` / `leading vertical tab` / `trailing json whitespace then vertical tab`（0x0B 负例）；原有 `duplicate top-level key`、`duplicate nested key` 保留。
  - `TestP149VerdictStateRules` 新增两个端到端夹具负例（`:4256-4315`）：`premise-trailing-vertical-tab`、`round-trailing-vertical-tab`（合法 JSON 末尾附 `0x0B`）：分别断言 `unresolved/false`、严格 JSON/round invalid 诊断、且 `corruption=0`；既有重复键 premise/round 负例保留（`:4163-4245` 区间，未删除）。

## 3 Low 闭合 — PS 缺/坏载荷夹具走输入不足且不误计槽 corruption

发现：`Get-P149Verdict.ps1` 缺失/不可解析 `payload\<class>.bin` 只置前提不满足、未置 `$script:P149InputIncomplete = $true`，该类已提交槽因无比较基准被误计为 corruption。

改动（`tools/p149-rig/Get-P149Verdict.ps1`）：

- 新增 `Set-P149FixtureUnavailable`（`:486-505`）：标记 `$Entry.fixtureUnavailable = $true`，并从 premise（已基线锚定的）`launchIdentityIntentRecordHash` / `terminalClosureIntentRecordHash` / `terminalClosureCompletionHash` 回填 `intentHash` / `completionHash`，使不具备夹具时的绑定/orphan 检查仍以 premise 记录哈希为基准，而不是空串。
- 载荷夹具循环（`:1069-1086`）：缺失分支（`:1073-1075`）与不可解析分支（`:1083-1085`）均置 `$script:P149InputIncomplete = $true` 并调用 `Set-P149FixtureUnavailable`；`premiseSatisfied = $false` 保持不变。
- 载荷表项初始化（`:928-937`）新增 `fixtureUnavailable = $false`。
- `Get-P149SlotClassification`（签名 `:515-526`，新增 `-FixtureUnavailable` 参数）：
  - `-FixtureUnavailable` 时跳过与夹具的 `recordHash` 字节值比较（`:603-607`）；
  - 类绑定字段仍保留：`launchId` 派生绑定、`requestId` 绑定（`:612-640`）；`intentRecordHash` / `completionHash` 期望值非空时仍要求相等，仅当夹具不可用且期望值为空时退化为哈希格式校验（`:626-663`）；
  - 夹具不可用且槽已通过 magic/长度/UTF-8/JSON 对象/记录绑定等内在校验后，返回 `state=dispatched-unknown`、`found=true`、`decodeOk=true`、`corruption=false`（`:667-679`）——无法比对不再计为槽损坏；任何内在损坏（bad magic、长度不符、非法 JSON、绑定不符等）仍照常判 corruption；
  - 两处调用点均传入 `-FixtureUnavailable`：`Test-P149IndependentSlotCorruption`（`:705`）与主轮循环（`:1816`）；`payloadInfo.ok` 仍为 false，故依赖夹具字节/sha 的 stage shape 校验（`:1847+`）不会误报。
- 输出分支未改：`P149InputIncomplete` 为 true 时跳过 `VERDICT unresolved` 报告分支（`:2407`），最终走 `VERDICT: FAIL (n failures)` 并 `exit 1`。

测试（`tools/p149-rig/Test-P149Rig.ps1`）：

- 新增负例 `negative-missing-payload-fixture-input-incomplete`（`:981-984`）：拷贝合成夹具后删除 `payload\launch-identity.bin`，断言 exit 1、包含 `payload/launch-identity.bin is missing`、`premise.json failed the pinned premise checks`、`VERDICT: FAIL (`；不包含 `VERDICT unresolved` 与 `slot.bin classified corruption fail-closed`。
- 新增双 shell 一致性断言（`:1569-1600`）：对缺失夹具副本在 `pwsh` 与 PS 5.1 独立运行 `Get-P149Verdict.ps1`，断言两端 exit 1、规范化 stdout/stderr 逐字符一致、含 `VERDICT: FAIL (`、无 `VERDICT unresolved`、无 `slot.bin classified corruption fail-closed`；检查名 `missing-payload-fixture-verdict-fail-dual-shell`（单 shell 回退名为 `missing-payload-fixture-verdict-fail`）。
- 自测检查数：基线 115，新增 2 项后总数为 **117/117**（两端实测一致）。

## 4 实跑与留档（原始日志，UTF-8 无 BOM + LF）

### 4.1 gofmt / build / vet

日志：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-gofmt-build-vet.txt`（8 行 / 144 B）。

```text
gofmt_l_exit=0
gofmt_l_lines=0
go_build_exit=0
build_output=<empty>
go_vet_exit=0
vet_output=<empty>
go_vet_tags_exit=0
vet_tags_output=<empty>
```

### 4.2 聚焦 Go 测试

日志：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-go-test.txt`（27 行 / 1738 B）。

命令：`go test -count=1 -v -tags "p149native c6slot" -run 'TestP149VerdictStateRules|TestP149MechanismDegradeFlushNotExecuted|TestP149ReopenPrecheckRejectsMissingPrebuild|TestP149DirectEntryRejectsUnsafeOutput' ./internal/adapters`

```text
go_test_exit=0
--- PASS: TestP149VerdictStateRules (33.81s)
--- PASS: TestP149MechanismDegradeFlushNotExecuted (0.87s)
--- PASS: TestP149ReopenPrecheckRejectsMissingPrebuild (0.30s)
--- PASS: TestP149DirectEntryRejectsUnsafeOutput (0.25s)
PASS
ok      github.com/larsonzh/prfrail/internal/adapters   37.231s
```

（`TestP149VerdictStateRules` 内的 0x0B raw/夹具负例与保留的重复键负例均在本次运行中通过。）

### 4.3 `Test-P149Rig.ps1` 双 shell

日志：`fix4-rig-ps51.txt`（119 行 / 4997 B）、`fix4-rig-pwsh.txt`（119 行 / 4997 B）；汇总 `fix4-rig-exitcodes.txt`（11 行 / 389 B）。

```text
rig_ps51_version=5.1.26100.9711
rig_ps51_exit=0
rig_ps51_checks=CHECKS: 117/117
rig_ps51_fail_lines=0
rig_pwsh_version=7.7.1
rig_pwsh_exit=0
rig_pwsh_checks=CHECKS: 117/117
rig_pwsh_fail_lines=0
rig_logs_identical=True
rig_ps51_log_sha256=f7be400db02ecf0eb655e2621c7a514fca04f43a626bfd43e255a79994eca83f
rig_pwsh_log_sha256=f7be400db02ecf0eb655e2621c7a514fca04f43a626bfd43e255a79994eca83f
```

两端日志逐字节一致；新增检查均 PASS：

```text
PASS: negative-missing-payload-fixture-input-incomplete
PASS: missing-payload-fixture-verdict-fail-dual-shell
```

说明：`SKIP: new-evidence-rejects-round-leaf-reparse (host cannot create file symbolic links)` 为该主机既有跳过项，配套静态守护 `PASS: static-new-evidence-round-leaf-reparse-guard`，不影响 `117/117`（与 fix3 一致）。自测工作目录 `rig-selftest-*` 已清理（`rig_selftest_dirs_after=0`），`.gotmp` 为空（`gotmp_entries=0`）。

### 4.4 未改动矩阵双 shell 复算（`fix2-matrix`）

日志：`fix4-matrix-recompute.txt`（12 行 / 782 B）。

```text
HOST=ps51 EXIT=0
P149 VERDICT OK
CLASS launch-identity: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
CLASS terminal-closure: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true
VERDICT proven
HOST=pwsh EXIT=0
P149 VERDICT OK
CLASS launch-identity: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
CLASS terminal-closure: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true
VERDICT proven
```

### 4.5 编码 / 解析 / 行数字节

日志：`fix4-encoding-parse.txt`（5 行 / 698 B）。

```text
internal\adapters\agent_runner_native_p149_windows_test.go bytes=236260 lines=5324 bom=False cr=0 sha256=db23e7b890af41c581db4b0d31f98281e503e9adb51f1dcec09208ac053d1b79 gofmtListed=0
tools\p149-rig\Get-P149Verdict.ps1 bytes=131961 lines=2426 bom=True cr=0 sha256=c0bbabadaae10ff6a64611048ea2290ec268848e5f641df334a3367306ca2d78 pwshParseErrors=0 inlineIfSubexpr=False
tools\p149-rig\Test-P149Rig.ps1 bytes=111394 lines=1825 bom=True cr=0 sha256=820349b3d343efa0c783adb6ed3225e6de39835e5bb0e92284e646c2d675a6b6 pwshParseErrors=0 inlineIfSubexpr=False
d:\LZProjects\prfrail\tools\p149-rig\Get-P149Verdict.ps1 ps51ParseErrors=0
d:\LZProjects\prfrail\tools\p149-rig\Test-P149Rig.ps1 ps51ParseErrors=0
```

所有 `fix4-*.txt` 日志均为 UTF-8 无 BOM + LF（`bom=False cr=0`）：

| 日志 | 行数 | 字节 | SHA-256 |
|---|---:|---:|---|
| `fix4-encoding-parse.txt` | 5 | 698 | `bcd05980b176a6fff68335471a6de33d492e5763514f028865f0007e4c0c7aa8` |
| `fix4-go-test.txt` | 27 | 1738 | `dda1a24591c75d1454a09fe63aa3b916672762ac0278653e777d34ff350f2514` |
| `fix4-gofmt-build-vet.txt` | 8 | 144 | `52de0f83d04f9046bb2096e9e92fb77c517175e618f1dfb483d0de166426ba3e` |
| `fix4-matrix-recompute.txt` | 12 | 782 | `c90759b03286656b8c89a00fc6d3a1ac1cdd9daabaada4af6bac2df0ad11c06d` |
| `fix4-rig-exitcodes.txt` | 11 | 389 | `47eb334a071bba6804aa1973672f5825276279553f11174238c8ac0ed75d556c` |
| `fix4-rig-ps51.txt` | 119 | 4997 | `f7be400db02ecf0eb655e2621c7a514fca04f43a626bfd43e255a79994eca83f` |
| `fix4-rig-pwsh.txt` | 119 | 4997 | `f7be400db02ecf0eb655e2621c7a514fca04f43a626bfd43e255a79994eca83f` |

## 5 范围与临时件纪律

- 改动仅限三文件（行数/字节见 §1）；`Invoke-P149Matrix.ps1`、`New-P149Evidence.ps1`、`docs/**`、`fix2-matrix` 及既有报告/日志未改；`git status --porcelain` 无新增意外项（只含本切片既有未跟踪目录/文件）。
- 未 commit / push / gitee；未使用系统 `$env:TEMP`（各子进程 TEMP/TMP 仅在进程内重定向至 `.gotmp`，运行后为空）。
- 自测残留 `rig-selftest-*` 目录两端均已清理并复验为 0。

## 6 未解决项

无。

IMPLEMENT: DONE
