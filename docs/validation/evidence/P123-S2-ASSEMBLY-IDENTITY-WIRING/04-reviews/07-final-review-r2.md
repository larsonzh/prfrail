# P123 ⑦ final re-review r2（GPT-6.2 Sol (copilot) Max · 逐字归档）

自然退出后的 `already-stopped` action 确实对应 `Outcome == "stopped"`；T-L2 的两条错误文案也都与源码吻合。我会在结论里把源码核对、已有运行记录和未实跑项分开列明。

P123 ⑦ r2：r1 的两项 Medium 均已关闭，未发现本次测试改动引入回归。

| r1 结论 | 核对依据 |
|---|---|
| Finding 1: CLOSED | [T-L1](internal/adapters/agent_runner_identity_wiring_test.go#L147) 先等待，拒绝超时、等待错误、非零退出码或非空 `Termination`，再 Stop 并读日志。[Windows 等待](internal/guard/process_windows.go#L826) 在返回前排空输出管道；[自然退出分支](internal/guard/process.go#L391) 关闭[进程和 Job 句柄](internal/guard/process_windows.go#L1218)，且不设置 `Termination`。随后 [Stop](internal/adapters/agent_runner_pinned_cli.go#L395) 取得 `already-stopped` action，其[证明结果](internal/guard/process.go#L569) 为 `Outcome == "stopped"`，并在读日志前完成退役。 |
| Finding 2: CLOSED | [T-L2](internal/adapters/agent_runner_identity_wiring_test.go#L200) 的限定账户在 [Windows](internal/guard/process_windows.go#L438) 读取凭据前被拒绝，在 [Linux](internal/guard/process_linux.go#L69) 创建进程前因 `dedicated` 不受支持而被拒绝；两处文案均匹配。实际拒绝链可用 `errors.Unwrap` 遍历；即使 [OnSpawn 失败](internal/guard/process.go#L305) 被多重包装，其 `Error()` 文本仍含 `on spawn hook:`，不会冒充派生拒绝。漏接身份后的成功启动也会直接失败。原有 `ErrSpawnOwnership`、精确脱敏、无结果、无句柄及无镜像断言均保留；其他平台显式跳过。 |

[聚焦日志](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/03-test/focused-adapters-after-fix.txt#L1) 记录 4 项通过，[集成日志](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/04-integration/go-test-after-fix.txt#L1) 记录 4 个包均为 `ok`。[输入包](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/07-final-review/input-package-r2.md#L16) 记录生产差异未变、`gofmt` 无输出、Windows/Linux `vet` 和 Linux 交叉构建通过。本轮仅只读核对，未运行命令；没有 Linux 原生实跑或移除身份接线的变异实测证据。

RE-REVIEW: PASS
