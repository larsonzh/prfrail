# P148 修订方案书 r1 — `S2-IDENTITY-CLOSURE-PROTOCOL`（identity/closure 记录类槽容器 / 发布点协议修订）

- 时点：2026-12-29 · 主控：DeepSeek V4.1 Flash (deepseek)，Max 档（全程一档）· ① 评审：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（r1，见 §9）
- 分级：`[SLICE]` · 类型：协议修订类 docs-only · 规模 M · 中高风险（触契约语义 + identity/closure 身份语义）
- 性质：**呈列 A/B/C + 推荐 + 风险标注，供停点 1 裁定，不代裁**（P131 D-1 教训）
- 口径：锚点以句首/句尾定位；行号仅作提示、以磁盘原文为准；三态口径与 `proven` 表述口径逐字沿用 CONTRACTS「发布耐久等级与升级条件」既有句

## §1 切片定性、输入与锚点

- 来源：台账 P147 段「解锁链候选登记（未启动，2026-12-29 送达）」第一环（新协议修订，照 P137 体例）+ 用户 2026-12-29 点名转正。
- 现行契约锚点（磁盘实测）：CN `:245`（记录类覆盖边界句）/ `:247`（C6 判定路径：C6 定义、接缝范围、预建全集、槽容器格式、逐项取证、L/T 槽取证映射）/ `:310`（附件 C 表头注记）；EN `:239` / `:241` / `:298`。
- 现行形态：五名闭集（记录类闭集 = `request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`）；C6 槽机制证据覆盖三名（`request-completion`、`launch-intent`、`terminal-intent`）；`launch-identity` 与 `terminal-closure` 独立门控、恒拒、恒 `unproven`；接缝范围句显式禁止把 `launch-identity`、`terminal-closure` 及其它记录迁入槽容器（若认为必须迁，须停下升级用户裁决）。
- 只读输入：P137（S1 槽容器扩展体例 + 禁迁原文）、P140（G1 五名闭集 + 独立门控恒拒 + 附件 C 表头注记）、P141（三门粒度重映射 + identity/closure 恒 `unproven` 不联动）、P136（机制 D）、P139（统计分辨率）、P142（判定式 false）、P143（S-G1 维持不通过建议）。
- 本片边界：只改 `docs/CONTRACTS{,_EN}.md`（停点 1 裁定后）；零生产代码、零解析器接线、零门表、零准则 v1.100、零 schemas（38）/ fixtures（17）/ `tools/gates/**` 判据本体改动；不宣称任何门解锁。

## §2 核心张力（逐条陈述）

### 2.1 P136 机制 D（honest unresolved）与 identity/closure 的机制困境

- P136 结论（照录）：契约只承认槽 flush / fsync 类机制（C6：槽内写 payload + 数据 flush + 槽内头标志提交（payloadLen 0→len）+ 头 flush）；plain link 路径不构成机制证据，L/T 既有 50 轮 plain link 矩阵据实 `unresolved`（`counterexamples=0`、`visibilityAnomalies=0`、`invalidRounds=0`、`gateOk=False`）。
- 现行契约把 `launch-identity` / `terminal-closure` 锁在「普通 no-replace 发布、不迁入槽容器」路径上（接缝范围句）。若维持现状，二者永远无法满足三要件之 (c) 机制证据 ⇒ 恒 `unresolved` ⇒ 按 `unproven` 行为恒拒。
- 张力：契约一方面写「升级只解除该证据所覆盖记录类对应的拒绝」并要求 `launch-identity` / `terminal-closure` 「各自证据覆盖」，另一方面其发布路径不具备契约承认的机制证据形态 ⇒ 该「各自证据覆盖」在协议层不可达。要兑现 P140 G1 的可达性，必须给这两类记录一条契约承认的机制路径（选项 A 的槽容器扩展），或重开机制证据口径（选项 B）。

### 2.2 P139 统计分辨率口径

- 照录 P139 原文：「统计分辨率：独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%；不得跨格或跨类合并外推。」前提 P = Windows 本机 + 本地固定 NTFS 卷 + `windows && c6slot` 四槽激活 + 真实子进程 kill（`TerminateProcess`，页缓存保留，非断电）+ 每格 N=5。
- 协议含义：证据须按记录类独立取证（`launch-identity` 与 `terminal-closure` 各自矩阵、各自 N=5 单元、各自载荷口径）；不得以 L/T 或 R/C 证据合并或外推（既有「记录类互不外推，非槽路径观测不得折抵槽取证」句）；本修订不得降低三要件、不得改写 `proven` 表述口径（「该前提下、该装置与统计分辨率内未观测到反例，且机制确已执行，且装置具备区分力」）。
- 风险提示：`proven` 的强度受统计分辨率限制（单格 0/5 上界约 45.1%）；本修订不新增「永久耐久 / 长期保证 / 已验证断电安全 / 跨前提普遍耐久」类句式。

### 2.3 P142 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false

- 照录：P142 判定式 = false（P1 真 / P2 假 / P3 假）；推翻条件④ 首命中 ⇒ S-G8 维持 blocked；即便逐因子全真也只进入可重评面。
- 协议含义：本修订只扩展 identity/closure 记录类的槽容器 / 发布点 / 证据门槛表述；即使后续证据 `proven` 且接线落地，也只解除对应记录类的发布拒绝——不自动满足 P2（`launch-intent`→`launch-identity` 达成、S1 对照件子面）或 P3（七项口径），不改变判定式三因子，不构成 S-G8 / S-G1 解锁。
- 硬约束：本修订不得出现任何门解锁句式；报告与台账须登记「不宣称任何门解锁、门表 s1-exit 零改动」。

