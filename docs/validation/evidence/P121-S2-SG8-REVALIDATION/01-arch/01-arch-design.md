DESIGN: FINDINGS

# P121 `S2-SG8-REVALIDATION` · ① 架构方案书：S-G8 复验执行计划（七项口径 / 四反例 / 探针预算 / 环境波及面）

> 角色 = ①（只读载体；本件为唯一写入物）。判据输入 = P114 方案书 §4 + 停点 1 裁定 b（四反例口径，全量执行）+ 用户 2026-12-11 起跑裁定（步骤链 0 → ① → 停点 1 → ②…⑩ 暂存不提交；探针总额 20；⑦ Codex 常规档 1+2；本片不宣称 S-G8 解锁，退出 = 证据包交子片 5 重评建议）。
> 首行标记 `FINDINGS` 的理由：存在设计阶段无法消除、须停点 1 用户裁定的 Medium+ 风险（§6 风险清单 R-1～R-3）。本件只给推荐与风险标注，不自行裁定。

## 1 事实基线（本片实读复核；与起跑判据输入的出入在此校准）

| # | 事实 | 锚（磁盘实测） |
|---|---|---|
| F1 | 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3`；P1 = guard 身份派生 + 观测切换为受管身份、装配路径真实使用；P2 = 受管身份 guard 预检 0 rights 且 nil、Step 6b 通过、真实 dispatch；P3 = P108 §4.3 七项可执行且通过 | P114 方案书 §4；`docs/validation/s2-startup-ruling.md` §2-b/§4 |
| F2 | **生产装配不接身份线**：`AgentRunnerProcessConfig` = {Command, Args, Env, Grace}（无身份字段）；`guard.StartManaged(ctx, guard.ProcessSpec{...})` 字面量含 Command/Args/Dir/Env/Stdout/Stderr/OnSpawn、**无 Identity**（零值 = current）⇒ 生产受管子进程以操作员令牌启动；P115 报告已登记「生产装配仍以 current 调用」 | `internal/adapters/agent_runner_replay_dispatcher.go:41-46`；`internal/adapters/agent_runner_pinned_cli.go:294`；`docs/validation/s2-managed-identity.md:10` |
| F3 | guard 身份机制已落地：`IdentityKind` 闭集 `current/dedicated/restricted/appcontainer`、`ProcessIdentitySpec`、`ProcessSpec.Identity`（零值 = current）；Windows 分支 `IdentityRestricted`/`IdentityDedicated` 与 `managedIdentitySpawnPlan`；派生失败 wrap `ErrSpawnOwnership`、绝不回落 | `internal/guard/process.go:47-68/:131-136`；`internal/guard/process_windows.go:302/:304/:621/:649` |
| F4 | 观测受管身份化已落地：identity-aware 导出入口 = `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（**实读校准**：函数行 `:95`，起跑判据所称 `:89` 落在其文档注释 `:83-:94` 区间）；受管主体校验入口 = `managedAgentPolicyDomainSubjectForIdentity`（`:106` 起，kind 与令牌绑定校验 + 绝不回落，覆盖至 `:260` 区） | `internal/adapters/agent_runner_policy_write_guard_windows.go:81/:95/:106` |
| F5 | P116–P118 ACL 供给机制已入库：`tools/agent-probe/s2-acl/` 四脚本（`apply-policy-acl.ps1` / `revert-policy-acl.ps1` / `Invoke-P116AclRehearsal.ps1` / `p116-acl-lib.ps1`）；提升态 A-neg 反例单测 `TestP116AclRehearsalWindows`；P118 第四次提升双绿（`ok=true`、`guardExit=0`、`passFound=true`、`skipFound=false`、legS/legN `restoral: zero-difference`、`explicitMismatches=0`、`residue=[]`） | `internal/adapters/p116_acl_rehearsal_windows_test.go:145`；`docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/elevated-summary.json`；P115 `a1-elevated/`（`adapters-a1-neg.txt` A-neg 守恒、`guard-dedicated-success.txt`） |
| F6 | S1 对照摘要 = `sha256:3bc7b850…7fe5eb`（name/handle 两形态同摘要；policy 目录与父目录各 5 项 mutation rights）；复跑形态 = P112 C3 guardprobe（`go build` 探针 + 同布局 `<run-root>\agent-runner-policy` 目录，非提升、零网络、零探针） | `docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/00-guard-precheck.txt`；P112 报告 §3 |
| F7 | 七项验收口径 = P108 §4.3 表；P112 实测基线 = ① 通过（`exit=0`、`status=available`、`requestsUsed=1`）；② R-1（四必需键 + 可选键均 `PRESENT=False`）；③–⑦ 结构性未执行（Step 6b 冻结处 REFUSED fail-closed） | `docs/validation/s2-enforcement-hookup.md:70-82`（§4.3）；`docs/validation/s2-sg8-validation.md` §2 |
| F8 | 拒绝链：permit 申领(`:295`) → run-root(`:304`) → replay store(`:309`) → snapshot store(`:325-:327`) → Step 6b 冻结(`:376`) → Step 8 引擎(`:465`)；冻结位于 permit 与引擎之间，拒绝时零启动。装配注入面 = `runtime_agent.go:1502`（`agentRunnerRunRequest`）`:1505`（`chain.AgentRunnerLaunchRequest` 构造） | `internal/console/runtime_agent.go`；P112 §3；P114 F16 |
| F9 | 死代码现场：`identityTestSealDirectory`（文档注释 `:227-:230` + 函数体 `:231-:244`）全包零调用；连带函数 `identityTestSealDirectoryForDedicatedSubject`(:251) / `identityTestSealDirectoryForManagedSubject`(:945) / `identityTestRunICACLS`(:199) / `identityTestCleanupResetACL`(:292) 被多处共用、不得删；常量 `identityTestBuiltinAdministratorsSS`/`identityTestBuiltinSystemSID`(:56-:57) 仍被 `:256-:257`/`:950-:951` 使用 ⇒ 删除后无孤儿符号 | `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go` |
| F10 | 探针与门禁口径：探针预先声明 + 记账（§7.6）；pinned CLI + 显式模型名禁 auto + `--max-ai-credits` 下限 30（P108 §4.2；参数面 `ai_probe_copilot.go:326/:338`）；⑦ M 档 = 1 终审 + 2 复审（§7.5）；身份语义盲审必抽（§7.7）；改动范围声明附固化 hunk + 改前/改后 SHA256（§11.3）；对向 GOOS 复核（§13.1.6） | `docs/DELIVERY_DIRECTIVE.md` 对应节 |

