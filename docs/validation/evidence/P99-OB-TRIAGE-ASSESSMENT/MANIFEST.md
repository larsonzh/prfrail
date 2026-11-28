# P99 证据包 MANIFEST

切片：`OB-TRIAGE-ASSESSMENT`（P99）。日期：2026-11-29。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷。载荷在步骤 0 与后续阶段逐次并入；每次并入均同轮更新本清单与哈希（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `input-list.md` | 输入清单与步骤 0 锚点实测 |
| `freedom-list.md` | 执行自由度清单（§1.7.3；片内追加待 ⑧b 终态回写） |
| `01-arch/01-arch-assessment.md` | ① 架构师三合一评估表（23 OB 逐行 + spawnGit + OB-14 复评方案；停点 1 候选项） |
| `02-ruling-stop1.md` | 停点 1 用户裁定逐字原文（A–D 四项 + 纪律） |
| `02b-ruling-reassessment.md` | 复评判定裁定逐字原文（UsageError 口径 (a) / 双轨③ / 顺延第 26 次 + 续跑指令） |
| `04-reviews/05-pre-review-r1.txt` | ⑤ 预审 r1 逐字原文（`FINDINGS`：2M+2L） |
| `04-reviews/05-pre-review-r2.txt` | ⑤ 预审 r2 逐字原文（`PASS WITH FIXES`：1L 已闭环） |
| `04-reviews/07-final-r1.txt` | ⑦ 终审逐字原文（`FINAL REVIEW: PASS` + 复评判定：可捕获 1 条 ⇒ 3/5 不达标） |
| `04-reviews/07-final-r2.txt` | ⑦ 复审逐字原文（`RE-REVIEW: PASS WITH FIXES`：2L 转录截断已补全） |
| `03-mech/drfix-g6-c8889dd.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g6-d6592e9.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g6-ff259b2.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g6-9f68a52.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g6-1b01115.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g7-c8889dd.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g7-d6592e9.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g7-ff259b2.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g7-9f68a52.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
| `03-mech/drfix-g7-1b01115.txt` | DR-FIX 复评机械锚点实跑 stdout（`--check=` 判据名见文件名） |
