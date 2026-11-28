# P100 GATES-HYGIENE 输入清单（input-list）

## 步骤 0 锚点读数（2026-11-29）

| 项 | 读数 | 结论 |
|---|---|---|
| HEAD / origin | `851fbe2` / `851fbe2` | 一致 |
| 准则版本 | v1.84 | 一致 |
| SELFTEST | PASS 806/806 | 一致 |
| 三作用域 | index / tree / ci 均 TOTAL_FAIL=0 | 一致 |
| v81 / v82 / v83（磁盘 LF，CN=EN） | 213 / 213 / 213 | 一致 |
| 机械读数 | ADR 48 / OB 147 / DR 19 / 顺延独立登记位 25 | 一致 |
| tmp 断言 | `.gitkeep` + `gates-cache`（base / g4b） | 一致 |

## 缺陷定位（实读，2026-11-29）

1. **OB-105**：`docs/DELIVERY_DIRECTIVE.md:1224`（OB-105 行）；`node tools/gates/gate.js --check=base` 现报 `unknown criterion id: base`（复现）；`--list` 把 `base` 列为第 19 位。
2. **表格缺陷 A**：`docs/DELIVERY_DIRECTIVE.md:2328` 与 `docs/DELIVERY_DIRECTIVE_EN.md:2328` 同号位行内含未转义 `|`（`Get-ChildItem -LiteralPath tmp\gates-cache\g4b -File -Force | Measure-Object`），该 `|` 把表格行切出多余单元格。
3. **表格缺陷 B**：`docs/t027/REMAINING_SLICES.md:2670`（DR-9 行）与 `docs/t027/REMAINING_SLICES_EN.md:2657`（DR-9 行）均仅 **3 个单元格**（表头 5 格：编号 / 载体 / 症状 / 证据 / 处置计划）。
4. **G1-a 盲区**：两处缺陷在 v83 起跑前已存在于 HEAD，G1-a 全文/变更集判据均未捕获（待 ① 定位机制）。

## 必读（步骤 0 已读）

1. `docs/t027/CHECKLIST_v83{,_EN}.md` §一 / §四 层 3 / §五；
2. `docs/DELIVERY_DIRECTIVE.md` §2.2 / §12.4（OB-105 :1224、OB-119 / OB-128 顺延范式）/ §6.3 的 G1-a / §7.5 / §13.1.10 / §13.2.2；
3. `tools/gates/gate.js` / `tools/gates/selftest.js`（现状核实）；
4. `docs/t027/REMAINING_SLICES{,_EN}.md`（P100 登记位 / DR-9 行）；
5. 工具片先例报告五份（gates-perf-assess / gates-ci-perf / gates-selftest-split / gates-exempt / gates-base-cache）；
6. `docs/CODING_CONVENTIONS.md`（.md = BOM + LF；.js = 无 BOM + LF）。

## ① 方案书的输入面（架构师自读）

- `tools/gates/gate.js` 的 `--list` / `--check` 实现段与 `base` 判定入口；
- `tools/gates/selftest.js` 的断言组织与既有 T/F 编号末尾；
- `docs/DELIVERY_DIRECTIVE.md` §6.1（base 四件套）与 §6.3（G1-a 行）；
- 五份工具片先例报告的 A/B 对照口径。
