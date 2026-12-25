RE-REVIEW: FINDINGS

## 一、复审范围
P139 ⑦ r5，1+4 预算的最终读。仅在 `prfrail` 只读复核 fix6、固定批次和既有回归项；未改工作区文件、未写 Git、未访问 `sessbridge`，未跑长套件。

## 二、逐项闭合结论
- **R4-1：原类型缺口闭合。** [Go 严格解码](internal/adapters/agent_runner_native_p139_windows_test.go#L501)拒绝 `null` 和错误类型；T 轮的 `headerPayloadLen:null` 使 T 和总裁决均为 `unresolved`，仍计 50 轮、损坏 0。[PowerShell](tools/p139-rig/Get-P139Verdict.ps1#L1238)拒绝非字符串或 `null` 的 `recordedAt`，整数、布尔、数组、对象及可选错误字段也有类型检查。[八个新负例](tools/p139-rig/Test-P139Rig.ps1#L1034)断言退出 `1` 和具体诊断，[正例](tools/p139-rig/Test-P139Rig.ps1#L535)断言退出 `0` 和 `VERDICT proven`。双宿主 `88/88` 来自 [fix6 回执](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix6.md#L13)，本轮未重跑完整 PS 自测。
- **R4-2：闭合。** [父进程 marker](internal/adapters/agent_runner_native_p139_windows_test.go#L1502)和[冻结校验 round](internal/adapters/agent_runner_native_p139_windows_test.go#L3746)均先校验精确键集，再做类型解码。未发现 P139 测试侧证据 JSON 仍直接解码为结构体。
- **固定批次：未见回退。** 本轮用 PS5.1 复算归档、用 pwsh 复算源矩阵，均退出 `0`、`VERDICT proven`，与[归档日志](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/fix6-evidence-verdict-ps51.txt#L1)一致：50 轮，L/T 各 25/25，A/B/C 全真，门为真，journal 50/50，损坏和孤儿均为 0。源与归档路径及 SHA-256 **157/157** 一致；[冻结载荷](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix6-evidence/premise.json#L28)为 L **632 B**、T **2312 B**，各类 20/20 个载荷尾部吻合。
- **既有回归与边界：未见回退。** Go state、degrade、precheck 三项重跑通过（11.005 秒），包括坏轮与损坏优先级断言。[H-1-A](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling.md#L3)生产及受保护路径零差异。旧变量已移除，改用 [`Convert`](tools/p139-rig/Test-P139Rig.ps1#L513) 的命名保留；四份脚本在指定的两条 PSScriptAnalyzer 规则下均为 0 告警。

## 三、新发现清单
**Medium+：1 项（Medium）。**

**R5-1｜PowerShell 漏拒空的 `reopen.state`。** `""` 通过[字符串检查](tools/p139-rig/Get-P139Verdict.ps1#L1262)，随后被[空值短路](tools/p139-rig/Get-P139Verdict.ps1#L1432)跳过与原始槽状态的比较。内存探针确认：原始状态为 `absent` 时，空字符串不报错，非空错误值会报错。[Go 则直接比较状态](internal/adapters/agent_runner_native_p139_windows_test.go#L2099)。因此其余证据一致时，PS 仍可给出 `proven`，Go 会判结构无效。该差异不影响已核对的 fix6 批次。

## 四、结论摘要
**暂缓 ⑧a 定稿。** ⑦ 的 1+4 预算已用完；后续若获裁定，只需收口 `reopen.state` 的比较并补空字符串负例，不重跑固定批次。

报告仍须限定本机固定 NTFS、进程 kill、每格 $N=5$，不得外推断电或跨记录类；生产 L/T 保持 `unproven`，P135 保持阻断，ADR-065、GLM、P140 按实登记。最终归档、`MANIFEST` / `SHA256SUMS` 重算及 ⑨ 门禁是交付义务，不计为本轮缺陷。

RE-REVIEW: FINDINGS