# P106 审查输入清单（OB-93 时序说明：逐件断言申报输入存在）

切片：`S2-ENFORCEMENT-PREVALIDATION`（P106）。日期：2026-12-01。读数口径 = 磁盘 LF 行数与字节数（步骤 0 机械实测）。

| # | 输入（路径；LF 行数 / 字节） | 用途 |
|---|---|---|
| 1 | `docs/t027/CHECKLIST_v89.md`（219 / 32,375） | 步骤 0 锚点、§四 队列、§五 观察项、§六 待裁定（D-3 指向） |
| 2 | `docs/t027/CHECKLIST_v89_EN.md`（219 / 35,712） | 同上（EN 侧） |
| 3 | `docs/validation/strategic-readiness.md`（171 / 16,897） | P104 §3 的 8 维与 N-1…N-4、§4 的 WP3 六项前置清单与 D-1…D-6 |
| 4 | `docs/validation/strategic-readiness_EN.md`（171 / 19,507） | 同上（EN 侧） |
| 5 | `docs/validation/agentrunner-pid-reader.md`（134 / 9,539） | A6 三态契约现状（读者侧四类） |
| 6 | `docs/validation/agentrunner-pid-reader_EN.md`（134 / 10,915） | 同上（EN 侧） |
| 7 | `docs/validation/contracts-quota-align.md`（347 / 32,669） | P46：agent-stub 恒定写落地 + 路径 D 零改动事实 |
| 8 | `docs/validation/contracts-quota-align_EN.md`（347 / 36,759） | 同上（EN 侧） |
| 9 | `docs/DELIVERY_DIRECTIVE.md`（2703 / 566,674） | §6.3 的 G1-a 行、§11.1、§12.1、§12.4 的 OB-59 行（含 D-1 注记）、§13.1.10、§13.2.2 |
| 10 | `docs/DELIVERY_DIRECTIVE_EN.md`（2703 / 690,054） | 双语严格同位镜像基准（六形状） |
| 11 | `docs/ADR_REGISTER.md`（117 / 67,984） | ADR-044 / ADR-045 / ADR-047 的状态与依据 |
| 12 | `docs/ADR_REGISTER_EN.md`（118 / 80,853） | 同上（EN 侧；两侧行数差异为存量事实，不在本片范围） |
| 13 | `docs/CODING_CONVENTIONS.md`（88 / 6,523） | 编码与行尾硬规则（`.md` = BOM + LF；`.json` = 无 BOM + LF） |
| 14 | `docs/t027/REMAINING_SLICES.md`（3014 / 489,131） | P104 / P105 段体例与完成记录体例 |
| 15 | `docs/t027/REMAINING_SLICES_EN.md`（3001 / 554,064） | 同上（EN 侧） |
| 16 | `docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/00-briefing.md` | 起跑消息逐字原文（§13.1.10） |

## 说明

- 本清单在步骤 0 建立；① 方案书与 ⑤⑥⑦ 的实际输入包在各自派单前逐件复核，缺件即补。
- 第 12 条的两侧行数差异属存量事实（`ADR_REGISTER{,_EN}` 不在本片改动范围），如实登记不修。
