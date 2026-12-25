PRE-REVIEW: PASS WITH FIXES

## 一、审查范围与输入清单

**只读声明**：本次未创建、修改、删除任何文件；未执行 `git add/commit/push`；未触碰 `d:\LZProjects\sessbridge`；未重跑长测试（Go 全量/矩阵/PS 自测）。仅执行只读检查：`git status/diff`、字节/哈希/JSON 统计、`gofmt -l`、在归档证据上运行 `Get-P139Verdict.ps1`（PS 5.1 与 pwsh 7.7.1 各一次），以及 PowerShell JSON 行为探针（无文件写入）。

**已核对输入**：
- 决策/流程件：`00-briefing.md`、`freedom-list.md`、`input-list.md`、`01-plan/01-proposal-r1.md`、`02-stop1/02-stop1-candidates.md`、`02-stop1/02-stop1-ruling.md`、`04-reviews/{01-design-r1,02-implement-r1,02-implement-fix1,03-verify-r1}.md`、`06-dispatch-receipts/*.json`（5 件）。
- 契约/前作：`docs/CONTRACTS.md` C6 判定路径、发布耐久等级与升级条件、§7 附件 C、记录类覆盖边界；`docs/validation/p138-s2-lt-durability-slot-wiring.md` §8（F-4/L-1/L-3/M-2）。
- 实现：`internal/adapters/agent_runner_native_p139_windows_test.go`（1594 行，全读）、`agent_runner_replay_store_c6_lt_active_windows_test.go`（全读）、`agent_runner_replay_store_c6_lt_windows_test.go` L-1 差异段；生产侧 `agent_runner_replay_store_c6_evidence.go`、`agent_runner_replay_store_c6_windows.go`、`c6_enable.go`、`internal/evidence/canonical.go`。
- 脚本：`tools/p139-rig/{Invoke-P139Matrix,Get-P139Verdict,New-P139Evidence,Test-P139Rig}.ps1`（全读）。
- ④ 集成日志：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/` 全部 17 件；`05-gates/`（仅步骤 0 基线件）。
- 原始证据：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/integration-matrix/` 与 `integration-evidence/`（归档副本 157 件）；逐轮聚合复算与抽样读取。
- 保护面：`git status --porcelain -uall`、`git diff --stat`、`git diff --numstat`、零 diff 断言。

**关键实测读数**：
- `git status` 仅见：6 个允许的文档修改（`ADR_REGISTER*`、`DEV_PLAN*`、`REMAINING_SLICES*`）、1 个测试修改（`c6_lt_windows_test.go`）、2 个新增测试、4 个 PS 脚本、P139 证据目录（22 件）。生产 `.go`、`CONTRACTS*`、准则、门表、`schemas/`、`tools/gates/**`、P134/P136 rig/证据、`p83_security_findings_test.go` 全部 **零 diff**（`PROTECTED_ZERO_DIFF_OK`）。
- ④ 日志：`go-test-default-all.txt` 15 包全 `ok`；`go-test-c6slot-adapters.txt` `ok ... 336.029s`；`go-test-p136native.txt` `ok ... 7.785s`；`selftest.txt` 末行 `SELFTEST: PASS 849/849`；`build/vet/vet-linux/vet-c6slot/vet-p139native/gofmt.txt` 均空输出；`matrix-invoke.txt` `exitCode=0`、`go test ok 10.276s`。
- 原始证据聚合（只读复算）：`journal.jsonl` 50 行，`prev` 链与 `seq` 全部 OK；50 个唯一 PID；L/T 各 25 轮（5 切点 × 5 轮）；允许集状态逐格吻合；marker trace 50/50 为规范前缀且绑定 cut；marker/round PID 绑定 50/50；`verdict.json`：L/T 各 `A/B/C=true`、`neg=10/10`、`pos=5/5`、`mech=5/5`、`proven`；`discriminationGate=true`、`corruption=0`、`orphans=0`、`journalBindings=50`、`premiseSatisfied=true`。
- 归档副本：157 文件（50 `.bin` + 105 `.json` + 1 `.jsonl` + 1 `.log`），50 个 round 目录，0 个 `store` 目录，0 个隐藏/临时项；在两 shell 独立复算均 `exit 0`、`VERDICT proven`。
- 证据包当前状态：22 个文件 vs `MANIFEST.md` 13 行；`freedom-list.md` 实际 6227 字节/hash `026e0846…`，`SHA256SUMS.txt:12` 仍记旧 hash `680475ed…`（MANIFEST 记 5356 字节）；属待 ⑨ 重建的步骤 0 初步态。