## 2 A · 七项口径逐项执行计划

### 2.1 判定式现状先行判定（供逐项引用，细节见 §2.3）

- **P1**：guard 侧身份派生 + 观测受管身份化 = 已落地（P115，F3/F4）；**装配路径真实使用 = 否**（F2）⇒ P1 不成立。
- **P2**：「guard 预检 0 rights 且 nil」半面 = 可执行（identity-aware 入口 :95 + P115 A1 提升补跑已证 dedicated 派生成功面）；「Step 6b 通过 + 真实 dispatch」半面 = 本片不可达（§2.3）⇒ P2 半面不可执行、整体不可证实。
- **P3**：① 可执行；② R-1 待定；③–⑦ 结构性不可执行（§2.2）⇒ P3 不成立。
- **判定式**：A 分支（零装配改动）下 `S-G8-unlockable` = **false** ⇒ S-G8 维持 blocked，本片不宣称解锁；证据包如实交付子片 5 重评建议。

### 2.2 逐项证据行（环境 / 命令形态 / 实测读数 / 判定）

| # | 环境 | 命令形态 | 实测读数 | 判定 |
|---|---|---|---|---|
| ① host-auth `ai check` | Windows 本机 + 直连（不开代理/不开 VM）；发探针前跑 P112 `00-resume-probe` 同形态预检（pinned CLI 路径、host-auth 凭据、安装源、admin 安装目录、冻结件完整性） | `prfrail.exe ai check --chain <chain.json> --channel agent-runner-cli --copilot "<C:\Program Files\prfrail-copilot\copilot.exe>" --max-requests 1 --out <availability.json> --workspace <ws> --json`（P112 C1 形态；显式模型名、禁 auto） | `exit=0`、`status=available`、`requestsUsed=1`（附 DUR）；`availability.json` + stdout/stderr 落盘 | 四读数全绿 ⇒ 通过（探针 1 次付费）；任一预检失败 ⇒ 探针不发出（0 消耗）、停点 1 报用户 |
| ② secret/BYOK 禁闭与注入 | Windows 本机；BYOK 凭据预检（四必需键 + `COPILOT_PROVIDER_WIRE_API`，P112 C2 同形态，只读、零探针） | 预检照录 P112 `00-byok-credential-recheck.txt` 形态；若停点 1 用户供给凭据 ⇒ `ai check` secret 形态（secretRef+baseUrl、argv 去 `-C`，1 探针） | 默认 = 四键 `PRESENT=False`（R-1 照录）；备选 = 无 `byok_confinement_unproven` + 四键恒定注入 | R-1 ⇒ 不可执行、如实登记（P112 §2：不以可用性替代禁闭结论、不冒充通过）；凭据供给属停点 1 裁定（候选 3） |
| ③ host-auth `prfrail run` 端到端 | 不适用（装配 Step 6b 冻结处 fail-closed，dispatch 不可达，见 §2.3） | 不适用——permit 申领(:295) → Step 6b 冻结(:376) 先于 Step 8 引擎(:465)；装配 :294 零值 Identity ⇒ 观测按 current 令牌判定，受管主体的 ACL deny 对 current 无效 | 预期 = `REFUSED` + 「5 mutation right(s)」诊断（P112 C3 同型）；permit 认领 0、starting marker 不存在（零 dispatch） | **结构性不可执行**（归因 = P112 §3 / P85 T2/F01 / `docs/SECURITY.md` 信任边界 / 本片 F2）；不得以「未执行」冒充「通过」 |
| ④ 三态注入 | 不适用（三态写读面依赖真实 run 的子进程列表工件；无 run ⇒ 无工件） | 不适用（`agent_runner_run.go` 三态写读侧无 run 不产生；P112 C3 未提交 ⇒ 无实测面） | 无工件 | 结构性不可执行（同 ③ 归因；P112 §2 同口径照录） |
| ⑤ 计量可核 | 不适用（无真实 run ⇒ 无 `usage.json` ⇒ 严格解码与 R/C 结算不可执行） | 不适用；`ai check` 的计量件**不替代** run 口径 | 无工件 | 结构性不可执行（同 ③ 归因） |
| ⑥ 矩阵对照 | 不适用（口径 = 「enforcement 矩阵与真实 argv 一致」；真实 argv 仅 dispatch 时产生 ⇒ 无对照对象） | 不适用；窄面替证（P109 装配单测 + `runtime_agent.go:1505` 注入面实读）不满足字面口径 | 无真实 argv 工件 | 结构性不可执行（同 ③ 归因；替证仅登记、不判通过） |
| ⑦ 三负例注入 | 不适用（timeout/外部 stop/日志截断需 run 在飞） | 不适用（KL-4 未观测；替代前提 C6/C7 同未执行 ⇒ 前提不成立） | 无工件 | 结构性不可执行（同 ③ 归因；P112 §2 同口径照录） |

