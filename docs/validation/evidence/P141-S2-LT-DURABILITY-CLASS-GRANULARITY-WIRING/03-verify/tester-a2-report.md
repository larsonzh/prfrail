# P141 门 A2 ③ 接线事实核对报告

- 角色：③ 接线事实核对（`prfrail-tester`，只读审查；未修改任何文件、未暂存、未提交）。
- 基线：`HEAD = fd66f086c522610cadf79f45942e750e01cc4087`；`git diff --cached` 为空。
- 审查对象：`internal/adapters/**` 相对 HEAD 的 21 个改动文件（`+1136/-268`），及冻结契约、严格范围与实测结果。

## 逐项核对清单

1. **枚举五值闭集、删除旧常量、resolver 精确匹配 — PASS**
   - `agent_runner_replay_store.go:48-63` 只定义五值：`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`。
   - 全仓 Go 代码已无 `RecordClassLaunch` / `RecordClassTerminal` 引用（仅在冻结历史文档与证据中留存）。
   - `resolvePublicationDurability`（`:103-125`）仍按 `(platform, premise, recordClass)` 三元组精确匹配，先判 `Counterexample` 再判三要件，未弱化。

2. **兼容层 C1 与门控辅助函数 — PASS**
   - 旧字段 `launchPublicationDurability` / `terminalPublicationDurability` 注释明确改为 intent 门并注明保留原因（`agent_runner_replay_store.go:307-322`）；新增 `launchIdentityPublicationDurability` / `terminalClosurePublicationDurability`。
   - 构造器用五个 initial helper 初始化（`:355-362`）；四个粒度导出访问器存在（`:496-556`）。
   - 旧聚合 `LaunchPublicationDurability()` / `TerminalPublicationDurability()`（`:559-587`）均为 nil 安全、持 `mu`、通过 locked helper 严格 AND（intent ∧ identity / intent ∧ closure）。
   - 四个发布点均使用自身粒度 locked helper：`launches.go:87,205`、`terminals.go:86,206`。生产代码仅 `RecordRequest` 快速路径在加锁前调用导出访问器（`:645`），加锁后仍用 locked 重检（`:657`）；无持锁重入/死锁风险。

3. **c6slot 证据条目、注释与 Unix 守恒 — PASS**
   - `agent_runner_replay_store_c6_evidence.go:73-107`：`len==3`，固定顺序 R/C → launch-intent → terminal-intent；四条字段均 `InjectionEvidence=true`、`DiscriminatingGate=true`、`MechanismEvidence=true`、`Counterexample=false`，`Platform="windows"`、`Premise=""`。
   - P134 注释 needle 保留（含 `launch and terminal`、`NOT covered`）；P139 注释包含前提 P、载荷 632 B / 2312 B、N=5、负/正对照、机制计数、corruption/orphans 与边界声明。`TestP134C6EvidenceSourceTraceability`、`TestP141C6EvidenceP139SourceTraceability` 均 PASS。
   - 默认 Windows 构建证据集为空（`TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` 断言 `len==0`）；Unix `agent_runner_replay_store_unix.go:7-60` 五类 resolver/initial 均返回 `proven`，行为守恒。

4. **prebuild 降级与 activate 提升 — PASS**
   - `agent_runner_replay_store_c6_enable.go:151-153`：`prebuildReplaySlots` 起始将 R/C + launch-intent + terminal-intent 三门置 `unproven`。
   - `:121-123`：卷前提 P 满足时仅 lift 上述三门；`:116-118`：卷前提不满足时三门置 `unproven`。
   - `launch-identity` / `terminal-closure` 不被 lift、无联动；代码与 c6slot 测试均确认其恒 `unproven`。

5. **四发布点门控与拒绝串 — PASS**
   - `RecordLaunchReceipt` → `launchIntentPublicationDurabilityLocked()`，拒绝串 `launch receipt publication`（`launches.go:87`）。
   - `RecordLaunchIdentity` → `launchIdentityPublicationDurabilityLocked()`，拒绝串 `process identity publication`（`launches.go:205`）。
   - `RecordTerminalIntent` → `terminalIntentPublicationDurabilityLocked()`，拒绝串 `terminal intent publication`（`terminals.go:86`）。
   - `RecordTerminalClosure` → `terminalClosurePublicationDurabilityLocked()`，拒绝串 `terminal closure publication`（`terminals.go:206`）。
   - 四条串与拆分前逐字一致；已有记录无写重放路径仍先于门控返回。

