# input-list（P145 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v121 快照 | `docs/t027/CHECKLIST_v121{,_EN}.md` §二/§四/§六 | P144/P143/P142 事实包；队列与待裁定（下一项 = 磁盘成本账本持久化候选）；v121 冻结只读 |
| 2 | P135 报告对 | `docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md` §7 R-7-3 / §9 计费口径 | 缺口定义原文（结算未回写磁盘成本账本＝另立议题；本地结算面成立、真实付费面不成立） |
| 3 | P135 证据包（只读） | `docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-precheck-r1.md` | `cli.go:685-695` 现状与「结算后未见回写 `cost-ledger.json`」事实；usage/结算生产调用链描述 |
| 4 | P39 / P40 报告对 | `docs/validation/p39-durable-budget{,_EN}.md` / `docs/validation/p40-lock-reaper{,_EN}.md` | DurableCostLedger 落地（C6）与补强（锁序守卫 / Open 双参 / Reclaim 收口）先例；设计评审 §1–§5（锁与作用域 / 锁内重读协议 / 耐久确认序列 / unknown 语义 / 失败矩阵） |
| 5 | P39 设计评审证据 | `docs/validation/evidence/P39-T027B-DURABLE-BUDGET/01-arch-design/review.md` | 失败矩阵磁盘原文（起跑消息指定「以 P38/P39 设计件磁盘原文为准，CONTRACTS 无失败矩阵专章」） |
| 6 | 持久账本实现与测试现状 | `internal/tickets/durable_cost_ledger.go` + `durable_cost_lock_{windows,unix,shared}.go` + `durable_cost_fault.go` + 同目录 `durable_cost_*_test.go` | 冻结件现状；可复用 API（`OpenDurableCostLedger` / `Reserve` / `Settle` / `RequireOutstandingReservation` / `DurableAck`）；生产调用面 = 0 |
| 7 | 成本账本模型 | `internal/tickets/cost.go` | `CostLedger` 纯规则模型、`CostLedgerConfig` / `AllocationInput` / `ReservationInput` / `SettlementInput` / `Snapshot` / `DecodeCostLedgerRecord` / `LoadCostLedger` |
| 8 | 成本账本 schema | `schemas/cost-ledger.schema.json` | 既有 allocation / reservation / settlement 类型与字段闭集（零改动预判） |
| 9 | console 生产接线面 | `internal/console/cli.go`（`run` 路径 `:685-695` 现 `:747-767` 加载面）/ `runtime_agent.go` / `cost.go` | `CostLedger` 内存加载、`CostLedgerPath` / `costSource` / `validateAgentRunnerBudget` / `AgentRunnerTerminalPublisher` 接线现状；`cost report --ledger` 既有读取面 |
| 10 | 终局发布结算路径 | `internal/adapters/agent_runner_terminal_publisher.go` + `agent_runner_admission.go` + `agent_runner_replay_dispatcher.go` + `agent_runner_launch_reconfirmer.go` | `settleTerminalIntent` 调用 `CostLedger.Settle` 现状；准入/重确认/派发的预算读取与来源函数 |
| 11 | 准则（CN 权威 + EN 镜像） | `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 §7.5（M 档行 1+4）/ §7.7（盲审窗口）/ §13.1（步骤 0）/ §13.3.2（快照节奏）/ §1.8.2（DEV_PLAN） | 额度分层、盲审抽样窗口口径、步骤 0 必做项、快照节奏、登记分工 |
| 12 | CONTRACTS | `docs/CONTRACTS{,_EN}.md`（cost-ledger schema 清单条目；§7 终局发布与结算协议段） | 零改动预判；结算条目证据构成审计面的既有口径 |
| 13 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR max 70；下一可用 = ADR-071；体例 ADR-064 / ADR-066 / ADR-067 / ADR-068 / ADR-069 / ADR-070） | ADR-071 顺延预告（本片立项 + 停点 1 裁定 + ② 升级条款如触发）与登记体例 |
| 14 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明，00-step0 基线 SHA256 记录只读参照 |
| 15 | DEV_PLAN | `docs/DEV_PLAN{,_EN}.md` P1.9（P143 行尾） | P145 行追加落点（§1.8.2 登记分工：新切片须登 P1.x 段落后才可拆切片） |
| 16 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md` | P144/P143 段体例；P145 段新增落点；已知缺陷 DR-24 观察中口径 |
| 17 | 机械基线 | `docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/`（`selftest-baseline.txt`、`gate-baseline-{tree,index,ci}.txt`、`tools-gates-baseline-sha256.txt`、`baseline-summary.md`） | SELFTEST 849/849 与三作用域 `TOTAL_FAIL=0` 基线留痕；`tools/gates/**` 101 文件 SHA256 基线 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v121 及更早快照、P125–P144 报告对与证据包冻结，不追改、不回写（含 P135 证据包与 `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集）。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则 v1.100、CONTRACTS、INSTALLATION、schemas（38）与 fixtures（17）只读（本片零改动预判，若方案揭示连带 ⇒ 停点 1 呈列、越界即停报）。
- P39/P40 实现与测试为冻结件（除非方案书显式呈列并经停点 1 裁定）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
- `tools/gates/cjk-newwords.txt` 按需，unknown 即停报、绝不扩白名单。
