# P136 ⑦ 收窄复审 r2（independent-reviewer · GPT-6.2 Sol (copilot) Max 深度档）

按 ⑦ r1 原文顺序复审。⑤、⑥ 复核件未落盘，按要求采用 ③ r3、④-local 与实现。未执行命令、修改文件或独立重算哈希。

| r1 项 | 判定 | 依据 |
|---|---|---|
| H1 停机护栏 | **NOT CLOSED** | Go 停机分支已阻断下一轮，逃逸/超时/损坏 marker 负测通过；但 `Invoke-P136Matrix.ps1:144` 失败也会写出 `verifier/`，`New-P136Evidence.ps1:425` 只检查顶层项是否存在，不核验成功退出或完整停机证据，仍可把阻断后的残缺树发布为正常归档。 |
| H2 A7 区分力 | **CLOSED** | 归档 verdict 明列 `ok=false`、`established=false`；链接前后差异只列为可见性观察，机器判定仍为 `unresolved`。 |
| H3 `disproven` 分类 | **NOT CLOSED** | `Get-P136Verdict.ps1:1378` 拒绝机制声明，却仍在 `:2007` 计入耐久反例；与越集或损坏同现时仍会先输出 `disproven` 再退出失败；无效轮未排除在反例计算外。 |
| H4 生产解码 | **NOT CLOSED** | 生产解码与绑定校验已接入、负测断言了具体拒因；但负夹具（`Test-P136Rig.ps1:1092`）缩短 `authorizationHash`，同时触发 `Get-P136Verdict.ps1:1423` 的逐类尺寸校验，未做到其余对账均通过、只由生产语义拒绝。 |
| H5 盲审额度 | **NOT CLOSED** | 裁决 2 已明确授权 1 次、越界 2 次，不追认、不转记，回执保留；但 ③ r3 仍列 ADR-063 与报告登记为待办，未见落盘。 |
| M1 逐轮绑定 | **NOT CLOSED** | plan 三字段已对账；但 `childPid` 只核正数与去重、未与 marker 或退出证据绑定；stdout 只取每轮首个匹配、未拒绝重复或多余轮次行。 |
| M2 载荷前提 | **NOT CLOSED** | 前提已列每格 5 轮、R/L/T 为 1091/629/2300 B；但磁盘长度核对只覆盖已发布目标，未链接轮的归档 `.tmp` 只核文件名、未核实际字节数。 |
| M3 后代 reparse | **CLOSED** | 归档器复制前扫描源树；自测原始日志确认内部 junction、根别名均被拒且目标未改变。 |
| M4 四读稳定对 | **NOT CLOSED** | Go 四读已实现、未收敛轮会失败；但失败分支在写入 `inventoryReads` 前返回，丢失最需留证的读序列；`reads=5` 负测只验证越界拒绝、不验证未收敛留证。 |
| M5 临时夹具 | **NOT CLOSED** | 夹具与 codec 清单已迁入本片 tmp、重跑日志确认清理；但 ③ r2 记录的旧 `%TEMP%` 写入未见历史清理核验。 |
| L1 MANIFEST 措辞 | **CLOSED** | MANIFEST 已改为「L/T 可见性矩阵与 unproven 负验证」。 |

**新发现（Medium，关联 H2/M2）**：生成器与归档 `claimScope` 把 10/10 写成每类读数；实际每类各 5 轮，L/T 合计才是 10/10。应更正范围文字，不补轮。

结论：仍有阻断项未闭合；重跑 50 轮只支持 `unresolved`，不支持 L/T 耐久升级或 P135 解锁。

RE-REVIEW: FINDINGS
