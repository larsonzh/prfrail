RE-REVIEW: FINDINGS

M1、M2、M5 部分整改，仍未闭环；M3、M4、M6、L1 在本轮文本核对范围内闭环。本结论不构成门表更新。

| 编号 | 级别 | 是否闭环 | 证据与理由 |
|---|---|---|---|
| M1 | Medium | 否 | 双语 §6 已标明表值为 P125 参照，④ 明确待 ⑨ 重算；但 [中文 §6](docs/validation/p131-s2-post-reassessment.md#L127) 和[英文 §6](docs/validation/p131-s2-post-reassessment_EN.md#L127) 的 ②③ 仍把 diff 为空、路径未出现写成结果。[步骤 0 基线](tmp/P131-S2-POST-REASSESSMENT/00-step0/step0-baseline.md) 没有两份门表的逐件读数。应区分已可确认的 `artifacts` 清单与待 ⑨ 取证的 ②③。 |
| M2 | Medium | 否 | §7 已标待执行，§9 本地验证和 §11 零命中已区分时点；但[中文标题](docs/validation/p131-s2-post-reassessment.md#L1)仍写「停于 ⑩ 不提交」。[中文 §15](docs/validation/p131-s2-post-reassessment.md#L317)和[英文 §15](docs/validation/p131-s2-post-reassessment_EN.md#L317)仍将 ⑦ 交叉、⑧ 文档的待回填路径放在结论列，GLM 结论列仍为 `×3`。应在结论列直接标明未运行，并为英文 §11 的零命中补明仅限 G2、G6-4。 |
| M3 | Medium | 是 | 双语 §2 e 均写明 P130 为新窗首个计数项、P131 因身份语义必抽另计 `+1`，不推进比例窗口。与[准则 §7.7](docs/DELIVERY_DIRECTIVE.md#L901)及 [P130 窗口记录](docs/DELIVERY_DIRECTIVE.md#L1330)一致。 |
| M4 | Medium | 是 | 双语 §12 已分开处理：代裁无效、仅留痕；只采纳 ③ 首读及处置件、不重派；草稿作废重写；脚本留至 ⑧c 清理。`D = 1` 保持单列。 |
| M5 | Medium | 否 | 双语 §5.1 已补齐 P2 正向判据和 P127 ③ 的适用边界，§5.3 也补明 restricted 旁证及旧样本的局限。但[中文 §5.4](docs/validation/p131-s2-post-reassessment.md#L103)和[英文 §5.4](docs/validation/p131-s2-post-reassessment_EN.md#L103)的条件③仍以历史「同实例确定性 + 拒因恒同」解释未触发生产供给后的反证。应改为未见生产供给后的证据，不能用旧样本排除该反证；这不改变当前合取式为 `false`。 |
| M6 | Medium | 是（登记） | [§12](docs/validation/p131-s2-post-reassessment.md#L240)双语均登记了未附外部清单、但正文暴露 ⑥ `PASS` 与核对项；按[准则 §7.3](docs/DELIVERY_DIRECTIVE.md#L840)不追认首轮输入已隔离，是否补读留给用户裁定。 |
| L1 | Low | 是 | 双语均写明四组拆核五项、四项未满足；§3 明确 S-G5 第二步以 S2 解锁为前提；§4 补齐 S-G7 的全 AT 通过、T018 完成及 RFC §14 全部退出条件。与 [P80 §7](docs/validation/sg6-gatelevel-consolidate.md#L85)及 [v111 §四](docs/t027/CHECKLIST_v111.md#L152)一致。 |

**新发现**
- **Low，关联 M2：** §7、§15 已指向 r2，但双语 [§14 变更清单](docs/validation/p131-s2-post-reassessment.md#L256)未列 r2 原文或回执，§15 主读行也只挂 r1 回执。按[准则 §7.5](docs/DELIVERY_DIRECTIVE.md#L854)，整改复审须单独计数；应在实际归档时补列 r2 原文和回执，并在派单表单列 r2。

**无法验证**
本轮未见 ⑨ 原始输出，无法独立确认门表 SHA256、字节数、LF、Git 差异、双语六形状与 numstat、草稿零命中或终态门禁。未复核实际派单顺序、P124 提升回传原始日志及 ⑧c 清理结果。未执行命令或探针，未改动文件。
