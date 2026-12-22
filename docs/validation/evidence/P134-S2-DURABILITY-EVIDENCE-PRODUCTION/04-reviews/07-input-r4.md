# P134 ⑦ r4 收窄复审输入包（Sol Max 深度档 · 2026-12-22）

- 性质：M 档 1+2 额度用尽后用户 2026-12-21 停止态裁定追加的**最后一次**收窄复审（OB-165 登记；§1.7.4 五要素 / §7.8.5 五字段；不得作先例；Neon / ⑥ 不追加）。
- 收窄口径：**只核 r3 残余（C1/H1/H2/M1–M4/LOW）的闭合路径与 fix6 delta diff 是否引入新 C/H/M**；不重审全片全文、不重开 r1/r2 已闭合项与既定契约。
- 输入：
  - `07-r4.diff` = r3 快照 → 当前暂存树的 **fix6 delta**（19 文件，2,495 行 / 174,321 B；`07-r4.numstat.txt`）；r3 全量快照仍在 `07-r3.diff`（参考用）。
  - `07-r3-review-findings.md` = r3 结论原文（`FINAL REVIEW: FINDINGS`，1 Critical + 2 High + 4 Medium + 1 Low；r2 8 项中 #1/#4/#5 未闭合）。
  - 当前暂存 34 路径、无未暂存/未跟踪；HEAD = `7d626bf`（未 commit/push）。
  - `04-build-fix6/` 机械日志；`08-ruling/02-stop-ruling-notes.md` 裁定/违规登记；`08-glm-batch1-findings.md` 批量辅助结论。
- 用户裁定要求：r4 后 **C/H/M 全清零** ⇒ 进 ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报「2 commit + 2 push」授权；**仍余 Medium+ ⇒ 再次停报**（不得自行加轮、不得自裁通过）。

## r3 残余清单（需逐项判 CLOSED / NOT CLOSED）

- C1（Critical）：`New-P134Evidence.ps1` `-Replace` 资格仅查路径组件，`...\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\04-reviews` 会被接受并递归删除。
- H1（High）：替换/回滚按路径删除/恢复（核验后关闭句柄），备份可被换走后误删，回滚吞错。
- H2（High）：`Get-P134Verdict.ps1` 接受 JSON `null` 并跳过 plan/cut/reconcile/verdict 对账仍可 PASS。
- M1（Medium）：marker 路径用 `IsPathRooted`，Windows drive-relative（`D:relative`）可通过。
- M2（Medium）：`p134NearestExistingPath` 对任意 `Stat` 错误上溯父目录，坏 junction 可让 C1 前提误判为真。
- M3（Medium）：整数校验接受整数值 `double`/`decimal` 后转 int64，>2^53 的 FILETIME 可被舍入假绿。
- M4（Medium）：`p134SnapshotFile` 分别按路径读元数据/字节/身份（TOCTOU）。
- LOW：`New-P134Evidence.ps1` 头注释称已存在空 `-Out` 可过预检，与实际早拒不符。

## fix6 整改（类级整扫；详见 `07-r4.diff`）

- **类 A 删除/替换安全**
  - C1：`tools/p134-rig/New-P134Evidence.ps1` 新 `Test-P134ReplaceWhitelistedTarget`：经 `P134PathIdentity.Open` 句柄取 canonical 终路径，TrimEnd 后**最后两分量精确**为 `P134-S2-DURABILITY-EVIDENCE-PRODUCTION` + `05-evidence`（大小写不敏感、全名精确）；`Resolve-P134SafePath` 已拒重解析点；无 `-Replace` 时任何预存在 `-Out`（含空目录）一律早拒。rig 新增 5+ 负例：`04-reviews\keep.txt`（保字节）、嵌套、异父 `other\05-evidence`、`05-evidence-fix5`、切片名叶；正例改用精确 `...\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\05-evidence`。
  - H1：新 `P134BoundDirectory`（`CreateFileW` DELETE|READ_ATTRIBUTES、share READ|WRITE 无 FILE_SHARE_DELETE、`FILE_FLAG_BACKUP_SEMANTICS`；打开/绑定失败即 refuse）；`SetRename`（`SetFileInformationByHandle` FileRenameInfo，ReplaceIfExists=false，x64 布局）与 `SetDeleteDisposition`（FileDispositionInfo）；replace 流程在绑定句柄上复核身份+canonical 路径 → 同句柄 rename 到 backup → 同句柄复核 backup 路径 → 发布 staging → 失败经同句柄回滚（不吞错，失败明示 backup）→ 成功后在句柄锁根下清理 backup 子项（junction 子项非递归删）→ 非空检查 → 同句柄 MarkForDeletion + Close + 路径消失断言；绝不对未绑定路径递归删除。
  - M4：`internal/adapters/agent_runner_native_p134_windows_test.go` `p134SnapshotFile` 单次 `os.Open`，同一 `*os.File` 句柄完成 `file.Stat()`（size/modtime/creation time）、`syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()))`（volumeSerial/fileIndexHigh/Low/creationTime）、`io.ReadAll(file)`（SHA-256）；删除路径式 `p134FileIdentityOf`。
