**发现**
- **Medium｜原样应用子代理补丁仍可能被误判为语义创作。** [§3.2 新条款](docs/DELIVERY_DIRECTIVE.md#L425)及[英文镜像](docs/DELIVERY_DIRECTIVE_EN.md#L425)按落盘产物是否含新语义分类。临时脚本逐字应用 ② 已交付、会改变产品行为的补丁，按新条款可被判为语义创作，按[既有豁免](docs/DELIVERY_DIRECTIVE.md#L423)和 [T02 反例](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/04-reviews/01-design-astra-final-message.md#L35)却属于机械集成。建议在双语正文及 C.0bi 明确：原样落盘可追溯的子代理补丁仍属机械集成，须过原三重校验；脚本改写补丁语义才属创作。
- **Low｜Flash 时耗表仍自相矛盾。** [评估表](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/flash-1214-1-5-comparison.md#L26)紧接 P124 的逐步骤实测数据，又称 P120–P127 均无此类读数。两处范围都应明确排除 P124。
- **Low｜步骤 0 的归档引用悬空。** [基线记录](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/00-step0/step0-baseline.md#L37)指向证据包内不存在的 `../09-gates/`。临时原始日志支持三作用域读数；归档时应修正引用并注明留存位置。

**r1 逐项**
1. **闭合**：[抽查记录](docs/DELIVERY_DIRECTIVE.md#L1331)将七次必抽排除出比例分子；最近四个已收尾片无比例候选，P128 不抽。
2. **闭合**：[OB‑164](docs/DELIVERY_DIRECTIVE.md#L1314)与[英文镜像](docs/DELIVERY_DIRECTIVE_EN.md#L1314)均只登记 UI 单价及实付 496.4 credits，无预算豁免或 USD 换算。
3. **原发现闭合**：[正文](docs/DELIVERY_DIRECTIVE.md#L425)与[附录](docs/DELIVERY_DIRECTIVE.md#L2729)保留编排及附录 C 例外，不免 ⑤⑥⑦；机械应用补丁是上列新发现。
4. **闭合**：[正文](docs/DELIVERY_DIRECTIVE.md#L425)和[例表](docs/DELIVERY_DIRECTIVE.md#L2727)直接引用 §1.7.2 歧义项，不再缩写升级清单。
5. **闭合**：[清单](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/MANIFEST.md#L26)已列两份 ① 最终消息，[登记哈希](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/SHA256SUMS.txt#L15)分别与原件一致；`artifacts` 留待 ⑧a。
6. **闭合**：[中文台账](docs/t027/REMAINING_SLICES.md#L3290)与[英文台账](docs/t027/REMAINING_SLICES_EN.md#L3277)均为主案 1 读、对照 1 读。
7. **部分闭合（Low）**：[OB‑161](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/ob161-receipt-artifact-assessment.md#L18)已分列 3／8／9 件；Flash 已区分派单至落盘时差，样本范围仍有上述矛盾。
8. **闭合**：[R‑2](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md#L20)已写四栏，含「受影响的在飞切片」，修订记录与固化 diff 已更新。
9. **闭合**：[正文](docs/DELIVERY_DIRECTIVE.md#L425)允许原地机械归一并保留三重校验；stdout 或 `tmp/` 不改变语义创作的归类。

本轮只读，未改文件、未重跑门禁。[固化 diff](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-changes.diff)与[归档验证](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/local-validation.txt)已查阅。

RE-REVIEW: FINDINGS
