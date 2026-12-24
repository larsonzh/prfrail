# P138 报告：S2-LT-DURABILITY-SLOT-WIRING（L/T 槽容器接线 · 实现类 · 高风险 · 停于 ⑩ 报授权）

- 切片：`S2-LT-DURABILITY-SLOT-WIRING`（P138；来源 = v117 快照 §四/§六「下一项 = 待用户点名新方向」+ 台账 P137 段 P138 接线片候选登记（2026-12-24 送达）+ 用户 2026-12-24 点名）· 分级 `[SLICE]` · 实现类（槽发布函数族扩展 + 预建全集扩展 + 读取按槽头分派）· 规模 M-L · **高风险**（触生产 replay-store 写路径 / 平台原语 / 并发 no-replace 语义）
- 日期：2026-12-24 起跑、2026-12-25 收尾 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `82c5913` · 准则 v1.99（未改）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4 基线）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读（1+1，余 1）· ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派（初始 + fix1–fix7 + fix7.1）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 次（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 2 次（r1/r2）· ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 3 次（额度 3/3 用尽；r3 PASS）· 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 次 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 5 读（1+4 用尽）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 次（独立输入包）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · 批量辅助 GLM 未派（未派如实登记）· 探针 0
- 边界：零 CONTRACTS / 准则 / 门表 / schemas / fixtures（157）/ `tools/gates/**` / P136 rig 与冻结证据改动；不取证、不增证据；不宣称 S-G1/S-G8 解锁或平台等级升级；L/T 恒 `unproven`；未执行 commit / push（停于 ⑩ 报授权，仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；本片只完成 L/T 槽容器接线与行为守恒，L/T 仍恒 `unproven`（证据片 P139 承接），不宣称任何等级升级或门解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现类（`[SLICE]`）；M-L；高风险；Windows `c6slot` 构建面 L/T intent 槽读写接线、四槽预建（F-4）、读取按槽头分派、F-3/F-7 落地；默认构建逐字节不变 |
| 停点 1 | 用户 2026-12-24 真实裁定：a = 采纳 `01-proposal-r1.md`，M-1 = 最小改造 P136 helper（L/T 不 prebuild、plain-link；P136 冻结证据不动）、M-2 = 接受旧 2 槽 prebuild-set 重开 fail-closed、⑦ 锁定复核 1+4 + Neon 交叉 1；b/c/d/e 按候选采纳 |
| 停点 2 | 用户 2026-12-25 双确认：R/C 共享原语两项可观测错误路径例外授权（仅 windows c6slot；(a) 锁竞争读取有界等待 5 秒/次、耗尽报 `ErrAgentRunnerReplayStoreConvergence`；(b) 异常叶节点返回 `ErrAgentRunnerReplayRootUnsafePath`；报告 §8 登记、不单独立 ADR、不得作先例）；⑦ 1+4 用尽收尾采纳方案 A（fix7.1 + 确定性复核闭合 r5 测试竞态、不追加 r6）；Neon 交叉 1 覆盖最终 diff；推送后观察 CI ubuntu Race 腿 |
| 实现结果 | L/T intent 全读写点接入三条件分派；identity / closure 禁迁；四槽预建 `[request, completion, launch, terminal]`；`prebuild-set.jsonl` 保持 7 字段/schemaVersion `"1"`；空 L/T 槽 absent；缺槽/旧 set fail-closed；F-7 精确路径隔离；行为守恒与 P134 降级语义不变 |
| 审查链 | ③ 正式结论 `TEST: DONE`（实质 Low/Info）· ⑤ r1 `PRE-REVIEW: PASS WITH FIXES` → r2 `PRE-REVIEW: PASS` · ⑥ r1/r2 `FINDINGS`（I-1 High、I-2/I-3 High 定性、I-4 Medium、I-5 Medium）→ r3 `INDEPENDENT SCAN: PASS` · 盲审 1（1 High 已入索引 + 1 Medium 按 M-2 接受 + Low/Info）· ⑦ Sol r1–r5 `FINDINGS`（F-1/F-2/F-6 Medium 已闭；r5 残留测试竞态按停点 2 方案 A 以 fix7.1 + 主控确定性复核闭合）· Neon 1 `CROSS-REVIEW: PASS`（3 Low 已登记） |
| 门禁 | ⑨ 最终读数见 §9（tree / index / ci 三作用域、SELFTEST、gofmt/build/vet/linux vet、全量默认测试、c6slot 构建面测试、console、p136native 聚焦、npm contracts、双语对称、G4b `unknown=[]`） |
| 计量 | 探针 0；R = 0、D = 0；⑥ 3/3 用尽；⑦ Sol 1+4 用尽 + Neon 1；GLM 0/3 未派已登记；ADR-065 未触发（② 升级条款未触发） |
| 收口 | 停于 ⑩ 报授权（主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；本片未执行提交或推送；§12 为回填槽 |

## 2 停点裁定（2026-12-24 / 2026-12-25）

- 停点 1 转录：`docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling.md`；候选：`02-stop1/02-stop1-candidates.md`；方案书：`01-plan/01-proposal-r1.md`。
- 停点 2 转录：`docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling-2.md`；性质 = 用户真实裁定，非自动回复。
- 停点 2 例外登记义务（报告 §8 逐项）：两项 R/C 可观测错误路径变化仅限 Windows `c6slot` 构建面；改前/改后错误串逐字登记；默认构建 / 普通路径 / 耐久判定 / P134 降级语义零变化断言；不单独立 ADR（ADR-065 仍仅 ② 升级条款触发时用）；不得作先例。
- 停点 2 收尾义务：不追加 ⑦ r6；Neon 交叉 1 覆盖最终 diff（已实派）；推送后观察 CI ubuntu Race 腿（`go test -race`）作为机器复核，Race 腿红 ⇒ 停报，不得静默处理。

## 3 变更概要

