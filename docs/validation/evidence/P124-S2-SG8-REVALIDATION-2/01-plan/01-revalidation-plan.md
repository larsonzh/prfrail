DESIGN: FINDINGS

# P124 `S2-SG8-REVALIDATION-2` · ① 复验方案书（只读 · 中文）

> 角色 = ①（deep-reasoner / `DeepSeek V4 Pro (deepseek)`）。首行 `FINDINGS` 理由 = 存在设计阶段无法消除、须停点 1 用户裁定的 Medium+ 结构风险（§7 R-1…R-3）。本件只给推荐与风险标注，不自行裁定。以下行号均为本片实读校准值（P123 落盘后相对 P121 有漂移，已在 F3 注明）。

## 1 事实基线（本片实读，磁盘为准）

| # | 事实 | 锚（实测/校准） |
|---|---|---|
| F1 | P123 已接通 P1 装配半面：`AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `ProcessSpec.Identity`，每跳深拷贝 | `runtime_agent.go:71`（字段）/`:1522`（(A′) 请求 helper）/`:1660`（process config；⑤ r2 校准 `:1661`→`:1660`）；`agent_runner_replay_dispatcher.go:50/:56/:212/:222`；`chain/agent_runner_launcher.go:42`；`agent_runner_pinned_cli.go:294/:306` |
| F2 | 生产 `prfrail run` 无身份选择面：`AgentRunnerCLIOptions{}` 未设 `Identity`、无 CLI 旗标，零值 = current | `internal/console/cli.go:721-:740`（字段 Executable/Version/VersionArgs/RunArgs/EnvAllow/Timeout/MaxLogBytes，无 Identity） |
| F3 | Step 6b 仍 current-only：freeze 先于 Step 8 引擎；`observeDomain` 调 current 形态 wrapper（身份感知入口无生产调用方） | `runtime_agent.go:380`（Step 6b 调用）、`:499`（Step 8 `chain.New`）；`agent_runner_policy.go:331/:768/:775/:986/:987/:1017/:1020`（校准：P121 所记 `:376/:465` 在 P123 落盘后漂移为 `:380/:499`） |
| F4 | 身份感知入口 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（spec/token 绑定、kind 与令牌不一致即拒）**无生产调用方**：全仓命中仅定义/内部 helper/注释与两测试件 | `agent_runner_policy_write_guard_windows.go:81/:95/:106`；`agent_runner_policy_write_guard_identity_windows_test.go`、`p116_acl_rehearsal_windows_test.go:145` |
| F5 | Windows「受管身份 + 真实 dispatch」结构性不可达：`RecordRequest` 先拒耐久门；Windows = unproven、Unix = proven；c6slot 激活不改耐久 | `agent_runner_replay_store.go:382/:386-:387`；`agent_runner_replay_store_windows.go:5-8`；`agent_runner_replay_store_unix.go:7-14`；`agent_runner_replay_store_c6_windows_test.go:1250`（`TestC6GateActivationKeepsDurabilityUnproven`） |
| F6 | Linux 非 current 一律拒绝（与 Windows 共用判据、无漂移） | `internal/guard/process_linux.go:63-:69` |
| F7 | 契约边界：身份观测域 `:1` 仅声明、四槽域 `:2` 执行；「其接入冻结锚装配与复验由后续子片协议先行定义，当前生产封存与复验仅按四槽域执行」 | `docs/CONTRACTS.md:231` |
| F8 | 判据输入：判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` + 四反例 + 四推翻条件；P121 七项四列/四反例/ce3 根因；P122 重评建议；P123 R-5 = Step 6b 仍 current 观测 | P114 `01-arch-design.md:64/:69/:120`；`docs/validation/s2-sg8-revalidation.md`；`docs/validation/s2-assembly-identity-wiring.md` |
| F9 | 测试与脚本资产：`TestP116AclRehearsalWindows`（真实 dedicated token + apply/ACCEPT/REFUSE/revert；非提升/无 LSA SKIP）；s2-acl 四脚本 | `p116_acl_rehearsal_windows_test.go:145`；`tools/agent-probe/s2-acl/{apply-policy-acl,revert-policy-acl,p116-acl-lib}.ps1` + `Invoke-P116AclRehearsal.ps1` |
| F10 | 主控初判逐项复核 = 与磁盘一致（透传管道 / 无选择面 / Step 6b current / 双平台不可达 / 无生产调用方） | F1–F9 全印证 |

