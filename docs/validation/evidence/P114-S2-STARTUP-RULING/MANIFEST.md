# P114 证据包 MANIFEST

切片：`S2-STARTUP-RULING`（P114）。日期：2026-12-06。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 步骤 0 简报（锚点实测、步骤链、停点 1 候选、边界） |
| `01-arch/01-arch-design.md` | ① 架构方案书（三方向对比、推荐、S-G8 判定式、五子片路线图、风险清单、停点 1 裁定 §8） |
| `02-stop1-candidates.md` | 停点 1 五项候选回执（含推荐与风险标注；附段为裁定前历史快照） |
| `03-stop1-ruling.md` | 用户停点 1 裁定原文逐字转录 + 锚点校准（`CONTRACTS:229` → `:228`） |
| `04-reviews/05-pre-review-r1.md` | ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 第 1 读逐字原文 |
| `04-reviews/05-pre-review-r2.md` | ⑤ 第 2 读（原位复审）逐字原文 |
| `04-reviews/07-final-review-r1.md` | ⑦ `independent-reviewer` + `GPT-5.3-Codex (copilot)` 终审第 1 读逐字原文 |
| `04-reviews/07-final-review-r2.md` | ⑦ 终审第 2 读（原位复审）逐字原文 |
| `freedom-list.md` | 执行自由度清单（§1.7.3；F-1..F-9 与边界声明） |
| `input-list.md` | 审查输入清单（必读 12 件 + 关键事实摘录） |

## 编码与行尾

- 本包内 `.md` 为 UTF-8 **with BOM** + LF；`SHA256SUMS.txt` 为 UTF-8 **without BOM** + LF；哈希以归档字节为准（G8-b）。

## 冻结与只读

- 本包为 P114 新增载荷，无冻结历史件；⑧b 之后不再改写，任何更正走新增文件并在报告对登记。
