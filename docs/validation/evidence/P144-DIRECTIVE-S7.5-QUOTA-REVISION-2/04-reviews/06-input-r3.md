# ⑥ 独立扫描 r3 输入（事实、锚点与原始读数；不附 ⑤/⑥/⑦ 前序审查结论）

- 切片：P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（§7.5 额度分层第二次修订 · 治理片 docs-only · M · 中高风险 · `[SLICE]` · 探针 0）
- 基线：`HEAD = origin/main = d2683e61e1921cb549ea24320cbc21be3c1e6e09`；准则 v1.99 → v1.100（MINOR，2026-12-27）
- 审查对象：当前工作树相对 HEAD 的已落盘改动（6 个受跟踪文件 + 证据包未跟踪件）
- 盲态声明：本输入不含任何前序审查结论。请勿读取 `04-reviews/` 下除 `06-input-r3.md`、`06-input-gates-r3.txt` 之外的任何文件，也不要读取 `06-glm/`；只以磁盘工件与本文件及原始读数独立判定。

## 1 停点 1 裁定（用户 2026-12-27）

候选 A 采纳：§7.5「⑦ · M 档」行 1+2 → 1+4（第 3、4 次复审只核前轮 Medium+ 闭合路径；适用前提同 L 档行 v1.98 口径）；配套照方案书全量落地；「5 例 vs 4 例」口径差异以挂账块 4 例为准 + 记录态注记；COD-1：本片不写 DEV_PLAN（准则 §1.8.2 / §11.2 OB-12 + P129 先例）；⑦ 预设 = Sol Max 1 终审 + 2 复审（第 2 次收窄）+ Neon Extra High 交叉 1（低于治理片行 1+4 字面，系用户裁定、不得作先例）。

## 2 ⑦ r2 停点裁定（用户 2026-12-27；转录 `04-reviews/07-r2-ruling.md`）

- M-01 取证口径 = 选项 A 子口径 b 为正式口径（486 个 tracked `.go` 全量 gofmt 空 + 盘上字节 == HEAD（0 mismatch）+ 本片零 Go 改动），子口径 a 为补充证据（干净同字节隔离工作树真跑原 `gofmt -l .` 取空输出）；前提 = 不改冻结 P135 工作集、不删 tmp。
- 整改授权：R2-01（输入包 §7 按 101 门禁路径固定基线枚举重写；V-3 口径同步；V-4 单列保护路径）；R2-02（触发段 §7.5 第 873 行 CN/EN 改为 §1.7.4 (ii) 限定的「本次挂账的四例」类措辞）；R2-03（L-02 归属措辞限定）；M-02（⑥ r3 补 Section D）。

## 3 变更清单（受跟踪 6 文件；CN/EN 同位）

| 编号 | 文件 / 位置 | 要点 |
|---|---|---|
| R-1 | 准则头部版本行 | v1.99 / 2026-12-19 → v1.100 / 2026-12-27（行 3 / 3） |
| R-2 | §0.3 变更日志表尾 | 新增 v1.100 行（四栏；含 M 档 1+4 校准、触发段闭环、§12.4 销项与判定行、ADR-070、C.0bl、零触边界声明）（行 148 / 148） |
| R-3 | §7.5「⑦ · M 档」行 | 1（终审）+ 2（复审）→ 1（终审）+ 4（复审）；v1.100 起第 3 次复审只核上一轮 Medium+ 闭合路径、第 4 次只核第 3 次 Medium+ 闭合路径；收窄口径同 L 档行；档位不得中途升档（行 863 / 863） |
| R-4 | §7.5 修订依据段 | 追加 v1.100 校准段：本次挂账四例（P133 r4/r5、P134 r4/r5）；仅以其中 Medium+ 闭合路径佐证新收窄形态（四例为本次挂账样本，不整轮视为同型、不替代 §1.7.4 (ii) 计数真值源）；适用前提；收窄约束不变；指向 C.0bl 与 P144 报告对（行 871 / 871） |
| R-5 | §7.5 修订触发段尾句 | 追加第二例触发链闭环：本次挂账的四例（P133 r4/r5、P134 r4/r5；该枚举仅指本次销项范围，全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准）由 P144 落地；§1.7.4 (ii) 窗口自 v1.100 整条归零重计；§12.4 挂账块四条销项、保留不计数（行 873 / 873） |
| R-6 | §12.4 按比例抽查记录块 | 新增 ⑬ P144 判定行（不抽；三触发词不成立；窗口自 P135 起；P135–P143 均属必抽类（不计入按比例分子）；P144 为窗口第 1 片 < 4）（行 1349 / 1349） |
| R-7 | §12.4 同类额度例外处置记录块 | 新增 P144 销项条目（§7.5 第二次修订落地；四条销项保留不计数；窗口自 v1.100 整条归零重计；记录态注记：ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照所称 P136 r4 / P137 r4 / P139 r5 未入本块逐行账、不追改、不纳入本销项计数、按 §11.1 保留）（行 1368 / 1368） |
| R-8 | 附录 C.0bl | 新增 P144 记录块（仅为留痕、无正文效力；9 行表；接 C.0bk 后、C.1 前）（行 2786 起 / 2786 起） |
| R-9 | `docs/ADR_REGISTER{,_EN}.md` | 新增 ADR-070（P144 立项 + 停点 1 裁定；四要素；硬边界；ADR max 69→70）（行 81 / 82） |