### 3.1 生产代码（`internal/adapters/**`，仅槽接线面）

| 文件 | 变更 |
|---|---|
| `internal/adapters/agent_runner_replay_store.go` | 新增 L/T 槽读 hook 与三条件分派 `readLaunchIntentLocked` / `readTerminalIntentLocked`（回落 seam 变量保测试 patch 兼容）；抽取 `publishReplaySlotOrPlain` + 新增 `publishReplayLTNoReplace`；`PrebuildReplaySlots` 注释更新为四槽；`PublicationDurabilityFor`/resolver/证据集零改动 |
| `internal/adapters/agent_runner_replay_store_c6_windows.go` | init 安装 L/T 槽读 hook；`loadLaunchIntentSlot` / `loadTerminalIntentSlot` 镜像 R/C（decode/requestId 错串逐字一致）；`classifyReplaySlotFile` 先读 16B 头（`payloadLen==0` 即 absent，非零才单次 `Stat` 核总长）；`readReplaySlotAt` 对 `ERROR_LOCK_VIOLATION` 有界等待（5 秒/次）耗尽报 `ErrAgentRunnerReplayStoreConvergence`；`readReplaySlotPayload` 定长读；`openReplaySlot` 实际 I/O 句柄仅 `FILE_ATTRIBUTE_NORMAL\|FILE_FLAG_OPEN_REPARSE_POINT`（绝不带 `BACKUP_SEMANTICS`），失败分支由 `probeReplaySlotLeafUnsafe`（`FILE_READ_ATTRIBUTES` + `OPEN_REPARSE_POINT\|BACKUP_SEMANTICS`，立即关闭、不返回）分类；`verifyReplaySlotHandle` / `replaySlotLeafUnsafe` 对 reparse / 目录 / 设备返回 `ErrAgentRunnerReplayRootUnsafePath`；测试 seam（`slotBeforePayloadWriteFn` / `replaySlotReadLockObservedFn` / `replaySlotReadWaitLimit`）生产恒 nil |
| `internal/adapters/agent_runner_replay_store_c6_enable.go` | `replayPrebuildSlotPaths` 固定返回 `[request, completion, launch, terminal]`；`prebuild-set.jsonl` 7 字段/schemaVersion `"1"` 不变（F-4）；首建/重开核验自然覆盖四槽；`prebuildReplaySlots` 入口失败复验仅降 `publicationDurability`、**不清 `slotsActive`**（P134 降级语义保持）；旧 2 槽 set 重开因缺 L/T 槽报 `declared prebuilt slot is missing`（M-2） |
| `internal/adapters/agent_runner_replay_store_launches.go` | L intent 全部读点（初始读、碰撞环、`LaunchReceipt`、identity 前 intent 读）走 `readLaunchIntentLocked`；发布走 `publishReplayLTNoReplace`；identity 路径、门禁顺序、拒绝串不动 |
| `internal/adapters/agent_runner_replay_store_terminals.go` | T intent 全部读点（初始读、碰撞环、`TerminalIntent`、closure 前 intent 读）走 `readTerminalIntentLocked`；发布走 `publishReplayLTNoReplace`；closure 路径、门禁顺序、拒绝串、既有幂等比较不动 |

### 3.2 测试与证据

- 新增 `internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go`（`//go:build windows && c6slot`）：L/T 槽形状与 plain 记录逐字节对照、空槽 absent、二次写拒绝（含原语 `fs.ErrExist`）、四槽预建幂等与不重建（`slotCreateFn` 零调用 + `os.SameFile`）、缺 L/T 槽 corruption、创建失败 fail-closed、校验顺序、未证门禁零写与完整拒绝串、F-7 混存双向隔离、重开恢复、瞬态读锁重试、提交窗口不误报 corruption、跨提交窗口确定性测试、锁耗尽 convergence、reparse/junction/目录叶节点拒绝。
- 扩展 `internal/adapters/agent_runner_replay_store_c6_windows_test.go` 四个 `TestC6Prebuild*` 至四槽；`TestC6PrebuildSetRecordFieldsAreExact` 7 键断言不动。
- `internal/adapters/agent_runner_replay_store_c6_noop_test.go`：非 Windows 断言 L/T 读 hook 为 nil；Windows 默认构建安装惰性原语但 `replayStoreSlotEnabled=false`。
- `internal/adapters/agent_runner_native_p136_windows_test.go`（M-1）：P136 native helper 仅 L/T 不 prebuild、`publicationDurability=Proven` + `slotsActive=false` 走 plain-link；重开期望未激活/未证、root `{requests,targetDir}`、无 prebuild-set；`p136ObserveSlot` 删除；P136 冻结 rig/证据零改动。
- `internal/console/runtime_agent_e2e_test.go`：c6slot 预建后零 spawn 断言精确核对 L/T 空槽名与 16 字节头、拒绝其它文件与已提交载荷、`runs/` 恒空（fix2 闭合 ⑥ I-1）。

### 3.3 文档与登记