### 2.3 第 ③ 项依存链推演与「真实 dispatch 面是否可达」的显式回答

- 依存链：permit 认领（`runtime_agent.go:295`）→ run-root/replay/snapshot store（`:304/:309/:325-:327`）→ **Step 6b 冻结**（`:376` `agentRunnerFreezeRunPolicy`）→ Step 8 引擎 dispatch（`:465`）。冻结位于 permit 与引擎之间，拒绝时零启动（F8）。
- Step 6b 观测结果推演（生产装配以 current 身份调用的现状）：Windows current 观测面（`managedAgentPolicyDomainWriteProofSlots`）以**操作员令牌**逐项探测；策略目录由装配自身创建（owner = 操作员）⇒ 5 项 mutation rights ⇒ 恒 `REFUSED`。
- **给受管身份供给的 ACL deny 对 current 令牌是否有效**：无效。DACL 按主体 SID 判定——为 dedicated 账户 SID 挂的 deny ACE 不落在操作员令牌的 SID/组集合内，操作员作为 owner 仍持突变权 ⇒ 冻结处仍 REFUSED（fail-closed 方向正确：拒 = 安全，非放行）。
- **显式回答**：**A 分支（零装配改动）真实 dispatch 面本片不可达**。B 分支（停点 1 裁定扩范围、把身份线接入装配注入面 `runtime_agent.go:1502/:1505`）可达，但属新实现面，默认不在本片范围（仅作对照，见 §4.3 与风险 R-1）。

### 2.4 A 分支判定式结论（不自行裁定，仅如实推演）

`S-G8-unlockable := P1 ∧ P2 ∧ P3` = false。推翻条件链现状：推翻条件①「受管进程实际以操作员令牌运行」**不适用**——A 分支下受管进程从不启动（Step 6b 冻结处 REFUSED、零 dispatch），不存在「实际运行」的进程；起作用的不是「推翻」，而是 **P1 的「装配路径真实使用」半面不成立 ⇒ 判定式直接为假**（P115 已登记该接线缺口）。S-G8 维持 blocked；本片结论 = 复验如实记录 + 证据包交子片 5 重评建议。两分支后果见风险 R-1，由停点 1 用户裁定。

