# P105 证据包 MANIFEST

切片：`LEDGER-COLUMN-DRIFT-FIX`（P105）。日期：2026-12-01。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `01-arch/01-arch-design.md` | ① 方案书（RC 处置映射 + 逐文件修法计划 + 逐字保全规则 + 重扫验收口径 + 风险 + 机械核对清单） |
| `02-stop1-candidates.md` | 停点 1 五项候选（a–e）主控回执原文 |
| `freedom-list.md` | 执行自由度清单（§1.7.3；首版于步骤 0 建立） |
| `input-list.md` | 审查输入清单（OB-93 逐件断言，含 LF 行数 / 字节） |

## 编码与行尾

- 本包内 `.md` 为 UTF-8 **with BOM** + LF；哈希以归档字节为准（G8-b）。
