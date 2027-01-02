# 归档件 — ① r1 方案书独立评审（deep-reasoner / DeepSeek V4 Pro）（逐字转录）

- 档案：`04-reviews/01-role1-r1.md`；回执：`06-dispatch-receipts/01-role1-r1.md`
- 来源：本会话 `runSubagent` 最终消息（agentName=`deep-reasoner`，model=`DeepSeek V4 Pro (deepseek)`），逐字转录、未改写。
- 说明：本件为评审轮次的原样输出；结论行与严重度口径以本件为准。

---

只读评审完成。已核对方案书、起跑消息、判据清单、CONTRACTS C6/附件 C、P139 报告与方案书、P148 报告、全部所列代码文件与准则条款；未创建/修改/删除任何文件，未运行命令。

---

# P149 ① 独立架构评审（r1，1+1 第 1 读）

输入（磁盘为准）：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md`、`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/00-briefing.md`、`input-list.md`、`docs/CONTRACTS.md`（C6 判定路径/附件 C/记录类覆盖边界）、`docs/DELIVERY_DIRECTIVE.md`（§5.2/§7.5/§7.7/§12.4⑬/§13.1/§1.8.2）、P139 报告与方案书、P148 报告 §7.2/§15，及 `internal/adapters/` 下 9 个代码文件。

## 重点核查逐项结论（A–H）

- **A**：十项全齐——五切点 × 每类 N=5（§B）、三要件映射（§G）、区分力门负 20/正 10（§E）、机制证据 = marker trace + 实际令牌（§F）、载荷实测冻结且明写不沿用 P139 632/2312（§B/§K-Low）、premise 冻结（§B/§D.2）、45.1% 照录（§G）、独立复算器（§D）、只取证不接线（§H）、P150 交接（§H/§I）。**通过**。
- **B**：只取证不接线口径与磁盘一致——`PrebuildReplaySlots`→`replayPrebuildSlotPaths` 仅返回 R/C/L/T 四槽（`c6_enable.go`）、`prebuild-set.jsonl` 格式与重开核验语义不变、`createReplaySlotWindows`/`writeReplaySlotNoReplace`/`readReplaySlot`/`inspectReplaySlot` 均为生产原语、`RecordLaunchIdentity`/`RecordTerminalClosure` 生产路径仍是 `writeReplayRecordNoReplace` plain 写且门禁拒串不变、`publicationDurabilityProductionEvidence` 磁盘实为 3 条（§A 已正确澄清起跑消息的「1 条」陈旧口径）。合成六槽前提、`productionWiring=not-wired-evidence-only`、证据范围限「槽机制 + 合同路径 + 记录级载荷」均如实声明。**通过**（见 L-3 措辞建议）。
- **C**：可行——`NewAgentRunnerLaunchIdentityRecord`（`launch_receipt.go:319`，ProcessID/StartedAt 为构造输入）与 `NewAgentRunnerTerminalClosureRecord`（`terminal_record.go:241`，RequestID/IntentRecordHash/CompletionHash/SettlementEntryID/SettlementIdempotencyKey/ClosedAt 全为构造输入）均可用固定输入生成确定性载荷；`launchIdentityPath`/`terminalClosurePath` 合同路径存在；`launch-<requestId>` 派生与生产 `agentRunnerLaunchID` 一致。**通过**（见 L-6 字节同一性建议）。
- **D**：允许集五格与附件 C 进程 kill 列逐格一致；corruption fail-closed；三态判定句与 CONTRACTS/P139 一致；`slot-header-written` 为机制观测格、`slot-header-synced` 为正对照，未误入门。**唯一实质缺陷 = orphan 口径**（M-1，见下）。
- **E**：复算器设计（双 shell、不读 verdict 自证、journal prev 链、绑定、负例/变异清单）可机械实现且覆盖关键不变量；存在两处可证伪性小缺口（L-1 磁盘交叉绑定、L-2 matrix 第 5 件未命名）。
- **F**：A-1…A-10 均可机械核验；A-1 证据集 3 条口径与磁盘 `c6_evidence.go` init() 一致，identity/closure 0 条、默认构建空集、不宣称解锁——全部与现状相符；157 件算术成立（150+1+1+5），仅第 5 件 matrix 文件未命名（L-2）。
- **G**：五项候选（a–e）齐全、推荐 + 风险标注齐备；盲审判定正确（§7.7 三触发词命中「停机」+「身份」⇒ 必抽 1，Codex 常规档、⑦ 前、不附清单、另计 +1，与 §7.5 盲审行一致）；⑦ = Sol Max 1+4 字面满额 + Neon Extra High 交叉 1 双腿同环，与起跑授权逐字一致、**未低配**（对照 P148 的 1+2 低配需 OB-37 登记，本片不需）；② 升级条款唯一例外 + ADR-075 登记合规；无越界、无代裁、无擅自扩范围。
- **H**：风险标注诚实——rig 侧六槽预建 vs P150 端点接线、非断电、45.1%、native 不进 CI 均已列；`K-Medium` 以「停点 1 请确认接受」呈列而非自行决定，符合代裁禁令。缺列项见 L-5/L-6/Info。

## 发现清单

- **Medium | §D.4（另涉 §G(a)、§A-3、§D.6、§D.7）| orphan 分类口径与生产实现及 P139 先例冲突、条文内部自相矛盾**：生产 `inspectReplaySlot`/`readReplaySlot` 将「payloadLen>0 但 payload 非严格 JSON」判为 corruption（`replayStoreCorruption`，`agent_runner_replay_store_c6_windows.go` 容器边界严格解码段）；P139 方案书 D 节明确「无真孤儿口径 = 槽 payloadLen>0 但 payload 不可严格解码 ⇒ corruption」。本方案 D.4 先写「坏 JSON ⇒ corruption」、又写「payloadLen>0 但 payload 不可解码 ⇒ orphan」，而 round `state` 闭集（absent/dispatched-unknown/corruption）无 orphan 桶，G(a)/A-3 却要求 orphans=0——术语无生产映射、两条文互斥，② 落地时 PS/Go 双复算器可能对同一文件给出不同分类，伤及本片核心价值（机械确定性）。→ 修法：删除 orphan 独立桶，记录级解码失败与绑定失败一律归 corruption（与生产 loader 一致）；如保留 orphans=0 度量，重定义为「已提交目标槽但其绑定的播种 L/T 记录缺失」的跨记录缺口并注明 rig 恒播种使其不可达；同步 D.7 摘要行、Test-P149Rig 负例清单与 A-3 措辞。
- **Low | §D.4 | 绑定核验仅对 premise 自洽**：目标槽的 `IntentRecordHash`/`CompletionHash` 只与 premise 冻结值比对，未与磁盘上实际播种的 L/T 槽 recordHash 交叉（premise 可自洽而播种记录漂移，复算器无法察觉）。→ 修法：reopen 时经生产 `LaunchReceipt()`/`TerminalIntent()`（c6slot 下走 `loadLaunchIntentSlot`/`loadTerminalIntentSlot`）回读播种槽，把其 recordHash 记入 round.json，复算器据此交叉绑定。
- **Low | §J | 「matrix 5 件」未枚举**：§D.1 仅列 `matrix/plan.json`，P139 体例为 plan/cut/reconcile/verdict 4 件，157 件算术依赖未命名的第 5 件。→ 修法：② 前在方案书列明 5 件名。
- **Low | §B 前提 P | 「六槽激活（P148 扩展后口径）」措辞易被误读**为生产六槽激活（实际为生产四槽激活 + rig 直建两新槽）。→ 修法：改为「生产四槽激活 + rig 以生产 createReplaySlotWindows 在合同路径预建两新槽合成六槽前提」，与 premise 的 `prebuildShape`/`productionWiring` 标签一致。
- **Low | §F 降级臂 | 「跳过 flush #2」返回语义未定义**：若接缝返回 nil，`writeReplaySlotNoReplace` 仍会报告 `slot-header-synced`，与「轨迹止于 slot-header-written」不符。→ 修法：明确 flush #2 返回错误（模拟 flush 失败），使轨迹止于 header-written 且缺 `flush-2-executed`。
- **Low | §H P150 交接 | 清单漏一项**：P148 §15 显式列「`loadLaunchIdentitySlot` 的 `launchId` 校验对齐」，本方案 P150 括注未含。→ 修法：补入。
- **Low | §C.5/§A-6 | 目标载荷与生产 wire 字节同一性未显式断言**，且 premise 是否存放全量 payloadBytes（复算器重推 SHA 的来源）未写明。→ 修法：helper 断言 payload == 生产 wire 字节（既有 `launchWire`/terminal wire 辅助同构），③ 独立复核；premise 写明 payloadBytes 全量或归档 payload 夹具。
- **Info | §A | 起跑消息「仍恰好 1 条 R-C 证据」与磁盘 3 条不符**：方案书已按磁盘实测澄清为 3 条（R-C + launch-intent + terminal-intent）并同步 A-1，处置正确，正向确认。
- **Info | §H | rig 内不得调用 `LaunchIdentity()`/`TerminalClosure()` 生产读接口**：plain 读路径会把槽文件（16B 头 + payload）当 JSONL 读并报 corruption；方案书已全程避开，② 实现时保持。
- **Info | §K/§L-a | 起跑「停止条件 ① 方案揭示 Medium+ 风险 ⇒ 停报」与 §K 自列 Medium 的互动**：§K 各项 Medium 均属已授权边界内且以「停点 1 请确认接受」呈列（不代裁），处置合规；M-1 属方案内部缺陷，经 ① r2 整改复核即可，不构成越界停报。

## 总体结论

**可进入停点 1（条件性）**。无 Critical/High；M-1 为必须整改项——不阻塞停点 1 呈列，但必须在 ② 前于方案书完成整改并由 ① r2（1+1 第 2 读）确认闭合；§K-Medium「rig 侧六槽预建」须在停点 1 裁定中显式确认接受（方案书已正确呈列）；Low 项不阻塞，建议随 r2 一并落地或登记为 ② 实现约束。模型/审查链锁定（⑦ Sol Max 1+4 + Neon Extra High 交叉 1、盲审必抽 1）照起跑授权执行、未低配、无越界代裁。方案书整体质量与 P139 体例相当，证据装置对磁盘现状的匹配经逐项核验成立。

DESIGN: NEEDS_FIXES
