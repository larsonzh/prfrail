# P145 `S2-COST-LEDGER-PERSISTENCE` ⑦ 独立终审 · 第 1 读

角色：`independent-reviewer`。模型与档位（派单口径）：`GPT-6.2 Sol (copilot)`，Max。日期：2026-12-28。读次：1 次终审中的第 1 读，未动用复审额度。

## ① 终审范围与方法

以 [停点 1 裁定](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-ruling.md)、[终局发布契约](docs/CONTRACTS.md#L263)和磁盘最终代码为判据，沿 CLI → 账本 → publisher 追踪读写、锁与错误路径。测试源码用于审计断言的区分力，前环报告用于核对出处，不替代实现证据。
按 [准则 §7.3](docs/DELIVERY_DIRECTIVE.md#L849)，本读未执行命令、未修改任何文件。读取了主控实跑的[保护面空输出](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/protected-paths.txt)、[最终集成记录](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-state.md#L7)与[全量测试输出](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/test-all.txt#L4)。未找到完整最终 `git diff HEAD` 的落盘副本，不能把保护面空输出写成⑦独立重跑或全量差异证明。

## ② 发现表

| # | SEVERITY | 问题 | 证据 | 修法与验收判据 |
|---|---|---|---|---|
| H-1 | High | **公开打开入口的路径守卫没有覆盖锁内实际读取。** `OpenDurableCostLedgerAt` 丢弃预检对象身份；加锁后首次读回到普通 `os.ReadFile`。预检时有效、锁内读取时已变化的对象不再经过类型、链接数或同一性门。Unix 特殊文件可使打开无法有界返回；Windows 只读入口也先用普通句柄打开，`SameFile` 只能在打开后比较。此处发生在构造成功前，不等于注释所述的打开后残余。 | [预检](internal/tickets/durable_cost_ledger_path.go#L56)、[锁内读取](internal/tickets/durable_cost_ledger_path.go#L163)、[冻结读盘](internal/tickets/durable_cost_ledger.go#L466)、[Windows 打开](internal/tickets/durable_cost_ledger_open_windows.go#L10) | 在本片新增入口内，让锁内首次读取验证实际打开的句柄：文件类型、链接状态和身份可证后才解码；Windows 拒绝跟随终名重解析点。受控文件状态变化下，判据是有界拒绝、无已确认状态、无 `.init` 或结算写入。若必须改冻结件，停报，不自行扩范围。 |
| M-1 | Medium | **T10 不钉公开入口的 exists-only 接线。** 它手工构造账本并直接调 `openExistingLocked`；只把公开入口接回 `bootstrap`，T10 仍可绿，T2 的初始缺失也仍会被预检截住。 | [公开入口](internal/tickets/durable_cost_ledger_path.go#L72)、[T10](internal/tickets/durable_cost_ledger_path_test.go#L978) | 让确定性缺失对照从公开入口进入，并证明接回 `bootstrap` 会红；断言拒绝、账本未重建、无 `.init`、不重发 Initial。 |
| M-2 | Medium | **P3/P4 未证明发布器重放时重新获得确认。** 盘上在重放前已有 settlement；仅跳过对应的重新结算调用，最终单条 settlement 和 closure 断言仍可成立。T4 证明的是账本原语，不是发布器调用边。 | [完整链重放](internal/adapters/agent_runner_terminal_publisher.go#L295)、[不完整链恢复](internal/adapters/agent_runner_terminal_publisher.go#L330)、[P3](internal/adapters/agent_runner_terminal_publisher_test.go#L1393)、[P4](internal/adapters/agent_runner_terminal_publisher_test.go#L1463) | 用已有故障接口验收：确认故障仍在时，不完整链重放必须再次阻断且无新 C/closure；解除故障后才补齐，条目数仍为一。完整链对照须区分“执行了确认”与“直接返回旧 closure”。 |
| M-3 | Medium | **② 升级授权在交接材料中出现矛盾。** 方案 r1 称「② 首轮若因方案书自身缺陷」被打回即可按预授权升级，r2 又称该转述与起跑原文逐字一致。实际裁定要求⑦复审额度用尽、残余敞口较大且裁定需派②。未见实际误升档。 | [方案 r1](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r1.md#L270)、[方案 r2](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r2.md#L52)、[起跑原文](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-briefing.md#L138) | 在交接材料显式作废旧触发句，指向裁定和 ADR-071。不改裁定、不据旧句派单。 |
| M-4 | Medium | **最终保护面证据未完整材料化。** fix4 后有八件及指定目录的 `--stat` 空输出；治理文档状态、零改动哈希及索引检查的可见记录较早。没有完整最终差异，不能独立确认保护面和既有测试只追加的全部断言。 | [最终态保护面](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-state.md#L16)、[③ 哈希与索引读数](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/03-verify/tester-report-r1.md#L32) | 主控随整改物落盘相对同一 HEAD 的最终 diff、未跟踪清单、保护面状态和哈希对照；索引检查注明是否已有暂存。 |
| L-1 | Low | P5 实测的是零值 ack 拒收，不覆盖 publisher 收到不匹配 ack 的分支。当前冻结实现成功时从同一 `local.EntryHash` 构造 outcome 和 ack。 | [P5](internal/adapters/agent_runner_terminal_publisher_test.go#L1491)、[Settle](internal/tickets/durable_cost_ledger.go#L226)、[确认门](internal/adapters/agent_runner_terminal_publisher.go#L388) | 如实登记测试收窄，不为构造当前不可达状态扩大生产接口。 |

## ③ 四项审查

- **安全性：H-1 未闭合。** 稳定路径上确有 `Abs/Clean → Lstat → regular/单链接 → EvalSymlinks`；只读入口在读字节前做 `os.SameFile`，Unix 使用 `O_NOFOLLOW`、`O_NONBLOCK`、`O_CLOEXEC`，Unix `Stat_t.Nlink` 与 Windows 句柄查询失败均拒绝。账本预先缺失不取锁，锁内缺失不创建或重发，七字段身份仍复核。锁序为顺序守卫 → 实例互斥 → 旁路文件锁，未与 replay store 锁嵌套。CLI 的 `ctx` 传到打开及终局重放结算；`Close` 只关闭实例，不删快照或锁文件。 [路径门](internal/tickets/durable_cost_ledger_path.go#L115) · [锁序](internal/tickets/durable_cost_ledger.go#L321) · [关闭](internal/tickets/durable_cost_ledger.go#L179)
- **架构一致性：候选 A 写侧接线成立。** 生产 CLI 读取并绑定既有账本，同一 sink 透传至 task publisher；观察钩子仅测试赋值，生产为 nil。非 nil sink 不双写，`Settle` 错误或 ack 拒绝均不继续发布 C/closure，不撤销已可见快照；nil-sink 兼容。`cost report --ledger`、`--run-dir` 沿用原路径和解码器；`c6slot` 仍为三条。P39 §4 的 Windows 目录屏障只照录：冻结后端仍为 no-op，注入测试不能升级实际耐久等级。 [CLI](internal/console/cli.go#L773) · [装配](internal/console/runtime_agent.go#L1878) · [发布](internal/adapters/agent_runner_terminal_publisher.go#L384) · [报告读取](internal/console/cost.go#L106) · [C6 登记](internal/adapters/agent_runner_replay_store_c6_evidence.go#L76) · [P39 §4](docs/validation/p39-durable-budget.md#L43)
- **完整性：实现主线已接通，验收仍有未证项。** 落盘 settlement、既有幂等键、sequence 连续、重开重载、同键不追加、异键拒绝及 unknown 结束 outstanding 但仍占共享上限，均有最终代码与相应测试断言支撑。读取兼容有既有 CLI 回归和共用解码器证据，无新写入→CLI 的直接组合用例。P133 R-1/R-8 继续挂账，未并入。冻结八件及 `schemas`、`testdata`、`tools`、`cmd`、`.github` 有最终空输出；`CONTRACTS` 双语及其余治理面按 M-4 收口。 [结算键](internal/adapters/agent_runner_terminal_record.go#L302) · [unknown 占用](internal/tickets/cost.go#L759) · [目标边界](docs/t027/REMAINING_SLICES.md#L3775)
- **机械读数：** fix4 后 gofmt 空，build、vet、Linux 对向 vet、`c6slot` vet 均为 0；Windows 全量测试 15 个 `ok`、0 `FAIL`。npm 契约 4/4，源码断言 fixtureCount=157；工作树 `TOTAL_FAIL=0`、`G4b unknown=[]`。SELFTEST 849/849 有基线与③重跑记录；schemas 38、契约文件 17、门表/CONTRACTS/准则双语摘要及 gates 清单 101 项零失配有③记录。不能用这些读数代替⑨最终三作用域、暂存检查或 Ubuntu 原生/Race。 [npm 断言](tools/contracts/contracts.test.js#L89) · [SELFTEST](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/selftest-baseline.txt#L854) · [最终工作树门禁](tmp/P145-S2-COST-LEDGER-PERSISTENCE/gate-after-fix4-tree.txt#L52)
- **测试反例：M-1、M-2 未闭合。** T1–T7 分别能区分规范落盘、初始缺失、身份漂移、跨重开幂等、两类冲突、unknown 占用和三态故障；T8 断言一胜一拒，但定时起跑不证明两进程确实重叠；T9 检查锁/marker 稳定。T11/T12 检查绝对路径与静态终名链接；T13 钉 realpath 和稳定别名重放，硬链接是 T15，另有 T14 FIFO、T16 安全读取。后三类不覆盖锁前后对象变化；链接用例可跳过，现有全包日志不能证明 Windows 链接子例或 Unix FIFO 实际执行。P1/P2 能区分落盘不双写及未提交不发布；P3/P4、P5 边界见表。C1 钉 options→publisher，C2 钉 CLI→options，③ r2 的 `-overlay` 实测仅 C2 变红。既有 publisher 51、durable 13 的零改动有③/④记录，最终差异凭证须按 M-4 补齐。 [T8](internal/tickets/durable_cost_ledger_path_test.go#L807) · [T13](internal/tickets/durable_cost_ledger_path_test.go#L1087) · [T15](internal/tickets/durable_cost_ledger_path_test.go#L1165) · [C2](internal/console/p145_cost_ledger_sink_wiring_test.go#L159) · [变异日志](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/03-verify/tester-report-r2.md#L64)

## ④ ⑥ 发现处置裁定

| 发现 | 独立裁定 |
|---|---|
| r1 F-1 Medium | **fix2 已闭合生产创建分支。** `openExistingLocked` 缺失即拒，不调用 `bootstrap`、不写 `.init` 或重发 Initial；锁前后消失可留下 `.lock`。公开入口的回归断言仍需 M-1。 |
| r2 finding 2 Medium | **fix3 闭合初始路径校验和相对路径归一。** fix4 补齐稳定父目录别名与静态硬链接；预检对象和实际锁内读取未绑定，不能把改动写成完整的运行期路径证明。 |
| r3 findings 1–3 | **部分闭合。** ① CLI 初读不再绕过防护；Windows 句柄及锁内首次读取剩 H-1。② 账本、根、锁统一取 resolved realpath，原 caller spelling 分流已修；打开返回后的真实路径组件替换仍属明示的冻结残余，不扩大本片。③ 预检时硬链接及查询失败已拒；静态 T15 不证明实际读取对象的链接状态仍相同，归 H-1。 |
| r2 finding 1 High | **接受为候选 A 范围外的后续片观察，不是本片写侧缺陷。** Admission 与 dispatcher 每次重读可见磁盘快照，reconfirmer 收到该次结果；它们不证明 durable 确认前缀，不应写成已实现 P39 完整形态。Publisher 的旧快照可能误拒；若它放行而盘上已结算或冲突，锁内 `Settle` 仍拒，不能据旧预检发布 C/closure。 [方案 §4.4](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r1.md#L155) · [读源](internal/console/runtime_agent.go#L1788) · [重确认](internal/adapters/agent_runner_replay_dispatcher.go#L289) · [预检](internal/adapters/agent_runner_terminal_publisher.go#L155) |

⑥ 三读均为 `INDEPENDENT SCAN: FINDINGS`，额度 3/3，不补跑、不改记 PASS。按 [§7.2.2](docs/DELIVERY_DIRECTIVE.md#L831) 与 [§7.8.5](docs/DELIVERY_DIRECTIVE.md#L942)，保留各轮原结论及回执，由⑦逐项验收整改；⑨可补独立佐证，不能替代⑦复审。首读输入附有中间清单，本读只用其核对处置，不计为盲审。

## ⑤ 偏离与文档一致性

- **D-1 / A-1：** [偏离日志](tmp/P145-S2-COST-LEDGER-PERSISTENCE/deviation-log.md#L3)与 [③ r2 主控注记](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/03-verify/tester-report-r2.md#L6)一致：误删违反⑧c 前只增不删，D=1；六件回执已重建。A-1 为短暂覆盖后恢复，不能把重建件当原始件，但未见这两项改变代码结论。目录实列 **13 件，不是 12 件**：① 2、② 5、③ 2、⑤ 1、⑥ 3；各阶段不同、六字段均可见。⑧应按实数注明重建来源。
- **ADR 与台账：** [ADR-071 中文](docs/ADR_REGISTER.md#L82)和[英文](docs/ADR_REGISTER_EN.md#L83)记录四要素、Sol Max 1+2、Neon Extra High 交叉 1、低于 M 档 1+4 的用户裁定及不得作先例。②未触发升级，旧交接口径按 M-3 更正。[台账](docs/t027/REMAINING_SLICES.md#L3793)已记 a–e 与①余 1 读用完；仍为进行中，不得提前标完成。I-3 成立：[DEV_PLAN 中文](docs/DEV_PLAN.md#L249)及[英文](docs/DEV_PLAN_EN.md#L250)仍写停点 1 待裁，⑧须双语更新。
- **归档：** [MANIFEST](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/MANIFEST.md#L9)与 [SHA256SUMS](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/SHA256SUMS.txt)各列 31 个载荷；加两件元数据与门禁 33 路径相符，G8-b 已通过。该读数属于当前阶段包，不覆盖本报告落盘后的最终字节；⑧b 须重算。

## ⑥ 终审结论

1 项 High、4 项 Medium。按原范围整改后交⑦第 2 读；如仍未收敛，第 3 读只核修复 diff、前轮发现和机械证据。不得自行加读、升档或扩写冻结面。

FINAL REVIEW: FINDINGS
