# P145 报告：S2-COST-LEDGER-PERSISTENCE（磁盘成本账本持久化 · 实现类 · M · 中高风险 · 停于 ⑩ 报授权）

- 切片：P145；日期：2026-12-28；类型：实现类；规模：M；风险：中高风险；分级 `[SLICE]`；探针 0。
- 基线：`HEAD = origin/main = 7ce641be9d105f76839d05fdcf01ded36250f653`（短 `7ce641b`）；准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 不变（2026-12-27）。
- 报告对：本件（CN 权威）与 `docs/validation/p145-s2-cost-ledger-persistence_EN.md`（EN 镜像，逐行同形）。
- 证据包：`docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/`（`MANIFEST.md` + `SHA256SUMS.txt`；⑧b 定稿重算）。

## 1 结论摘要

- 结论形态：**候选 A 全采落地**（2026-12-28）——`internal/tickets` 同包新增 `OpenDurableCostLedgerAt(ctx, path, record)` 绑定既有 `<runDir>/cost-ledger.json` 到 P39/P40 冻结 `DurableCostLedger`（共享锁 + 锁内重读 + 五阶段提交 + 三态分类 + ack）；publisher 新增 `CostLedgerSink` 作为唯一 durable 结算路径（`Settle` → `ack.RequireEntry` 门），nil-sink 内存兼容路径保留；CLI 以加固读取 `ReadDurableCostLedgerAt` + 装配前 fail-closed `OpenDurableCostLedgerAt` 接线。
- 边界与零改动：P39/P40 冻结 6 文件零改动；schemas（38）/ fixtures（17）/ CONTRACTS / 准则 v1.100 / ARCHITECTURE / OPERATIONS / INSTALLATION / SECURITY / 门表 / `tools/gates/**`（101）/ cmd / .github 零改动；`internal/console/cost.go` 与 `trusted_ledger.go` 零改动；c6slot 证据条目仍 3 条。
- 审查链摘要：⑤ r1 PASS；③ r1 FINDINGS → r2 PASS；⑥ 3/3 FINDINGS（额度用尽；发现由 fix2–fix7 闭合，r2 finding 1 经 ⑦ 裁定为范围外后续片观察）；⑦ Sol r1/r2/r3 FINDINGS（复审额度 2/2 用尽、无加轮；② fix7 按 ADR-071 升级 `DeepSeek V4 Pro` 一次）+ Neon 交叉 1（XR-01..XR-04）+ ② fix8（回退 Flash）；GLM ×3：batch1 PASS（0 findings；4 Info）、batch2 FINDINGS（M-1 Medium：EN 报告自述倒置已修；L-1 Low：台账 §7 译法，非缺陷记录在案）、batch3 PASS（0 findings）。
- 计费与偏离：R = 0、D = 1（D-1：③ r2 误删 tmp、回执由主控重建）；A-1（主控短暂覆盖 `01-proposal-r1.md` 并当日恢复，自报自纠）；探针 0。
- 终态与停点：⑨ 终稿三作用域（tree / index / ci）`TOTAL_FAIL=0`、SELFTEST 849/849、gofmt 本片空、build / vet / linux vet / c6slot vet exit 0、全套 15 ok / 0 FAIL、P145 逐例 41 PASS / 4 SKIP / 0 FAIL、contracts 4/4、保护面空、基线哈希全匹配、编码 violations=0、G4b `unknown=[]`；⑧b 定稿、⑧c 收尾已执行；停于 ⑩ 报授权（未执行提交与推送）。

## 2 停点 1 裁定（用户 2026-12-28）

- a 方案书：采纳**候选 A 全采**——`internal/tickets` 同包新增 `durable_cost_ledger_path.go`（`OpenDurableCostLedgerAt(ctx, path, record)`）把既有 `<runDir>/cost-ledger.json` 绑定到 P39/P40 冻结 `DurableCostLedger` 协议；**P39/P40 冻结 6 文件文件级零改动为硬边界**（同包新增文件不视为触碰冻结件边界，用户 2026-12-28 裁定）；② 执行中若发现 CONTRACTS / OPERATIONS / ARCHITECTURE 连带 ⇒ 停报转治理片、不得就地扩范围。
- b 双语等价与守恒：照采——报告对双语镜像 + numstat 对称 + G3(a.1) + 六形状；G6-4/G4b 规避、不扩白名单。
- c 波及面与文档同步：照采——按方案书 §九 执行；ADR-071 于本裁定后登记（本片立项 + 停点 1 裁定 + ⑦ 预设口径 + ② 升级条款如触发）。
- d 环境：照采——Windows 本机、不开 VM/代理、探针 0；`GOOS=linux` 对向覆盖编译、CI ubuntu 腿（含 Race）补真实测试。
- e 轮次：照采，含两项锁定——⑦ 维持预设（Sol Max 1 终审 + 2 复审（第 2 次收窄）+ Neon Extra High 交叉 1 同环排期）；低于 M 档行 1+4 字面，系用户 2026-12-28 裁定（预算背景 = Copilot Max 已用 99% + 额外 0%）、不得作先例，按 OB-37 元规则由 ADR-071 独立登记；② 升级条款维持起跑消息原文条件（仅当 ⑦ 复审额度用尽且残余缺陷敞口较大且需派 ② 时，Flash 临时升 V4 Pro、下不为例、ADR-071 登记、不得作先例）。
- 盲审与张力：盲审 = **不抽**（第 2 个非必抽、2 < 4）；张力呈报撤回（附录 C.0「盲审不抽」记录属 ≤P128 切片；P144 的 C.0bl 审查行系「以该片回执与报告为准」；§12.4 ⑬ 为 P135 起唯一权威，两者无冲突）；① 余 1 读修正方案书 §2.4 第 2 点误读。
- P39 §4 待裁定项：本片仅照录、不改判（Windows 目录屏障口径）；② 执行中若发现必须激活 ⇒ 停报；实际未触发。
- 转录：`docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-ruling.md`。

## 3 实现与契约落实

### 3.1 接线与结算路径