## 二、逐项审查结论

**1. H-1-A 边界 — PASS**
- `02-stop1-ruling.md:3-14` 明确 H-1-A（仅取证、暂不接线）及规定措辞：证据满足 (a)(b)(c) 但生产解析器接线因记录类覆盖边界冲突暂缓、生产 L/T 保持 `unproven`；本片实现/报告均照此执行（`02-implement-r1.md`、`03-verify-r1.md`）。
- `agent_runner_replay_store_c6_evidence.go` 零 diff，`publicationDurabilityProductionEvidence` 仍恰好 1 条 R/C（`RecordClassRequestCompletion`）；所有生产 store 文件与 B7 钉住测试零 diff；默认构建证据集恒空，c6slot L/T 恒 `unproven`。
- 提升腿无任何放行/执行改动；门表与 `s1-exit` 零 diff；无 S-G1/S-G8 解锁宣称。
- `premise.json` 明确 `powerLossCovered:false`、`injection:"process-kill"`；代码注释明示 `TerminateProcess`、页缓存保留、**非断电**（`agent_runner_native_p139_windows_test.go:8-13,597-604`）；无断电安全/永久/长期措辞。
- 仅有待 ⑧a 落地的报告措辞要求（见 §5），当前流程件与实现未越界。

**2. 证据装置与复算语义 — PASS WITH NOTES**
- 真实子进程与 kill/reap：`p139RunRound` 启动 `os.Args[0] -test.run=^TestP139NativeDurabilityHelper$`（`:801-840`），`cmd.Process.Kill()` + `cmd.Wait()`（`:880-895`），30s marker/kill 有界；marker 原子写（`:295-320,652`），含 schema/roundId/class/stage/cut/pid/trace/cutAt。
- 阶段时序：生产 `writeReplaySlotNoReplace` 在每步操作**完成后**调用 `replayStorePublishStage`（`c6_windows.go:207→231`）；hook 过滤目标 L/T 路径（`:626-630`），写 marker 后阻塞；父进程核对 marker PID 与 round 绑定（`:915-940`）。
- 重开与分类：真实构造 store + `PrebuildReplaySlots` 四槽核验（`:457-537`），读 raw slot 字节、用生产 `readReplaySlot` + 类特定 decode 分类；未提交尾（header len 0）按 absent 非 corruption（Go `:393-397`；生产 `c6_windows.go:406-411`）。
- journal：`prev` 为前一行原始字节 SHA-256、`seq` 连续（`:687-780,1038-1079`）；逐轮独立 store root、类隔离；计划 50=2×5×5（`:75-77,130-142`）；允许集逐字符合附件 C 进程 kill 列（`:104-110`）。
- 区分力门与机制：负对照 20/20 absent（written+data-synced 各 5×2 类）、正对照 10/10 dispatched-unknown（header-synced 各 5×2 类）；机制 C 只由 marker trace 计（`:1293-1297`；PS `:1024-1034`），绝不读 kill 后状态；corruption 全局 fail-closed。
- 实际证据字节抽样：`L-slot-written-1` 668B（头 0，尾 652B）、`L-slot-data-synced-1` 676B（尾 660B）、`L-slot-header-written-1` payloadLen 666、`L-slot-header-synced-1` payloadLen 664；T 对应 2358/2370/2363/2360；`created` 16B。同格 5 轮字节大小稳定；payload 为真实 launch receipt/terminal intent（含 `receipt.requestId` / `intent.requestId` 绑定）。
- **注记**：N=5 已在代码/前提钉住（Go `:75`、PS `:29`、premise `roundsPerCell=5`），但证据包尚无显式「N=5 单侧统计边界」文字；`premise.json` 未按方案书 §B 冻结实测 payload 尺寸；verdict 仅能输出 proven/unresolved，遇可归属反例不会标 `disproven`（见 R-2、R-5）。

