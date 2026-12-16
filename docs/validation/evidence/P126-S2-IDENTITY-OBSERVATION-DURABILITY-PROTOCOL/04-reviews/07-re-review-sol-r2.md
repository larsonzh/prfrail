**残余发现**
1. **Medium · High-2 尚未完全闭合。** 契约 §7 的[中文块头](docs/CONTRACTS.md#L210)与[英文块头](docs/CONTRACTS_EN.md#L202)下，[A2 中文](docs/CONTRACTS.md#L231)把「无法确认接入状态」列为独立拒绝条件；[英文](docs/CONTRACTS_EN.md#L225)却写成 `unconfirmable wiring-state digest`，把状态未知写成了摘要属性。两侧都已禁止仅凭摘要缺失退回四槽，但英文没有明确拒绝「摘要可重建且一致、接入状态却无法确认」的情形。应把状态未知单列为 fail-closed 条件，不受「已知接入」前提限制。
2. **Medium · Medium-4 部分闭合。** r4 的 [`tree` 块](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r4.md#L21)覆盖本片契约，`TOTAL_FAIL=0`；[`ci` 块](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r4.md#L69)虽也为零，但其 [G3(a) 读数](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r4.md#L79)列的是 `DOCUMENTATION_PLAN` 与 `CHECKLIST_v106`，不是 P126 契约。`index` 明示待暂存，不判本轮失败。⑨ 仍须补齐覆盖同一最终修订的三作用域原文、端点和六形状对照；不能把当前 `ci` 读数当作本片证据。
3. **Low · A5 单独使用时缺少时序限定。** [A5](docs/CONTRACTS.md#L237)不再明写「供给完成后」，但 [C1](docs/CONTRACTS.md#L239)保留了这一前置，非 `current` 选择门未被放宽。建议双语在 A5 也保留该限定，避免把供给前观测用作供给后的准入证据。

**已闭合项**
- **High-1：** A5/C1 现要求以同一绑定令牌证明受保护对象上的适用 mutation rights 均被拒绝；发现 mutation right 而产生的 `REFUSED` 摘要只用于拒绝取证，不可用于准入。原发现关闭。
- **Medium-3：** [B2 中文](docs/CONTRACTS.md#L243)与[英文](docs/CONTRACTS_EN.md#L237)均要求全部升级前置满足前维持原拒绝。B1 的四重否定和既有解锁边界未变；本片不提升 Windows 耐久等级，不豁免 AT-23。

**守恒与验证**
[统一 diff](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contracts.diff)显示，[平台等价](docs/CONTRACTS.md#L228)、[四槽域](docs/CONTRACTS.md#L233)、[C6 路径](docs/CONTRACTS.md#L247)及英文对应段均未触及；既有 fail-closed 条款、跨版本摘要不等式和既有锚不迁移措辞逐字保留。身份域仍为 `:1`，四槽域仍为 `:2`。双语各 `+7/-5`，改后 SHA256 记录相符；变更清单无 schema 或 fixture 改动。

[r4 形状对照](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r4.md#L1042)的两处加粗计数差异在旧 hunk 中已存在，未发现新增形状漂移，也不宣称整文件六形状全真。r4 记录 Go 构建、检查和测试退出码均为 `0`，契约测试 `4/4`、fixture 断言 `157`、SELFTEST `849/849`。以上均为只读核对，未执行命令、未改文件；⑧ 文档同步与 ⑨ 最终取证不在本轮签认范围内。

RE-REVIEW: FINDINGS
