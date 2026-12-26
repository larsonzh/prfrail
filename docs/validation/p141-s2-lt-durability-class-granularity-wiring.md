# P141 报告：S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING（L/T 记录类粒度解析器接线 · 实现类 · 高风险 · 停于 ⑩ 报授权）

- 切片：`S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING`（P141；来源 = 台账 P140 段 P141 接线片候选登记（2026-12-26 送达）+ v118 快照 §四/§六「下一项 = 待用户点名新方向」+ 用户 2026-12-26 点名）· 分级 `[SLICE]` · 实现类 · 规模 M-L · 高风险（触生产 replay-store 写路径 / 发布耐久门控 / no-replace 并发语义；⑦ 深水轮）
- 日期：2026-12-26 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `fd66f08` · 准则 v1.99（未升版）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读（1+1 余 1）· ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派（②a + ②b + fix1–fix5，共 7 次；升级条款未触发）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 2 次（a1 / a2）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 2 次（1+1 用尽）· ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 3 次（3/3 用尽）· 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 次（另计 +1）· ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 5 读（高风险 1+4 用尽）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 次 · ⑧ 实派（a / b）：`prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` batch1 / batch2 / batch3 均实派 · 探针 0
- 边界：契约耦合修订（CN/EN 各 `+2/-2`）+ `internal/adapters/**` 五值枚举与独立门控接线 + c6slot 证据三条目 + B7 改钉；零准则（v1.99）/ 门表 / schemas / fixtures（157）/ `tools/gates/**` 判据本体 / P134 / P139 / P140 冻结件改动；不宣称 S-G1 / S-G8 解锁、不宣称 Windows 平台等级升级、不宣称 identity/closure proven；P135 提升腿维持阻断；停于 ⑩ 报授权，未提交（仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；⑧a/⑧b 报告对定稿，⑨ 读数为最终复验日志实得，不写未执行结果；不宣称任何门解锁或平台等级升级。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现类（`[SLICE]`）；M-L 高风险；枚举五值闭集 + 兼容层 C1 + 四发布点独立门控 + c6slot 证据三条目 + B7 改钉；协议先行耦合契约修订（CN/EN 各 `+2/-2`）落盘并经门 A1 独立评审；生产写路径接线经门 A2 全量链审查 |
| 停点 1 | 用户 2026-12-26 真实裁定 a–e 全采：枚举形态 A（五值拆值）+ 兼容层 C1；§3 门控重映射表与 publisher 三门顺序（TerminalIntent 原串 → TerminalClosure 新串 → R/C 原串）；两条新 closure 拒绝串认可并须逐字钉住；§4 三条证据条目 + P139 仅引用；耦合契约修订形态 A（单片内协议先行 + 门 A1/A2 分段子门）；§6 钉住矩阵 + §9 配额映射；ADR-067 已登记 |
| 契约修订 | CN/EN 各 `+2/-2` 对称；最终 SHA256 CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d`、EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`；②a 初始 CN `157e0337…` / EN `c12d31f5…`；H-1 终局措辞修正闭合；P140 五名闭集句 / R2 兜底句 / 附件 C 逐字守恒 |
| 实现接线 | 枚举五值闭集（`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`）+ 兼容层 C1；四发布点独立门控；resolver 精确三元组匹配 + 反例优先 + 禁跨类外推；publisher 三门与「不得记录无法闭合的结算」不变式粒度重映射；c6slot 三条目（P134 + P139）；B7 两件改钉与新钉住臂；`internal/adapters/**` 接线路径 21 个 + `internal/console` 测试 2 文件 + 新增测试 3 文件 |
| 行为守恒 | 默认 Windows 五类恒 `unproven`、四发布点拒绝串逐字不变、零 spawn；c6slot 仅 R/C + `launch-intent` + `terminal-intent` proven（仅 `(windows, "")` 卷前提 P + 预建成功），`launch-identity` / `terminal-closure` 恒 `unproven` 不联动；Unix 五类 `proven` 守恒；P135 提升腿维持阻断；无 S-G1 / S-G8 解锁宣称、无平台等级升级宣称 |
| 审查链 | ③ a1 `TEST: PASS WITH FINDINGS`→`TEST: DONE`（Low 1）· ⑤ a1 `PRE-REVIEW: PASS WITH FIXES` · ⑥ a1 `INDEPENDENT SCAN: FINDINGS`（Low 同型）· 门 A1 通过 · ②b 接线（adapters 接线路径 21 个）· ③ a2 `TEST: PASS WITH FINDINGS`→`TEST: DONE`（Low 2 + Info 1）· ⑤ a2 `PRE-REVIEW: PASS WITH FIXES` · ⑥ a2 r2 `INDEPENDENT SCAN: PASS` · ⑥ a2 r3 `INDEPENDENT SCAN: FINDINGS`（仅 Low 编码）· 盲审 `BLIND REVIEW: PASS` · ⑦ Sol r1 `FINAL REVIEW: FINDINGS`（High 1 / Medium 2 / Low 3）→ r2（H-1/M-2/L 闭合、M-1 OPEN）→ r3（M-1 OPEN）→ r4 `FINAL REVIEW: PASS` → r5（N-1/N-2/N-3 CLOSED；仅 R5-1 回执 CRLF；无代码 Medium+；1+4 用尽）· Neon `CROSS-REVIEW: FINDINGS`（Medium 2 / Low 1 / Info 2）· ② fix1–fix5 整改 · GLM batch1 FINDINGS（仅输入文件名笔误）· GLM batch2 全 PASS（仅自身回执 CRLF 已归一）· GLM batch3 全部 PASS（0 FAIL；3 Info） |
| 门禁 | 步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4）与 `SELFTEST: PASS 849/849` 基线已实测；⑨ 全量复验通过：`gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` exit 0，默认与 c6slot 全包 `ok`（15 包 `ok`、6 个 `[no test files]`），npm contracts 4/4，`SELFTEST 849/849`，tree / index / ci 三作用域 `TOTAL_FAIL=0`，`G4b unknown=[]`，编码扫描 0 违规；日志 `05-gates/` |
| 收口 | ⑧a/⑧b 报告对定稿，台账 P141 段状态与完成记录、DEV_PLAN P1.9 `[x]` 已同步；⑨ 全量复验全绿、GLM batch3 全 PASS、⑧c 收尾已执行；停于 ⑩ 报授权，未提交（仅 origin SSH、绝不 gitee） |
| 计量 | 探针 0；R = 0、D = 0；无额度例外；① 1/2 · ② 7 次派单（②a + ②b + fix1–fix5；升级条款未触发）· ③ 2 · ⑤ 2/2 · ⑥ 3/3 · 盲审 1（另计 +1）· ⑦ Sol 5/5（1+4 用尽）· ⑦ Neon 1/1 · GLM batch1 / batch2 / batch3 均实派 · ⑧ 实派（a / b） |

## 2 停点 1 裁定（用户 2026-12-26）

