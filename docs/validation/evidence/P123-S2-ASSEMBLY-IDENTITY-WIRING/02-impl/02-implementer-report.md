# P123 ② 实现报告（prfrail-implementer + DeepSeek V4.1 Flash）

## 1. 生产改动摘要（4 文件，均按方案 A 批准面）

1. `internal/chain/agent_runner_launcher.go`
   - `:8` 新增 `internal/guard` 导入（无环：guard 不导入 chain/adapters/console）。
   - `:42` `AgentRunnerLaunchRequest` 尾部新增 `Identity guard.ProcessIdentitySpec`，注释明确零值 = 操作员 current 身份、加法字段、不改变 replay/receipt 语义；既有字段与注释保留。
2. `internal/adapters/agent_runner_replay_dispatcher.go`
   - `:50` `AgentRunnerProcessConfig` 尾部新增 `Identity guard.ProcessIdentitySpec`（零值 = current；非零仅由装配显式供给）。
   - `:56` 新增未导出辅助 `copyAgentRunnerProcessIdentity`：深拷贝 `DenyOnlySIDs` 与 `RestrictedSIDs`，保留 nil / 非 nil 空切片，无别名。
   - `:222` `DispatchAgentRunner` 的 `chain.AgentRunnerLaunchRequest` 字面量新增 `Identity: copyAgentRunnerProcessIdentity(dispatcher.Process.Identity)`。
3. `internal/console/runtime_agent.go`
   - `:71` `AgentRunnerCLIOptions` 尾部新增 `Identity guard.ProcessIdentitySpec`（零值 = current；装配唯一显式身份来源；未新增 CLI 旗标）。
   - `:1507` 新增未导出 `copyAgentRunnerProcessIdentity`（与 adapters 同语义）。
   - `:1535` `agentRunnerRunRequest` 的 `Launch` 字面量新增 `Identity: copyAgentRunnerProcessIdentity(process.Identity)`。
   - `:1660` 新增纯辅助 `agentRunnerProcessConfig(options AgentRunnerAssemblyOptions) adapters.AgentRunnerProcessConfig`，包含 `Command/Args/Env/Grace/Identity`；`:1674` `agentRunnerBindTasks` 改调用该辅助（其余行为不变）。
4. `internal/adapters/agent_runner_pinned_cli.go`
   - `:306` `guard.StartManaged` 的 `guard.ProcessSpec` 字面量新增 `Identity: copyAgentRunnerProcessIdentity(launch.Identity)`（每跳深拷贝）。
   - 未改 `checkPinnedVersion`、`AgentRunnerPinnedCLIConfig`、`AgentRunnerFrozenSpawn`、`reconcileFrozenSpawn`、`internal/guard/**`、`internal/console/cli.go`、`AgentRunnerAssemblyOptions`、`internal/console/agent_runner_policy.go`；无新生产文件、无新导出 API。

## 2. 测试新增与 T-C3 决定

新增 2 个测试文件（未微扩既有测试文件，0/2）：

- `internal/console/p123_s2_identity_wiring_test.go`
  - `TestP123IdentityZeroValueStaysCurrentThroughAssembly`（T-C1）
  - `TestP123IdentityPropagatesToProcessConfigAndRunRequest`（T-C2）
- `internal/adapters/agent_runner_identity_wiring_test.go`
  - `TestP123DispatcherCarriesIdentityIntoLaunch`（T-D1）
  - `TestP123DispatcherZeroIdentityLaunchesCurrent`（T-D2）
  - `TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows`（T-L1，Windows-only 运行时 skip；使用 ComSpec `/c echo` 无文件写入形态）
  - `TestP123PinnedCLILauncherAppliesTheLaunchIdentity`（T-L2，跨平台；dedicated + 随机不存在账户，断言 `errors.Is(err, guard.ErrSpawnOwnership)`、固定脱敏文案、无 registry 句柄/无 mirror）

**T-C3 决定：未实现（如实申明理由）**。在本机 Windows 上，生产装配的首次派发要求已证明的 publication durability；现有 `TestAgentRunnerAssemblyFullChain` 在 Windows 因该原因 skip，装配会在 `RecordRequest` 前置拒绝而非到达 spawn。若经 `ExecuteAgentRunnerRun` 注入 appcontainer 身份，本机只会被 durability 拒绝命中，无法判别身份接线；Linux 执行面本机不可运行，且不宜为此改生产或引入 fake seam/不稳定测试。fail-closed 分别由 T-L2、T-L1 与已复跑的 P115 guard 测试钉住。

