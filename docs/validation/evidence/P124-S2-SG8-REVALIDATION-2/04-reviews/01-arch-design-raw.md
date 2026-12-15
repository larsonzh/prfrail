DESIGN: FINDINGS

# P124 `S2-SG8-REVALIDATION-2` · ① 复验方案书（只读 · 中文）

## 1 事实基线（本片实读，磁盘为准）

| # | 事实 | 锚（实测/校准） |
|---|---|---|
| F1 | P123 已接通 P1 装配半面：`AgentRunnerCLIOptions.Identity`→`AgentRunnerProcessConfig.Identity`→`chain.AgentRunnerLaunchRequest.Identity`→`ProcessSpec.Identity`，每跳深拷贝 | `runtime_agent.go:71`（:1504 注释/:1507 深拷贝/:1536 run 请求，P114 :1502/:1505 附近）、`agent_runner_replay_dispatcher.go:50/:56/:222`、`internal/chain/agent_runner_launcher.go:42`、`agent_runner_pinned_cli.go:294/:306` |
| F2 | 生产 `prfrail run` 无身份选择面：`AgentRunnerCLIOptions{}` 未设 `Identity`、无 CLI 旗标，零值=current | `internal/console/cli.go:721-:740`（字段 Executable/Version/VersionArgs/RunArgs/EnvAllow/Timeout/MaxLogBytes，无 Identity） |
| F3 | Step 6b 仍 current-only：freeze（:380 调用）先于 Step 8 引擎（:469 注释）；`observeDomain`(:768) 调 `adapters.VerifyManagedAgentCannotWritePolicyDomainHandles`（current 形态），缝 :986、调用点 :1017/:1020 | `runtime_agent.go:372-:380/:469`；`agent_runner_policy.go:331/:768/:986` |
| F4 | 身份感知入口 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（spec/token 绑定、kind 与令牌不一致即拒）**无生产调用方**：全仓 grep 14 命中 = 定义(:95)、内部(:81)与注释 + 两测试件 | `agent_runner_policy_write_guard_windows.go:81/:95`；`agent_runner_policy_write_guard_identity_windows_test.go`、`p116_acl_rehearsal_windows_test.go` |
| F5 | Windows 双平台「受管身份+真实 dispatch」结构性不可达：`RecordRequest` 先拒耐久门；Windows=unproven、Unix=proven；c6slot 激活不改耐久 | `agent_runner_replay_store.go:376-:381`；`_windows.go:5-6`、`_unix.go`；`agent_runner_replay_store_c6_windows_test.go:1248/:1250` |
| F6 | Linux 非 current 一律拒绝（与 Windows 共用同一判据助手，不漂移） | `internal/guard/process_linux.go:62-:69` |
| F7 | 契约边界：身份观测域 `:1` 仅声明、四槽域 `:2` 执行；「其接入冻结锚装配与复验由后续子片协议先行定义，当前生产封存与复验仅按四槽域执行」 | `docs/CONTRACTS.md:230-:231` |
| F8 | 判据输入：判定式 `S-G8-unlockable := P1∧P2∧P3`（:64）+四反例+四推翻条件；P121 七项四列/四反例/ce3 根因；P122 重评建议；P123 R-1…R-9（R-5 = Step 6b 仍 current 观测） | P114 `01-arch-design.md:64/:120`；`docs/validation/s2-sg8-revalidation.md`；`s2-assembly-identity-wiring.md` |
| F9 | 测试与脚本资产：`TestP116AclRehearsalWindows`（真实 dedicated token + apply/ACCEPT/REFUSE/revert；非提升/无 LSA SKIP）;s2-acl 四脚本 | `p116_acl_rehearsal_windows_test.go:143/:145`；`tools/agent-probe/s2-acl/{apply-policy-acl,revert-policy-acl,p116-acl-lib}.ps1`+`Invoke-P116AclRehearsal.ps1` |
| F10 | **主控初判逐项复核 = 与磁盘一致**（透传管道/无选择面/Step 6b current/双平台不可达/无生产调用方，F1–F9 全印证） | — |

