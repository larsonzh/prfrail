RE-REVIEW: FINDINGS

## 一、F-1 测试闭合核对

**Medium 未闭合：清理超时后仍会复位全局钩子。** [清理 `defer`](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1067) 确实先放行写者，但两个 `time.After(waitLimit)` 分支都为空，即使没收到 `writeDone` 或 `readDone`，也会继续将钩子置 `nil`。例如，读者已收到锁冲突，却在访问钩子前停顿超过清理上限；恢复后仍可能与钩子复位或下一子测试重新赋值发生竞态。顶层 `t.Cleanup` 同样无条件清零。应保留正常路径的 5 秒上限，同时确保失败清理在确认已启动的 goroutine 退出后才复位钩子。

**读写时序已闭合。** L/T 双臂都在写者持锁、槽仍为 16 字节时启动读者；只有[头部 `ReadAt` 实际命中 `ERROR_LOCK_VIOLATION`](internal/adapters/agent_runner_replay_store_c6_windows.go#L442) 才发信号放行写者。无重试版会提前返回或报错；缓存提交前大小的 `Stat-before-header` 版会在读到已提交头部后因长度不匹配失败。两种旧实现都不能靠调度晚而误过。

## 二、F-2 Low 闭合核对

**已闭合。** [junction 首建 L](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1311) 和 [junction 重开 L/T](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1371) 均对写入和 `PrebuildReplaySlots` 断言 `ErrAgentRunnerReplayRootUnsafePath`，并要求诊断含 `is a reparse point`。普通目录拒绝返回 [`is not a regular file`](internal/adapters/agent_runner_replay_store_c6_windows.go#L569)，仅返回同一错误类型不能通过。

## 三、新发现与结论

新增钩子为私有变量，生产路径保持 `nil`，不改变重试或错误语义。除 F-1 的失败清理竞态外，未发现新的 Medium 及以上问题。已核对磁盘 `git diff HEAD -- internal/adapters`；所报 PASS 未在本轮重跑，也不能否定上述超时路径。未改文件、未提交或推送。

RE-REVIEW: FINDINGS
