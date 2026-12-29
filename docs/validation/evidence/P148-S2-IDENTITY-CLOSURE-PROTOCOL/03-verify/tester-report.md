# P148 ③ 契约事实核对报告（prfrail-tester）

- 切片：P148 `S2-IDENTITY-CLOSURE-PROTOCOL`；阶段：③ 契约事实核对（G7-g 必派 ≥1）
- 角色 / 模型：`prfrail-tester` / `DeepSeek V4.1 Flash (deepseek)`
- 核对对象：`docs/CONTRACTS.md`（245/247/310）、`docs/CONTRACTS_EN.md`（239/241/298）、`tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/02-contract/contracts.diff`、`contract-revision-record.md`、`01-proposal-r1.md` §4.1–§4.8、`02-stop1-ruling.md`、ADR-074、台账、DEV_PLAN
- 结论：`TEST: DONE`（0 FAIL；2 Info）

## 编号清单

1. 修订 1–7 与 §4 草案逐句一致（CN/EN） → **PASS**（附 1 项 Info：EN §4.3 草案存在两处笔误）
   - 证据：`01-proposal-r1.md:94/104/110/116/122/128/134`（§4.1–§4.7）的草案文本程序化抽取核对结果：
     - CN 7 项修订草案全部逐字命中 `docs/CONTRACTS.md:245/247/310`。
     - EN 6 项逐字命中 `docs/CONTRACTS_EN.md:239/241/298`；第 4.3 项（`01-proposal-r1.md:114`）仅两处草案用词与现行原句不一致：草案 `write the payload into the slot` / `(source:`，落地采用 HEAD 原句 `inside the slot` / `(sources`（符合 §4.8「余句逐字守恒」意图，属草案笔误，见 F-1）；§4.5 草案前导 `…` 后的文本与落地逐字一致（仅句首大小写随句位变化）。
   - 语句级差异位置与草案逐项对应：CN `:245`、`:247`（7 句新增/替换）、`:310`（4 句表头改写）；EN `:239`、`:241`、`:298` 对称对应。

2. 守恒句逐字未改（五名闭集句 / R2 兜底句 / 附件 C 表体，对比 `git show HEAD:`） → **PASS**
   - `docs/CONTRACTS.md` 与 `docs/CONTRACTS_EN.md` 实际变更行恰为 `CN [245,247,310]`、`EN [239,241,298]`（全行比对脚本输出）；文件行数维持 `417 / 409` 不变。
   - 五名闭集句与 R2 兜底句：CN/EN 在 HEAD 与工作区均存在且各恰为 1 次（`split` 计数）：
     - CN `记录类闭集 = \`request-completion\`…`、`生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 \`unproven\``
     - EN `the closed set of record classes = \`request-completion\`…`、`until production wiring lands, the resolver enumeration and gating keep their current implementation unchanged and production L/T stays \`unproven\``
   - 附件 C 表体：表头行之后（CN 行 311 起 / EN 行 299 起，含表体）整段 SHA256 与 HEAD 恒等（`afterHeaderHashEqual true`，tail 107/111 行），表体逐字未改、未新增附件。
   - 附核：修订记录 `:16` 所述被误吞后恢复的 P137 句（CN「生产构造器对 `terminals/` 适用与 `launches/` 等同…纪律。」、EN 对应句）在 HEAD 与工作区均逐字存在，计数 1/1。

3. CN/EN numstat 对称 + SHA256 与修订记录一致 → **PASS**
   - `git diff --numstat`：`3 3 docs/CONTRACTS.md`、`3 3 docs/CONTRACTS_EN.md`（完全对称）。
   - SHA256（二进制 `git show HEAD:` / 工作区文件）：
     - CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` → `22076cc51032eb62b33f3ce43dcc4b40391651c738eb3b3f690a0a275a2080b4`
     - EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` → `ecddbacea72221d74830dd92f3ba644b0fd7e61d901a54f55e6fcec18e014daa`
     - 与 `contract-revision-record.md:11-12` 完全一致；锚点行号 `:14` 与实际变更行一致。
   - `contracts.diff`（tmp 与证据包两份）SHA256 均为 `2efa6e00c9f2d93927a7784ad59889f3ecb3c7c8c414c5096d17ba655f6985f4`（90,034 bytes），与实际 `git diff -- docs/CONTRACTS.md docs/CONTRACTS_EN.md` 逐字节相等。

