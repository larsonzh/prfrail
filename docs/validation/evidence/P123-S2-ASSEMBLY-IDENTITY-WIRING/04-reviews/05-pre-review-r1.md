# P123 ⑤ pre-review r1 — `S2-ASSEMBLY-IDENTITY-WIRING`

## Section A 范围

**审查性质**：只读预审（未修改任何文件、未执行任何命令；所有结论基于材料化输入包 + 磁盘源码实读）。

**材料化输入（已读）**：
- `01-proposal/01-wiring-proposal.md`（① 方案书，方案 A，已批准）
- `02-stop1/02-stop1-ruling.md`（用户裁定：方案 A；5 件/3 包生产闭集；T-C1/C2、T-D1/D2、T-L1/L2 必做，T-C3 可选；不加 CLI 旗标；FrozenSpawn 不冻结身份；guard 零改动）
- `02-impl/02-implementer-report.md`（② 报告）
- `03-test/03-tester-report.md`（③ 报告，含 ③ 增补装配缝测试）
- `05-pre-review/input-package-r1.md`（tracked diff 全文 + 两个新测试文件全文 + ④ 原始读数 + status）

**磁盘源码实读（核对 diff 真值）**：`internal/chain/agent_runner_launcher.go`、`internal/adapters/agent_runner_replay_dispatcher.go`、`internal/adapters/agent_runner_pinned_cli.go`（含 `:294/:306`、`:1001` 预检、`:1049` 对账）、`internal/console/runtime_agent.go`（含 `:71`、`:339`、`:583`、`:1507/:1535`、`:1660/:1674`）、`internal/console/cli.go:721`、`internal/adapters/agent_runner_postflight.go:669`、`internal/guard/process.go`、`process_windows.go`、`process_linux.go`、`process_unsupported.go`、两个新测试文件、既有测试助手（`replayDispatcherFixture`、`agentRunnerPinnedCLIConfig`、`newAssemblyFixture`、P115 回归名单）。

## Section B 发现

**无 Medium 及以上发现。** 以下为 Low / Note（不触发 r2）：

| # | SEVERITY | 位置 / 对象 | 发现 | 处置建议 |
|---|---|---|---|---|
| L-1 | Low | `input-package-r1.md` §5 `gate-selftest.txt`（`...[truncated]`，第 ~950 行处截断） | 门禁自检的**末尾汇总行 `SELFTEST: PASS n/n` 未出现在输入包**（中间截断）；P123 聚焦跑（console 3 PASS / adapters 4 PASS / L1+L2 3 轮）与 P115 B1 8 项、观测面 8 项（7 PASS + 1 SKIP）的**原始输出未材料化**，仅有 ②/③ 报告摘要。`gate-tree` `TOTAL_FAIL=0 changed=8` 与 `go-test-all` 15 包 `ok` 已材料化，足以佐证。 | ⑥/⑦ 输入包补录 selftest 汇总行与聚焦跑原始输出；不阻塞本片 |
| L-2 | Low | Linux 执行面（T-L2 linux 分支、guard linux 3 测） | 本机仅 `GOOS=linux go vet/build` 交叉编译面；Linux **执行**证据须授权提交后 CI 补证（切片停于 ⑩ 属预期，方案书 §4.5 已登记）。 | 无本地整改可能；如实登记待 CI |
| N-1 | Note | `copyAgentRunnerProcessIdentity` 双份实现（`agent_runner_replay_dispatcher.go:55`、`runtime_agent.go:1507`） | 同一辅助在两个包各实现一份，语义逐字一致；若未来 `ProcessIdentitySpec` 新增切片字段，两处需同步。当前对两个既有切片字段拷贝完整。 | 记录即可 |
| N-2 | Note | T-L1（`agent_runner_identity_wiring_test.go:127` 注） | 判别力限定已如实标注：echo 输出不判别令牌身份，**若 `:306` 的 `Identity:` 行被删，T-L1 不会翻红**；判别由 T-L2 承担。非 Windows 显式 skip。 | 符合裁定，无需处理 |
| N-3 | Note | A′ 等待载具 `runtime_agent.go:1535` | `Launch.Identity` 随 A′ 请求携带但 `WaitAgentRunnerDispatched`（`agent_runner_postflight.go:669-701`）不消费（只重派生 launchID 寻址，不 spawn）——加法字段，设计如此。 | 记录即可 |

