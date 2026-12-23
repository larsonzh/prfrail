# P136 报告：S2-LAUNCH-TERMINAL-DURABILITY（launch/terminal 类耐久证据生产与解析器接线 · 实现/验证类 · 机制 D = honest unresolved · 停于 ⑩ 请求提交授权）

- 切片：`S2-LAUNCH-TERMINAL-DURABILITY`（P136；来源 = v115 快照 §四/§六「下一项 = 待用户点名新方向」+ P135 提升腿实证 `RecordLaunchReceipt` 阻断 + 用户 2026-12-22 点名）· 分级 `[SLICE]` · 实现/验证类 · 规模 M-L · 高风险（机器状态 / 崩溃注入 / 生产解析器深水轮）
- 日期：2026-12-23 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `a91e256` · 准则 v1.99（未升版）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（tree changed=0 / index changed=0 / ci changed=3）· 起跑 R = 0、D = 0
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`（整改轮起一次性升 `DeepSeek V4 Pro (deepseek)`）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 3/3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 3 次（授权 1、越界 2）· ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` 4 读（1+2 → 额度例外 1）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 0 次（未派发，如实登记）· 探针 0
- 环境：Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0；P135 提升腿不代执行
- 边界：零门表改动、零 CONTRACTS 改动、准则规则正文与版本零改动（v1.99 不动）、零 schemas / fixtures（157）改动、零 `tools/gates/**` 判据本体改动、解析器零改动；不宣称解锁 S-G1 / S-G8；不执行 commit / push（停于 ⑩ 请求授权，仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；未覆盖项一律 fail-closed 归因，不冒充通过；L/T 发布耐久恒 unproven（机制 D），P135 提升腿维持阻断，本报告不记为通过、不宣称 S-G1 / S-G8 解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现/验证类（`[SLICE]`）；M-L 高风险；零门表 / 契约 / 准则规则正文改动；生产解析器零改动；机制裁定 = D（honest unresolved） |
| 停点 1 | 用户 2026-12-22 真实裁定：a = **D（honest unresolved）**（否决 A：CONTRACTS「Windows 升级路径」前置 (i) 协议先行修订为硬前置、C6 接缝范围句仅 R/C 槽、附件 C 仅 C6 槽表、B3b C1 基线臂永不 proven）；b / c 采纳；d 确认；e 轮次重裁（⑦ Sol Max 深度档 1+2 + Neon 交叉可选） |
| 技术结论 | 50 轮（2 类 × 5 阶段 × N=5）全量观测：`verdict=unresolved`、`counterexamples=0`、`visibilityAnomalies=0`、`invalidRounds=0`、`gateOk=False`（A7 区分力未建立） |
| 解析器 | 零改动：`publicationDurabilityProductionEvidence` 不增 L/T 条目；c6slot 构建仍仅 1 条 `request-completion` 条目；默认构建恒 unproven；L/T 恒 unproven |
| P135 提升腿 | 维持阻断（`RecordLaunchReceipt` 不放行）、本片不代执行、不写 PASS、不宣称解锁 |
| ⑦ 终态 | r1 FINDINGS（5 High + 5 Medium + 1 Low）→ 全量整改 + 50 轮重跑 → r2 FINDINGS → r3 FINDINGS → 用户裁定 r3 收窄整改 → r4 结论 `FINAL REVIEW: FINDINGS`（1 项残余 = 20 号派单回执漏列，清单机械缺口，已由 ⑧a 归档后重建清单机械闭合；无代码 / 证据口径残余）；r4 后不再加轮 |
| 偏离登记 | 盲审授权 1 实际 3（越界、不追认）；⑦ 第 4 读额度例外；② 整改角色一次性升 V4 Pro；② r3 子代理连接超时中断后主控承接重跑（流程偏离、不得作先例）；均入 ADR-063；⑥ 3/3 用尽 |
| R / D | D = 0；R 终值按 §9.2 由 ⑩ 前汇算（⑦ r3 停报裁决口径）；r1 停报裁定确认 R = 3；探针 0 |
| 未证明项 | L/T 发布耐久恒 unproven（机制 D）；A7 区分力门未建立；launch-identity / terminal-closure 记录类 UNCOVERED；跨平台 / 断电 / 长期耐久不在前提 P |
| 硬边界 | 机制 D 不代表任何门解锁；不宣称 S-G1 / S-G8 解锁 |
| 收口 | 主提交 `e393c825` 已提交并推送 origin（SSH）；§12 回填已随附（CI run `51412993306` 双腿 success） |

## 2 停点 1 裁定（D）与理由

| 路径 | 裁定 | 依据 |
|---|---|---|
| A（增填 `{windows,"",L}` / `{windows,"",T}` 两条 + ③ 转 proven） | **否决** | CONTRACTS「Windows 升级路径」前置 (i) 协议先行修订 + 独立评审为硬前置；C6 接缝范围句仅 R/C 槽且显式禁止其它记录迁入槽容器；附件 C 仅 C6 槽表（前置 (ii) 字面不满足）；B3b 已冻结 C1（`os.Link` + Windows 父目录步 no-op）永不 proven。A 在本片内落地 = 代码 / 证据先行、协议后补，越出本片边界 |
| D（honest unresolved） | **采纳** | plain link 路径在契约语义下不构成持久化机制（契约只承认槽 flush / fsync 类机制），机制证据缺失 ⇒ unresolved；record-linked 可见性只作观察事实注释、不作耐久等级 |