## 2 停点候选 a：P2/P3 执行途径（推荐 + 风险，不自行裁定）

| 候选 | 内容与规模 | 与零契约边界 | 风险 | 推荐 |
|---|---|---|---|---|
| a1 现状复验（P121 A 分支口径） | 预检 + ① `ai check` + 四反例 + ③–⑦ 结构性归因；零生产实现 | 不冲突 | P2 必 false（F3 + F5 + F6）；无新解锁进展 | ✅ 推荐为基线 |
| a2 仅补生产选择面 | `cli.go` 加旗标/配置设 `Identity`（预计 `internal/console` 一处 + 测试）；不触 Step 6b | 不冲突；但推翻 P123 R-2「不加 CLI 旗标」裁定，须重新裁定 | 受管身份 run 仍在 Step 6b 被 current 观测拒绝 ⇒ P2 不前进；Windows dispatch 仍被耐久门挡 | ⚠️ 用户坚持生产选择面时可选（不能推进 P2） |
| a3 选择面 + Step 6b 身份感知 | 装配期派生令牌 + `observeDomain` 身份化（console + adapters），另需契约协议先行 + durability 升级 | **冲突**：`CONTRACTS.md:231` 明写后续子片协议先行；本片零契约硬边界 | 高；即便全做，Windows `RecordRequest` 仍拒 ⇒ 仍零 dispatch | ❌ 本片不推荐；建议另立协议先行子片 |
| a4 测试与实验面驱动 | 实跑 P116 排练（提升腿）+ P115/P123 身份测试面 + 钉住 `observeDomain` 若接身份感知入口的判定面；零生产改动 | 不冲突 | 低；非 Step 6b 通过，仅证据补强；不得把测试缝产物冒充 P2 | ✅ 推荐（与 a1 组合） |

**推荐组合 = a1 + a4**；a2 仅在用户坚持生产选择面时追加（本片内可行但 P2 仍不可达）；a3 不推荐本片内做（若要推进，应另立「身份观测域接入 + durability」协议先行子片）。

## 3 停点候选 b：七项口径逐项执行计划（四列）

| 环境 | 命令形态 | 预期/实测读数 | 判定 |
|---|---|---|---|
| ① Windows 本机直连（不开 VM/代理）；预检五件先行（pinned CLI、host-auth 凭据、安装源、admin 安装目录、连通性） | `prfrail-p124.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json`（显式模型 `gpt-6-luna`，禁 auto） | EXIT=0、ok=true、status=available、requestsUsed=1（实测回填） | **通过**（探针 1，剩 19）；预检失败 = 0 消耗、停点报用户 |
| ② Windows 本机、零探针 | `[Environment]::GetEnvironmentVariable(<KEY>,'Process')`×五键 + `cmdkey /list` | PRESENT=False、ProofRail 目标 0（实测回填） | **R-1 不可执行**（如实登记；不以可用性替代禁闭） |
| ③ host-auth `prfrail run` 端到端 | 不适用（不提交 run） | 结构性不可执行：Step 6b freeze（`runtime_agent.go:380`）先于引擎（`:499`）；`observeDomain` 仍 current（F3）；生产零选择面（F2）；即便接线，Windows `RecordRequest` 耐久门先拒（F5） | **结构性不可执行（fail-closed）**，不写作通过 |
| ④ 三态注入 | 不适用 | 无 run 即无子进程产物 | 结构性不可执行（同 ③ 归因） |
| ⑤ 计量可核 | 不适用 | 无 `usage.json`；`ai check` 计量件不替代 run 级契约 | 结构性不可执行（同 ③ 归因） |
| ⑥ 矩阵对照 | 不适用 | 无真实 argv；窄替代（P109 装配单测 + 注入面实读）只登记、不判通过 | 结构性不可执行（同 ③ 归因） |
| ⑦ 负例三例 | 不适用 | 需在途 run；KL-4 未观测、替代前提不成立 | 结构性不可执行（同 ③ 归因） |

