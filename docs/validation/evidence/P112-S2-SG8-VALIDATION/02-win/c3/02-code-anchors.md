# C3 前置结构性阻断 · 代码锚点（P112-RESUME ②）

- 切片：P112-RESUME `S2-SG8-VALIDATION` · 角色：② 执行者 · 日期：2026-12-05 · HEAD `4f8a5c6`
- 用途：为 `00-guard-precheck.txt` 的实测读数提供逐行可定位的代码依据，供 ③/⑤/⑥/⑦ 独立复核。
- 结论先行：`prfrail run` 在本机（Windows、装配身份 = 托管身份）**必然在 Step 6b 冻结策略处被管理身份写入证明拒绝**，拒绝点早于 Step 8 引擎与任何 spawn。C3–C8 全部依赖 spawn，故在本环境结构性不可达。

## 1 判据本体：S1 同身份下证明不可成立（代码自述）

`internal/adapters/agent_runner_policy_write_guard.go:21-24`（原文）：

```
// On S1 the managed identity IS the operator's identity, and the assembly creates
// the policy directory itself, so the owner holds the mutation rights and the
// proof cannot succeed. That is the intended outcome, not a bug: the assembly
// refuses (fail-closed) and no dispatch happens. "Cannot prove it" is "refuse it".
```

## 2 证明覆盖「策略目录 + 其父目录」（任何 ACL 预制都无法绕开）

`internal/adapters/agent_runner_policy_write_guard.go:118-121`：`VerifyManagedAgentCannotWritePolicyDomainHandles(directory, directoryID, parent, parentID, files)`；Windows 半个实现 `..._windows.go:42-53` 对**每个 present slot** 逐权开句柄探测，任一 slot 授予任一 mutation right 即整域拒绝。

- slot 1 = 策略目录 `<run-root>\agent-runner-policy`（`internal/console/agent_runner_policy.go:47-49`、`:81-83`）；
- slot 2 = **其父目录 = run root**（同一目录树，装配必须可写：事件日志、replay store、快照、workspace 均在其下，`internal/console/runtime_agent.go:304`、`:308`、`:325`）。

因此「预先给策略目录设只读 ACL」不能改变判据：run root 必须对装配身份可写，而同身份即托管身份 ⇒ 父 slot 必然授予 mutation right。实测错误正是同时点名两个 slot（`00-guard-precheck.txt`：policy directory 与 parent directory 各 5 项）。

## 3 拒绝点在 permit 之后、引擎与 spawn 之前

| 步骤 | 位置 | 说明 |
|---|---|---|
| Step 0/1 前置与 permit 认领 | `internal/console/runtime_agent.go:295-299` | `requireProbePermit` 之后 `defer releaseProbePermit()`；N4：已认领不退还 |
| Step 2 run-root 标记 | `runtime_agent.go:304` | 已写入 |
| Step 3/3b replay store / R-C 槽预制 | `runtime_agent.go:309`、`:321` | 已写入 |
| Step 4 快照 store | `runtime_agent.go:326-327` | — |
| **Step 6b 冻结策略（含写入证明）** | `runtime_agent.go:369-378`（调用 `agentRunnerFreezeRunPolicy`） | **本机在此拒绝** |
| Step 8 引擎 | `runtime_agent.go:465` | 拒绝后不可达 |

冻结内部：`agent_runner_policy.go:495` `os.MkdirAll(policyDirectory, 0o755)`（装配自建目录 ⇒ 本身份为 owner）→ `:530` `proof, err := chain.observeDomain(nil, managedWriteProof)` → `:768-785` `observeDomain`：`injected == ""`（生产恒空）⇒ `adapters.VerifyManagedAgentCannotWritePolicyDomainHandles(...)`（`:775`）⇒ 拒绝包装为 `ErrInvalidConfig`。

## 4 无生产旁路

- `managedWriteProof` 是**未导出**测试接缝（`runtime_agent.go:148-166` 注释：production 恒空、无 CLI 旗标、无环境变量注入）。
- 生产侧环境变量读取全量扫描（`Getenv(` / `LookupEnv(` / `Environ(`，2026-12-05 ⑦ 复核口径）：`internal/console` 生产侧 4 处命中——`runtime_agent.go:1958`（装配冻结继承键集的 `os.Environ()`，非旁路）、`sandbox_preflight.go:43`（`PRFRAIL_SANDBOX_CHECK`，仅收紧前置检查）；`internal/adapters` 生产侧 3 处命中——`agent_runner_pinned_cli.go:1120`（冻结封闭环境集的 `os.Environ()`，非旁路）、`ai_probe_copilot_executor.go:1359`（探针白名单环境读取）。**无任何写守卫旁路开关**；测试侧命中分别 12 处/6 文件与 25 处/10 文件（全在 `_test.go`）。

## 5 与 C1 的关系（为何 C1-r2 能通过而 run 不能）

`prfrail ai check` 走的是探针执行器（`ai check` 路径），**不进入** AgentRunner 装配，因而不会触发冻结策略与本证明；这解释了 `c1-pass/availability.json` 成功（`status=available requestsUsed=1`）而 `run` 结构性阻断并不矛盾。

## 6 实测读数（摘）

```
NAME_FORM=REFUSED   digest=sha256:3bc7b850699ea4ac4d933070e38e37e0b103aa6231b0b0b27103ec42d67fe5eb
HANDLE_FORM=REFUSED digest=sha256:3bc7b850699ea4ac4d933070e38e37e0b103aa6231b0b0b27103ec42d67fe5eb
ERR=... the managed identity can obtain 5 mutation right(s) on the policy directory "<...>\agent-runner-policy"
     ... the managed identity can obtain 5 mutation right(s) on the parent directory "<...>\guardprobe-run"
```

两形态摘要一致（同一 slot 观察向量），说明 name 形态与装配所用的 handle 形态在本次判据上等价；handle 形态仅改变身份来源（句柄而非名称），不改变逐权探测与裁定。