## 2 停点候选 a：P2/P3 执行途径（推荐+风险，不自行裁定）

| 候选 | 内容与规模 | 与零契约边界 | 风险 | 推荐 |
|---|---|---|---|---|
| a1 现状复验（P121 A 分支口径） | ① ai check+预检+四反例+③–⑦ 结构性归因；零实现 | 不冲突 | P2 必 false（F3+F5+F6）；无新解锁进展 | ✅ 推荐为基线 |
| a2 仅补生产选择面 | `cli.go` 加旗标/配置设 `Identity`（预计 `internal/console` 一处+测试）；不触 Step 6b | 不冲突；但推翻 P123 R-2「不加 CLI 旗标」裁定，需重新裁定 | 受管身份 run 仍在 Step 6b 被 current 观测拒绝 ⇒ P2 不前进；且 Windows dispatch 仍被耐久门挡 | ⚠️ 用户要真实选择面时可选 |
| a3 选择面+Step 6b 身份感知 | 装配期派生令牌+`observeDomain` 身份化（console+adapters），另需契约协议先行+durability 升级 | **冲突**：CONTRACTS:231 明写后续子片协议先行；本片零契约硬边界 | 高；即便全做，Windows `RecordRequest` 仍拒 ⇒ 仍零 dispatch | ❌ 本片不推荐；建议另立协议先行子片 |
| a4 测试与实验面驱动 | 实跑 P116 排练（提升腿）+P115/P123 身份测试面+钉住「observeDomain 若接身份感知入口的判定面」；零生产改动 | 不冲突 | 低；非 Step 6b 通过，仅证据补强 | ✅ 推荐（与 a1 组合） |

**推荐组合 = a1+a4**；a2 仅在用户坚持生产选择面时追加（本片内可行）；a3 不推荐本片内做。

## 3 停点候选 b：七项口径逐项执行计划（四列）

| 环境 | 命令形态 | 预期/实测读数 | 判定 |
|---|---|---|---|
| ① Windows 本机直连（不开 VM/代理）；预检五件先行 | `prfrail-p124.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json`（显式模型、禁 auto） | EXIT=0、ok=true、status=available、requestsUsed=1（实测回填） | **通过**（探针 1，剩 19） |
| ② Windows 本机、零探针 | `[Environment]::GetEnvironmentVariable(<KEY>,'Process')`×四键 + `cmdkey /list` | PRESENT=False、ProofRail 目标 0（实测回填） | **R-1 不可执行**（不以可用性替代禁闭） |
| ③ host-auth `prfrail run` E2E | 不适用（不提交 run） | 结构性不可执行：Step 6b freeze（:380）fail-closed 先于引擎（:469）；observeDomain 仍 current（F3）；生产零选择面（F2）；即便接线，Windows RecordRequest 耐久门先拒（F5） | **结构性不可执行（fail-closed）**，不写作通过 |
| ④ 三态注入 | 不适用 | 无 run 无产物 | 结构性不可执行（同③） |
| ⑤ 计量可核 | 不适用 | 无 usage.json | 结构性不可执行（同③） |
| ⑥ 矩阵对照 | 不适用 | 无真实 argv（P109 单测只登记） | 结构性不可执行（同③） |
| ⑦ 负例三例 | 不适用 | 需在途 run | 结构性不可执行（同③） |

未执行项全部写结构性归因，不得以未执行冒充通过。

## 4 四反例全量计划

