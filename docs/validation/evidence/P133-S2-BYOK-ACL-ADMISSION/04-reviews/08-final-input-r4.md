# P133 ⑦ 收窄复审 r4 输入（用户 2026-12-21 A′ 追加授权；仅 r3 发现闭合路径）

- 输入包版本：2026-12-21 post-fix11 工作区快照。
- 仓库：`d:\LZProjects\prfrail`。
- 授权依据：用户 2026-12-21 真实裁定 A′——追加 1 次 Sol Max 收窄复审 r4；输入 = 仅修复 diff + 前轮发现 + 机械读数；延续 §7.5 M 档第 2 次复审收窄口径；Neon 不追加、⑥ 不追加（3/3 用尽）。
- 修复 diff（r3 → r4，6 个文件）：`tmp/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r3-to-r4.patch`（58580 字节，LF）。
- r4 变更文件（sha256）：
  - `internal/adapters/p133_admission_proof_windows_test.go` `8261B309FF5E2DFB9BE67EED75EE6529DF7A8252B77A403057F8025403249C01`
  - `internal/console/agent_runner_admission_state.go` `BA195313FECC6AB590788047A6E682287BA03CAE5B1D25B0FA7A36CB749A3D6B`
  - `internal/console/agent_runner_admission_state_test.go` `A25973B142C47B5E06DC79207B3EC133F6E0BABE1E89E0B71632A9092655C118`
  - `internal/console/agent_runner_admission_state_windows.go` `B4EEE707BE61AC130E7F61230A7F165F1FC897E60297692997F405C417B40011`
  - `internal/console/agent_runner_admission_state_windows_test.go` `97E2A201E7B1512EF8743209E01B4A6E3CF3BA429D7C01CFAC643568A0CE902D`
  - `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` `A3833D28EA5D4D459DDF09732C55364E54BDCB034447EE6D42C8B307049475EE`

## 前轮 r3 发现（仅核这些闭合路径）

Medium:
1. r2 #2：PS 最终路径校验句柄在写入/替换/删除前已关闭，实际 I/O 仍按路径重解析；失败清理同样按路径；需在已验证且保持绑定的目录/文件句柄上创建、原子替换、删除，无法绑定即拒绝。
2. r2 #4：Go 接受 `+15:00` 偏移而 PS DateTimeOffset 拒绝 > ±14h；路径关系 Go `EqualFold` vs PS `OrdinalIgnoreCase` 对非 ASCII 折叠不同；需两端统一闭集与边界用例。
3. r2 #5：仅最外层 cleanup 校验 run token；seal ACL reset、失败回滚、Step 6 显式删除未校验；需所有修改现场的清理入口统一 marker/所有权校验。
4. r2 #6：生产解析链测试拒因仍子串匹配；仅改 operator SID 的对照只进纯校验器；生产入口仅断言 false + 一次读取尝试；需全文等值、生产入口接受/拒绝对照、每次成功有界读取断言。
Low:
5. r2 #3：PS FileStream 默认缓冲可在最后一次读取预读 4 KiB；需显式 bufferSize=1。
6. r2 #1：生产者摘要捕获回归未复用真实 Step 3→Step 7 路径；需复用捕获 helper、同 proofPath 在两步间覆写并断言 proofSha256 拒斥。
7. r2 #7：拒绝证明 error 断言仍为 Contains；需大小写敏感全文等值。

## fix11a + fix11b 整改摘要（主控汇总自 ② 报告）

