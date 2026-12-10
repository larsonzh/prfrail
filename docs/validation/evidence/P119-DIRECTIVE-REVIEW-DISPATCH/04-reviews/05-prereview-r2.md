# P119 ④ 回执转录 · 05-prereview-r2.md（⑤ 预审第 2 读 · DeepSeek V4 Pro · RE-PREVIEW: PASS）

核验完毕。以下为 r2 原位复审结论。

---

**RE-PREVIEW: PASS**

**1. F-1 闭合核验 — PASS**（r1 Medium 已整改）

- `docs/DELIVERY_DIRECTIVE.md:304`（全文仅另 1 处位于 `:144` 变更日志行，不同行）：
  「**登记后方可进入切片拆分**；**产品任务登记口径（v1.96）**：…准则治理片不登记 DEV_PLAN（§11.2 的 OB-12 域划分不变）。」——「产品任务登记口径（v1.96）」行内恰 1 次；「域划分不变）。」恰 1 次；首句「**登记后方可进入切片拆分**；」与口径句以分号衔接、完好。
- `docs/DELIVERY_DIRECTIVE_EN.md:304`：
  「…and **slice breakdown may start only after that registration**; **product-task registration caliber (v1.96)**: … (the §11.2 OB-12 domain split is unchanged).」——「product-task registration caliber (v1.96)」恰 1 次（全文件唯一命中即本行）；「domain split is unchanged).」恰 1 次；衔接完好。CN/EN 均无行内重复。

**2. L-1 处置核验 — PASS**（裁定接受，字面一致性成立）

- `tools/gates/lib/criteria/g7.js:1082-1083`：
  `function isDispatchRow(r) {` / `  return stripCellMarkers(r.cells[0]).indexOf('③') >= 0 && stripCellMarkers(r.cells[1]) === DISPATCH_CARRIER;`
- 条文 `docs/DELIVERY_DIRECTIVE.md:774`：
  「③ 行 = 表格行中「环节」列（剥空白 / 反引号后**含 `③` token**）且「agentName」列**整格**（剥空白 / 反引号后）**逐字等于** `prfrail-tester`」。
- 对照：环节列子串（`indexOf('③') >= 0`）⇔「含 `③` token」；agentName 列整格 `=== DISPATCH_CARRIER`（`g7.js:1041` 值为 `'prfrail-tester'`）⇔「整格逐字等于」守卫。实现与条文字面一致，接受现状成立。

**3. L-2 处置核验 — PASS**（裁定接受，fail-closed 成立）

- `tools/gates/lib/criteria/g7.js:1038`：
  `const DISPATCH_HEAD_RE = /^#{2,4}\s*(?:派单表|Dispatch table)(?:\s|[（(]|$)/;`
  后缀交替仅 `\s`/`（`/`(`/行尾，**无冒号形态**。`### 派单表：` 类标题不命中 → 走 ABSENCE 分支 → 新增报告 FAIL / 既有报告 INFO，不产生假 PASS；`selftest.js:8630` T185 保底「允许后缀说明」正例仍通过。磁盘形态与 r1 报出的形态一致。

**4. L-3 处置核验 — PASS**（裁定接受，结论未被推翻）

- `tools/gates/selftest.js`：`g7gProbe` 定义于 `:670`；T180–T186 区块完整（`:8550`–`:8675`，16 断言行）；两变异针仍在：`G7G_CARRIER_EQ`/`G7G_SKIP_BRANCH` 定义于 `:720-721`、施加于 `:8642`/`:8660`，各带 byte-identical 恢复断言。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/03-tester-report.md:17` 「`SELFTEST: PASS 836/836`（exit 0）」、`:37` 同读数、`:169` 「全量 836 断言」；全文件 836 相关 3 处均为肯定口径，无推翻语句。

**新报问题**：无（0 Medium+，0 Low 新报）。

**附注**：L-2「未被改动」仅以磁盘现形态与 r1 描述形态一致为据（未执行 diff 命令）；如需 git 级未改动证明，属主控 ⑧a/⑨ 职责范围。