- ① 保留：按 A7 五条件生产 L/T 两矩阵（方案 ii = 50 轮：每类首记录 receipt / intent × 5 阶段 × 5 轮），identity / closure 显式 UNCOVERED，`verdict = unresolved`。
- ② 撤销增填：解析器零改动（`publicationDurabilityProductionEvidence` 不增 L/T 条目）；B7 钉住测试维持或仅补 L/T 恒 unproven 负断言，反外推守恒。
- ③ 重述：机械验证 = c6slot 构建 `PublicationDurabilityFor(windows,"",Launch)==unproven` 且 `Terminal==unproven` + 默认构建同口径 + 无跨类跨平台外推。
- ④ 撤销：P135 提升腿维持阻断（`RecordLaunchReceipt` 不放行）、本片不代执行、不写 PASS、不宣称解锁。
- 后续登记（不启动）：协议修订候选片入台账队列（编号顺延建议 P137，标识 `S2-LT-DURABILITY-CONTRACT-AMENDMENT`）。

## 3 机制矩阵设计与读数（2 类 × 5 阶段 × N=5）

| 维度 | 取值 |
|---|---|
| 记录类 | 2 类：`launch-intent`（L）、`terminal-intent`（T） |
| 阶段 | 5：`temp-written`、`temp-synced`、`temp-closed`、`record-linked`、`parent-synced` |
| 每单元轮数 | N = 5（`-Rounds` 必须恰为 5，`p136MaxRounds = 5` 钉住） |
| 单元 / 轮次总数 | 10 单元 × 5 轮 = 50 轮（`rounds=50`、`cells=10`、`roundsPerCell=5`） |
| 前提 P | Windows 主机、本地 NTFS 卷、`windows && c6slot` 构建且 C6 预建槽激活、plain no-replace link 路径（Windows 父目录耐久步为 no-op）、注入 = 进程 kill（页缓存保留，非断电）、单主机 |
| 载荷尺寸（逐类实测） | request R = 1091 B；launch-intent L = 629 B；terminal-intent T = 2300 B |
| 显式 UNCOVERED | `launch-identity`、`terminal-closure` 记录类未跑；不含断电、物理硬件 / 固件、其它平台、其它文件系统、SMB / 共享卷、提升态运行、长期保证 |

| A7 五条件 | 读数 |
|---|---|
| 允许集可逐轮复算 | `allowedSetOk=True`（允许集 = `temp-written` / `temp-synced` / `temp-closed` 缺席；`record-linked` / `parent-synced` 为 present-complete） |
| 决定格机制证据 | `decisionCellsMechanismOk=False`（`mechanismReason = plain-link-not-contract-recognized-persistence-mechanism`） |
| 区分力门 | `ok=false` / `established=false`；可见性观察 = 负控（`temp-written`）10/10 丢失、正控（`record-linked`）10/10 存活，仅能区分是否已链接，不能判耐久 |
| 全局不变量 | `corruption=0`、`partialReadable=0`；`prebuildReopenOk` / `requestSlotUnchanged` / `prebuildSetUnchanged` / `stateInspectConsistent` 恒真；`reopenLaunchDurability=unproven`、`reopenTerminalDurability=unproven` |
| journal 全链 | `journalChainOk=True`（50 条全 `result=ok`） |

- 定案口径：plain link 路径在契约语义下不构成持久化机制（契约只承认槽 flush / fsync 类机制），机制证据缺失 ⇒ `unresolved`；record-linked 可见性只作观察事实注释、不作等级。
- 矩阵事实（07-evidence 复核）：`verdict=unresolved`、`counterexamples=0`、`visibilityAnomalies=0`、`invalidRounds=0`、`rounds=50`；全部轮 `roundVerdict=ok`、`mechanismEvidence=false`。

## 4 机器验证与负测清单（含 r4 四项）

| 项 | r4 判定 | 依据（file:line） |
|---|---|---|
| H1 发布前四者一一对应且非空 | PASS | `tools/p136-rig/New-P136Evidence.ps1:465-523`（目录、非空记录、`roundId` 与目录、marker 缺失 / 空 / 轮次绑定、空 `verdict.json` 与空 `verdict` 字段均拒）；`tools/p136-rig/Test-P136Rig.ps1:1285-1300`（两项负测） |
| H3 Go 聚合器按 `roundVerdict` 过滤失败轮 | PASS | `internal/adapters/agent_runner_native_p136_windows_test.go:1751-1766`（失败轮不参与反例与可见性分类）、`:2127-2155`（全部断言通过后才写 `verdict.json`）、`:2197-2224`（失败轮带机制证据负测） |
| M1 PID 绑定 + marker / 退出记录比对 | PASS | `tools/p136-rig/Get-P136Verdict.ps1:1489-1495`（marker PID 与轮记录 PID 相等且为正）、`:2163-2178`（`marker -> round -> cut` 绑定链并核摘要与退出确认）；`Test-P136Rig.ps1:1120-1127`（只改退出记录 PID 的负测） |
| Low `claimScope` 由轮次参数推导 | PASS | `agent_runner_native_p136_windows_test.go:200-202`（`%d/%d` 与两倍轮次推导，无写死 5/5、10/10）、`:88` / `:186-187`（上界钉住）；`tools/p136-rig/Invoke-P136Matrix.ps1:94-95`（`-Rounds` 必须恰为 5） |
| ③ r4 全量与 P133 处置 | PASS | `04-local/go-test-c6slot-adapters-fullcheck-r4.txt`（exit 0、包级 `ok ... 251.291s`）；P133 未复现超时、DR-6 未触发（`03-verify/03-verify-r4.md`） |
| 证据包一致性 | ⑧a 闭合 | ⑦ r4 时点漏列 20 号派单回执；⑧a 归档后按 `normalize.mjs` → `build-manifest.mjs` 重建清单，条目数与磁盘载荷集合相等（G8-b 自洽，见 §9） |

