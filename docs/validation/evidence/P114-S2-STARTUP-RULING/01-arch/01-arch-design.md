DESIGN: FINDINGS

# P114 `S2-STARTUP-RULING` · ① 架构方案书：S2 enforcement 真实接入选型（S-G8 解锁路径设计）

> 角色 = ①（只读载体）。本片 docs-only：只设计、不实现；未写任何文件、未执行 git 写操作；每条锚点为本次实读结果，未核实的已标「未核实」。首行标记为 `FINDINGS` 的理由：存在设计阶段无法消除的 Medium+ 风险，已集中列于第 6 节，须停点 1 前用户确认。

## 1 事实基线

| # | 事实 | 锚 |
|---|---|---|
| F1 | S-G8 在 Windows S1 同身份主机 = 结构性 blocked；guard 预检 name/handle 两形态均 `REFUSED`，摘要同为 `sha256:3bc7b850…7fe5eb`，policy 目录与父目录各 5 项 mutation rights；冻结位于 permit 与引擎之间，拒绝时零启动 | P112 `docs/validation/s2-sg8-validation.md` §1/§3 |
| F2 | 判据自述：`guard.StartManaged` 以调用方自身令牌派生受管进程；S1 受管身份 = 操作员身份、策略目录由装配自建 ⇒ 所有者持突变权、证明不可能成功，「不可证明即拒绝」是预期非缺陷 | `internal/adapters/agent_runner_policy_write_guard.go:1-31` |
| F3 | 拒绝链：permit 申领(`:295`) → run-root 标记(`:304`) → replay store(`:309`) → snapshot store(`:325`-`:327`：Step 4 注释 `:325`、`snapshotRoot` `:326`、`snapshot.NewStore` `:327`) → Step 6b 冻结(`:376`，`agentRunnerFreezeRunPolicy`) → Step 8 引擎(`:465`)；本片实读同区确认语义与行号一致 | `internal/console/runtime_agent.go`；P112 §3 |
| F4 | Windows 观测实现：以**本进程令牌**对每个 mutation right 逐项 CreateFile 探测（T3 原语族），任一授权即整域拒绝；目录先「打开为自身」防 reparse | `internal/adapters/agent_runner_policy_write_guard_windows.go:1-24` |
| F5 | Linux 观测实现：owner 可 chmod 恢复 ⇒ owner 属主目录直接拒绝；root 恒拒；POSIX access ACL 恒拒 | `internal/adapters/agent_runner_policy_write_guard_unix.go:1-22` |
| F6 | 装配侧：`agentRunnerFreezeRunPolicy`(:331)、`observeDomain`(:768)、接缝(:987)（③ 校准；F3 的拒绝链 :295/:304/:309/:326/:376 经复测全部命中，不改）；生产侧 `managedWriteProof` 恒空、guard 真实探测；锚形状闭集 `creation/reuse` | `internal/console/agent_runner_policy.go` |
| F7 | 契约：受管 CLI 不得写源目录/store/策略/门禁实现/接受记录；锚形状闭集；观测域 `proofrail:agent-runner-policy-write-guard:2`，四槽 `[策略目录 \| 父目录 \| 制品 \| 锚]`，空槽 `∅` | `docs/CONTRACTS.md:230/:231/:233` |
| F8 | 信任边界：S1 信任本机 OS；同 OS 用户目录分离不是恶意进程沙箱、哈希不是身份认证；managed agent 无写权限且「限制必须由 runner/OS 能力落实」；本机同用户恶意进程防护仍取决于真实权限分离 | `docs/SECURITY.md` §1/§2/§6 |
| F9 | ADR-044：Sandbox 接口提前 S1（接口+调用点同片）；现 Windows 实现 `alphaSandbox` 恒返 `Unknown`（fail-closed） | `docs/ADR_REGISTER.md:55`；`internal/guard/sandbox_windows.go:1-17` |
| F10 | ADR-045：S1 不做真实 CLI 端到端；S-G8 保持 blocked 直到 S2 enforcement 接入；可作决策依据引用，S2 接入后允许重评 | `docs/ADR_REGISTER.md:56` |
| F11 | ADR-049：S2 启动裁定；P108 范围 a；S2 首个实现子片 = 真实候选装配；硬边界不触门表 | `docs/ADR_REGISTER.md:60` |
| F12 | B2 定案：受管进程在零网络能力 AppContainer；回环豁免；唯一出口 `127.0.0.1:39877` 白名单代理；代理是边界上的强制点（边界外组件） | `docs/validation/B2-EXTERNAL-ENFORCEMENT.md` §1/§2 |
| F13 | B2 §8.3：候选 1.0.83 在零能力容器内报「工作区不可访问」（已排除 ACL 因素）⇒ B4/B5 不能假设候选可在零能力边界内完整运行 | 同报告 §8.3 |
| F14 | B2 §8.4：自建客户端与官方 `gh` 令牌交换均被 WAF 403 ⇒ 计费证据路线须官方客户端 + 边界内可用工作区 | 同报告 §8.4 |
| F15 | B2 机器纪律：成对 apply/revert + 基线比对 + 排练；run 目录 `(OI)(CI)M` icacls；脚本入库 `tools/agent-probe/appcontainer-b2/`；代理 `tools/agent-probe/enforcement-proxy/` 纯 stdlib、平台无关、端口固定 39877、审计 fail-closed | 同报告 §3/§4/§8.7/§11 |
| F16 | S2 挂接候选点 = `runtime_agent.go:1502`（`agentRunnerRunRequest`）/:1505（`chain.AgentRunnerLaunchRequest` 构造），真实候选 argv 注入面；**锚点校准（③）**：P108 §3.1 记录的 `:1488` 随后续提交漂移，实测 `:1488` 已属冻结签名 diff 区（`agentRunnerEntryMismatches`）；七项验收口径；路线图 装配→验证→重评 | P108 `docs/validation/s2-enforcement-hookup.md` §3.1/§4.3/§5 |
| F17 | 门表：S-G1 =「CLI 可真实启动经准入的 AI 候选并计费」；S-G8 =「受监督路径可在真实 CLI 与真实候选下端到端运行」；S-G8 已由 P75 裁定保持 blocked 至 S2 enforcement 接入 | `docs/validation/p57-closeout-assessment.md` §4.2（:88/:95/:99）；`docs/validation/s1-exit.md` :52-:62 |
| F18 | 令牌形态现状：`ProcessSpec`（Command/Args/Dir/Env/ExecutableDigest*/OnSpawn）**无身份字段**；`agent_runner_pinned_cli.go:294` 调 `guard.StartManaged`；Windows 启动 = Job Object + CreateProcessW（调用方令牌） | `internal/guard/process.go`；`internal/guard/process_windows.go` |

