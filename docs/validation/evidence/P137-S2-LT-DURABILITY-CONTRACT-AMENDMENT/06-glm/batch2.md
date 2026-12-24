核对完成。以下为 P137 守恒句与越界清单机械核对回执（基线 = `git diff HEAD`；取证均为终端磁盘原文，全程只读）。

**逐项计数与结论**

1. **三要件(a)**：CN `(a) 可复现注入或对照证据` ×2（全短语 ×3，另 1 处为「升级前置」复述句、无字母前缀）；EN `(a) reproducible injection or control evidence` ×2（×3）→ 在位 ✅
2. **unresolved/disproven 按 unproven 执行**：CN「一律按 \`unproven\` 行为执行」×2 句；EN "behave as \`unproven\`" ×2 句 → 在位 ✅
3. **C2 前提 P′ 括注**：CN「（仅限前提 P′；P′ 覆盖物理机目标部署环境未论证）」×1，且「不得截断为 C2 proven」在位；EN "(only under premise P′; whether P′ covers the physical-machine target deployment environment is not established)" ×1 + must not be truncated → 在位 ✅
4. **五括注**：CN `（仲裁协议）`×1／`（失败重试）`×1／`（前置条件）`×1／`（平台等级分层）`×1／`（非 Windows 零影响）`×1；EN 对应 `(arbitration protocol)`×1／`(failure retry)`×1／`(prerequisite)`×1／`(tier layering)`×1／`(zero impact on non-Windows)`×1 → 全在位 ✅
5. **launch 同规则 + 终局拒绝**：CN「launch-intent 与 R 同规则——pre-write 拒绝、绝不 spawn、绝不返回 first-launch」×1；「必须在任何结算之前拒绝新的终局发布」×1；EN "follows the same rule as R — rejected pre-write, never spawning…"×1；"must reject any new terminal publication before any settlement"×1 → 在位 ✅
6. **附件 C 表体**：§7 表区管道行 CN/EN 各 15 行（表头+分隔+表体），disk vs HEAD **identical=True**；5 个切点行 `slot-created/slot-written/slot-data-synced/slot-header-written/slot-header-synced` 原样未改；tail 差异仅来自 §7 表头行新增「对 L/T 槽逐切点适用（允许集不变）…」句（即本次修订本体）✅
7. **越界断言**：CN `已升级平台等级`/`已解锁`/`proven 已达成` = **0/0/0**；EN `tier upgraded`=0、`proven achieved`=0、`unlocked`=2（均为既有否定规则句 "nothing is unlocked…"、"B-slice not unlocked…"，非成就断言）；对 diff 全部 8 条新增行扫描成就型关键词 → **0** ✅
8. **越界文件**：porcelain 共 9 条，命中 `docs/DELIVERY_DIRECTIVE*`、`schemas/`、`internal/`、`tools/`、`testdata/`、`docs/validation/s1-exit*` = **0 条**；其余为 ADR_REGISTER(2)、CONTRACTS(2)、DEV_PLAN(2)、REMAINING_SLICES(2) 修改 + untracked `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`（不在清单前缀内）✅

**diff 性质**：CONTRACTS.md/EN 各 4 行段落改写（R/C 可见性→R/C 与 L/T、发布耐久等级段、C6 判定路径段、附件 C 表头段），双语对称；上述守恒句在改写后磁盘文本全部在位，无删除。

**结论：8 项全部通过，越界 0。** 未写任何文件。
