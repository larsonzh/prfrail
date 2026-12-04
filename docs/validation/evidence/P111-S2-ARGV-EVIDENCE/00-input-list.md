# P111 `S2-ARGV-EVIDENCE` 输入清单（步骤 0）

## 必读清单（起跑消息 §五）

| # | 文件 | 已核对事实 |
|---|---|---|
| 1 | `docs/t027/CHECKLIST_v94.md` | §一 锚点（HEAD `88fe5b6` 快照；准则 v1.94；SELFTEST 820/820）；§四 队列（下一项 = 无，再后 = `S2-SG8-VALIDATION`）；附段 A 照录 `CONTRACTS.md:230` |
| 2 | `docs/CONTRACTS.md` | `:230` = CLI Agent 段的 argv 脱敏记录义务；`:251` = launch 回执二文件 store-local 协议（描述性字段闭集）；`:263` = A6 离线 pinned CLI 运行与六事实口径 |
| 3 | `docs/CONTRACTS_EN.md` | `:224` = run 侧 argv 记录义务（英文对应行）；`:245` = launch 回执二文件协议英文对应行；`:251` = terminal 二文件协议（勿与 launch 混淆） |
| 4 | `docs/validation/s2-enforcement-assembly{,_EN}.md` | §5 契约覆盖核查；§5 第 3 条「argv 摘要入 launch-intent 或 identity ⇒ 触 `:251` 字段闭集」；§7 遗留登记 |
| 5 | `internal/adapters/agent_runner_replay_dispatcher.go` | `:200-247` 派发链：request → reconfirm → `RecordLaunchReceipt` → `StartAgentRunnerProcess` → `RecordLaunchIdentity`；evidence 返回 `[requestHash, receiptHash, identityHash]` |
| 6 | `internal/adapters/agent_runner_launch_receipt.go` | `AgentRunnerLaunchReceipt`（11 字段）与 `AgentRunnerLaunchIdentity`（6 字段）；摘要域 `proofrail:agent-runner-launch-receipt:1\n` 与 `proofrail:agent-runner-process-identity:1\n` |
| 7 | `internal/adapters/ai_probe_copilot.go` | `:463-510` 探针侧脱敏先例：argv 只以 canonical JSON 摘要入证据，环境只记键名（`environmentNames`），域 `proofrail:copilot-cli-availability-probe:1\n` |
| 8 | `internal/adapters/agent_runner_pinned_cli.go` | `:227-229` 与 `:977-981` 有效 argv = `launch.Args`，为空时回落 `config.RunArgs`；`:59-72` `AgentRunnerFrozenSpawn` 冻结 executable/argv/env 键闭集/grace |
| 9 | `internal/chain/agent_runner_launcher.go` | `:26-40` `AgentRunnerLaunchRequest` 字段（RequestID/RunID/AdapterID/Command/Args/Dir/Env/Grace/WorkspaceRoot）与 `AgentRunnerLaunchResult`（LaunchID/ProcessID/StartedAt） |
| 10 | `schemas/**` | 无 launch-intent / identity 的 JSON Schema（两者为 store-local 记录，不进 wire）；`agent-runner-request.schema.json` 等为 wire 记录 |
| 11 | `testdata/contracts/**` | `valid/agent-runner.json`、`invalid/agent-runner.json`、`vectors/canonical.json` 为现有 agent-runner 契约夹具 |

## 关键判据（来自 P109 证据包 `01-arch-design.md:63` 与 `:102-107`）

- 探针侧 argv 摘要已实现；run 侧未实现。
- 若补 run 侧 argv 摘要，三条落点全部触 `CONTRACTS.md:251` 的二文件协议字段清单 ⇒ 必须协议先行。
- 二文件字段清单是**描述性闭集**：加字段或加第三文件均须先改该句。

## 待 ① 回答的问题（停点 1 候选 a–e）

- a 字段口径：字段名 / 域 / 脱敏形态（明文 prompt 脱敏为长度 + 摘要）/ 加入 launch-intent 与 identity 的位置。
- b 域版本决策：复用既有域或升版本号（`-receipt:1` / `-process-identity:1`）。
- c `schemas` / fixtures 同步清单与契约测试矩阵。
- d 规模与 ⑦ 档位确认（M / 深度档 1+3）。
- e 模型与轮次（全档不得加轮）。
