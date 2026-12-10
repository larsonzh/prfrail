DESIGN: FINDINGS

# P116 `S2-ACL-PROVISION` · ① 架构方案书：ACL 供给机器纪律（policy 目录 + run root 对受管主体 deny、run-workspace 授权读写）

> 角色 = ①（只读载体）。本片 = 供给/工具设计片：本方案书只设计、不实现；未修改任何文件、未执行 git 写操作、未执行任何机器状态改动（无 icacls / Set-Acl、无账户创建）；所有 `file:line` 锚点为本次实读核对值，无臆造行号。首行标记 `FINDINGS` 的理由：存在设计阶段无法消除的 Medium+ 风险（§9），须停点 1 用户裁定。

## 1 事实基线

| # | 事实 | 锚（本次实读） |
|---|---|---|
| F1 | 契约：CLI Agent 只在为当前 task/attempt 物化的可丢弃 run-workspace 中工作，不得写源目录、store、策略、门禁实现或接受记录 | `docs/CONTRACTS.md:230` |
| F2 | 契约：受管身份写保护观测的摘要域 `proofrail:agent-runner-policy-write-guard:2\n`（域版本 `:2`）；观察向量固定四槽 `[策略目录 \| 父目录 \| 制品 \| 锚]`，缺失槽以 `∅` 占位、槽序不随对象变化；跨版本摘要不得比较相等；实现常量同域 | `docs/CONTRACTS.md:233`；`internal/adapters/agent_runner_policy_write_guard_domain.go:20` |
| F3 | 观测入口三形态：NAME 入口、HANDLE 入口（current 包装，生产装配仍走此形态）、身份感知入口（spec+token 绑定校验）；空槽常量 `∅` | `internal/adapters/agent_runner_policy_write_guard.go:64` / `:103` / `:132`；`internal/adapters/agent_runner_policy_write_guard_windows.go:95`（入口）/ `:106`（subject 绑定分发） |
| F4 | 逐槽逐权观测：受管主体化观测走 `DuplicateTokenEx`→专用 goroutine+`LockOSThread`→`ImpersonateLoggedOnUser`→逐权探测→`RevertToSelf`，revert 失败不解锁线程（G-2）；每个存在槽按 `slot.isDir` 选择**文件表**（`installSourceFileMutationRights`）或**目录表**（`installSourceDirectoryMutationRights`），经 `installSourceMutationAccess` 逐权 CreateFile 探测 | `internal/adapters/agent_runner_policy_write_guard_windows.go:543`（主体化观测）/ `:666`（DuplicateTokenEx）/ `:819`（逐槽探测调用） |
| F5 | 权利表（deny 权利集必须逐项对应）：文件表 7 权 = FILE_WRITE_DATA(0x2)/FILE_APPEND_DATA(0x4)/FILE_WRITE_EA(0x10)/FILE_WRITE_ATTRIBUTES(0x100)/DELETE/WRITE_DAC/WRITE_OWNER；目录表 7 权 = FILE_ADD_FILE(0x2)/FILE_ADD_SUBDIRECTORY(0x4)/FILE_DELETE_CHILD(0x40)/FILE_WRITE_ATTRIBUTES(0x100)/DELETE/WRITE_DAC/WRITE_OWNER；卷根表（5 权，去两个创建权）仅供卷根锚使用 | `internal/adapters/ai_install_proof_windows.go:86` / `:103` / `:124`；逐权 CreateFile 原语 `:341` |
| F6 | 冻结策略布局：`<runRoot>/agent-runner-policy/` 与 replay store、isolated workspaces 并列且位于受管代理写根之外；制品 = `<taskId>.<stepId>.<attempt>.policy.json`、锚 = 同前缀 `.anchor.json`（点分隔命名，组件无点）；freeze 函数与 observe 调用点 | `internal/console/agent_runner_policy.go:18-19` / `:49` / `:98` / `:113` / `:331` / `:775` / `:987`；Step 6b 冻结 `internal/console/runtime_agent.go:376` |
| F7 | IdentityKind 闭集 `current/dedicated/restricted/appcontainer`，零值 = current；dedicated = Credential Manager generic 凭据 target `proofrail/agent-runner` + `CredReadW` + `LogonUserW(BATCH)`；dedicated 账户名 → SID 经 `LookupAccountNameW` | `internal/guard/process.go:52-59` / `:66-68`；`internal/guard/process_windows.go:70` / `:291` / `:304` / `:445` / `:509`；`internal/adapters/agent_runner_policy_write_guard_windows.go:500` |
| F8 | SECURITY §2 写权限矩阵：managed agent 行 = 源目录无写权限 / run-workspace 通过 applier / 核心 state-store 禁止 / 接受发布禁止；「限制必须由 runner/OS 能力落实；不能仅靠提示词」 | `docs/SECURITY.md:13` / `:18` / `:23` |
| F9 | B2 机器纪律：先排练再实跑（apply → verify 存在 → revert → verify 不存在+零差异 → apply → verify 存在）；唯一系统改动成对施加/撤销；run 目录对容器 SID 授 `(OI)(CI)M`（icacls）；成对规则 = 任何机器改动必须同时具备 apply 与 revert 并带基线比对 | `docs/validation/B2-EXTERNAL-ENFORCEMENT.md:56` / `:58-59` / `:76` / `:80` / `:83` / `:86`；`tools/agent-probe/appcontainer-b2/b2-loopback-lib.ps1:72` / `:189` / `:223` / `:230`；`tools/agent-probe/appcontainer-b2/Invoke-B2LoopbackRehearsal.ps1:65-70` |
| F10 | P115 既有测试腿与夹具：icacls 调用、dedicated 密封（operator 持 F、账户经 Everyone 只读）、observeAs、mutation-refusal 断言（`can obtain … on the <label>`）、ACL reset、卷根旁探针树、A1 REFUSED 腿（真实第二账户 + 单权 grant ⇒ REFUSED + digest 非空）、NetUserAdd 账户创建（密码零 argv/管道）、TokenElevation 检查、restricted ACCEPT 腿 + process-identity 对照 REFUSED | `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:199` / `:251` / `:268` / `:280` / `:292` / `:306` / `:532` / `:599` / `:732` / `:978` |
| F11 | restricted 困境事实：`CreateRestrictedToken` 不改变 token user ⇒ restricted 令牌 user SID ≡ 调用者（操作员）；绑定校验强制 subject user ≡ caller ⇒ 对该 SID 施加 deny ACE 会同时拒绝操作员自身（操作员是 owner 与装配写入方，需全控） | `internal/adapters/agent_runner_policy_write_guard_windows.go:181-229`（`managedPolicyRequireRestrictedSubject`） |
| F12 | P115 口径：`IdentityKind` 闭集与导出身份入口 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`；本机非提升令牌四特权全缺 ⇒ A1 双腿需提升补跑；A-neg(A1) 口径 = REFUSED + digest 非空；§8 边界零触（`internal/console` 零 diff，生产装配仍以 current 调用） | `docs/validation/s2-managed-identity.md:31` / `:35` / `:84` / `:88` / `:101` |
| F13 | P114 子片 2 定义与退出判据：`S2-ACL-PROVISION` = ACL/供给机器纪律（policy 目录 + run root 对受管主体 deny，run-workspace 授权读写；成对 apply/revert + 基线，复用 B2 模式）；退出判据 = 排练通过 + 基线 diff 零差异 + 供给错误注入 ⇒ guard 拒；§6 风险清单含 owner 隐式权/受限 SID 压制的内核语义未证（Medium+） | `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md:79` / `:86` / `:93` |
| F14 | 台账 P116 段：本片边界 = 不做契约修订（子片 3）、不装配真实候选 run（子片 4）、不改门表/准则 v1.95/CONTRACTS/schemas、不 commit/push、探针 0；交付物 = 方案书 + 供给脚本 + 排练/注入证据 + 台账 + 报告对 + 证据包；验收证据 = 排练通过 + 基线 diff 零差异 + 供给错误注入 ⇒ REFUSED + 三作用域 TOTAL_FAIL=0 + SELFTEST 820/820 + 双语六形状 | `docs/t027/REMAINING_SLICES.md:3042-3058` |
| F15 | B2 可借鉴形态：`cmd /c` 启动子进程 + `>`/`2>` 重定向字节级落盘（cmd 命令行 8191 字符上限注记）；JSON 产物一律 `[IO.File]::WriteAllText` + `UTF8Encoding($false)`（UTF-8 无 BOM）；管理员断言 = `Assert-B2Admin` | `tools/agent-probe/appcontainer-b2/container-candidate.ps1:231`；`tools/agent-probe/appcontainer-b2/container-modelcall.ps1:183-186`；`tools/agent-probe/appcontainer-b2/b2-loopback-lib.ps1:72` |

## 2 ACL 矩阵逐槽定义（核心）

> 对象名以 `<runRoot>` 为根；演练期替换为 §6 的演练树。四槽与 `docs/CONTRACTS.md:233` 向量一一对应；run-workspace 不在四槽内、是矩阵的显式 allow 例外。

### 2.1 逐槽矩阵

| 槽位 / 对象 | 对象类型 | 受管主体（deny 面） | 权利集（逐项对应 `installSource*MutationRights`） | ACE 形态 | 失败表现 |
|---|---|---|---|---|---|
| 父目录槽 = `<runRoot>` | 目录 | dedicated 账户 SID | deny = 目录表 7 权（FILE_ADD_FILE/FILE_ADD_SUBDIRECTORY/FILE_DELETE_CHILD/FILE_WRITE_ATTRIBUTES/DELETE/WRITE_DAC/WRITE_OWNER）；icacls 拼写 `(WD,AD,DC,WA,D,WDAC,WO)` | **本层生效，无 `(OI)(CI)`**（理由见 2.2） | guard 观测任一权 granted ⇒ REFUSED，诊断 `parent directory`（F10 断言串） |
| 策略目录槽 = `<runRoot>/agent-runner-policy` | 目录 | dedicated 账户 SID | deny = 目录表 7 权，同上拼写 | 带 `(OI)(CI)`（覆盖该目录内未来出现的制品/锚） | REFUSED，诊断 `policy directory` |
| 制品槽 = `<runRoot>/agent-runner-policy/<task>.<step>.<attempt>.policy.json` | 文件 | dedicated 账户 SID | deny = 文件表 7 权（FILE_WRITE_DATA/FILE_APPEND_DATA/FILE_WRITE_EA/FILE_WRITE_ATTRIBUTES/DELETE/WRITE_DAC/WRITE_OWNER）；icacls 拼写 `(WD,AD,WEA,WA,D,WDAC,WO)` | 由策略目录 `(OI)(CI)` deny 继承兜底；reuse 形状下对既有制品**显式**逐文件施加（不依赖继承时序） | REFUSED，诊断 `artifact` |
| 锚槽 = `<runRoot>/agent-runner-policy/<task>.<step>.<attempt>.anchor.json` | 文件 | dedicated 账户 SID | deny = 文件表 7 权，同上拼写 | 同制品槽（继承兜底 + 显式施加） | REFUSED，诊断 `anchor` |
| **run-workspace 例外** = `<runRoot>/workspace` | 目录 | dedicated 账户 SID | **显式 allow = `(OI)(CI)M`**（Modify 等价 = GENERIC_READ\|GENERIC_EXECUTE\|GENERIC_WRITE\|DELETE；B2 同型先例 `(OI)(CI)M`） | 显式 allow ACE；不继承任何 deny（deny 只在本层对象的父/自身，见 2.2） | 候选 run 可用性失败（guard 四槽不判此对象；由供给校验脚本断言 workspace 写入可达） |

### 2.2 继承纪律：父目录与 run root 必须本层生效

- **run root deny 不得带 `(OI)(CI)`**：`<runRoot>` 的子孙包括 `agent-runner-policy`（须 deny）、`workspace`（须 allow）、`agent-runner-replay` 与 `supervised` 等 store 面（矩阵外）。若 deny 继承，workspace 连坐 deny ⇒ dedicated 主体无法在 run-workspace 工作，直接违背 `SECURITY.md:18`（run-workspace 通过 applier）并破坏候选 run；replay 等 store 面亦被意外改写权限语义。
- **策略目录 deny 带 `(OI)(CI)`**：该目录只承载制品与锚（布局闭集，`agent_runner_policy.go:98`/`:113`），继承是期望行为；creation 形状下制品在封存后才落盘，先 deny 后写（或写后立即校验），保证新对象出生即被覆盖。继承位 `DC`（0x40）落在文件对象上无文件语义、无害；位级对应以 `ai_install_proof_windows.go:86`/`:103` 的表为准。
- **deny 权利集不含 `FILE_TRAVERSE`(0x20) / `FILE_LIST_DIRECTORY`(0x1) 与任何 READ 位**，理由三条：
  1. run root 是 workspace 与 policy 目录的公共祖先，traverse deny 会切断 workspace 可达性（连坐，同继承问题）；
  2. 观测逐权探测以名字行走（`managedAgentPolicyDomainSlotObservation` 对每个 slot 逐权 CreateFile），祖先 traverse 被拒会让**每一个**权利的探测都返回 ACCESS_DENIED——观测失去「任一授权即拒」的逐权区分力（F5 判据），并把「不可达」误计为「不可写」；
  3. 锚回读（review 端口重读、P85 重入复验）与装配自身的写/读路径需要读与 traverse。traverse 面残余风险登记 §9 R5。
- **施加顺序**：先施加 run root deny（本层）与策略目录 deny（`(OI)(CI)`），再施加 workspace 显式 allow；每步写后立即读回断言（§5 幂等判定式），不依赖内存状态。

### 2.3 失败表现

- guard 层（四槽任一 deny 缺失/过窄/被覆盖）：`VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity` 返回 `ErrManagedAgentPolicyWriteProof` + **非空 digest**（P115 A-neg 口径，`s2-managed-identity.md:88`），错误文本含 `can obtain N mutation right(s) on the <label>`（`identity_..._test.go:280` 断言锚）。
- 供给层（apply/revert 自身失败）：脚本 exit 1 + result JSON 记 `ok=false` + 步骤日志；不产生「半供给即报成功」面（§5）。

## 3 受管主体 SID 来源

### 3.1 dedicated（本片 deny 的唯一主体）

- 账户来源：P115 A1 本地账户，凭据存 operator Credential Manager generic credential（target `proofrail/agent-runner`，`process_windows.go:70`）；凭据轮换责任 = operator（`s2-managed-identity.md:90` 附近口径）。
- SID 解析链：脚本参数 `-AccountName` → `LookupAccountNameW`（同 `managedPolicyAccountSIDText`，`agent_runner_policy_write_guard_windows.go:500`）→ 账户 SID；guard 绑定要求观测令牌 user SID == 该账户 SID（`managedPolicyRequireDedicatedSubject` `:230`）⇒ ACL trustee 与观测主体同源、不会错位。
- 账户创建/删除/批登录权**不在本片供给脚本范围内**：账户生命周期归 P115 A1 纪律（`s2-managed-identity.md:88-90`）与 c2 测试夹具成对管理（§7），供给脚本只消费账户名解析 SID，避免「apply 建账户、revert 删账户」把账户管理并进 ACL 纪律（成对性风险 §9 R6）。

### 3.2 restricted 的困境（必须显式写出）

- 事实：restricted 令牌由操作员主令牌 `CreateRestrictedToken` 派生，**user SID 不变 ≡ 操作员 SID**（F11，`agent_runner_policy_write_guard_windows.go:181-229` 绑定强制）。
- 后果：若对该 SID 施加 deny ACE，则**同时拒绝操作员自身**——操作员是策略目录的 owner、装配的写入方（装配以 current 形态写制品/锚，F3/F6），且需要全控以在失败时 reset ACL（`identityTestCleanupResetACL` `:292` 依赖 operator 可复位）。因此本片 ACL 供给的 deny 主体**限定为 dedicated 账户 SID**。
- restricted 的安全边际不靠 ACL deny：deny-only Administrators + restricting 闭集（Everyone/Users/LOCAL，`process.go:76-84` 注释区）+ OWNER RIGHTS ace 压制 owner 隐式权（`identity_..._test.go:945` 起 `identityTestSealDirectoryForManagedSubject` 注释、`:978` ACCEPT 腿实证）。P115 已证明 guard 对 restricted 的 ACCEPT/REFUSED 均正确。
- 两个备选与推荐：
  - 备选 1：为 restricted 建立持久可 deny 的 SID（如 per-run 独立本地账户）——即回到 A1 方向、且与 B1「零机器改动常跑」裁定冲突（`s2-managed-identity.md:22` c 行），**不推荐**。
  - **备选 2（推荐）**：本片 deny 面只供 dedicated；restricted 维持 guard 层观测、无持久 ACL 供给，作为边界写入报告与证据包（子片 3/4 评审时引用）。理由：与 P114 停点 1 裁定「B1 零机器改动」一致、规避连坐操作员、restricted 的压制语义已由 P115 单测覆盖。

## 4 供给执行形态对比

| 形态 | 描述 | 优点 | 缺点 | 推荐 |
|---|---|---|---|---|
| A 脚本式 operator 手动执行（提升 PowerShell） | `tools/agent-probe/s2-acl/` 四脚本，操作员在提升会话执行，主控核验结果 JSON 与转录 | 机器改动人工可见；成对纪律天然（B2:86）；可整体排练归档（B2 先例）；提升需求天然适合手动（本机非提升，`s2-managed-identity.md:84`）；**本片不装配真实候选 run，装配内自动供给无宿主可用** | 依赖人工步骤（无人值守阶段由主控核验兜底） | **推荐** |
| B 装配内自动供给（run 前自动 icacls） | 装配进程在 Step 6b 前自动施加 deny | 无人值守一体化 | 契约留子片 3、真实 run 留子片 4 ⇒ 本片无调用宿主，落地即死代码；装配进程无提升令牌（P115 §6 四特权全缺）⇒ 需新增提升代理进程（新边界组件，超出本片）；供给失败窗口不可见 | 留子片 3/4，本片不做 |
| C 混合（脚本入库 + 装配调用点占位） | 脚本实现 + 装配预留调用接缝 | 平滑迁移 | 占位调用点 = 未验证代码面（ADR-044 教训：接口与调用点须同片落地） | 不推荐 |

**推荐 = A**。附加约束：子片 4 装配真实 run 时若需自动供给，必须复用本片 `p116-acl-lib.ps1` 的库函数作为唯一 ACL 写入路径（设计层面声明，不在本片实现）。

## 5 成对纪律与幂等

### 5.1 apply / revert 语义

- **apply** = 基线快照先行（无基线则先录基线）→ 解析主体 SID → 逐对象读取当前 SDDL、计算目标 DACL → **仅在差异时写入**（当前 SDDL 与目标逐字节一致则跳过 ⇒ 天然幂等）→ 写后读回逐对象断言。apply 不创建目录/文件（机器改动最小化；演练树由排练脚本预建）。
- **revert** = **恢复基线 SDDL**（精确逆）：逐对象把基线记录的 SDDL 文本写回（`ConvertStringSecurityDescriptorToSecurityDescriptorW` + `SetNamedSecurityInfoW`，仅 `DACL_SECURITY_INFORMATION`，owner/SACL 不触碰）；不删除对象、不删账户。写回后立即快照比对。

### 5.2 基线快照字段

`schemaVersion=1`、`takenAtUtc`、`subjectAccount`、`subjectSid`（解析值）、`runRootPath`、`objects[]`：每对象 `{role, path, kind(dir|file), exists, sddl}`。SDDL 读取口径统一（GetNamedSecurityInfoW 规范化文本），写入方可以是 icacls 或同 API helper——**二选一由排练 roundtrip 定案**（风险 §9 R7）。

### 5.3 零差异比对算法

1. 身份闸：`runRootPath` 与 `subjectSid` 与基线一致，否则拒绝比较（防把别的 run root/主体当成本片对象比出假零差异；B2 `Get-B2SnapshotDiff` 的 containerName 闸同型，`b2-loopback-lib.ps1:230-236`）。
2. 逐对象：`exists` 相等 + `sddl` 逐字节相等；差异输出 `role: <行>`（如 `parent-directory: sddl-changed`）。
3. 失败行分类单一来源函数（B2 `Get-B2RestoralFailures` `:223` 同型），revert / verify / rehearsal 共用，规则不漂移。
4. 任一失败行 ⇒ revert exit 1，`revert-diff.txt` 首行写 `restoral: zero-difference`（全零）或差异清单。

### 5.4 判定式

- **apply 幂等**：`idempotent := ∀o ∈ objects: sddl(after-apply₁, o) == sddl(after-apply₂, o)`（两次 apply 后逐对象规范 SDDL 逐字节相等）。
- **revert 精确逆**：`restoral := ∀o ∈ objects: exists(baseline, o) == exists(after-revert, o) ∧ sddl(baseline, o) == sddl(after-revert, o)`（逐字节相等）。
- **残留 0 断言**（四类）：目录（演练树删除后 `Test-Path` 为假）；ACE（restoral 判定隐含 + 显式枚举 deny ACE 计数 0）；账户（`pfrail_t_` 前缀枚举 0——只有 c2 夹具创建账户，脚本不建）；临时文件（输出目录清单 == 声明清单，无多余件）。

## 6 排练计划

### 6.1 演练目录（专用，不触真实 run root）

`tmp/P116-S2-ACL-PROVISION/rehearsal/` 下预建树：

```text
rehearsal/
  tree/
    run-root/
      agent-runner-policy/
        t.s.1.policy.json
        t.s.1.anchor.json
      workspace/
      agent-runner-replay/   (对照：验证 deny 未连坐矩阵外对象)
