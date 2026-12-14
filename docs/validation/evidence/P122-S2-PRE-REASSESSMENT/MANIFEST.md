# P122 `S2-PRE-REASSESSMENT` 证据包 MANIFEST

- 切片：P122；日期：2026-12-11；性质：评估（重评建议，只出建议不自行判）。
- 证据根：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/`；配套报告：`docs/validation/s2-pre-reassessment.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。

## 1 关键结论

- S-G1 维持「不通过」、S-G8 维持 blocked；本片不改写门表、不宣称任何门解锁。
- 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（P121 口径）。
- 装配身份接线片仅出立项建议（名称 / 范围 / 规模 / ⑦ 档位 / 探针面 / 步骤链 / 风险），待用户点名裁定。
- 三项候选议题各给处理建议；本片不改准则、不改契约。
- 门表零改动由 `05-gates/08-gate-table-zero-change.txt` 机械承载。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 9852 | 步骤 0 简报（起跑消息逐字） |
| `input-list.md` | 1986 | 只读输入清单 |
| `freedom-list.md` | 2359 | 执行自由度清单与主控亲修登记 |
| `01-proposal/01-proposal.md` | 20328 | ① 重评建议方案书 |
| `02-stop1/02-stop1-ruling.md` | 2147 | 用户停点 1 裁定逐字转录 |
| `03-verify/03-tester-report.md` | 18869 | ③ 事实与锚点核对报告 |
| `04-reviews/05-pre-review-r1.md` | 14746 | ⑤ 预审 r1 |
| `04-reviews/05-pre-review-r2.md` | 7514 | ⑤ 复审 r2 |
| `04-reviews/06-independent-scan-r1.md` | 4051 | ⑥ 独立扫描 r1 |
| `04-reviews/06-independent-scan-r2.md` | 3432 | ⑥ 独立扫描 r2 |
| `04-reviews/06-independent-scan-r3.md` | 4172 | ⑥ 收尾扫描 r3 |
| `04-reviews/07-final-review-r1.md` | 7344 | ⑦ 终审 r1 |
| `04-reviews/07-final-review-r2.md` | 3065 | ⑦ 复审 r2 |
| `05-gates/08-gate-table-zero-change.txt` | 3927 | 门表零改动机械证据 |
| `05-gates/09-gate-readings.txt` | 2786 | 门禁与自测读数 |

## 2 未入库文件清单

- 无。

## 3 重建说明

- 载荷由当轮 tmp 工件机械搬运并归一编码；`.md` 为 UTF-8 with BOM + LF，`.txt` 为 UTF-8 without BOM + LF。
