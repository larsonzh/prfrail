# P99 OB-TRIAGE-ASSESSMENT 输入清单（input-list）

## 必读（步骤 0 已读）

1. `docs/t027/CHECKLIST_v82.md` 与 `_EN`（§一 锚点 / §四 层 3 / §五 观察项 23 项清单）——已读
2. `docs/DELIVERY_DIRECTIVE.md` §12.1 / §12.2 / §12.4 / §7.5 / §13.1.10 / §13.2.2——已读
3. `docs/t027/REMAINING_SLICES{,_EN}.md`（P99 登记位；已知缺陷节 = DR 台账）——已读
4. `docs/validation/p58-ob-triage-assessment{,_EN}.md`（评估类先例报告）——已读结构
5. `docs/CODING_CONVENTIONS.md`（.md = BOM + LF）——已读（仓库指令承载）

## 步骤 0 锚点读数（2026-11-28）

| 项 | 读数 | 结论 |
|---|---|---|
| HEAD | `d75987c` | 与起跑消息一致 |
| origin/main | `d75987c` | 一致 |
| 准则版本 | v1.83 | 一致 |
| SELFTEST | PASS 806/806 | 一致 |
| 三作用域 | index / tree / ci 均 TOTAL_FAIL=0 | 一致 |
| v80/v81/v82（CN+EN） | 210 / 213 / 213 | 一致（CN 与 EN 对称） |
| 机械读数 | ADR 48 / OB 146 / DR 18 / 顺延 25 | 一致 |
| tmp 断言 | `.gitkeep` + `gates-cache`（base / g4b） | 一致 |

## 核心事实源

- §12.4 台账 23 项非终态 OB：观察中 13 = OB-1 / 7 / 10 / 33 / 87 / 99 / 100 / 104 / 105 / 107 / 111 / 113 / 135；待议 9 = OB-19 / 21 / 52 / 53 / 57 / 58 / 59 / 61 / 75；待办 1 = OB-69。
- spawnGit 出处 = P27 `G4b-CACHE` 报告 §5 第 5 条与 §7.3「候选 OB（诊断）」；无 §12.4 条目。
- OB-14 复评时点 = GATES-G1G5（v1.36，2026-10-18 闭环）或 GATES-TIGHTEN（v1.33，2026-10-16 闭环）先到者——均已到。
- 复评执行证据检索：`docs/validation/*.md` 检索「DR-FIX 复评 / 复评已执行 / 复评时点 / OB-14 复评」仅命中 `directive-v1.12.md`（条款订立记录），GATES-G1G5 / GATES-TIGHTEN 报告无 OB-14 复评执行记录 ⇒ 复评未执行。

## ① 评估的输入面（架构师自读）

- `docs/DELIVERY_DIRECTIVE.md` §12.4 全文（23 行原文）
- `docs/t027/CHECKLIST_v82.md` §四 层 3 与 §五
- `docs/validation/gates-g4b-cache.md` §5 / §7.3（spawnGit 出处）
- `docs/DELIVERY_DIRECTIVE.md` §12.2（复评条款）
- `docs/validation/dr-fix-enforcement-proxy.md`（DR-FIX 提交与验证证据）
- `docs/validation/p58-ob-triage-assessment.md`（先例体例）
