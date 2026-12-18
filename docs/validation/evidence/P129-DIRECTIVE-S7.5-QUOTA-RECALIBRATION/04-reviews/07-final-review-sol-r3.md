**发现：1 Medium，1 Low；未见 High 或 Critical。**

1. **Medium｜§0.3 把一次盲审的裁定写成了已成立的临时授权。** [中文 v1.98 条目](docs/DELIVERY_DIRECTIVE.md#L146)和[英文条目](docs/DELIVERY_DIRECTIVE_EN.md#L146)仍将 ADR-056 定性为「P129 盲审临时授权，§1.7.4 五要素」。但 [ADR-056](docs/ADR_REGISTER.md#L67)和 [§12.4 抽查行](docs/DELIVERY_DIRECTIVE.md#L1333)均已写明：停点 1 e 同轮裁定抽一次，**未证实 §7.7 豁免**，计数归类交用户裁定。两版结构一致，但共同保留了错误定性。**修法：**原位改为「ADR-056（P129 一次盲审实录；未证实 §7.7 豁免）」及等义英文，同步重建差异和归档记录。保留实际调用另计 `+1`，不代裁比例抽样或例外计数。
2. **Low｜F-9 的批准列仍混列起跑预期和实际裁定。** [临时 F-9](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/freedom-list.md#L13)与[归档 F-9](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/freedom-list.md#L13)正文已区分预期与实际，但 `Approved by` 仍含 `start-up determination`。**修法：**批准列只指向「停点 1 e：同轮裁定抽一次」，起跑判定留在预期说明，不作为本次非常规抽取的批准依据。

**r2 逐项复核**
| 项 | 判定 |
|---|---|
| 1. ADR-056 五要素与豁免 | **未整体闭合。** 双语 ADR 和 §12.4 已如实区分抽取、豁免与待裁计数；§0.3 仍冲突，见 Medium。 |
| 2. F-9 与台账抽样口径 | **实质闭合。** 两份 F-9 与双语台账均记录 P119、P122、P128 共三片已收尾的口径，本次不作普通比例选片命中。F-9 批准列仍有上述 Low。 |
| 3. 可机械核验验收 | **闭合。** [中文目标](docs/t027/REMAINING_SLICES.md#L3302)和[英文目标](docs/t027/REMAINING_SLICES_EN.md#L3289)均明列 `1+4`、第 4 次复审只核第 3 次复审残余 Medium+、架构师 `≤1`。 |
| 4. P124 同型样本 | **闭合。** [修订依据](docs/DELIVERY_DIRECTIVE.md#L869)双语均只取 P124 的 M1/M2，不将整轮视为同型；P115 仍明确排除。 |
| 5. C.0bj 角色归因 | **闭合。** [中文附注](docs/DELIVERY_DIRECTIVE.md#L2749)和[英文附注](docs/DELIVERY_DIRECTIVE_EN.md#L2749)均已明确是角色 ⑤ 的额度例外，不是「⑤ 类」。 |
| 6. 修订记录漏列 ADR-056 | **闭合。** [临时记录](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-revision-record.md#L3)与[归档记录](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-revision-record.md#L3)均补列 `one-off blind-review record`。台账起跑基线仍为 `54`，收尾另记实际最大号 `56`。 |

所核双语段落结构一致，头部和 §0.3 均为 `v1.98 / 2026-12-19`。[差异](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-changes.diff#L1)显示 §12.4 销项为新增，旧挂账、旧抽查记录和既有 ADR 未改写。留存验证记录不替代语义核验；本轮未修改文件、未执行命令，也未独立复算门禁或哈希。

P129 在飞仍按 `1+3`。额度用尽后，应按停点 1 e 停报用户裁定，不得援引 `1+4` 自行加读。

RE-REVIEW: FINDINGS