| 维度 | 落实 | 证据锚点 |
|---|---|---|
| 结算回写点 | `settleTerminalIntent`（`RecordTerminalIntent` 之后、`RecordCompletion` / `RecordTerminalClosure` 之前）；publisher 字段 `CostLedgerSink *tickets.DurableCostLedger`；非 nil 走 `Settle(ctx, input)` → `ack.RequireEntry(outcome.EntryHash)` 门；nil 保留既有内存分支 | `internal/adapters/agent_runner_terminal_publisher.go`；`internal/console/cli.go`；`internal/console/runtime_agent.go` |
| 幂等键 | `intent.SettlementIdempotencyKey`；`SettlementEntryID == SettlementIdempotencyKey`（`stableTerminalSettlementKey(requestId, completionRecordHash)` → `settle-<20hex>`）；同键同载荷幂等重放；同键异载荷 `ErrCostSettlementConflict`；同 reservation 异键 `ErrCostReservationSettled` | 冻结 `durable_cost_ledger.go`；P1–P4 / T4 / T5 |
| scope / Root | Root = runDir；canonical = `<runDir>/cost-ledger.json`；identity 七字段取自 CLI 已解码的 `CostLedgerRecord`（`LedgerID` / `CreatedAt` / `ScopeKind` / `ScopeHash` / `Currency` / `PricingMode` / `PricingVersion`）；账本缺失 fail-closed（不创建、不写 `.init`、不重发初始额度） | `OpenDurableCostLedgerAt`；T2 / T3 / T10 |
| 错误矩阵 | 未提交（`ErrDurableNotCommitted`）/ 可见未确认（`ErrDurableVisibleUnconfirmed`）/ 结果未知（`ErrDurableOutcomeUnknown`）/ 冲突 / 无效 ack（含零值 `DurableAck`）一律阻断 C 与 closure，不发布、不回滚、不删可见快照；重放/恢复按原 intent 原键重走 sink 重新确认 | P1–P5；T7；`ack.RequireEntry` |
| `cost report --ledger` 兼容 | 写入字节 = `evidence.EncodeCanonical`（UTF-8 无 BOM canonical JSON）；`DecodeCostLedgerRecord` / `LoadCostLedger` 可读；`--ledger` / `--run-dir` 路径解析与 `trustedLedgerPath` 零改动；读取面 `internal/console/cost.go` / `trusted_ledger.go` 零 diff | T1；`TestCostReport*` / `TestP83Fix6*`；`cost.go` |
| c6slot 证据条目 | 不新增（结算不属 replay 发布记录类闭集；现状 3 条 = `request-completion` / `launch-intent` / `terminal-intent`） | `agent_runner_replay_store_c6_evidence.go` |

### 3.2 durable 路径加固

