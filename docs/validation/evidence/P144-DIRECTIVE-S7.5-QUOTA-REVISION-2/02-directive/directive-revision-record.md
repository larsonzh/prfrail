# P144 准则修订记录（候选 A 落地 · v1.99 → v1.100 MINOR）

- 切片：P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（治理片 docs-only · M · 中高风险）
- 依据：停点 1 用户裁定 2026-12-27（`02-stop1/02-stop1-ruling.md`）——a = 候选 A（§7.5「⑦ · M 档」行 1+2 → 1+4）；b/c/d/e 采纳。
- 落点（CN 与 EN 同位，numstat 严格对称）：

| 编号 | 位置 | 修订要点 | CN 行 / EN 行 |
|---|---|---|---|
| R-1 | 头部版本行 | v1.99 / 2026-12-19 → v1.100 / 2026-12-27 | 3 / 3 |
| R-2 | §0.3 变更日志表尾 | 新增 v1.100 行（四栏；含 M 档 1+4 校准、修订触发段闭环、§12.4 销项与抽查判定行、ADR-070、C.0bl、零触边界声明） | 148 / 148 |
| R-3 | §7.5 表「⑦ · M 档」行 | 1（终审）+ 2（复审）→ 1（终审）+ 4（复审）；v1.100 起第 3 次复审只核上一轮 Medium+ 闭合路径、第 4 次复审只核第 3 次复审 Medium+ 闭合路径；收窄口径同 L 档行；档位不得中途升档 | 863 / 863 |
| R-4 | §7.5 修订依据段 | 追加 v1.100 校准段（本次挂账四例 P133 r4/r5 + P134 r4/r5；仅以其中 Medium+ 闭合路径佐证新收窄形态，不整轮视为同型、不替代 §1.7.4 (ii) 计数真值源；适用前提；收窄约束不变；C.0bl 与 P144 报告对指向） | 871 / 871 |
| R-5 | §7.5 修订触发段尾句 | 追加第二例触发链闭环（本次挂账的四例（P133 r4/r5、P134 r4/r5；该枚举仅指本次销项范围，全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准）由 P144 落地；§1.7.4 (ii) 窗口自 v1.100 整条归零重计；§12.4 挂账块四条销项、保留不计数） | 873 / 873 |
| R-6 | §12.4 按比例抽查记录块 | 新增 ⑬ P144 判定行（不抽；三触发词不成立；窗口自 P135 起；P135–P143 均属必抽类（不计入按比例分子）；P144 为窗口第 1 片 < 4） | 1349 / 1349 |
| R-7 | §12.4 同类额度例外处置记录块 | 新增 P144 销项条目（§7.5 第二次修订落地；P133 r4/r5 + P134 r4/r5 四条销项、保留不计数；窗口自 v1.100 整条归零重计；记录态注记：ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照「P136 r4 / P137 r4 / P139 r5」宣称未入本块逐行账，不追改、不纳入本销项计数、按 §11.1 保留） | 1368 / 1368 |
| R-8 | 附录 C.0bl | 新增 P144 记录块（仅为留痕、无正文效力；9 行表：切片/规模、触发、目标、交付物、实证、范围、审查、版本、附注） | 2786 起 / 2786 起 |
| R-9 | `docs/ADR_REGISTER{,_EN}.md` | 新增 ADR-070（P144 立项 + 停点 1 裁定；四要素；硬边界；ADR max 69→70） | 81 / 82 |

## 改前 / 改后哈希与形状读数

