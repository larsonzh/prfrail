DESIGN: DONE

（末尾另附结论行；以下为方案书正文，所有 `file:line` 仅定位提示，以磁盘原文为准。）

# P133 `S2-BYOK-ACL-ADMISSION` ① 架构方案书：ACL 实树供给 + 准入证明封存 + BYOK 五键供给 + ② 结构式转真

> 角色 = ①（只读载体）。本方案书全程只读：未写文件、未改机器状态、未执行 icacls/Set-Acl/账户/凭据操作、未 commit/push、未开 VM/代理/探针。三段式 = ① ACL 供给 → ② 准入证明 → ③ 解除 ②（必要非充分：② 真后三前置 = 真/真/假，C1 门禁仍拒非 current，不宣称解锁）。Medium+ 风险与停点 1 候选只报建议、不自行裁定。

## 1 事实基线与可行性

| # | 事实 | 锚（磁盘为准） |
|---|---|---|
| F1 | C1 门禁现状：哨兵 `ErrAgentRunnerIdentitySelectionRefused`；`agentRunnerManagedProvisioningAdmissionInEffect()` 恒 `false`（注释明写「结构式 false、fail-closed」）；三前置固定顺序拼缺失清单；拒绝先于 Step 0、零足迹、不静默降级 | `internal/console/agent_runner_identity_selection.go` |
| F2 | C1 调用点：`ExecuteAgentRunnerRun` 顶部（约 `:220` 区）`agentRunnerValidateIdentitySelection(options.AgentCLI.Identity, runtime.GOOS)`；Step 6b 冻结 `agentRunnerFreezeRunPolicy` 在租约派生之后（约 `:376` 区）；`cli.go` 生产构造零值 current | `internal/console/runtime_agent.go` |
| F3 | 四槽域 `:2` 与身份域 `:1` 常量各自独立、永不等值；`:1` 摘要体 = `kind + "\n"` 前缀 + 槽行 | `internal/adapters/agent_runner_policy_write_guard_domain.go:20/:35` |
| F4 | 观测入口：`VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（`:2`）与 `VerifyManagedIdentityWriteGuardHandles`（`:1`）同构；dedicated 绑定 = 令牌非零 + `managedPolicyRequireDedicatedSubject`（spec.Account SID == 令牌 user SID）；REFUSED 仍返回非空摘要（仅拒绝证据） | `internal/adapters/agent_runner_policy_write_guard_windows.go:111/:126` |
| F5 | 权利表：文件 7 权 / 目录 7 权（含 FILE_DELETE_CHILD）/ 卷根 5 权；deny 权利集必须逐项对应、不含 TRAVERSE/READ | `internal/adapters/ai_install_proof_windows.go` |
| F6 | P116 ACL 资产四件（唯一 ACL 写入路径）；库含 `Assert-P116Admin`、`Resolve-P116SubjectSid`（拒操作员/Everyone/SYSTEM/Administrators/非用户 SID）、`Get-P116DenyRights`、`Test-P116DenyPresent/Test-P116OnlyExpectedDeny/Test-P116DenyAbsent`、`Compare-P116Snapshot`（AI 位归一 + runRoot/SID 身份闸）、`Write-P116JsonFile`（UTF-8 无 BOM） | `tools/agent-probe/s2-acl/p116-acl-lib.ps1`、`apply-policy-acl.ps1`、`revert-policy-acl.ps1`、`Invoke-P116AclRehearsal.ps1` |
| F7 | apply 参数：`-RunRoot`（必填，拒卷根、不建树）、`-AccountName`/`-SubjectSid` 二选一、`-ArtifactPath/-AnchorPath/-ControlPath/-BaseDir`（缺省指向 `tmp\P116-...\state`，P133 必须显式传 `tmp\P133-...`） | `apply-policy-acl.ps1` |
| F8 | P118 判定口径：存在性 → DACL 存在性对等 → 显式 DACL（含 `P`/`D:`）全等；`restoral: zero-difference` + `explicitMismatches=0` + 残留 0；已知残余「同路径替换且 DACL 恰等」由守卫腿与祖先 deny 检查兜底 | `docs/validation/p117-fix-revert-restoral.md` |
| F9 | 提升排练腿形态：test-only Go 文件同包复用夹具；`p116RunScript/p116ReadJSON/p116RunAs`；非提升分类 SKIP 绝不假绿 | `internal/adapters/p116_acl_rehearsal_windows_test.go` |
| F10 | 夹具清单：`identityTestHasElevatedAdmin`、`identityTestSealDirectoryForDedicatedSubject`、`identityTestProbeRoot`、`identityTestObserveAs`、`identityTestRequireMutationRefusal`、`identityTestCleanupResetACL`、`identityTestCreateLocalAccount`（`pfrail_t_` 前缀）、`identityTestBatchLogonToken` | `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go` |
| F11 | 生产 dedicated 派生：固定目标 `proofrail/agent-runner`（CredReadW），UserName 字段 = 账户短名，BATCH logon，秘密进程内零化；spec.Account 为空时取凭据账户 | `internal/guard/process_windows.go:70`、`managedDeriveDedicatedIdentity` |
| F12 | BYOK：五键名（P124 口径）；产品实际经 profile+SecretStore 注入子进程 env；注入键名 = `COPILOT_PROVIDER_TYPE/BASE_URL/API_KEY` + **`COPILOT_MODEL`** + 可选 `COPILOT_PROVIDER_WIRE_API`——与预检键名 `COPILOT_PROVIDER_MODEL` **不一致**（事实缺口，见 §5/§12a） | `docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-byok/00-byok-credential-recheck.txt`、`internal/adapters/ai_probe_copilot.go`（`copilotCLIProbeEnvironment`）、`ai_probe_copilot_executor.go` 键闭集 |
| F13 | `prfrail secret set/status/delete`：位置参数禁止、`readSecret` 走无回显终端（`secret_input_windows.go`）；`windows-credential:` 前缀 + CredWriteW generic、UserName `ProofRail`、≤2560 字节 | `internal/console/secret.go`、`internal/adapters/ai_secret_windows.go` |
| F14 | A5/C1 契约：供给目标 SID = 受管身份 SID；同一绑定受管令牌 + 适用 mutation rights 均被拒绝才可作准入证据；REFUSED 仅拒绝证据；C1 三前置、默认 current、落地前生产构造保持 current | `docs/CONTRACTS.md:237/:239` |
| F15 | 现有测试钉住 ② 恒假与错误串（P127）；`TestAgentRunnerIdentitySelectionPrerequisiteSources`/`RefusesNonCurrentOnWindows`/`KeepsRunLevelLeaseUnreachable` 必须随 ② 转真调整 | `internal/console/agent_runner_identity_selection_test.go` |

**结论**：P133 缺的只有三样新东西——① 实树供给执行与准入证明采集的**新提升腿**（Go test-only 文件 + 证据）、② ② 的**门禁侧状态读取**（约 60 行 Go + 测试）、③ BYOK 的**用户供给与最强可执行验收**（无代码）。ACL 矩阵、成对纪律、观测入口、夹具全部现成可复用；零契约、零 schema、零生产选择面改动。可行。

## 2 文件级改动清单

| 文件 | 动作 | 职责 / 边界 |
|---|---|---|
| `internal/console/agent_runner_identity_selection.go` | 修改 | ② 转真：`agentRunnerManagedProvisioningAdmissionInEffect(platform string) bool`（非 windows 恒 false；windows 读准入状态文件并严格校验）；`agentRunnerValidateIdentitySelection` 改为 **current 先短路**（current 不读状态文件，零足迹），非 current 才评估前置 |
| `internal/console/agent_runner_admission_state.go` | 新增 | 通用半面：函数声明 + 非 windows 返回 false + 状态校验结构体/常量（schemaVersion、字段名、错误分类） |
| `internal/console/agent_runner_admission_state_windows.go` | 新增（build tag windows） | windows 半面：路径常量 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`（包级 var 测试缝）、严格 JSON 解码、SID 解析与主体校验（非操作员/Everyone）、`evidence.ValidHash` 双摘要校验、refusal 旗标拒绝 |
| `internal/console/agent_runner_identity_selection_test.go` | 修改 | 调整 ② 相关钉住测试；新增状态校验/current 短路用例（§7） |
| `internal/adapters/p133_admission_proof_windows_test.go` | 新增（build tag windows） | 提升腿：实树 apply → 生产派生令牌（真实 `proofrail/agent-runner` 凭据，进程内零秘密）→ `:1`+`:2` 观测 ACCEPT → 注入 REFUSED 两腿 → 写准入证明记录（JSON，无秘密）到 `tmp/P133-.../04-admission/`；非提升分类 SKIP |
| `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` | 新增 | 最小必要加法（**不触 icacls/ACL**）：dot-source `p116-acl-lib.ps1` 复用 `Write-P116JsonFile`/断言；`-Set -Proof <path>` 校验后原子写（临时文件+rename）准入状态文件；`-Clear` 删除（成对）；`-Status` 读回 |
| `docs/validation/p133-s2-byok-acl-admission{,_EN}.md` | 新增 | 报告对（双语六形状镜像、§12 回填槽） |
| `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/**` | 新增 | 证据包：`00-briefing.md`、`00-step0/`、`01-arch/`（本文）、`02-stop1/`、`03-verify/`、`04-admission/`（证明记录 + refusal 记录）、`05-elevated/run-elevated.ps1` + 转录、`05-gates/`、`06-dispatch-receipts/`、`MANIFEST.md` + `SHA256SUMS.txt` |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | 修改 | P133 段（全字段）+ 状态行 + 完成记录 |
| `docs/DEV_PLAN{,_EN}.md` | 修改 | P1.9 追加 P133 条目（§1.8.2） |
| `docs/ADR_REGISTER{,_EN}.md` | 按需 | 停点 1 含供给/准入决策记录则登记 ADR-059（体例 ADR-052；编号顺延） |
| `tools/gates/cjk-newwords.txt` | 按需 | G4b unknown 即停报、绝不自行扩白名单 |

