# P134 ⑦ r3 终审复审结论（Sol Max 深度档 · 2026-12-21，M 档 1+2 额度最后一次）

- 输入：`07-input-r3.md`、`07-r3.diff`（31 路径）、`07-r3.numstat.txt`
- 结论：`FINAL REVIEW: FINDINGS`（1 Critical + 2 High + 4 Medium + 1 Low；r2 的 8 项中 3 项 NOT CLOSED）
- 额度状态：M 档 1+2 已用尽（r1 终审 + r2 复审 + r3 复审）；按切片停止条件 ⑤ 停在 ⑩ 汇报点，等待用户裁定。
- 未 commit/push；HEAD = origin/main = `7d626bf`；暂存 31 路径，无未暂存/未跟踪。

## CRITICAL

- **C1：`-Replace` 未验证目标确实是证据包。** `tools/p134-rig/New-P134Evidence.ps1:235` 目录识别仅检查路径中是否有切片名。若误把同一切片下的 `04-reviews` 指为 `-Out`，也会通过检查，随后 `:470` 递归删除。文件身份相等只能证明目录没换，不能证明它是可替换的证据包。

## HIGH

- **H1：替换和回滚仍未绑定已核验的目录对象。** `New-P134Evidence.ps1:451` 核验备份后关闭句柄，删除时只看 `$backupVerified` 和路径是否存在。若另一个进程在此期间换走备份，脚本会递归删除后来占据该路径的目录。回滚分支 `:459` 也按路径恢复，并吞掉恢复失败。
- **H2：必需矩阵文件可跳过复算对账。** `Get-P134Verdict.ps1:67` JSON 读取不拒绝合法 JSON `null`；cut 校验 `:1505` 遇空值直接跳过，plan、reconcile、verdict 同样如此。其余证据有效时，缺失这些文档内容仍可得到 `PASS`。

## MEDIUM

- **M1：marker 路径未真正要求绝对。** `Get-P134Verdict.ps1:1066` 先用 `IsPathRooted`，再用 `GetFullPath` 补全。Windows 的 `D:relative` 属于 drive-relative，也会通过前者；若补全后卷根和槽路径后缀吻合，会被当作原始绝对路径接受。
- **M2：C1 把无法探测的根误当作可探测父目录。** `internal/adapters/p134_volume_premise_windows.go:101` 在任何 `Stat` 错误后都上溯。例如无法解析的 junction 位于固定 NTFS 父目录下，条件③可误判为真。带 `c6slot` 且②为真时，生产装配可越过 C1，到 `internal/console/runtime_agent.go:342` 领取探针配额后才因路径问题失败。默认发布不受此路径影响。
- **M3：文件身份比较可丢失 FILETIME 精度。** `Get-P134Verdict.ps1:489` 整数校验接受整数值 `double`，随后 `:532` 转成 `int64`。超过 2^53 的两个不同 FILETIME 若以浮点形式读入，可能被舍入成同一个值，使前后身份比较假绿。
- **M4：原生快照的摘要与身份不是从同一文件句柄采集。** `internal/adapters/agent_runner_native_p134_windows_test.go:611` 分别按路径读取元数据、字节和身份。若文件在读取字节与读取身份之间被替换，快照可把旧文件的摘要归给新文件，不能证明两项来自同一对象。

## LOW

- `New-P134Evidence.ps1:24` 头注释仍称已存在的空 `-Out` 可通过预检；实际代码 `:400` 已在无 `-Replace` 时一律早拒。

## r2 闭合表

| # | 状态 | 证据 |
|---|---|---|
| 1 | NOT CLOSED | 已检查真实路径和祖先，但 `New-P134Evidence.ps1:404` 替换资格仍只认路径名，见 C1。 |
| 2 | CLOSED | 无 `-Replace` 分支 `:483` 使用非覆盖 `Directory.Move`，不会删除并发出现的目标。H1 是显式替换分支的问题。 |
| 3 | CLOSED | 原生比较 `:1251` 和验证器 `:1226` 都纳入文件索引；同名、同字节、同创建时间但索引不同会被拒。M3、M4 是另外的采集与解析缺口。 |
| 4 | NOT CLOSED | 不同盘符会拒绝（`Get-P134Verdict.ps1:1068`），但仍不能保证 marker 记录的是原始绝对路径，见 M1。 |
| 5 | NOT CLOSED | 生产入口 `runtime_agent.go:220` 已传 `RunRoot`，但探测失败仍可能借父目录通过，见 M2。 |
| 6 | CLOSED | Wait 分类 `agent_runner_native_p134_windows_test.go:792` 拒绝无有效退出状态或非预期等待错误；输出缓冲 `:1115` 只在 Wait 返回后读取。 |
| 7 | CLOSED | 严格布尔读取 `Get-P134Verdict.ps1:103` 拒绝字符串 `"false"`，round、cut `:1515`、journal `:1379` 均接入。 |
| 8 | CLOSED | 槽断言 `runtime_agent_e2e_test.go:645` 检查目录专属文件名、精确长度、R 的 canonical JSONL 载荷，以及 C 保持未提交。 |

## 护栏与验证（r3 复核）

- 暂存 diff 31 路径；契约双语文件、准则 v1.99、门表、schemas、fixtures、`tools/gates/**` 均无改动；P134 双语台账均为进行中。
- 证据接线仅 `windows && c6slot` 为 R/C 提供证明，不外推到 launch/terminal；默认 Windows 仍 fail-closed，发布构建 CI 未启用 `c6slot`。
- 索引门禁 `07-r3-gate-index.txt`：G4a 31 路径全部通过（`.go` 无 BOM，`.ps1`/`.md` 有 BOM，均 LF；无暂存 `.json`）；`TOTAL_FAIL=0`。
- 默认/c6slot adapters/console 测试通过；`Test-P134Rig.ps1` 双 shell 各 54/54；原生矩阵 50/50；`TestP134VerdictVerifierPin` 通过（`04-build-fix5/64-pin-test-after-patch.txt`）。
- 已知限制：本机无 gcc，`go test -race` 无运行证据。

FINAL REVIEW: FINDINGS