| 项 | 读数 |
|---|---|
| 准则 CN 改前 | 616341 字节 / `6d50b10687169fb53d4ee50811cf745f722822699d39f8d4695752d2346aee49` |
| 准则 CN 改后 | 622487 字节 / `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8` |
| 准则 EN 改前 | 750755 字节 / `c43125f927f6891ed27331429d198bdb146901ada1ae3e13f622a8708d13b427` |
| 准则 EN 改后 | 758436 字节 / `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556` |
| ADR CN 改前 | 108924 字节 / `1ac3ca799203c8434ea6f2f94ec858e81976f90bb0e42fee6228949fbc92829a` |
| ADR CN 改后 | 112423 字节 / `570e388f78fd5e1f8d243169677e1a81da8de34700dfe17d1eed0415e64d5178` |
| ADR EN 改前 | 129003 字节 / `4c5df018d4562f675c16d4cae0d0b632bfeb899237fc133d31f3b2d59d1542d7` |
| ADR EN 改后 | 133084 字节 / `c3dd48200a580a24ecfbe9b5873d39d2d71d5f7e0de7d38246b46ced41346ed3` |
| `git diff --numstat`（准则对） | CN +23/-4 / EN +23/-4（对称） |
| `git diff --numstat`（ADR 对） | CN +1/-0 / EN +1/-0（对称） |
| 六形状（准则 CN / EN） | 行数 2869/2869；加粗 6814/6814；竖线 4981/4981；空行 643/643；反引号 7826/7826；标题行号序列全等 |
| `directive-changes.diff` | 75565 字节（四文件：准则对 + ADR 对）；与当前 `git diff HEAD` 同源生成 |
| 中间态（⑦ r1 复核前） | 准则 CN 622206 字节 / `5ac222367943a46d7b170dc79c81dedad342dbd31dfb57d3c51c260b3cd3a201`；EN 757951 字节 / `03bdc9ef8c4cdd653d21494f46e6c43964db944e427b4b94bf6bd1db85637adf`（六形状加粗 6810/6810、diff 72725 字节；③⑤⑥r1⑦r1 审查对象） |
| 中间态（⑦ r2 复核前） | 准则 CN 622372 字节 / `2f762c676d74f3f2eb01ab37e15d2f9d3b9c00ae1b1036deb0d5e9c228f498cb`；EN 758244 字节 / `fb55312e199a3770ffa4f9b392aab2510915808074646dfb003a9d1300a7b2a1`（六形状加粗 6814/6814、diff 73184 字节；⑤r2⑥r2⑦r2 审查对象） |

## ⑦ r1 复核后原位措辞修订（2026-12-27；M-03 / L-01）

- M-03：§7.5 v1.100 校准段与附录 C.0bl「实证」行 CN/EN 限定为「本次挂账四例（P133 r4/r5、P134 r4/r5）…仅以其中 Medium+ 闭合路径佐证新收窄形态（四例为本次挂账样本，不整轮视为同型、不替代 §1.7.4 (ii) 的计数真值源）」；`1+4` 档位与四条销项不变。
- L-01：§12.4 抽查块 ⑬ P144 判定行 CN/EN 改为「P135–P143 均属必抽类（不计入按比例分子）」/「P135–P143 are all of the mandatory class (not counted in the proportional numerator)」。
- 六形状复算保持全等（加粗由 6810 增至 6814）；`directive-changes.diff` / `05-input-changes.diff` / `05-input-docs.diff` 已按修订后字节重新生成。

## ⑦ r2 复核后原位措辞修订（2026-12-27；R2-02）

- R2-02：§7.5 修订触发段「第二例触发链」CN/EN 由「v1.98 归零后新窗口 4 例」/「the 4 cases of the new window after the v1.98 reset」改为「本次挂账的四例」/「the four charge-account cases of this revision」，并补注该枚举仅指本次销项范围、全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准；`1+4`、四条销项、归零规则与历史登记不变。
- 六形状复算保持全等（加粗 6814）；`directive-changes.diff` / `05-input-changes.diff` / `05-input-docs.diff` 与哈希表已按修订后字节刷新。

## 改前基线

- 门表 `s1-exit{,_EN}.md` 与 CONTRACTS 对基线 SHA256 见 `00-step0/baseline-summary.md` 与 `02-directive/pre-change-sha256.txt`（与 P143 零改动参照同值，本片零改动）。
- `tools/gates/**` 判据本体基线 = `00-step0/tools-gates-baseline-sha256.txt`（`git ls-tree -r HEAD tools/gates`，共 101 条 blob 哈希；步骤 0 后补录，见方案书 R-1）。

