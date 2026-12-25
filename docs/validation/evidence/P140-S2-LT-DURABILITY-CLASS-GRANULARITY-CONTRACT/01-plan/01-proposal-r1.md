# P140 修订方案书 —— `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`（停点 1 · ① 架构师 · 只读推理）

> 口径：本稿结论均为**推荐 + 风险**，不代裁；锚点均以磁盘原文首句/尾句唯一定位，不以行号表述；L/T 缩写 = launch-intent / terminal-intent（仅 intent 槽记录）；三态口径与 `proven` 表述口径逐字沿用 CONTRACTS「发布耐久等级与升级条件」既有句；本片零生产代码、零解析器接线。

## 一、背景与 H-1 冲突事实

**现行覆盖边界句（磁盘原文片段）**
- CN：「升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：……`launch-identity`、`terminal-closure` 及其它记录类不在本覆盖范围，须各自证据覆盖；升级前置清单不将未覆盖记录类列入升级后拒绝取值），不豁免 AT-23、不豁免独立评审与协议先行、不放宽 `first-dispatch` 之外的任何门禁。」
- EN："an upgrade releases only the refusals for the record classes covered by that evidence (record-class coverage boundary: … launch-identity, terminal-closure and other record classes are outside this coverage and require their own evidence; the upgrade prerequisite checklist does not list uncovered record classes as post-upgrade refusal values), waives neither AT-23 nor independent review and protocol-first, and relaxes no gate beyond `first-dispatch`."

**解析器三粒度与门控映射（零改动参照）**
- 枚举（`agent_runner_replay_store.go`）：`request-completion`（R/C 文件）· `launch`（launch-intent + process-identity）· `terminal`（terminal-intent + terminal-closure 及 terminal publisher gates）；`resolvePublicationDurability` 按（platform, premise, recordClass）三元组匹配证据条目。
- 门控映射（哪个 gate 函数被哪些记录类型使用）：
  - `RecordLaunchReceipt`（launch-intent）与 `RecordLaunchIdentity`（process-identity）**共用** `LaunchPublicationDurability()` 门（`launches.go:87` / `:205`）；
  - `RecordTerminalIntent`（terminal-intent）与 `RecordTerminalClosure`（terminal-closure）**共用** `TerminalPublicationDurability()` 门（`terminals.go:86` / `:206`）；
  - `AgentRunnerTerminalPublisher` 的 pre-settlement 门、重放门、恢复门均以 `TerminalPublicationDurability()` 判定（`terminal_publisher.go:140` / `:271` / `:293`）。

**H-1 冲突**：P139 若直接增填 `{windows,"",launch}` / `{windows,"",terminal}` 两条三要件满足条目，则 `LaunchPublicationDurability()` / `TerminalPublicationDurability()` 对 store 返回 proven，**连带放开 launch-identity 与 terminal-closure 发布**（二者与 intent 同门控），违反边界句「不在本覆盖范围，须各自证据覆盖」，并击穿 B7 反外推守恒钉住（`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows`、`TestP134PublicationDurabilityWiringC6Slot` 钉住「launch/terminal 无条目、不得外推」）。P139 停点 1 裁定 H-1-A 引原文：「H-1 论断经磁盘实证成立：直接增填 L/T 两条会连带放开 identity/closure，违反 CONTRACTS 记录类覆盖边界句并击穿 B7 守恒钉住；主控停报正确。」

## 二、粒度/作用句候选对照

**G1 粒度拆分（记录类粒度与槽记录文件对齐）**
- 契约表述要点：边界句定义记录类闭集五名 = `request-completion`（R/C 槽文件）/ `launch-intent`（L 槽文件）/ `launch-identity`（`launches/identity.<launchId>.jsonl`）/ `terminal-intent`（T 槽文件）/ `terminal-closure`（`terminals/terminal-closure.<requestId>.jsonl`）；C6 槽覆盖 = 前三名（R/C 槽 + L/T 槽）；identity/closure 不在接缝、不在覆盖、独立门控。
- 与解析器现状映射：现 3 值 `launch` = {launch-intent, launch-identity} 并集、`terminal` = {terminal-intent, terminal-closure} 并集；P141 接线时枚举拆五值（或 resolver 增子粒度键），证据条目按新粒度填写。
- P141 接线要求：拆 enum + 证据条目改写 + 门控按粒度重映射；identity/closure 无条目 ⇒ 恒 unproven ⇒ `RecordLaunchIdentity` / `RecordTerminalClosure` 恒拒（fail-closed）。
- 对 identity/closure 门控影响：彻底分离，未取证恒拒绝，不会连带放开。
- 三要件映射：P139 intent 槽证据（L/T 各 25 轮）按 `launch-intent` / `terminal-intent` 归位；identity/closure 无证据 ⇒ unproven。
- 允许集表形态：附件 C 逐切点适用句不变；表头注记追加「适用对象 = R/C 槽 + intent 槽；identity/closure 不适用本表」。
- B7 影响：B7 两件钉住测试随 P141 改钉（对象 3 值→5 值 + 补「identity/closure 恒拒」臂）；本片零 diff，B7 现状继续钉住「launch/terminal 无条目」。
- 风险与不成立条件：闭集五名升格「记录」为「记录类」，CN/EN 镜像面最大；若用户裁定五名不闭集（如 identity 并入 launch），本候选回炉。

