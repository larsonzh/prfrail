---

# P149 S2-IDENTITY-CLOSURE-EVIDENCE · ⑤ 预审 r1 回执（deep-reasoner · DeepSeek V4 Pro · 只读）

## 1. 总体结论

**预审通过：实现与经停点 1 裁定采纳的方案书（`01-proposal-r1.md`）逐条符合，无 Critical / High / Medium 偏离；8 处独立复算（不引用任何报告自述，全部基于磁盘原始工件与原始门禁输出）全部通过；反例分析与可证伪判据成立；授权链可回溯。** 存在 3 条 Low（文档字面口径）与 5 条 Info，均为「最终报告落盘时登记口径」型修复，不要求 ② 返工、不阻断进入 ④。一句话摘要：**50 轮真实子进程 kill 矩阵证据自洽、可独立复算、只取证不接线，生产判定面零改动。**

## 2. 方案书逐条偏离/符合清单

| 方案书条款 | 判定 | 证据位置（独立核对） |
|---|---|---|
| §A 结论与收口口径（3 条证据集、恒 unproven、不宣称解锁） | 符合 | `agent_runner_native_p149_windows_test.go:1425-1439`（helper 断言 identity/closure 恒 unproven）；独立重跑 `TestP134PublicationDurabilityWiringC6Slot` + `TestP141C6SlotIntentGatesProvenIdentityClosureRefuse` 均 PASS（c6slot 3 条、拒绝串逐字、默认构建 0 条） |
| §B 前提 P（Windows/NTFS/fixed/local、process-kill、N=5、powerLossCovered=false、45.1%） | 符合 | `premise.json` 19 字段逐项与磁盘一致；独立复算 `1-0.05^(1/5)=0.4507≈45.1%` |
| §B 矩阵（2 类 × 5 切点 × 5，允许集前 3 absent / 后 2 dispatched-unknown，禁跨类） | 符合 | 独立复算 `matrix/plan.json` 恰 50 条、顺序精确；50 轮 slot.bin 独立分类：每类 absent 15 / dispatched-unknown 10 / corruption 0 |
| §C 落点（4 脚本 + 1 个 `p149native&&windows&&c6slot` 测试文件，无生产接缝新增） | 符合 | `05-impl.diff` 恰 5 文件；`git diff HEAD -- internal docs/CONTRACTS* tools/gates schemas testdata` 空 |
| §C.1-4 四脚本职责（矩阵驱动/独立复算器/证据归档/装置自测，双 shell） | 符合 | `Invoke-P149Matrix.ps1`（ROUNDS=5 钉、路径安全、env 恢复、run.log 无 BOM+LF）；`Get-P149Verdict.ps1`（verdict 最后读、退出码 0/1）；`New-P149Evidence.ps1`（白名单、store 排除、双向 SHA、非覆盖 Move）；`Test-P149Rig.ps1` 107/107 双 shell |
| §C helper 流程（2min self-exit、四槽预建、六槽合成、前置播种、载荷生产构造器、接缝、marker 阻塞等 kill） | 符合 | `TestP149NativeDurabilityHelper` 逐段核对；载荷经 `launchIdentityRecordFor`/`terminalClosureRecordFor` → 生产 `NewAgentRunnerLaunchIdentityRecord`/`NewAgentRunnerTerminalClosureRecord` + `EncodeCanonical`+`\n` 与 wire 逐字节断言（`:985-1045`） |
| §C.8 重开（预检 prebuild-set+六槽 stamp → `PrebuildReplaySlots` 复验零变化 → `readReplaySlot`+生产解码器 → `LaunchReceipt`/`TerminalIntent` 回读前置） | 符合 | `p149InspectReopenedSlot:1217-1362`；`TestP149ReopenPrecheckRejectsMissingPrebuild` 4 子例独立重跑 PASS |
| §D.1-8 复算器（根形状/键集、前提、计划、逐轮、区分力门、三态、双 shell、负例清单） | 符合（见 Low L-3 口径提示） | PS `Get-P149Verdict.ps1:470-640` 分类次序与 Go `p149ClassifySlotBytes:1076-1138` 完全同构；三态规则 Go `:2134-2177` ≡ PS `:1949-2033`；orphan 口径 Go `:2536-2548` ≡ PS `:1689-1703` |
| §E 区分力门（每类 neg 10/10 ∧ pos 5/5） | 符合 | 独立复算每类 neg 10/10 absent、pos 5/5 dispatched-unknown；`discriminationGate=true` |
| §F 机制证据（trace 前缀 + 令牌仅在真实系统调用成功后追加；降级臂 C 不成立） | 符合 | 50 轮 marker trace/mechanisms 逐轮独立核对全对；`TestP149MechanismDegradeFlushNotExecuted` 独立重跑 PASS（flush #2 失败 ⇒ 无令牌 ⇒ C false ⇒ unresolved，「header written ≠ header synced」钉住） |
| §G 三要件与三态（proven 句式限制、禁止句式） | 符合 | 脚本/Go 测试 0 命中禁止句式（独立扫描 5 文件 0 CJK）；verdict `proven` 均为证据级 |
| §H 只取证不接线 + P150 交接（零改动清单） | 符合 | `git status --porcelain` 与 `git diff --name-only HEAD -- internal` 独立复核：仅 4 个台账 .md 修改 + 3 组未跟踪新增；生产/CONTRACTS/门表/schemas/fixtures/gates 判据零 diff |
| §I-§P（链节登记、验证矩阵、风险、停点 1、验收断言、归档计划、结论） | 符合 | 文档 diff（CN/EN 各 +1 对称；REMAINING_SLICES +27/-1 对称）；159 件 = 1+1+4+1+2+150 独立重算 |
| 编码/行尾（.ps1 BOM+LF、.go/.json 无 BOM+LF） | 符合 | 独立字节核：4 个 .ps1 bom=True cr=False、Go 测试 bom=False cr=False；行数 208/2240/330/1517/4644 |