## 2 三方向对比

### 方向 A：独立托管身份（持久专用 OS 主体）

1. **机理**：持久专用主体——Windows 专用本地账户（变体 A1）或持久 AppContainer profile（变体 A2）。受管进程以该主体令牌启动；策略目录与 run root 由操作员/装配持有，DACL 对该主体 deny 全部突变权。边界 = NTFS DACL + 主体 SID。令牌来源：A1 需凭据（`LogonUser`/服务令牌）；A2 可由 `DeriveAppContainerSidFromAppContainerName` 无凭据合成 lowbox 令牌（B2 已演练该机制）。
2. **解除证明路径**：`VerifyManagedAgentCannotWritePolicyDomainHandles` 返回成功的最小条件 = ① 内核可识别的受管主体 S 存在；② `guard.StartManaged` 能以 S 令牌启动受管进程；③ 观测对象由「本进程令牌」改为「S 的令牌/SID+组」；④ 四槽对象的 DACL 对 S 每项 mutation right 全拒（0 granted）⇒ 返回 `(digest, nil)`。需记录证据：S 的 SID 文本与身份来源 kind 进入冻结锚（契约修订，见 §5 子片 3）。`StartManaged` 形状变化（只设计）：`ProcessSpec` 增加身份描述字段（闭集 `current/dedicated/appcontainer/restricted`）；Windows 平台按 kind 派生令牌后复用既有 Job+CreateProcess 纪律；派生失败按 `ErrSpawnOwnership` 类语义拒绝，**绝不回落操作员令牌**。
3. **B2 衔接与复用**：appcontainer-b2 机器纪律（apply/revert/基线/排练模式）**部分复用**——回环豁免与 profile 脚本仅适用 A2；A1 不需要回环豁免。enforcement-proxy **设计层面可直接复用（未实测）**（平台无关、纯 stdlib；A 不依赖它，可选作网络面强制点）。§8.3 影响：A2 直接继承「候选工作区不可访问」风险（High）；A1 无 lowbox 文件能力收缩，预期规避（未实测，S2 必实测）。§8.4 与身份机制正交，三方向同受影响。
4. **成本与风险**：凭据到达受管身份 = 最大成本——host-auth 凭据在操作员用户 Credential Manager 内，专用账户有自己的凭据库 ⇒ 需一次性交互登录该账户（破坏无人值守）或主跑 BYOK secret 模式（secretRef 经装配注入，与主体无关）。ACL 供给 = 每主机一次性机器改动，须成对 apply/revert + 基线。令牌生命周期 = 持久主体，孤儿进程可按用户名枚举清理；Job `KILL_ON_JOB_CLOSE` 纪律不变。候选兼容性 = A1 待实测，A2 High。成本档：**中-高**（取决于凭据路径）。最高风险：**凭据到达受管身份（Medium+，host-auth 腿）**；A2 变体另有 **候选兼容性 High（B2 §8.3）**。
5. **可证伪断言**：A-pos：以 S 令牌跑 guard 预检（或真实装配至 Step 6b）⇒ 四槽 0 rights、返回 nil、装配越过 Step 6b；A-neg1 守恒：给 S 授予任一 mutation right ⇒ `granted≥1` ⇒ REFUSED、零 dispatch；A-neg2 身份回归：S 不存在/令牌不可派生 ⇒ 启动与 guard 均拒绝，不回落操作员令牌；A-neg3 对照：同布局以操作员令牌复测 ⇒ 仍 REFUSED 且摘要 = `sha256:3bc7b850…7fe5eb`。