- **类 B 复算真值**
  - H2：`Get-P134Verdict.ps1` `Read-P134JsonFile` 拒 JSON `null`；新增严格字段读取器（integer/string/bool/array/string-array，缺失/null/错类型/数组含非字符串均记失败）；premise、verifier 原始输出、rounds、invariants、marker、prebuild-set、journal、reopen 快照、plan/cut/reconcile/verdict 全部改为严格读取 + 显式失败路径（不再 `if ($null -ne ...)` 跳过）。rig 新增 cut/verdict/plan/reconcile/premise/round/marker null、缺 plan 字段、reconcile.rounds=null、verifier 输出缺失/空等负例。
  - M3：`Test-P134JsonInteger` 仅接受精确整数 CLR 类型（int/long/int16/byte/sbyte/uint16/uint32/uint64），拒 bool/decimal/double/single/string/null；identity 四字段与所有整数字段经 `Read-P134JsonIntegerField` 范围校验（creationTime `[0, Int64.Max]`）；rig 新增科学计数与带小数点 `creationTime` 反例（命中 `must be a JSON integer, got Double|Decimal`）。
- **类 C 路径判定**
  - M1：`Get-P134Verdict.ps1` 新 `Test-P134StrictAbsolutePath`（仅 `^[A-Za-z]:[\\/]`，拒 UNC/root-relative/drive-relative），用于 premise volumeRoot 与 marker 两处判定；全脚本无 `IsPathRooted` 调用；rig 新增以 fixture root 为 cwd 的 drive-relative marker 反例。
  - M2：`internal/adapters/p134_volume_premise_windows.go` 新 `p134ExistingComponentsResolvable`（自卷根逐分量 `Lstat`+`Stat`，悬空/不可解析 reparse、权限、非法名、循环等直接错误）+ `p134NearestExistingPath` 仅白名单 not-exist 上溯、其它 `Stat` 错误 fail-closed；新 `p134_volume_premise_windows_test.go`（真实目录/不存在嵌套/空相对/悬空 junction/seam 错误类）。
- **LOW**：`New-P134Evidence.ps1` 头注释同步（无 `-Replace` 任何预存在 `-Out` 早拒；`-Replace` 白名单与绑定句柄语义）。

## 协调者后补（同在 `07-r4.diff`）

1. **发布瞬态重试**：`New-P134Evidence.ps1` 新 `Move-P134StagingIntoPlace`（最多 20×250ms；每轮失败先 `Test-Path $Out`，目标存在立即失败——保持非覆盖语义）；三处 staging 发布调用接入。原因：工作区内 VS Code watcher 对刚复制完的 staging 目录产生瞬态 access denied（`Directory.Move`）；不加修正则 `-Replace` 归档在工作区可稳定复现失败，临时目录外则成功。归档 `-Replace` 到 `05-evidence` 已实测成功。
2. **IDE 告警清理（行为保持）**：`.vscode/settings.json`（本地 gitignore）gopls buildFlags 增 `p134native`；`agent_runner_replay_store_initial_windows.go` 删除并并入 `agent_runner_replay_store_windows.go`（`replayStoreC6SlotBuild` 运行时标志；c6slot `init()` 置 true 保持初始 unproven，默认 Windows 走 resolver 不变）；`agent_runner_publication_durability_default_windows_test.go` / `agent_runner_replay_store_c6_noop_test.go` / console 默认测试改为双变体编译 + c6slot 运行时 `t.Skip`；新增无 tag 公共 helper `agent_runner_p134_durability_common_test.go`，删除已合并的 `agent_runner_p134_durability_c6slot_test.go`；`agent_runner_identity_selection_root_default_windows_test.go` tag 改 `windows` + skip。
3. **裁定/违规登记**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 增 OB-165 + 同类额度例外块 P134 行；`docs/t027/REMAINING_SLICES{,_EN}.md` 增停点裁定/违规登记行（D = 1，v114 已恢复，blob 一致）。
4. **dead-code 清理（IDE 告警）**：`New-P134Evidence.ps1` 删除未使用的 `$rollbackNeeded` 变量（2 处赋值）；`Test-P134Rig.ps1` 头注释加两行 fix6 夹具说明（刷新 PSES 缓存，清除一条指向已不存在函数的陈旧诊断）。PSScriptAnalyzer（`PSUseApprovedVerbs` + `PSUseDeclaredVarsMoreThanAssignments`）在两脚本上 0 告警。

