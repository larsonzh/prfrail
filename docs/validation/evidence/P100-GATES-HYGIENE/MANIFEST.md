# P100 证据包 MANIFEST

切片：`GATES-HYGIENE`（P100）。日期：2026-11-29。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `input-list.md` | 输入清单、步骤 0 锚点与缺陷定位 |
| `freedom-list.md` | 执行自由度清单（§1.7.3） |
| `01-arch/01-arch-design.md` | ① 方案书（OB-105 三候选 / 表格修复清单 / 盲区三因 / 升版判定） |
| `02-impl-report.md` | ② 实现报告（改动清单 / A/B / 机械证明 / 偏离五项） |
| `04-reviews/03-test-report.txt` | ③ 测试独立复核逐字原文（`TEST: PASS`：3 Low） |
| `04-reviews/05-pre-review.txt` | ⑤ 预审逐字原文（`PRE-REVIEW: PASS`） |
| `04-reviews/06-scan.txt` | ⑥ 独立扫描逐字原文（`INDEPENDENT SCAN: PASS`） |
| `04-reviews/07-final-r1.txt` | ⑦ 终审 r1 逐字原文（`FINAL REVIEW: PASS`：0 发现） |
| `05-ab/ab-report.md` | A/B 对照报告（三组捕获：before / after / before-replay） |
| `05-ab/proof.md` | 机械证明读数（14 条断言） |
| `05-ab/capture.js` | A/B 捕获器（23 组 × exit 码记录） |
| `05-ab/proof.js` | 机械证明脚本 |
| `05-ab/compare.js` | 逐文件哈希比较脚本 |
| `03-ruling-stop1.md` | 停点 1 用户裁定逐字原文（五项裁定） |
