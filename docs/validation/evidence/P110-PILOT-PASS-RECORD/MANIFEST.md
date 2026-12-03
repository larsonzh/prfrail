# P110 证据包 MANIFEST

切片：`PILOT-PASS-RECORD`（P110）。日期：2026-12-03。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `01-arch/01-arch-design.md` | ① 架构方案书（四落点现状与拟追加措辞 / ADR-051 草案 / 升版方案 / 门禁实现口径 / 五项候选 / 风险表 / 断言矩阵 / 锚点汇总） |
| `02-stop1-ruling.md` | 停点 1 裁定逐字原文（a–e 整批采纳 + ②→⑩ 执行纪律） |
| `04-reviews/05-pre-review-r1.md` | ⑤ 预审 r1 逐字原文（`PRE-REVIEW: PASS`；F-1 至 F-3 均 Low） |
| `04-reviews/06-independent-scan-r1.md` | ⑥ 独立扫描 r1 逐字原文（五段 + `INDEPENDENT SCAN: PASS`） |
| `04-reviews/07-final-review-r1.md` | ⑦ 终审 r1 逐字原文（High/Medium/Low = 0/0/0；`FINAL REVIEW: PASS`） |
| `freedom-list.md` | 执行自由度清单（F-1 至 F-10；初稿于步骤 0，定稿于 ⑥ 后 / ⑦ 前） |
| `input-list.md` | 审查输入清单（① 方案书与后续环节共用） |

## 编码与行尾

- 本包内 `.md` 为 UTF-8 **with BOM** + LF；哈希以归档字节为准（G8-b）。