## 3. 独立复算结果（8 处，均基于磁盘原始工件，未引用任何报告自述）

1. **载荷夹具 ↔ premise**：`launch-identity.bin` 390 字节 / SHA-256 `80e573c7…2a10`、`terminal-closure.bin` 519 字节 / SHA-256 `a2a83c10…1ca`，与 `premise.json` 精确一致；两载荷互异、均 >16B、≠ P139 632/2312；均为 canonical JSON + LF（顶层键 `identity|recordHash|schemaVersion` / `closure|recordHash|schemaVersion`）。
2. **载荷字段交叉绑定**：`launchId=launch-request-p149-li`（=`launch-<requestId>`）、`requestId`、`intentRecordHash`、`completionHash`、`recordHash` 与 premise 三固定 hash（`94675461…`/`f3f736a3…`/`f3e0ab26…`）及 fixture recordHash（`30a4fe4c…`/`d35af2f1…`）全部一致。
3. **plan.json**：恰 50 条、顺序 = 类 × 五切点 × 1..5、roundId 精确（首尾与抽样本 `launch-identity-slot-created-1` … `terminal-closure-slot-header-synced-5`）。
4. **journal.jsonl**：50 条、seq 1..50 连续、prev 链全成立（首条 prev 全零）。
5. **50 轮 slot.bin 独立分类**（正确次序：magic → payloadLen==0 冻结 absent → bound/总长 → 严格 JSON → 类字段 → fixture 字节/SHA）：每类 `absent 15 / dispatched-unknown 10 / corruption 0`，与 reconcile 一致；journal `slotSha256` 50/50 绑定。关键实证：`slot-written` 轮磁盘 = 406 字节（16B 头 + 390B 尾、payloadLen=0）正确判 absent 而非 corruption，与 `CONTRACTS.md:315`「payloadLen=0 ⇒ 中间态冻结为 absent，不判 corruption」一致。我以错误次序（先查总长）复算即产生 20 轮 corruption，证明该次序是有区分力的真约束（见反例判据 A）。
6. **round/marker/journal/cut 交叉绑定**：五切点抽样 + 全量 50 条 cut.json：pid、roundSha256、markerSha256、killed=true、exitCode=1、error/killError/reapError 空、trace/mechanisms 逐轮精确（`slot-header-synced ⇒ [flush-1-executed, header-write-executed, flush-2-executed]` 等）。
7. **reopen 交叉绑定 50 轮**：`prebuildSetConsistent=true`、`sixSlotPrebuildComplete=true`、`prerequisiteIntentPresent=true`、`prerequisiteIntentRecordHash` 与 premise 固定值一致（`bad=[]`）。
8. **归档/复制/双 shell**：`rounds/<id>/slot.bin` ≡ store 目标槽逐字节（抽样 3 轮）；每轮 store 恰 7 文件（prebuild-set + R/C/L/T 四槽 + 两合同槽）；双 shell verdict 输出 4 份 379 字节 SHA-256 全等 `ad1460f5…`、selftest 2 份 4510 字节 SHA-256 全等；45.1% = `1-0.05^(1/5)` 复算成立。

