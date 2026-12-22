# P134 ⑦ 复审输入包 r3（Sol Max 深度档 · 2026-12-21，r2 FINDINGS 整改后，本片 M 档 1+2 额度最后一次复审）

- r2 结论：`FINAL REVIEW: FINDINGS`（1 Critical + 2 High + 3 Medium + 1 Low）；已由 fix5 逐项整改（另含两处同族加固）。
- 当前暂存 31 路径（含 fix5 新增 `internal/adapters/p134_volume_premise_other.go`、`internal/console/agent_runner_identity_selection_root_{c6slot,default}_windows_test.go`）；完整快照 `07-r3.diff`（401,345 字节）与 `07-r3.numstat.txt`；无未暂存/未跟踪；未 commit/push。
- 索引门禁（31 路径）：`node tools/gates/gate.js --all --skip-base --scope=index` → `TOTAL_FAIL=0`（`04-gates/07-r3-gate-index.txt`）。

## fix5 逐项闭合（详见实现回报与 `04-build-fix5/`）

1. **Critical（归档目录真实身份 / `-Replace` 目标保护）**：`tools/p134-rig/New-P134Evidence.ps1:39-248` 新增 C# Add-Type P/Invoke（`CreateFileW` + `FILE_FLAG_BACKUP_SEMANTICS`、`GetFileInformationByHandle`、`GetFinalPathNameByHandleW`），PS 5.1 与 pwsh 7 均可用；`:355-383` 源/目标相等、祖先/包含、别名、重解析点均按真实身份 + canonical 最终路径双向拒绝；`:405-409` `-Replace` 仅允许叶名或祖先组件精确为 `P134-S2-DURABILITY-EVIDENCE-PRODUCTION` 的目标，否则 exit 1 且不改任何目录；`:412-415` 目标已存在且无 `-Replace` 时一律早拒。`Test-P134Rig.ps1` 新增 junction/别名指向源或祖先、`-Replace` 别名/非 P134 目录等负例，断言退出 1 且源/目标逐字节不变；正例 `archive-replace-recognized-p134-dir-ok/-second-ok/-leaf`。
2. **High（发布切换竞态）**：`New-P134Evidence.ps1:437-491` 无 `-Replace` 使用 `Directory.Move(staging, Out)` 非覆盖发布（目标出现即失败、绝不删除）；有 `-Replace` 切换前重取并核对目标身份，`Out→backup` 后复核 backup 身份，仅对已验证身份的目标执行删除；失败时恢复/保留 backup 且不删未验证路径，输出 `replacedIdentity=...`。自测含预存在空/非空目标无 `-Replace` 失败且逐字节不变、`-Replace` 二次替换成功。
3. **High（重开文件对象身份）**：`internal/adapters/agent_runner_native_p134_windows_test.go:519-640` 新增 `p134FileIdentity{volumeSerial,fileIndexHigh,fileIndexLow,creationTime}`，`CreateFile`+`GetFileInformationByHandle` 实测；`p134SnapshotFile` 强制存在文件身份完整；`:1248-1260` reopen 前后 req/completion/prebuild-set 身份必须相等。`Get-P134Verdict.ps1:496-620` 拒绝缺失/非整型/越界身份，`Compare-P134FileDigest -IncludeIdentity` 比较身份并额外要求存在文件身份非零；`:1213-1240` 复算不变量同样纳入身份。负例：改 `fileIndexLow`、缺失 `identity`、以及本次加固新增的「前后身份同为零但文件存在」（`negative-reopen-identity-zero-rejected`）。
4. **Medium（volumeRoot 与 marker 原始盘符对账）**：`Get-P134Verdict.ps1:799-814` 强制 `premise.volumeRoot` 为 `X:\` 且为本地 Fixed 盘根并规范化为大写；`:1045-1068` 对每轮 marker 原始绝对路径取 `GetPathRoot` 与 `premise.volumeRoot` 大小写不敏感对账，不使用归档目的地盘符。负例：改 `premise.volumeRoot` 为另一盘、改 marker 盘符并重算 markerDigest/cut/journal。
5. **Medium（C1 目标卷前提）**：`p134_volume_premise_windows.go:77-94` 新增 `PublicationDurabilityPremiseSatisfiedForRoot`（经最近存在祖先/根路径做无副作用 kernel32 卷探测，空/相对/不可探测返回 false）；`p134_volume_premise_other.go` 提供 `!windows` false stub；`agent_runner_identity_selection.go:77-91/:186-197` 新增 root-aware 前置条件与门（仅当 resolver proven 且 Windows 目标卷满足前提 P 时前置条件三为 true）；`runtime_agent.go:220` 生产调用改为 `agentRunnerValidateIdentitySelectionForRoot(..., options.RunRoot)`。测试：`agent_runner_identity_selection_root_c6slot_windows_test.go`（真实目录→③ true、无效根→false、①=②=true 且③=false 拒绝并只点名前置条件三）与 `..._root_default_windows_test.go`（默认构建仍 fail-closed）。
6. **Medium（kill/wait 与输出缓冲竞态）**：`agent_runner_native_p134_windows_test.go:792-831` 新增 `p134WaitOutcome`/`p134ClassifyWaitOutcome`：仅当 Wait 返回且 `ProcessState != nil`、`Exited()` 为真、Wait 错误为 nil 或 `*exec.ExitError` 时确认退出，非 ExitError/无 ProcessState 显式错误并使轮失败；`:1060-1115` 仅 Wait 返回（copier 已 join）后读取/落盘输出缓冲，超时分支不读；`:1734-1785` 新增 `TestP134WaitOutcomeClassification`。
7. **Medium（严格 JSON 布尔）**：`Get-P134Verdict.ps1:93-126` 新增严格布尔读取；round/cut/journal/premise/invariants/verdict/gate/summary 全部布尔字段改用类型检查（字符串 `"false"` 记失败）；负例覆盖 round、cut、journal（含仅改 journal 原始布尔且哈希链保持可校验）。
8. **Low（e2e 槽断言）**：`runtime_agent_e2e_test.go:616-710/:805-806` 按目录精确断言 slot 文件名与 requestId（拒绝错前缀/错目录）；未提交 slot 精确 16 字节；已提交 slot 总长 = 16 + payloadLen，并校验 R 载荷字节与 `fixture.options.RequestRecord` canonical JSONL 一致、C 槽保持 16 字节未提交。

## fix5 验证（`04-build-fix5/`）

- `gofmt -l .` 空；`go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `GOOS=linux go vet -tags c6slot ./...` 均 exit 0。
- 默认构建 `go test -count=1 ./internal/adapters/... ./internal/console/...`：PASS（adapters 333.237s、console 24.716s，exit 0）。
- c6slot 构建 `go test -tags c6slot -count=1 ./internal/adapters/... ./internal/console/...`：PASS（adapters 354.477s、console 27.801s，exit 0）。
- 原生矩阵重跑（新空目录 `05-evidence-fix5`，50 轮/10 格/每格 5）：`verdict=proven`、`allowedSetOk=True`、`decisionCellsMechanismOk=True`、`gateOk=True`、`negativeLost=20/20`、`positiveSurvived=10/10`、`corruption=0`、`orphanCompletion=0`、`prebuildReopenOk=True`、`slotBytesUnchanged=True`、`stateInspectConsistent=True`、`journalChainOk=True`、`counterexamples=0`；PS 5.1 与 pwsh 7 复算均 PASS。
- `New-P134Evidence.ps1 -Replace` 归档至最终 `05-evidence`（309 文件，`replacedIdentity=3599078632:1835008:828915`）后，双 shell 复算 PASS（`04-build-fix5/60/61-...-after-patch.txt`）。
- `Test-P134Rig.ps1`：PS 5.1 与 pwsh 7 均 `checks=54 failures=0`（含本次加固的 `negative-reopen-identity-zero-rejected`；日志 `62/63-...-after-patch.txt`）。
- 证据结构：`premise.json` volumeRoot=`D:\`、driveType=fixed、fileSystem=NTFS；每轮 `reopenBefore/reopenAfter` 均含相同非零 `identity`（volumeSerial/fileIndexHigh/fileIndexLow/creationTime）。
- 已知限制不变：本机无 gcc，`go test -race` 无法运行（`04-build-fix4/04-race-attempt.txt` 如实登记）。

## 请复审

- 核对 r2 的 Critical / 2 High / 3 Medium / Low 是否全部闭合，fix5 是否引入新回归（尤其 `PublicationDurabilityPremiseSatisfiedForRoot` 与 C1 root-aware 门对生产调用路径/默认构建的影响；`New-P134Evidence.ps1` 身份比较与切换恢复路径；verifier 严格布尔/身份/volumeRoot 校验的独立性与可证伪性；native wait/identity 逻辑；e2e 槽断言）。
- 输出：发现清单 + 末行闭集结论行：`FINAL REVIEW: PASS` / `FINAL REVIEW: PASS WITH FIXES` / `FINAL REVIEW: PARTIAL` / `FINAL REVIEW: FINDINGS`。只读，不改文件。
