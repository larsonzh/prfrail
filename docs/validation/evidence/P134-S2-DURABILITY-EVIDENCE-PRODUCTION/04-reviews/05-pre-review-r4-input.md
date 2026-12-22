# P134 ⑤ r4 预检输入包（V4 Pro 1 读 · fix8 三项复核 · 2026-12-22）

- 性质：r5 后用户裁定方案 C′+ 的 ⑤ 预检 1 读（不占 Copilot 预算）；只核 fix8 的 M1/M2/L1 是否闭合、是否引入新 Critical/High/Medium；不重审全片、不重开 r1–r5 已闭合项。
- 背景：⑦ r5 `FINAL REVIEW: FINDINGS`：C1/H1/M1/M2/L1/L2 全 CLOSED，新增 2 MEDIUM + 1 LOW（见 `07-r5-review-findings.md`）。用户裁定不追加 ⑦；② 临时升 V4 Pro（ADR-061）执行 fix8，③⑤ 复核。
- 输入：`08-fix8.diff`（3 脚本，+131/−19）、`07-r5-review-findings.md`、当前 `tools/p134-rig/{New-P134Evidence,Get-P134Verdict,Test-P134Rig}.ps1`、`04-build-fix8/` 日志。
- 复核要点：
  1. M1：`$args` / `UnboundArguments` 前置守卫是否真能拒绝任何开关且先于任何路径解析/文件系统变更；全新目标 `-Replace`/未知开关反例是否足以区分「被拒绝」与「被忽略」；静态令牌扫是否覆盖旧删除面零残留。
  2. M2：递归扫描是否覆盖 `$work` 全树（含识别目录父级 staging）且不跟随 reparse point；嵌套 staging 反例是否有效。
  3. L1：stdout/exit 读取 try/catch 是否给出结构化摘要而非未处理异常；独占锁反例是否覆盖两处读取。
  4. 是否引入新 Critical/High/Medium；机械读数（双 shell rig 75/75、矩阵 50 轮 proven、双 shell verdict PASS、clean archive PASS）是否一致。
- 输出：M1/M2/L1 闭合表 + findings（C/H/M/L，如无写 none）+ 是否阻断收尾（Y/N）+ 末行 `PRE-REVIEW: PASS` / `PRE-REVIEW: PASS WITH NOTES` / `PRE-REVIEW: FINDINGS`。只读，不改文件。