## 4. 反例分析（并发/崩溃/边界）与可证伪判据

- **判据 A（分类次序可证伪）**：删除 Go `p149ClassifySlotBytes` / PS `Get-P149SlotClassification` 中「payloadLen==0 优先于总长检查 ⇒ absent」分支，则 slot-written/slot-data-synced 全局 20 轮中间态（16B 头 + payload 尾）被误判 corruption ⇒ `corruption>0` ⇒ 顶层 fail-closed `unresolved`。我已用错误次序实测复现（20 轮 corruption），正确次序 0。
- **判据 B（机制证据只读 trace，不读最终态）**：若复算器以 kill 后最终态 `dispatched-unknown` 充作 header-written 轮的机制证据，`TestP149MechanismDegradeFlushNotExecuted`（flush #2 失败、头已提交但缺 `flush-2-executed`）将错误兑现 C；该测试现有断言 `mechanismEvidenceOK(header-synced)=false ⇒ requirementC=false ⇒ unresolved` 必失败。同理 `negative-mechanism-missing-flush-2` / `negative-trace-tampering-remove-header-synced` 负例失效。
- **判据 C（复算器不读 verdict 自证）**：若信任 `verdict.json` 自证，`negative-cut-mismatch` / `negative-reconcile-mismatch` / `negative-reconcile-state-count-tamper` 等篡改负例（rig-selftest 均 PASS）全部失效。
- **kill 时序竞态**：marker 原子写（临时文件 + rename）后 helper 裸 sleep 阻塞，kill 恒发生在 stage 完成态定格之后；无 marker 轮（helper 提前崩溃/退出）⇒ `killed=false` ⇒ 轮无效不计有效轮（`p149RunRound` reason 记录，若计入则 A-2 计划精确匹配失败）；kill 时 helper 已退出（`ErrProcessDone`）⇒ 不注入；2 分钟 helper self-exit 守卫兜底孤儿（与 30s 父超时分离）。
- **失败闭锁**：Go `p149TopVerdict` 先查 `global.Corruption>0 ⇒ unresolved`（PS 同构 `:2013`），corruption 覆盖可归属反例，与 CONTRACTS「corruption 一律 fail-closed，且不作为 disproven 反例」一致；`TestP149VerdictStateRules` 覆盖。
- **PS 5.1 兼容**：`static-no-inline-if-subexpr-*`、单元素数组根退化负例（`*-single-element-array`/`*-wrapped-array`）、`-DateKind` 能力探测（PS 5.1 / 7.5+ 可用、7.0-7.4 fail-closed）已在头注登记；PS 5.1 selftest 107/107、verdict 与 pwsh 逐字节一致。
- **边界覆盖**：越集状态（`slot-written ⇒ dispatched-unknown`、`synced ⇒ absent` 后者为可归属反例 ⇒ disproven）、premise 篡改（hash/字节/SHA/prebuildShape/productionWiring/powerLossCovered）、journal 链断、marker/slot 摘要失配、store 归档排除、跨类混算（`negative-cross-class-mixing`）均有负例且全过。

**§7.2.1 三档等价口径显式声明**：`Test-P149Rig.ps1` 的 `positive-fixture-verdict` 合成夹具**非等价替代**（不是真实子进程 kill 证据，仅装置自测，不充主矩阵，不得判充分）；主证据 = `impl-matrix` 与 `matrix-recheck` 两次真实运行（run.log、50 轮 store、真实 PID/exitCode）；③ Python 独立复算与我的独立复算为**等价档独立锚点**。未发现任何以测试/文档变更本身充当实现正确性依据的情况。

## 5. 发现清单

无 Critical / High / Medium。以下 Low/Info 均为登记型修复（最终报告落盘时声明口径），不要求改码、不阻断 ④。

**Low**