6. **`AgentRunnerTerminalPublisher` 三门 — PASS**
   - pre-settlement（`agent_runner_terminal_publisher.go:142-150`）：Intent 原串 `terminal publication` → Closure 新串 `terminal publication requires proven terminal closure publication durability` → R/C 原串 `terminal publication requires proven request/completion publication durability`。
   - 完整链无写重放（`:276-279`）：条件同时包含 `TerminalIntentPublicationDurability`、`TerminalClosurePublicationDurability`、`PublicationDurability`。
   - 不完整链恢复（`:304-319`）：Intent 原串 `terminal recovery` → Closure 新串 `terminal recovery requires proven terminal closure publication durability` → C 缺失时 R/C 原串 `terminal recovery requires proven request/completion publication durability`。
   - 所有新终局/恢复门均在结算前拒绝；新增测试确认零 settle、零 intent/C/closure 写入，「不得记录无法闭合的结算」成立。

7. **B7 改钉与新钉住臂 — PASS**
   - `TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows`：identity/closure 在 `windows ""`、`windows other-premise`、`linux local-unix-filesystem` 三处恒 unproven；intent 两值仅断言 `other-premise` / `linux`，未纳入 `windows ""`；store 级覆盖 R/C 外推、intent seam 与旧聚合严格 AND。
   - `TestP134PublicationDurabilityWiringC6Slot`：`len==3`、顺序与逐字段核对、三类 proven、identity/closure unproven、other-premise 与 linux 五类全 unproven。
   - `TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows`：五值全 unproven；`TestP141DefaultWindowsPublicationPointsRefuseZeroWrites` 逐字断言四个拒绝串并核零写入。
   - 新臂存在：`TestP141C6SlotIntentGatesProvenIdentityClosureRefuse`、`TestP141C6LTIntentGatesProvenIdentityClosureRefuse`、`TestP141TerminalPublisherClosureUnprovenRefusesBeforeSettlement`、`TestP141TerminalPublisherCompleteChainReplayClosureUnprovenIsWriteFree`、`TestP141TerminalPublisherRecoveryClosureUnprovenRefusesWithoutSettlement`、`TestP141C6EvidenceP139SourceTraceability`；resolver 跨类/反向矩阵在 `agent_runner_publication_durability_windows_test.go` 扩展。
   - 说明：停点裁定与方案 §3.2 定义的新拒绝串为 **2 条**（pre-settlement closure 与 recovery closure）；第三道 publisher 门以完整链无写重放行为断言覆盖，无第三条新串。

8. **行为守恒 — PASS**
   - 对照 HEAD：四发布点错误串与 publisher 四条旧串逐字未变（publisher 仅插入两条新 closure 串）；c6slot 的 request-completion 证据条目字段未变；R/C 写路径与 request-completion 条目零变化。
   - 唯一预期变化：c6slot 下 `launch-intent` / `terminal-intent` 仅在 prebuild 成功且卷前提 P 满足后由 unproven → proven。
   - 默认 Windows 五类均 unproven、拒绝串逐字不变；Unix 五类 proven；Windows 下 identity/closure 恒 unproven。

9. **冻结件与严格范围 — PASS**
   - 实际工作树：29 modified（21 个 `internal/adapters` 文件 + 8 个 docs：2 个契约 + 6 个步骤 0 登记面）+ 1 个未跟踪 P141 证据目录；与输入所述“28 个改动文件”读数差 1，经逐项清点无越界文件。
   - `git diff --name-only` 不含 P136/P139 native rig 测试、`tools/p136-rig/**`、`tools/p139-rig/**`、P139/P140 证据包、准则、门表、`schemas/`、fixtures、`tools/gates/**` 判据本体、`internal/console/**`。
   - 契约 SHA256 仍为：CN `157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1`；EN `c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f`（与 A1 冻结记录一致）。
   - `docs/CONTRACTS{,_EN}.md` 仍在未提交 diff 中属 ②a 既有改动；其余 6 个 docs 为步骤 0 片内登记（A1 报告已确认）。

10. **实测命令 — PASS**
    - 全部命令退出码 0，原始读数见下表。

