# P125 S2-GATE-REASSESSMENT · ⑦ 终审主读 r1（GPT-6.2 Sol Max 深度档）

- 角色：⑦ 终审主读 `independent-reviewer`；模型：`GPT-6.2 Sol (copilot)`，Max 深度档；日期：2026-12-16。
- 对象：[CN 权威报告](docs/validation/s2-gate-reassessment.md)、[EN 镜像报告](docs/validation/s2-gate-reassessment_EN.md)及 P125 证据包。全程只读，未修改文件，未提交、未推送，探针 0。

## A 范围
对照停点 1 裁定及 P108、P114、P121、P122、P124、v105、ADR 和准则 v1.96，核查门级建议、零改动边界、双语形态与交付证据。证据包实见 16 件，其中 `04-reviews/` 为 4 件，不是任务描述中的 5 件。

## B 发现

| 编号 | 严重度 | 位置 | 问题 | 建议修法 |
|---|---|---|---|---|
| F-1 | High | [报告 §9](docs/validation/s2-gate-reassessment.md#L250)、[§11](docs/validation/s2-gate-reassessment.md#L272)、[读数日志](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/09-gate-readings.txt#L1) | 盲审 F-1 仍成立。⑨ 未到是正常时序，但两份报告已把三作用域、门禁和本地验证写成⑨终值；日志明确是④快照，只记本地验证及步骤 0 基线。§6.1 的门表数值有交叉证据，⑨时点标签仍无证据。 | 当前版标明④及实际采样时点。⑨针对最终变更集重跑并归档结果，⑧b 再引用；区分本地 `ci` 作用域与推送后 CI。 |
| F-2 | High | [报告 §7](docs/validation/s2-gate-reassessment.md#L190)、[§9](docs/validation/s2-gate-reassessment.md#L255)、[§13](docs/validation/s2-gate-reassessment.md#L281) | 盲审 F-2 部分关闭，完成态声明仍不成立。清单声明了未落盘的两份包索引及 Sol、Neon 工件，却漏列已落盘的裁定候选、⑤ r2 和三份 GLM 回执。§7 声称逐字归档、§9 声称包已自洽，均早于实物。 | 将后续工件标为阶段计划，不报已归档。按 [准则 §11.3](docs/DELIVERY_DIRECTIVE.md#L1081)归档每次适用派单的实际正文，双语清单与磁盘对账后同轮生成清单及校验和，再核 G7-b、G8-a/b。 |
| F-3 | Medium | [报告 §7](docs/validation/s2-gate-reassessment.md#L173)、[§14](docs/validation/s2-gate-reassessment.md#L309)、[末尾标记](docs/validation/s2-gate-reassessment.md#L328) | 盲审 F-3 部分成立：§7 尚未汇总本轮⑦、⑩偏移此时缺席，都是正常时序；缺陷是未限定 `DOCS: DONE` 的作用范围，并称结论也由 transcript 机械取得，而 transcript 不含结果正文。②未派亦没有偏移可填。 | 将 `DOCS: DONE` 限定为有原文依据的⑧角色回执，不用作整份报告终态。⑧汇总已归档结论及整改状态，②标不适用；⑩再从 transcript 取派单事实并附原始 stdout。 |
| F-4 | Medium | [停点 1 裁定 a](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md#L5)、[报告 §4.5](docs/validation/s2-gate-reassessment.md#L124)、[§4.6](docs/validation/s2-gate-reassessment.md#L130)、[§5](docs/validation/s2-gate-reassessment.md#L138) | 裁定要求每处建议句显式标注。部分建议仅靠总注、表头或「（建议）」短标，例如「须与②③捆绑」及后续路径。通读无自行解锁之意，但不满足逐处标注要求。 | CN/EN 同步逐句或逐建议单元标明「建议、待用户裁定、不构成门表更新」，并写清下一次复验不自动改门。 |
| F-5 | Medium | [报告 §11](docs/validation/s2-gate-reassessment.md#L270)、[准则 §11.3](docs/DELIVERY_DIRECTIVE.md#L1075) | ⑧a 自查的四条不是准则规定的四项，缺机械成本审计、已处置锚点、旧口径搜索、⑥/⑦ Low 与 Info 对照；盲审隔离与输入脱敏也缺可核实记录。此缺口不会由⑨门禁自动补齐。 | 定稿时按准则逐项给出「有／无 + 证据路径或原因」，区分不适用与未验证，保留已处置及未处置发现。 |
| F-6 | Low | [报告 §3.4](docs/validation/s2-gate-reassessment.md#L68)、[§4.2](docs/validation/s2-gate-reassessment.md#L88)、[§6.2](docs/validation/s2-gate-reassessment.md#L159) | §3.4 是忠实转述而非逐字引文，§4.2 是逐项摘录而非原表照录；§6.2 称门表路径仅在本节与 §10 提及，但 §3.1 已引用 CN 路径。 | 改称「转述／摘录」；零改动证明只声明工件清单不含两路径，不限定正文引用位置。 |

## C 证据与推理

- **S-G1：支持建议维持「不通过」。** [v105 门级判据](docs/t027/CHECKLIST_v105.md#L159)与 [ADR-046](docs/ADR_REGISTER.md#L57)采用 Q2=(a) 字面口径。[P121](docs/validation/s2-sg8-revalidation.md#L40)、[P122 §4](docs/validation/s2-pre-reassessment.md#L59)及 P124 没有提供真实启动、run 级准入或计费闭环；S1 Exit 的 AT-23 阶段 1 条件闭合只是历史依据，不能替代门级判据。
- **S-G8：支持建议维持 `blocked`。** [P114 §4](docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md#L62)与 [P124 §3](docs/validation/s2-sg8-revalidation-2.md#L32)逐因子一致：P1 只有装配透传，生产无选择面、Step 6b 仍观测 current；P2 restricted 预检只证半面，未证 Step 6b 通过与真实派发，Windows 耐久门和 Linux 非 current 拒绝各自有锚；P3 按 [P108 七项口径](docs/validation/s2-enforcement-hookup.md#L70)仅①可用性通过，② R-1，③–⑦结构性不可执行。`P1 ∧ P2 ∧ P3 = false`。P124 的探针 1/20 和 `DURATION_MS=19985` 未被算作 P125 实测。
- **反例及后续建议。** [P124 §5](docs/validation/s2-sg8-revalidation-2.md#L54)支持① restricted 2/2、dedicated UNCOVERED/pending 且不重测；② 30 PASS / 2 SKIP，不把提升面写成通过；③按裁定 b 使用同实例确定性与拒因恒同，P114 原摘要口径仅为历史，FileID 不支持跨实例恒等；④无跨主机等价结论。三缺口与协议先行子片名称同 [P124 §7](docs/validation/s2-sg8-revalidation-2.md#L74)；脚本手段与 Flash 1214 ①⑤ 对照均留用户裁定立片或并入治理片。
- **零改动。** [门表取证](docs/validation/evidence/P125-S2-GATE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt#L6)、报告 §6.1 与 [P122 §8](docs/validation/s2-pre-reassessment.md#L129)的两组完整 SHA256、字节数（CN 10221、EN 11792）及 LF 计数（均 76）一致；取证记录显示工作区和暂存 diff 均空。现有记录未见准则、契约、schema、S-G 断言或门状态改写。P124 保留目录在位；本片记录无 VM、无代理、无提升腿。
- **门禁形态。** 本轮只读搜索确认六形状相等：LF 计数 327、标题位置及级别序列 34 项、`**` 126、`|` 480、空白项 80、反引号 442。G2/G6-4 正文无命中；计数措辞只见于合规的 `sixstage` 原文区。G7-f 的 A–E 顺序、末行闭集值及 Section B 无严重度记录一致；G7-g 可见③行。G7-b 两侧各有 21 条合法 TAB 格式，**格式通过不等于路径可解析**。G4a 单 BOM/LF 与 G4b `unknown=[]` 有前序记录，不视为当前全包终值。

## D 可证伪性

- S-G1 的重评触发需同时见真实 dispatch（permit 认领、R 发布、launch-intent→identity）、`completed` 及计费，再按七项证据审查；单一事件不足。permit 认领和 run-root 标记实际先于 [Step 6b](internal/console/runtime_agent.go#L373)，不可把「本片未发起 run、permit 为 0」外推为任何冻结拒绝均无早期产物。
- S-G8 须分别证真 P1、P2、P3，仍只进入重评，不自动解锁。[P124 §6](docs/validation/s2-sg8-revalidation-2.md#L65)四条均未命中：无在途进程，不适用①；无证据表明②操作员令牌被判 nil 或③供给后拒因不可复现；④的 Step 6b 通过前提未成立。任一条件真实触发即推翻相应断言，S-G8 仍为 `blocked`。

## E 无法验证与推翻条件

本轮未重跑 Git、字节哈希、测试或门禁。步骤 0 三份日志均为 `TOTAL_FAIL=0`（tree/index `changed=0`、本地 ci `changed=4`）；④日志记录 SELFTEST 849/849、Go 构建及检查退出 0、npm 4 项通过，`157` 是[夹具计数断言](tools/contracts/contracts.test.js#L89)，不是测试数。当前不能签证⑨终值、全包编码与新字、索引状态、⑩派单取证或推送后 CI。门表出现非空 diff 或哈希不符即推翻零改动证明；提升专用身份腿仍为 UNCOVERED，不以历史通过替代本轮证据。

FINAL REVIEW: FINDINGS