> 未执行项全部写结构性归因，不得以未执行冒充通过；③–⑦ 不写作 PASS。

## 4 四反例全量计划（不取下限，四条全量）

- **① 守恒**：提升腿 `TestP116AclRehearsalWindows`（真实 dedicated + ACL apply/ACCEPT/REFUSE/revert、成对残留零）；判据 = elevated-summary `ok=true`、exit 0/0、`pfrail_t_` 与凭据残留 0；非提升 SKIP 照录并转提升包。「零 dispatch」以结构面（`:380` 冻结先于 `:499` 引擎、未提交 run / permit 认领 0）固化，不虚报为实测 dispatch。
- **② 身份回归**：非提升 P115 身份测试 + P123 T-L1/T-L2（限定账户 `p123-probe\qualified` 双平台确定性拒绝）；提升 A1 双腿（派生 SID == 账户 SID 成功面 + 守恒拒绝面）；派生失败即拒绝、绝不回落操作员令牌。
- **③ S1 同身份对照**：name/handle 两形态 REFUSED、各 5 项 mutation rights；**显式标注：跨实例摘要逐字节恒等结构性不可行（观测行含对象 FileID，P121 ce3-03 权威根因）⇒ 本片判据 =「同实例确定性 + 拒因恒同」**；P112 冻结值 `sha256:3bc7b850…` 仅历史记录、不作跨实例等值断言；候选议题③ 沿用。
- **④ 平台等价**：全部证据 Windows 本机面；Linux 仅 `GOOS=linux` vet/build 编译面，执行面由 CI ubuntu 腿（提交后）补证；不得作 Windows 面等价声称；C 宿主证据为零。

## 5 停点候选 c：探针预算分配（总额 20，逐项分配）

| 用途 | 计划 | 重试缓冲 | 说明 |
|---|---|---|---|
| ① host-auth `ai check` | 1 | 1（仅网络抖动且登记后使用，不自动重试） | 预检绿才发出；预检失败 = 0 消耗 |
| ② secret/BYOK | 0 | 0（若停点 1 裁定供给凭据 ⇒ 1） | 默认 R-1 precheck，零探针 |
| ③–⑦ | 0 | 0 | 结构性不可执行 |
| 四反例 | 0 | 0 | 本地测试 / 文书核对，无真实候选调用 |
| **合计** | **1** | — | 剩余 19 不被自行动用；超 20 即停报追加 |

## 6 停点候选 d：环境、提升腿与波及面

