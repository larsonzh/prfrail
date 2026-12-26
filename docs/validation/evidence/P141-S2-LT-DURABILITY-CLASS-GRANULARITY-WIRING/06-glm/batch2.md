# P141 GLM 批量辅助核对 batch2

## 逐项核对表

### 项 1：B7 改钉精确性 — PASS

**1a. `internal/adapters/agent_runner_publication_durability_p136_windows_test.go`**（123 行）
- intent 两类负面断言仅 `("windows","other-premise")` 与 `("linux","local-unix-filesystem")`：L46–53 两个循环体；`("windows","")` 不在本文件 intent 负面断言（文件头注释 L12–17 明确声明 proven 臂钉在 c6slot 文件）— PASS
- `launch-identity`/`terminal-closure` 三前提恒 unproven：L27–37（`("windows","")`、`("windows","other-premise")`、`("linux","local-unix-filesystem")` 各 3 处 `!= PublishDurabilityUnproven` Fatalf）— PASS
- store 级反外推（R/C proven seam 不泄漏四类）：L101–117；旧聚合 AND 负臂（intent seam 后 `LaunchPublicationDurability()`/`TerminalPublicationDurability()` 仍 unproven）：L119–131 — PASS
- 无删除/放宽：`git diff fd66f08` 删除行全部为旧聚合类名（`RecordClassLaunch/RecordClassTerminal`）与 len==1 旧口径断言，被五值枚举等价或更强断言替换；文件头注释 L4–5 声明「P141 re-pinned … precise re-pin, no over-claiming」— PASS

**1b. `agent_runner_publication_durability_c6slot_windows_test.go`**（640 行）
- 证据集 `len==3` 固定顺序：L18–40（逐 index 断言 `RecordClassRequestCompletion/LaunchIntent/TerminalIntent` 三元组，`Platform:"windows", Premise:""`）— PASS
- `(windows,"")` 三类 proven：L41–49 — PASS
- identity/closure 恒 unproven：L50–58；other-premise/linux 五类全 unproven（跨类不外推）：L59–75 — PASS
- P141 新增正例：prebuild 后 intent 两门 proven（`TestP134C6SlotStoreDurabilityAndFirstDispatch` L120–126）；`RecordLaunchReceipt`/`RecordTerminalIntent` proven 发布（`TestP141C6SlotIntentGatesProvenIdentityClosureRefuse` L550–614，函数定位 L550）— PASS
- identity/closure 恒拒：L575–581（`process identity publication` 精确串+零写 L583–585）、L600–606（`terminal closure publication` 精确串+零写 L608–610）— PASS
- 降级/重验断言：prebuild 失败（L183 `TestP134C6SlotDurabilityStaysUnprovenWhenPrebuildFails`）、重开验证 lift（L255 `…ActivatedOnReopenVerification`）、卷前提不符（L354 `…StaysUnprovenOnPremisePVolumeMismatch`，prebuild 成功但 `slotsActive=true` 下全类 unproven）、重验失败降级 + race（L440 `…ReadsAndDowngradesAreLocked`）— PASS
- 追溯测试位置与 needles：`TestP134C6EvidenceSourceTraceability` L513（c6slot 块内，13 项 needle：`//go:build windows && c6slot`/bundlePath/`Premise P`/`Windows host`/`NTFS`/`process kill`/`page cache`/`~1 KiB`/`N=5`/`NOT power loss`/`PrebuildReplaySlots`/`launch and terminal`/`NOT covered` 全在证据源中命中）；`TestP141C6EvidenceP139SourceTraceability` L596（c6slot 块内，且 L606–617 将 needle 断言 scoped 到 P139 block，防跨块补偿）— PASS
- 无删除/放宽：删除行为旧 len==1 口径与旧聚合断言，替换为 3 条目五类矩阵 + P141 新增测试 — PASS

**1c. `agent_runner_publication_durability_default_windows_test.go`**（127 行，tag `windows && !c6slot` L1）
- 证据集空 + 五类全 unproven：L17–33（`len != 0` Fatalf + 五类 `windows,""`/`linux` 双断言）— PASS
- `RecordRequest` 拒绝 + 零文件：L67–88 — PASS
- 四发布点精确拒绝串与零写入（`TestP141DefaultWindowsPublicationPointsRefuseZeroWrites` L93–127）：`launch receipt publication`/`process identity publication`/`terminal intent publication`/`terminal closure publication` — PASS
- 与 HEAD 逐字一致：生产侧当前 `agent_runner_replay_store_launches.go:88/206`、`agent_runner_replay_store_terminals.go:87/207` 四串与 `git show fd66f08:` 同文件对应串完全相同（`fmt.Errorf("%w: launch receipt publication", ErrAgentRunnerReplayStoreDurabilityUnproven)` 等）；P141 仅把门控条件从 `LaunchPublicationDurability()` 换为 `launchIntentPublicationDurabilityLocked()` 等细粒度访问器，串未动 — PASS

