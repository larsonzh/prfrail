# P139《L/T 槽耐久证据方案书》（停点 1 供裁定）

> 口径：全案 `file:line` 仅定位提示、磁盘为准；本片只取证、零契约/准则/门表改动；`slot` 行号锚 = `agent_runner_replay_store_c6_windows.go`。

## A. 结论摘要 + 推荐

在 P137 修订后 CONTRACTS（C6 判定路径 + 附件 C 五切点允许集 + 三要件）下，为 L/T（launch-intent/terminal-intent）两记录类各自独立生产 50 轮（5 切点 × N=5 × 2 类）真实子进程 kill 证据：复用 P134/P136 装置先例（`tools/p139-rig/` + `agent_runner_native_p139_windows_test.go`，`//go:build p139native && windows && c6slot`），**生产接缝零新增**（复用 `replayStorePublishStage` 既有测试接缝；`slotFlushFn`/`slotHeaderWriteFn` 仅降级臂）；独立复算器逐轮复算允许集 + 区分力门（负 20/20 丢失、正 10/10 存活）+ 机制证据（stage 轨迹证 `payloadLen 0→len` 与 flush #2）。**推荐一句话：按 P134 形态取证、断电恢复不覆盖、解析器接线列为停报点**——因 `RecordClassLaunch/Terminal` 枚举覆盖 intent+identity/closure，直接增填两条证据会连带放开未覆盖记录类（见 H），推荐「仅取证、暂不接线或窄化门控」交用户裁定。

## B. 前提 P 与场景矩阵

前提 P（每记录类独立，冻结入 `premise.json`）：Windows 本机 + 本地 NTFS 固定卷（复用 `p134_volume_premise_windows.go` 卷探针口径）+ `windows && c6slot` 构建且 `PrebuildReplaySlots` 四槽激活 + 注入 = 真实子进程 kill（`os.Process.Kill`=TerminateProcess，页缓存保留，**非断电**）+ 记录级实测载荷 + 单主机 + 探针 0 + 无 VM/代理。载荷尺寸**本片实测冻结**（P136 字面 629B/2300B 为 plain-link 路径，不得沿用；须按槽路径实测 `launchIntentPayloadBytes`/`terminalIntentPayloadBytes` 入 premise）。

矩阵（各自独立、禁止跨类混算；`dispatched-unknown`=单槽头已提交 payloadLen>0，`absent`=未提交/空槽，不与 replay-store 级 `unknown-block` 混同）：

| 切点 | L 槽 25 轮 | T 槽 25 轮 | 允许集（附件 C 进程 kill 列） |
|---|---|---|---|
| slot-created | N=5 | N=5 | {absent} |
| slot-written | N=5 | N=5 | {absent}（中间态冻结为 absent 不判 corruption） |
| slot-data-synced | N=5 | N=5 | {absent} |
| slot-header-written | N=5 | N=5 | {dispatched-unknown}（观察/机制格，不作正负对照） |
| slot-header-synced | N=5 | N=5 | {dispatched-unknown}（正对照） |

总 50 轮；corruption 不在允许集一律 fail-closed；同轮先定场景再选表（本片恒选进程 kill 列）。payload 口径 = 每类固定模板（requestId/runId 绑定）+ 逐轮实测字节 + SHA256 随包。

**断电恢复覆盖取舍**：① **不覆盖（推荐）**——与 P134/P136 边界一致、成本 0，kill 证据绝不读作断电安全，结论句式强制禁止；② **仅模型模拟（可选降级臂）**——helper 内用 `slotFlushFn`/`slotHeaderWriteFn` 跳过头提交/flush #2 按断电允许集列复算，语义边界 = 机制步骤消减模拟、非真实页缓存丢失、不产断电主张，有误读风险须逐句标注，成本低；③ **物理/受控断电**——需物理硬件或受控电源，越出本机无 VM 环境与本片边界，不推荐、不立项，登记为后续独立片候选。

## C. 装置形态与落点