- 性质：用户真实裁定；转录 `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-ruling.md`。
- a 采纳：枚举形态 A（五值拆值）+ 兼容层 C1；旧字段语义收窄须在注释中显式改写（名实一致）；`c6_lt_active` 两处聚合访问器断言机械改（非冻结件）；若整改触及 P136/P139 冻结 rig ⇒ 停报回炉。
- b 采纳：§3 门控重映射表与 publisher 三门顺序（TerminalIntent 原串 → TerminalClosure 新串 → R/C 原串）；认可两条新 closure 拒绝串（`"terminal publication requires proven terminal closure publication durability"` / `"terminal recovery requires proven terminal closure publication durability"`）；c6slot 构建下 publisher 可观测变化、fail-closed 方向、默认构建与 Unix 零变化；新串须钉住测试逐字断言；EN 改动 2 锚点按磁盘原文修正 = `"postflight acceptance is out of scope for this protocol."`（EN `:257` 段尾句号后、`:259`「Chain terminal routing (A4)」段前），「之前段落句尾」笔误一并修正；②a 落盘前由 ③ 逐锚核 CN/EN 四处插入位。
- c 采纳：§4 三条证据条目（`request-completion` + `launch-intent` + `terminal-intent`）+ P139 证据包仅引用（原包零改动）；P134 注释 needle 逐字保留；`TestP134` `len==1→3` 属预期改钉。
- d 采纳：耦合契约修订形态 A（单片内协议先行 + §7 分段子门：②a 契约落盘 → 门 A1（③+⑤r1+⑥r1 仅审契约 diff，三审无 Medium+ 未闭合才放行）→ ②b 接线 → 门 A2 全量链）+ §8 修订草案（含 b 的 EN 锚点修正）；ADR-067 登记本片立项 + 停点 1 裁定（必登）。
- e 采纳：§6 钉住测试矩阵 + §9 审查链配额映射；`TestP136` 改钉须精确（intent 两值在本文件仅断言 other-premise 与 linux unproven，windows "" 留 c6slot 测试正例；identity/closure 保留恒 unproven 臂）。
- 执行要求：裁定转录落盘 `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-ruling.md`；裁定后 ②a→门 A1→②b→门 A2→⑨→⑩ 无人值守（门 A1 任一审报 Medium+ 未清零 ⇒ 停报不触接线）；停于 ⑩ 报「N commit + N push」同轮授权（仅 origin SSH、绝不 gitee）；P135 提升腿维持阻断、§7.5 挂账维持；任何自动回复不构成裁定。
- 登记：ADR-067 已落 `docs/ADR_REGISTER{,_EN}.md`（ADR max 66→67；含本片立项、停点 1 裁定 a–e、硬边界与 ② 临时升级条款截至本轮未触发）。

## 3 变更概要

### 3.1 契约对 `docs/CONTRACTS{,_EN}.md`

| 文件 | 改前 SHA256（P140 改后） | ②a 初始 SHA256 | 最终 SHA256（H-1 修正后） | numstat |
|---|---|---|---|---|
| `docs/CONTRACTS.md` | `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea` | `157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1` | `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` | `+2 / -2` |
| `docs/CONTRACTS_EN.md` | `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad` | `c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f` | `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` | `+2 / -2` |

- 锚点镜像：CN `:257`（launch 回执段行尾追加）与 `:263`（终局发布段行尾追加）；EN `:251` 与 `:257`；EN 锚点句 `postflight acceptance is out of scope for this protocol.`；行号锚仅作定位提示，以磁盘原文为准。
- 修订 1（launch 侧，CN `:257` / EN `:251`）：按记录类分别生效：`launch-intent` proven 仅解除该记录类 pre-write 拒绝并可发布与允许 spawn；`launch-identity` 独立门控、在各自证据覆盖前恒拒，不因 launch-intent proven 联动、不宣称身份已证；spawn 后 identity 发布失败路径维持既有回收纪律（停止并回收、不重发 intent、不盲目 relaunch），身份未证缺口如实记录。
- 修订 2（terminal 侧，CN `:263` / EN `:257`，H-1 修正后最终措辞）：按记录类分别生效：`terminal-intent` proven 仅解除该记录类 pre-write 拒绝；`terminal-closure` 独立门控、在取得各自证据覆盖前恒拒；`AgentRunnerTerminalPublisher` 三门（pre-settlement、完整链无写重放、不完整链恢复）与「不得记录无法闭合的结算」不变式按记录类自身等级判定：新终局发布在结算前要求 `terminal-intent`、`terminal-closure` 与 R/C（C）记录类全部 `proven`，任一未证即按相应拒绝执行；不完整链恢复在结算前要求 `terminal-intent` 与 `terminal-closure` 均 `proven`，并仅在 C 尚未发布时还要求 R/C 记录类 `proven`（C 已存在且绑定匹配时，R/C 未证仍允许该次恢复结算一次并补写 closure，但不得跳过 `terminal-closure` 门）；完整链仅在终端两类与 R/C 均 `proven` 时才可调用（幂等）结算，任一未证即只作无写重放、不调用结算；terminal-intent proven 不解除 terminal-closure 的拒绝、不允许结算无法闭合的终局。
- H-1 终局措辞修正：⑦ Sol r1 H-1（High）指出新增句把「R/C 未证」写成结算前无条件拒绝，与停点 1 规则及既有测试 `agent_runner_terminal_publisher_test.go:576` 不一致；仅修正 CN `:263` / EN `:257` 追加句后半后缀（保留前一整句逐字不动），同文件 launch 侧、P140 五名闭集句、R2 兜底句、附件 C 等逐字不动；CN `157e0337…` → `31d7b59f…`，EN `c12d31f5…` → `d5f3a69b…`；`numstat` 仍各 `+2 / -2`；`02-contract/contracts.diff` 已重落盘。
- 守恒核对：P140 五名闭集句（CN `:245` / EN `:239`）整行 SHA256 改前=改后一致（CN `02153100edcace0a1865643c5ffb1953a44ad825172ade13bb59bee8d1f772d7`；EN `21ec3586c743b239bfaeeb4b683ad6fa27ce47270db5c1ee402a3df0f507705d`）；R2 兜底句随整行逐字未动（其「生产接线落地前」时间条件因本片接线自然到期，不改措辞）；附件 C 表头注记（CN `:310` / EN `:298`）未改；其余既有内容逐字守恒，仅 4 行行尾追加/后缀修正。
- 完整差异：`docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contracts.diff`（与磁盘 `git diff` 逐字节一致，`26,784 B`，无 BOM + LF）。

### 3.2 实现接线（②b + ② fix1–fix5）

| 发布点 | 独立门控 | 拒绝串（逐字不变） | 行为结论 |
|---|---|---|---|
| `RecordLaunchReceipt` | `launchIntentPublicationDurabilityLocked()` | `launch receipt publication` | launch-intent 门；c6slot 唯一预期变化之一 |
| `RecordLaunchIdentity` | `launchIdentityPublicationDurabilityLocked()` | `process identity publication` | launch-identity 门；无条目恒 unproven 恒拒 |
| `RecordTerminalIntent` | `terminalIntentPublicationDurabilityLocked()` | `terminal intent publication` | terminal-intent 门；c6slot 唯一预期变化之一 |
| `RecordTerminalClosure` | `terminalClosurePublicationDurabilityLocked()` | `terminal closure publication` | terminal-closure 门；无条目恒 unproven 恒拒 |

- 枚举与 resolver：五值闭集 = `request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`；旧常量 `RecordClassLaunch` / `RecordClassTerminal` 已删除，全仓 Go 代码零残留；`resolvePublicationDurability` 按 `(platform, premise, recordClass)` 三元组精确匹配、先判 `Counterexample` 再判三要件、三要件全真才 `proven`、禁止跨类外推、异类反例仅作用于匹配三元组不跨类否决。
- 兼容层 C1：旧字段 `launchPublicationDurability` / `terminalPublicationDurability` 注释显式收窄为 intent 门；新增 `launchIdentityPublicationDurability` / `terminalClosurePublicationDurability`；四个粒度导出访问器 + locked helper；旧聚合 `LaunchPublicationDurability()` / `TerminalPublicationDurability()` 持 `mu` 且 nil 安全、严格双门 AND（intent ∧ identity / intent ∧ closure）；生产门控全部走精确 `*Locked` helper，`RecordRequest` 快路径加锁前检查 + 加锁后重检，无持锁重入 / 死锁。
- c6slot 预建与降级：`prebuildReplaySlots` 起始将 R/C + `launch-intent` + `terminal-intent` 三门置 `unproven`；卷前提 P 满足且预建 / 重开核验成功时仅 lift 上述三门；卷前提不满足、未预建或重验失败保持 / 降回 `unproven`；`launch-identity` / `terminal-closure` 永不 lift、无联动。
- c6slot 证据三条目：`agent_runner_replay_store_c6_evidence.go` 固定顺序 `request-completion`（P134）→ `launch-intent`（P139）→ `terminal-intent`（P139），均 `{Platform:"windows", Premise:"", InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}`；P134 注释 needle 逐字保留；P139 注释含前提 P、净载荷 `632 B` / `2312 B`、槽总长 `648 B` / `2328 B`（`16 B` 槽头）、每类 25 轮、负对照 20/20、正对照 10/10、机制 5/5 + 5/5、corruption 0 / orphans 0、N=5 单格 95% 单侧上界约 45.1%、`NOT power loss`；`p139EvidenceBundlePath` 常量与 `TestP141C6EvidenceP139SourceTraceability` 限块追溯；P139 证据包仅引用、原包零改动、不重建；`launch-identity` / `terminal-closure` 无条目 ⇒ 恒 `unproven` 恒拒；默认 Windows 证据集空；Unix 五类 `proven`。
- Publisher 三门：