- `docs/t027/REMAINING_SLICES{,_EN}.md`：P138 段闭环（停点 1 / 停点 2 / 完成记录 / 状态行 / 标题状态）；CN/EN numstat 对称。
- `docs/DEV_PLAN{,_EN}.md`：P1.9 P138 条目翻 `[x]` 并登记停点 1 / 停点 2 已裁定、已完成（停于 ⑩ 报授权）；CN/EN 对称。
- 报告对：`docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md`；证据包：`docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/`（含 MANIFEST + SHA256SUMS）。
- 未改：`docs/CONTRACTS{,_EN}.md`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99）、`docs/validation/s1-exit{,_EN}.md`、`schemas/`、fixtures（157）、`tools/gates/**`、`tools/p136-rig/`、P125–P137 报告对与证据包、v117 及更早快照、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`。
- 未立 ADR：ADR-065 保留给 ② 升级条款，未触发；`tools/gates/cjk-newwords.txt` 未改（G4b `unknown=[]`，改写规避）。

## 4 执行流水线

- 步骤链：0 → ① 实现方案书 → 停点 1（用户裁定）→ ② 实现（必派，初始 + fix1–fix7 + fix7.1）→ ③ 契约事实核对（必派）→ ④ 主控集成 → ⑤ 1+1 → ⑥ 3 次（额度用尽）→ 盲审 1 → ⑦ Sol 1+4（用尽）→ Neon 交叉 1 → 停点 2 双确认（用户裁定）→ ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报授权。
- 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿为真实测试）；探针 0；提升腿由用户本人执行、本片不代执行。
- 返工与临时件：R = 0、D = 0；fix1–fix7.1 为审查整改轮，均在本片授权链内；GLM 未派（如实登记，未用于批量辅助）。
- 异常观察：预-⑨ 全量 c6slot 适配器测试在默认 10 分钟测试超时下于既有 `TestP133AdmissionStateScriptContractWindows` PowerShell 子测超时（环境 PowerShell 启动缓慢，非本片代码回归；默认构建同测通过）；以 `-timeout 30m` 复跑全包 PASS（598.874s），见 §9 与证据日志；未改代码、不计 R。

## 5 证据包与校验

- 证据根：`docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/`；含步骤 0 件（00-briefing / freedom-list / input-list）、01-plan、02-stop1（候选 + 停点 1 裁定 + 停点 2 裁定）、03-verify、04-reviews（③⑤⑥盲⑦Neon⑧）、05-gates、06-dispatch-receipts（OB-161 六字段）、MANIFEST.md、SHA256SUMS.txt。
- 包自洽：`MANIFEST.md` 归档条目集合 ≡ `SHA256SUMS.txt` 条目集合 ≡ 包内载荷文件集合（剔除两元数据文件）；逐条 SHA256 与记录一致；编码归一记录随包；MANIFEST/SHA256SUMS 于 ⑧b 生成后由 ⑨ 复验（G8 最终读数见 §9）。
- 审查输入包：Neon 交叉 1 使用独立输入包（`tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/07-cross-neon/`，含 `input-list-neon.md`、`final.diff`、`git-status.txt`、契约、停点裁定与最终门禁日志；未含前序评审报告）；⑦/⑥/⑤ 输入包按阶段落盘于 `tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/`（⑧c 清除），最终证据由 `04-reviews/` 归档件与 `05-gates/` 日志承载。
- 回执件逐次落盘于 `06-dispatch-receipts/`（OB-161 六字段，含 `startedAt`）；⑧a / ⑧b 回执在对应 dispatch 后补入。

## 6 审查链与结论摘要

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① 方案书 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | 方案书（接线点、四槽预建 F-4、读取分派、行为守恒、测试矩阵、F-3/F-7 落地） |
| ② 实现 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 9（初始 + fix1–fix7 + fix7.1） | 按停点 1 实现；fix1 修注释/死代码；fix2 修 console 零 spawn 断言（⑥ I-1）；fix3 回退 slotsActive 清零（I-5）；fix4/5 修锁等待、头优先分类、叶节点拒绝与 BACKUP_SEMANTICS（⑦ F-1/F-2/F-6）；fix6 确定性跨提交同步；fix7/fix7.1 测试清理竞态闭合 |
| ③ 契约事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 正式结论 `TEST: DONE`（末行；首行 `TEST: PASS WITH FINDINGS` 为同一报告内标题，按闭集末行取正式结论）；F-1/F-2 Low、F-3/F-4 Info |
| ⑤ 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 2 轮（工具调用 3 次） | r1 `PRE-REVIEW: PASS WITH FIXES`（R-1…R-7，无 Medium+）→ r2 `PRE-REVIEW: PASS`；r2 另有一次无输出工具重发（未形成额外轮次/结论，如实登记） |
| ⑥ 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 3（额度 3/3 用尽） | r1 `INDEPENDENT SCAN: FINDINGS`（I-1/I-2/I-3 High、I-4 Medium）→ r2 `FINDINGS`（I-1/I-4 核心闭合、I-5 新 Medium）→ r3 `INDEPENDENT SCAN: PASS` |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1 | 1 High（新测试文件未入版本控制，已 `git add` 闭合）+ 1 Medium（旧 2 槽 prebuild-set 兼容，按停点 1 M-2 接受）+ Low/Info |
| ⑦ 主读 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 5（1+4 用尽） | r1 `FINAL REVIEW: FINDINGS`（F-1/F-2 Medium、F-3/F-4/F-5 Low）→ r2 `RE-REVIEW: FINDINGS`（F-1/F-2 测试缺口 + 新 F-6 Medium）→ r3 `RE-REVIEW: FINDINGS`（F-6 闭合、F-1 Medium + F-2 Low）→ r4 `RE-REVIEW: FINDINGS`（清理超时竞态 Medium）→ r5 `RE-REVIEW: FINDINGS`（跨子测竞态 Medium）；r5 后按用户停点 2 方案 A 以 fix7.1 + 确定性复核闭合 |
| ⑦ 交叉 | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: PASS`（无 Critical/High/Medium；3 Low：L-1 另一测试失败路径清理竞态、L-2 短头二次 `Stat` 字面冗余、L-3 Race 覆盖面/PathError/P139 前置注记；均登记） |
| ⑧ 文档 | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2 | ⑧a `DOCS-A REVIEW: FINDINGS`（4 Major + 4 Minor，DA-1..DA-8 均已整改）；⑧b `DOCS-B REVIEW: FINDINGS`（0 Blocker / 0 Major / 4 Minor 时点项，DB-1..DB-4 已闭合；见 `04-reviews/08-docs-b.md`） |
| GLM 批量辅助 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 0（未派） | 未派，如实登记（无 GLM batch 产物与回执） |

