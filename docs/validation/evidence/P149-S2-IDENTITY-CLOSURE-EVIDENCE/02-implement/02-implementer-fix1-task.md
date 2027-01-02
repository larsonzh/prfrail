# P149 ② 实现者修复任务包（fix1；对应 ⑥ r1 发现）

工作区 `D:\LZProjects\prfrail`，日期 2027-01-02。角色：② prfrail-implementer（DeepSeek V4.1 Flash (deepseek)）。不得 commit/push；不得修改生产代码 / CONTRACTS / 准则 / 门表 / schemas / fixtures / `tools/gates/**` / P134·P136·P139 rig 或冻结证据；仅可修改 `tools/p149-rig/New-P149Evidence.ps1` 与 `tools/p149-rig/Test-P149Rig.ps1`，并写修复报告到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix1-report.md`。不得改动其它实现文件（若确有必要先停报说明）。

## 输入
- `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/06-independent-scan-r1.md`（⑥ r1：1 Medium + 1 Low）
- `tools/p149-rig/New-P149Evidence.ps1` 与 `Test-P149Rig.ps1` 当前原文
- `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md` 的 §C.3 / §D.8 / §N A-8（归档 159 件规范载荷，含 `matrix/run.log`；路径安全）
- `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-task.md`

## 必须修复（逐条闭合 ⑥ r1）
1. **Medium：`matrix\run.log` 必须为必需项且归档数必须钉住 159**
   - `New-P149Evidence.ps1`：把 `matrix\run.log` 加入必需顶层文件列表（缺失即失败），删除「when present」式可选逻辑与条件加入 sourceMap 的分支；更新头部注释（明确 run.log 必需，归档 allow-list 固定 159 文件 = premise + journal + 2 payload + matrix 5 件 + 50×3 rounds）。
   - 在构造 `$sourceMap` 后（进入 staging 前）断言 `$sourceMap.Count -eq 159`，失败即抛明确错误（消息写明期望 159 与实际数）；保留 staged 文件数必须等于 sourceMap.Count 的双向校验。
   - 任何缺失 `matrix\run.log` 的源必须 exit 1 且不得创建目标目录/残留 staging。
2. **Low：轮次叶子逐项拒绝 reparse point**
   - `New-P149Evidence.ps1` 在检查每轮 `round.json` / `marker.json` / `slot.bin` 时，改用现有 `Assert-P149SourceRegularLeaf`（它同时校验 Leaf 与 reparse point），不得只 `Test-Path -PathType Leaf`。保留 rounds 目录本身的 reparse 拒绝。
3. **自测补强（`Test-P149Rig.ps1`）**
   - 新增负例：缺少 `matrix\run.log` 时 `New-P149Evidence.ps1` 必须失败、无目标目录；用临时移走/恢复合成夹具 `matrix\run.log` 的方式实现，`try/finally` 保证恢复。
   - 新增 leaf reparse 负例：先在自测临时工作区探测当前主机能否创建文件符号链接；若可创建，则在合成夹具某轮（如 `launch-identity-slot-created-1\slot.bin`）临时替换为指向有效文件的符号链接，断言归档失败且目标不存在，然后恢复原文件；若当前主机无权限创建符号链接（预计本机如此），不得伪造跳过为通过——可只保留条件执行，并新增一条**静态检查**确认 `New-P149Evidence.ps1` 的 round 叶子循环确实调用了 `Assert-P149SourceRegularLeaf`（对脚本文本做可读的 regex 断言即可），自测总检查数如实变化并报告。
   - 保持现有 107 条检查全部通过；新检查纳入 `CHECKS: n/n`。
4. **验证与报告**
   - 用 pwsh 7.7.1 与 Windows PowerShell 5.1 各跑 `Test-P149Rig.ps1`，报告 `CHECKS: n/n` 与退出码；
   - 用新 `New-P149Evidence.ps1` 对真实 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/impl-matrix` 归档到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-independent-scan/fix1-archive-test`（新目录），断言 `files=159`、无 store、归档后可被 `Get-P149Verdict.ps1` 双 shell 验证为 proven；
   - 对同一源临时移走 `matrix\run.log` 验证缺失时 exit 1（请用复制/临时改名并在 finally 恢复，确保恢复后源目录仍为 159 规范文件与原始摘要；不得永久改动 impl-matrix 任何文件）；
   - 报告编码/行尾/行数/脚本解析（PS5.1+pwsh）与 `gofmt` 无需跑；报告改动 diff 摘要。

编码硬规则：`.ps1` UTF-8 with BOM + LF；注释、帮助、输出全英文；PS 5.1 与 pwsh 7.7 双兼容（禁内联 `$(if...)` 形式）；不新增任何文件到仓库（报告在 tmp）。

返回格式：修复文件清单与行数、逐条闭合证据、实际命令与输出、未解决项（无则写「无」）。
