# P137 修订方案书 —— `S2-LT-DURABILITY-CONTRACT-AMENDMENT`（停点 1 · ① 架构师 · 只读推理）

> 口径：本稿结论均为**推荐 + 风险**，不代裁；锚点均以磁盘原文首句/尾句定位，不以行号表述；L/T 缩写 = launch-intent / terminal-intent。三态口径与 `proven` 表述口径逐字沿用 CONTRACTS「发布耐久等级与升级条件」既有句。
> 主控注：① 原文所拟「准则 v1.98」为笔误，磁盘准则版本实测为 v1.99（本片不动）；其余照录。

## 一、机制选型对照

**候选 S1（槽容器扩展：L/T 纳入 C6 预建槽容器）**
- 需改契约句：(1) C6 段「接缝范围」句——「仅 R/C 记录采用槽容器」改为「R/C 与 L/T 记录采用槽容器」，并把 launch-identity / terminal-closure 及其它记录维持「显式禁止迁入」；(2)「预建生命周期」句——预建全集由 requestId 全集扩展为 R/C 槽 + L/T 槽，空 L/T 槽恒 absent、不判 corruption；(3)「槽容器格式」句——补 L/T 槽路径（沿用 `launches/intent.<requestId>.jsonl` 与 `terminals/terminal-intent.<requestId>.jsonl` 文件名，槽体 = PRSLOT1 16B 头 + payload，payload 与既有记录逐字节一致）；(4)「逐项取证」句——补 L/T 的注入点/阶段/允许集映射；(5) 升级路径句的覆盖边界括注——覆盖记录类从 R/C 扩展为 R/C 与 L/T；(6) 附件 C 表头注记——扩展适用性。
- 契约一致性：**最高**。P136 定案口径即「契约只承认槽 flush / fsync 类机制」，S1 正是把 L/T 放进契约已承认的机制，而非为 plain link 发明新承认；复用 C6 已冻结的三时点/仲裁/失败重试语义，不新增机制原语。
- 证据衔接：C6 判定路径已成型；L/T 槽注入矩阵需**新证据**（后续证据片），但判定形态逐点复用附件 C。P136 五十轮 plain link 矩阵**不可**直接兑现为 S1 证据（注入点不同），只能作「plain link 不构成机制」的反面注记。
- 实现面：P138 预留 = 槽发布函数族扩展到 L/T 发布点、预建全集扩展、读取路径按槽头分派。本片零代码。
- 风险与不成立条件：预建时点语义（L 槽在 bootstrap 时预建但可能永不写 payload，须冻结「空槽恒 absent」）；读取方改造面（launch 回执/终局发布读取均须改走槽头判定，接线片工作量大于契约面）；若用户裁定 L/T 写管道与 C6 槽不同（如 L 槽允许中途 abort 不写头），附件 C 表体需差异化，本方案按「管道完全一致」立论。

**候选 S2（flush 类新机制：为 L/T 定义新的原子 no-replace + flush / 父目录同步机制与阶段/允许集表）**
- 契约一致性：与 C6 段无冲突，但需新增一整段机制条款 + 新附件表 + 三要件映射，契约新增面最大。
- 证据衔接：**最弱**。B3b 结论账本中 C3（目录 flush）为 unresolved（机制证据缺失）、C2C3 unresolved；C2（`MoveFileExW` + `MOVEFILE_WRITE_THROUGH` 的 no-replace move）虽 proven，但它是目录项创建类机制、前提 P′（VirtualBox 硬断电）覆盖物理机目标部署环境未论证，且 C1（`os.Link` + Windows 父目录步 no-op）**永不 proven**。S2 若以目录 flush 类为基础，起点即 unresolved 且无现成候选证明路径；若以 C2 move 类为基础，则与 L/T 现有 plain link 发布路径相异，等价于重写发布原语。
- 风险：为 L/T 单独发明机制 = 契约面双轨（R/C 槽机制 + L/T flush 机制），后续实现与证据两套判定，漂移风险高。
- 不成立条件：无任何既有证据表明新机制可满足区分力门；B3b「不整体升级」句要求逐类取证，S2 等于从零取证。

**候选 S3（其它）**
- S3a 只记录不迁（status quo 固化）：仅补「记录类覆盖边界」句与「L/T 现状裁决句」（转录机制 D 口径：plain link 不构成契约承认的持久化机制，L/T 恒 unproven）。风险：不解决 L/T 升级路径，下次仍需另立修订片；但改动最小、与 P136 结论完全同向。
- S3b 分阶段（先固化边界、机制选择推迟到证据先行之后）：与 CONTRACTS「平台等级升级必须协议先行修订本节」的硬前置**矛盾**——证据先行、协议后补恰是 P136 停点 1 否决 A 路径的理由，S3b 在本片内不成立。

