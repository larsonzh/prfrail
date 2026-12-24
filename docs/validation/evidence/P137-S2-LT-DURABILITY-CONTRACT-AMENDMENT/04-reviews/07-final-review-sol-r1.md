FINAL REVIEW: FINDINGS

**结论摘要**
P137 已落盘 S1 的协议修订；六处改动、A-1 和 C6 定义句均已核对，原盲审 Medium 已闭合。本轮另发现 **1 项协议 Medium、1 项审查流程 Medium**：扩展 C6 定义后，原分层句可被读成「L/T 未取证，R/C 也不得解除拒绝」；⑥ 两轮均有发现却标为 `PASS`。**本轮不能签认 B1 前置 (i) 已闭环，不可进入 ⑧a。**

**逐项核验**

| 核验项 | 判定 |
|---|---|
| 停点 1 / S1 | 符合。只把 `launch-intent`、`terminal-intent` 纳入 C6；identity、closure 和其它 store-local 记录仍禁迁。有效空槽及未提交中间态读作 `absent`；已持久化分配所要求的槽缺失仍按 corruption 处理。 |
| 允许集与三要件 | [附件 C](docs/CONTRACTS.md#L310) 只扩展表头，五切点、两场景、表体和选表规则不变。R/C、L、T 按各自记录类复算；槽阶段注入、同类实测载荷的区分力门、逐轮机制令牌及变异臂拒收均落盘。[P136 的 50 轮](docs/validation/p136-s2-launch-terminal-durability.md#L56) 既不是槽注入，也未建立机制证据或区分力，不得外推；B3b 的 C2 前提限定和不整体升级结论不变。 |
| 六处改动与双语守恒 | **接受改动 4/5 的语义等价压缩**。4 省略标签但不省要件；5 只改覆盖括注，三态、默认 `unproven` 和解锁限制仍由原段承载。所列守恒句逐字保留，CN/EN 新增语义对应，EN 表头句号已补。R1-01 是**原句未改、引用范围变了**，不是双语失配。 |
| 改动范围 | Git 回显中合同各 `+4/-4`；ADR-064 各 `+1/-0`、DEV_PLAN 各 `+2/-0`、台账各 `+29/-1`。未见准则 v1.99、门表、schemas、fixtures（157）、生产代码、解析器、`tools/gates/**` 或冻结件越界。P138/P139 仅登记，未启动；无 S-G1/S-G8 解锁或平台升级宣称。 |
| 审查链 | ③ 1、⑤ 2、⑥ 2、盲审 1、GLM 3 均有产出和回执。C6 定义已与接缝、预建全集和 A-1 对齐，⑤/⑥ r2 均复核了盲审整改。**⑥ 有实质产出，不等于输出契约通过**。Neon 尚无本轮交叉结论，不能计为已完成。 |
| 差异、哈希与归档 | [固化差异](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff) 与四对变更锚点吻合。[修订记录](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md#L11) 的改前摘要与 P126 冻结值一致；⑤/⑥ r2 留档的改后摘要为 CN `e586b813…`、EN `a26f25fd…`。本轮未重新计算完整 SHA256。十件回执均在，两件 GLM 缺精确时刻。MANIFEST/SHA256SUMS 未建是 **⑧a 待办，不计缺陷**；三作用域 `TOTAL_FAIL=0`、`SELFTEST 849/849` 是起跑基线，不是 ⑨ 终态。 |

**发现清单**

| 编号 | 严重度 | 定位与证据 | 必须修复？ | 建议 |
|---|---|---|---|---|
| R1-01 | Medium | [B1 按证据覆盖类解除拒绝](docs/CONTRACTS.md#L245)；[C6 分层句](docs/CONTRACTS.md#L247)及 [EN](docs/CONTRACTS_EN.md#L241)仍写「C6 取证完成前」三项均拒绝。反例是 [P136 已记录的 R/C 单类接线](docs/validation/p136-s2-launch-terminal-durability.md#L87)：R/C 前置已满足而 L/T 未取证时，整组解读会重新阻断 `first-dispatch`。 | yes | 在已改的双语覆盖括注限定「C6 取证完成按相关记录类分别判定」，保留分层守恒句及其它前置。复审核「仅 R/C 已满足前置」时不新增 R/C 拒绝，同时 L/T 不放行。 |
| R1-02 | Medium | [⑥ r1](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/06-independent-scan-r1.md#L4)、[r2](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/06-independent-scan-r2.md#L4) 的 Section B 均有 Low，却都标 `PASS`；D 未给逐项可证伪核验，E 未写何证据可推翻结论。不符合[准则 §7.2.2](docs/DELIVERY_DIRECTIVE.md#L817)及[附录 B.6](docs/DELIVERY_DIRECTIVE.md#L1721)。 | yes | 保留逐字原文，在围栏外登记「两次实派、两次格式偏离、⑥ 不宣告通过」；保留有效线索，按 §7.2.2 由 ⑦ 闭环。不改写原结论、不擅自加轮。 |
| R1-03 | Low | [③](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/03-verify/tester-report.md#L29) 末行 `TEST: DONE` 属[§4.1 闭集](docs/DELIVERY_DIRECTIVE.md#L461)，首行 `TEST: PASS WITH FINDINGS` 不属。照录合理，但修订记录称「以首行为准」不妥。盲审原文也未见闭集末行。 | yes | 原文不动，分列「正式结论 `TEST: DONE`」与「实质核验列 7 Low」；盲审如实记格式偏离及两项实质发现，不因此加轮。 |
| R1-04 | Low | [GLM batch 2](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch2.json#L5)、[batch 3](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch3.json#L5) 的 `startedAt` 只有日期。逐次文件存在，但 [OB-161](docs/DELIVERY_DIRECTIVE.md#L1313) 的计量值未全。 | yes | 有会话原始时间戳则溯源补录；不可得则明确登记 `8/10` 精确时刻可核，不以文件时间或估算补造。 |
| R1-05 | Low | [L/T 发布段](docs/CONTRACTS.md#L257)、[终局段](docs/CONTRACTS.md#L263)未就地指向 C6 激活条件；`prebuild-set` 字段形态、同目录按记录类读取的边界未细化。已有激活条件、精确槽路径和非槽记录禁迁规则，三者不构成本片契约冲突。 | no | 转 P138：明确未激活仍走旧路径、激活才按槽头及完整性核验；钉住旧清单重开与缺槽处置，并测试 intent 与 identity/closure 混存时互不误读。 |

**A-1：明确追认。** [A-1](docs/CONTRACTS.md#L243) 是停点 1 a.1「仅新增 L/T 入槽」的机械推论，只同步已激活条件下的发布可见性，不新增激活条件、不扩大迁移范围、不改变拒绝语义。C6 定义句整改同理。追认记于本轮结论，不回写用户裁定原件。

**⑧a：暂不可进入。** 先闭合 R1-01、如实处置 R1-02，再用已授权的 Sol 收窄复审与 Neon 同环交叉核对。此次主读按任务要求读取了前序发现，不应记为符合 [§7.3 首轮硬隔离](docs/DELIVERY_DIRECTIVE.md#L844)；Neon 应使用独立输入包。即使 B1(i) 后续闭合，(ii)/(iii) 也不由本片证明，L/T 继续 `unproven`。本轮未写文件，未重跑测试或门禁。

FINAL REVIEW: FINDINGS