### 方向 B：受限令牌 per-run

1. **机理**：保持操作员身份，每 run 以受限令牌启动：`CreateRestrictedToken`（deny-only SID + restricted SID + 去特权，变体 B1）或 per-run AppContainer 令牌（PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES，变体 B2）。边界 = 受限令牌 SID 语义 + DACL。令牌由装配进程（操作员令牌）派生，无凭据。
2. **解除证明路径**：最小条件 = ① 每 run 派生受限令牌 T；② 四槽 DACL 对 T 的受限 SID 无授权（或显式 deny ACE）；③ guard 观测以 T 判定——真实令牌在手时可 impersonate 后沿用 CreateFile 逐项探测，与现内核路径同型（比 Authz 纯 SID 求值更忠实）；④ 0 granted ⇒ 成功。`StartManaged` 形状变化同 A 的身份描述字段（kind=`restricted`）。冻结事实须记录 per-run 受限 SID 文本（评审后无法重现该主体，只能凭记录核对）。**必验未证项**：owner 隐式权（WRITE_DAC/WRITE_OWNER）是否被 restricted/deny-only SID 压制——设计层不作断言，实测定案。
3. **B2 衔接与复用**：B1 不需要回环豁免 ⇒ appcontainer-b2 **基本不可复用**（仅机器纪律模式可借鉴）；B2 变体需 per-run 建 profile + 回环豁免 ⇒ 机器改动 per-run，破坏成对纪律，**不可取**（本方案书不再推荐 B2 变体）。enforcement-proxy 设计层面可直接复用（未实测，可选）。§8.3：B1 保留操作员 profile 与文件能力，候选工作区风险远低于 AppContainer（未实测）。§8.4 同正交。
4. **成本与风险**：凭据 = host-auth **天然成立**（同一用户 profile，CLI 读自身登录态）——B 对 A 的最大优势；BYOK 同适用。ACL 供给 = per-run 自动化 icacls（deny per-run SID）+ 清理，成对纪律要自动化；供给错误方向是 fail-closed（guard 拒 = 可用性风险，非完整性风险）。令牌生命周期 = 随进程树消失，孤儿由 Job 纪律兜底；per-run SID 不可回访 ⇒ 证据链弱于 A。候选兼容性 = 优于 AppContainer、待实测；受限令牌可能触发候选自身校验（未实测）。成本档：**中**。最高风险：**per-run ACL 供给自动化出错（Medium+）** 与 **受限 SID/owner 隐式权压制语义未证（Medium+，须实测）**。
5. **可证伪断言**：B-pos：派生 T，guard 预检以 T 判定 ⇒ 0 rights、nil、装配越过 Step 6b；B-neg1 守恒：给 T 的受限 SID 授予任一 right ⇒ REFUSED；B-neg2 身份回归：T 派生失败 ⇒ 拒绝启动，不回落全权操作员令牌；B-neg3 对照：同布局操作员令牌复测 ⇒ REFUSED 且摘要不变。

### 方向 C：S2 隔离宿主

