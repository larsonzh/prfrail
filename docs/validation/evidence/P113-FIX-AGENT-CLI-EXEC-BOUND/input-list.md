# P113 FIX-AGENT-CLI-EXEC-BOUND input-list（2026-12-05 · 步骤 0）

| # | 输入件 | 用途 |
|---|---|---|
| 1 | 用户起跑消息（本包 `00-briefing.md`） | 片定义 / 停点 1 候选 / 停止条件 / 四要素 |
| 2 | P112 证据 `docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/04-blocked-2-adjudication.md` | 挂起点全文：二次 BLOCKED 裁定 + 修复片口径建议 |
| 3 | `internal/guard/executable_binding.go`（`managedExecutableMaxBytes` + `verifyApprovedExecutable`） | 守卫侧常量与绑定语义（Windows/Linux 调用点 = `process_windows.go:236` / `process_linux.go:72`） |
| 4 | `internal/adapters/ai_probe_copilot_executor.go:29`（`copilotCLIExecutableMaxBytes`，引用 :41/:66/:722） | 探针侧常量 |
| 5 | `internal/adapters/ai_install_proof.go:431` | 安装来源叶节点绑定 |
| 6 | `internal/console/ai.go:60` + `internal/console/ai_test.go:486-493` | 接收方绑定与超限显式断言 |
| 7 | `internal/guard/p83_fixround7_windows_test.go` / `p83_fixround7_tester_test.go` | 守卫既有测试与变异检查 |
| 8 | P83 证据 `docs/validation/evidence/P83-SECURITY-FINDINGS-REMEDIATION/01-arch/remediation-plan.md` A.3 | 64 MiB 起源设计（`aiProbeExecutableMaxBytes`） |
| 9 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.4 / §7.5 / §13.1.2 / §13.3.18 | 协议先行 / 额度 / 回归测试 / 载体偏离登记 |
| 10 | `docs/CONTRACTS{,_EN}.md` A6 | 离线运行口径（本片契约先行判定对象） |
| 11 | `docs/t027/REMAINING_SLICES{,_EN}.md` P112 段（不动）/ P113 段（本片登记位） | 台账体例与 R/D 基线 |
| 12 | 环境声明 | Windows 本机（生产原生路径）；本机 go1.27.0（CI = 1.22.12）；pinned CLI 1.0.83 sha256 `D3F3BB7B…0F671EE2`（144,796,448 B）为修复目标体积参照 |
