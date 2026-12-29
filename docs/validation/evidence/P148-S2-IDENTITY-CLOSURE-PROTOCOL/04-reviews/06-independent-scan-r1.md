# 归档件 — ⑥ r1 独立扫描（independent-reviewer / MAI Code 2 Flash）（逐字转录）

- 档案：`04-reviews/06-independent-scan-r1.md`；回执：`06-dispatch-receipts/06-role6-r1.md`
- 来源：会话日志 `transcripts/4689b71f-….jsonl` 第 2853 行（assistant.message，逐字转录、未改写）
- 说明：本件为评审轮次的原样输出；结论行与严重度口径以本件为准。

---

**核验清单**
1. **数值真伪 — FAIL**
   - `git diff --numstat`: CN/EN 均 `3/3`，对称。
   - 工作区 SHA：CN `22076cc5…`、EN `ecddbace…` 与修订记录一致；HEAD blob：CN `31d7b59f…`、EN `d5f3a69b…`一致。
   - HEAD commit 为 `93e8630499cfab93631b5bdea34650fe06730526`，不是修订记录中的 blob SHA。
   - `contracts.diff` 90,034 字节，SHA256 `2efa6e00…`，与真实 diff 逐字节相同。
   - 实际 LF 行数 CN/EN 均为 `416/408`；③ 报告声称的 `417/409` 有误。

2. **守恒句与结构 — PASS**
   - 五名闭集、R2、P137 `terminals/` 纪律句、`writeReplayRecordNoReplace` 在工作区与 HEAD 各为 1 次且逐字一致。
   - 附件 C 表头后整段 SHA：CN `2f79528e…`、EN `46317db1…`，工作区与 HEAD 完全相同。
   - 附件 C 表体未新增或删除行。

3. **双语对称 — PASS**
   - 变更行 CN `[245,247,310]`、EN `[239,241,298]`。
   - 句级对应无漏句、错位或新增单侧断言。
   - EN 草案仅有已记录的两处笔误，不属于落地契约漂移。

4. **代码锚点 — FAIL**
   - `launch-<requestId>` + `ValidID`：[agent_runner_replay_dispatcher.go:379](internal/adapters/agent_runner_replay_dispatcher.go#L379)、[event.go:266](internal/evidence/event.go#L266) 实测一致。
   - `launches/identity.<launchId>.jsonl`：[agent_runner_replay_store_launches.go:282](internal/adapters/agent_runner_replay_store_launches.go#L282)。
   - `terminals/terminal-closure.<requestId>.jsonl`：[agent_runner_replay_store_terminals.go:267](internal/adapters/agent_runner_replay_store_terminals.go#L267)。
   - 装配次序：[runtime_agent.go:360](internal/console/runtime_agent.go#L360)、[runtime_agent.go:372](internal/console/runtime_agent.go#L372)，契约中的 `runtime_agent.go:148→181` 为陈旧引用。

5. **越界 / 冻结面 — PASS**
   - `git status --porcelain -uall` 无生产代码、解析器、门表、准则、schemas、fixtures 或 `tools/gates/**` 改动。
   - `git diff --check` 零输出；`git diff --cached --numstat` 空。
   - 因本轮误产物创建的根目录 `0` 已精确删除，状态已恢复基线。

6. **无门解锁 — PASS**
   - 新增行扫描解锁术语均为否定句、既有升级术语或解锁链登记。
   - 未发现 S-G1/S-G8 解锁、等级提升或 `proven` 新兑现宣称。

7. **配套登记 — PASS**
   - ADR-074：CN/EN 均存在，[ADR_REGISTER.md:85](docs/ADR_REGISTER.md#L85)、[ADR_REGISTER_EN.md:86](docs/ADR_REGISTER_EN.md#L86)，实际为 4 列、最大编号 74。
   - 四要素、a–e、K3.1 不派、⑦ 低配、② 升级条款、不得作先例均在位。
   - 台账 P148 实为 17 字段：[REMAINING_SLICES.md:3854](docs/t027/REMAINING_SLICES.md#L3854)，状态为进行中、解锁链“第一环已启动”；DEV_PLAN CN/EN P148 行已在位。

8. **编码 / 门禁 — FAIL**
   - 最终门禁 `TOTAL_FAIL=1`：G4a PASS，G4b `609 unknown=[]` PASS，G6-4 PASS。
   - 唯一 FAIL 为 G8-a：证据包缺少 `MANIFEST.md`、`SHA256SUMS.txt` 和双语报告对。
   - G8-b/G8-c 当前无已触及证据包记录；G9-e 有 6 条 tmp 引用待档位归档。
   - `SELFTEST: PASS 849/849`；sessbridge 状态空。

9. **回执与断言抽查 — FAIL**
   - 03 报告的行数、证据件数、ADR 列数均有独立复核不一致。
   - 04/05 回执 04/05 为临时件，未归档进证据包；05 仍声称的字段数、编码计数需要更正。

**发现清单**

Medium | [tester-report.md:17](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/03-verify/tester-report.md#L17) | 错报 CONTRACTS 行数为 `417/409`；实测工作区与 HEAD 均为 `416/408` LF 行。 | 更正该行，并统一行数口径。

Medium | [CONTRACTS.md:247](docs/CONTRACTS.md#L247) | 陈旧引用 `runtime_agent.go:148→181` 不指向装配次序。 | 改为实测锚点 `runtime_agent.go:360/372` 或删除该行号引用。

Medium | [CONTRACTS_EN.md:241](docs/CONTRACTS_EN.md#L241) | 同一陈旧引用存在于英文契约。 | 双语同步为实测锚点或删除行号。

Medium | [tester-report.md:33](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/03-verify/tester-report.md#L33) | G8-a 证据包未组装：实际 16 件且缺少 MANIFEST/SHA256SUMS，双语报告对也不存在。 | 在⑧a落盘证据包并复跑 G8-a。

Low | [tester-report.md:37](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/03-verify/tester-report.md#L37) | ③ 报告称 ADR-074 为“6 单元格”，实际为 4 列。 | 更正为 4 列/4 单元格；⑤ 已实测发现并纠正。

Low | [tester-report.md:46](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/03-verify/tester-report.md#L46) | 证据件数错报：实际证据包为 11 `.md` + 4 `.txt` + 1 `.diff`，不是 7 `.md`/12 件。 | 按实测重写证据件数。

Low | [05-role5-r2.md:17](tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/06-dispatch-receipts/05-role5-r2.md#L17) | 声称 21 `.md`、台账 16 字段；实际状态侧 19 `.md`，台账实际 17 字段。 | 更正计数口径并保留五类件数说明。

Low | [04-role5-r1.md:1](tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/06-dispatch-receipts/04-role5-r1.md#L1)、[05-role5-r2.md:1](tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/06-dispatch-receipts/05-role5-r2.md#L1) | 两份 tmp 回执为无 BOM + CRLF。 | 归档前统一为 BOM+LF，或明确标记为待清理 temp。

Low | [01-proposal-r1.md:114](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/01-plan/01-proposal-r1.md#L114) | EN 草案存在 `into the slot`/`source:` 笔误，与落地守恒原句不同。 | 修正草案字样或在记录中明确以落地契约原句为准。

**总体结论**

存在 3 项 Medium：陈旧行号引用、错误行数断言、证据包未组装；另有一组 Low 计数/编码口径问题。

INDEPENDENT SCAN: FINDINGS