| 门 | 判定顺序 / 条件 | 结果 |
|---|---|---|
| pre-settlement | `TerminalIntent`（原串 `terminal publication`）→ `TerminalClosure`（新串 `terminal publication requires proven terminal closure publication durability`）→ R/C（原串 `terminal publication requires proven request/completion publication durability`） | 任一未证在写意图与结算前拒绝，零写 |
| 完整链无写重放 | `TerminalIntent` ∧ `TerminalClosure` ∧ R/C 全 `proven` 才调用幂等结算；否则 `Replayed=true` 不 `Settle` | 无写重放 |
| 不完整链恢复 | `TerminalIntent`（原串 `terminal recovery`）→ `TerminalClosure`（新串 `terminal recovery requires proven terminal closure publication durability`）→ 仅 C 未发布时 R/C（原串 `terminal recovery requires proven request/completion publication durability`）；C 已存在且绑定匹配时 R/C 未证仍可结算一次并补写 closure，但不得跳过 `terminal-closure` 门 | 绑定失配拒绝且不写账本 |

- 行为守恒矩阵：

| 构建 | `request-completion` | `launch-intent` | `terminal-intent` | `launch-identity` / `terminal-closure` |
|---|---|---|---|---|
| 默认 Windows（`windows && !c6slot`） | unproven（守恒） | unproven（守恒） | unproven（守恒） | unproven（守恒、恒拒） |
| c6slot Windows（`windows && c6slot`） | 守恒（prebuild + 卷前提 P 后 proven） | **unproven → proven（唯一预期变化之一）** | **unproven → proven（唯一预期变化之一）** | unproven（恒拒、不联动） |
| Unix（本地前提） | proven（守恒） | proven（守恒） | proven（守恒） | proven（守恒） |

- 完整链与恢复：完整链仅在终端两类与 R/C 均 `proven` 时调用幂等结算，否则无写重放；恢复要求 `terminal-intent` 与 `terminal-closure` 均 `proven`，仅 C 未发布时另要求 R/C `proven`；C 已存在且绑定匹配时 R/C 未证仍可结算一次并补写 closure，但不得跳过 `terminal-closure` 门；绑定失配拒绝且不写账本；两条新 closure 拒绝串逐字钉住。
- B7 改钉与新臂：`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows` 对 intent 两值仅断言 `other-premise` / `linux` unproven、对 identity/closure 三前提恒 unproven；`TestP134PublicationDurabilityWiringC6Slot` 断言 `len==3` 固定顺序、三类 `proven`、identity/closure `unproven`、other-premise / linux 五类全 `unproven`；`TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` 五值全 `unproven`；`TestP141DefaultWindowsPublicationPointsRefuseZeroWrites` 逐字断言四拒绝串并核零写入；新臂含 `TestP141C6SlotIntentGatesProvenIdentityClosureRefuse`、`TestP141C6LTIntentGatesProvenIdentityClosureRefuse`、`TestP141TerminalPublisherClosureUnprovenRefusesBeforeSettlement`、`TestP141TerminalPublisherCompleteChainReplayClosureUnprovenIsWriteFree`、`TestP141TerminalPublisherRecoveryClosureUnprovenRefusesWithoutSettlement`、`TestP141C6EvidenceP139SourceTraceability`；resolver 矩阵 28 例。
- Console 测试适配：仅 `internal/console/runtime_agent_e2e_test.go` 与 `internal/console/p83_security_findings_test.go` 两测试文件改动（零生产改动）；互补 Go build tags `agentRunnerP141C6SlotBuild`（`agent_runner_p141_buildflag_c6slot_test.go` / `agent_runner_p141_buildflag_other_test.go`）先于通用 `proven` 跳过判断分派身份拒绝臂；默认 Windows 零 spawn 守恒；c6slot 断言双哨兵 `ErrAgentRunnerLaunchIdentityUnproven` + `ErrAgentRunnerReplayStoreDurabilityUnproven`、进程回收、单 intent 未重发、无 identity/C/T/closure、重入经 `chain.ErrInvalidState` + `FAILED` 拒绝且字节不变；撤权用例两构建均实跑；`TestAgentRunnerAssemblyFullChain` 在 Windows 双构建按预期 SKIP。
- 行为守恒结论：默认 Windows 五类恒 `unproven`、四发布点拒绝串逐字不变、零 spawn；c6slot 仅 R/C + `launch-intent` + `terminal-intent` 在 `(windows, "")` 卷前提 P + 预建成功后 `proven`，`launch-identity` / `terminal-closure` 恒 `unproven` 不联动；Unix 五类 `proven`；无 S-G1 / S-G8 解锁宣称、无平台等级升级宣称、不宣称 identity/closure proven；P135 提升腿维持阻断；`P134` / `P139` / `P140` 冻结件零 diff；`tools/gates/**` 判据本体、准则 v1.99、门表、schemas、fixtures（157）零改动。

### 3.3 文档同步与登记

- `docs/ADR_REGISTER{,_EN}.md`：ADR-067（本片立项 + 停点 1 裁定 a–e；硬边界；② 临时升级条款截至本轮未触发；ADR max 66→67）。
- `docs/t027/REMAINING_SLICES{,_EN}.md`：P141 段状态行改 ✅ 已完成 + 完成记录（2026-12-26）定稿（⑧a/⑧b 报告定稿、⑨ 全量复验三作用域 `TOTAL_FAIL=0` 与 `SELFTEST 849/849`、GLM batch3 全 PASS；停于 ⑩ 报授权不提交）。
- `docs/DEV_PLAN{,_EN}.md`：P1.9 的 P141 条目 `- [x]` + 完成态描述（枚举五值 / 独立门控 / c6slot 三条目 / 契约 `+2/-2` 对称 / publisher 三门 / P139 引用 / 行为守恒 / B7 改钉；停点 1 已裁定 a–e；已完成、停于 ⑩ 报授权）。
- 报告对 `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md`：⑧a/⑧b 报告对定稿（⑧b 定稿回填 + artifacts 重写）。
- 证据包 `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`：最终 75 件（payload 73 + `MANIFEST.md` / `SHA256SUMS.txt` 2）：`00-briefing.md`、`input-list.md`、`freedom-list.md`、`00-step0/` 5 件、`01-plan/01-proposal-r1.md`、`02-stop1/` 2 件、`02-contract/` 2 件、`03-verify/` 2 件、`04-reviews/` 14 件、`05-gates/` 14 件日志、`06-dispatch-receipts/` 27 件回执（含 `06-glm-batch3.json`、`08-docs-a.json`、`08-docs-b.json`）、`06-glm/batch1–3` 3 件；`MANIFEST.md` / `SHA256SUMS.txt` 自洽（G8-a / G8-b PASS）。
- `tools/gates/cjk-newwords.txt`：未改（白名单 65 未扩；G4b 预检与 ⑨ 最终复验 `unknown=[]`，见 §9）。

### 3.4 显式零改动清单

