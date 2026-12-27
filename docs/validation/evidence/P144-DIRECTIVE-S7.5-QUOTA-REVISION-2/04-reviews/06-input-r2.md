# ⑥ 独立扫描 r2 输入（盲态：仅事实、锚点与原始读数；不附 ⑤/⑥/⑦ 前序结论）

- 切片：P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（§7.5 额度分层第二次修订 · 治理片 docs-only · M · 中高风险 · `[SLICE]` · 探针 0）
- 基线：`HEAD = origin/main = d2683e61e1921cb549ea24320cbc21be3c1e6e09`（起跑时）；准则 v1.99 → v1.100（MINOR，2026-12-27）
- 审查对象：当前工作树相对 HEAD 的已落盘改动（6 个受跟踪文件 + 证据包未跟踪件）
- 盲态声明：本输入不含任何前序审查结论（不引用 ⑤ 预审、⑥ r1、⑦ r1 的发现或结论）；请勿读取 `04-reviews/05-pre-review-r1.md`、`04-reviews/06-independent-scan-r1.md`、`04-reviews/07-final-review-sol-r1.md` 等审查件；只以磁盘工件与本文件及原始读数独立判定。

## 1 停点 1 用户裁定（2026-12-27）

候选 A 采纳：§7.5「⑦ · M 档」行 1+2 → 1+4（第 3、4 次复审只核前轮 Medium+ 闭合路径；适用前提同 L 档行 v1.98 口径）；配套照方案书全量落地；「5 例 vs 4 例」口径差异以挂账块 4 例为准 + 记录态注记；COD-1：本片不写 DEV_PLAN（准则 §1.8.2 / §11.2 OB-12 + P129 先例）；⑦ 预设 = Sol Max 1 终审 + 2 复审（第 2 次收窄）+ Neon Extra High 交叉 1（低于治理片行 1+4 字面，系用户裁定、不得作先例）。

## 2 变更清单（受跟踪 6 文件；CN/EN 同位）

| 编号 | 文件 / 位置 | 要点 |
|---|---|---|
| R-1 | 准则头部版本行 | v1.99 / 2026-12-19 → v1.100 / 2026-12-27（行 3 / 3） |
| R-2 | §0.3 变更日志表尾 | 新增 v1.100 行（四栏；含 M 档 1+4 校准、触发段闭环、§12.4 销项与判定行、ADR-070、C.0bl、零触边界声明）（行 148 / 148） |
| R-3 | §7.5「⑦ · M 档」行 | 1（终审）+ 2（复审）→ 1（终审）+ 4（复审）；v1.100 起第 3 次复审只核上一轮 Medium+ 闭合路径、第 4 次只核第 3 次 Medium+ 闭合路径；收窄口径同 L 档行；档位不得中途升档（行 863 / 863） |
| R-4 | §7.5 修订依据段 | 追加 v1.100 校准段：本次挂账四例（P133 r4/r5、P134 r4/r5）；仅以其中 Medium+ 闭合路径佐证新收窄形态（四例为本次挂账样本，不整轮视为同型、不替代 §1.7.4 (ii) 计数真值源）；适用前提；收窄约束不变；指向 C.0bl 与 P144 报告对（行 871 / 871） |
| R-5 | §7.5 修订触发段尾句 | 追加第二例触发链闭环（P133/P134 链由 P144 落地；§1.7.4 (ii) 窗口自 v1.100 整条归零重计；§12.4 挂账块 P133 r4/r5 与 P134 r4/r5 四条销项、保留不计数）（行 873 / 873） |
| R-6 | §12.4 按比例抽查记录块 | 新增 ⑬ P144 判定行（不抽；三触发词不成立；窗口自 P135 起；P135–P143 均属必抽类（不计入按比例分子）；P144 为窗口第 1 片 < 4）（行 1349 / 1349） |
| R-7 | §12.4 同类额度例外处置记录块 | 新增 P144 销项条目（§7.5 第二次修订落地；四条销项保留不计数；窗口自 v1.100 整条归零重计；记录态注记：ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照所称 P136 r4 / P137 r4 / P139 r5 未入本块逐行账、不追改、不纳入本销项计数、按 §11.1 保留）（行 1368 / 1368） |
| R-8 | 附录 C.0bl | 新增 P144 记录块（仅为留痕、无正文效力；9 行表；接 C.0bk 后、C.1 前）（行 2786 起 / 2786 起） |
| R-9 | `docs/ADR_REGISTER{,_EN}.md` | 新增 ADR-070（P144 立项 + 停点 1 裁定；四要素；硬边界；ADR max 69→70）（行 81 / 82） |

