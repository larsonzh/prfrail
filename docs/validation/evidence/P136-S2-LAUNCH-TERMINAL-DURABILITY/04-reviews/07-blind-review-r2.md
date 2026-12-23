# P136 盲审 r2（independent-reviewer · GPT-5.3-Codex 常规档 · 复审）

SEVERITY | file:line | 问题 | 最小修复
---|---|---|---
HIGH | `MANIFEST.md#L31`、`MANIFEST.md#L36`、`SHA256SUMS.txt#L20`、`SHA256SUMS.txt#L25`、`06-dispatch-receipts/07-blind-review-r2.json#L4` | 清单漂移：06-dispatch-receipts 实际有 7 个文件（含 r2），但 MANIFEST 与 SHA256SUMS 仅收录到 r1（各 6 条），导致“当前目录全覆盖”不成立，且新增回执无哈希条目。 | 重新生成 MANIFEST 与 SHA256SUMS（基于当前目录全量），确保纳入 07-blind-review-r2.json；复核口径应满足：总文件 409 时，归档条目与哈希条目都应为 407（排除 MANIFEST 与 SHA256SUMS 自身）。

复核结论（除上面新增 High 之外）：
1. 上一轮 Medium（raw 归档口径）已闭环：07-evidence 实体文件数为 379，MANIFEST 中 07-evidence 路径匹配数为 379，SHA256SUMS 中 07-evidence 路径匹配数也为 379，目录覆盖一致。
2. 裁定 D 已落实且保持 honest unresolved：`02-stop1-ruling.md#L10` 明确 D；`07-evidence/matrix/verdict.json#L4` unresolved；`#L12` mechanism=false；`#L8` rounds=50；`07-evidence/verifier/invoke-matrix.stdout.txt#L51` r050 仍 mechanism=false。
3. 可证伪性成立：`internal/adapters/agent_runner_replay_store.go#L115` 对 counterexample 直接降为 unproven；`#L123` 需三证据同时满足才可 proven；`tools/p136-rig/Get-P136Verdict.ps1#L12` 明确不信任现成 verdict 文件，按原始 rounds/journal 复算。
4. 安全护栏成立：`tools/p136-rig/Invoke-P136Matrix.ps1#L86`/`#L108` 拒绝危险输出路径与非空输出目录；`tools/p136-rig/New-P136Evidence.ps1#L16`/`#L425` 明确无覆盖模式与单写者约束。
5. 边界零触（L/T 不外推）成立：`internal/adapters/agent_runner_replay_store_c6_evidence.go#L12`/`#L30`/`#L47` 显示仅 request-completion 覆盖；`internal/adapters/agent_runner_publication_durability_p136_windows_test.go#L35`/`#L44` 强制 L/T 持续 unproven；`agent_runner_replay_store_c6_enable.go#L139` 失败闭锁且 `#L110` 在前提不满足时维持 unproven。

假设与边界：
1. 本轮按只读盲审执行，未重算每个文件字节级 SHA256；“SHA 与 07-evidence 一致”结论基于路径覆盖与条目计数一致性核对。
2. 未发现除“r2 回执漏入册”之外的新 High/Medium 回归。

BLIND REVIEW: FINDINGS