- 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99 未升版）；门表 `docs/validation/s1-exit{,_EN}.md`（不宣称 S-G1 / S-G8 解锁）。
- `schemas/` 与 fixtures（157，零改动）；`tools/gates/**` 判据本体；`tools/gates/cjk-newwords.txt`（零改动）。
- v118 及更早快照；P125–P140 报告对与证据包（冻结不追改；含 P136 rig、P139 证据、P140 证据）；P134 证据包；P136/P139 native rig 零 diff（仅 `p136native` / `p139native` 标签编译核对通过，未运行 live rig）。
- README / INSTALLATION / OPERATIONS、`DOCUMENTATION_PLAN{,_EN}.md`、`S1_SUPPORT_MATRIX{,_EN}.md`、`S1_RELEASE_NOTES{,_EN}.md`、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`（工作集只读复用）、`.github`。

## 4 执行流水线

- 步骤链：0 → ① 实现方案书（含契约修订草案全文）→ 停点 1（用户裁定）→ ②a 耦合契约修订（`prfrail-implementer` + Flash）→ 门 A1（③a1 + ⑤r1 + ⑥r1 仅审契约 diff；三审无未闭合 Medium+ 即放行）→ ②b 接线（adapters 接线路径 21 个）→ 门 A2（③a2 → ⑤r2 → ⑥r2 → 盲审 → ⑦ Sol r1–r5 + Neon 交叉同环）→ ② fix1–fix5 整改 → ⑧a（报告对初稿）→ ⑨（全量复验全绿）→ ⑧b（报告对定稿 + artifacts 重写）→ ⑧c（收尾已执行）→ ⑩（停于 ⑩ 暂存不提交）。
- ② 必派：②a 契约、②b 接线、fix1–fix5 共 7 次均由 `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 执行；② 整改角色临时升级条款预授权但截至本轮未触发（不记 ADR 例外、不得作先例）。
- 审查链：③ 2 次、⑤ 2/2（用尽）、⑥ 3/3（用尽）、盲审 1（另计 +1）、⑦ Sol 高风险 1+4（用尽）、Neon Extra High 1 次同环、GLM batch1 / batch2 / batch3 均实派；全档无加轮。
- 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿含 Race 腿补真实测试）；探针 0；提升腿由用户执行，本片不代执行；⑨ 全量复验已完成（三作用域 `TOTAL_FAIL=0`、`SELFTEST 849/849`、日志 `05-gates/`）。
- 计量基线：R = 0、D = 0；探针 0；回执 `06-dispatch-receipts/` 27 件（含 `08-docs-b.json`）。

## 5 证据包与校验

- 证据根：`docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`；最终 75 件（payload 73 + `MANIFEST.md` / `SHA256SUMS.txt` 2）：`00-briefing.md`、`input-list.md`、`freedom-list.md`、`00-step0/` 5 件（基线摘要、三作用域与 SELFTEST 日志）、`01-plan/01-proposal-r1.md`、`02-stop1/` 2 件（候选与裁定）、`02-contract/` 2 件（修订记录与 `contracts.diff`）、`03-verify/` 2 件（③ a1 / a2 报告）、`04-reviews/` 14 件（⑤⑥盲审⑦ Sol r1–r5 / Neon / 输入件 / 差异）、`05-gates/` 14 件日志、`06-dispatch-receipts/` 27 件（OB-161 六字段，均含精确 `startedAt`）、`06-glm/batch1.md` / `batch2.md` / `batch3.md`；`MANIFEST.md` / `SHA256SUMS.txt` 自洽（G8-a / G8-b PASS）。
- 输入包：`04-reviews/contract-a1-input.md`（门 A1 只读材料）与 `04-reviews/07-input-changes.diff`（接线后完整差异快照）；全部输入只读，P134 / P139 / P140 冻结件未改，sessbridge 无改动。
- ⑥ sixstage 围栏：r1 / r2 两份正文与 `04-reviews/06-independent-scan-a1-r1.md` / `04-reviews/06-independent-scan-a2-r2.md` 去 BOM 后逐字节一致；⑥ r3（`04-reviews/06-independent-scan-a2-r3.md`）仅 Low 编码且已闭合，结构不含 Section A–E，仅在 §6 表格与 §7 引用，不放入 `sixstage` 围栏。
- 报告对与证据包校验：报告对定稿；`MANIFEST.md` / `SHA256SUMS.txt` 自洽（G8-a / G8-b PASS）；`05-gates/` 14 件日志齐备；本报告读数均来自 ⑨ 复验实得。
- 编码与回执：已落盘回执 27 件均含 OB-161 六字段与精确 `startedAt`；审查轮次发现的回执 / 报告 CRLF 违例（Sol r2/r3/r4/r5 回执、Sol r4 报告、Neon 回执、GLM batch2 回执、GLM batch3 回执、⑧a 回执）已由主控 / ⑧a 仅做行尾归一（内容逐字不变），全量编码扫描 0 违规（`05-gates/encoding-final.txt`）。

## 6 审查链

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① 实现方案书 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | 方案书完成（形态 A + C1 推荐；§3 门控重映射表；§4 三条证据条目；§8 修订草案全文；`DESIGN: DONE`） |
| ②a 契约修订 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | CN/EN 各 `+2/-2`；②a 初始哈希 CN `157e0337…` / EN `c12d31f5…`；②a 初始差异与守恒核对通过 |
| ③ a1 契约事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 正式结论 `TEST: DONE`（首行 `TEST: PASS WITH FINDINGS`）；Low 1（F-1）+ Info 3；Medium+ 0；不阻断门 A1 |
| ⑤ a1 r1 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS WITH FIXES`；Medium+ 0；Low 1（F-⑤1，与 ③ F-1 同型）+ Info 3 |
| ⑥ a1 r1 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: FINDINGS`；唯一 Low 与 ③ F-1 同型；正文确认不阻断门 A1 Medium+ 条件；逐字转录见下 |
| 门 A1 放行 | 主控 | — | 三审 Medium+ 均 0；Low F-1 接受落盘文本并在修订记录登记闭合；不触 ②a 回填、契约哈希不变；放行进入 ②b |
| ②b 接线 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | `internal/adapters/**` 接线路径 21 个改造（`+1136/-268`）；枚举五值、C1、门控、证据三条目、B7 改钉 |
| ③ a2 接线事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 正式结论 `TEST: DONE`（首行 `TEST: PASS WITH FINDINGS`）；Low 2（F-1 注释滞后 / F-2 可证伪性缺口）+ Info 1（F-3）；Medium+ 0 |
| ⑤ a2 r2 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS WITH FIXES`；Medium+ 0；Low 2（承接 ③ F-1/F-2）+ Info 3；额度 2/2 用尽 |
| ② fix1 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | ③ a2 F-1/F-2/F-3 整改：注释同步、可证伪性断言与聚合正例补强 |
| ⑥ a2 r2 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS`；Section B `(no findings)`；确认 fix1 F-1/F-2/F-3 闭合；逐字转录见下 |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1 | `BLIND REVIEW: PASS`；0 发现 |
| ⑦ 主读 r1 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: FINDINGS`；High 1（H-1）+ Medium 2（M-1/M-2）+ Low 3（L-1/L-2/L-3） |
| ② fix2 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | H-1 终局措辞后缀修正 + M-1（console 测试）/M-2（真 c6slot publisher 三臂）/L-1/L-2/L-3 整改 |
| ⑦ 主读 r2 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: FINDINGS`；H-1 / M-2 / L-1 / L-2 / L-3 CLOSED；M-1 OPEN（测试选臂仍可误过）；新增观察：两份回执 CRLF |
| ⑥ a2 r3 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: FINDINGS`；仅 Low P141-E1（两份回执 JSON CRLF）；Medium+ 0；H-1/M-1/M-2/L-1/L-2/L-3 PASS；额度 3/3 用尽 |
| ② fix3 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | M-1 整改：双哨兵 + 重入检查（仍待独立构建标签选臂） |
| ⑦ 主读 r3 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: FINDINGS`；M-1 OPEN（选臂仍依赖生产 L 耐久证据）；M-2 CLOSED；E-1 CLOSED；新增 E-2 回执 CRLF |
| ② fix4 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | M-1 整改：互补 Go build tags `agentRunnerP141C6SlotBuild` 独立选臂（先于通用 `proven` 跳过判断） |
| ⑦ 主读 r4 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: PASS`；M-1 CLOSED；E-2 CLOSED；新增 E-3（r4 回执 CRLF）；无新 High/Medium 回归 |
| ⑦ 交叉（Neon） | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`；Medium 2（N-1 编码 2 件 / N-2 测试空转）+ Low 1（N-3）+ Info 2（N-4/N-5）；生产代码 0 缺陷 |
| ② fix5 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | N-2（terminal/launch 未证重放测试恢复真前提）+ N-3（注释与精确访问器断言）整改 |
| ⑦ 主读 r5 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: FINDINGS`；N-1/N-2/N-3 CLOSED；N-4/N-5 Info 不改；新增 R5-1 Medium（r5 回执 CRLF）；无代码 Medium+；Sol 1+4 额度用尽 |
| 主控收尾（编码归一） | 主控 | — | Sol r5 回执 R5-1、Sol r4 报告 / Neon 回执 N-1、E-2/E-3 等回执行尾归一（内容不变）+ 全量编码扫描 0 违规；GLM batch2 自身回执 CRLF 归一 |
| GLM batch1 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH1: FINDINGS`（唯一发现为输入清单文件名笔误；枚举/门控/证据/B7 映射核对全 PASS） |
| GLM batch2 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | B7/证据/守恒全 PASS；唯一 FAIL 为其自身回执 `06-glm-batch2.json` CRLF（主控归一）；另 1 条 HEAD 既有 P134 路径注释观察（非本片改动） |
| GLM batch3 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | 全部 PASS（0 FAIL；G3-1/G3-2/G3-3 Info） |
| ⑧ 文档 | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2（⑧a / ⑧b） | ⑧a 报告对初稿；⑧b 定稿回填、台账 / DEV_PLAN 同步与 artifacts 重写 |

