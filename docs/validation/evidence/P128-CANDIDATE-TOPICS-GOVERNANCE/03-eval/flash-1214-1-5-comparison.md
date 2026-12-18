# P128 议题② 评估证据：Flash 1214 ①⑤ 对照评估

- 裁定：用户 2026-12-18 停点 1 a② —— **只评估**；窗口口径确认 = 基线 P120/P121（V4 Pro 主控）、Flash 窗口 P122–P127 + P128 在飞；无记录写「历史缺失」；**不出白名单结论**。
- 性质：数据点收集 + 差异评估，不改变 §2.2 / §2.4 / §5.2 / §7.5 任何规则实体；USD 与 credits 不换算、不估算；逐次 token/成本不可得时写「历史缺失」。

## 1 样本分组（由各报告头部声明机械提取）

| 分组 | 切片 | 主控模型 / 档位 | 来源 |
|---|---|---|---|
| 基线（V4 Pro 主控） | P120 `S2-IDENTITY-EVIDENCE` | `DeepSeek V4 Pro (deepseek)` Max | `docs/validation/s2-identity-evidence.md:4` |
| 基线（V4 Pro 主控） | P121 `S2-SG8-REVALIDATION` | `DeepSeek V4 Pro (deepseek)` Max | `docs/validation/s2-sg8-revalidation.md:4` |
| Flash 窗口 | P122 `S2-PRE-REASSESSMENT` | `DeepSeek V4.1 Flash (deepseek)` High | `docs/validation/s2-pre-reassessment.md:4` |
| Flash 窗口 | P123 `S2-ASSEMBLY-IDENTITY-WIRING` | `DeepSeek V4.1 Flash (deepseek)` Max | `docs/validation/s2-assembly-identity-wiring.md:4` |
| Flash 窗口 | P124 `S2-SG8-REVALIDATION-2` | `DeepSeek V4.1 Flash (deepseek)` Max | `docs/validation/s2-sg8-revalidation-2.md:4` |
| Flash 窗口 | P125 `S2-GATE-REASSESSMENT` | `DeepSeek V4.1 Flash (deepseek)` Max | `docs/validation/s2-gate-reassessment.md:4` |
| Flash 窗口 | P126 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` | `DeepSeek V4.1 Flash (deepseek)` Max | `docs/validation/s2-identity-observation-durability-protocol.md:4` |
| Flash 窗口 | P127 `S2-ASSEMBLY-IDENTITY-WIRING` | `DeepSeek V4.1 Flash (deepseek)` Max | `docs/validation/s2-assembly-identity-wiring-2.md:4` |
| Flash 窗口（在飞） | P128 `CANDIDATE-TOPICS-GOVERNANCE` | `DeepSeek V4.1 Flash (deepseek)` Max | 本片证据包 `00-briefing.md` |

## 2 可复算数据点（来源逐项标注）

| 项 | 数据 | 来源 | 备注 |
|---|---|---|---|
| ①⑤ 位模型 | 各片 ①⑤ 均为 `DeepSeek V4 Pro (deepseek)`（P126 ① 另有 K3.1 Pro 对照；P128 ① 另有 Astra 对照） | 各片角色链/审查链节（P120 见 `s2-identity-evidence.md` §4 审查链记录） | 说明对照关系 = 主控模型（Flash）与 ①⑤ 位模型（V4 Pro）的配对 |
| P124 逐步骤时耗 | ① 297.8 s；⑤ r1 249.1 s + r2 443.4 s；③ 321.0 s；⑥ r1 496.1 s + r2 310.8 s；盲审 1187.1 s；⑦ 主读 r1–r5 = 1762.2 / 968.3 / 629.4 / 521.0 / 234.7 s；⑦ 交叉 Neon 628.1 s；GLM batch1/2 414.8 / 194.1 s；⑧a 759 s | `docs/validation/s2-sg8-revalidation-2.md` §8 执行流水线表 | 全片唯一逐步骤 transcript 实测时耗样本；主控自身未单独计量 |
| 其余片时耗（除 P124） | P120–P123、P125–P127 无逐步骤 transcript 时耗（历史缺失；P124 见上行）；P128 记录两笔派单→落盘时差约 7m57s / 25m17s（含主控落盘间隔，非纯模型耗时） | P128 `03-eval/astra-comparison-data-point.md`；P120–P123、P125–P127 各片报告未记录逐步骤耗时 | 不估算；无 transcript 时耗与派单→落盘时差口径分列 |
| ① 输出规模样本 | P126：V4 Pro 16,550 字符 / K3.1 Pro 15,354 字符；P128：V4 Pro 17,368 字符 / 290 行、Astra 25,631 字符 / 290 行 | P126 §7.3、P128 `01-design/` | 仅样本，不作能力排序 |
| 逐次成本 / token | 历史缺失（P125 §8 明写「成本审计不具备（OB-161 待议）」；P124 §18 不估算）；P128 Astra 实付 496.4 credits 为用户 UI 实读补充数据点 | P125 报告 §8、P124 §18、P128 停点 1 裁定 | USD 与 credits 不换算；不估算 |
| 单价级对照 | Flash 0.15/0.6 USD per 1M（offPeak 输入/输出）；V4 Pro 0.66/1.98 USD per 1M | `docs/DELIVERY_DIRECTIVE.md` §7.5「成本梯度提示」 | 仅单价级，非实付 |
| R / D 与编排面 | P122–P127 均 R = 0、D = 0（各报告计量节）；P128 截至停点 1 为 R = 0、D = 1（D-1 为 00-briefing 时序自愈）；P125 §8 记录 OB-161 计量缺口 | 各片报告计量节 / 本片 `02-stop1/02-stop1-candidates.md` §3 | 历史缺失不补造 |
| 审查链拦截面 | P124 ⑦ r5 报 2 Medium；P126 ⑦ r1–r4 FINDINGS → r4 残留 1 Medium 由用户裁定处置（注：P126 报告 §7.1 表 r4 行写 `RE-REVIEW: PASS`，与同报告 §7.2、OB-163 `DELIVERY_DIRECTIVE.md:1313` 及原始复审件 `04-reviews/07-re-review-sol-r4.md` 的 FINDINGS 冲突；本片按原始复审件与 OB-163 取 FINDINGS 口径并如实注记该冲突）；P127 ⑦ r1–r4 FINDINGS → r5 收窄读余 1 Medium（M2） | 各片审查链摘要 | 表明 ①⑤/⑥/⑦ 是质量吸收层，不构成模型替换因果结论 |

## 3 差异评估（只描述，不推断白名单资格）

1. **主控层任务与成本面**：Flash 为 ②③⑧ 常态与主控载体，单价低于 V4 Pro；但逐次 token / 实付不可得（历史缺失），不能给出相对成本倍数或总账。
2. **审查层质量面**：①⑤ 持续由 V4 Pro 承担，⑥/⑦ 维持独立审查；Flash 主控窗口内 ⑦ 仍能以 Medium+ 拦截（P124/P126/P127），说明质量由审查链吸收；但无同任务同输入对照实验，不能归因为「Flash 主控导致/未导致」某质量差异。
3. **可复算性面**：P124 的逐步骤时耗、P128 的两笔派单→落盘时差与 P126/P128 的输出规模是仅有可复算样本；其余时耗/成本项历史缺失，不得估算或换算。
4. **口径边界**：本片不出白名单结论、不改 §2.2 / §5.2 / §7.5 数值；是否据此调整主控模型策略由用户另行裁定。

## 4 证据落点

- 本文件：`docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/flash-1214-1-5-comparison.md`
- 报告侧：`docs/validation/p128-candidate-topics-governance{,_EN}.md` 议题② 节（§5）。
