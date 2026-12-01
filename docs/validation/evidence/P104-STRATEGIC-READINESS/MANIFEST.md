# P104 证据包 MANIFEST

切片：`STRATEGIC-READINESS`（P104）。日期：2026-11-30。

本包含 `MANIFEST.md` 与 `SHA256SUMS.txt` 两件元数据，其余为载荷；每次并入同轮更新（§13.1.12）。

## 归档条目清单

| 载荷 | 内容 |
|---|---|
| `00-briefing.md` | 起跑消息逐字原文（§13.1.10） |
| `input-list.md` | 审查输入清单（OB-93 逐件断言，含 LF 行数 / 字节） |
| `freedom-list.md` | 执行自由度清单（§1.7.3；首版于步骤 0 建立） |
| `01-arch/01-arch-design.md` | ① 方案书（三工作包设计 + WP1 扫描口径与脚本设计 + WP2 打分表与推荐 + WP3 S2 衔接论证 + 风险与机械核对清单） |
| `01-arch/02-assessment-draft.md` | ② 评估草稿（WP1 读数与 RC 分组、WP2 8 维打分与待核、WP3 H/S 次序、风险登记） |
| `02-stop1-candidates.md` | 停点 1 五项候选（a–e）主控回执原文 |
| `03-ruling-stop1.md` | 停点 1 用户裁定逐字原文（2026-11-30） |
| `04-reviews/05-pre-review-r1.txt` | ⑤ 预审 r1 逐字原文 |
| `04-reviews/06-scans-all-rounds.txt` | ⑥ 独立扫描三轮逐字原文（r3 末轮结论行与其 SEVERITY 行冲突，后由 r4 收口） |
| `04-reviews/06-scan-r4.txt` | ⑥ 第 4 次机械复核轮逐字原文（用户 2026-12-01 授权；`INDEPENDENT SCAN: PASS`，无 SEVERITY 行） |
| `04-reviews/07-sol-all-rounds.txt` | ⑦ Sol 终审与三轮复审逐字原文 |
| `04-reviews/07-neon-cross.txt` | ⑦ Neon 交叉复核逐字原文（FINDINGS，已整改） |
| `04-reviews/07-carbon-long.txt` | ⑦ Carbon 文档档长读逐字原文（含 WP1 根因分组） |
| `04-reviews/batch-glm.txt` | 批量辅助 GLM 两批机械核对 |
| `05-scan/scan-table-cols.js` | WP1 扫描脚本（一次性；测试专用 `--no-exclude`） |
| `05-scan/table-cols.csv` | WP1 实跑输出（CSV，100 条） |
| `05-scan/table-cols.json` | WP1 实跑输出（JSON，100 条） |
| `05-scan/03-verify.md` | ③ 验证记录（含更正注记与 `--no-exclude` 补证） |

## 待并入

## 编码与行尾

- 本包内 `.md` 为 UTF-8 **with BOM** + LF；`.txt` / `.csv` / `.json` 为无 BOM + LF；哈希以归档字节为准（G8-b）。