### ⑥ r1 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A
只读审查契约修订 diff、修订记录、停点裁定、CN/EN 原文及实际工作区差异；基线 `HEAD fd66f086`，未修改文件。

## Section B
Low | docs/CONTRACTS.md:257 ; docs/CONTRACTS_EN.md:251 | “维持既有回收纪律 / keeps the existing reclaim discipline” | 相对草案分别少“本节”/“of this section”；括号内回收纪律逐字保留、CN/EN 对称、语义不变，可接受为编辑性偏差，不阻断门 A1 的 Medium+ 条件。

## Section C
- 四处追加定位与既有字符核验：CN 257、263；EN 251、257；四行均 `prefixIntact=true`，其余行逐字一致。
- 两文件行数不变：CN 417/417，EN 409/409；numstat 均为 `+2/-2`。
- P140 五名闭集与 R2 兜底句：CN 245、EN 239 `same=true`；附件 C：CN 310、EN 298 `same=true`。
- EN 锚点逐字命中：`docs/CONTRACTS_EN.md:257`：`postflight acceptance is out of scope for this protocol.`。
- 追加句逐字符比对：CN 263 与 EN 257 完全等于草案；CN 257/EN 251 仅分别少“本节”/“of this section”，余文本相同。
- launch 侧独立门控、terminal 侧三门与结算 fail-closed 方向均落文，未与 P140 覆盖边界或 C6 框架矛盾；无悬空引用发现。
- 编码核验：CN/EN 均 BOM=true、doubleBOM=false、CR=0、末字节 LF；G4b `unknown=[]`、`TOTAL_FAIL=0`。
- 当前 SHA256：CN `157e0337…263d1`；EN `c12d31f5…892f`。
- 变更集：契约 diff 仅两份 CONTRACTS；其他六份跟踪修改均为 ADR/DEV/台账 P141；无准则、门表、schemas、fixtures、gates 判据、`internal/**` 或 sessbridge 改动。

## Section D
- 可推翻：追加位置、逐行前缀完整性、P140/R2/附件 C 守恒、EN 锚点、BOM+LF、numstat、句数等价、四处草案逐字差异、契约 diff 文件边界及启用后 fail-closed 方向均可由本扫描数据推翻。
- 不可推翻：②b 实装接线、运行时/并发行为、A2 全量测试、P135 提升腿状态及后续证据取证结论均不在本门 A1 扫描范围。

## Section E
- 未验证部分：②b 后生产解析器接线、测试和实际门控实现，以及门 A2 全量三审。
- 推翻本门结论的条件：发现未闭合 CRITICAL/HIGH/MEDIUM；P140 五名闭集或 R2/附件 C 任一变化；EN 锚点缺失；新增未知 CJK；契约外出现准则、门表、schemas、fixtures、gates 判据或代码改动。
- 当前 Low 为唯一独立发现；它不构成门 A1 Medium+ 阻断，可通过草案回填或修订记录登记闭合。

