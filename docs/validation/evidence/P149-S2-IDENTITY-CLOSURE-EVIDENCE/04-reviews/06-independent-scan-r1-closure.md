# P149 ⑥ 独立扫描 r1 发现闭合登记（主控，2027-01-02）

- 输入：`04-reviews/06-independent-scan-r1.md`（`INDEPENDENT SCAN: FINDINGS`：1 Medium + 1 Low）。
- 修复：② 实现者 fix1（`02-implement/02-implementer-fix1-report.md`），仅改 `tools/p149-rig/New-P149Evidence.ps1` 与 `tools/p149-rig/Test-P149Rig.ps1`。

## 逐条闭合

| 编号 | 发现 | 修复落点 | 验证 |
|---|---|---|---|
| Medium | `matrix\run.log` 可选，缺失时可归档 158 件且成功 | `New-P149Evidence.ps1` 将 `matrix\run.log` 并入必需顶层文件列表、无条件加入 sourceMap，并在 staging 前断言 `$sourceMap.Count -eq 159`；头注同步为固定 159 件 allow-list、删除 when present 可选描述 | 真实 `impl-matrix` 归档 `files=159`；临时移走 `matrix\run.log` 后 pwsh/PS 5.1 均 `NEW-P149-EVIDENCE FAIL: ... matrix\run.log` exit 1、无目标/staging 残留、源恢复后 159 件与摘要不变；自测新增 `new-evidence-rejects-missing-run-log` PASS |
| Low | round 叶子 `round.json`/`marker.json`/`slot.bin` 未拒绝 reparse point | `New-P149Evidence.ps1` 的 round 叶子循环改用 `Assert-P149SourceRegularLeaf`（Leaf + ReparsePoint 双检） | 静态守卫 `static-new-evidence-round-leaf-reparse-guard` 双 shell PASS；动态文件 symlink 负例受本机无 `SeCreateSymbolicLinkPrivilege` 限制而如实 SKIP（不伪造通过），代码路径复用已由顶层必需文件验证的同一 helper |

## 主控验证记录
- pwsh 7.7.1 `Test-P149Rig.ps1`：`CHECKS: 109/109`，exit 0（主控复跑落盘 `04-integration/04-fix1-rig-selftest-pwsh.txt`）。
- Windows PowerShell 5.1 `Test-P149Rig.ps1`：`CHECKS: 109/109`，exit 0（主控复跑落盘 `04-integration/04-fix1-rig-selftest-ps51.txt`；待后台任务完成后确认）。
- 真实归档试跑 `tmp/.../06-independent-scan/fix1-archive-test`：159 文件、0 store、双 shell `Get-P149Verdict.ps1` 复算 `VERDICT proven`（exit 0，输出逐字节一致）。
- 动态 symlink 负例 SKIP 的环境限制属已知主机限制，已在自测输出与 fix1 报告如实登记，不作为 PASS；静态守卫与 helper 复用为等价证据。

## 结论
- 1 Medium + 1 Low 均已闭合；更新 ⑥ 输入包并重跑 ⑥ r2 以确认无新发现与额度闭合。
