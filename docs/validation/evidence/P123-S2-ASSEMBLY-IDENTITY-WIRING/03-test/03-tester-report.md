# P123 ③ 测试报告（prfrail-tester + DeepSeek V4.1 Flash）

## 1. 覆盖矩阵

| ID | 测试函数 | 包 | 类型 | 结果 | 可证伪性说明 |
|---|---|---|---|---|---|
| T-C1 | `TestP123IdentityZeroValueStaysCurrentThroughAssembly` | `internal/console` | 边界/零值兼容 | PASS | 若零值路径被注入非 current 默认身份，或 process config / A′ launch 既有字段发生变化，断言更新为失败；删掉 Identity 赋值本身由 T-C2 捕捉 |
| T-C2 | `TestP123IdentityPropagatesToProcessConfigAndRunRequest` | `internal/console` | 正例/深拷贝 | PASS | 删掉 `agentRunnerProcessConfig` 或 `agentRunnerRunRequest` 的 `Identity` 赋值，或任一 SID 切片只做浅拷贝/别名，均会使对应断言失败 |
| T-C2 装配缝（③ 增补） | `TestP123IdentityReachesBoundTaskProcessThroughAssembly` | `internal/console` | 正例/边界 | PASS | 若 `agentRunnerBindTasks` 绕过 helper、未把身份挂到 `tasks[0].process` / `dispatcher.Process`，或绑定结果别名 options 的 SID 切片，断言失败 |
| T-D1 | `TestP123DispatcherCarriesIdentityIntoLaunch` | `internal/adapters` | 正例/深拷贝 | PASS | 删掉 `agent_runner_replay_dispatcher.go` launch 字面量的 `Identity`，或浅拷贝 SID 切片，记录值/事后变异断言失败 |
| T-D2 | `TestP123DispatcherZeroIdentityLaunchesCurrent` | `internal/adapters` | 边界/零值兼容 | PASS | dispatcher 引入非零默认身份即失败；删字段本身由 T-D1 捕捉 |
| T-L1 | `TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows` | `internal/adapters` | 正例（Windows B1 实跑） | PASS（Windows）；非 Windows SKIP | restricted 真实 spawn/停止/日志/句柄释放回归即失败；echo 输出本身不判别令牌身份（已如实标注），身份判别由 T-L2 承担 |
| T-L2 | `TestP123PinnedCLILauncherAppliesTheLaunchIdentity` | `internal/adapters` | 负例（跨平台拒绝面） | PASS | 若 `agent_runner_pinned_cli.go:306` 漏接 `Identity` 或回落操作员令牌，`StartAgentRunnerProcess` 会成功启动，测试 `Fatal`；若丢失 `errors.Is(guard.ErrSpawnOwnership)`、脱敏 `Unwrap` 断裂、拒绝后残留 live handle 或 mirror，均失败。Linux 分支同断言但本机不可执行，待 CI |
| 零值兼容 | T-C1 + T-D2 + `TestStartManagedCurrentIdentityZeroValueWindows` + 全套件 | console/adapters/guard | 边界 | PASS | 捕获默认值漂移；既有 keyed literal 构造通过全量编译与回归 |
| fail-closed 守恒 | T-L2 + `TestStartManagedDedicatedNeverFallsBackWindows` + `TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows` | adapters/guard | 负例 | PASS | 捕获回退、unsupported kind（含 `IdentityAppContainer`/bogus）、`ErrSpawnOwnership` 丢失或脱敏 Unwrap 丢失 |
| 无 CLI 旗标 / FrozenSpawn / checkPinnedVersion / observeDomain 改动 | 机械 diff/grep 审计（非测试函数） | repo | 边界 | PASS | `git diff -- internal/console/cli.go internal/console/agent_runner_policy.go` 为空；`agent_runner_pinned_cli.go` 仅 `:306` 一处 `Identity:`；`AgentRunnerFrozenSpawn` 结构未变、`checkPinnedVersion` 未改、`observeDomain` 未改 |
| T-C3 | 未实现（optional） | — | 负例 | N/A（理由成立） | 见第 4 节 |

## 2. 命令与原始结果摘要

