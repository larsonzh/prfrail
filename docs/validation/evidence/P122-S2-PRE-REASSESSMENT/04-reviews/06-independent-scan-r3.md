## Section A 范围

- 盲隔离只读复扫；未读取或复核 ⑤/⑦结论，未修改文件。
- 输入覆盖：[P122 CN 报告](docs/validation/s2-pre-reassessment.md)、[P122 EN 报告](docs/validation/s2-pre-reassessment_EN.md)、证据包、[P121 报告](docs/validation/s2-sg8-revalidation.md)、只读 gate/status/diff 命令。
- 扫描对象：切片证据是否自洽成立，不自行改判或宣称解锁。

## Section B 发现

- 本轮结论：`PASS`；未发现需升为新 FINDINGS 的切片内容缺陷。
- 唯一红项 `G7-c` 是时点说明：报告 §9 的上一轮嵌入转录在 [CN L170](docs/validation/s2-pre-reassessment.md#L170)、[CN L171](docs/validation/s2-pre-reassessment.md#L171)、[CN L172](docs/validation/s2-pre-reassessment.md#L172) 保留三行缺 `disposition` 的 finding；EN 同位。该围栏将由本轮 r3 终版替换，故不计为新实质发现。
- `G7-b`、`G7-f`、`G8-b` 均已现地通过；本轮未出现解锁或门表改写证据。

## Section C 证据与推理

- 判定式与 P121 一致：`S-G8-unlockable := P1 ∧ P2 ∧ P3 = false`，见 [P122 判定式](docs/validation/s2-pre-reassessment.md#L11)。
- 四反例引用：[①守恒](docs/validation/s2-sg8-revalidation.md#L46)、[②身份回归](docs/validation/s2-sg8-revalidation.md#L47)、[③ S1 同身份对照](docs/validation/s2-sg8-revalidation.md#L48)、[④平台等价](docs/validation/s2-sg8-revalidation.md#L49)均与 P121 原文一致。
- 代码锚点实测：`AgentRunnerProcessConfig` 在 [L41](internal/adapters/agent_runner_replay_dispatcher.go#L41) 无身份字段；[Pinned CLI ProcessSpec](internal/adapters/agent_runner_pinned_cli.go#L294) 无 `Identity`；[Step 6b](internal/console/runtime_agent.go#L376) 先于 [Step 8](internal/console/runtime_agent.go#L465)。
- 门禁现地读数：`SELFTEST PASS 849/849`；tree `changed=22`、`TOTAL_FAIL=1`；唯一红项为 `G7-c`，`G7-b/G7-f/G7-g/G8-a/G8-b` 均 PASS。
- 门表零改动五件证据：
  1. 暂存范围仅台账、报告对与 P122 evidence，22 件中无门表件。
  2. 两受保护门表文件的 unstaged/cached diff 均为空。
  3. `name-only` 不含两受保护路径。
  4. CN [L141](docs/validation/s2-pre-reassessment.md#L141) 与 EN [L142](docs/validation/s2-pre-reassessment.md#L142) 声明的 Hash、字节数与实际复核一致；LF 均为 76、BOM true、CR0。
  5. 无准则、契约、schema、`internal/`、VM、代理或门表状态改动。
- 受保护 Hash：`0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`、`6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`。
- CN/EN：G3(a) PASS；复核 LF 均为 279、BOM 均 true、CR 均为 0，镜像门通过。
- 证据包：[MANIFEST](docs/validation/evidence/P122-S2-PRE-REASSESSMENT/MANIFEST.md#L1) 与 `SHA256SUMS` 为 14/14；14 项载荷逐件匹配，无缺失、额外、字节或编码不符；G8-a/G8-b 均 PASS。

## Section D 可证伪性审计

- r3 替换报告 §9 后若 `G7-c` 仍红，时点说明转为 FINDINGS。
- 若证据包任一 SHA、字节数、载荷集合或 G8-b 出现不符，PASS 转为 FINDINGS。
- 若受保护门表出现工作区/暂存 diff 或 Hash 变化，五件零改动证据立即推翻。
- 若 P1/P2/P3 有任一实质转真、出现真实 dispatch/completed/计费或报告改称解锁，当前 S-G1/S-G8 建议结论失效。
- 若 CN/EN 镜像、六段围栏或边界零改动回归红，证据包结论不得成立。

## Section E 无法验证与推翻条件

- 按盲隔离未核验 ⑤/⑦结论正文，无法证明其转审结论在隔离外无独立缺口。
- 未重跑真实 permit/run、BYOK、VM 或 CI；本轮结论仅覆盖当前磁盘、暂存范围、本机 gate 与已归档证据。
- 步骤 0、⑧b、⑨ 的历史原始快照不能追溯式完全复验；[09-gate-readings](docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/09-gate-readings.txt#L1) 只能作为时点工件读取。
- 推翻条件为 r3 替换未落地、G7-c 持续红、门表或边界变化、证据包不自洽、P121 判定式前提改变，或报告改写门表状态。

INDEPENDENT SCAN: PASS