- **落点推荐 `tools/p139-rig/`**（P134/P136 先例）：`harnesses/` 现为 c/generic/go 适配器演示脚手架，不承载证据装置。四件 PS 脚本（`Invoke-P139Matrix.ps1`/`Get-P139Verdict.ps1`/`New-P139Evidence.ps1`/`Test-P139Rig.ps1`，PS5.1/pwsh7 双 shell）+ Go 驱动 `internal/adapters/agent_runner_native_p139_windows_test.go`（P134 `p134native` 先例）。
- **子进程 helper** = `go test` 自身（`-test.run=^TestP139NativeDurabilityHelper$`）；环境变量前缀 `PROOFRAIL_P139_`（CLASS=L|T/STAGE/ROOT/MARKER/ROUND/ROUNDS/OUT）。helper：真实构造 store → `PrebuildReplaySlots`（四槽）→ 测试二进制内直接置 `launch/terminalPublicationDurability=Proven`（p136 native `:923/:925`、`c6LTProvenStore :64/:65` 先例——被测面 = 槽发布机制，非生产门禁）→ 装 `replayStorePublishStageHook` 累积轨迹 → 经真实 `publishReplayLTNoReplace` 发布 → 到目标 stage 写 marker（含完整轨迹 + pid + round + cut）后阻塞待 kill。父进程轮询 marker → `Process.Kill()` → 重开 store（预建核验）+ `readReplaySlot`/`readLaunchIntentLocked` 分类 → 写 `round.json`。
- **marker/journal/证据包**：`rounds/<id>/round.json`（plan/cut/reconcile + marker 副本 + 重开分类）；`journal.jsonl`（round/class/stage/cut 时刻/marker 摘要/退出证据）；`premise.json`、`matrix/{plan,cut,reconcile,verdict}.json`（verdict 必须可由 rounds+journal 复算）；包 = `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` + `MANIFEST`+`SHA256SUMS` 同轮。
- **不污染 P136**：新目录、新环境变量前缀、p136native 测试零改动（M-1 维持）、P136 rig/冻结证据零 diff（⑨ 断言）。**零新增生产接缝**：只用既有 `replayStorePublishStage`；私有接缝仅降级臂、生产恒 nil 断言不变。

## D. 允许集逐轮复算器

`Get-P139Verdict.ps1` 独立复算（Go 生成、PS 复算、不同语言，禁「读 verdict 自证」）：按 class 隔离（L/T 各自计划/复算，跨类即拒）；corruption 一律 fail-closed（全局 fail，非允许集内）；无真孤儿口径 = 槽 payloadLen>0 但 payload 不可严格解码 ⇒ corruption、重开 `State` 与 `inspectReplaySlot` 分类一致、prebuild-set 重开核验通过；轮次/journal 交叉绑定（roundId ∈ journal 且摘要一致、marker pid == round 记录 pid（M1 口径）、cut ∈ 五切点闭集）；无效轮/越集（观测态 ∉ 允许集）/缺失轨迹/计数不符（≠50）一律拒绝。自检与变异/负测清单（`Test-P139Rig.ps1`，P134 checks=75 形态）：缺轮记录拒、空 verdict 拒、pid 不绑定拒、rounds 越界拒、越集分类拒、轨迹篡改（删 `slot-header-synced`）拒、journal/round 摘要失配拒、双 shell 同判。

## E. 区分力门

同装置（同一 rig/host/store 构造路径）、同写入器（`writeReplaySlotNoReplace`）、同记录级载荷。**负对照** = 头提交前 {slot-written, slot-data-synced} × 2 类 × 5 = **20 轮**，必须全部 absent（≥1 丢失且全丢失；同时钉住「中间态冻结为 absent 不判 corruption」）；**正对照** = slot-header-synced × 2 类 × 5 = **10 轮**，必须全部 dispatched-unknown。判定式：负 20/20 ∧ 正 10/10 ⇒ 门成立，否则**全片封顶 unresolved**。slot-created（未写 payload 的平凡 absent）与 slot-header-written（kill 下与 synced 格观察等价，机制证据只由轨迹给出）不入门。门按记录类独立成立（L 门/T 门），不改变逐格允许集判定。

## F. 机制证据

机制 = 头标志提交（payloadLen 0→len）+ 头 flush #2。`writeReplaySlotNoReplace` 顺序 = created→written→data-synced→**header-written（头提交后报告）**→**header-synced（flush #2 返回后报告）**→unlocked，stage 经既有 `replayStorePublishStage` 在每步骤**完成后**报告，helper 于目标 stage 报告后写 marker 再阻塞 ⇒ 轨迹含 `slot-header-written` 即证明头提交已执行、含 `slot-header-synced` 即证明 flush #2 已返回，二者由 hook 时序区分。机制证据**只由轨迹给出**，绝不读 kill 后最终状态（两决定格最终态同为 dispatched-unknown；kill 非断电）。可选降级/变异臂（默认不做）：`slotFlushFn` 跳 flush #2 ⇒ 该臂存活轮轨迹缺 `header-synced` ⇒ 不得兑现机制证据（verdict 保持 unresolved），仅证明「机制证据在把关」，不产新主张；风险 = 接缝替换须在 helper 进程内、影响面受控。

