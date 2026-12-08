DESIGN: FINDINGS

# P115 S2-MANAGED-IDENTITY · ① 架构师方案书（只读；推荐+风险标注，裁定权在用户）

> 载体 = ① 架构师（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，只读）。本文件为 ① 输出逐字归档（§13.1.13 同口径）；停点 1 裁定将作为第 2 次修订追加于文件尾。

## 1 事实基线（本次实读锚点；与给定基线一致，仅一处表述修正）
- `internal/guard/process.go:46` `ProcessSpec` 10 字段，无身份字段；`:211` `StartManaged` 固定序 = 平台锚 → 挂起创建 → attach → platformIdentity → OnSpawn → resume，失败走 `abortStartup` + `ErrSpawnOwnership`（`:39` 定义，errors.Is 可辨）。
- `internal/guard/process_windows.go:140` `preparePlatformProcess`；`:212` `start`；`:306` `procCreateProcessW.Call` **10 实参**——基线「lpToken=NULL」表述修正：CreateProcessW 无令牌形参，子进程继承调用线程令牌（换 CreateProcessAsUserW 时增 1 形参）；`:668` `attach`（IsProcessInJob 复验）；`:755` `platformIdentity`（creation-time token）。
- `internal/guard/process_linux.go`：start 走 `exec.Command`+`Setpgid`，无令牌概念 ⇒ Linux 半面守恒，零值身份字段不得触碰既有路径。
- `internal/adapters/agent_runner_policy_write_guard.go:1-31` F01 自述：观测对象=本进程令牌；`..._windows.go:39` 四槽 + 逐 right 探测（`installSourceMutationAccess`，`ai_install_proof_windows.go:341`）；`installSourceCurrentUserSIDText` 位于 `ai_install_proof_windows.go:382`（OpenProcessToken 本进程令牌）。
- 全域 0 处 `ImpersonateLoggedOnUser`/`CreateRestrictedToken`/`LogonUser`/`CreateProcessAsUser`（grep 空）⇒ 本片为仓库首用点。
- 装配：`agent_runner_pinned_cli.go` 构造 `guard.ProcessSpec`（OnSpawn 写 starting marker）；`console/runtime_agent.go` Step 2..8 拒绝链（permit→marker→store→C6 预建→**Step 6b** `agentRunnerFreezeRunPolicy`（`console/agent_runner_policy.go:331`，观测走 `observeDomain:768`）→engine，任一失败零启动）。
- 契约锚（本片零改动）：`CONTRACTS.md:228` VM 等价、`:230` 禁写、`:233` 观测域 `proofrail:agent-runner-policy-write-guard:2` + 四槽。
- §12.1 试点指标表（`DELIVERY_DIRECTIVE.md:1085`）；双轨① 终结已录（`:1115`，ADR-051）。

## 2 候选 a：令牌派生方案选型
- **A1 令牌来源对比**：
  - **LogonUser+凭据（推荐）**：`LogonUserW(LOGON32_LOGON_BATCH)` 产出**主令牌**供 CreateProcessAsUserW（BATCH 不挂控制台、无交互会话依赖）；凭据存 **operator 侧 Windows Credential Manager generic credential**（建议 target=`proofrail/agent-runner`），ProofRail 仅读取用于派生，不回显、不入日志/配置（沿用契约 credential 条款口径）。凭据面收敛为单点；落点与轮换责任待停点 1 确认。
  - **服务令牌（否定）**：需先安装专用服务（机器状态大），令牌只能经服务进程复制/提权间接取用，且与 `StartManaged` 同步派生语义冲突。
  - **S4U（否定）**：`LsaLogonUser` Kerb S4U 依赖域 KDC；本地 SAM 账户无 Kerberos 密钥域、无本地 S4U 路径，故不适用。
- **A1 与 B1 同片（推荐）**：两 kind 共用同一身份描述字段与 fail-closed/观测框架；B1 无凭据，天然为 A1 凭据缺位对照与 host-auth 腿；A2 AppContainer 仅保留 kind 枚举，本片返回 `ErrSpawnOwnership("unsupported in S2")` fail-closed。
- **BYOK 先行**：BYOK 不需 host-auth 登录态，但 A1 主体仍须自身凭据派生 ⇒ 身份凭据面独立于 profile secretRef 面，凭据路径不因 BYOK 先行分叉。
- **B1 构造**：当前令牌 `OpenProcessToken` → `CreateRestrictedToken`（deny-only=`Administrators`+operator SID；restricted=`Everyone`/`Users`/`LOCAL`；`DISABLE_MAX_PRIVILEGE`）→ 主令牌，**无需任何特权**。
- **Go 线程纪律**：任何 impersonation 必须 `runtime.LockOSThread`+`defer UnlockOSThread`；CreateProcessAsUserW 自身不改调用线程令牌，线程锁仅观测 impersonate 路径必需。