### ⑥ r3 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
1. I-1 成立：零生成断言在 c6slot 下精确校验 L/T 槽名、16 字节头、未提交状态和空 `runs/`；多类拒绝测试已 PASS，见 [runtime_agent_e2e_test.go](internal/console/runtime_agent_e2e_test.go#L626)。
2. I-4 成立：入口只降 `publicationDurability`，不清零 `slotsActive`；成功 prebuild 后仍保持激活，见 [agent_runner_replay_store_c6_enable.go](internal/adapters/agent_runner_replay_store_c6_enable.go#L131)。
3. I-5 已闭合：精确跑 [P134 回归测试](internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go#L319)，包含并发读/失败 re-validation，结果 PASS；失败降级后 R/C State 为 absent。
4. I-2 成立：P136 helper 明确保持 plain-link、不 prebuild、`slotsActive=false`，见 [agent_runner_native_p136_windows_test.go](internal/adapters/agent_runner_native_p136_windows_test.go#L892)。`tools/p136-rig` 与 P136 冻结证据包均零 diff。
5. I-3 成立：终端 `sameTerminalSettlementPlan` 与 HEAD 文本哈希完全一致；当前 diff 仅替换 L/T 读写分派调用，既有 existing/collision 比较逻辑未改，见 [agent_runner_replay_store_terminals.go](internal/adapters/agent_runner_replay_store_terminals.go#L297)。定性为范围外观察项成立。

无任何新增范围内 Medium+ 发现。

## Section C
- 聚焦 adapters：PASS，包含 C6LT、C6Prebuild、P134、P136 正则。
- 精确 P134/LT 回归：全部 PASS，包括 `TestP134C6SlotDurabilityReadsAndDowngradesAreLocked`。
- console c6slot拒绝套件：全部 `TestAgentRunnerAssemblyRefuses*` PASS。
- `go build ./...`：PASS。
- `go vet ./...`：PASS。
- `go test ./... -count=1`：PASS。
- gofmt：无未格式化文件；`git diff --check`：无问题。
- 编码/EOL：35 个相关路径中 PASS。
- `git diff --stat`：13 个 tracked 文件，431 additions、194 deletions；P138 evidence 与新 LT test 为未跟踪文件，未计入。

## Section D
UNCOVERED：
- 无本片范围内未闭合 Medium+ 问题。
- I-4 与 I-3 为既有行为守恒观察项，已确认不属于本片缺陷。
- 未发现新增定性需升级或复扫的问题。

## Section E
声明：本轮为只读独立扫描 r3；未 edit、未 commit、未 push；结论基于磁盘文件、精确回归和构建测试证据。

INDEPENDENT SCAN: PASS
```

> 围栏外登记：⑥ r1/r2 结论为 `FINDINGS`（I-1/I-2/I-3 High、I-4/I-5 Medium）；I-1 已由 fix2 闭合（r2/r3 确认）、I-4 试改后因 P134 回归回退（r3 确认既有语义保持）、I-5 由 fix3 闭合、I-2/I-3 为按停点 1 裁定接受/范围外观察项；详见 §7。

### ⑧a 自查

1. 成本表机械审计：有——`06-dispatch-receipts/` 逐次回执与 §11 计数一致（① 1 / ② 9 / ③ 1 / ⑤ 2 / ⑥ 3 / 盲审 1 / ⑦ Sol 5 / Neon 1 / ⑧ 2；GLM 0），命令与 stdout 存 `05-gates/docs-a-selfcheck.txt`（⑧b 定稿时重跑并复核计数）。
2. 「已处置」`file:line`：有——⑥ I-1 → `internal/console/runtime_agent_e2e_test.go:626`（fix2）；⑥ I-5 回退 → `internal/adapters/agent_runner_replay_store_c6_enable.go:131`（fix3）；⑦ F-1/F-2/F-6 → `internal/adapters/agent_runner_replay_store_c6_windows.go:435` / `:496` / `:530` / `:554`（fix4/fix5）；⑦ r4/r5 测试竞态 → `internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go:1023` / `:1072`（fix7/fix7.1）。
3. 旧口径 grep：有——命令为 `Select-String -Path internal/adapters/agent_runner_replay_store*.go -Pattern 'prebuilds the fixed request/completion slots|p136ObserveSlot\('`（期望无输出）与 `git diff --name-only HEAD`（核对零契约/门表改动），输出见 `05-gates/docs-a-selfcheck.txt`。
4. ⑥ / ⑦ 每轮 Info / Low 全部落入报告：有——对照清单为 `04-reviews/05-pre-review-r1.md`、`05-pre-review-r2.md`、`06-independent-scan-r1.md`、`r2`、`r3`、`07-final-review-sol-r1.md`、`07-re-review-sol-r2.md`…`r5.md`、`07-cross-review-neon.md`；逐项登记见 §7。
5. A-NN 编号完整性：无 A-NN 编号引用（本报告未定义或引用 A-NN），无缺失实体定义。

### 审查输入包摘要（含盲审隔离证明）

- 审查输入：全部阶段以磁盘源码、`git diff HEAD` 原始差异、契约 C6 判定路径、停点裁定与门禁日志为输入；原始 diff 与日志路径在派单提示中给出，非摘要替代。
- 盲审隔离：盲审在 ⑦ 前独立派发，**未附审查清单**、未提供前序 ①⑤⑥ 评审结论，输入仅为最终实现 diff 与任务目标；盲审输出 1 High（新测试文件未入版本控制）+ 1 Medium（旧 prebuild-set 兼容）+ Low/Info；闭合处置见 §7。
- 独立交叉：Neon 输入包明确不含前序评审报告（`input-list-neon.md` 列出 28 个输入件），由独立交叉员自行形成结论 `CROSS-REVIEW: PASS`（3 Low）。

### 可证伪性（机械检查 + 变异检验）

- 正反例映射：新测对 L/T 槽形状、空槽 absent、二次写拒绝、四槽预建幂等/缺槽、创建失败 fail-closed、校验顺序、未证门禁零写、F-7 混存、重开恢复、瞬态锁重试、跨提交窗口、锁耗尽 convergence、reparse/junction/目录拒绝均给出正例与反例断言（`agent_runner_replay_store_c6_lt_windows_test.go` 与扩展后的 `agent_runner_replay_store_c6_windows_test.go`）。
- 回归守卫：⑥ I-1 的 console 零 spawn 断言在预建 L/T 空槽存在时仍要求零 spawn（旧断言会红）；⑥ I-5 的 P134 降级测试在 fix2 清零 `slotsActive` 时实测红、fix3 回退后绿；⑦ F-1 的跨提交测试经 r3/r4 对抗性分析确认无重试版与 Stat-before-header 版均不能误过；fix7.1 外层 `if !t.Run` 使清理超时后不再启动 T 臂。
- 变异/破坏检验：本片未对生产文件执行自动变异工具（环境无相应工具）；对关键修复执行了定向反例构造与独立审查对抗（⑦ r3/r4 对退化版本的分析、Neon 对 fix7.1 清理路径的复核）；本机 `-race` 不可用（无 gcc/cgo），由停点 2 的 CI ubuntu Race 腿补机器复核（覆盖面边界见 §8）。
- 可证伪边界：p136native 仅聚焦运行（非完整矩阵）；L/T 物理注入与断电窗口归 P139；不将静态/审阅结论读作实跑证明。

## 7 发现与处置

| 编号 | 严重度 | 来源 | 发现摘要 | 处置 |
|---|---|---|---|---|
| F-1 | Low | ③ | 校验顺序字面偏差（短文件先报 short header；沿用既有 R/C 原语） | 记录在案（已知边界 §8）；不修冻结原语 |
| F-2 | Low | ③ / ⑤ R-1/R-2/R-4 | 注释范围滞后 + `p136ObserveSlot` 死代码 | 已整改（fix1 更新注释、删除死 helper） |
| F-3 | Info | ③ / ⑤ R-5 | 测试计数（新增测试最终含 fix 后扩展） | 已登记（§3.2 测试矩阵；不复述过时计数） |
| F-4 | Info | ③ / ⑤ R-7 | L/T 并发碰撞环与 publisher 端到端专测缺口 | 记录在案；P139 取证/后续测试承接 |
| R-1 | Low | ⑤ r1 | `PrebuildReplaySlots` 注释仍写 request/completion | 已整改（fix1） |
| R-2 | Low | ⑤ r1 | `c6_enable.go` 降级注释需明确 | 已核对/同步（fix1） |
| R-3 | Low | ⑤ r1 | 校验顺序字面口径 | 记录在案（与 ③ F-1 同项，§8） |
| R-4 | Low | ⑤ r1 | `p136ObserveSlot` 死 helper | 已整改（fix1 删除） |
| R-5 | Info | ⑤ r1 | 测试计数 | 已登记（按最终测试矩阵） |
| R-6 | Low | ⑤ r1 | p136native 聚焦运行未执行 | 已补跑 `-tags "p136native c6slot" -run TestP136` PASS（8.153s） |
| R-7 | Low | ⑤ r1 | 覆盖边界登记 | 记录在案（§8；P139） |
| R-r2 | Info | ⑤ r2 | 观察项：`store.go:246`「The five hooks below」注释 hunk 归属未定（纯注释零语义，登记备查） | 记录在案 |
| R-r2retry | Info | 主控 | ⑤ r2 首次工具调用无输出，重发一次后取得 `PRE-REVIEW: PASS`（未形成额外轮次/结论） | 如实登记（机械读取 26 次 runSubagent vs 25 件回执） |
| I-1 | High | ⑥ r1 | c6slot console 零 spawn 断言未考虑预建 L/T 空槽 | 已整改（fix2）；r2/r3 确认闭合 |
| I-2 | High | ⑥ r1 | P136 rig/verifier 与 M-1 改造口径差异 | 按停点 1 M-1 接受冻结边界（P136 证据不动；§8 登记） |
| I-3 | High | ⑥ r1 | terminal intent 既有幂等比较口径（不比较完整 RecordHash/Facts/DecidedAt） | 范围外既有行为；不改（行为守恒）；r3 确认 |
| I-4 | Medium | ⑥ r1 | 已激活后失败复验 `slotsActive` 语义 | 试改后因 P134 回归回退（fix3）；r3 确认保持既有 P134 降级语义 |
| I-5 | Medium | ⑥ r2 | 失败复验清 `slotsActive` 致 P134 降级测试回归 | 已整改（fix3 回退）；r3 确认闭合 |
| B-1 | High | 盲审 | 新测试文件未纳入版本控制，clean checkout 将缺符号 | 已整改（`git add` 入索引；最终暂存见 §15） |
| B-2 | Medium | 盲审 | 旧仅 R/C 预建现场跨版本重开兼容策略未写明 | 按停点 1 M-2 接受 fail-closed；§8 登记 |
| F-1 | Medium | ⑦ r1 | 槽读取把锁竞争误报 corruption；头/总长跨提交撕裂 | 已整改（fix4/fix5：头优先 + 有界重试 + 定长载荷读）；r3/r4 确认 |
| F-2 | Medium | ⑦ r1 | 预建/重开未核验槽叶节点普通文件 | 已整改（fix4/fix5：句柄核验 + reparse/目录/设备拒绝）；r3 确认 |
| F-2(j) | Low | ⑦ r3 | F-2 残留：junction 重开测试应断言诊断含 `is a reparse point` | 已整改（fix6）；r4 确认闭合 |
| F-3 | Low | ⑦ r1 | ③ F-1 定性成立（校验顺序边界） | 记录在案（§8 已知边界） |
| F-4 | Low | ⑦ r1 | 部分断言弱于声明 | 已整改（fix4 加强拒绝串/空槽断言）；r2 确认闭合 |
| F-5 | Low | ⑦ r1 | DEV_PLAN 停点 1 状态滞后 | 已整改（§3.3 翻 `[x]` / 已裁定） |
| F-6 | Medium | ⑦ r3（r1 残留） | `FILE_FLAG_BACKUP_SEMANTICS` 进入普通槽实际 I/O 句柄 | 已整改（fix5：实际句柄仅 OPEN_REPARSE_POINT，失败属性探针专用 BACKUP_SEMANTICS）；r3 确认闭合 |
| F-1(r5) | Medium | ⑦ r4/r5 | `TestC6LTSlotReadAcrossCommitWindowFromEmptySlot` 清理超时复位全局 seam / 跨子测竞态 | 已整改（fix7/fix7.1：仅确认 goroutine 退出后复位，外层 `if !t.Run` 失败即停不启动 T）；停点 2 方案 A 以确定性复核闭合（不追加 r6） |
| L-1 | Low | Neon | `c6RunCommitWindowReadRace` 失败/超时路径未回收协程即复位 `slotFlushFn` | 记录在案；P139 测试补强时统一收口 |
| L-2 | Low | Neon | 短头二次 `Stat` 可能产生冗余字面（fail-closed corruption） | 记录在案；不阻断 |
| L-3 | Low | Neon | Ubuntu Race 覆盖面/`*os.PathError` 守恒/P139 前置（`p83_security_findings_test.go` skip 解除后将见预建空 L 槽） | 记录在案（§8 边界声明） |
| D-A | Major×4 / Minor×4 | ⑧a | `DOCS-A REVIEW: FINDINGS`（DA-1..DA-8：4 Major + 4 Minor） | 全部已整改（DA-1/2/3/4 正文修订；DA-5/6/7/8 登记与清单补齐；见 `04-reviews/08-docs-a.md`） |
| D-B | Minor×4 | ⑧b | `DOCS-B REVIEW: FINDINGS`（0 Blocker / 0 Major / 4 Minor：DB-1..DB-4 均为时点项） | 全部闭合（归档 08b 两件、重建 MANIFEST/SHA、重跑三作用域门禁并重生成 08a 自查；见 `04-reviews/08-docs-b.md`） |

- 残余开放风险（交 P139 / 后续片）：L/T 槽取证尚未执行（L/T 恒 `unproven`）；L/T 激活态并发碰撞环与 publisher 端到端专测缺口；旧 `prebuild-set` 跨版本重开 fail-closed（M-2）；P136 冻结证据与 rig 口径保持不变（M-1）；P139 前需关注 `p83_security_findings_test.go` 的 skip 条件；物理断电、跨平台长期耐久不在本片前提 P。
- 说明：表中 `D-A`/`D-B` 行在 ⑧a/⑧b 实派后由主控据实补记（发现与闭合证据见对应归档文件）；最终状态以 ⑧b 定稿为准。

## 8 偏离 / 授权例外 / ⑨ 自检

1. 偏离与计数：R = 0、D = 0；无越界改动；临时件闭集 `tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/`（⑧c 清除）。
2. 停点 2 授权例外（逐项登记，仅 Windows `c6slot` 构建面；不得作先例；不单独立 ADR）：
   - (a) 锁竞争读取：改前 R/C 槽在排他槽锁竞争下由 `readReplaySlot`/`inspectReplaySlot` 直接失败并包装为 `ErrAgentRunnerReplayStoreCorruption`，错误串形态为 `%w: slot header read failed at <path>: <cause>` 或 `%w: slot payload read failed at <path>: <cause>`；改后对 `ERROR_LOCK_VIOLATION` 有界等待（5 秒/次），成功则正常返回，耗尽报 `ErrAgentRunnerReplayStoreConvergence`，错误串为 `%w: replay slot <path> read was blocked by the slot lock for 5s`。
   - (b) 异常叶节点：改前槽叶为 reparse / 目录 / 设备时按普通打开跟随或返回原始 `*os.PathError`（可能为 `ERROR_ACCESS_DENIED` 等）；改后路径 `openReplaySlot` / `probeReplaySlotLeafUnsafe` / `replaySlotLeafUnsafe` / `verifyReplaySlotHandle` 返回 `ErrAgentRunnerReplayRootUnsafePath`，诊断逐字为 `%w: replay slot <path> is a reparse point (attributes 0x%08x)`、`%w: replay slot <path> is not a regular file (attributes 0x%08x)` 或 `%w: replay slot <path> attributes unavailable: <err>`；仅当实际打开失败且 `probeReplaySlotLeafUnsafe` 不能打开或分类该叶（或为普通文件）时，调用方保留实际打开返回的原 `*os.PathError`（供 `errors.Is`/`fs.ErrNotExist` 识别）。
   - 零变化断言：默认构建（`replayStoreSlotEnabled=false`）路径、普通无竞争槽路径、`PublicationDurabilityFor(windows,"",Launch/Terminal)` 恒 `unproven`、`RecordLaunchReceipt`/`RecordTerminalIntent` 拒绝串与门禁顺序、P134 降级语义均零变化；授权范围与 `02-stop1/02-stop1-ruling-2.md` 一致。
3. 已知边界（如实登记）：
   - F-3 校验顺序字面：契约列举 `magic → 长度类 → bound`，实现为短文件 → magic → `payloadLen==0` → bound → 总长 → 严格 JSON → decode → requestId；均为 corruption/fail-closed，沿用 P137 前冻结原语，本片不改。
   - M-1：P136 helper 最小改造为 L/T 不 prebuild、plain-link、`slotsActive=false`；P136 冻结 rig/证据/报告零改动、不重建；L/T 槽机制取证属 P139。
   - M-2：旧仅 R/C 的 `prebuild-set.jsonl` 在新二进制重开时因缺 L/T 槽 fail-closed（`declared prebuilt slot is missing`），不升 schemaVersion、不加 slots 字段、无迁移代码；该行为已获用户接受。
   - I-3：terminal intent 既有幂等比较只比较 completion hash 与 settlement plan（不含 `Facts`/`DecidedAt`），系 P137 前既有行为；本片行为守恒不改，登记为观察项。
   - ⑦ F-1 测试覆盖保留缺口（存在 r5 残留、fix7.1 已闭合该特定竞态）、Neon L-1（另一测试失败路径清理）、Neon L-2（短头冗余字面）：均登记，不阻断。
   - Neon L-3：Ubuntu Race 腿不编译 `//go:build windows && c6slot` 文件（如 `agent_runner_replay_store_c6_lt_windows_test.go`），仅对共享层提供 `-race` 覆盖，本报告不得将其读作 Windows c6slot 测试文件的 `-race` 验证；`openReplaySlot` 普通打开失败保留 `*os.PathError` 以便 `errors.Is`/`fs.ErrNotExist` 识别（§8(b)）；P139 前置：`p83_security_findings_test.go` 在 L/T 升 `proven` 后将取消 skip 并遇到预建空 L 槽，P139 需先行处理。
   - ⑧a / ⑧b 发现：见 §7 `D-A`/`D-B` 与归档报告（实派后补记）。
4. ⑧a 自查：四条齐（见 §6 ⑧a 自查），A-NN 无引用。
5. 双语自检：CN/EN 报告对逐段镜像（行数、标题、表格行、加粗与反引号计数一致）；台账/DEV_PLAN 改动行 numstat 对称；编码 UTF-8 with BOM + LF；无 G6-4 数量化过期字面量。
6. ⑨ 自检：⑨ 最终读数见 §9；三条作用域、SELFTEST、基础门禁、c6slot 构建面、console、p136native、contracts、G4b `unknown=[]`、G8 自洽与 G3 对称全部通过后定稿。

## 9 门禁结果

| 项 | 读数（时点） |
|---|---|
| 本地预检 | `gofmt -l internal/adapters internal/console` 空；`go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` 均 exit 0；`go test -count=1 ./internal/adapters/...` PASS（344.151s）；`go test -tags c6slot -count=1 ./internal/adapters -run "C6\|P136\|P137\|P134\|Launch\|Terminal\|Prebuild\|PublicationDurability"` PASS（17.953s）；`go test -tags c6slot -count=1 ./internal/console/...` PASS（44.860s）；`go test -tags "p136native c6slot" -count=1 ./internal/adapters -run TestP136` PASS（8.153s） |
| c6slot 全包 | 首次默认 10 分钟超时于既有 `TestP133AdmissionStateScriptContractWindows` PowerShell 子测（`TestP133AdmissionStateScriptContractWindows/slot_path_relation_is_validated/dotdot_slot_path`，环境 PowerShell 启动缓慢；默认构建同测通过）；以 `-timeout 30m` 复跑 PASS（598.874s）；日志 `05-gates/final-test-c6slot-adapters-r2.txt` 与首跑超时日志 `05-gates/final-test-c6slot-adapters-timeout.txt` |
| ⑨ 全量门禁 | tree / index / ci 三作用域 `TOTAL_FAIL=0`（详见 `05-gates/gate-final-*.txt`）；`SELFTEST: PASS 849/849`；`go test -count=1 ./...` exit 0，15 包全 `ok`（adapters 563.225s、console 60.189s；无 FAIL）；`go vet` 默认 / `GOOS=linux` / `-tags c6slot` / `-tags "p136native c6slot"` 均 exit 0；`gofmt -l .` 仅列出既有 `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go`（本片 Go 文件无输出）；npm contracts 4/4、fixtureCount 157（未改）；G3 对称、G4a OK、G4b `unknown=[]`、G5(f) 索引干净、G7-a..g、G8-a/b、G9 PASS |
| 基线 | 步骤 0：index changed=0 / tree changed=0 / ci changed=4；SELFTEST 849/849；日志 `05-gates/gate-baseline-*.txt`、`05-gates/selftest-baseline.txt` |

## 10 ⑧c 收尾清洁

- 临时件闭集 = `tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/`；⑧c 由主控执行：逐件精确清除本片临时目录（保留 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/`），并复读确认无编辑器缓冲二次落盘残留。
- 证据包 `MANIFEST.md` / `SHA256SUMS.txt` 自洽（G8-a/b PASS），新增文件编码逐件复核（`.md` BOM+LF、`.json`/`.txt` 无 BOM+LF）；最终暂存集与 §15 一致（⑩ 终态回读见回执）。

## 11 成本与计量

- 探针 0；R = 0、D = 0；环境：Windows 本机、无 VM、无网络代理、提升腿未代执行。
- 审查额度：① 1 次（V4 Pro 1+1，余 1）· ② 9 次（Flash 必派；初始 + fix1–fix7 + fix7.1；未触发 ② 升级条款）· ③ 1 次（Flash）· ⑤ 2 轮结论（V4 Pro 1+1；工具调用 3 次，含 r2 一次无输出重发）· ⑥ 3/3（MAI，额度用尽）· 盲审 1 次（Codex 常规档，另计 +1）· ⑦ Sol 5 次（Max 深度档 1+4 用尽）· ⑦ Neon 1 次（Extra High 交叉）· ⑧ 2 次（文档）· GLM 0/3（未派）。
- 回执件：`06-dispatch-receipts/` 逐次落盘；⑧a/⑧b 回执随 dispatch 落盘；无 GLM 回执；机械读取 transcript 26 次 runSubagent（与 25 件回执差 1 为 ⑤ r2 无输出重发，见 §7 `R-r2retry`）。
- 提交授权：停于 ⑩ 报授权（主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee；本片未执行 commit/push）。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 1 次 commit + 1 次 push（主提交）：`82c5913..b6bfcb1 main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `b6bfcb1`（提交信息 `feat: P138 L/T slot-container wiring (S2)`，暂存集 90 件） |
| CI run 号 | `51684826468`（head `b6bfcb1`） |
| CI 结论 | **success**：Go windows-latest / Go ubuntu-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿各 15 包全 `ok`、`FAIL github.com/...` 计数 0；包级 ok 证据：windows `internal/adapters 111.518s` / `internal/console 59.925s`、ubuntu `internal/adapters 16.714s` / `internal/console 7.914s`；两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=90`、`TOTAL_FAIL=0`；ubuntu **Race 腿** success（6 包全 `ok`：adapters 106.946s / chain 2.548s / console 28.028s / gates 4.332s / guard 4.755s / tickets 5.730s；-race 机器复核通过） |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: P138 closeout backfill CI evidence (§11.2)`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实）；台账 P138 段：已回写（状态行 CI 证据 + 完成记录回填注记）；DEV_PLAN：不适用（P138 条目仅跟踪切片完成，无提交/CI 槽）；ADR：不适用（ADR-065 未触发，无 ADR 条目） |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 实现方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（`01-proposal-r1.md`） | `06-dispatch-receipts/01-design.json` |
| ② 实现 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 初始 + fix1–fix7 + fix7.1 完成 | `06-dispatch-receipts/02-impl*.json` |
| ③ 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 正式 `TEST: DONE`（实质 Low/Info） | `06-dispatch-receipts/03-verify.json` |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 `PRE-REVIEW: PASS WITH FIXES` / r2 `PRE-REVIEW: PASS`（另含 1 次无输出重发） | `06-dispatch-receipts/05-pre-review-r1.json` / `05-pre-review-r2.json` |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | r1/r2 `FINDINGS`，r3 `INDEPENDENT SCAN: PASS` | `06-dispatch-receipts/06-independent-scan-r1.json` / `r2.json` / `r3.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | 1 High + 1 Medium + Low/Info | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | r1–r5 `FINDINGS`；r5 残留按停点 2 方案 A 以 fix7.1 + 确定性复核闭合 | `06-dispatch-receipts/07-final-review-sol-r1.json` / `07-re-review-sol-r2.json` / `r3.json` / `r4.json` / `r5.json` |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: PASS`（3 Low） | `06-dispatch-receipts/07-cross-review-neon.json` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a 只读复核 + ⑧b 终核对 | `06-dispatch-receipts/08-docs-a.json` / `08-docs-b.json` |
| GLM 批量辅助 | deep-reasoner | `GLM-5.3-Flash (glm)` | 未派（如实登记） | 无 |

> ⑩ 回执按 §11.3 附派单表 transcript 机械读取 stdout 原文（`agentName` 逐字取自 `transcript.arguments.agentName`）；本片停于 ⑩ 报授权（主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）。

## 14 明确未执行事项 / 先例禁用核对 / 下一步建议

- 明确未执行：commit / push；gitee；Ubuntu VM 与网络代理；提升腿（用户本人执行）；L/T 槽取证与证据增补（P139）；三处 `tools/gates/**`/契约/准则/门表/schemas/fixtures 修改；ADR-065 登记；`cjk-newwords.txt` 扩词；GLM 批量辅助（未派已登记）；L/T `proven` 或门解锁宣称。
- 先例禁用核对：本片引用了停点 2 授权的两项 R/C 错误路径例外（明确“不得作先例”，仅限 windows c6slot，已在 §8 登记）；未引用其它标注“不得作为先例”的条款；未将 ② 升级条款作先例；未把 P136 冻结证据外推为 L/T 证据（ADR-064/停点 1 口径）。
- 下一步建议：用户同轮授权 commit/push（仅 origin SSH）后观察 CI 双腿与 ubuntu Race 腿；Race 红即停报。P139 取证片维持排队，待用户另行点名；v118 快照按 §13.3.2 于 P139 闭环后且用户点名触发。
- 角色档位建议：后续业务/实现片按 2026-12-03 档位策略执行；本片无升档/换型申请（② 未触发升级）。

## 15 变更清单（artifacts）

```artifacts
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/p138-s2-lt-durability-slot-wiring.md	repo
docs/validation/p138-s2-lt-durability-slot-wiring_EN.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/00-briefing.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/freedom-list.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/input-list.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/MANIFEST.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/SHA256SUMS.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling-2.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/03-verify/tester-report.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/03-tester-final-message.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/07-re-review-sol-r5.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/08-docs-a.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/04-reviews/08-docs-b.md	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix1.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix2.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix3.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix4.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix5.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix6.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix7.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/02-impl-fix7-1.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/07-re-review-sol-r4.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/07-re-review-sol-r5.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/gate-baseline-ci.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/gate-baseline-index.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/gate-baseline-tree.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/selftest-baseline.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-gofmt.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-build.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-vet.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-vet-linux.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-test-default-adapters.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-test-c6slot-focused.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-test-c6slot-adapters-r2.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-test-c6slot-adapters-timeout.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-test-c6slot-console.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-test-p136native.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-test-default-all.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/selftest-final.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-contracts.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-vet-c6slot.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-vet-p136native.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/final-gofmt-repo.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/docs-a-selfcheck.txt	repo
internal/adapters/agent_runner_native_p136_windows_test.go	repo
internal/adapters/agent_runner_replay_store.go	repo
internal/adapters/agent_runner_replay_store_c6_enable.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_noop_test.go	repo
internal/adapters/agent_runner_replay_store_c6_windows.go	repo
internal/adapters/agent_runner_replay_store_c6_windows_test.go	repo
internal/adapters/agent_runner_replay_store_launches.go	repo
internal/adapters/agent_runner_replay_store_terminals.go	repo
internal/console/runtime_agent_e2e_test.go	repo
```
