# P136 ⑦ 终审 r1（independent-reviewer · GPT-6.2 Sol (copilot) Max 深度档）

只读核对已完成。当前材料支持 L/T 仍为 `unproven`、P135 未解锁；但区分力口径、停机异常后的继续执行，以及复算器的几处漏检仍是阻断项。全包哈希和红线 diff 我没有独立重算。

## 发现清单

High | internal/adapters/agent_runner_native_p136_windows_test.go:1802 | **未确认停机仍启动下一轮。** 切点未命中或 kill 后无法确认子进程退出时，`p136RunRound` 只返回失败记录，外层继续启动 helper，违反方案的 `sessionBlock`。最终测试退出非零不能补回这道机器状态护栏。 | 保留失败轮证据，立即阻断后续轮次；未确认原 helper 退出前不得清理或发布正常包。补超时、切点逃逸均不启动下一轮的负测。
High | docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/07-evidence/matrix/verdict.json:14 | **链接可见性被记成 A7 区分力已通过。** `temp-written` 时尚未发布，`record-linked` 时已经发布；10/10 不可见与 10/10 可见只能区分是否链接，不是方案承诺的句柄 flush 正对照。最终 `unresolved` 是对的，但「只缺机制证据、其余条件全真」不能成立。 | 保留 50 轮与可见性计数，另列为观察；将 A7 区分力标为未建立。不要为补绿自行加轮或改契约。
High | tools/p136-rig/Get-P136Verdict.ps1:1707 | **允许集异常会被误写成耐久等级 `disproven`。** PowerShell 复算器与 Go 聚合器都只凭阶段命中及越集或损坏计反例，未要求契约所需的「机制确已执行仍丢失」。即使随后退出非零，错误等级也已进入输出或归档。 | 分开记录可见性异常、无效轮与可归属的耐久反例；D 路径可以验收失败，但不能凭无机制轮输出 `disproven`。
High | tools/p136-rig/Get-P136Verdict.ps1:707 | **复算器能把生产解码器必拒的记录判为 `present-complete`。** 它验证规范化字节、摘要及少量绑定，却不验证完整记录语义。现有正夹具（`tools/p136-rig/Test-P136Rig.ps1:263`）的 terminal intent 没有内嵌 completion 或结算计划，仍被设计为通过；生产解码器（`internal/adapters/agent_runner_terminal_record.go:168`）会拒绝。这是语义漏检，不是 SHA-256 问题，也不表示现包已被伪造。 | 复用只读的生产解码和绑定校验；正夹具用有效记录，负夹具保持摘要与其余对账一致，只破坏一项必需字段，并断言具体拒因。
High | docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/07-blind-review-r2.json:6 | **盲审多出两次有实质内容的调用。** r2 与 r3 都明写整改后的重审，不是启动失败重派。现有材料仅授权盲审一次，未见准则要求的预先合并决定或加轮授权。 | 保留回执，补出既有授权原文；没有则按额度越界停报用户，不把两轮静默转记为 Sol 复审。
Medium | tools/p136-rig/Get-P136Verdict.ps1:1028 | **原始运行读数未与轮次闭合。** stdout 只验非空，`cut.childPid` 未核，plan 的 `requestId`、`completionId`、`root` 未逐轮对账。无关 stdout 或单独填错这些字段，不会因对应矛盾被拒。 | 用同一轮标识绑定计划、marker、终止回执和 stdout，核 50 轮一一对应及最终测试结果；补单字段不一致的负测。
Medium | tools/p136-rig/Get-P136Verdict.ps1:1198 | **载荷前提未钉住。** 目标字节数只验为正，不与归档字节或前提中的分级尺寸对账；前提还把 L 的 629 B、T 的 2300 B 概括成约 1 KiB。 | 分别报告并核对 R/L/T 的实测尺寸，严格核本包的每格 5 轮和范围措辞。
Medium | tools/p136-rig/New-P136Evidence.ps1:440 | **归档根路径护栏在，后代路径未封闭。** 预检只走源路径与顶层必需项，递归复制及清单不拒绝内部 reparse point。正常的单写者、非覆盖发布仍保留，但不能据此保证整棵证据树没有越界读取或链接。 | 复制前逐项检查后代且不跟随链接；补内部 reparse、根别名与目标不变的负测，只改 P136 rig。
Medium | internal/adapters/agent_runner_native_p136_windows_test.go:1180 | **缺少方案承诺的盘点晚到处理。** 代码取重开前、后各一次快照，不是有界四读的稳定对协议，归档也未见对应读序列。 | 加有界稳定对和读序列证据；无法收敛时将该轮标成无效，不升级为耐久反例。
Medium | tools/p136-rig/Test-P136Rig.ps1:707 | **自测夹具默认写到 `%TEMP%`。** 运行即偏离临时件位置闭集；`finally` 清理不证明已按偏离流程登记，也不能证明本轮确实运行过。 | 改用本片 `tmp` 下独占目录；若已在外部运行，如实留存清理证据和处置记录。
Low | docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/MANIFEST.md:3 | 清单仍称交付包含「解析器接线」，与 D 撤销接线不符。 | 改为「L/T 可见性矩阵与 `unproven` 负验证」。

## 可证伪性审计

- **D 的生产边界在当前源码中成立。** Windows `c6slot` 生产证据表只有 R/C；B7 负断言同时覆盖默认和 `c6slot` 构建，并检查跨类、跨前提和跨平台回退。P135 历史读数仍是 launch receipt 被拒，未见本片宣称解锁。矩阵中的放行仅用于测试子进程，不是生产证据。
- **归档支持有范围的可见性观察。** 原始 stdout 列出 50 轮，链接前缺失、链接后完整、机制证据均为 false；identity/closure 明示未覆盖。抽查 r041 的 marker、R/C 槽及 T 载荷摘要与校验清单引用一致，journal 尾部相邻链指针也一致。未重算的摘要不能当成已验签；同包的摘要和 journal 能查不一致，不能独立证明 kill、重开或前提确实发生。

## 我无法验证的部分 / 什么会推翻结论

只读未执行命令、未修改文件。未独立计算全包原始字节哈希或逐条重算 journal，也未取得与基线对照的最终 diff，不能证明所有红线逐字节不变。现有本地 Go 日志只给出包级 `ok`；未见双 shell 自测、归档复算及两种构建下 B7 具名通过的原始读数。

复审需看到：停机异常不再启动下一轮；语义无效但摘要自洽的夹具被正确拒绝；可见性对照不再计作 A7 门通过；并补齐最终差异、哈希复算、具名验证及授权证据。反过来，任何 L/T 被生产解析为 `proven`、P135 提升腿被代跑或写为通过、红线文件被改动，都会推翻当前对 D 生产边界的判断。即使本轮所有发现闭合，**也只支持 `unresolved`，不构成耐久升级**。

FINAL REVIEW: FINDINGS