| 负测 / 自检 | 项 | 读数 |
|---|---|---|
| `negative-archive-missing-round-record-rejected` | H1 | PASS（双 shell） |
| `negative-archive-empty-verdict-rejected` | H1 | PASS（双 shell） |
| `negative-cut-child-pid-unbound-rejected` | M1 | PASS（双 shell，精确拒因 `childPid is not bound to the round marker and exit evidence`） |
| `negative-matrix-rounds-above-premise-rejected` | Low | PASS（双 shell） |
| 此前轮次负测（含语义漏检负夹具、越集分类、stdout 字段失配、inventory 超读、后代 reparse 等） | r1–r3 整改项 | PASS（自检全量覆盖） |
| 双 shell 自检 | 自检总读数 | `checks=46 failures=0` / `P136-RIG-SELFTEST: PASS` |
| 双 shell 验证器 | 归档复算 | `GET-P136-VERDICT: PASS`（`rounds=50`、`counterexamples=0`、`visibilityAnomalies=0`、`gateOk=False`、`verdict=unresolved`） |

## 5 解析器零改动证据

- `publicationDurabilityProductionEvidence` 未增 L/T 条目；`agent_runner_replay_store_c6_evidence.go` 不在 diff 中，c6slot 构建仍仅 1 条 `{windows,"",request-completion}` 证据（⑤ 预审 grep 核实）。
- B7 钉住测试：`TestP134PublicationDurabilityWiringC6Slot`（c6slot 构建）PASS，`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows`（默认构建）PASS（`04-local/b7-c6slot-named.txt` / `04-local/b7-default-named.txt`）。
- 反外推守恒：默认构建证据集为空、恒 unproven；L/T 恒 unproven；无跨类、跨平台外推；P136 以独立文件 `agent_runner_publication_durability_p136_windows_test.go` 补 L/T 恒 unproven 负断言（解析器级 + store seam 级 + linux / 其它前提反外推），与 B7 同向、无冲突。
- 生产 `.go` 文件零改动：diff 中无生产代码，仅新增 2 个 `*_p136_windows_test.go` 与 `tools/p136-rig/` 证据装置脚本。

## 6 P135 提升腿阻断与 P137 候选

- P135 提升腿维持阻断（停点 1 裁定 ④ 撤销）：`RecordLaunchReceipt` 不放行；本片不代执行、不写 PASS、不宣称 S-G1 / S-G8 解锁；试点结论维持 pending 用户腿。
- P137 候选 `S2-LT-DURABILITY-CONTRACT-AMENDMENT`（未启动、不占切片号）：L/T 发布耐久协议先行修订 + 独立评审 + CONTRACTS「C6 判定路径」接缝范围句「停下升级用户裁决」落地；修订闭环后再另立接线片；依赖 = P136 闭环 + 用户点名。

## 7 ③ / ④ 全量读数

| 项 | 读数 | 证据 |
|---|---|---|
| c6slot 全量包（r4 前台新跑） | `go test -tags c6slot -count=1 ./internal/adapters/` → `ok .../internal/adapters 251.291s`（exit 0） | `04-local/go-test-c6slot-adapters-fullcheck-r4.txt` |
| P133 处置 | 未复现超时、全量单次通过、DR-6 未触发 | `03-verify/03-verify-r4.md` |
| P136 具名（`p136native,c6slot`） | `PASS=8 FAIL=0`（`ok ... 7.280s`） | `04-local/go-test-p136native-adapters-r4.txt` |
| 默认全量 | `go test -count=1 ./...` → exit 0 | `04-local/go-test-default-all-r4.txt` |
| gofmt | 仅报 `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go`（gitignore 临时目录，非本切片） | `04-local/gofmt.txt` |
| `go vet` / linux vet | 均 exit 0 | `04-local/go-vet.txt` / `04-local/go-vet-linux.txt` |
| 双 shell 自检 | `checks=46 failures=0`；scratch 清理 `existsAfter=False` | `04-local/selftest-ps5-r4.txt` / `04-local/selftest-pwsh7-r4.txt` |
| 双 shell 验证器 | `GET-P136-VERDICT: PASS`；`rounds=50 cells=10 roundsPerCell=5 allowedSetOk=True decisionCellsMechanismOk=False gateOk=False visibilityAnomalies=0 invalidRounds=0 counterexamples=0 verdict=unresolved` | `04-local/verifier-evidence-ps5-r4.txt` / `04-local/verifier-evidence-pwsh7-r4.txt` |
| ③ 契约核对 r1 | `TEST: PASS WITH FINDINGS`（停点 1 D 一致性、解析器零改动、L/T 恒 unproven、矩阵 unresolved、红线未触） | `06-dispatch-receipts/03-verify-r1.json` |
| ⑨ 收口读数（⑧b 实测） | 三作用域 tree / index / ci `TOTAL_FAIL=0`；`SELFTEST: PASS 849/849`；gofmt 空输出；`go build ./...` / c6slot 构建 / `go vet ./...` / c6slot vet / linux vet 均 exit 0；默认全量 `go test -count=1 ./...` 15 包全 `ok`（`internal/adapters 278.678s`）exit 0；contracts npm `# tests 4` / `# pass 4` / `# fail 0` | `05-gates/final/`；⑧b 重跑日志 `tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/gatecheck/`；§12 回填槽 |

