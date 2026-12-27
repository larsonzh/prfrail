# ⑦ 终审 r3 发现与处置登记（GPT-6.2 Sol · Max）

- ⑦ r3 报告：`07-final-review-sol-r3.md`（结论 `FINAL REVIEW: FINDINGS`：新增 R3-01 Medium / R3-02 Medium / R3-03 Medium；r1 遗留 M-02 仍 OPEN；M-01 / M-04 / R2-01 / R2-02 / R2-03 已裁决或处置）。
- 用户 ⑦ r3 停点裁定：`07-r3-ruling.md`（2026-12-28 真实裁定：授权 R3-01/R3-02/R3-03 原位整改；② 升级授权（V4 Pro）；⑦ 追加第 4 读收窄复审（仍处治理片行 1+4 字面内、不构成额度例外、不占 OB 号）；后续顺序 = ② 整改 → ⑦ r4 收窄复审 → Neon Extra High 交叉 1（额度 0/1）→ GLM ×3 → ⑧a/⑨/⑧b/⑧c → ⑩ 报授权；若 ⑦ r4 后仍余 Medium ⇒ 停报用户、不再追加轮次；口径附注 = numstat `+27/-4`（增 23 + 删 4）与回执 `+23/-4` 并列、不追改）。

| 编号 | 级别 | 处置 | 证据锚点 |
|---|---|---|---|
| R3-01 | Medium | 接受「记录覆盖缺口 + 保留 ⑥ r3 原文」处置；由 ② 制作可复现未知字反例：真实未知 CJK 字（龘，U+9F98，白名单与基线语料均不含）输入 G4b 确定性转红（`FAIL ... unknown=["龘"]`、`TOTAL_FAIL=1`、退出码 1），撤回后恢复 PASS（`unknown=[]`、`TOTAL_FAIL=0`、退出码 0）⇒ 守卫有效；本变更集 G4b PASS 且白名单非触发态（⑥ r3 Section D 复算移除白名单亦仍 PASS）属覆盖缺口、如实记录 | `04-integration/g4b-guard-counterexample.txt`（三态原始读数 + 清理记录 + 结论段） |
| R3-02 | Medium | 恢复 `testdata/contracts/**` 相对固定基线（`HEAD = d2683e6`）的路径清单 + 逐路径字节 SHA256 核对 + 未跟踪检查；`npm test --prefix tools/contracts`（4/4）单列为契约行为证据（不替代字节核对） | `05-input-package.md` §3 V-4 行 + §7 V-4 bullet（`git ls-tree -r --name-only HEAD testdata/contracts` 逐路径 `SHA256(git show HEAD:<path>)` 口径） |
| R3-03 | Medium | 台账 P144 段「起跑条件」行（CN 3755 / EN 3742）行内追加双语现行注记：本行所记「新窗口 4 例」仅指本次销项范围；全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准 | `docs/t027/REMAINING_SLICES.md#L3755` / `docs/t027/REMAINING_SLICES_EN.md#L3742` |

## ② 升级授权登记（用户 2026-12-28 ⑦ r3 停点裁定）

- 模型：② = `prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`（自 Flash 升级、下不为例；整改完成即回退 Flash）。
- 四要素：裁决人 = 用户；日期 = 2026-12-28；理由 = ⑦ r3 仍余三项 Medium（R3-01 / R3-02 / R3-03）；依据 = 用户 2026-12-28 ⑦ r3 停点裁定（`07-r3-ruling.md`）。
- 如实标注：系用户 2026-12-28 裁定、不得作先例；已并入 ADR-070 行内登记（`docs/ADR_REGISTER{,_EN}.md`）。

## ⑦ r4 后续说明

- ⑦ 追加第 4 读（Sol Max）：只核 R3 三项闭合路径 + ② 整改 diff（`05-input-changes.diff` / `05-input-docs.diff` 刷新后同源）；仍处治理片行 1+4 字面内、不构成额度例外、不占 OB 号；如实标注「低于字面、系用户 2026-12-28 裁定、不得作先例」。
- 后续：⑦ r4 → Neon Extra High 交叉 1（额度 0/1）→ GLM ×3 → ⑧a/⑨/⑧b/⑧c → ⑩ 报授权。若 ⑦ r4 后仍余 Medium 未清零 ⇒ 停报用户，此后不再追加任何轮次（本次第 4 读为唯一追加且仍处字面内）。
