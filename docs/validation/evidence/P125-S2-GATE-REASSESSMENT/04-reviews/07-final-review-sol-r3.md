# P125 S2-GATE-REASSESSMENT · ⑦ 终审主读 r3（GPT-6.2 Sol Max 深度档）

元信息：2026-12-16；`independent-reviewer`；模型与档位按派单声明，未独立核验。  
只读声明：未创建、修改或删除文件，未执行命令，未改暂存区，未提交、未推送。探针：**0**。

## A 范围

复核 r2 与 Neon 的整改、双语报告、证据包、台账与 DEV_PLAN，以及门表零改动和边界声明。不重新裁定 S-G1 或 S-G8。

## B 发现

| 编号 | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| R3-01 | High | [09 取证](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/09-gate-readings.txt#L11)、[生成脚本](tmp/P125-S2-GATE-REASSESSMENT/make-final-gates2.js#L63)、[台账](docs/t027/REMAINING_SLICES.md#L3236) | 09 自称 ⑨ 终值，index/tree 却仍记 `changed=37`，与当前派单的 38 件不符。脚本只动态读取 Git 文件数，门禁结果及 SELFTEST、构建、测试结果均为模板常量。派单所述 index/tree 绿灯不能证明 09 是终值原件，也不证明本地 ci 与测试终值。 | 最终暂存后留存三作用域原生输出与测试日志；区分本地 ci 所覆盖的提交和推送后 CI。按实测同步 09、台账及包校验。 |
| R3-02 | Medium | [§11 成本自查](docs/validation/s2-gate-reassessment.md#L275)、[R7.1](docs/DELIVERY_DIRECTIVE.md#L891) | 仍用零探针解释无逐次审查账单，以派单表和归档原文代替会话计量。两者能证明有哪些结论，不能证明重发去重或实际消耗。 | 分列探针与审查计量，按会话调用回执逐项登记；不可取得的账单如实注明，不推断为零。 |
| R3-03 | Medium | [§11 盲审自查](docs/validation/s2-gate-reassessment.md#L278)、[盲审原文](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-blind-review.md#L8)、[§7.3](docs/DELIVERY_DIRECTIVE.md#L838) | 盲审原文仅称未把前轮结论作为判定依据，不等于未读取；当前说明也没有证明输入按 §7.3 过滤。未附清单、未采信前轮结论、输入已消毒是三件不同的事。 | 按原文收窄盲态声明，补脱敏后的输入清单及过滤记录；无法取证则明确标注。 |
| R3-04 | Low | [§14 派单表](docs/validation/s2-gate-reassessment.md#L346)、[⑧ 定稿 r2 回执](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/08-documenter-final-message-r2.md#L41) | ⑧ 结论列仍写交付内容，未列定稿 r1/r2 的 `DOCS: FINDINGS`；末尾 `DOCS: DONE` 有初稿原文依据，但未区分轮次。 | 双语分列初稿与定稿结论，并同步发现索引中的归档状态。 |
| R3-05 | Low | [§12 注记](docs/validation/s2-gate-reassessment.md#L284)、[v105 快照](docs/t027/CHECKLIST_v105.md#L36) | 快照登记了 P124 补录提交 `1ae1437`，未在自身正文登记快照提交 `fbfa79f`。 | 将后者单列为 P125 基线，不归作 v105 正文已登记的事实。 |

## C 证据与推理

| 前轮条目 | 判定 | 核对依据 |
|---|---|---|
| R2-01 | PASS | Neon、①③ 最终消息、⑧ 初稿与定稿回执、步骤 0 三份日志均可在包内定位。 |
| R2-02 | PASS | §6、§6.1、§6.2 与 08 的基线及 ⑨ 重跑前复读口径一致；09 的终值缺口另见 R3-01。 |
| R2-03 | PASS | §9 将全文件六形状限定于报告对；台账与 DEV_PLAN 双语条目实存，对称读数据 ⑧ 取证。 |
| R2-04 | FAIL | 四项结构与 Info/Low 对照已补；成本机械审计和输入消毒仍未闭合，见 R3-02、R3-03。 |
| R2-05 | PASS | §1 的两门建议均有行内完整限定，CN/EN 一致。 |
| R2-06 | PASS | GLM 结果指向 `06-glm/`；§14 不再将其指向 `04-reviews/`。 |
| Neon F-1 | PASS | 原漏列路径已补齐，磁盘、包索引与双语 §13 的路径集合闭合；不代表本轮完成逐件哈希复算。 |
| Neon F-2 | PASS | 08 已区分双时点，§6.2 不再声称在 ⑧b 前复读。 |
| Neon F-3 | PASS | r2 已归档并入索引，③ L-1 至 L-5 齐，§12 已补 P124 提交链出处；注记的额外误述见 R3-05。 |
| Neon F-4 | PASS | ⑧ 初稿及定稿 r1/r2 原件已在 `04-reviews/` 并纳入清单。 |
| Neon F-5 | PASS | 两版 §2 均改指包内停点裁定源件。 |
| Neon F-6 | PASS | 三份基线保持原样，MANIFEST 已注明 CP936 捕获痕迹。 |
| Neon F-7 | FAIL | §13 尾注已修正，§14 的 ⑧ 结论列仍未逐轮反映原文，见 R3-04（Low）。 |

- **报告对**：文本六形状一致：总记录各 350，标题位置及级别各 34 项，`**` 各 126，竖线各 486，空白项各 82，反引号各 452。禁用措辞只在按规则豁免的 `sixstage` 原文内命中。§1、§4.5、§4.6、§5 的建议逐处标注，且明确下次复验不自动改门。§9 正文区分 ④ 实读、⑨ 重跑和推送后 CI。§11 的已处置锚点与旧口径 grep 两项写明原因或证据路径。
- **证据包**：[MANIFEST](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/MANIFEST.md)、[SHA256SUMS](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/SHA256SUMS.txt) 与磁盘路径逐项对账：30 个载荷、2 个索引；`04-reviews/`、`05-gates/`、`06-glm/` 分别有 14、6、3 件。两版 §13 各 38 项、无重复，覆盖包内全部 32 件及包外 6 份文档。尾注已明确追加工件须同轮重算。
- **回写与边界**：[CN 台账](docs/t027/REMAINING_SLICES.md#L3219)、[EN 台账](docs/t027/REMAINING_SLICES_EN.md#L3206) 各有一处 P125 状态及完成记录；[CN DEV_PLAN](docs/DEV_PLAN.md#L231)、[EN DEV_PLAN](docs/DEV_PLAN_EN.md#L232) 各有 P1.9 条目。[08 取证](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt#L6) 的门表哈希、字节数、LF 计数与 §6 一致，记录工作区及暂存 diff 均为空。§13 不含门表、准则、契约、schema、实现或冻结件；P124 临时目录仍在。

## D 可证伪性

最终暂存集的原生 stdout 若能对应实际路径、门禁与测试结果，并取代 09 的模板摘要，R3-01 可关闭。补齐可核验的会话计量、输入脱敏及逐轮结论记录后，可分别复核其余发现。任一载荷缺列、摘要失配、边界外路径有 diff，或门表哈希变化，均推翻相应核对结论。

## E 无法验证与推翻条件

按[准则 §7.3 的工具面限制](docs/DELIVERY_DIRECTIVE.md#L844)，本轮未独立复算最终 30 个载荷的原始字节 SHA256，也未在字节层复验 BOM+LF；BOM+LF 与 `numstat` 有 [⑧ r2 快照](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/08-documenter-final-message-r2.md#L11)作旁证，不冒充最终读数。请主控在最终归档后提供逐件实际哈希及字节数、编码扫描、完整暂存差异与门禁原始输出。`sessbridge` 当前状态、P124 临时目录内容恒等、⑩ transcript/stdout、推送后 CI 和提升腿未作本轮实测。High 与 Medium 项阻断收口；Low 不单独阻断。

RE-REVIEW: FINDINGS