**显式不动**：`docs/CONTRACTS{,_EN}.md`、`schemas/`、`testdata/contracts`（fixtures 157）、`tools/gates/**` 判据本体、`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99）、`docs/validation/s1-exit{,_EN}.md`、`docs/t027/CHECKLIST_v113{,_EN}.md` 及更早快照、P124–P132 报告/证据包、`README.md`、`SECURITY.md`、`internal/console/cli.go`、`internal/adapters/p116_acl_rehearsal_windows_test.go`（P116 资产不追改，新文件复用其同包夹具）、sessbridge 仓库。**任何一处被判定触及 CONTRACTS A5/C1 语义 ⇒ 即刻停报按协议先行另裁，不绕行。**

## 3 ACL 供给执行设计

**唯一写入路径**：四个 P116 入口脚本原样复用（不修改）；本片新增仅 `Set-P133AdmissionState.ps1`（不写 ACL）。**不新增任何 icacls 调用面**。

**四槽 deny 矩阵（P116 裁定 a1 原样，零变更）**：
- run root：目录表 7 权 deny，**本层生效、无 `(OI)(CI)`**（继承会连坐 workspace）；
- 策略目录：目录表 7 权 deny `(OI)(CI)` + **文件掩码 `(OI)(IO)`（InheritOnly）第二条互补 ACE**（保证创建态新文件出生即继承含 FILE_WRITE_EA 的文件七权）；
- 制品/锚：文件表 7 权显式 deny（继承兜底 + 显式施加）；
- workspace：显式 allow `(OI)(CI)M`（0x301BF，读回接受 +SYNCHRONIZE 拼写 0x1301BF）；
- deny 主体**仅 dedicated SID**（restricted ≡ 操作员，库在 `Resolve-P116SubjectSid` 已拒操作员 SID）；deny 权利集不含 TRAVERSE/READ。

**实树目标（明确回答）**：本片无真实候选 run（探针 0、不 dispatch），"实树" = 本片拥有的**一次性真实目录** `tmp/P133-S2-BYOK-ACL-ADMISSION/real-tree/run-root/`，布局与生产逐槽对齐：`agent-runner-policy/{t.s.1.policy.json,t.s.1.anchor.json}`、`workspace/`、`agent-runner-replay/`（对照）、`supervised/`（对照）。**禁止**指向仓库源码树、卷根（apply 已拒）、用户主目录或非本片拥有的目录；带 P116 所有权标记（`.p116-rehearsal-owner`）。覆盖口径：**创建态** = 供给后再在策略目录内新建文件，验证两条继承 deny 覆盖（`Test-P116OnlyExpectedDeny` 未保护文件必须同时看到两掩码）；**复用态** = 预置制品/锚显式施加；两种形状均须 guard 观测 0 rights。

**成对纪律**：基线快照（显式 DACL）→ apply（仅差异才写 ⇒ 幂等）→ 读回断言（精确掩码/继承位/workspace 无 deny）→ 观测（§4）→ revert（按基线显式 DACL 恢复，AI 归一比对）→ `restoral: zero-difference` → 残留零四类：① 目录（树删除后 `Test-Path` 假）；② ACE（deny 枚举 0）；③ 账户（本片**不创建任何账户**，断言 `pfrail_t_` 枚举 0、真实 dedicated 账户不被删改）；④ 临时文件（输出清单 == 声明清单）。**终态注记**：real-tree revert+删除；准入状态文件与 BYOK 凭据/配置按切片目标**保留**（属声明性持久机器状态，有 set/clear 对，非残留；⑧c 不得清理，须在报告显式列出）。

**提升腿与执行人**：`Assert-P116Admin`（TokenElevation）校验；提升会话 = **用户本人执行**（不并入 ACL 成对，P116 01-arch §3.1 / P132 停点 d 口径）；提升 runner（`05-elevated/run-elevated.ps1`，P116/P118 形态）只发一条 `go test -count=1 -run TestP133AdmissionProofWindows ./internal/adapters/`，`cmd /c` 字节级落盘转录；要求转录含 `--- PASS: TestP133AdmissionProofWindows` 且 `skipFound=false`。**无提升会话时**：非提升复跑 → 脚本抛 `P116 requires an elevated administrator token…` / 测试分类 SKIP → 转录留证、登记 R-1/未执行、② 保持 false、fail-closed 停止，绝不冒充通过。

## 4 准入证明采集与 `:1` 摘要封存

- **受管主体与令牌（同一绑定）**：真实生产 dedicated 账户；SID 经 `-AccountName <账户短名>` 由库解析（SidTypeUser 校验）；令牌 = 测试内调用 `guard.DeriveManagedIdentityToken`（生产派生路径：`proofrail/agent-runner` 凭据 CredReadW → 进程内零化秘密 → BATCH logon 主令牌），spec.Kind=dedicated、spec.Account=凭据 UserName（测试内仅读 UserName 字段的进程内小助手，不落秘密）。观测入口的 `managedPolicyRequireDedicatedSubject` 强制令牌 user SID == 账户 SID ⇒ 绑定即校验。既有 P116 临时账户夹具（`pfrail_t_`）**不用于准入证明**（其 SID 非生产受管 SID），仅可复用于脚本纪律回归。
- **观测调用**：`VerifyManagedIdentityWriteGuardHandles`（`:1` 身份域）+ `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（`:2` 四槽域），对四槽逐槽逐权探测，期望均 `nil error` + 非空摘要且 `evidence.ValidHash`。**两域摘要各自独立、永不等值**（域常量不同，P120 钉住；本片不比较相等）。
- **REFUSED**：注入单权 grant / 去 deny ⇒ `errors.Is(ErrManagedAgentPolicyWriteProof)` + 非空摘要（console 链经 `AgentRunnerIdentityRefusalError` 结构性保留）；**只作拒绝证据**，写入 `04-admission/refusal-*.json`，绝不写入准入状态。
- **证明记录字段**：`schemaVersion=1`、`takenAtUtc`、`subjectAccount`、`subjectSid`、`kind="dedicated"`、`identityDomainDigest`（`:1`）、`fourSlotDomainDigest`（`:2`）、`slotResults[]`（每槽 `{role,path,kind,rightsProbed=7,granted=0}`）、`tokenBinding{source="proofrail/agent-runner",accountMatchesSpec=true,elevated=true}`、`refusal=false`。**无秘密、无 argv、无密码**。
- **防伪造/防复用/防把拒绝当准入**：① 状态文件位于操作员 `%LOCALAPPDATA%` 作用域（dedicated 账户写不到）；② 门禁读取时严格解码 + 双摘要 `ValidHash` + SID 主体校验 + `refusal=false` 必查，任一失败 ⇒ false（fail-closed）；③ 摘要绑定对象 FileID ⇒ 跨树重放旧证明不可作新树断言（观测时点已绑定）；④ 拒绝摘要与准入状态分路径、结构字段互斥。
- **主控与③机械核验**：文件存在性、严格 JSON 解码、`ValidHash` 双通过、`:1`≠`:2`、SID 非操作员、`elevated=true`、转录 `--- PASS` + `skipFound=false`。
- **依赖与前条件**：真实 dedicated 账户 + `proofrail/agent-runner` 凭据必须已存在（P115 A1 建立，用户所有）。缺失 ⇒ `DeriveManagedIdentityToken` 失败 ⇒ 分类错误留证、**R-1 登记、准入状态不落盘、② 保持 false、fail-closed 停止**。

