# P123 ③b 测试修复报告（对应 ⑦ r1 两项 Medium）

角色：`prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`；仅编辑 `internal/adapters/agent_runner_identity_wiring_test.go`；未改生产代码、未改文档/台账、未 commit/push。

## 1. 变更内容

1. 删除随机账户辅助 `p123IdentityRandomAccount` 及 `crypto/rand`、`encoding/hex` 导入；新增 `p123IdentityErrorChain` 沿 `errors.Unwrap` 拼接整条错误链文本。
2. T-L1（Finding 1）：去掉 `guard.ProcessAlive` 轮询，改为调用 `WaitAgentRunnerProcess(waitCtx, LaunchID, RequestID, 10s)`；新增断言 `waitErr == nil`、`watch.TimedOut == false`、`watch.Err == nil`、`processResult.Started == true`、`ExitCode == 0`、自然退出不携带 `Termination` 证明；等待后再调用 `StopAgentRunnerProcess` 退役 launch 关闭日志并读取 stdout；保留 `t.Cleanup`、`proof.Outcome == "stopped"`、注册表清空、日志内容、进程已消失断言及 Windows-only skip。实证自然退出后 `StopProcessIdentity` 返回 `Outcome: "stopped"`（`Actions: ["already-stopped"]`）。
3. T-L2（Finding 2）：使用固定限定账户名 `p123-probe\qualified`：Windows 在 `deriveDedicatedToken` 读取凭据前命中 `must be a local short name` 拒绝；Linux 命中 `dedicated` 不受支持平台拒绝。新增解包错误链断言：全链不含 `on spawn hook:`；Windows 断言包含 `must be a local short name`；Linux 断言包含 `unsupported on this platform` 与 `dedicated`。保留 `errors.Is(guard.ErrSpawnOwnership)`、外层固定脱敏文本、无 launch result/句柄/mirror 断言；非 Windows/Linux 显式 skip。

## 2. 覆盖矩阵

| 编号 | 测试名 | 类型 | 对应测试点 |
|---|---|---|---|
| T-L1 | `TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows` | 正例 + 资源回收（Windows） | Finding 1 / T-L1 |
| T-L2 | `TestP123PinnedCLILauncherAppliesTheLaunchIdentity` | 反例（身份派生拒绝） | Finding 2 / T-L2 |
| T-D1 | `TestP123DispatcherCarriesIdentityIntoLaunch` | 正例（未改动） | 保持原断言 |
| T-D2 | `TestP123DispatcherZeroIdentityLaunchesCurrent` | 边界（未改动） | 保持原断言 |

不可测项：Linux 分支实跑当前主机不可测（已用 `GOOS=linux go vet ./internal/adapters` 验证 exit 0）；生产代码变异禁止在本回合执行，T-L2 静态判别依据为漏接 Identity 时以 operator token 成功启动并返回 `err == nil` 直接失败。

## 3. 原始测试输出

`go test -count=1 -v ./internal/adapters -run '^TestP123PinnedCLILauncher'`：
```text
=== RUN   TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows
--- PASS: TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows (0.18s)
=== RUN   TestP123PinnedCLILauncherAppliesTheLaunchIdentity
--- PASS: TestP123PinnedCLILauncherAppliesTheLaunchIdentity (0.13s)
PASS
ok      github.com/larsonzh/prfrail/internal/adapters   0.682s
```

`go test -count=3 -v ./internal/adapters -run '^(TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows|TestP123PinnedCLILauncherAppliesTheLaunchIdentity)$'`：
```text
=== RUN   TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows
--- PASS: TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows (0.18s)
=== RUN   TestP123PinnedCLILauncherAppliesTheLaunchIdentity
--- PASS: TestP123PinnedCLILauncherAppliesTheLaunchIdentity (0.14s)
=== RUN   TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows
--- PASS: TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows (0.10s)
=== RUN   TestP123PinnedCLILauncherAppliesTheLaunchIdentity
--- PASS: TestP123PinnedCLILauncherAppliesTheLaunchIdentity (0.05s)
=== RUN   TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows
--- PASS: TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows (0.11s)
=== RUN   TestP123PinnedCLILauncherAppliesTheLaunchIdentity
--- PASS: TestP123PinnedCLILauncherAppliesTheLaunchIdentity (0.06s)
PASS
ok      github.com/larsonzh/prfrail/internal/adapters   1.091s
```

`go test -count=1 ./internal/adapters/...`：`ok github.com/larsonzh/prfrail/internal/adapters 36.945s`
`gofmt -l .`：exit 0，无输出；`go vet ./...`：exit 0；`GOOS=linux go vet ./internal/adapters`：exit 0。
编码校验：bom=False crlf=False（UTF-8 无 BOM + LF）。偏差：无。

TEST: DONE