## 未改（显式）

门表 / CONTRACTS / INSTALLATION / schemas 与 fixtures（157）/ `tools/gates/**` 判据本体 / 生产代码 `internal/**` / v120 及更早快照 / P125–P143 报告对与证据包 / README / OPERATIONS / ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY / DOCUMENTATION_PLAN / S1_SUPPORT_MATRIX / RELEASE_NOTES / DEV_PLAN（COD-1）/ sessbridge / tmp/P135 工作集 / .github。

## ⑦ r3 停点裁定后补充（2026-12-28）

- ⑦ r3 终审（`04-reviews/07-final-review-sol-r3.md`）发现 R3-01 / R3-02 / R3-03 三项 Medium；用户 ⑦ r3 停点裁定（`04-reviews/07-r3-ruling.md`）授权原位整改 + ② 升级（`prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`，自 Flash 升级、下不为例）+ ⑦ 追加第 4 读收窄复审（仍处治理片行 1+4 字面内、不构成额度例外、不占 OB 号）。
- ② 整改落地（本记录哈希表已同步刷新）：
  ① ADR-070 补登记：ADR-070 行内子串改为「② 升级条款已触发 + ⑦ 追加第 4 读」登记（`docs/ADR_REGISTER{,_EN}.md`）；ADR 对字节数/哈希刷新为 CN 112144 / `8da6169e…ad0a`、EN 132751 / `912c3670…edfc`；
  ② R3-03：台账 P144 段「起跑条件」行双语现行注记（`docs/t027/REMAINING_SLICES{,_EN}.md`，CN 3755 / EN 3742：本行所记「新窗口 4 例」仅指本次销项范围，全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准）；
  ③ R3-02：输入包 §3 V-4 行 + §7 V-4 bullet 恢复 `testdata/contracts/**` 固定基线（`HEAD = d2683e6`）路径清单 + 逐路径字节 SHA256 核对 + 未跟踪检查口径；`npm test --prefix tools/contracts`（4/4）单列为契约行为证据；
  ④ R3-01：G4b 未知字反例三态实验（真实未知 CJK 字「龘」输入 → G4b 确定性转红 → 撤回恢复 PASS）落盘 `04-integration/g4b-guard-counterexample.txt`（守卫有效、覆盖缺口如实记录）。
- 三份 diff（`directive-changes.diff` / `05-input-changes.diff` / `05-input-docs.diff`）已按上述修订后的六文件字节重新生成（`tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/refresh-diffs.js`）。

## ⑦ r4 / r5 与交叉复核后补充（2026-12-28）

- ⑦ r4 停点裁定（`04-reviews/07-r4-ruling.md`）+ 主控 R4-01/R4-02/R4-03 修复（`04-reviews/07-r4-findings-disposition.md`）：R4-01 按 G4b-CACHE 条款重取证完整三态 `04-integration/g4b-guard-counterexample-v2.txt`（v1 `04-integration/g4b-guard-counterexample.txt` 保留原文并附作废注记）；R4-02 读数同步；R4-03 回执归档与引用更新。
- ⑦ r5 收窄复审（Sol Max 第 5 读，治理片行 1+4 字面内最后一读、不构成额度例外、不占 OB 号）`FINAL REVIEW: PASS`（`04-reviews/07-final-review-sol-r5.md`）；⑦ Neon 交叉复核 `CROSS-REVIEW: FINDINGS`（0 High / 0 Medium / 5 Low：XR-01–XR-05，已原位修正：ADR-070 补记第 5 读与字面口径、§0.3 v1.100 行同步「② 升级条款已触发」与「本次挂账的四例」限定、C.0bl EN 节号改为 `§4/§6`、缩略哈希尾码 `ee49`、本记录 v1/v2 指向补注）。
- 上述修正后：`directive-changes.diff` = 75565 字节、`05-input-changes.diff` = 110954 字节；准则 CN/EN 字节与 SHA256、ADR CN/EN 字节与 SHA256 见上表（已刷新）。