## 3 B · 四反例执行计划（全量四条；裁定口径为准，方案书 §4 的「至少 3 个」与路线图「三反例」以停点 1 裁定 b 的四反例为准）

| 反例 | 执行手段（复用既有资产） | 证据固化（§11.3 形态） | 判定口径 |
|---|---|---|---|
| ① 守恒 | 复用 P116/P118 资产：`Invoke-P116AclRehearsal.ps1`（提升、排练纪律 apply→verify→revert→zero-difference）+ `TestP116AclRehearsalWindows`（`p116_acl_rehearsal_windows_test.go:145`，提升态 A-neg；P118 第四次提升双绿基线）+ P115 `a1-elevated/adapters-a1-neg.txt` 同形态复跑。给受管主体授予任一 mutation right ⇒ 受管主体观测 ⇒ REFUSED。**提升腿由用户执行**（P115/P116–P118 先例；主控不可提升） | REFUSED + digest 非空 hunk + `elevated-summary.json`（ok/guardExit/restoral/residue）+ SHA256；「零 dispatch」半面 = permit 认领 0 + marker 不存在（P112 `04-permit-absence-check.txt` 同形态）+ 结构面（:376 冻结先于 :465） | granted≥1 ⇒ REFUSED 且 dispatch=0 ⇒ 守恒成立；REFUSED 归因不可复现 ⇒ 触发推翻条件③ 面、报停点 1。注：本片 dispatch 面本不可达（§2.3），「零 dispatch」以结构面 + 机械核对固化，不虚报为实测 dispatch |
| ② 身份回归 | 复用 P115 测试件：`TestStartManagedDedicatedNeverFallsBackWindows`（`process_identity_windows_test.go:356`，无进程、无 spawn hook）、`TestDeriveManagedIdentityToken*` 失败分支（:602/:626/:658：账户不匹配/凭据不可用/缺失凭据/logon 失败 ⇒ `ErrSpawnOwnership`）、`TestManagedIdentitySpawnPlanKindBasedWindows`（:271，dedicated 零句柄 ⇒ 拒）、seam（`agent_runner_policy_write_guard_seam_windows_test.go:23/:49`，kind 与令牌不一致 ⇒ `ErrManagedAgentPolicyWriteProof`）。B1 失败面/seam 面本机非提升可跑；A1 失败分支随提升腿（用户执行） | `go test -v` PASS hunk（含 skip 分类照录）+ SHA256 | 派生失败 ⇒ 启动与 guard 均拒、spawn hook 零触发、绝不回落操作员令牌 ⇒ 成立；任一回落迹象 ⇒ 报停点 1 |
| ③ S1 同身份对照 | 复刻 P112 C3 guardprobe（`00-guard-precheck.txt` 形态）：Go 探针 + `go build` + 同布局 `<run-root>\agent-runner-policy` 目录由同一用户创建（非提升、零网络、零探针）；name/handle 两形态 | REFUSED + digest hunk + SHA256 | 两形态 REFUSED 且 digest 与 P112 冻结摘要 `sha256:3bc7b850…7fe5eb` 逐字节恒等 ⇒ 对照成立；digest 漂移 ⇒ 冻结锚事实问题、报停点 1（不自行裁定） |
| ④ 平台等价 | 文书核对（只读、零执行、零探针）：本片全部证据件逐件核对平台标注；CI ubuntu 腿仅标 Linux/交叉编译面；C 宿主（Ubuntu VM）本片关闭、无 VM 证据件；口径引 `docs/CONTRACTS.md:228` VM 等价句 + P114 §6「证据跨主机」 | 平台标注核对清单（每证据件 platform 字段 + 结论）+ SHA256 | 任一 Windows 面断言引用了非 Windows 证据 ⇒ 断言整体作废（自毁判定、如实记录）；全绿 ⇒ 成立 |

## 4 C · 探针预算分配计划

### 4.1 口径与记账规则