- 台账 `docs/t027/REMAINING_SLICES{,_EN}.md`：P144 段新增（全字段 + 起跑登记 + 停点 1 裁定行 + 状态行更新；CN/EN 各 `+26/-0`）。
- 证据输入包 `04-reviews/05-input-package.md`：V-3 / V-4 行与 §7 已更新为固定基线 101 门禁路径逐路径口径 + 保护路径单列 + 编码归一记录。

## 4 量化读数（当前磁盘实测）

- `git diff --numstat HEAD`：准则对 CN/EN 各 `+23/-4`；ADR 对各 `+1/-0`；台账对各 `+26/-0`（三对均严格对称）。
- 当前字节 SHA256：准则 CN `75fb5af09cee64e24fa4da624dbca2d8e6cb3292fe70dec11e7bd095594c5a11`（622492 B）；EN `5b8734e09bf169ccb0a3d39583ce0e481f811429483ab0589940366b3b255794`（758450 B）；ADR CN `97b0b7ac56d3c9b13645faddb176b6edfd0f5c57594eede83a5fa4a7812ae544`；ADR EN `992319d07c4b085efaab319e6f636d3acf2b28008b6899ec1e73cf86188ebb39`；台账 CN `cc64e8b0158e0dbaef483fbcac4b3ef3bca62ca03828c8f44a865369ed8370a1`；EN `6bc5544cffb17804b4566562c34c7960944a1e4314388bc77d0895a58e04390c`。
- 六形状（准则 CN/EN）：行数 2869/2869；加粗 6814/6814；竖线 4981/4981；空行 643/643；反引号 7826/7826；标题行号序列全等。
- 变更差异快照：`04-reviews/05-input-changes.diff`（六文件）/ `05-input-docs.diff`（四文件）；修订记录 `02-directive/directive-revision-record.md`。

## 5 可机械核验验收断言（V-1–V-10）

