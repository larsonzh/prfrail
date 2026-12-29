# P148 CONTRACTS 修订记录（S2-IDENTITY-CLOSURE-PROTOCOL）

- 时点：2026-12-29 · 主控：DeepSeek V4.1 Flash (deepseek)，Max 档（全程一档）
- 依据：用户 2026-12-29 停点 1 裁定（选项 A，按 `01-proposal-r1.md` §4 草案全文执行，CN/EN 句级）；转录 `docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/02-stop1/02-stop1-ruling.md`
- 范围：仅 `docs/CONTRACTS.md` 与 `docs/CONTRACTS_EN.md`；零生产代码 / 解析器 / 门表 / 准则 / schemas / fixtures / `tools/gates/**` 判据本体改动

## 1 改前 / 改后 SHA256 与 numstat

| 文件 | 改前 SHA256 | 改后 SHA256 | numstat |
|---|---|---|---|
| `docs/CONTRACTS.md` | `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` | `8fe52bbd0852594f91194a8f94a84ec76f60d0c5db8241892111818197b3e709` | `+4 / -4` |
| `docs/CONTRACTS_EN.md` | `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` | `762bcf0aef0f99d3d7496b3c5de0d7d627fe6e97b7d92a3fea679c18c446cec8` | `+4 / -4` |

- 锚点（改后行号，仅作定位提示、以磁盘原文为准）：CN `:243`（槽发布可见性句·盲审整改）/ `:245`（记录类覆盖边界句）/ `:247`（C6 定义、接缝范围、预建全集、槽容器格式、证据门槛映射）/ `:310`（附件 C 表头注记）；EN `:237`（槽发布可见性句·盲审整改）/ `:239` / `:241` / `:298`。
- 完整差异：`contracts.diff`（同目录）。
- ① r2 复核后修复（2026-12-29）：槽容器格式句替换时误吞 P137 既有「生产构造器对 `terminals/` 适用与 `launches/` 同等…纪律。」句（CN/EN 双侧），已逐字恢复（CN 行 247、EN 行 241 原位；numstat 仍为 CN +3/-3、EN +3/-3，SHA256 为恢复后值）。
- 盲审 Medium 整改（2026-12-29，⑦ 前；⑤ ⑥ 之后）：§7 段首槽发布可见性句（CN `:243` / EN `:237`）由「**R/C 与 L/T 记录文件**」扩展为「**R/C 与 L/T、`launch-identity` 与 `terminal-closure` 记录文件**」（CN/EN 对称），消除与五名闭集扩展后的内部不一致（盲审 `BLIND REVIEW: FINDINGS` Medium-1）；numstat 变为 CN +4/-4、EN +4/-4，SHA256 为整改后值；该修正属停点 1 裁定选项 A 语义范围内的句级一致性修正（照 P137「追加一致性修正（逐处披露）」先例），不新增裁定。
- ⑦ r1 终审 Medium-1 整改（2026-12-29）：槽容器格式句（CN `:247` / EN `:241`）追加「槽路径激活按记录类分别成立：`launch-identity` 与 `terminal-closure` 槽仅当本次构建携带该两类槽的读写实现、且该 store 本次 `PrebuildReplaySlots` 覆盖全部六槽路径（首次预建或重开核验）成功时才激活；仅携带 R/C 与 L/T 四槽实现的构建不激活该两类槽、该两类记录维持既有普通记录读取」→ 修订 9；numstat 不变（CN +4/-4、EN +4/-4），SHA256 为整改后值。
- ⑦ r2 复审 Medium-1 整改（2026-12-29）：槽容器格式句（CN `:247` / EN `:241`）读取主体改为「已激活记录类」，并写明「预建、发布可见性与读取均按实际激活的记录类分别适用（旧四槽构建只激活 R/C 与 L/T 四槽，`launch-identity` / `terminal-closure` 槽须本次六槽路径预建或重开核验成功方激活）；未激活 store、未激活记录类与非 Windows 路径维持既有普通记录读取不变」→ 修订 10；numstat 不变（CN +4/-4、EN +4/-4），SHA256 为整改后值。
- GLM batch1 Medium 整改（2026-12-29；⑧ 批量辅助）：接缝范围句写入主体由「五类记录均走槽内头标志提交」改为「已激活记录类走槽内头标志提交（既有 R/C 槽行为不变），未激活记录类维持既有普通记录发布」（与修订 9/10 按记录类激活语义对齐，消除旧四槽构建写入侧反例）→ 修订 11；同轮统一称谓为「已激活记录类」（低）并简化预建全集句（信息）；numstat 不变（CN +4/-4、EN +4/-4），SHA256 为整改后值。

