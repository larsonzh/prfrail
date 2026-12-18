## Section A 范围

只读核对准则、差异件、ADR/台账、停点裁定、证据包与指定收敛报告；未执行命令、未修改文件。

## Section B 发现

| 严重度 | 锚点 | 发现 |
|---|---|---|
| Medium | [§1.7.4(ii)](docs/DELIVERY_DIRECTIVE.md#L285-L286)、[§7.5 修订触发](docs/DELIVERY_DIRECTIVE.md#L871)、[§12.4 P129 销项](docs/DELIVERY_DIRECTIVE.md#L1349) | 窗口归零范围未消除歧义：`§1.7.4(ii)` 按“被突破条款”分别计窗，P129 实际只正式修订 §7.5，却以“整条归零”并销项 P126/P128 的 ① 类（§2.2/§2.4）例外。应明确仅重置 §7.5 窗口，或另立授权依据和条款修订说明；否则会误关闭 P126/P128 的 ① 类计数。 |
| Low | [修订记录](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-revision-record.md#L3)、[表行](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-revision-record.md#L10-L13) | 修订记录内部不一致：正文写 CN/EN 均 `+23/-4`，表格和差异件均为 `+24/-4`；改后 SHA256 同时为截断值加省略号，证据不可逐字复核。 |
| Low | [⑤ r2](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/04-reviews/05-pre-review-r2.md#L8)、[MANIFEST](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/MANIFEST.md#L12-L37)、[SHA256SUMS](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/SHA256SUMS.txt#L1-L26) | ⑤ r2 写成 22 条/22 行、freedom-list 为 2154 字节；磁盘现状为 MANIFEST 26 行、SHA256SUMS 26 行，freedom-list 实为 2211 字节，需刷新并标注时点口径。 |

## Section C 复核与证据

- §7.5 表行已落 1+4，第四复审收窄口径、① 行 ≤1、修订触发段与超限停止分工吻合；双语主体、ADR-055、台账 P129 悬起状态均已落盘。
- 收敛事实核对：P111 r5 收窄、P115 r4 `PASS`、P124/P127 r5 `FINDINGS`、P125/P126/P127 满额未达 `PASS`、P128 r3/r4 收敛至 `PASS`，与指定来源一致；P126 r4 按 OB-163/P128 裁定口径采用 `FINDINGS`，历史表格冲突不追改。
- P108 归因已明确为记录态；即使首条误标 ⑦，触发段与 OB-157 均为角色无关口径，严格按 ⑦ 重算仍于 P113 达阈。
- ③ 强制事实核对与 ④ 本地验证通过，⑤ r1/r2 已闭合其原有 M-1、Low 3 项；本轮未发现未修复的 Medium+ 问题之外的上述三项。

## Section D 未覆盖

- P129 报告对尚未落盘，不据此判缺陷。
- ⑦ 主读/交叉、盲审报告、⑨ 最终门禁原始读数、改后全量 SHA256 复算及证据包最终 ⑧a 刷新未覆盖。
- 当前只能做磁盘归档核对，无法声称已执行门禁或复算哈希。

## Section E 声明

本次为只读独立扫描：未修改文件、未运行命令、未代替 ⑦ 做终审。

**INDEPENDENT SCAN: FINDINGS**
