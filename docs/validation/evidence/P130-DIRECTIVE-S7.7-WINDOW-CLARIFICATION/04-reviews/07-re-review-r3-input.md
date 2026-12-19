# P130 ⑦ r3 narrow re-review input (2026-12-19)

Narrow scope: verify the GLM batch1 finding fixes in the P130 ledger section and that no new Medium+ / contradiction was introduced. Do not re-review the whole slice or reopen previously accepted content.

## GLM batch1 findings (from `06-glm/glm-batch1.md`)

- F-1 (Medium): the P130 ledger "Budget disclosure" row still carried the superseded "P119/P122/P128 = 3 < 4 ⇒ not drawn" arithmetic, contradicting the final §12.4 ⑧ row (4 closed non-mandatory slices P119/P122/P128/P129; pure a1 deadlock resolved by stop-1 a-1: P129's ruled draw counts as window consumption ⇒ P130 new window first slice, not drawn).
- F-2 (Low): the P130 ledger ADR register mentions still said "预期零 / expected zero" after ADR-057 was registered (ADR max 56→57).

## Fix applied (files on disk)

- `docs/t027/REMAINING_SLICES.md` P130 section:
  - Budget disclosure row's blind-review clause replaced by: "盲审 = 启动前按 §7.7 现行字面判定：三触发词不成立；判定时点已收尾非必抽 P119/P122/P128/P129 共 4 片（满 4 片；纯 a1 字面下抽位触发而候选均为已过 ⑦ 的历史片 ⇒ 补抽不可行）；停点 1 a-1 裁定：P129 的用户裁定抽视为窗口消费 ⇒ P130 为新窗首片、不抽（修正后口径自 v1.99 生效，本片自身按 v1.98 字面经 a-1 消解执行）".
  - ADR register mentions in the Authorization source and Doc sync rows updated to "实际：ADR 新增 1 条（ADR-057），ADR max 56→57；体例 ADR-052".
- `docs/t027/REMAINING_SLICES_EN.md` P130 section: equivalent English changes — "at determination time the closed non-mandatory slices are P119 / P122 / P128 / P129 = 4 (window full; under the pure a1 wording the draw slot is triggered while the candidates are all historical slices past ⑦ ⇒ a retroactive draw is infeasible); stop-1 a-1 ruling: P129's user-ruled draw counts as window consumption ⇒ P130 is the new window's first slice and is not drawn (the revised caliber applies from v1.99; this slice applies the pre-revision wording as resolved by a-1)" and "actual: ADR added 1 entry (ADR-057), ADR max 56→57; style ADR-052" (two places).

## Mechanical readings after the fix (from `tmp/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/precheck-ledgerfix.txt`)

- `GATE REPORT scope=tree changed=16`, `TOTAL_FAIL=0`.
- `G3(a)` PASS: directive `+25/-3` = `+25/-3`; ADR `+1/-0` = `+1/-0`; ledger `+24/-0` = `+24/-0`; directive six shapes all `true`.
- `G4b` PASS: `newCjk=392 unknown=[]` (whitelist=65).
- `G6-4` PASS scanned 100.
- No directive/ADR text changed by this fix.