**G2 intent-only 作用句（保留 3 值枚举）**
- 契约表述要点：保留「R/C、L、T 三类」与 3 值表述；新增作用句：`launch` 证据的作用面**仅限** launch-intent 槽发布门、`terminal` 证据的作用面**仅限** terminal-intent 槽发布门；launch-identity / terminal-closure 发布门维持独立门控、不受 L/T 槽证据联动，须各自证据覆盖。
- 与解析器现状映射：3 值 enum 不变，「launch/terminal」条目语义重释为「仅覆盖 intent 发布点」。
- 与现实现「同门控」的张力：`RecordLaunchIdentity` / `RecordTerminalClosure` 现与 intent 共用门控，契约「独立门控」与实现不一致，须以「接线落地前维持现状逐字不变」句兜底。
- P141 接线要求：门控分离（identity/closure 改走独立恒拒门控；terminal publisher 的 closure 路径同）；B7 补「identity/closure 恒拒」臂。
- 三要件映射 / 允许集表形态：同 G1；附件 C 表头追加作用面限定注记。
- 风险与不成立条件：「launch 证据仅解除 intent 门」在 3 值粒度上属补丁式映射，表述较绕；若裁定 identity/closure 应并入 intent 覆盖，本候选不成立。

**G3 其它**
- G3a 固化现状：不改契约，L/T 恒 unproven、P139 intent 槽证据维持「不接线」，另立 identity/closure 证据片后再统一修订。不成立/风险：不消解 H-1（与本片点名目标冲突）；仅当用户裁定「暂停消解」时成立。
- G3b 扩展覆盖（把 identity/closure 纳入 C6 槽覆盖）：**无证据时不成立**——identity/closure 零取证，契约先行承认无证据覆盖违反三要件口径与「覆盖须各自证据」句，且须推翻接缝句「显式禁止迁入」（重开 P137 裁定）。
- G3c 证据条目粒度（evidence entry 携带 sub-scope）：保留 3 值 enum，证据条目增加 `SubScope`（intent/identity/closure），resolver 按（platform, premise, class, sub-scope）匹配。本质 = G2 的接线实现形态；契约表述同 G2，可在 G2 下作为 P141 实现指引。

## 三、推荐方案 + 风险标注

**推荐 G1（粒度拆分）**。理由：
1. 根因即粒度：H-1 冲突 = 3 值粒度把 intent 与 identity/closure 捆死；G1 把契约粒度与槽记录文件逐一对齐，使「升级只解除该证据所覆盖记录类对应的拒绝」在证据键与拒绝对象一一对应意义上成立。
2. 契约表述最直白：五名闭集后「不在本覆盖范围」句自然落位，不引入「作用面仅限」类补丁式映射；G2 最终仍需 resolver 区分 intent/identity（即 G3c），契约先行拆到位可避免二次修订。
3. 与片名 `CLASS-GRANULARITY` 同向；P137 先例亦以「粒度/接缝 + 边界句」形态落地。

**风险标注**（不自行消除，交 ⑤⑥⑦ 核）：
- R1「允许 spawn」耦合：升级解锁边界句「launch-intent 可发布并允许 spawn」在 identity 门恒 unproven 下的语义（spawn 后 identity 必被拒 ⇒ 身份未证缺口）；本草案将该句列守恒，spawn 许可与 identity 发布能力的耦合由 P141 接线片契约化；若停点 1 裁定须本片同步改写该句 ⇒ 草案回炉。
- R2 窗口张力：修订生效后、P141 接线前，契约五名与解析器 3 值不一致；以「生产接线落地前解析器枚举与门控维持现状逐字不变」句兜底（P137「未激活的平台与激活前的实现维持既有口径逐字不变」同型口径），台账 P140 段登记 P141 依赖。
- R3 B7 钉住测试随 P141 改钉（本片零 diff）；若 ⑤⑥⑦ 认定 B7 语义须本片同步（含测试注释），属代码面 ⇒ 明确零代码边界、不落入本片。
- R4 五名闭集新词：全部由既有英文词与既有中文词组合（无新 CJK 字），G4b/G6-4 规避可满足；CN/EN 逐句等价 + numstat 对称由 ③ G7-g 逐锚核。

