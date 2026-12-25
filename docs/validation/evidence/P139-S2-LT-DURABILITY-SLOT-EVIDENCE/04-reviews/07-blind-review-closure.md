# 盲审 Medium 关闭记录（归档批次错位）

- 发现：`07-blind-review.md` Medium —— `integration-evidence` 与最新批次 `integration-matrix2` 不一致（来自旧 `integration-matrix`）。
- 处置（主控确定性闭环，未改任何盲审评语；盲审只抽 1 次，不另开轮）：
  1. 删除 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/integration-matrix`（旧批次）与旧 `integration-evidence`。
  2. 以 `integration-matrix2`（fix2 后 50 轮规范批次）重跑 `tools/p139-rig/New-P139Evidence.ps1` → `tmp/.../integration-evidence`：`NEW-P139-EVIDENCE OK files=157 bytes=155289`。
  3. 逐文件 SHA-256 复核：`ARCHIVE_FILES=157 MATCH=157`（相对路径 157/157 一致，排除 `store/`）。
  4. 归档副本双 shell 复算：PS 5.1 / pwsh 均 `exit 0`，`L/T 25/25 A/B/C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven`，`GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`，`VERDICT proven`。
- 读数归档：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/new-evidence.txt`、`archived-verdict-ps51.txt`、`archived-verdict-pwsh.txt`（最终证据包将在 ⑨ 重新以新矩阵批次归档并重建 MANIFEST/SHA）。
