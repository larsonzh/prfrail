# P108 审查输入清单（OB-93 时序说明：逐件断言申报输入存在）

切片：`S2-ENFORCEMENT-HOOKUP`（P108）。日期：2026-12-02。读数口径 = 磁盘 LF 行数与字节数（步骤 0 机械实测，均为**改动前**读数）。

| # | 输入（路径；LF 行数 / 字节） | 用途 |
|---|---|---|
| 1 | `docs/t027/CHECKLIST_v91.md`（229 / 34,495） | §一 锚点、§四 队列、§六 下一裁定项、附段 A 顺延第 33 次登记义务 |
| 2 | `docs/t027/CHECKLIST_v91_EN.md`（229 / 39,030） | 同上（EN 侧） |
| 3 | `docs/validation/s2-enforcement-prevalidation.md`（163 / 16,326） | P106 报告对：六项前置结论 + OB-59 三方向方案 |
| 4 | `docs/validation/s2-enforcement-prevalidation_EN.md`（163 / 20,184） | 同上（EN 侧） |
| 5 | `docs/validation/ob59-a-report-injection.md`（169 / 13,174） | P107 报告对：A 实施与真实路径三态现状 |
| 6 | `docs/validation/ob59-a-report-injection_EN.md`（169 / 15,263） | 同上（EN 侧） |
| 7 | `docs/ADR_REGISTER.md`（117 / 67,984） | ADR-044 / ADR-045 / ADR-047 状态与依据；ADR 编号上界 |
| 8 | `docs/ADR_REGISTER_EN.md`（118 / 80,853） | 同上（EN 侧；两侧行数差异为存量事实，不在本片范围） |
| 9 | `docs/CONTRACTS.md`（410 / 93,756） | A6 段（`:263` 起）离线 pinned CLI 运行与证据口径 |
| 10 | `docs/DELIVERY_DIRECTIVE.md`（2,706 / 570,043） | §6.3 / §11.1 / §12.1 / §12.2 / §13.1.10 / §13.2.2 / §12.4 表尾 |
| 11 | `docs/DELIVERY_DIRECTIVE_EN.md`（2,706 / 694,312） | 双语严格同位镜像基准（六形状） |
| 12 | `internal/adapters/ai_probe_copilot.go`（513 / 24,486） | 真实候选探针路径现状（准入路径梳理的代码锚点） |
| 13 | `docs/CODING_CONVENTIONS.md`（88 / 6,523） | 编码与行尾硬规则（`.md` = BOM + LF；`.json` = 无 BOM + LF） |
| 14 | `docs/t027/REMAINING_SLICES.md`（3,060 / 497,183） | P106 / P107 段体例与完成记录体例 |
| 15 | `docs/t027/REMAINING_SLICES_EN.md`（3,047 / 563,182） | 同上（EN 侧） |
| 16 | `docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/00-briefing.md` | 起跑消息逐字原文（§13.1.10） |

## 说明

- 本清单在步骤 0 建立；① 方案书与 ⑤⑥⑦ 的实际输入包在各自派单前逐件复核，缺件即补。
- 第 8 条的两侧行数差异属存量事实（`ADR_REGISTER{,_EN}` 只在停点 1 裁定立 ADR-049 时改动），如实登记不修。
- 第 10 / 11 条为步骤 0 改动前读数；改动后读数由 ⑨ 机械项另记。
