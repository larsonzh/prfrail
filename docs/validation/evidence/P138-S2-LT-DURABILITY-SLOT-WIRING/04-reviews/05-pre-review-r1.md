PRE-REVIEW: PASS WITH FIXES

## 一、审查范围与输入

- 已核：`git status`/`git diff` 全量（8 个 `.go` 修改 + 1 个新 `.go` + 4 个台账/计划文档 + P138 证据包）；新测试 `internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go`（736 行）全文；`docs/CONTRACTS.md:240-265/:310` C6 路径与 L/T 协议段；P137 修订报告 §7 与 P137 tester-report F-3/F-4/F-7；P138 方案书 r1 与 ③ tester-report；`tmp/P138-…/05-gates/` 全部 12 份日志；9 个 `.go` 与证据包编码逐件扫描。未改任何文件。

## 二、逐项审查结论

**1. 契约符合性 — PASS（F-1 字面口径见 R-3）**
- 四槽预建：`c6_enable.go:186-205` 固定序 R,C,L,T；首建 `:209-243`、重开核验 `:247-276` 自然覆盖四槽。
- 空槽 absent：`c6_windows.go:344-376` `payloadLen==0`（16B 空槽与 >16B 未提交中间态）→ Empty → `readReplaySlot` (nil,false,nil)，不判 corruption；与契约「payloadLen 恒 0 恒读作 absent」及「未提交中间态 absent」一致。
- 激活三条件：`store.go:773-789`（`replayStoreSlotEnabled && store.slotsActive && hook != nil`）与 R/C 同构；发布侧 `:988-990` 同三条件。
- 接缝范围：`publishReplayLTNoReplace` 仅 `launches.go:107`、`terminals.go:104` 调用；identity `launches.go:219`、closure `terminals.go:218`、ownership/prebuild-set 仍 `writeReplayRecordNoReplace`。禁迁成立。
- 校验顺序/corruption 分类：`loadLaunchIntentSlot`/`loadTerminalIntentSlot`（`c6_windows.go:267-301`）decode/requestId 错串与 plain loader（`launches.go:292-311`、`terminals.go:345-364`）逐字一致。唯一字面偏差 = F-1（详见 R-3，非本片引入）。
- read 按头分派 + F-7：精确路径（`intent.`/`identity.`/`terminal-intent.`/`terminal-closure.` 前缀），无扫描/通配；F-3 由同一控制流承载双侧行为，符合 P137 处置口径。无契约冲突、无遗漏。

**2. 接线完整性/漏点 — PASS**
读点全走分派：`launches.go:57`（初始读）、`:116`（碰撞环）、`:149`（LaunchReceipt）、`:183`（identity 的 intent 读）；`terminals.go:56/:113/:147/:181` 同构。写点：`launches.go:107`、`terminals.go:104`。Publisher（`terminal_publisher.go:108/150/186/191/217/224/320/327`）与 dispatcher（`replay_dispatcher.go:186/299/336`）全部经 store 方法。grep 全仓：生产代码中 `writeReplayRecordNoReplace`/`replayStoreLoadLaunchReceipt` 无 intent 路径绕过调用；plain loader 仅经 seam 变量在 `store.go:777/:787` 回落。

**3. 并发/锁序/崩溃窗口 — PASS**
`writeReplaySlotNoReplace`（`c6_windows.go:120-200`）原语零改动：锁内 classify→已发布返回 `fs.ErrExist`→truncate 回收中间态→write→flush→头提交→flush；L/T 发布者在 store.mu 内调用，锁序 store.mu→槽锁不变（`c6_enable.go:134-137` 注释 + 调用链同 R/C）。读不取槽锁，但共享打开访问与同一句柄分类（`inspectReplaySlot:305-338`），中间态 absent、碰撞环经 `fs.ErrExist`→分派重读收敛。槽锁有界（`replaySlotLockWaitLimit`），无新死锁/无限等待路径；publish hook 约定不回调 store，生产 seam 为 nil。