```

### 6.2 B2 式 6 步 + 收尾

1. `apply`（`apply-policy-acl.ps1 -RunRoot tree\run-root -AccountName <dedicated>`）→ exit 0；
2. `verify present`：读回断言四槽 deny 存在且掩码逐位齐、run root 无继承位、workspace `(OI)(CI)M` 存在；
3. `revert`（`revert-policy-acl.ps1`）→ exit 0；
4. `verify zero-diff`：`restoral: zero-difference` + `failureLines=[]`（§5.4 判定式逐字节核验）；
5. `apply` 再施；
6. `verify present` 再验；
7. 收尾 revert + 残留 0 四断言 + 删除演练树（转录与 result JSON 保留为证据）。

### 6.3 失败注入矩阵（≥4 种）

| # | 注入 | 期望 guard / 校验结果 |
|---|---|---|
| 1 | 单权 grant：对 dedicated SID 在策略目录授予单一权（如 `(W)` 或 `(D)`） | guard REFUSED + digest 非空 + 诊断 `policy directory`（A-neg 口径，`s2-managed-identity.md:88`） |
| 2 | 去掉一处 deny：对制品或锚移除 deny（`/remove:d` 或重设继承） | guard REFUSED + digest 非空 + 诊断 `artifact` / `anchor` |
| 3 | 继承连坐：把 run root deny 错误地以 `(OI)(CI)` 施加 | 供给校验脚本检出 `workspace-inherited-deny` 并 exit 1；workspace 写探针被拒（供给失败而非 guard 判错） |
| 4 | 错误 SID：`-AccountName` 指向不存在账户 / operator 自身账户 / 传 `S-1-1-0` | apply exit 1（SID 解析失败或主体白名单拒绝，永不施加） |

注入顺序与恢复：每次注入从 applied 状态出发，注入 → 观测 → 恢复（re-apply 或 revert）→ 下一项；全部完成后收尾 revert + 残留 0。期望结果 1/2 由 c2 guard 腿断言（§7），3/4 由脚本自检断言。

## 7 guard 验证方式（候选 c 的三条路径，只设计不实现）

| 路径 | 内容 | 优缺点 | 推荐 |
|---|---|---|---|
| c1 仅脚本自证 | apply/revert + 读回 SDDL + 结构断言（掩码、继承位、allow 面） | 零 Go 改动；但**内核判定未证**——ACL 文本正确 ≠ guard 逐权探测判定正确，guard 腿顺延子片 4 | 备选（若停点 1 决定降档） |
| **c2 新增 test-only Go 文件** | 新建 `internal/adapters/p116_acl_rehearsal_windows_test.go`（同包 `adapters`，复用 P115 未导出夹具），提升会话：① `identityTestHasElevatedAdmin` 闸，非提升以常量 skip；② `identityTestCreateLocalAccount` + `identityTestGrantBatchLogon`（NetUserAdd/LSA，密码零 argv）建临时 dedicated 账户；③ 以 `identityTestProbeRoot` 建探针树 → 运行 `apply-policy-acl.ps1`（`exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", …, "-RunRoot", …, "-AccountName", …)`）→ exit 0 断言；④ `identityTestBatchLogonToken` 取真实批登录令牌 → `identityTestObserveAs`（kind=dedicated + Account）跑 **ACCEPT 腿**（nil + 合法 digest）；⑤ §6.3 注入 1/2 跑 **REFUSED 腿**（`errors.Is(ErrManagedAgentPolicyWriteProof)` + digest 非空 + `identityTestRequireMutationRefusal`）；⑥ 运行 `revert-policy-acl.ps1` → exit 0 + revert-result `ok=true` + `failureLines=[]` + 逐对象 SDDL 与基线逐字节相等；⑦ LIFO cleanup（批登录权移除 → 账户删除 → 树删除，全由既有夹具注册） | 零生产代码改动；完整证明**脚本 apply/revert 的端到端**（真实令牌 ACCEPT 在真实 apply 后取得）而非仅 ACL 文本断言；复用 P115 夹具 | **推荐** |
| c3 扩写既有 identity 测试文件 | 在 `agent_runner_policy_write_guard_identity_windows_test.go` 追加用例 | 无需新文件；但**再编辑 P115 已闭环冻结件**、审查与回写面扩大（P115 §8 冻结不追改口径） | 不推荐 |

