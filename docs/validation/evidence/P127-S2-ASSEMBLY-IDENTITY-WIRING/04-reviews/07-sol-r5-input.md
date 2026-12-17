# P127 ⑦ Sol r5（收窄读）输入包

> 额度外、用户 2026-12-17 直接裁定；不得作为先例（F-17）。

## 输入范围（仅此，不重审全片）

1. r4 原文：`tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-re-review-sol-r4.md`（4 Medium）
2. 4M 整改关联文件（工作区 diff / 新文件）：
   - M1: `internal/adapters/agent_runner_terminal_publisher.go`, `internal/adapters/agent_runner_terminal_publisher_test.go`
   - M2: `internal/adapters/agent_runner_policy_write_guard_windows.go`, `internal/adapters/agent_runner_policy_write_guard_local_account_windows_test.go`（新）
   - M3: `internal/adapters/agent_runner_policy_write_guard_windows.go`, `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go`
   - M4: `internal/guard/process.go`, `internal/guard/process_windows.go`, `internal/guard/p127_lease_borrow_test.go`（新）, `internal/guard/p127_managed_token_lease_windows_test.go`
   - ⑥ r3 追加整改（M4 借用句柄竞态）：`internal/guard/process_windows.go`, `internal/guard/p127_managed_token_lease_windows_test.go`
3. 证据：`tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/local-validation.txt`、`code-changes.diff`、`code-revision-hashes.md`（38 文件 / 113 hunk / 13 新文件）、`gate-tree-pre-review.txt`
4. 契约原文（只引用）：`docs/CONTRACTS.md` :231/:235/:237/:239/:241/:243/:245

## 状态

- ⑥ r3（额度内最后一读）报 1 项 Medium（M4 借用后仍经 `lease.Handle()` 复读 → 并发关闭可致误拒）；已由 ② fix7 修复（改用借用返回值 `borrowed` 贯穿校验与 `CreateProcessAsUserW`，新增并发关闭交错测试）；⑥ 额度已用尽（r1–r3），不再追加 ⑥ 轮次。
- ③ 复核：`TEST: PASS WITH FINDINGS`（1 Low 观察项 `Handle()` 未借用 + 2 条环境 flake 观察；无 Medium+）。
