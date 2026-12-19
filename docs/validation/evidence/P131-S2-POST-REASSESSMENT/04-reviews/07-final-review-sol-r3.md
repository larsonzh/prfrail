RE-REVIEW: PASS WITH FIXES

| 第 2 轮事项 | 闭合判定 | 依据 |
|---|---|---|
| M1：待取证写成已实测 | 闭合 | 双语 §6（[中](docs/validation/p131-s2-post-reassessment.md#L127) / [英](docs/validation/p131-s2-post-reassessment_EN.md#L127)）将 ② diff 是否为空、③ 是否列出两路径均交 ⑨ 确认。表值仍明确是 P125 参照值。 |
| M2：草稿状态写成结果 | 闭合 | [中文标题](docs/validation/p131-s2-post-reassessment.md#L1)已改为「拟停于 ⑩ 不提交」；双语 §15 的 ⑦ 交叉、GLM、⑧ 文档均标为尚未运行；[英文 §11](docs/validation/p131-s2-post-reassessment_EN.md#L233)的零命中仅限 G2 占位符和 G6-4 计数措辞。 |
| M5：用旧样本排除生产反证 | Medium 闭合，余一处 Low | 双语 §5.4 条件③均改为因缺少相关证据而未触发，明确不以旧样本排除反证。判定式仍为 `false`，不构成门表更新。 |
| Low：r2 原文与回执未单列 | 闭合（路径与计数） | 双语 §14 已列原文和回执，§15 已单列 r2，符合[准则 §7.5](docs/DELIVERY_DIRECTIVE.md#L854)。[r2 原文](tmp/P131-S2-POST-REASSESSMENT/04-reviews/07-final-review-sol-r2.md)与[六字段回执](tmp/P131-S2-POST-REASSESSMENT/06-dispatch-receipts/07-final-review-sol-r2.json)均可读取。 |

**新发现**
- **Low，关联 M5：** [英文 §5.4](docs/validation/p131-s2-post-reassessment_EN.md#L103) 条件③写的是 `Not triggered because no post-provisioning evidence is seen (the old sample does not exclude this counterexample)`，漏了中文的「生产」限定。[P124 §6](docs/validation/s2-sg8-revalidation-2.md#L65)已有测试环境供给后的观察，不能笼统读成没有供给后证据。建议英文 §5.3 和 §5.4 的③均明确为 `no evidence following production ACL provisioning has been observed`。无新增 Medium+。

**无法验证**
r2 的两个正式归档目标路径尚不存在，不能确认入包及清单校验。未复核 ⑨ 的原始读数，包括 SHA256、字节数、LF、Git 差异、双语六形状与 `numstat`、完整零命中和终态门禁。本轮只读，未执行命令或探针，未改动文件。