INDEPENDENT SCAN: FINDINGS
```

### ⑥ r2 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A

只读审查范围：提案 §2–§6、停点裁定、契约修订、③/⑤ 报告、`internal/adapters/**` 全量 diff、fix1 回执及当前源码。工作树有 21 个适配器文件改动，`+1171/-279`；未修改任何文件。

## Section B

(no findings)

## Section C

- 五枚闭集及 resolver 精确匹配：`internal/adapters/agent_runner_replay_store.go:48-125`，精确搜索无旧常量残留。
- C1 字段、strict AND 聚合与锁辅助：`agent_runner_replay_store.go:308-322`、`:451-583`。生产发布点使用粒度 locked helper，无持锁重入。
- c6slot 固定三条目：`agent_runner_replay_store_c6_evidence.go:73-107`；预建起始降级及 activate 三门：`agent_runner_replay_store_c6_enable.go:151-153`。
- 四发布点串逐字核对：`agent_runner_replay_store_launches.go:87`、`:205`；`agent_runner_replay_store_terminals.go:86`、`:206`。
- publisher 三门：`agent_runner_terminal_publisher.go:142-150`、完整链 `:276-279`、恢复 `:304-319`。
- 实测：c6slot 聚焦测试 `ok ... 1.822s`；default/publisher 聚焦测试 `ok ... 0.436s`；`gofmt -l`、`go vet ./...`、Linux `GOOS=linux go vet ./...`、`git diff --check` 均零输出。
- 契约 SHA256：CN `157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1`；EN `c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f`。
- 无文件删除、无冻结 P136/P139 rig diff、无准则、门表、schemas、fixtures、gates、console 或 sessbridge diff。

## Section D

- F-1 注释闭合：旧口径注释已同步为 three-class/identity-closure 口径。
- F-2 可证伪闭合：失败重验测试同时断言 R/C、两 intent 和两 identity/closure：`agent_runner_publication_durability_c6slot_windows_test.go:435-485`。删除 `agent_runner_replay_store_c6_enable.go:151-153` 中任一 intent 重置行，该测试应红。
- F-3 聚合正例闭合：已有直断言 launch/terminal 聚合在两子门均 proven 时为 proven：`agent_runner_replay_store_c6_lt_active_windows_test.go:79-83`。
- P136 精确改钉通过：`agent_runner_publication_durability_p136_windows_test.go:7-111`；P134 `len==3` 与跨类反例通过：`agent_runner_publication_durability_c6slot_windows_test.go:20-70`。

## Section E

- 未执行 P136/P139 native rig 真实运行，仅执行标签编译核对；若 live rig 暴露 identity/closure 或旧字段语义不一致，推翻 PASS。
- 未在当前 Windows 主机执行 Unix runtime；验证限于 Unix 源码与跨平台 vet；若 Unix 五字段 runtime 不为 proven，推翻 PASS。
- 未执行 publisher 与预建降级的并发 stress；若并发降级可在结算后留下 closure 缺口或可静默结算，推翻 PASS。

INDEPENDENT SCAN: PASS
```

> ⑥ r3（`04-reviews/06-independent-scan-a2-r3.md`）为仅含 Low P141-E1（回执 CRLF，已闭合）的扫描，结构不含 Section A–E，按 G7-f 不放入 `sixstage` 围栏，仅在本节表格与 §7 引用；⑥ r1 / r2 两份围栏内容与源文件去 BOM 后逐字节一致，末行即结论行。

## 7 发现与处置

| 编号 | 来源 | 级别 | 处置 |
|---|---|---|---|
| F-1 | ③ a1 | Low | 落盘文本相对 §8 草案少「本节」/「of this section」（`docs/CONTRACTS.md:257`、`docs/CONTRACTS_EN.md:251`）；主控接受落盘文本（避免不实段内指代，CN/EN 对称、语义等价）并在修订记录登记闭合，不阻断门 A1 |
| F-⑤1 | ⑤ a1 r1 | Low | 与 ③ F-1 同型（编辑性偏差）；随门 A1 登记闭合 |
| ⑥-L1 | ⑥ a1 r1 | Low | 与 ③ F-1 同型；正文确认不阻断门 A1；随登记闭合 |
| F-1 | ③ a2 | Low | 测试注释仍写「R/C only; launch/terminal stay unproven」；② fix1 同步注释为五类粒度口径，⑥ r2 F-1 CLOSED |
| F-2 | ③ a2 | Low | 预建失败重验降级 intent 两门缺可证伪断言；② fix1 在失败重验后补 R/C + 两 intent + identity/closure 断言，⑥ r2 F-2 CLOSED |
| F-3 | ③ a2 | Info | 旧聚合严格 AND 正例未直断言；② fix1 补正例断言，⑥ r2 F-3 CLOSED |
| F-1 | ⑤ a2 r2 | Low | 承接 ③ a2 F-1（注释滞后）；随 ② fix1 闭合 |
| F-2 | ⑤ a2 r2 | Low | 承接 ③ a2 F-2（可证伪性缺口）；随 ② fix1 闭合 |
| H-1 | ⑦ Sol r1 | High | 新增终局句把「R/C 未证」写成无条件拒绝，与停点 1 恢复规则及 `agent_runner_terminal_publisher_test.go:576` 不一致；② fix2 仅改 CN `:263` / EN `:257` 后缀并重算哈希（CN `31d7b59f…` / EN `d5f3a69b…`）；Sol r2 H-1 CLOSED，⑥ r3 H-1 PASS |
| M-1 | ⑦ Sol r1 | Medium | 旧 console 拒绝用例在 c6slot 进入 launcher、撤权用例被跳过；② fix2 → Sol r2 M-1 OPEN → ② fix3（双哨兵 + 重入）→ Sol r3 M-1 OPEN → ② fix4（互补 build tags `agentRunnerP141C6SlotBuild`）→ Sol r4 M-1 CLOSED |
| M-2 | ⑦ Sol r1 | Medium | 新终局 / 恢复反例缺真实 c6slot 预建路径；② fix2 新增 `agent_runner_terminal_publisher_p141_c6slot_windows_test.go` 三臂（新终局 / T-only / T+C；`beforeSettle` 硬化）；Sol r2 / r3 M-2 CLOSED |
| L-1 | ⑦ Sol r1 | Low | P139 注释混淆净载荷与槽总长、追溯测试未限块；② fix2 区分 `632/2312 B` 与 `648/2328 B` 并限块追溯；Sol r2 L-1 CLOSED |
| L-2 | ⑦ Sol r1 | Low | 注释中 `first three` / Unix resolver 与 store 措辞 / H-1-A 口径漂移；② fix2 三处注释同步；Sol r2 L-2 CLOSED |
| L-3 | ⑦ Sol r1 | Low | resolver 矩阵缺「异类反例不否决本类正证据」臂；② fix2 补臂；Sol r2 L-3 CLOSED |
| P141-E1 | ⑥ a2 r3 | Low | `06-independent-scan-a2-r3.json`、`07-final-review-sol-r2.json` 两份回执 CRLF；主控归一为无 BOM + LF；Sol r3 E-1 CLOSED |
| E-2 | ⑦ Sol r3 | Low | r3 派工回执 CRLF；主控归一；Sol r4 E-2 CLOSED |
| E-3 | ⑦ Sol r4 | Low | r4 派工回执 CRLF；主控归一；Sol r5 复扫闭合（仅余 R5-1） |
| N-1 | ⑦ Neon | Medium | `07-final-review-sol-r4.md` 无 BOM + CRLF、`07-cross-review-neon.json` CRLF（83 件中 2 件违规）；主控归一为 BOM + LF / 无 BOM + LF；Sol r5 N-1 CLOSED |
| N-2 | ⑦ Neon | Medium | `TestAgentRunnerReplayStoreTerminalUnprovenReplayOnly` 改钉误将 closure 字段置 unproven 而 intent 门仍 proven，断言空转；② fix5 同时降 `terminalPublicationDurability` 并恢复覆盖（launch 重放测试同步补强）；Sol r5 N-2 CLOSED |
| N-3 | ⑦ Neon | Low | c6slot 重开恢复测试注释漂移且预建失败分支未查精确 intent 访问器；② fix5 修正注释 + 补精确访问器断言；Sol r5 N-3 CLOSED |
| N-4 | ⑦ Neon | Info | EN 契约 `lifts neither ... nor ...` 修辞观察；契约哈希锁定、中英文义无歧义，不改，留后续切片顺手优化 |
| N-5 | ⑦ Neon | Info | 测试加固观察（c6slot build flag 统一 / len(launches) 收紧 / 并发协程并读 intent）；本片不改，记录 |
| R5-1 | ⑦ Sol r5 | Medium | r5 派工回执 CRLF，证据包全量编码门禁未过；主控仅做行尾归一 + 全量复扫 0 违规；无代码 Medium+ |
| G1-1 | GLM batch1 | Info | 输入核对清单文件名笔误（`agent_runner_replay_store_default_windows_test.go` 不存在，实际 `agent_runner_publication_durability_default_windows_test.go` 语义 PASS）；记录态，无代码改动 |
| G2-1 | GLM batch2 | 编码 FAIL | `06-dispatch-receipts/06-glm-batch2.json` 全文 CRLF（8 行）；主控仅做行尾归一并复扫；B7 / 证据 / 守恒核对全 PASS |
| G2-2 | GLM batch2 | Info | 证据源注释 P134 premise 路径少 `05-evidence/` 子目录（HEAD 既有文本，P141 未改动）；记录态，留后续纠偏轮 |
| ENC-1 | ⑧a | 编码 | `06-dispatch-receipts/08-docs-a.json` 为主控写入 CRLF；⑧a 仅做行尾归一（无 BOM + LF、JSON 值不变），全量编码复扫 0 违规 |
| G3-1 | GLM batch3 | Info | `artifacts` 围栏漏列 `06-glm-batch3.json` 与 3 件 `05-gates/` 日志（⑧a 围栏落盘后新增产物）；⑧b artifacts 重写已闭合 |
| G3-2 | GLM batch3 | Info | `06-dispatch-receipts/06-glm-batch3.json` 回执 CRLF（8 行）；主控仅做行尾归一并复扫 0 违规 |
| G3-3 | GLM batch3 | Info | `docs/ADR_REGISTER{,_EN}.md` EOF 无换行符（HEAD 先决状态，P141 仅 `+1/-0` 未改尾部）；无处置，留仓库级后续轮 |
| G7F-1 | ⑧b | 规范 | ⑥ r1 Section B 严重度标记大写 `LOW` 规范为 `Low`（仅大小写、内容逐字未变；满足 G7-f；归档件与围栏逐字节一致） |

- 残余开放风险（交后续片）：GLM batch3 已实派且全部 PASS（3 Info）；⑨ 全量复验全绿、⑧b 定稿完成、⑧c 收尾已执行（见 §10）；仍开放给后续片的风险 = `launch-identity` / `terminal-closure` 无各自证据恒 `unproven`、P135 提升腿维持阻断、N-4 / N-5 非阻断观察记录。

## 8 偏离 / 额度例外 / ⑨ 自检

1. 偏离：R = 0、D = 0；② fix1–fix5 均在原位整改；契约 H-1 修正逐处披露并重算哈希；回执行尾归一为机械合规、内容不变；无额度例外。
2. 额度例外：无；② 升级条款未触发（②a / ②b / fix1–fix5 均为 Flash）；Sol 1+4、⑥ 3/3、⑤ 2/2、Neon 1/1 均按配额用尽；全档无加轮。
3. ⑨ 自检：通过——`gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / 默认构建与 c6slot `go test` 全绿、npm contracts 4/4、`SELFTEST 849/849`、tree / index / ci `TOTAL_FAIL=0`、`G4b unknown=[]`、编码扫描 0 违规、报告对镜像 0 mismatch、证据包 `MANIFEST.md` / `SHA256SUMS.txt` 自洽（G8-a / G8-b PASS）；日志 `05-gates/`。
4. 行为守恒声明：默认 Windows 五类恒 `unproven`、四发布点拒绝串逐字不变、零 spawn；c6slot 仅 R/C + `launch-intent` + `terminal-intent`（`(windows, "")` 卷前提 P + 预建成功）proven，`launch-identity` / `terminal-closure` 恒 `unproven` 不联动；未预建 / 卷不符 / 重验失败降级；Unix 五类 `proven` 守恒。
5. P140 承接闭环：launch 侧 spawn / identity 耦合句与 terminal 侧 publisher 三门 / 结算不变式耦合句已按裁定落文；R2 兜底句时间条件到期但措辞逐字未改；B7 两件钉住测试按裁定改钉；「发布门维持独立门控」实现义务已落地（四发布点独立门控）。
6. P79 型安全评审：不触发（未改身份认证 / 秘密 / 信任锚 / 权限边界定义；停点 1 未裁触及安全信任边界；③⑤⑥盲审⑦ 未报安全信任边界）。
7. 冻结件零改动：P136 / P139 冻结 rig 零 diff（`p136native` / `p139native` 仅标签编译核对通过，未运行 live rig）；P134 / P139 / P140 报告对与证据包零 diff；P139 证据包仅引用、原包零改动不重建；B7 两件改钉仅限裁定授权面。
8. 零越界声明：零准则（v1.99）/ 门表 / schemas / fixtures（157）/ `tools/gates/**` 判据本体改动；不宣称 S-G1 / S-G8 解锁、不宣称 Windows 平台等级升级、不宣称 identity / closure proven；P135 提升腿维持阻断、本片不代执行；§7.5 挂账维持。
9. 报告对自检：CN/EN 行数、每行反引号数 / 竖线数 / 加粗数与行首结构逐行一致（镜像 0 mismatch）；编码 UTF-8 with BOM + LF；⑥ r1 / r2 `sixstage` 围栏与源文件去 BOM 后逐字节一致；⑧b：⑥ r1 Section B 严重度标记大写 `LOW` 规范为 `Low`（仅大小写、内容逐字未变；满足 G7-f；归档件与围栏逐字节一致）；`artifacts` 围栏列出全部 P141 改动 / 新增 repo 文件（条数与 `git status --porcelain -uall` 文件数一致）。
10. 最终状态：报告对定稿；台账 / DEV_PLAN 完成态同步已落盘；`MANIFEST.md` / `SHA256SUMS.txt` / `05-gates/` 14 件日志 / `06-glm/batch3.md` / `08-docs-b.json` 已生成；⑨ 全量复验全绿；⑧c 收尾已执行；停于 ⑩ 报授权不提交。
11. 审查成本与额度：⑧a/⑧b 未新增模型轮次（GLM batch3 为既定批量辅助）；全部审查轮次以 `06-dispatch-receipts/` 回执为准（27 件）。

## 9 门禁结果

| 项 | 判据 / 内容 | 读数（⑨ 实得） |
|---|---|---|
| 本地验证 | `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `go test -count=1 ./...` / `go test -count=1 -tags c6slot ./...`（实现类全量执行） | 全绿（exit 0；默认构建与 c6slot 构建全包 `ok`，每条 15 包 `ok`、6 个 `[no test files]`；日志 `05-gates/`） |
| gofmt | 仓库 Go 文件空输出 | exit 0、空输出；`05-gates/gofmt-final.txt` |
| go build | exit 0 | exit 0；`05-gates/build-final.txt` |
| go vet | exit 0 | exit 0；`05-gates/vet-final.txt` |
| linux vet | `GOOS=linux go vet ./...` exit 0（对向覆盖编译面） | exit 0；`05-gates/vet-linux-final.txt` |
| go test 默认构建 | exit 0，全包 `ok` | exit 0；15 包 `ok`、6 个 `[no test files]`（含 `internal/adapters 344.867s`、`internal/console 44.343s`）；`05-gates/test-default-all-final.txt` |
| go test c6slot | `go test -count=1 -tags c6slot ./...`（Windows 本机 c6slot 构建面）exit 0，全包 `ok` | exit 0；15 包 `ok`、6 个 `[no test files]`（含 `internal/adapters 427.482s`、`internal/console 52.164s`）；`05-gates/test-c6slot-all-final.txt` |
| npm contracts（157） | `node --test tools/contracts/contracts.test.js`（fixtures 157 未改） | tests 4 / pass 4 / fail 0（duration_ms 1662.9297）；`05-gates/contracts-final.txt` |
| gate selftest | `SELFTEST: PASS 849/849` 起（基线 849/849） | `SELFTEST: PASS 849/849`（exit 0）；`05-gates/selftest-final.txt` |
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4） | 三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=4，HEAD 干净 detached worktree）；日志 `00-step0/gate-baseline-{index,tree,ci}.txt` |
| tree 门禁 | 三作用域最终门禁（tree） | `TOTAL_FAIL=0`（三作用域；G3(a) 对称、G4a OK、G4b `unknown=[]`、G6-4 PASS、G7-a…G7-g PASS、G8-a/G8-b PASS、G9 PASS）；日志 `05-gates/gate-final-tree.txt` |
| index 门禁 | 三作用域最终门禁（index） | `TOTAL_FAIL=0`（三作用域；G3(a) 对称、G4a OK、G4b `unknown=[]`、G6-4 PASS、G7-a…G7-g PASS、G8-a/G8-b PASS、G9 PASS）；日志 `05-gates/gate-final-index.txt` |
| ci 门禁 | 三作用域最终门禁（ci） | `TOTAL_FAIL=0`（三作用域；G3(a) 对称、G4a OK、G4b `unknown=[]`、G6-4 PASS、G7-a…G7-g PASS、G8-a/G8-b PASS、G9 PASS）；日志 `05-gates/gate-final-ci.txt`；CI 双腿读数于授权推送后回填（§12） |
| 行为守恒钉住矩阵 | 默认 / c6slot / Unix 三构建 + B7 改钉 + identity/closure 恒拒 + publisher 三门 | 实际测试通过：默认四串零写入、c6slot 身份拒绝 / 回收 / 重入、publisher 真 c6slot 三臂、B7 改钉、P136 / P139 编译核对；三类 `proven` / `unproven` 守恒（见 §3.2） |
| 双语六形状 / numstat / G4b | 报告对镜像；契约与文档对 numstat 对称；`G4b unknown=[]`；编码 BOM + LF | 报告对镜像 0 mismatch、文档对 numstat 对称、`G4b unknown=[]`（白名单 65 未扩）、编码扫描 0 违规（scanned=104）；`05-gates/encoding-final.txt` |

- 注：表内读数为 ⑧b 按 ⑨ 复验日志回填的定稿读数（日志位于 `05-gates/`）；步骤 0 基线读数为已实测。

## 10 ⑧c 收尾

- ⑧c 收尾已执行：`git worktree remove --force tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/baseline-wt` + `git worktree prune`；已清除 `tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/` 整目录；保留 `tmp/P135-S2-REAL-DISPATCH-PILOT/` 与 `tmp/gates-cache/`；清理后二次回读确认 tmp 顶层仅 `.gitkeep`、`gates-cache`、`P135-S2-REAL-DISPATCH-PILOT/`，`git worktree list` 仅主工作树。

## 11 计量

- 探针 0；R = 0、D = 0；无额度例外；环境：Windows 本机、无 VM、无代理、无提升腿。
- 审查额度：① 1/2（1+1，余 1）· ② 7 次派单（②a + ②b + fix1–fix5；升级条款未触发）· ③ 2 · ⑤ 2/2（用尽）· ⑥ 3/3（用尽）· 盲审 1（另计 +1）· ⑦ Sol 5/5（高风险 1+4 用尽；r1 `FINAL REVIEW: FINDINGS` → r2 FINDINGS → r3 FINDINGS → r4 `FINAL REVIEW: PASS` → r5 FINDINGS [R5-1 回执 CRLF，无代码 Medium+]）· ⑦ Neon 1/1（`CROSS-REVIEW: FINDINGS`）· GLM batch1 / batch2 / batch3 均实派 · ⑧ 实派（a / b）。
- 派单回执：`06-dispatch-receipts/` 逐次落盘（OB-161 六字段；27 件，均含精确 `startedAt`；含 `08-docs-b.json`）。
- 提交授权：停于 ⑩ 报「N commit + N push」同轮授权（主提交 + §11.2 回填（如发生）+ 台账补记（如需），仅 origin SSH、绝不 gitee）；本片未执行提交与推送。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 2 commit + 2 push（主提交 + §11.2 回填）；主提交 push：`fd66f08..a1aa8be main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `a1aa8be`（`a1aa8bee545e2ac3c0408baaca0b27013742a622`；提交信息 `feat: wire five-class record durability gates and c6slot evidence (P141)`，暂存集 111 项）；§11.2 回填提交：`docs: P141 closeout backfill CI evidence (§11.2)`（docs-only；hash 与回填 CI run 见 ⑩ 终态回执） |
| CI run 号 | `51919547554`（head `a1aa8be`，https://github.com/larsonzh/prfrail/actions/runs/51919547554） |
| CI 结论 | **success**：Go ubuntu-latest / Go windows-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿 `GATE REPORT scope=ci changed=111`、`TOTAL_FAIL=0`；两腿 `SELFTEST: PASS 849/849`；包级 `ok` 证据：ubuntu `internal/adapters 18.563s`、windows `internal/adapters 114.442s`；ubuntu **Race 腿** success（6 包 `ok`：adapters 106.036s / chain 2.151s / console 27.881s / gates 5.189s / guard 4.556s / tickets 5.541s）；windows Race 与 Contract fixtures 腿 skipped 属预期 |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: P141 closeout backfill CI evidence (§11.2)`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实）；台账 P141 段：已补注（主提交 hash + CI run + 双腿读数）；DEV_PLAN：不适用；ADR：不适用 |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 实现方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（形态 A + C1 推荐；`DESIGN: DONE`） | `06-dispatch-receipts/01-design.json` |
| ②a 契约修订 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 契约 CN/EN 各 `+2/-2` 落盘（②a 初始哈希 CN `157e0337…` / EN `c12d31f5…`） | `06-dispatch-receipts/02a-contract.json` |
| ②b 接线 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | `internal/adapters/**` 接线路径 21 个 | `06-dispatch-receipts/02b-wiring.json` |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | ③ a2 F-1/F-2/F-3 整改闭合 | `06-dispatch-receipts/02b-fix1.json` |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r1 H-1 契约后缀修正 + M-1/M-2/L-1/L-2/L-3 整改 | `06-dispatch-receipts/02b-fix2.json` |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r2 M-1 整改（双哨兵 + 重入检查） | `06-dispatch-receipts/02b-fix3.json` |
| ② fix4 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r3 M-1 整改（互补 build tags 选臂） | `06-dispatch-receipts/02b-fix4.json` |
| ② fix5 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Neon N-2/N-3 整改（测试真前提 + 注释/断言） | `06-dispatch-receipts/02b-fix5.json` |
| ③ a1 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE`（首行 `TEST: PASS WITH FINDINGS`；Low 1 + Info 3） | `06-dispatch-receipts/03-verify-a1.json` |
| ⑤ a1 r1 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES`（Medium+ 0；Low 1 / Info 3） | `06-dispatch-receipts/05-pre-review-a1-r1.json` |
| ⑥ a1 r1 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（Low 同型；不阻断门 A1） | `06-dispatch-receipts/06-independent-scan-a1-r1.json` |
| ③ a2 接线事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE`（首行 `TEST: PASS WITH FINDINGS`；Low 2 + Info 1） | `06-dispatch-receipts/03-verify-a2.json` |
| ⑤ a2 r2 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES`（Medium+ 0；Low 2 / Info 3） | `06-dispatch-receipts/05-pre-review-a2-r2.json` |
| ⑥ a2 r2 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS`（0 发现；fix1 闭合确认） | `06-dispatch-receipts/06-independent-scan-a2-r2.json` |
| ⑥ a2 r3 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（Low P141-E1 编码；Medium+ 0） | `06-dispatch-receipts/06-independent-scan-a2-r3.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: PASS`（0 发现） | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS`（High 1 + Medium 2 + Low 3） | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS`（H-1/M-2/L 闭合；M-1 OPEN） | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ 主读 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS`（M-1 OPEN；M-2 CLOSED；E-1 CLOSED） | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ 主读 r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: PASS`（M-1 CLOSED；E-2 CLOSED；E-3 回执 CRLF） | `06-dispatch-receipts/07-final-review-sol-r4.json` |
| ⑦ 主读 r5 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS`（N-1/N-2/N-3 CLOSED；R5-1 回执 CRLF；无代码 Medium+） | `06-dispatch-receipts/07-final-review-sol-r5.json` |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（Medium 2 / Low 1 / Info 2） | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: FINDINGS`（唯一发现为输入文件名笔误） | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | B7 / 证据 / 守恒全 PASS；唯一 FAIL 为自身回执 CRLF（主控归一） | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | 全部 PASS（0 FAIL；G3-1/G3-2/G3-3 Info） | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a 报告对初稿完成；⑧b 定稿回填、台账 / DEV_PLAN 同步、artifacts 重写完成 | `06-dispatch-receipts/08-docs-a.json` / `06-dispatch-receipts/08-docs-b.json` |

> ⑩ 回执机械读取 transcript 并附 stdout 原文；本片停于 ⑩ 报授权（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生）+ 台账补记（如需），仅 origin SSH，绝不 gitee）。

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-briefing.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/baseline-summary.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contracts.diff	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/03-verify/tester-a1-report.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/03-verify/tester-a2-report.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/05-pre-review-a1-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/05-pre-review-a2-r2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/06-independent-scan-a1-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/06-independent-scan-a2-r2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/06-independent-scan-a2-r3.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r4.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r5.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-input-changes.diff	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/contract-a1-input.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/build-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/contracts-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/encoding-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/native-p136-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/native-p139-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/selftest-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/test-c6slot-all-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/vet-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02a-contract.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix4.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix5.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-wiring.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/03-verify-a1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/03-verify-a2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/05-pre-review-a1-r1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/05-pre-review-a2-r2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a1-r1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a2-r2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a2-r3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r4.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r5.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-glm/batch1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-glm/batch2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-glm/batch3.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/MANIFEST.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/SHA256SUMS.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/freedom-list.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/input-list.md	repo
docs/validation/p141-s2-lt-durability-class-granularity-wiring.md	repo
docs/validation/p141-s2-lt-durability-class-granularity-wiring_EN.md	repo
internal/adapters/agent_runner_launch_receipt_test.go	repo
internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_default_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_p136_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_windows_test.go	repo
internal/adapters/agent_runner_replay_dispatcher_test.go	repo
internal/adapters/agent_runner_replay_root_test.go	repo
internal/adapters/agent_runner_replay_store.go	repo
internal/adapters/agent_runner_replay_store_c6_enable.go	repo
internal/adapters/agent_runner_replay_store_c6_evidence.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_windows_test.go	repo
internal/adapters/agent_runner_replay_store_launches.go	repo
internal/adapters/agent_runner_replay_store_terminals.go	repo
internal/adapters/agent_runner_replay_store_terminals_test.go	repo
internal/adapters/agent_runner_replay_store_test.go	repo
internal/adapters/agent_runner_replay_store_unix.go	repo
internal/adapters/agent_runner_replay_store_windows.go	repo
internal/adapters/agent_runner_terminal_publisher.go	repo
internal/adapters/agent_runner_terminal_publisher_p141_c6slot_windows_test.go	repo
internal/adapters/agent_runner_terminal_publisher_test.go	repo
internal/console/agent_runner_p141_buildflag_c6slot_test.go	repo
internal/console/agent_runner_p141_buildflag_other_test.go	repo
internal/console/p83_security_findings_test.go	repo
internal/console/runtime_agent_e2e_test.go	repo
```

> 本稿为 ⑧b 定稿；artifacts 由主控按最终清单机械重写；本轮未执行提交与推送。
