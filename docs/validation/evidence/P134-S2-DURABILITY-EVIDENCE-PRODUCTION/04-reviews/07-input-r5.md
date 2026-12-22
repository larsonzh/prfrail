# P134 ⑦ r5 收窄复审输入包（Sol Max 深度档 · 2026-12-22）

- 性质：用户 2026-12-22 r4 后裁定方案 A′ 授权的第 4 次、最后一次额度例外收窄复审（OB-166；v1.98 新窗口第 4 例；§7.5 修订片义务维持挂账；不得作先例；Neon / ⑥ 不追加）。
- 收窄口径：只核 fix7 的 C1/H1 攻击面移除与 M1/M2/L1/L2 闭合；不重审全片、不重开 r1/r2/r3 已闭合项；输入 = fix7 diff + r4 发现 + 机械读数。
- 输入：
  - `07-r5.diff` = r4 暂存快照 → fix7 暂存树的 delta（12 文件，1,119 行 / 115,106 B；`07-r5.numstat.txt`）。
  - `07-r4-review-findings.md` = r4 结论原文。
  - `04-build-fix7/` 机械日志（rig/矩阵/verdict/归档/门禁/selftest/contracts）；`03-verify-r2-findings.md`、`05-pre-review-r3-findings.md` 预检结论。
  - 当前暂存 34 路径、无未暂存/未跟踪；HEAD = `7d626bf`（未 commit/push）。
- r4 发现清单：C1/H1 NOT CLOSED（以 2 HIGH 计）；新增 M1/M2（MEDIUM）、L1/L2（LOW）；r3 H2/M1–M4/LOW 已闭合。
- fix7 整改（方案 A′）：
  1. C1/H1：`New-P134Evidence.ps1` 删除 `-Replace` 与回滚重命名分支（含 `P134BoundDirectory` / `OpenForReplace` / `SetRename` / `SetDeleteDisposition` / 白名单函数 / `DELETE` 常量 / `SetFileInformationByHandle` P/Invoke）；仅支持干净 `-Out`、任何预存在目标（含空目录、识别出的 `...\05-evidence`、`04-reviews`、任意目录）在创建 staging/父目录之前拒绝；发布仅非覆盖 `Directory.Move`；staging 清理只删本次 GUID staging；单写者纪律文档化（归档更新 = 操作员显式删除或重命名旧目录后重跑）。
  2. M1：默认构建 fail-closed 测试按 build tag 分文件（`windows && !c6slot` / `!windows || !c6slot`），显式断言 unproven、无基于被测结果的 `t.Skip`；c6slot 对照仍覆盖。
  3. M2：`p134_volume_premise_windows_test.go` 新增独立 kernel32 卷探测 helper，非固定 NTFS 显式 `t.Skipf`（登记）；固定 NTFS 路径断言保留。
  4. L1：`Get-P134Verdict.ps1` 按声明清单逐件校验 `verifier/` 原始输出（stdout/stderr/exit；exit 行 `exitCode=0 rounds=<n> out=...`，`rounds` 对 premise `roundsPerCell`）；缺件/无关替代/exitCode!=0 负例。
  5. L2：`Read-P134JsonIntegerField` 默认范围收紧 Int32，超宽整数走结构化 `is out of range` 失败；rig 反例 `roundsPerCell=2147483648`。
  6. 新增静态校验 `archive-replace-surface-removed`（7 个删除面 token 全缺）与相应反例测试；rig 检查数由 73 → 70（删除 11 个旧 replace 用例、新增 8 个 fix7 用例）。
- 机械读数（当前）：
  - 双 shell `Test-P134Rig.ps1`：PS5.1 `checks=70 failures=0`（日志 02）；pwsh7 `checks=70 failures=0`（日志 03）；`01-rig-ps51.txt` 为首次运行，因 L1 fixture `rounds=` 误用 `premise rounds`（应为 `roundsPerCell`）失败 3 项，已修正（保留历史日志）。
  - 50 轮矩阵 `05-evidence-fix7`：`INVOKE-P134-MATRIX exitCode=0 rounds=5`；`P134 native matrix: verdict=proven rounds=50 cells=10 roundsPerCell=5 allowedSetOk=true decisionCellsMechanismOk=true gateOk=true corruption=0 orphanCompletion=0 prebuildReopenOk=true slotBytesUnchanged=true stateInspectConsistent=true journalChainOk=true counterexamples=0`；双 shell verdict PASS（日志 11/12）。
  - clean `-Out` 归档：显式重命名旧 `05-evidence`→`05-evidence-fix6-final`，`New-P134Evidence.ps1` 新建 `05-evidence`（309 文件，无 `replacedIdentity`）；双 shell verdict PASS（13/14/15）。
  - gofmt 空；`go build ./...`、`go vet`（默认 / c6slot / `p134native,c6slot`）、`GOOS=linux go vet`（默认 / c6slot）exit 0；定向测试默认/c6slot 双变体 PASS；`git diff --cached --check` exit 0。
  - 三作用域门禁 index/tree/ci `TOTAL_FAIL=0`；SELFTEST `PASS 849/849`；contracts `npm test` 4/4。
  - ③ 预检结论 `PASS WITH FINDINGS`（0 C/H/M，3 LOW 非阻断）；⑤ 预检结论 `PRE-REVIEW: PASS`（HIGH none，阻断 N）。
- 护栏：未改 `docs/CONTRACTS{,_EN}.md` / `docs/validation/s1-exit{,_EN}.md` / `schemas/` / fixtures（157）/ `tools/gates/**`；默认发布构建不启用 c6slot；`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅记录态追加 OB-166 行 + P134 r5 挂账行（+2 行/文件）；`docs/t027/REMAINING_SLICES{,_EN}.md` P134 段登记 r4 裁定/D-2/方案 A′（+5/-5/文件）；探针 0；未 commit/push。
- 请复审：逐项核对 r4 的 C1/H1/M1/M2/L1/L2 是否 CLOSED（file:line）；检查 `07-r5.diff` 是否引入新 Critical/High/Medium；核对护栏与机械读数一致性。
- 输出：发现清单（CRITICAL/HIGH/MEDIUM/LOW 分组，file:line + 失效场景）+ r4 逐项闭合表 + 护栏核对；末行为闭集结论行之一：`FINAL REVIEW: PASS` / `FINAL REVIEW: PASS WITH FIXES` / `FINAL REVIEW: PARTIAL` / `FINAL REVIEW: FINDINGS`。只读，不改文件。