## Section C 证据与推理

**C.1 方案 A 接线形态与磁盘一致（scope 1）**——四跳全链实读核验：

1. `internal/console/runtime_agent.go:71`：`Identity guard.ProcessIdentitySpec` 追加于 `AgentRunnerCLIOptions` 尾部，注释「no CLI flag sets it」；`cli.go:721` 生产构造无 Identity 且 cli.go 零改动 ✓
2. `internal/adapters/agent_runner_replay_dispatcher.go:49`：`AgentRunnerProcessConfig` 尾部 `Identity guard.ProcessIdentitySpec` ✓
3. `internal/chain/agent_runner_launcher.go:7` 新增 `internal/guard` 导入、`:42` `AgentRunnerLaunchRequest` 尾部 `Identity guard.ProcessIdentitySpec` ✓
4. `internal/adapters/agent_runner_pinned_cli.go:306`：`guard.StartManaged(... ProcessSpec{ ..., Identity: copyAgentRunnerProcessIdentity(launch.Identity) })` ✓

**C.2 全部生产传播点无遗漏（scope 2）**——全仓构造点穷举：
- `chain.AgentRunnerLaunchRequest{` 生产构造点仅 2 处：`agent_runner_replay_dispatcher.go:212`（真实派发 launch，`:222` 含深拷贝 ✓）与 `runtime_agent.go:1525`（A′ 等待请求，`:1535` 含深拷贝 ✓）；其余为测试（`pinned_cli_test.go:229`、`concurrent_e2e_test.go:50`，零值=current 不设即对）。
- `AgentRunnerProcessConfig{` 生产构造点仅 1 处：`runtime_agent.go:1661`（新辅助 `agentRunnerProcessConfig`，`:1674` `agentRunnerBindTasks` 改调该辅助，其余逐字不变）；其余为测试。
- `guard.StartManaged` 生产调用点仅 `agent_runner_pinned_cli.go:294`（已接）；`guard.RunManaged` 生产调用点为 `:1001` 预检与 `gates/executor.go:30`（均不设 Identity=current，按裁定保留）。
- 启动器直读 launch：`dispatcher.Launcher.StartAgentRunnerProcess(ctx, launchRequest)`（`agent_runner_replay_dispatcher.go:306`），`launchRequest` 即含 Identity 的那份 ✓。
- 装配缝：`runtime_agent.go:1749-1755` `dispatcher: &adapters.AgentRunnerReplayDispatcher{ ..., Process: process, ... }` 与 `tasks[].process` 同源于单次派生（「stays one value」设计）✓。
- **深拷贝安全性**：`copyAgentRunnerProcessIdentity`（两包同形）对 `DenyOnlySIDs`/`RestrictedSIDs` 判 `!= nil` 后 `make+copy` ⇒ nil 保持 nil、非 nil 空切片保持非 nil；`Kind`/`Account` 随结构体值拷贝。逐跳均为深拷贝（`options→process`、`process→A′ launch`、`Process→派发 launch`、`launch→ProcessSpec`），无任何别名传递。测试变异断言覆盖 `:1639 源`、`:1505 源`、`:191 源` 三个可事后变异的边界 ✓。
- **分层无环**：guard 生产仅导 `internal/evidence`（`process.go:13`、`lease.go:13`、`executable_binding.go:29`），不导 chain/adapters/console；chain→guard 方向与 `docs/ARCHITECTURE.md` mermaid `C --> W[guard]` 一致；`go build ./...`/`go vet ./...` 通过为编译级无环证据。

