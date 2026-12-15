# P124 S2-SG8-REVALIDATION-2 · 七项验收口径逐项证据行

- 切片：P124 `S2-SG8-REVALIDATION-2` · 角色：③ tester（`DeepSeek V4.1 Flash (deepseek)`）
- 平台：Windows local host（不开 VM、不开代理）
- 口径：每项四列（环境 / 命令形态 / 实测读数 / 判定）；未执行项写结构性归因（fail-closed），**不得以未执行冒充通过**。

| # | 环境 | 命令形态 | 实测读数 | 判定 |
|---|---|---|---|---|
| ① host-auth `ai check` | Windows 本机直连（无 VM/代理）；预检五件全绿（pinned CLI SHA256=D3F3BB7B...0F671EE2 / 144,796,448 B 命中 DR-1 pin；host-auth 凭据在位；安装目录 admin-owned 只读；连通性 curl exit 0 HTTP 200；BYOK 预检 R-1） | `prfrail-p124.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json`（显式模型 `gpt-6-luna`，禁 auto） | EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash=`sha256:a718e384...379a67c`（与 P112 C1-r2 / P121 一致）；`availability.json` SHA256=251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE、597 B（见 `03-run/01-stdout.txt`、`availability.json`、`probe-ledger.md`） | **通过**（付费探针 1/20，剩 19） |
| ② secret/BYOK 禁闭与注入 | Windows 本机；只读预检，零探针 | `[Environment]::GetEnvironmentVariable(<KEY>,'Process')` 五键存在性 + `cmdkey /list` ProofRail 匹配数 | 五键 `COPILOT_PROVIDER_TYPE/BASE_URL/API_KEY/MODEL/WIRE_API` 全 `PRESENT=False`；`ProofRail` MATCHES=0（`03-byok/00-byok-credential-recheck.txt`） | **R-1 不可执行**（用户未供给凭据；不以可用性替代禁闭结论，如实登记） |
| ③ host-auth `prfrail run` 端到端 | 不适用（本片未提交 `prfrail run`；生产 `cli.go:721` 无 Identity 选择面 ⇒ 零值 current；Step 6b 冻结 `runtime_agent.go:380` 先于 Step 8 引擎 `:499`；`observeDomain` `agent_runner_policy.go:768/:775` 仍 current wrapper） | 不适用（不提交 run） | 结构性不可执行：即使补选择面/接线，Windows `RecordRequest` 耐久门先拒（`agent_runner_replay_store.go:382/:386-387`，`_windows.go:5-8` == unproven）；Linux `process_linux.go:63-69` 对非 current 一律拒绝；本片 permit 认领 0、无 run 目录。旁证：身份感知 guard 预检（restricted token）在既有测试中 ACCEPT（0 rights + nil，见 `03-ce/ce1`） | **结构性不可执行（fail-closed）**——归因：P112 §3 / P85 T2/F01 / `docs/SECURITY.md` 信任边界 / `CONTRACTS.md:231` 后续子片协议先行；不写作通过 |
| ④ 三态注入 | 不适用：三态依赖真实 run 子进程产物；无 run 即无产物 | 不适用 | 无产物 | **结构性不可执行**（同 ③ 归因；P112 §2 口径沿用） |
| ⑤ 计量可核 | 不适用：无真实 run 即无 `usage.json`，严格解码与 R/C 结算不可执行；`ai check` 计量不替代 run 级契约 | 不适用 | 无产物 | **结构性不可执行**（同 ③ 归因） |
| ⑥ 矩阵对照 | 不适用：口径为「enforcement 矩阵等于真实 argv」，真实 argv 仅在 dispatch 产生；无对照对象 | 不适用 | 无真实 argv；窄替代（P109 装配单测 + 注入面实读）不满足字面契约，只登记、不判通过 | **结构性不可执行**（同 ③ 归因） |
| ⑦ 否定三例 | 不适用：超时 / 外部停止 / 日志截断需在途 run | 不适用 | 无产物；KL-4 未观测，替代前提 C6/C7 未执行 ⇒ 前提不成立 | **结构性不可执行**（同 ③ 归因；P112 §2 口径沿用） |

## 结构性归因锚点

- 生产无身份选择面：`internal/console/cli.go:721`（`AgentRunnerCLIOptions{}` 未设 `Identity`）；无 CLI 旗标。
- Step 6b current-only：`internal/console/agent_runner_policy.go:768/:775`（current wrapper `VerifyManagedAgentCannotWritePolicyDomainHandles`）、`:986/:987`；身份感知入口 `internal/adapters/agent_runner_policy_write_guard_windows.go:95` 无生产调用方；`docs/CONTRACTS.md:231` 协议先行边界。
- 双平台 dispatch 不可达：`internal/adapters/agent_runner_replay_store.go:382/:386-387`（`RecordRequest` 耐久门）、`agent_runner_replay_store_windows.go:5-8`（unproven）、`agent_runner_replay_store_unix.go:7-14`（proven）、`internal/guard/process_linux.go:63-69`（Linux 非 current 拒绝）。
- 零 dispatch 结构面：`runtime_agent.go:380`（Step 6b）先于 `:499`（Step 8）；本片未提交 `prfrail run`，permit 0、无 run 目录。

## 判定式状态（交 S2 前重评，不自行裁定）

- P1：装配身份管道在库（P123）与零值 current 回归全绿（`03-ce/ce2` 中 P123 7 项 + 其他回归 PASS）；生产无选择面（R-1 缺口①）。
- P2：身份感知 guard 预检 0 rights + nil 有非提升实测（restricted，`03-ce/ce1`）；但 Step 6b 通过 + 真实 dispatch 结构性不可达 ⇒ P2 不成立（R-1 结构性归因）。
- P3：① 通过；② R-1；③–⑦ 结构性不可执行 ⇒ P3 不成立。
- 结论：`S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**；S-G8 维持 blocked，本片不宣称解锁（结论交 S2 前重评）。
