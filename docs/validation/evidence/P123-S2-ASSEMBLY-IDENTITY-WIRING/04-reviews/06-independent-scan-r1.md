## Section A 范围

INDEPENDENT SCAN: PASS

- 已核对裁定：方案 A、完整 `ProcessIdentitySpec`、不加 CLI 旗标、不冻结 `FrozenSpawn`、mandatory 测试清单。[裁定](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling.md#L13)；[方案](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/01-proposal/01-wiring-proposal.md#L11)
- 变更闭集为 4 个生产文件、2 个新测试及步骤 0 台账一对；无契约、Schema、准则、门表或 guard 改动。
- 输入包记录 `GATE REPORT scope=tree changed=8` 与 `TOTAL_FAIL=0`。[证据包](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/06-independent/input-package-06.md)

## Section B 发现

无发现（No findings）。

## Section C 证据与推理

- 链路字段完整：`AgentRunnerCLIOptions.Identity` [runtime_agent.go:71](internal/console/runtime_agent.go#L71)、`AgentRunnerProcessConfig.Identity` [agent_runner_replay_dispatcher.go:50](internal/adapters/agent_runner_replay_dispatcher.go#L50)、`AgentRunnerLaunchRequest.Identity` [agent_runner_launcher.go:42](internal/chain/agent_runner_launcher.go#L42)、最终 `ProcessSpec.Identity` [agent_runner_pinned_cli.go:306](internal/adapters/agent_runner_pinned_cli.go#L306)。
- 两个生产 launch 构造点均接入：实时派发 [agent_runner_replay_dispatcher.go:212](internal/adapters/agent_runner_replay_dispatcher.go#L212) 和 A′等待请求 [runtime_agent.go:1525](internal/console/runtime_agent.go#L1525)。
- SID 深拷贝实现保留 nil/空切片语义；零值保持 current。[runtime_agent.go:1504](internal/console/runtime_agent.go#L1504)、[agent_runner_replay_dispatcher.go:57](internal/adapters/agent_runner_replay_dispatcher.go#L57)
- guard 明确写明 `"NONE of them falls back to the operator's token"`：[process_windows.go:286](internal/guard/process_windows.go#L286)；Windows switch 覆盖 current/restricted/dedicated/appcontainer，Linux/unsupported 平台非 current 全拒绝。[process_linux.go:63](internal/guard/process_linux.go#L63)
- 既有脱敏保留 `Unwrap`：[agent_runner_pinned_cli.go:39](internal/adapters/agent_runner_pinned_cli.go#L39)，因此 `ErrSpawnOwnership` 分类可保留。
- T-L1 明确声明 echo 不证明令牌形状：[agent_runner_identity_wiring_test.go:100](internal/adapters/agent_runner_identity_wiring_test.go#L100)。T-L2 钉住下溢身份丢失会启动操作员令牌的反例：[agent_runner_identity_wiring_test.go:181](internal/adapters/agent_runner_identity_wiring_test.go#L181)
- T-L1、T-L2、T-C1、T-C2 和绑定 seam 均存在正向断言或反例断言；T-C3 按裁定保留为可选。
- ④ 原始证据：console 3 项、adapters 4 项、P115 B1 8 项通过；P115 observation 7 通过、1 项因无提升环境显式跳过；全量 Go package summary 全 pass；gate-selftest `849/849`、gate-tree `TOTAL_FAIL=0`。

## Section D 可证伪性审计

- 移除 T-C1：零值仍产生 current、现有字段不变的兼容保证失去红线。
- 移除 T-C2：非零身份、来源 mutation 隔离及每跳 SID 切片拷贝失去红线。
- 移除绑定 seam 测试：`agentRunnerBindTasks` 漏传身份或把 options 直接别名给 bound task/dispatcher 后失去红线。
- 移除 T-D1：派发进 launch 漏传或浅拷贝后，mutating source 就不再转红。
- 移除 T-D2：零值装配意外变成受管身份后失去红线。
- 移除 T-L1：Windows restricted 实启动、stdout、停止、句柄释放和进程消失失去直接证据。
- 移除 T-L2：pinned launcher 缺失 `Identity` 后，underivable dedicated 仍可能在操作员令牌下启动。
- 移除 P115 guard 回归：dedicated never-fallback、restricted success、current zero-value 等既有语义失去守恒证据。
- `UNCOVERED: Linux runtime 实跑 T-L2 和三项 Linux guard 测试未在 ④ 包中物化；GOOS=linux build/vet 只有零字节输出文件，不能单独证明退出码。`
- `UNCOVERED: 本片未物化提升后的 dedicated-success A1 实跑证据；成功语义仍依赖 P115 测试源及后续提升腿回传。`
- `UNCOVERED: 未单独验证 `Account` 与 SID lists 同时穿过全部深拷贝跳点；T-C2/T-D1 当前覆盖 restricted+SID，T-L2 覆盖 dedicated refusal。`
- `UNCOVERED: 绑定后的 task.process 与 dispatcher.Process 之间缺少互相 mutation 的独立性断言。`

## Section E 无法验证与推翻条件

- 当前无法在盲审中补充 Linux runtime 或高权限 Windows 证据；需 CI Ubuntu leg 或用户提升腿回传。
- 若任一 protected file 出现 diff、diff 多出第 4 个之外的生产文件，或出现契约/Schema/准则/门表改动，则推翻范围结论。
- 若任一 launch 路径遗漏 `Identity`、任一 hop 未保留 spec、或 guard 对 managed identity fallback，则推翻生产结论。
- 若 Linux T-L2 成功启动 dedicated 或 T-L1 在错误身份下成功启动，则推翻 fail-closed 与受管身份结论。
- 若提升后的 dedicated success 测试或 P115 重新回归非零失败，则推翻本片守恒主张。

INDEPENDENT SCAN: PASS
