**P149 ⑦ 独立复审 r3（2027-01-02，1+4 第 3 读）**

**新发现**
MEDIUM | [Get-P149Verdict.ps1:667](tools/p149-rig/Get-P149Verdict.ps1#L667) | [r3 任务第 2 项](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r3/07-re-review-r3-task.md#L14)：「合法已提交槽不因缺夹具被计为 corruption，但内在损坏仍判 corruption；」 | 缺失或不可解析夹具时，仅跳过依赖夹具原件的逐字节比较；仍用脚本内包外固定长度、SHA-256 和记录绑定校验已提交槽。补双 shell 组合断言：夹具不可用时，合法槽不计 `corruption`，摘要不符的槽仍计 `corruption`，两者均保持输入不足的退出语义。

静态反例：夹具缺失时，已提交槽的 `recordHash` 若变成另一条格式合法的哈希，其余字段和长度不变，分类器只检查哈希格式，随后在载荷 SHA-256 校验前返回 `dispatched-unknown`。后续[逐轮形状校验](tools/p149-rig/Get-P149Verdict.ps1#L1903)也因夹具不可用而跳过；但[固定摘要](tools/p149-rig/Get-P149Verdict.ps1#L67)仍足以独立判定槽已损坏。整体仍退出 1，不会误放行为 `proven`，但漏报了可证实的 `corruption`。这是源码路径推导，未运行复现。

**闭合核验**
- **r2 Medium：闭合。** [Go 对象入口](internal/adapters/agent_runner_native_p149_windows_test.go#L541)只剥一个 UTF-8 BOM；根形状预检只识别 `0x20/0x09/0x0A/0x0D`，其余原始字节未经裁剪即交给 `evidence.Canonicalize` 和 `json.Unmarshal`。严格路径未见残留 `bytes.TrimSpace`。[单元用例](internal/adapters/agent_runner_native_p149_windows_test.go#L3551)覆盖合法空白、BOM、重复键及 `0x0B` 前后缀；[premise](internal/adapters/agent_runner_native_p149_windows_test.go#L4260)和 [round](internal/adapters/agent_runner_native_p149_windows_test.go#L4289)端到端负例均断言拒绝。
- **r2 Low：原例闭合，完整判据未闭合。** [缺失及解析失败分支](tools/p149-rig/Get-P149Verdict.ps1#L1069)都置 `P149InputIncomplete`；[输出分支](tools/p149-rig/Get-P149Verdict.ps1#L2407)报 `VERDICT: FAIL (n failures)` 并退出 1。双 shell 已断言仅缺夹具时不报 `VERDICT unresolved`、不把合法槽计为损坏；未见不可解析夹具或缺夹具与坏槽组合的双 shell 断言。坏 magic、非法长度和不可解析槽载荷仍在早退前拒绝，固定摘要不符则漏检，见上。

**范围与原始读数**
- r2/r3 实现快照的行数变化仅在 Go 测试（5231→5324）、PS 复算器（2370→2426）和 PS 自测（1784→1825）。[驱动](tools/p149-rig/Invoke-P149Matrix.ps1#L205)仍独占写日志并核验矩阵产物；[归档](tools/p149-rig/New-P149Evidence.ps1#L318)仍为最多 10 次、间隔 150 ms 的非覆盖发布。包内 diff 未见生产、契约、门表或矩阵改动；未独立重算这两脚本或矩阵的逐字节同一性。
- [编码与解析](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r3/07-raw-gates/fix4-encoding-parse.txt)记录与变更清单一致：Go 无 BOM、两份修改的 PS 脚本有 BOM，均为 LF，双 shell 解析错误为 0。[格式、构建与 vet](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r3/07-raw-gates/fix4-gofmt-build-vet.txt)退出码均为 0；[Go 聚焦日志](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r3/07-raw-gates/fix4-go-test.txt)四项通过。PS 5.1 与 pwsh 原始自测均 `117/117`、退出 0；动态文件符号链接用例两端均 `SKIP`。
- `fix2-matrix` 现场有 50 个轮目录。[原始双 shell 复算](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r3/07-raw-gates/fix4-matrix-recompute.txt)均退出 0，并与现场 verdict 一致：`VERDICT proven`、每类 25/25、50 条 journal 绑定、0 corruption、0 orphan。新发现不否定这批完整输入的读数，也不扩大其证据范围。

本轮仅只读核验；未修改、创建或删除文件，未执行命令、测试、构建、commit 或 push。

RE-REVIEW: FINDINGS