## 5 BYOK 五键供给

- **五键**：`COPILOT_PROVIDER_TYPE` / `COPILOT_PROVIDER_BASE_URL` / `COPILOT_PROVIDER_API_KEY` / `COPILOT_PROVIDER_MODEL` / `COPILOT_PROVIDER_WIRE_API`。
- **非秘密 profile（四键 + authMode/secretRef）**：由**用户**写入链配置 `ai.profiles[]`（providerType/baseUrl/model/wireApi/authMode=secret/secretRef）；本片与后续角色**不代写用户配置**，只在证据/报告提供掩码模板（同 `docs/OPERATIONS.md` 体例）。baseUrl 必须 HTTPS origin（`ValidateAIProviderProfile`）。
- **秘密（API_KEY）**：`prfrail secret set --ref windows-credential:ProofRail/byok/copilot-api-key`，**用户在本机无回显终端交互输入**（产品 `readTerminalSecret` 关回显；禁 argv/重定向/管道/普通 stdin；`secret set` 本身禁位置参数）。秘密值**禁止**进入证据/日志/命令转录。
- **供给时点与顺序（P114 裁定 a：secret 腿先行）**：① secret 腿 → ② profile 配置 → ③ 验证（下条）。执行人 = 用户；主控只核验结果件。
- **不违背探针 0 / 安全边界的最强可执行验收**（如实口径：产品经 profile+SecretStore 向**子进程**注入 env，父进程 env 五键 `PRESENT=True` 在无 `ai check` 前不可满足）：
  1. `prfrail secret status --ref windows-credential:ProofRail/byok/copilot-api-key --json` ⇒ `exists=true`（零秘密值）；
  2. `cmdkey /list` 计数改用 **BYOK 专属常量前缀 `ProofRail/byok/`** 匹配（`Select-String` 大小写不敏感，裸 `ProofRail` 会连 dedicated 凭据 `proofrail/agent-runner` 一起命中——P124 MATCHES=0 口径在本片不可直接沿用；`ProofRail/byok/` 为产品固定常量、不含用户标识、符合 §7.3 脱敏）⇒ `BYOK_MATCHES>0`；
  3. `prfrail validate --chain <config>` 通过（不读 SecretStore、不调模型）；
  4. 不执行 `ai check`（探针 0）。**若停点 1 裁定要求字面「父 env 五键 PRESENT=True」** ⇒ 需用户另供 env 或另行裁定（如实列入候选 a/d，不得冒充通过）。