## G. 三要件汇总与判定

| 要件 | L 槽读数要求 | T 槽读数要求 |
|---|---|---|
| (a) 注入/对照 | 25 轮全落允许集 ok=25 void=0、包可复算、无真孤儿、prebuild 重开一致 | 同左 25 轮 |
| (b) 区分力门 | 负 10/10 absent ∧ 正 5/5 dispatched-unknown | 同左 |
| (c) 机制证据 | header-written×5 + header-synced×5 轨迹完整命中 | 同左 |

判定（每（平台×前提×记录类）独立）：**proven** = (a)∧(b)∧(c)∧无可归属反例，句式限「该前提下、该装置与统计分辨率内未观测到反例，且机制确已执行，且装置具备区分力」；**unresolved** = 任一要件缺失（只表未建立主张，不读作不耐久/证伪）；**disproven** = 可归属反例（阶段命中且机制确已执行仍丢失）。禁止：以未观测丢失/单轮成功兑现 proven；「永久/长期/断电安全/跨前提普遍」句式。三要件任一缺失即 unresolved 收口、解析器零改动（P136 机制 D 先例）。

## H. 解析器接线形态与达标口径

达标且用户裁定后：`agent_runner_replay_store_c6_evidence.go` 增填 `{windows,"",RecordClassLaunch}` 与 `{windows,"",RecordClassTerminal}` 两条（三要件 true、Counterexample false）；resolver 本体零改动；默认构建恒空集恒 unproven；B7 钉住测试（`agent_runner_publication_durability_{c6slot,default,p136}_windows_test.go`）随证据集同步分档，反外推守恒（linux/其它前提恒 unproven）。

**必须核对的覆盖边界冲突（磁盘已证）**：`RecordClassLaunch` 覆盖 launch-intent **与 process-identity**、`RecordClassTerminal` 覆盖 terminal-intent **与 terminal-closure**（`agent_runner_replay_store.go :53/:55` 注释）；`RecordLaunchIdentity`（`launches.go :205`）与 `RecordTerminalClosure`（`terminals.go :206`）与 intent 共用 `Launch/TerminalPublicationDurability` 同一门禁，后者经 `windows.go :18/:24` → `PublicationDurabilityFor(GOOS,"",RecordClassLaunch/Terminal)`；identity/closure 发布走 `writeReplayRecordNoReplace` 普通路径、禁迁槽（P137 裁定 1）。⇒ **直接增填两条证据会连带放开 identity/closure = 释放未覆盖记录类 = 与 CONTRACTS 记录类覆盖边界句冲突**。处置选项（停报点，不代裁）：
1. **仅取证、暂不接线/转协议片（推荐首选）**：收口 = 达标证据包 + honest 口径，解析器零改动；记录类粒度问题转协议片。
2. **接线 + 窄化门控（需用户裁定）**：identity/closure 门禁改独立耐久函数（恒 unproven 待各自取证），intent 用新证据——改动面越出「增填两条」（launches/terminals 门控点 + 分派函数 + 钉住测试），触生产判定面须 ⑤⑥⑦ 深审。
3. **转协议片先行**：修订覆盖边界句/enum 粒度再接线——本片不可为（零契约改动硬边界）。

## I. 提升腿解除口径

仅在三要件达标且用户裁定后解除该平台该前提的 P135 阻断（`RecordLaunchReceipt` 放行、launch-intent 可发布并允许 spawn、终局发布可于结算前）；提升腿由用户重跑、本片不代执行；不宣称 S-G1/S-G8 解锁、门表零改动（s1-exit SHA256 基线复算）。

## J. P138 交接残余处置

