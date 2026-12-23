# P136 ⑦ 收窄复审 r3（independent-reviewer · GPT-6.2 Sol (copilot) Max 深度档）

**H1、H3、M1 仍未闭合；其余 6 项闭合。**

| r2 项 | 判定 | 依据 |
|---|---|---|
| H1 归档护栏 | **NOT CLOSED** | 归档器已核退出码，但只数轮目录、只查 verdict 文件是否存在。保留 50 个目录却缺一轮记录或 marker，甚至 verdict 为空，仍可发布。本次归档通过复算，不等于发布前护栏能拒绝残缺树。 |
| H3 反例分类 | **NOT CLOSED** | PowerShell 复算器已过滤无效轮、并阻止有校验失败的输入输出 `disproven`；但 Go 聚合器仍未按 `roundVerdict` 过滤。失败轮若携带机制证据且越集或损坏，仍可计入反例，并在测试报错前写出 verdict。 |
| H4 语义负夹具 | **CLOSED** | 夹具使用等长无效值，同步重算记录与载荷摘要、快照和读取序列；尺寸及其余对账保持一致，双 shell 负测命中生产解码的 `invalid digest binding`。 |
| H5 ADR 登记 | **CLOSED** | 中英两版均已登记 ADR-063：授权 1 次、实际 3 次，越界 2 次，不追认、不转记 Sol 复审。 |
| M1 逐轮绑定 | **NOT CLOSED** | stdout 已拒绝重复和未知轮次行。但 PID 校验仅验正数和唯一，未与 marker 或退出记录中的 PID 比对；负测同时破坏了 marker 摘要，不能证明 PID 已绑定。 |
| M2 未链接载荷 | **CLOSED** | 复算器读取归档 `.tmp` 实际字节数，与已按类核定的 payloadBytes 比对；截短负测通过。 |
| M4 不收敛留证 | **CLOSED** | 失败返回路径保留 `inventoryReads`；具名负测日志确认从失败轮回读到四次读取及 `converged=false`。 |
| M5 `%TEMP%` 残留 | **CLOSED** | 清理核验记录当前 `%TEMP%` 直属 P136 命名条目为 0，不据此追认历史写入从未发生。 |
| 新 Medium：`claimScope` | **CLOSED** | 50 轮归档 verdict 已明确：链接前不可见、链接后可见各为每类 5/5，L/T 合计各 10/10，仅作可见性观察。 |

**新发现**
- **Low，`claimScope`**：轮数入口允许大于 5，但生成器写死 5/5、10/10；其他合法轮数会产生错误范围文字；不影响本次 50 轮，无需补轮。

已有双 shell 自测各 43 项通过，归档复算均为 50 轮、`unresolved`。全量 c6slot 日志记录 P133 超时，不能以定向通过代替全量绿。本轮未执行命令、未修改文件、未独立复算哈希。

结论：r3 仍有 Medium+ 未闭合，按裁决 2 停报；50 轮证据只支持 `unresolved`，A7 区分力未建立，不能升级 L/T 耐久等级或解锁 P135。

RE-REVIEW: FINDINGS