- **环境**：Windows 本机、Go 1.22 工具链（与 CI 对齐）、不开 Ubuntu VM、不开网络代理；连通性预检先行；处置优先级 = 等网络 > 临时代理默认不开 > 豁免 ①（不可达即停报用户）。
- **提升腿**：命令包一次回传（s2-acl 四脚本 + `TestP116AclRehearsalWindows` + A1 双腿 + guard-a1），判据同反例①；成对 apply/revert、残留零；用户本人执行、窗口 = 切片执行期；缺席如实标「待执行」不虚报。
- **机器状态**：ACL apply/revert 一律成对 + 排练（P116 纪律）；专用账户创建/删除成对、缺席即 SKIP（P115 R3 口径）。
- **波及面（a1 + a4 推荐下）**：报告对 `docs/validation/s2-sg8-revalidation-2{,_EN}.md`；证据包 `docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/`（MANIFEST + SHA256SUMS 同轮）；台账 P124 段；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P124 条目；`tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。若停点裁定含生产选择面，才加 `internal/console` 或 adapters 一处 Go 实现（须同步测试与 §11.3 hunk + SHA256）。
- **零改动清单**：准则 v1.96、`docs/CONTRACTS{,_EN}.md`、`schemas/`、契约 fixtures、门表 `docs/validation/s1-exit{,_EN}.md`、`docs/SECURITY.md`、`README.md`、CHECKLIST_v104 及更早、P112–P123 报告与证据包、`docs/ADR_REGISTER{,_EN}.md`、`tools/gates/**`、`go.mod`、sessbridge 仓库；零 S-G 断言改写。

## 7 风险清单（Medium+ 与停止条件 ① 关系）

| 风险 | 等级 | 说明 / 缓解 |
|---|---|---|
| R-1 P2 双平台结构性不可达 | **Medium+** | F3 + F5 + F6 ⇒ 判定式本片必 false；须停点 1 确认按现状复验口径 |
| R-2 a3 触契约先行冲突 | **Medium+** | 本片内实现即越界（`CONTRACTS.md:231`）；不选 a3 或另立子片 |
| R-3 durability 升级属协议先行类 | **Medium+** | 本片不得动（CONTRACTS 发布耐久条款 + C6 路径） |
| R-4 提升腿依赖用户执行 | Medium | 窗口错失则反例①降级非提升面，如实登记 |
| R-5 反例③ 跨实例等值结构性不可行 | Medium | 须停点确认「同实例确定性 + 拒因恒同」口径（P121 延续） |
| R-6 探针连通性不可达 | Medium | 预检先行处置，不可达即停报 |

- 停止条件 ①「方案书出现 Medium+ 设计风险或与准则/契约冲突」：本方案书 **命中**（R-1…R-3 为 Medium+ 结构风险，且 a3 与契约边界冲突）⇒ 停下报用户，本件**不自行推进**；采纳权在用户（停点 1）。
- 推翻条件相关性：受管进程仍用操作员令牌：本片零 dispatch 无实测面；若停点裁定 a2/a3 引入实现，任何受管进程以操作员令牌启动即停报用户。

## 8 停点候选 e：试点与模型轮次（只确认，不升档）

- ADR-051 双轨①（准则 §12.2 记录：P109 试点五项全达标 ⇒ 准则视为通过试点、顺延序列终结）⇒ 本片**非试点、无顺延、不声明试点指标**。
- 模型轮次照起跑：主控 `DeepSeek V4.1 Flash (deepseek)` Max 全程一档；①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1；⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3；⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1+3 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合触发已由起跑同轮授权）；盲审 1；GLM ×3；③ 实派 ≥1（G7-g）；⑧ 实派；探针 20。**只确认，不升档、不加轮。**

## 9 停点 1 五项候选摘要（逐项给推荐与风险，不得自行决定）

- **a P2/P3 执行途径**：推荐 **a1 + a4（现状复验 + 测试/实验面证据补强，零生产实现）**；风险 = R-1（P2 必 false）、R-2（a3 契约冲突）、R-3（durability 需协议先行）；a2 可选但不推进 P2，a3 本片不推荐。
- **b 七项口径逐项计划 + 四反例全量**：推荐照 §3 / §4 全采（③–⑦ 结构性归因，不写作通过；四反例全量，反例③ 按同实例确定性 + 拒因恒同；风险 = R-5）。
- **c 探针预算分配**：推荐 §5（① 1、其余 0、重试缓冲 1，余 19 保留；超 20 停报追加）。
- **d 环境与提升腿**：推荐 §6（Windows 本机、不开 VM/代理；提升腿用户一次执行回传；成对 apply/revert 零残留；风险 = R-4 / R-6）。
- **e 试点确认 + 模型与轮次确认**：推荐 §8 照录（ADR-051 双轨① ⇒ 非试点、无顺延；不升档、不加轮）。

## 10 收尾声明

本方案书全程只读：未写任何文件、未执行 git 写操作、不 commit/push；本片不宣称 S-G8 解锁（结论交 S2 前重评）。以上推荐仅为建议，最终裁定权在用户。
