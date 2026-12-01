# P106 证据包 MANIFEST

切片：`S2-ENFORCEMENT-PREVALIDATION`（P106）。日期：2026-12-01。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `01-arch/01-arch-design.md` | ① 方案书（六项前置逐项复核口径 + OB-59 三方向对比与推荐 + 风险与机械核对清单 + 停点 1 五项候选架构侧意见） |
| `02-stop1-candidates.md` | 停点 1 五项候选主控回执要点与用户裁定原文要点 |
| `04-reviews/05-prereview-r1.md` | ⑤ 预审原文（r1）与处置记录 |
| `04-reviews/06-scan-r1.md` | ⑥ 独立扫描原文（r1，FINDINGS）与处置记录 |
| `04-reviews/06-scan-r2.md` | ⑥ 独立扫描原文（r2 复核轮，PASS） |
| `04-reviews/07-final-r1.md` | ⑦ 终审原文（r1，PASS）与载体说明 |
| `freedom-list.md` | 执行自由度清单（§1.7.3；首版于步骤 0 建立） |
| `input-list.md` | 审查输入清单（OB-93 逐件断言，含 LF 行数 / 字节） |

## 编码与行尾

- 本包内 `.md` 为 UTF-8 **with BOM** + LF；哈希以归档字节为准（G8-b）。
