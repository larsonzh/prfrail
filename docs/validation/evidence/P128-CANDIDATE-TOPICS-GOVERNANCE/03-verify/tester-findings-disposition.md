# P128 ③ 发现处置记录（③ 报告 = `03-verify/tester-report.md`）

- 输入：③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 2026-12-18 只读核对报告；结论 `TEST: DONE`；发现 = Critical 0 / High 0 / Medium 1 / Low 9 / Info 1。
- 处置时间：2026-12-18（⑤ 预审前）。

| ID | 级别 | 处置 | 证据 |
|---|---|---|---|
| F-1 | Medium | 已将 `02-directive/pre-change-sha256.txt` 收敛为仅准则对两行（与 `HEAD` blob 及改前字节一致）；台账哈希不再列入本记录（台账变更属步骤 0 台账登记，不在 02-directive 改前快照范围） | `02-directive/pre-change-sha256.txt`（2 行，哈希与 `git show HEAD` 一致） |
| F-2 | Low | 全量归一：证据包 `.md` = BOM+LF；`.txt` / `.json` = 无 BOM+LF；tmp 回执 `.json` = 无 BOM+LF | ⑨ 前复检 / ⑧a 重算 MANIFEST |
| F-3 | Low | 已按实测改写格式偏离描述：「正式标题 L151 前 L3–L144 为一份完整 §0–§12 草稿；标题后以 `**§N**` 续写 §0–§9、无 `##`；超长行 7 条 >400（1 条 >500）」；`02-stop1-candidates.md` 同步修正 | `03-eval/astra-comparison-data-point.md`、`02-stop1/02-stop1-candidates.md` |
| F-4 | Low | 已在议题②证据补 P126 报告 §7.1 表 r4 `RE-REVIEW: PASS` 与 §7.2 / OB-163 / 原始复审件 FINDINGS 冲突注记，并取 FINDINGS 口径 | `03-eval/flash-1214-1-5-comparison.md` |
| F-5 | Low | 已将 ①⑤ 来源改为「各片角色链/审查链节（P120 见 `s2-identity-evidence.md` §4 审查链记录）」 | `03-eval/flash-1214-1-5-comparison.md` |
| F-6 | Low | ① 主案原文为归档件、不追改；报告与证据引用统一取 `s2-sg8-revalidation-2.md` §8 执行流水线（不采用主案中的 §4 笔误） | 本片报告 §5 / §10 |
| F-7 | Low | 台账 P128 段「文档同步」旧字段保持起跑原文；⑧b 完成记录补注「按 §1.8.2 / §11.2 裁定不登记 `DEV_PLAN` P1.9，冲突已登记」 | 待 ⑧b 落盘 |
| F-8 | Low | 报告如实注记 C.0bi 两处相对 ①-主案拟句的收紧（移除假设议题③工具；边界例限定为既有文件编码/行尾归一）与裁定一致性 | 待 ⑧a 报告落盘 |
| F-9 | Low | 证据包 MANIFEST / SHA256SUMS 在 ⑧a 全量重算（当前中间态不追平） | ⑧a |
| F-10 | Info | 主控派单文本 §17.3 为笔误；实际依据 §13.1.10 / §5.1 / §13.3.17，无产物影响 | 本记录 |

- 结论：③ 发现全部可整改项已处置或转 ⑧a/⑧b 待办；无阻塞项。
