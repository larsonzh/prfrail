# ⑦ 交叉复核（Neon）发现与处置登记（Gemini 4 Neon · Extra High）

- 交叉复核报告：`07-cross-review-neon.md`（结论 `CROSS-REVIEW: FINDINGS`：0 High / 0 Medium / 5 Low：XR-01–XR-05）。
- 依用户 2026-12-28 ⑦ r4 停点裁定后续顺序（⑦ r5 PASS → Neon 交叉 1 → GLM ×3 → ⑧a/⑨/⑧b/⑧c → ⑩）；Low 级发现由主控原位修正（不追加轮次：⑦ 额度满额、⑤⑥ 额度用尽；均不改裁定语义）。
- 修正后读数：准则 CN `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8`（622487 B）/ EN `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556`（758436 B）；ADR CN `570e388f78fd5e1f8d243169677e1a81da8de34700dfe17d1eed0415e64d5178`（112423 B）/ EN `c3dd48200a580a24ecfbe9b5873d39d2d71d5f7e0de7d38246b46ced41346ed3`（133084 B）；`directive-changes.diff` 75565 B、`05-input-changes.diff` 110954 B；六形状仍全等（2869 / 6814 / 4981 / 643 / 7826）；G4b `newCjk=483 unknown=[]`；G1-b/G3(a)/G4a/G6 全 PASS（tree 仅 G8-a 预期 FAIL）。

| 编号 | 级别 | 摘要 | 处置 | 证据锚点 |
|---|---|---|---|---|
| XR-01 | Low | ADR-070 未登记 ⑦ 第 5 读（r4 裁定），且「低于字面」口径与实跑 5/5（1+4 字面）不一致 | 在 ADR-070 CN/EN 行内补记 2026-12-28 ⑦ r4 停点裁定之第 5 读（Sol Max 收窄复审、治理片行 1+4 字面内最后一读、实际用满 1+4 字面、不构成额度例外、不占 OB 号、系用户 2026-12-28 裁定、不得作先例；锚定 `04-reviews/07-r4-ruling.md`），并说明原预设低于字面系用户 2026-12-27 裁定 | `docs/ADR_REGISTER{,_EN}.md` ADR-070 |
| XR-02 | Low | §0.3 v1.100 行两处滞后：项 ⑤ 仍「② 升级条款如触发」；项 ① 未同步「本次挂账」限定 | CN/EN 第 148 行同步：项 ⑤ 改「② 升级条款已触发」/「the ② upgrade clause triggered」；项 ① 改「本次挂账的四例（P133 r4/r5 / P134 r4/r5）」/「the four charge-account cases of this revision (P133 r4/r5 / P134 r4/r5)」 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` 第 148 行 |
| XR-03 | Low | C.0bl EN Trigger 行 `§four/§six` 误译 | 改为 `§4/§6` | `docs/DELIVERY_DIRECTIVE_EN.md` 第 2793 行 |
| XR-04 | Low | 输入包与 input-list 两处改前准则 CN 缩略哈希尾码 `ae49`（应为 `ee49`） | 两处改为 `6d50b106…ee49` | `04-reviews/05-input-package.md` 第 31 行、`input-list.md` 第 20 行 |
| XR-05 | Low | 修订记录「⑦ r3 停点裁定后补充」仍单指已作废 v1 反例，未补记 v2 与 r4/r5 | 修订记录追加「⑦ r4 / r5 与交叉复核后补充（2026-12-28）」节：指向 v2 有效件与 v1 作废注记，记 r4/r5 与交叉复核 XR 修正；并刷新哈希表/字节数 | `02-directive/directive-revision-record.md` 末节 |

## 复核说明

- 上述 XR 修正均为 Low 级文档/记录同步，不改 §7.5 规则语义、不改受保护路径、不改 Go 代码；修正后六形状/门禁已复跑（见上）。
- 后续：GLM ×3 批量辅助 → ⑧a（报告对 + 封包）→ ⑨ → ⑧b → ⑧c → ⑩ 报授权。