- **① 守恒**：提升腿 `TestP116AclRehearsalWindows`（真实 dedicated + ACL apply/ACCEPT/REFUSE/revert、成对残留零）；判据 = elevated-summary `ok=true`、exit 0/0、`pfrail_t_` 与凭据残留 0；非提升 SKIP 照录并转提升包。
- **② 身份回归**：非提升 P115 身份测试 + P123 T-L1/T-L2（限定账户 `p123-probe\qualified` 双平台确定性拒绝）；提升 A1 双腿（派生 SID==账户 SID 成功面 + 守恒拒绝面）；派生失败即拒绝、绝不回落操作员令牌。
- **③ S1 同身份对照**：name/handle 两形态 REFUSED、各 5 项 mutation rights；**显式标注：跨实例摘要逐字节恒等结构性不可行（观测行含对象 FileID，P121 ce3-03 权威根因）⇒ 本片判据 =「同实例确定性 + 拒因恒同」**；P112 冻结值 `sha256:3bc7b850…` 仅历史记录、不作跨实例等值断言。
- **④ 平台等价**：全部证据 Windows 本机面；Linux 仅 GOOS=linux vet/build 编译面，执行面由 CI ubuntu 腿（提交后）补证；不得作 Windows 面等价声称。

## 5 停点候选 c：探针预算（总额 20）

① ai check=1（付费 1→剩 19）；② BYOK=0；③–⑦=0；预检=0（本地只读）；重试缓冲=1（仅网络抖动、登记后使用、不自动重试）；余 18 预留。超过 20 停止并报用户追加。

## 6 停点候选 d：环境、提升腿与波及面

- Windows 本机、不开 VM/代理；连通性预检先行（处置优先级：等网络 > 临时代理默认不开 > 豁免 ①，P121 同口径）。
- 提升腿：命令包一次回传（s2-acl 四脚本 + `TestP116AclRehearsalWindows` + A1 双腿 + guard-a1），判据同反例①；成对 apply/revert、残留零；用户本人执行、窗口=切片执行期。
- **零改动清单**：准则 v1.96、`CONTRACTS{,_EN}`、`schemas/`、契约 fixtures、门表 `s1-exit{,_EN}`、`SECURITY.md`、README、CHECKLIST_v104 及更早、P112–P123 报告与证据包、ADR_REGISTER、`tools/gates/`、`go.mod`、sessbridge 仓库；零 S-G 断言改写。Go 实现仅当停点 1 裁定含生产选择面（预计 `internal/console` 一处）。

## 7 风险清单（Medium+ 与停止条件 ① 关系）

| 风险 | 等级 | 说明/缓解 |
|---|---|---|
| R-1 P2 双平台结构性不可达 | **Medium+** | F3+F5+F6 ⇒ 判定式本片必 false；须停点 1 确认按现状复验口径 |
| R-2 a3 触契约先行冲突 | **Medium+** | 本片内实现即越界（CONTRACTS:231）；不选 a3 或另立子片 |
| R-3 durability 升级属协议先行类 | **Medium+** | 本片不得动（CONTRACTS 发布耐久条款+C6 路径） |
| R-4 提升腿依赖用户执行 | Medium | 窗口错失则反例①降级非提升面 |
| R-5 反例③ 跨实例等值结构性不可行 | Medium | 须停点确认「同实例确定性+拒因恒同」口径（P121 延续） |
| R-6 探针连通性不可达 | Medium | 预检先行处置，不可达即停报 |

停止条件 ①（受管进程仍用操作员令牌）：本片零 dispatch 无实测面；若停点裁定 a2/a3 引入实现，任何受管进程以操作员令牌启动即停报用户。

## 8 停点候选 e：试点与模型轮次（只确认）

- ADR-051 双轨①（准则 §12.2 记录：P109 试点五项全达标 ⇒ 准则视为通过试点、顺延序列终结）⇒ 本片**非试点、无顺延、不声明试点指标**。
- 模型轮次照起跑：主控 Flash Max 全程一档；①⑤ V4 Pro 1+1；⑥ MAI ≤3；⑦ Sol Max 1+3 + Neon 交叉 1（深水组合触发由起跑已授）；盲审 1；GLM ×3；③/⑧ 实派；探针 20。**只确认，不升档、不加轮。**

## 9 收尾声明

本方案书全程只读：未写任何文件、未执行 git 写操作、不 commit/push；本片不宣称 S-G8 解锁（结论交 S2 前重评）。首行 `FINDINGS` 理由 = R-1/R-2/R-3 为设计阶段无法消除、须停点 1 用户裁定的 Medium+ 风险；以上推荐仅为建议，采纳权在用户。