| SEVERITY | file:line | 被违反的句子（逐字引用） | 最小修复 |
|---|---|---|---|
| Low | `internal/adapters/agent_runner_native_p149_windows_test.go:266-268` | 「round.json 另记 `class`/`stage`/`cut`/`roundIndex`/`requestId`/`pid`/`killed`/`exitCode`/`markerSha256`/`slotSize`/`slotSha256`/`headerMagicOk`/`headerPayloadLen`/`error`/`killError`/`reapError` 等」（方案书 §C） | `error`/`killError`/`reapError` 以 `omitempty` 省略（50 轮均无此三键）；两套复算器将缺省视为空、出现时要求空字符串，语义等价。最终报告登记该口径（与 ③ L-1 同） |
| Low | `tmp/…/05-proposal.md` §D.7（`01-proposal-r1.md:105-106`） | 「双 shell 输出一致：PS 5.1 与 pwsh 7.7.1 均输出同一规范摘要行（`classes=..., A/B/C=..., neg=20/20, …`）」 | 实际输出为 P139 风格 4 行（`P149 VERDICT OK` + 每类 `CLASS …` + `GATE …` + `VERDICT proven`），字段内容等价、双 shell 逐字节一致；② 任务包明确要求 P139 风格。最终报告登记输出格式与 §D.7 示例的差异（不改为单行，否则破坏双 shell 一致性验证） |
| Low | `tmp/…/05-proposal.md` §D.1（`01-proposal-r1.md` §D.1） | 「根形状/键集/类型严格校验：`premise.json`、`matrix/plan.json`、…；拒绝 null/数组/标量根、…」 | `matrix/plan.json`（与 `cut.json`）权威形状恰为 JSON 数组根（`Get-P149Verdict.ps1:1138` `-RootShape array`；负例 `negative-plan-wrapped-array` 期望「root must be a JSON array of objects」）。文字笼统，实现按每文件权威形状执行且正确。最终报告登记该口径 |

**Info（另列）**

| 项 | 位置 | 说明 |
|---|---|---|
| I-1 `-Root` vs `-EvidenceDir` | `02-implementer-report.md`（② 报告） | 脚本仅 `-Root`（`Get-P149Verdict.ps1:44-47`），符合方案书 §C.2 权威规格；② 报告命令写法错误 |
| I-2 PS `ConvertFrom-Json` 不拒重复键 | `Get-P149Verdict.ps1:32-42` 头注 | 已登记 Go `evidence.Canonicalize` 严格权威 |
| I-3 归档不含 `store/` 前置 L/T 字节 | 方案 §C.8/§D.4；`New-P149Evidence.ps1` | 已披露设计边界；现场由 Go rig 经生产 `LaunchReceipt()`/`TerminalIntent()` 回读并逐轮核对 `bad=0` |
| I-4 ② 报告未重述 45.1% 与「不得跨格/跨类合并外推」 | 方案书/契约已照录 | A-10 最终报告落盘必须照录 |
| I-5 `04-gofmt.txt` 命中 P135 tmp 遗留 2 文件 | `tmp\P135-S2-REAL-DISPATCH-PILOT\{gen,probe}\main.go` | 非本片引入（P135 tmp 属只读复用清单）；本片新增 Go 文件 `gofmt -l` 空、退出 0 |

## 6. 授权可回溯性核对

- **起跑**：用户 2027-01-02 点名转正启动（台账 P149 段起跑登记，四要素留痕）✓
- **停点 1 裁定**：`02-stop1-ruling.md`（用户 2027-01-02 真实裁定，四要素齐全：裁决人=用户 / 日期 / 理由 / 依据=五项候选回执+方案书+① r1 整改）；a=采纳方案书（含 M-1/L-1…L-6 整改）、**K-1-A**（rig 侧六槽预建边界、只取证不接线、P150 承接）显式确认；b/c/d/e 照采锁定 ✓
- **① 闭合**：`04-reviews/02-role1-r2.md` 存在（裁定要求「① r2 于 ② 前确认闭合」）✓
- **本预审**：属裁定锁定轮次 e「⑤ V4 Pro 1+1」的 r1，未加轮 ✓
- **Git 纪律**：`git status --porcelain` 独立复核仅见工作区未提交改动，无 commit/push 痕迹；本回执不执行任何提交/推送 ✓
- **只读纪律**：本预审未修改、创建或删除任何文件（含 `tmp/`），全部结论基于磁盘原文与包内原始输出 ✓

## 7. 说明

- A-8（最终证据包 MANIFEST/SHA256SUMS 全包一致）、A-9（三作用域门禁 / SELFTEST 849/849 / contracts 4/4 / G4b / G6-4 / 冻结件恒等）、A-10（报告对/台账完成段/ADR-075/⑩ 报授权）属 ⑧a/⑨/⑧b/⑧c/⑩ 阶段，本预审阶段未执行、不属发现；`New-P149Evidence.ps1` 真实数据试跑（159 件、0 store、双 shell 可复算为 proven）与 `matrix-recheck` 复跑已提供机制级支持。
- 3 条 Low 的最小修复均为「最终报告落盘登记口径」，不需要 ② 返工、不改任何代码，主控可在 ⑩ 落盘时一并登记。

PRE-REVIEW: PASS WITH FIXES
