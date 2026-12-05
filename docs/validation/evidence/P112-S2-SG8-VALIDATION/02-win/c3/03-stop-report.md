# C3 前置阻断 · 停止回报（P112-RESUME ② → 主控）

- 切片：P112-RESUME `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`）· 日期：2026-12-05
- 触发条款：起跑消息第 8 条「任何 Medium+ 异常（装配拒绝…）⇒ 停下回报主控，不自行加轮/降级/伪造」
- 结论：**C3 未执行、C4–C8 未执行、C9/C10 无可复用工件**；无一笔付费调用、无一枚 permit 被认领、无 premium 消耗。原因是**产品判据本身**：本机（Windows、装配身份 = 托管身份）在 AgentRunner 装配 Step 6b 冻结策略处被管理身份写入证明恒拒绝，且拒绝点早于引擎创建与任何 spawn。

## 1 为什么停在这里而不是先跑 C3 看结果

- 拒绝是**确定性**的，不是概率性的：判据对一个**固定的 slot 集合**（策略目录 + 父目录/run root）逐权探测，slot 归属与 ACL 由装配自己创建，输入不随 run-id / 提示词 / 注入而变。
- 本片以**独立探针**直调生产同一函数（`adapters.VerifyManagedAgentCannotWritePolicyDomainHandles`，即 `internal/console/agent_runner_policy.go:775` 装配调用点；name/handle 两形态）取得裁定（`00-guard-precheck.txt`），无需花费一枚一次性 permit 与一次 run-root 写入即可判定。准确表述：**满足前置条件的同令牌 AgentRunner 新 run 会在 Step 6b 被写域拒绝**（新建分支 :495→:530→:775 与复用分支 :456-459 均无条件落到该证明；既有反例单测 `p85_t2_frozen_policy_tester_test.go` 直接验证装配层同拒绝）；本片未提交任何 C3–C8 run ⇒ **零 permit 认领、零 provider 请求**（拒绝先于 Step 8 引擎与 spawn，但 permit 认领序在冻结之前，属装配内部时序，与本片无冲突，因为本片从未启动该装配）。
- C1 用的 `chain-host.json` 为 noop 链（供 `ai check`），不进入装配；本件结论不依赖它以错误路径到达 Step 6b。
- 若强行跑 C3：结果必为 `exit≠0`、`ErrInvalidConfig`（底层 `ErrManagedAgentPolicyWriteProof` 错误以 `%v` 附入拒绝文本，包装仅 `ErrInvalidConfig` 一层）、`paid=否`、`credits=0`，但会**消耗 C3 的 permit**（N4 已认领不退还；认领序 `runtime_agent.go:295` 在冻结 `:376` 之前）并留下半程 run-root（标记 + replay store + 快照目录），把「干净可复跑的 C3」变成为「已污染的 C3」。按第 8 条不得自行降级/替代，故选停下。

## 2 已执行（0 付费、0 permit）

| # | 动作 | 读数 | 证据 |
|---|---|---|---|
| P-1 | 读取装配调用链与判据本体 | 冻结在 permit 之后、引擎之前（`runtime_agent.go:295/304/309/326/376/465`） | `02-code-anchors.md` §3 |
| P-2 | 生产守护函数实测（name 形态 + handle 形态） | 两形态均 `REFUSED`，摘要同为 `sha256:3bc7b850…7fe5eb`；policy dir 与 parent 各「5 mutation right(s)」 | `00-guard-precheck.txt` |
| P-3 | 生产旁路扫描 | `managedWriteProof` 未导出且生产恒空；`internal/console|adapters` 的 `Getenv(` 命中全部在 `_test.go` | `02-code-anchors.md` §4 |

## 3 未执行（按停止条款保持未执行）