## 3. 命令与结果

- `gofmt -w` 上述 6 个改动文件；`gofmt -l .` → **空输出（exit 0）**
- `go build ./...` → **exit 0**
- `go vet ./...` → **exit 0**
- `GOOS=linux go vet ./...` → **exit 0**
- `GOOS=linux go build ./...` → **exit 0**
- `GOOS=linux go test -c -o NUL` 对 `./internal/chain`、`./internal/console`、`./internal/adapters`、`./internal/guard` → **全部 OK**（Linux 测试二进制编译成功；Windows 无法执行 Linux 二进制，故未运行 `GOOS=linux go test -run '^$' ./...`，由 `GOOS=linux go vet ./...` 覆盖全包测试类型检查）
- 新测试聚焦运行：
  - `go test -count=1 -v ./internal/console -run '^TestP123Identity'` → **2 PASS**（`ok .../internal/console 1.960s`）
  - `go test -count=1 -v ./internal/adapters -run '^TestP123'` → **4 PASS**（`ok .../internal/adapters 2.023s`）
- 既有套件全量：`go test -count=1 ./internal/console/... ./internal/adapters/... ./internal/guard/...` → **全绿**
  - `internal/console` 27.515s `ok`
  - `internal/adapters` 51.666s `ok`
  - `internal/guard` 8.896s `ok`
- P115 B1 非提升 8 项（guard）：**8 PASS**，`ok .../internal/guard 0.438s`
- P115 观测面 8 项（adapters）：**7 PASS + 1 SKIP**，`ok .../internal/adapters 1.602s`
  - SKIP: `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` — 原因输出：`a local probe account cannot be created on this host: the operator token is not an elevated local administrator`
- A1 提升腿未运行（按裁定留待用户执行）。

## 4. 偏差/问题与钉住关系

- 无范围外生产改动；无契约/schema/准则/CLI 旗标/FrozenSpawn/`checkPinnedVersion`/`observeDomain` 改动。
- T-C3 未实现（原因见 §2）；无其他偏差。
- 零值兼容钉住：T-C1（console 装配 + A′ 请求）、T-D2（dispatcher 派发）、既有套件全绿、P115 `TestStartManagedCurrentIdentityZeroValueWindows`。
- 深拷贝无别名钉住：T-C2（CLI options → process config、process config → A′ launch）、T-D1（dispatcher config → launch，含事后变异源切片断言）；`:306` 进入 guard 为同步消费，由同辅助深拷 + T-L2 接线判别覆盖。
- fail-closed 钉住：T-L2（`:294` 漏接 Identity 时子进程会以操作员令牌启动，测试必失败）、T-L1（restricted 实跑）、P115 `TestStartManagedDedicatedNeverFallsBackWindows` 与 `TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows`。
- 编码/行尾检查：6 个改动/新增 Go 文件均 **BOM=False、CRLF=False**。

## 5. 修改/新增文件与 `git status --porcelain`

修改（4 生产）：
- `internal/chain/agent_runner_launcher.go`
- `internal/adapters/agent_runner_replay_dispatcher.go`
- `internal/adapters/agent_runner_pinned_cli.go`
- `internal/console/runtime_agent.go`

新增（2 测试）：
- `internal/console/p123_s2_identity_wiring_test.go`
- `internal/adapters/agent_runner_identity_wiring_test.go`

`git status --porcelain` 原样输出：
```text
 M docs/t027/REMAINING_SLICES.md
 M docs/t027/REMAINING_SLICES_EN.md
 M internal/adapters/agent_runner_pinned_cli.go
 M internal/adapters/agent_runner_replay_dispatcher.go
 M internal/chain/agent_runner_launcher.go
 M internal/console/runtime_agent.go
?? internal/adapters/agent_runner_identity_wiring_test.go
?? internal/console/p123_s2_identity_wiring_test.go
```
其中 `docs/t027/REMAINING_SLICES.md`、`docs/t027/REMAINING_SLICES_EN.md` 为本轮开始前已存在的脏文件，本轮未触碰；SHA256 与起手基线一致（`43C55A11…D3099` / `FDEF6780…84ED3`）。

IMPLEMENTER: DONE