## §3 修订案选项 A/B/C

### 选项 A（推荐）—— 槽容器扩展（照 P137 S1 体例，五名闭集全量入槽）

**内容：**

1. **接缝范围句**（CN `:247` / EN `:241`）：把槽容器适用范围由「R/C 与 L/T」扩展为「R/C、L/T、`launch-identity`、`terminal-closure`（五名闭集全体）」；接缝范围句原「停下升级用户裁决，不得自行扩域」在本修订落地为：迁移范围 = 用户停点 1 裁定（P148）扩展至 `launch-identity` 与 `terminal-closure`（连同 P137 已裁的 L/T，五名闭集全体）；裁定之外（ownership 等 store-local 记录）维持禁迁与原发布 / 原读取逐字节不变；`writeReplayRecordNoReplace` 主路径不动；新增槽发布函数只由五类记录发布点调用。
2. **C6 定义句**（CN `:247` / EN `:241`）：把「每 requestId 的 R/C 与 L/T（launch-intent、terminal-intent）记录文件作为槽文件在首次派发前预建」扩展为五名闭集全体（`request-completion`、`launch-intent`、`launch-identity`、`terminal-intent`、`terminal-closure`）；余句（目录项一次性建立、此后永不重建或替换；发布定义；出处）逐字守恒。
3. **预建全集句 / 预建生命周期**：每 requestId 的预建全集 = R/C 槽 + L/T 槽 + `launch-identity` 槽 + `terminal-closure` 槽（六槽 / requestId）；`launch-identity` 槽路径 = `launches/identity.<launchId>.jsonl`，其 `launchId` 由该 requestId 确定性派生（既有生产实现 `agentRunnerLaunchID` = `launch-<requestId>`，并须通过既有 `ValidID` 合法性校验；磁盘核实 `internal/adapters/agent_runner_replay_dispatcher.go:379-385`），使预建全集在首次派发前可确定；`terminal-closure` 槽路径 = `terminals/terminal-closure.<requestId>.jsonl`；两类新入槽槽位（`launch-identity`、`terminal-closure`）与既有 R/C、L/T 槽同为首次派发前一次性预建、此后永不重建或替换；预建全集持久化记录与重开核验覆盖全部槽路径；已预建但从未发布（payloadLen 恒 0）的槽恒读作 `absent`、不判 `corruption`。
4. **槽容器格式句**：追加 `launch-identity` 槽与 `terminal-closure` 槽路径（路径与既有记录文件一致；槽文件以 PRSLOT1 容器承载，payload 与既有记录内容逐字节一致）；五类槽的已发布 / 空槽 / 未提交中间态与核验次序、三时点、仲裁、失败重试逐项沿用既有 R/C 槽句；槽路径激活后五类记录读取方按槽头 payloadLen 判定已发布，不按目录项创建判定；未激活 store 与非 Windows 路径维持既有普通记录读取不变。
5. **记录类覆盖边界句**（CN `:245` / EN `:239`）：
   - **五名闭集句逐字守恒**（闭集五名及路径括注不改）。
   - 「经本修订扩展后，C6 槽机制证据覆盖的记录类为 `request-completion`、`launch-intent`、`terminal-intent`（即 R/C 槽与 L/T 槽记录文件）」→ 扩展为五名闭集全体（R/C 槽、L/T 槽、`launch-identity` 槽与 `terminal-closure` 槽记录文件）；并写明各自证据覆盖、互不外推、非槽路径观测不得折抵槽取证。
   - 「`launch-identity`、`terminal-closure` 以及未来经协议修订新增的其它记录类不在本覆盖范围，须各自证据覆盖，其发布门维持独立门控、不受 L/T 槽证据联动」→ 改为「须各自证据覆盖，其发布门维持独立门控、不受其它记录类槽证据联动；在各自证据覆盖满足三要件前恒拒且恒 `unproven`」。
   - 「升级前置清单不将未覆盖记录类列入升级后拒绝取值」→ 改为「升级前置清单不将未满足前置的记录类列入升级后拒绝取值」（覆盖扩为五名后，「未覆盖」只剩未来新增类，须同时排除「已覆盖但未满足前置」类）。
   - **R2 兜底句逐字守恒**：「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」。
6. **附件 C 表头注记**（CN `:310` / EN `:298`）：适用对象由「R/C 槽、L 槽、T 槽」扩展为五名闭集全体（加 `launch-identity` 槽与 `terminal-closure` 槽）；原「`launch-identity` 与 `terminal-closure` 不适用本表（其门控维持独立、恒拒绝直至各自证据覆盖）」句相应替换为适用并保留独立门控句；首句括注、逐切点 / 独立复算句、`dispatched-unknown` 术语句按五类槽扩展（全文见 §4.6）；**表体逐字不改、未新增附件**。
7. **证据门槛（逐项取证映射）**：新增 `launch-identity` / `terminal-closure` 槽取证映射句——注入点 = 该槽预建点与各发布阶段；区分力门载荷取该记录类实测口径（各类载荷不得混算）；机制令牌逐轮记录槽创建原语、flush 调用位置与次数、头提交写；变异臂必须拒绝「机制未执行的存活」兑现为证据；任一判据缺失即 `unresolved`，各自证据覆盖完成前恒 `unproven` 拒绝维持（launch 回执段与终局发布段既有句不变）。三要件本体句与三态句逐字守恒。
8. **宣告**：本修订不宣称任何等级升级、不宣称任何门解锁；证据生产与解析器接线另立后续链节（见 §6）。

