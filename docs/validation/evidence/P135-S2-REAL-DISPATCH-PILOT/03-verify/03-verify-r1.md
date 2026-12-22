# P135 `S2-REAL-DISPATCH-PILOT` — ③ 契约事实核对报告（READ-ONLY）

## 1. 核对表

| # | 检查项 | 证据（磁盘） | 结果 |
|---|---|---|---|
| 1 | 提案 A1 / 停点 1 裁定 a | `01-proposal-r1.md` §A（A1 行）、§F；`02-stop1-ruling.md` 一 | 一致：单旗标、闭集 `restricted` / `dedicated:<account>`、填入 `AgentRunnerCLIOptions.Identity`、门禁/guard/adapters/`runtime_agent.go` 零改动、零值缺省 = current |
| 2 | C1 闭集词汇 | `docs/CONTRACTS.md:235`（IdentityKind 闭集 current/dedicated/restricted/appcontainer；appcontainer S2 fail-closed）；`CONTRACTS.md:237`（默认与缺省 = current；前置不满足 fail-closed、绝不静默降级） | 一致；契约明文「只声明契约形状、不扩生产实现」，旗标属实现面 |
| 3 | 门禁与解析器对齐 | 门禁 `agent_runner_identity_selection.go:141-149`（TrimSpace + 禁 `\`/`@`）、`:135-137`（restricted 禁账户）、`:120-132`（kind 闭集）；解析器 `cli.go:536-556` | 接受集**完全一致**（含 `:155` 前 restricted 带账户、未知 kind、appcontainer、空）；无绕过、无降级 |
| 4 | 调用点与单一来源 | `runtime_agent.go:220`（`agentRunnerValidateIdentitySelectionForRoot(options.AgentCLI.Identity, …)`）；`cli.go:806` `Identity: inputs.agentIdentity` | 未改动；`Identity` 为单一来源，`agentRunnerValidateIdentitySelectionForRoot`（`:192`）未改 |
| 5 | 零改动边界 | `git status --porcelain` = 8 个文档 + `internal/console/cli.go` + 新 `cli_agent_identity_test.go` + 证据目录；`runtime_agent.go` / `agent_runner_identity_selection.go` / `internal/guard/**` / `internal/adapters/**` / `docs/CONTRACTS*` / `schemas/` / fixtures / `tools/gates/**` 均**无改动**。`DELIVERY_DIRECTIVE{,_EN}.md` 差异仅 §7.7 判定块事实型补登（P131–P134 判定行 + Medium-1 注记，非规则文本） | 合规 |
| 6 | 测试执行 | 聚焦：`go test ./internal/console -run 'AgentRunnerIdentity\|AgentIdentity' -count=1` → `ok … 2.040s`（27 顶层用例全 PASS，含新增 7 个）；全包：`go test ./internal/console -count=1` → `ok … 18.187s`；`TestAgentRunnerRunInputsIdentityCountsAsProvided` 单独跑 → PASS | 全绿 |
| 7 | 静态门 | `gofmt -l internal cmd` → 空；`go build ./...` → 0；`go vet ./...` → 0；`GOOS=linux go vet ./internal/console` → 0 | 全绿 |
| 8 | 静默忽略路径 | noop 链（无 executable/supervised）→ `cli.go:437` 拒绝；supervised 链 → `anyProvided()`（`cli.go:643-645`）互斥拒绝；executable 链 → 透传到装配门禁 | 无静默忽略 |
| 9 | 解析次序 / 副作用 | 解析在 `set.Parse` 后立即执行（`cli.go:358-377`），早于 sandbox 环境读取、`LoadChainConfig`、run 目录创建；`Visit` 语义正确区分「未给」与「显式空」（`--agent-identity ""` 与 `--agent-identity=` 均被拒） | 零足迹成立（测试断言 runDir 不存在） |
| 10 | 默认（缺旗标）守恒 | diff 仅有新增块；`agentIdentity` 零值 → `Identity` 零值 → 门禁 current 短路零读；无既有代码行被修改 | 行为守恒 |
| 11 | `runUsage` / 帮助文本 | `cli.go:526` 含 `[--agent-identity dedicated:<account>\|restricted]`；旗标 help `cli.go:350`；无 golden 断言 usage 字节 | 已文档化 |

**覆盖矩阵**：新增 8 个用例对应测试点 = 闭集正例（2）/ 闭集反例（11）/ CLI 零足迹（10 值）/ 缺旗标守恒 + 无消费者拒绝 / supervised 互斥 / `anyProvided` 三态 / usage 文本 / 全链到门禁拒绝（1）。均可证伪（删 `Visit` 分支、删闭集分支、删 `anyProvided` 分支各自变红）。不可测项：**无**（c6slot 构建下「全前置为真则放行」属 ② 试点执行面，非本片 CLI 旗标面）。

## 2. 发现表

| 严重度 | 项 | 证据 | 处置建议 |
|---|---|---|---|
| Low | 陈旧注释「no CLI flag sets it」 | `runtime_agent.go:69-71` 现与 `cli.go:806` 事实矛盾（同文件 `:173` 指 `managedWriteProof`，仍为真） | **判 Low，非 Medium+** ⇒ 不改零改动文件；在报告 / ADR-062 登记，留待后续获授权的注释-only 触碰（可顺带 `agent_runner_identity_selection.go:42`、`agent_runner_admission_state.go:11` 的 “A3/later re-ruling” 陈旧表述） |
| Low | 解析器接受带空白账户且**不 trim** | `cli.go:553` 存入原值（`dedicated: pfrail-agent` → `Account=" pfrail-agent"`）；消费端均 trim：门禁 `:141`、准入 `agent_runner_admission_state_windows.go:106`、guard `process_windows.go:554`/`:856` | 接受集与门禁一致、无绕过（fail-closed 保持）；建议后续在解析器改为 trim 后存储或直接拒绝前后空白，避免「校验集 ≠ 实际传值」的表观不一致。现测试只钉住 `dedicated: `（全空白），未钉 `dedicated: acct ` |
| Low | `dedicated:a:b` 被接受 | `cli.go:536` `strings.Cut` 首个冒号切分 → `Account="a:b"`；无 `\`/`@` ⇒ 门禁 `:141-149` 亦接受；随后准入状态主体匹配失败 ⇒ fail-closed | 与门禁/契约（C1 仅禁 `\`/`@`）**无分歧**，非契约违背；`:` 在 Windows 短名不存在 ⇒ 失败后移到门禁而非 usage error。接受并登记；后续如收紧须同时改契约口径 |
| Info | `runUsage` 括号风格 | `cli.go:526` 选项未加 `[]`（与 `--probe-permit` 先例一致，与 `[--agent-run-args]…` 不一致） | 无动作 |
| Info | 相邻校验错误类不对称 | 身份无消费者用 `writeUsageError`（exitUsage，`cli.go:437`），兄弟校验（request records 无消费者，`cli.go:430`）用 `writeCommandError`（exitFailure） | 裁定 a 明定「usage error」⇒ 合规，登记即可；不在本片改动既有行为 |
| Info | 契约侧 CLI 面措辞 | `CONTRACTS.md:237` 仅声明形状；旗标文档化 = 报告 + ADR-062 + 帮助文本 | 依裁定 a（CONTRACTS 零改动），无动作 |

注：`-agent-identity`（单横线）亦被接受，属 Go `flag` 与全命令一致的既有行为，非新偏差。

## 3. 结论

TEST: PASS WITH FINDINGS
