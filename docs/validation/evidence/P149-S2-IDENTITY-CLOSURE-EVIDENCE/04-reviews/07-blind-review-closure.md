# P149 盲审 Medium 闭合登记（主控，2027-01-02）

- 盲审报告：`04-reviews/07-blind-review.md`，结论 `BLIND REVIEW: PASS WITH FIXES`（1 Medium，0 Critical/High；无 Low/Info）。
- 发现：MEDIUM — `tools/p149-rig/Get-P149Verdict.ps1#L2221` 实际退出码（`unresolved` / `disproven` 也 exit 1，仅 `proven` 且无失败 exit 0）与已裁定方案书 §C.2 原句「退出码 0 = 结构自洽并给出三态判定，1 = 结构/绑定/重算失败」不一致；盲审给出二选一修法。

## 处置决定（取盲审方案二：修订方案书该句，保持实现）
- 依据与理由：
  1. **P139 先例**：`tools/p139-rig/Get-P139Verdict.ps1:1973-1988` 对 `disproven/unresolved` 返回 exit 1，仅 `proven` 且无失败返回 0；本片 ② 任务包亦明确要求「proven 且无失败 exit 0；disproven/unresolved 合法复算输出 `VERDICT ...` 并 exit 1」。
  2. **安全方向**：若把 `unresolved` / `disproven` 返回 0，调用方（CI/编排）可能把未建立主张或证伪当成成功，违反 fail-closed 的运维直觉；保持非零失败方向更严格。
  3. 盲审明确允许「若坚持当前实现，则反向修订方案书该句并在裁定/报告中显式登记」。
- 已修改：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md` 的 §C.2 该句，改为：
  「退出码 0 = 结构自洽且三态判定为 `proven` 且无失败，1 = 结构/绑定/重算失败或合法复算得到 `unresolved` / `disproven`——按 P139 先例，仅 `proven` 且无失败 exit 0，`unresolved` / `disproven` 打印判定并 exit 1」。
- 原句留档（逐字）：
  「退出码 0 = 结构自洽并给出三态判定，1 = 结构/绑定/重算失败」。
- 性质声明：仅**文档措辞澄清**，不改变 ② 实现行为、不改代码/测试/契约/门表/准则；不改变用户停点 1 裁定的任何实质范围；将在最终报告 §7 与本登记中如实披露，并随 ⑦ 输入包交付复核。
- 盲审额度：本片必抽盲审 1 次已用（`BLIND REVIEW: PASS WITH FIXES`）；不追加第 2 次盲审（按 P139 先例，由 ⑦ 终审核此闭合登记与方案书修订后文本）。
- 复验：`Get-P149Verdict.ps1` 在 `VERDICT proven` 时 exit 0、`unresolved/disproven` 时 exit 1 已由 ③ 报告、自测负例与 fix1 归档双 shell 复算验证；本次仅改方案书文本，无需重跑实现测试。