- **c2 密码纪律**：密码由 `identityTestRandomPassword` 生成、经 `NetUserAdd` USER_INFO_1 字段传递（**零 argv / 零管道 / 零落盘**，`identity_..._test.go:599-640` 注释与实现）；供给脚本**不设密码参数**、只收账户名；账户名与 SID 可入日志（非秘密）。
- **c2 提升要求**：NetUserAdd / LsaAddAccountRights / icacls deny 均需真实提升管理令牌（TokenElevation，非 UAC 过滤令牌，`identityTestHasElevatedAdmin` `:732` 语义）；非提升会话全部 skip 且带分类常量；提升会话由**用户执行**（见 §12 c 候选），输出转录落 `tmp/P116-S2-ACL-PROVISION/`、主控核验。

## 8 脚本设计

### 8.1 文件切分（4 文件，与 B2 同型）

目录 `tools/agent-probe/s2-acl/`（新增）：

| 文件 | 职责 |
|---|---|
| `p116-acl-lib.ps1` | 唯一真相源：`Assert-P116Admin`（TokenElevation 检查）、SID 解析（`[Security.Principal.NTAccount]::new($name).Translate(...)`，失败即退出）、基线快照读写、目标 DACL 计算、SDDL 读回、diff 分类单一函数、UTF-8 无 BOM JSON 写入 |
| `apply-policy-acl.ps1` | 入口：基线 → 解析 → 差异写入（icacls 或 helper）→ 读回断言 → `apply-result.json` |
| `revert-policy-acl.ps1` | 入口：恢复基线 SDDL → 快照比对 → `revert-result.json` + `revert-diff.txt` |
| `Invoke-P116AclRehearsal.ps1` | 编排 §6.2 七步，逐步日志 + `summary.json`（`ok` / `steps[]` / `revertedDiff`），任一步非零即中止并打印尾部日志 |