1. **机理**：enforcement/装配放到隔离主机/VM（既有 Ubuntu VM `10.0.0.199`，P108 §4.2），操作员身份与受管身份因环境而分离。边界 = 主机边界 + Linux mode/owner。受管进程以非 root 专用 uid 运行。
2. **解除证明路径**：Linux 半面**现状即可**（F5）：受管 uid 非 root、策略目录 owner ≠ 受管 uid、无 group/other write、无 POSIX access ACL ⇒ 返回 nil。最小条件 = 进程以正确 uid 启动 + 目录属主/模式供给。`StartManaged` 形状变化最小（Linux exec 即调用者 uid；需受管进程换 uid 机制，设计层 = 专用 uid 登录/setpriv 包装，未核实具体实现）。
3. **B2 衔接与复用**：enforcement-proxy **设计层面可直接复用（未实测）**（纯 stdlib、平台无关）；appcontainer-b2 **不可复用**（Windows 专有）。§8.3/§8.4 不直接适用 Linux 平台，但计费证据仍受官方客户端约束。
4. **成本与风险**：**不能解锁 Windows S-G8**——S-G1/S-G8 判据与 P112/B2 证据链是 Windows 面，CONTRACTS 交付范围仅 `windows/amd64`、Linux 为后续独立目标 ⇒ C 只能作 guard 逻辑与 E2E 流程的对照验证宿主。证据链跨主机（捕获/哈希绑定/传输保真）。VM 维护成本。成本档：**低-中**（仅验证宿主）。最高风险：**证据跨主机等价性误读（Medium+：不得把 VM 证据声称等价 Windows enforcement）**。
5. **可证伪断言**：C-pos：VM 内受管 uid 跑 guard ⇒ 0 rights、nil；C-neg1：root 跑 guard ⇒ 恒拒（`_unix.go` 实读）；C-neg2：给受管 uid group-write ⇒ REFUSED。

## 3 推荐与理由

**主推荐 = A 为主（专用本地账户变体 A1 优先，AppContainer 变体 A2 备选）+ B（受限令牌 B1）承担 host-auth 腿并作后续加固层 + C 仅作 Linux 对照验证宿主。**

理由：① **证据可回访**——A1 的持久主体 SID 进冻结事实后，评审/复核可跨时间重现同一内核判定；B 的 per-run SID 随进程消失，与「每步骤可审计」的产品定位相悖。② **B2 §8.3 是硬证据**——A2 直接继承候选兼容性 High 风险，A1 规避 lowbox 文件能力收缩。③ **认证路径组合最优**——主跑 BYOK secret 腿（在 A1 主体下无额外凭据问题）解锁 S-G8 最小路径，host-auth 腿由 B1 承担（同 profile 登录态自然可用），B 同时构成 A 的对照机制。④ **复用最大**——B2 机器纪律模式与 enforcement-proxy 两个既有资产在 A/B 下均可复用（设计层面，未实测），不新建边界组件。⑤ **fail-closed 对称**——ACL/供给错误在两方向都表现为 guard 拒绝而非放行，安全方向一致。⑥ **C 位格明确**——仅验证宿主，不进主线实现。**最终裁定权在用户，本方案书只提供推荐与风险标注。**

## 4 S-G8 解锁可证伪断言

**判定式**：`S-G8-unlockable := P1 ∧ P2 ∧ P3`
- **P1（enforcement 真实接入落地）**：受管身份/受限令牌机制实现于 guard（`StartManaged` 身份派生 + 观测切换为受管身份），装配路径真实使用。证据锚 = 装配片实施报告 + `internal/guard` 与 `runtime_agent.go:1502/:1505` 注入面 diff + 门禁 + 反例单测。
- **P2（S1 同身份恒拒解除实证）**：以受管身份跑 guard 预检得 0 rights 且返回 nil；Step 6b 通过；真实 dispatch 发生（permit 认领、R 发布、launch-intent→identity）。证据锚 = 复验片证据包；S1 对照件复测摘要仍为 `sha256:3bc7b850…7fe5eb`。
- **P3（七项验收口径可执行且通过）**：P108 §4.3 表逐行（host-auth 可用性、BYOK 禁闭与注入、正向 run 端到端 completed+六事实、三态注入、计量解码、矩阵对照、三负例）。
- **正向证据路径**：Step 6b 通过 → Step 8 引擎 → dispatch → completed → S-G1/S-G8 进入可重评面（重评结论另行裁定；本断言**不宣称已解锁**）。
- **反例（至少 3 个）**：① 守恒反例——给受管主体授予任一 mutation right ⇒ REFUSED、零 dispatch；② 身份回归反例——受管令牌不可派生/不可用 ⇒ 启动与 guard 均拒，**绝不回落操作员令牌**；③ S1 同身份对照反例——同布局以操作员令牌复测 ⇒ 仍 REFUSED 且摘要不变；④ 平台等价反例——C 宿主证据被写作 Windows 面证据 ⇒ 断言整体作废。
- **推翻条件**：受管进程实际以操作员令牌运行；guard 观测仍判定操作员令牌却返回 nil；ACL 供给后 REFUSED 且归因不可复现；Step 6b 通过但七项口径任一不可执行。任一成立 ⇒ 断言推翻、S-G8 维持 blocked。