## 四、允许集表形态

**推荐「附件 C 表头注记扩展适用」**（不改表体、不新增附件），理由：
- P137 已落地「本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算」句——**本句逐字保持**（各记录类独立复算、禁止混算不削弱）。
- 追加一句适用对象注记（见第七章改动 2）：适用对象 = R/C 槽、`launch-intent` 槽（L 槽）、`terminal-intent` 槽（T 槽）的发布门；`launch-identity` 与 `terminal-closure` 不适用本表。
- 与 P139 证据映射：P139 的 L/T 槽 50 轮 = launch-intent 槽 25 轮 + terminal-intent 槽 25 轮，逐切点落在附件 C 允许集（`absent=15` / `dispatched-unknown=10` 每类），可直接映射为两类 intent 槽记录类的三要件证据；新增附件（如附件 D）仅在用户裁定 L/T 写管道与 C6 槽不同时才需要，本推荐不触发。

## 五、三要件映射（推荐 G1 下）

- (a) 可复现注入或对照证据：P139 前提 P 下 L/T intent 槽各 5 切点 × N=5 真实子进程 kill（`TerminateProcess`，页缓存保留，**非断电**）50 轮全落附件 C 允许集、journal 50 条 `prev` 链成立、`corruption=0` / `orphans=0`、无真孤儿 ⇒ 映射为 `launch-intent` / `terminal-intent` 记录类的 (a)。
- (b) 区分力门：负对照 20/20 absent（`slot-written` + `slot-data-synced`）、正对照 10/10 `dispatched-unknown`（`slot-header-synced`），同装置同载荷；`discriminationGate=true` ⇒ 映射为两类 intent 记录类的 (b)。
- (c) 机制证据：marker trace 与实际令牌 5/5 + 5/5（flush 调用位置与次数、头提交写）⇒ 映射为两类 intent 记录类的 (c)。
- identity/closure：**未覆盖、零证据条目**，须各自证据（未来片）；其门控恒拒不受上表影响。
- 三要件本体句（(a)(b)(c) 定义）与三态口径（`proven`/`disproven`/`unresolved`、`unresolved` 非「不耐久」、禁止句式、`proven` 只能表述为该前提下该装置与统计分辨率内未观测到反例且机制确已执行且装置具备区分力）**逐字不动**。

## 六、记录类覆盖边界句修订草案（推荐 G1，CN + EN 逐字）

锚点（现行唯一原文片段）：CN 句首「升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：」、句尾「升级前置清单不将未覆盖记录类列入升级后拒绝取值）」；EN 句首 "an upgrade releases only the refusals for the record classes covered by that evidence (record-class coverage boundary:"、句尾 "the upgrade prerequisite checklist does not list uncovered record classes as post-upgrade refusal values"。