## 8 审查体系与额度 / 偏离登记

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ⑤ 预审 | `deep-reasoner` · V4 Pro | r1 + 整改后 1 读 | `PRE-REVIEW: PASS`（r1 无 Medium+ 发现，仅 4 条 Low 记录项） |
| ⑥ 独立扫描 | `independent-reviewer` · MAI Code 2 Flash | 3/3（额度用尽） | r1 PASS；r2 / r3 报 FINDINGS（已整改） |
| 盲审 | `independent-reviewer` · Codex 常规档 | 3 次（授权 1、越界 2） | r1 `PASS WITH FIXES` → r2 FINDINGS → r3 `PASS` |
| ⑦ 终审 | `independent-reviewer` · Sol Max 深度档 | 4 读（r1–r4） | r1 FINDINGS（5 High + 5 Medium + 1 Low）→ r2 FINDINGS → r3 FINDINGS → r4 `FINDINGS (1)` |
| ② 整改 | `prfrail-implementer` | r1 Flash → r2 / r3 / r4 V4 Pro | 全量整改 + 50 轮重跑 + r4 窄改（H1 / H3 / M1 / Low） |
| ③ 验证 | `prfrail-tester` · Flash | r1 契约核对 + r2 / r3 / r4 | r1 PASS WITH FINDINGS → r2 FINDINGS（F-1..F-5）→ r3 `TEST: DONE` → r4 `VERIFY: PASS` |
| GLM 批量辅助 | `deep-reasoner` · GLM-5.3-Flash | 0 次 | 未派发（如实登记） |

| 编号 | 偏离 | 登记 |
|---|---|---|
| E-1 | 盲审额度越界 | 授权 1、实际 3（r2 / r3 为有实质整改内容的重审）⇒ 不追认为原位重跑、不得转记 Sol 复审；ADR-063 ④ 如实登记、不得作先例 |
| E-2 | ⑦ 第 4 读额度例外 | 停点 1 额度 1+2 用尽后，用户 2026-12-23 裁定授权第 4 读（窄核 H1 / H3 / M1 / Low + ③ 全量绿 + P133 处置）；按 §1.7.4 五要素入 ADR-063 ⑤、不得作先例 |
| E-3 | ② 整改角色一次性升级 | 自 r1 停报裁决起 ② 整改轮次由 Flash 一次性升 `DeepSeek V4 Pro (deepseek)`（事前例外、比照 ADR-061、不得作先例）；入 ADR-063 ③ |
| E-4 | 主控承接重跑 | ② r3 子代理连接超时中断后由主控承接重跑 = 流程偏离、如实登记、不得作先例（D 不记）；入 ADR-063 ⑥ |
| E-5 | ⑥ 额度用尽 | 3/3 用尽（r1 PASS、r2 / r3 FINDINGS），不再补轮 |
| E-6 | ⑦ r4 残余 | r4 结论 1 项残余 = 20 号派单回执漏列（清单机械缺口）；按 r3 停报裁决「r4 后不再加轮」以登记收口，由 ⑧a 重建清单闭合；无代码与证据口径残余 |

### ⑥ 独立扫描 r1 逐字转录