**风险标注（RA-1…RA-8）：**

- RA-1 `launchId` 派生规则需在契约中钉住（否则预建全集无法在首次派发前确定）；须与既有生产实现 `agentRunnerLaunchID`（`launch-<requestId>` + `ValidID` 校验）一致；未来若变更派生须协议先行修订。
- RA-2 `prebuild-set.jsonl` 全集由 4 槽 / requestId 变为 6 槽 / requestId：既有「声明集必须与该记录逐项一致，不一致 fail-closed（计划漂移按 corruption）」句在旧 run 重开时可能拒绝旧 4 槽集；另：旧 run 已存在的 plain 格式 `launches/identity.<launchId>.jsonl` / `terminals/terminal-closure.<requestId>.jsonl` 普通文件与新槽文件同路径（no-replace 一次性建立会撞存在文件）——幂等核验 / 转换 / 拒绝口径本片不定，显式移交接线片并呈列停点。
- RA-3 `launch-identity` / `terminal-closure` 读取路径从 plain 文件改槽头判定属接线片契约面；本片只定契约形状。
- RA-4 空槽语义：「预建但可能永不发布」（派发中止、spawn 前失败）的槽恒 `absent`、不判 `corruption`（与既有 L/T 空槽口径一致）。
- RA-5 附件 C 适用对象扩展后，每轮允许集复算须按记录类隔离；不得跨格或跨类合并（既有句）。
- RA-6 只改契约不产证据：identity/closure 仍恒 `unproven`；S-G8 / S-G1 状态不变。
- RA-7 证据生产受 N=5 统计分辨率限制（45.1% 单侧上界）照录，不承诺「绝对耐久」。
- RA-8 既有「四槽观测域」为受管身份写保护观测向量（`proofrail:agent-runner-policy-write-guard:2`，`[策略目录 | 父目录 | 制品 | 锚]`），与 replay 槽数无关、本修订不改；不得与六槽预建全集混淆。

### 选项 B —— 保留禁迁，另立 plain-link 机制证据口径（重开 P136 机制 D）

**内容：** 不迁槽容器；修订「发布耐久等级与升级条件」的机制证据口径，新增 plain no-replace（普通 link 类）机制类别与对应三要件映射 / 附件表 / 注入点与允许集；P136 既有 50 轮 plain link `unresolved` 结论需重审。

**风险：** 重开 P136 机制 D 已裁结论；B3b 结论账本下 plain-link 类（C1 永不 `proven`、C3 `unresolved`）起点即 `unresolved`；机制双轨（槽机制 + plain-link 机制）增加漂移面；证据装置需从零构建；与「修订案最小化、不重开已裁事项」张力最大。

**不成立条件：** 无新证据表明 plain-link 机制可满足区分力门时，本选项无兑现路径。

### 选项 C —— 维持禁迁、不修订（登记型收口）

**内容：** 按停止条件⑦：本片降为登记型收口；不改 CONTRACTS；`launch-identity` / `terminal-closure` 维持独立门控、恒拒恒 `unproven`；解锁链第一环停在此处并如实登记。

**风险：** 解锁链不推进（S-G8 维持 blocked、S-G1 维持不通过）；无新风险。

### 推荐

**推荐 A**（槽容器扩展）。理由：

1. 与 P136 机制 D 结论同向：槽 flush / fsync 类是契约唯一承认的持久化机制，A 把 identity/closure 送入该机制，不发明新机制（B 重开已裁结论）。
2. 与 P137 → P138 → P139 → P141 已跑通的路径同构：协议先行 → 接线 → 证据 → 接线；措辞与判定形态可复用。
3. 经接缝范围句「停下升级用户裁决」出口的正式裁决演进（P147 解锁链候选转正 + 用户 2026-12-29 点名，本片为该出口第二落地）；不重开 P136 机制 D 结论、P140 G1 五名闭集本体、P141 三门粒度重映射结论。
4. 不宣称解锁：后续链节（证据生产、接线、复验、重评）各自独立按既有门禁推进。

## §4 选项 A 的契约修订草案（CN / EN 句级草案）

> 说明：以下为草案文本，最终措辞以停点 1 裁定 + ② 落地为准；未列出之既有句逐字守恒。

### 4.1 修订 1 — 记录类覆盖边界句（CN `:245` / EN `:239`）

CN 现句片段：「…经本修订扩展后，C6 槽机制证据覆盖的记录类为 `request-completion`、`launch-intent`、`terminal-intent`（即 R/C 槽与 L/T 槽记录文件）；…`launch-identity`、`terminal-closure` 以及未来经协议修订新增的其它记录类不在本覆盖范围，须各自证据覆盖，其发布门维持独立门控、不受 L/T 槽证据联动；…」