**1d. `agent_runner_publication_durability_windows_test.go`**（165 行，tag `windows`）
- 缺失三要件：L34–36（missing injection/discriminating/mechanism 3 条）— PASS
- 同类反例压过正证据：L37（attributable counterexample）、L51–52（counterexample overrides launch-intent/terminal-intent）— PASS
- 异类反例不否决本类：L53–54（terminal-intent / request-completion counterexample 不 veto launch-intent proven）— PASS
- 跨类不继承：L38–50（12 条「does not cover」用例）— PASS
- 跨前提/跨平台：L55–56（other premise / other platform）— PASS
- counterexample 优先级：L37/L51–54 — PASS
- 断言条数：`{name: ` 计数 34 = resolver 矩阵 28 条 `t.Run` 用例 + store 级 6 访问器负臂（`TestAgentRunnerReplayStoreLaunchAndTerminalDoNotInheritRequestCompletionDurabilityWindows` L81 起，R/C seam 后 launch-intent/launch-identity/terminal-intent/terminal-closure/legacy launch aggregate/legacy terminal aggregate 全 unproven）— PASS（口径：28+6=34，数字吻合）

### 项 2：真实 c6slot publisher 三臂 — PASS

`agent_runner_terminal_publisher_p141_c6slot_windows_test.go`（289 行）
- build tag `//go:build windows && c6slot`：L1 — PASS
- 无手工 durability 字段赋值 / 无 `c6LTProvenStore`：文件内 grep `c6LTProvenStore|PublicationDurability =` 0 命中；fixture L25–71 仅 `newAgentRunnerReplayStoreAt` + `PrebuildReplaySlots` 真实激活（L31–33），并反向断言五类状态防 seam 提升（L38–56）— PASS
- 三臂逐字断言两条新串之一：
  - 新终局 L166：`AgentRunner replay store publication durability unproven: terminal publication requires proven terminal closure publication durability`
  - T-only 恢复 L211、T+C 恢复 L268：`…terminal recovery requires proven terminal closure publication durability`
  - 两新串生产定义逐字对应：`agent_runner_terminal_publisher.go:146/308`（HEAD 无此二串，为 P141 新增；HEAD 旧串 `…requires proven request/completion publication durability` 保留于当前 L149/L319）— PASS
- `beforeSettle`/`afterSettle` `t.Fatal`：三臂齐（L143–152、L189–198、L257–264，注释标 Sol r2 M-2 hardening）— PASS
- 零账本/零结算（`c6LTLedgerCounts` 前后不变 L160–163/213–216/272–275）、outstanding reservation（`RequireOutstandingReservation` L165–168 等）、槽字节不变（`requireP141C6Slot` + `bytes.Equal` L169–171/219–221/279–284）、树快照 byte-identical（L175–178/226–229/286–288）、无 closure（`requireP141C6SlotAbsent(closurePath)` 多处）— PASS
- T+C 臂确写 C 且 state `terminal-receipt-present`：L243–248（`RecordCompletion` 成功 + `State == AgentRunnerReplayStateTerminalReceiptPresent`）— PASS

### 项 3：c6slot 重开/失败及未证重放覆盖 — PASS

`agent_runner_replay_store_c6_lt_windows_test.go`
- 预建失败分支：`TestC6LTSlotCreateFailureIsFailClosed` L383–443，注入 L/T slot 创建失败后断言 `PublicationDurability`（R/C）、`LaunchPublicationDurability`、`TerminalPublicationDurability` + 四类访问器 `LaunchIntent/LaunchIdentity/TerminalIntent/TerminalClosure` 全 unproven（L407–431，覆盖并超出「四访问器」要求），无 set record（L433–437）— PASS
- 重开成功分支：`TestP141C6LTIntentGatesProvenIdentityClosureRefuse` L555（resolver 级 intent proven/identity·closure unproven L563–578；store 级 intent 两门 proven、identity/closure unproven L580–593）；`TestC6LTSlotReopenRecoveryReadsSlotRecords` L745（重开后 intent 两门 proven L782–787、identity/closure unproven L788–790、旧聚合 strict AND unproven L792–790/792–796，注释 L776–780 明确 legacy 聚合语义）— PASS
- 注释准确性：L555–561（声明为 former `TestC6LTUnprovenGateRejectsBeforeAnyWrite` 的 P141 re-pin，与断言一致）、L740–744、L776–780 — PASS
- 重放写自由字节断言保留：`TestC6LTCommittedSlotRejectsSecondWrite` L211–217/224–227/235–238（launch/terminal 重放 `bytes.Equal`）；`TestC6LTSlotReopenRecoveryReadsSlotRecords` L820–829（reopened 重放双 `bytes.Equal`）— PASS

