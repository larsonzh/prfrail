# P128 议题③ 评估证据：OB-161 回执件机制

- 裁定：用户 2026-12-18 停点 1 a③ —— **只评估 + 数据点归档**（P126/P127/P128 三片即时回执件；案 A 即时落盘为主、案 B transcript 扩展仅作对账候选）；不落工具、不改 R7.1；OB-161 维持「待议」；② 不派。
- 依据：`docs/DELIVERY_DIRECTIVE{,_EN}.md` §7.5 R7.1（六字段 `{role, model, stage, startedAt, reason, retryOf}`）；§12.4 OB-161；§11.3（子代理结果正文落盘义务、派单表机械读取）。

## 1 OB-161 现象与现状

- OB-161（2026-12-16 登记，首例 P125 ⑦ r4 R4-02）：现有 transcript 的 `tool.execution_complete` 只携带 `{toolCallId, success}`、不含 `result`，R7.1 六字段无法在 transcript 中机械逐次登记；汇总与最终消息不能替代逐次回执。
- P125 §8 结论：成本审计「不具备（R7.1 缺口；OB-161 待议）」；P124 §18 亦不估算逐次成本。
- 现有缓释实践（起跑消息执行项）：主控在每次 `runSubagent` 后即时落盘六字段 JSON 至 `06-dispatch-receipts/`。

## 2 三片即时回执件数据点（机械校验）

| 证据包 | 回执件数 | 六键齐全缺失数 | `retryOf` 非空数 | 说明 |
|---|---|---|---|---|
| P126 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` | 22 | 0 | 9 | 22 件均 JSON 可解析、六键齐全；覆盖 ① 双案、② 整改、③、⑤、⑥、盲审、⑦、Neon、GLM、⑧a |
| P127 `S2-ASSEMBLY-IDENTITY-WIRING` | 32 | 0 | 20 | 32 件均 JSON 可解析、六键齐全；覆盖 ② 10 次、③ 4 次、⑦ 5 读、Neon 等 |
| P128 `CANDIDATE-TOPICS-GOVERNANCE`（早期材料时点） | 3 | 0 | 0 | ①-主、①-对照、GLM batch1；作为早期数据点单列，不与后续时点混计 |
| P128 `CANDIDATE-TOPICS-GOVERNANCE`（`02:40:12` 审计快照） | 8 | 0 | 2 | 该时点三片合计 62 件、`retryOf` 非空 31 件（22 + 32 + 8、9 + 20 + 2）；随后续派单已追加，见下行 |
| P128 `CANDIDATE-TOPICS-GOVERNANCE`（最终审计时点） | 17 | 0 | 5 | 对应 `05-gates/receipt-audit.txt` 终值（含 ① 双案、③、⑤ r1/r2、⑥ r1/r2、⑦ Sol r1–r4、Neon 交叉、GLM batch1–3、⑧a/⑧b） |
| 合计（P126 + P127 + P128 终值 17 件） | 71 | 0 | 34 | 机械校验来源：本片 `05-gates/receipt-audit.txt`（由主控以只读脚本生成）；三片分项 22 + 32 + 17 = 71，`retryOf` 非空 9 + 20 + 5 = 34 |

- 时点口径：上表 P128 早期 3 件、`02:40:12` 快照 8 件与终值 17 件分列；最终件数以终值 `receipt-audit.txt` 为准。
- 说明：P126/P127 的回执件为 ⑧a 归档件，已受各片证据包 MANIFEST/SHA256SUMS 保护；P128 回执件在 ⑧a 迁入本片证据包并重算清单。
- 局限性（如实记录）：`startedAt` / `reason` / `retryOf` 由主控在派单时刻填写，属主控自陈；可与派单表机械读取 stdout（§11.3）及最终消息归档（§4.1）并列互证，但不能单独证明调用真实发生。`retryOf` 非空仅说明存在重发/整改复审关系，不等于 transcript 级机械审计。
- 历史兼容注记：P126 两件 ① 回执共用 `stage = "01-design"`（`01-design-main.json` / `01-design-compare.json`）；P127/P128 无重复。若未来案 A 工具要求 stage 唯一，需兼容 P126 历史两件或改用文件名主键。

## 3 候选修复对比

| 维度 | 案 A：派单即时落盘回执件 | 案 B：transcript 扩展解析 |
|---|---|---|
| 机制 | 主控每次 `runSubagent` 后立即写六字段 JSON 至 `06-dispatch-receipts/` | 依赖 VS Code / 扩展侧改造 transcript 形态 |
| 控制权 | 主控完全可控、零外部依赖 | ProofRail 无控制权、不可控 |
| 六字段 | 可逐次完整落盘；`retryOf` 可指向本片既有 stage | 源事件可能缺少 `reason` / `retryOf` 等字段，无法仅靠解析恢复 |
| 成本 | 每派单一次小文件写入 | 不可估、跨仓库改造 |
| 机检面 | JSON 可解析、六键齐全、stage 唯一、与派单表/最终消息归档可对账 | 本仓不可机检（依赖外部 transcript） |
| 风险 | 主控自陈字段误填 / 调用完成到落盘之间中断 | 形态不确定、改造不可行 |

## 4 评估结论（只评估，不改规则）

- **案 A 为主**：作为可操作、可机检的仓库内持久化形态继续执行；其数据点从 P126/P127 的 54 件 + P128 已落盘件数累计（时点分列见 §2），已证明可逐次落盘、六键齐全、`retryOf` 可链。
- **案 B 仅作对账候选**：作为未来 transcript 扩展后的交叉核验手段，不纳入本片实施范围。
- **不落工具**：本片不新增 `tools/` 脚本、不改 R7.1、不改 §7.5 / §11.3 规则实体；OB-161 维持「待议」。
- **后续**：是否将回执件义务固化为条款/工具，由用户另行裁定（若立项，须另立治理片并登记 ② 与审查链）。
- 本片已按裁定在每次 `runSubagent` 后落盘回执件（OB-161 连带执行项），其逐次数据点随审查推进继续追加并归档。