- 台账 `docs/t027/REMAINING_SLICES{,_EN}.md`：P144 段新增（全字段 + 起跑登记 + 停点 1 裁定行；CN/EN 各 `+26/-0`）。

## 3 量化读数（当前磁盘实测）

- `git diff --numstat HEAD`：准则对 CN/EN 各 `+23/-4`；ADR 对各 `+1/-0`；台账对各 `+26/-0`（三对均严格对称）。
- 当前字节 SHA256：准则 CN `2f762c676d74f3f2eb01ab37e15d2f9d3b9c00ae1b1036deb0d5e9c228f498cb`（622372 B）；EN `fb55312e199a3770ffa4f9b392aab2510915808074646dfb003a9d1300a7b2a1`（758244 B）；ADR CN `97b0b7ac56d3c9b13645faddb176b6edfd0f5c57594eede83a5fa4a7812ae544`；ADR EN `992319d07c4b085efaab319e6f636d3acf2b28008b6899ec1e73cf86188ebb39`。
- 六形状（准则 CN/EN）：行数 2869/2869；加粗 6814/6814；竖线 4981/4981；空行 643/643；反引号 7826/7826；标题行号序列全等。
- 变更差异快照：`04-reviews/05-input-changes.diff`（六文件）/ `05-input-docs.diff`（四文件）；修订记录 `02-directive/directive-revision-record.md`。

## 4 可机械核验验收断言（V-1–V-10）

| # | 断言 | 核对方法 |
|---|---|---|
| V-1 | §7.5 M 档行「1（终审）+ 4（复审）」↔ §0.3 v1.100 行逐字对应；头部 = §0.3 最新 = v1.100 | `--check=G1-b`；diff hunk 对照 |
| V-2 | SELFTEST 849/849 不变 | `node tools/gates/selftest.js` → `SELFTEST: PASS 849/849` |
| V-3 | `tools/gates/**` 判据本体零改动 | `git diff --numstat HEAD -- tools/gates/` 空；基线 101 条与 `00-step0/tools-gates-baseline-sha256.txt` 同值（ls-tree 为 blob ID；⑨ 另按 `05-input-package.md` §7 逐路径复算 SHA256） |
| V-4 | 门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）零改动 | diff 为空 + 基线 SHA256 恒等；fixtures 157 由 `npm test --prefix tools/contracts` 断言 |
| V-5 | 准则对 numstat 对称 + 六形状全等 + G3(a.1) | `--check=G3-a` |
| V-6 | G4b `unknown=[]`（白名单 65 不变） | `--check=G4b` |
| V-7 | G6-4 零命中 | `--check=G6` |
| V-8 | §12.4 挂账销项：P134 既有条目保留不删；P144 销项条目点名四条 | diff 无删除行（该块）+ grep |
| V-9 | §12.4 抽查块 ⑬ P144 判定行在位 | grep `⑬ P144 判定` |
| V-10 | 附录 C.0bl + 台账 P144 段 + ADR-070 + 报告对落盘（报告对与 MANIFEST 待 ⑧a/⑨） | 文件清单 + 逐项内容断言（G6-7 不识别 `P144` / `ADR-070`，不作完整性判据） |

## 5 硬边界（零改动）

门表 `s1-exit{,_EN}.md`、CONTRACTS 对、INSTALLATION 对、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v120 及更早快照、P125–P143 报告对与证据包、README、OPERATIONS、ARCHITECTURE / BUSINESS_WORKFLOWS、SECURITY、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT`、`.github`。

## 6 原始门禁读数（当前时点）

- 见 `04-reviews/06-input-gates-r2.txt`：三作用域 `node tools/gates/gate.js --all --skip-base` 原始输出 + `--selftest` 尾行 + `git status --porcelain` + `git diff --numstat HEAD`。
- **G8-a** 在 ⑧a 封包 `MANIFEST.md` / `SHA256SUMS.txt` 前预期为 FAIL（证据包尚未登记进 forms），不属越界发现。
- Base 门禁（含 `gofmt -l .`）被 `--skip-base` 跳过：原始 `gofmt -l .` 列出 gitignored 冻结 P135 工作集两文件（非本片改动、只读不可动）；等价隔离验证原始读数见 `04-integration/gofmt-isolated.txt`。
