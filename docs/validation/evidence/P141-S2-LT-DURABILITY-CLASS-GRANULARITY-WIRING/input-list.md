# input-list（P141 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v118 快照 | `docs/t027/CHECKLIST_v118{,_EN}.md` §二/§四/§六 | P139 事实包、队列与待裁定（下一项 = 待用户点名新方向；P141 候选已登记） |
| 2 | CONTRACTS（P140 修订后） | `docs/CONTRACTS{,_EN}.md`（记录类覆盖边界句 / 附件 C 表头注记 / C6 判定路径 / 发布耐久等级与升级条件 / launch 回执段 / 终局发布段） | 耦合契约修订面与守恒边界（CN 改后 SHA256 `0ae2baea…` / EN `2e4f6ac2…`） |
| 3 | P140 报告对 | `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` | G1 裁定、§五 三要件映射、R1/N-2 承接（P141 契约义务） |
| 4 | P140 停点 1 裁定转录 | `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-stop1/02-stop1-ruling.md` | G1 五名闭集 + C6 覆盖三名 + identity/closure 独立门控 + R3 B7 改钉授权 |
| 5 | P140 修订方案书（三要件映射） | `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/01-plan/01-proposal-r1.md` §五 | P139 前提 P 下 L/T 各 25 轮证据按新粒度归位 |
| 6 | P139 报告对与证据包 | `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md` + `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` | 三要件结论、H-1-A、50 轮取证（只读引用、原包零改动、不重建） |
| 7 | P138 报告对 | `docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md` | 行为守恒 + 槽接线基线 + 错误路径例外口径 |
| 8 | 解析器与门控现状 | `internal/adapters/agent_runner_replay_store.go`（三粒度枚举 + resolver）/ `agent_runner_replay_store_windows.go` / `agent_runner_replay_store_unix.go` / `agent_runner_replay_store_c6_enable.go` / `agent_runner_replay_store_c6_evidence.go`（1 条 request-completion）/ `agent_runner_replay_store_launches.go`（:87/:205 共用门）/ `agent_runner_replay_store_terminals.go`（:86/:206 共用门）/ `agent_runner_terminal_publisher.go`（:140/:271/:293 三门）/ `agent_runner_replay_dispatcher.go`（launch intent → spawn → identity 失败回收路径） | 本片改动面与行为守恒基线 |
| 9 | B7 钉住测试现状 | `internal/adapters/agent_runner_publication_durability_default_windows_test.go` / `agent_runner_publication_durability_p136_windows_test.go` / `agent_runner_publication_durability_c6slot_windows_test.go` / `agent_runner_publication_durability_windows_test.go` | 改钉对象与守恒矩阵 |
| 10 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明（不宣称解锁） |
| 11 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1 | 白名单、档位、额度、盲审触发、步骤 0 通则 |
| 12 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR-061/063/064/065/066 先例；ADR max 66） | 体例与顺延预告（ADR-067） |
| 13 | 本机基线读数 | `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/`（`gate-baseline-{index,tree,ci}.txt`、`selftest-baseline.txt`、`baseline-summary.md`） | 步骤 0 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 849/849 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v118 及更早快照、P125–P140 报告对与证据包冻结，不追改、不回写（含 P136 rig、P139 证据、P140 证据）。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则正文 v1.99 只读（本片零改动声明）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
