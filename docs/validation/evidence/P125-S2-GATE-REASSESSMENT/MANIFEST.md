# P125 S2-GATE-REASSESSMENT 证据包 MANIFEST

- 切片：P125；日期：2026-12-15；性质：评估 / 重评类 docs-only（S-G1/S-G8 最终判定建议）。
- 证据根：`docs/validation/evidence/P125-S2-GATE-REASSESSMENT/`；配套报告：`docs/validation/s2-gate-reassessment.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。

## 1 关键结论

- 建议：S-G1 维持「不通过」、S-G8 维持 blocked；判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（承继 P124 §3）；门表零改动、不自行解锁。
- 协议先行子片立项建议 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`（建议态）；候选议题余项（脚本手段判定 / Flash 1214 ①⑤ 对照评估）形态 = 「待用户裁定：立片或并入后续治理片」。
- 门表零改动由 `05-gates/08-gate-table-zero-change.txt` 机械承载。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 9772 | 步骤 0 简报（起跑消息逐字） |
| `01-plan/01-reassessment-plan.md` | 30031 | ① 重评方案书 |
| `02-stop1/02-stop1-candidates.md` | 4815 | 停点 1 候选材料 |
| `02-stop1/02-stop1-ruling.md` | 2599 | 用户停点 1 裁定转录 |
| `03-verify/03-tester-report.md` | 17311 | ③ 事实核对报告 |
| `04-reviews/01-reassessment-final-message.md` | 30194 | ① 重评方案书原始最终消息 |
| `04-reviews/03-tester-final-message.md` | 17311 | ③ 事实核对原始最终消息 |
| `04-reviews/05-pre-review-r1.md` | 11228 | ⑤ 预审 r1 |
| `04-reviews/05-pre-review-r2.md` | 5346 | ⑤ 预审 r2 |
| `04-reviews/06-independent-scan-r1.md` | 2427 | ⑥ 独立扫描 r1 |
| `04-reviews/07-blind-review.md` | 5311 | 盲审报告 |
| `04-reviews/07-cross-review-neon.md` | 25162 | ⑦ 交叉复核（Neon） |
| `04-reviews/07-final-review-sol-r1.md` | 8529 | ⑦ 主读 r1 |
| `04-reviews/07-final-review-sol-r2.md` | 6124 | ⑦ 主读 r2 |
| `04-reviews/07-final-review-sol-r3.md` | 7030 | ⑦ 主读 r3 |
| `04-reviews/07-final-review-sol-r4.md` | 4750 | ⑦ 主读 r4 |
| `04-reviews/08-documenter-draft-cn-raw.md` | 31332 | ⑧ 文档 CN 初稿原始最终消息 |
| `04-reviews/08-documenter-draft-en-raw.md` | 38080 | ⑧ 文档 EN 初稿原始最终消息 |
| `04-reviews/08-documenter-final-message-r1.md` | 6443 | ⑧ 文档角色定稿最终消息（r1） |
| `04-reviews/08-documenter-final-message-r2.md` | 5131 | ⑧ 文档角色定稿最终消息（r2） |
| `04-reviews/findings-index.md` | 7877 | 发现与整改索引 |
| `05-gates/08-gate-table-zero-change.txt` | 1720 | 门表零改动机械证据 |
| `05-gates/09-gate-readings.txt` | 1299 | 门禁与自测读数 |
| `05-gates/gate-baseline-ci.txt` | 4749 | 步骤 0 门禁基线（原始捕获，含 CP936 捕获编码痕迹，原样保留） |
| `05-gates/gate-baseline-index.txt` | 4177 | 步骤 0 门禁基线（原始捕获，含 CP936 捕获编码痕迹，原样保留） |
| `05-gates/gate-baseline-tree.txt` | 4181 | 步骤 0 门禁基线（原始捕获，含 CP936 捕获编码痕迹，原样保留） |
| `05-gates/gate-final-ci.txt` | 4740 |  |
| `05-gates/gate-final-index.txt` | 6424 |  |
| `05-gates/gate-final-tree.txt` | 6427 |  |
| `05-gates/local-validation-final.txt` | 1287 |  |
| `05-gates/old-phrasing-grep.txt` | 2263 | 旧口径 grep 结果 |
| `06-glm/glm-batch1.md` | 9538 | GLM 批量核对（glm-batch1） |
| `06-glm/glm-batch2.md` | 9794 | GLM 批量核对（glm-batch2） |
| `06-glm/glm-batch3.md` | 6942 | GLM 批量核对（glm-batch3） |
| `freedom-list.md` | 3141 | 执行自由度清单 |
| `input-list.md` | 2632 | 只读输入清单 |

## 2 未入库文件清单

- 无（本包全部条目为随片入库工件）。

## 3 重建说明

- 载荷由当轮 `tmp/` 工件机械搬运并归一编码；`.md` 为 UTF-8 with BOM + LF，`.txt` 为 UTF-8 without BOM + LF。
- `SHA256SUMS.txt` 与 `MANIFEST.md` 同轮在最终编码归一后生成。
