核对完成（只读，未修改任何文件）。核对方式：grep_search 精确行号 + read_file 逐段对照，全部基于磁盘内容。

## 核对结果

| 核对项 | 期望 | 磁盘实测 | PASS/FAIL |
|---|---|---|---|
| 1. 枚举五值 vs 契约闭集 | 枚举 5 常量与 CN:245 / EN:239 五名闭集一致 | `agent_runner_replay_store.go:55-63` 五值逐字一致（request-completion/launch-intent/launch-identity/terminal-intent/terminal-closure），全仓 grep 无第 6 个常量；`CONTRACTS.md:245` 与 `CONTRACTS_EN.md:239` 各含同五名闭集 | PASS |
| 2. c6slot 证据三条目 | request-completion→launch-intent→terminal-intent；windows/""、三布尔 true、Counterexample=false；与 C6Slot 测试逐字段一致 | `agent_runner_replay_store_c6_evidence.go` init() 三条目同序同值；`TestP134PublicationDurabilityWiringC6Slot` 断言 len==3 + index 0/1/2 结构体逐字段相等 | PASS |
| 3. 四发布点门控映射 | :87 launch receipt publication、:205 process identity publication、:86 terminal intent publication、:206 terminal closure publication | `...launches.go:87-88`（RecordLaunchReceipt→launchIntent…Locked）、`:205-206`（RecordLaunchIdentity→launchIdentity…）；`...terminals.go:86-87`（RecordTerminalIntent）、`:206-207`（RecordTerminalClosure），函数归属与错误串逐字一致 | PASS |
| 4. publisher 三门 | pre-settlement：Intent 原串→Closure 新串→R/C 原串；完整链 intent∧closure∧R/C 无写重放；恢复门同序；两条新串逐字 | `agent_runner_terminal_publisher.go:142/145/148`（顺序一致，`terminal publication`/`…requires proven terminal closure publication durability` 逐字命中）；`:276-278` 三类全 proven 才 Settle，否则 `Replayed:true` 无账本调用；`:304/307/318` 恢复门同序，`terminal recovery` 新串逐字命中；R/C 门为条件式（C 未已发布时要求），仍列第 3 位 | PASS |
| 5. 默认/Unix/Windows resolver | default 测试五值 unproven；Unix 五类 proven；Windows identity/closure 恒 unproven | 内容均符合（Unix `!windows` 五 resolver 全 `PublishDurabilityProven`；windows.go identity/closure 走 `PublicationDurabilityFor` 自身类、无任何 build 携带该两 entry）。**但任务清单文件名 `agent_runner_replay_store_default_windows_test.go` 磁盘不存在**，实际为 `agent_runner_publication_durability_default_windows_test.go`（tag `windows && !c6slot`：evidence 集空 + 五类 windows/"" 与 linux 全 unproven，另有 P141 四发布点零写入钉） | FAIL（清单文件名笔误；实际文件语义 PASS） |
| 6. B7 改钉矩阵 | p136：intent 仅 other-premise/linux unproven、identity/closure 三前提恒 unproven；c6slot：len==3、三类 proven、identity/closure unproven、other-premise/linux 全 unproven | `agent_runner_publication_durability_p136_windows_test.go:26-47` 与期望一致（windows/"" proven 臂明示移交 c6slot 测试）；c6slot 测试四组断言全部一致 | PASS |

## 发现

1. 核对项 5 的清单文件名与磁盘不符：`agent_runner_replay_store_default_windows_test.go` 不存在；实际文件为 `agent_runner_publication_durability_default_windows_test.go`，其内容语义完全符合「五值 unproven」期望。属主控核对清单命名笔误，非代码缺陷。

GLM-BATCH1: FINDINGS（唯一发现为输入清单文件名笔误；实际映射核对全部 PASS）