- 总额 20（用户裁定）；§7.6 = 预先声明 + 记账（次数、付费数、结论）；P108 §4.2 = pinned CLI + 显式模型名禁 auto + `--max-ai-credits` 下限 30。
- 探针 = 真实候选付费调用（premium credit 计量）；guard/ACL 测试、文书核对、单测一律不消耗额度。
- 记账规则：每次探针前后逐次登记 {编号 / 用途 / 命令 / 预检 / 消耗数 / 付费数 / 剩额 / 结论}，落 `probe-ledger`（P112 `02-win/02-probe-ledger-resume.md` 同形态）；剩额 = 20 − 已消耗，逐次更新。
- **超 20 处置**：任一分支预算超 20 ⇒ 显式标出「须报用户追加」，不得切片内自行追加（§7.6）。

### 4.2 A 分支预算（默认：零装配改动、按现状复验）

| 用途 | 计划 | 重试缓冲 | 备注 |
|---|---|---|---|
| ① host-auth `ai check` | 1 | ≤ 2（失败先归因再重发，不自动连续重发） | 预检绿才发出；预检失败 = 0 消耗 |
| ② secret/BYOK | 0（R-1 预检）；停点 1 用户供给凭据 ⇒ 1 | 0 | 凭据供给 = 停点 1 裁定（候选 3） |
| ③–⑦ | 0 | 0 | 结构性不可执行（§2.2） |
| 反例 ①–④ | 0 | 0 | 本地测试 / 文书核对，无真实候选调用 |
| **合计** | **1（默认）～ 4（含 BYOK + 重试）** | — | 额度 20 充足；本分支不可能超 20 |

### 4.3 B 分支预算（仅对照；停点 1 裁定扩范围接装配身份线——默认**不在**本片范围）

| 用途 | 计划 | 备注 |
|---|---|---|
| ① / ② | 1 / 0–1 | 同 A 分支 |
| ③ 正向 run | 1 | 首个真实 run（③④⑤⑥ 尽量并入同批 run） |
| ④ 三态 | ≤ 2 | 缺失/非空 随 run 分批；空 = 无子进程结构面 |
| ⑤ 计量 / ⑥ 矩阵 | 0（随 ③ 的 usage.json 与真实 argv） | 不额外消耗 |
| ⑦ 三负例 | 3 | timeout / 外部 stop / 日志截断各 1 |
| 重试缓冲 | 2–4 | 失败先归因 |
| **合计** | **≈ 8–12，上界 ≈ 14 ≤ 20** | 若超 20 ⇒ 显式标出「须报用户追加」；且扩范围本身需重估规模/风险/⑦ 档位（风险 R-1） |

## 5 D · 环境与波及面

### 5.1 环境

- Windows 本机为主；Go 1.22 工具链（与 CI 对齐）；不开 Ubuntu VM；不开网络代理。
- 前置预检先行（`03-precheck` 形态，P115/P116 先例）：pinned CLI、host-auth 凭据、BYOK 键、安装源与目录、冻结件完整性、目标账户存在性，逐项落盘后再进入执行面。

### 5.2 机器状态改动与提升腿

- ACL apply/revert 一律成对 + 排练（P116 纪律）；专用账户创建/删除成对、缺席即 `t.Skip`（P115 R3 口径）。
- **提升腿由用户执行**（P115/P116–P118 先例；主控不可提升）：反例① 排练/A-neg 重跑、反例② A1 失败分支、任何 apply/revert 提升面。命令包（`run-elevated.ps1` 形态）预先备好并附预期读数，用户一次执行、输出回传固化；用户不可用 ⇒ 该腿如实标「待执行」、不虚报（风险 R-2）。

### 5.3 VM 与代理

- Ubuntu VM 不开：C 对照由 CI ubuntu 腿（提交后产生）+ 反例④ 平台等价文书核对覆盖；本片执行期不产生 VM 证据。
- 不开网络代理：真实候选 API 直连不可达 ⇒ 探针不发出（0 消耗）、停点 1 报用户裁定（风险 R-3；候选 2）。

### 5.4 死代码删除实现面（交 ② 执行）

- 对象：仅 `identityTestSealDirectory`（`internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go` 文档注释 `:227-:230` + 函数体 `:231-:244`）+ 相邻 1 个空行；连带函数四件不得删（F9）；常量无孤儿（F9）。
- 删除后：`gofmt -l` 空、`go build ./...`、`go vet ./...`、`go test ./...` 全绿（含 windows 标签包）。
- 改动范围声明附 §11.3 审计证据形态：固化 hunk（改前文本 + 改后文本 + 统一差异）+ 改前/改后 SHA256。
- 该文件为 `_windows_test.go`：对向 GOOS 不编译 ⇒ 按 §13.1.6 执行一次 `GOOS=linux go vet ./...`（编译面）证明零波及。

