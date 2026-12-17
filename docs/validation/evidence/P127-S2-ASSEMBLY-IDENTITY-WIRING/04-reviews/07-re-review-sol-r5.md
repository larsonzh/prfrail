# ⑦ Sol r5（收窄读 · 额度外用户特批 · 不得作先例 F-17）

结论：`RE-REVIEW: FINDINGS`（1 Medium）。

## Findings

**Medium · M2 / A4：域控制器上仍可能把 AD 域账户判为本机账户。**
`internal/adapters/agent_runner_policy_write_guard_windows.go`（:~L549）使用 `PolicyAccountDomainInformation`。MS-LSAD 明确区分：该查询在非域控制器上返回账户域，在域控制器上返回**主域**。因此 `Account` 为空时，同一 AD 域的用户可同时满足 SID 前缀、`SidTypeUser`、域名及限定名往返校验。现有反例（`agent_runner_policy_write_guard_local_account_windows_test.go` :~L34）只覆盖 SID 前缀不同的域账户。应使用能证明本机 SAM 归属的查询，在无法证明时拒绝，并补上此边界的回归测试。这是观测校验缺口，不表示当前生产入口已放行非 `current`。

## Verified

- **M1 已闭环**（`agent_runner_terminal_publisher.go` :~L268 closure 重放在返回前重读并比对磁盘 C 与 intent 的摘要；回归测试覆盖两类耐久分支）。
- **M3 已闭环**（`agent_runner_policy_write_guard_windows.go` :~L299 要求调用者自身 `TokenUser` 带 deny-only，可选组缺席仍可跳过；测试为语义对齐非弱化）。
- **M4 与 ⑥ r3 竞态已闭环**（`process_windows.go` :~L1107 / :~L1253 使用同一借用值；关闭先拒绝新借用再等待旧借用释放；无死锁；`Handle()` 关闭开始后返回 0 且不为观测方保活，当前串行装配下为已登记 Low 限制）。
- 变更与验证证据：快照基线 HEAD `86a49056` 一致，38 文件 / 113 hunk / 13 新文件，无禁改路径；本地日志 gofmt / build / vet / test / Linux 交叉 / 契约 4/4（157 fixtures）/ 自测 849/849；树门禁 `TOTAL_FAIL=0`。r5 未独立重跑命令。

r5 为 2026-12-17 用户特批额外轮次（额度外），不得作先例。

RE-REVIEW: FINDINGS
