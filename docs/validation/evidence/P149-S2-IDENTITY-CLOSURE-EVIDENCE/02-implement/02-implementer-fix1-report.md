# P149 · S2-IDENTITY-CLOSURE-EVIDENCE · ② 实现者 fix1 修复报告（对应 ⑥ r1：1 Medium + 1 Low）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer`（fix1）· 日期：2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 任务包：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix1-task.md`
- 输入：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/06-independent-scan-r1.md`（1 Medium + 1 Low）、方案书 §C.3 / §D.8 / §N A-8（归档 159 件规范载荷含 `matrix/run.log`；路径安全）
- 硬边界：仅修改 `tools/p149-rig/New-P149Evidence.ps1` 与 `tools/p149-rig/Test-P149Rig.ps1`，并新增本报告（tmp）；未修改生产代码 / `docs/CONTRACTS*` / 准则 / 门表 / `schemas/` / fixtures / `tools/gates/**` / P134·P136·P139 rig 或冻结证据；未 commit / push；未操作 gitee。

## 1 修复文件清单与行数

| 文件 | 修改前 | 修改后 | 变化 |
|---|---:|---:|---:|
| `tools/p149-rig/New-P149Evidence.ps1` | 330 行 / 15544 B | 329 行 / 15680 B | -1 行 / +136 B |
| `tools/p149-rig/Test-P149Rig.ps1` | 1517 行 / 86093 B | 1617 行 / 93145 B | +100 行 / +7052 B |
| `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix1-report.md` | 新建 | 本报告 | — |

- 编码/行尾（终端字节实测）：两脚本均 `bom=True cr=0`（UTF-8 with BOM + LF）。
- 解析：pwsh 7.7.1 与 Windows PowerShell 5.1 的 `[System.Management.Automation.Language.Parser]::ParseFile` 均 `errors=0`；两脚本均无内联 `$(if ...)`（自测静态检查 `static-no-inline-if-subexpr-*` 两 shell 均 PASS）。
- 范围外零改动佐证：`Get-P149Verdict.ps1` = 119779 B、`Invoke-P149Matrix.ps1` = 8554 B、`internal/adapters/agent_runner_native_p149_windows_test.go` = 204556 B，与 `06-independent-scan/06-input-list.md` 基线逐项一致。

## 2 逐条闭合证据（⑥ r1）

### 2.1 Medium（闭合）：`matrix\run.log` 必需 + 固定 159 件

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 头注更新 | `tools/p149-rig/New-P149Evidence.ps1:5-17` | 明确 `matrix\run.log` 为必需源文件，必需叶子/目录须为 regular 且非 reparse；allow-list 固定 159 件 = premise (1) + journal (1) + payload (2) + matrix 5 件（plan/cut/reconcile/verdict/run.log）+ 50×3 rounds (150)；staging 创建前断言 159 |
| 必需顶层列表 | `New-P149Evidence.ps1:200-204` | `matrix\run.log` 已并入必需列表（`:202`）；删除 `$runLogPath` / `$hasRunLog` 可选判断分支 |
| sourceMap 构造 | `New-P149Evidence.ps1:225-237` | `matrix\run.log` 无条件加入 sourceMap（`:230`）；删除 `if ($hasRunLog)` 条件分支 |
| 159 断言 | `New-P149Evidence.ps1:238-240` | `if ($sourceMap.Count -ne 159) { throw ('New-P149Evidence: source allow-list must contain exactly 159 files, got ' + $sourceMap.Count) }`；位于 staging 创建之前 |
| 双向校验保留 | `New-P149Evidence.ps1:292-298` | `$stagedActualCount -ne $sourceMap.Count` 保留；sourceMap 已钉住 159 ⇒ 归档文件数必为 159 |
| 缺失 run.log 行为 | 同上 | 必需检查抛出 `New-P149Evidence: source is missing required file: matrix\run.log`；失败发生在目标父目录/staging 创建之前 ⇒ exit 1，无目标目录、无 staging 残留 |

- 自测新增：`tools/p149-rig/Test-P149Rig.ps1:1476-1504`，`Add-P149Check -Name 'new-evidence-rejects-missing-run-log'`（`:1504`）。用 `Move-Item` 临时移走合成夹具 `matrix\run.log`，`try/finally` 保证恢复；断言 exit=1、目标不存在、staging 残留为 0、stdout 提及 `matrix\run.log`、夹具已恢复。双 shell 均 **PASS**。
- 真实源验证：归档 `files=159`、无 store、`matchesBaseline=True`（§3.2）；缺失 `matrix\run.log` 双 shell 均 exit 1、无目标/staging，且恢复后原始摘要一致（§3.4）。

### 2.2 Low（闭合）：轮次叶子逐项拒绝 reparse point

| 修复点 | 落位（file:line） | 证据 |
|---|---|---|
| 轮次叶子校验 | `tools/p149-rig/New-P149Evidence.ps1:220-222` | `foreach ($fileName in @('round.json', 'marker.json', 'slot.bin'))` 内改为 `Assert-P149SourceRegularLeaf`（函数定义 `:125`，同时校验 `Test-Path -PathType Leaf` 与 `Get-Item -Force` 的 `ReparsePoint` 属性）；rounds 目录本身 reparse 拒绝保留于 `:217-219` |
| 动态负例（host-gated） | `tools/p149-rig/Test-P149Rig.ps1:1506-1560` | 先在临时工作区探测本机能否创建文件符号链接；可创建时将 `launch-identity-slot-created-1\slot.bin` 替换为指向有效备份文件的符号链接，断言归档失败、目标不存在、无 staging 残留，`finally` 恢复原字节；不可创建时输出 `SKIP: new-evidence-rejects-round-leaf-reparse (host cannot create file symbolic links)`，不伪造通过、不计入检查数 |
| 静态守卫（恒执行） | `tools/p149-rig/Test-P149Rig.ps1:1562-1571` | `Add-P149Check -Name 'static-new-evidence-round-leaf-reparse-guard'`（`:1571`）：可读 regex 断言 round 叶子循环体调用 `Assert-P149SourceRegularLeaf`，且脚本中不存在旧式 leaf-only `Test-Path ... -PathType Leaf` 片段；双 shell 均 **PASS** |

本机实测（pwsh 7.7.1 与 PS 5.1）符号链接创建均因「需要管理员权限」失败 ⇒ 动态负例如实 SKIP；静态守卫恒执行并 PASS。

## 3 实际命令与输出

### 3.1 双 shell 自测（`Test-P149Rig.ps1`）

pwsh 7.7.1：

```text
pwsh -NoProfile -File tools\p149-rig\Test-P149Rig.ps1
PASS: new-evidence-rejects-missing-run-log
SKIP: new-evidence-rejects-round-leaf-reparse (host cannot create file symbolic links)
PASS: static-new-evidence-round-leaf-reparse-guard
CHECKS: 109/109
EXIT=0
```

Windows PowerShell 5.1：

```text
powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Test-P149Rig.ps1
PASS: new-evidence-rejects-missing-run-log
SKIP: new-evidence-rejects-round-leaf-reparse (host cannot create file symbolic links)
PASS: static-new-evidence-round-leaf-reparse-guard
CHECKS: 109/109
EXIT=0
```

原 107 项保持全过（pwsh 输出与 ⑥ r1 基线逐项比对）：

```text
exit=0 baselinePass=107 newPass=109 missingOriginal=0 newChecks=2
EXTRA-CHECK: PASS: new-evidence-rejects-missing-run-log
EXTRA-CHECK: PASS: static-new-evidence-round-leaf-reparse-guard
```

新增 2 项已计入 `CHECKS: 109/109`；动态 reparse 负例在本机为 SKIP（不计入通过；若主机可创建文件符号链接则为 110 项）。

### 3.2 真实 `impl-matrix` 归档（新 `New-P149Evidence.ps1`）

```text
pwsh -NoProfile -File tools\p149-rig\New-P149Evidence.ps1 -Root tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\impl-matrix -Out tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\06-independent-scan\fix1-archive-test
targetExistsBefore=False
NEW-P149-EVIDENCE OK files=159 bytes=132814 out=D:\LZProjects\prfrail\tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\06-independent-scan\fix1-archive-test
EXIT=0
archiveFiles=159 storeDirs=0 matchesBaseline=True
```

归档树 159 个文件与源 159 件规范载荷逐件（相对路径|字节|SHA-256）一致；无 `store` 目录。

### 3.3 归档双 shell 复算（`Get-P149Verdict.ps1 -Root ...`）

pwsh 7.7.1 与 Windows PowerShell 5.1 退出码均为 0，输出逐字节一致（`identical=True`）：

```text
P149 VERDICT OK
CLASS launch-identity: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
CLASS terminal-closure: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven
GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true
VERDICT proven
```

### 3.4 真实源缺失 `matrix\run.log` 负验证与恢复

基线（归档/负验证前）：`baselineRows=159 aggSha256=294c106b0a906e64376b1ac81b3e389826b662bd62af2df1fb4b2fba485279cc`。

执行方式：将 `impl-matrix\matrix\run.log` 临时 `Move-Item` 到系统 TEMP 备份，`try/finally` 内以 pwsh 与 PS 5.1 分别运行 `New-P149Evidence.ps1 -Root <impl-matrix> -Out ...\fix1-missing-runlog-out-{pwsh,ps51}`，`finally` 中移回原路径。

```text
--- pwsh missing matrix\run.log ---
NEW-P149-EVIDENCE FAIL: New-P149Evidence: source is missing required file: matrix\run.log
EXIT=1
--- Windows PowerShell 5.1 missing matrix\run.log ---
NEW-P149-EVIDENCE FAIL: New-P149Evidence: source is missing required file: matrix\run.log
EXIT=1
targetPwshExists=False targetPs51Exists=False stagingResidue=0 runLogRestored=True
```

恢复后源目录校验：

```text
postRows=159 postAggSha256=294c106b0a906e64376b1ac81b3e389826b662bd62af2df1fb4b2fba485279cc matchesBaseline=True aggMatchesBaseline=True runLogSize=59
implMatrixAllFiles=509 storeDirs=50
premise.json vs premise.json equal=True
matrix-plan.json vs matrix\plan.json equal=True
matrix-cut.json vs matrix\cut.json equal=True
matrix-reconcile.json vs matrix\reconcile.json equal=True
matrix-verdict.json vs matrix\verdict.json equal=True
```

即 `impl-matrix` 仍为 159 规范文件（509 总文件 = 159 规范 + 50 store 目录内 350 文件）、原始摘要未变，且与 ⑥ r1 扫描快照 `06-raw-gates` 的 5 件副本逐件一致。

### 3.5 编码 / 行尾 / 解析实测

```text
tools\p149-rig\New-P149Evidence.ps1 bytes=15680 lines=329 bom=True cr=0
tools\p149-rig\Test-P149Rig.ps1 bytes=93145 lines=1617 bom=True cr=0
--- pwsh 7.7.1 ---
parse tools\p149-rig\New-P149Evidence.ps1 errors=0
parse tools\p149-rig\Test-P149Rig.ps1 errors=0
--- Windows PowerShell 5.1 ---
parse tools\p149-rig\New-P149Evidence.ps1 errors=0
parse tools\p149-rig\Test-P149Rig.ps1 errors=0
```

## 4 diff 摘要

### 4.1 `tools/p149-rig/New-P149Evidence.ps1`（-1 行）

- 头注：更新必需源说明，新增「固定 159 件 allow-list」与「所有必需叶子/目录非 reparse」描述。
- 必需列表：`matrix\run.log` 并入必需顶层列表；删除 `$runLogPath` / `$hasRunLog` 可选分支。
- 轮次叶子：`Test-Path -PathType Leaf` 检查替换为 `Assert-P149SourceRegularLeaf`（覆盖 reparse 拒绝，错误消息带 `rounds\<round>\<leaf>` 标签）。
- sourceMap：`matrix\run.log` 无条件下加入；删除可选条件加入分支；新增 `$sourceMap.Count -ne 159` 明确抛错断言。
- 未改动：staging 卫生检查、逐件双向 size/SHA-256 校验、非覆盖发布与失败清理逻辑。

### 4.2 `tools/p149-rig/Test-P149Rig.ps1`（+100 行）

- 头注：登记新增归档守卫自测（`matrix\run.log` 必需负例、host-gated 叶子 reparse 负例、静态叶子守卫）。
- 新增 `new-evidence-rejects-missing-run-log`：`try/finally` 移走/恢复合成夹具 `matrix\run.log`，断言 exit=1、目标不存在、staging 残留 0、输出含 `matrix\run.log`、夹具恢复成功。
- 新增 host-gated `new-evidence-rejects-round-leaf-reparse`：探测文件符号链接能力；可创建则实际替换 `slot.bin` 测试并恢复；否则输出 `SKIP:`（不伪造通过）。
- 新增 `static-new-evidence-round-leaf-reparse-guard`：regex 断言 round 叶子循环调用 `Assert-P149SourceRegularLeaf` 且无旧 leaf-only `Test-Path ... -PathType Leaf` 片段。
- 原 107 项检查全部保留且通过；本机总检查数 107 → 109（新增 2 项）。

## 5 未解决项

无。

IMPLEMENT: DONE