| # | 用途 | 状态 |
|---|---|---|
| C3 | 正向 run（completed + 六事实 + pid 腿） | 未执行（前置必拒） |
| C4 / C5 | 三态注入（缺失 / 非空） | 未执行（无 dispatch 即无 pid 报告可注入） |
| C6 | 日志截断负例 | 未执行（无候选输出） |
| C7 | 外部 stop 负例 | 未执行（无子进程可停） |
| C8 | 超时负例（30 分钟墙钟） | 未执行（无运行侧等待；**C8 的 R-3 降级未援引**：R-3 原定替代前提 = C6/C7 + `agent_runner_native_a6_test.go`，而 C6/C7 同未执行 ⇒ 前提本身不成立；方向 2 引用既有单测仅作单元层背景证据，不构成 R-3 满足） |
| C9 | 矩阵对照（复用 C3） | 无可复用工件（无真实 argv / 无 process-identity 记录） |
| C10 | usage/R-C 严格解码（复用 C3） | 无可复用工件（无 usage.json、无 R/C） |

- **KL-4（写模式 / 崩溃半写）**：未观测——真实候选从未启动（C3/C7 未执行），无报告文件写点可监控；P109 进程级竞态证据不受影响，亦未被本片补强（与冻结旧件 `02-win/02-execution-notes.md` §6 口径一致）。

## 4 计量与账目

- 付费调用：**0**（本片复跑累计仍为 C1-r2 = 1；C3–C8 未发生）。
- premium credits：**0**（真值口径不变：以各 run 的 `usage.json` 与结算 R/C 摘要为准；本轮回执无此类工件）。**累计口径声明**：复跑总计付费 1/8、premium 1/190，其中 1/190 为 §7.6 预算账（停点 1 裁定上界），非供应商账单；供应商侧真值对 C1-r2 即 `requestsUsed=1`，本片无其它 provider 请求。
- permit：**0 枚被认领**（`02-win/c3/permit` 未创建；`c4…c8` 同理；`c3/04-permit-absence-check.txt` 有 Test-Path 实测）。
- git：未 commit / 未 push；冻结旧件（P112 证据包 27 件正文 + MANIFEST/SHA256SUMS + `00-resume-probe/` + `c1-resume/`）零改动。

## 5 交主控裁定的候选方向（② 不决策、不排序）

1. **判据侧**：是否另立切片，为「装配身份 = 托管身份」的 S1 主机引入可证明的替代控制（例如：独立的托管 OS 身份 / 受限令牌 / 由 S2 enforcement 提供的独立隔离），使写入证明可成立；在此之前 S-G8 的端到端证据无法产出。
2. **验证口径侧**：是否把本片结论收窄为「S-G8 在 Windows S1 同身份主机上 = 结构性 blocked（fail-closed 为预期行为）」，并以 C1-r2 + 本件 + 既有单测（`agent_runner_native_a6_test.go` TimedOut 等）作为 S-G8 重评的替代证据集（属口径变更，须用户裁定，② 不自行采用）。
3. **环境侧**：是否存在与本机不同的受支持宿主（非 S1 同身份模型）；若存在，本片命令矩阵可整体平移，额度与口径不变。

## 6 复现步骤（供 ③ 独立复核）

1. `New-Item -ItemType Directory -Path "tmp\P112-S2-SG8-VALIDATION\guardprobe-run\agent-runner-policy" -Force`
2. 将 `01-guard-probe-source.go.txt` 落到 `tmp/P112-S2-SG8-VALIDATION/guardprobe/main.go`（模块内，可 import `internal/...`）
3. `go run .\tmp\P112-S2-SG8-VALIDATION\guardprobe <上述 agent-runner-policy 的绝对路径>`
4. 期望：`NAME_FORM=REFUSED` 与 `HANDLE_FORM=REFUSED`，摘要 `sha256:3bc7b850699ea4ac4d933070e38e37e0b103aa6231b0b0b27103ec42d67fe5eb`，错误文本同时点名 policy directory 与 parent directory。
5. 复核后删除 `tmp/P112-S2-SG8-VALIDATION/guardprobe*`（本件执行者已删除）。

IMPLEMENT: BLOCKED
