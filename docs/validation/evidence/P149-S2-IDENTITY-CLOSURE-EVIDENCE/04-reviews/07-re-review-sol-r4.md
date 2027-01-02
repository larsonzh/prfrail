**P149 ⑦ 独立复审 r4｜2027-01-02｜1+4 第 4 读**

**新增 Medium+ 发现**
无。

**闭合核验**
- **r3 Medium 已闭合。** [判决器](tools/p149-rig/Get-P149Verdict.ps1#L669)在夹具缺失或不可解析时，仍先检查槽头、载荷结构及记录绑定，再用[包外固定基线](tools/p149-rig/Get-P149Verdict.ps1#L66)校验已提交载荷：`launch-identity` 为 390 B、SHA-256 `80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10`；`terminal-closure` 为 519 B、SHA-256 `a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca`。长度或摘要不符即以 `corruption=true` 返回，并计入[逐类和全局损坏数](tools/p149-rig/Get-P149Verdict.ps1#L1878)。两项均相符才清除损坏标记。正常路径仍要求夹具原件逐字节及摘要一致。
- **三项双 shell 组合断言均通过。** [自测源码](tools/p149-rig/Test-P149Rig.ps1#L1617)断言：缺夹具加合法槽不计 `corruption`；缺夹具加同长度、格式合法但被改写的 `recordHash`，指定槽因固定摘要不符计入 `corruption`；不可解析夹具加合法槽仍属输入不足、不计 `corruption`。三项在两端均断言退出码 `1`、输出 `VERDICT: FAIL (n failures)`，且无 `VERDICT unresolved`，与[退出分支](tools/p149-rig/Get-P149Verdict.ps1#L2428)一致。[PS 5.1 日志](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r4/07-raw-gates/fix5-rig-ps51.txt#L90)和 [pwsh 日志](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r4/07-raw-gates/fix5-rig-pwsh.txt#L90)均记录三项 `PASS`、`CHECKS: 121/121`；[外层自测退出码](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r4/07-raw-gates/fix5-rig-exitcodes.txt#L1)两端均为 `0`。动态符号链接用例两端均为 `SKIP`，不涉及本轮闭合。

**范围与原始读数**
- [双 shell 矩阵复算](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r4/07-raw-gates/fix5-matrix-recompute.txt#L1)均退出 `0`，与[现场判决](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix/matrix/verdict.json#L34)一致：`VERDICT proven`，两类各 25/25，50 条 journal 绑定，`corruption=0`、`orphans=0`、`premiseSatisfied=true`。这仅是该前提下的证据级结论。
- 对照 [r3](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r3/07-impl.diff#L1) 与 [r4 实现快照](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r4/07-impl.diff#L1)，fix5 可见变更限于判决器和自测脚本。[编码及解析读数](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r4/07-raw-gates/fix5-encoding-parse.txt#L1)分别为 2447、1946 行，均为 BOM + LF，两端解析错误均为 0。[Go 测试](internal/adapters/agent_runner_native_p149_windows_test.go#L541)仍为 5324 行，严格 JSON 入口保留；[矩阵驱动](tools/p149-rig/Invoke-P149Matrix.ps1#L205)的独占写入和[归档器](tools/p149-rig/New-P149Evidence.ps1#L318)的非覆盖发布均未见回退。所附 diff 未见生产、契约、门表或矩阵改动；本轮未独立重算未改文件或矩阵的前后哈希。

本轮仅做只读核验；未创建、修改或删除文件，未执行命令、测试、构建、commit 或 push。

RE-REVIEW: PASS
