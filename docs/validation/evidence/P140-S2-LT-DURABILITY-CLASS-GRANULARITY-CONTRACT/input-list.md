# input-list（P140 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v118 快照 | `docs/t027/CHECKLIST_v118{,_EN}.md` §二/§四/§六 | P139 事实包、队列与待裁定（下一项 = 待用户点名新方向；P140 候选排队） |
| 2 | CONTRACTS 现行段 | `docs/CONTRACTS{,_EN}.md`（发布耐久等级与升级条件 / Windows 升级路径 / C6 判定路径 / §7 附件 C / 记录类覆盖边界句） | 修订对象与守恒边界 |
| 3 | P139 报告对 | `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md` | H-1 冲突、H-1-A 裁定、三要件结论、生产 L/T 恒 unproven |
| 4 | P139 停点 1 裁定转录 | `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling.md` | H-1-A / H-1-B 否决 / H-1-C 转 P140 |
| 5 | P137 报告对 | `docs/validation/p137-s2-lt-durability-contract-amendment{,_EN}.md` | 协议先行修订片先例形态（S1 槽容器扩展 + 六处修订 + 独立评审链） |
| 6 | 解析器现状 | `internal/adapters/agent_runner_replay_store.go`（`AgentRunnerReplayRecordClass` 三粒度）/ `agent_runner_replay_store_c6_evidence.go`（c6slot 构建 1 条 request-completion；L/T 无条目）/ `agent_runner_replay_store_launches.go` / `agent_runner_replay_store_terminals.go` / `agent_runner_terminal_publisher.go` | 只读参照（本片零代码改动） |
| 7 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明（不宣称解锁） |
| 8 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1.6 | 白名单、文档形态分层、额度、盲审触发、步骤 0 通则 |
| 9 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR-061/063/064/065 先例；ADR max 65） | ADR 体例与顺延预告（ADR-066） |
| 10 | 本机基线读数 | `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/`（`gate-baseline-{index,tree,ci}.txt`、`selftest-baseline.txt`） | 步骤 0 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 849/849 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v118 及更早快照、P125–P139 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则正文 v1.99 只读（本片零改动声明）。
- 生产代码 `internal/**` 只读参照（本片零代码改动；接线另立 P141）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