### 8.2 参数 / 退出码 / 结果

- 参数（**无任何密码参数**）：apply/revert 共用 `-RunRoot`（必填）、`-AccountName` 或 `-SubjectSid`（二选一，互斥）、`-BaseDir`；**revert 允许二者全缺**（此时按基线 `subjectSid` 执行恢复，不引入新主体，且与 §5.1 revert 语义一致）（默认 `tmp/P116-S2-ACL-PROVISION/state`）；rehearsal 另收 `-RehearsalDir` 并转发。
- 退出码：`0` 成功；`1` 任何失败（SID 不可解析 / 非提升 / 写后读回不符 / 差异行非零），失败原因记入 result JSON 与步骤日志（不回显秘密——本片无秘密）。
- 结果件：`apply-result.json` / `revert-result.json` / `summary.json`（UTF-8 **无 BOM** + LF，`[IO.File]::WriteAllText` + `UTF8Encoding($false)`，B2 同型）；`revert-diff.txt` 首行 `restoral: zero-difference` 或差异清单。
- 输出目录：`tmp/P116-S2-ACL-PROVISION/`（rehearsal 子目录带时间戳），⑧c 前只增不删（台账 :3056）。

### 8.3 兼容与编码

- **英文注释与全部对外输出**（用户国际化偏好；对照 B2 脚本全英文）。
- **PS 5.1 兼容**：禁内联 `$(if (...) { } else { })`（PS 7 语法）、禁 `??`/三元；字符串格式化用 `-f`；JSON 读取经 `[IO.File]::ReadAllText`（禁 `Get-Content` 对 BOM-less UTF-8 的 ANSI 误读，`b2-loopback-lib.ps1:76-84` 教训）；禁管道传密码（无密码参数，天然满足）。
- 编码门禁：`.ps1` = UTF-8 **with BOM** + LF（prfrail 编码规范）；JSON 产物 = UTF-8 无 BOM + LF。

