## Section A 范围

- 盲隔离只读复扫；未读取或复核 ⑤/⑦ 评审结论正文，未修改任何文件。
- 输入覆盖：CN/EN 报告、证据包、P121 报告及全部指定只读门禁命令。
- 复算范围：`MANIFEST.md`、`SHA256SUMS.txt`、11 件载荷、门表两文件、CN/EN、代码锚点及当前工作区状态。

## Section B 发现

| 级别 | Finding | 判定 |
|---|---|---|
| **Medium** | G7-f 構式残缺 | 两份报告已形成闭合 `sixstage`围栏，但围栏内 Section B 无 `| **High/Medium/Low** |` 严重度表行，当前 gate 持续红。 |
| **Medium** | G7-b 孤立工件引用 | [中文报告](docs/validation/s2-pre-reassessment.md#L255)与[英文报告](docs/validation/s2-pre-reassessment_EN.md#L255)声明 `07-final-review-r1.md`；实际目录只有 05/06 文件。r2/r1 对应工件缺失。 |
| **Medium** | F-2 三时点证据未闭合 | 08/09 已落盘且载荷校验闭合，但缺少步骤 0、⑧b、⑨ 三时点原始快照；`09-gate-readings.txt` 仍是修正前读数，不是最终⑨重跑。 |

## Section C 证据与推理

- F-1 缺围栏缺陷已闭合：CN/EN 各含一个完整 `sixstage`开放/关闭对。
- F-2 工件缺失已闭合：载荷 11 件，校验表 11 件，逐件复算 `11/11 MATCH`，无漏列、无额外载荷；`G8-b` 当前 PASS。
- 门表零改动五件证据：受保护两文件当前 Hash 与报告一致；字节数分别为 10221/11792，LF 均为 76，CR 均为 0；两文件无 unstaged/cached diff，工作区及暂存名录均不含两路径。
- Gate表：`SELFTEST PASS 849/849`；当前 `G1-a/G3(a)/G4b/G6-4/G8-b` PASS，`G7-b/G7-f` FAIL，`TOTAL_FAIL=2`。
- CN/EN：LF 均为 277，BOM 为 1，CR 为 0；`G3(a)` 镜像 parity PASS。
- 判定式引用与 P121 一致；代码锚点实测：[配置结构](internal/adapters/agent_runner_replay_dispatcher.go#L41)无身份字段，[ProcessSpec](internal/adapters/agent_runner_pinned_cli.go#L294)无 `Identity`，[Step 6b](internal/console/runtime_agent.go#L376)早于 [Step 8](internal/console/runtime_agent.go#L465)。
- 边界零改动：暂存范围只有台账、报告对和 P122 证据/工件，无 `internal/`、`schemas/`、准则、契约或门表修改；报告仍为建议口径，无解锁宣称。

## Section D 可证伪性审计

- 补齐围栏内 Section B 严重度表行并重跑，若 `G7-f` 转绿则格式缺陷关闭。
- 补建并暂存或从 artifacts 场中移除 `07-final-review-r1/r2`，若 `G7-b` 转绿则孤立工件缺陷关闭。
- 补齐步骤 0/⑧b/⑨ 三时点 SHA 与差异证据，并用终态重跑覆盖 `09-gate-readings.txt`，若 G8-b 继续 PASS 且三时点恒等，F-2 方可闭合。
- 若受保护门表文件 Hash、字节数、LF 或 diff 发生变化，零改动结论立即推翻。
- 若 P1/P2/P3 真、真实 dispatch/completed/计费产物出现且门表改写，当前维持 blocked 的建议需重评。

## Section E 无法验证与推翻条件

- 按盲隔离要求未核验 ⑤/⑦ 结论；也无法核验其声称工件是否曾存在。
- 无法核验 ⑧b 暂存前快照、⑨ 正式重跑、CI 回执或真实 permit/run；当前结论仅覆盖磁盘与本机 gate。
- 未来若 09 文件由终态 gate 重新生成且三时点证据补齐，本轮 F-2 判定可逆转。
- 若门禁或受保护文件状态变化，或报告改称解锁，PASS 结论不得成立。

INDEPENDENT SCAN: FINDINGS
