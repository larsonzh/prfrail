# P109 输入清单（① 方案书与后续环节共用）

## 必读文档

1. `docs/t027/CHECKLIST_v92.md`（§一 锚点 / §四 队列 / §六 待裁定）
2. `docs/validation/s2-enforcement-hookup.md`（P108 报告对：§3 装配准备 / §5 路线图）
3. `docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/01-arch/01-arch-design.md`（装配方案书：准入链 / BYOK / FrozenSpawn / enforcement 映射 / 缺口清单）
4. `docs/ADR_REGISTER.md`（ADR-044 / ADR-045 / ADR-047 / ADR-049）
5. `docs/CONTRACTS.md`（A4 / A5 / A6 段：终局路由 / postflight / 离线运行口径）
6. `docs/DELIVERY_DIRECTIVE.md`（§1.4 协议先行 / §12.1 试点标准 / §12.2 回退与双轨 / §13.1.10 / §13.2.2）
7. `docs/CODING_CONVENTIONS.md`（编码 / 行尾 / Git 纪律）

## 必读代码

1. `internal/console/runtime_agent.go`（`agentRunnerRunRequest` 接缝与 `agentRunnerBindTasks` 的 `AgentRunnerProcessConfig`）
2. `internal/console/cli.go`（`AgentRunnerCLIOptions` 装配：Executable / Version / VersionArgs / Timeout / MaxLogBytes）
3. `internal/adapters/agent_runner_enforcement.go`（矩阵类型与 `ValidateAgentRunnerAdmission`）
4. `internal/adapters/agent_runner_replay_dispatcher.go`（`AgentRunnerProcessConfig` 语义）
5. `internal/adapters/agent_runner_pinned_cli.go`（`RunArgs` 回落、`childEnv` 白名单、启动槽与身份镜像）
6. `internal/adapters/agent_runner_run.go`（P107 恒定写点与三态读取）
7. `internal/adapters/ai_probe_copilot.go`（真实候选 argv：`--deny-url` / `--available-tools` / `--deny-tool` / `--max-ai-credits`）
8. `internal/adapters/ai_probe_copilot_executor.go`（`model` 不得取 `auto` 的 fail-closed 实现）

## 契约 / Schema 面（契约覆盖核查对象）

- `docs/CONTRACTS.md` A4 / A5 / A6
- `schemas/agent-runner-request.schema.json`、`schemas/agent-runner-enforcement.schema.json`、`schemas/agent-runner-capability.schema.json`
- 契约 fixtures（`internal/adapters/**` 的 contract fixtures 与 `testdata/**` 相关样例）
