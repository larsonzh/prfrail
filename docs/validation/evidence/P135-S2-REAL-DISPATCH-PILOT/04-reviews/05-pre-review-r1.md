# ⑤ 预审报告 · P135 `S2-REAL-DISPATCH-PILOT`

**审查范围**：`cli.go` 差异（`--agent-identity` 接线）、`cli_agent_identity_test.go`、停点 1 裁定 a、提案 §A/§F、③ 契约核对、C1 锚点（`CONTRACTS.md:235/237/239`、`agent_runner_identity_selection.go`、`runtime_agent.go:60-73/220`、`guard/process.go`）。独立复跑：聚焦用例全 PASS、`go test ./internal/console` 全绿（16.8s）、vet/gofmt 干净、改/增 Go 文件无 BOM。只读，未改任何文件。

## 逐项结论（对应审查焦点 1–7）

| # | 焦点 | 结论 |
|---|---|---|
| 1 | 解析器与 C1 闭集精确一致 | **是**。`restricted`/`restricted:`/`restricted:x`/`dedicated`/`dedicated:`/空串/空白账户/`\`/`@`/`current`/`appcontainer`/未知 kind 全部按 C1 语义拒绝；`Visit` 正确区分「缺省」与「显式空」（显式空被拒，缺省 = current）。解析器产物在门禁可接受集内，**无绕过、无静默降级**（guard 永不回退操作员令牌）。 |
| 2 | 仅经 `AgentRunnerCLIOptions.Identity` 单一来源 | **是**。`inputs.agentIdentity` → `AgentCLI: AgentRunnerCLIOptions{Identity: …}` → `agentRunnerValidateIdentitySelectionForRoot(options.AgentCLI.Identity, …)`。`git status` 证实门禁/guard/adapters/`runtime_agent.go` 零改动。 |
| 3 | 缺省逐字节守恒、无副作用 | **是**。解析在 `set.Parse` 后、任何文件读取（`getwd`/`ResolveChainConfigPath`/`LoadChainConfig`/sandbox env）与 run 目录创建之前；拒绝零足迹由 runDir 不存在断言钉住；diff 仅新增块。 |
| 4 | noop 无消费者拒绝 | **正确**。非 current + 无可执行/受管步骤 ⇒ `writeUsageError`，无静默忽略、无过度拒绝（仅显式供给时触发）；受管链落入既有互斥拒绝（次序已验证：noop 检查要求两者皆空，互斥检查在后）。 |
| 5 | 测试覆盖与可证伪性 | **充分**。8 个顶层用例：闭集正例 2 / 反例 11 / CLI 零足迹 10 值 / 缺旗标守恒 + noop 拒绝 / 受管互斥 / `anyProvided` 三态 / usage 文本 / 全链透传至门禁拒绝（`ErrAgentRunnerIdentitySelectionRefused` 哨兵 + 无事件日志）。删对应分支各自变红。 |
| 6 | ③ 分类与处置 | **3 Low + 3 Info 分类正确、处置得当**，与独立复核一致；**无 Medium+**。 |
| 7 | Medium+ 发现 | **无**（不软化）。 |

## 发现表

| 严重度 | 项 | 证据 | 处置 |
|---|---|---|---|
| Low | 陈旧注释「no CLI flag sets it」 | `runtime_agent.go:69-71` 与 `cli.go` 新接线事实矛盾（同文件 `:173` 另一处仍真） | 同意 ③：不改零改动文件；报告 + ADR-062 登记，留待获授权注释-only 触碰。**须确保 ADR-062/报告实际登记**。 |
| Low | 前后空白账户被接受且不 trim | `parseAgentRunnerIdentityFlag` 存原值；消费端门禁 `:141`、准入 `:106`、guard `process_windows.go:857` 均 trim ⇒ 校验集 ≠ 存储值（表观不一致），但全链 fail-closed、无降级 | 同意 ③：登记；后续在解析器 trim 后存储或拒绝。测试未钉 `dedicated: acct ` 形态。 |
| Low | `dedicated:a:b` 被接受 | `strings.Cut` 首冒号切分 ⇒ `Account="a:b"`；门禁同口径接受 ⇒ 无契约分歧；准入主体不匹配 ⇒ fail-closed | 同意 ③：接受并登记；收紧须连契约同改。 |
| Info | `runUsage` 括号风格 | 选项值语法不加内层 `[]`，与 `--probe-permit` 先例一致 | 无动作。 |
| Info | 错误类不对称 | 身份无消费者 = `writeUsageError`（exitUsage），兄弟检查（request records 无消费者，`cli.go:430`）= `writeCommandError`（exitFailure） | 分类正确（Info）；**注**：③ 引用「裁定 a 明定 usage error」，裁定原文未见该句——理由引述不准确，但不改变 Info 定性。 |
| Info | `DELIVERY_DIRECTIVE{,_EN}.md` +5 行 | 在提案 F 显式零改动清单内，实际为 §7.7 P131–P134 判定行补登 + 注记，系用户 Medium-1 裁定的事实型补登（注记自明「例外处置、不得作先例」）；双语文 numstat 对称（1/1/5/5/1/1/26/26） | ③ 第 5 项已披露；合规，无动作。 |
| Info | 覆盖小隙 | `dedicated` 端到端仅 `restricted` 钉住（同一字段接线，等价）；等号形式 `--agent-identity=x` 未钉 | 无动作。 |

## 结论

`PRE-REVIEW: PASS`