- **F-4**（L/T 激活态并发碰撞环 + publisher 端到端专测缺口）：③ 环节补测——并发 `RecordLaunchReceipt`/`RecordTerminalIntent` 同槽竞争唯一赢家、败者 conflict/convergence 收敛；terminal publisher 端到端链（intent→closure，seam 驱动，如实标注）。
- **L-1**（`c6RunCommitWindowReadRace` 失败/超时路径协程回收）：② 实现时对齐 fix7.1 同构——失败/超时分支 `close(proceed)` 后等 `writeDone`/`readDone` 回收再复位 `slotFlushFn`，确定性复核闭合。
- **L-3**（`p83_security_findings_test.go` skip 解除后预建空 L 槽）：接线裁定前不解除 skip；若裁定接线，按裁定把 `launches` 目录断言改为兼容预建空 L 槽（16B 头 payloadLen 0）；未裁定不动该文件。
- **M-2**（旧 prebuild-set 跨版本重开 fail-closed、不升 schemaVersion）：零改动维持；⑨ 与 `TestC6PrebuildSetRecordFieldsAreExact`（7 键）+ 缺 L/T 槽 corruption 断言回归确认。

## K. 测试与验证矩阵

- 新增：`internal/adapters/agent_runner_native_p139_windows_test.go`（p139native+c6slot；helper+矩阵+验证器钉针）；`tools/p139-rig/` 四脚本；证据包；报告对 `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md`；台账/DEV_PLAN P1.9。
- 修改（仅达标裁定后）：`agent_runner_replay_store_c6_evidence.go` 两条；B7 三档钉住测试同步；`c6_lt_windows_test.go`（L-1）；`p83_security_findings_test.go`（按裁定）。
- 本地：`-tags "p139native c6slot"` 矩阵跑；c6slot 全包（`-timeout 30m` 口径）；默认全量 `go test -count=1 ./...`；`-tags "p136native c6slot" -run TestP136` 不回归；gofmt/build/vet/`GOOS=linux go vet`（默认+c6slot）；npm contracts 157。CI：ubuntu 腿补真实测试、p139native 不进 CI（A7/P134 先例）、推送后观察 Race 腿；默认与 c6slot 双构建；B7 反外推断言（默认构建 L/T 恒 unproven）。探针 0、无 VM/代理。

## L. 风险与开放问题

- **Critical**：H 节 identity/closure 连带放开（接线即契约冲突）——按 H 处置，不得沉默接线。
- **High**：统计分辨率（N=5 单侧上界，0 丢失 ⇒ 句式必带「该装置与统计分辨率内」）；证据包自证（Go/PS 双语言 + SHA256SUMS 由 ⑨ 独立复算；整体重写只能靠外部锚点如实声明，B3b 教训）。
- **Medium**：kill 时序竞态（marker 后 kill 前窗口 ⇒ 超时无 marker 该轮作废重跑，轨迹可核阶段）；跨平台（linux 仅 vet/CI 编译面，Windows 原语不外推）；测试时长（≈P134/P136 量级，10 分钟超时风险 ⇒ `-timeout 30m`）。
- **Low**：L/T 载荷与 P136 字面差异（实测冻结）；hook 阻塞窗口时长（P134 5min 先例）；编码门禁（.md/.ps1 BOM+LF、.json 无 BOM）；p83 skip 口径时点。

## M. 停点 1 五项候选（推荐 + 风险，不代裁）

| 项 | 推荐 | 风险 |
|---|---|---|
| a 方案书 | 本方案 + ⑦ 锁定复核照录（Sol Max 1+4 + Neon 交叉 1，起跑已授权不重开） | 深水轮已获同轮授权 |
| b 双语守恒 | 报告对镜像 + numstat 对称 + G4b/G6-4 规避 + cjk unknown 停报 | 低 |
| c 波及面 | §N 全清单 + 零 CONTRACTS 声明 + ADR-065 仅按需（② 升级/停点偏离） | 低 |
| d 环境 | Windows 本机 kill 矩阵、无提升腿、探针 0、提升腿用户执行 | 低 |
| e 轮次 | ⑦ 锁定；② 必派（升级仅预授权触发）；GLM ×3 建议实派（矩阵/双语核对，P136/P137 先例）；盲审必抽 1 | 低 |

## N. 零改动清单

CONTRACTS{,_EN}（P137 已修订，本片按既有契约取证）；准则 v1.99；门表 s1-exit{,_EN}；schemas；fixtures（157）；`tools/gates/**`；`tools/p136-rig/` 与 P136 冻结证据包；P125–P138 报告对与证据包（冻结不追改）；v117 及更早快照；sessbridge；`tmp/P135-S2-REAL-DISPATCH-PILOT/`（工作集只读）；README/INSTALLATION/OPERATIONS/ARCHITECTURE/SECURITY/DOCUMENTATION_PLAN（连带波及即停报）。

DESIGN: DONE