`agent_runner_replay_store_terminals_test.go` `TestAgentRunnerReplayStoreTerminalUnprovenReplayOnly`（L274–341）
- `terminalPublicationDurability = PublishDurabilityUnproven`（L302）+ `terminalClosurePublicationDurability = PublishDurabilityProven`（L303，确保仅 intent unproven），断言 `TerminalIntentPublicationDurability() == Unproven`（L305）后执行既有 intent 精确重放：`RecordTerminalIntent` 返回 `AgentRunnerTerminalIntentDecisionPresent`、err nil（L317–319）、字节不变（L310–323 `os.ReadFile` + `bytes.Equal`）— PASS
- 新写拒绝负向对照：request-two 新 intent 在 unproven 下被拒（L327–340）— PASS；无空转（真实先发布、真读文件比对）— PASS

`agent_runner_launch_receipt_test.go` `TestAgentRunnerReplayStoreLaunchReceiptUnprovenStoreBlocksPublication`（L180–206）
- `launchPublicationDurability = PublishDurabilityUnproven`（L187）下先拒新 receipt，恢复 proven 发布后再次 unproven，既有 receipt 重放返回 `AgentRunnerLaunchDecisionAlreadyLaunched`、err nil（L194–201）— PASS

### 项 4：证据追溯数值核对 — PASS（附 1 条观察）

`internal/adapters/agent_runner_replay_store_c6_evidence.go` P139 注释数值 vs P139 证据包：
- L 净载荷 632 B / 槽总 648 B = 16-byte header + 632 B；T 净载荷 2312 B / 槽总 2328 B：与 `05-evidence/premise.json` `launchIntentPayloadBytes: 632`、`terminalIntentPayloadBytes: 2312` 一致 — PASS
- 16-byte header：注释 L39/L43 与测试 needle；`replaySlotHeaderSize` 一致 — PASS
- 25 轮/类（5 stages × N=5）：`verdict.json` L/T `roundsPlanned: 25, roundsObserved: 25`；`premise.json` `roundsPerCell: 5` + 5 stages — PASS
- 负对照 20/20：L 10/10 + T 10/10（`negativeControlsPassed/Total`）；正对照 10/10：L 5/5 + T 5/5；mechanism 5/5 + 5/5（`mechanismHeaderWritten/Synced` 各 5）；corruption 0、orphans 0（`globalChecks`）— PASS
- 95% 单侧上界 ~45.1%：证据包出处 `04-reviews/07-re-review-sol-r2.md:30`（「单格 $N=5$、0/5 的 95% 单侧上界约 45.1%、不得合并外推」）与 `07-final-review-sol-r1.md:31`；口径 = 单格 N=5（1−0.05^(1/5)≈45.07%），注释引用值与包内一致 — PASS
- NOT power loss：`premise.json` `powerLossCovered: false`、注释 L41/L29 — PASS

P134 needles 13 项：全部在证据源命中（`//go:build windows && c6slot` L1、bundlePath L85、`Premise P` L22、`Windows host` L24、`NTFS` L24、`process kill` L27、`page cache` L28、`~1 KiB` L30、`N=5` L32、`NOT power loss` L29、`PrebuildReplaySlots` L26、`launch and terminal` L34、`NOT covered` L34/L44/L47）；P134 数值与 `P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/premise.json` 一致（NTFS/fixed、process kill、page cache retained、~1 KiB=`payloadBytes: 1091`、N=5=`roundsPerCell: 5`、10 cells=50 rounds、boundary launch/terminal NOT covered）— PASS

P134/P139 证据包零 diff：`git diff fd66f08 -- docs/validation/evidence/P134-… P139-…` 输出 0 行 — PASS

观察（非 FAIL）：证据源注释 L23–24 将 P134 premise 单一权威写为 `docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/premise.json`，实际文件位于 `…/05-evidence/premise.json`（少一层子目录）。经 diff 确认该写法为 HEAD 既有文本（P141 未改动此行），追溯测试仅断言 bundlePath 常量，不校验该子路径。

### 项 5：三构建行为守恒矩阵 — PASS

