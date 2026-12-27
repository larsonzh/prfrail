# P143 GLM batch2 · 双语报告对镜像比对报告

## 一、核对范围与方法

- 对象：`docs/validation/p143-s2-sg1-reassessment.md`（CN 权威）与 `docs/validation/p143-s2-sg1-reassessment_EN.md`（EN 镜像），全程只读（未改文件、未运行构建/测试/门禁/探针、未 commit/push）。
- 方法：① 逐行形状机械比对（标题/表格行/围栏/空行/正文序列 + 标题行号层级）；② 围栏逐字节比对（`sixstage`/`artifacts`，CN/EN 及与归档源件 `04-reviews/06-independent-scan-r3.md`）；③ 8 张表逐表行数与逐行单元格数比对；④ 关键数字/哈希/路径/锚点 token 计数两侧比对（语言配对 token 按行定位逐一对账）；⑤ 只读 git 对照：`status --porcelain=v1 -uall`、`diff --cached --numstat`、`rev-parse HEAD/origin/main`、`show :<报告>`（磁盘 vs 暂存 blob）；⑥ 旁证：`MANIFEST.md` 归档条目、`SHA256SUMS.txt` 与围栏载荷集合互检。

## 二、发现表

| 编号 | 级别 | 位置 | 说明 | 修法建议 |
|---|---|---|---|---|
| 无 | — | — | — | — |

## 三、核对通过项

1. **行数与逐行形状**：CN/EN 均 357 行（BOM+LF、无 CRLF、尾换行一致）；逐行形状序列 0 mismatch；33 处标题（含围栏内 5 处 `Section` 行）行号与层级两侧完全对齐。
2. **围栏**：`sixstage` CN/EN 均 L145–L180、`artifacts` 均 L292–L357，位置一致；`sixstage` 内容 CN/EN 逐字节相同（同为中文原文转录），且与归档源件 r3 去 BOM 后逐字节一致（§8.8 该项自检声明实测属实）；`artifacts` 清单 CN/EN 逐行相同（64 条）。
3. **表格**：8 张表行号区间、行数、每行单元格数逐表一致（三因子表 5×5、§3.3 表 9×5、§4.1 5×4、§6.1 15×5、§7 25×5、§9 17×3、§12 7×2、§13 19×5）。
4. **关键数字/哈希/锚点**：两侧逐项一致且计数相等——基线 `84a9594a…`（实测 git HEAD=origin/main 同值）；⑥ 真值哈希 `4CCF8B69…`（30,752 B）；numstat `+1/-0`×4、`+28/-0`×2（与 `git diff --cached --numstat` 实测 ADR 1/0×2、DEV_PLAN 1/0×2、REMAINING_SLICES 28/0×2 逐文件相符）；行号 159/253/52/57/145/45/75/40/69/64-65（CN「行号 N」↔ EN「line N」计数相等）；`849/849`、15 包 ok↔15 packages ok、314.976s/478.939s/33.268s/75.320s、tests 4/pass 4/fail 0、duration_ms 952.5796、TOTAL_FAIL=0/1、payloadLen 1125/815、c0c9014、`probe-permit6.marker`（`"state":"claimed"`）、`settledAmountMicros=0`、`unknownReservedAmountMicros=1000`、usage 解码串、终局串全文、4 个基线 SHA256、v1.99。
5. **artifacts 围栏 vs 暂存集**：围栏 64 条 == `git status --porcelain=v1 -uall` 暂存 64 条，集合逐路径相等（无多、无少）；工作树 0 未暂存、0 未跟踪；两份报告磁盘内容 == 暂存 blob（逐字节），故本结论同适用于暂存集。
6. **封包一致性旁证**：`SHA256SUMS.txt` 54 条 == `MANIFEST.md` 归档条目清单 54 条 == 围栏证据载荷 54 条，三方集合互含一致；围栏 64 条 = 8 个登记文档 + 56 个证据包文件（54 载荷 + MANIFEST + SHA256SUMS）。
7. **语义对账**：全部 CN 语义点均有同行 EN 对应——「不构成门表更新」CN 6 处（含围栏内中文 1 处）↔ EN `not a gate-table update` 5 处 + 围栏内同句中文；「停于 ⑩ 报授权」CN 4 处 ↔ EN 4 处（§8.10 句首大写 `Stopping` 属语法变体）；「触发条件未完全发生」CN 5 处（含围栏 1 处）↔ EN 同义变体（`has/have not fully occurred`）逐行对上；「前半达成」CN 4 处 ↔ EN 4 处（§3.4 句首大写）；「已满足」CN 7 处（含围栏 1 处）↔ EN `Satisfied/satisfied` 逐行对上。未发现漏译、错译或自相矛盾；§8.8 三项自检声明（0 mismatch / 围栏去 BOM 逐字节 / artifacts 覆盖全部暂存路径）经实测全部成立。
8. **围栏内历史读数对账（非缺陷）**：`sixstage` 转录中「319 行/62 个文件/52 个 payload」为 ⑥ r3 时点快照（围栏标题明示「原文不改写」）；当前态 357 行（+38 = §6.2 围栏段插入）、暂存 64（+2 = GLM batch1 归档件 `06-glm/batch1.md` 及其回执）、payload 54，增量逐项可解释，CN/EN 两侧围栏一致，属设计内历史读数。

## 四、未覆盖声明

- 未重算 `SHA256SUMS.txt` 各条目哈希值；未运行构建/测试/门禁/探针/提升腿；未 commit/push。
- 未核对 4 个登记文档（ADR/DEV_PLAN/REMAINING_SLICES 及其 EN 镜像）的正文内容语义（仅核 numstat 与暂存覆盖）；未回核 P142/P125/P124/P122 等被引报告的出处行号真值（仅核两侧转述一致）。
- 范围外旁证（非本批比对对象，仅供 ⑧b 重算 MANIFEST 时顺带处理）：`MANIFEST.md` 归档说明 prose 列举审查件作「⑥ r1/r2」未含 r3；其归档条目清单本身完整（54 条无缺漏），不影响校验集一致性。

GLM-BATCH2: PASS
