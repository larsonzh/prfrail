# P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` · 审查输入包（只读材料；仅事实与锚点，不含 ⑤/⑥/⑦ 结论）

- 切片：P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（§7.5 额度分层第二次修订 · 治理片 docs-only · M · 中高风险 · `[SLICE]` · 探针 0）
- 基线：`HEAD = origin/main = d2683e6`；准则 v1.99 → **v1.100**（MINOR）；SELFTEST 849/849；步骤 0 三作用域 `TOTAL_FAIL=0`（tree 0 / index 0 / ci 4）。
- 环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面；探针 0。
- 输入包口径：共享只读输入；仅陈述事实、锚点、变更清单与硬边界；审查结论由各审查环节独立给出。

## 1 切片目标与停点 1 裁定（原文见 `02-stop1/02-stop1-ruling.md`）

- 停点 1 用户 2026-12-27 裁定：**a = 采纳候选 A** —— §7.5「⑦ · M 档」行 1+2 → 1+4（第 3、4 次复审只核前轮 Medium+ 闭合路径；适用前提同 L 档行 v1.98 口径；理由 = P133 r4/r5 + P134 r4/r5 实证已用到第 5 读（r5），1+4 为唯一完全覆盖实证轮次的行值）；配套照方案书全量落地；「5 例 vs 4 例」口径差异按挂账块 4 例为准、附记录态注记；备选 A′/B/C/D 不采。
- b 双语等价与守恒计划：采纳。c 波及面与文档同步清单：采纳；**COD-1 采纳主控判定 = 本片不写 DEV_PLAN**（准则 §1.8.2 / §11.2 OB-12 + P129 先例；起跑消息该项系起草冲突、以准则为准，不记 D）。d 环境确认：确认。e 轮次确认：确认（② 默认不派 + 升级条款；③ Flash 必派 ≥1；⑤ V4 Pro 1+1；⑥ MAI ≤3 必做；盲审 = 不抽；⑦ = 预设 Sol Max 1 终审 + 2 复审收窄 + Neon Extra High 交叉 1，低于治理片行 1+4 字面、系用户 2026-12-27 裁定、如实标注、不得作先例；GLM ×3；⑧ 实派；探针 0；全档不得加轮）。
- 边界：门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）/ `tools/gates/**` 判据本体 / 生产代码零改动；SELFTEST 849/849 不变；准则升版仅限 §7.5 相关条款与配套注记；不 commit/push（停于 ⑩ 报授权）、不做 gitee；磁盘成本账本持久化与 P133 R-1/R-8 维持挂账。

## 2 本片已落盘变更（R-1–R-9；CN/EN 同位）

| 编号 | 位置 | 修订要点 | CN/EN 行 |
|---|---|---|---|
| R-1 | 准则头部版本行 | v1.99 / 2026-12-19 → v1.100 / 2026-12-27 | 3 / 3 |
| R-2 | §0.3 变更日志表尾 | 新增 v1.100 行（四栏，含受影响在飞切片 `P144 DIRECTIVE-S7.5-QUOTA-REVISION-2`） | 148 / 148 |
| R-3 | §7.5「⑦ · M 档」行 | 1（终审）+ 2（复审）→ 1（终审）+ 4（复审）；v1.100 起第 3 次复审只核上一轮 Medium+ 闭合路径、第 4 次只核第 3 次 Medium+ 闭合路径；收窄口径同 L 档行；不得中途升档 | 863 / 863 |
| R-4 | §7.5 修订依据段 | 追加 v1.100 校准段（本次挂账四例 P133 r4/r5 + P134 r4/r5；仅以其中 Medium+ 闭合路径佐证新收窄形态，不整轮视为同型、不替代 §1.7.4 (ii) 计数真值源；适用前提；收窄约束不变；指向 C.0bl 与 P144 报告对） | 871 / 871 |
| R-5 | §7.5 修订触发段尾句 | 追加第二例触发链闭环（本次挂账的四例（P133 r4/r5、P134 r4/r5；该枚举仅指本次销项范围，全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准）由 P144 落地；§1.7.4 (ii) 窗口自 v1.100 整条归零重计；§12.4 挂账块四条销项、保留不计数） | 873 / 873 |
| R-6 | §12.4 按比例抽查记录块 | 新增 ⑬ P144 判定行（不抽；三触发词不成立；窗口自 P135 起；P135–P143 均属必抽类（不计入按比例分子）；P144 为窗口第 1 片 < 4） | 1349 / 1349 |
| R-7 | §12.4 同类额度例外处置记录块 | 新增 P144 销项条目（§7.5 第二次修订落地；四条销项保留不计数；窗口自 v1.100 整条归零重计；记录态注记：ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照另称的 P136 r4 / P137 r4 / P139 r5 未入本块逐行账、不追改、不纳入本销项计数、按 §11.1 保留） | 1368 / 1368 |
| R-8 | 附录 C.0bl | 新增 P144 记录块（仅为留痕、无正文效力；9 行表） | 2786 起 / 2786 起 |
| R-9 | `docs/ADR_REGISTER{,_EN}.md` | 新增 ADR-070（P144 立项 + 停点 1 裁定；四要素；硬边界；ADR max 69→70） | 81 / 82 |

