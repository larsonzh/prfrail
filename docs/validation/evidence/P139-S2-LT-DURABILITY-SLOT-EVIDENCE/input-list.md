# input-list（P139 只读输入清单）

> 性质：本片判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | P139 起跑消息 | `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-briefing.md` | 本片目标、边界、停点 1、模型与审查链、文档同步清单 |
| 2 | v117 快照 | `docs/t027/CHECKLIST_v117{,_EN}.md` §二/§四/§六 | P138 事实包、P139 候选与待点名状态 |
| 3 | CONTRACTS 现行段（P137 修订后） | `docs/CONTRACTS{,_EN}.md`（C6 判定路径 / 发布耐久等级与升级条件 / Windows 升级路径 / §7 附件 C） | 三要件、五切点允许集、记录类覆盖边界、解析器接线与升级前置 |
| 4 | P137 报告对与裁定 | `docs/validation/p137-s2-lt-durability-contract-amendment{,_EN}.md`；`docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md` | 槽容器扩展裁定、L/T 槽取证映射、R4 硬口径、各记录类独立复算 |
| 5 | P138 报告对与停点裁定 | `docs/validation/p138-s2-lt-durability-slot-wiring{,_EN}.md`；`docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling.md` / `02-stop1-ruling-2.md` | §8 交接残余 F-4 / L-1 / L-3 / M-2；行为守恒与槽接线事实 |
| 6 | P136 报告对与冻结 rig | `docs/validation/p136-s2-launch-terminal-durability{,_EN}.md`；`tools/p136-rig/`（冻结只读） | 机制 D 先例、五十轮 plain-link 证据与不得外推（R4）；复算器形态参照 |
| 7 | P134 证据生产先例 | `docs/validation/p134-s2-durability-evidence-production{,_EN}.md`；`docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/` | C6 槽耐久证据生产、真实进程 kill 矩阵、解析器接线先例 |
| 8 | 解析器现状 | `internal/adapters/agent_runner_replay_store*.go`（`publicationDurabilityProductionEvidence`；`agent_runner_replay_store_c6_evidence.go`；槽实现与 L/T 读写分派） | 取证对象、机制调用路径、解析器接线现状（仍仅 1 条 request-completion） |
| 9 | L/T 槽测试与装置接缝 | `internal/adapters/agent_runner_replay_store_c6_windows.go`；`agent_runner_replay_store_c6_lt_windows_test.go`；`agent_runner_replay_store_c6_windows_test.go` | 五切点 stage seam、flush/write seams、允许集与断电模拟既有模型 |
| 10 | 门表（零改动） | `docs/validation/s1-exit{,_EN}.md` | 不宣称 S-G1 / S-G8 解锁；门表零改动声明 |
| 11 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1.6 | 登记分工、角色矩阵、额度、盲审、对向 GOOS 复核 |
| 12 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR-061 / 063 / 064；ADR max 64） | ADR-065 顺延预告与比照登记形态 |
| 13 | P138 交接残余 | P138 报告 §8（F-4 / L-1 / L-3 / M-2） | 本片纳入前置处置的测试与边界项 |
| 14 | P135 工作集 | `tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读；转录件 SHA256 `1069F539…`） | 提升腿阻断现状参照（本片不代执行） |
| 15 | 步骤 0 基线与门禁日志 | `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/`；`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/` | 步骤 0 读数留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v117 及更早快照、P125–P138 报告对与证据包、P136 rig 冻结，不追改、不重建。
- `docs/CONTRACTS{,_EN}.md`（P137 已修订）本片只取证、不改契约；若发现必须改契约 ⇒ 停报转协议片。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则正文 v1.99、schemas、fixtures（157）、`tools/gates/**` 判据本体零改动。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