修订后 CN（括注整体替换，括注外既有句逐字守恒）：
> 升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：记录类闭集 = `request-completion`（R 与 C 槽记录文件）、`launch-intent`（L 槽记录文件）、`launch-identity`（`launches/identity.<launchId>.jsonl` 记录）、`terminal-intent`（T 槽记录文件）、`terminal-closure`（`terminals/terminal-closure.<requestId>.jsonl` 记录）；经本修订扩展后，C6 槽机制证据覆盖的记录类为 `request-completion`、`launch-intent`、`terminal-intent`（即 R/C 槽与 L/T 槽记录文件）；不得由 R/C 证据外推 L/T，亦不得由 L/T 证据外推 R/C，各记录类须各自证据覆盖（记录类互不外推，非槽路径观测不得折抵槽取证）；C6 取证完成与是否解除拒绝按记录类分别判定——某一记录类未取证或未满足前置时仅该记录类保持拒绝，不因此对已满足前置的其它记录类新增拒绝；`launch-identity`、`terminal-closure` 及其它记录类不在本覆盖范围，须各自证据覆盖，其发布门维持独立门控、不受 L/T 槽证据联动；升级前置清单不将未覆盖记录类列入升级后拒绝取值；生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`），不豁免 AT-23、不豁免独立评审与协议先行、不放宽 `first-dispatch` 之外的任何门禁。

修订后 EN：
> An upgrade releases only the refusals for the record classes covered by that evidence (record-class coverage boundary: the closed set of record classes = `request-completion` (the R and C slot record files), `launch-intent` (the L slot record file), `launch-identity` (the `launches/identity.<launchId>.jsonl` record), `terminal-intent` (the T slot record file) and `terminal-closure` (the `terminals/terminal-closure.<requestId>.jsonl` record); after this amendment, the record classes covered by C6 slot-mechanism evidence are `request-completion`, `launch-intent` and `terminal-intent` (the R/C slots and the L/T slots); R/C evidence must not be extrapolated to L/T, nor L/T evidence to R/C, and each record class requires its own evidence (record classes are mutually non-extrapolable, and non-slot-path observations must not be credited as slot evidence); whether C6 evidence collection is complete and whether a refusal is lifted is judged separately per record class — a record class that is un-evidenced or has not met the prerequisites keeps its own refusal only, and no new refusal is added to another record class that has met the prerequisites; `launch-identity`, `terminal-closure` and other record classes are outside this coverage and require their own evidence, their publication gates stay independently gated and are never lifted by L/T slot evidence; the upgrade prerequisite checklist does not list uncovered record classes as post-upgrade refusal values; until production wiring lands, the parser enumeration and gating keep their current wording verbatim and production L/T stays `unproven`), waives neither AT-23 nor independent review and protocol-first, and relaxes no gate beyond `first-dispatch`.

守恒对象句（逐字不动）：三要件本体句与三态口径句；升级解锁边界句（含「launch-intent 可发布并允许 spawn」段——守恒，但列为开放风险 R1）；B3b 分级句；C6 段全部既有句（接缝范围、预建生命周期、槽容器格式、激活语义、A7 偏离、prebuild-set 降级句）；launch 回执段与终局发布段既有句（含「identity 缺失表示 launch 身份未证」「无 terminal-intent 的 C 是孤儿」）；附件 C 表体与规则句。

## 七、协议修订草案全文（推荐 G1）

**改动 1（发布耐久段「升级的解锁边界」括注 = 记录类覆盖边界句，CN）**——锚点：现行「升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：……升级前置清单不将未覆盖记录类列入升级后拒绝取值）」。
> 修订后原文 = 第六章「修订后 CN」全句（括注替换 + 括注外守恒）。

**改动 1 EN**——锚点：现行 "an upgrade releases only the refusals for the record classes covered by that evidence (record-class coverage boundary: … the upgrade prerequisite checklist does not list uncovered record classes as post-upgrade refusal values)"。
> 修订后原文 = 第六章「修订后 EN」全句。

**改动 2（§7 附件 C 表头注记，CN）**——锚点：现行「本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算。」后追加：
> 本表适用对象 = R/C 槽、`launch-intent` 槽（L 槽）与 `terminal-intent` 槽（T 槽）的发布门；`launch-identity` 与 `terminal-closure` 不适用本表（其门控维持独立、恒拒绝直至各自证据覆盖）。

**改动 2 EN**——锚点：现行 "This table applies to L/T slots cut point by cut point (allowed sets unchanged); L-slot rounds, T-slot rounds and R/C-slot rounds are each recomputed independently, and cross-record-class mixing is forbidden." 后追加：
> This table applies to the publication gates of the R/C slots, the `launch-intent` slot (L slot) and the `terminal-intent` slot (T slot); `launch-identity` and `terminal-closure` do not apply to this table (their gating stays independent and keeps refusing until each has its own evidence).

**守恒声明**：未列出的既有句逐字守恒（清单见第六章守恒对象句）；CN/EN 逐句等价且每处改动两侧行数/结构（竖线、反引号、加粗）对称；G3(a.1) 镜像硬门与 G4b 规避（无新 CJK 字）由 ③ 核；G6-4「数字 + 行」规避——本草案锚点全部为句首/句尾原文片段。

## 八、独立评审计划

- ③ `prfrail-tester` + Flash **必派 ≥1**（G7-g 契约事实核对：修订句与磁盘原文锚点逐字比对、守恒句 diff 核、CN/EN 锚点镜像核）。
- ⑤ `deep-reasoner` + V4 Pro 1+1（预审 + 整改后复核，单案不双打）。
- ⑥ `independent-reviewer` + MAI Code 2 Flash **≤3 必做**（独立扫描）。
- 盲审 `independent-reviewer` + Codex **常规档** 1 次（触「停机」触发词——发布耐久/覆盖边界语义；⑦ 前、不附清单、另计 +1、不推进窗口）。
- ⑦ `independent-reviewer` + Sol Max **深度档 M 档 1+2**（1 终审 + 2 复审；第 2 次复审收窄输入）+ Gemini 4 Neon **Extra High 交叉 1**（同环排期，双腿同步；触契约语义深水轮）。
- ③/⑤/⑥/⑦ 报 Medium+ 且原位重跑未清零 ⇒ 停报。
- ② 默认不派（docs-only，修订执行由主控承担、⑧ 把关；仅当 ⑦ 额度用尽且残余缺口大且裁定需派 ② 时触发 ② 升级条款，须 ADR-066 登记）。
- 与 P79 型安全评审的关系：本片不触安全信任边界（零代码、零运行时行为、零权限/ACL 面）⇒ **不需 P79 型安全评审**；若停点 1 裁定触及（如裁定槽容器扩展进特权路径或改 ACL 供给面）⇒ **停报**，另立评审。

## 九、波及面与文档同步清单

- **必改**：`docs/CONTRACTS{,_EN}.md`（按停点 1 裁定：改动 1 + 改动 2）；报告对 `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md`（双语镜像，含 §12 回填槽）；证据包本目录（MANIFEST + SHA256SUMS 同轮）；台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P140 段 + P141 接线片候选登记（不启动）+ §7.5 挂账维持；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P140 条目；`docs/ADR_REGISTER{,_EN}.md` 按需 ADR-066（本片立项 + 停点 1 裁定 + ② 升级条款如触发）；cjk-newwords.txt 按需（默认不动，unknown 即停报）。
- **不动（显式列全）**：准则（v1.99）、门表 `s1-exit`、`schemas/` 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`（接线另立 P141）、v118 及更早快照（冻结）、P125–P139 报告对与证据包（冻结不追改，含 P136 rig 与 P139 证据）、README、INSTALLATION、OPERATIONS、ARCHITECTURE、BUSINESS_WORKFLOWS（连带波及 ⇒ 停报）、SECURITY（连带信任边界 ⇒ 停报）、DOCUMENTATION_PLAN（v119 快照片届时更新指针）、S1_SUPPORT_MATRIX、RELEASE_NOTES、sessbridge、P135-S2-REAL-DISPATCH-PILOT（只读工作集）。
- **零生产代码声明**：本片不产生任何 `internal/**`、`tools/**` 生产面 diff；解析器枚举/门控零改动。
- **双语守恒计划**：CN/EN 逐句等价 + numstat 严格对称 + 守恒句 SHA256 前后对照；修订内容无新 CJK 字（G4b `unknown=[]`）、无「数字 + 行」（G6-4）。

