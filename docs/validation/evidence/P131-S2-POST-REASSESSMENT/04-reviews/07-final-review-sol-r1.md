核对完成：三门的建议结论有依据，但报告把几项待取证事项写成了已完成，停点转录和盲审窗口计数也有偏差；终审会把这些发现与门状态分开列明。

FINAL REVIEW: FINDINGS

## Section A 范围

P131 ⑦ 主读第 1 轮。仅核对双语报告全文、步骤 0、① 方案、停点 1 裁定、③ 首读及处置件，以及指定基线。未读取外部审查记录，未执行命令或探针，未改动文件。三门建议方向有据；本结论为**建议态、待用户裁定、不构成门表更新**。

## Section B 发现

| 编号 | 级别 | 位置 | 问题 | 修改建议 |
|---|---|---|---|---|
| M1 | Medium | [双语报告 §6](docs/validation/p131-s2-post-reassessment.md#L134) | 把门表五件证据写成已证，但 [P131 步骤 0](tmp/P131-S2-POST-REASSESSMENT/00-step0/step0-baseline.md) 未列两文件的哈希、字节数、LF；§6 又说明原始输出待 ⑨ 落盘。清单不含两路径及历史数值一致，不等于本片前后机械核验通过。 | 数值标为 P125 历史参照；区分已见的清单与声明、待证的 diff/路径清单/前后读数。⑨ 若从固定基线补取，标明取证时点，不补写成步骤 0 已实测。 |
| M2 | Medium | [§7](docs/validation/p131-s2-post-reassessment.md#L138)、[§9](docs/validation/p131-s2-post-reassessment.md#L217)、[§11](docs/validation/p131-s2-post-reassessment.md#L235)、[§15](docs/validation/p131-s2-post-reassessment.md#L326) | §7 称结果已逐字归档，同节却标若干环节尚未运行；§15 又把待回填路径列作结论。§9、§11 给出尚待 ⑨ 的成功值或零命中，标题和收口还写成已停于 ⑩。 | 同步区分「已落盘」「待执行／待回填」「预期判据」。只有对应原始证据落盘后才填结果；未到 ⑩ 时写「拟停于 ⑩」。 |
| M3 | Medium | [§2 e](docs/validation/p131-s2-post-reassessment.md#L35) | 用「新窗第 2 片」解释未满 4，将必抽的 P131 计入比例窗口；[准则 §7.7](docs/DELIVERY_DIRECTIVE.md#L901) 只计**非必抽**正式切片。此次不叠加的结果不变，但会使后续窗口提前触发。 | 写明 P130 为新窗首个计数项；P131 因身份语义必抽，另计一次盲审，不推进比例窗口。 |
| M4 | Medium | [§12](docs/validation/p131-s2-post-reassessment.md#L246)、[英文镜像](docs/validation/p131-s2-post-reassessment_EN.md#L246) | 「前两项保留入证据包并采纳」同时涵盖代裁记录和 ③ 产物，与停点原文「代裁无效、不得作先例」冲突，也与本节 D-1 行冲突。 | 拆写：代裁记录仅留痕；**仅** ③ 首读及处置件获采纳，不重派；草稿作废重写，脚本留至 ⑧c；维持单列 `D = 1`。 |
| M5 | Medium | [§5.1](docs/validation/p131-s2-post-reassessment.md#L75)、[§5.3](docs/validation/p131-s2-post-reassessment.md#L98)、[§5.4](docs/validation/p131-s2-post-reassessment.md#L109) | P2 行只写 C1 阻断原因，未保留 P124 的完整正向判据；反例①未明写 restricted 旁证不覆盖 dedicated ACL 生产供给，反证③又用历史 S1 拒因恒同解释未见供给后反例。当前 `false` 正确，但证据适用范围不够清楚。 | 补齐「受管身份 guard 预检 0 rights 且返回 nil、真实 Step 6b 通过、真实 dispatch」。明确 P127 ③ 同时约束 P2 和 P3 ③–⑦，不等于 P3；P124 提升回传仅闭合历史补证，不证明 P127 生产准入。反证③以未见生产供给后证据为由，不用旧样本排除新反例。 |
| M6 | Medium | [§7 内嵌转录](docs/validation/p131-s2-post-reassessment.md#L156) | 未附外部审查清单，但给首读的报告全文内嵌了 ⑥ 的 `PASS`、核对项和推翻条件。按[准则 §7.3](docs/DELIVERY_DIRECTIVE.md#L840)，不能把未附外件记成内容也已隔离。 | 如实登记首读材料的暴露范围。保留交付稿的 `sixstage` 原文；需严格隔离的审查应使用不带前轮意见的输入视图。是否补读交用户裁定，不自行加轮。 |
| L1 | Low | [§2](docs/validation/p131-s2-post-reassessment.md#L25)、[§3](docs/validation/p131-s2-post-reassessment.md#L39)、[§4](docs/validation/p131-s2-post-reassessment.md#L55) | 中文 §2 写「四前置」，英文不计数，§3 实核五项。备料清单未明写 P80 的「S2 解锁后」时序；§4 给了依赖链，但未写出 v111 的合成门原判据。 | 写「四组、拆核五项，其中四项未满足」；把 S2 解锁、重评通过和产品所有者四要素批准分开。补明 S-G7 仍须全 AT 通过、T018 完成、RFC §14 各项退出条件满足。 |

## Section C 证据与推理

- 读取主控落盘的 [P80 §7](docs/validation/sg6-gatelevel-consolidate.md#L85)、[v111 门表](docs/t027/CHECKLIST_v111.md#L166) 和 [S1 Exit 门表](docs/validation/s1-exit.md#L52)：S-G5 五项中仅 P79 独立安全补评满足，不是门表的 T017「独立评审 PASS」。S-G1、S-G8、T027、AT-23 四项均不足；S-G7 的依赖也未齐。建议 S-G5 保持第一步，S-G7 维持不可达、不重评。
- 读取主控落盘的 [P127 三前置](docs/validation/s2-assembly-identity-wiring-2.md#L19) 和 [P124 判定式](docs/validation/s2-sg8-revalidation-2.md#L32)：C1 的真／假／假不是 P1/P2/P3 的真值。P127 ①只补观测接入，生产仍为 `current`，P1 的装配实际使用仍假；P2 无真实准入派发；P3 ①仅证可用性、②为 R-1、③–⑦ 结构性不可执行，不是运行失败或通过。三因子均不成立，建议 S-G8 维持 `blocked`。
- 读取主控落盘的 [P124 四反例](docs/validation/s2-sg8-revalidation-2.md#L54)、[回传记录](docs/validation/s2-sg8-revalidation-2.md#L111) 和 [v111 收尾注记](docs/t027/CHECKLIST_v111.md#L148)：反例①以 2026-12-17 回传终态为准，`ok=true`、三腿 `0/0/0`、`guardA1Pass=7`、残留零；②是身份不回落证据；③只证同实例确定、拒因恒同；④只限 Windows 本机，不外推 Linux 运行或跨主机等价。P124 冻结件不追改。
- 读取主控落盘的 [停点裁定](tmp/P131-S2-POST-REASSESSMENT/02-stop1/02-stop1-ruling.md)、[③ 首读](tmp/P131-S2-POST-REASSESSMENT/03-verify/03-tester-report.md) 和 [处置件](tmp/P131-S2-POST-REASSESSMENT/03-verify/tester-findings-disposition.md)：a–e 全采，⑦ 案 A 主读 `1+4`、Neon 同环交叉一次；第四次复审仅核第三次的 Medium+ 闭合。③ 的一项 Medium、四项 Low 留作首读；「同名不同体」是保留的裁定用语，不是 P127 的原文字面命名。
- 读取主控落盘的 [P125 §6](docs/validation/s2-gate-reassessment.md) 与 [P131 §6](docs/validation/p131-s2-post-reassessment.md#L127)：两处记录值相同。CN 为 `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`、10221 字节、76 LF；EN 为 `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`、11792 字节、76 LF。这是文本对照，不是本片重算。

## Section D 可证伪性审计

- **解锁证据**：真实装配切换到受管身份、P2 完整实证、七项均可执行且通过，方可把合取式重评为 `true`。任一因子的新证据只改变该因子，不自动改门。S-G5、S-G7 仍各按其前置核对。
- **四条反证**：若后续证据显示受管进程用了操作员令牌、guard 判操作员令牌却返回 `nil`、生产 ACL 供给后仍 `REFUSED` 且拒因不可复现，或真实 Step 6b 通过后仍有任一口径不可执行，须重开相应判断。当前未命中不等于验证了这些场景。
- **门表守恒**：任一门表路径出现工作区或暂存差异，或相对固定基线的哈希、字节数、LF 任一不符，即推翻零改动声明；缺原始证据则只能标待证。

## Section E 无法验证与推翻条件

本轮无法独立验证磁盘字节、Git 差异、双语六形状与 numstat、实际派单及盲审顺序、⑨ 门禁或 ⑧c 清理结果；也未复核 P124 提升回传的原始日志。主控应以实际落盘证据闭合这些事项，再提交修订稿复审；本读不代行放行或批准。