## 3 候选 b：guard API 与观测切换形态
- **ProcessSpec 新增嵌套字段**（零值=current ⇒ 既有三处调用面零改动；命名避开既有 `ProcessIdentity` 运行时类型）：
  `Identity ProcessIdentitySpec`，`ProcessIdentitySpec{Kind IdentityKind; Account string; DenyOnlySIDs, RestrictedSIDs []string}`，`IdentityKind` 闭集 `current|dedicated|restricted|appcontainer`。嵌套 struct 不污染顶层字段。
- **派生失败 fail-closed**：`platform.start` 内按 kind 走 `deriveIdentityToken(spec)`；失败 wrap `ErrSpawnOwnership` 零启动；**回落操作员令牌禁止**落地为单测。
- **入 CreateProcess 路径**：换 `CreateProcessAsUserW`（hToken 第 2 参）；Job 锚属性表（`:166` `buildCreationAttributes`）与 `CREATE_SUSPENDED`/startup info/`CREATE_UNICODE_ENVIRONMENT` 不变；令牌句柄派生后 `defer CloseHandle`（CreateProcessAsUserW 返回即关）。
- **观测切换两案**：
  - 案一**真实令牌 impersonate 逐项探测（推荐）**：`DuplicateToken(SecurityImpersonation)`+`ImpersonateLoggedOnUser` → 逐 right CreateFile 探测（复用 `installSourceMutationAccess:341`）→ `RevertToSelf`；内核级忠实、owner 隐式权自动生效、无需建模；需 `SE_IMPERSONATE`（operator 上下文具）与 LockOSThread。
  - 案二 SID 求值（不推荐）：Authz/DACL 静态求值须自行建模 owner 隐式 WRITE_DAC/WRITE_OWNER 与 deny-only/restricted 语义——与 P114-B「owner 隐式权压制语义未证」同源，本片应回避建模。
  - trustee 行由固定本进程令牌（`:382`）改为从受管身份令牌 `GetTokenUser` 取 SID；digest 域/四槽形状零变化。
- **观测面 API（adapters 包内，零契约）**：`VerifyManagedAgentCannotWritePolicyDomainHandles(..., identity guard.ProcessIdentitySpec, probe ProbeFunc)`——受管身份参数 + 测试缝注入；生产装配本片仍以 current 调用（真实接入留子片 4）。

## 4 候选 c：测试夹具与机器状态纪律
- B1：自身令牌派生，**零机器改动**，Windows 常跑。
- A1：真实本地账户：`net user`/LocalAccounts 创建，前缀 `pfrail_t_<pid>_<rand>`、随机密码，创建/清理成对 apply/revert（t.Cleanup+defer）；缺席即 `t.Skip` ⇒ CI ubuntu 腿无影响；Windows CI 腿若无专用账户 secret 则 A1 真实账户测试一律 skip，本机为唯一真实环境。
- 无账户可跑：派生失败 fail-closed（错凭据 ⇒ LogonUser 失败 ⇒ ErrSpawnOwnership）、回落禁令、appcontainer fail-closed、B1 全套、观测 current 回归（P112 同身份恒拒摘要守恒）。
- 必须真实账户：A1 派生成功、A1 观测按受管身份判定、**A-neg 守恒反例**（给账户任一 mutation right ⇒ REFUSED）。
- 本机预检清单：账户存在性/密码策略（最小长度、复杂度、`Deny logon as a batch job`）/LogonUser 许可/CredRead 可用。

## 5 候选 d：§12.1 试点逐条判定
- 选择标准四条：中等复杂度 ✓（M 档行为变更）；行为变更 ✓；真门禁真审查 ✓（⑨ 三作用域+SELFTEST、⑤⑥⑦ 全链）；成本可控 ✓（主控不占 Copilot 预算、⑥ 低成本档）。非高风险首片、非纯文档 ✓。
- 但**试点序列已由 P109 双轨① 终结（ADR-051，`DELIVERY_DIRECTIVE.md:1115`）**：本准则视为通过试点、顺延序列终结 ⇒ `[PILOT]` 指标声明对象不复存在。
- **推荐 `[SLICE]`**：试点义务已闭环，本片不挂试点指标；亦不触「以 [SLICE] 起跑须提示试点」旧条款（试点期已结束）。
- ⑦ 档位：起跑已定深度档（Sol Max 1+3 + Neon 交叉 1），**确认无升档需求、停点 1 只确认不改**。

## 6 候选 e：模型与轮次（确认起跑配置，声明不得中途升档）
- ①⑤=deep-reasoner+DeepSeek V4 Pro 1+1；②=prfrail-implementer+Flash；③=prfrail-tester+Flash；⑥=independent-reviewer+MAI Code 2 Flash ≤3 必做；⑦=independent-reviewer+GPT-6.2 Sol Max 1+3 + Gemini 4 Neon Extra High 1（同环双腿）；盲审 GPT-5.3-Codex 常规档 1；GLM-5.3-Flash ≥2（已派 2，建议再派 1 次双语/数字核对）；主控 Max 全程一档。

