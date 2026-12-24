RE-REVIEW: PASS

P137 第 4 读仅复核 r3 的 N-3、N-4。两项 Medium 均已闭合，无必须修复项，可进入 ⑧a。

- **N-3 已闭合。** [中文接缝句](docs/CONTRACTS.md#L247)和[英文接缝句](docs/CONTRACTS_EN.md#L241)都将「仅 L/T 走槽内头标志提交」限定在激活槽路径后的 launch/terminal 记录中，并明确既有 R/C 槽行为不变。`launch-identity`、`terminal-closure` 仍走普通 `no-replace`，其它记录仍禁迁，与[停点 1 裁定 a.1](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md#L13)一致。
- **N-4 已闭合。** 逐件读取磁盘字节：22 份 Markdown 均为 UTF-8 有 BOM + LF，14 份 JSON 均为 UTF-8 无 BOM + LF，含 r3 指出的 4 份文件。[归档清单](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/MANIFEST.md#L1)和[校验和文件](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/SHA256SUMS.txt#L1)自身编码也合规，所列 40 项的字节数与 SHA256 全部匹配。

**守恒与范围。** 相对 `HEAD`（`78f8354`），CN/EN 各 `+4/-4`；两份契约的完整 SHA256 与指定值一致，实时 diff 与[归档差异](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff#L1)逐字节一致。逐组 SHA256 核实：三要件、升级解锁边界（除覆盖边界括注）、`unresolved` / `disproven` 按 `unproven` 执行的条款、C2 前提 P′ 完整括注、C6 仲裁／重试／前置／分层／非 Windows 条款、launch 与终局既有拒绝句、附件 C 五行及规则均未改。未见越界、等级升级或门禁解锁宣称。

本轮只读，未修改工作区文件，未重跑全量门禁。
