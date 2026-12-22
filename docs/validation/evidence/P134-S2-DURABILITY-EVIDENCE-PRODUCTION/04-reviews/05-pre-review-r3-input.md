# P134 ⑤ r3 预检输入包（V4 Pro 1 读 · 核 HIGH 面移除完整性 · 2026-12-22）

- 性质：r4 后用户裁定方案 A′ 的 ⑤ 预检 1 读（不占 Copilot 预算）；只核 fix7 的 C1/H1 HIGH 攻击面移除完整性与是否引入新 HIGH。
- 背景：r4 结论（`FINAL REVIEW: FINDINGS`）：r3 C1/H1 NOT CLOSED（以 2 HIGH 计）+ 2 MEDIUM（M1/M2）+ 2 LOW（L1/L2）。用户 2026-12-22 裁定方案 A′：fix7 删除 `New-P134Evidence.ps1` 的 `-Replace` 与回滚重命名分支 + M/L 修复。
- 输入：`07-r5.diff`（12 文件 / 1,119 行）、`07-r4-review-findings.md`、`07-r5.numstat.txt`、当前暂存工作树关键文件：
  - `tools/p134-rig/New-P134Evidence.ps1`
  - `tools/p134-rig/Get-P134Verdict.ps1`
  - `tools/p134-rig/Test-P134Rig.ps1`
  - Go 测试分档文件（M1）与卷探测测试（M2）
- 复核要点：
  1. C1/H1 面整体移除：代码/静态断言/反例测试是否足以证明 `-Replace` 与回滚重命名分支不再存在，任何预存在 `-Out` 是否无法被覆盖/删除/重命名；是否存在残留可攻击路径或新 HIGH（如 staging 清理、临时目录、身份检查遗漏）。
  2. 单写者纪律文档化是否清晰；clean `-Out` 更新流程是否可操作。
  3. M1/M2/L1/L2 修复是否完备、是否引入新 HIGH（仅核 HIGH 面，不重审全片）。
  4. 机械读数一致性（双 shell rig 70/70、矩阵 50 轮 proven、verdict 双 shell PASS、clean archive PASS、门禁 `TOTAL_FAIL=0`、selftest 849/849、contracts 4/4）。
- 输出：HIGH 面移除完整性结论 + 新 HIGH 清单（如无写 none）+ 是否阻断 r5（Y/N）；只读，不改文件。