## 7 跨包共享契约（OB-60-6）
- guard 导出：`IdentityKind`/`ProcessIdentitySpec`（纯值：字符串+SID 文本，**不含句柄/凭据**）；`ProcessSpec.Identity`；StartManaged 签名不变；令牌句柄不出 guard 包（平台内创建即关）。
- adapters 已 import guard（23 处），观测面接 `guard.ProcessIdentitySpec` 值类型，无新依赖环；BYOK secretRef 与身份凭据均不进该类型。

## 8 失败路径枚举（OB-60-7，全 fail-closed）
- 派生失败（LogonUser/CreateRestrictedToken/SID 转换/凭据缺失/账户禁用/密码过期）⇒ wrap ErrSpawnOwnership 零启动，不回落。
- 观测 impersonate 失败 ⇒ verdict=REFUSED（cannot prove ⇒ refuse），不回落静态判定。
- RevertToSelf 失败 ⇒ 本运行中止报错（defer UnlockOSThread 仍执行，防线程泄漏）。
- Job 锚 × CreateProcessAsUserW：Job 列表属性与令牌无关，预期无交互；由 A1/B1 平台单测实跑验证（首用点）。
- 测试账户清理失败 ⇒ t.Failed+残留告警；按前缀精确删除、幂等，不静默残留。
- CredRead 失败 ⇒ fail-closed+稳定分类，不回显 secret。

## 9 风险清单（Medium+，须停点 1 确认）
- **R1·Medium**：A1 凭据存 operator Credential Manager——落点/命名/轮换责任待确认。缓解：不回显不入日志、DPAPI 用户级、文档化轮换。
- **R2·Medium**：CreateProcessAsUserW+Job 锚+CREATE_SUSPENDED 组合为仓库首用、无实证。缓解：平台单测先行+⑦ 深度档审句柄语义。
- **R3·Medium**：A1 测试在 Windows 本机建/删账户与凭据（机器状态）。缓解：成对 apply/revert+前缀+skip 纪律；待确认本机账户供给方式。
- **R4·Medium**：观测 impersonate 依赖 `SE_IMPERSONATE`（operator 上下文应具备，缺则观测必败）。缓解：预检+明确报分类。

## 10 停点 1 五项候选回执（每项一行推荐+关键风险）
- a：A1=LogonUser+凭据（Credential Manager 单点）；A1+B1 同片；S4U/服务令牌否定——风险=凭据落点待确认。
- b：`ProcessSpec.Identity` 嵌套 Kind+Opts、零值=current；观测=真实令牌 impersonate 探测——风险=SE_IMPERSONATE 依赖。
- c：B1 零机器改动常跑；A1 真实账户成对 apply/revert+skip——风险=本机账户供给待确认。
- d：`[SLICE]`（试点由 ADR-051 终结，无指标残留）；⑦ 深度档不升——无新增风险。
- e：确认起跑模型/轮次、全程 Max 不升档——无新增风险。

END OF DESIGN

## 11 停点 1 裁定（用户 2026-12-08，逐条转录）

> 裁决人 = 用户；日期 = 2026-12-08；理由 = 受管身份机制落地属 S2 主线关键路径、须用户定夺；依据 = ① 方案书 `01-arch-design.md` + 停点 1 五项候选回执 + 顾问审核结论。本裁定为 ② 实施的权威输入（§13.1.13 归档口径，逐条转录）。

