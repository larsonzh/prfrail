# P134 S2-DURABILITY-EVIDENCE-PRODUCTION 证据包 MANIFEST

- 切片：P134；日期：2026-12-21/22；性质：实现/验证类（含用户执行 UNCOVERED 腿）。
- 证据根：`docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`；配套报告：`docs/validation/p134-s2-durability-evidence-production.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。
- 归档载荷：存档条目清单如下（不含 `MANIFEST.md` 与 `SHA256SUMS.txt`）。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 11682 | 起跑消息（逐字落盘） |
| `00-step0/gate-ci.txt` | 5201 | 步骤 0 基线读数 |
| `00-step0/gate-index.txt` | 4030 | 步骤 0 基线读数 |
| `00-step0/gate-tree.txt` | 4033 | 步骤 0 基线读数 |
| `00-step0/selftest.txt` | 82878 | 步骤 0 基线读数 |
| `00-step0/step0-baseline.md` | 603 | 步骤 0 基线读数 |
| `01-plan/01-proposal-r1.md` | 12081 | ① 实现方案书 |
| `02-stop1/02-stop1-candidates.md` | 8380 | 停点 1 候选 / 用户裁定转录 |
| `02-stop1/02-stop1-ruling.md` | 2240 | 停点 1 候选 / 用户裁定转录 |
| `03-preimpl/c6slot-pretest.txt` | 58 | c6slot 预跑环境自证 |
| `03-verify/my-get-verdict.ps5.txt` | 6307 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-get-verdict.pwsh.txt` | 6307 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-go-vet-c6slot-windows.txt` | 11 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-gofmt.txt` | 11 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-rerun-get-verdict.txt` | 6318 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-rerun-matrix.txt` | 9161 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-test-c6slot-adapters-focused.txt` | 540 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-test-c6slot-console-focused.txt` | 68 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-test-default-adapters-focused.txt` | 2330 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-test-default-console-focused.txt` | 68 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-test-rig.ps5.txt` | 568 | ③ 事实核对原始读数（筛选） |
| `03-verify/my-test-rig.pwsh.txt` | 568 | ③ 事实核对原始读数（筛选） |
| `04-reviews/03-verify-r2-findings.md` | 9899 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/03-verify-r2-input.md` | 3754 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/03-verify-r3-findings.md` | 8743 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/03-verify-r3-input.md` | 3596 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-input-r1.md` | 5083 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-input-r2.md` | 2192 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-pre-review-r3-findings.md` | 4514 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-pre-review-r3-input.md` | 1675 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-pre-review-r4-findings.md` | 3582 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-pre-review-r4-input.md` | 1685 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-r1.numstat.txt` | 1324 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/05-r2.numstat.txt` | 1325 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/06-input-r1.md` | 2613 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/06-input-r2.md` | 2631 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/06-r2.numstat.txt` | 1512 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-blind-input.md` | 1598 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-input-r1.md` | 5976 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-input-r2.md` | 4554 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-input-r3.md` | 7634 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-input-r4.md` | 11236 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-input-r5.md` | 4964 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r2.numstat.txt` | 1571 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r3-review-findings.md` | 5146 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r3.numstat.txt` | 1829 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r4-review-findings.md` | 6506 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r4.diff` | 174321 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r4.numstat.txt` | 1088 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r5-review-findings.md` | 4665 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r5.diff` | 115106 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/07-r5.numstat.txt` | 611 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/08-fix8.diff` | 14070 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/08-fix8.numstat.txt` | 119 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/08-glm-batch1-findings.md` | 2679 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/08-glm-batch1-input.md` | 3258 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/09-documenter-input-final.md` | 11375 | 审查输入 / 结论 / 差量记录 |
| `04-reviews/findings-index.md` | 5783 | 发现去向索引 |
| `04-reviews/review-chain-index.md` | 5919 | 派单链与审查索引 |
| `05-evidence/journal.jsonl` | 31575 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/matrix/cut.json` | 29565 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/matrix/plan.json` | 11493 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/matrix/reconcile.json` | 13801 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/matrix/verdict.json` | 1952 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/premise.json` | 1574 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r001/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r001/marker.json` | 271 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r001/root/completions/completion.p134-r001.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r001/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r001/root/requests/request.p134-r001.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r001/round.json` | 4145 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r002/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r002/marker.json` | 271 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r002/root/completions/completion.p134-r002.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r002/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r002/root/requests/request.p134-r002.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r002/round.json` | 4146 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r003/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r003/marker.json` | 271 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r003/root/completions/completion.p134-r003.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r003/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r003/root/requests/request.p134-r003.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r003/round.json` | 4146 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r004/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r004/marker.json` | 271 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r004/root/completions/completion.p134-r004.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r004/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r004/root/requests/request.p134-r004.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r004/round.json` | 4146 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r005/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r005/marker.json` | 271 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r005/root/completions/completion.p134-r005.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r005/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r005/root/requests/request.p134-r005.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r005/round.json` | 4146 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r006/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r006/marker.json` | 286 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r006/root/completions/completion.p134-r006.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r006/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r006/root/requests/request.p134-r006.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r006/round.json` | 4170 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r007/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r007/marker.json` | 286 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r007/root/completions/completion.p134-r007.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r007/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r007/root/requests/request.p134-r007.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r007/round.json` | 4170 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r008/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r008/marker.json` | 286 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r008/root/completions/completion.p134-r008.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r008/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r008/root/requests/request.p134-r008.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r008/round.json` | 4170 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r009/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r009/marker.json` | 286 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r009/root/completions/completion.p134-r009.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r009/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r009/root/requests/request.p134-r009.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r009/round.json` | 4170 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r010/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r010/marker.json` | 286 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r010/root/completions/completion.p134-r010.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r010/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r010/root/requests/request.p134-r010.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r010/round.json` | 4170 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r011/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r011/marker.json` | 309 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r011/root/completions/completion.p134-r011.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r011/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r011/root/requests/request.p134-r011.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r011/round.json` | 4202 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r012/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r012/marker.json` | 309 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r012/root/completions/completion.p134-r012.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r012/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r012/root/requests/request.p134-r012.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r012/round.json` | 4201 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r013/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r013/marker.json` | 309 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r013/root/completions/completion.p134-r013.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r013/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r013/root/requests/request.p134-r013.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r013/round.json` | 4202 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r014/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r014/marker.json` | 308 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r014/root/completions/completion.p134-r014.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r014/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r014/root/requests/request.p134-r014.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r014/round.json` | 4200 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r015/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r015/marker.json` | 309 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r015/root/completions/completion.p134-r015.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r015/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r015/root/requests/request.p134-r015.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r015/round.json` | 4202 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r016/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r016/marker.json` | 332 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r016/root/completions/completion.p134-r016.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r016/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r016/root/requests/request.p134-r016.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r016/round.json` | 4329 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r017/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r017/marker.json` | 334 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r017/root/completions/completion.p134-r017.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r017/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r017/root/requests/request.p134-r017.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r017/round.json` | 4331 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r018/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r018/marker.json` | 334 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r018/root/completions/completion.p134-r018.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r018/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r018/root/requests/request.p134-r018.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r018/round.json` | 4331 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r019/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r019/marker.json` | 334 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r019/root/completions/completion.p134-r019.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r019/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r019/root/requests/request.p134-r019.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r019/round.json` | 4331 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r020/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r020/marker.json` | 334 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r020/root/completions/completion.p134-r020.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r020/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r020/root/requests/request.p134-r020.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r020/round.json` | 4331 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r021/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r021/marker.json` | 354 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r021/root/completions/completion.p134-r021.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r021/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r021/root/requests/request.p134-r021.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r021/round.json` | 4355 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r022/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r022/marker.json` | 354 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r022/root/completions/completion.p134-r022.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r022/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r022/root/requests/request.p134-r022.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r022/round.json` | 4353 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r023/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r023/marker.json` | 354 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r023/root/completions/completion.p134-r023.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r023/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r023/root/requests/request.p134-r023.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r023/round.json` | 4355 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r024/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r024/marker.json` | 354 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r024/root/completions/completion.p134-r024.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r024/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r024/root/requests/request.p134-r024.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r024/round.json` | 4354 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r025/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r025/marker.json` | 354 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r025/root/completions/completion.p134-r025.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r025/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r025/root/requests/request.p134-r025.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r025/round.json` | 4355 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r026/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r026/marker.json` | 277 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r026/root/completions/completion.p134-r026.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r026/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r026/root/requests/request.p134-r026.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r026/round.json` | 4253 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r027/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r027/marker.json` | 277 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r027/root/completions/completion.p134-r027.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r027/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r027/root/requests/request.p134-r027.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r027/round.json` | 4253 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r028/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r028/marker.json` | 277 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r028/root/completions/completion.p134-r028.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r028/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r028/root/requests/request.p134-r028.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r028/round.json` | 4255 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r029/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r029/marker.json` | 277 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r029/root/completions/completion.p134-r029.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r029/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r029/root/requests/request.p134-r029.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r029/round.json` | 4255 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r030/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r030/marker.json` | 277 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r030/root/completions/completion.p134-r030.jsonl` | 16 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r030/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r030/root/requests/request.p134-r030.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r030/round.json` | 4257 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r031/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r031/marker.json` | 292 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r031/root/completions/completion.p134-r031.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r031/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r031/root/requests/request.p134-r031.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r031/round.json` | 4274 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r032/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r032/marker.json` | 291 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r032/root/completions/completion.p134-r032.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r032/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r032/root/requests/request.p134-r032.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r032/round.json` | 4278 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r033/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r033/marker.json` | 292 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r033/root/completions/completion.p134-r033.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r033/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r033/root/requests/request.p134-r033.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r033/round.json` | 4275 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r034/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r034/marker.json` | 292 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r034/root/completions/completion.p134-r034.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r034/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r034/root/requests/request.p134-r034.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r034/round.json` | 4275 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r035/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r035/marker.json` | 292 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r035/root/completions/completion.p134-r035.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r035/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r035/root/requests/request.p134-r035.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r035/round.json` | 4275 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r036/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r036/marker.json` | 315 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r036/root/completions/completion.p134-r036.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r036/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r036/root/requests/request.p134-r036.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r036/round.json` | 4309 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r037/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r037/marker.json` | 315 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r037/root/completions/completion.p134-r037.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r037/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r037/root/requests/request.p134-r037.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r037/round.json` | 4307 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r038/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r038/marker.json` | 314 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r038/root/completions/completion.p134-r038.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r038/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r038/root/requests/request.p134-r038.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r038/round.json` | 4305 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r039/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r039/marker.json` | 315 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r039/root/completions/completion.p134-r039.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r039/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r039/root/requests/request.p134-r039.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r039/round.json` | 4307 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r040/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r040/marker.json` | 315 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r040/root/completions/completion.p134-r040.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r040/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r040/root/requests/request.p134-r040.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r040/round.json` | 4306 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r041/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r041/marker.json` | 340 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r041/root/completions/completion.p134-r041.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r041/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r041/root/requests/request.p134-r041.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r041/round.json` | 4424 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r042/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r042/marker.json` | 340 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r042/root/completions/completion.p134-r042.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r042/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r042/root/requests/request.p134-r042.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r042/round.json` | 4426 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r043/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r043/marker.json` | 339 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r043/root/completions/completion.p134-r043.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r043/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r043/root/requests/request.p134-r043.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r043/round.json` | 4427 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r044/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r044/marker.json` | 340 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r044/root/completions/completion.p134-r044.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r044/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r044/root/requests/request.p134-r044.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r044/round.json` | 4424 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r045/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r045/marker.json` | 340 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r045/root/completions/completion.p134-r045.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r045/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r045/root/requests/request.p134-r045.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r045/round.json` | 4424 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r046/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r046/marker.json` | 360 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r046/root/completions/completion.p134-r046.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r046/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r046/root/requests/request.p134-r046.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r046/round.json` | 4448 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r047/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r047/marker.json` | 360 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r047/root/completions/completion.p134-r047.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r047/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r047/root/requests/request.p134-r047.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r047/round.json` | 4445 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r048/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r048/marker.json` | 360 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r048/root/completions/completion.p134-r048.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r048/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r048/root/requests/request.p134-r048.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r048/round.json` | 4448 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r049/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r049/marker.json` | 360 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r049/root/completions/completion.p134-r049.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r049/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r049/root/requests/request.p134-r049.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r049/round.json` | 4447 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r050/helper-output.txt` | 41 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r050/marker.json` | 359 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r050/root/completions/completion.p134-r050.jsonl` | 794 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r050/root/prebuild-set.jsonl` | 248 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r050/root/requests/request.p134-r050.jsonl` | 1107 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/rounds/r050/round.json` | 4446 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/verifier/invoke-matrix.exit.txt` | 106 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/verifier/invoke-matrix.stderr.txt` | 0 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-evidence/verifier/invoke-matrix.stdout.txt` | 9151 | 耐久证据（fix8 最终 50 轮矩阵） |
| `05-gates/final/contracts-npm-test.txt` | 512 | final npm contracts test (4/4 pass, fixtureCount 157 assertion) |
| `05-gates/final/gate-ci.txt` | 5209 | final gate run scope=ci (TOTAL_FAIL=0) |
| `05-gates/final/gate-index.txt` | 6483 | final gate run scope=index (TOTAL_FAIL=0) |
| `05-gates/final/gate-tree.txt` | 6486 | final gate run scope=tree (TOTAL_FAIL=0) |
| `05-gates/final/gates-flake-rerun-1.txt` | 188 | DR-6 known flake isolated rerun 1 (PASS) |
| `05-gates/final/gates-flake-rerun-2.txt` | 188 | DR-6 known flake isolated rerun 2 (PASS) |
| `05-gates/final/gates-flake-rerun-3.txt` | 188 | DR-6 known flake isolated rerun 3 (PASS) |
| `05-gates/final/git-diff-cached-check-non-evidence.txt` | 0 | git diff --cached --check non-evidence paths (exit 0, empty) |
| `05-gates/final/git-diff-cached-check.txt` | 29327 | git diff --cached --check whole staged set (exit 2, raw historical evidence whitespace only) |
| `05-gates/final/go-build.txt` | 0 | go build ./... output (empty, exit 0) |
| `05-gates/final/go-test-c6slot-rerun.txt` | 1272 | full go test -tags c6slot ./... rerun (exit 0) |
| `05-gates/final/go-test-c6slot.txt` | 1414 | full go test -tags c6slot ./... first run (exit 1, DR-6 known flake only) |
| `05-gates/final/go-test-default.txt` | 1273 | full go test ./... default (exit 0) |
| `05-gates/final/go-vet-c6slot.txt` | 0 | go vet -tags c6slot output (empty, exit 0) |
| `05-gates/final/go-vet-default.txt` | 0 | go vet default output (empty, exit 0) |
| `05-gates/final/go-vet-linux-c6slot.txt` | 0 | GOOS=linux go vet -tags c6slot output (empty, exit 0) |
| `05-gates/final/go-vet-linux-default.txt` | 0 | GOOS=linux go vet default output (empty, exit 0) |
| `05-gates/final/go-vet-p134native-c6slot.txt` | 0 | go vet -tags p134native,c6slot output (empty, exit 0) |
| `05-gates/final/gofmt.txt` | 0 | gofmt -l internal cmd output (empty) |
| `05-gates/final/local-validation.txt` | 2655 | final local validation summary |
| `05-gates/final/old-phrasing-grep.txt` | 307 | final old-phrasing grep result |
| `05-gates/final/selftest.txt` | 83298 | gate selftest output (PASS 849/849) |
| `05-gates/final/targeted-c6slot-adapters.txt` | 1811 | targeted c6slot adapters tests (8 PASS) |
| `05-gates/final/targeted-default-adapters.txt` | 219 | targeted default adapters test (PASS) |
| `05-gates/final/targeted-native-adapters.txt` | 241 | targeted p134native,c6slot adapters tests (2 PASS) |
| `05-gates/fix6/100-console-default-final.txt` | 58 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/100-failed-default-full-contended-timeout.txt` | 6137 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/100-test-default-adapters-final.txt` | 75 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/101-console-c6slot-final.txt` | 58 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/101-test-c6slot-adapters-final.txt` | 75 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/102-contracts-npm-test.txt` | 514 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/103-git-diff-cached-check.txt` | 0 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/104-pin-final.txt` | 58 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/107-readings-summary.md` | 2414 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/108-system-temp-leftovers-before-cleanup.txt` | 1223 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/109-system-temp-leftovers-after-cleanup.txt` | 234 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/40-gofmt-build-vet.txt` | 228 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/41-tagged-vet-and-pin.txt` | 324 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/80-matrix-rerun-ps51.txt` | 9279 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/81-verdict-fix6b-ps51.txt` | 6302 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/82-verdict-fix6b-pwsh.txt` | 6302 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/98-rig-final-ps51.txt` | 3384 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix6/99-rig-final-pwsh.txt` | 3384 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/01-rig-ps51.txt` | 4175 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/02-rig-ps51.txt` | 3174 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/03-rig-pwsh.txt` | 3174 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/10-matrix-fix7.txt` | 9277 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/11-verdict-fix7-ps51.txt` | 6301 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/12-verdict-fix7-pwsh.txt` | 6301 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/13-archive-fix7.txt` | 196 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/14-verdict-archive-ps51.txt` | 6296 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/15-verdict-archive-pwsh.txt` | 6296 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/20-gate-index.txt` | 4944 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/21-gate-tree.txt` | 4948 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/22-gate-ci.txt` | 5209 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/23-selftest.txt` | 83298 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix7/24-contracts-npm-test.txt` | 513 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/01-parse-bom-lf.txt` | 199 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/02-tokens.txt` | 15 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/03-guard-quick.txt` | 161 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/04-selftest-ps51.txt` | 3467 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/10-rig-ps51.txt` | 3467 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/11-rig-pwsh.txt` | 3467 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/12-guard-pwsh.txt` | 343 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/20-matrix-fix8.txt` | 9277 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/21-verdict-fix8-ps51.txt` | 6301 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/22-verdict-fix8-pwsh.txt` | 6301 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/23-archive-fix8.txt` | 196 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/24-verdict-archive-ps51.txt` | 6296 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/25-verdict-archive-pwsh.txt` | 6296 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/30-gate-index.txt` | 5179 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/31-gate-tree.txt` | 5183 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/32-gate-ci.txt` | 5209 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/33-selftest.txt` | 83298 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/fix8/34-contracts-npm-test.txt` | 512 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/09-r4-final-gate-index.txt` | 4944 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/10-selftest-final.txt` | 83298 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/11-r4-final-gate-tree.txt` | 4948 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/12-r4-final-gate-ci.txt` | 5209 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/go-build.txt` | 0 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/go-test-all.txt` | 1272 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/go-vet-linux-c6slot.txt` | 0 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/go-vet-linux.txt` | 0 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/go-vet.txt` | 0 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/gofmt.txt` | 0 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/npm-contracts.txt` | 512 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `05-gates/gates/selftest.txt` | 82878 | 验证日志（fix8/fix7/fix6/④ 精选） |
| `06-dispatch-receipts/01-proposal-r1.json` | 473 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-fix1.json` | 430 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-fix2.json` | 394 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-fix3.json` | 441 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-fix4.json` | 424 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-fix5.json` | 539 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-fix6.json` | 445 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-fix8.json` | 355 | 派单回执（六字段） |
| `06-dispatch-receipts/02-implement-r1.json` | 354 | 派单回执（六字段） |
| `06-dispatch-receipts/03-verify-r1.json` | 401 | 派单回执（六字段） |
| `06-dispatch-receipts/03-verify-r2.json` | 400 | 派单回执（六字段） |
| `06-dispatch-receipts/03-verify-r3.json` | 425 | 派单回执（六字段） |
| `06-dispatch-receipts/05-pre-review-r1.json` | 379 | 派单回执（六字段） |
| `06-dispatch-receipts/05-pre-review-r2.json` | 297 | 派单回执（六字段） |
| `06-dispatch-receipts/05-pre-review-r3.json` | 342 | 派单回执（六字段） |
| `06-dispatch-receipts/05-pre-review-r4.json` | 331 | 派单回执（六字段） |
| `06-dispatch-receipts/06-independent-scan-r1.json` | 350 | 派单回执（六字段） |
| `06-dispatch-receipts/06-independent-scan-r2.json` | 331 | 派单回执（六字段） |
| `06-dispatch-receipts/07-blind-review.json` | 306 | 派单回执（六字段） |
| `06-dispatch-receipts/07-final-review-r1-sol.json` | 275 | 派单回执（六字段） |
| `06-dispatch-receipts/07-final-review-r2-sol.json` | 304 | 派单回执（六字段） |
| `06-dispatch-receipts/07-final-review-r3-sol.json` | 339 | 派单回执（六字段） |
| `06-dispatch-receipts/07-final-review-r4-sol.json` | 355 | 派单回执（六字段） |
| `06-dispatch-receipts/07-final-review-r5-sol.json` | 424 | 派单回执（六字段） |
| `06-dispatch-receipts/08-documenter.json` | 363 | 派单回执（六字段） |
| `06-dispatch-receipts/08-glm-batch1.json` | 305 | 派单回执（六字段） |
| `08-ruling/00-v114-status-before-restore.txt` | 31 | 停点裁定登记 / v114 违规与恢复证据 |
| `08-ruling/00-v114-violation-before-restore.diff` | 4122 | 停点裁定登记 / v114 违规与恢复证据 |
| `08-ruling/01-v114-blob-after-restore.txt` | 82 | 停点裁定登记 / v114 违规与恢复证据 |
| `08-ruling/01-v114-diff-after-restore.txt` | 0 | 停点裁定登记 / v114 违规与恢复证据 |
| `08-ruling/01-v114-status-after-restore.txt` | 1756 | 停点裁定登记 / v114 违规与恢复证据 |
| `08-ruling/02-stop-ruling-notes.md` | 4224 | 停点裁定登记 / v114 违规与恢复证据 |
| `freedom-list.md` | 11256 | 执行自由度清单与行使记录 |
| `input-list.md` | 3372 | 只读输入清单 |
