# P149 ② 实现者修复任务（fix3：New-P149Evidence 非覆盖发布瞬态重试）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` · 日期 2027-01-02
- 工作区：`D:\LZProjects\prfrail`
- 前置：⑦ r1 发现已由 fix2 闭合（见 `02-implementer-fix2-report.md`）。主控在 fix2 复核中观测到 `tools/p149-rig/New-P149Evidence.ps1` 的 `[System.IO.Directory]::Move($staging, $targetFull)` 在高频文件创建/清理抖动下会偶发 `Access to the path '<staging>' is denied`（瞬态），导致归档失败：
  - PS 5.1 完整自测首跑：`CHECKS: 111/115`（`new-evidence-archives-positive-fixture` 因上述瞬态失败，连带 3 项断言失败）；立即重跑：`CHECKS: 115/115`；
  - 压力循环（连续归档后立即删除目标目录，10 次）：6/10 失败；不删除目标的 10 次循环：10/10 通过；
  - 同一压力循环下，把单次 `Directory.Move` 换成「每次先确认目标不存在、最多 10 次、间隔 150ms」的调试副本：10/10 通过。
- 任务：仅加固 `tools/p149-rig/New-P149Evidence.ps1` 的非覆盖发布步骤。要求：
  1. 保留现有全部前置校验、159 件 allow-list、staging 卫生检查、双向大小/SHA-256 校验、成功后才置 `$createdStaging = $false`、失败清理 staging、`NEW-P149-EVIDENCE OK/FAIL` 输出格式与退出码。
  2. 将单次 `[System.IO.Directory]::Move($staging, $targetFull)` 改为有界重试（最多 10 次尝试，间隔 150ms；每次尝试前重新确认 `$targetFull` 不存在，若不存在性被破坏立即抛出并发覆盖拒绝，不得覆盖目标；全部失败时抛出最后一次异常；不得改变非覆盖语义）。
  3. 失败路径不得留下 staging 或目标目录；不得使用 `$env:TEMP`；不得写仓库外路径。
  4. PS 5.1 与 pwsh 7.7.1 双兼容；UTF-8 with BOM + LF；注释/消息全英文；不得引入内联 `$(if (...))`。
  5. 不改其他实现文件（`Get-P149Verdict.ps1`、`Test-P149Rig.ps1`、`Invoke-P149Matrix.ps1`、Go native 测试零改动）；不改既有报告/日志/证据矩阵；不 commit/push。
- 必须实跑并留档：
  - `powershell.exe -NoProfile -ExecutionPolicy Bypass -File tools\p149-rig\Test-P149Rig.ps1` → `CHECKS: 115/115`，exit 0；
  - `pwsh -NoProfile -File tools\p149-rig\Test-P149Rig.ps1` → `CHECKS: 115/115`，exit 0；
  - 压力循环至少 10 次（每次归档后立即删除目标，目标在 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 内）→ 10/10 通过；
  - 编码/解析：BOM+LF、0 解析错误、行数/字节数；
  - 保存原始日志到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-*.txt`（`.txt` 无 BOM + LF；如命令输出为 CRLF 自行归一）。
- 写入报告：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix3-report.md`（BOM+LF），包含改动 diff 摘要、行数/字节、四条实跑结果、未解决项、末行 `IMPLEMENT: DONE`。