- 默认 Windows：证据集空断言（default 文件 L18–19）、五类 unproven（L23–33）、四发布点/`RecordRequest` 拒绝串与 HEAD 逐字一致（见项 1c 证据）、零写入（stat 断言）；零 spawn 相关既有测试保留：`TestAgentRunnerReplayStoreRecordRequestRejectsUnprovenDurabilityWithoutWriting`（`agent_runner_replay_store_test.go:126`）、`TestAgentRunnerPinnedCLILauncherUnprovenIdentityStopsTheSpawn`（`agent_runner_pinned_cli_test.go:915`）、`TestC6GateRecordRequestStillRejectsUnprovenDurability`（`agent_runner_replay_store_c6_windows_test.go:1352`）；status 中无 `D`/`R` 行 — PASS
- c6slot：仅 R/C + launch-intent + terminal-intent 三类 proven（c6slot 文件 L41–49 + store 级 L120–126）；identity/closure 恒 unproven；旧聚合严格 AND 仍 unproven（L152–155）；激活条件 = prebuild 成功（`slotsActive`）+ 卷前提 P（L354 起卷不符四臂 remote-ntfs/fixed-exfat/missing-root/probe-error 全降级且零写）；未预建（L183 起）/重验失败降级（L440 起）均有断言 — PASS
- Unix：五 resolver + 初始构造器全 `PublishDurabilityProven`（`agent_runner_replay_store_unix.go` L7–58，注释「five-name closed set」）；共享证据解析器空（`agent_runner_replay_store.go:92` 共享 `var` 无 build tag = nil，仅 `agent_runner_replay_store_c6_evidence.go:77` init 填充 3 条）；Unix 测试 proven 断言保留（`agent_runner_launch_receipt_unix_test.go:75`、`agent_runner_terminal_unix_test.go:78/113`）— PASS
- 跨类联动/反外推：resolver 矩阵 28 用例 + store 级 6 访问器 + c6slot 五类矩阵 + R/C seam 反泄漏断言齐备，未见漏洞缺口 — PASS
- 不宣称：`01-proposal-r1.md:211`「本片不宣称 S-G1/S-G8 解锁、不改门表、不宣称 Windows 平台等级升级、不宣称 identity/closure proven、P135 提升腿维持阻断不代执行」；`00-briefing.md:61/226–231` 同口径（L226 为「须用户另行裁定」的预告，非宣称）；证据包 grep 无解锁宣称语句 — PASS
- 契约 SHA256：`docs/CONTRACTS.md` = `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d`、`docs/CONTRACTS_EN.md` = `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`（实测逐字匹配）；契约补丁 `02-contract/contracts.diff` = 26784 B 且 `git apply --check --reverse` 退出码 0（补丁与磁盘契约精确一致）— PASS

### 项 6：编码与文件面抽查 — 1 FAIL

- 改动/新增文件 BOM/LF：32 个 M 文件 + 3 个新文件（`.go`/`.md`）→ 0 违规 — PASS
- 证据包 54 文件（`.diff` 2 / `.json` 24 / `.md` 24 / `.txt` 4）→ **1 违规**（见发现 1）
- `git status --porcelain` = 35 行：32 M（adapters 25 + docs 7：ADR_REGISTER×2、CONTRACTS×2、DEV_PLAN×2、t027/REMAINING_SLICES×2 中计入 docs 8 项，以实际列表为准）+ 4 `??`（证据包目录、`agent_runner_terminal_publisher_p141_c6slot_windows_test.go`、console 两个 P141 buildflag 测试）——全部属 P141 预期范围，无删除/重命名 — PASS
- 冻结路径零 diff：P134/P139 证据包（0 行 diff）、`agent_runner_native_p136_windows_test.go`/`agent_runner_native_p139_windows_test.go`（不在 status）、`schemas/`、`examples/`（不在 status）— PASS
- `sessbridge`：`git status --porcelain` 输出空（exit 0）— PASS

## 发现列表

1. **【FAIL·编码】** `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-glm-batch2.json`（305 B，no-BOM 正确）：全文 8 行全部 CRLF（CRLF 计数 8、bare-LF 计数 0），违反仓库硬规则「`.json` = UTF-8 without BOM + LF」；同目录其余 23 个回执 JSON 均 crlf=0。**修法**：对该文件做行尾 0D0A→0A 的机械转换（保持 UTF-8 无 BOM、JSON 值与顺序不变）；属确定性转换，建议由 ③/⑧c 在下一门禁前执行并用 `git diff` 复核仅行尾变化。
2. **【观察·非 FAIL】** 证据源注释 L23–24 引用 P134 premise 路径少一层 `05-evidence/` 子目录（HEAD 既有文本，P141 未改动；追溯测试不受影响）。可留待后续文档纠偏轮处理，不属本片改钉范围。
3. 其余全部核对项无发现。

## 总评

**1 项 FAIL**（发现 1：`06-glm-batch2.json` CRLF 行尾违规，机械修复即可闭合）；核对清单 1–5 全部 PASS，6 中文件面/git status/冻结路径/sessbridge 均 PASS。B7 改钉、publisher 三臂、重开/失败/未证重放、证据追溯数值、三构建守恒矩阵与契约 SHA/补丁一致性均与磁盘事实吻合。本报告为只读核对产物，未修改/创建/删除任何文件，未触碰 sessbridge。