- **a 令牌派生 —— 采纳**：A1 = `LogonUserW(LOGON32_LOGON_BATCH)` 主令牌 + operator Credential Manager generic credential（target = `proofrail/agent-runner`；凭据不回显、不入日志/配置/仓库；轮换责任 = operator、轮换说明写入报告对）；A1 与 B1 同片；S4U / 服务令牌否定；A2 仅留 kind 枚举、fail-closed。附加：身份凭据面独立于 BYOK secretRef 面，互不分叉。
- **b guard API 与观测 —— 采纳**：`ProcessSpec.Identity` 嵌套字段（闭集 `current/dedicated/appcontainer/restricted`，零值 = current、既有调用面零改动）；派生失败 wrap `ErrSpawnOwnership` 零启动、绝不回落操作员令牌（单测落地）；Windows 换 `CreateProcessAsUserW`（Job 锚 / `CREATE_SUSPENDED` / startup info 纪律不变、令牌句柄创建即关）；观测 = 真实令牌 impersonate 逐项探测（`runtime.LockOSThread` + `defer runtime.UnlockOSThread`；失败 verdict = REFUSED、不回落静态判定）；trustee 由受管身份令牌 `GetTokenUser` 取 SID；观测面 API 带 probe 测试缝，生产装配本片仍以 current 调用（本片不解锁 S-G1/S-G8）。
- **c 测试夹具 —— 采纳并授权机器状态纪律**：B1 零机器改动常跑；A1 真实本地账户创建/清理成对 apply/revert（前缀 `pfrail_t_`、随机密码不落盘、幂等删除、清理失败 `t.Failed` + 残留告警）；账户缺席即 `t.Skip`（CI ubuntu 腿无影响）；A-neg 守恒反例必真实账户。② 开始前先跑本机预检清单（密码策略 / LogonUser 许可 / CredRead / `SE_IMPERSONATE`）。
- **d §12.1 试点 —— 采纳 `[SLICE]`**：试点序列已由 ADR-051 双轨① 终结（本准则视为通过试点、顺延序列终结），本片不挂试点指标；⑦ 深度档 Sol 1+3 + Neon 交叉 1 同环只确认不改。
- **e 模型与轮次 —— 采纳确认**：主控 Max 全程一档；①⑤ 1+1；⑥ ≤3 必做；盲审 Codex 常规 1；GLM 已派 2 次、双语/数字核对再派 ≥1 次；不得中途升档。
- **R1–R4 一并裁定**：接受，按缓解执行——R1 凭据不回显不落盘 + 轮换说明入报告；R2 平台单测先行 + ⑦ 深度档审句柄语义；R3 成对纪律 + skip；R4 预检 + 明确报分类。
- **② 修订指示**：本裁定逐条追加于方案书文件尾；修正 §1 锚点笔误 = `installSourceCurrentUserSIDText` 位于 `ai_install_proof_windows.go:382`（非 `write_guard_windows.go:382`）。随后按 ②→⑩ 无人值守推进（② = `prfrail-implementer` + Flash、③ = `prfrail-tester` + Flash），停止条件 / 边界 / ⑨ 口径按起跑消息；⑩ 报授权不提交。

## 12 A1 夹具修复记录（用户 2026-12-09 裁定）

- **补跑事实（提升终端）**：guard `TestDeriveManagedIdentityTokenDedicatedSuccessWindows` FAIL（win32 **1326**，`The user name or password is incorrect.`）；adapters `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` SKIP（同一 1326 落在其 batch logon 闸）。两腿机器残留均为 0（成对清理生效）。
- **诊断二分**：顾问核验已排除 `managedCredentialPassword` 解码 off-by-one；1326 属「凭据不匹配」类（非 1385 权限类）。② 临时探针（非提升、随机账户 + 随机密码，直调 `netapi32!NetUserAdd`）实测 **status=5（ERROR_ACCESS_DENIED）**、`parameter=0`：证明 API 绑定正确，且拒绝发生在权限检查、先于密码策略 ⇒ 嫌疑收敛于夹具 `net user <name> * /add` 的管道 stdin 密码消费（`net.exe` 在提升终端的非交互 stdin 读取不可靠，建号密码可能与写入 CM 的密码不一致，或建号失败后仍继续写入）。
- **修复（裁定 2b）**：两处测试夹具的建号辅助改经 `netapi32!NetUserAdd`（`USER_INFO_1`：`usri1_name`/`usri1_password` 均为 UTF-16，`usri1_priv=USER_PRIV_USER(1)`，`usri1_flags=UF_SCRIPT(1)`）；密码作为结构字段传入，不经命令行、不经管道、不回显、不落盘，UTF-16 副本在调用返回后立即清零；删除改为 `netapi32!NetUserDel`（`NERR_UserNotFound(2221)` 视为成功）。建号密码与 CM 凭据密码取自**同一变量同一来源**，消除两处密码不一致的可能（1326 的直接防面）。成对纪律不变：`t.Cleanup` **执行序**（LIFO）恒为 `LsaRemoveAccountRights` → `NetUserDel` → `CredDeleteW`（凭据最后删）；注册序与之相反（`CredDeleteW` 最先注册、`NetUserDel` 次之、LSA 移除最后），target/seam 复位类清理保持最外层、不插入三者之间；非幂等清理失败仍 `t.Failed` 并红化告警。
- **闸语义收紧**：adapters 的 batch-logon 闸保留「无法建号 / 无 LSA ⇒ SKIP」，但账户建成后的 `LogonUserW` 失败改为 **FAIL**（不得再把 1326 类夹具缺陷伪装成环境 skip）。
- **裁定依据**：用户 2026-12-09 裁定 2——本片内修复、不新开停点；改用不依赖管道 stdin 的账户创建路径（netapi32 优先），密码作为结构字段传入、不回显、不落盘；创建/清理仍成对 apply/revert。
- **后续义务**：若修复后提升复跑仍异常 ⇒ 按路径 B 登记子片 2 复验义务（不在本片内继续扩面）。

