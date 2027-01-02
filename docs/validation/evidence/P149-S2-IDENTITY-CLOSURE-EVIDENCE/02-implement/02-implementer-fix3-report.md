# P149 · S2-IDENTITY-CLOSURE-EVIDENCE · ② 实现者 fix3 修复报告（New-P149Evidence 非覆盖发布有界重试）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer`（fix3）· 日期：2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 任务包：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix3-task.md`
- 背景（只读）：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix2-report.md`
- 硬边界：仅修改 `tools/p149-rig/New-P149Evidence.ps1`；未改 `Get-P149Verdict.ps1`、`Test-P149Rig.ps1`、`Invoke-P149Matrix.ps1`、Go native 测试、生产代码、`docs/**`、既有报告/日志/证据矩阵；未 commit / push；未操作 gitee；未使用系统 `$env:TEMP`（子进程 TEMP/TMP 仅进程内重定向至 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/.gotmp`，位于切片 tmp 内）。

## 1 改动摘要（diff）

唯一改动文件：`tools/p149-rig/New-P149Evidence.ps1`

| 指标 | 修改前 | 修改后 | 变化 |
|---|---:|---:|---:|
| 行数 | 329 | 351 | +22 |
| 字节 | 15680 | 16480 | +800 |
| SHA-256 | `013ebe64e1b723be596c9b11ac92eb9c2652e8c025a107f78de853f650b2a9a2` | `a968b3255197558fe33b2a6f1a88459d34bd7702c090ae0393c34f4e444ec2cf` | — |

改动点（`tools/p149-rig/New-P149Evidence.ps1:312-340`）：

- 删除原「发布前并发预检 + 单次 `[System.IO.Directory]::Move($staging, $targetFull)`」；
- 替换为有界重试发布块：
  - `$publishAttempts = 10`（`:318`）、`$publishDelayMs = 150`（`:319`）——最多 10 次尝试、间隔 150ms；
  - 循环 `$attempt = 1..10`（`:322`）；**每次尝试前**执行 `Test-Path -LiteralPath $targetFull`（`:323`），若目标已存在立即 `throw ('New-P149Evidence: target appeared concurrently; refusing to overwrite: ' + $targetFull)`（`:324`），不覆盖目标；
  - `try { [System.IO.Directory]::Move($staging, $targetFull); $published = $true; break } catch { $publishLastError = $_.Exception }`（`:326-332`）——保留 `Directory.Move` 的非覆盖语义；
  - 非末次尝试失败后 `Start-Sleep -Milliseconds $publishDelayMs`（`:333-335`）；
  - 10 次全部失败时 `throw $publishLastError`（`:337-339`）——抛出最后一次异常；
  - 仅发布成功后才 `$createdStaging = $false`（`:340`）。
- 其余未改：全部前置校验、159 件 allow-list、staging 卫生检查、双向大小/SHA-256 校验、失败清理 staging（外层 `catch`）、`NEW-P149-EVIDENCE OK/FAIL` 输出格式与 `exit 0/1` 退出码。
- 风格：新增注释/消息全英文；无内联 `$(if ...)`；PS 5.1 与 pwsh 7.7.1 兼容。

## 2 编码 / 解析 / 行数字节（实测）

脚本（终端字节实测，原始日志 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-encoding-parse.txt`）：

```text
file=tools/p149-rig/New-P149Evidence.ps1
bytes=16480
bom=True
cr=0
lines=351
sha256=a968b3255197558fe33b2a6f1a88459d34bd7702c090ae0393c34f4e444ec2cf
pwshParseErrors=0
ps51ParseErrors=0
inlineIfSubexpr=False
```

- 编码：UTF-8 with BOM + LF（`bom=True cr=0`）；
- 解析：pwsh 7.7.1 0 错误；Windows PowerShell 5.1 0 错误；
- 无内联 `$(if ...)`；
- 日志 `fix3-encoding-parse.txt`：9 行 / 207 B，UTF-8 无 BOM + LF。

## 3 四条实跑结果

### 3.1 PS 5.1 `Test-P149Rig.ps1`

命令：`powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Test-P149Rig.ps1`（TEMP/TMP 进程内重定向至切片 `.gotmp`）

原始读数：

```text
RIG_PS51_EXIT=0
CHECKS: 115/115
failLines=0
```

关键项均 PASS：`new-evidence-archives-positive-fixture`、`new-evidence-archive-has-no-store-dirs`、`new-evidence-archive-canonical-count`、`new-evidence-archive-verifies`、`new-evidence-refuses-existing-target`、`new-evidence-rejects-missing-run-log`、`static-encoding-bom-lf-New-P149Evidence.ps1`、`static-parse-New-P149Evidence.ps1`、`static-no-inline-if-subexpr-New-P149Evidence.ps1`。

- 原始日志：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-rig-ps51.txt`（117 行 / 4887 B，UTF-8 无 BOM + LF）。
- 注：`SKIP: new-evidence-rejects-round-leaf-reparse (host cannot create file symbolic links)` 为该主机既有跳过项（配套静态守护 `static-new-evidence-round-leaf-reparse-guard` PASS），非本轮引入，亦不影响 `115/115`。

### 3.2 pwsh 7.7.1 `Test-P149Rig.ps1`

命令：`pwsh -NoProfile -File tools\p149-rig\Test-P149Rig.ps1`（pwshVersion=7.7.1，TEMP/TMP 同上）

原始读数：

```text
pwshVersion=7.7.1
RIG_PWSH_EXIT=0
CHECKS: 115/115
failLines=0
```

- 原始日志：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-rig-pwsh.txt`（117 行 / 4887 B，UTF-8 无 BOM + LF）。
- 双 shell 输出逐字节一致：两日志 SHA-256 均为 `A3CB202244D7AE58A9397E8A8C7AA2DC2474372594154E6A988E6F0A31C50A0E`（`rigLogsIdentical=True`）。

### 3.3 压力循环（归档后立即删除目标）

方法：源为 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix`（159 件规范文件 + 50 store 目录，只读未改动）；每轮调用 `New-P149Evidence.ps1 -Out tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix3-stress{,-pwsh}/out-<n>`，子进程退出后立即 `Remove-Item -Recurse -Force` 删除目标并复验目标消失，再进入下一轮；目标全部位于 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 内。

PS 5.1（10 轮）原始读数：

```text
run 1 exit=0 targetExists=True deleteImmediate=True PASS | NEW-P149-EVIDENCE OK files=159 bytes=133944 out=...\fix3-stress\out-1
...
run 10 exit=0 targetExists=True deleteImmediate=True PASS | NEW-P149-EVIDENCE OK files=159 bytes=133944 out=...\fix3-stress\out-10
FAILS=0/10
stagingResidue=0
baseLeftEntries=0
```

- 结果：10/10 PASS；日志 `fix3-stress-loop-ps51.txt`（13 行 / 1898 B，UTF-8 无 BOM + LF）。

pwsh 7.7.1（10 轮）原始读数：

```text
run 1 exit=0 targetExists=True deleteImmediate=True PASS | NEW-P149-EVIDENCE OK files=159 bytes=133944 out=...\fix3-stress-pwsh\out-1
...
run 10 exit=0 targetExists=True deleteImmediate=True PASS | NEW-P149-EVIDENCE OK files=159 bytes=133944 out=...\fix3-stress-pwsh\out-10
FAILS=0/10
stagingResidue=0
baseLeftEntries=0
```

- 结果：10/10 PASS；日志 `fix3-stress-loop-pwsh.txt`（13 行 / 1948 B，UTF-8 无 BOM + LF）。
- 两个压力父目录在循环结束后均已移除（`fix3-stress*` 目录数=0）。

### 3.4 编码 / 解析 / 行数字节

见 §2；原始日志 `fix3-encoding-parse.txt`（9 行 / 207 B，UTF-8 无 BOM + LF）。

## 4 临时件与工作区纪律

- 子进程 `TEMP`/`TMP` 仅进程内重定向至 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/.gotmp`（切片 tmp 内，未使用系统 `$env:TEMP`）。
- `Test-P149Rig.ps1` 工作目录位于 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/rig-selftest-*`：PS 5.1 运行由脚本自身清理完毕；pwsh 运行 `finally` 清理时遗留 9 个 `neg-*` 目录（删除瞬态占用，`-ErrorAction SilentlyContinue`），运行结束后已立即手工删除并复验 `rig-selftest-*` 目录数=0。此为自测工作目录清理残留，非 `New-P149Evidence.ps1` 产物（两次压力循环 `stagingResidue=0`）。
- 其余目录未变：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 顶层新增仅为 `02-implement/fix3-*.txt` 与本报告；未改 `fix2-matrix`、`impl-matrix` 或既有报告/矩阵/证据。
- wrapper 退出码汇总留档：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-rig-exitcodes.txt`（227 B，UTF-8 无 BOM + LF）。
- 未 commit / push / gitee。

## 5 未解决项

无。

IMPLEMENT: DONE