**C.3 fail-closed 守恒（scope 3）**——三平台语义零改动、零新增 fallback：
- `guard/process.go:89-94` `managedCurrentIdentityOptionsRefused`（G-6）复用；`ProcessSpec.Identity` 注释明示「never falls back to the operator's token」。
- `process_windows.go:288-310`：`deriveManagedIdentityToken` 闭集分发，`IdentityAppContainer`/未知 kind 一律 `ErrSpawnOwnership`；`:288` 注释「NONE of them falls back to the operator's token」；dedicated 无凭据/账户不符均 `ErrSpawnOwnership`（`:452/:479/:518`）。
- `process_linux.go:63-69`、`process_unsupported.go:25-30`：非 current 一律 `ErrSpawnOwnership` 拒绝，双平台共用 `managedCurrentIdentityOptionsRefused` 防漂移 ✓。
- 脱敏与分类不变：`agent_runner_pinned_cli.go:317` 失败路径 `redactedLaunchFailure{err}`（`:44-54`，固定文案 + `Unwrap` 保留）⇒ `errors.Is(err, guard.ErrSpawnOwnership)` 贯通。T-L2 断言与磁盘文案逐字一致（`"the pinned executable could not be started"`）✓。
- 新增代码仅字段透传 + 深拷贝，**无任何 catch/fallback/swallow** 代码 ✓。
- 拒绝后无残留：`:308` `discardStartingLaunch` + slot `defer release`（`:229`）+ mirror 只在成功路径写（`:322`）⇒ T-L2 的「无句柄/无 mirror」断言可证 ✓。

**C.4 零值 = current 的字节级向后兼容（scope 1）**——三重保证实读成立：
- guard 侧：`deriveManagedIdentityToken` 对 `case "", IdentityCurrent` 仅过 G-6 后 `return 0, nil`（操作员令牌路径与改前逐字节相同）。
- 构造侧：全仓 keyed literal（C.2 穷举），追加字段不破坏既有构造；`checkPinnedVersion`/`reconcileFrozenSpawn`/`AgentRunnerFrozenSpawn`/`AgentRunnerPinnedCLIConfig` 磁盘逐字未改（R-3/R-4 残留风险如实保留）。
- 持久面：`AgentRunnerLaunchReceipt`（`:246` 为 `AgentRunnerLaunchIdentity`，非 Spec）与 identity mirror 记录的是 spawn 后**实际身份**，配置 Spec 不入持久记录 ⇒ replay/receipt 语义零变化 ✓。

**C.5 ④ 读数与报告一致性（scope 5）**：
- `git status --porcelain` = 4 生产 M + 2 台账 M + 2 新测试 ??，与批准闭集精确一致；`gate-tree changed=8 TOTAL_FAIL=0` 与 8 路径自洽 ✓。
- `go-test-all.txt`：15 包 `ok`、0 FAIL；gofmt/build/vet/vet-linux/build-linux 均为空输出（exit 0）✓。
- ② 报告行号主张与磁盘实测全部吻合（`:7/:42`、`:49/:55/:222`、`:71/:1507/:1535/:1660/:1674`、`:306`）✓。
- 台账 step-0 diff：CN/EN 各 +17 行 P123 段，双语镜像同形 ✓。

## Section D 可证伪性审计

| 测试 | 移除对应生产行是否会翻红 |
|---|---|
| T-C1 | 若注入非零默认身份或既有字段漂移 → 翻红；**不能**单独捕获「helper 漏接 Identity」（零值穿零值），由 T-C2 兜底 |
| T-C2 | 删 `runtime_agent.go:1663`/`:1535` 的 `Identity` 赋值、或任一跳改浅拷贝 → `reflect.DeepEqual` 或事后变异断言翻红 ✓ |
| 装配缝测试（③ 增补） | 若 `agentRunnerBindTasks` 绕过 helper（回退内联字面量）或绑定别名 options 切片 → 翻红 ✓ |
| T-D1 | 删 `:222` 或浅拷贝 → 记录值/变异断言翻红 ✓ |
| T-D2 | dispatcher 引入非零默认 → 翻红 ✓ |
| T-L1 | restricted 实跑破绽（spawn/停止/日志/句柄释放）→ 翻红；**局限（已如实标注）**：`restricted-ok` 回声不判别身份，**删 `:306` Identity 行不翻红**；非 Windows skip |
| T-L2 | 删 `:306` → 子进程以操作员令牌启动、`err == nil` → `t.Fatal` 翻红（**接线判别的直接防线**，Windows/Linux 双平台同断言）；`errors.Is` 断裂、脱敏文案漂移、拒绝后句柄/mirror 残留 → 均翻红 ✓ |
| guard 整体移除的反事实 | T-L2 + P115 guard 套件（B1 8 项）翻红；T-L1 亦翻红 |

