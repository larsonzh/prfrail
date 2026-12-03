# P109 证据包 MANIFEST

切片：`S2-ENFORCEMENT-ASSEMBLY`（P109）。日期：2026-12-03。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `01-arch/01-arch-design.md` | ① 架构方案书（argv 注入面 / 矩阵重立 / KL-1 KL-4 / FrozenSpawn / 契约覆盖核查 / 五项候选 / 断言矩阵 / 风险表 / 锚点汇总 + 主控锚点复核） |
| `02-stop1-ruling.md` | 停点 1 裁定逐字原文（a–e 整批采纳 + e 两点专项） |
| `freedom-list.md` | 执行自由度清单（F-1..F-9；⑦ 输入包内已含同文，落点补齐于 ⑧c） |
| `input-list.md` | 审查输入清单 |

## 编码与行尾

- 本包内 `.md` 为 UTF-8 **with BOM** + LF；哈希以归档字节为准（G8-b）。
