# P134 ③ 复验报告（fix8 实派复验 · prfrail-tester / DeepSeek V4.1 Flash · 2026-12-22）

- 范围：只读复验（未改任何文件；复跑 rig 只使用 `%TEMP%` 自清理临时区，复核后 `git status` 仍为 36 项已暂存、0 未暂存、0 未跟踪，rig 临时区为 0）。
- 我独立复跑了一次 `Test-P134Rig.ps1`（pwsh 7 宿主，2026-12-22 05:09–05:14）：`checks=75 failures=0 exit=0 elapsed=594s`，与两份日志读数一致。

---

### 1. M1 / M2 / L1 闭合表

| 项目 | 裁定 | 证据（file:line） | 反例 / 证伪性 |
|---|---|---|---|
| **M1** 归档入口拒绝任何额外参数/开关 | **CLOSED** | `tools/p134-rig/New-P134Evidence.ps1:30-33`（`param` 仅 `-Root`/`-Out`，无 `-Replace`）；`:35-49` 在任何路径解析 / `$ErrorActionPreference` / `Add-Type` / 文件系统操作之前检查 `$args` 与 `$MyInvocation.UnboundArguments`，`:48` `throw`；静态移除面 `tools/p134-rig/Test-P134Rig.ps1:745-763`（15 令牌：`P134BoundDirectory`/`OpenForReplace`/`SetRename`/`SetDeleteDisposition`/`FileRenameInfo`/`FileDispositionInfo`/`SetFileInformationByHandle`/`Test-P134ReplaceWhitelistedTarget`/`Test-P134SameCanonicalPath`/`[switch]`/`[switch]$Replace`/`$Replace`/`$rollbackError`/`$switchDone`/`MarkForDeletion`，零残留 `02-tokens.txt:tokens-found=0`）；全新目标反例 `:1468-1473`（`negative-archive-replace-switch-fresh-target-rejected`）、`:1475-1480`（`negative-archive-unknown-switch-fresh-target-rejected`） | 删掉守卫 ⇒ 干净 `-Out` 归档成功、exit 0、目标被创建、无 guard 消息 ⇒ 两项反例同时变红（`archive-positive-copy-ok` 证明正路径可建目标）。反例断言四条件齐全：exit=1 / `-not (Test-Path 目标)` / 源 journal 哈希不变 / stderr 命中 `unexpected arguments or switch parameters are not accepted`，可区分「守卫拒绝」与「因既有目标拒绝」。 |
| **M2** 残留扫描全树递归（不跟随重解析点） | **CLOSED** | `tools/p134-rig/Test-P134Rig.ps1:690-707` `Get-P134RecursiveItems`（BFS，仅对非 `ReparsePoint` 容器入队）；嵌套检出反例 `:1502-1510`（在识别目录父级 `recognizedRoot` 下建 `.05-evidence.p134-staging-fixture`，`:1507` 全树扫描、`:1509` 断言精确命中 1 次、`:1510` 清理）；最终断言 `:1512-1513` 改用同一递归扫描且 `work-leftovers=0` | 退回旧顶层 `Get-ChildItem` ⇒ 嵌套夹具（距 `$work` 2 层）不可见、`nestedDetected=false` ⇒ 变红；若 `:1510` 清理静默失败，`:1513` 也会因 count=1 变红（不掩盖）。 |
| **L1** verifier 原始输出读取结构化失败 | **CLOSED** | `tools/p134-rig/Get-P134Verdict.ps1:1058-1066`（stdout `ReadAllText` 包 `try/catch`，`:1064` 结构化 `could not be read`）、`:1068-1087`（exit 文件同型，`:1086`）；`Add-P134Failure` 只入列表（`:57-59`，列表 `:55` 已初始化），总结尾 `:1974-1980` 必打 `GET-P134-VERDICT: FAIL` + exit 1；反例 `tools/p134-rig/Test-P134Rig.ps1:1482-1491`（stdout `FileShare.None`）与 `:1493-1500`（exit `FileShare.None`） | 去掉 `try/catch` ⇒ `ReadAllText` 未处理异常在轮次循环前终止脚本、无 `GET-P134-VERDICT: FAIL`、无 `could not be read` ⇒ 两项反例变红；catch 后无下游空引用（`verifierStdoutText`/`verifierExitMatch` 仅在块内使用，已 grep 确认）。 |

覆盖矩阵（fix8 新增检查，日志 10/11 与我本次复跑均 PASS）：
`archive-replace-surface-removed`、`negative-archive-replace-switch-fresh-target-rejected`、`negative-archive-unknown-switch-fresh-target-rejected`、`negative-verifier-locked-stdout-structured-failure`、`negative-verifier-locked-exit-structured-failure`、`archive-leftover-scan-recursive-detects-nested-staging`、`archive-rejected-leaves-no-staging-or-backup`（5 项为 fix8 净增；70→75 与 r5 的 70/70 相符）。

---

### 2. 发现（按严重级分组）

