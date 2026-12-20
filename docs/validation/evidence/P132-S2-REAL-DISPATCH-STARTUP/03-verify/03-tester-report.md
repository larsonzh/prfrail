# ③ 事实核对报告（P132 S2-REAL-DISPATCH-STARTUP）

## 核对结果

1. **PASS**
   - `internal/console/cli.go:721-722`：第 721 行 `AgentCLI: AgentRunnerCLIOptions{`，第 722 行 `Executable: agentCLIPath,`；结构体字面量内没有 `Identity` 字段。
   - `internal/console/agent_runner_identity_selection.go:16`：`var ErrAgentRunnerIdentitySelectionRefused = ...` ✅
   - `internal/console/runtime_agent.go:220`：`if err := agentRunnerValidateIdentitySelection(options.AgentCLI.Identity, runtime.GOOS); err != nil` ✅
   - `PublicationDurabilityFor` 定义于 `internal/adapters/agent_runner_replay_store.go:88` ✅（`resolvePublicationDurability` 在 `:95`）
   - `agent_runner_replay_store_windows.go`：注释块实际在 **:7-9**，函数 `replayStorePublicationDurability` 在 **:10-12** ✅（函数与用户裁定一致；注释与括注 `:5-10` 不一致，见发现 1）
   - 方案书的 `agent_runner_replay_store.go:382/:386-387`（实测属 `readBoundEvidence`）与 `_windows.go:5-8`（第 5 行是 `import "runtime"`）确为不实引用 ✅
2. **PASS**：`docs/CONTRACTS.md` `:184`、`:237`、`:239`、`:267`、`:269`、`:352-354`；`docs/CONTRACTS_EN.md:233` —— 全部与磁盘实测行相符。
3. **PASS**：`docs/validation/validation-report-P117.md:21` 与 `:100` 载明 `icacls /grant *SID:M` 合并改写同 SID 显式 deny（目录 `0xD0146→0xC0040`、文件 `0xD0116→0xC0000`）；EN 同段 `:21/:100` 可复核。
4. **PASS**：台账 P132 段（`REMAINING_SLICES.md:3373` 起 / `_EN.md:3360` 起）字段与 P131 段同形齐全；`git diff --numstat` = 26/0 对 26/0 对称；起跑登记与停点 1 裁定行含五项全采、子项 3 = b、主线 A2→耐久前片→A3、⑦ = 案 A、[PILOT] 不点、b 采纳/c 采纳/d 确认/e 确认、提升腿口径与停报条款确认；D = 1（v112 违规已 `git restore`）在状态行与裁定行均有披露。
5. **PASS**：裁定行与 `02-stop1-candidates.md` 及用户裁定要点逐项一致。
6. **PASS**：`git status --porcelain` 仅 `docs/t027/REMAINING_SLICES{,_EN}.md` 两项 M；`CHECKLIST_v112.md`、`s1-exit{,_EN}.md`、`CONTRACTS{,_EN}.md`、`DELIVERY_DIRECTIVE{,_EN}.md`、`schemas/`、`tools/gates/**` 的 `git diff` 均空；fixtures 基线由 `tools/contracts/contracts.test.js:89` 断言 157，该文件未改动。两份台账编码为 BOM=True、CRLF=0，符合规范。
7. **PASS**：方案书与候选件无自行判 S-G 门、宣称解锁或改写门表的越界措辞；`01-proposal-r1.md:15/49` 明写「必要非充分、不得宣称解锁」「不构成任何门表更新或解锁声明」；`:32` 仅写「产出 S-G1/S-G8 复验输入」。所引 P122 §4、P125 §5、P127 §3.1/§3.2、P131 §5.1/§5.5 标题均存在。

## 发现

- **Low-1**：用户裁定括注与台账转录的 `_windows.go` 注释锚 `:5-10` 与磁盘不符（实测注释 `:7-9`、函数 `:10-12`）。台账按裁定原文逐字转录，非主控擅改；建议 ⑧a/⑨ 在方案书修正说明中按磁盘原文记为「注释 `:7-9`、函数 `:10-12`」。
- **Info-1**：方案书已被裁定否定的旧锚 `agent_runner_replay_store.go:382/:386-387`、`_windows.go:5-8` 仍保留在 `01-proposal-r1.md` 正文（未回写）；建议 ⑧ 报告正文引用时改用 `:88` 与 `:7-9/:10-12`。
- **Info-2**：`cli.go` 结构体字段名为 `AgentCLI`（类型 `AgentRunnerCLIOptions`）；方案书行号与「无 Identity 字段」结论正确。

TEST: PASS WITH FINDINGS