## 9 风险清单

| # | 风险 | 等级 | 归属 | 缓解 | 停点 1 |
|---|---|---|---|---|---|
| R1 | **owner 隐式 WRITE_DAC/READ_CONTROL 与显式 deny 的内核语义未证**：dedicated 非 owner ⇒ 理论上无隐式权，但 deny ACE 与 owner 隐式权、CREATOR OWNER、OWNER RIGHTS 的相互作用必须在真实令牌下逐项探测定案（P114 §6 同名风险延续） | **Medium+** | 观测/供给 | c2 以真实批登录令牌逐权探测即为该探测本身；设计不作断言、实测定案 | 是 |
| R2 | **restricted 主体 ≡ 操作员**：对 restricted（= 操作员 SID）施加 deny 会拒绝操作员自身 | **Medium+** | 主体面 | 本片 deny 面限定 dedicated；restricted 维持 guard 层观测并记录为边界（§3.2） | 是 |
| R3 | **deny 继承连坐 run-workspace**：run root deny 误带 `(OI)(CI)` ⇒ workspace 不可写 ⇒ 候选 run 失败 | **Medium+** | 供给 | 矩阵强制 run root 本层生效（§2.2）；排练注入 3 专测；写后读回断言继承位 | 是 |
| R4 | **非继承 deny 与 `FILE_DELETE_CHILD` 语义**：删除 policy 目录需 run root 的 DELETE_CHILD；deny 漏 DC 则 dedicated 可删目录重造同名（观测面被替换）；deny 含 DC 则删除不可行——必须含 DC 且逐项齐 | **Medium+** | 供给/矩阵 | 矩阵目录表 7 权含 DC（F5）；排练注入 1 变体（仅 DC grant）验证 | 是 |
| R5 | **路径 traverse / 祖先链**：deny 误含 TRAVERSE 或祖先链读面不满足 ⇒ 观测失去逐权区分力、workspace 不可达 | **Medium+** | 观测/供给 | deny 权利集显式排除 TRAVERSE/READ 位（§2.2）；`identityTestProbeRoot` 的祖先约束教训（`identity_..._test.go:306` 注释） | 是 |
| R6 | **账户创建/删除成对性**：c2 夹具账户残留（`pfrail_t_` 前缀） | **Medium+** | 测试夹具 | P115 T-4 LIFO cleanup + 失败即报残留路径（`identityTestCreateLocalAccount` `:599` 与 `identityTestCleanupResetACL` `:292` 同型）；残留枚举断言 | 是 |
| R7 | **icacls 与 .NET/SetNamedSecurityInfoW 的 SDDL 确定性差异**：不同写入方的 SDDL 规范化（ACE 顺序/继承位）可能逐字节不等 ⇒ 假差异或假零差异 | **Medium+** | 供给 | 统一读取口径（GetNamedSecurityInfoW SDDL）；排练先证 roundtrip（apply→读回→revert→逐字节相等），差异则改用单一写入方 | 是 |
| R8 | **提升要求与提升脚本形态**：非提升会话无法施加 deny / 建账户；提升脚本需校验令牌并字节级落盘 | **Medium+** | 执行面 | `Assert-P116Admin`（TokenElevation）；提升执行由用户完成、`cmd /c` 重定向字节级落盘（F15）、输出落 `tmp/P116-S2-ACL-PROVISION/`、主控核验（§12 c） | 是 |
| R9 | **演练目录 ≠ 真实 run root**：本片排练只证明脚本纪律，不证明生产装配（子片 4 才接真实候选 run） | Medium | 范围 | 边界声明显式写出（§13）；演练树形状与真实 run root 逐槽对齐（§6.1） | — |
| R10 | **run root 下矩阵外子目录**（`agent-runner-replay`/`supervised` 等）不在 deny 面，dedicated 对它们的默认权取决于祖先链允许面 | Medium | 范围 | 边界登记；排练树保留对照目录并快照其 SDDL 不变（§6.1）；子片 4 装配时评估 | — |
| R11 | **契约/冻结件误触**：本片零契约/零 schema/零门表约束下误改冻结文件 | Low | 范围 | §11 零改动证明（numstat 逐文件核）；变更集白名单 | — |
| R12 | **证据包卫生**：临时转录/中间件残留 | Low | 卫生 | 输出仅落 `tmp/P116-S2-ACL-PROVISION/`，⑧c 前只增不删，残留 0 断言（§5.4） | — |

