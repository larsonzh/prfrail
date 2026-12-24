# input-list（P138 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v117 快照 | `docs/t027/CHECKLIST_v117{,_EN}.md` §二/§四/§六 | P137 事实包、队列与待裁定（下一项 = 待用户点名新方向；P138/P139 候选） |
| 2 | CONTRACTS 现行段（P137 修订后） | `docs/CONTRACTS{,_EN}.md`（C6 判定路径 / 发布耐久等级与升级条件 / Windows 升级路径 / §7 附件 C 表头注记：接缝范围句 = R/C 与 L/T 槽、槽容器格式句、预建生命周期句、逐项取证句） | 本片实现契约依据（逐句落地、零契约改动） |
| 3 | P137 报告对 + 停点 1 裁定转录 | `docs/validation/p137-s2-lt-durability-contract-amendment{,_EN}.md`；`docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md` | S1 六处修订 + F-3 / F-4 / F-7 输入 |
| 4 | 解析器现状 | `internal/adapters/agent_runner_replay_store*.go`（c6slot 槽实现 R/C 面 + c6_evidence + launches/terminals 发布点）；`agent_runner_replay_store_c6_enable.go`（激活门） | 接线点映射与行为守恒基线 |
| 5 | P136 报告对 + P136 rig | `docs/validation/p136-s2-launch-terminal-durability{,_EN}.md`；`tools/p136-rig/`（冻结只读） | B7 反外推守恒钉住形态、L/T 恒 unproven 基线 |
| 6 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明（不宣称解锁） |
| 7 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1.6（GOOS=linux vet 对向） | 白名单、档位、额度、盲审触发、步骤 0 通则、对向 GOOS 复核 |
| 8 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR-052/053/062/063/064；ADR max 64） | ADR 体例与顺延预告（ADR-065，按需） |
| 9 | 本机基线读数 | `tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/gate-baseline-{index,tree,ci}.txt`、`selftest-baseline.txt` | 步骤 0 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 849/849 基线留痕 |
| 10 | P135 工作集 | `tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读复用，转录件 SHA256 `1069F539…`） | 提升腿阻断现状参照（本片不代执行） |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v117 及更早快照、P125–P137 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则正文 v1.99、`CONTRACTS{,_EN}.md`（P137 已修订）只读（本片零改动声明）。
- `tools/p136-rig/` 冻结只读。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
- 本片不取证、不加证据；L/T 恒 `unproven`（P139 取证片候选维持排队）。