- **CRITICAL：** none。
- **HIGH：** none。
- **MEDIUM：** none。
- **LOW：**
  1. **证据件强度与回执表述不一致**：`tmp/.../04-build-fix8/12-guard-pwsh.txt:1-6` 只记录了 pwsh 7 的异常文本（throw 于 `New-P134Evidence.ps1:48`），没有记录 `exit=1` 与「目标未创建」；输入包「pwsh 7 guard 手测 exit=1、目标未创建（12-guard-pwsh.txt）」的表述强于该日志所能支撑的。行为上仍成立：`:48` 在任何路径解析与文件系统操作之前即终止，且双 shell 的 `archive-positive-copy-ok` 证明正常路径不被误杀。**不阻断**。
  2. **新反例仅在 `$primaryShell` 上执行**：`Test-P134Rig.ps1:1469/1476/1486/1495` 均用 `$primaryShell`，而 `Get-P134ShellList`（`:616-623`）把 `powershell.exe` 排首位 ⇒ 5.1 是唯一承担新反例的探针 shell；pwsh 7 侧只有正例 PASS 与 12 号手测日志，无 `FileShare.None` 锁反例证据。风险极低（`.NET` 两代共享语义），**不阻断**。
  3. **额外位置参数无反例**：`Test-P134Rig.ps1:1468-1480` 只覆盖 `-Replace` 与 `-BogusSwitch` 两种开关形式，未单列「多余位置参数」反例；二者走同一 `$args` 通道（守卫 `:40-49` 同时覆盖）。**不阻断**。
  4. **静态令牌扫描大小写敏感**：`Test-P134Rig.ps1:761` `$archiveSource.Contains($removedToken)` 为序数大小写敏感匹配，PowerShell 标识符本身大小写不敏感；若以全小写形态回退（如 `$replace`）该令牌不命中，但 `[switch]` 令牌与运行期守卫仍兜住开关面。**不阻断**。

（附观察，非发现：`tmp/.../04-build-fix6/d2-*` 与 `d3-*` 内各有 1 个 `.05-evidence.p134-backup-…` 目录，属 fix7 去面前的历史诊断夹具，非本次归档路径残留；当前归档路径残留扫描为 0。）

---

### 3. 护栏与读数核对

| 项 | 结果 | 证据 |
|---|---|---|
| fix8 改动面 | 仅 3 个 `.ps1`，`+131/-19`（28/17、16/0、87/2）与声明一致 | `08-fix8.numstat.txt`、`08-fix8.diff`、三脚本 mtime `04:12:31-32`（全部 Go 文件止于 `02:33:44`） |
| 未改 Go / CONTRACTS / s1-exit / schemas / fixtures(157) / `tools/gates/**` | 通过 | `git diff --cached --name-only` 36 项中无匹配路径；`testdata/contracts` 无改动，`contracts.test.js:88-89` 断言 `fixtureCount==157` 且 `34-contracts-npm-test.txt` 4/4 pass；Go 文件未在 fix8 中变化 |
| 默认发布构建不启用 c6slot | 通过 | `.github/workflows/ci.yml:150` `go build -trimpath -ldflags … ./cmd/prfrail` 无 `-tags`；`.github/workflows/*.yml` 中 `c6slot` 命中 0 |
| `.ps1` BOM+LF / 可解析 | 通过 | 我独立核对：三脚本 `BOM=True CR=False`；`01-parse-bom-lf.txt` `parseErrors=0 BOM=True CR=False` |
| 文档侧仅记录态追加 | 通过 | `ADR_REGISTER{,_EN}` +1（ADR-061）；`DELIVERY_DIRECTIVE{,_EN}` +4（OB-165/OB-166 + 两条挂账行，header `v1.99` 不变，G1-b rows=100 OK）；`REMAINING_SLICES{,_EN}` +27（P134 台账） |
| 双 shell rig 75/75 | 通过 | `10-rig-ps51.txt`、`11-rig-pwsh.txt`、`04-selftest-ps51.txt` 均 `checks=75 failures=0`；**我复跑 pwsh 宿主 `75/0 exit=0`** |
| 50 轮矩阵 proven | 通过 | `20-matrix-fix8.txt` `verdict=proven rounds=50 cells=10 roundsPerCell=5 … counterexamples=0`；`05-evidence-fix8` 实测 50 轮、`premise rounds=50 cells=10 roundsPerCell=5`、`invoke-matrix.exit.txt = exitCode=0 rounds=5 out=…05-evidence-fix8` |
| 双 shell verdict PASS（fix8 / 归档） | 通过 | `21/22`（05-evidence-fix8）、`24/25`（05-evidence）均 `SUMMARY … verdict=proven` + `GET-P134-VERDICT: PASS` |
| clean `-Out` 归档 309 文件 | 通过 | `23-archive-fix8.txt` `files=309`；我独立计数 `05-evidence`/`05-evidence-fix8`/`05-evidence-fix7-final` 各 309；`premise.json` 无 `replacedIdentity` |
| 三作用域门禁 | 通过 | `30-gate-index.txt` / `31-gate-tree.txt` / `32-gate-ci.txt` 均 `TOTAL_FAIL=0` |
| 门禁自检 / 契约测试 | 通过 | `33-selftest.txt` 尾 `SELFTEST: PASS 849/849`（852 行）；`34-contracts-npm-test.txt` `pass 4 fail 0` |
| 只读纪律 | 通过 | 未编辑任何仓库文件；复跑后 `git status` 仍 36 staged / 0 unstaged / 0 untracked，`%TEMP%` rig 临时目录为 0 |

---

### 4. 结论

- **结论行：`PASS WITH FINDINGS`**（M1/M2/L1 三项均 CLOSED；无 CRITICAL / HIGH / MEDIUM，仅 4 条 LOW、均为证据/覆盖表述级，非实现缺陷）。
- **阻断收尾：N（不阻断）**。按用户裁定口径「fix8 后 ③ 仍报 Medium+ 才停报」，本次不触发停报；可进入 ⑧a → ⑨ → ⑧b → ⑧c → ⑩。建议（非阻断）：若后续窗口允许，可在 `Test-P134Rig.ps1` 对新反例补一次 pwsh 7 探针循环并补记 `12` 号日志的 exit/created 字段。

TEST: DONE
