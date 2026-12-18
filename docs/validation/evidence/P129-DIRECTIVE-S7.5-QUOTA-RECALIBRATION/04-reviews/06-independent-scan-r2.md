## Section A 范围

只读复核了准则双语、ADR、台账、r1 整改、revision record、diff、时点说明与证据包。未修改文件、未执行命令。

## Section B 发现

| r1 发现 | 整改闭合 |
|---|---|
| Medium：窗口归零范围歧义 | 已闭合。修订触发段明确按「§7.5 整条」归零，包含①行与⑦行额度例外，且明确§2.2 / §2.4白名单不变，见 [docs/DELIVERY_DIRECTIVE.md](docs/DELIVERY_DIRECTIVE.md#L871) 与 [docs/DELIVERY_DIRECTIVE_EN.md](docs/DELIVERY_DIRECTIVE_EN.md#L871)；§12.4 对应销项口径见 [docs/DELIVERY_DIRECTIVE.md](docs/DELIVERY_DIRECTIVE.md#L1349)。 |
| Low：revision record 的 numstat/SHA | 已闭合。记录使用完整64字符 SHA256，四个文件均为 `+24/-4` 或 `+1/-0`，与 diff 和改前哈希相容，见 [revision record](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/directive-revision-record.md#L1)。 |
| Low：时点口径与⑤ r2 | 已闭合。快照说明清楚区分 r2 时的22条、r2 后的26条及当前扩充状态，未改写⑤ r2 原文，见 [REVIEW-SNAPSHOT-NOTES.md](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/04-reviews/REVIEW-SNAPSHOT-NOTES.md#L1)。 |

重新扫描未发现新的 Medium+ 问题。

## Section C 复核与证据

- §1.7.4 (ii) 与 P129 口径一致：窗口按被突破条款计，且正式修订落地后该条款归零重计。
- 双语头部、§0.3 v1.98、§7.5、§12.4、ADR-055 与台账 P129 状态均已落盘；台账状态为已裁定、未完成的起跑态。
- revision record 的改前 SHA 与 [pre-change-sha256.txt](tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/02-directive/pre-change-sha256.txt#L1)逐项一致；因只读约束，未独立重算改后字节哈希。
- 当前证据包实际29个载荷文件；[MANIFEST.md](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/MANIFEST.md#L12) 与 [SHA256SUMS.txt](docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/SHA256SUMS.txt#L1) 均为29条，路径集合一致。SHA与字节级复算仍属⑧a 仅据归档记录的待核项。

## Section D 未覆盖

- P129 双语报告对尚未落盘。
- ⑦ 主读、交叉复核、盲审最终结果及⑨最终门禁原始读数尚未落盘。
- 改后全量 SHA256、精确字节数及最终 MANIFEST/SHA256SUMS 刷新未执行。
- 无法声称 Git 工作区状态或门禁已在本轮独立复算。

## Section E 声明

本轮只读独立扫描：未修改文件、未执行命令、未代替⑤/⑦审查。

**INDEPENDENT SCAN: PASS**