```sixstage
## Section A

INDEPENDENT SCAN: PASS

## Section B

无

## Section C

- 读取 `02-stop1/02-stop1-ruling.md`：裁定明确为 `D（honest unresolved）`，要求解析器零改动、50 轮、L/T 恒 unproven。
- 读取 `internal/adapters/agent_runner_replay_store_c6_evidence.go:44`：仍仅注册 R/C 一条证据；读取 `agent_runner_replay_store.go:92-120` 确认解析器纯按 `(平台×前提×记录类)` 匹配，未增加 L/T。
- 读取 `internal/adapters/agent_runner_publication_durability_p136_windows_test.go:7-47`：同时钉住 Windows/c6slot 与默认窗口口径，验证 L/T 为 unproven，并验证 R/C proven seam 不外推。
- 读取 `internal/adapters/agent_runner_native_p136_windows_test.go:1682-1857` 与 `premise.json`：覆盖 10 cells、每类 5 阶段 ×5 轮，共 50 轮；launch-identity/terminal-closure 明确 UNCOVERED。
- 读取 `matrix/verdict.json`：`verdict=unresolved`、`decisionCellsMechanismOk=false`、negative 10/10 lost、positive 10/10 survived、counterexamples=0、journalChainOk=true。
- 读取 `tools/p136-rig/Get-P136Verdict.ps1:1685-1711`：独立复算器把机制证据缺失封顶为 unresolved，并拒绝 mechanismEvidence=true、允集越界、corruption、journal/矩阵交叉不一致。
- 读取 `tools/p136-rig/Invoke-P136Matrix.ps1:79-115` 与 `New-P136Evidence.ps1`：矩阵拒绝仓库根、rig、非空输出及 reparse；归档拒绝覆盖、源/目标重叠和替换。
- 读取 ④ 本地读数目录：gofmt/build/vet/c6slot/linux vet/P136 native/default/c6slot 测试及 contracts npm 均显示 exit=0 或 pass；读取 `docs/CONTRACTS.md:243-263` 确认接缝仍只覆盖 R/C，未发现生产协议迁入 L/T 的痕迹。

## Section D

- 若删 `mechanismEvidence=false` 守卫：Go 聚合可改出 proven，原生矩阵末尾断言及复算器都会红。
- 若向解析器生产证据集新增任一 L/T 条目：P134 R/C 单条钉住、P136 L/T always-unproven 测试都会红。
- 若删 L/T 恒 unproven store/accessor 断言：P136 publication test 会红。
- 若删 50 轮覆盖约束：native aggregate 的 `completeCoverage` 与复算器的 10×N/round 计数都会红。
- 若删允许集、corruption、partial-readable、prebuild 重开或 journal invariants：对应 round 断言及复算器都会红。
- 若删 discrimination gate：negative/positive 总数和覆盖约束失效，native/recomputer 都会红。
- 若删非空/仓库根/rig/reparse/档案 no-replace 护栏：P136 rig 自检的负面 fixture 会红。
- 未覆盖的不变量：P134/P136 之外的字节级 diff、P134 freeze 件哈希守恒、P135 提升腿未被本片触碰，以及实际 `Test-P136Rig.ps1` 的独立运行回执。

## Section E

无法验证：我未执行命令，也无法亲自核验工作区 diff、P134 freeze 件实际哈希、P135 提升腿状态或 P136 rig 的实时自检结果；当前结论仅基于读取的裁定、实现、证据原文、复算脚本和本地读数。

若解析器证据集出现 L/T 条目、任一结果不再 unresolved、任一真实轮机制证据变为 true、50 轮覆盖断裂、允许集或 journal 出现反例，或字节级 diff 触碰 CONTRACTS/准则/schemas/fixtures/gates/p134-rig/门表，即可推翻 PASS。

INDEPENDENT SCAN: PASS
```

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 方案书 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书落盘 | `06-dispatch-receipts/01-proposal-r1.json` |
| ② 实现 r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 实现落盘 | `06-dispatch-receipts/02-implement-r1.json` |
| ③ 契约事实核对 r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | `06-dispatch-receipts/03-verify-r1.json` |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | `06-dispatch-receipts/06-scan-r1.json` |
| 盲审 r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: PASS WITH FIXES` | `06-dispatch-receipts/07-blind-review-r1.json` |
| 盲审 r2 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: FINDINGS` | `06-dispatch-receipts/07-blind-review-r2.json` |
| 盲审 r3 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: PASS` | `06-dispatch-receipts/07-blind-review-r3.json` |
| ⑦ 终审 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS` | `06-dispatch-receipts/08-final-review-r1.json` |
| ② 整改 r1 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | 十一项整改 + 50 轮重跑 | `06-dispatch-receipts/09-remediation-r1.json` |
| ③ 复验 r2 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: FINDINGS` | `06-dispatch-receipts/10-verify-r2.json` |
| ② 整改 r2 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | F-1..F-5 整改 + 重跑 | `06-dispatch-receipts/11-remediation-r2.json` |
| ③ 复验 r3 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | `06-dispatch-receipts/12-verify-r3.json` |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 整改闭复核 1 读 | `06-dispatch-receipts/13-pre-review-r2.json` |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | FINDINGS | `06-dispatch-receipts/14-scan-r2.json` |
| ⑥ 独立扫描 r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | FINDINGS | `06-dispatch-receipts/15-scan-r3.json` |
| ⑦ 复审 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: FINDINGS` | `06-dispatch-receipts/16-final-review-r2.json` |
| ⑦ 复审 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: FINDINGS` | `06-dispatch-receipts/17-final-review-r3.json` |
| ② 整改 r4 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | H1 / H3 / M1 / Low 窄改 | `06-dispatch-receipts/18-remediation-r4.json` |
| ③ 复验 r4 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS` | `06-dispatch-receipts/19-verify-r4.json` |
| ⑦ 终审 r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS` | `06-dispatch-receipts/20-final-review-r4.json` |
| ⑧a 文档 r1 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 报告对 + 台账 + 清单 + 门禁 | `06-dispatch-receipts/21-docs-a-r1.json` |
| ⑧b 文档 r1 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑨ 读数回填 + 围栏补齐 + 清单复建 | `06-dispatch-receipts/22-docs-b-r1.json` |

## 9 证据包索引

| 目录 / 文件 | 内容 |
|---|---|
| `00-step0/` | 步骤 0 三作用域门禁读数 + SELFTEST 基线 + 基线摘要 |
| `01-plan/` | ① 实现方案书（含停点 1 五项候选建议） |
| `02-stop1/` | 停点 1 候选 + 三轮用户裁定转录（停点 1 / r1 停报 / r3 停报） |
| `03-verify/` | ③ r2 / r3 / r4 复验报告 |
| `04-local/` | 本地验证 / 自检 / 验证器 / 整改记录（含 r4 全量读数） |
| `04-reviews/` | ⑤ / ⑥ / 盲审 / ⑦ 审查件与附注 |
| `06-dispatch-receipts/` | OB-161 六字段派单回执（22 份） |
| `07-evidence/` | L/T 矩阵原始证据：`premise.json`、`matrix/verdict.json`、`rounds/r001..r050`、`verifier/` |
| 根级 | `00-briefing.md`（起跑消息逐字）、`freedom-list.md`、`input-list.md` |
| `MANIFEST.md` | 归档条目清单（⑧a 重建，条目数与磁盘载荷集合相等） |
| `SHA256SUMS.txt` | 逐文件 sha256 校验清单（与 `MANIFEST.md` 同集合） |

- 清单重建链（⑧a 实测）：`node tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/normalize.mjs`（跳过 `07-evidence`）→ `node tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/build-manifest.mjs` → `node tools/gates/gate.js --all --scope=tree --skip-base`（`TOTAL_FAIL=0`）。
- 20 号派单回执漏列（⑦ r4 唯一残余）已在本次重建中纳入清单与哈希链，G8-b 自洽。

## 10 残余与未证明项

| 编号 | 项 | 登记 |
|---|---|---|
| U-1 | L/T 发布耐久机制证据缺失（机制 D） | L/T 恒 unproven；结论只在前提 P 下成立，不作跨平台 / 长期耐久声明 |
| U-2 | A7 区分力门未建立 | 可见性对照（负控 10/10 丢失、正控 10/10 存活）只列为观察，不作耐久等级 |
| U-3 | `launch-identity` / `terminal-closure` 记录类 | 显式 UNCOVERED，未跑 |
| U-4 | P135 提升腿 | 维持阻断（`RecordLaunchReceipt` 不放行），本片不代执行 |
| R-10-1 | ⑦ r4 残余（20 号派单回执漏列） | ⑧a 重建清单机械闭合；无代码 / 证据口径残余 |
| R-10-2 | P137 候选 | `S2-LT-DURABILITY-CONTRACT-AMENDMENT` 未启动，依赖 P136 闭环 + 用户点名 |
| R-10-3 | 偏离登记 | 见 §8（E-1..E-6）；均入 ADR-063 或记入本报告 |
| R-10-4 | R 终值 | 按 §9.2 由 ⑩ 前汇算；D = 0、探针 0 |

## 11 边界零触声明

| 边界 | 状态 |
|---|---|
| 准则规则正文与版本（v1.99） | 零改动 |
| CONTRACTS | 零改动 |
| 门表 `docs/validation/s1-exit{,_EN}.md` | 零改动 |
| schemas / fixtures（157） | 零改动 |
| `tools/gates/**` 判据本体 | 零改动 |
| 解析器 / 生产 Go 代码 | 零改动 |
| P124–P135 报告对与证据包 | 冻结、零改动 |
| README / INSTALLATION / OPERATIONS | 零改动 |
| ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY | 零改动 |
| sessbridge | 零改动 |
| 本片新增 | 报告对（本文件 + `_EN`）+ 证据包 + `tools/p136-rig/`（4 脚本）+ 2 个 `*_p136_windows_test.go` |

## 12 提交与 CI 回填槽

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 1 次 commit + 1 次 push：提交并推送 origin（SSH，`github.com:larsonzh/prfrail`），`a91e2565..e393c825 main -> main`；绝不 gitee |
| 提交号 | `e393c825`（提交信息 `feat: P136 launch/terminal durability matrices (mechanism D, unresolved)`，暂存集 486 项 = 480 A + 6 M） |
| CI run 号 | `51412993306`（head `e393c825`） |
| CI 结论 | **success**：Go windows-latest / Go ubuntu-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期，非失败）；两腿各 15 包全 `ok`、`FAIL github.com/...` 计数 0；包级 ok 证据：windows `ok .../internal/adapters 139.196s`、ubuntu `ok .../internal/adapters 17.883s`（其余 14 包同类 `ok` 行）；两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=486`、`TOTAL_FAIL=0` |
| ⑨ 收口读数 | ⑧b 实测：tree / index / ci 三作用域 `TOTAL_FAIL=0`（`--skip-base`）；`SELFTEST: PASS 849/849`；gofmt 空输出；`go build ./...` / c6slot 构建 / `go vet ./...` / c6slot vet / linux vet 均 exit 0；默认全量 `go test -count=1 ./...` 15 包全 `ok`（`internal/adapters 278.678s`）exit 0；contracts npm `# tests 4` / `# pass 4` / `# fail 0` |
| ⑨ 读数来源 | ⑨/⑧b 落盘日志 `05-gates/final/*.txt`（`gate-tree.txt` / `gate-index.txt` / `gate-ci.txt` 已为 ⑧b 围栏补齐后的收官重跑，三者 `TOTAL_FAIL=0`；⑨ 时点曾见 `TOTAL_FAIL=1`，仅因 `05-gates/final/*` 未入 §13 声明围栏，属 G5(d) 声明缺失，⑧b 逐条补齐后消除，如实登记不掩盖） |
| 回填口径 | 按准则 §11.2 回填，回写字段取自实际证据；⑨ 读数取自落盘日志与 ⑧b 前台重跑，未改写 ⑨ 原始日志 |

## 13 变更清单（artifacts）

本片变更集（以 `git status --porcelain=v1 -uall` 与 `git diff --cached --name-only` 为准；`tmp/` 不入清单；⑨ 新建的 `05-gates/final/` 与 `06-dispatch-receipts/22-docs-b-r1.json` 已由 ⑧b 补齐声明）：

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-briefing.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/gate-ci.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/gate-index.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/gate-tree.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/selftest.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/00-step0/step0-baseline.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-ruling-2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-ruling-3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/03-verify/03-verify-r2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/03-verify/03-verify-r3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/03-verify/03-verify-r4.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/b7-c6slot-named.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/b7-default-named.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/contracts-npm-test.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-build.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-c6slot-adapters-fullcheck-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-c6slot-adapters.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-default-all-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-default-all.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-p136native-adapters-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-test-p136native-adapters.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet-c6slot.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet-linux.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet-p136native-c6slot.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/go-vet.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/gofmt.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r1.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r2.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r3.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/remediation-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-ps5-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-ps5.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-pwsh7-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/selftest-pwsh7.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/temp-p136-residue.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-ps5-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-ps5.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-pwsh7-r4.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-evidence-pwsh7.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-raw-ps5.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-local/verifier-raw-pwsh7.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r3-addendum.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/07-blind-review-r3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r1.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r2.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r3.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/04-reviews/08-final-review-r4.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/c6slot-build.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/contracts-npm-test.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gate-ci.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gate-index.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gate-tree.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-build.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-test-default-all.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-vet-c6slot.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-vet-linux.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/go-vet.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/gofmt.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/05-gates/final/selftest.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/02-implement-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/06-scan-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/07-blind-review-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/07-blind-review-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/07-blind-review-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/08-final-review-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/09-remediation-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/10-verify-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/11-remediation-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/12-verify-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/13-pre-review-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/14-scan-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/15-scan-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/16-final-review-r2.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/17-final-review-r3.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/18-remediation-r4.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/19-verify-r4.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/20-final-review-r4.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/21-docs-a-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/22-docs-b-r1.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/journal.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/cut.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/plan.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/reconcile.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/verdict.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/premise.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/completions/completion.p136-r001.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/launches/.intent.p136-r001.jsonl.2756849140.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/root/requests/request.p136-r001.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r001/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/completions/completion.p136-r002.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/launches/.intent.p136-r002.jsonl.2699414815.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/root/requests/request.p136-r002.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r002/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/completions/completion.p136-r003.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/launches/.intent.p136-r003.jsonl.1592016790.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/root/requests/request.p136-r003.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r003/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/completions/completion.p136-r004.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/launches/.intent.p136-r004.jsonl.1020273026.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/root/requests/request.p136-r004.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r004/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/completions/completion.p136-r005.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/launches/.intent.p136-r005.jsonl.2348254067.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/root/requests/request.p136-r005.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r005/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/completions/completion.p136-r006.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/launches/.intent.p136-r006.jsonl.2678362047.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/root/requests/request.p136-r006.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r006/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/completions/completion.p136-r007.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/launches/.intent.p136-r007.jsonl.4129160530.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/root/requests/request.p136-r007.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r007/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/completions/completion.p136-r008.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/launches/.intent.p136-r008.jsonl.957473035.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/root/requests/request.p136-r008.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r008/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/completions/completion.p136-r009.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/launches/.intent.p136-r009.jsonl.3555585544.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/root/requests/request.p136-r009.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r009/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/completions/completion.p136-r010.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/launches/.intent.p136-r010.jsonl.2530503211.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/root/requests/request.p136-r010.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r010/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/completions/completion.p136-r011.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/launches/.intent.p136-r011.jsonl.1490252393.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/root/requests/request.p136-r011.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r011/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/completions/completion.p136-r012.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/launches/.intent.p136-r012.jsonl.4200496362.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/root/requests/request.p136-r012.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r012/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/completions/completion.p136-r013.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/launches/.intent.p136-r013.jsonl.22163018.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/root/requests/request.p136-r013.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r013/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/completions/completion.p136-r014.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/launches/.intent.p136-r014.jsonl.2305294644.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/root/requests/request.p136-r014.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r014/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/completions/completion.p136-r015.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/launches/.intent.p136-r015.jsonl.3127015425.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/root/requests/request.p136-r015.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r015/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/completions/completion.p136-r016.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/launches/.intent.p136-r016.jsonl.736456506.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/launches/intent.p136-r016.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/root/requests/request.p136-r016.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r016/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/completions/completion.p136-r017.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/launches/.intent.p136-r017.jsonl.733008504.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/launches/intent.p136-r017.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/root/requests/request.p136-r017.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r017/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/completions/completion.p136-r018.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/launches/.intent.p136-r018.jsonl.3670569345.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/launches/intent.p136-r018.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/root/requests/request.p136-r018.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r018/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/completions/completion.p136-r019.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/launches/.intent.p136-r019.jsonl.3092550977.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/launches/intent.p136-r019.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/root/requests/request.p136-r019.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r019/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/completions/completion.p136-r020.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/launches/.intent.p136-r020.jsonl.3253790953.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/launches/intent.p136-r020.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/root/requests/request.p136-r020.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r020/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/completions/completion.p136-r021.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/launches/.intent.p136-r021.jsonl.3180131244.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/launches/intent.p136-r021.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/root/requests/request.p136-r021.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r021/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/completions/completion.p136-r022.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/launches/.intent.p136-r022.jsonl.3137001121.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/launches/intent.p136-r022.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/root/requests/request.p136-r022.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r022/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/completions/completion.p136-r023.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/launches/.intent.p136-r023.jsonl.2261973642.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/launches/intent.p136-r023.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/root/requests/request.p136-r023.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r023/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/completions/completion.p136-r024.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/launches/.intent.p136-r024.jsonl.1567097092.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/launches/intent.p136-r024.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/root/requests/request.p136-r024.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r024/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/completions/completion.p136-r025.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/launches/.intent.p136-r025.jsonl.1014757444.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/launches/intent.p136-r025.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/root/requests/request.p136-r025.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r025/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/completions/completion.p136-r026.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/requests/request.p136-r026.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/root/terminals/.terminal-intent.p136-r026.jsonl.287079336.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r026/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/completions/completion.p136-r027.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/requests/request.p136-r027.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/root/terminals/.terminal-intent.p136-r027.jsonl.1101398440.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r027/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/completions/completion.p136-r028.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/requests/request.p136-r028.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/root/terminals/.terminal-intent.p136-r028.jsonl.4232970447.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r028/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/completions/completion.p136-r029.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/requests/request.p136-r029.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/root/terminals/.terminal-intent.p136-r029.jsonl.2722867003.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r029/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/completions/completion.p136-r030.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/requests/request.p136-r030.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/root/terminals/.terminal-intent.p136-r030.jsonl.1229012970.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r030/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/completions/completion.p136-r031.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/requests/request.p136-r031.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/root/terminals/.terminal-intent.p136-r031.jsonl.3254361323.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r031/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/completions/completion.p136-r032.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/requests/request.p136-r032.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/root/terminals/.terminal-intent.p136-r032.jsonl.2178944875.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r032/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/completions/completion.p136-r033.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/requests/request.p136-r033.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/root/terminals/.terminal-intent.p136-r033.jsonl.5059872.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r033/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/completions/completion.p136-r034.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/requests/request.p136-r034.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/root/terminals/.terminal-intent.p136-r034.jsonl.2779439564.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r034/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/completions/completion.p136-r035.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/requests/request.p136-r035.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/root/terminals/.terminal-intent.p136-r035.jsonl.1372456617.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r035/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/completions/completion.p136-r036.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/requests/request.p136-r036.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/root/terminals/.terminal-intent.p136-r036.jsonl.2782277187.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r036/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/completions/completion.p136-r037.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/requests/request.p136-r037.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/root/terminals/.terminal-intent.p136-r037.jsonl.3483761533.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r037/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/completions/completion.p136-r038.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/requests/request.p136-r038.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/root/terminals/.terminal-intent.p136-r038.jsonl.1442831867.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r038/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/completions/completion.p136-r039.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/requests/request.p136-r039.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/root/terminals/.terminal-intent.p136-r039.jsonl.2494522225.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r039/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/completions/completion.p136-r040.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/requests/request.p136-r040.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/root/terminals/.terminal-intent.p136-r040.jsonl.2989493958.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r040/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/completions/completion.p136-r041.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/requests/request.p136-r041.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/terminals/.terminal-intent.p136-r041.jsonl.3762853296.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/root/terminals/terminal-intent.p136-r041.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r041/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/completions/completion.p136-r042.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/requests/request.p136-r042.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/terminals/.terminal-intent.p136-r042.jsonl.508783983.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/root/terminals/terminal-intent.p136-r042.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r042/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/completions/completion.p136-r043.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/requests/request.p136-r043.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/terminals/.terminal-intent.p136-r043.jsonl.2770987293.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/root/terminals/terminal-intent.p136-r043.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r043/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/completions/completion.p136-r044.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/requests/request.p136-r044.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/terminals/.terminal-intent.p136-r044.jsonl.51583105.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/root/terminals/terminal-intent.p136-r044.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r044/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/completions/completion.p136-r045.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/requests/request.p136-r045.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/terminals/.terminal-intent.p136-r045.jsonl.4098362700.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/root/terminals/terminal-intent.p136-r045.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r045/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/completions/completion.p136-r046.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/requests/request.p136-r046.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/terminals/.terminal-intent.p136-r046.jsonl.475978354.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/root/terminals/terminal-intent.p136-r046.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r046/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/completions/completion.p136-r047.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/requests/request.p136-r047.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/terminals/.terminal-intent.p136-r047.jsonl.324106783.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/root/terminals/terminal-intent.p136-r047.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r047/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/completions/completion.p136-r048.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/requests/request.p136-r048.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/terminals/.terminal-intent.p136-r048.jsonl.2673316269.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/root/terminals/terminal-intent.p136-r048.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r048/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/completions/completion.p136-r049.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/requests/request.p136-r049.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/terminals/.terminal-intent.p136-r049.jsonl.1846811065.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/root/terminals/terminal-intent.p136-r049.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r049/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/helper-output.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/marker.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/completions/completion.p136-r050.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/prebuild-set.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/requests/request.p136-r050.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/terminals/.terminal-intent.p136-r050.jsonl.796538272.tmp	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/root/terminals/terminal-intent.p136-r050.jsonl	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/rounds/r050/round.json	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/verifier/invoke-matrix.exit.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/verifier/invoke-matrix.stderr.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/verifier/invoke-matrix.stdout.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/MANIFEST.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/SHA256SUMS.txt	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/freedom-list.md	repo
docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/input-list.md	repo
docs/validation/p136-s2-launch-terminal-durability.md	repo
docs/validation/p136-s2-launch-terminal-durability_EN.md	repo
internal/adapters/agent_runner_native_p136_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_p136_windows_test.go	repo
tools/p136-rig/Get-P136Verdict.ps1	repo
tools/p136-rig/Invoke-P136Matrix.ps1	repo
tools/p136-rig/New-P136Evidence.ps1	repo
tools/p136-rig/Test-P136Rig.ps1	repo
```
