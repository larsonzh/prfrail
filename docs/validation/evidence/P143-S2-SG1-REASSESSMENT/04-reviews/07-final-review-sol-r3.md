# P143 ⑦ 终审 r3（复审 · 收窄输入）

**一、复核范围**
P143 ⑦ r3，M 档 1+2 的最后一读。按[收窄输入](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/09-r3-input.md)核对整改落点、原文及[暂存快照](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/09-input-changes-r3.diff)。快照中台账 CN/EN 各 `28/0`，DEV_PLAN、ADR 双语各 `1/0`；未见门表、CONTRACTS、准则、词表、门禁判据或生产代码改动。新增登记未见 CJK 异常，r3 留档 `unknown=[]`。

r2 通过项抽核仍成立：S-G1 仅建议维持「不通过」，不附加中间态、不宣称解锁；三因子均不成立，P122 触发条件未完全发生，P142 的用量与预留记录不构成结算。步骤 0 与 ③ 的门表、CONTRACTS 双语四份哈希留档一致。

**二、r2 发现闭合表**

| 编号 | 状态 | 证据 |
|---|---|---|
| R2-1 | CLOSED | [中文台账](docs/t027/REMAINING_SLICES.md#L3736)、[英文台账](docs/t027/REMAINING_SLICES_EN.md#L3723)及[输入包 §4.5](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md#L92)均明确词表是数据白名单、非判据本体，本片 `unknown=[]` 故零改动，遇 `unknown` 即停报、须另行授权、绝不扩白名单。 |
| R2-2 | CLOSED | [隔离输入 §1](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-isolated-input.md#L16)与[停点 1 裁定](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-ruling.md#L9)一致：三因子不成立、触发条件未完全发生归 a，双语等价与守恒计划归 b。 |
| R2-3 | CLOSED | 双语台账及[输入包 §4.5](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md#L94)均更正为 [P142 §5.1 第 145 行](docs/validation/p142-s2-sg8-revalidation-3.md#L145)，非 §1；第 146 行为空，§6 自第 147 行开始。 |
| R2-4 | CLOSED | [④ 门禁留档](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gate-index-04.txt#L40)为 `TOTAL_FAIL=1`，仅 G8-a；[输入包 §4.5](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/05-input-package.md#L95)与双语台账均按预期中段态登记，留待 ⑧a 封包后由 ⑨ 复核，未写作门禁全绿。 |

**三、新发现问题**
无。

**四、未覆盖声明**
未修改文件，未运行构建、测试、门禁或探针，未提交或推送。边界核对限于暂存快照及既有留档，未重算哈希或全量核验实时工作树、忽略目录；终稿、封包及终态门禁留待 ⑧a／⑨。

FINAL REVIEW: PASS