**3. 独立 PowerShell 复算器 — PASS WITH NOTES**
- `Get-P139Verdict.ps1` 从 `premise.json`、`matrix/plan.json`、50 组 `round.json/marker.json/slot.bin`、`journal.jsonl` 独立复算后，才在末尾比对 `matrix/verdict.json` 语义字段（`:1221-1283`）；不把 verdict 当来源。
- 独立 slot 解析（`:219-306`）：magic、payloadLen、总长、record bound、严格 UTF-8、JSON 对象、类特定 requestId 绑定；SHA-256 绑定、journal `prev` 链、cut/reconcile 交叉核对、允许集、门槛、机制仅取 trace、类隔离、前提常量硬编码均齐备。
- 当前环境实测：PS 5.1.26100.9711 与 pwsh 7.7.1 在 157 件归档上均 `exit 0 / VERDICT proven`；脚本无三元/`??`/内联 if 子表达式；DateKind 探测在当前环境生效。
- **注记/缺口**：PS 的 `ConvertFrom-Json` 接受重复键（实测 PS5.1 与 pwsh 7.7 均返回 `dup-ok a=2`），而 Go 侧 `evidence.Canonicalize` 拒绝重复键；PS 未把 `round.requestId` 钉到由 `roundId` 推导的确定值（Go 在 `:1152,1227` 钉住）；pwsh 7.0–7.4 无 `-DateKind` 时会因日期强转误拒真证据（方向为 fail-closed）。详见 R-3/R-4/R-6。另：PS 对 payload 只做到 requestId 绑定，不做完整记录 schema/kind 校验（与 Go 原始分类一致；真实 reopen 由生产 decode 兜底）。

**4. Native 测试稳健性 — PASS**
- 无脆弱时序假设：父进程 25ms 轮询 + 30s marker 超时 + kill 后 30s 回收上限；helper 阻塞等待 kill；超时轮按 void 记入并失败关闭，不静默计为有效轮。
- helper 环境校验完整（class/stage/rounds=5/root/marker/round/requestId）；输出默认路径在 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/native-out`，陈旧目录拒绝。
- 构建标签：`//go:build p139native && windows && c6slot`（native）、`windows && c6slot`（active/F-4）；默认构建与 linux vet 不受影响；`go vet`（默认/linux/c6slot/p139native）日志全空。
- 无测试重名；无 `t.Parallel`；全局 hook 在 helper 内 defer 恢复（被 kill 的 helper 进程无残留）；测试接缝仅改 store 实例内存字段（`:597-604`），并先断言 L/T 原为 `unproven`（`:590-595`）。
- Go 1.22 兼容：`go.mod` 为 `go 1.22`；新代码仅用标准库与既有 Go 1.21+ 内建（`min` 等），无更高版本语法；`gofmt -l` 三文件为空。
- 若 `slotsActive`/前提未满足：helper 直接 `t.Fatalf`（`:580-597`）；矩阵前 `probeP134VolumePremise` + `p134VolumePremiseSatisfied` 强校验本机固定 NTFS（`:1398-1408`）。

**5. L-1 / F-4 / L-3 / M-2 — PASS**
- **L-1**：`c6RunCommitWindowReadRace` 差异仅在函数内（`git diff` hunk 全落 `:887-995`）：`proceedOnce` 至多关一次；单一 deferred 在所有退出路径先释放 writer、再按序回收 writer→reader，全部回收后才恢复 `slotFlushFn`；回收超时则报错并**保留接缝**避免竞态（`c6_lt_windows_test.go:902-1000`）。
- **F-4**：`agent_runner_replay_store_c6_lt_active_windows_test.go` 覆盖 L/T 同载荷 8 协程碰撞环（唯一赢家/其余收敛、payload 与槽字节稳定、magic/长度断言）、分叉载荷 6×2 轮（候选 payload 两两不同、唯一赢家、败者 conflict/convergence、赢家字节落盘）、terminal publisher 端到端（intent 槽 → 第二 publisher Present → closure 走普通非槽路径 → 重开 store L/T 仍 `unproven` 且幂等收敛）。
- **L-3**：`internal/console/p83_security_findings_test.go` 零 diff（本片未接线，不触发 skip 解除路径）。
- **M-2**：`agent_runner_replay_store_c6_enable.go` 零 diff；`prebuild-set.jsonl` 7 字段 / schemaVersion `"1"` 未变；`TestC6PrebuildSetRecordFieldsAreExact` 及缺 L/T 槽 corruption 断言在 c6slot 全包通过（④ `ok 336.029s`）。