| 命令 | 结果 |
|---|---|
| `gofmt -l .` | 空输出，exit 0 |
| `go build ./...` | exit 0 |
| `go vet ./...` | exit 0 |
| `GOOS=linux go vet ./...` | exit 0 |
| `GOOS=linux go build ./...` | exit 0 |
| `go test -count=1 -v ./internal/console -run '^TestP123Identity'` | **3 PASS**，0 FAIL，exit 0，`ok .../internal/console 2.344s` |
| `go test -count=1 -v ./internal/adapters -run '^TestP123'` | **4 PASS**，0 FAIL，exit 0，`ok .../internal/adapters 3.517s` |
| `go test -count=3 -v ./internal/adapters -run '^(TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows\|TestP123PinnedCLILauncherAppliesTheLaunchIdentity)$'` | **6 PASS**（2 测 × 3 轮），exit 0，`ok .../internal/adapters 2.015s` |
| P115 B1 非提升 8 项（guard 精确名单） | **8 PASS**，0 SKIP，exit 0，`ok .../internal/guard 0.423s` |
| adapters 观测面精确 8 项 | **7 PASS + 1 SKIP**，exit 0，`ok .../internal/adapters 2.372s`；SKIP：`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`，原因 `a local probe account cannot be created on this host: the operator token is not an elevated local administrator` |
| `go test -count=1 ./internal/console/... ./internal/adapters/... ./internal/guard/... ./internal/chain/...` | 全绿 exit 0：console `25.155s`、adapters `48.091s`、guard `9.537s`、chain `4.375s` |
| `go test -count=1 ./...` | **15 个包 ok + 4 个包 no test files，0 FAIL**，exit 0（adapters `65.360s`、console `41.874s`、guard `13.964s`、chain `7.978s`、release `19.797s`、evidence `10.479s` 等） |
| 编码/行尾核验（6 个改动/新增 Go 文件） | 全部 `BOM=False CRLF=False`（编辑后复核 console 新测试件仍为 LF/无 BOM） |

## 3. 发现、缺口与测试改动

- **无阻断性发现**。
- **已修复覆盖缺口（中低）**：实现报告的 T-C1/T-C2 实际只调用 `agentRunnerProcessConfig` helper，未按方案书 §4.1 经 `agentRunnerBindTasks` 断言 `tasks[0].process.Identity` 与 `dispatcher.Process`。测试工程师仅在新测试文件 `internal/console/p123_s2_identity_wiring_test.go` 中增补 `TestP123IdentityReachesBoundTaskProcessThroughAssembly`（并增加 `os`、`path/filepath`、`snapshot` 导入），覆盖真实装配绑定缝及 SID 切片不别名。**未修改任何生产文件；未修改既有测试文件（0/2）**。
- **低（信息项）**：`copyAgentRunnerProcessIdentity` 的「nil 保持 nil、非 nil 空切片保持非 nil」仅文档化未直接断言；guard 语义以 `len > 0` 判定，无行为影响。
- **T-C3 未实现理由成立**（见第 4 节）。

## 4. T-C3 决定确认

确认**不实现 T-C3 的理由成立**：
- 本 Windows 主机 `PublicationDurability` 为 unproven，`ExecuteAgentRunnerRun` 在生产装配的 `RecordRequest` 即返回 `ErrAgentRunnerReplayStoreDurabilityUnproven`，早于任何 spawn（既有 `TestAgentRunnerAssemblyFullChain` 因此 skip，`TestAgentRunnerAssemblyRefusesOnUnprovenDurability` 通过）。注入 `IdentityAppContainer` 只会命中 durability 拒绝，无法判别身份接线。
- 本机无法执行 Linux 测试二进制；新增仅在 Linux CI 生效的测试本地无法验证，存在未验证/flaky 风险。
- spawn 边界 fail-closed 已由 T-L2（`errors.Is(guard.ErrSpawnOwnership)`、脱敏文案、无 fallback、无句柄、无 mirror）及 P115 `TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows`（明确覆盖 `IdentityAppContainer` 与 bogus kind，返回 token 0 且 `ErrSpawnOwnership`）钉住。
- 如未来需要，可提案在 Ubuntu CI 腿新增 durability-proven 门控的 console 全链测试，注入 `AgentCLI.Identity = {Kind: IdentityAppContainer}` 并断言 `errors.Is(err, guard.ErrSpawnOwnership)` 与 `requireAgentRunnerZeroSpawn`；本片因不可本地验证且裁定为 optional，不纳入。

TEST: DONE
