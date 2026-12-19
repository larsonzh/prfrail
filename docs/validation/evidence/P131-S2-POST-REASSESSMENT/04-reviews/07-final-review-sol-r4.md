RE-REVIEW: FINDINGS

6 项闭合。**CR-2（Medium）仍缺盲审归档证据；CR-5（Low）在两版 §5.5 仍缺执行基线限定。**

| 项目 | 判定 | 核验结果 |
|---|---|---|
| CR-1 · Medium | 闭合 | [英文 §7 ⑦ 主读行](docs/validation/p131-s2-post-reassessment_EN.md#L150)已译为英文，计次和收窄范围与中文一致。`sixstage` 内是逐字转录，§2 的 `行` 是引用的规则字面量，均不算漏译。 |
| CR-2 · Medium | 部分闭合 | [中文 §12](docs/validation/p131-s2-post-reassessment.md#L250)和[英文 §12](docs/validation/p131-s2-post-reassessment_EN.md#L250)均披露盲审与 ⑦ 首轮读入了内嵌 ⑥ PASS 的全文，未宣称隔离。[盲审归档](tmp/P131-S2-POST-REASSESSMENT/04-reviews/07-blind-review.md#L43)仍有两段文本粘连；只见[一份回执](tmp/P131-S2-POST-REASSESSMENT/06-dispatch-receipts/07-blind-review.json#L1)，临时目录和正式证据包均未见 `findings-index` 注记。单份回执不能证明两段都是该次最终消息的一部分。 |
| CR-3 · Medium | 闭合 | 两版报告头部、§9 与 [Step 0 基线说明](tmp/P131-S2-POST-REASSESSMENT/00-step0/step0-baseline.md#L14)区分了编辑前实测和台账落盘后捕获。现存日志确认 tree `changed=2 / TOTAL_FAIL=0`、index `changed=0 / TOTAL_FAIL=1`（仅 `G5(f)`）、ci `changed=4 / TOTAL_FAIL=0`。两版 §14 均已删除重复计划路径。 |
| CR-4 · Low | 闭合 | 两版 §7 均登记 ⑤ r2 整改 3 项（1 Medium + 2 Low）、`1+1` 用尽、后续 ⑥/⑦ 覆盖闭合，与[预审原文的发现清单](tmp/P131-S2-POST-REASSESSMENT/04-reviews/05-pre-review-r2.md#L14)一致。 |
| CR-5 · Low | 部分闭合 | 两版 §5.1 P2 已补 Linux 非 `current` 恒拒，§5.3 ① 已补 `da971f2` 隔离副本及证据边界。但[中文 §5.5](docs/validation/p131-s2-post-reassessment.md#L114)和[英文 §5.5](docs/validation/p131-s2-post-reassessment_EN.md#L114)仍只写结论以回传后终态为准，未明示该副本仅闭合 P124 历史补证、不覆盖 P127 生产准入。 |
| CR-6 · Low | 闭合 | 两版 §5.5 和 §13 均恢复对准则 §11.1、§11.2 的跨文档引用，无同节自引用。 |
| CR-7 · Low | 闭合 | 两版 §15 已将 ⑤ r1/r2 分行并各挂原文与回执，⑦ 主读 r1 已收口并补齐原文指针；引用件均存在。英文 §6 已明确 `SHA256 / bytes / LF`。 |
| CR-8 · Low | 闭合 | 两版 §11 第 5 条均声明 ADR 仅作事实基线，未以标注禁作先例的例外条款作授权依据，并明确 D-1 代裁无效、不得作先例。 |

**新增观察**  
两版 §7、§15 仍将 Neon 交叉复核写为「尚未运行」，但[原文](tmp/P131-S2-POST-REASSESSMENT/04-reviews/07-cross-review-neon.md#L1)和[回执](tmp/P131-S2-POST-REASSESSMENT/06-dispatch-receipts/07-cross-review-neon.json#L1)均已存在。按草稿约定由 ⑧a 回填实际结论，不另计本轮阻断。

**无法验证**  
未取得盲审会话调用明细与原始最终消息，无法判定是单次输出本身重复，还是归档时拼接。应先核对原始记录，再落盘注记或恢复逐字稿。编辑前 Step 0 原始日志未留存；本轮未执行命令或探针、未改文件，未重跑 G3(a) 或其他门禁。CR-9 不在本轮范围。