## 5 S2 实现子片路线图

续 P108 §5（装配→验证→重评），细化为五子片：

| 序 | 子片 | 内容与输入 | 退出判据 | 规模 | §12.1 试点候选逐条标注 |
|---|---|---|---|---|---|
| 1 | `S2-MANAGED-IDENTITY` | 身份/令牌形态落地：`ProcessSpec` 身份描述、Windows 令牌派生（A1/B1）、观测函数受管身份化。输入 = 停点 1 裁定 + ADR-049；注入面锚 `runtime_agent.go:1502/:1505` | guard 双平台测试绿 + 门禁 + 实施报告明写「B 段不解锁 S-G1/S-G8」（ADR-044 附条件 (c) 口径延续） | M | 中等复杂度√、行为变更√、真门禁真审查√、判据落地待定；是否 `[PILOT]` 由用户裁定 |
| 2 | `S2-ACL-PROVISION` | ACL/供给机器纪律：policy 目录 + run root 对受管主体 deny，run-workspace 授权读写；成对 apply/revert + 基线（复用 B2 模式） | 排练通过 + 基线 diff 零差异 + 供给错误注入 ⇒ guard 拒 | S/M | 非实现面；试点待定 |
| 3 | `S2-IDENTITY-EVIDENCE` | 装配侧身份证据与冻结事实：受管身份 SID/kind 进冻结锚（CONTRACTS `:231/:233` 修订，协议先行）、Step 6b 记录、守恒/回归反例单测 | 契约修订获批 + 锚回读重判一致 + 反例全红转绿 | M | 触契约语义（⑦ 档位见 §5.2/§7.5） |
| 4 | `S2-SG8-REVALIDATION` | S-G8 复验：P108 §4.3 七项口径实跑 + §4 三反例。输入 = 1+2+3 | 七项口径证据包 + 三反例 + 包级 ok | M | 判据落地√，试点由用户裁定 |
| 5 | `S2-PRE-REASSESSMENT` | S2 前重评：S-G1/S-G8 重评建议。输入 = 4 | 重评建议（不自行判）+ 门表零改动证明 | S | 评估类，**不可作试点** |

依赖：1 → 2 → 3 → 4 → 5；1 依赖停点 1 裁定；3 的契约修订先行评审（P106 §4.4「协议先行」边界延续）。

## 6 风险清单

| 风险 | 等级 | 归属方向 | 缓解 |
|---|---|---|---|
| 候选兼容性（AppContainer 变体，B2 §8.3） | **High** | A2 / B2 变体 | 主选 A1 专用账户规避 lowbox 收缩；A2 仅备选。**停点 1 裁定前需用户确认** |
| 凭据到达受管身份（host-auth 腿） | **Medium+** | A | 主跑 BYOK secret；host-auth 腿由 B1 承担或一次性交互登录。**停点 1 需用户确认** |
| per-run ACL 供给自动化出错 | **Medium+** | B | 供给失败 ⇒ guard 拒（fail-closed 方向审查）+ 成对纪律自动化。**停点 1 需用户确认** |
| owner 隐式权/受限 SID 压制的内核语义未证 | **Medium+** | B | 真实令牌逐项探测必验，设计不作断言。**停点 1 需用户确认** |
| 令牌生命周期与孤儿进程 | Medium | A/B | Job `KILL_ON_JOB_CLOSE` 既有纪律 + 按主体枚举清理 |
| 证据链跨主机 | Medium | C | 仅验证宿主；禁止等价声称（F17/C 判据） |
| 契约修订蔓延（锚字段/域扩展） | Medium | 子片 3 | 协议先行 + 独立评审 + `schemas/`/fixtures 同步 |
| 回退路径 | Low | 全方向 | 回退 = S1 现拒绝态（安全不降、可用性不变）；ACL 成对 revert |

