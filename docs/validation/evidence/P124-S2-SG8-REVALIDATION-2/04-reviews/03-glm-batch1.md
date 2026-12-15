GLM-BATCH1: COMPLETE

**一致项**（均以磁盘原文实读/grep 精确行号验证）：
1. **P123 四跳+深拷贝在库**：`runtime_agent.go:71`（`AgentRunnerCLIOptions.Identity`）→ `agent_runner_replay_dispatcher.go:50`（`ProcessConfig.Identity`）→ `chain/agent_runner_launcher.go:42`（`LaunchRequest.Identity`）→ `agent_runner_pinned_cli.go:294/:306`（`guard.StartManaged` `ProcessSpec.Identity`）；各跳 `copyAgentRunnerProcessIdentity`（dispatcher `:56`、console `:1507`）nil 保持/空切片保持非 nil；`agent_runner_replay_dispatcher.go:212/:222`（launchRequest 构造+深拷贝）、`runtime_agent.go:1522/:1535`（run 请求深拷贝）均吻合。
2. **生产无身份选择面**：`cli.go:721` = `AgentCLI: AgentRunnerCLIOptions{`，仅设 Executable/Version/VersionArgs/RunArgs/EnvAllow/Timeout/MaxLogBytes，无 Identity、无 CLI 旗标 ⇒ 零值 current。
3. **Step 6b current-only**：`agent_runner_policy.go:768/:775`（observeDomain → `VerifyManagedAgentCannotWritePolicyDomainHandles`，HANDLE-form 无身份参数 = current wrapper）、`:986/:987`（`agentRunnerObserveManagedWriteProof` seam 同 wrapper）；身份感知入口 `agent_runner_policy_write_guard_windows.go:95` 全仓仅两个 `_test.go` 调用，生产零调用方；`CONTRACTS.md:231`「接入由后续子片协议先行定义，当前生产仅按四槽域执行」逐字吻合。Step 6b `:380` 先于 Step 8 引擎 `:499`（grep 精确）。
4. **双平台不可达**：`agent_runner_replay_store.go:382/:386-387`（`PublicationDurability() != Proven` 即拒、不创建 R）；`_windows.go:5-8` unproven、`_unix.go:7-14` proven；`guard/process_linux.go:63-69` 非 current 一律 `ErrSpawnOwnership` 拒绝。
5. **A7③ FileID 锚点**：`agent_runner_policy_write_guard_windows.go:654`（digest 聚合）/:807/:836（before/after `FileIDAt`）/:848-849（观测行 `"id:" + identity`）全部吻合。
6. **七项口径与 P121 基线同构**：① 通过（profileConfigHash `a718e384…379a67c` 与 P121 一致）、② R-1（五键 PRESENT=False、ProofRail MATCHES=0）、③–⑦ 结构性不可执行 fail-closed、判定式 `P1∧P2∧P3 = false`、不宣称解锁——归因链（P112 §2/§3、SECURITY、CONTRACTS:231）与措辞沿用正确。**未发现「未执行写成通过」**；⑥ 明确「窄替代不满足字面契约，只登记不判通过」。P121 时点 `:376/:465` → P124 用 `:380/:499` 系 P123 接线后行号漂移的正确更新，非错标。

**偏差或风险项**：
- 【唯一实质偏差·笔误级】`seven-items.md` 结构性归因锚点与 `input-package-shared.md` A1 写 `runtime_agent.go:1661`，磁盘实际 `func agentRunnerProcessConfig` 在 **`:1660`**（grep 精确；Identity 深拷贝行 `:1666`；P123 报告 §3 写 `:1660` 正确）。指向函数正确，仅行号 −1。
- 【范围引用可接受】`_windows.go:5-8` 中 unproven 字面在 `:6`、`_unix.go:7-14` 中 proven 在 `:8`，属函数范围引用，不算错标。
- 【未核项】A4 引 `agent_runner_replay_store_c6_windows_test.go:1250`（c6slot 激活不改耐久）与 ce1/ce2/ce3/ce4、05-gates 读数件本次未逐一复核（属 batch2/机械核对面）。

**结论**：七项口径判定/归因与磁盘证据一致，四跳接线、current-only、双平台拒绝、协议先行边界全部成立；仅 1 处行号笔误（`:1661`→`:1660`），无锚点错标、无「未执行冒充通过」，batch1 核对通过。