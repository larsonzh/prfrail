# P135 `S2-REAL-DISPATCH-PILOT` — ③ 实现前核查报告（只读）

- 角色：③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` · 日期 2026-12-22 · 只读（未改任何仓库文件；临时件均已清理；`git status --porcelain` 仅见主控步骤 0 既有项）
- 证据基线：`d:\LZProjects\prfrail`，`go1.27.0 windows/amd64`

## 1. 机器状态（Windows 本机）

| 项 | 实测 | 判定 |
|---|---|---|
| 准入状态文件 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` | 存在，2315 B，SHA256 `6A4B8617…2A1E`，BOM=false；`schemaVersion=1`、`takenAtUtc=2026-12-22T03:56:34Z`、`subjectAccount=pfrail-agent`、`subjectSid=S-1-5-21-…1026`（len 46）、`kind=dedicated`、`refusal=false`、`tokenBinding={proofrail/agent-runner, accountMatchesSpec=true, elevated=true}`、`slotResults` 4 槽 `rightsProbed=7/granted=0`、两摘要有效且相异 | 形状满足校验器 |
| 校验逻辑交叉核对 | `internal/console/agent_runner_admission_state_windows.go` 的 `agentRunnerAdmissionStateAuthorizes`（dedicated 专有、禁 `\`/`@`、禁空账户、零读短路）；`agent_runner_admission_state.go` 的 `agentRunnerAdmissionStateValidate`（严格 JSON：拒重复键/未知键/BOM/尾随；schemaVersion=1；takenAtUtc RFC3339；kind=dedicated；subjectSid 为 `S-1-5-21-…` 非内置且 ≠ 操作员 SID；本地 SAM proof；subjectAccount/selectedAccount 均须解析到 subjectSid；双摘要合法且不同；4 槽关系；tokenBinding 三项；`refusal` 显式 false） | 对 `spec.Kind=dedicated, spec.Account=pfrail-agent`：**静态上应通过**（操作员 SID 尾号 `1001` ≠ subject `1026`；操作员为 `lzhpsx360\妙妙呜`）。未在只读会话内实跑 Go 校验 |
| `SeBatchLogonRight` | `secedit /export /cfg tmp\P135-…\secpol-export.cfg` ⇒ **exit 740**（"你没有执行该命令的足够权限…"），未生成文件；改用非提升 LSA 查询 `LsaOpenPolicy` ⇒ **winerr=5**（ACCESS_DENIED）；`whoami /priv` 仅 SeShutdown/SeChangeNotify/SeUndock/SeIncreaseWorkingSet/SeTimeZone；`whoami /groups` 显示 Administrators 为 deny-only + Medium 完整性 ⇒ 当前会话**非提升** | **不可验证（缺口）**。旁证：`net user pfrail-agent` 启用、上次登录 2026/12/22 11:56:13（与状态文件 03:56:34Z=11:56:34 本地吻合，提示批登录曾成功），但不构成权利存在性证明；P133 证据包未归档 secedit 导出 |
| `tmp/byok-chain.json` | 存在，1128 B，无 BOM，mtime 2026-12-22T11:12:20+08:00；`ai.profiles[0]`：`profileId=byok`、`providerType=deepseek`、`baseUrl=https://api.deepseek.com`、`model=deepseek-flash`、`wireApi=openai`、`authMode=secret`、`secretRef` 掩码 len=49，前缀 `windows-credential:`、后缀 `-key`（与 `windows-credential:ProofRail/byok/copilot-api-key` 长度一致）；`chain={id:go-minimal, profile:minimal}`；`channels=[sessionbridge-visible→byok]` | 与〇.5 腿 1 输出形态一致（未打印秘密） |
| `tmp` 顶层 | `.gitkeep`、`byok-chain.json`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/`；`P133-*` 已不在 | 与步骤 0 预期一致 |

## 2. §12.4 按比例抽查窗口

- `docs/DELIVERY_DIRECTIVE.md:1329-1341`：记录块仅登记至 **⑧ P130 判定（不抽）**；口径注记（v1.99）：非必抽正式切片含判定片自身、必抽盲审不计分子、被抽片归零重计。
- P131 报告 `:35`：必抽 1 次（触身份），"不推进比例窗口"；P132 报告 `:90`：盲审必抽 1 次；P133 报告 `:6`："盲审 1（**必抽**、另计 +1）"；P134 报告 `:6`：同（**必抽**、另计 +1）。
- 机械读数：自 P130 新窗起，窗口内非必抽计数 = **仅 P130（1 片）**，P131–P134 均必抽不计；窗口未满 4 片 ⇒ **P135 不触发按比例抽位**；但 P135 触「身份/所有权/停机」⇒ **必抽盲审 1 次无论如何成立**。
- 歧义/缺口：**P131–P134 的逐片判定行未登记到 §12.4 记录块**（P131/P132 仅在各自报告记载；P133/P134 报告未见「按比例」判定句）。依「每片启动前判定并登记一行」存在台账欠账；不自行裁定，交主控/用户处置。

## 3. usage / 结算生产调用链

- usage 严格解码：`internal/adapters/agent_runner_evidence.go` `collectAgentRunnerUsage` + `validateAgentRunnerUsageShape`（`evidence.DecodeStrictJSON`，闭集恰 `calls/tokens/durationMs`，非负）→ `UsageComplete/UsageHash`。
- 结算映射：`internal/adapters/agent_runner_run.go:426-439` `agentRunnerSettlementFor`（completed 且 UsageComplete ⇒ observed，ProviderEvidence=[UsageHash]；否则 unknown）。
- 终局链（生产）：`internal/console/runtime_agent.go:1871`（`agentRunnerBindTasks` 构造 `AgentRunnerTerminalPublisher{Store, CostLedger, RequestRecord, Clock}`）→ `runtime_agent.go:642` `assemblyRuntime.publishTerminal` → `adapters.AgentRunnerTerminalPublisher.PublishTerminal`（intent → `settleTerminalIntent` → `CostLedger.Settle(tickets.SettlementInput{…})` → `RecordCompletion` → `RecordTerminalClosure`）；结算计划内嵌 R/C recordHash：`terminalSettlementIntentFields` 中 `dedupeTerminalEvidence([]string{completion.RecordHash, record.RecordHash}, …)`。**生产调用链已接通，无 test-only 桩**。
- 保留点：`run` 构造的 `CostLedger` 来自 `cli.go:685-695` 磁盘加载的内存 `*tickets.CostLedger`，结算后**未见回写 `cost-ledger.json`**（console 生产代码无 `.Save`/`DurableCostLedger` 引用）；可审计性依赖 terminal-intent 回放记录（含 R/C 哈希与结算字段）。

## 4. G-7 待决问题（磁盘依据）

| 项 | 结论 | 风险 |
|---|---|---|
| G-7-1 `cli.go` 是否必须改 | `AgentRunnerCLIOptions.Identity` 存在但注释 "no CLI flag sets it"（`runtime_agent.go:56-71`）；`cli.go:711` 生产字面量不含 Identity；`runUsage`（`cli.go:492`）无身份旗标 ⇒ 现状 CLI 无法触达非 current | 停点 1 核心裁定（A1 推荐） |
| G-7-2 提升腿 | 本会话非提升（见 §1）；准入状态记录 `elevated=true`、7 权全拒 | 提升腿由用户执行（已裁定） |
| G-7-3「真实计费」口径 | usage 来自本地 stub、闭集解码；结算状态由账本按 observed/estimated/unknown 判定，无真实付费 | 需 e 裁定并如实登记 |
| G-7-4 机器状态 | 准入文件在位有效；byok-chain 形态吻合；**SeBatchLogonRight 不可验证** | 高（见发现表） |
| G-7-5 抽查窗口 | 见 §2：窗口仅 P130 1 片，不触发；P135 必抽盲审成立；P131–P134 账行缺失 | 中 |
| G-7-6 c6slot CLI 可运行性 | `go build -tags c6slot ./cmd/prfrail` ⇒ **exit 0**（9,465,856 B，产物已清理）；`go test -tags c6slot ./internal/adapters -run TestP134PublicationDurabilityWiringC6Slot` PASS；`go test -tags c6slot ./internal/console -run 'TestP134\|IdentitySelection'` ok；`PrebuildReplaySlots` 已在生产 `runtime_agent.go:368` | 可编译可跑；真实 dispatch 仍受 G-7-1 约束 |
| G-7-7 usage/结算链 | 已接通（§3）；缺口 = 结算不回写磁盘账本 | 中 |

## 5. C1 三前置引用核对

- `internal/adapters/agent_runner_replay_store_c6_evidence.go` 存在，`//go:build windows && c6slot`，`init()` 仅 1 条 `{windows, "", RequestCompletion, Injection/ Gate/ Mechanism=true, Counterexample=false}`。
- 默认构建 `agent_runner_publication_durability_default_windows_test.go` 期望证据集为空且全 unproven ⇒ 实跑 `TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` **PASS**；c6slot 构建 `TestP134PublicationDurabilityWiringC6Slot` **PASS**。