## 十、停点 1 五项候选（推荐 + 风险标注）

- **a 修订方案书**（粒度/作用句选型 + 允许集表形态 + 三要件映射 + 独立评审计划 + 修订草案全文）+ ⑦ 锁定复核（Sol Max 深度档 M 档 1+2 + Neon 交叉必配，起跑已授权、不重开）。推荐：**采纳 G1 + 附件 C 扩展适用性**；风险 = R1–R4（见第三章），须在 ⑦ 前由 ⑤ 预审确认无遗漏契约句。
- **b 双语等价与守恒计划**。推荐：**采纳**；风险 = 改动 1 EN 句较长，逐句等价与 numstat 对称需 ③ G7-g 逐锚核；若 G4b 报 unknown ⇒ 停报。
- **c 波及面与文档同步清单**（含零生产代码声明 + ADR-066 按需）。推荐：**采纳**；风险 = DEV_PLAN P1.9 现无 P140 行，闭环时仅追加不扩写；ADR-066 仅在停点 1 裁定或 ② 升级条款触发时登记。
- **d 环境确认**。推荐：**确认**（Windows 本机、不开 VM/代理、探针 0、`GOOS=linux go vet` 对向覆盖编译面）。
- **e 轮次确认**（⑦ 锁定；② 默认不派 + ADR-066 条款；GLM ×3 建议实派；盲审必抽 1）。推荐：**采纳**；风险 = 若 ⑦ 复审两轮内 Medium+ 未清零且额度用尽，须按停止条件停报，不得自行追加第 3 复审。

## 十一、硬边界声明

- 不宣称 S-G1/S-G8 解锁、不改门表、不改准则（v1.99）、不宣称 Windows 平台等级升级、不宣称 L/T proven。
- P139 结论（H-1-A、三要件满足、生产 L/T 恒 unproven、P135 提升腿阻断维持、identity/closure 未覆盖）在修订生效前**逐字不变**。
- 修订只做契约层落地；零生产代码、零解析器改动；零准则/门表/schemas/fixtures（157）/tools/gates/** 改动。
- 若任何候选（含停点 1 裁定形态）被评定为需要触及上述受保护面或安全信任边界 ⇒ **停报**并说明理由；若 G3b（扩展覆盖）被裁定 ⇒ 停报（无 identity/closure 证据、推翻 P137 禁迁裁定）。
