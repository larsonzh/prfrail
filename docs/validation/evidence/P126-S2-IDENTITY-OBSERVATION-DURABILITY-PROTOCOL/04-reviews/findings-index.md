# P126 发现索引（findings-index）

- 切片：P126 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`（S2 协议先行 · CONTRACTS 修订 · docs-only）
- 时点：2026-12-17（⑧b 定稿；用户 2026-12-17 停止裁定后）
- 用途：Neon 交叉 N-1…N-7、⑦ r1/r2/r3/r4、⑥ r1/r2/r3、③、⑤ r1/r2、盲审的全部发现逐项闭合索引。
- 口径：Neon 项按用户 2026-12-17 裁定逐项修复、免复读（P124 裁定 B 先例）、独立性降低、机械核验 + 顾问复核 + ⑨ 门禁覆盖、不得作先例；⑦ r4 为 1+3 额度内第 4 读（输入收窄 = 四项残余修复 diff + r3 原文 + 机械读数）。

## 1 主索引

| 编号 | 来源 | 级别 | 摘要 | 处置 | 闭合状态 |
|---|---|---|---|---|---|
| T-1 | ③ 契约事实核对 | Low | A4 插入位置与记录描述不一致（文本逐字一致） | 已整改：A4 移至段尾（修订记录 §6） | 已修复 |
| T-2 | ③ 契约事实核对 | Low | EN 两处语法瑕疵（分号后大写、zero value is） | 已整改（修订记录 §6） | 已修复 |
| P1-L1 | ⑤ r1 预审 | Low | A2 对证失败对象未显式钉死 | 采用案逐字文本不改；登记为后续实现片输入风险 | 记录在案（不改） |
| P1-L2 | ⑤ r1 预审 | Low | C1 的 Step 6b 无定义/出处指针 | 同上 | 记录在案（不改） |
| P1-L3 | ⑤ r1 预审 | Low | B1「当前契约形态 = C6 槽容器」歧义 | 同上 | 记录在案（不改） |
| P1-L4 | ⑤ r1 预审 | Low | A4 括号语序 | 同上 | 记录在案（不改） |
| P1-I1 | ⑤ r1 预审 | Info | 修订记录旧行号混用 | 记录在案（hunk 头可消歧） | 记录在案 |
| P1-I2 | ⑤ r1 预审 | Info | ③ 测试报告停留于 Low 整改前状态 | 由 ⑧a 报告按整改后表述 | 已闭合 |
| P2-I1 | ⑤ r2 预审 | Info | A2 CN/EN 第四失败例构造不对称 | ⑦ r2 已修 EN（无条件 fail-closed）；⑦ r3 再改三态 | 已闭合 |
| P2-I2 | ⑤ r2 预审 | Info | 「准入判据」为指针性术语 | 指针明确、CN/EN 成对一致 | 已核查（无需改动） |
| P2-I3 | ⑤ r2 预审 | Info | A1 保留句与 A2 相容性依赖 A3 前提 | 当前一致 | 已核查（无需改动） |
| P2-I4 | ⑤ r2 预审 | Info | index 作用域未在复审时点声明 | 属证据时序；⑨ 终态取证 | 已闭合，见 gate-final |
| S6-1 | ⑥ r1 独立扫描 | Medium | C1 未显式纳入 A5 的受管身份 ACL 供给与 REFUSED 前置 | 已整改为三条前置（修订记录 §7）；r2 复核闭合 | 已修复 |
| S6-2 | ⑥ r2 独立扫描 | Low | 修订记录 numstat 排版误记 | 已整改为 7 5 docs/CONTRACTS*.md（修订记录 §6） | 已修复 |
| S6-3 | ⑥ r3 独立扫描 | — | 无发现（INDEPENDENT SCAN: PASS） | 逐字转录见报告 §7.4 | 已通过 |
| BL-1 | 盲审 | Info | 守恒与 hunk 范围（:228/:233/:247 未触碰） | 已核查、非问题，无需改动 | 已核查（无需改动） |
| BL-2 | 盲审 | Info | 四槽域 :2 语义与跨版本摘要不等式 | 同上 | 已核查（无需改动） |
| BL-3 | 盲审 | Info | C1 三前置 + fail-closed | 同上 | 已核查（无需改动） |
| BL-4 | 盲审 | Info | B1 四重否定保险 | 同上 | 已核查（无需改动） |
| BL-5 | 盲审 | Info | C6 判定路径未触碰 | 同上 | 已核查（无需改动） |
| BL-6 | 盲审 | Info | numstat 对称与双语等价 | 同上 | 已核查（无需改动） |
| BL-7 | 盲审 | Info | 门禁与本地验证读数一致 | 同上 | 已核查（无需改动） |
| BL-8 | 盲审 | Info | 输入包与准则 §11.1/§11.3/§13.1.18 一致 | 同上 | 已核查（无需改动） |
| R1-1 | ⑦ r1 | High | A5/C1 把同一 REFUSED 同时用作拒绝证据与准入证据 | 已整改为准入判据（修订记录 §8） | 已修复 |
| R1-2 | ⑦ r1 | High | A2 以摘要缺失推定未接入，无法区分旧锚与漏封存 | 已整改（修订记录 §8） | 已修复 |
| R1-3 | ⑦ r1 | Medium | B2 拒绝期限弱于 B1 全量前置 | 已整改（修订记录 §8） | 已修复 |
| R1-4 | ⑦ r1 | Medium | 快照只证 tree，缺三作用域原文与六形状对照 | 已闭合，见 `05-gates/gate-final-{tree,index}.txt` | 已闭合，见 gate-final |
| R1-I1 | ⑦ r1 | Info | 守恒（VM 等价句、四槽域 :2、C6 判定路径） | 已核查，无需改动 | 已核查（无需改动） |
| R1-I2 | ⑦ r1 | Info | 三缺口联动与冻结 | 已核查，无需改动 | 已核查（无需改动） |
| R1-I3 | ⑦ r1 | Info | 制品与基线 | 已核查，无需改动 | 已核查（无需改动） |
| R2-1 | ⑦ r2 | Medium | A2 EN 未完全闭合（unconfirmable wiring-state digest 挂在已知接入前提） | 已整改（修订记录 §9） | 已修复 |
| R2-2 | ⑦ r2 | Medium | Medium-4 部分闭合（ci 非 P126、index 未取证） | 已闭合，见 `05-gates/gate-final-{tree,index}.txt` | 已闭合，见 gate-final |
| R2-3 | ⑦ r2 | Low | A5 缺「供给完成后」时序限定 | 已整改（修订记录 §9） | 已修复 |
| R3-1 | ⑦ r3 | High | A2 会误拒合法旧锚（in all cases 同时修饰摘要缺失） | 已整改为三态区分（修订记录 §10） | 已修复 |
| R3-2 | ⑦ r3 | High | B1 未阻断 C6 证据外推 | 已整改为记录类覆盖边界（修订记录 §10） | 已修复 |
| R3-3 | ⑦ r3 | Medium | ⑨ 最终取证未闭合（归档 r4 tree 仍 changed=4） | 已闭合，见 `05-gates/gate-final-{tree,index}.txt` | 已闭合，见 gate-final |
| R3-4 | ⑦ r3 | Medium | ⑧ 回执缺项（未见 ⑧ 的六字段回执） | 已补 `06-dispatch-receipts/08a-documenter.json` | 已闭合 |
| R4-0 | ⑦ r4 | — | `RE-REVIEW: PASS`（1+3 第 4 读，额度内） | 无发现；r3 两项 High 与两项 Medium 修复确认闭合 | 已通过 |
| N-1 | Neon 交叉 | High | 报告 §7.2 越权宣称闭合、台账标题与状态矛盾且漏计 1 条 Medium | §7.2 与台账 P126 段按终态重写；r2 计数修正为 2 Medium + 1 Low | 已修复（用户裁定免复读） |
| N-2 | Neon 交叉 | Medium | 证据包缺 ⑨ 终态与基线文件；报告七处称 GLM batch2–3 未产出 | 补 `05-gates/gate-final-*`；GLM 状态统一为 COMPLETE | 已修复（用户裁定免复读） |
| N-3 | Neon 交叉 | Medium | OB-162 费用口径与 ADR-052「不得作为先例」标注不实 | §18 改为 Copilot credits 口径；删去 ADR-052 标注表述 | 已修复（用户裁定免复读） |
| N-4 | Neon 交叉 | Medium | 回执清单缺已派调用件；§8 缺四条法定自查 | 已补 `06-glm-batch2/3.json`、`08a-documenter.json`；② r2/r3 整改回执未见（历史缺失，如实标注、不补造）；§8 补齐四条 | 已修复（用户裁定免复读） |
| N-5 | Neon 交叉 | Low | 正文残留过程目录路径；§7.4 缺时点注 | 改指证据包路径；§7.4 围栏外加注时点 | 已修复（用户裁定免复读） |
| N-6 | Neon 交叉 | Low | 修订记录 §9 源文件名错引、§1 哈希表未标时点 | 已修正并加注（修订记录 §1/§9/§10） | 已修复（用户裁定免复读） |
| N-7 | Neon 交叉 | Low | EN 术语漏词 `quadruple-negation wording` | 补 `insurance` 与 CN 对齐 | 已修复（用户裁定免复读） |

## 2 旧口径 grep（⑧b 定稿实测）

命令（PowerShell，仓库根执行；文件集 = 报告对 + 台账对）：

    Select-String -Path docs/validation/s2-identity-observation-durability-protocol.md,docs/validation/s2-identity-observation-durability-protocol_EN.md,docs/t027/REMAINING_SLICES.md,docs/t027/REMAINING_SLICES_EN.md -Pattern '<旧口径>'

结果（2026-12-17 ⑧b 定稿时点）：

| 旧口径 | 命中数 | 说明 |
|---|---|---|
| `本稿时点未产出` | 0 | 已清除 |
| `not produced at this draft` | 0 | 已清除 |
| `tmp/P126` | 0 | 正文路径引用已改指证据包 |
| `不占 Copilot 预算` | 0 | 费用口径已按 §18 纠正 |
| `与 ADR-052 落盘` | 0 | 已删去「ADR-052 含不得作为先例标注」表述 |
| `and ADR-052` | 0 | 同上（EN） |
| `quadruple-negation wording` | 2 | 仅余 Neon N-7 发现行的引用（CN/EN 各 1），非正文术语 |
| `未取证` | 1 | 仅余 ⑦ r2 发现行对历史问题的叙述 |

> 结果路径 = 本文件（`04-reviews/findings-index.md`）§2；未单独落盘其它 grep 输出件。
