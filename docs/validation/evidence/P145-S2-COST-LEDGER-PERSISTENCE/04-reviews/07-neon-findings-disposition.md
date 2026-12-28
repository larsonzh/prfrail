# P145 ⑦ Neon 交叉审查发现处置（XR-01–XR-04）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；上游：`04-reviews/07-cross-review-neon.md`（`CROSS-REVIEW: FINDINGS`）。
- 处置角色：② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`（fix7 后已按 ADR-071 回退 Flash；回执 `06-dispatch-receipts/02-fix8.json`）+ 主控证据刷新。

| 发现 | 级别 | 处置 | 证据 |
|---|---|---|---|
| XR-01 4 处 P145 测试将 `Path()`（canonical）与未规范化的 `t.TempDir()` 派生路径字面比较，`windows-latest` 8.3 `RUNNER~1` 下必红；8.3 测试叶名守卫不足 | Medium | **已闭合**：T1 与 console 两处预期路径经 `filepath.EvalSymlinks` 规范化；Windows 8.3 测试改用叶名跳过守卫 + `EvalSymlinks` 预期 + 基名断言；新增短祖先场景 `TestP145DurablePathWindowsShortAncestorSharesCanonicalLock`（本机实跑 PASS，overlay 旧字面比较确定性红）；未改生产语义与冻结件。 | `internal/tickets/durable_cost_ledger_path_test.go`、`internal/tickets/durable_cost_ledger_path_windows_test.go`、`internal/console/p145_cost_ledger_sink_wiring_test.go`；`fix8-final-state.md`；`test-p145-verbose.txt`（PASS 41 / SKIP 4 / FAIL 0） |
| XR-02 Windows canonical helper 每次重建 LazyProc、无 `.Find()`、缓冲无上限 | Low | **已闭合**：包级 `LazyProc` + `.Find()` fail-closed + 65536 UTF-16 单元有界扩容；前缀归一不变。 | `internal/tickets/durable_cost_ledger_open_windows.go`；Windows 8.3 两用例实跑 PASS；`test-all.txt` 15 ok / 0 FAIL |
| XR-03 `final-untracked.txt` 记 `final-untracked-diff.txt` 陈旧哈希；4 文件头注残 `before ⑦ r2` | Low | **已闭合**：`gen-final-evidence.js` 将 `final-untracked.txt` 移至最后生成（先写 1/3/4/5 步），头注统一为 `pre-⑧a snapshot; refreshed at ⑧b`；本轮已重算，⑧b 定稿再次重算。 | `docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-untracked.txt`（重算后 `final-untracked-diff.txt` 哈希与磁盘/MANIFEST 一致）；`final-diff.txt` / `index-state.txt` / `hash-baseline-check.txt` 头注 |
| XR-04 DEV_PLAN 双语 P145 行待裁定；verbose 未含 console；skips/CI 说明 | Info | **待 ⑧a/⑨/⑧b 收口**：⑧b 更新 DEV_PLAN 与台账状态/完成记录；本轮 `test-p145-verbose.txt` 已纳入 `./internal/console`（2 条接线用例 PASS）；skips 与 Linux-only 说明将写入报告对与最终日志。 | `summary.md`、`test-p145-verbose.txt`；⑧a 报告对将如实记载 |

- 说明：Neon 交叉 1 为 ⑦ 预设内最后独立复核（Sol 主读 1+2 已用尽，未加轮）；其唯一 Medium 项已闭合、Low/Info 项已闭合或收口登记。冻结件零改动、无生产接口变更、零 commit/push/stage。
