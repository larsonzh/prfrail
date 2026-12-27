# P143 ⑦ 终审 r2（硬隔离首读替代）

原始转录确认候选是离线 stub，usage 工件也不能证明结算。现有证据支持维持「不通过」的建议；授权边界冲突、引用勘误和预期的 G8-a 红项会分别列明。

**一、审查范围与方法**
按隔离输入 §1–§3 审查 27 个文件的暂存 diff 快照，抽核契约原文、P142 原始工件、基线摘要及 ④ 门禁留档。未修改文件，未运行构建、测试、门禁或探针，未提交或推送。

**二、发现表**

| 编号 | 级别 | 位置 | 说明 | 修法建议 |
|---|---|---|---|---|
| R2-1 | Medium | [方案 §9](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/01-plan/01-proposal-r1.md#L120)、[台账授权](docs/t027/REMAINING_SLICES.md#L3718) | 把门禁词表列为「按需」可改，与隔离定义禁止修改 `tools/gates/**` 冲突。快照未见实际改动。 | 双语登记明确词表只读、遇 `unknown` 停报；确需修改时另行授权。 |
| R2-2 | Low | [隔离输入 §1](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/04-reviews/07-isolated-input.md#L16) | 将三因子和触发条件结论错列为裁定 b。两者属 a；b 是采纳双语等价与守恒计划。台账及 ADR-069 未沿用此错误。 | 按[裁定转录](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-ruling.md#L20)勘误摘录。 |
| R2-3 | Low | [方案计费因子](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/01-plan/01-proposal-r1.md#L34) | 「终局未结算」误引 P142 §1，原句在 [P142 §5.1](docs/validation/p142-s2-sg8-revalidation-3.md#L145)。计费结论本身有工件支持。 | 更正章节，保留 §3.4 ⑤ 与成本台账锚点。 |
| R2-4 | Info | [④ index 门禁留档](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/05-gates/gate-index-04.txt#L40) | `TOTAL_FAIL=1`，唯一失败项为未封包的 G8-a，属预期中段状态，不阻断本读。 | ⑧a 封包后由 ⑨ 复核，不将④写作门禁全绿。 |

**三、核对通过项**
- 方案仅建议 S-G1 维持「不通过」，待用户裁定，不更新门表、不附加 PARTIAL 类状态、不宣称 S-G1/S-G8 解锁；符合 [v105 门行](docs/t027/CHECKLIST_v105.md#L159)与 [ADR-046](docs/ADR_REGISTER.md#L57)。
- [P125 三因子](docs/validation/s2-gate-reassessment.md#L54)均不成立。[P122 §4](docs/validation/s2-pre-reassessment.md#L64)前置 P123/P127、permit 认领和 R 发布已满足；identity 发布失败，无 completed、无结算，P3 七项未全通过。P142 的离线 stub、usage 和 L/T intent proven 均未被外推为真实候选准入或计费。
- 快照不含门表、CONTRACTS、准则或其他禁改路径；门表和 CONTRACTS 双语四份 SHA256 的步骤 0 与 ③ 留档相符。台账、DEV_PLAN、ADR-069 均已登记，CN/EN 分别对称新增 26、1、1 行。
- 步骤 0 三作用域留档均为 `TOTAL_FAIL=0`；④ 留档为 SELFTEST 849/849、两套 Go 测试各 15 包 `ok`、契约测试 4 通过、G4b `unknown=[]`。

**四、未覆盖声明**
未读隔离范围外的前序审查及 GLM 材料，未核实实际派发轮次。未独立重算当前工作树哈希或复验实时暂存区；准则双语哈希、最终报告对、封包及终稿门禁留待 ⑧a/⑨。空输出的构建、格式和 vet 留档不能单独证明退出码；忽略目录未做全量核验。

FINAL REVIEW: FINDINGS