- 台账 `docs/t027/REMAINING_SLICES{,_EN}.md`：P144 段新增（全字段 + 起跑登记 + 停点 1 裁定行；CN/EN 各 `+26/-0`）。
- 证据包 `docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/`：00-briefing / freedom-list / input-list / 00-step0 基线 / 01-plan 方案书 / 02-stop1 候选与裁定 / 02-directive 修订记录与 diff / 03-verify ③ 报告与处置 / 04-reviews 输入包与 diff / 06-dispatch-receipts。
- 变更规模（`git diff --numstat HEAD` 实测）：准则对 CN/EN 各 `+23/-4`；ADR 对各 `+1/-0`；台账对各 `+26/-0`（三对均对称）。
- 哈希（改前 → 改后）：准则 CN `6d50b106…ee49` → `bb13a762…caf8`（622487 字节）；EN `c43125f9…b427` → `61a73a65…e556`（758436 字节）；ADR CN `1ac3ca79…829a` → `8da6169e…ad0a`；EN `4c5df018…42d7` → `912c3670…edfc`（全量与字节数见 `02-directive/directive-revision-record.md` 与 `pre-change-sha256.txt`）。
- 六形状（准则 CN/EN）：行数 2869/2869；加粗 6814/6814；竖线 4981/4981；空行 643/643；反引号 7826/7826；标题行号序列全等（G3(a.2) 通过）。
- `05-input-changes.diff`（六文件：准则对 + ADR 对 + 台账对）/ `05-input-docs.diff`（四文件：准则对 + ADR 对）已生成，与当前 `git diff HEAD` 同源。

## 3 可机械核验验收断言（方案书 §5；V-1–V-10）

| # | 断言 | 核对方法 |
|---|---|---|
| V-1 | §7.5 M 档行「1（终审）+ 4（复审）」↔ §0.3 v1.100 行逐字对应；头部 = §0.3 最新 = v1.100 | `--check=G1-b`；diff hunk 对照 |
| V-2 | SELFTEST 849/849 不变 | `node tools/gates/selftest.js` → `PASS 849/849` |
| V-3 | `tools/gates/**` 判据本体零改动（101 条路径逐路径口径） | 从固定基线 `HEAD = d2683e6` 枚举 `tools/gates/**` 101 条路径，逐路径比对 `SHA256(git show HEAD:<path>)` 与 `SHA256(交付工作树字节)` 全等；另核 `git status --porcelain -- tools/gates` 空（无新增/删除/修改/未跟踪路径）；见 §7 |
| V-4 | 保护路径单列：门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`docs/INSTALLATION{,_EN}.md`、`schemas/**`、`testdata/contracts/**`（fixtures 157）零改动 | ① 门表对与 CONTRACTS 对按 `02-directive/pre-change-sha256.txt` 基线 SHA256 对交付字节复算恒等（4/4）；② INSTALLATION / schemas 以 `git status --porcelain` / `git diff --name-only HEAD` 路径级为空核对；③ `testdata/contracts/**` 按固定基线 `HEAD = d2683e6` 相对路径清单（`git ls-tree -r --name-only HEAD testdata/contracts`）逐路径比对 `SHA256(git show HEAD:<path>)` 与交付工作树字节全等 + `git status --porcelain -- testdata/contracts` 空（含未跟踪检查）；④ `npm test --prefix tools/contracts`（4/4）单列为契约行为证据；见 §7 |
| V-5 | 准则对 numstat 对称 + 六形状全等 + G3(a.1) | `--check=G3-a` |
| V-6 | G4b `unknown=[]`（白名单 65 不变） | `--check=G4b` |
| V-7 | G6-4 零命中 | `--check=G6` |
| V-8 | §12.4 挂账销项：P134 既有条目保留不删；P144 销项条目点名四条 | diff 无删除行（该块）+ grep |
| V-9 | §12.4 抽查块 ⑬ P144 判定行在位 | grep `⑬ P144 判定` |
| V-10 | 附录 C.0bl + 台账 P144 段 + ADR-070 + 报告对落盘 | 文件清单 + 逐项内容断言（G6-7 不识别 `P144` / `ADR-070` 名称，不作完整性判据；口径见 §7） |

## 4 ③ 事实核对结论（详见 `03-verify/tester-report.md` + `tester-findings-disposition.md`）

- ③（`prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`）结论行：`TEST: DONE`；Critical 0 / High 0 / Medium 0 / Low 1（F-01：台账状态行「停点 1 待裁定」滞后） / Info 2（F-02 当前阶段门禁原始读数待归档；F-03 报告对与 MANIFEST 待 ⑧a/⑨）。
- F-01 已原位整改（CN `停点 1 已裁定（候选 A）` / EN `stop point 1 ruled (candidate A)`；台账 numstat 仍 `+26/-0` 对称）。F-02 / F-03 留待 ⑨ / ⑧a 收口。

