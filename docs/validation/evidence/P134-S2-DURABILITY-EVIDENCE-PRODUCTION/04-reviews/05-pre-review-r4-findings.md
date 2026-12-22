# P134 ⑤ r4 预检回执（fix8 三项复核 · V4 Pro 1 读 · 只读）

## 1. M1/M2/L1 闭合表

| 项 | 裁定 | 证据（file:line） |
|---|---|---|
| M1 | CLOSED | 守卫 `New-P134Evidence.ps1:40-48`：合并 `$args` + `$MyInvocation.UnboundArguments`（去重）后 `throw`；位于 `param()`（:34-37，仅 `-Root`/`-Out`）之后、`$ErrorActionPreference`/Add-Type/一切路径解析与文件系统操作之前（前置仅注释，实读确认）。反例 `Test-P134Rig.ps1:1468-1473`（全新目标 + `-Replace`）、`:1475-1480`（全新目标 + `-BogusSwitch`）：断言 exit=1 **且** 目标未创建 **且** 源 journal 哈希不变 **且** stderr 命中守卫消息——开关若被静默忽略则脚本会以 exit 0 建出归档，四项合取可区分两种拒绝原因。静态扫描：令牌清单 `Test-P134Rig.ps1:745-760`（16 令牌，含 `SetFileInformationByHandle`/`[switch]$Replace`/`$rollbackError`/`$switchDone` 等）；本人独立 grep 当前 `New-P134Evidence.ps1` 全令牌 0 命中，`02-tokens.txt` tokens-found=0，双 shell rig `archive-replace-surface-removed` PASS。 |
| M2 | CLOSED | 递归扫描 `Get-P134RecursiveItems` `Test-P134Rig.ps1:690-708`：BFS 自 `$work` 起，仅对 `PSIsContainer -and (Attributes -band ReparsePoint) -eq 0` 的目录入队——不跟随 junction/symlink（负例造出的 junction 被跳过，无环、无重复计数）。嵌套反例 `Test-P134Rig.ps1:1505-1509`：staging 置于 `$recognizedRoot`（:1424，`Join-Path $work` 普通目录，即识别目标 `$recognizedOut` 的父级）下，递归扫描恰检出 1 条且 `FullName -eq GetFullPath`，随后清除；终态扫描 `:1512-1513` 断言 `$work` 全树零残留。双 shell PASS（rig 74/75 行）。 |
| L1 | CLOSED | `Get-P134Verdict.ps1:1057-1065`（stdout）、`:1068-1088`（exit）两处 `ReadAllText` 包 try/catch，异常 → `Add-P134Failure` 结构化消息；读取变量仅在各自 try 块内引用（grep 4 处全在块内，无后续空引用）。反例 `Test-P134Rig.ps1:1484-1491`（stdout 以 `FileShare.None` 独占）、`:1493-1500`（exit 同法）：子进程 verifier 命中 IOException → 结构化失败，断言 exit=1 + stdout 含 `could not be read` + `GET-P134-VERDICT: FAIL`。双 shell PASS（rig 72/73 行）。 |

## 2. Findings

- **CRITICAL:** none
- **HIGH:** none
- **MEDIUM:** none
- **LOW:** `Get-P134RecursiveItems` 的 `Get-ChildItem -ErrorAction SilentlyContinue`（`Test-P134Rig.ps1:700`）——若 scratch 树内某子目录不可读，该子树会被静默排除在残留扫描之外。仅影响自检断言覆盖面，无生产影响；fix8 前的顶层扫描同为静默语义，属既有模式，不阻断收尾。

## 3. 新问题与机械读数

- 成功路径未受扰动：正例归档 exit 0（`23-archive-fix8.txt` 309 文件）；verdict fix8 双 shell PASS（21/22）；归档复验双 shell PASS（24/25）。
- 编码门禁：三脚本 `parseErrors=0 BOM=True CR=False`（BOM+LF，符合仓库约定）。
- 机械读数与输入包一致：双 shell rig 各 **75/75**；矩阵 **50 轮 / 10 单元 / 0 反例 proven**；三作用域门禁 `TOTAL_FAIL=0`；GATES SELFTEST **849/849**；契约 **4/4**；numstat +131/−19 与 `08-fix8.diff` 相符。
- 快速守卫抽查（`03-guard-quick.txt`）：replace/bogus 均 exit=1、created=False、guard-msg=True，正常调用无守卫消息——与反例断言一致。

## 4. Closeout：**Y**（不阻断收尾；1 条 LOW 为自检范围覆盖观察项，建议随附登记、无需返工）

PRE-REVIEW: PASS WITH NOTES
