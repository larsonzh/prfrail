# P134 ③ r2 复验输入包（fix7 实派复验 · prfrail-tester / DeepSeek V4.1 Flash · 2026-12-22）

- 性质：r4 后用户裁定方案 A′ 的 ③ 实派复验（不占 Copilot 预算）；对象 = fix7 去面 + M/L 修复 diff。
- 背景：r4 返回 `FINAL REVIEW: FINDINGS`（r3 C1/H1 未闭合以 2 High 计；新增 2 Medium + 2 Low）。用户 2026-12-22 裁定方案 A′：fix7 删除 `New-P134Evidence.ps1` 的 `-Replace` 与回滚重命名分支 + M1/M2/L1/L2 修复；③⑤ 预检后进入 ⑦ r5 收窄复审（OB-166）。
- 输入：
  - `07-r5.diff`（r4 暂存树 → fix7 暂存树；12 文件 / 1,119 行 / 115,106 B；`07-r5.numstat.txt`）。
  - `07-r4-review-findings.md`（r4 结论原文）。
  - `07-r4.diff`（r4 输入参考）。
  - 当前暂存工作树（HEAD = `7d626bf`；34 路径；未 commit/push）。
- 复验要点：
  1. C1/H1 攻击面移除：确认 `New-P134Evidence.ps1` 无 `-Replace` 参数与预检、无 `P134BoundDirectory` / rename / delete-on-close / 回滚分支；任何预存在 `-Out`（含空目录、识别出的 P134 证据目录、04-reviews）均早拒且目标字节不变；无 staging/backup 残留；单写者纪律文档化；新增静态与反例测试覆盖。
  2. M1：默认构建 fail-closed 测试按 build tag 分文件（`windows && !c6slot` / `!windows || !c6slot`）并显式断言 unproven，无基于被测结果的 `t.Skip`；c6slot 侧行为仍由对应文件覆盖。
  3. M2：卷探测测试不依赖 `t.TempDir()` 恰在固定 NTFS；非固定 NTFS 显式 `t.Skipf`（说明中登记）；固定 NTFS 路径上仍断言 premise P 为真。
  4. L1：`Get-P134Verdict.ps1` 按声明清单逐件校验 `verifier/` 原始输出（`invoke-matrix.stdout.txt` / `stderr.txt` / `exit.txt`，exit 行 `rounds=` 按 `roundsPerCell` 校验），无关文件替代/缺失/篡改负例拒绝。
  5. L2：超宽整数（如 `roundsPerCell=2147483648`）给结构化越界失败，非未处理 cast 异常。
  6. 无回归：fix7 未引入新 Critical/High/Medium；未改 CONTRACTS / s1-exit / schemas / fixtures（157）/ `tools/gates/**`；默认发布构建不启用 c6slot；编码 BOM+LF 规则保持。
- 机械读数（当前日志在 `04-build-fix7/`）：
  - 双 shell `Test-P134Rig.ps1`：PS5.1 `checks=70 failures=0`（`02-rig-ps51.txt`），pwsh 7 `checks=70 failures=0`（`03-rig-pwsh.txt`）；首次 PS5.1 日志 `01-rig-ps51.txt` 的 3 项失败为 L1 测试夹具 `rounds=` 误用 `premise rounds`（应为 `roundsPerCell`）所致，已修正并双 shell 通过。
  - 50 轮矩阵重跑 `05-evidence-fix7`：`INVOKE-P134-MATRIX exitCode=0 rounds=5`，`P134 native matrix: verdict=proven rounds=50 cells=10 roundsPerCell=5 allowedSetOk=true decisionCellsMechanismOk=true gateOk=true corruption=0 orphanCompletion=0 prebuildReopenOk=true slotBytesUnchanged=true journalChainOk=true counterexamples=0`；双 shell `Get-P134Verdict` PASS（`10`–`12` 日志）。
  - 归档 clean `-Out` 流程：操作员显式重命名旧 `05-evidence` → `05-evidence-fix6-final`，`New-P134Evidence.ps1` 新建 `05-evidence`（309 文件，无 `replacedIdentity`）；双 shell 复算 PASS（`13`–`15` 日志）。
  - gofmt 空；`go build ./...`、`go vet`（默认 / `c6slot` / `p134native,c6slot`）、`GOOS=linux go vet`（默认 / `c6slot`）均 exit 0；定向测试双变体 PASS。
  - 三作用域门禁（index/tree/ci）`TOTAL_FAIL=0`；SELFTEST `PASS 849/849`；contracts `npm test` 4/4。
- 输出：findings（CRITICAL/HIGH/MEDIUM/LOW，附 file:line 与失效场景）+ r4 各项闭合/未闭合建议 + 结论行（`PASS` / `PASS WITH FINDINGS` / `FINDINGS` 等自由文本亦可，但须明确是否阻断 r5）。只读，不改文件。
