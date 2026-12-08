`RE-PREVIEW: PASS`

## 1. 逐条整改复核表

| # | 第 1 读发现 | 磁盘实测 | 判定 |
|---|---|---|---|
| 1 | Medium：`runtime_agent.go:1488` 误标 argv 注入面 | 实读：`func agentRunnerRunRequest` = **:1502**、`Launch: chain.AgentRunnerLaunchRequest{` = **:1505**；:1488 实为 `agentRunnerEntryMismatches` 体内 `changed = append(changed, "removed "+path)`（冻结签名 diff 区）。方案书 F16（行 26）、§4 P1、§5 子片 1 三处均已改 `:1502/:1505`。注记属实：P108 报告 §3.1（:25 小节，:30 行）及 :9/:127 三处原文确记 `:1488` | CLOSED |
| 2 | Low：§8-a 的 `CONTRACTS.md:229` | 实读 `docs/CONTRACTS.md`：**:228** = VM 等价句（grep 精确命中）；:229 为空行。§8-a 正文与校准条均已统一 `:228` | CLOSED |
| 3 | Info：历史快照标注 / proxy 措辞 | `02-stop1-candidates.md` 附段末尾已标「**历史快照**：本附段记录裁定前状态」；表格下加注「均指设计层面（未在 A/B 下实测）」，方案书 §2 三方向、§3 理由④、收尾声明均带「设计层面（未实测）」 | CLOSED |
| 4 | Info：F3 拒绝链行号偏差 | 独立复测 `runtime_agent.go`：:295 `requireProbePermit`、:304 `ensureAgentRunnerEventLogMarker`、:309 `NewAgentRunnerReplayStoreForRun`、:326 = `snapshotRoot` 赋值（Step 4 首行，`snapshot.NewStore` 在 :327）、:376 `agentRunnerFreezeRunPolicy` 调用、:465 =「Step 8: the engine」注释。全部命中，主控复测正确，第 1 读「差 ≤3 行」判据不成立 | CLOSED |
| 5 | F6 `observeDomain` 校准 :768 | `agent_runner_policy.go`:768 = `func observeDomain` 声明行；`agentRunnerFreezeRunPolicy`:331 为函数体首行（声明 :330）、接缝 :987 为接缝 var 体首行（var :986），均 ±1 行内语义命中 | CLOSED |

## 2. 新发现表

| # | 等级 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| 1 | Low | `01-arch-design.md` 行 80/122/124 | 勘误改为「见 §5.2/§7.5」，但本方案书内**无** §5.2/§7.5 小节；实测引用目标为 `docs/DELIVERY_DIRECTIVE.md`（§5.2 角色启用矩阵、§7.5 成本上限，§7.4「一次做对」确无档位内容，勘误语义成立），跨文档引用未注文档名 | 补 `（docs/DELIVERY_DIRECTIVE.md）` 前缀，或改写为本方案书内实际小节 |
| 2 | Info | `02-stop1-candidates.md` | 全文无「BYOK」字样（grep=0）；BYOK 先行附加裁定仅见于 §8-a 与台账状态行「a–e 整批采纳并附加 BYOK 先行」。§8 引「02+用户消息」为裁定原文，语义链完整但单文件溯源断点 | 建议 02 尾部增一行引用 §8-a |

## 3. ⑥ 跳过口径

本片满足 §7.2 跳过三条件、经 ⑦ 确认后跳过 ⑥，最终确认权在 ⑦。

## 4. 结论

`RE-PREVIEW: PASS`——四条整改全部到位且未引入语义缺陷，仅余两条引用层 Info/Low 建议（不阻塞），方案书无实现代码、无「S-G8 已解锁」宣称，锚点、§8 裁定 ↔ 台账 ↔ 候选件语义链一致。
