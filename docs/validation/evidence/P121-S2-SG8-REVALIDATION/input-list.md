# input-list（P121 S2-SG8-REVALIDATION）

> 本片输入清单（步骤 0 落盘；⑧c 前只增不删）。引用均为只读；行号仅定位提示，以磁盘原文为准。

1. P114 方案书 `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md`（§2 三方向 / §4 判定式与反例与推翻条件 / §5 路线图 / §8 停点 1 裁定）。
2. P114 报告对 `docs/validation/s2-startup-ruling{,_EN}.md`（停点 1 裁定 a–e，尤其 b「四反例」与 c「路线图」）。
3. P108 报告对 `docs/validation/s2-enforcement-hookup{,_EN}.md`（§4.2 验证环境清单 / §4.3 七项验收口径表 :70–:82）。
4. P112 报告对 `docs/validation/s2-sg8-validation{,_EN}.md`（§1 结论 / §2 七项逐项状态 / §3 结构性阻断证据 / §7 下一步）。
5. P112 裁定原文 `docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md`。
6. P115 报告对 `docs/validation/s2-managed-identity{,_EN}.md`（§1 结论摘要 / §3 实现与测试 / §6 环境限制）。
7. P116 证据包 `docs/validation/evidence/P116-S2-ACL-PROVISION/`（17 件，含 MANIFEST.md 与 SHA256SUMS.txt）。
8. P117 报告对 `docs/validation/validation-report-P117{,_EN}.md`；P118 报告对 `docs/validation/p117-fix-revert-restoral{,_EN}.md`。
9. P120 报告对 `docs/validation/s2-identity-evidence{,_EN}.md`（§1 域与四槽守恒口径 / §3 实现 / §6 环境限制）。
10. ACL 供给四脚本 `tools/agent-probe/s2-acl/{apply-policy-acl,revert-policy-acl,Invoke-P116AclRehearsal,p116-acl-lib}.ps1`。
11. 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.96（§5.2 / §7.5 / §7.7 / §11.3 审计证据形态段 / §12.1 / §13.1）。
12. v101 快照 `docs/t027/CHECKLIST_v101{,_EN}.md`（§四 执行队列 / §五 观察项 / §六 待用户裁定）。
13. 死代码现场 `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:231`（identityTestSealDirectory，全包零调用）。
14. P1 核验锚：`internal/guard/process.go`（IdentityKind / ProcessIdentitySpec）、`internal/guard/process_windows.go`（StartManaged 身份派生）、`internal/adapters/agent_runner_pinned_cli.go:294`（StartManaged 调用点）、`internal/console/runtime_agent.go:1502/:1505`（注入面）、`internal/adapters/agent_runner_policy_write_guard_windows.go:89`（identity-aware 观测入口）。
15. 探针口径 `docs/validation/s2-enforcement-hookup.md` §4.2（pinned CLI + 显式模型名 + `--max-ai-credits` 下限 30）；P112 证据包 `02-win/` 各捕获件的 `COMMAND:` 行（执行时实读）。