| # | 断言 | 核对方法 |
|---|---|---|
| V-1 | §7.5 M 档行「1（终审）+ 4（复审）」↔ §0.3 v1.100 行逐字对应；头部 = §0.3 最新 = v1.100 | `--check=G1-b`；diff hunk 对照 |
| V-2 | SELFTEST 849/849 不变 | `node tools/gates/selftest.js` → `SELFTEST: PASS 849/849` |
| V-3 | `tools/gates/**` 判据本体零改动（101 条路径逐路径口径） | 从固定基线 HEAD 枚举 101 条路径，逐路径比对 `SHA256(git show HEAD:<path>)` 与 `SHA256(交付工作树字节)` 全等；另核 `git status --porcelain -- tools/gates` 空；见 `05-input-package.md` §7 |
| V-4 | 保护路径单列：门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）零改动 | 门表对与 CONTRACTS 对按 `02-directive/pre-change-sha256.txt` 基线 SHA256 对交付字节复算恒等（4/4）；INSTALLATION / schemas 路径级为空；fixtures（157）由 `npm test --prefix tools/contracts`（4/4）断言 |
| V-5 | 准则对 numstat 对称 + 六形状全等 + G3(a.1) | `--check=G3-a` |
| V-6 | G4b `unknown=[]`（白名单 65 不变） | `--check=G4b` |
| V-7 | G6-4 零命中 | `--check=G6` |
| V-8 | §12.4 挂账销项：P134 既有条目保留不删；P144 销项条目点名四条 | diff 无删除行（该块）+ grep |
| V-9 | §12.4 抽查块 ⑬ P144 判定行在位 | grep `⑬ P144 判定` |
| V-10 | 附录 C.0bl + 台账 P144 段 + ADR-070 + 报告对落盘（报告对与 MANIFEST 待 ⑧a/⑨） | 文件清单 + 逐项内容断言（G6-7 不识别 `P144` / `ADR-070`，不作完整性判据） |

## 6 硬边界（零改动）

门表 `s1-exit{,_EN}.md`、CONTRACTS 对、INSTALLATION 对、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v120 及更早快照、P125–P143 报告对与证据包、README、OPERATIONS、ARCHITECTURE / BUSINESS_WORKFLOWS、SECURITY、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT`、`.github`。

## 7 gofmt 取证口径（M-01 用户裁定）与原始门禁读数

- 原始门禁读数见 `04-reviews/06-input-gates-r3.txt`：三作用域 `node tools/gates/gate.js --all --skip-base` 原始输出 + `--selftest` 尾行 + `git status --porcelain` + `git diff --numstat HEAD`。
- **G8-a** 在 ⑧a 封包 `MANIFEST.md` / `SHA256SUMS.txt` 前预期为 FAIL；**index 作用域 G5(f)** 在 ⑩ 暂存前预期为 FAIL；均不属越界发现。
- Base 门禁（含 `gofmt -l .`）被 `--skip-base` 跳过：原工作树 `gofmt -l .` 列出 gitignored 冻结 P135 工作集两文件（非本片改动、只读不可动）。用户 2026-12-27 裁定：正式取证口径 = 486 个 tracked `.go` 全量 gofmt 空 + 盘上字节 == HEAD（0 mismatch）+ 本片零 Go 改动；补充证据 = 干净同字节隔离工作树真跑原 `gofmt -l .` 取空输出。原始读数见 `04-integration/gofmt-isolated.txt`。

## 8 输出格式契约（必须严格满足；供 G7-f sixstage 逐字转录）

请输出严格 Markdown，**不要使用三反引号代码围栏**，并**恰好**包含以下五个二级标题（顺序固定，字母各出现一次）：

```
## Section A 范围与方法
## Section B 发现
## Section C 核验细节
## Section D 可证伪性审计
## Section E 未验证部分与推翻条件
```

- 最后一行（块末结论行）必须为闭集结论之一：`INDEPENDENT SCAN: PASS`（Section B 为「无」）或 `INDEPENDENT SCAN: FINDINGS`（Section B 含严重度行）。请**只在块末写一次**结论行。
- Section B：若无发现，只写一行「无」（不得写表格、不得出现 Critical/High/Medium/Low 的严重度行）；若有发现，用表格列出（严重度在单元格中为 `Critical` / `High` / `Medium` / `Low` 之一），且结论必须是 `INDEPENDENT SCAN: FINDINGS`。
- **Section D 必须满足 §7.2.2-D**：逐条给出「若删掉某守卫/约束，哪个检查或断言会红、哪个不会红」，并明确列出你认为**没有覆盖**的不变量。建议逐条用表格或编号列出（至少 6 条守卫：如 §7.5 M 档 `1+4` 数值、第 3/4 次复审前轮 Medium+ 适用前提、双语六形状对称、§12.4 销项条目、G1-b 版本一致、G4b 白名单、G7-f sixstage 契约、V-3 101 路径零改动等）。
- Section E：写「我无法验证的部分」+「什么会推翻我的 PASS」。
