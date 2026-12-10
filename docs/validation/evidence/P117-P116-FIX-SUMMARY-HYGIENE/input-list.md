# P117 输入清单（步骤 0）

| # | 路径 | 用途 | 状态 |
|---|---|---|---|
| 1 | `tmp/P116-S2-ACL-PROVISION/01-arch/01-arch-design.md` §14 / §15 | P116 停点 1 裁定与十五条实施/整改登记 | 已读（§14–§15） |
| 2 | `tools/agent-probe/s2-acl/p116-acl-lib.ps1` | 写入前置（`Assert-P116WritableFile`）、结果写入函数 | 已读（全文） |
| 3 | `tools/agent-probe/s2-acl/apply-policy-acl.ps1` | 结果 JSON 兜底与读回失败分支 | 已读（catch 与验证段） |
| 4 | `tools/agent-probe/s2-acl/revert-policy-acl.ps1` | 回退结果与 diff 写入 | 已读（catch 与 diff 段） |
| 5 | `tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1` | 拒写分支、marker 读取、state 计数 | 已读（入口 / catch / 残留段） |
| 6 | `internal/adapters/p116_acl_rehearsal_windows_test.go` | 提升双腿执行入口（本片不改正文） | 已读（测试骨架与 skip 常量） |
| 7 | `tmp/P116-S2-ACL-PROVISION/mechanics-smoke.txt` / `diag-*.txt` / `run-elevated.ps1` | 机械证据与提升 runner 形态参照 | 已读 |
| 8 | `docs/t027/CHECKLIST_v98{,_EN}.md` §一 | 锚点命令表 | 已读（区间） |
| 9 | `docs/DELIVERY_DIRECTIVE.md` §5.2 / §7.2 / §7.5 / §7.7 / §13.1.8 / §6.1 / §6.3 | 档位、额度、试点、门禁 | 已读（相关节） |
| 10 | `docs/t027/REMAINING_SLICES{,_EN}.md` P116 段 | 终止记录落点与 P117 插入点 | 已读（P116 段） |

## 关键事实摘录（供 ① 使用）

- P116 第六读：r4-1 / r4-2 / r4-3 均 CLOSED；残留 Medium = 排练「目录无有效 marker」拒写分支只输出 `rehearsal-failed:`，无 `summary-json:`；且 marker 二次读取未在 try 内，可能在兜底前中止。Low = 成功态递归计数未用 `-Force`。
- 当前 `Write-P116JsonFile` / `Write-P116TextFile` 已内置 `Assert-P116WritableFile`（父目录存在 + 目标非 ReparsePoint），但排练 catch 的 marker 读取在写入保护之外。
- 提升双腿入口：`go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters`（用户提升执行）；runner 需 TokenElevation 校验、`cmd /c` 字节级落盘、PASS 行锚定与 SKIP 非零化。
- 本片不重开 ACL 语义，只补齐输出/证据卫生。
