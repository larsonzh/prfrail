RE-REVIEW: FINDINGS

## 一、F-6 闭合核对

**闭合。** [实际 I/O 打开](internal/adapters/agent_runner_replay_store_c6_windows.go#L486) 只用 `FILE_ATTRIBUTE_NORMAL | FILE_FLAG_OPEN_REPARSE_POINT`；成功后先在同一句柄上验属性，拒绝时关闭，只有通过核验的句柄才交给调用方。[失败分支的探针](internal/adapters/agent_runner_replay_store_c6_windows.go#L520) 才带 `BACKUP_SEMANTICS`，只申请 `FILE_READ_ATTRIBUTES`，查询后即关闭，不读写槽头或载荷，也不返回句柄。

确认是 reparse、目录或 device 时返回 `ErrAgentRunnerReplayRootUnsafePath`；普通文件或探针无法分类时，原 `*os.PathError` 不变，access denied 和 `fs.ErrNotExist` 仍可识别。本次核对的槽读写路径没有把备份特权带入实际 I/O。目录和 junction 有本轮用例；device 和特权 DACL 行为是静态核对，不记为实跑。

## 二、F-1/F-2 测试闭合核对

- **F-1｜Medium，未闭合。** [跨提交测试](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1000) 钉住了「写者持锁、槽仍为 16B」，但 [`case <-time.After(30 * time.Millisecond):`](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1081) 只证明没收到结果，不证明读者已经试读。若读者到提交后才获调度，旧无重试和 `Stat` 先于读头的退化版本都能读到正确载荷而误过。[锁耗尽用例](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1110) 能独立抓无重试，不能补上 16B 旧尺寸与新头配对的反例。建议在[头部 `ReadAt`](internal/adapters/agent_runner_replay_store_c6_windows.go#L433) 实际观察到 `ERROR_LOCK_VIOLATION` 后再通知测试放行写者，超时只用作失败上限。各退出路径应先放行并收齐已启动的 goroutine，再恢复全局 seam；当前[写者到达超时](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1046)未等写者退出，正常路径的 `<-writeDone` 也无本地超时。
- **F-2｜r2 的重开实跑缺口闭合，留一项 Low。** [junction 重开双臂](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1282) 覆盖 L/T，核对写入与重开均报 `unsafe`、实例未激活、耐久 `unproven`、预建记录和外部目录及 marker 不变。按派单读数，两臂实跑通过，因此本机 symlink 因权限跳过可接受，但不能算文件 symlink 实测。现有哨兵断言仍不能区分「拒绝重解析点」和「跟随后因目标是目录而拒绝」；建议写入和重开都额外核对 [`is a reparse point`](internal/adapters/agent_runner_replay_store_c6_windows.go#L556) 诊断。

## 三、例外登记口径

**两项纠错在双语报告 §8 逐项登记即可，不另立 ADR，也不占用 ADR-065。** 写明它们突破了[获采纳方案](docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/01-plan/01-proposal-r1.md#L15)的「原语零改动」：Windows c6slot 的 R/C 锁竞争从误报 corruption 改为有界等待，耗尽报 convergence；异常叶节点从跟随改为 `unsafe`。注明适用范围、r1 整改依据、默认普通路径与耐久判定不变。它们不是②角色升级，[ADR-065 的预告条件](docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/00-briefing.md#L141)未触发。

**登记不替代授权。** [停点裁定](docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling.md#L11)采纳原方案，r1 的整改意见也不等于用户扩围授权。§8 应引用可追溯的用户裁定；没有原文则按[准则 §1.7.2](docs/DELIVERY_DIRECTIVE.md#L255)先请用户确认，不写成「已授权」。

## 四、新发现与结论

仍有 **1 项 Medium：F-1 的读者同步缺口**。未发现新的 Medium+ 生产实现问题；下一读只核 F-1，要求两个单项退化版本均稳定失败、现实现通过。

已读主控落盘的 [c6slot 聚焦日志](tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/focused-test-c6slot.txt#L1)：`ok 22.426s`。其余 build、lint 和子测读数来自派单；按 §7.3 未执行命令，未见本轮 `git diff HEAD -- internal/adapters` 或索引快照，故不宣称独立核验暂存状态。未改文件、未提交、未推送。

RE-REVIEW: FINDINGS