> 上述 Medium+ 项均为设计阶段无法消除、须用户裁定确认的候选路径风险；故首行标记 `FINDINGS`。

## 7 未决问题（交用户裁定）

1. **方案选型（a）**：是否采纳「A 为主（A1 专用账户优先、A2 AppContainer 备选）+ B1 受限令牌承担 host-auth 腿与加固层 + C 仅验证宿主」？或改选 B 为主（凭据零成本但证据链弱）？
2. **可证伪断言（b）**：§4 判定式 `P1∧P2∧P3` 与三反例口径是否采纳为复验片判据输入？
3. **路线图（c）**：五子片次序/规模/命名是否采纳？子片 1/4 是否以 `[PILOT]` 起跑（§12.1 标准已逐条标注，试点指定权在用户）？
4. **规模与 ⑦ 档位（d）**：子片 1/3 为代码/契约语义片，按预算策略 ⑦ 需 `gpt-5.3-codex`；当前预算是否支持、取常规档还是深度档？
5. **模型与轮次（e）**：主控档位与 ①⑤⑥⑦⑧ 载体、额度（本片为中高风险设计片；子片 1 为底层 spawn/令牌语义，属 §13.1.8 第 1 类触发，建议主控升档并需同轮授权）？
6. **host-auth 凭据到达方式**：一次性交互登录 vs B1 承担 vs 仅 BYOK 先行（解锁 S-G8 的最小路径）？
7. **契约修订范围**：受管身份事实进冻结锚（`CONTRACTS:231/:233` 的域/向量扩法）是否纳入子片 3 的协议先行评审范围？

---

**收尾声明**：本片全程只读——未写文件、未执行任何 git 写操作、未改门表/准则、未新立 ADR、未宣称 S-G8 已解锁；B2 资产复用均为「设计可复用」评估而非「已验证可复用」。以上推荐仅为建议，最终裁定权在用户。

## 8 停点 1 裁定（用户 2026-12-06）

> 性质：用户直接裁定；本片照录，不再自判。裁定原文见 `02-stop1-candidates.md` 与用户停点 1 裁定消息（⑧a 报告 §2 逐条转录）。

- **a 方案选型**：采纳 ① 推荐——A 为主（A1 专用本地账户优先、A2 AppContainer 仅备选）+ B1 受限令牌承担 host-auth 腿与后续加固层 + C 仅作 Linux 对照验证宿主（不得产生 Windows 面 compatible 结论，与 `CONTRACTS.md:228` 的 VM 等价条款一致）。**附加裁定**：解锁 S-G8 的最小路径 = BYOK secret 腿先行（子片 1 在 A1 主体下先落地 BYOK），host-auth 腿随 B1 落地；不选 B 为主（per-run SID 证据不可回访，与产品可审计定位相悖）。
- **b 可证伪断言**：采纳 §4 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 与四反例（守恒 / 身份回归 / S1 同身份对照 / 平台等价）为子片 4 `S2-SG8-REVALIDATION` 的判据输入；「本片不宣称已解锁」口径照录。
- **c 路线图**：采纳五子片次序；子片 1/4 是否 `[PILOT]` 留各子片点名时裁定；§7 第 7 问（契约修订范围）归入子片 3 协议先行评审，本片不再单独裁定。
- **d 规模与 ⑦ 档位**：本片维持 M / Codex 常规档 1+2（§7.5）；子片 1、3 为代码 / 契约语义片 ⇒ ⑦ 保留 `gpt-5.3-codex`（深度档与否留子片起跑按 §7.5 定）。
- **e 模型与轮次**：本片配置（主控 Flash High、①⑤ `deep-reasoner` + V4 Pro 1+1、⑦ 1+2、盲审不抽、⑥ 跳过经 ⑦ 确认）生效不变；子片 1 属底层 spawn / 令牌语义（§13.1.8 第 1 类），其主控升档需子片起跑同轮授权——本次裁定仅作预登记，不构成授权。
- **勘误**：§5 子片 3 的「⑦ 档位见 §7.4」为笔误，已改为「见 docs/DELIVERY_DIRECTIVE.md §5.2/§7.5」（⑦ 档位矩阵在 §5.2、额度在 §7.5；§7.4「一次做对」无档位内容）。
- **锚点校准（③）**：裁定消息引用的 `CONTRACTS.md:229` 实测为 `:228`（同一段落，VM 等价句）；按校准值 `:228` 记录，裁定语义不变。
