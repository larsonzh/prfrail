# P134 ③ r3 复验输入包（fix8 实派复验 · prfrail-tester / DeepSeek V4.1 Flash · 2026-12-22）

- 性质：r5 后用户裁定方案 C′+ 的 ③ 实派复验（不占 Copilot 预算）；对象 = fix8 diff（3 个 PowerShell 脚本，仅 M1/M2/L1 三项）。
- 背景：⑦ r5（Sol Max，OB-166 最后一次收窄复审）返回 `FINAL REVIEW: FINDINGS`：r4 的 C1/H1/M1/M2/L1/L2 全 CLOSED，新增 2 MEDIUM（M1 参数反例不能区分绑定拒绝；M2 残留扫描非递归）+ 1 LOW（读原始输出未捕获异常）。用户 2026-12-22 裁定方案 C′+：不追加 ⑦；② 载体临时升 `DeepSeek V4 Pro`（ADR-061）执行 fix8 三项；③⑤ 复核；fix8 后 ② 恢复白名单口径。
- 输入：
  - `08-fix8.diff`（仅 3 个脚本：`tools/p134-rig/New-P134Evidence.ps1`、`Get-P134Verdict.ps1`、`Test-P134Rig.ps1`；`08-fix8.numstat.txt`）。
  - `07-r5-review-findings.md`（r5 发现原文）。
  - `04-build-fix8/` 日志：`10-rig-ps51.txt`、`11-rig-pwsh.txt`、`12-guard-pwsh.txt`、`20-matrix-fix8.txt`、`21/22-verdict-fix8-*.txt`、`23-archive-fix8.txt`、`24/25-verdict-archive-*.txt`。
  - 当前工作树（fix7 已暂存 + fix8 三个脚本未暂存；文档侧另有 ADR-061 / OB-166 结论回填 / P134 台账登记未暂存）。
- 复验要点：
  1. M1：`New-P134Evidence.ps1` 在任何路径解析/文件系统变更前检查 `$args` 与 `$MyInvocation.UnboundArguments`，拒绝任何额外参数/开关；`param` 仍无 `-Replace`；`Test-P134Rig.ps1` 静态移除面令牌扩展至 15 项（含 `SetRename` / `OpenForReplace` / `SetFileInformationByHandle` / `[switch]` / `$Replace` / `$rollbackError` / `$switchDone` / `MarkForDeletion` 等零残留）；新增全新不存在 `-Out` 的 `-Replace` 与 `-BogusSwitch` 反例（exit 1、目标未创建、源不变、guard 消息）。
  2. M2：残留扫描改用 `Get-P134RecursiveItems` 全树递归（不跟随 reparse point），新增嵌套 `.05-evidence.p134-staging-fixture` 检出反例并清理。
  3. L1：`Get-P134Verdict.ps1` 对 `invoke-matrix.stdout.txt` 与 `invoke-matrix.exit.txt` 的读取包 `try/catch`，失败给结构化 `could not be read` 失败；新增 `FileShare.None` 独占锁反例（stdout / exit 各一）。
  4. 无回归：未改 Go / CONTRACTS / s1-exit / schemas / fixtures（157）/ `tools/gates/**`；默认发布构建不启用 c6slot；编码 BOM+LF 保持；其余 rig 检查保持。
- 机械读数（当前）：
  - 双 shell `Test-P134Rig.ps1`：PS5.1 `checks=75 failures=0`（`10-rig-ps51.txt`）；pwsh 7 `checks=75 failures=0`（`11-rig-pwsh.txt`）；pwsh 7 guard 手测 exit=1、目标未创建（`12-guard-pwsh.txt`）。
  - 50 轮矩阵 `05-evidence-fix8`：`20-matrix-fix8.txt` exit 0，`verdict=proven rounds=50 cells=10 roundsPerCell=5 ... counterexamples=0`；双 shell verdict PASS（`21/22`）。
  - clean `-Out` 归档：显式重命名旧 `05-evidence`→`05-evidence-fix7-final`，`New-P134Evidence.ps1` 新建 `05-evidence`（309 文件，无 `replacedIdentity`）；双 shell verdict PASS（`23`–`25`）。
  - 文档登记（记录态，未改规则正文/版本）：`docs/ADR_REGISTER{,_EN}.md` 增 ADR-061（+1 行/文件）；`docs/DELIVERY_DIRECTIVE{,_EN}.md` OB-166 结论行回填（1/1）；`docs/t027/REMAINING_SLICES{,_EN}.md` P134 状态/裁定登记（2/2）。
- 输出：r5 各项（M1/M2/L1）闭合表 + findings（CRITICAL/HIGH/MEDIUM/LOW，file:line）+ 护栏核对 + 结论行（`PASS` / `PASS WITH FINDINGS` / `FINDINGS`，并明确是否阻断收尾）。只读，不改文件。
