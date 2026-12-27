# ⑦ 终审 r4 发现与处置登记（GPT-6.2 Sol · Max）

- ⑦ r4 报告：`07-final-review-sol-r4.md`（结论 `FINAL REVIEW: FINDINGS`：R3-02/R3-03 CLOSED；R3-01 OPEN；新增 R4-01 Medium、R4-02 Low、R4-03 Low）。
- 用户 2026-12-28 ⑦ r4 停点裁定：`07-r4-ruling.md`（修复授权 R4-01/R4-02/R4-03 主控自执行 + 确定性自证，② 不再升级；⑦ r5 收窄复审 Sol Max 第 5 读（治理片行 1+4 字面内最后一读，不构成额度例外、不占 OB 号）；后续 ⑦ r5 → Neon Extra High 交叉 1 → GLM ×3 → ⑧a/⑨/⑧b/⑧c → ⑩）。
- 处置口径：主控自执行（② 不再升级；② 升级授权已用尽且仅限一次）。

| 编号 | 级别 | 摘要 | 处置 | 证据锚点 |
|---|---|---|---|---|
| R4-01 | Medium | 反例 v1 第三态不能由所载步骤推出（第二态已命中缓存且 tmp 未忽略计入 `changed=2`；仅撤回 probe.md 不会移除缓存，第三态应为 `hit`/`changed=1`，记录却为 `miss`/`changed=0`） | 按 G4b-CACHE 条款重取证完整三态：新建 `g4b-probe-v2`（`.gitignore` 含 `tmp/`、`core.autocrlf=false`、LF 基线字节），逐步记录缓存操作（键、hit/miss、changed、EXIT、缓存文件名单与 SHA256）：State 1（无缓存）→ `miss c9a4eabc147e`、`changed=0`、PASS、EXIT=0；State 2（追加单字 `龘`，仅 1 插入）→ `hit c9a4eabc147e`、`changed=1`、FAIL `newCjk=1 unknown=["龘"]`、EXIT=1；State 3（`git checkout` 还原至基线字节 + 运行前删缓存目录）→ `miss c9a4eabc147e`、`changed=0`、PASS、EXIT=0、缓存条目重建与 State 1 同名同 SHA；v1 原文保留并附作废注记 | `04-integration/g4b-guard-counterexample-v2.txt`（三态 + 推导表 + 清理记录 + 结论）；`04-integration/g4b-guard-counterexample.txt` 末尾「作废注记（2026-12-28，R4-01）」 |
| R4-02 | Low | 修订记录：`directive-changes.diff` 记 73510 字节（实为 74972）；补充节 ADR CN 短哈希尾码 `cad0`（实为 `ad0a`） | 已同步两处读数（73510 → 74972；`8da6169e…cad0` → `8da6169e…ad0a`）；三份 diff 未改 | `02-directive/directive-revision-record.md` 第 34 行、第 62 行 |
| R4-03 | Low | `07-r4-input.md` 以证据包为根引用 `06-dispatch-receipts/02-remediation.json` 不可解引用（实件在 tmp） | 已将 tmp 12 件派单回执归档实件至本证据包 `06-dispatch-receipts/`（含 `02-remediation.json`）；`07-r4-input.md` 引用更新为已归档实件并标注派单时临时位置 | `06-dispatch-receipts/`（12 件）；`04-reviews/07-r4-input.md` 末行 |

## 复核闭环

- ⑦ r5：Sol Max 第 5 读（收窄复审；只核 R4-01/R4-02/R4-03 闭合路径 + 最终 diff）→ `07-final-review-sol-r5.md`。
- 其后 Neon 交叉 1、GLM ×3、⑧a/⑨/⑧b/⑧c。
