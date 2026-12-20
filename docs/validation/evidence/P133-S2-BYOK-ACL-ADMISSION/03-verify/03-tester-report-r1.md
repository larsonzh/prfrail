# P133 `S2-BYOK-ACL-ADMISSION` · ③ 契约事实核对报告（只读）

> 只读声明：本轮未修改任何文件/测试/文档/契约/schema/fixtures、未执行提升/icacls/账户/凭据操作、未 commit/push。测试运行仅产生 `%TEMP%` 临时目录；仓库 `tmp/` 与 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` 均未被写入。

## 1. 核对项结论

| # | 核对项 | 结论 | 证据锚 |
|---|---|---|---|
| 1.1 | C1 `current` 先短路、不读状态文件；R2-3 current+options 拒绝 | **符合**。`current` 分支在 `agentRunnerValidateIdentitySelection` 内先返回，传空先决集，不调用状态读取；R2-3 错误串保留 `no run state was created` | `internal/console/agent_runner_identity_selection.go:131-137`、`:80-86`；测试 `agent_runner_admission_state_windows_test.go:414`（reads 计数：current/current+options = 0，non-current 对照 = 1）；`agent_runner_identity_selection_test.go:39` |
| 1.2 | 非 current 固定顺序缺失清单、kind 闭集、哨兵、不改 spec、不静默降级 | **符合**。顺序固定 ①→②→③；kind 闭集 restricted/dedicated；`ErrAgentRunnerIdentitySelectionRefused` 可 `errors.Is`；spec 按值传入不写回 | `agent_runner_identity_selection.go:88-124`；测试 `:67`、`:99`、`:117`、`:132`、`:199` |
| 1.3 | `ExecuteAgentRunnerRun` 调用点与 `cli.go` 零改动 | **符合**。`runtime_agent.go:220` 未改，`cli.go` 不在变更集 | `git status`（见 §5） |
| 1.4 | 状态有效时 windows 非 current：①真/②真/③假、仅缺③错误串、仍拒 non-current、不宣称解锁、`PublicationDurabilityFor` 未改 | **符合**。生产证据集仍空，③ 结构性为 false | `agent_runner_identity_selection.go:63-74`；`internal/adapters/agent_runner_replay_store.go:74-90`；测试 `agent_runner_admission_state_windows_test.go:116`（PASS） |
| 1.5 | 用户追加绑定：state `subjectAccount`/`subjectSid` 与本次选择 `spec.Account`（SID 解析链）一致，不一致 ⇒ false；R7 共用校验 | **符合（Account/SID 维度）**。state 内 `subjectAccount→SID == subjectSid` 且 `spec.Account→SID == subjectSid`；R7 轮换错位走同一校验 | `internal/console/agent_runner_admission_state.go:162-188`；测试 `agent_runner_admission_state_windows_test.go:174`（10 个子用例含 R7 old/new，PASS） |
| 1.6 | `spec.Kind`（restricted/dedicated）是否校验、是否产生绕过/C1 冲突 | **存在真实缺陷（Medium，F-1）**：`agentRunnerAdmissionStateAuthorizes` 仅取 `spec.Account`，不比对 `spec.Kind`；restricted + Account（= dedicated 账户）+ 合法 dedicated 状态 ⇒ ② 返回 **true**，错误串漏报②。当前因③结构性 false **无端到端 C1 放行绕过**；但 ③ 转 proven 后会绕过 C1 的 Step 0 前零足迹拒绝 | `agent_runner_admission_state_windows.go:81-111`（无 kind 判断）；`agent_runner_identity_selection.go:47-51`；`docs/CONTRACTS.md:237`（A5「该身份的准入证据」）；P116 `01-arch-design.md:68/:187/:243`（deny 面仅 dedicated） |
| 1.7 | 非 Windows 平台恒 false 且不读状态文件（含编译面/共享测试） | **符合**。`platform != "windows"` 在任何状态访问前返回 false；`!windows` 半面恒 false | `agent_runner_identity_selection.go:47-51`；`agent_runner_admission_state_other.go:10-12`；`GOOS=linux go vet ./internal/console/` exit=0；`agent_runner_admission_state_other_test.go:18`（编译面，未在本机运行） |
| 2.1 | 状态 schema fail-closed：字段存在性/schemaVersion/takenAtUtc/kind/SID 格式/非操作员/非内置/双摘要 ValidHash 且不等/四槽 role/kind/7/0/path/tokenBinding 全真/refusal 显式 false | **符合**。65 个反例子用例全部覆盖并通过 | `agent_runner_admission_state.go:132-235`；`agent_runner_admission_state_test.go:130`（65 子用例 PASS） |
| 2.2 | 未知字段/尾部/类型错误/空值/BOM/UTF-8/大小 | **符合**。`DisallowUnknownFields` + 二次 Decode 判尾；BOM/UTF-8/大小/空值均拒 | `agent_runner_admission_state.go:102-130`；测试含 `bom_prefix`/`trailing_value`/`oversized_record`/`top-level array` 等 |
| 2.3 | 重复键是否漏过 | **漏过（Low，F-2）**：Go `encoding/json` 重复键 last-wins；PS 5.1 `ConvertFrom-Json` 实测同样 last-wins（`{"a":true,"a":false}` ⇒ 1 属性、值 False）。两者一致、无跨校验器绕过，但不符合严格 schema 的拒绝预期 | `agent_runner_admission_state.go:118-130`；PS 实测输出（§5） |
| 2.4 | PS 校验器 ↔ Go 校验器字段/语义一致性 | **主体一致，边缘不一致（Low，F-3）**。role 名/`7`/`0`/kind/tokenBinding/refusal/双摘要不等均一致；但 PS `.NET $` 接受尾随 LF，Go `ValidHash` 拒 | PS `Set-P133AdmissionState.ps1:131,149,157,160`；Go `internal/evidence/event.go:23`；PS 实测 `digest_regex_match=True`、`tryparse_trailing_lf=True` |
| 2.5 | 是否存在状态字段可被伪造使②误真（无真实准入证明） | **威胁模型内无可被非授权主体伪造的字段**；状态文件位于操作员 `%LOCALAPPDATA%`、无签名/无时效校验，操作员本人可手写合法 schema 通过 —— 与方案 §4「① 状态文件位于操作员 %LOCALAPPDATA% 作用域（dedicated 账户写不到）」的信任模型一致（Info） | `agent_runner_admission_state_windows.go:65-79`；`docs/CONTRACTS.md:237`；方案 §4 |
| 2.6 | 内置/本地 SID 边界 | **边界记录（Info）**：regex 已排除 3 个 well-known SID，故 `switch S-1-1-0/S-1-5-18/S-1-5-32-544` 不可达；未校验本地 SAM 域 / RID 500/501（与 `Resolve-P116SubjectSid` 一致，且 proof 腿以 `managedPolicyRequireLocalAccountSID` 约束） | `agent_runner_admission_state.go:50,157-162` |
| 3.1 | `Set-P133AdmissionState.ps1` 仅做状态文件操作（无 ACL/icacls/账户/凭据） | **符合**。脚本与 dot-source 库无 icacls/Set-Acl/NetUser/Credential 调用；`Resolve-P116SubjectSid` 仅只读解析 | 全文 grep；`Set-P133AdmissionState.ps1:1-6` |
| 3.2 | 复用 P116 库、无重复 ACL 规则 | **符合**：dot-source `p116-acl-lib.ps1`，复用 `Write-P116JsonFile`、`Get-P116NormalizedPath`、`Resolve-P116SubjectSid`、`Assert-P116WritableFile` | `Set-P133AdmissionState.ps1:25,79-105,225-231` |
| 3.3 | 原子写/临时文件/重解析点/`-Set`/`-Clear`/`-Status` 契约/失败不覆盖原状态 | **符合**（含观察）：同目录 GUID 临时文件 → `File.Replace`/`Move` → 读回；失败 catch 清临时文件；拒绝 proof 不建/不改状态（测试含 sentinel 不被改写）。观察：仅检查末级组件重解析点；`Move` 后读回失败会报错但新状态已落盘（Info） | `Set-P133AdmissionState.ps1:225-268,285-320,322-341,343-368`；测试 `p133_admission_proof_windows_test.go:284`（PASS） |
| 3.4 | 编码 BOM+LF、PS 5.1 解析 | **符合**：`.ps1` BOM=true/LF/UTF-8；`Parser::ParseFile` errors=0；PS 5.1.26100.9711 | §5 输出 |
| 4.1 | 提升腿静态核对：仅复用既有 apply/revert 脚本；真实 dedicated 凭据派生/同源绑定/本地账户校验 | **静态合理**：`guard.DeriveManagedIdentityToken(dedicated)` → `lease.Handle()`；断言 primary/无 restricting/`managedPolicyRequireLocalAccountSID`/非操作员/`SidTypeUser`/account↔SID 回解；ACL 写入仅经 `apply-policy-acl.ps1`/`revert-policy-acl.ps1`（注入用既有 `identityTestRunICACLS` 测试夹具，非生产路径） | `p133_admission_proof_windows_test.go:399-470,620-700,806-857` |
| 4.2 | 提升腿静态核对：apply 幂等、`:1`/`:2` 观测 nil+ValidHash+不等、两条拒绝注入+恢复、终态 revert 与残留零后才写正式状态、失败路径恢复、标记/重跑幂等 | **静态合理**（本会话 SKIP，未实跑）：二施全 `unchanged`；`:1`/`:2` 观测断言；leg1（四槽 icacls grant 改写 deny ⇒ policy directory）/leg2（artifact 去继承+去 deny+grant ⇒ artifact）与 P116 测试同形；最终 revert 断言 `restoral: zero-difference`；`-Set` 在 Step 7（删除树/残留检查后）；失败清理自动 revert + `preserveScene`；real-tree/outDir 双所有权标记支持重跑 | `p133_admission_proof_windows_test.go:640-880`；对照 `p116_acl_rehearsal_windows_test.go:276-289,356` |
| 4.3 | 提升腿清理/残留证据缺陷 | **Low×2**：① `preserveScene` 时 seal 的 `icacls /reset` cleanup 仍会重置现场 ACL（F-4）；② 账户残留字段为硬编码，未机械枚举（F-5） | `p133_admission_proof_windows_test.go:540-574,597-613,633,903-911` |
| 4.4 | `TestP133AdmissionStateScriptContractWindows` 覆盖与运行 | **PASS，41.46s**（9 次 `powershell.exe` 启动，主要耗时在库 Add-Type 编译）；覆盖 missing/invalid `-Status`、`-Clear` 幂等与删除、非法参数组合、refusal proof 拒绝且不建/不改状态。未覆盖非提升下的合法 `-Set` 成功路径（仅提升腿 Step 7 覆盖） | `p133_admission_proof_windows_test.go:284-397`；§5 输出 |
| 5.1 | 变更集边界/冻结件零改动 | **符合**：仅 2 个台账 + 2 个 console 文件修改 + 8 个新文件；CONTRACTS/准则/schemas/testdata/tools/gates/s1-exit/CHECKLIST/P124–P132/P116 四脚本/cli.go 零改动；sessbridge porcelain=0 | §5 `git status` |
| 5.2 | 编码/行尾/格式/构建/测试/临时件卫生 | **符合**：`.md`/`.ps1` BOM+LF；`.go` 无 BOM+LF；`gofmt -l .` 空；build/vet/linux vet/test 全绿；tmp 顶层仅 `.gitkeep`、`gates-cache`、`P133-S2-BYOK-ACL-ADMISSION` | §5 全部原始读数 |

## 2. 发现清单

| 级别 | file:line | 被违反的句子 | 最小修复 |
|---|---|---|---|
| **Medium** | `internal/console/agent_runner_admission_state_windows.go:81-111`（配合 `agent_runner_identity_selection.go:47-51`） | `docs/CONTRACTS.md:237` A5：「在受管身份下执行 ACL 供给时，供给目标 SID 为该受管身份 SID；供给完成后，仅当以同一绑定的受管令牌完成身份观测域…才可作为**该身份**的准入证据」；P116 `01-arch-design.md:68/:187/:243`（deny 面仅 dedicated，restricted 不施加）；停点 1 追加绑定「封死跨主体复用缺口」 | `agentRunnerAdmissionStateAuthorizes` 首部增加 `if spec.Kind != guard.IdentityDedicated { return false }`（状态 schema 恒为 `dedicated`，P116 供给仅覆盖 dedicated）；在 `TestAgentRunnerIdentitySelectionAdmissionStateSubjectBindingWindows` 增 restricted+Account + 合法 dedicated 状态的用例，断言②=false 且错误串同时含②③。可选加固：按 R2-3 同口径在 C1 门禁拒绝非 current 的畸形选项（restricted+Account、dedicated+SID 选项） |
| Low | `internal/console/agent_runner_admission_state.go:118-130` | 方案 §4/§10「严格解码 / 严格 JSON 解码复核」（重复键应 fail-closed） | 在 `agentRunnerAdmissionStateDecode` 增加 token 级重复键检测（`json.Decoder.Token()` 逐对象记录已见键），新增 duplicate-key 拒绝用例；PS 侧可不改（`-Set` 回写会归一化）或同步拒绝 |
| Low | `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1:131,157,160` ↔ `internal/evidence/event.go:23`、`agent_runner_admission_state.go:138-146` | 方案 §10「Go ↔ PS 同一 schema/校验语义」 | 正则 `$` 改 `\z`（或显式长度/字符校验）；时间改用 `TryParseExact`（`'yyyy-MM-ddTHH:mm:ss.FFFFFFFK'` 族）拒绝尾随空白 |
| Low | `internal/adapters/p133_admission_proof_windows_test.go:540,572-574,597,633` | 方案 §11「revert 失败/差异 … 保留现场树」；起跑清单「失败路径恢复」 | `preserveScene=true` 时跳过三处 seal 的 `icacls /reset` cleanup（本测试内联注册带 `preserveScene` 守卫的 cleanup，或扩展夹具接受跳过判定），确保现场 ACL 原样保留 |
| Low | `internal/adapters/p133_admission_proof_windows_test.go:903-911` | 方案 §3 残留零四类「断言 `pfrail_t_` 枚举 0、真实 dedicated 账户不被删改」 | 在删除树前/后以只读 `NetUserEnum`（或等价）机械计数 `pfrail_t_*` 并验证 dedicated 账户仍存在/SID 不变，写入 `residue.json`；若不做则如实标注为「代码构造保证、未机械测量」 |
| Low | `internal/console/agent_runner_admission_state_windows.go:107-184` | 方案 §10「Go ↔ PS 同一 JSON 样例互验」/ 提升腿「② 结构式转真落盘」可验证性 | 生产 Windows 链 `lookupLocalAccountSIDText` / `currentOperatorUserSIDText` 目前无任何非提升测试直接调用（仅纯 helper `agentRunnerAdmissionRequireUserSIDType` + 测试缝 fake）；提升腿也只跑 PS `-Set/-Status`、未用 Go 门禁读回。建议加一个非提升 console 测试：用当前进程 token 经 `LookupAccountSidW` 得操作员账户名 → `lookupLocalAccountSIDText` 必须等于 `currentOperatorUserSIDText()`，且该 SID 被状态校验拒绝 |
| Info | `internal/console/agent_runner_admission_state.go:157-162` | — | built-in `switch` 因 regex 已排除 `S-1-1-0/S-1-5-18/S-1-5-32-544` 而不可达；未拒 RID 500/501/域账户（与 `Resolve-P116SubjectSid` 一致，operator 信任模型下为边界记录） |
| Info | `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1:272-275` | — | 重解析点仅检末级（与 P116 库 `Assert-P116WritableFile` 一致）；`File.Move` 后读回失败会报 exit 1 但新状态已落盘；状态无签名/无 `takenAtUtc` 时效校验（方案 §4 威胁模型接受） |
| Info | `internal/adapters/p133_admission_proof_windows_test.go:806-857` | 方案 §11「竞争 allow … 真实令牌四槽写入全拒、workspace 可写」 | 提升腿采用 P116 3b 的 icacls 改写拒绝形态，未包含真实令牌直接写探针（workspace 可写 / 四槽不可写）；属覆盖口径差异，建议在报告如实登记 |

### F-1 可复现步骤与影响判定（明确回答）

- **可复现（包内单元级别）**：
  1. 复用 `agent_runner_admission_state_windows_test.go` 的 `p133InstallAdmissionStateSeams` + `p133WriteAdmissionStateFixture(p133ValidAdmissionState())`（subject = `pfrail_ded` / SID `...-2002`）。
  2. 调用 `agentRunnerManagedProvisioningAdmissionInEffect("windows", guard.ProcessIdentitySpec{Kind: guard.IdentityRestricted, Account: "pfrail_ded"})` ⇒ 返回 **true**（状态仅校验 `spec.Account` 解析到 `subjectSid`，不比对 `spec.Kind`）。
  3. 调用 `agentRunnerValidateIdentitySelection(spec, "windows")` ⇒ 错误串仅含 `(platform x premise) publication durability not proven`，**漏报** `managed-identity ACL provisioning admission not proven`，即对 restricted 身份宣称前置②已成立。
- **当前影响判定**：**不是当前可端到端复现的 C1 放行绕过** —— ③ `publicationDurabilityProven` 由空生产证据集恒为 false，门禁仍拒绝；且 `restricted+Account` 属畸形 spec，`managedBorrowedRestrictedLeaseMatchesSpec` 会在 spawn 拒绝 account binding。**但**它与 A5「该身份的准入证据」及 C1 受管身份供给前置语义冲突；一旦后续耐久前片令③为 proven，该畸形选择将先通过 C1（前置②被 dedicated 状态误真），经过 lease 派生、Step 0、probe permit 与 run-root 创建后才在 spawn 被拒，破坏 C1「Step 0 前拒绝、零足迹」边界。故判 **Medium**、需 ② 最小修复。

## 3. ① 方案 §7 测试覆盖矩阵

| §7 测试点 | 状态 | 测试 / 证据 |
|---|---|---|
| 正例 `TestAgentRunnerIdentitySelectionAdmissionStateValid` | **已覆盖 PASS** | `TestAgentRunnerIdentitySelectionAdmissionStateValidWindows`（`..._windows_test.go:116`）+ `TestAgentRunnerAdmissionStateValidateAcceptsValidRecord` |
| 正例 `PassesWhenAllPrerequisitesHold` | **已覆盖 PASS** | `agent_runner_identity_selection_test.go:117` |
| 正例 提升腿 `TestP133AdmissionProofWindows` | **不可测（本会话）** | SKIP：非提升会话；需用户提升 + 真实 `proofrail/agent-runner` 凭据；静态核对见 §1.4/1.5 |
| 反例 `RefusesNonCurrentOnWindows` | **已覆盖 PASS** | `agent_runner_identity_selection_test.go:67`（隔离缺失状态，错误串含②③+`no run state`） |
| 反例 提升腿拒绝注入 `TestP133AdmissionProofInjectionRefusedWindows` | **不可测（本会话）** | 实为 `TestP133AdmissionProofWindows` Step 4 两条注入（四槽 competing grant / artifact 去 deny+grant）+ `requireScriptRejectsRefusalProof`；随提升腿 SKIP |
| 反例 `AdmissionStateInvalid`（坏 JSON/坏摘要/refusal/空 SID/kind=restricted/操作员 SID 等） | **已覆盖 PASS** | 65 子用例 `agent_runner_admission_state_test.go:130` + 10 绑定子用例 `..._windows_test.go:174` + 7 fail-closed 子用例 `:321` |
| 边界 current 零状态读 | **已覆盖 PASS** | `..._windows_test.go:414`（read hook 计数 0 / 对照 1） |
| 边界 current+options（R2-3）、unknown/appcontainer | **已覆盖 PASS** | `agent_runner_identity_selection_test.go:39,132` |
| 边界 状态截断/半写 | **部分覆盖** | 纯校验器有 `truncated json`/`empty`/`malformed`；无真实 rename 中断/半写原子性测试 |
| 并发 状态写-读竞争（temp+rename 原子性） | **未覆盖** | 无并发脚本/读者测试（实现为 GUID temp + `File.Replace/Move`） |
| 并发 apply/revert 并行 | **按方案降级** | 方案声明单写者、证据=顺序二次 apply 零动作（提升腿内，未跑） |
| 崩溃 apply 后 kill ⇒ 独立 revert | **未显式覆盖** | apply/revert 天然跨进程；失败清理路径静态有，但无 kill 注入测试 |
| 崩溃 租约不可达 `KeepsRunLevelLeaseUnreachable` | **已覆盖 PASS** | `agent_runner_identity_selection_test.go:231` + `..._windows_test.go:467`（状态有效仍因③拒绝+零足迹） |
| 零足迹 `AssemblyRefusesWithZeroFootprint` | **已覆盖 PASS** | `agent_runner_identity_selection_test.go:199` + `..._windows_test.go:467` |
| 追加绑定/R7 轮换错位 | **已覆盖 PASS** | `..._windows_test.go:174` |
| 非 Windows 恒 false | **编译面已验证 / 运行时不可测** | `GOOS=linux go vet ./internal/console/` exit=0；`agent_runner_admission_state_other_test.go` 仅能交叉编译，未在本机执行 |
| 真实 dedicated 凭据派生 / ACL 实树 apply-revert / Go 生产解析链对已装状态读回 | **不可测（需提升/真实凭据）** | 提升腿 SKIP；生产解析链另见 F-6（Low） |

## 4. 复跑命令与原始输出摘要

| 命令 | 退出码 | 原始读数摘要 |
|---|---|---|
| `git status --porcelain=v1 -uall` | 0 | 仅 P133 预期：`M docs/t027/REMAINING_SLICES{,_EN}.md`、`M internal/console/agent_runner_identity_selection{,_test}.go`、`?? internal/adapters/p133_admission_proof_windows_test.go`、`?? internal/console/agent_runner_admission_state{,_other,_other_test,_test,_windows,_windows_test}.go`、`?? tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`（8 个新文件） |
| `git diff --numstat` | 0 | 台账 `+25/-0` / `+25/-0` 对称；selection.go `+35/-15`；selection_test.go `+35/-14` |
| `git -C d:\LZProjects\sessbridge status --porcelain=v1 -uall` | 0 | 0 行 |
| `gofmt -l .` | 0 | 无输出（空） |
| `go build ./...` | 0 | 无输出 |
| `go vet ./...` | 0 | 无输出 |
| `GOOS=linux go vet ./internal/console/` | 0 | 无输出 |
| `go test -count=1 ./internal/console/` | 0 | `ok github.com/larsonzh/prfrail/internal/console 17.242s` |
| `go test -count=1 -run 'TestAgentRunnerIdentitySelection\|TestAgentRunnerAdmission' ./internal/console/ -v` | 0 | 17 个顶层测试全部 `--- PASS`；`ok github.com/larsonzh/prfrail/internal/console 0.429s` |
| `go test -count=1 -run 'TestP116\|TestP133' ./internal/adapters/ -v` | 0 | `--- SKIP: TestP116AclRehearsalWindows`（非提升）；`--- PASS: TestP133AdmissionStateScriptContractWindows (41.46s)`；`--- SKIP: TestP133AdmissionProofWindows`（非提升，`p133_admission_proof_windows_test.go:401`）；`PASS`；`ok github.com/larsonzh/prfrail/internal/adapters 42.935s` |
| PS Parser 5.1 解析 | 0 | `parser_errors=0`，`ps_version=5.1.26100.9711` |
| PS 5.1 内联语义探针 | 0 | `date_is_string=True`；重复键 last-wins（`dup_a=False props=1`）；`regex_trailing_newline_matches=True`；`digest_regex_match=True`；`tryparse_trailing_lf=True`；`sid_with_lf_rejected`；`trailing_json_rejected` |
| 编码/行尾扫描（12 个文件） | 0 | `.md`/`.ps1`：`bom=True lf>0 crlf=0 utf8=True`；全部 `.go`：`bom=False lf>0 crlf=0 utf8=True` |
| `tmp` 卫生 | 0 | 顶层仅 `gates-cache`、`P133-S2-BYOK-ACL-ADMISSION`、`.gitkeep`；P133 目录仅 00-step0/01-plan/02-stop1/06-dispatch-receipts 既有件，无 `real-tree`/`04-admission` 残留 |
| 正式状态文件存在性 | 0 | `formal_state_exists=False` |

## 5. 阻塞项

- **F-1（Medium）**：`agentRunnerAdmissionStateAuthorizes` 未校验 `spec.Kind`，restricted + Account 选择可复用 dedicated-only 准入状态令前置②误真（当前因③结构性 false 未形成端到端放行，但违背 A5「该身份的准入证据」并将在③转 proven 后破坏 C1 零足迹拒绝边界）。

TEST: BLOCKED — 阻塞项：F-1（Medium）`internal/console/agent_runner_admission_state_windows.go:81-111` admission state 未校验 `spec.Kind`，restricted 可复用 dedicated 准入证明使前置②误真。