**T-C3 省略理由核实成立**：`runtime_agent_e2e_test.go:597-599` `TestAgentRunnerAssemblyFullChain` 在 durability 未证明时显式 skip、`:636-638` `TestAgentRunnerAssemblyRefusesOnUnprovenDurability` 为 Windows 原生腿（`RecordRequest` 即拒、早于 spawn）——本机经 `ExecuteAgentRunnerRun` 注入 appcontainer 只会命中 durability 拒绝、无法判别接线；appcontainer 拒绝面由 guard 级 `TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows`（`process_identity_windows_test.go:381`）钉住。与用户裁定「T-C3 由实现轮按可行性定」一致 ✓。

**P115 回归名单核实**：B1 8 项（`process_identity_windows_test.go:159/:247/:287/:330/:381/:415/:439/:459`）与 linux 3 项（`process_identity_linux_test.go:18/:41/:70`）均存在于磁盘且位置与方案书 §4.3 一致；观测面 8 项（`agent_runner_policy_write_guard_identity_windows_test.go:311-959`）存在。全包 `go test ./...` 15 包 `ok`（含 guard/adapters/console/chain）佐证通过；观测面 1 SKIP 原因为本机非提升管理员无法创建本地探针账户（A1 环境性，非缺陷）。

**Flake/隐藏 skip 审查**：T-L1 无时间阈值断言（轮询上限 10s）、`t.Cleanup` 兜底 Stop、停止后断言 `registry.len()==0` 与 `ProcessAlive=false`；③ 报告 L1/L2 ×3 轮 6 PASS。T-L2 无机器状态副作用（随机账户名无凭据可名，任何主机必拒且拒绝点确定性）。无 `t.Parallel`、无共享可变全局（`newAssemblyFixture` 的 stub 注册与既有测试同模式）。

## Section E 无法验证与推翻条件

1. **只读约束**：本审未复跑任何命令，全部 PASS 主张基于材料化 ④ 读数与 ②/③ 报告；`gate-selftest.txt` 的末尾汇总行在输入包中被截断（L-1），**若该行为非 `SELFTEST: PASS n/n` 将推翻 PASS**。
2. **Linux 执行面**：T-L2 linux 分支与 guard linux 3 测本机不可执行，授权提交后 CI ubuntu 腿失败将推翻 PASS（L-2）。
3. **编码/行尾**：6 个 Go 文件的 BOM=False/CRLF=False 为 ②/③ 报告主张，只读工具无法字节级复核；若实际违规将推翻编码合规主张（不影响代码语义结论）。
4. **工作树真值**：porcelain 与 `changed=8` 来自材料化输入包；若索引/工作区存在 8 路径之外的漂移，范围闭集结论需重做。
5. **聚焦跑原始输出缺失**（L-1 后半）：console 3 PASS / adapters 4 PASS / P115 B1 8 PASS 的具体输出未材料化；由 `go-test-all` 15 包 `ok` 间接佐证，若任一聚焦跑实际失败将推翻测试面结论。

---

**结论**：实现与批准方案 A 逐跳一致，生产传播点无遗漏，fail-closed 守恒，零值字节级兼容，测试可证伪且确定性良好，范围闭集与 ④ 读数自洽。无 Medium 及以上发现；L-1/L-2 为证据完整性与环境限制，N-1~N-3 为记录项，均可并入 ⑥/⑦ 输入包，不构成 r2 触发条件。

PRE-REVIEW: PASS
