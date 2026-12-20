# P133 ⑦ 收窄复审 r5 输入（用户 2026-12-21 A″ 最后一次追加授权；类级整扫收口）

- 输入包版本：2026-12-21 post-fix12 工作区快照（r4 → r5 仅改 3 个文件）。
- 仓库：`d:\LZProjects\prfrail`。
- 授权依据：用户 2026-12-21 真实裁定 A″——第 2 次、最后一次 ⑦ 额度例外：追加 1 次 Sol Max 收窄复审 r5；登记 = §1.7.4 五要素 + §7.8.5 五字段 + OB 例外块（v1.98 归零后新窗口第 2 例，<3 阈值不触发 §7.5 修订片义务）+「不得作先例」；Neon / ⑥ 不追加。
- 复审口径（r5）：收窄输入 = fix diff（r4→r5）+ r4 五项发现 + 类扫清单 + 机械读数；只核五项闭合与类扫覆盖；若发现全新类别 ⇒ 登记为残余、不再触发新轮。
- 修复 diff（r4 → r5，3 个文件）：`tmp/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r4-to-r5.patch`（SHA-256 `216eaf6fdddc78a207ae6acc80c68d7fd1808bf7e75bc7861cb45efaba79c60d`，LF）。
- r5 变更文件（sha256）：
  - `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` `f0e4b4e4f9916769e68f453e711aae1c29a4366f3f1e4d9b18360800dc73bbf0`（71540 字节）
  - `internal/adapters/p133_admission_proof_windows_test.go` `052494cc11541b9141718a24c83a13149df8389b19b4a5f1458d13a1953b51e8`（112964 字节）
  - `internal/console/agent_runner_admission_state_test.go` `df774d22ddec93d87fc364b21e3e8d34a7dc010835338702a74d4069730587b0`（32045 字节）

## 前轮 r4 发现（五项：4 Medium + 1 Low；逐项闭合）

Medium (item 1): `Set-P133AdmissionState.ps1:1440` — `New-Item -ItemType Directory -Force -Path $parent` 在绑定前按路径创建缺失父目录；后续绑定失败无法撤销写入。要求：父目录缺失直接拒绝，或相对已校验祖先句柄创建。

Medium (item 1): `Set-P133AdmissionState.ps1:1460` — `WriteStateAtomically` 在 `Read-P133StateDocument -Path $stateFull` 校验（`:1462`）之前替换状态；接近输入上限的格式化输出可超过 256 KiB，导致 `-Set` 在替换旧状态后失败。要求：原子替换前对实际写入字节做等价有界校验。

Medium (item 2): `Set-P133AdmissionState.ps1:489` — `-ceq` 是大小写敏感但区域性敏感，非 ordinal（如 `É` vs `E` + combining accent）；PS 句柄最终路径校验使用同一比较。要求：折叠后以 `StringComparison.Ordinal` 比较；补组合字符边界用例。

Medium (item 3): `p133_admission_proof_windows_test.go:1766` — marker 写失败时 `_ = os.RemoveAll(realTree)` 未校验 marker 即删除；正常路径最终 ACL 恢复（`:1919`）调用 `revert-policy-acl.ps1` 前未校验所有权。要求：marker 写失败报告并保留现场；正常 revert 前校验精确 marker；不匹配保留现场。

Low (item 6): `p133_admission_proof_windows_test.go:1335` — witness 在 proof 覆写（`:1341`）之前写入；回归检查的是 witness 写入后的 proof 替换，而非 Step 3 捕获到 Step 7 之间的替换。要求：捕获摘要 A，将同一 proof 路径覆写为 B，再用捕获值写 witness；保留 proofSha256 拒斥/不落状态断言。

## fix12 类级整扫（四类；每类清单 + 处置）

### 类 A：句柄绑定纪律（脚本整扫）

