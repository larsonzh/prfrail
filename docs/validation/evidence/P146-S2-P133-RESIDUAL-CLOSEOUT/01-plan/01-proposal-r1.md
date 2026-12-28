DESIGN: DONE

# P146 `S2-P133-RESIDUAL-CLOSEOUT` · ① 架构方案书（只读实证，未改任何文件）

- 角色/载体：① 架构师 `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（只读，产出 = 本方案书）。
- 日期：2026-12-28 · 基线实测：HEAD = `b9ad6658c864de887225e1dd1d37ddbb224fb988`；porcelain 含步骤 0 已落盘件（`docs/DEV_PLAN{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md` M + `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/` ??，本片未触碰）；setter 首字节 `EF BB BF`（UTF-8 BOM）+ PS Parser 0 错误；schemas = 38 件、`testdata/contracts` = 17 件、`tools/gates/**` 零 P133/admission 引用（grep 空）。
- 结论摘要：**推荐案 A（仅 PS 侧写入门）** + **R-8 维持并登记销项** + **runRoot 维持不校验并登记**；生产 Go 读取面**零改动**；`schemas/`、fixtures、门表、CONTRACTS、准则 v1.100、`tools/gates/**` 判据本体**零改动**；P133 冻结报告对与证据包 **SHA256 恒等**。盲审按 §7.7 **命中「身份」触发词 ⇒ 必抽 1**。

---

## 1 输入核对与磁盘事实（file:line，均实读）

### 1.1 setter 当前 `-Set` 流程（`tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`）

- 动作仲裁（:1421-1438）：恰好一个动作；`-ProofPath`/`-WitnessPath` 仅限 `-Set`。
- `-Set` 主体（:1444 起）：① `Read-P133WitnessDocument`（:1414 定义）读 witness；② 有界读 proof 字节 + `Assert-P133AdmissionProof`（:1202 定义）；③ 重算 `proofSha256` 并与 `witness.proofSha256` 绑定比较（:1470：`the admission witness proofSha256 does not match the proof file digest`）；④ `Resolve-P133StatePath`（:31）→ 父目录缺失拒绝（:1483：`the admission state parent directory does not exist; refusing to create any directory or file`，fix12：从不建目录）；⑤ 全祖先重解析点链拒绝（:542 起 `Assert-P133StateChainNotReparse`）；⑥ 待写字节重校验（fix12，`:1500` 前后 `ConvertFrom-P133JsonBytes` + `Assert-P133AdmissionProof`）；⑦ `Initialize-P133PathBinding`（:52；句柄绑定 C# helper）+ `[P133.PathBinding]::WriteStateAtomically(...)`（:1509，C# :388：父句柄校验 → NtCreateFile 相对句柄临时文件 → FlushFileBuffers → NtSetInformationFile FileRenameInformation ReplaceIfExists=1 原子替换）；⑧ 最终路径复核 + `Read-P133StateDocument` 回读；⑨ 输出 `{ok:true,action:'set',written:true,...}` exit 0。失败统一 `{ok:false,action:'set',error:'<串>'}` exit 1。
- **现状：全流程无任何调用方令牌校验**——没有 `Test-P116Elevated`、没有 `whoami`、没有 Credential Manager 查询（grep 实证：setter 内 0 处 elevation/admin/identity 调用；唯一的身份动作是 proof 侧 `Get-LocalUser`（:1356）与 `Get-P116OperatorSid`（:1369），都只校验 proof 内容，不校验调用方）。

### 1.2 witness 校验（:1382-1419）

- 11 字段精确闭集（:1385-1387）：`schemaVersion/kind/proofSha256/elevated/managedTokenBound/identityDomainObserved/fourSlotDomainObserved/refusalInjectionsRefused/applyIdempotent/revertZeroDifference/residueZero`；8 个布尔必须全真（:1400-1409，`the admission witness {0} must be true`）。
- **`elevated` / `managedTokenBound` 是自证布尔**：setter 只读 JSON 里写的 `true`，不核调用方事实——R-1 的根因。

### 1.3 身份/提升校验现状

- 唯一可复用的提升判定已在**共享库**：`p116-acl-lib.ps1:94` `Test-P116Elevated`（kernel32 `GetCurrentProcess` + advapi32 `OpenProcessToken`（TOKEN_QUERY=0x0008）+ `GetTokenInformation` TokenElevation（class 20）；非 Administrators SID 判定，:104-108 注释说明 UAC-filtered token 会带 deny-only Administrators SID，故必须 TokenElevation）；`p116-acl-lib.ps1:113` `Assert-P116Admin` 抛既有串：`P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session`。
- **该 lib 已由 P116 apply/revert/rehearsal 脚本在 PS 5.1 下实际使用**（契约测试 `p133RunPowerShell` 用 `powershell.exe` = 5.1，:131-141），故该 P/Invoke 路径 PS 5.1 兼容性已有实证。
- setter 顶部 dot-source 了该 lib（:25），`Test-P116Elevated` 可用而 **lib 零改动**。

### 1.4 既有拒绝串清单（-Set 面，逐字守恒对象）

参数类：`exactly one of -Set, -Clear or -Status is required`；`-ProofPath is only valid with -Set`；`-WitnessPath is only valid with -Set`；`-ProofPath is required with -Set`；`-WitnessPath is required with -Set`；`the proof file does not exist`；`the witness file does not exist`。
witness 类（:1391/1394/1397/1406/1409 + 精确字段数串）。
proof 类（:1202-1373 全族：schemaVersion/kind/takenAtUtc/runRoot/subjectSid/built-in principal/双摘要/四槽关系/tokenBinding 三字段/refusal）：`a refusal proof is refusal evidence only; it can never be installed as admission state`（:1341）；`the admission proof subjectSid is not a local account SID` 族（:1358/1361/1364/1367）；`the admission proof subjectSid names the current operator`（:1371）。
流程类：`the admission witness proofSha256 does not match the proof file digest`（:1470）；`the admission state parent directory does not exist; ...`（:1483）；`the admission state path exists but is not a regular file`（:1488）；重解析点族（:539 `the path {0} is a reparse point; refusing to touch it` 等）。
共享库既有串：`P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session`（lib :113，当前 setter **未用**）。

### 1.5 测试现状（`internal/adapters/p133_admission_proof_windows_test.go`）

- `TestP133AdmissionWitnessForDigestWindows`（:682）：纯 helper 钉，digest 直接取自参数、8 布尔真；**与本片无关，保持**。
- `TestP133AdmissionStateScriptContractWindows`（:714）**在非提升上下文跑**（`p133RunPowerShell` :131-141 无提升）；其 `-Set` 成功用例有 4 处：
  1. 首写成功（:1210 `-Set` 有效 proof+匹配 witness → exit 0、written=true、状态存在；:1298 后 `-Status` 回读 subjectAccount/Sid/kind/statePath）；
  2. 二次 `-Set` 覆盖替换（:1262-1282：不同 proof 同状态、written=true、无 `.agent-runner-admission.*.tmp` 残留、安装值 = 第二 proof）；
  3. accepted offset proofs ×2（:1357-1362：`+14:00` 非 ASCII 路径与 `-14:00`，exit 0、written=true）；
  4. 成功后的状态回读断言（:1298-1314，`p133EqualLongPath`）。
- 失败用例（全在非提升执行、断言具体错误串）：refusal-proof（:672 `p133RequireRefusalProofError` 要求 error **逐字等于**拒绝句）；lowercase-z；non-local SID（:887-899，要求拒绝串含 subject SID）；缺 witness（:906-918 要求含 `WitnessPath`）；witness 不存在（:925）；false witness flag（:947-956 要求含 `residueZero`）；重复键（:1006）；闭集边界（:1152-1174）；witness 摘要不匹配（:1383-1395 要求含 `proofSha256`）；capture-replace-witness（:1421-1433）；junction/deep-junction（:1449-1492）；顶层数组（:1662-1674）；槽关系（:1728-1737）；缺失父目录（:1229-1244，要求含 `parent directory`）。**这些失败用例都在写入门之前被既有校验拦截，与本方案互不冲突。**
- R-5 残余实证：`p133EqualLongPath`（:404-417）用 `strings.EqualFold`，调用点 :1314 与 :2397（仅测试诊断断言，不在本片范围）。
- `TestP133AdmissionProofWindows`（:1748）提升腿：SKIP 条件 = 未 opt-in（:43 `PROOFRAIL_P133_ELEVATED_ADMISSION`）或 `identityTestHasElevatedAdmin` 假（:713 定义，`agent_runner_policy_write_guard_identity_windows_test.go`；advapi32 GetTokenInformation TokenElevation class，与 PS 侧同路径）；SKIP 串 :41。

### 1.6 提升腿 Step 7 调用 setter（:2348-2397）

- 先完成全部检查与台账对账 → `p133WriteAdmissionWitnessDigest(t, proofDigest, witnessPath)`（短暂 witness，位于 outDir 外 TempDir）→ `-Set -ProofPath proofPath -WitnessPath witnessPath`（**不带 -StatePath = 写正式路径**）→ 返回后立即删 witness（成功/失败都删）→ 断言 exit 0、written=true → `-Status`（:429 helper，空 StatePath = 正式路径）断言 exists/valid、subject 字段、kind → 正式文件存在于 `os.UserCacheDir()/ProofRail/agent-runner-admission.json`（:2393-2397）。Step 7 在提升 + 凭据在场的上下文执行，**写入门对其零影响（提升 ⇒ Gate 1 过；凭据用户名 = subjectAccount ⇒ Gate 2 过）**。

### 1.7 Go 生产读取面（预判零改动）

- `agent_runner_admission_state.go`：平台中立严格校验（256 KiB+1、BOM/UTF-8/重复键/闭集/主体绑定/本地账户 proof/双摘要/四槽关系/tokenBinding source+accountMatchesSpec+elevated/refusal 显式 false）。
- `agent_runner_admission_state_windows.go`：`defaultAgentRunnerAdmissionStatePath`（:76，`os.UserCacheDir()\ProofRail\agent-runner-admission.json`）；`agentRunnerAdmissionStateAuthorizes`（:98）——仅 dedicated、无 SID 选项、账户短名（拒 `\@`）才读状态；`readAgentRunnerAdmissionStateFileBounded`（:285）——全祖先无重解析点 + 打开句柄最终路径（GetFinalPathNameByHandleW）与长路径归一（GetLongPathNameW）匹配 + 有界读；`currentOperatorUserSIDText`（:368）。
- `agent_runner_identity_selection.go`：`agentRunnerManagedProvisioningAdmissionInEffect`（:47）非 Windows 恒 false；`agentRunnerValidateIdentitySelection`（:179）/`ForRoot`（:192）——current 零读取短路、非 current 三前置全绿才放行、③ 仍结构性为假。
- **结论：读取面是「机器状态存在即信任」的消费侧，不参与写入者身份判定；R-1 是写入侧信任边界 ⇒ 读取面零改动。**

### 1.8 R-8 键名证据链

- 生产注入（真运行键）：`ai_probe_copilot.go:355-368` `copilotCLIProbeEnvironment` 注入 4 键 + 可选 1 键，模型键 = **`COPILOT_MODEL`**（:363，值 = `profile.Model` 单点同源）；子进程环境键闭集 `copilotCLIProbeBYOKEnvironmentKeys`（`ai_probe_copilot_executor.go:186-193`，含 `COPILOT_MODEL`，:189）；**父进程环境白名单** `copilotCLIEnvironmentAllowlist`（:92-96，只有 APPDATA/COMSPEC/PROXY 等，**无任何 COPILOT_* 键**）⇒ 父 env 任何 COPILOT_* 都无法流入子进程。
- 五键预检口径（诊断键）：`COPILOT_PROVIDER_MODEL` 仅出现在冻结证据预检脚本（P124 `03-byok/00-byok-credential-recheck.txt:1`、`03-precheck/precheck.ps1:68`、`compose.ps1:72`；同型 P112/P121）与冻结 P133 报告 §3.3/§7 R-8、`04-admission/README.md:12`。该预检是**父 env 隔离核查**（期望 PRESENT=False），与子进程注入是**两个不同角色**。
- 旁证：AgentProbe 工具链用 `COPILOT_MODEL`（`tools/agent-probe/Invoke-AgentProbe.ps1:118/528-529`）；准则 v1.88/OB-150 文本点名 `COPILOT_MODEL`（`docs/DELIVERY_DIRECTIVE.md:1303`，v1.100 冻结）。
- 安全影响：当前架构下**无运行时影响**——父 env `COPILOT_PROVIDER_MODEL` 会被预检标出但生产本就不消费；父 env `COPILOT_MODEL` 未被预检覆盖但被 spawn 白名单隔离，同样无法流入。差异本质 = 文档/工具口径瑕疵，非生产缺陷。

### 1.9 runRoot 现状

- `docs/validation/p135-s2-real-dispatch-pilot.md:106` R-7-4：「准入状态 `runRoot` 指向已删 P133 目录 | 维持不校验（C1 卷前提走 kernel32 探针）；并入 P133 §7 R-8 键名对齐候选」。
- Go 侧对 `runRoot` 只做**形状校验**（`agent_runner_admission_state.go` `agentRunnerAdmissionStateCheckSlots`：绝对路径/段规则/槽关系），不做存在性校验；卷前提走 `PublicationDurabilityPremiseSatisfiedForRoot`（kernel32 探针，`agent_runner_identity_selection.go:104-118` 区域引用 adapters）。**维持不校验、仅登记，不新写校验。**

---

## 2 R-1 硬化三案

### 2.0 共同机制底座：写入门（write gate）位置论证

- 写入门 = 在现有全部校验**之后**、`WriteStateAtomically` 之前（setter :1505-1509 之间）插入两道闸：**Gate 1 提升校验**、**Gate 2 受管令牌绑定校验**。
- 选此位置的核心理由：全部既有拒绝串的**触发顺序与逐字文本不变**（它们都在门之前触发）；门之前不发生任何文件创建（fix12 已保证零目录创建），故门拒绝时天然「零写入、零残留」；`-Clear`/`-Status` 路径不动（R-1 只涉「写入」）。

### 2.1 案 A（仅 PS 侧）——推荐

- **Gate 1（提升校验）**：调用 `p116-acl-lib.ps1` 既有 `Test-P116Elevated`（:94，零 lib 改动）。非提升 ⇒ 输出既有拒绝串（逐字复用 lib :113 `Assert-P116Admin` 串）：`{ok:false, action:'set', error:'P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session'}`，exit 1，状态不创建、既有状态不改写。
- **Gate 2（受管令牌绑定校验）**：setter 内新增独立 `P133.CredentialBinding` Add-Type 块（advapi32 `CredEnumerateW`，CRED_TYPE_GENERIC 过滤、targetName == `proofrail/agent-runner`（OrdinalIgnoreCase）、读取 `UserName`，**不调 CredRead、不读 secret**——仅存在性 + 用户名绑定）。要求凭据目标存在且 `UserName` 与 `$Proof.subjectAccount` 相等（OrdinalIgnoreCase）；不满足 ⇒ 拒绝（**新增 1 条拒绝串**，沿用既有格式惯例，建议：`the admission proof subjectAccount is not bound to the proofrail/agent-runner credential`；既有串全部守恒，新增串由伪造防护断言 N-2 钉死）。弃用 `cmdkey /list` 解析：输出本地化（中文系统「目标:/用户:」），脆弱不可机核。
- **witness 加固钉（语义钉，不加字段）**：`witness.elevated` / `witness.managedTokenBound` 从「自证布尔」改为「与调用方事实交叉核对」——写入门强制：witness 声称的 `elevated` 必须等于 Gate 1 实测、`managedTokenBound` 必须等于 Gate 2 实测（两者都只能在门通过后成立）。witness 11 字段闭集（:1385-1387）与 `schemas/` **零变动**（准入 schema 是 store-local，`schemas/` 38 件不含准入文件，已实测）。
- 机制闭环：非提升或非受管绑定的普通调用方即使伪造 proof + witness（`elevated:true`、`managedTokenBound:true`）也无法落盘——R-1 缺口闭合；提升 operator 本人仍可伪造（operator 为受信执行方，P133 R-1 处置口径保持，残余登记为「提升 operator 可自证自写」）。
- Go 生产读取面：**零改动**。

### 2.2 案 B（仅生产侧）

- 设想：读取侧增加「状态文件所有者 = Administrators / DACL 不可被用户写」类校验，或要求第二枚凭据绑定标记。问题：① 生产 `prfrail` 进程常以非提升 operator 运行，读侧校验不得要求提升；② 读取侧无法区分「合法写入」与「伪造写入」——伪造的 JSON 内容本身完全合法，读侧校验的是内容不是来源，案 B 对 R-1 的核心（写入侧伪造）**无效**；③ 改生产读取面 + 可能触发 CONTRACTS 消费语义变化 ⇒ 连带风险高、违反最小化。**不推荐。**

### 2.3 案 C（双侧）

- = A + B。覆盖最宽（写入门 + 读侧来源钉），但引入生产读取面改动与回归面；在 B 无法证伪「内容合法但来源伪造」的前提下，读侧增量几乎无收益，**违反最小化原则**。**不推荐。**

### 2.4 三案风险矩阵

| 案 | 安全覆盖 | 可绕过面 | 平台/测试影响 | CONTRACTS/SECURITY/INSTALLATION 连带 | 冻结件 | 迁移/兼容 | 是否改既有测试成功面 |
|---|---|---|---|---|---|---|---|
| A | 闭合 R-1 主缺口（非提升/非受管绑定不可写） | 提升 operator 自证自写（登记为残余，符合 P133 口径） | 契约测试成功子例条件化（见 2.5）；提升腿不变 | 零（SECURITY/INSTALLATION/OPERATIONS 均无 setter 文字，已 grep；CONTRACTS :237/:239 契约语义不变） | 零 | PS 5.1 兼容（复用 P116 已实证 P/Invoke + 新 CredEnumerateW 为 stdlib） | 是（4 处成功子例按新安全语义调整，详见 2.5） |
| B | 几乎不闭合 R-1 | 同现状（伪造内容照常写入、读侧照常接受） | 生产读取面改动 | 可能触发 CONTRACTS 消费语义 | 零 | 高 | 否（但收益为零） |
| C | A 的全覆盖 + 读侧微增 | 同 A | 双侧回归面 | 可能触发 CONTRACTS | 零 | 高 | 是（同 A） |

### 2.5 测试张力消解（既有断言保持/调整明细）

「提升校验如何判定」实证（要求逐条回答）：
- 本机 Medium integrity 与 CI windows 非提升条件下，`WindowsIdentity`/`WindowsPrincipal`（.NET 托管）**不可靠**——它报告的是带 deny-only Administrators SID 的 UAC 过滤令牌；`whoami /groups` 同理只反映组成员关系。**可行且已实证的路径 = kernel32+advapi32 TokenElevation**（`p116-acl-lib.ps1:94-111` 与 Go 侧 `identityTestHasElevatedAdmin`（`agent_runner_policy_write_guard_identity_windows_test.go:713-737`）同构，二者均为 TOKEN_QUERY + GetTokenInformation class 20）。PS 5.1 兼容性：Add-Type DllImport 直通、无新 .NET 依赖，且 P116 脚本已在 5.1 下实际运行 ⇒ 成立。
- 既有成功用例处置 = **条件化（非跳过、非拆分新测试函数）**：`TestP133AdmissionStateScriptContractWindows` 内以 `identityTestHasElevatedAdmin(t)` 一次判定分支：
  - **保持**：全部失败用例断言**逐字不变**（它们在门之前触发，双上下文同绿）。
  - **调整**（新安全语义，逐条声明）：
    - :1210 首写成功子例 → 提升分支保留原成功断言原文；非提升分支改为断言 exit 1 + `error` 逐字 = 提升拒绝串 + 状态不存在（= 新断言 N-1）；
    - :1262 二次 `-Set` 替换成功 → 同上条件化；替换路径成功面移入提升腿新增 N-4（temp 状态二次 -Set：written=true、零 `.agent-runner-admission.*.tmp` 残留、安装值 = 第二 proof）；
    - :1357 offset ×2 成功 → 同上条件化；
    - :1298-1314 `-Status` 回读 → 随成功分支条件化（依赖成功写入）。
  - 这样 CI windows 腿（非提升）与本机（非提升）**都有机械断言而非 SKIP**；真实成功面由提升腿承担。
- 新增伪造防护断言（N-1..N-4）：
  - **N-1（非提升，契约测试内）**：有效 proof+匹配 witness+temp StatePath ⇒ exit 1、提升拒绝串逐字、状态不存在、既有 sentinel 字节不变。
  - **N-2（提升腿，用户执行）**：proof.subjectAccount = 另一存在的本地账户（非操作员）⇒ exit 1、受管绑定拒绝串逐字（钉死新增串）、正式状态不变（用 `-StatePath` temp 覆盖，不触碰正式状态）。
  - **N-3（提升腿）**：witness 交叉核对钉——witness 全真 + 调用方提升 + 绑定成立的合法路径必须成功（即 Step 7 既有断言保持 = 交叉核对的正向钉）；负向由 N-1/N-2 覆盖。
  - **N-4（提升腿）**：temp 状态二次 -Set 替换成功 + 零临时残留（承接 :1262 子例的成功面）。

### 2.6 推荐结论

**推荐案 A**：满足最小化原则（一处资产 + 一处测试文件改动，生产 Go 零改动、共享 lib 零改动、无冻结件、无契约连带），与用户预推荐（「PS setter 侧增加提升/受管令牌绑定校验 + witness 加固钉，生产 Go 读取面零或极小改动」）逐点对应。**未发现「既有断言全绿 + 新增伪造防护断言」无法同时满足的冲突**——唯一语义变化是 4 处非提升成功子例按新安全语义转拒绝断言（已声明），其余断言逐字保持；若用户不接受该调整，备用 = 停点 1 呈列「跳过化」替代（跳过化会牺牲 CI 非提升机械覆盖，不推荐）。

---

## 3 R-8 键名对齐判定

### 3.1 证据结论

- `COPILOT_MODEL`：生产注入键（`ai_probe_copilot.go:363`）+ 子进程键闭集（executor :189）+ AgentProbe 工具链 + 准则 v1.88 文本。**影响真实运行。**
- `COPILOT_PROVIDER_MODEL`：仅冻结证据预检（P112/P121/P124 `03-precheck/precheck.ps1:68`）与冻结 P133 报告/证据包文档口径。**是父 env 隔离核查键，不进入真实运行，也永远不应存在（期望 PRESENT=False）。**
- 二者角色不同（注入 vs 隔离探针），名称不一致属**文档/工具口径瑕疵**；生产正确性无影响（父 env 两键都被 spawn 白名单隔离）。

### 3.2 两案与推荐

- **案一「对齐工具/文档侧键名」**：需改的预检脚本全部位于 P112/P121/P124 **冻结证据包**内 + P133 冻结报告；改生产侧键名则需动准则 v1.88/OB-150 文本（`DELIVERY_DIRECTIVE.md:1303`，v1.100 冻结）与生产注入/闭集/AgentProbe/测试。**两方向都触碰本片硬边界（冻结件 + 准则 + 生产），不可行 ⇒ 放弃。**
- **案二「维持并登记销项」**（推荐）：不改任何冻结件与生产代码；落点为 ① ADR-072 登记口径（两键角色分工、无运行时安全影响、既有架构下父 env 双键均被隔离）；② P146 报告 §7 销项行（引用 P133 §7 R-8 原文 + 判定结论）；③ 台账 P146 完成记录；④ **前瞻注记（不改冻结件）**：未来**新生成**的 BYOK 预检证据包应把隔离探针键名与注入键名对齐（`COPILOT_MODEL`）或双键并探——仅作为后续切片生成指引，P112/P121/P124 不追改。

### 3.3 runRoot

- 维持不校验并登记：落点 = ADR-072 + P146 报告 §7（并入 P135 §7 R-7-4 口径）+ 台账 P146 完成记录；**不新写校验**（C1 卷前提仍走 kernel32 探针）。

---

## 4 可机械核验的验收断言清单（逐条可跑）

**用户给定断言**
1. `A-1` 非提升 `-Set`（有效 proof+witness+temp StatePath）⇒ exit 1、`error` 逐字 = 提升拒绝串、状态不存在、既有 sentinel 字节不变（N-1）。
2. `A-2` 既有拒绝串逐字守恒：同一非提升调用换 refusal-proof 输入 ⇒ `error` 仍逐字 = `a refusal proof is refusal evidence only; it can never be installed as admission state`（证明门在既有校验之后，顺序未变）。
3. `A-3` 提升腿成功面守恒：Step 7 `-Set`（正式路径）exit 0、written=true、`-Status` exists/valid/subject 字段逐项相等（N-3 正向）。
4. `A-4` `go test ./internal/adapters -run 'TestP133Admission(WitnessForDigestWindows|StateScriptContractWindows)' -count=1 -v` 全绿（调整后契约测试 + 纯 helper 钉）。
5. `A-5` 提升腿 `TestP133AdmissionProofWindows`（opt-in + 提升）全绿（含 N-2/N-4）。
6. `A-6` `SELFTEST` 849/849 不变。
7. `A-7` schemas 38 / `testdata/contracts` 17 / 门表 / CONTRACTS / 准则 v1.100 **零改动**（逐路径 SHA256 恒等；门表基线 = P133 报告 §5：`0786414927...` / `6CF72DCA...`）。
8. `A-8` P133 冻结报告对 + 证据包 **SHA256 恒等**（以 HEAD `b9ad665` 为基线重算 `docs/validation/p133-s2-byok-acl-admission{,_EN}.md` 与 `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/`）。

**本方案补充断言**
9. `B-1` setter 只改一处资产：`git diff --name-only` 在 `tools/agent-probe/s2-acl/` 下只含 `Set-P133AdmissionState.ps1`；`p116-acl-lib.ps1` SHA256 恒等。
10. `B-2` witness 交叉核对钉：非提升时 witness `elevated:true` 仍被拒（N-1 即证明）；提升腿绑定不匹配被拒（N-2）。
11. `B-3` `gofmt -l .` 空；`go build ./...`、`go vet ./...`、`GOOS=linux go vet ./...`、`go test ./...` 全 exit 0。
12. `B-4` `go vet -tags c6slot ./internal/console ./internal/adapters`、`go test -tags c6slot ./internal/console ./internal/adapters` exit 0。
13. `B-5` 生产 Go 读取面零改动：`internal/console/agent_runner_admission_state*.go`、`agent_runner_identity_selection.go`、`internal/adapters/ai_probe_copilot*.go`、`managed_agent_local_account_proof_windows.go` disk == HEAD（git diff 空）。
14. `B-6` 三作用域 `TOTAL_FAIL=0`（tree/index/ci）；`tools/contracts npm test` fixtureCount=157；G4b `unknown=[]`。
15. `B-7` `tools/gates/**` 判据本体 SHA256 恒等（以步骤 0 实测基线）；`DELIVERY_DIRECTIVE{,_EN}.md` v1.100 SHA256 恒等。
16. `B-8` setter 仍 UTF-8 **BOM** + LF（首字节 `EF BB BF`）且 PS 5.1 Parser 0 错误（复跑本片步骤 0 同款命令）。
17. `B-9` 报告对双语镜像 + numstat 对称 + G3(a.1) 六形状 + G6-4/G4b 规避（新词入 `tools/gates/cjk-newwords.txt` 按需，unknown 即停报）。
18. `B-10` P125–P145 报告对与证据包、v122 及更早快照、`.github`、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT` 零改动（SHA256/porcelain 恒等）。

---

## 5 波及面与文档同步清单（§七 全清单 + ADR-072 预登记位）

- **必改**：报告对 `docs/validation/p146-s2-p133-residual-closeout{,_EN}.md`；证据包 `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/`（MANIFEST+SHA256SUMS 同轮）；台账 `docs/t027/REMAINING_SLICES{,_EN}.md`；`docs/DEV_PLAN{,_EN}.md` P1.9；`docs/ADR_REGISTER{,_EN}.md` **ADR-072**；`tools/gates/cjk-newwords.txt` 按需。
- **可能改（停点 1 裁定，预判零改动）**：`docs/CONTRACTS{,_EN}.md`（P133 已在准入叙述段 :237/:239；本片收紧「谁能写」不改变契约语义 ⇒ 零改动，**若连带 ⇒ 停报**）；`docs/INSTALLATION{,_EN}.md`（无 setter 文字，零改动）；`docs/OPERATIONS{,_EN}.md`（仅 :49 BYOK secretRef 泛述，零改动）；`docs/SECURITY{,_EN}.md`（无 setter/admission 文字；R-1 硬化不改变既有信任边界模型 ⇒ 零改动，**若连带信任边界 ⇒ 停报转治理片**）。
- **显式不动**：门表 `docs/validation/s1-exit{,_EN}.md`；准则 v1.100；`tools/gates/**` 判据本体；CONTRACTS；`schemas/`（38）；`testdata/contracts/`（17）；P133 冻结报告对与证据包；v122 及更早快照；P125–P145 报告对与证据包；README/ARCHITECTURE/BUSINESS_WORKFLOWS/DOCUMENTATION_PLAN/S1_SUPPORT_MATRIX/RELEASE_NOTES；`.github`；sessbridge；`tmp/P135-S2-REAL-DISPATCH-PILOT`（只读复用）。
- **ADR-072 预登记位**（max 71 → 72，已实测）：内容 = 本片立项 + 停点 1 裁定转录 + ⑦ 额度预设（Sol Max 1 终审 + 2 复审 + Neon Extra High 交叉 1，低于 §7.5 M 档行 1+4 字面，用户 2026-12-28 裁定，预算背景 = Copilot Max 已用 99%，按 OB-37 元规则四要素 + 「不得作先例」）+ ② 升级条款如触发（比照 ADR-061..071 先例）+ R-8 键名对齐销项 + runRoot 维持不校验登记。

---

## 6 审查链与额度确认

| 环节 | 核对 |
|---|---|
| ①⑤ | `deep-reasoner` + V4 Pro **1+1**（方案书 + 停点整改后复核；单案不双打）——确认 |
| ② | `prfrail-implementer` + Flash **必派**（安全域实现）；**升级条款**：仅当 ⑦ 复审额度用尽（2 次复审已用完）**且**残余缺陷敞口较大**且**停点裁定需派 ② 时，② 可临时升 V4 Pro——ADR-072 登记、如实标注、不得作先例（与起跑消息预授权一致）——确认 |
| ③ | `prfrail-tester` + Flash **必派 ≥1**（G7-g 派单表）——确认 |
| ⑤ | V4 Pro **1+1**——确认 |
| ⑥ | `independent-reviewer` + MAI Code 2 Flash **≤3 必做**（P96 实证口径：满额足量使用）——确认 |
| 盲审 | §7.7 判定：**命中「身份」触发词 ⇒ 必抽 1**。逐词陈述：三触发词 = 所有权/停机/身份（§7.7，`DELIVERY_DIRECTIVE.md:906`）；本片 R-1 硬化对象 = setter 的「提升令牌 + 受管令牌绑定」独立验证与主体（subjectAccount/SID）绑定语义，属**身份语义**（另可争议触「所有权」= 机器级状态文件写入权属判定，二者任一命中结论相同）⇒ 必抽 1：⑦ 前、不附清单、另计 +1、Codex 常规档、§12.4 ⑬ 为 P135 起唯一权威口径。**若认为不命中需逐词反驳「身份」二字与 R-1 主体绑定语义的关系**——本方案预判无此空间。 |
| ⑦ | `independent-reviewer` + GPT-6.2 Sol Max：额度行 = M 档 1+4（v1.100，:863），**实际预设取 1 终审 + 2 复审（第 2 次收窄输入）+ Gemini 4 Neon Extra High 交叉 1**——**低于 M 档行 1+4 字面，系用户 2026-12-28 裁定（预算背景），ADR-072 如实标注、不得作先例；用户可同轮另裁为 1+4**。触信任边界/身份语义 ⇒ 深度档，Codex/Carbon 不得单独承担——确认 |
| ⑧ | `prfrail-documenter` + Flash 实派——确认 |
| GLM | ×3（batch1 令牌绑定/拒绝串/schema 一致性、batch2 报告对双语镜像、batch3 台账/DEV_PLAN/ADR 一致性）——确认 |
| 探针 | 0——确认 |
| K3.1 | **不派**（M 中高风险非高风险；若 ① 揭示令牌伪造攻击面扩大、须升高风险档 ⇒ 停报另行裁定）——确认 |

---

## 7 停点 1 五项候选（a–e）

- **a 方案书**（推荐采行）：R-1 = 案 A（写入门 = Gate 1 提升 + Gate 2 受管绑定 + witness 交叉核对钉；契约测试 4 处成功子例条件化、其余断言逐字保持；新增 N-1..N-4）；R-8 = 维持并登记销项（ADR-072 + 报告 §7 + 台账 + 前瞻注记）；runRoot = 维持不校验并登记；⑦ 锁定复核 = 1+2+1（低于 1+4 字面，用户裁定，ADR-072，可同轮另裁）；盲审 §7.7 = 命中「身份」⇒ 必抽 1。**风险标注**：Gate 2 需新增 1 条拒绝串与 CredEnumerateW 代码（PS 5.1 兼容已论证）；条件化改动是既有测试成功面的语义调整（非跳过，已逐条声明）；若用户裁定仅 Gate 1（不做绑定校验），witness 交叉核对钉退化为单事实核对，残余敞口相应变大（呈列，不代裁）。
- **b 双语等价与守恒计划**（推荐采行）：报告对镜像 + numstat 对称 + G3(a.1) 六形状；G6-4/G4b 规避（新词入 cjk-newwords 按需）。**风险**：报告含逐字拒绝串与 SHA256 长串，镜像比对需机械化（GLM batch2），不得人工目测。
- **c 波及面与文档同步清单**（推荐采行）：§七 全清单 + ADR-072 预登记位（§5 本方案）。**风险**：ADR-072 与台账/DEV_PLAN 三处一致性由 GLM batch3 + ③ 核对。
- **d 环境确认**（推荐确认）：Windows 本机、不开 VM/代理、探针 0；提升腿与受管绑定负例由用户执行（N-2/N-4 并入 `05-elevated` 口径）。**风险**：非提升本机无法自行验证提升腿成功面，结论标注 UNCOVERED 口径同 P133。
- **e 轮次确认**（推荐确认）：② 必派 + 升级条款（§6）；GLM ×3；盲审判定（§6）；K3.1 不派确认；全档不得加轮（② 升级条款唯一例外且须 ADR-072）。

---

## 8 风险与停止条件提醒

- **停止条件（任一命中即停报终态）**：① 方案/实施出现 Medium+ 风险或触及门表/CONTRACTS/准则改动需求 ⇒ **停报转治理片**——本方案自检：不触门表/CONTRACTS/准则/SECURITY/INSTALLATION/OPERATIONS 字面；若停点 1 期间用户要求把写入门语义写入 CONTRACTS 供给纪律句或 SECURITY 信任边界模型 ⇒ 即触发停报；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽（② 升级条款为唯一预授权例外）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）；⑦ 方案被裁定为「R-1 维持 RESIDUAL、R-8 维持登记」⇒ 本片降为登记型收口并如实申报。
- **本方案已知未决点（依赖用户裁定）**：① Gate 2 是否纳入（仅 Gate 1 vs Gate 1+2）；② 新增受管绑定拒绝串的最终措辞（建议串已给出）；③ 契约测试成功子例采用「条件化」还是「跳过」；④ ⑦ 额度 1+2+1 vs 1+4（同轮可另裁）；⑤ 盲审判定确认；⑥ ② 升级条款触发条件三要件的同时满足口径。
- **本片不改**：P133 报告原文（仅引用 §7）；R-2–R-7 / R-9 / R-10（均已登记处置）；既有拒绝串逐字；P133 既定形态（状态文件严格校验 + current 短路零读 + 句柄绑定逐字节语义）。

（本方案书为 ① 只读产出；未修改任何文件；全部锚点均已实读磁盘，关键行号见上文 `file:line`。）
