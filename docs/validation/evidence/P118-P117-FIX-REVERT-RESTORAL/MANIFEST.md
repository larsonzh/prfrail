# P118 `P117-FIX-REVERT-RESTORAL` 证据包 MANIFEST

- 切片：P118；日期：2026-12-09 至 2026-12-10；性质：revert 零差异修复 + 第四次提升验收。
- 证据根：`docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/`；配套报告：`docs/validation/p117-fix-revert-restoral.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`）。

## 1 关键结论

- 第四次提升 **双绿**：`ok=true`、`guardExit=0`、`passFound=true`、`skipFound=false`；Leg S 与 Leg N 均 `applyExit=0` / `revertExit=0` / `revertOk=true` / `diff=restoral: zero-difference` / `explicitMismatches=0`；`residue=[]`。
- 根因（① 定案）：基线快照含 **seal 前陈旧继承（ID）ACE**（不可复现），旧判定用完整 SDDL ⇒ 必然判红；修法 = 判定改为「存在性 + DACL 存在性对等 + 显式 DACL（含 `P` / `D:`）」，完整 SDDL 差异降级 `rawDiffLines`。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 4438 | 步骤 0 简报（锚点、失败事实、根因候选、停止条件） |
| `01-fix-design.md` | 37209 | ① 方案书 + §11 停点后执行记录 + §12 硬上限终止 + §13 裁定/⑦ 终审/runner 设计 |
| `freedom-list.md` | 2229 | 执行自由度清单 |
| `input-list.md` | 2528 | 步骤 0 输入清单与关键事实摘录 |
| `run-elevated.ps1` | 13505 | 第四次提升 runner（guard 腿 + Leg S + Leg N，273 行） |
| `nonElevated-revert.txt` | 120 | 非提升运行 revert 的提升门拒绝证据（exit 1） |
| `nonElevated-runner.txt` | 95 | 非提升运行 runner 的提升门拒绝证据（exit 2） |
| `elevated-summary.json` | 1103 | 第四次提升终态：ok=true / guardExit=0 / Leg S,N 双零差异 / 残留 0 |
| `elevated-guard-test.txt` | 149 | guard 腿原文（--- PASS: TestP116AclRehearsalWindows，无 SKIP） |
| `leg-S-apply.txt` | 130 | Leg S（sealed）apply 输出 |
| `leg-S-revert.txt` | 102 | Leg S（sealed）revert 输出 |
| `leg-S-sddl.txt` | 15385 | Leg S SDDL 四相位 dump + PHASE D 逐槽对照（O-1/O-2） |
| `leg-N-apply.txt` | 130 | Leg N（未 seal）apply 输出 |
| `leg-N-revert.txt` | 102 | Leg N（未 seal）revert 输出 |
| `leg-N-sddl.txt` | 18230 | Leg N SDDL 四相位 dump + PHASE D 逐槽对照（控制腿） |
| `04-reviews/05-prereview-r1.md` | 8725 | ⑤ 预审第 1 读回执（V4 Pro，ACCEPT） |
| `04-reviews/05-prereview-r2.md` | 3768 | ⑤ 预审第 2 读回执（V4 Pro，ACCEPT） |
| `04-reviews/06-scan-r1.md` | 3620 | ⑥ 独立扫描第 1 读回执（MAI，1 High + 1 Medium + 2 Low） |
| `04-reviews/06-scan-r2.md` | 2762 | ⑥ 独立扫描第 2 读回执（MAI，F-1 未闭合） |
| `04-reviews/06-scan-r3.md` | 2211 | ⑥ 独立扫描第 3 读回执（MAI，空串短路未闭合） |
| `04-reviews/06-scan-r4-narrowed.md` | 1923 | ⑥ 收窄追加读回执（MAI +1，纯空白 Medium） |
| `04-reviews/07-final-r1.md` | 8010 | ⑦ 终审第 1 读回执（Codex，ACCEPT） |
| `04-reviews/07-final-r2.md` | 313 | ⑦ 终审第 2 读回执（Codex，ACCEPT） |