| 点位 | 处置 |
|---|---|
| proof/witness 读取 | `Read-P133JsonBytes`（L970）单 `FileStream` 打开后先 `Assert-P133HandleFinalPathMatches`（L516/L529）再读取；`Test-Path`/`Assert-P133NotReparse` 仅作早期拒绝，绑定以句柄最终路径为准 |
| 状态读取（`-Set` 读回 L1511、`-Status` L1586） | 均走 `Read-P133StateDocument` → 同一句柄绑定读取；`-Status` 另有 `Assert-P133FinalPathMatches` 预检 |
| 父目录打开 | `OpenVerifiedParent`（C# L246）按句柄校验目录/非重解析点/最终路径（ASCII fold + Ordinal），作为 `WriteStateAtomically` 的 `RootDirectory` |
| 临时文件创建 | `CreateTempRelative`（C# L287）相对已校验父句柄 `NtCreateFile`，再按句柄最终路径比对 |
| 重命名替换 | `RenameRelative`（C# L352）`NtSetInformationFile` RootDirectory=父句柄、ReplaceIfExists=1；无 `File.Replace`/`File.Move` |
| 状态删除 | `-Clear` L1541 走 `DeleteVerifiedFile`（C# L426）句柄校验 + `MarkDeleteOnClose`；无路径 `Remove-Item` |
| 父目录缺失 | 删除 `New-Item -ItemType Directory -Force`；L1482-1484 `Test-Path -LiteralPath $parent -PathType Container` 不成立即抛错，不创建任何目录/文件；随后 L1485 `Assert-P133StateChainNotReparse`、`Assert-P133FinalPathMatches` 与 `WriteStateAtomically` |
| 待发布字节校验 | 新增 `ConvertFrom-P133JsonBytes`（L1026）；L1506-1507 对 `$stateBytes` 先做 `1..262144`、无 BOM、严格 UTF-8、自定义 parser（重复键）、`Assert-P133AdmissionProof` 校验，通过后才调用 `WriteStateAtomically`；替换后 `Read-P133StateDocument` 读回保留 |
| 残留按路径修改 | 全文 grep：无 `Remove-Item`/`New-Item`/`File.Replace`/`File.Move`/`Set-Content`/`Out-File`/`Copy-Item`/`Move-Item` |

### 类 B：路径比较闭集（脚本全量 + Go 确认 + 边界用例）