### 5.5 波及面闭集

- `internal/` 仅 §5.4 一处删除（`_windows_test.go`）；证据件落 `docs/validation/evidence/P121-S2-SG8-REVALIDATION/`（MANIFEST + SHA256SUMS + artifacts 围栏同轮补行，§13.1.12）；临时件 `tmp/P121-S2-SG8-REVALIDATION/`（⑧a 迁移、⑧c 清零）。
- 零改动：`docs/CONTRACTS{,_EN}.md`、`schemas/`、`tools/gates/**`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/validation/s1-exit{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`、`internal/console/`、`internal/guard/`（除 §5.4 外零 diff）。

## 6 风险清单（Medium+）

| 编号 | 等级 | 描述 | 缓解 | 交停点 1 |
|---|---|---|---|---|
| R-1 | **High** | 真实 dispatch 面不可达 ⇒ P2 半面不可执行 ⇒ 判定链：P1「装配真实使用」半面为假 ⇒ `S-G8-unlockable` = false。推翻条件①「受管进程实际以操作员令牌运行」不适用（无运行进程），本质 = 接线不完整（P115 已登记），非反例命中。**两分支后果**：**A**（推荐）= 断言如实记录「不可解锁」、S-G8 维持 blocked、证据包（① 可用性 + 四反例 + 死代码删除 + ③–⑦ 逐项结构性归因）如实交付子片 5 重评建议；**B** = 用户裁定扩范围（把身份线接入装配注入面 :1502/:1505）⇒ 新实现面，须重估规模（M→L 风险）、⑦ 档位（触身份/句柄语义 ⇒ 深度档候选）、探针面（③–⑦ 可达）与轮次 | A 分支结论推演见 §2.3/§2.4；证据面全按现状如实记录、不粉饰 | **是**（分支选择） |
| R-2 | Medium | 提升腿依赖用户执行的时间窗口：反例① 排练/A-neg、反例② A1 失败分支需提升执行；用户不可用 ⇒ 该腿挂起，影响本片全量口径 | 非提升面（反例③、B1 失败面、seam、死代码删除、文书核对）先行；提升腿命令包预先备好、用户一次执行；缺席如实标「待执行」不虚报 | **是**（执行窗口/执行人确认） |
| R-3 | Medium | 探针直连不可达（不开代理、不开 VM）：①（② 若供给）无法发出 ⇒ 七项中唯一可执行项落空 | 步骤 0 预检先于探针（连通性预检，P112 `00-resume-probe` 同形态）；不可达 ⇒ 探针 0、如实登记、停点 1 报用户（等网络/授权代理/豁免该项） | **是**（处置方式） |
| R-4 | Medium | BYOK R-1 持续：② 不可执行与 P112 同态 | 如实登记 R-1，不以可用性替代禁闭；停点 1 问用户是否供给凭据（0→1 探针） | 是（候选 3） |
| R-5 | Low | S1 对照摘要漂移（反例③ digest ≠ `3bc7b850…`）⇒ 冻结锚事实问题 | 逐字节比对 + 漂移即报停点 1（事实问题不自行裁定） | 仅漂移发生时 |

## 7 停点 1 候选问题（交用户裁定；本件不自行裁定）

1. **A/B 分支**：采纳 A（判定式 false、S-G8 维持 blocked、证据包如实交付）或 B（扩范围接装配身份线 ⇒ 重估规模/风险/⑦ 档位与轮次）？
2. **探针直连不可达处置**：等网络 / 授权临时代理 / 豁免 ① 项？
3. **BYOK 凭据**：是否供给（② 0 → 1 探针）？不供给则 ② 维持 R-1 如实登记。
4. **提升腿执行窗口**：反例①/② 提升面的执行人与时间窗口确认。

**推荐**（不自行裁定）：采纳 A 分支——本片按现状完成「① 可用性实跑 + 四反例全量 + 死代码删除 + ③–⑦ 结构性归因」，判定式结论 = 不可解锁、S-G8 维持 blocked，证据包交子片 5 重评；B 分支的装配身份接线作为独立新切片另案评估。

## 8 收尾声明

- 本件为 ① 唯一写入物；未改仓库任何其它文件、未执行任何 git 写操作、未改门表/准则/契约/schema。
- 本片不宣称 S-G8 解锁；退出 = 证据包交子片 5 `S2-PRE-REASSESSMENT` 重评建议。
- 编码收尾：本件 UTF-8 with BOM + LF（按 `docs/CODING_CONVENTIONS.md`）。
