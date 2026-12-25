RE-REVIEW: FINDINGS

## 一、复审范围
P139 ⑦ r2，仅复查 ② fix3、③ fix1 对 Sol r1 与 Neon 发现的闭合情况。全程只读，未改文件、未执行 Git 写操作、未访问 `sessbridge`，未重跑长套件。

独立核对原始批次与归档 **157/157 SHA-256 一致**，50 条 journal 绑定、50 个互异 PID、50 轮四槽与目标 `slot.bin` 一致。同一归档在 PS 5.1 和 pwsh 7.7.1 下实跑均退出 `0`、输出 `VERDICT proven`。两宿主自测日志均为 `63/63`；[p139native 日志](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/go-test-p139-state-fix3.txt#L1)和 [active C6 日志](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/go-test-c6lt-active-fix1.txt#L1)均为 `ok`，修复回执列明 state、degrade、precheck 和三项 active 测试通过。H-1-A 保持：生产、契约与受保护面零差异；已跟踪文档差异仅 r1 已记录的台账登记，暂存区为空。

## 二、逐项闭合结论
- **F-1 / N-3 / N-4：Closed。** [固定载荷生成](internal/adapters/agent_runner_native_p139_windows_test.go#L1811)与[实测前提](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix3-matrix/premise.json#L28)一致。L 为 **632 B**、T 为 **2312 B**，各类 25 轮固定 `requestId`，两类载荷不同。每类 5 轮 `slot-created` 为 16 B 空头；其余 20 轮的实际尾部逐字节相同且吻合冻结摘要。负对照 10/10 未提交，正对照 5/5 可解码，机制两格各 5/5。本批的同载荷 A/B/C 证据成立，不是 `unresolved`。
- **F-2：Open，见 R2-1。** `null` 拒绝、序数区分大小写及[定向负例](tools/p139-rig/Test-P139Rig.ps1#L873)已闭合；错误的顶层 JSON 形状仍可通过。
- **F-3 / N-5：Open，见 R2-2。** [Go 结构门](internal/adapters/agent_runner_native_p139_windows_test.go#L1701)已覆盖断链、轮次目录闭集、原始损坏与孤儿；[缺 T 轮且 L 有可归属反例](internal/adapters/agent_runner_native_p139_windows_test.go#L2219)的原计分分歧已收敛。状态测试覆盖断链、缺轮、多目录、损坏和 `disproven`，但未覆盖落盘计划缺失及一类坏轮计数差异。
- **F-4：Open，见 R2-3。** [`killAndReap`](internal/adapters/agent_runner_native_p139_windows_test.go#L1071)保留实际 kill 错误，未回收即中止后续轮次，且只在 `Wait` 完成后读诊断；自行退出仍可能被当作父进程注入成功。
- **F-5：Closed。** [重开前检查](internal/adapters/agent_runner_native_p139_windows_test.go#L576)在 `PrebuildReplaySlots` 前核验集合记录和四槽，调用后复核字节未变；[缺集合／缺槽测试](internal/adapters/agent_runner_native_p139_windows_test.go#L2347)断言无效且未补建。
- **F-6 / N-2：Closed。** [helper](internal/adapters/agent_runner_native_p139_windows_test.go#L694)仅在真实 `WriteAt`、`FlushFileBuffers` 成功后发令牌，Go/PS 均校验由 round 和 journal 摘要绑定的 marker。[降级臂](internal/adapters/agent_runner_native_p139_windows_test.go#L2238)无实际 flush 仍到达 `slot-header-synced`，但 C 不成立。两侧均要求连续前缀，[跳步及缺令牌负例](tools/p139-rig/Test-P139Rig.ps1#L843)断言对应诊断。
- **N-1：Closed；F-7：Open，仅剩碰撞证明，见 R2-4。** [真实发布器测试](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L447)覆盖 T intent → `Settle` → C 槽 → 普通 JSONL closure，恰一条结算；[未抬升的重开实例](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L559)以新 publisher 返回 `Replayed=true`，无新增文件、字节变化或账本条目。
- **F-8 / F-9 / N-6：Closed。** 关键负例断言具体诊断；r1 点名的两份回执已是 LF、无 BOM；调用器已加 [`TestName` 校验](tools/p139-rig/Invoke-P139Matrix.ps1#L94)和 [`Process.Start` 的 `finally`](tools/p139-rig/Invoke-P139Matrix.ps1#L158)。
- **N-7：Report obligation，非阻断。** 退出码、错误字段与[归档源重解析点](tools/p139-rig/New-P139Evidence.ps1#L106)已检查。BOM 容忍差异、探测通过后写固定前提值属于卫生项；[r2 回执](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r2.json#L1)尚有 8 个 CR，留 ⑨ 仅归一换行并重算哈希。

## 三、新发现清单
**Medium+：4 项，均为 Medium。**

1. **R2-1｜PS 的形状检查发生在数组被解包之后。** [共享解析函数](tools/p139-rig/Get-P139Verdict.ps1#L67)经过管道枚举。双宿主内存实测：单元素数组中的 `reconcile`、`verdict` 变成 `PSCustomObject`；多包一层的 `cut` 仍变成 50 项数组。三处后续类型检查因此不能拒绝原始错误形状。应保留并校验 JSON 根形状，再为三份文件补断言具体诊断的错形负例。
2. **R2-2｜Go 的结构门未校验实际计划文件，坏轮仍有计数分歧。** [Go 复算](internal/adapters/agent_runner_native_p139_windows_test.go#L1382)只生成并统计内存计划；[干净状态 fixture](internal/adapters/agent_runner_native_p139_windows_test.go#L1832)不写 `plan.json` 也能 `proven`，而 [PS](tools/p139-rig/Get-P139Verdict.ps1#L724)拒绝。另外，[Go 的轮次解码](internal/adapters/agent_runner_native_p139_windows_test.go#L1510)把 JSON `null` 当成解码成功的零值结构并计入 observed，[PS](tools/p139-rig/Get-P139Verdict.ps1#L905)则直接跳过。应把落盘计划逐项纳入结构门，并统一坏轮根形状和计数；补缺失／错误计划及 `null` 轮的对照断言。
3. **R2-3｜helper 自退可被误记为成功注入。** [自退守卫](internal/adapters/agent_runner_native_p139_windows_test.go#L836)写 marker 后以测试失败退出；[`killAndReap`](internal/adapters/agent_runner_native_p139_windows_test.go#L1073)却对已退出或 `os.ErrProcessDone` 置 `killed=true`。因此有效 marker 加非零自然退出仍可进入正常计分；且守卫直到 marker 写出才启动。应只把成功的父进程 kill 记为注入，将早退归为无效轮，并为 marker 前阶段提供有界退出保障。当前规范批次整轮矩阵用时 [9.550 秒](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix3-matrix/matrix/run.log#L1)，未见两分钟自退触发。
4. **R2-4｜碰撞环没有断言真实槽发布碰撞。** [同载荷环](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L160)和[异载荷环](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L296)已使用共享根的独立实例，但若输家在赢家提交后才读到槽，[L](internal/adapters/agent_runner_replay_store_launches.go#L63)和 [T](internal/adapters/agent_runner_replay_store_terminals.go#L62)的既有记录分支就能给出相同的测试结果，无需命中 no-replace 碰撞。应在现有测试接缝同步进入实际槽发布，并在两类、两臂分别断言至少一次真实 `fs.ErrExist` 及正确收敛。

## 四、结论摘要
**暂缓 ⑧a 定稿。** 下一轮仅复查 PS 根形状、Go 落盘结构、helper 早退／回收归因、L/T 真槽碰撞四项，不重开已闭合的载荷、机制和 publisher 正例。

**⑧a／⑨：Report obligation，不作为本轮缺陷。** 双语报告须限定本机固定 NTFS、进程 kill、每格 $N=5$；独立同分布假设下单格 0/5 的 95% 单侧上界约 45.1%，不得合并外推。引用实测 632/2312 B，区分 `dispatched-unknown` 与 `unknown-block`；R/C、L、T 不互借，launch-identity 和 terminal-closure 未覆盖，P136 R4 不折抵。保留 H-1-A、P135 阻断、不宣称断电安全或 S-G1/S-G8 解锁；登记 ADR-065、P140 未启动、GLM ×3 的实际状态，以及既有残余和工具限制。

按[起跑约定](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-briefing.md#L134)与 [r1 归档义务](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-final-review-sol-r1.md#L33)，最终批次进入 `05-evidence`，归档双宿主与集成日志，重建并逐件校验 `MANIFEST` / `SHA256SUMS`；完成三作用域 `TOTAL_FAIL=0`、SELFTEST、构建/vet/回归、contracts 157、双语六形状和 G4b/G8。当前 13 条 SHA 清单和基线日志不替代最终门禁。

RE-REVIEW: FINDINGS