全部路径比较改为显式 `[string]::Equals(..., Ordinal)`：
- `Assert-P133PathKeyEquals` L492（原 `-ceq`）
- `Assert-P133FinalPathMatches` L511（原 `-ceq`）
- `Assert-P133HandleFinalPathMatches` L529（原 `-ceq`）
- `Assert-P133StateChainNotReparse` 循环终止比较 L560-563（原 `-ceq`）
- `ConvertTo-P133CanonicalWindowsPath` 根路径裁剪比较 L1189-1191（原 `-ceq`）
- `Assert-P133AdmissionProof` artifact/anchor 不等比较 L1321-1323（原 `-ceq`）
- 四槽关系全部经 `Assert-P133PathKeyEquals`：L1305/L1310/L1315/L1320
- C# `PathsEqual` 已是 ASCII fold + `StringComparison.Ordinal`（L206）
- 保留非路径比较：SID `OrdinalIgnoreCase`（L1344/L1348/L1366/L1370）、`proofSha256` 十六进制比较（L1469）、JSON 字符 `-ceq/-cne`
- Go 确认：`agentRunnerAdmissionStateFoldASCIIPath` 使用 `!=`/`==` 字节/ordinal（`internal/console/agent_runner_admission_state.go:678-693`）；唯一 `EqualFold` 匹配固定前缀 `\\?\UNC\`（`agent_runner_admission_state_windows.go:197`），非路径关系比较
- 新增边界用例：PS 契约测试 `internal/adapters/p133_admission_proof_windows_test.go:1659`（precomposed U+00C9 vs decomposed U+0045 U+0301 ⇒ `-Set` 拒绝）；纯 Go 测试 `internal/console/agent_runner_admission_state_test.go:590-605`（fold 判不等 + 校验器端到端拒绝）

### 类 C：清理所有权（`TestP133AdmissionProofWindows` 整扫）

| 入口 | 处置 |
|---|---|
| marker 写失败 | L1809-1815：删除 `_ = os.RemoveAll(realTree)`；`preserveScene` 提前声明（L1797-1800），失败时 `preserveScene = true` + `t.Fatalf` 保留现场；外层 cleanup 尚未注册 |
| 最外层删除 cleanup | L1862-1877：`preserveScene || removedByTest` 短路 → stat 短路 → `realTreeOwnedByThisRun()` 逐字 `markerContent` 比较；不匹配设 `preserveScene=true` 并返回 |
| seal ACL reset cleanup | L1901-1925：同上短路与 marker 校验，不匹配设 `preserveScene=true` 不执行 reset；初始 seal 亦经 `requireOwnedTree`（L1906） |
| 失败路径自动 revert cleanup | L1943-1961：`removedByTest || !provisioned || preserveScene` + baseline 存在检查 + marker 校验；不匹配设 `preserveScene=true` 直接返回，不执行 revert |
| 正常路径 `runRevert`（含最终 ACL 恢复） | L1976-1987：调用前新增 `requireOwnedTree("run revert-policy-acl.ps1")`；不匹配 `preserveScene=true` + `t.Fatalf`，不执行 revert；覆盖 L2171/L2183/L2185 全部三次调用 |
| 正常路径显式删除 | L2235-2241：删除前 `realTreeOwnedByThisRun()`，不匹配 `preserveScene=true` + `t.Fatalf` |
| 整扫补充：`runApply` | L1962-1974：新增 `requireOwnedTree("run apply-policy-acl.ps1")` |
| 整扫补充：leg1/leg2 直接 ICACLS 注入 | L2161、L2176：注入前 `requireOwnedTree(...)` |
| 统一守卫 | `requireOwnedTree`（L1842-1850）；所有 `t.Cleanup` 保留 `preserveScene || removedByTest` 先短路 |

### 类 D：回归时序（`p133_admission_proof_windows_test.go:1353-1374`）

`p133WriteProofAndCaptureDigest` 写入 proof A 并捕获 `digestA` → 立即在写 witness 之前用 `p133ProofRawJSON` + `p133WriteRawJSONFile` 将同一 `proofPath` 覆写为 proof B → 再用 `p133WriteAdmissionWitnessDigest(t, digestA, witnessPath)` 写 witness → `-Set` 断言 exit 非 0、error 含 `proofSha256`、状态文件未创建。

## 机械读数（② fix12 报告 + 主控复核中）

- `gofmt -l internal/console internal/adapters`：空
- `go test ./internal/console -count=1`：`ok ... 18.253s`
- `go test ./internal/adapters -run TestP133AdmissionStateScriptContractWindows -count=1 -v`：`PASS`（`ok ... 342.053s`；含 precomposed/decomposed 边界与 missing-parent 断言）
- `go test ./internal/adapters -run 'TestP133AdmissionProofWindows|TestP133AdmissionWitnessForDigestWindows' -count=1 -v`：Witness `PASS`；Proof `SKIP`（未 opt-in）
- `go build ./...`、`go vet ./...`、`GOOS=linux go vet ./...`：exit 0
- PS 5.1 与 pwsh 7 `Parser::ParseFile`：OK；脚本 UTF-8 BOM + LF；pwsh 7 冒烟四项 `SMOKE-PASS`（正例 Set、覆盖写无临时残留/BOM/LF、缺失父目录拒绝且不创建、组合字符路径拒绝）
- 主控 after-fix12：`gofmt -l .` 空、build/vet/linux vet exit 0、`tools/contracts npm test` exit 0、全量 `go test -count=1 ./...` 进行中（完成后进入 evidence）

## 任务

收窄复审：只核 r4 五项发现是否由 fix12 闭合 + 类扫 A/B/C/D 覆盖是否成立；若发现全新类别，登记为残余、不再触发新轮。不重审全片、不修改文件、不执行命令。每条发现按严重度 + `file:line` + 逐字原句 + 理由 + 最小修复输出，确认闭合项标 `已核查、非问题`。末尾单独一行取自闭集：`RE-REVIEW: PASS` / `RE-REVIEW: PASS WITH FIXES` / `RE-REVIEW: PARTIAL` / `RE-REVIEW: FINDINGS`。