## 2 修订点（CN / EN 对称，句级）

1. **记录类覆盖边界句**（CN `:245` / EN `:239`）：
   - C6 槽机制证据覆盖的记录类由三名扩展为五名闭集全体（R/C 槽、L/T 槽、`launch-identity` 槽与 `terminal-closure` 槽记录文件）；保留「各记录类须各自证据覆盖（记录类互不外推，非槽路径观测不得折抵槽取证）」与按记录类分别判定句。
   - `launch-identity`、`terminal-closure` 及未来新增其它记录类：由「不在本覆盖范围…不受 L/T 槽证据联动」改为「须各自证据覆盖，其发布门维持独立门控、不受其它记录类槽证据联动，在各自证据覆盖满足三要件前恒拒且恒 `unproven`」。
   - 升级前置清单句：「不将未覆盖记录类列入升级后拒绝取值」→「不将未满足前置的记录类列入升级后拒绝取值」。
   - **五名闭集句逐字守恒**；**R2 兜底句逐字守恒**（「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」）。
2. **C6 定义句**（CN `:247` / EN `:241`）：C6 由「每 requestId 的 R/C 与 L/T（launch-intent、terminal-intent）记录文件」扩展为「每 requestId 的五名闭集（`request-completion`、`launch-intent`、`launch-identity`、`terminal-intent`、`terminal-closure`）记录文件」；余句逐字守恒。
3. **接缝范围句**（CN `:247` / EN `:241`）：槽容器适用范围扩展为 R/C、L/T 与 `launch-identity`、`terminal-closure`（五名闭集全体）；「停下升级用户裁决」出口落地 = P137 已裁 L/T + P148 裁定扩展至 identity/closure；裁定之外（ownership 等 store-local 记录）维持禁迁、原发布 / 原读取逐字节不变；`writeReplayRecordNoReplace` 主路径不动。
4. **预建全集句**（CN `:247` / EN `:241`）：预建全集 = R/C 槽、L/T 槽、`launch-identity` 槽（`launches/identity.<launchId>.jsonl`，launchId = `launch-<requestId>` 确定性派生、与 `agentRunnerLaunchID` 一致并须通过 `ValidID` 合法性校验）与 `terminal-closure` 槽（`terminals/terminal-closure.<requestId>.jsonl`）；五类槽（共六槽 / requestId）首次派发前一次性预建、此后永不重建或替换；预建全集持久化记录与重开核验覆盖全部槽路径；空槽（payloadLen 恒 0）恒读作 absent、不判 corruption。
5. **槽容器格式句**（CN `:247` / EN `:241`）：追加 `launch-identity` 槽路径与 `terminal-closure` 槽路径（与既有记录文件路径一致，PRSLOT1 容器承载、payload 与既有记录内容逐字节一致）；五类槽的已发布 / 空槽 / 未提交中间态与核验次序、三时点、仲裁、失败重试逐项适用；激活后五类记录读取方按槽头 payloadLen 判定已发布；未激活 store 与非 Windows 路径维持既有普通记录读取不变。
6. **证据门槛映射句**（CN `:247` / EN `:241`，新增）：`launch-identity` / `terminal-closure` 槽取证按逐项取证逐项适用；注入点 = 该槽预建点与各发布阶段；区分力门载荷取该记录类实测口径；机制令牌逐轮记录槽创建原语、flush 调用位置与次数、头提交写，变异臂拒绝「机制未执行的存活」兑现为证据；证据按该记录类独立矩阵逐格逐单元判定，不得跨格或跨类合并；统计分辨率口径照 P139 结论（独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%）；任一判据缺失即 `unresolved`，各自证据覆盖完成前恒 `unproven` 拒绝维持。
7. **附件 C 表头注记**（CN `:310` / EN `:298`）：首句括注 / 逐切点与独立复算句 / 适用对象句 / `dispatched-unknown` 术语句扩展至五类槽；`launch-identity` 与 `terminal-closure` 的发布门维持独立门控、不受其它记录类槽证据联动、各自证据覆盖满足三要件前恒拒；**表体逐字不改、未新增附件**。
8. **槽发布可见性句**（CN `:243` / EN `:237`，盲审 Medium 整改）：由「**R/C 与 L/T 记录文件**」扩展为「**R/C 与 L/T、`launch-identity` 与 `terminal-closure` 记录文件**」；余句逐字守恒。
9. **槽路径激活按记录类分别成立句**（CN `:247` / EN `:241`，⑦ r1 终审 Medium-1 整改，新增）：`launch-identity` 与 `terminal-closure` 槽仅在本次构建携带该两类槽读写实现且本次 `PrebuildReplaySlots` 覆盖全部六槽路径（首次预建或重开核验）成功时才激活；仅携带 R/C 与 L/T 四槽实现的构建不激活该两类槽、该两类记录维持既有普通记录读取；余句逐字守恒。
10. **已激活记录类读取主体句**（CN `:247` / EN `:241`，⑦ r2 复审 Medium-1 整改）：读取主体由「五类记录」改为「已激活记录类」；写明预建、发布可见性与读取均按已激活记录类分别适用（旧四槽构建只激活 R/C 与 L/T 四槽，`launch-identity` / `terminal-closure` 槽须本次六槽路径预建或重开核验成功方激活）；未激活 store、未激活记录类与非 Windows 路径维持既有普通记录读取不变。
11. **写入主体句整改**（CN `:247` / EN `:241`，GLM batch1 Medium 整改）：接缝范围句写入主体由「五类记录均走槽内头标志提交」改为「已激活记录类走槽内头标志提交（既有 R/C 槽行为不变），未激活记录类维持既有普通记录发布」；同轮称谓统一为「已激活记录类」、预建全集句去「与 R/C 槽同为」。

