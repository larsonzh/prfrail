## Section A 范围

- 盲隔离只读核验：未读取任何 ⑤/⑦ 评审结论；未修改磁盘。
- 输入覆盖：P122 报告对、①方案书、停点裁定、P121/P114事实源、台账及门禁。

## Section B 发现

- **F-1（Medium）G7-f 格式门失败**：报告对将 [dispatch 行](docs/validation/s2-pre-reassessment.md#L228)逐字写入 `INDEPENDENT SCAN`，但没有闭合的 ```sixstage 围栏；`G7-f` 原文逐字引用为 `names INDEPENDENT SCAN but carries no ```sixstage fence`；EN 对亦同。
- **F-2（Evidence gap）§8 第 4 件证据未形成三时点原始证据链**：[前后恒等申明](docs/validation/s2-pre-reassessment.md#L136)只有当前磁盘/HEAD 核对，当前工作区不存在 `docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt` 与 `09-gate-readings.txt`。
- G7-b 当前为预期时点红灯：报告明确预告 [③ 时点红](docs/validation/s2-pre-reassessment.md#L176)，当前门禁实际 `TOTAL_FAIL=2`，其中红灯之一来自工件未落盘/未暂存；不能据此判定门表本身改动。
- 未发现实质改判或解锁：[结论摘要](docs/validation/s2-pre-reassessment.md#L10)仍保持 S-G1 不通过、S-G8 blocked，未改写门表状态。

## Section C 证据与推理

- 判定式与 P121 口径一致：[P121 false 结论](docs/validation/s2-sg8-revalidation.md#L10)、[逐因子结论](docs/validation/s2-sg8-revalidation.md#L53)，与 P114 [判定式](docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md#L64)、[路线图子片 5](docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md#L72)一致。
- 磁盘锚点确认：`AgentRunnerProcessConfig` 无身份字段 `[type at line41](internal/adapters/agent_runner_replay_dispatcher.go#L41)`；[ProcessSpec literal](internal/adapters/agent_runner_pinned_cli.go#L294)无 `Identity`；[Step 6b](internal/console/runtime_agent.go#L376)先于 [Step 8](internal/console/runtime_agent.go#L465)。
- 门表双文件机械读数完全吻合：
  - `docs/validation/s1-exit.md`：SHA256 `0786414927...A4FC`、bytes 10221、LF 76、BOM true；
  - `docs/validation/s1-exit_EN.md`：SHA256 `6CF72DCA...C8A`、bytes 11792、LF 76、BOM true。
- 两文件的 HEAD blob 与磁盘 blob 相同；`git diff`、`git diff --cached` 均无受保护路径。
- CN/EN 均为 BOM+LF、CR=0、233 LF；十五个章节编号与行形状等价，关键判定式、P121/P114 锚点和门表 Hash 均覆盖。
- 当前门禁：`SELFTEST: PASS 849/849`；tree `changed=4`；G1-a、G3(a)、G4b、G6-4 PASS；G7-b、G7-f FAIL；`TOTAL_FAIL=2`。
- 基线核实：`HEAD=origin/main=a2fd2a5`；准则磁盘版本为 v1.96；受保护门表、准则、契约、schema 路径均无状态变化。

## Section D 可证伪性审计

- 若 P122 工件落盘并暂存后 G7-b 保持红且缺陷不来自未暂存，证据链结论需升级。
- 若报告对补闭合五段 `sixstage`围栏或合法固定跳过声明且 G7-f 仍依赖已产生证据，或本轮 gate 后仍有 F-1，报告格式结论成立。
- 若未来复验出现 P1/P2/P3 全真、真实 dispatch、completed、计费记录且门表状态改写，则本片维持建议失效并进入重评。
- 若门表 Hash 不再一致、受保护文件出现 diff，或 CN/EN 关键锚点漂移，零改动结论立即推翻。

## Section E 无法验证与推翻条件

- 无法核验未来 ⑧a/⑨ 的暂存结果、CI 回执、以及报告声称的步 0/⑧b/⑨ 三时点原始读取；当前仅能核验 HEAD 与磁盘当前态相等。
- 无法验证未落盘的 P122 evidence pack、`08-gate-table-zero-change.txt` 和 `09-gate-readings.txt` 是否与报告逐字一致。
- 若进程装配确实补传受管身份、Step 6b 后 Step 8 可达、permit/run 正向产物出现，则推翻 P121 当前判定式的适用前提。
- 若 G7-f 补合法围栏或 skip声明、G7-b 工件落盘并暂存后 gate 全绿，F-1/F-2 分别视为已闭合；未闭合前不宣称 PASS。

INDEPENDENT SCAN: FINDINGS