## 二、推荐方案 + 风险标注

**推荐 S1（槽容器扩展）**。理由：
1. C6 接缝范围句「若后续评估认为必须迁，停下升级用户裁决，不得自行扩域」——S1 正是该句所要求的**用户裁决落地形态**：本片把「是否迁移、迁移哪几类」作为停点 1 a 项交用户裁，裁定「迁 L/T 两项」后接缝句按裁定修订；裁定之外一律禁迁，launch-identity / terminal-closure 及其它记录维持禁迁句。
2. 契约最小改动且机制单一：复用 C6 槽容器全部既有语义，不新增机制原语，规避 S2 的双轨与零证据起点。
3. 与 P136 定案口径同向：槽 flush 类是契约唯一承认的持久化机制，S1 是唯一能把 L/T 送入该口径的路径。

**风险标注**（不自行消除，交 ⑤⑥⑦ 核）：
- R1 预建全集扩展后 `prebuild-set.jsonl` 语义（L/T 槽入集、漂移检测覆盖 L/T 槽路径）需契约句明确；
- R2 L 槽「预建但永不发布」与「未进入本槽发布流程的槽恒 absent」的合并口径需冻结；
- R3 L/T 读取路径（launch replay 处置、终局发布恢复）从 plain link 文件读取改为槽头判定属接线片契约面，本片只定契约形状；
- R4 P136 证据不得外推为 L/T 槽证据；S1 落地后 L/T 仍恒 unproven 直至各自槽证据满足三要件。

## 三、允许集表形态

**推荐「附件 C 扩展适用性」**（不改、不复制表体），理由：
- 推荐 S1 下 L/T 槽写管道与 C6 槽完全一致（同一槽发布函数族、同 5 切点 × 2 场景），表体逐切点适用，复制表体只会制造漂移源。
- 判据：(1) 附件 C 表头注记增加一句「本表对 R/C 槽与 L/T 槽逐切点适用，允许集不变」；(2) 验收器先定场景（进程 kill 注入 vs 断电模拟）再选表，不得同轮混用（既有规则句逐字不变）；(3) 复算按记录类隔离——L 槽轮只与 L 槽轮合并、T 槽轮只与 T 槽轮合并，禁止跨记录类混算（每个（记录类 × 切点 × 场景）独立复算）。
- 新增附件（如附件 D）仅在用户裁定 L/T 写管道与 C6 槽不同时才有必要；本推荐不触发。

## 四、三要件映射（推荐 S1 下，L/T 记录类）

- (a) 可复现注入或对照证据：注入点 = L/T 槽预建点 + 五阶段（`slot-created` / `slot-written` / `slot-data-synced` / `slot-header-written` / `slot-header-synced`）；有效轮落在附件 C 允许集内；证据包可由轮次记录与 journal 复算；无真孤儿（孤儿口径沿用 L/T 既有链句：无 terminal-intent 的 C 是孤儿等，不变）。
- (b) 区分力门：同一装置、同一写入器、同一记录级载荷（L/T 载荷以该记录类实测口径计，门内不得混用两类载荷）；负对照（槽创建省略耐久原语或省略任一 flush）出现 ≥1 次丢失；正对照（完整槽序列）零丢失；**门不成立即封顶 unresolved**。
- (c) 机制证据：每轮记录机制令牌（槽创建原语、flush 调用位置与次数、头提交写）；变异臂（编译期降级原语）下装置必须**拒绝把「机制未执行的存活」兑现为证据**——该句直接承继 B3b 对 C3/C2C3 的拒绝口径，防止 L/T 槽重演「认领它并未产生的耐久性」。

## 五、记录类覆盖边界句（拟修订）

现句（尾句定位：「……升级前置清单不将其他记录类列入升级后拒绝取值」）拟改为：

> 升级只解除该证据所覆盖记录类对应的拒绝。记录类覆盖边界：C6 槽机制证据经本修订扩展后覆盖的记录类为 R/C 与 L/T（launch-intent、terminal-intent）槽记录类；不得由 R/C 证据外推 L/T，亦不得由 L/T 证据外推 R/C（各类证据独立，逐类取证）；launch-identity、terminal-closure 及其它 store-local 记录不在本覆盖范围，须各自证据覆盖；升级前置清单不将未覆盖记录类列入升级后拒绝取值；本句不改变平台级 `unproven` 默认态与三态口径（任何等级表述仍须携带平台、前提与证据）。

