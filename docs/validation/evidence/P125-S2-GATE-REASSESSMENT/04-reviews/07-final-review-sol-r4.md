# P125 S2-GATE-REASSESSMENT · ⑦ 终审主读 r4（GPT-6.2 Sol Max 深度档）

元信息：2026-12-16；`independent-reviewer`；模型与档位按派单声明，未独立核验。  
只读声明：未创建、修改或删除文件，未执行命令，未改暂存区，未提交、未推送。探针：**0**。  
额度说明：本片 ⑦ 主读额度 1+3（r1–r4）已用尽，按该轮意见报裁定，不自行加轮。

## A 范围

P125 ⑦ r4 只读复核。**R3-01、R3-02 未闭合，阻断收口；R3-03、R3-04 的原整改点已闭合，各有一项非阻断残余；R3-05 已闭合。**

## B 发现

| 编号 | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| R4-01（R3-01） | High，阻断 | [09 终值](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/09-gate-readings.txt#L12)、[发现索引](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/findings-index.md#L51) | 原始输出已补齐，但 09 的 index/tree 仍各记 `changed=37`，原始输出均为 `43`。索引却称已回写，双语台账仍将 09 指为终值。 | 按同一最终暂存集同步 09、索引和台账，重算包校验。若归档 r4 改变文件集合，按新集合取证，不沿用 `43`。 |
| R4-02（R3-02） | Medium，阻断 | [报告 §11](docs/validation/s2-gate-reassessment.md#L275)、[R7.1](docs/DELIVERY_DIRECTIVE.md#L891) | 已分开探针 0 与账单不可得，但角色汇总和最终消息不能替代逐次会话调用回执。现有记录不能核验 `startedAt`、`reason`、`retryOf` 等字段，也不能区分重发与整改复审。 | 从会话回执逐次登记 R7.1 六字段；取不到的字段如实标注并报裁定，不将汇总称为机械审计。 |
| R4-03（R3-03 残余） | Low，不阻断 | [报告 §11](docs/validation/s2-gate-reassessment.md#L278)、[盲审原文](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/07-blind-review.md#L8) | 原文只证两份预审件当时可见，不证它们随盲审派单交付。报告仍写成「输入包包含」。 | 双语改为「当时可见」，保留「无过滤记录」，不据此判定已消毒或未消毒。 |
| R4-04（R3-04 残余） | Low，不阻断 | [发现索引](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/findings-index.md#L39)、[中文台账](docs/t027/REMAINING_SLICES.md#L3236)、[英文台账](docs/t027/REMAINING_SLICES_EN.md#L3223) | Neon F-4 仍标待归档，但定稿原件已在；索引仍有「r2 为终轮」，双语台账只列到 r2，而 r3 已归档。 | 保留历史回执原文，更新索引的当前处置和双语台账的实得轮次。 |

## C 证据与推理

- [index](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-final-index.txt#L1)、[tree](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-final-tree.txt#L1)、[本地 ci](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/gate-final-ci.txt#L1) 为 `43 / 43 / 4`，三份 `TOTAL_FAIL=0` 均与 09 一致。本地 ci 的 4 件是基线提交变更，不是 P125 推送后 CI。[本地验证日志](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/local-validation-final.txt#L1) 支持 gofmt 0、build/vet/test 成功、npm 4/4、SELFTEST 849/849；npm 留档只有汇总，未直接显示 09 所称的 `fixtureCount=157` 断言。
- [MANIFEST](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/MANIFEST.md#L13) 和 [SHA256SUMS](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/SHA256SUMS.txt#L1) 各列 35 个载荷；加两份索引与包外 6 份文档，和目录实物、双语 §13 的 43 个路径相符。两版新增段落对称，禁用措辞只命中豁免的 `sixstage` 原文。结合[门表零改动留档](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt#L10)，未见门表、准则、契约、schema 或实现越界证据；两门仍只给建议。
- R3-03 已收窄为「未采用前轮结论作判据」，并明示无过滤记录。R3-04 的双语 §14 已正确区分初稿 `DOCS: DONE` 与[定稿 `DOCS: FINDINGS`](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/04-reviews/08-documenter-final-message-r2.md#L41)。R3-05 已将 `fbfa79f` 单列为 P125 基线；[v105](docs/t027/CHECKLIST_v105.md#L36) 的生成时点锚是 `1ae1437`。

## D 复核条件

以同一最终暂存集的原始门禁、09 和包校验一致，以及逐次调用可追溯到会话回执，作为两项阻断的复核条件。本轮未运行命令、未改文件或暂存区、未提交或推送，探针 0；未独立复算字节哈希或读取实时 Git 索引。额度用尽按[准则 §7.8.3](docs/DELIVERY_DIRECTIVE.md#L920)报裁定，不自行加轮。

RE-REVIEW: FINDINGS
