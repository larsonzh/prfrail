## Section A
- **Medium** — P128 台账在范围、文档同步中仍写入 `DEV_PLAN P1.9`：[中文授权行](docs/t027/REMAINING_SLICES.md#L3284)、[中文同步行](docs/t027/REMAINING_SLICES.md#L3287)、[英文授权行](docs/t027/REMAINING_SLICES_EN.md#L3271)、[英文同步行](docs/t027/REMAINING_SLICES_EN.md#L3274)。这与[停点裁定](tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md#L23)及[治理片不回写纪律](docs/DELIVERY_DIRECTIVE.md#L1075)冲突。修法：双语删除 P1.9；保留“不登记 + 原因不适用”口径。

- **Medium** — Astra 评估声称原始主案、对照案和回执件已归档：[主案路径](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/astra-comparison-data-point.md#L38)、[对照案路径](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/astra-comparison-data-point.md#L39)、[回执件路径](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/astra-comparison-data-point.md#L41)，但证据包根目录缺少 `01-design/` 与 `06-dispatch-receipts/`。修法：迁移现有 tmp 源案与六件回执，再重算 MANIFEST/SHA256SUMS。

## Section B
- 修订 diff 与 `git diff HEAD`逐字一致；目录改动为准则 CN/EN、台账 CN/EN、P128证据目录。
- 准则与台账 `numstat` 对称：准则 `+30/-1`、台账 `+17/-0`。双语准则六形状、当前 SHA256 均一致。
- 三分类、C.0bi 闭集、OB-164、例外块、抽查块均落位；既有 §3.2 句未改，无新 G 判据。
- P124 时耗、P126 输出规模可与公开报告逐项核对；P128 双案源文件去除末尾换行后分别为 17,368 / 25,631 字符，290 行。
- P128 Astra 为临时对照，不入白名单；成本不换算；Flash 评估不作白名单结论。
- 本地 go/build/vet/test、交叉 vet/build、npm 4/4、SELFTEST 849/849 均通过。

## Section C
- 未发现改动 `docs/DEV_PLAN{,_EN}.md`、CONTRACTS、门表、v108及更早快照、P124-P127报告、schemas/fixtures、README、SECURITY、`tools/gates/**` 或 sessbridge。
- 工作区仅有准则对、台账对和 P128证据目录变更；P124-P127及之前无对应改动。

## Section D
- 报告对尚未生成、MANIFEST/SHA256SUMS 尚未完成重算，均属已声明的 ⑧a 待办，不单独定 Medium+。
- `receipt-audit.txt` 为派单前时点读数，当前 6 件回执与 tmp 核验一致；旧清单中该件 SHA256 已不等于实际字节，属于待重算。
- 无法读取或依赖 `04-reviews/05-pre-review-*` 与 `03-verify/tester-report.md`。

## Section E
当前存在 P1.9 范围残留和证据包归档引用断裂两项实质发现；修正后仍需复扫。

INDEPENDENT SCAN: FINDINGS