- exists-only 锁内首读：`OpenDurableCostLedgerAt` 在锁内走 `openExistingLocked` → `ReadDurableCostLedgerAt`（永不进入 `bootstrap` 创建分支）；缺失/消失 fail-closed、不留 `.init`、不重发初始额度。
- 路径与句柄：仅父目录 `EvalSymlinks` + 保留终名供无跟随打开；Windows `FILE_FLAG_OPEN_REPARSE_POINT` + 重解析点/目录拒绝 + `GetFinalPathNameByHandleW` 绑定规范终名（剥离 `\\?\`、归一 `\\?\UNC\`），长短名/大小写变体共用一把锁；Unix `O_NOFOLLOW|O_NONBLOCK|O_CLOEXEC`；打开句柄校验普通文件 + 硬链接数 == 1；Windows 句柄身份 = `VolumeSerialNumber` + `FileIndexHigh/Low`（`GetFileInformationByHandle`），Unix = `Dev` + `Ino`（`fstat`）；`ReadDurableCostLedgerAt` 在读取字节前比对预检句柄与读取句柄身份（同字节副本置换亦拒绝）。
- CLI 接线：`executeAgentRunnerRun` 先 `ReadDurableCostLedgerAt` 加固读取解码，再 `OpenDurableCostLedgerAt` 在装配前 fail-closed 打开并 `defer Close()`；`observeAgentRunnerOptions` 仅测试赋值、生产恒 `nil`；`AgentRunnerAssemblyOptions.CostLedgerSink` 透传到各串行任务 publisher。
- 零 schema / 语义改动：复用既有 allocation/reservation/settlement 类型；c6slot 3 条不变；P39 §4 Windows 目录屏障口径照录（冻结后端仍 no-op，不改判）。

## 4 变更概要与登记

### 4.1 文档与代码登记

| 文件对 / 面 | numstat（CN / 主） | numstat（EN / 镜像） | 内容 |
|---|---|---|---|
| `docs/ADR_REGISTER{,_EN}.md` | `+1/-0` | `+1/-0` | ADR-071（本片立项 + 停点 1 裁定 + ⑦ 预设口径 + ② 升级条款触发记录）；ADR max 70 → 71 |
| `docs/DEV_PLAN{,_EN}.md` | `+1/-0` | `+1/-0` | P1.9 P145 条目（停点 1 已裁定 + 完成 + 报告指针） |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | `+29/-0` | `+29/-0` | P145 段（起跑 + 停点 1 裁定 + 完成记录 + 状态行 ✅ 完成） |
| `docs/validation/p145-s2-cost-ledger-persistence{,_EN}.md` | 新增（等行数） | 新增（等行数） | 本报告对（CN 权威 + EN 镜像；含 §12 回填槽与 §14 artifacts 围栏） |

- 代码面：tracked 4 文件 numstat = `agent_runner_terminal_publisher.go` `+35/-14`、`agent_runner_terminal_publisher_test.go` `+397/-0`、`internal/console/cli.go` `+15/-3`、`internal/console/runtime_agent.go` `+9/-4`；新增 9 个 Go 文件（`internal/tickets` 8 文件 + `internal/console/p145_cost_ledger_sink_wiring_test.go`）；证据包为未跟踪新增（最终载荷 96 件（含 26 件回执）+ 2 元数据 = 98 路径；`MANIFEST.md` / `SHA256SUMS.txt` 列出 96 条目）。

### 4.2 零改动清单

- P39/P40 冻结 6 文件（`durable_cost_ledger.go` / `durable_cost_lock_{shared,unix,windows}.go` / `durable_cost_fault.go` / `durable_cost_ledger_test.go`）文件级零改动；`durable_cost_lock_order_test.go` / `durable_cost_lock_reentry_test.go` 零改动。
- schemas 38 / `testdata/contracts` 17（fixtures 157）/ `tools/gates/**` 101 路径 / `cmd/**` / `.github` 零改动；门表 `s1-exit{,_EN}.md` / CONTRACTS / DIRECTIVE v1.100 / ARCHITECTURE / OPERATIONS / INSTALLATION / SECURITY 零改动（镜像 SHA256 基线 MATCH）。
- `internal/console/cost.go`、`internal/console/trusted_ledger.go` 零改动；c6slot 证据条目仍 3 条；SELFTEST 849/849 基线；P125–P144 报告对与证据包冻结；v121 及更早快照冻结；`tmp/P135-S2-REAL-DISPATCH-PILOT/` 只读零改动；`d:\LZProjects\sessbridge` 零改动。

### 4.3 审查链整改登记

| 轮次 | 触发 | 整改 |
|---|---|---|
| fix1 | ③ F-1 Medium | CLI 增 test-only `observeAgentRunnerOptions` 钩子；console 断言 options 携 sink 与路径 |
| fix2 | ⑥ r1 F-1 Medium | 锁内改走 exists-only `openExistingLocked`，永不进 `bootstrap` 创建分支、不写 `.init` |
| fix3 | ⑥ r2 finding 2 Medium | 绝对路径归一、终名 symlink/非普通文件拒绝、父目录 realpath 归一锁路径 |
| fix4 | ⑥ r3 findings 1–3 | 新增 `ReadDurableCostLedgerAt` + 无跟随打开 + 硬链接/类型门 + 读写/锁统一 resolved realpath |
| fix5 | ⑦ r1 H-1 / M-1 / M-2 | 锁内首读走加固读取；Windows reparse 拒绝；after-precheck 与锁内硬链接替换确定性测试；P3/P4 重放再确认（`faultCalls > 0`） |
| fix6 | ⑦ r2 H-1 残余 + Low | 父目录 realpath 保留终名；句柄取链接数（`GetFileInformationByHandle` / `fstat`）；同句柄类型/身份/链接数校验 |
| fix7（V4 Pro 升级） | ⑦ r3 H-1 High / Medium 8.3 / Low 同句柄 | 句柄身份 `VolumeSerialNumber` + `FileIndex` / `Dev` + `Ino`；双句柄身份比对；`GetFinalPathNameByHandleW` 规范终名共享锁；同句柄 1→2 采样测试重写 + 身份置换/短名测试 |
| fix8（回退 Flash） | Neon XR-01 Medium / XR-02 Low | 3 个测试文件路径 `EvalSymlinks` 归一 + 短祖先场景测试；Windows helper 包级 `LazyProc` + `.Find()` + 65536 上限 |

- 偏离披露：D-1 = ③ r2 清理变异副本时误删 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/`（含回执与脚本），证据包未受影响，主控重建回执 6 件并登记 D-1；A-1 = 主控保存 ① r2 时短暂覆盖 `01-plan/01-proposal-r1.md`，当日从原始输出恢复并单独落盘 r2（自报自纠、不记 D）。

## 5 证据包与校验

### 5.1 证据结构与披露

- 包结构：`00-briefing.md` / `freedom-list.md` / `input-list.md`、`00-step0/`、`01-plan/`、`02-stop1/`、`03-verify/`、`04-integration/`、`04-reviews/`、`05-gates/`、`06-dispatch-receipts/`、`06-glm/`、`MANIFEST.md`、`SHA256SUMS.txt`。
- 最终封包：证据树 98 路径 = 70 过程/审查/集成/门禁件 + 26 件回执 + 2 件元数据；`MANIFEST.md` 与 `SHA256SUMS.txt` 在 ⑧b 按最终字节重算（96 条目 = 70 件 + 26 回执）；`05-gates/` 17 件（含三作用域终稿日志）与 `06-glm/` 3 件均在包内。
- D-1 披露：③ r2 在独立变异验证后误删 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/` 整目录（含回执与脚本），违反 ⑧c 前只增不删；证据包未受影响；主控重建回执 6 件（`01-design` / `01-remediation-review` / `02-implement` / `02-fix1` / `03-verify-r1` / `03-verify-r2`）并登记 D-1；D 计数 = 1（阈值 3，未触发停报）。
- A-1 披露：主控保存 ① r2 复核书时复用固定目标脚本，短暂覆盖 `01-plan/01-proposal-r1.md`；当日从原始输出恢复 r1（31069 bytes）并单独落盘 r2，再对 r1 应用 ① r2 的 §2.4 / §十一 / §十三.4 / 身份构造修正；两份文件首行与内容已核对；自报自纠、不记 D。
- ⑥ 3/3 用尽：r1/r2/r3 均 FINDINGS，不补跑、不改记 PASS；r2 finding 1（读侧 admission / dispatcher / reconfirmer 未走 durable 确认前缀）经 ⑦ r1 裁定为候选 A 范围外后续片观察，不写成已实现 P39 完整形态。
- 测试跳过清单（诚实披露）：本机 `test-p145-verbose.txt` 为 PASS 41 / SKIP 4 / FAIL 0；4 个 SKIP = helper 子进程入口（1）+ Windows 符号链接权限（`TestP145DurablePathSymlinkRejected` / `TestP145DurablePathParentSymlinkAliasSharesLock` / `TestP145ReadDurableCostLedgerAt/symlink`，T12 / T13 / T16-symlink，3）；T14 FIFO 为 Linux-only（本机 Windows 不在该文件计数内）；Windows 8.3 两用例（叶名 `TestP145DurablePathWindowsShortNameSharesCanonicalLock` 与短祖先 `TestP145DurablePathWindowsShortAncestorSharesCanonicalLock`）本机实跑 PASS（非 skip）。CI ubuntu / windows 双腿将覆盖 skips 与 Linux-only 用例，尚未运行——按预期 CI 验证记，不作已达成。
- 变异证据（overlay，不改真实文件，临时目录已清除）：fix5 M-1/H-1 变异红灯；fix6 去链接数拒绝 → 3 测试红；fix7 去身份比对 → 身份置换测试红、去硬链接拒绝 → 4 测试红；fix8 旧式字面比较 → 短祖先测试红。
- 快照注记：`04-integration/*` 为 pre-⑧a 快照，⑧b 刷新；本报告 §9 门禁读数为 fix8 后阶段读数；⑨ 三作用域与终稿日志由控制员记录；§12 回填槽在 ⑩ 授权提交后回填。
- 终稿 tree 预检与闭合：⑧a 草稿期曾 `TOTAL_FAIL=3`（G7-b 未暂存、G7-f ⑥ r3 严重度大小写、G8-b 回执未并入）；⑧a 按 P141 先例归一 ⑥ r3 Section B 严重度标记（仅大小写、内容逐字未变；归档件与围栏逐字节一致）；⑨ 暂存全部 artifacts 后 G7-b/G8-b 闭合，三作用域终稿均 `TOTAL_FAIL=0`。

### 5.2 校验与封包

- `SHA256SUMS.txt` 每行 `<sha256>  <相对路径>`（原始字节哈希；不含 `MANIFEST.md` 与校验件自身）。
- `MANIFEST.md` 的 `## 归档条目清单` 与 `SHA256SUMS.txt` 条目集 == 最终 payload 96（70 件过程/审查件 + 26 件回执）；证据树 98 路径（96 + 2 元数据）；G8-a 98 路径 / G8-b 1 pack 自洽 / G8-c 豁免 / G8-d 全 PASS。
- 封包：⑧a 报告落盘并封包；⑧b 定稿重算 MANIFEST/SHA256SUMS 并并入回执、GLM 与 ⑨ 日志；⑨ 三作用域 G8-a/b/c/d 全 PASS。
- 差异快照：`final-diff.txt` / `final-untracked-diff.txt` / `final-untracked.txt` / `index-state.txt` 为 pre-⑧a 快照（`git diff HEAD` 与暂存面一致；`index-state.txt` 记录采集时无暂存，⑨ 暂存后见 `gate-final-index.txt`）。

## 6 审查链

### 6.1 审查链表

| 环节 | 模型 | 结论 | 归档 | 回执 |
|---|---|---|---|---|
| ① r1 设计 | `DeepSeek V4 Pro (deepseek)` | 方案书完成（14 节；推荐候选 A） | `01-plan/01-proposal-r1.md` | `06-dispatch-receipts/01-design.json` |
| ① r2 停点整改复核 | `DeepSeek V4 Pro (deepseek)` | `RE-REVIEW: PASS`（§2.4 误读修正、张力呈报撤回） | `01-plan/01-proposal-r2.md` | `06-dispatch-receipts/01-remediation-review.json` |
| ② 实现 | `DeepSeek V4.1 Flash (deepseek)` | 候选 A 接线落地；P39/P40 冻结件零改动 | `04-integration/final-diff.txt` / `final-untracked-diff.txt` | `06-dispatch-receipts/02-implement.json` |
| ② fix1 | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ③ F-1（Medium 覆盖缺口） | `03-verify/tester-report-r2.md` | `06-dispatch-receipts/02-fix1.json` |
| ② fix2 | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑥ r1 F-1（exists-only 锁内打开） | `04-integration/final-state.md` | `06-dispatch-receipts/02-fix2.json` |
| ② fix3 | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑥ r2 finding 2（路径/别名归一） | `04-integration/final-state.md` | `06-dispatch-receipts/02-fix3.json` |
| ② fix4 | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑥ r3 findings 1–3（`ReadDurableCostLedgerAt` + 无跟随 + 硬链接拒绝） | `04-integration/final-state.md` | `06-dispatch-receipts/02-fix4.json` |
| ② fix5 | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑦ r1 H-1/M-1/M-2 | `04-integration/fix5-final-state.md` | `06-dispatch-receipts/02-fix5.json` |
| ② fix6 | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑦ r2 H-1 残余 + Low | `04-integration/fix6-final-state.md` | `06-dispatch-receipts/02-fix6.json` |
| ② fix7 | `DeepSeek V4 Pro (deepseek)` | 闭合 ⑦ r3 残余（升级条款触发；下不为例） | `04-integration/fix7-final-state.md` / `07-r3-findings-disposition.md` | `06-dispatch-receipts/02-fix7.json` |
| ② fix8 | `DeepSeek V4.1 Flash (deepseek)` | 闭合 Neon XR-01/XR-02（回退 Flash） | `04-integration/fix8-final-state.md` / `07-neon-findings-disposition.md` | `06-dispatch-receipts/02-fix8.json` |
| ③ r1 事实核对 | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: FINDINGS`（F-1 Medium + F-2 Low） | `03-verify/tester-report-r1.md` | `06-dispatch-receipts/03-verify-r1.json` |
| ③ r2 复审 | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS`（F-1 闭合；overlay 变异实证） | `03-verify/tester-report-r2.md` | `06-dispatch-receipts/03-verify-r2.json` |
| ④ 集成 | 主控（控制员） | 机械读数刷新（fix5–fix8 后） | `04-integration/summary.md` / `fix8-final-state.md` | —（主控执行） |
| ⑤ r1 预审 | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS`（0 Medium+；F-2 Low + I-1..I-5 Info） | `04-reviews/05-pre-review-r1.md` | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ r1 独立扫描 | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（1 Medium） | `04-reviews/06-independent-scan-r1.md` | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 独立扫描 | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（1 High + 1 Medium） | `04-reviews/06-independent-scan-r2.md` | `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ r3 独立扫描（3/3） | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（2 High + 1 Medium） | `04-reviews/06-independent-scan-r3.md` | `06-dispatch-receipts/06-independent-scan-r3.json` |
| ⑦ Sol r1 终审 | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS`（H-1、M-1..M-4、L-1） | `04-reviews/07-final-review-sol-r1.md` | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ Sol r2 复审（收窄） | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS`（H-1 PARTIAL + Low；M-1..M-4/L-1 CLOSED） | `04-reviews/07-final-review-sol-r2.md` | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ Sol r3 复审（收窄） | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS`（H-1 High + 8.3 Medium + 同句柄 Low；复审额度 2/2 用尽） | `04-reviews/07-final-review-sol-r3.md` | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ Neon 交叉 1 | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（XR-01 Medium + XR-02 Low + XR-03 Low + XR-04 Info） | `04-reviews/07-cross-review-neon.md` | `06-dispatch-receipts/07-cross-review-neon.json` |
| ⑧a 报告初稿与封包 | `DeepSeek V4.1 Flash (deepseek)` | 报告对初稿 + 阶段封包 | 本报告对 + `MANIFEST.md` | `06-dispatch-receipts/08-docs-a.json` |
| GLM batch1 | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS`（0 findings；4 Info） | `06-glm/batch1.md` | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: FINDINGS`（M-1 Medium 已修 + L-1 Low 记录在案） | `06-glm/batch2.md` | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS`（0 findings；2 备注观察） | `06-glm/batch3.md` | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧b 报告定稿 | `DeepSeek V4.1 Flash (deepseek)` | 定稿完成（终稿读数、完成态同步、MANIFEST 重算、⑧c 记录） | 本报告对 | `06-dispatch-receipts/08-docs-b.json` |
| ⑨ 自检 | 主控（控制员） | 三作用域 + 终稿门禁由控制员记录 | `05-gates/`（⑧b 补） | —（主控执行） |

### 6.2 ⑥ r3 逐字转录（sixstage 围栏，原文不改写）

以下为 `04-reviews/06-independent-scan-r3.md` 自 `## Section A` 至末行 `INDEPENDENT SCAN: FINDINGS` 的逐字转录（原文不改写）。

```sixstage
## Section A
INDEPENDENT SCAN: FINDINGS

范围：审查 `git diff HEAD`、新增 P145 实现文件、契约原句及 P39/P40 设计。方法：源代码逐句核对、保护面 diff 树核验、P145 包测试及全仓库测试。

## Section B
| # | SEVERITY | 问题 | 证据 |
|---|---|---|---|
| 1 | High | CLI 在持久化硬化门前直接 `os.ReadFile`。最终组件是 FIFO 或符号链接时，可在 [OpenDurableCostLedgerAt](internal/tickets/durable_cost_ledger_path.go#L47) 的 `Lstat`/special-file 拦截前阻塞或读取别名。 | [internal/console/cli.go](internal/console/cli.go#L762)；[internal/console/cli.go](internal/console/cli.go#L777) |
| 2 | High | 打开后没有在每次读盘或原子替换时重新绑定文件身份。锁按打开时的 realpath 派生，但读写仍使用可变的 caller spelling：父目录符号链接重定向或 final 组件替换后可能绕过原锁身份。 | [durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L69)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L82)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L88)、[durable_cost_ledger.go](internal/tickets/durable_cost_ledger.go#L466)、[durable_cost_ledger.go](internal/tickets/durable_cost_ledger.go#L567) |
| 3 | Medium | 硬链接别名未被拒绝或折叠：实现明确承认无法派生硬链接别名，并转由调用方固定路径约束，而契约要求无法判定同一文件身份时 fail-closed。 | [durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L43)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L89) |

## Section C
- 覆盖：OPEN/MISSING/Lstat/符号链接/父目录别名、settle 幂等与冲突、unknown、commit fault、进程并发、publisher durable sink、CLI assembly 接线、cost report。
- 证据：P145 包测试通过：tickets 6.659s、adapters 305.449s、console 29.434s；`go test -count=1 ./...` 全包通过；`git diff HEAD --check` 无输出；冻结件 diff 无输出。
- 双进程并行结算测试 [durable_cost_ledger_path_test.go](internal/tickets/durable_cost_ledger_path_test.go#L807) 对同 reservation 得到恰好一个 winner；父目录别名测试 [durable_cost_ledger_path_test.go](internal/tickets/durable_cost_ledger_path_test.go#L1086) 验证稳定 reopen。
- `cost report --ledger` 测试包含在全仓库测试中，未发现 schema 或读取面回归。

## Section D
- F1 可证伪：Unix 提供 writerless FIFO；修复前 CLI 会在 FIFO open处阻塞，修复后应在读取前以界限内错误拒绝。
- F2 可证伪：Open 后重定向父目录符号链接或替换 final 组件，再执行 settle；若读盘/提交仍绑定原 inode 和原 lock 则反驳缺口，若提交落到新别名且绕过原锁则成立。
- F3 可证伪：对同 inode建立两个硬链接并并行 settle；若实现拒绝任一路径或共享同一锁则反驳，若两个进程分别拿到锁则成立。
- 正向证据不可推翻：同键幂等、冲突拒绝、unknown、commit fault、visible-unconfirmed re-confirm 均有现有 P145 测试覆盖。

## Section E
- UNCOVERED：当前 Go 环境未启用 CGO，三个 P145 `-race` 命令均以 CGO requirement 失败，未获得竞态检测证据。
- UNCOVERED：未执行真实断电或文件系统介质故障注入，现有证据只覆盖提交阶段 fault 和进程级重开。
- UNCOVERED：本机为 Windows，本轮未运行 Unix FIFO/build-tag 测试；硬链接并发及 symlink retarget 未做专门实跑。
- UNCOVERED：冻结件与保护面已做 `git diff` 零改动核验，但已有主控工作区外部修改未纳入本读盲扫。

INDEPENDENT SCAN: FINDINGS
```

## 7 发现与处置

| 来源 | 编号 | 级别 | 摘要 | 处置 |
|---|---|---|---|---|
| ③ | F-1 | Medium | CLI → options 的 `CostLedgerSink` 赋值无可证伪测试（假绿） | 已闭合（fix1；overlay 变异红点） |
| ③ | F-2 | Low | 方案 P5 收窄为 `DurableAck` 零值拒收原语测试；publisher `ack.RequireEntry` 在冻结合同下结构性不可达 | 记录在案（不改生产接口、不扩接口） |
| ③ | F-3 | Info | 无「durable 写入字节 → `cost report` CLI」直接新测试 | 记录在案（读取面零改动 + 共用解码器 + 既有回归） |
| ③ | F-4 | Info | nil-sink 分支提为局部 `input` 变量（字段/顺序等价） | 已闭合（语义逐字等价） |
| ③ | F-5 | Info | 本机 Windows 未跑 Linux/Unix 运行时与 Race | 记录在案（CI ubuntu 腿覆盖；见 skips 披露） |
| ③ | F-6 | Info | 预检后账本消失的极窄竞态先建 `.lock` 再锁内报错 | 已闭合（fix2 exists-only；T2/T10） |
| ⑤ r1 | I-1 | Info | sink 打开成功即创建 `.lock` 旁路并持久留存 | 记录在案 |
| ⑤ r1 | I-2 | Info | 账本打开失败先于 `--agent-cli` 解析报错 | 记录在案 |
| ⑤ r1 | I-3 | Info | `DEV_PLAN` P145 条目仍写停点 1 待裁定 | 已修（⑧a 双语更新状态行与勾选） |
| ⑤ r1 | I-4 | Info | publisher 层 sink 冲突路径无直接测试 | 记录在案（T5 + P2/P3 覆盖） |
| ⑤ r1 | I-5 | Info | `observeAgentRunnerOptions` 观测缝生产恒 nil | 记录在案 |
| ⑥ r1 | F-1 | Medium | 预检后账本消失可能进入 `bootstrap` 创建分支 | 已修（fix2；exists-only） |
| ⑥ r2 | 1 | High | 读侧 admission/dispatcher/reconfirmer 未走 durable 确认前缀（范围外观察） | 接受（⑦ r1 裁定为候选 A 范围外后续片观察） |
| ⑥ r2 | 2 | Medium | 路径缺绝对/realpath/普通文件/身份归一 | 已修（fix3/fix4/fix6/fix7 加固） |
| ⑥ r3 | 1 | High | CLI 在硬化门前直接 `os.ReadFile` | 已修（fix4 `ReadDurableCostLedgerAt`） |
| ⑥ r3 | 2 | High | 读写仍用可变 caller spelling、未重绑文件身份 | 已修（fix4/fix6/fix7） |
| ⑥ r3 | 3 | Medium | 硬链接别名未拒绝 | 已修（fix4/fix6/fix7；链接数 == 1） |
| ⑦ r1 | H-1 | High | 公开打开入口锁内首次读未绑定预检身份 | 已闭合（fix5–fix7 句柄身份 + 双句柄比对） |
| ⑦ r1 | M-1 | Medium | T10 不钉公开入口 exists-only 接线 | 已闭合（fix5 after-precheck 钩子 + 测试） |
| ⑦ r1 | M-2 | Medium | P3/P4 未证明发布器重放重新确认 | 已闭合（fix5 `faultCalls > 0`） |
| ⑦ r1 | M-3 | Medium | ② 升级授权转述矛盾 | 已修（方案 r1/r2 作废旧触发句、指向裁定与 ADR-071） |
| ⑦ r1 | M-4 | Medium | 最终保护面证据未完整材料化 | 已闭合（final diff/untracked/index/hash 证据齐备） |
| ⑦ r1 | L-1 | Low | P5 仅零值 ack 拒收；publisher 不匹配 ack 分支不可达 | 记录在案（P5 收窄登记、不扩接口） |
| ⑦ r2 | H-1 | High | 残余：链接数预查经路径 `os.Open`、未在同一读取句柄复核 | 已闭合（fix6/fix7） |
| ⑦ r2 | Low | Low | gofmt/encoding 摘要与原始日志不符 | 已修（摘要更正；原始日志保留） |
| ⑦ r3 | H-1 | High | Windows `os.Lstat` 身份未固定（`SameFile` 路径重解析） | 已闭合（fix7 句柄身份固定 + 双句柄比对） |
| ⑦ r3 | Medium | Medium | Windows 8.3 短名可分第二把锁 | 已闭合（fix7 `GetFinalPathNameByHandleW` 规范终名共享锁） |
| ⑦ r3 | Low | Low | 1→2 测试未复用同一句柄 | 已闭合（fix7 同句柄两次采样） |
| ⑦ Neon | XR-01 | Medium | 4 处 P145 测试与 canonical `Path()` 字面比较（windows-latest 8.3 必红）；叶名守卫不足 | 已闭合（fix8 `EvalSymlinks` 归一 + 短祖先测试） |
| ⑦ Neon | XR-02 | Low | Windows canonical helper 每次重建 `LazyProc`/无 `.Find()`/无界缓冲 | 已闭合（fix8 包级 `LazyProc` + `.Find()` + 65536 上限） |
| ⑦ Neon | XR-03 | Low | `final-untracked.txt` 陈旧哈希 + 头注 `before ⑦ r2` | 已闭合（主控重排脚本顺序并刷新） |
| ⑦ Neon | XR-04 | Info | `DEV_PLAN` 状态、verbose 未含 console、skips 说明 | 已修（⑧a 更新 `DEV_PLAN`/台账；`test-p145-verbose.txt` 已含 console；最终归档/重算在 ⑧b） |
| GLM batch2 | M-1 | Medium | EN 报告 L5 自述倒置（把 EN 件写成 CN 权威） | 已修（EN L5 改为 EN 镜像 + CN 权威指针） |
| GLM batch2 | L-1 | Low | 台账 EN c 项「§7 full list」符号核查 | 记录在案（CN 原文为节号 §七，非圈号 ⑦；与 P143/P144 译法一致，非缺陷） |
| ⑨ | — | — | 截至草稿无新发现；⑨ 三作用域与终稿读数由控制员记录 | 记录在案 |

## 8 偏离 / 额度例外 / ⑨ 自检

- 偏离登记：D = 1（D-1：③ r2 误删 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/`、违反 ⑧c 前只增不删；证据包未受影响；主控重建回执 6 件并登记）。A-1（主控短暂覆盖 `01-plan/01-proposal-r1.md` 并当日恢复、自报自纠，不记 D）。无 R 事件。
- 额度例外：无独立 OB；⑦ 预设（Sol Max 1 终审 + 2 复审收窄 + Neon Extra High 交叉 1）低于 M 档行 1+4 字面，系用户 2026-12-28 裁定、不得作先例，按 OB-37 元规则由 ADR-071 独立登记（含四要素）。
- ② 升级条款：触发一次（⑦ 复审额度 2/2 用尽且残余 High + Medium + Low；`prfrail-implementer` + `DeepSeek V4 Pro (deepseek)` 承做 fix7，下不为例；fix8 已回退 Flash；ADR-071 双语登记）。
- 额度汇总：① 2/2 · ② 1 实现 + fix1–fix8（含 fix7 一次 V4 Pro 升级）· ③ 2 · ④ 1（主控）· ⑤ 1/2（r1 PASS）· ⑥ 3/3（用尽）· 盲审 0（§7.7 不抽）· ⑦ Sol 3（1 终审 + 2 复审收窄；额度 2/2 用尽、无加轮）· ⑦ Neon 1/1 · GLM 3/3（batch1 PASS / batch2 FINDINGS 1 Medium 已修 + 1 Low 记录 / batch3 PASS）· ⑧ a/b · 探针 0 · K3.1 Pro 0。
- ⑨ 自检：终稿复验通过——三作用域 tree/index/ci `TOTAL_FAIL=0`（tree/index changed=119；ci changed=2）；SELFTEST 849/849；`go test -count=1 ./...` 15 包 ok（adapters 298.399s / console 34.359s / tickets 9.770s）；P145 逐例 41 PASS / 4 SKIP / 0 FAIL；contracts 4/4；编码 violations=0；G4b `unknown=[]`；六形状/镜像 0 mismatch（`05-gates/report-mirror-final.txt`）。
- 硬边界逐条：零准则 / 门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）/ `tools/gates/**` 判据本体 / `cmd` / `.github` / ARCHITECTURE / OPERATIONS / SECURITY 改动；P39/P40 冻结 6 文件零改动；SELFTEST 849/849 基线不变；不 commit/push（停于 ⑩ 报授权）；不做 gitee。
- 报告对自检：CN/EN 行数与逐行形状 0 mismatch；`sixstage` 围栏与 `04-reviews/06-independent-scan-r3.md` 自 `## Section A` 至末行逐字节一致（严重度标记已按 G7-f 大小写归一，仅大小写、内容逐字未变，同 P141 先例）；`artifacts` 围栏覆盖当前变更/新增路径；§12 回填槽在 ⑩ 授权提交后回填。

## 9 门禁结果

| 项 | 判据或内容 | 读数 |
|---|---|---|
| 格式 | `gofmt -l .` 原始 / 本片 Go 文件 | 原始仅列 2 个范围外 P135 临时文件（`gofmt-final.txt`）；本片空（`gofmt-slice-final.txt`） |
| 编译/静态 | `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./internal/...` / `go vet -tags c6slot ./internal/console ./internal/adapters` | 全 exit 0、无输出（`build-final.txt` / `vet-final.txt` / `vet-linux-final.txt` / `vet-c6slot-final.txt`） |
| 全量测试 | `go test -count=1 ./...` | 15 个 `ok`、0 个 `FAIL`（adapters 298.399s / console 34.359s / tickets 9.770s；`test-default-all-final.txt`） |
| P145 逐例 | `go test -count=1 -v -run=TestP145 ./internal/tickets ./internal/adapters ./internal/console` | PASS 41 / SKIP 4 / FAIL 0（含 console 2 条接线用例与 Windows 8.3 两用例；`test-p145-verbose-final.txt`） |
| 契约测试 | `npm --prefix tools/contracts test` | tests 4 / pass 4 / fail 0（fixtureCount 157；`contracts-final.txt`） |
| 保护面 | `git diff --stat HEAD -- <冻结 8 件 + 保护面>` | 空（`protected-paths-final.txt`） |
| 基线对照 | 门表 / CONTRACTS / 准则镜像 + `tools/gates` 101 路径 + schemas 38 + fixtures 17 | 全部 MATCH、`OVERALL_BASELINE_MATCH=true`（`hash-baseline-final.txt`） |
| 编码终稿 | 变更/新增文件 BOM + LF 核验 | `encoding-final.txt` 尾行 `scanned=119 violations=0`（⑧b 按最终字节） |
| tree 门禁 | `node tools/gates/gate.js --all --skip-base --scope=tree` | `TOTAL_FAIL=0`（changed=119；`gate-final-tree.txt`；G4b `unknown=[]`、G6-4 PASS、G8-a/b/d PASS） |
| SELFTEST | `node tools/gates/selftest.js` | 849/849（`selftest-final.txt`） |
| 三作用域终稿 | `--all --skip-base` 的 tree / index / ci | tree / index / ci 均 `TOTAL_FAIL=0`（changed=119 / 119 / 2；`gate-final-{tree,index,ci}.txt`；ci 按本地默认 `HEAD^..HEAD`=`7ce641b`） |
| 双语守恒 | numstat 对称 + 六形状 + 报告对逐行形状 | ADR 对 `+1/-0`、DEV_PLAN 对 `+1/-0`、台账对 `+29/-0` 对称；报告对等行数、逐行形状 0 mismatch（`report-mirror-final.txt`） |
| G2/G4b/G6-4 | 禁用占位语 / 新字白名单 / 过期字面 | 全 PASS（G2 0 命中、G4b `unknown=[]`、G6-4 0 命中；`gate-final-tree.txt`） |

## 10 ⑧c 收尾

- ⑧c 收尾已执行：清除 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/` 整目录；保留 `tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读冻结工作集）与 `tmp/gates-cache/`；清理后二次回读 tmp 顶层仅 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/`，staged 与 worktree 一致（`git diff --name-only` 空）。
- 定稿前 tmp 曾含本片工作目录与回执/脚本（⑧c 前只增不删；D-1 已登记）；⑧c 清理后二次回读已确认上述顶层三件，临时件不随主提交入库。

## 11 计量

- 探针 0；R = 0、D = 1（D-1）；环境：Windows 本机、无 VM、无代理。
- 审查额度汇总：① 2/2 · ② 1 实现 + fix1–fix8（含 fix7 一次 V4 Pro 升级）· ③ 2 · ④ 1（主控）· ⑤ 1/2（r1 PASS）· ⑥ 3/3（用尽）· 盲审 0（§7.7 不抽）· ⑦ Sol 3（1 终审 + 2 复审收窄；额度 2/2 用尽、无加轮）· ⑦ Neon 1/1 · GLM 3/3（batch1 PASS / batch2 FINDINGS 1 Medium 已修 + 1 Low 记录 / batch3 PASS）· ⑧ a/b · 探针 0 · K3.1 Pro 0。
- 派单回执：26 件（六字段 `role` / `model` / `stage` / `startedAt` / `reason` / `retryOf`；21 件前序 + GLM ×3 + ⑧a + ⑧b）；逐件在 `06-dispatch-receipts/`。
- 提交授权：停于 ⑩ 报「N commit + N push」同轮授权（仅 origin SSH、绝不 gitee）；本片未执行提交与推送。
- 附注：D-1 重建回执 6 件（`01-design` / `01-remediation-review` / `02-implement` / `02-fix1` / `03-verify-r1` / `03-verify-r2`）；A-1 见 §4.3 / §5.1。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 2 commit + 2 push（主提交 + §11.2 回填）；主提交 push：`7ce641b..25f148e main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `25f148e`（`25f148e5a645ffe27db2d2ac474c83c2cbc818a3`；提交信息 `feat: wire durable cost-ledger persistence into terminal settlement (P145)`，暂存集 119 项）；§11.2 回填提交：`docs: backfill P145 report section 12 and ledger closeout`（docs-only；hash 与回填 CI run 见 ⑩ 终态回执） |
| CI run 号 | `52272818707`（head `25f148e`，https://github.com/larsonzh/prfrail/actions/runs/52272818707） |
| CI 结论 | **success**：Go ubuntu-latest / Go windows-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿 `GATE REPORT scope=ci changed=119`、`TOTAL_FAIL=0`；两腿 `SELFTEST: PASS 849/849`；两腿各 15 包 `ok`；目标包级 `ok` 证据：ubuntu Test `internal/adapters 15.874s` / `internal/console 6.961s` / `internal/tickets 3.575s`、windows Test `internal/adapters 100.699s` / `internal/console 47.374s` / `internal/tickets 7.548s`；ubuntu Race 腿 success（`internal/adapters 107.271s` / `internal/console 28.762s` / `internal/tickets 8.870s`）；ubuntu Contract fixtures 腿 success；windows Race 与 Contract fixtures 腿 skipped 属预期；报告对 no-tail = 422/422（带尾行口径 423；P139 先例） |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: backfill P145 report section 12 and ledger closeout`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实；no-tail 422/422）；台账 P145 段：已补注（主提交 hash + CI run + 双腿读数 + 报告对 no-tail 口径）；证据包：`MANIFEST.md` / `SHA256SUMS.txt` 同轮重算（`05-gates/report-mirror-final.txt` 刷新为 no-tail 口径）；DEV_PLAN：不适用；ADR：不适用 |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | receipt |
|---|---|---|---|---|
| ① r1 方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（14 节；推荐候选 A） | `06-dispatch-receipts/01-design.json` |
| ① r2 停点整改复核 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `RE-REVIEW: PASS`（§2.4 误读修正） | `06-dispatch-receipts/01-remediation-review.json` |
| ② 实现 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 候选 A 接线落地；P39/P40 冻结件零改动 | `06-dispatch-receipts/02-implement.json` |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ③ F-1（Medium） | `06-dispatch-receipts/02-fix1.json` |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑥ r1 F-1（Medium） | `06-dispatch-receipts/02-fix2.json` |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑥ r2 finding 2（Medium） | `06-dispatch-receipts/02-fix3.json` |
| ② fix4 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑥ r3 findings 1–3 | `06-dispatch-receipts/02-fix4.json` |
| ② fix5 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑦ r1 H-1/M-1/M-2 | `06-dispatch-receipts/02-fix5.json` |
| ② fix6 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑦ r2 H-1 残余 + Low | `06-dispatch-receipts/02-fix6.json` |
| ② fix7 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | 闭合 ⑦ r3 残余；升级条款触发；下不为例 | `06-dispatch-receipts/02-fix7.json` |
| ② fix8 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 Neon XR-01/XR-02；回退 Flash | `06-dispatch-receipts/02-fix8.json` |
| ③ r1 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: FINDINGS`（F-1 Medium + F-2 Low） | `06-dispatch-receipts/03-verify-r1.json` |
| ③ r2 复审 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS`（F-1 闭合） | `06-dispatch-receipts/03-verify-r2.json` |
| ⑤ r1 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS`（0 Medium+） | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ r1 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（1 Medium） | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（1 High + 1 Medium） | `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ r3 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（2 High + 1 Medium；3/3 用尽） | `06-dispatch-receipts/06-independent-scan-r3.json` |
| ⑦ Sol r1 终审 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS`（H-1 + M-1..M-4 + L-1） | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ Sol r2 复审 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS`（H-1 PARTIAL + Low） | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ Sol r3 复审 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS`（残余 High + Medium + Low；复审 2/2 用尽） | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ Neon 交叉 1 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（XR-01..XR-04） | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS`（0 findings；4 Info） | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: FINDINGS`（M-1 Medium 已修 + L-1 Low 记录在案） | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS`（0 findings；2 备注观察） | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧a 报告初稿与封包 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 报告对初稿 + 阶段封包 | `06-dispatch-receipts/08-docs-a.json` |
| ⑧b 报告定稿 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 定稿完成（终稿读数、完成态同步、MANIFEST 重算、⑧c 记录） | `06-dispatch-receipts/08-docs-b.json` |

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-briefing.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/baseline-summary.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/tools-gates-baseline-sha256.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/03-verify/tester-report-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/03-verify/tester-report-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/build.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/contracts.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/encoding.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-diff.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-untracked-diff.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-untracked.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix5-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix6-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix7-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix8-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/gofmt-slice.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/gofmt.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/hash-baseline-check.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/index-state.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/protected-paths.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/summary.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/test-all.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/test-p145-verbose.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/vet-c6slot.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/vet-linux.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/vet.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-input-package.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-neon-findings-disposition.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-r2-input-package.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-r3-findings-disposition.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-r3-input-package.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/build-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/contracts-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/encoding-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gofmt-slice-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/hash-baseline-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/protected-paths-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/report-mirror-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/selftest-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/test-p145-verbose-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/vet-c6slot-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/vet-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/01-remediation-review.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix4.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix5.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix6.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix7.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix8.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-glm/batch1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-glm/batch2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-glm/batch3.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/MANIFEST.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/SHA256SUMS.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/freedom-list.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/input-list.md	repo
docs/validation/p145-s2-cost-ledger-persistence.md	repo
docs/validation/p145-s2-cost-ledger-persistence_EN.md	repo
internal/adapters/agent_runner_terminal_publisher.go	repo
internal/adapters/agent_runner_terminal_publisher_test.go	repo
internal/console/cli.go	repo
internal/console/p145_cost_ledger_sink_wiring_test.go	repo
internal/console/runtime_agent.go	repo
internal/tickets/durable_cost_ledger_links_unix.go	repo
internal/tickets/durable_cost_ledger_links_windows.go	repo
internal/tickets/durable_cost_ledger_open_unix.go	repo
internal/tickets/durable_cost_ledger_open_windows.go	repo
internal/tickets/durable_cost_ledger_path.go	repo
internal/tickets/durable_cost_ledger_path_test.go	repo
internal/tickets/durable_cost_ledger_path_unix_test.go	repo
internal/tickets/durable_cost_ledger_path_windows_test.go	repo
```
