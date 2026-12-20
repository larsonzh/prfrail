# P133 `S2-BYOK-ACL-ADMISSION` · ③ 契约事实核对复跑报告（fix2 后）

> 只读声明：本轮未修改任何仓库文件/测试/文档/契约/schema/fixtures/门禁，未做提升/icacls/账户/凭据操作，未 commit/push。Go/PowerShell 边界探针在系统临时目录运行并已删除；仓库 `tmp/` 未新增文件；`%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` 未被创建（`formal_state_exists=False`）。

## 1. F-1 至 F-6 逐项结论

| # | 结论 | 证据锚 |
|---|---|---|
| F-1 | **已闭合** | `internal/console/agent_runner_admission_state_windows.go:87-90` 首行 `if spec.Kind != guard.IdentityDedicated { return false }`；`agent_runner_admission_state_windows_test.go:289` 子用例「restricted kind cannot reuse a valid dedicated admission state」断言 ②=false、门槛错误串同时含 ②③（`:329-334`）；`TestAgentRunnerIdentitySelectionPassesWhenAllPrerequisitesHold` PASS（`agent_runner_identity_selection_test.go:117`） |
| F-2 | **主项闭合；大小写变体残留 Low（非阻塞）** | 顶层/tokenBinding/slot 三处重复键反例 `agent_runner_admission_state_test.go:315-329` PASS；严格解码/未知字段/尾部/大小/UTF-8 既有用例全 PASS。数组嵌套**非绕过**：扫描器为每个对象帧建键表（`agent_runner_admission_state.go:140-231`），探针在 `slotResults` 数组内对象重复键 ⇒ `duplicate object member`；转义重复键 `\u0073chemaVersion` 同样被拒（Token 已反转义）。**大小写变体绕过存在**：`:202-205` 精确串比较，而 Go `encoding/json` 对结构体字段大小写折叠 + last-wins；探针 `"kind":"restricted","Kind":"dedicated"`、`"Refusal":true,"refusal":false` ⇒ `scanErr=nil` 且解码结果与合法记录逐字段相同（`decodedSameAsValid=true`）；PS 5.1 `ConvertFrom-Json` 对大小写变体重复键报错。无授权绕过（最终解码值仍须过全部语义校验），但违背「任意嵌套对象重复键拒绝」的严格解码口径 → L-1 |
| F-3 | **主项闭合；边界时间口径残留 Low（非阻塞）** | `\z` 已用于 `Set-P133AdmissionState.ps1:131,154,162,165`；PS 5.1 探针：尾随 LF/空格均 `regex=False`、`tryparse=False`，与 Go `time.Parse` 拒尾随 LF 一致；常规基本/小数/偏移（`...Z`、`.1234567Z`、`.123+08:00`、`+08:00`、`-00:00`、`.5+08:00`）双方均接受。残余：PS 接受小写 `z`（`2026-12-20T10:00:00z`：`regex=True tryparse=True`），Go 拒绝；反向 Go 接受 >7 位小数、逗号小数、`+24:00`/`+23:59`/`+14:01`、公元 0000，PS 拒绝 → L-2 |
| F-4 | **主项闭合；自动恢复失败分支残留 Low（非阻塞）** | seal cleanup 守卫 `p133_admission_proof_windows_test.go:631-637`；`runRevert` 失败在 `:700` 先置 `preserveScene=true`；正常/成功路径 `preserveScene=false` 仍 reset（静态核对，提升腿本次 SKIP）；LIFO 顺序 = recreate（`:643-653`）→ seal resets → 最终删除（`:574-583`），重跑所有权标记与 04-admission 重建逻辑未破坏。残余：自动恢复 cleanup（`:664-674`）自身 revert 失败时 `:672` 声称「the scene is preserved」却未置 `preserveScene=true`，随后 seal cleanup 仍执行 `/reset` → L-3 |
| F-5 | **已闭合** | `p133ReadLocalAccountResidue`（`:261-320`）经只读 `Get-LocalUser` 机械计数 `pfrail_t_*` 并检查 dedicated 账户存在；cmdlet 缺失/命令失败/输出解析失败均 `t.Fatalf` fail-closed；断言 `:916-922`；`residue.json` 的 `TestAccountsPresent`/`DedicatedAccountPresent`/`DedicatedAccountDeleted` 为机械读数（`:980-984`），`AccountsCreated`/`AccountMutations` 仍声明 0（本腿不建账户，Info）。本机 `Get-LocalUser` 可用=True |
| F-6 | **已闭合** | `TestAgentRunnerAdmissionProductionParsingChainWindows`（`agent_runner_admission_state_windows_test.go:554-636`，无 skip）；本会话非提升实跑 **PASS 0.01s**；断言 `lookupLocalAccountSIDText` 回解 operator SID 一致，operator SID 状态被 `agentRunnerAdmissionStateValidate` 拒绝，且 `agentRunnerAdmissionStateAuthorizes` 返回 false（`:633-634`） |

