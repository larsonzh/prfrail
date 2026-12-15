ADVISOR REVIEW: FINDINGS

**已独立核验通过（磁盘实证）**：
- M-1：`scope-evidence.md` 重生成后覆盖全部 4 件 tracked 文档（准则对 + 台账对，各含 hunk 改前/改后 + 归一化/raw SHA256）；`make-scope-evidence.js` 以 `git status --porcelain=v1 --untracked-files=no` 动态派生、无硬编码清单；三作用域读数均为 `changed=4` + `TOTAL_FAIL=0`（tree/index/ci 三文件实读）；报告 §23 主提交清单含准则对；报告头部边界注明 §12.4 台账登记系不升版、非规则语义变更。
- M-2：§18 额度行逐字符合要求；§8 流水线含 ⑦ r1–r5 + Neon 行且耗时与 `dispatch-audit-stdout.txt` 机械读数逐项一致（968.3/629.4/521.0/234.7/628.1 s）；§7.8.5 停止决策五字段在 §11/§18/OB-159 行均在；§5/§18 均记 OB max 158→159。
- M-3：CN/EN 报告 §9/§11 r4 均为 `2 Medium + 1 Low`；残留的 `3 Medium + 1 Low` 均为合法的 r2/r3 行。
- Low 修复：README §4 已补 ⑦ r5 + 裁定 B 履历；`old logs` 已绝迹、统一 `old outputs`；Option A/B 单命令块择一、回传提示含证据包路径；README 现盘 SHA256 = 检查文件 AFTER 值（`A2AF7C51...`）、runner 现盘 SHA256 = `28037FEE...A300E4` 与报告/检查一致（零改动）；`make-r5-check.js` 及生成的检查文件均含 `R4_CARRIED_READINGS` 同哈希沿用注记；`run-elevated.ps1:250-275` 边界与代码实况吻合并按裁定 B 冻结、报告 §9 已登记；报告 §9 旧措辞（「重试前须归档」）已对齐为「归档并移出」+ 精确基线 SHA；§12④ 已枚举 r2–r5；OB-159 双语（CN/EN §12.4 L1307）五字段齐、用户裁定类、不作先例；freedom-list F-14 在；§11 完整记录 Neon `CROSS-REVIEW: FINDINGS（3M+4L）→ 裁定 B 修复、免追加读、独立性降低、机械核验 + 顾问独立复核 + ⑨ 覆盖`。

| 严重度 | 位置 | 问题 | 修复 |
|---|---|---|---|
| Medium | `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/11-sol-r1-remediation.md:10`（连带 :12） | Neon Low #2 第三子项未落实：L10 仍写「**最终**脚本 SHA256 `591202B7...`」（与 L74 终态 `28037FEE...A300E4` 冲突，正是 Neon 原判据），L12 仍称「`git diff --name-only HEAD` 仅两条台账文件」（与现已 4 件的动态 scope 证据矛盾），且文件内无「r1 时点记录」标注；而报告 §9/§11 宣称「3 Medium + 4 Low **全量**整改」、§12④ 括注「§1 为 r1 时点记录」仅存在于报告、未落到该文件 ⇒ 完整性声明与磁盘不符 | 删除/改写 L10 的「最终」标签（如「r1 时点脚本 SHA256」）；在 §1 标题下补一行时点标注；L12 追加「（r1 时点；Neon M-1 整改后 scope 覆盖 4 件）」 |
| Low | `docs/validation/s2-sg8-revalidation-2.md` §19 机械读取头 | 引用的头 `TRANSCRIPT_SHA256=D1E40AF.../TRANSCRIPT_LINES=3643/RUN_SUBAGENT_COUNT=15` 与已重生成的 `05-gates/dispatch-audit-stdout.txt`（`6BEAEDA9.../4000/16`，含 ⑧a 行 L3653/b3608711、759 s）不一致——属 ⑧a 完成后重跑的时序漂移，报告括注已预告追加，但交付态引文与附盘 stdout 不再逐字节对应 | ⑧b/⑨ 追加 ⑧ 行到 §19 表并把机械头引文刷新为 16 行快照（或注明引文为 15 行时点快照） |

**残留提示（不阻断）**：stdout 第 14 行（r5）「结论首行」捕获含导语、报告 §19 用干净终态标记——⑧b 追加时保持 stdout 原文不改写即可；§23 G7-b/G8-b 读数留待证据包迁入后由主控填入（计划内）。

**⑩ 判定建议**：Medium 项为文档一致性残留、修复成本极低（review 追踪文件两行文本），建议在 ⑧b/⑨ 随报告回填一并修正后再停于 ⑩，避免「全量整改」声明与证据包留盘内容不符；无其他阻断项。