- PS 句柄绑定（r3 #1）：`P133.PathBinding` 扩展为句柄绑定实现——验证父目录句柄最终路径/非 reparse，`NtCreateFile` 相对父目录句柄 `FILE_CREATE` 临时文件，`WriteFile`+`FlushFileBuffers`，`NtSetInformationFile(FileRenameInformation=10, ReplaceIfExists=1, RootDirectory=父目录句柄)` 原子替换；失败用 `SetFileInformationByHandle(FileDispositionInfo)` 按句柄清理（无路径级 Remove-Item）；`-Clear` 用 `DeleteVerifiedFile`（句柄最终路径/非目录/非 reparse + FileDispositionInfo）；PS 侧 `WriteStateAtomically`/`DeleteVerifiedFile` 高层调用，无临时路径级清理。
- PS buffer（r3 #5）：`Read-P133JsonDocumentWithBytes` 构造 `FileStream(..., FileShare.Read, 1, FileOptions.None)`，保留 262145 字节硬上限、同一字节数组解析/摘要。
- 时间/路径闭集（r3 #2）：Go/PS 时间偏移正则统一为 `Z` / `±00..13:xx` / `±14:00`（拒绝 +14:01、+15:00、-15:00、无偏移、小写 z）；路径比较统一 ASCII-only fold（Go `agentRunnerAdmissionStateFoldASCIIPath`，PS `ConvertTo-P133PathComparisonKey`/`Assert-P133PathKeyEquals`；仅 a-z→A-Z，非 ASCII 不折叠）；Go Windows 最终路径比较也改用 ASCII fold；SID 比较保持 OrdinalIgnoreCase。
- PS 契约测试补齐：时间偏移 +14:01/+15:00/-15:00 拒绝、+14:00/-14:00 正例、非 ASCII `D:\Ä` vs `D:\ä` 拒绝、ASCII 大小写变体正例、固定形态临时文件无残留。
- 清理所有权（r3 #3）：`realTreeOwnedByThisRun` 逐字比较 markerContent；最外层 cleanup、seal ACL reset cleanup、失败路径 revert cleanup、正常路径显式删除前均调用；不匹配即 `t.Errorf` 并保留现场；`removedByTest`/`preserveScene` 短路保持。
- 生产者摘要回归（r3 #6）：新增 `p133WriteProofAndCaptureDigest`，Step 3 使用它捕获 `proofDigest`、Step 7 用 `p133WriteAdmissionWitnessDigest`；契约回归 `witness for proof A refuses proof B` 改为真实捕获路径：写 proof A 并捕获 digest → 写 witness → 同一 proofPath 覆写 proof B → `-Set` 断言 `proofSha256` 失败且不落状态。
- 生产解析链（r3 #4）：纯校验器错误全文等值；生产入口包装真实有界读取器，记录 lastReadErr/lastReadLen；真实 operator SID 下 false + reads==1 + err nil + len==raw；仅切换 seam currentOperatorSID 后同 spec/statePath 返回 true + reads==1 + err nil + len==raw。
- 拒绝诊断（r3 #7）：`p133RequireRefusalProofError` 对解码 error 字段做大小写敏感全文等值（完整专属句）。

## 机械读数（主控实测，2026-12-21）

- `gofmt -l .`：空；`go build ./...`、`go vet ./...`、`GOOS=linux go vet ./...`：exit 0。
- `go test ./internal/console -count=1`：ok（fix11b 报告 21.540s）。
- `go test ./internal/adapters -run TestP133AdmissionStateScriptContractWindows -count=1 -v`：PASS（321.81s；含 +14:00 正例、非 ASCII 拒绝、junction、句柄绑定覆盖写/Clear、witness 捕获回归）。
- `go test -count=1 ./...`：final rerun exit 0（adapters 545.512s、console 55.664s、gates 11.330s，log `05-gates/04-go-test-final.txt`）；首次全量运行曾命中已知 DR-6 环境 flake `TestGuardExecutorCleansDescendantsAfterParentExit`（adapters/console 均 ok），隔离 `go test -count=1 ./internal/gates` 与定向测试通过后全量复跑绿。
- `tools/contracts npm test`：exit 0，4/4 通过，fixtureCount=157 断言（log `05-gates/04-npm-contracts-final.txt`）。
- `TestP133AdmissionProofWindows`：未 opt-in/非提升，按设计 SKIP；提升腿与 BYOK secret 腿仍为 UNCOVERED（用户执行；正式状态文件不存在，② 生产仍 false）。

## 契约原句（如需引用）

`docs/CONTRACTS.md` A5 (`:237`) 与 C1 (`:239`)（EN 对照）。

## 任务

仅核对 r3 七项发现（4 Medium + 3 Low）是否由 fix11a/fix11b 真正闭合，以及这些修复是否在对应路径引入回归；不重审全片、不修改文件、不执行/声称命令。每条发现按严重度 + `file:line` + 逐字原句 + 理由 + 最小修复输出，确认闭合项标 `已核查、非问题`。末尾单独一行取自闭集：`RE-REVIEW: PASS` / `RE-REVIEW: PASS WITH FIXES` / `RE-REVIEW: PARTIAL` / `RE-REVIEW: FINDINGS`。