## 六、协议修订草案全文（推荐 S1）

以下为拟插入/替换块；未列出之既有句**逐字守恒**（含：三要件本体句、升级解锁边界句除覆盖边界括注外、三态口径、平台级 `unproven` 默认、launch 回执段与终局发布段的 unproven 拒绝句、C6 仲裁协议/失败重试/关系与引用纪律（含 C2 引用的 P′ 完整括注要求）/前置条件/平台等级分层/非 Windows 零影响句、附件 C 表体与规则句除注记外）。

**改动 1（C6 段「接缝范围」句，CN）**——锚点：原文「（接缝范围）仅 R/C 记录采用槽容器：……停下升级用户裁决，不得自行扩域。」
> （接缝范围）仅 R/C 与 L/T（launch-intent、terminal-intent）记录采用槽容器：新增槽发布函数只由 R/C 与 L/T 发布点调用，`writeReplayRecordNoReplace` 主路径不动，ownership/launch-identity/terminal-closure 等 store-local 记录保持原发布与原读取逐字节不变；显式禁止把 launch-identity、terminal-closure 及其它记录迁入槽容器，若后续评估认为必须迁，停下升级用户裁决，不得自行扩域。本句修订即接缝范围句「停下升级用户裁决」的裁决落地：迁移范围由用户停点 1 裁定为 L/T 两项，裁定之外一律禁迁。

**改动 1 EN**——锚点：原文 "(seam scope) Only R/C records use the slot container: ... instead of widening the domain unilaterally."
> (seam scope) Only R/C and L/T (launch-intent, terminal-intent) records use the slot container: the new slot-publication function is called only from the R/C and L/T publication points, the main path of `writeReplayRecordNoReplace` is untouched, and store-local records such as ownership/launch-identity/terminal-closure keep their original publication and original reading byte for byte; migrating launch-identity, terminal-closure or other records into the slot container is explicitly forbidden, and if a later assessment deems a migration necessary, stop and escalate to the user for a ruling instead of widening the domain unilaterally. This amendment is the ruling-mandated execution of the seam-scope sentence "stop and escalate to the user": the migration scope is ruled by the user at stop point 1 as L/T only, and any migration beyond the ruling remains forbidden.

**改动 2（C6 段「预建生命周期」句，CN）**——锚点：原文「……以 `agentRunnerAssemblyRecords` 已校验的 requestId 全集调用新增可选方法……不得分批。」
> 预建全集 = 该 requestId 全集的 R/C 槽与 L/T 槽（L 槽、T 槽各自对应路径，见槽容器格式句）；L/T 槽与 R/C 槽同为首次派发前一次性预建、此后永不重建或替换；预建全集持久化记录与重开核验覆盖 L/T 槽路径，口径与 R/C 槽相同；已预建但从未发布（payloadLen 恒 0）的 L/T 槽恒读作 absent，不判 corruption。

**改动 2 EN**——锚点：原文 "...the caller must pass the full set and must not batch it."
> The prebuild full set = the R/C slots and the L/T slots of that requestId full set (the L slot and the T slot take their own paths, see the slot-container-format sentence); L/T slots are prebuilt once before the first dispatch like R/C slots and are never rebuilt or replaced afterwards; the persisted prebuild-full-set record and the reopen verification cover the L/T slot paths under the same rules as the R/C slots; an L/T slot that was prebuilt but never published (payloadLen stays 0) is always read as absent and is never judged as corruption.

**改动 3（C6 段「槽容器格式」句，CN）**——锚点：原文「（槽容器格式）槽文件 = 16B 固定头（8B magic `PRSLOT1\0` + uint64le payloadLen）+ payload（canonical JSONL，与既有 R/C 文件内容逐字节一致）；……」
> 追加：L 槽路径 = `launches/intent.<requestId>.jsonl`、T 槽路径 = `terminals/terminal-intent.<requestId>.jsonl`（路径与既有 L/T 记录文件一致，槽文件以 PRSLOT1 容器承载，payload 与既有 L/T 记录内容逐字节一致）；L/T 槽的已发布/空槽/未提交中间态与核验次序、三时点、仲裁、失败重试全部沿用本条款对 R/C 槽的既有句逐项适用；L/T 记录的读取方按槽头 payloadLen 判定已发布，不按目录项创建判定。