- **两个必须如实登记的缺口**：① 注入键名实为 `COPILOT_MODEL`（非 `COPILOT_PROVIDER_MODEL`）——本片**不改生产代码**，登记为发现项（候选 a 裁定是否另立对齐片）；② 凭据缺失 ⇒ R-1/未执行，**不得伪造凭据、不得冒充通过**。

## 6 ② 转真落盘形态（关键设计题）

**推荐形态 C1-a′（准入状态文件 + 门禁读取 + current 短路，fail-closed）**：

1. **状态来源**：§4 准入证明记录经 `Set-P133AdmissionState.ps1 -Set`（原子写）落盘至 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`；`-Clear` 为其精确逆（成对）。
2. **门禁读取**：`agentRunnerManagedProvisioningAdmissionInEffect(platform string)`——非 windows 恒 false；windows 经包级路径缝读取、严格解码校验（§4 防伪造五条），任一失败 ⇒ false 且不产生任何落盘（fail-closed、零错误外泄）。
3. **current 短路**：`agentRunnerValidateIdentitySelection` 先判 current（含 R2-3 携带 options 拒绝）再评估前置——current 路径**零文件读、零足迹**（现 P127 钉住不变）；非 current 才读状态。
4. **错误串预期（转真后，windows）**：状态有效 ⇒ 缺失清单仅 `(platform x premise) publication durability not proven`（只缺前置③）；状态缺失/无效 ⇒ `managed-identity ACL provisioning admission not proven; (platform x premise) publication durability not proven`；非 windows 另含 ①。哨兵与「no run state was created」句不变。
5. **必要非充分**：② 真 ⇒ 三前置 = 真/真/假 ⇒ C1 仍拒非 current；**不宣称解锁、不改门表**。③ 由后续耐久前片转 `proven`，本片不动 `PublicationDurabilityFor`。
6. **④ 延展性防洞（显式写出）**：准入状态是**机器级「纪律已生效」证据**，**不是**对某 run 树已供给的断言——门禁**故意不接收 run root**。日后 ③ 真后「未供给树被无条件放行」的洞由**A3 职责封死**：真实 dispatch 前必须按实际 run root 重新供给 + 逐 run 重新观测（A5 判据），且生产选择面启用形态届时重裁（P132 §4 交接面）；本方案在门禁注释与测试中钉住「状态 ≠ 逐 run 树供给」语义，并规定凭据轮换/重供给时须 `-Clear` 后重采（否则旧状态与新 SID 错位——门禁 SID 校验 fail-closed 兜底）。

**候选比较**：

| 形态 | 描述 | 结论 |
|---|---|---|
| C1-a | 硬编码 true + 文档追溯 | 否：运行时不可验证，违背约束①「须能追溯到」，易被审为无依据 true |
| **C1-a′（推荐）** | 状态文件 + 门禁校验读取 + current 短路 | 采纳：可机械核验、fail-closed、生产零足迹、签名/调用点最小改动 |
| C1-a″（备选） | 状态存 Credential Manager（`ProofRail/admission-state` blob=证明 JSON），门禁 Exists+Resolve+校验；`secret set/status/delete` 天然成对 | 可行但内容非秘密、终端手工粘贴 JSON 易错、语义混用密钥库；不推荐，留停点 1 |
| C1-c | 门禁接收准入证明对象/参数（装配面新增字段） | 否：生产面扩张、路径当前不可达、与 P132「启用面届时重裁」冲突 |

**签名/调用点/测试调整**：`agentRunnerManagedProvisioningAdmissionInEffect` 增 `platform` 参数（仅内部）；`agentRunnerValidateIdentitySelection` 保持签名不变、内部重排；`ExecuteAgentRunnerRun` 调用点零改动。测试调整见 §7。

## 7 可执行测试点

| 类 | 测试（候选函数名 / 命令） | 断言 |
|---|---|---|
| 正例 | `TestAgentRunnerIdentitySelectionAdmissionStateValid`（console；路径缝注入合法记录） | ② true；windows 非 current 错误串**只含** `(platform x premise) publication durability not proven` |
| 正例 | `TestAgentRunnerIdentitySelectionPassesWhenAllPrerequisitesHold`（保留） | 全真放行（不受影响） |
| 正例 | 提升腿 `TestP133AdmissionProofWindows`（`go test -count=1 -run TestP133AdmissionProofWindows ./internal/adapters/`，用户提升执行） | apply 幂等（二施逐字节同）→ `:1`/`:2` 观测 nil + `ValidHash` 双摘要 → 证明记录落盘 → revert `restoral: zero-difference` → 残留零四类 |
| 反例 | `TestAgentRunnerIdentitySelectionRefusesNonCurrentOnWindows`（改造） | 状态缺失 ⇒ 错误串含 ②③ 两串；不篡写 spec |
| 反例 | `TestP133AdmissionProofInjectionRefusedWindows`（提升） | 单权 grant / 去 deny ⇒ `ErrManagedAgentPolicyWriteProof` + 非空摘要 + 槽位诊断；拒绝摘要绝不入准入状态 |
| 反例 | `TestAgentRunnerIdentitySelectionAdmissionStateInvalid`（篡改 JSON/坏摘要/refusal=true/空 SID/kind=restricted/操作员 SID） | 全部 false（fail-closed） |
| 边界 | `TestAgentRunnerIdentitySelectionCurrentShortCircuitsAdmissionRead`（缝内埋读探针） | current/携 options 路径**零状态读** |
| 边界 | current + 选项（R2-3）、unknown/appcontainer 闭集（保留用例） | 不变 |
| 边界 | 状态文件截断/半写（模拟原子 rename 中断） | 严格解码失败 ⇒ false |
| 并发 | 状态写-读竞争：写方 temp+rename | 读者只见旧/新完整件、永不见半件（原子性测试） |
| 并发 | apply/revert 并发：两次 apply 并行（同一 BaseDir） | 幂等/无半供给（脚本无锁 ⇒ 文档声明单写者纪律，证据 = 顺序执行转录 + 二次 apply 零动作） |
| 崩溃/中断 | apply 后进程 kill ⇒ 独立 revert 进程恢复 | 基线文件在盘 ⇒ revert 精确逆（排练 7 步天然跨进程） |
| 崩溃/中断 | `TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachable`（改造） | ② 真后仍因 ③ 假 ⇒ 租约派生仍不可达（断言 `publicationDurabilityProven==false` 拒绝先于租约） |
| 零足迹 | `TestAgentRunnerIdentitySelectionAssemblyRefusesWithZeroFootprint`（保留） | 非 current 拒绝零落盘 |

验证命令：`gofmt -l .`、`go build ./...`、`go vet ./...`、`go test ./...`、`GOOS=linux go test ./internal/console/`（交叉）、`node tools/gates/gate.js --selftest`（849 起）、npm contracts（fixtureCount=157）、三作用域 `TOTAL_FAIL=0`。

## 8 风险与缓解

| # | 风险 | 等级 | 归属 | 缓解 |
|---|---|---|---|---|
| R1 | BYOK 秘密值不可自动取得（无人值守盲区） | M | 用户 | secret 腿 = 用户本机无回显终端；验证只用 exists/计数；缺失登记 R-1，不伪造 |
| R2 | 提升腿依赖用户执行、可能迟到 | M | 用户 | 非提升转录留证 + R-1 + ② 保持 false；提升腿不并入 ACL 成对（P132 d） |
| R3 | 实树/准入状态残留与 ⑧c 误清 | M | 主控/⑧c | 状态文件与 BYOK 凭据列「声明性持久状态」清单，⑧c 仅清 `tmp/P133-*`；残留零四类只针对树/ACE/账户/临时件 |
| R4 | owner 隐式权 / icacls 合并改写内核语义 | M+ | 观测/供给 | 复用 P116 R1 定案（真实令牌逐权观测即定案本身）；本片再跑真实 dedicated 令牌 ACCEPT/REFUSED 双腿 |
| R5 | 准入证明重放/篡改/把拒绝当准入 | M | 门禁 | §4 防伪造五条 + 双摘要 `ValidHash` + refusal 旗标 + 原子写 |
| R6 | ② 静态真 ⇒ 日后 ③ 真后无条件放行未供给树 | M+ | A3 边界 | 状态语义钉死为「机器级纪律证据」；逐 run 重供给/重观测与启用面重裁归 A3（§6.6）；报告显式登记 |
| R7 | 凭据轮换后旧准入状态与新 SID 错位 | M | 用户/门禁 | SID 校验 fail-closed（错位即 ② false）；`-Clear`+重采文档化 |
| R8 | `COPILOT_MODEL` 键名与五键口径不一致被审为供给失败 | M | 报告/停点 | 如实登记 + 候选 a 裁定对齐口径（本片不改生产代码） |
| R9 | cmdkey `ProofRail` 裸匹配把 dedicated 凭据计为 BYOK | M | 验证 | `ProofRail/byok/` 专属前缀计数（§5） |
| R10 | G4b/G6-4/编码门禁、触冻结件 | M | ⑧/门禁 | BOM+LF 纪律、改写规避（unknown=[]）、「数字+行」规避、变更集白名单逐文件核 |
| R11 | 提升腿 DR-23 类时序 flake（guard 取消测试再现同断言串） | L | ③/观察 | 仅如实登记、不主动修（DR-23 口径） |

## 9 特别注意事项

- 编码/行尾：`.md`/`.ps1` UTF-8 **with BOM + LF**；全部 `.json` UTF-8 **无 BOM + LF**（`Write-P116JsonFile` 已保证）。
- PS 5.1 兼容：禁内联 `$(if…){}`、禁 `??`/三元；JSON 读 `[IO.File]::ReadAllText`；PSModulePath 修复沿用库首段。
- 注释与对外输出**全英文**（用户国际化偏好）；证据转录不含账户/目标标识以外的任何秘密。
- G4b 新字改写规避、绝不扩白名单；G6-4「数字+行」规避；探针 0；不改冻结件；临时件仅 `tmp/P133-S2-BYOK-ACL-ADMISSION/`（⑧c 前只增不删）。
- 提升 runner 输出落 `tmp/P133-*/05-elevated/`；`cmd /c` 重定向字节级落盘。

## 10 跨包共享契约（M 档必填）

| 共享项 | 权威侧 | 核验方式（机械） |
|---|---|---|
| deny 掩码（文件 7 / 目录 7 / 卷根 5） | Go `internal/adapters/ai_install_proof_windows.go` 表 ↔ PS `Get-P116DenyRights` | 数值双向 grep + 提升腿读回精确掩码断言（`Test-P116DenyPresent/OnlyExpectedDeny`） |
| workspace allow 0x301BF（+SYNCHRONIZE 等价 0x1301BF） | PS `Get-P116WorkspaceAllowMask` | 读回断言只接受两拼写 |
| 主体白名单（拒操作员/Everyone/SYSTEM/Administrators/非用户） | PS `Resolve-P116SubjectSid` ↔ Go `managedPolicyRequireDedicatedSubject` | 提升腿错误 SID 注入 exit 1 |
| 域常量 `…:2\n` / `…-identity:1\n` | Go `agent_runner_policy_write_guard_domain.go` | `:1`≠`:2` 钉住测试（既有）+ 证明记录双字段分列 |
| 基线 schemaVersion=1 / `restoral: zero-difference` / AI 归一 | PS 库 ↔ P118 判定口径 | revert-diff 首行断言 + diff 分类单一函数 |
| 五键名 + `ProofRail/byok/` 计数前缀 | 报告常量 ↔ P124 precheck 键名 | `secret status` + cmdkey 计数转录（无值） |
| 准入状态 schema（§4 字段）+ 校验顺序（schema→SID→kind→双 ValidHash→refusal=false） | Go `agent_runner_admission_state*.go` ↔ PS `Set-P133AdmissionState.ps1` | 双方用同一 JSON 样例互验；③ 严格解码复核 |
| 错误分类/判定顺序（C1 固定顺序缺一清单、REFUSED 仅拒绝证据） | Go selection 文件 ↔ CONTRACTS C1/A5（只读引用） | ③ 逐串核对 + 测试钉住 |

## 11 失败路径枚举

| 失败 | 负责 | 后果 | 证明 |
|---|---|---|---|
| apply 半供给（写失败/祖先不可读） | 脚本自检 | exit 1、不报成功；result JSON `ok=false` | 写前前置检查 + 读回断言；转录 |
| revert 失败/差异 | 用户（提升）→ 主控核验 | 保留现场树与 `first-failure-*`；停报 | `revert-result.json` + `revert-diff.txt` |
| 残留（四类任一非零） | 提升腿断言 | fail；按类定位 | 残留枚举转录 |
| 观测 REFUSED（注入/矩阵破损） | Go 测试 | 拒绝证据、准入状态不落盘 | refusal JSON + 摘要 |
| 证明缺失/篡改 | 门禁 | ② false，非 current 恒拒 | 状态校验测试 |
| 凭据缺失/轮换错位 | 用户 | R-1 / ② false | `secret status` false / SID 校验失败 |
| 提升不足 | 用户 | 全片 ACL+准入腿不可执行 ⇒ R-1、② 保持 false | 非提升转录（脚本抛错/SKIP 分类） |
| ② 证明无效（摘要坏/refusal 旗标） | 门禁 | ② false | 状态校验测试 |
| 竞争 allow（P116 ⑬ 3b 型：四槽真实 Modify allow） | Go 测试 | guard 仍 ACCEPT + 真实令牌四槽写入全拒、workspace 可写 | 提升腿专测 |
| ③ 假（正常态） | — | C1 恒拒非 current（预期） | 错误串只含 ③ |

## 12 停点 1 五项候选（a–e；只建议、不裁定）

- **a 实现方案**：四槽 deny 施加顺序 = run root deny（本层）→ 策略目录双 deny（`(OI)(CI)` + `(OI)(IO)`）→ 制品/锚显式 deny → workspace `(OI)(CI)M`；成对纪律与残留零四类按 §3；准入证明采集与 `:1` 摘要封存按 §4（真实 dedicated 凭据生产派生令牌，双域观测，REFUSED 仅拒绝证据）；BYOK 供给按 §5（secret 腿先行、`ProofRail/byok/` 计数、父 env PRESENT 口径如实登记、`COPILOT_MODEL` 键名缺口登记）；② 转真按 §6 C1-a′ + 「必要非充分」表述（② 真后三前置 真/真/假、不宣称解锁）。**⑦ 已锁定复核确认**：Sol Max 深度档 M 档 1+2（第 2 次复审收窄输入）+ Neon Extra High 交叉 1 同环（起跑消息已授权，不重开除非用户另裁）。**推荐：整包采纳**；风险标注：R6（A3 边界）与 R8（键名）须在报告中显式登记。
- **b 双语等价与守恒**：报告对逐句镜像六形状全等 + numstat 对称 + G4b 改写规避（unknown=[]）+ G6-4「数字+行」规避 + 每处 hunk 改前/改后 SHA256。推荐：照 P132 口径采纳。
- **c 波及面与文档同步**：`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P133 条目（§1.8.2）；门表 `s1-exit{,_EN}.md` **零改动声明**（五件机械证据：artifacts 不含、diff 空、numstat 不含、SHA256/字节/LF 恒等、边界零触清单）；ADR 按需 ADR-059（体例 ADR-052）；cjk-newwords 按需（unknown 即停报）。推荐：采纳。
- **d 环境确认**：Windows 本机、不开 VM/代理、探针 0；A1 提升腿执行人 = 用户本人、不并入 ACL 成对；BYOK secret 腿执行人 = 用户（无回显终端），时点 = 停点 1 后、② 实现前（P114 裁定 a 先行）。推荐：确认采纳；并裁定「父 env 五键 PRESENT=True」是否作硬验收（默认不）。
- **e 试点与轮次**：推荐**不挂 `[PILOT]`**（试点单轨候选按 P132 停点裁定推迟 A3）；本片默认非试点、无顺延（登记位 33 不变）；含 ⑦ 锁定确认（Sol Max 1+2 + Neon 交叉 1 同环；M 档额度行）。推荐：确认采纳。

## 13 结论

- 事实基线完备、无需新增澄清缺口；停点 1 五项为正常裁定项（非澄清项）。本方案书未写任何文件、未改任何机器状态。

DESIGN: DONE
