RE-REVIEW: FINDINGS

## 一、复审范围
⑦ r3，仅复查 `prfrail` 的 fix4／fix2、规范批次和 r2 已关闭项。未改工作区文件、未执行 Git 写操作、未访问 `sessbridge`，未跑长套件。

## 二、逐项闭合结论
- **R2-1 Closed。** [PS 根形状检查](tools/p139-rig/Get-P139Verdict.ps1#L196)在解析前区分对象和数组。两宿主自测均为 `76/76`：正例断言退出 `0`，包裹数组等负例断言退出 `1` 和指定诊断。另以双宿主内存探针确认同一行及跨行多根均被拒绝。
- **R2-2 Open。** [Go 状态测试](internal/adapters/agent_runner_native_p139_windows_test.go#L2209)与 [PS 跨类测试](tools/p139-rig/Test-P139Rig.ps1#L1053)确认：缺计划、错误计划值被拦截；`null` 轮不计入观测；`T=null` 加有效 L 反例时总观测为 49、裁决为 `disproven`。Go 三项定向短测通过（6.262 秒）。精确键名和字段类型错误仍有两处裁决分歧，见下。
- **R2-3 Closed。** [helper 入口](internal/adapters/agent_runner_native_p139_windows_test.go#L730)启动两分钟自退守卫并在正常返回时停止；[父进程回收](internal/adapters/agent_runner_native_p139_windows_test.go#L1107)仅在 `Kill()` 成功时记 `killed=true`，已退出或 kill 失败记录错误并使该轮无效。两侧均要求非零退出码及空错误字段；规范批次 50 个不同 PID，全部 `killed=true`、`exitCode=1`、无错误。
- **R2-4 Closed。** [碰撞夹具](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L194)以独立 store、发布入口栅栏和写前暂停命中真实 `fs.ErrExist`；清理有界释放并恢复接缝。独立短跑通过（2.571 秒）：L/T 同载荷各为 **8 次发布、7 次碰撞**，异载荷两轮各为 **6 次发布、5 次碰撞**。真实 publisher 首写和重开幂等也通过。
- **回归／H-1-A Closed。** [规范前提](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix4-matrix/premise.json#L28)中 L 为 **632 B**（`9cae4ed9…`）、T 为 **2312 B**（`8b9f69fa…`），逐轮有效载荷与冻结 SHA-256 一致。归档路径及哈希 **157/157** 一致，无旧 fix3 批次目录。两宿主归档复算均退出 `0`、`VERDICT proven`：负对照 **20/20**、正对照 **10/10**、journal 绑定 **50/50**，两类 A/B/C 成立，零损坏、零孤儿。连续 trace、机制令牌、[无 flush 降级](internal/adapters/agent_runner_native_p139_windows_test.go#L2434)和[预建缺件检查](internal/adapters/agent_runner_native_p139_windows_test.go#L2543)未见回退。生产及受保护面零差异，暂存区为空。

## 三、新发现清单
**Medium+：2 项，均为 Medium。**

1. **R3-1｜大小写错误的计划键可绕过 Go 结构门。** [Go 计划校验](internal/adapters/agent_runner_native_p139_windows_test.go#L1446)解码到结构体后只比较值。仅将首条的 `roundId` 改名为 `ROUNDID`、保留原值，Go 标准库仍会匹配该字段，其他证据有效时 Go 可写出 `proven`；[PS](tools/p139-rig/Get-P139Verdict.ps1#L833)则视 `roundId` 缺失并拒绝。双宿主内存探针确认了 PS 行为。应钉住精确键名并补同输入负例。
2. **R3-2｜字段类型错误会让 Go 跳过同轮槽损坏。** 将 T 轮的整数 `pid` 改为同值字符串，[Go](internal/adapters/agent_runner_native_p139_windows_test.go#L1593)因类型解码失败而整轮跳过，[PS](tools/p139-rig/Get-P139Verdict.ps1#L1003)却先计为已观测，再报字段错误并[读取原始槽](tools/p139-rig/Get-P139Verdict.ps1#L1196)。因此该轮计数为 Go 49、PS 50。按代码路径，若同一 T 槽损坏且 L 有可归属反例，Go 还可能漏计损坏而给 `disproven`，PS 的[全局损坏门](tools/p139-rig/Get-P139Verdict.ps1#L1487)则给 `unresolved`。应统一坏轮计数与原始槽损坏的处理，补该组合负例。

## 四、结论摘要
**暂缓 ⑧a。** 下一读仅核 R3-1、R3-2，不重开规范批次和已闭合项。N-7 仍属非阻断卫生项；r1/r2 点名的回执已是无 BOM、无 CR，本轮派发回执的 8 个 CR 留 ⑨ 归一并重算哈希。

[报告义务](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r2.md#L30)已更新为 **632／2312 B**：仅限本机固定 NTFS、进程 kill、每格 $N=5$；独立同分布假设下，单格 0/5 的 95% 单侧上界约 **45.1%**，不得合并外推。保留记录类边界、P136 R4、H-1-A 与 P135 阻断，不宣称断电安全或门禁解锁；按实登记 ADR-065、GLM 和 P140 状态。最终归档、清单重算及 ⑨ 门禁仍待执行。

RE-REVIEW: FINDINGS