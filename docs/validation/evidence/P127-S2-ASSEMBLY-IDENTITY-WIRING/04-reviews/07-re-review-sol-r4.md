# ⑦ Sol r4（1+3 最后读） — RE-REVIEW: FINDINGS

配额：r1–r4 已用满（1+3）。以下为 r4 发现摘要（逐字要点）。

## Findings

1. **Medium · B2：已有 closure 的重放仍绕过磁盘 C 绑定。** `internal/adapters/agent_runner_terminal_publisher.go`（:~L253）`foundClosure` 分支比较 closure 与 intent，但 `State`（`internal/adapters/agent_runner_replay_store.go` :~L448）只验证磁盘 C 属于该 R，不验证它就是 intent 指定的 C。同一请求下另一条合法 C 仍会被当成完整链重放；任一记录类未证明时返回与磁盘不符的证据，两类均已证明时还可能调用 `Settle`。应在两个分支返回或结算前统一校验磁盘 C。r3 新测只覆盖无 closure 的分支。
2. **Medium · A4：空 `Account` 时，SID 往返查询不能证明账户属于本机。** `internal/adapters/agent_runner_policy_write_guard_windows.go`（:~L390）`S-1-5-21-` 前缀也适用于 AD 域账户；`LookupAccountSidW` / `LookupAccountNameW` 的 NULL 只从本机开始查询，不限定本机 SAM；代码未验证返回域与 `SidTypeUser`。另一域用户主令牌可通过观测校验。应按本机 SAM 域 SID 校验，并增加可解析域账户的拒绝测试。
3. **Medium · A4：restricted 校验没有证明调用者自身 SID 为 deny-only。** `internal/adapters/agent_runner_policy_write_guard_windows.go`（:~L290）只查 `TokenGroups`，而调用者自身 SID 来自 `TokenUser`，不必出现在组列表。缺 Administrators 组时放行正确，但不能把必然存在的用户 SID 同样按缺席跳过。限制 SID 集正确、却未禁用自身 SID 的令牌仍可通过观测校验；现有测试只覆盖把调用者 SID 放入组表的情况。
4. **Medium · A4：共享关闭状态防住了重复关闭，但没有保活正在借用的句柄。** Windows spawn 在 `internal/guard/process_windows.go`（:~L1103）取出句柄后，到 `CreateProcessAsUserW`（:~L1237）之间没有持有借用引用。另一副本并发关闭时，已取出的值可能失效或被系统复用。当前装配串行、run 结束时关闭，不会触发；但租约 API 本身没有防住。应让借用覆盖校验与系统调用，或明确并强制关闭只能发生在借用结束后。

## Verified（r4）

- A2 已闭环（装配入口测试覆盖默认拒绝、旧摘要不能确认剥离后的字节、精确确认后复用通过；确认使用独立摘要域绑定原始锚字节；读取同样验证；复用不迁移、不改写锚）。
- B2 无 closure 分支已闭环；A3/A5 已闭环（`:2` 拒绝时补做 `:1` 只读观测，摘要仅随拒绝返回；真实 Windows 路径测试未替换观测实现）。
- A4 顺序关闭已闭环（副本共享单次关闭状态，关闭后 spawn 拒绝；Linux 和其它平台共用同一取走逻辑）；非 `current` 选择仍在创建 run 状态前拒绝；Windows 发布耐久仍为 `unproven`。
- 验证证据：`gofmt` 无输出、Windows build/vet/test 与 Linux build/vet 通过、契约测试 4/4、门禁自测 849/849、树门禁 TOTAL_FAIL=0、变更证据 36 文件、无禁改路径。
- 本轮未修改文件。r4 为配额末轮，结论停在 FINDINGS，不追加评审轮次。

RE-REVIEW: FINDINGS
