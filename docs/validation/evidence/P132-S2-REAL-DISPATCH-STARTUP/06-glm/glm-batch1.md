## 核对表

| 锚点 | 磁盘实测 | 判定 |
|---|---|---|
| `cli.go:721-722` | `AgentCLI: AgentRunnerCLIOptions{Executable: agentCLIPath,…`，全字面量（至 ：733：Version/RunArgs/EnvAllow/Timeout/MaxLogBytes）无 `Identity` 字段 | 相符 |
| `agent_runner_identity_selection.go:16` | `var ErrAgentRunnerIdentitySelectionRefused = errors.New("AgentRunner identity selection refused")` | 相符 |
| `runtime_agent.go:220` | `agentRunnerValidateIdentitySelection(options.AgentCLI.Identity, runtime.GOOS)` 调用点，位于 Step 0 之前（注释 ：216-219 明写 zero footprint） | 相符 |
| `agent_runner_replay_store.go:88` | `func PublicationDurabilityFor(...)` 定义行；上方注释 ：85-86 明写「Production evidence is empty, so this resolver is unproven on every platform and class today」 | 相符（「空证据集⇒恒 unproven」的正确落点） |
| `agent_runner_replay_store_windows.go:10-12` | `func replayStorePublicationDurability()` → `PublicationDurabilityFor(runtime.GOOS, "", RecordClassRequestCompletion)`；注释 ：7-9 明写恒 unproven | 相符（正确落点） |
| `agent_runner_replay_store.go:382/:386-387` | `readBoundEvidence` 内 `store.mu.Lock()` 与 boundDirs 缺目录错误返回，与耐久解析无关 | **不符，已裁定不实** |
| `agent_runner_replay_store_windows.go:5-8` | `import "runtime"` + 注释前两行，非函数落点（真落点 ：10-12） | **不符，已裁定不实** |
| `CONTRACTS.md:184` | 探针许可三态段：「线性化点是标记文件的 `O_CREATE\|O_EXCL` 创建加 `Sync` 成功」 | 相符 |
| `CONTRACTS.md:237` | 供给纪律句：「观测因发现 mutation right 判 REFUSED 时不得作为准入证据（仍仅供拒绝证据携带）」 | 相符 |
| `CONTRACTS.md:239` | 「生产身份选择面边界」：三前置 + fail-closed + 不静默降级为 current（= C1） | 相符 |
| `CONTRACTS.md:267-269` | A5 postflight（六枚事实互异、`evidence[2..7]` 重建）+ A6（usage 严格解码、任一缺口不得 completed） | 相符 |
| `CONTRACTS.md:352-354` | 「Sandbox 检查位于 probe permit 认领之前」，拒绝不耗一次性配额、不得 spawn | 相符 |

## 说明
方案书全部语义主张均能在磁盘找到对应落点；唯一缺陷是子项 3 引用的耐久锚 `agent_runner_replay_store.go:382/:386-387` 与 `_windows.go:5-8` 为不实行号（正确落点为 `:88` 与 `_windows.go:10-12`），与用户裁定一致，其余锚点全部相符。

GLM-BATCH1: FINDINGS