**改动 3 EN**——锚点：原文 "(slot container format) A slot file = a fixed 16B header ..."
> Append: the L slot path = `launches/intent.<requestId>.jsonl` and the T slot path = `terminals/terminal-intent.<requestId>.jsonl` (the same paths as the existing L/T record files; the slot file carries the payload in the PRSLOT1 container and the payload is byte-for-byte identical to the existing L/T record content); published/empty/uncommitted-intermediate states and the verification order, the three time points, the arbitration protocol and the failure retry of this clause apply to the L/T slots item by item as they do to the R/C slots; readers of L/T records decide publication by the in-slot header payloadLen, never by directory-entry creation.

**改动 4（C6 段「逐项取证」句，CN）**——锚点：原文「（逐项取证）(a) 可复现注入或对照证据——在同一（平台 × 前提）装置上对槽预建点与各发布阶段注入……」
> 追加：L/T 槽取证按本句逐项映射——注入点 = L/T 槽预建点与各发布阶段；(b) 区分力门载荷取该记录类实测口径、两类载荷不得混算；(c) 机制令牌逐轮记录槽创建原语、flush 调用位置与次数、头提交写；变异臂必须拒绝「机制未执行的存活」兑现为证据；任一判据缺失即 `unresolved`，L/T 槽取证完成前 L/T 恒 unproven 拒绝维持（launch 回执段与终局发布段既有句不变）。

**改动 4 EN**——锚点：原文 "(per-criterion evidence) (a) reproducible injection or control evidence — ..."
> Append: L/T slot evidence follows this sentence item by item — the injection points are the L/T slot prebuild point and the publication stages; for (b) the discrimination gate uses that record class's measured payload size, and the two classes' payloads must not be mixed within one gate; for (c) mechanism tokens record per round the slot-creation primitive, the flush call sites and counts, and the header-commit write; variant arms must refuse to cash out "survived without the mechanism running" as evidence; any missing criterion leaves `unresolved`, and until L/T slot evidence completes, the L/T constant-`unproven` rejection stands (the launch-receipt and terminal-publication paragraphs stay unchanged).

**改动 5（发布耐久段覆盖边界括注，CN）**——替换为第五章拟句。

**改动 5 EN**——锚点：原文 "...the upgrade prerequisite checklist does not list other record classes in the post-upgrade rejection values."
> An upgrade lifts only the rejection corresponding to the record classes covered by that evidence. Record-class coverage boundary: after this amendment, the record classes covered by C6 slot-mechanism evidence are the R/C and L/T (launch-intent, terminal-intent) slot record classes; R/C evidence must never be extrapolated to L/T, nor L/T evidence to R/C (each class is evidenced independently, class by class); launch-identity, terminal-closure and other store-local records are outside this coverage and each requires its own evidence; the upgrade prerequisite checklist does not list uncovered record classes in the post-upgrade rejection values; this sentence changes neither the platform-level `unproven` default nor the three-tier vocabulary (every tier statement must still carry platform, premise and evidence).

**改动 6（附件 C 表头注记，CN/EN）**——锚点：原文表头「（按单槽自身写管道计，R 槽与 C 槽各自适用……不属于任何 cut）」后追加：
> 本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算。
> EN: This table applies to L/T slots cut point by cut point (allowed sets unchanged); L-slot rounds, T-slot rounds and R/C-slot rounds are each recomputed independently, and cross-record-class mixing is forbidden.

**守恒声明**：升级条件三要件本体、解锁边界既有句（除覆盖边界括注）、`unresolved`/`disproven` 按 `unproven` 行为执行句、禁止句式清单、B3b 分级句、C2 引用括注纪律，全部逐字不变。本修订**不宣称任何等级升级或门解锁，不改门表**。

## 七、独立评审计划

- ③ 契约事实核对（G7-g）必做：修订句与磁盘原文锚点逐字比对、守恒句 diff 核、CN/EN 锚点镜像核。
- ⑤ V4 Pro 1+1（预审 + 整改后复核，单案不双打）。
- ⑥ MAI Code 2 Flash ≤3 **必做**（独立扫描）。
- 盲审 1 次（必抽，停机触发词）。
- ⑦ Sol Max 深度档 1+2 + Neon 交叉 1（同环）。
- GLM ×3 批量辅助。
- ② **默认不派**（本片 docs-only、无实现写入；与 P126 的「② 必派」不同，以本片停点 1 裁定为准）。
- 与 P79 型安全评审的关系：本片不触安全信任边界（零代码、零运行时行为、零权限/ACL 面）⇒ **不需要 P79 型安全评审**；若用户裁定触及（如裁定把槽容器扩展进特权路径或改 ACL 供给面）⇒ **停报**，另立评审。