**6. ③ 发现与 fix1 — PASS WITH NOTES**
- F-1 四类负例已加入 `Test-P139Rig.ps1:703-733`：`premise-power-loss-covered`、`slot-requestid-binding-mismatch`、`journal-marker-sha-mismatch`、`reconcile-state-count-tamper`；静态清点当前共 48 检查（24 负例 + 正例/静态/归档/参数检查）；② fix1 报两 shell `CHECKS: 48/48`。
- F-2：Go 侧 `p139RecomputeVerdict` 已补 `buildTags/classes/stages` 校验（`:1095-1097`）；F-3：`p139HeaderMagicOK` 统一要求 `len>=16`（`:381-383`），短头判 false（更严格），不弱化 fail-closed。
- 正例夹具（`:470-500`）在 PS5.1/pwsh 7.7 均通过；合成 payload 为无重复键规范 JSON，无假阳性。
- **注记**：`slot-requestid-binding-mismatch` 负例同时把 round.reopen 改成 corruption（`:715-717`），因此即使复算器删掉 requestId 绑定检查也会因 reopen 状态失配而失败，未独立证明该守卫为 load-bearing（R-7）；`04-integration` 未归档 48/48 两 shell 原始输出（R-8）；③ F-3 中「重复键两边均 fail-closed corruption」的表述不准确（R-3）。

**7. 证据/归档完整性 — PASS WITH NOTES**
- `New-P139Evidence.ps1`：拒绝已存在目标（`:187`）、`..`/重解析点/驱动根/仓库与 rig 保护路径（`:42-48,175-186`）；源要求 50 个 round 目录与三件套（`:201-213`）；staging 副本逐件双向大小+SHA-256 验证（`:257-295`）；staging 禁止 `store/`、临时/隐藏项、重解析点；以 `Directory.Move` 无覆盖发布（`:304`）；失败仅清理自有 staging。
- 归档实测：`NEW-P139-EVIDENCE OK files=157 bytes=155302`；归档目录 157 文件、50 round、0 store、0 隐藏/临时；两 shell 复算 exit 0。
- 原始证据完整一致：50 轮 ×（round+marker+slot）+ premise + journal + plan/cut/reconcile/verdict/run.log = 157；独立聚合与 Go/PS 复算一致；无真孤儿、无 corruption、无跨类混算；PID 50 个互异。
- **当前状态注记**：`MANIFEST.md`/`SHA256SUMS.txt` 仍是步骤 0 初步件（13 条；`freedom-list.md` hash 已过期；缺 9 个新文件；归档 157 件尚未进入 docs 证据包）。G8-b 要求最终 pack 的 MANIFEST 集合 = SHA256SUMS 集合 = pack 全部 payload 文件；必须在 ⑨ 重建，当前不得宣称已定稿。