## 发现表

| 严重度 | 项 | 证据 | 处置建议 |
|---|---|---|---|
| High（阻断） | `SeBatchLogonRight` 未能验证 | secedit exit 740；LSA `LsaOpenPolicy` winerr=5；`whoami /priv` 无派生特权；会话非提升 | 用户在提升会话执行 `secedit /export /cfg` 并归档 `SeBatchLogonRight` 片段（或重跑〇.5 提升腿），完成后 ③ 复验；**② 不得开工前以「〇.5 已证实」代替本机实测** |
| Medium | §12.4 记录块缺 P131–P134 判定行 | `DELIVERY_DIRECTIVE.md:1338-1341` 仅至 P130；P133/P134 报告无「按比例」句 | 报主控/用户补登（非自裁）；不影响 P135 必抽结论 |
| Medium | 准入状态 `runRoot` 指向已删除的 P133 目录 | 状态文件 `runRoot=…\tmp\P133-S2-BYOK-ACL-ADMISSION\real-tree\run-root`；`agent_runner_admission_state.go` 仅校验路径形状/关系 | 确认无 runRoot 等值校验（`agent_runner_identity_selection.go` 只用于卷前提）即可；如后续引入等值校验需先补状态 |
| Medium | 结算未回写磁盘成本账本 | `terminal_publisher.go` `settleTerminalIntent` 作用在内存 `*tickets.CostLedger`；console 无写回/`DurableCostLedger` | 停点 1 明确「结算可审计」口径（terminal-intent 记录为审计面 vs 账本文件持久化） |
| Low | CLI 无身份旗标（G-7-1） | `runtime_agent.go:67-71`、`cli.go:492,711` | 由停点 1 a 裁定形态（A1/A2/A3） |
| Info | c6slot 构建与三前置证据正常 | build exit 0；两测试 PASS | 保持默认构建 fail-closed |
| Info | byok-chain / 准入文件形态吻合 | 见 §1 | 消费后按起跑消息⑧c 清理 |

- 不可测项：`SeBatchLogonRight` 实际授予（需提升会话）；`agentRunnerAdmissionStateAuthorizes` 实机执行（需运行 Go 程序或后续实现/测试，不在只读范围）。

TEST: BLOCKED
（阻塞项：`SeBatchLogonRight` 无法在非提升会话验证——secedit exit 740、LSA winerr=5；须用户在提升会话补证后复验。）