**4. 预建生命周期（F-4/M-2）— PASS**
`prebuild-set.jsonl` 7 字段 + `schemaVersion="1"` 未变（`c6_enable.go:47-70`）；`TestC6PrebuildSetRecordFieldsAreExact` 零改动（diff 无 hunk 触及）。创建失败 fail-closed（无记录、slotsActive=false、三档 unproven，测试 3 臂注入含 L/T）；缺槽 corruption `:272-276`；计划漂移/降级语义零改动。M-2 口径：旧 2 槽记录与现记录字段同形，L/T 槽缺失 → 「declared prebuilt slot is missing」fail-closed，与契约「分配记录已持久化而槽缺失 = corruption」直接推论一致；`TestC6LTReopenMissingLTSlotIsCorruption` 即为该口径的实证钉。

**5. 行为守恒 — PASS**
`PublicationDurabilityFor`/resolver/证据集（`c6_evidence.go` 零 diff）/`activateReplaySlotsLocked`（仅抬 R/C）零改动；`windows.go:12-26` L/T 恒 unproven。拒绝串 `launches.go:92`「launch receipt publication」、`terminals.go:87`「terminal intent publication」逐字未变；门禁次序 读已有零写→gate→绑定→写（`launches.go:57→92→93-101→107`）。`TestC6LTUnprovenGateRejectsBeforeAnyWrite` 钉 L/T 槽 16B 零写。默认构建：`replayStoreSlotEnabled=false` 分派恒落 plain；noop 测试补非 Windows 双 hook nil 断言（`c6_noop_test.go:75-88`）。R/C proven 不泄漏 L/T（字段分离 `store.go:302-303`、accessor `:444-459`）。`replayStoreLoadLaunchReceipt` patch 兼容（`launch_receipt_test.go:445/:486`，默认构建回落 seam）。Linux 面：`GOOS=linux vet` exit 0。

**6. M-1（P136 helper）— PASS**
改动限 helper 文件：L/T 不 prebuild + `publicationDurability` 实例 seam（`:917`）+ plain 观察 `p136ObservePlainRecord`（`:824`）+ 重开不 prebuild（`:1469`）+ root/目录期望口径（`:1684-1690`）。阶段 token/矩阵/允许集/聚合零改动（diff 无 hunk）；P136 冻结证据包与 `tools/p136-rig` 零改动。逐点验算无残余 prebuild 假设：c6slot 构建构造器初始 unproven（`windows.go:41-48`）⇒ bootstrap 跳过 ⇒ root 恰为 {requests, target}；阶段 hook 安装于 RecordRequest 之后（`:950` 前后）⇒ R 的 plain 阶段不污染 marker。已知边界已写入注释与前提文本，应在报告登记（见 R-6）。

**7. 测试可证伪性 — PASS（缺口为 Low）**
新 10 测全为正反例/边界钉：形状逐字节对照（:96）、空槽 absent（:166）、二次写拒绝（:192，含原语 fs.ErrExist）、四槽幂等（:263）、缺槽 corruption（:309）、创建失败 fail-closed（:345）、校验顺序 8 子测（:395）、unproven 门禁零写（:501）、F-7 双向混存（:562）、重开恢复端到端（:673）。扩展 4 测 + noop 断言合理。缺口：① 无 L/T 专属并发碰撞环/阶段停机专测——碰撞环为共享结构、与 R/C 同构，既有 R/C 面 + P139 承接，Low；② publisher 编排级端到端未单独覆盖——publisher 代码零改动、store 级覆盖已钉接线，Low；③ 旧 prebuild-set fail-closed 的实证 = 缺槽测试同构（M-2 磁盘形态与现记录不可区分），已覆盖，非缺口。