## 2. 复跑原始输出摘要

| 命令 | 退出码 | 原始读数摘要 |
|---|---|---|
| `gofmt -l internal/console internal/adapters` | 0 | 无输出（空） |
| `go build ./...` | 0 | 无输出 |
| `go vet ./...` | 0 | 无输出 |
| `GOOS=linux go vet ./internal/console/` | 0 | 无输出（跨平台编译面通过） |
| `go test -count=1 ./internal/console/` | 0 | `ok github.com/larsonzh/prfrail/internal/console 20.360s` |
| 聚焦 console（`TestAgentRunnerAdmissionProductionParsingChainWindows` 等） | 0 | `--- PASS: TestAgentRunnerAdmissionProductionParsingChainWindows (0.01s)`；`AdmissionStateValidWindows` PASS；`SubjectBindingWindows` 11 子用例全 PASS（含 restricted 复用用例）；`FailClosedWindows` 7 子用例全 PASS；`CurrentShortCircuitsAdmissionReadWindows` PASS；`KeepsRunLevelLeaseUnreachableWithAdmissionStateWindows`、`RefusesNonCurrentOnWindows`、`PassesWhenAllPrerequisitesHold`、`AssemblyRefusesWithZeroFootprint` 全 PASS |
| `go test -count=1 -run 'TestP116\|TestP133' ./internal/adapters/ -v` | 0 | `--- SKIP: TestP116AclRehearsalWindows`（非提升）；`--- PASS: TestP133AdmissionStateScriptContractWindows (40.74s)`；`--- SKIP: TestP133AdmissionProofWindows`（非提升，`p133_admission_proof_windows_test.go:447`）；`ok .../internal/adapters 42.227s` |
| Go 临时探针（扫描器逐字副本 + stdlib） | 0 | 大小写变体重复键 `scanErr=nil`、`decodedSameAsValid=true`；数组内精确重复键与 `\u0073` 转义重复键均 `duplicate object member`；时间解析读数见 §1 F-3 |
| PS 5.1.26100.9711 探针 | 0 | 尾随 LF/空格 `regex=False`；小写 `z` `tryparse=True`；`{ "a":1,"A":2 }` 报错「包含重复的键」；精确重复键 props=1 last-wins |
| `git status --porcelain=v1 -uall` | 0 | 仅 12 个预期路径：2 台账 + 2 selection 文件修改 + 8 个新文件（`p133_admission_proof_windows_test.go`、`agent_runner_admission_state{,_other,_other_test,_test,_windows,_windows_test}.go`、`Set-P133AdmissionState.ps1`）；无冻结件改动 |
| `git -C d:\LZProjects\sessbridge status --porcelain=v1 -uall` | 0 | 0 行 |
| 编码/行尾扫描（12 文件） | 0 | `.md`/`.ps1` BOM=True + LF + CRLF=0 + UTF-8；全部 `.go` BOM=False + LF + CRLF=0 + UTF-8 |
| `tmp` 顶层 | 0 | `.gitkeep`、`gates-cache`、`P133-S2-BYOK-ACL-ADMISSION`（无根残留） |

## 3. 新缺陷 / 契约冲突核对

- 未发现 Medium+ 新缺陷；未触 CONTRACTS C1/A5 文本、schema、fixtures、门表、冻结件。
- `agent_runner_identity_selection.go` 语义保持：current 先短路（R2-3 保留）、非 current 固定 ①→②→③ 顺序、kind 闭集、哨兵可 `errors.Is`、不重写 spec；仅将 `spec` 传入前置②并新增 kind 判定（符合 A5「该身份的准入证据」）。
- 新增 Go 代码跨平台编译通过：`!windows` 半面（`agent_runner_admission_state_other.go` + `_other_test.go`）补全 `agentRunnerAdmissionStateAuthorizes` 与测试隔离函数；`ExecuteAgentRunnerRun` / `cli.go` / `PublicationDurabilityFor` 零改动。
- 停点 1 追加绑定（state subjectAccount/SID ↔ spec.Account 解析链，R7 共用）实现与测试仍在位且 PASS。

## 4. ① 方案 §7 测试覆盖矩阵（含不可测项）