## 机械读数（当前）

- 索引门禁（34 路径，最终暂存树）：`04-gates/09-r4-final-gate-index.txt` → `TOTAL_FAIL=0`。
- fix6 实现者验证（`04-build-fix6/`）：gofmt 空、go build/vet、GOOS=linux vet、GOOS=linux vet -tags c6slot、go vet -tags "p134native,c6slot" 均 exit 0；默认 adapters 454.413s + console 38.312s PASS；c6slot adapters 433.913s + console 38.170s PASS；pin 测试 PASS；Test-P134Rig PS5.1/pwsh7 各 73/73（含 04-reviews 反例、null/缺字段、float FILETIME、drive-relative marker、无 staging/backup 残留）。
- 协调者复跑（IDE 清理 + 重试 helper 之后）：gofmt 空；go build/vet/linux vet/linux c6slot vet exit 0；`go vet -tags "p134native,c6slot"` exit 0；目标测试双变体 PASS（默认跳过守卫 false/true 验证）；**50 轮矩阵重跑** `05-evidence-fix6b` 双 shell `GET-P134-VERDICT: PASS`（`rounds=50 cells=10 roundsPerCell=5 allowedSetOk=True decisionCellsMechanismOk=True gateOk=True negativeLost=20/20 positiveSurvived=10/10 corruption=0 orphanCompletion=0 prebuildReopenOk=True slotBytesUnchanged=True stateInspectConsistent=True journalChainOk=True counterexamples=0 verdict=proven`）；归档 `-Replace` 至 `05-evidence`（309 文件，`replacedIdentity=3599078632:851968:830861`）后双 shell PASS；Test-P134Rig PS5.1 `checks=73 failures=0`（dead-code 清理前日志 `98-rig-final-ps51.txt`；清理后最终日志 `105-rig-postdead-ps51.txt` 与 `106-rig-postdead-pwsh.txt` 双 shell 均 `checks=73 failures=0`（exit 0））；console 全量测试双变体最终 PASS（默认 28.144s / c6slot 29.711s，日志 `100-console-default-final.txt` / `101-console-c6slot-final.txt`）；adapters 全量测试双变体最终复跑 PASS（默认 704.862s / c6slot 649.736s，均 exit 0，日志 `100-test-default-adapters-final.txt` / `101-test-c6slot-adapters-final.txt`；30m 超时；首轮 10m 默认超时受并发 PowerShell rig 负载影响而中断，见 `100-failed-default-full-contended-timeout.txt`，属 P133 同型观察项）；SELFTEST `PASS 849/849`（`04-gates/10-selftest-final.txt`）。
- GLM batch1（`08-glm-batch1-findings.md`）：CRITICAL/HIGH/MEDIUM 均 none；r3 8 项全部 CLOSED；仅 3 项 LOW（backup 清理非事务化、宽整数 cast 非结构化诊断、范围外 markerFile/UNC/死 throw 备注）；IDE 清理核查无新缺陷。
- 护栏：未改 `docs/CONTRACTS{,_EN}.md` / `docs/validation/s1-exit{,_EN}.md` / `schemas/` / fixtures（157）/ `tools/gates/**`；默认发布构建不启用 c6slot；探针 0；未 commit/push。

## 请复审

- 逐项核对 r3 8 项是否 CLOSED（给出文件:行证据）。
- 检查 `07-r4.diff` 是否引入新的 Critical/High/Medium（尤其绑定句柄切换/回滚/清理、重试 helper 的非覆盖语义、严格读取器是否仍可被 null/缺字段绕过、严格绝对路径使用点、祖先探测白名单、单句柄快照、IDE 清理对默认/c6slot 行为的影响）。
- 输出：发现清单（CRITICAL/HIGH/MEDIUM/LOW 分组，file:line + 失效场景）+ r3 逐项闭合表 + 护栏核对；末行为闭集结论行之一：`FINAL REVIEW: PASS` / `FINAL REVIEW: PASS WITH FIXES` / `FINAL REVIEW: PARTIAL` / `FINAL REVIEW: FINDINGS`。只读，不改文件。