**8. 范围/编码/风格 — PASS WITH FIXES**
- 改动范围合规（见范围清单）；无越界改动；`git diff --numstat` 中三对文档逐对对称（1/1、1/1、28/28）。
- 4 个 `.ps1`：BOM=True、CR=False、CJK=0（全英文注释/输出）；3 个相关 `.go`：BOM=False、CR=False、新增行无 CJK、`gofmt -l` 空；修改的 6 个文档：BOM=True、CR=False。
- **违规**：5 个证据目录文件编码不符仓库硬规则——`04-reviews/02-implement-fix1.md` 与 `03-verify-r1.md`（无 BOM + CRLF），`06-dispatch-receipts/{02-implement-fix1,03-verify,05-pre-review-r1}.json`（CRLF）。G4a 会豁免 evidence tree（并在 detail 计数），但 P137/P138 同类审查/回执均为 BOM+LF / 无 BOM+LF；应在 ⑨ 重算 MANIFEST/SHA 前归一（R-1）。
- 无会话临时件遗留在 tmp 之外；`tmp` 顶层仅 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/`、`P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`。`tools/gates/cjk-newwords.txt` 未改。

**9. 报告就绪风险 — PASS（清单见 §5）**
- ⑧a 报告尚未生成；当前流程件/证据件均未出现生产 L/T proven、断电安全、门表解锁、S-G1/S-G8 解锁等禁止句式。需按 §5 清单逐项写入口径与登记项。

## 三、发现清单

**Medium+ 数量 = 0（Critical 0 / High 0 / Medium 0）；Low 7 / Info 3。**

| ID | 严重度 | file:line | 问题/影响 | 必须整改 | 阻断? |
|---|---|---|---|---|---|
| R-1 | Low | `04-reviews/02-implement-fix1.md:1`、`03-verify-r1.md:1`；`06-dispatch-receipts/02-implement-fix1.json:1`、`03-verify.json:1`、`05-pre-review-r1.json:1` | 5 个证据文件违反仓库编码硬规则：两个 `.md` 无 BOM+CRLF，三个 `.json` 含 CRLF。G4a 豁免 evidence tree，故门禁不报，但冻结进最终 pack 后与 P137/P138 先例不一致。 | ⑨ 重建 MANIFEST/SHA 前归一为 `.md` BOM+LF、`.json` 无 BOM+LF；逐件复扫。 | 否（⑨ 前必改） |
| R-2 | Low | `agent_runner_native_p139_windows_test.go:154-170,1426-1444`；`tmp/.../integration-evidence/premise.json`；`01-plan/01-proposal-r1.md:11` | 方案书 §B 要求实测冻结 `launchIntentPayloadBytes`/`terminalIntentPayloadBytes` 入 premise，实际 `premise.json` 未含；亦无「N=5 单侧统计边界」显式文字（N=5 仅在代码常量/premise roundsPerCell 钉住）。实测可导出：committed L 666/664B、T 2363/2360B；未提交尾 L 652/660B、T 2342/2354B；created 槽 16B。 | ⑧a 报告写入实测槽路径 payload 字节数与 N=5 单侧统计边界口径（不得沿用 P136 的 629B/2300B）；若坚持「入 premise」则需扩 premise 并重跑矩阵/复算（成本高）。 | 否 |
| R-3 | Low | `tools/p139-rig/Get-P139Verdict.ps1:219-306,282`；`agent_runner_native_p139_windows_test.go:388-410`；`internal/evidence/canonical.go:24-58`；`canonical_test.go:48`；`03-verify-r1.md` F-3 | PS `ConvertFrom-Json` 接受重复键（PS5.1 与 pwsh 7.7 实测 `dup-ok a=2`），Go 侧 `evidence.Canonicalize` 拒绝重复键（`ErrDuplicateKey`）。注释称「strict JSON」及 ③ F-3「两者均 fail-closed corruption」不准确；在伪造重复键 payload 并同步重算 round/journal 哈希的情况下，PS 可能判 dispatched-unknown 而 Go 判 corruption（当前真实 payload 均为规范 JSON，无现状影响）。 | 在 PS slot 解析中显式拒绝重复键，或如实登记为已知 parity 限制并更正 F-3 文字。 | 否 |
| R-4 | Low | `Get-P139Verdict.ps1:745-770` vs `agent_runner_native_p139_windows_test.go:1152,1227` | PS 仅校验 `round.requestId` 为合法小写 ID 并用它做 slot 绑定，未钉住确定值 `request-<roundId小写>`；Go 重算从 `roundId` 推导并比对。自洽改写 requestId 的包可被 PS 接受而 Go 会拒绝。当前证据全部为确定值。 | PS 增加 `expectedRequestId = 'request-' + sid.ToLowerInvariant()` 并比对 round/payload。 | 否 |
| R-5 | Low | `agent_runner_native_p139_windows_test.go:1324-1326`；`Get-P139Verdict.ps1:1082-1083,1107-1116`；`01-proposal-r1.md` §G；`00-briefing.md` 六 | verdict 状态机仅 `proven`/`unresolved`；遇到可归属反例（阶段命中且机制已执行仍丢失）时判 `unresolved` 而非 `disproven`，与 CONTRACTS 三态及方案书 §G 不一致。当前运行无任何反例，故不影响本次 `proven`；PS 对越集轮仍会 exit 1，不会假通过。 | 增加 `disproven` 分类与负例（如 header-synced 且 trace 完整但槽 absent），或明确登记偏差并说明脚本以失败退出收口。 | 否 |
| R-6 | Low | `Get-P139Verdict.ps1:33-49,880` | pwsh 7.0–7.4 无 `-DateKind` 参数时会走普通 `ConvertFrom-Json`，把 `marker.cutAt` 强转为 DateTime，`Test-P139IsString` 失败 → 真实证据被误拒（fail-closed 方向）。当前环境 PS 5.1 与 pwsh 7.7.1 均通过。 | 接受 DateTime 或改用不被日期解析的格式/字段；至少在脚本/RUN 说明中要求 pwsh ≥7.5（或限定当前环境）。 | 否 |
| R-7 | Low | `tools/p139-rig/Test-P139Rig.ps1:711-718` | 负例 `slot-requestid-binding-mismatch` 同时把 `round.reopen` 写成 corruption；即使删除 requestId 绑定检查，负例仍会因 reopen.state/允许集失配而失败，未隔离证明该守卫 load-bearing。 | 另加一条保持 `round.reopen=dispatched-unknown` 的失配负例（仅绑定检查能拒），或调整现有夹具。 | 否 |
| R-8 | Info | `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/`（17 件无 rig selftest 日志）；`02-implement-fix1.md` | `Test-P139Rig.ps1` 48/48 两 shell 结果仅见 fix1 报告；静态确认当前为 48 检查（24 负例），但 ④ 集成未归档原始 stdout；③ 报告中的 44/44 为 fix1 前读数。 | ⑨ 重跑并归档 PS5.1/pwsh 两份 `CHECKS: 48/48` 日志；⑧a 引用最终读数并注明 44→48 时序。 | 否 |
| R-9 | Info | `tmp/.../04-integration/contracts-157.txt`；`tools/contracts/contracts.test.js:89` | `contracts-157.txt` 内容是命令用法错误（`usage: node check-contracts.js --schema-dir DIR CATALOG...`），不是 157 证明；权威输出为 `contracts.txt`（`npm test` 4/4 pass），157 由 `contracts.test.js:89` 断言。 | ⑧a 不得引用 `contracts-157.txt` 作为 157 证据；引用 `contracts.txt` 或重跑正确命令并归档。 | 否 |
| R-10 | Info | `MANIFEST.md:23`；`SHA256SUMS.txt:12`；证据目录 22 文件 vs 13 条 | 当前 MANIFEST/SHA 为步骤 0 初步件：漏列后续 9 文件，`freedom-list.md` 记 5356 字节/旧 hash 而实际 6227 字节/hash `026e0846…`；归档 157 件尚未进入 docs pack。G8-b 会要求最终集合三方相等。 | ⑨ 在归档/编码归一后重建 MANIFEST 与 SHA256SUMS，覆盖 pack 内全部 payload（审查件、回执、门禁日志、原始证据）；当前不得宣称证据包已定稿。 | 否（⑨ 必做） |

## 四、⑧a 报告就绪清单 / 必须登记项

**必须采用/避免的结论口径**
1. 结论仅在 H-1-A 路径下表述：**「在该前提 P、该装置与统计分辨率内，L/T 证据满足 (a)(b)(c)；但生产解析器接线因 CONTRACTS 记录类覆盖边界冲突暂缓，生产 L/T 保持 `unproven`」**。禁止宣称生产 L/T `proven`、禁止暗示 S-G1/S-G8 解锁或门表变化；提升腿仍阻断、本片不代执行。
2. 禁止断电安全/永久/长期/跨前提普遍性措辞；明确 `powerLossCovered=false`，注入 = 真实子进程 `TerminateProcess`（页缓存保留），不是断电恢复。
3. 必须写清前提 P：Windows 本机、本地固定 NTFS、`windows && c6slot`、`PrebuildReplaySlots` 四槽激活、单主机、探针 0、50 轮（L 25 + T 25，5 切点 × N=5）；写明 **N=5 单侧统计边界**，不得以「未观测到丢失」单独兑现 `proven`。
4. 不得把 `dispatched-unknown` 称作 replay-store 级 `unknown-block`：前者 = 单槽头已提交（payloadLen>0），后者 = R-only 状态；`absent` = 未提交/空槽（含未提交尾部冻结为 absent，不判 corruption）；corruption 一律 fail-closed。
5. 明确 L/T 与 R/C 三类互不外推、各自独立复算；R/C 证据仍为 P134 单条、P136 五十轮 plain-link 证据不外推 L/T（R4）；launch-identity/terminal-closure 不在覆盖范围且未放行。
6. 明确区分力门读数（负 20/20 absent、正 10/10 dispatched-unknown）与机制证据（仅由 marker trace 的 header-written/header-synced 格给出 5/5+5/5），不以后 kill 态充当机制证据。
7. 登记 P138 残余收口：F-4（③ 专测收口）、L-1（② 清理顺序收口）、L-3（未接线、本片不动）、M-2（schemaVersion/7 字段不变、旧 set fail-closed 维持）；P136 rig/证据零 diff 不重建。
8. 登记 H-1-A 与 P140 候选（未启动）、ADR-065（已登记 CN/EN）、CONTRACTS/准则/门表/schemas/fixtures/`tools/gates/**` 零改动、生产解析器零改动、c6slot 仍恰 1 条 R/C、默认构建恒空集。

**证据包与 ⑨ 必须做的事项**
- 归一 R-1 的 5 个文件编码；把 `integration-evidence` 157 件原样入包（或按既有 pack 约定放置），并确保 G8-b：`MANIFEST` 条目集 = `SHA256SUMS` 条目集 = pack 全部 payload（除两元数据件）；逐件 SHA-256 重算通过；G8-a 路径形状合规、G8-c（若写编码映射段）哈希核对。
- 归档 ②/③/⑤/⑥/盲审/⑦/⑧ 全部回执（六字段）与最终两 shell `Test-P139Rig` 48/48 日志、`Get-P139Verdict` 双 shell 输出、`New-P139Evidence`/归档复验日志、`contracts.txt`（引用其 4/4 与 `contracts.test.js:89` 的 157 断言，不用 `contracts-157.txt`）、gofmt/build/vet/linux vet/go test/c6slot/p136native/selftest 日志。
- 报告对 `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md` 逐句镜像：`sixstage` 围栏五段齐全且结论一致；`artifacts` 围栏 CN/EN 逐字节相同；避免 G6-4「数字 + 行」措辞；检查 `tools/gates/cjk-newwords.txt`（新增 CJK 词可能 unknown 即停报）；numstat 对称；`.md` BOM+LF。
- 明确不声称证据包/归档已最终定稿（当前 MANIFEST 13 条、SHA 过期；R-10）。
- 处理/登记 R-2…R-9：建议至少修 R-1/R-2（报告口径），R-3/R-4 视 ⑥/⑦ 预算决定是否加固复算器并重跑其自测；R-5 作为三态口径偏差如实登记；R-6 若只支持当前环境则在报告注明 pwsh 7.5+；R-7/R-8 在 ⑨ 补日志/负例；R-9 不引用错误日志。

## 五、总体结论

核心交付（真实子进程 50 轮 kill 矩阵、类隔离、允许集、区分力门、机制轨迹、独立 PS 复算、归档 157 件可复验、H-1-A 零生产接线、F-4/L-1/L-3/M-2 收口）**事实成立、证据自洽、无 Medium+ 阻断发现**。剩余为 Low/Info 级：证据文件编码归一、premise 载荷尺寸/统计边界口径补齐、PS 复算器重复键与 requestId 派生钉住、`disproven` 三态缺失、pwsh 7.0–7.4 兼容、负例隔离性与归档日志、MANIFEST/SHA 待 ⑨ 重建。建议按 §4/§5 处置后进入 ⑥/⑦，并在 ⑨ 前清理完毕。

PRE-REVIEW: PASS WITH FIXES