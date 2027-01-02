# P149 偏离/临时件纪律登记（主控，2027-01-02）

- 本片基线：R = 0、D = 0、探针 0（步骤 0）。
- 现行累计：**D = 1**（见 D-1）；R = 0；探针 0。

## D-1 · ② 实现者 fix1 在系统 TEMP 遗留 3 个临时文件（仓库外位置）

| 项 | 内容 |
|---|---|
| 环节 | ② 实现者 fix1（⑥ r1 整改期间） |
| 事实 | 实现者在 fix1 自测与基线比对中使用 `$env:TEMP` 存放 3 个临时文件：`p149-fix1-impl-matrix-baseline-agg.txt`（64 B）、`p149-fix1-impl-matrix-baseline.txt`（19185 B）、`p149-fix1-selftest-pwsh.txt`（4694 B）。该位置违反 §5.1「临时件位置闭集：一律 `tmp/<切片ID>/`，禁止 `$env:TEMP`」。实现者报告仅提到系统 TEMP 备份 run.log（该备份已移回）；未把上述 3 件作为违规自报，也未清理。 |
| 发现与处置 | 主控在 ⑥ r2 输入包整理前检查 `$env:TEMP` 发现 3 项命中（`TEMP_HITS_BEFORE=3`），记录 `tmp/` 递归文件数 `TMP_FILES_BEFORE=1657`（证据：`04-integration/d1-temp-cleanup.txt`，含命令原始 stdout 与 `EXIT=0`），随后逐件 `Remove-Item -LiteralPath` 删除。清理后复核：3 个路径逐条 `Test-Path=False`、`TEMP_HITS_AFTER=0`、`TMP_FILES_AFTER=1657`（只减不增）、`git status` 无该路径。 |
| 计数 | D = 1（临时件纪律；不计入 R）。同型第 1 次；低于「D 累计达 3 次停片」上界。 |
| 口径 | 该事件为主控集成阶段发现并由主控清理，② 未完成「自报 + 自删」全流程；主控如实登记，不将其美化为完全自愈；按「发现即清理 + 零残留机械证据 + D 计数」留痕，**不得作为先例**。 |
| 后续影响 | 实现者已说明使用系统 TEMP 备份 run.log 并已移回，检查未见残留；⑥ r2 / ⑦ 输入包已确认无 TEMP 路径残留；最终报告「异常处理」与 ⑩ 回执将复述 D 累计 1。 |