**8. ③ 发现处置建议**
- F-1（Low）：不修代码、不改契约（本片零契约改动）。实现顺序为 P137 前既有冻结原语（`c6_windows_test.go:406/:425` 已钉），两口径均为 corruption/fail-closed；建议报告登记为已知边界，转后续契约修订片统一措辞。不阻断。
- F-2（Low）：建议 ⑥/⑦ 前修两处注释（零语义风险）：`store.go:464`「prebuilds the fixed request/completion slots」→ 补 R/C 与 L/T intent；`c6_enable.go:37` 的「R/C binding」句可保留（描述 prebuild-set 丢失时的降级仍属准确）或顺带改写。`p136ObserveSlot`（`:776`）死 helper：建议按最小改造原则登记保留，或由 ② 顺手删除（二者皆 Low，不强制）。

**9. 越界/编码 — PASS**
`git status` 仅含：台账/计划 4 文档（P138 段登记，属授权范围）、8 修改 `.go` + 1 新增 `.go`、P138 证据包（未跟踪）。无 CONTRACTS{,_EN}/ADR/准则/门表/schemas/fixtures/`tools/gates/**`/`tools/p136-rig` 改动。9 个 `.go` 逐件 `BOM=false CRLF=false`；证据包 `.md` 全 BOM+LF、`.json` 全无 BOM+LF；门禁日志：build/gofmt/vet/vet-linux/vet-c6slot 空输出（exit 0）、三聚焦 `ok`、selftest 849/849、三作用域基线 `TOTAL_FAIL=0`。

**10. 风险 — 无 Medium+**
详见 R-4~R-7（均 Low/Info）。

## 三、发现清单

- **R-1｜Low｜`store.go:464`**：`PrebuildReplaySlots` 文档注释仍写「request/completion slots」，方法实际预建 4 槽。整改：②/⑧ 改写为 R/C 与 L/T intent 槽。
- **R-2｜Low｜`c6_enable.go:37`**：「R/C binding, orphan detection and runId validation still run」描述 prebuild-set 丢失后的降级面，语义仍真但易误读。整改：可顺带补「及 L/T 槽核验」或保持，建议 ② 顺手明确。
- **R-3｜Low｜F-1 校验顺序字面口径**：契约写「magic→长度类→bound」，实现为「短文件→magic→empty→bound→总长→严格 JSON→decode→requestId」；均为 corruption/fail-closed 且系 P137 前冻结原语。整改：报告登记已知边界，本片不改代码/契约。
- **R-4｜Low｜`agent_runner_native_p136_windows_test.go:776`**：`p136ObserveSlot` 已无调用（死 helper）。整改：登记保留（最小改造）或删除，二选一即可。
- **R-5｜Info｜测试计数**：新测试实际 10 个（含 `TestC6LTSlotReopenRecoveryReadsSlotRecords`），报告/台账按 10 记。
- **R-6｜Low｜p136native 运行时未执行**：聚焦日志仅 1.987s（判为编译面），M-1 改动的运行时路径（root 期望、plain 观察、重开口径）未经实跑。整改：⑨ 若有预算做单 cell（1 轮）运行时冒烟最稳；否则在报告如实登记「编译+聚焦验证，未重跑矩阵，冻结证据不重建」。
- **R-7｜Low｜覆盖边界登记**：L/T 并发碰撞环与 publisher 端到端无专测（共享结构论证 + P139 取证承接）。整改：报告登记即可。

## 四、结论摘要

P138 实现忠实落地 P137 修订后 C6 契约：L/T intent 发布/读取全点接入三条件分派，16B 头 + canonical JSONL payload 逐字节守恒，四槽预建与重开核验覆盖 L/T，空槽/未提交中间态 absent，identity/closure 禁迁，锁序与门禁次序零变化，L/T 恒 unproven 与拒绝串逐字守恒；无绕过路径、无越界改动、编码/门禁全绿。M-1/M-2 均按停点 1 裁定执行且已登记边界。发现仅 R-1/R-2 两处注释级修复建议 + 四处 Low/Info 登记项，无语义缺陷、无 Medium+ 风险。

PRE-REVIEW: PASS WITH FIXES
