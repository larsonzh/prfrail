r1 原文也明确区分了「确认抽一次」和「豁免选片规则」。我会在结论中分别标出已修正的正文、仍冲突的留痕，以及需要主控裁定的授权计数口径。

**发现：4 Medium，2 Low；未见 High 或 Critical。**

1. **Medium｜ADR-056 的登记已补，但 §1.7.4 五要素尚未证齐。** [停点 1 e](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-stop1/02-stop1-ruling.md#L18)明确裁定抽一次，但起跑依据是「第 4 片」，未见在「仅 3 片已收尾」前提下仍豁免选片条件的同轮原话。[ADR-056](docs/ADR_REGISTER.md#L67)已记四字段、超字面、仅限本片及不得作先例；但 §7.7 选片偏离不等于 §7.5 加轮，也未说明 [§1.7.4 ⑤ 的五类闭集](docs/DELIVERY_DIRECTIVE.md#L285)如何适用。**修法：**补当时的授权原文和计数依据；若无，双语如实记为「同轮裁定抽一次，未证实 §7.7 豁免」/ “One draw was ruled in the same turn; a waiver of §7.7 is not evidenced.” 不以事后登记补认，计数归类交用户裁定。

2. **Medium｜当前审查证据仍把例外抽取写成普通抽样。** [归档 F-9](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/freedom-list.md#L13)和[临时 F-9](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/freedom-list.md#L13)仍写 `Blind review drawn 1 (proportional window 4th non-mandatory slice)`，与 [§12.4 的“三片、未满四片”](docs/DELIVERY_DIRECTIVE.md#L1333)冲突。[台账额度披露](docs/t027/REMAINING_SLICES.md#L3309)也未区分起跑预期与实际判定。**修法：**保留起跑预期，给两份 F-9 和双语台账追加实际口径：「当时仅 3 片已收尾；本次抽取不视为普通比例选片命中」/ “Only three slices had closed at the time; this draw was not an ordinary proportional selection.”

3. **Medium｜P129 的「目标」缺少可机械核验的验收断言。** [§7.5 触发段](docs/DELIVERY_DIRECTIVE.md#L871)明确要求断言写在 §1.2「目标」字段；[中文目标](docs/t027/REMAINING_SLICES.md#L3302)和[英文目标](docs/t027/REMAINING_SLICES_EN.md#L3289)只有校准方向和销项范围。**修法：**原位补写「验收：目标行为 `1+4`，第 4 次复审只核第 3 次复审残余 Medium+ 的闭合路径，架构师仍为 `≤1`」/ “Acceptance: the target row is `1+4`; the fourth re-review checks only closure of residual Medium+ from the third; the Architect cap stays `≤1`.”

4. **Medium｜P124 不能整轮作为新收窄规则的严格同型样本。** [§7.5 修订依据](docs/DELIVERY_DIRECTIVE.md#L869)已正确排除 P115，但仍把 P124 与 P111、P127 合述。[P124 r5 原文](docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/16-final-review-sol-r5.md#L11)还单列 `L1 CLOSED`，核对了证据包副本路径。**修法：**双语限定「P124 仅以 M1/M2 部分佐证残余 Medium+ 的复审需求」/ “Only the M1/M2 portion of P124 supports the need to re-review residual Medium+.” 不改历史结论。

5. **Low｜C.0bj 仍用「⑤ 类」。** [中英文附注](docs/DELIVERY_DIRECTIVE.md#L2749) / [EN](docs/DELIVERY_DIRECTIVE_EN.md#L2749)分别写「⑤ 类」与 `the ⑤ class`。改为「角色 ⑤ 的额度例外」/ “role ⑤’s quota exception”，与 §12.4 一致。

6. **Low｜修订记录的范围摘要漏列 ADR-056。** [修订记录](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-revision-record.md#L3)只列 ADR-055，而差异和 `+2/-0` 已含两条。补列 `ADR-056 (one-off blind-review record)`，同步归档；台账在收尾记录补记 ADR max `56`，不改起跑基线。

**r1 逐项复核**
| 项 | 判定 |
|---|---|
| 1. §7.7 选片 | 正文已改为三片，移除触及面断言并回链 ADR-056；授权和证据尚未闭合，见发现 1、2。 |
| 2. P115 修订依据 | P115 已排除，且明确未获 `PASS` 不等于仍余 Medium+；P124 另有发现 4。 |
| 3. ADR-055 计窗 | 已闭合。两例是 v1.96 窗口内 ⑦ 样本小计，不是整窗阈值。 |
| 4. P108 注记 | §12.4 已闭合：五类闭集、不按角色拆分，只限定 OB-157 的计数子句；附录仍有发现 5。 |
| 5. 抽查结果 | 字段已补齐：`1 Medium + 0 Low` 与盲审原回执一致；台账明记未推翻 ⑥ 的 `PASS`。 |
| 6. C.0bj 实证 | 已闭合。七次表列读与旧窗口第 6–8 例待核分开，不混计。 |
| 7. 旧挂账 | 已闭合。P111／P113／P115、P119 及四条窗口挂账均有销项指向，旧条目保留。 |

头部与 §0.3 的 `v1.98`、`1+4` 新上限、P129 在飞 `1+3` 和 §7.5 整条归零在双语中一致；所给差异未见追改历史。改前哈希记录逐项相符；本轮未修改文件、未运行命令，未独立复算改后哈希或门禁，P129 报告对尚未落盘。

RE-REVIEW: FINDINGS