## 5 审查输入清单（只读）

1. `docs/DELIVERY_DIRECTIVE.md` / `docs/DELIVERY_DIRECTIVE_EN.md`（v1.100 全文；重点 §0.3、§7.5、§12.4、附录 C.0bl）
2. `docs/ADR_REGISTER.md` / `docs/ADR_REGISTER_EN.md`（ADR-070）
3. `docs/t027/REMAINING_SLICES.md` / `docs/t027/REMAINING_SLICES_EN.md`（P144 段）
4. `01-plan/01-proposal-r1.md`（① 方案书）
5. `02-stop1/02-stop1-candidates.md` / `02-stop1/02-stop1-ruling.md`
6. `02-directive/directive-revision-record.md` / `directive-changes.diff` / `pre-change-sha256.txt`
7. `03-verify/tester-report.md` / `tester-findings-disposition.md`
8. `05-input-changes.diff` / `05-input-docs.diff`
9. `00-briefing.md` / `00-step0/baseline-summary.md` / `freedom-list.md` / `input-list.md`
10. `docs/validation/p129-directive-s7.5-quota-recalibration.md`（先例）

## 6 硬边界（零改动，须审查核对）

门表 `s1-exit{,_EN}.md`、CONTRACTS 对、INSTALLATION 对、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v120 及更早快照、P125–P143 报告对与证据包、README、OPERATIONS、ARCHITECTURE / BUSINESS_WORKFLOWS、SECURITY、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、tmp/P135-S2-REAL-DISPATCH-PILOT、.github。

## 7 ⑨ 核实口径补记（V-3 / V-4 / V-10）与编码归一记录

- **V-3（固定基线 101 门禁路径逐路径口径）**：固定基线 = `HEAD = d2683e6`。⑨ 从 `git ls-tree -r --name-only HEAD tools/gates` 枚举 `tools/gates/**` 的 101 条路径；对每条路径分别计算 `SHA256(git show HEAD:<path>)`（基线字节）与 `SHA256(交付工作树字节)`，断言 101/101 全等；另核 `git status --porcelain -- tools/gates` 为空（无新增 / 删除 / 修改 / 未跟踪路径）。`00-step0/tools-gates-baseline-sha256.txt` 记的是 `git ls-tree -r HEAD tools/gates` 的 101 条 blob ID（仅作路径清单与 Git 对象身份对照，不作字节哈希）；`02-directive/pre-change-sha256.txt` 只含四份变更文档与受保护文档基线（门表对、CONTRACTS 对），不含 `tools/gates/**`。原始读数归档 `05-gates/protected-paths-final.txt` 与 `05-gates/gate-final-*.txt`。
- **V-4（保护路径单列）**：① 门表 `docs/validation/s1-exit.md` / `docs/validation/s1-exit_EN.md` 与 `docs/CONTRACTS.md` / `docs/CONTRACTS_EN.md` 按 `02-directive/pre-change-sha256.txt` 的基线 SHA256 对交付字节复算恒等（4/4）；② `docs/INSTALLATION{,_EN}.md`、`schemas/**` 以 `git status --porcelain` / `git diff --name-only HEAD` 路径级为空核对；③ `testdata/contracts/**` 按固定基线 `HEAD = d2683e6` 枚举相对路径（`git ls-tree -r --name-only HEAD testdata/contracts`），逐路径比对 `SHA256(git show HEAD:<path>)` 与 `SHA256(交付工作树字节)` 全等，并核 `git status --porcelain -- testdata/contracts` 为空（含新增、删除、修改、未跟踪）；④ `npm test --prefix tools/contracts`（4/4）单列为契约行为证据（不替代 ③ 的字节核对）；原始读数归档 `05-gates/protected-paths-final.txt` 与 `05-gates/`。
- **V-10（内容断言）**：⑨ 对附录 C.0bl、台账 P144 段、ADR-070、报告对 CN/EN 两侧分别作存在性与内容要点断言（不只 grep 标题）；G6-7 不识别 `P144` / `ADR-070` 名称，不作完整性判据；原始读数归档 `05-gates/report-content-final.txt` 与报告对 §7。
- **编码归一记录（`05-input-package.md`）**：初版落盘为无 BOM + CRLF（编码形态与换行计数与 ⑥ r1 I-01 读到的 BOM=0、CR=70、LF=70 一致）；8544 字节与历史 SHA256 `bb38dfa0715a3f34cdda7d2710648cadc86f4386d89d7c431588040cee22becf` 为按现字节逐字节回推的读数（未获独立印证）。现已仅做编码归一为 UTF-8 with BOM + LF（不改正文），归一后 8477 字节 / SHA256 `f019d0a7e7990f6ff5a31a1b0306d9f281b79bf36494b09a10ec26a7e7adf9e9`；其后本包多次补记，最终哈希见 `MANIFEST.md` / `SHA256SUMS.txt`。
