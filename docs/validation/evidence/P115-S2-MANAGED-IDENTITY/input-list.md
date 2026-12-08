# P115 `S2-MANAGED-IDENTITY` · input-list（步骤 0 落盘）

- 起跑消息原文：`00-briefing.md`（逐字转录）。
- 台账基线：`docs/t027/REMAINING_SLICES{,_EN}.md`（P115 段由本片步骤 0 新增；P114 段为冻结完成态）。
- 准则：`docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.95（本片零改动；依据条款 = §5.2 ⑦ 选型矩阵 / §7.5 成本上限 / §7.7 盲审 / §12.1 试点 / §12.2 回退 / §13.1 起跑通则 / §13.2 / §13.3）。
- 契约：`docs/CONTRACTS.md :228-:233`（本片零改动；改动面判据 = VM 等价句与观测域四槽）。
- 决策：`docs/ADR_REGISTER{,_EN}.md` 的 ADR-044（Sandbox 提前 S1，附条件 (c)）/ ADR-045（S-G8 blocked 至 S2 接入）/ ADR-049（S2 启动裁定）/ ADR-051（试点通过记录）。
- 信任边界：`docs/SECURITY.md` §1（同 OS 用户目录分离不是恶意进程沙箱；限制须由 runner/OS 能力落实）。
- P114 报告对：`docs/validation/s2-startup-ruling{,_EN}.md`；P114 方案书：`docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md`。
- P112 报告对：`docs/validation/s2-sg8-validation{,_EN}.md`（同身份恒拒实证 + C1-r2 环境基线）。
- 现状代码（步骤 0 实读锚）：
  - `internal/guard/process.go`（`ProcessSpec` 无身份字段；`StartManaged` 固定启动序 = Job 锚 → 挂起创建 → 身份捕获 → OnSpawn → 恢复）。
  - `internal/guard/process_windows.go`（`CreateProcessW` 用调用方令牌；`start` 函数为唯一派生点候选）。
  - `internal/guard/process_linux.go` / `process_unsupported.go`（Linux/其它平台半面）。
  - `internal/adapters/agent_runner_policy_write_guard.go`（F01 判据自述；四槽向量）。
  - `internal/adapters/agent_runner_policy_write_guard_windows.go`（本进程令牌逐项探测 = T3 原语族）。
  - `internal/adapters/agent_runner_policy_write_guard_unix.go` / `_other.go`（owner/mode/ACL 半面）。
  - `internal/adapters/agent_runner_pinned_cli.go :294`（`guard.StartManaged` 调用面）。
  - `internal/console/agent_runner_policy.go`（`agentRunnerFreezeRunPolicy` / `observeDomain` 装配侧）。
- 工具链：`go build/vet/test ./...`；`node tools/gates/gate.js`（SELFTEST 820/820；三作用域）。
