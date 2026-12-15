# P123 ⑦ final review r1（GPT-6.2 Sol (copilot) Max · 逐字归档）

## A. Findings

1. **中 · T-L1 可能误红，且没有回收 Windows 原生句柄。** [测试](internal/adapters/agent_runner_identity_wiring_test.go#L148) 看到父进程退出后直接停止并读日志；[停止路径](internal/adapters/agent_runner_pinned_cli.go#L395) 会[关闭日志](internal/adapters/agent_runner_pinned_cli.go#L783)，却不等待 [stdout 复制](internal/guard/process_windows.go#L902) 完成。合法的受限启动可能因此读到空日志；注册表清空也不等于进程和 Job 句柄已关闭。**最小修复：**先通过有超时的 [受管等待](internal/adapters/agent_runner_pinned_cli.go#L919) 确认正常退出、排空管道并回收句柄，再退役 launch 和读取日志。
2. **中 · T-L2 可能把创建后的失败误判为身份派生拒绝。** [测试](internal/adapters/agent_runner_identity_wiring_test.go#L207) 检查通用 `ErrSpawnOwnership`、脱敏文本和清理后的状态。若漏接 `Identity`，操作员进程创建后仍可能因 [OnSpawn 写入失败](internal/adapters/agent_runner_pinned_cli.go#L269) 而收到[同一个哨兵](internal/guard/process.go#L305)，且同样没有身份镜像；Linux 子进程此时甚至可能已执行。**最小修复：**保留外层脱敏和清理断言，同时检查解包后确为平台的身份拒绝。可用固定限定账户名触发 Windows [读取凭据前的拒绝](internal/guard/process_windows.go#L438)，Linux 则断言 [dedicated 不受支持](internal/guard/process_linux.go#L69)。

未发现生产接线缺陷。上述两项影响必做测试的可靠性和判别力，不是已观察到的生产令牌回落。

## B. Verified Invariants

- 完整 Spec 从[装配配置](internal/console/runtime_agent.go#L1666)进入[实时派发](internal/adapters/agent_runner_replay_dispatcher.go#L222)和 [A′ 请求](internal/console/runtime_agent.go#L1535)，实时派发最终到达 [guard 启动参数](internal/adapters/agent_runner_pinned_cli.go#L306)。两组 SID 在这些传播点各自复制，保留 `nil` 与非 `nil` 空切片；任务绑定内部共享的是只读配置，不是每任务独立副本。A′ [只寻址并等待](internal/adapters/agent_runner_postflight.go#L696)，不重启进程。
- [生产 CLI](internal/console/cli.go#L721)仍不设置身份，零值仍走 `current`。[Windows](internal/guard/process_windows.go#L621) 按声明的 kind 选择启动分支，非 `current` 缺令牌即拒绝；Linux 不回落。启动器脱敏保留错误链，[派发器](internal/adapters/agent_runner_replay_dispatcher.go#L308)和[引擎](internal/chain/engine.go#L465)也保留原因，不把拒绝推进到等待终态。
- `chain → guard → evidence` 未见回边，方向符合[架构](docs/ARCHITECTURE.md#L21)。[盲审包](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/06-blind-review/input-package-blind.md#L5)所示差异限于四个生产文件、两个新测试文件和步骤 0 双语台账。身份未纳入冻结模板，版本预检与 Step 6b 仍是 `current`；PID 镜像不证明令牌种类，本片不解锁 S-G1/S-G8。

## C. Test Evidence

[Console 测试](internal/console/p123_s2_identity_wiring_test.go#L58)静态覆盖零值、两组 SID 变异隔离和实际任务绑定；[派发测试](internal/adapters/agent_runner_identity_wiring_test.go#L34)经真实派发器进入记录桩，能区分字段漏接或浅拷贝。T-L1 的回显不识别令牌；T-L2 能捕捉正常启动条件下的漏接，但不能排除 A 节的假阳性。以上均为源码核对，未运行命令或修改文件。

## D. Unable to Verify + Overturn Conditions

未独立核验工作树闭集与保护件哈希、三包回归、P115 A1/B1 提升及残留证据、Linux 交叉 vet/build 或 Linux CI 实跑。改判需让 T-L1 明确等待管道与句柄收尾，并让 T-L2 区分派生拒绝和创建后失败；由授权执行方确认移除启动点的 `Identity` 接线会使 T-L2 在 Windows 和 Linux 均失败。

FINAL REVIEW: FINDINGS