4. 零越界（`git status --porcelain`；`git diff --check`） → **PASS**
   - `git status --porcelain -uall`：仅 `docs/CONTRACTS{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md` 8 个文档修改 + `docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/` 12 个新增证据文件；无生产代码 / 解析器 / 门表 s1-exit / 准则 v1.100 / schemas / fixtures / `tools/gates/**` 改动。
   - `git diff --check`：无输出（exit 0）；`git diff --cached --numstat`：空；sessbridge `git status --porcelain`：空。

5. 配套登记一致（ADR-074 / 台账 / DEV_PLAN） → **PASS**
   - ADR：`docs/ADR_REGISTER.md:85`、`docs/ADR_REGISTER_EN.md:86` 均登记 ADR-074；两份文件 ADR 行数均为 74、最大编号 74（73→74）；行结构 6 单元格且以 `|` 闭合；CN/EN 均含选项 A、K3.1 不派、⑦ 低配（1 终审 + 2 复审 + Neon 交叉 1）、② 升级条款、「不得作先例 / not a precedent」「不宣称任何门解锁 / no gate unlock claimed」。
   - 台账：`docs/t027/REMAINING_SLICES.md:3850` / `docs/t027/REMAINING_SLICES_EN.md:3837` 解锁链候选段均更新为「第一环已启动 / first link started」；P148 段位于 `:3854` / `:3841`，含停点 1 裁定段（CN `:3878` / EN `:3865`）；numstat 双侧对称 `27/1`。
   - DEV_PLAN：`docs/DEV_PLAN.md:252`、`docs/DEV_PLAN_EN.md:253` 均含 `[Plan:P1.9]` P148 行且表述「停点 1 已裁定（选项 A 槽容器扩展）」。

6. 无门解锁宣称 → **PASS**
   - `git diff -- docs/` 新增行扫描「解锁 / unlock」：命中项全部为否定句（「不宣称任何门解锁」「no gate unlock claimed」「不自行解锁 S-G1/S-G8」）、解锁链候选登记短语、或契约既有「解锁边界」技术术语；无任何 S-G1/S-G8 解锁宣称。
   - `docs/validation/s1-exit{,_EN}.md` 不在 `git status` 修改列表、零 diff；门表未动。

7. 编码合规（BOM+LF） → **PASS**（交付面）
   - 工作区 8 个修改 `.md` 与证据包 7 个新增 `.md`（共 15 个）全部 `BOM=true`、`CRLF=false`、以 LF 结尾；证据包 `.txt`×4 与 `contracts.diff` 均无 BOM、LF（符合同仓库非 `.md` 约定）。
   - 注：tmp 工作副本存在与证据包副本的编码差（见 F-2），不影响交付面。

## 发现清单

Info | docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/01-plan/01-proposal-r1.md:114 | §4.3 EN 草案有两处用词与既有契约原句不一致：`write the payload into the slot` vs `inside the slot`、`(source:` vs `(sources`；落地按 §4.8 守恒采用 HEAD 原句，未按草案笔误改写。 | 无需修改 CONTRACTS_EN；建议 ⑧ 在 P148 报告中登记该草案笔误，后续引用以 CONTRACTS_EN 原句为准。
Info | tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/02-contract/contract-revision-record.md:1 | tmp 工作副本为无 BOM + 混合 CRLF（41 个 CR），与证据包副本（BOM+LF，SHA256 `e444f180…`）仅编码不同、规范化后内容逐字节相等（3,790 字符）；tmp 下 `01-plan/01-proposal-r1.md` 同型。 | tmp 由 ⑧c 清除，不影响交付；如需审计引用，以 `docs/validation/evidence/P148-…/02-contract/contract-revision-record.md`（BOM+LF）为准。

## 总体结论

P148 CONTRACTS 修订事实核对通过：修订 1–7 与方案书 §4 草案逐句对应（唯一偏差为 EN §4.3 草案两处笔误，落地按原句守恒）；五名闭集句、R2 兜底句、附件 C 表体逐字未改；CN/EN numstat 对称、SHA256 与修订记录一致、`contracts.diff` 与真实 diff 逐字节相同；零越界、配套登记（ADR-074 / 台账 / DEV_PLAN）一致、无门解锁宣称、交付件 BOM+LF 合规。无阻断性缺陷，仅 2 项 Info 观察。

TEST: DONE