CN 草案：「…经本修订扩展后，C6 槽机制证据覆盖的记录类为五名闭集全体（即 R/C 槽、L/T 槽、`launch-identity` 槽与 `terminal-closure` 槽记录文件）；各记录类须各自证据覆盖（记录类互不外推，非槽路径观测不得折抵槽取证）；C6 取证完成与是否解除拒绝按记录类分别判定——某一记录类未取证或未满足前置时仅该记录类保持拒绝，不因此对已满足前置的其它记录类新增拒绝；`launch-identity`、`terminal-closure` 以及未来经协议修订新增的其它记录类须各自证据覆盖，其发布门维持独立门控、不受其它记录类槽证据联动，在各自证据覆盖满足三要件前恒拒且恒 `unproven`；升级前置清单不将未满足前置的记录类列入升级后拒绝取值；生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`…」

EN 现句片段：「…after this amendment, the record classes covered by C6 slot-mechanism evidence are `request-completion`, `launch-intent` and `terminal-intent` (the R/C slots and the L/T slots); … `launch-identity`, `terminal-closure` and any other record class added by future protocol amendment are outside this coverage and require their own evidence, their publication gates stay independently gated and are not coupled to L/T slot evidence; …」

EN 草案：「…after this amendment, the record classes covered by C6 slot-mechanism evidence are the full five-name closed set (the R/C slots, the L/T slots, the `launch-identity` slot and the `terminal-closure` slot record files); each record class requires its own evidence (record classes are mutually non-extrapolable, and non-slot-path observations must not be credited as slot evidence); whether C6 evidence collection is complete and whether a refusal is lifted is judged separately per record class — a record class that is un-evidenced or has not met the prerequisites keeps its own refusal only, and no new refusal is added to another record class that has met the prerequisites; `launch-identity`, `terminal-closure` and any other record class added by future protocol amendment require their own evidence, their publication gates stay independently gated and are not coupled to other record-class slot evidence, and they stay refused and `unproven` until their own evidence coverage meets the three requirements; the upgrade prerequisite checklist does not list record classes that have not met the prerequisites as post-upgrade refusal values; until production wiring lands, the resolver enumeration and gating keep their current implementation unchanged and production L/T stays `unproven`…」

### 4.2 修订 2 — 接缝范围句（CN `:247` / EN `:241`）

CN 草案：「（接缝范围）仅 R/C、L/T（launch-intent、terminal-intent）与 `launch-identity`、`terminal-closure` 记录采用槽容器（五名闭集全体）：新增槽发布函数只由五类记录发布点调用，`writeReplayRecordNoReplace` 主路径不动，ownership 等其余 store-local 记录保持原发布与原读取逐字节不变；显式禁止把 ownership 及五名闭集之外的其它记录迁入槽容器，若后续评估认为必须迁，停下升级用户裁决，不得自行扩域。本句修订即接缝范围句「停下升级用户裁决」的裁决落地：迁移范围由用户停点 1 裁定（P137，2026-12-24，ADR-064）为 L/T 两项，并由用户停点 1 裁定（P148，2026-12-29，ADR-074）扩展至 `launch-identity` 与 `terminal-closure`（五名闭集全体）；裁定之外一律禁迁。激活槽路径时，五类记录均走槽内头标志提交（既有 R/C 槽行为不变），五名闭集之外的 store-local 记录仍按普通 no-replace 发布、不迁入槽容器。」

EN 草案：「(seam scope) Only the R/C, L/T (launch-intent, terminal-intent), `launch-identity` and `terminal-closure` records use the slot container (the full five-name closed set): the new slot-publication function is called only from the five record-class publication points, the main path of `writeReplayRecordNoReplace` is untouched, and the remaining store-local records such as ownership keep their original publication and original reading byte for byte; migrating ownership or other records outside the five-name closed set into the slot container is explicitly forbidden, and if a later assessment deems a migration necessary, stop and escalate to the user for a ruling instead of widening the domain unilaterally. This amendment is the ruling-mandated execution of the seam-scope sentence "stop and escalate to the user": the migration scope was ruled by the user at stop point 1 (P137, 2026-12-24, ADR-064) as L/T only, and is extended by the user ruling at stop point 1 (P148, 2026-12-29, ADR-074) to `launch-identity` and `terminal-closure` (the full five-name closed set); any migration beyond the ruling remains forbidden. When the slot path is activated, all five record classes commit via the in-slot header flag (the existing R/C slot behaviour is unchanged), and store-local records outside the five-name closed set still publish via the ordinary no-replace path and are not migrated into the slot container.」

### 4.3 修订 3 — C6 定义句（CN `:247` / EN `:241`）

CN 草案：「（C6 定义）C6 指每 requestId 的五名闭集（`request-completion`、`launch-intent`、`launch-identity`、`terminal-intent`、`terminal-closure`）记录文件作为槽文件在首次派发前预建：目录项一次性建立、此后永不重建或替换；发布 = 槽内写 payload + 数据 flush + 槽内头标志提交（payloadLen 0→len）+ 头 flush，可见性以槽内头标志界定而非目录项创建（出处 `docs/validation/t027-windows-publication-durability.md:28`、`docs/ADR_REGISTER.md:23`）。」（余句逐字守恒）

EN 草案：「(C6 definition) C6 means that, per requestId, the record files of the full five-name closed set (`request-completion`, `launch-intent`, `launch-identity`, `terminal-intent`, `terminal-closure`) are prebuilt as slot files before the first dispatch: the directory entry is established once and is never rebuilt or replaced afterwards; publication = write the payload into the slot + data flush + in-slot header-flag commit (payloadLen 0→len) + header flush, and visibility is defined by the in-slot header flag rather than by directory-entry creation (source: `docs/validation/t027-windows-publication-durability.md:28`, `docs/ADR_REGISTER.md:23`).」

### 4.4 修订 4 — 预建全集句（CN `:247` / EN `:241`）

CN 草案：「预建全集 = 该 requestId 全集的 R/C 槽、L/T 槽、`launch-identity` 槽（`launches/identity.<launchId>.jsonl`，其中 `launchId` 由该 requestId 确定性派生：`launch-<requestId>`，与既有生产实现 `agentRunnerLaunchID` 一致并须通过 `ValidID` 合法性校验）与 `terminal-closure` 槽（`terminals/terminal-closure.<requestId>.jsonl`）；上述五类槽（共六槽 / requestId）与 R/C 槽同为首次派发前一次性预建、此后永不重建或替换；预建全集持久化记录与重开核验覆盖全部槽路径，口径与 R/C 槽相同；已预建但从未发布（payloadLen 恒 0）的槽恒读作 absent，不判 corruption。」

EN 草案：「The prebuild full set = the R/C slots, the L/T slots, the `launch-identity` slot (`launches/identity.<launchId>.jsonl`, where `launchId` is deterministically derived from that requestId as `launch-<requestId>`, matching the existing production implementation `agentRunnerLaunchID` and subject to the `ValidID` validity check) and the `terminal-closure` slot (`terminals/terminal-closure.<requestId>.jsonl`) of that requestId full set; the five record-class slots (six slots per requestId in total) are prebuilt once before the first dispatch like the R/C slots and are never rebuilt or replaced afterwards; the persisted prebuild-full-set record and the reopen verification cover all slot paths under the same rules as the R/C slots; any slot that was prebuilt but never published (payloadLen stays 0) is always read as absent and is never judged as corruption.」

### 4.5 修订 5 — 槽容器格式句（CN `:247` / EN `:241`）

CN 草案（追加两槽路径并入五类适用）：「（槽容器格式）… L 槽路径 = `launches/intent.<requestId>.jsonl`、T 槽路径 = `terminals/terminal-intent.<requestId>.jsonl`、`launch-identity` 槽路径 = `launches/identity.<launchId>.jsonl`、`terminal-closure` 槽路径 = `terminals/terminal-closure.<requestId>.jsonl`（路径与既有记录文件一致，槽文件以 PRSLOT1 容器承载，payload 与既有记录内容逐字节一致）；五类槽的已发布/空槽/未提交中间态与核验次序、三时点、仲裁、失败重试全部沿用本条款对 R/C 槽的既有句逐项适用；槽路径激活后，五类记录的读取方按槽头 payloadLen 判定已发布，不按目录项创建判定；未激活 store 与非 Windows 路径维持既有普通记录读取不变。」

EN 草案：「(slot container format) … the L slot path = `launches/intent.<requestId>.jsonl`, the T slot path = `terminals/terminal-intent.<requestId>.jsonl`, the `launch-identity` slot path = `launches/identity.<launchId>.jsonl`, and the `terminal-closure` slot path = `terminals/terminal-closure.<requestId>.jsonl` (the same paths as the existing record files; the slot file carries the payload in the PRSLOT1 container and the payload is byte-for-byte identical to the existing record content); the published/empty/uncommitted-intermediate states and the verification order, the three time points, the arbitration protocol and the failure retry of this clause apply to the five record-class slots item by item as they do to the R/C slots; after the slot path is activated, readers of the five record classes decide publication by the in-slot header payloadLen, never by directory-entry creation; non-activated stores and non-Windows paths keep the existing ordinary record reading unchanged.」

### 4.6 修订 6 — 证据门槛映射（CN `:247` / EN `:241`）

CN 草案（新增句）：「（launch-identity / terminal-closure 槽取证映射）`launch-identity` 槽与 `terminal-closure` 槽取证按前款（逐项取证）逐项适用：注入点 = 该槽预建点与各发布阶段；区分力门载荷取该记录类实测口径（各记录类载荷不得混算）；机制令牌逐轮记录槽创建原语、flush 调用位置与次数、头提交写，变异臂必须拒绝「机制未执行的存活」兑现为证据；证据按该记录类独立矩阵逐格逐单元判定，不得跨格或跨类合并；统计分辨率口径照 P139 结论（独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%）；任一判据缺失即 `unresolved`，各自证据覆盖完成前 `launch-identity` / `terminal-closure` 恒 `unproven` 拒绝维持（launch 回执段与终局发布段既有句不变）。」

EN 草案（new sentence）：「(launch-identity / terminal-closure slot evidence mapping) Evidence for the `launch-identity` slot and the `terminal-closure` slot applies the preceding paragraph (item-by-item evidence) item by item: the injection points = that slot's prebuild point and each publication stage; the discrimination-gate payload takes that record class's measured payload (payloads of different record classes must not be mixed); mechanism tokens record per round the slot-creation primitive, the flush call sites and counts, and the header-commit write, and the mutation arm must refuse to credit "survival without mechanism execution" as evidence; evidence is judged per cell and per unit of that record class's own matrix, without cross-cell or cross-class merging; the statistical-resolution wording follows the P139 conclusion (under the i.i.d. assumption, the 95% one-sided upper bound of a single-cell 0/5 loss is about 45.1%); any missing criterion is `unresolved`, and until each record class's evidence coverage is complete, `launch-identity` / `terminal-closure` stay refused and `unproven` (the existing sentences in the launch-receipt and terminal-publication paragraphs are unchanged).」

### 4.7 修订 7 — 附件 C 表头注记（CN `:310` / EN `:298`）

CN 草案（四处最小改写）：

1. 首句括注：「（按单槽自身写管道计，R 槽、C 槽与 L/T、`launch-identity`、`terminal-closure` 槽各自适用；盘点 = kill/crash 后恢复路径读取结果；未进入本槽发布流程的槽恒 absent，不属于任何 cut）」
2. 逐切点 / 独立复算句：「本表对五类槽逐切点适用（允许集不变）；R/C 槽轮、L 槽轮、T 槽轮、`launch-identity` 槽轮、`terminal-closure` 槽轮各自独立复算，禁止跨记录类混算。」
3. 适用对象句：「本表适用对象 = R/C 槽、`launch-intent` 槽（L 槽）、`terminal-intent` 槽（T 槽）、`launch-identity` 槽与 `terminal-closure` 槽的发布门（五名闭集全体）；`launch-identity` 与 `terminal-closure` 的发布门维持独立门控、不受其它记录类槽证据联动，各自证据覆盖满足三要件前恒拒。」
4. 术语句：「表内 `dispatched-unknown` 在 L/T、`launch-identity`、`terminal-closure` 槽轮次中表示该单槽头已提交（payloadLen>0，单槽已发布态），`absent` 表示该单槽未提交或空槽；二者均为单槽自身管道态，不与 replay-store 级 R-only（`unknown-block`）态混同。」
5. 表体逐字不改、未新增附件。

EN 草案（four minimal rewrites）：

1. First parenthetical: "(measured per the slot own write pipeline; the R slot, the C slot and the L/T, `launch-identity`, `terminal-closure` slots each apply it separately; inventory = the read result of the recovery path after kill/crash; a slot that never entered this slot publish flow stays absent and belongs to no cut)"
2. Cut-point / independent recomputation sentence: "This table applies to the five record-class slots cut point by cut point (allowed sets unchanged); R/C-slot rounds, L-slot rounds, T-slot rounds, `launch-identity` slot rounds and `terminal-closure` slot rounds are each recomputed independently, and cross-record-class mixing is forbidden."
3. Applicability sentence: "This table applies to the publication gates of the R/C slots, the `launch-intent` slot (L slot), the `terminal-intent` slot (T slot), the `launch-identity` slot and the `terminal-closure` slot (the full five-name closed set); the publication gates of `launch-identity` and `terminal-closure` stay independently gated and are not coupled to other record-class slot evidence, and stay refused until their own evidence coverage meets the three requirements."
4. Terminology sentence: "Within this table, `dispatched-unknown` for L/T, `launch-identity` and `terminal-closure` slot rounds means that this single slot's header has been committed (payloadLen>0, single-slot published state), and `absent` means this single slot is uncommitted or empty; both are single-slot pipeline states and are not to be confused with the replay-store-level R-only (`unknown-block`) state."
5. The table body is unchanged and no attachment is added.

### 4.8 守恒清单（逐字不动）

- 五名闭集句（记录类闭集五名 + 路径括注）。
- R2 兜底句（「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」）。
- 三要件本体句、三态口径（`proven` / `disproven` / `unresolved`）、平台级 `unproven` 默认句、升级解锁边界句（除覆盖边界括注）、C6 仲裁协议 / 失败重试 / 关系与引用纪律 / 前置条件 / 平台等级分层 / 非 Windows 零影响句、launch 回执段与终局发布段既有拒绝句（除相应修订点）、附件 C 表体与规则句（除表头注记扩展）、B3b 分级结论句、P139 结论既有句。
- C6 定义句：除五名扩展修订点外逐字守恒。

## §5 可机械核验验收断言（硬要求，缺一即按结构缺陷判）

- A-1 CONTRACTS CN / EN 的 `git diff --numstat` 增删行数相等（CN/EN 对称）。
- A-2 改动行 SHA256 基线：② 落地前记录 CONTRACTS CN/EN 改前 SHA256，落地后记录改后 SHA256（写入修订记录与报告）。
- A-3 零生产代码 / 解析器 / 门表 / 准则 v1.100 / schemas（38）/ fixtures（17）/ `tools/gates/**` 判据本体改动：`git diff --cached --numstat` 对这些路径为空（终局 index 作用域核验）。
- A-4 `SELFTEST: PASS 849/849` 不变（步骤 0 基线与 ⑨ 终验各一次）。
- A-5 冻结件 SHA256 恒等（P137/P140/P141/P136/P139/P142/P143/P144/P147 报告对与证据包、v126 及更早快照、P36）：`git diff` 对这些路径为空。
- A-6 ⑨ 终验：三作用域 `TOTAL_FAIL=0`（tree / index / ci）；G3(a) 对称；G4a 编码合规（`.md` BOM+LF、`.txt`/`.json` 无 BOM+LF）；G4b `unknown=[]`；G6-4 零命中；G8-a / G8-b PASS（MANIFEST ≡ SHA256SUMS 条目集合一致）；`git diff --check` 零输出；报告对镜像六形状全 true。
- A-7 零门解锁宣称：报告对与台账无「S-G1 / S-G8 解锁」句式；`docs/validation/s1-exit{,_EN}.md` 零 diff。
- A-8 守恒句逐字核验：五名闭集句 / R2 兜底句 / 附件 C 表体在 diff 中为纯上下文（无改动行）。

## §6 后续链节登记（本片不启动）

以下为候选细分登记（不启动）；解锁链语义以台账 P147 段登记位原文为唯一源（P137 协议修订 → identity/closure 证据 → S-G8 复验 → S-G1 重评），细分切片刻度仅为登记参照、不新造语义：

1. identity/closure 槽证据生产片（候选参照名 `S2-IDENTITY-CLOSURE-EVIDENCE`）：前提 P、每类独立矩阵、N=5 单元、三要件；不得跨格跨类合并。
2. 解析器接线片（候选参照名 `S2-IDENTITY-CLOSURE-WIRING`）：证据条目接入 + 五类枚举 / 三门粒度按记录类驱动；`prebuild-set` 全集 4→6 的兼容处置与旧 plain 文件槽化迁移口径。
3. S-G8 复验（候选参照 `S2-SG8-REVALIDATION-4`）：判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 仍需三因子齐真（P2/P3 现状假）。
4. S-G1 重评（候选参照 `S2-SG1-REASSESSMENT-2`）：三因子翻真方可进入可重评面。

## §7 停点 1 五项候选与回执要点

- a **方案书**：本件（A/B/C + 推荐 + 风险标注 + 验收断言清单 + ⑦ 锁定复核 + 盲审 §7.7 判定回执）。
- b **双语等价与守恒计划**：报告对镜像 + CONTRACTS 守恒句（§4.8）+ numstat 对称（A-1）+ G3(a.1) / G6-4 / G4b 规避。
- c **波及面与文档同步清单**：§七 全清单（报告对、证据包、CONTRACTS、台账、DEV_PLAN、ADR-074 预登记位、cjk-newwords 按需）。
- d **环境确认**：Windows 本机、不开 VM / 代理、探针 0。
- e **轮次确认**：② 预判不派 + 升级条款；③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派 ≥1（G7-g）；⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1；⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；K3.1 双案对照裁定项（预设推荐启用；合规口径 = §1.7.4 五要素新临时授权 + OB-83 模板独立登记 + 不得作先例、不入白名单 + 同类 v1.100 新窗口第 1 例）；⑦ 低配复核（Sol Max 1 终审 + 2 复审 + Neon Extra High 交叉 1；低于 M 档行 1+4 字面、沿 P145/P146 同型低配、不得作先例；可同轮另裁 1+4 满额）；GLM ×3；盲审必抽 1。

## §8 边界

不改门表、不改准则、不改 P36（越界停报）；CONTRACTS 只改停点 1 裁定授权的修订案；不追改冻结件；不 commit / push（停于 ⑩ 报授权）；不做 gitee；全档不得加轮（② 升级条款为唯一例外且须 ADR-074 登记）；不得自动代裁。

## §9 ① r1 评审处置注记

- ① r1（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，2026-12-29）结论行：`DESIGN: NEEDS_CLARIFICATION`（2 High + 6 Medium + 6 Low + 4 Info）。
- 已采纳并整改：M-1（推荐理由 3 改「经接缝范围句出口的正式裁决演进」，§3 推荐理由 3）；M-2（新增 C6 定义句修订，§4.3）；M-4（附件 C 四处最小改写全文，§4.7）；M-5（冻结清单补 P143/P144/P147，A-5）；M-6（e 补 ③⑤⑥，§7）；Low/Info 全部按建议整改（P139 照录限定语、跨格合并句、RA-2 旧 plain 文件场景、行号 `:379-385` + `ValidID`、A-6 补 G8-a/G8-b 与 `git diff --check`、§6 登记口径、两类新入槽措辞、升级前置清单改动显式列入）。
- 不采纳（附依据）：High-2「K3.1 双案对照同类第 3 例」——与磁盘登记冲突：`docs/DELIVERY_DIRECTIVE.md:1365`（P129/v1.98 销项记录）明载「本块挂账条目 P124 / P126 / P127 / P128 全部销项（条目保留、不计数）」；且 v1.100 已令 §7.5 窗口整条归零重计；起跑消息亦载明「P126/P128 挂账条目已随 P129 销项、不计数」⇒ 同类计数 = ① 双案对照 v1.100 新窗口第 1 例，未达阈值。
- 转停点 1 e 裁定项（非代裁）：High-1「⑦ 低配同类计数」——ADR-071 / ADR-072 载有 P145 / P146 的 OB-37 同型低配登记（「低于 M 档行 1+4 字面、不得作先例」），但 `docs/DELIVERY_DIRECTIVE.md` §12.4 同类额度例外处置块无 P145 / P146 条目、ADR 内亦未记「同类第 N 例」计数；若按 §1.7.4 (i) 合并 ADR 登记表计为同类第 1 / 2 例，则 P148 低配即第 3 例、达 §1.7.4 ⑤ 阈值（不得再以临时授权处置、须立项 §7.5 修订片或同轮裁满额 1+4）。该计数成立与否由用户停点 1 e 裁定：选项 = ① 同轮裁满额 1+4（消除例外）；② 维持低配 1+2 并同轮裁明「按 §1.7.4 ⑤ 触发 §7.5 修订片义务 / 或认定不属同类（P145/P146 为 OB-37 独立裁定不构成同类计数）」。
- 不采纳（附依据）：M-3「四槽观测域句需改六槽」——磁盘核实 `docs/CONTRACTS.md:233`/`:235`/`:239` 与 `:247`：「四槽观测域」= 受管身份写保护观测域 `proofrail:agent-runner-policy-write-guard:2` 的观察向量 `[策略目录 | 父目录 | 制品 | 锚]`，与 replay 槽容器槽数无关，本修订不改（已补 RA-8 澄清）。

## §10 ⑦ r1 终审整改与验收口径澄清（2026-12-29，追加；不改上文已评审文本）

- M-1（契约）：已按整改意见在 CONTRACTS 槽容器格式句追加「槽路径激活按记录类分别成立…」（修订 9，CN/EN 对称）——见修订记录 §2 第 9 项。
- M-2（自由度清单）：已追加 F-9（盲审整改）/ F-10（⑦ r1 整改），并按 §1.7.3 固定路径 `docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL-freedom-list.md` 落同一版；包内 `freedom-list.md` 同步同版（同字节）。
- M-3（A-5 / A-6 口径澄清）：A-5 的冻结件恒等以步骤 0 记录的冻结件清单为准，逐件比对 `git show HEAD:<path>` 的字节 SHA256 与工作区 / index 字节，并由 `git status --porcelain` / `git diff --cached --name-only` 证明无冻结件路径（不依赖裸 `git diff` 是否覆盖暂存区）；A-6 的三作用域各自记录实际覆盖清单与范围——tree（工作树改动）、index（⑩ 授权后暂存面）、ci（须绑定获授权后 P148 提交的 CI 运行，含包级 `ok <pkg>` 行；若 CI 未运行则如实登记边界，不以 v126 快照提交的 ci 读数冒充 P148 证据）。
- M-4（A-8 口径澄清）：五名闭集句与 R2 兜底句与修订点同处 CN `:245` / EN `:239`，不可能以「diff 纯上下文」形式出现；实际验收口径 = 相对 `git show HEAD:` 的**句段字节相等**，附件 C 表体（表头之后整段）**整段字节相等**（CN/EN 双侧），由 ③ ⑤ ⑥ ⑦ 与 ⑨ 逐项复核。
- M-5（§6 第 4 条消歧）：S-G1 重评的三因子按 P143 §3.3 的重评触发条件与证据要求独立判定，不得把 S-G8 的 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 直接代入 S-G1 判据。

### §10.1 ⑦ r2 复审整改补记（2026-12-29，追加）

- r2 Medium-1（激活措辞未闭环）：已按复审意见追加「修订 10」——槽容器格式句读取主体改为「已激活记录类」，并写明「预建、发布可见性与读取均按实际激活的记录类分别适用（旧四槽构建只激活 R/C 与 L/T 四槽，`launch-identity` / `terminal-closure` 槽须本次六槽路径预建或重开核验成功方激活）；未激活 store、未激活记录类与非 Windows 路径维持既有普通记录读取不变」（CN/EN 对称）。
- r2 Medium-2（A-5 冻结件逐路径清单；⑦ r3 复审 Medium 补正）：步骤 0 仅落锚点与三作用域基线（未落逐路径散列件）；⑨ 以步骤 0 锚点提交 `93e8630` 为基线（先断言 `git rev-parse HEAD` == `93e8630`，否则直接以该提交取字节），从该提交用 `git ls-tree -r --name-only 93e8630` 枚举并排序成**完整路径清单**，逐件比对 `git show 93e8630:<path>` 字节 SHA256 与工作树 / index 字节，落 `05-gates/frozen-baseline-sha256.txt`；冻结清单 = 三类冻结件之并集——① P36 战略方向（`docs/validation/strategic-planning-2026-10-31{,_EN}.md`）；② v126 及更早快照（`docs/t027/CHECKLIST_v*{,_EN}.md` 全体）；③ P125–P147 报告对与证据包（`docs/validation/p125`–`p147` 报告对 `{,_EN}.md` 与 `docs/validation/evidence/P125`–`P147` 各证据包全体；P125–P147 为 A-5 点名九片的超集）；并由 `git status --porcelain` / `git diff --cached --name-only` 证明无冻结件路径。
- r2 Medium-3（A-6 提交前三作用域）：分列两段——① 提交前本地三作用域（tree / index / ci）各留读数与覆盖清单；`--scope=ci` 按工具定义仅评 `HEAD^1..HEAD`，其覆盖范围如实标注，P148 候选覆盖由 `--scope=index` 与 `--scope=range` / 显式路径核验补足；② 提交并推送后的 P148 CI 运行（含包级 `ok <pkg>` 行）于 ⑩ 授权后回填；未获授权或 CI 未跑 ⇒ 标「待验」，不以 v126 读数替代。
- r2 Low-1（台账自由度清单路径）：台账 CN/EN 已改指 §1.7.3 根级固定路径 `docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL-freedom-list.md`，包内件注明为同字节审查副本。

### §10.2 GLM batch1 整改补记（2026-12-29，追加）

- GLM batch1 Medium（写入主体未随按记录类激活语义闭环）：已按建议追加修订 11——接缝范围句写入主体由「五类记录均走槽内头标志提交」改为「已激活记录类走槽内头标志提交（既有 R/C 槽行为不变），未激活记录类维持既有普通记录发布」（CN/EN 对称）；同轮统一称谓为「已激活记录类」（低）并简化预建全集句去「与 R/C 槽同为」（信息）。
- 该项属裁定草案文本的遗留不一致，按 P137「追加一致性修正（逐处披露）」先例登记；修订记录 §2 第 11 项、ADR-074 与自由度清单 F-12 同步落账。