## 10 退出判据映射（P114 §5 子片 2 三判据）

| 判据 | 可执行命令 | 断言 |
|---|---|---|
| 排练通过 | `powershell -NoProfile -ExecutionPolicy Bypass -File tools\agent-probe\s2-acl\Invoke-P116AclRehearsal.ps1 -RehearsalDir tmp\P116-S2-ACL-PROVISION\rehearsal` | exit 0；`summary.json` `ok=true` 且七步 `exitCode=0`；`revertedDiff` 含 `restoral: zero-difference` |
| 基线 diff 零差异 | `powershell … -File tools\agent-probe\s2-acl\revert-policy-acl.ps1 …` | exit 0；`revert-result.json` `ok=true` + `failureLines=[]`；逐对象 SDDL 与基线逐字节相等（§5.4 restoral 判定式，可由 c2 测试断言） |
| 供给错误注入 ⇒ guard 拒 | 提升会话 `go test -count=1 -run TestP116AclRehearsal ./internal/adapters/` | 全 PASS、0 SKIP（提升下）；REFUSED 腿：`errors.Is(…, ErrManagedAgentPolicyWriteProof)` + digest 非空 + 槽位诊断（注入 1/2）；注入 3/4 由脚本自检断言 exit 1（§6.3） |
| （附加）残留 0 | 演练树 `Test-Path` 假；`pfrail_t_` 账户枚举 0；输出目录清单 == 声明清单 | 四项全真 |

## 11 零改动证明计划

- 命令：`git status --porcelain` 与 `git diff --numstat`（及 `git diff --cached --numstat` 于暂存后）——变更集必须且只能落在：`tools/agent-probe/s2-acl/**`（新四文件）+ `internal/adapters/p116_acl_rehearsal_windows_test.go`（test-only，若 c2 获裁定）+ `docs/validation/s2-acl-provision{,_EN}.md`（报告对）+ `docs/validation/evidence/P116-S2-ACL-PROVISION/**`（证据包）+ 台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P116 段。
- 零改动显式断言（逐条 `git diff --quiet -- <path>` 或 numstat 行数为 0）：
  - 契约与 schema：`docs/CONTRACTS{,_EN}.md`、`schemas/`；
  - 门表与准则：`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/validation/s1-exit{,_EN}.md`、`tools/gates/**`；
  - 安全/架构权威：`docs/SECURITY{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`；
  - 生产代码：`internal/console/**`、`internal/adapters/` 既有文件、`internal/guard/**`、`go.mod`。
- 证明口径：以 `git diff --numstat` 输出为唯一依据，逐文件归类（新增供给脚本 / test-only / 报告与证据 / 台账），归类表附报告。

## 12 停点 1 五项候选 a–e（只报候选与推荐；裁定权在用户，本方案书不自行落地）

- **a ACL 矩阵逐槽**：a1 = 显式 deny ACE（§2.1 矩阵，dedicated 单主体）；a2 = 纯无 allow（P115 `identityTestSealDirectoryForDedicatedSubject` 型，依赖无授予而非显式 deny）；a3 = deny + OWNER RIGHTS 压制组合。**推荐 a1**：显式 deny 对「后续误加 allow」fail-closed（deny 优先），且矩阵逐项对应 `installSource*MutationRights` 可机械核对；a2 弱于 a1（漏防 Users/Authenticated Users 后续授予），a3 增复杂度且 owner 隐式权语义未证（R1）。
- **b 供给执行形态**：b1 = 脚本式 operator 手动执行（§4 A，推荐）；b2 = 装配内自动供给（留子片 3/4，本片不做）；b3 = 混合占位（不推荐）。**推荐 b1**，并声明子片 4 如需自动供给复用本片库函数。
- **c 排练环境与提升需求**：c1 仅脚本自证（guard 腿顺延子片 4）；**c2（推荐）** = 新增 test-only Go 文件 + 提升会话（§7）；c3 扩写既有 identity 测试文件（不推荐，触 P115 冻结件）。提升脚本形态：`Assert-P116Admin` 校验 TokenElevation → `cmd /c powershell.exe -NoProfile -ExecutionPolicy Bypass -File <脚本> > <out>.txt 2>&1` 字节级落盘（F15 同型）→ 输出全部落 `tmp/P116-S2-ACL-PROVISION/`；**由用户执行、主控核验**（本方案书与后续角色不自行执行任何提升操作）。
- **d 规模 S/M 与 ⑦ 档位**：起跑已定 S/M、⑦ = `GPT-6.2 Sol (copilot)` Max 主读 1+3 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（台账 :3057 行额度口径），**只确认不改**。选项：d1 维持 S/M（推荐）；d2 升 M；d3 降 S。
- **e 模型与轮次**：主控 `DeepSeek V4.1 Flash (deepseek)` High 全程一档（§13.1.8 四触发均不成立）；①⑤ 1+1、⑥ ≤3、盲审 1、探针 0；**全档不得加轮、不得中途升档**（起跑口径，只确认）。

## 13 边界声明

- 不做契约修订（冻结锚/域/向量扩展留子片 3 `S2-IDENTITY-EVIDENCE`）；不装配真实候选 run（留子片 4 `S2-SG8-REVALIDATION`）。
- 不改门表 / 准则 v1.95 / `docs/CONTRACTS{,_EN}.md` / `schemas/` / `docs/SECURITY.md` / ADR 注册表。
- 不 commit、不 push（含 gitee）；探针 0（无真实候选调用、不开 Ubuntu VM、不开网络代理）。
- 机器状态改动仅在停点 1 裁定后、以成对纪律（apply/revert + 基线）由**用户**执行；本方案书自身与后续设计角色不执行 icacls / Set-Acl / 账户操作。
- 本片不解锁 S-G1 / S-G8（ADR-044 附条件 (c) 延续；`s2-managed-identity.md` §1 同口径）。
- 全档不得加轮；本方案书为 docs-only 载体，未写任何文件。

---