11. **旧测试改钉审查 — PASS**
    - 测试函数清点：仅 `TestC6LTUnprovenGateRejectsBeforeAnyWrite` 按预期重命名为 `TestP141C6LTIntentGatesProvenIdentityClosureRefuse`；无其它测试删除。
    - 删除的断言均对应预期行为变化或字段机械重映射；无阈值放宽、无错误串弱化、无跳过逻辑新增。
    - `c6_lt_active` 两处旧聚合断言已按裁定机械改为四个粒度访问器断言（`agent_runner_replay_store_c6_lt_active_windows_test.go:54-73`、`:656-675`）；helper 补全五字段（`store_test.go`、`replay_root_test.go`、`dispatcher_test.go`、`launch_receipt_test.go`、`terminals_test.go`）。

## 发现表

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| F-1 | Low | `internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go:83-84`；`internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go:11-15,656-657` | 测试注释仍写“R/C only; launch/terminal stay unproven”“production resolver stays single-class (R/C) and L/T remain unproven”，与 P141 后事实不符（c6slot 下两 intent 已由 P139 证据 proven，仅 identity/closure 恒 unproven，旧聚合因 AND 仍 unproven）。代码与断言本身正确。 | 同步更新注释为五类粒度口径，避免后续误读；不阻断行为门。 |
| F-2 | Low | `internal/adapters/agent_runner_replay_store_c6_enable.go:151-153`；`internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go:437-495` | 预建失败重验将 `launch-intent` / `terminal-intent` 同步降 unproven 的守卫仅由代码审查确认；现有失败重验测试只断言 `PublicationDurability()`（R/C）降级，fresh 失败测试从初始 unproven 起步。删除两行 intent 重置不会使现有测试变红（可证伪性缺口，非功能缺陷）。 | 在 `TestP134C6SlotDurabilityReadsAndDowngradesAreLocked` 失败重验后补充两 intent 与 identity/closure 的访问器断言，补齐可证伪臂。 |
| F-3 | Info | `internal/adapters/agent_runner_publication_durability_p136_windows_test.go:97-115`、`agent_runner_publication_durability_c6slot_windows_test.go:146-153` | 旧聚合访问器严格 AND 的“两个子门均 proven ⇒ 聚合 proven”正例未在 Windows 侧直接断言（当前只覆盖反例；Unix console 探针间接依赖正例）。 | 可在测试 helper 已抬升五字段的场景补一条聚合正例断言；非必需。 |

## 命令读数表

| 命令 | 退出码 | 原始读数 |
|---|---|---|
| `gofmt -l internal/adapters` | 0 | `<empty>` |
| `go build ./...` | 0 | 无输出 |
| `go vet ./...` | 0 | 无输出 |
| `$env:GOOS='linux'; go vet ./...` | 0 | 无输出 |
| `go test -count=1 ./internal/adapters` | 0 | `ok github.com/larsonzh/prfrail/internal/adapters 265.674s` |
| `go test -count=1 -tags c6slot ./internal/adapters` | 0 | `ok github.com/larsonzh/prfrail/internal/adapters 262.430s` |
| `go test -count=1 ./internal/console` | 0 | `ok github.com/larsonzh/prfrail/internal/console 17.478s` |
| 聚焦默认构建 P141/P136/resolver 测试 | 0 | `ok github.com/larsonzh/prfrail/internal/adapters 1.423s`（P141 默认四点拒绝/三门 publisher/矩阵均 PASS） |
| 聚焦 c6slot 构建 P141/P134/P136 面 | 0 | `ok github.com/larsonzh/prfrail/internal/adapters 1.915s`（P141 c6slot intent/identity/closure、traceability、publisher 三测试均 PASS） |
| `go test -run '^$' -tags 'p136native c6slot' ./internal/adapters` | 0 | `ok github.com/larsonzh/prfrail/internal/adapters 1.500s [no tests to run]`（冻结 rig 可编译） |
| `go test -run '^$' -tags 'p139native c6slot' ./internal/adapters` | 0 | `ok github.com/larsonzh/prfrail/internal/adapters 1.612s [no tests to run]`（冻结 rig 可编译） |

- 结论：实现严格满足停点 1 裁定、冻结契约与方案书行为守恒要求；无 Medium+ 未闭合项。仅 Low F-1/F-2 与 Info F-3，不阻断门 A2。

TEST: PASS WITH FINDINGS

TEST: DONE
