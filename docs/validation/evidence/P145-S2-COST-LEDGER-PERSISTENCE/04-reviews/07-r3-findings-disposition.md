# P145 ⑦ r3 残余发现处置（fix7 闭合记录）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；上游：`04-reviews/07-final-review-sol-r3.md`（`RE-REVIEW: FINDINGS`；Sol 复审额度 2/2 用尽）。
- 整改执行：② `prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`（用户停点 1 裁定第 5 条预授权升级条款触发；下不为例、ADR-071 双语登记；回执 `06-dispatch-receipts/02-fix7.json`）。

| r3 发现 | 级别 | 处置 | 证据 |
|---|---|---|---|
| H-1：Windows 预检身份未固定（`os.Lstat` 延迟身份 + `os.SameFile` 路径重解析） | High | **已闭合**：删除对 `Lstat` 信息的身份依赖；Windows 以 `GetFileInformationByHandle` 的卷序列 + 文件索引（Unix 为 `Dev` + `Ino`）在无跟随预检句柄上采集稳定身份；实际读取句柄再次校验普通文件/链接数==1 后与预检句柄身份比对，不匹配即 `ErrInvalidCostLedger ... changed identity while opening`，随后才读取解码；保留 `verifyIdentityLocked`/`LoadCostLedger`。 | `internal/tickets/durable_cost_ledger_path.go`（`durableCostLedgerHandleID`、`ReadDurableCostLedgerAt` 双句柄身份比对）；`links_{windows,unix}.go`；新测试 `TestP145DurablePathInLockIdentitySwapRejected`（字节全同副本置换被拒）；overlay 变异删身份比对 → 该测试红（`path_test.go:1537`）；`test-p145-verbose.txt` PASS |
| Med：Windows 8.3 短名分出第二把锁 | Medium | **已闭合**：从已验证无跟随句柄调用 `GetFinalPathNameByHandleW` 取规范终名（前缀剥离 + UNC 归一），`ledger.path`/`root`/`lockPath` 及读取句柄一律绑定规范路径，长短拼写共用一把锁。 | `durable_cost_ledger_open_windows.go`（`durableCostLedgerCanonicalPath`）；`durable_cost_ledger_path.go`（`precheckDurableCostLedgerPath` 返回 canonical、`ReadDurableCostLedgerAt` 绑定 canonical）；Windows 测试 `TestP145DurablePathWindowsShortNameSharesCanonicalLock` 本机实跑 PASS（同 canonical Path、目录仅 1 个 `.lock`，非 skip） |
| Low：1→2 测试未复用同一句柄 | Low | **已闭合**：测试改为单次打开句柄后两次采样（1 → 创建硬链接 → 同一句柄 2），随后验证 `ReadDurableCostLedgerAt` 拒绝/字节不变/无 side-car；证据表述已更正。 | `TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle`；overlay 变异删链接数拒绝 → 该测试红（`:1347`）；`fix7-final-state.md` |

- ⑦ 轮次说明：Sol 主读 = r1 终审 + r2/r3 两次复审（预设 1+2 用尽；未加轮）；`Gemini 4 Neon (copilot)` Extra High 交叉 1 为预设内最后独立复核，将在本轮后执行。
- 冻结 8 件与保护面零改动（`protected-paths.txt`、`hash-baseline-check.txt`）；无生产接口变更；无范围扩张。