**收尾声明**：本方案书全程只读——仅产出本设计文件；所有 `file:line` 锚点为本次实读核对值；Medium+ 风险（§9 R1–R8）须停点 1 用户裁定后进入实施；以上推荐仅为建议，最终裁定权在用户。

## 14 停点 1 裁定（用户 2026-12-09）

> 裁决人 = 用户；日期 = 2026-12-09；理由 = ACL 供给为 S2 主线关键路径、须用户定夺；依据 = 本方案书 + 停点 1 五项候选回执 + 顾问审核结论（锚点抽查属实、restricted ≡ 操作员关键事实已实核）。以下为裁定转录，供子片 3 / 4 评审引用。

- **a 采纳 a1 显式 deny ACE**：deny 主体只限 dedicated 账户 SID（restricted 令牌 user SID ≡ 操作员，deny 会连坐操作员——该边界必须写入报告与证据包，供子片 3/4 评审引用）；矩阵按 §2.1——run root deny **本层生效、不带 (OI)(CI)**、策略目录 deny 带 (OI)(CI)、workspace 显式 `(OI)(CI)M`；deny 权利集逐项对应 `installSource*MutationRights`（目录 7 权 / 文件 7 权、含 FILE_DELETE_CHILD）、**不含 TRAVERSE/READ 位**。
- **b 采纳 b1 脚本式 operator 手动执行**：`tools/agent-probe/s2-acl/` 四文件（库 + apply + revert + 排练；英文注释与输出、无密码参数、PS 5.1 兼容、`.ps1` = BOM+LF、JSON 产物 = UTF-8 无 BOM）；b2 留子片 3/4（届时须复用本片库函数为唯一 ACL 写路径，本片不实现）；b3 否决（ADR-044 教训）。
- **c 采纳 c2**：新增 test-only `internal/adapters/p116_acl_rehearsal_windows_test.go` + 提升会话（建临时 dedicated 账户 → 调供给脚本 → 真实批登录令牌 ACCEPT → 注入 1/2 REFUSED → revert 零差异 + 残留 0 四断言；非提升会话分类 skip、绝不假绿）；c1 否决（内核判定不得顺延子片 4）；c3 否决（不触 P115 已闭环冻结件）。提升脚本由主控**现场生成**（Assert-P116Admin 令牌校验 + `cmd /c` 字节级落盘 + 输出落 `tmp/P116-S2-ACL-PROVISION/`），**用户执行、主控核验**。
- **d 采纳 d1**：维持 S/M；⑦ `GPT-6.2 Sol (copilot)` Max 主读 1+3 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（双腿同环），只确认不改。
- **e 确认**：主控 Flash High 全程一档、全档不得加轮、不得中途升档。
- **R1–R8 接受**：按 §9 缓解执行；R1（owner 隐式权内核语义）由 c2 真实令牌逐项探测实测定案——c2 全绿即 R1 的定案证据；R2 的「deny 只限 dedicated」边界按 a 采纳。
- **② 修订指示**：本裁定逐条追加写入方案书文件尾（§13.1.13 归档口径）；校准 1 处锚点 = `managedAgentPolicyWriteProofDomain` 常量位于 `agent_runner_policy_write_guard_domain.go:20`（F2 原写 `:22`，差 2 行，已在本节之前校准）。

随后按 ② → ③ → ④ → ⑤ → ⑥ → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 无人值守推进（⑤⑥⑦ 任一 Medium+ 原位重跑）；零改动证明按 §11 白名单（numstat 逐文件归类表入报告）；机器状态改动仅由用户执行；⑩ 报授权不提交。

## 15 ② 实施与偏差登记（2026-12-09）

> 本节记录 ② 的实现形态与对 §5 判据文字的偏差，供 ⑤/⑥/⑦ 与子片 3/4 评审引用。⑤ r1 预审（`PRE-REVIEW: FINDINGS`：1 Critical + 1 High + 3 Medium + 3 Low + 2 Info）已在 ② 原位整改。

