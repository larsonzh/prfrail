## 发现清单
1. High | [internal/adapters/agent_runner_replay_store_c6_windows_test.go](internal/adapters/agent_runner_replay_store_c6_windows_test.go#L618), [internal/adapters/agent_runner_replay_store_c6_windows_test.go](internal/adapters/agent_runner_replay_store_c6_windows_test.go#L840), [internal/adapters/agent_runner_replay_store_c6_windows_test.go](internal/adapters/agent_runner_replay_store_c6_windows_test.go#L872), [internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L29)  
理由：已跟踪测试文件开始依赖 c6LTSlotPaths，但其定义所在文件目前是未跟踪文件（git status 显示 ??，git ls-files 无法匹配）。这会导致“本地工作区可通过、clean checkout 编译失败（undefined symbol）”的高风险提交缺陷。  
建议：将该文件纳入版本控制后再提测，并在干净工作树复跑 c6slot 测试确认。

2. Medium | [internal/adapters/agent_runner_replay_store_c6_enable.go](internal/adapters/agent_runner_replay_store_c6_enable.go#L189), [internal/adapters/agent_runner_replay_store_c6_enable.go](internal/adapters/agent_runner_replay_store_c6_enable.go#L249), [internal/adapters/agent_runner_replay_store_c6_enable.go](internal/adapters/agent_runner_replay_store_c6_enable.go#L272)  
理由：重开校验已强制每个 requestId 同时具备 R/C/L/T 四槽；缺失任一槽直接判 corruption。若存在“老版本仅 R/C 预建”的在途 runRoot，升级后重开会直接 fail-closed。当前改动里未看到该兼容边界的显式迁移策略或专门回归用例。  
建议：补一条兼容性测试（旧 R/C-only 现场重开），并明确产品策略：要么显式不支持跨版本重开并写入发布说明，要么提供受控迁移路径。

3. Low/Info  
未发现其它可确认的契约违背或功能回归点。  
我做了只读验证：c6slot 相关包测试可通过（internal/adapters 单包通过；internal/console 在同轮验证中通过）。

## 结论
当前不建议通过。  
阻塞项是 High 级问题：新增依赖测试文件未纳入版本控制。先解决该项，再处理 Medium 级兼容性/测试盲区说明后，可进入下一轮复审。
