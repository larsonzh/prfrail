# findings-index（P131 审查发现对照）

| 环节 | 轮次 | 结论行 | 发现 | 处置 |
|---|---|---|---|---|
| ① 方案书 | r1 | `DESIGN: FINDINGS` | 两项提请裁定（提升面口径并存 / 判定式映射） | 并入停点 1 裁定与报告 §2 |
| ③ 事实核对 | r1 | `TEST: FINDINGS` | 1 Medium + 4 Low | `03-verify/tester-findings-disposition.md`，均已落报告 |
| ⑤ 预审 | r1 | `PRE-REVIEW: FINDINGS` | 2 High + 2 Medium + 4 Low | 已整改（见 05-pre-review-r1.md） |
| ⑤ 预审 | r2 | `PRE-REVIEW: PASS WITH FIXES` | 1 Medium + 2 Low | 已整改（见 05-pre-review-r2.md） |
| ⑥ 独立扫描 | r1 | `INDEPENDENT SCAN: PASS` | 0 | — |
| 盲审 | r1 | `BLIND REVIEW: PASS` | 0 | 单次派单；模型最终消息内部含两段重复文本，逐字归档未改、一份回执；如实登记（见下「备注」） |
| ⑦ 主读 | r1 | `FINAL REVIEW: FINDINGS` | 6 Medium + 1 Low | 已整改 |
| ⑦ 主读 | r2 | `RE-REVIEW: FINDINGS` | M1 / M2 / M5 未闭环 + 1 Low | 已整改 |
| ⑦ 主读 | r3 | `RE-REVIEW: PASS WITH FIXES` | 1 Low | 已整改 |
| ⑦ 交叉 | r1 | `CROSS-REVIEW: FINDINGS` | 3 Medium + 5 Low + 1 Info | 已整改 |
| ⑦ 主读 | r4 | `RE-REVIEW: FINDINGS` | CR-2 部分闭合、CR-5 部分闭合 | 已整改（本文件备注 + §5.5 补基线边界） |
| ⑦ 主读 | r5 | `RE-REVIEW: FINDINGS` | 仅余 CR-2 来源定位 | 补原始捕获件与哈希机械闭合（1+4 用尽，未加轮）；见 `07-final-review-sol-r5.md` |
| GLM 批量辅助 | batch1 | `GLM-BATCH1: COMPLETE` | 3 Info | 无需整改（见 `06-glm/glm-batch1.md`） |
| GLM 批量辅助 | batch2 | `GLM-BATCH2: FINDINGS` | L-1 | 已修（报告 §4 标题与镜像）；见 `06-glm/glm-batch2.md` |
| GLM 批量辅助 | batch3 | `GLM-BATCH3: FINDINGS` | F-1–F-4 | F-1 证据包已建（⑨）、F-2 已回填、F-3 回执 16 件、F-4 载荷计数口径已更正；见 `06-glm/glm-batch3.md` |

## 备注（盲审归档重复文本）

- 盲审为单次 `runSubagent` 派单（回执 1 份：`06-dispatch-receipts/07-blind-review.json`，`retryOf: null`）。
- 会话侧捕获的原始返回文件内含两段 `BLIND REVIEW: PASS` 文本（同一次返回的尾部重复，第二段措辞与链接格式不同并新增 tester F-1–F-4 说明）；归档 `07-blind-review.md` 按原样保留、未改写。
- 如实登记为「模型单次输出内部重复」，非两次派单；不新增回执。
- 来源核验（回应 r5 CR-2）：原始捕获件已归档为 `04-reviews/07-blind-review-raw-capture.txt`（SHA256 `ab1c37791281d3d5df4ba8c04f1050222bc2c5cc961b3d9d4107784640af6b01`，13515 B），与 `07-blind-review.md` 逐字节相等，确认两段文本来自同一次返回。