## 3 守恒句（逐字不动）

- 五名闭集句（记录类闭集五名 + 路径括注）。
- R2 兜底句。
- 三要件本体句、三态口径、平台级 `unproven` 默认句、升级解锁边界句（除覆盖边界括注）、C6 仲裁协议 / 失败重试 / 关系与引用纪律 / 前置条件 / 平台等级分层 / 非 Windows 零影响句、launch 回执段与终局发布段既有拒绝句（除相应修订点）、附件 C 表体与规则句（除表头注记扩展）、B3b 分级结论句、P139 结论既有句、C6 定义句（除五名扩展修订点）。

## 4 配套登记（同轮）

- `docs/ADR_REGISTER{,_EN}.md`：ADR-074（本片立项 + 停点 1 裁定 + ⑦ 低配 OB-37 登记 + High-2 维度裁定注记 + ② 升级条款 + 盲审 Medium 整改登记 + ⑦ r1 终审 Medium-1 整改登记 + ⑦ r2 复审 Medium-1 整改登记 + GLM batch1 Medium 整改登记）；ADR max 73→74。
- `docs/t027/REMAINING_SLICES{,_EN}.md`：P148 段停点 1 裁定段 + 状态行；解锁链候选段更新为「第一环已启动」。
- `docs/DEV_PLAN{,_EN}.md`：P1.9 P148 行（步骤 0 已落，后续 ⑧b 更新完成态）。
