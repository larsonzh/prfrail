RE-REVIEW: FINDINGS

1. **N-3（Medium，必须修复）：激活条款的「仅 L/T」未限定范围。** [中文接缝句](docs/CONTRACTS.md#L247)和[英文接缝句](docs/CONTRACTS_EN.md#L241)按字面排除了既有 R/C 槽的头提交，与[中文发布规则](docs/CONTRACTS.md#L243)和[英文发布规则](docs/CONTRACTS_EN.md#L237)冲突。应将「仅 L/T」限定在 launch/terminal 记录中，明确既有 R/C 行为不变。identity/closure 保持普通 `no-replace`、不迁入槽容器，以及 `terminals/` 与 `launches/` 同等的构造器引导、组件复检和 corruption 纪律，均已落实。
2. **N-4（Medium，必须修复）：证据包仍有 4 份编码违规。** 两份指定抽检样本均为 UTF-8 with BOM + LF，但全包扫描共 20 份 Markdown、13 份 JSON，发现：
   - [Neon 原文](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-cross-review-neon.md)和[r2 原文](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-re-review-sol-r2.md)均缺 BOM，分别有 58、10 处 CRLF。
   - [Neon 回执](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-cross-review-neon.json)和[r2 回执](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-re-review-sol-r2.json)均无 BOM，但各有 8 处 CRLF。只需机械归一化，不改内容。

**已闭合：** R1-05 的 F-3、F-4、F-7 已明确列入 [修订记录 §5](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md#L71)及 P138 [中文台账](docs/t027/REMAINING_SLICES.md#L3558)、[英文台账](docs/t027/REMAINING_SLICES_EN.md#L3545)，仍为候选、未启动。N-1 的单槽态映射、R/C/L/T 分槽适用及表体守恒，N-2 的激活前提与普通读取保留，N-5 的前款指代、英文术语及反引号，N-6 的溯源锚与反外推边界，均核对通过。

**机械复核：** 磁盘 SHA256 前缀 CN `3716768a…`、EN `ff075fc5…`，`git diff --numstat` 各 `+4/-4`。指定守恒句及附件 C 表体未改；文件变更未超出裁定范围，未见等级升级或门禁解锁宣称。本轮未修改任何仓库文件，未重跑全量门禁。
