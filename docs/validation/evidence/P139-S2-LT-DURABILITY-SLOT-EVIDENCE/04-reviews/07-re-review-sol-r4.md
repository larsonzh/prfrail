RE-REVIEW: FINDINGS

## 一、复审范围
⑦ r4，仅在 `prfrail` 只读复审 fix5、IDE 清理和指定回归项。三项 Go 定向测试通过，耗时 8.398 秒。未修改文件、未执行 Git 写操作、未访问 `sessbridge`、未跑长套件。

## 二、逐项闭合结论
- **R3-1：裁决路径 Closed；全读取路径 Open。** Go 对计划、premise/volume、marker、round/reopen、journal 的[复算键集](internal/adapters/agent_runner_native_p139_windows_test.go#L437)拒绝缺键、额外键和大小写错键。`ROUNDID` 负例使 [Go 裁决](internal/adapters/agent_runner_native_p139_windows_test.go#L2528)为 `unresolved`；[PS](tools/p139-rig/Get-P139Verdict.ps1#L886)明确报 `missing [roundId], unexpected [ROUNDID]` 并退出 `1`。运行器另有两处直接解码，见 R4-2。
- **R3-2：原四个夹具通过；字段类型一致性 Open。** [Go](internal/adapters/agent_runner_native_p139_windows_test.go#L1706) 和 [PS](tools/p139-rig/Get-P139Verdict.ps1#L1028) 都只把对象根计为已观测；缺失、`null` 根和数组根不计。原始槽独立分类，两侧均在全局损坏非零时优先判 `unresolved`。但对象内的必填字段仍有类型漏验，见 R4-1。

| 负例 | Go / PS 复算读数 |
|---|---|
| `plan-key-case-mismatch` | Go `unresolved`；PS 键集门直接拒绝 |
| `round-field-type-error` | 50 轮，损坏 0，`unresolved` |
| `round-field-type-error-plus-L-counterexample` | 50 轮，损坏 0，`disproven` |
| `round-field-type-error-plus-slot-corruption` | 50 轮，损坏 1，`unresolved` |

[PS 夹具](tools/p139-rig/Test-P139Rig.ps1#L971)四例均断言子进程退出 `1`；`disproven` 是复算结论，不代表验证成功。正例退出 `0`，[清理后 PS5.1 自测](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/rig-selftest-ps51-idefix.txt#L81)为 **80/80**，退出 `0`。

- **IDE 清理与规范批次：Closed。** 不再有 `$prebuildConsistent` 或旧函数名；[新函数](tools/p139-rig/Test-P139Rig.ps1#L513)使用批准动词 `Convert`，四处负例调用均已更新。当前 PS5.1 归档复算退出 `0`、`VERDICT proven`：L/T 各 25/25、A/B/C 全真、门为真、journal 50/50、损坏和孤儿均为 0。独立复核归档路径及摘要 **157/157**；L/T 冻结载荷 **632/2312 B**，各类 20/20 个载荷尾部摘要匹配。
- **既有回归：Closed。** 两项机制短测仍通过。[③ 碰撞与 publisher 读数](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/03-verify-fix2.md#L12)仍适用：L/T 同载荷各 8 次发布、7 次真实碰撞，异载荷各轮 6 次发布、5 次碰撞，publisher 首写和重开幂等通过。生产与受保护面零差异，[H-1-A](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling.md#L3)仍为仅取证、不接线。

## 三、新发现清单
**Medium+：1 项（Medium）；另有 Low 1 项。**

1. **R4-1｜Medium｜必填字段的类型判定仍不一致。** 规范 T 轮的 `headerPayloadLen` 为 `0`。[Go 解码](internal/adapters/agent_runner_native_p139_windows_test.go#L1754)遇到该字段为 `null` 时不会报错，`uint64` 保持零值，因而可通过[原始头长度比较](internal/adapters/agent_runner_native_p139_windows_test.go#L1861)；其余证据一致时，Go 仍可给出 `proven`。[PS 类型检查](tools/p139-rig/Get-P139Verdict.ps1#L1311)则拒绝，PS5.1 内存探针确认 `0` 通过、`null` 不通过。反向也有漏验：PS 对 `recordedAt` [只验键存在](tools/p139-rig/Get-P139Verdict.ps1#L1089)，Go [要求字符串类型](internal/adapters/agent_runner_native_p139_windows_test.go#L235)。现有 `pid` 字符串夹具不能覆盖这两种差异。
2. **R4-2｜Low｜Go 辅助读取未全部使用精确键集。** [运行器的 marker 读取](internal/adapters/agent_runner_native_p139_windows_test.go#L1260)和[冻结校验的 round 读取](internal/adapters/agent_runner_native_p139_windows_test.go#L3145)仍直接解码结构体。最终复算会拒绝坏键，因此这不是 `proven` 路径回退，但尚不满足本轮的全读取覆盖要求。

## 四、结论摘要
**暂缓 ⑧a。** 整改范围限于必填字段类型校验、辅助读取的精确键集及对应负例；不重开规范批次或已闭合项。后续复审轮次另行裁定。

报告仍须限定本机固定 NTFS、进程 kill、每格 $N=5$，不得外推断电或跨记录类结论。生产 L/T 保持 `unproven`，P135 保持阻断。ADR-065、GLM、P140 按实登记；最终归档、清单重算和 ⑨ 门禁是交付义务，不计为本轮缺陷。

RE-REVIEW: FINDINGS