| §7 测试点 | 状态 | 证据 |
|---|---|---|
| 正例 `TestAgentRunnerIdentitySelectionAdmissionStateValid` | **PASS** | `agent_runner_admission_state_windows_test.go:116` |
| 正例 `PassesWhenAllPrerequisitesHold` | **PASS** | `agent_runner_identity_selection_test.go:117` |
| 正例 提升腿 `TestP133AdmissionProofWindows` | **不可测（本次会话）** | SKIP：非提升；需用户提升 + 真实 `proofrail/agent-runner` 凭据 |
| 反例 `RefusesNonCurrentOnWindows` | **PASS** | `agent_runner_identity_selection_test.go:67` |
| 反例 提升腿拒绝注入 `TestP133AdmissionProofInjectionRefusedWindows` | **不可测（本次会话）** | 实为提升腿 Step 4 两条注入 + `requireScriptRejectsRefusalProof`；随提升腿 SKIP |
| 反例 `AdmissionStateInvalid`（含重复键） | **PASS** | `agent_runner_admission_state_test.go:130`（含 `:315-329` 三个重复键子用例）；但大小写变体未覆盖 → L-1 |
| 边界 current 短路零状态读 | **PASS** | `..._windows_test.go:414`（read 计数 0，对照 1） |
| 边界 current+options（R2-3）、unknown/appcontainer | **PASS** | `agent_runner_identity_selection_test.go:39,132` |
| 边界 状态截断/半写 | **部分覆盖** | 纯校验器有 truncated/malformed；无 rename 中断测试 |
| 并发 状态写-读竞争 | **未覆盖** | 无并发读者/写者测试（脚本为 GUID temp + Replace/Move） |
| 并发 apply/revert 并行 | **按方案降级** | 单写者纪律；证据为提升腿顺序二次 apply（未跑） |
| 崩溃 apply 后 kill ⇒ 独立 revert | **未显式覆盖** | 脚本跨进程可恢复，但无 kill 注入测试 |
| 崩溃 `KeepsRunLevelLeaseUnreachable` | **PASS** | 基线 + `...WithAdmissionStateWindows`（0.01s） |
| 零足迹 `AssemblyRefusesWithZeroFootprint` | **PASS** | focused run PASS |
| 追加绑定 / R7 轮换错位 | **PASS** | `SubjectBindingWindows` 11 子用例 |
| 非 Windows 恒 false | **编译面通过 / 运行时不可测** | `GOOS=linux go vet ./internal/console/` exit=0；未在 Linux 执行 |
| 真实 dedicated 凭据派生 / ACL 实树 apply-revert / Go 门禁读回已装正式状态 | **不可测（需提升/真实凭据）** | 提升腿 SKIP；生产解析链仅以非提升 operator-SID 拒绝路径验证（F-6） |

## 5. 发现清单

| 级别 | file:line | 被违反的句子 | 最小修复 |
|---|---|---|---|
| Low | `internal/console/agent_runner_admission_state.go:202-205`（配 `:135-139` 注释） | 注释/方案 §4「严格解码」——「duplicate object members at any nesting depth … refused」；Go `encoding/json` 把大小写变体映射到同一字段并 last-wins（探针：`"kind":"restricted","Kind":"dedicated"`、`"Refusal":true,"refusal":false` 通过扫描且解码为合法记录），PS 5.1 则拒 | 判重键改为大小写归一（如 `strings.ToLower(key)` 或 `EqualFold` 查已见键），并补大小写变体重复键反例测试 |
| Low | `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1:131` | 方案 §10「Go ↔ PS 同一 schema/校验语义」/ 任务 F-3「与 Go 口径一致」：`-notmatch` 默认大小写不敏感且 .NET `TryParseExact` 接受字面 `z`（探针小写 `z` regex=True、tryparse=True），Go 拒绝；反向 Go 接受 >7 位小数、逗号小数、超 ±14:00 偏移与公元 0000，PS 拒绝 | 时间正则改 `-cmatch`（拒小写 `z`）；统一两侧小数位/偏移范围，并加入共用互验样例 |
| Low | `internal/adapters/p133_admission_proof_windows_test.go:664-674` | 方案 §11「revert 失败/差异 … 保留现场树」及 `:672` 自身错误串「the scene is preserved」：自动恢复 cleanup 的 revert 失败分支未置 `preserveScene=true` 即 return，随后（LIFO）三处 seal cleanup（`:631-637`）仍 `icacls /reset` 抹除现场 ACL | 在 `:672` 报错后、`return` 前设置 `preserveScene = true` |

补充观察（Info，不阻塞）：
- `AccountsCreated`/`AccountMutations`（`p133_admission_proof_windows_test.go:980-981`）仍为声明值 0；F-5 要求的 `pfrail_t_*` 计数与 dedicated 存在性已机械测量。
- 数组嵌套与转义重复键经探针确认非绕过；仅大小写变体残留（L-1）。
- Go `time.Parse(time.RFC3339)` 对 `+24:00`/`+08:60` 等偏移的宽松是 stdlib 既有行为，PS 更严；方向为 fail-closed。

## 6. 阻塞项

- 无。前轮唯一阻塞项 F-1（Medium，restricted 复用 dedicated 准入状态）已闭合；F-2/F-3/F-4 主项已闭合，仅余 L-1～L-3（均为 Low，不构成安全绕过或放行风险）。

TEST: DONE