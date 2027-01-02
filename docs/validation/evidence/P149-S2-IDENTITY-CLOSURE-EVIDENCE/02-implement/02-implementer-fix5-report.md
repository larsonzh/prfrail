# P149 · S2-IDENTITY-CLOSURE-EVIDENCE · ② 实现者 fix5 修复报告（夹具不可用时仍以包外固定基线判 corruption）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer`（fix5，`DeepSeek V4.1 Flash`）· 日期：2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 任务包：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix5-task.md`
- 输入：⑦ r3 复审报告 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r3.md`（1 Medium，`RE-REVIEW: FINDINGS`）
- 硬边界：仅修改 `tools/p149-rig/Get-P149Verdict.ps1`、`tools/p149-rig/Test-P149Rig.ps1`；未改 Go 测试/`Invoke-P149Matrix.ps1`/`New-P149Evidence.ps1`/生产代码/`docs/**`/`fix2-matrix`/既有报告/日志/矩阵；未 commit / push / gitee；未使用系统 `$env:TEMP`。

## 1 改动摘要（逐文件）

| 文件 | 修改前行数 | 修改后行数 | 修改前字节 | 修改后字节 | 修改后 SHA-256 |
|---|---:|---:|---:|---:|---|
| `tools/p149-rig/Get-P149Verdict.ps1` | 2426 | 2447 | 131961 | 133257 | `9ee3ba4488760ad64f30a1966cc581c2aa62652a3a333630ef04c3144996e5a5` |
| `tools/p149-rig/Test-P149Rig.ps1` | 1825 | 1946 | 111394 | 121458 | `574239440be83cd0e3f6487715a428a413aaa8f44b5a0fd39bb6bf73a3b9eefc` |

- 修改前读数取自 fix4 报告（与本轮起跑时一致）；行数为 LF 计数，字节为磁盘原始字节数。
- 编码：两份 PS 均为 UTF-8 with BOM + LF（`bom=True cr=0`），双 shell 解析错误为 0（见 §4.3）。
- Go 测试文件未改：`internal/adapters/agent_runner_native_p149_windows_test.go` 保持 236260 B / `db23e7b890af41c581db4b0d31f98281e503e9adb51f1dcec09208ac053d1b79`（与 fix4 一致）。

## 2 Medium 闭合 — FixtureUnavailable 分支保留包外固定基线校验

发现：夹具缺失/不可解析时，`Get-P149SlotClassification` 在夹具字节比较与 premise payload SHA-256 校验前即返回 `dispatched-unknown`，仅做哈希格式校验，漏报可证实的 corruption。

改动（`tools/p149-rig/Get-P149Verdict.ps1`）：

- `Get-P149SlotClassification` 的 `if ($FixtureUnavailable)` 早退分支（`:669-697`）在返回前按类取脚本内包外固定基线：launch-identity 使用 `P149BaselineLaunchIdentityPayloadBytes`/`Sha256`（390 B），terminal-closure 使用 `P149BaselineTerminalClosurePayloadBytes`/`Sha256`（519 B），见 `:675-680`。
  - payload 字节数不符固定基线 ⇒ `corruption=true`（默认 `state=corruption`），detail `slot payload bytes do not match the fixed P149 baseline`（`:681-684`）。
  - payload SHA-256 不符固定基线 ⇒ `corruption=true`（默认 `state=corruption`），detail `slot payload sha256 does not match the fixed P149 baseline`（`:685-688`）。
  - 固定基线通过且既有内在校验通过 ⇒ 保持 `state=dispatched-unknown`、`found=true`、`decodeOk=true`、`corruption=false`（`:689-697`）。
- 保留既有内在校验：magic/长度/UTF-8/JSON 对象/recordHash 格式/类字段绑定/记录绑定均在早退前执行（`:532-668`）；夹具不可用只跳过依赖夹具原件的逐字节比较，不再跳过固定基线。
- 正常路径（夹具可用）未改动：仍执行夹具 recordHash 比较与 payload 字节/SHA-256 比较（`:698-711`）。
- 输入不足语义未改：缺失夹具（`:1089-1096`）与不可解析夹具（`:1097-1104`）仍置 `$script:P149InputIncomplete = $true` 并调用 `Set-P149FixtureUnavailable`；输出分支仍跳过 `VERDICT unresolved`（`:2428-2431`），走 `VERDICT: FAIL (n failures)` 并 exit 1。
- 分类器说明注释同步更新（`:511-517`）。

## 3 测试补强 — `Test-P149Rig.ps1`

- 新增 helper：
  - `Invoke-P149MissingFixtureCorruptSlotMutation`（`:537-555`）：删除类夹具，将指定类 `*-slot-header-synced-1` 已提交槽的 `recordHash` 替换为另一格式合法哈希（`sha256:` + 64×`7`，同长度），并同步 round.json 与 journal 哈希链。
  - `Invoke-P149UnparseableFixtureMutation`（`:558-563`）：以截断 JSON（`{"schemaVersion":`）覆盖类夹具。
- 单 shell 负例（`Test-P149NegativeCase`）：
  - `missing-payload-fixture-corrupt-slot-recordhash`（`:1022-1027`）：缺 terminal-closure 夹具 + 篡改 terminal 已提交槽 recordHash ⇒ 断言含 `slot.bin classified corruption fail-closed: slot payload sha256 does not match the fixed P149 baseline`、`payload/terminal-closure.bin is missing`、`premise.json failed the pinned premise checks`、`VERDICT: FAIL (`；不含 `VERDICT unresolved`。
  - `unparseable-payload-fixture-input-incomplete`（`:1029-1034`）：截断 launch-identity 夹具 ⇒ 断言含 `payload/launch-identity.bin is not a valid class payload fixture`、`VERDICT: FAIL (`、`premise.json failed the pinned premise checks`；不含 `VERDICT unresolved` 与 `slot.bin classified corruption fail-closed`。
- 双 shell 组合断言（pwsh 7.7.1 + Windows PowerShell 5.1，均规范化 stdout/stderr 逐字符比较）：
  - 断言 A（扩展既有块 `:1618-1653`）：缺 launch-identity 夹具 + 合法槽 ⇒ exit 1、`VERDICT: FAIL (n failures)`（正则）、无 `VERDICT unresolved`、无 `slot.bin classified corruption fail-closed`、无 `fixed P149 baseline`（不计 corruption）；检查名 `missing-payload-fixture-verdict-fail-dual-shell`。
  - 断言 B（`:1655-1685`）：缺 terminal-closure 夹具 + 已提交槽 recordHash 改为另一格式合法哈希 ⇒ 输出含上述 corruption 诊断行、exit 1、`VERDICT: FAIL (n failures)`、无 `VERDICT unresolved`；检查名 `missing-payload-fixture-corrupt-slot-dual-shell`。
  - 断言 C（`:1687-1721`）：截断 launch-identity 夹具 ⇒ 输入不足诊断（`not a valid class payload fixture`）、exit 1、`VERDICT: FAIL (n failures)`、无 `VERDICT unresolved`、无 `slot.bin classified corruption fail-closed`、无 `fixed P149 baseline`；检查名 `unparseable-payload-fixture-input-incomplete-dual-shell`。

## 4 实跑与留档（原始日志，UTF-8 无 BOM + LF）

### 4.1 `Test-P149Rig.ps1` 双 shell

日志：`fix5-rig-pwsh.txt`（123 行 / 5236 B）、`fix5-rig-ps51.txt`（123 行 / 5236 B）；汇总 `fix5-rig-exitcodes.txt`（20 行 / 776 B）。两端日志逐字节一致。

```text
rig_ps51_version=5.1.26100.9711
rig_ps51_exit=0
rig_ps51_checks=CHECKS: 121/121
rig_ps51_fail_lines=0
rig_pwsh_version=7.7.1
rig_pwsh_exit=0
rig_pwsh_checks=CHECKS: 121/121
rig_pwsh_fail_lines=0
rig_logs_identical=True
rig_ps51_log_sha256=79979b37c7c48f0771d6ec5d9386b3cd011e823c9add789ca0f015fa2cb9d285
rig_pwsh_log_sha256=79979b37c7c48f0771d6ec5d9386b3cd011e823c9add789ca0f015fa2cb9d285
```

- 新/更新检查均 PASS（双 shell 相同）：
  - `PASS: negative-missing-payload-fixture-corrupt-slot-recordhash`
  - `PASS: negative-unparseable-payload-fixture-input-incomplete`
  - `PASS: missing-payload-fixture-verdict-fail-dual-shell`
  - `PASS: missing-payload-fixture-corrupt-slot-dual-shell`
  - `PASS: unparseable-payload-fixture-input-incomplete-dual-shell`
- `SKIP: new-evidence-rejects-round-leaf-reparse (host cannot create file symbolic links)` 为既有主机跳过项，配套静态检查 `PASS: static-new-evidence-round-leaf-reparse-guard` 通过；`CHECKS: 121/121`（旧 117 + 新增 4）。自测工作目录已清理（`rigDirs=0`）。

### 4.2 `fix2-matrix` 双 shell 复算

日志：`fix5-matrix-recompute.txt`（12 行 / 782 B）。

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

### 4.3 编码 / 解析 / 行数字节

日志：`fix5-encoding-parse.txt`（4 行 / 514 B）。

```text
tools\p149-rig\Get-P149Verdict.ps1 bytes=133257 lines=2447 bom=True cr=0 sha256=9ee3ba4488760ad64f30a1966cc581c2aa62652a3a333630ef04c3144996e5a5 pwshParseErrors=0 inlineIfSubexpr=False
tools\p149-rig\Test-P149Rig.ps1 bytes=121458 lines=1946 bom=True cr=0 sha256=574239440be83cd0e3f6487715a428a413aaa8f44b5a0fd39bb6bf73a3b9eefc pwshParseErrors=0 inlineIfSubexpr=False
D:\LZProjects\prfrail\tools\p149-rig\Get-P149Verdict.ps1 ps51ParseErrors=0
D:\LZProjects\prfrail\tools\p149-rig\Test-P149Rig.ps1 ps51ParseErrors=0
```

所有 `fix5-*.txt` 均为 UTF-8 无 BOM + LF（`bom=False cr=0`）：

| 日志 | 行数 | 字节 | SHA-256 |
|---|---:|---:|---|
| `fix5-encoding-parse.txt` | 4 | 514 | `533fc4a5ae6c7ef97d68d9684539722983c805537f9d3f3027c9f047d60e7279` |
| `fix5-matrix-recompute.txt` | 12 | 782 | `c90759b03286656b8c89a00fc6d3a1ac1cdd9daabaada4af6bac2df0ad11c06d` |
| `fix5-rig-exitcodes.txt` | 20 | 776 | `bd9a3bfd6d66fd3230fa26a3ab46308b4f9c257dffac139d04e1c6182e6e2b15` |
| `fix5-rig-ps51.txt` | 123 | 5236 | `79979b37c7c48f0771d6ec5d9386b3cd011e823c9add789ca0f015fa2cb9d285` |
| `fix5-rig-pwsh.txt` | 123 | 5236 | `79979b37c7c48f0771d6ec5d9386b3cd011e823c9add789ca0f015fa2cb9d285` |

## 5 范围与临时件纪律

- 改动仅限两文件（行数/字节见 §1）；Go 测试未改（sha 与 fix4 一致）；未改其他实现/报告/矩阵/`fix2-matrix` 现场。
- 未 commit / push / gitee；未使用系统 `$env:TEMP`；自测工作目录 `rig-selftest-*` 已清理并为 0。

## 6 未解决项

无。

IMPLEMENT: DONE
