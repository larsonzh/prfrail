# 归档件 — ⑥ r3 盲审整改复核（independent-reviewer / MAI Code 2 Flash）（逐字转录）

- 档案：`04-reviews/08-independent-scan-r3.md`；回执：`06-dispatch-receipts/09-role6-r3.md`
- 来源：会话日志 `transcripts/4689b71f-….jsonl` 第 3393 行（assistant.message，逐字转录、未改写）
- 说明：本件为评审轮次的原样输出；结论行与严重度口径以本件为准。

---

1. **PASS**：整改句逐句对应。
   - CN [docs/CONTRACTS.md](docs/CONTRACTS.md#L243)：`R/C 与 L/T、launch-identity 与 terminal-closure 记录文件`。
   - EN [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L237)：`R/C and L/T, launch-identity and terminal-closure record files`。
   - 两行将枚举替换回 HEAD 表述后，整行逐字恒等；实时旧枚举精确串均为 0。

2. **PASS**：未发现契约内仍只枚举 R/C 与 L/T 的槽适用范围句。
   - 五名闭集在覆盖边界、C6 定义、接缝范围、附件 C 表头均已覆盖。
   - P137 的「仅 L/T」是历史裁定句，之后明确由 P148 扩展到五名闭集；不构成矛盾。
   - 「四槽观测域」仍按独立写保护观测域保留，与 C6 五类槽互不合并。

3. **PASS**：
   - live numstat：CONTRACTS CN/EN 各 `4 4`，ADR CN/EN 各 `1 0`。
   - CN SHA256：`e5e6de89a81c9d350f6772948d1eb48f0484e0035786b9da31bc011b8401a3d9`。
   - EN SHA256：`76770c3cb14f82666e13405d31fc88918d6296001f1d6b3643e9ec6f438ef684`。
   - `contracts.diff`：`100433` bytes，SHA256 `ddea66682d3911a9b5b8052fcf2b41e6570d6c3b5e4845ac2a3a6935285f8d7e`；与 live diff逐字节相同，`byteEqualLive=true`。

4. **PASS**：
   - 修订记录已包含 §1 SHA256/numstat/锚点/盲审整改注记、§2 修订 8、§4 ADR 说明。
   - ADR-074 位于 [docs/ADR_REGISTER.md](docs/ADR_REGISTER.md#L85) / [docs/ADR_REGISTER_EN.md](docs/ADR_REGISTER_EN.md#L86)，CN/EN 均为 4 列、起止闭合、`pipeCount=5`、无 `||`，中英文盲审枚举对称。

5. **PASS**：
   - 附件 C 表体 CN/EN 均逐行等于 HEAD；五行允许集数据恒等，表头另行扩展。
   - 五名闭集句、R2 兜底句、P137 `terminals/` 与 `launches/` 同等纪律均在位。
   - `git status --porcelain -uall`：8 个文档 + 16 个证据文件，无生产代码、解析器、门表、准则、schemas、fixtures 或 `tools/gates/**`。
   - cached numstat 为空；`git diff --check` 无输出。

6. **FAIL（门禁层）**：
   - `TOTAL_FAIL=1`，唯一失败：`G8-a evidence-tree path shape`；P148 证据包 16 个文件均未被识别为包成员、freedom-list 或注册根。
   - `G1-a`、`G3(a)`、`G4a`、`G4b (unknown=[])`、`G6-4` 均 PASS。
   - `G3(a)` 显示合同、ADR、DEV_PLAN、REMAINING_SLICES CN/EN numstat 全对称。

7. **PASS**：
   - 4 个改动文档均为 BOM、无 CR、LF；4 项全部实测通过。
   - `contracts.diff` 无 BOM、无 CR、LF，等于 live diff。

**发现清单**

Medium | [docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/00-briefing.md:1](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/00-briefing.md#L1) | `G8-a` 判定证据包未归为合法冻结包，当前 16 个证据文件仍处未注册形态。 | 补成带 `MANIFEST.md` 与 `SHA256SUMS` 的合法冻结包或按 G8-a 三形态规整证据树，不应逐文件污染现有注册表。

**总体结论：合同整改及数值、ADR、守恒和编码均到位；唯一闭包门禁未通过。**

INDEPENDENT SCAN: FINDINGS