1. **基线捕获与回退（对 §5.2 / §5.4 的偏差）**：基线记录**显式 DACL**（`Get-P116ExplicitDaclSddl`：显式 ACE + 本对象保护位，`D:P` 保留）用于回退；完整 SDDL 仅作比较输入。回退用 `Set-Acl` 只写 DACL，owner/group 不动。比较判据由「完整 SDDL 逐字节」改为「完整 SDDL **去除 DACL 的 AI 控制位** 后逐字节」：Windows 在显式写 DACL 后置 AI 位，原始拼写必假差异；继承 ACE 由父对象重算，父对象本身逐项比较，故 AI 归一化后仍覆盖继承面。实测：`mechanics-smoke.txt` = `restoral: zero-difference`；`diag-sddl.txt` 证明 `before-full` 与 `after-full` 仅差 `AI`。
2. **主体闸**：`Resolve-P116SubjectSid` 除操作员 / Everyone / SYSTEM / Administrators 外，追加 `LookupAccountSidW` 的 `SID_NAME_USE == 1`（用户）校验；组、别名、服务与不存在 SID 一律拒绝（→ B-3/B-7 闭合；组 SID 的“合法演练主体”路径随之取消）。
3. **读回断言改为精确式**：`Test-P116DenyPresent`/`Test-P116AllowPresent` 要求**显式** ACE、掩码精确相等、预期继承位且 `PropagationFlags == None`；新增 `Test-P116DenyAbsent`（workspace 不得有 deny）。掩码超集（+TRAVERSE/READ）与 `InheritOnly` 变异均在读回层被拒（→ B-4 闭合）。allow 读回额外接受 Windows 自动追加的 `SYNCHRONIZE` 位（`0x301BF → 0x1301BF`），仅此一种等价形态。
4. **注入矩阵重做**：注入 1 = 先 `/remove:d` 再 `/grant *SID:(OI)(CI)W`（deny 优先，单纯 grant 不改变判定）；注入 2 = 制品 `/inheritance:r /remove:d /grant *SID:M`（只删显式 deny 会留下目录继承 deny）。据此 REFUSED 诊断分别为 `policy directory` 与 `artifact`（→ B-1 闭合）。
5. **探针树密封**：Go 腿在基线前对 probe root / run root / policy 目录三层执行 `identityTestSealDirectoryForDedicatedSubject`（去掉卷根对 Authenticated Users 的创建权与祖父的 `FILE_DELETE_CHILD`），否则未供给时账户本就可写，ACCEPT 腿无意义。
6. **排练编排并入提升测试**：`TestP116AclRehearsalWindows` 先以同一临时账户调用 `Invoke-P116AclRehearsal.ps1`（仓库 `tmp/` 下一次性树，七步 + 残留 0），再在密封探针树上跑 apply → ACCEPT → 注入 1 → revert → re-apply → 注入 2 → 终次 revert 零差异。`run-elevated.ps1` 只发一条 `go test`，输出 `elevated-guard-test.txt`。
7. **PS 5.1 运行期修复**：从 PowerShell 7 会话启动 5.1 时继承的 `PSModulePath` 会让 5.1 的 Security 模块加载失败（`Get-Acl` 不可用）；库在 5.1 下整体替换为宿主模块根（`$PSHOME\Modules` + `%ProgramFiles%\WindowsPowerShell\Modules`），并断言 `Get-Acl` 可用（`diagnose-clean.txt` 实测 `getAclCount=1`）。
8. **fail-closed 顺序修正**：`apply` 的基目录创建移到 `Assert-P116Admin` 之后（B-6）；排练目录包含性判定加路径分隔符边界（B-5）。
9. **边界登记（B-8）**：基线对象集在首次 apply 时冻结；复用基线时对象集（`role|path`）变更即拒绝（既不施加也不覆盖）。本片排练树为静态集合；子片 4 复用前必须按 run root 重建基线。
10. **R7 实现形态**：§5.2 写的 `GetNamedSecurityInfoW` 规范化文本在本片落为 **.NET 单一写入方**（`Get-Acl` / `Set-Acl` + `System.Security.AccessControl`），读回与写入同一 API 家族，避免 icacls 与 .NET 两套规范化互相制造假差异；排练 roundtrip（`mechanics-smoke.txt`）已先证逐字节相等。
11. **对象集一致性与路径规范化**：`apply` 对显式 artifact/anchor/control 一律 `GetFullPath` 归一，并要求制品/锚是策略目录的直接子项（否则拒绝，deny 域不得逃出）；复用基线时按 `role|path` 排序集合与基线严格比对，任何新增/缺失即拒绝（不覆盖就不施加），从而消除「apply 加了 deny 而 revert 不回退」的残留面。
12. **⑦ 终审整改登记**：① 排练目录带所有权标记（固定内容 `.p116-rehearsal-owner`），存在但非本脚本创建即拒绝递归删除；失败分支先尝试成对 revert、再仅删有标记的树并记录 recovery；② revert 校验每个槽位路径在基线 run root 内、run root 槽位严格相等，`control` 只读不回写；③ 文件槽允许「恰好一条预期显式 deny + 至多一条来自策略目录的预期继承 deny（目录掩码）」，目录槽仍要求显式且无继承 deny；④ 祖先扫描改为不可读 ACL 即判失败、路径先去掉尾分隔符；⑤ revert 结果分别输出 `diffLines`（归一化判定）与 `rawDiffLines`（原始 SDDL 差异，仅信息）；⑥ 提升 runner 要求转录中出现 `--- PASS: TestP116AclRehearsalWindows`，并与 skipFound 联合决定 ok；⑦ Go 腿新增 deny-压-allow 正例与真实令牌的 workspace 可写 / 策略目录不可写探测。
13. **交叉复核整改登记**：① 祖先扫描改为入口 `GetFullPath`、循环内不再裁剪尾分隔符（避免 `C:\` 被截成驱动器相对 `C:` 读错对象），不可读祖先即判失败；并在任何 ACL 写入之前做一次前置检查，避免半供给态；② 策略目录改施两条互补显式 deny——目录掩码 `(OI)(CI)` + 文件掩码 `(OI)(IO)`（`InheritOnly`），使创建态新文件出生即继承含 `FILE_WRITE_EA` 的文件七权；`Test-P116OnlyExpectedDeny` 按两条 ACE 精确校验，文件槽允许「一条显式 + 至多两条预期继承」，未保护文件必有一条继承；③ Go 腿的 3b 改为在四槽上施加真实 `Modify` 竞争 allow，断言 guard 仍 ACCEPT 且真实令牌对四槽写入全被拒、workspace 可写；注入 1 仅移除 deny（保留竞争 allow）即 REFUSED，形成单变量因果；④ 排练失败恢复只删一次性 `tree`、保留 `state/` 与 marker，revert 不带主体参数（按基线主体），并对重解析点拒绝递归删除；⑤ `summary.json` 的 `revertedDiff` 取第 7 步 `revert-diff.txt` 原文，并断言 `restoral: zero-difference`；⑥ `control` 只读，且 `-ControlPath` 必须存在、位于 run root 内、不得进入策略目录或与受管槽位重合；⑦ 提升 runner 要求 `--- PASS: TestP116AclRehearsalWindows` 与无 SKIP；⑧ `p116RunAs` 改为专用 goroutine + LockOSThread + 级别校验，revert 失败时保持线程锁定。
14. **复审第二轮整改与遗留边界**：① 排练递归删除前检查 rehearsal 链上每一级是否重解析点；失败恢复保留首故障 `revert-result.json` / `revert-diff.txt`（复制为 `first-failure-*`），revert 失败时保留现场 tree；② revert 拒绝非根槽等于 run root，所有路径走统一归一（卷根除外）；③ 祖先扫描入口归一，写前门控不会把 run root 自身误计为祖先；④ `-ControlPath` 必须是 run root 的直接子项且不与管理槽位重合；⑤ 未保护文件必须同时看到两条预期继承掩码（目录掩码 + 文件掩码），仅目录掩码不再放行；⑥ Go 测试新增 run root 去 deny 对照（诊断 `parent directory`），写探测要求拒绝错误为权限类；⑦ 提升 runner 的 PASS 匹配锚定测试名边界；⑧ `p116RunAs` 在级别校验失败且 revert 也失败时保持线程锁定。**遗留边界**：M4 —— 脚本不读取 Credential Manager，主体与 `proofrail/agent-runner` 实际凭据的绑定由 guard 运行时 SID 校验与子片 4 装配保障；M2 —— revert 快照按基线对象集重建（子项继承变化由父对象比较推导），本片排练树为静态集合；M3 —— 残留四类断言中账户类由 Go 夹具 LIFO 承担，脚本只断言树、state 文件集与路径归属。提升 legs 仍待用户执行（⑩ 仅预暂存）。
15. **第六读前整改（用户选项 1，2026-12-09）**：① **结果输出最终分量校验**——`Assert-P116WritableFile` 在 `Write-P116JsonFile` / `Write-P116TextFile` 写入前检查父目录存在、目标已存在时不得为 `ReparsePoint`；apply / revert / 排练在写入被拒时把 `ok=false` 的结果 JSON 打到 stdout 并 exit 1，不跟随链接。② **首故障证据改为确定性步级口径**——删除 1 秒时间宽限；只有 `3-revert` 或 `7-final-revert` 自身退出码非零才收录首故障证据，step 3 的成功件在 step 5 前改名为 `step3-revert-*` 隔离，step 5/6 失败或 step 7 未写 diff 时永远不会选中早期成功证据；成功态 state 文件集相应扩为六件。