## 八、双语等价与守恒计划

- CN/EN 逐句等价：六形状全等（见 P126 口径）、`git diff --numstat` 严格对称（CN/EN 相同 +/− 数）。
- G4b `unknown=[]`：遇 cjk-newwords 未收录词**一律改写规避，绝不扩白名单**；cjk-newwords 仅当改写不可行时按需报审后追加（默认不动）。
- G6-4 规避：全文避免「数字 + 行」形态，锚点只用首句/尾句引用。
- 守恒核：改动前/后 SHA256 记录 + 每处 hunk 对照；未改动既有句逐字守恒声明入报告。

## 九、波及面与文档同步清单

**必改**：`docs/CONTRACTS{,_EN}.md`（上述六处）；`docs/ADR_REGISTER{,_EN}.md`（登记 ADR-064，ADR max 顺延公告 = ADR-064）；P137 报告对 `docs/validation/p137-…{,_EN}.md`（新增）；证据包目录（停点 1 裁定、草案、派单回执）；`docs/t027/REMAINING_SLICES{,_EN}.md` 台账 P137 段；`docs/DEV_PLAN{,_EN}.md` P1.9 的 P137 行状态更新；cjk-newwords 按需（默认不动）。
**不动**：准则（v1.99，不动）；门表（零改动）；`schemas/` 与 fixtures（157）——仅当用户裁定触及协议形状（如槽容器格式变更）才动，动即停报；`tools/gates/**` 判据本体；v116 及更早快照；P125–P136 报告/证据冻结件；README、INSTALLATION、OPERATIONS。

## 十、环境与探针

Windows 本机、docs-only、不开 Ubuntu VM、不开网络代理、探针 0；提升腿（如涉及）由用户执行，本片不代执行。

## 十一、停点 1 五项候选回执建议

- a：修订方案书（本稿，含机制选型、允许集表形态、三要件映射、独立评审计划、修订草案全文）+ ⑦ 锁定复核。推荐：**采纳 S1 + 附件 C 扩展适用性**；风险 = R1–R4 标注，须在⑦锁定前由 ⑤ 预审确认无遗漏契约句。
- b：双语等价与守恒计划。推荐：**采纳**；风险 = 改动 1/3 的 EN 句较长，numstat 对称与逐句等价需 ③ G7-g 逐锚核。
- c：波及面与文档同步清单。推荐：**采纳**；风险 = DEV_PLAN P137 行现标「进行中」，本片闭环时仅更新状态不扩写。
- d：环境确认。推荐：**确认**（Windows 本机、docs-only、探针 0）。
- e：轮次确认。推荐：**⑦ Sol Max 深度档 1+2 + Neon 交叉必配**；② 默认不派；⑥ MAI ≤3 必做；盲审必抽 1；GLM ×3；①⑤ V4 Pro 1+1；探针 0；预设零额度例外。

## 十二、开放风险清单（供 ⑤⑥⑦ 输入）

1. 槽容器预建对象扩展到 L/T：预建集语义、`prebuild-set.jsonl` 漂移检测覆盖 L/T 槽路径、重开核验、激活语义对 L/T 槽的影响。
2. L/T 载荷与文件名/槽路径映射：payload 与既有记录逐字节一致的口径，以及 `launches/`、`terminals/` 目录内混合槽文件与 plain link 文件（identity/closure）的边界。
3. 与 launch-identity / terminal-closure 的边界：禁迁句维持，但读取路径同目录共存需明确不互相影响。
4. `unresolved` / `disproven` 与 `unproven` 的行为等价句：L/T 槽取证完成前恒 unproven 拒绝维持，不得出现窗口期歧义。
5. B3b 前提 P′ 括注要求：任何 C2 引用必须带完整括注「（仅限前提 P′；P′ 覆盖物理机目标部署环境未论证）」，不得截断为「C2 proven」。
6. 平台级等级不升级声明：本修订只做契约层落地，不宣称任何（平台 × 前提）等级变化；`proven` 表述口径（该前提下、该装置与统计分辨率内未观测到反例，且机制确已执行，且装置具备区分力）逐字维持。
7. P136 五十轮证据的复用边界：不得作为 L/T 槽证据；L/T 槽证据需另立证据生产片，其结论与本修订的先后关系须在台账注明。
