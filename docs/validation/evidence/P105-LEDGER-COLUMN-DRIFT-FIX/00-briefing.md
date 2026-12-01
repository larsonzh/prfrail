切片：P105 LEDGER-COLUMN-DRIFT-FIX 台账列数漂移修形片（M 档 · docs-only ·
停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）
=====================================================================

【〇·零】记忆唤醒（开场必读；起草惯例红线，未登入准则/OB/ADR）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档——用户
2026-12-01 裁定回归默认：快照与收尾业务 Flash 适用；**不取 Max**：
主控连续漂移 ≥2 次 ⇒ 停下报终态，不静默换档；方案书等长输出按
§13.1.16 分批，单次 ≤10,000 字符）。本片 = P105，M 档 docs-only
修形片，片名 = `LEDGER-COLUMN-DRIFT-FIX`。**停点 1 为真实停点**：
① 产出五项候选后**停下报用户裁定**（下方「推荐方向」仅供裁定参照，
主控不得自行决定）；用户裁定后按裁定继续 ②→⑩ **无人值守执行**
（不等待用户），任何一环命中「停止条件」⇒ 停下报终态、不进入下一环；
**任何 commit/push 一律不执行**（⑩ 停下、暂存、报提交授权请求）。
目标 = 把 P104 WP1 体检出的 100 条表格列数漂移底稿中的**活文档部分**
逐条修形清零（底稿含冻结快照命中 15 条不修，§11.1；RC-1 的 55 条为
连带报出零改动、实际只修 9 条分隔行；修法三选一 A 转义 `\|` > B 改写
措辞 > C 单元格归一；内容逐字保全）。步骤 0 顺带登记 OB-154（试点
顺延第 31 次独立登记位，既定模式）。档位启动前设定、不得中途升档
（§8.3）。不预设临时授权。**预算口径（硬）**：模型环境**无法读取
credits 值** ⇒ 不设 credits 机械停点；预算控制面 = 档位 × 轮次
（按 〇 清单执行，**任何一档不得加轮**）；credits 由 operator 侧
计量，回执不要求报 credits 数字。

关键锚点（步骤 0 须实测核对，以仓库实况为准）：
- HEAD / origin = `733d3c5`（实况）；准则 = v1.89（本片预计升 v1.90）；
  SELFTEST = 820/820（本片不改断言，不变）；三作用域 = TOTAL_FAIL=0
- 滚动窗口 v87 / v88 = 216 / 217（按磁盘 LF 计数；v88 行数由 v89 复核）
- 机械读数 ADR 48 / OB 153 / DR 20 / 顺延独立登记位 30（OB-153；
  本片步骤 0 登记第 31 次后 OB=154、顺延=31）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识与停点 1
- 编号 P105；标识 LEDGER-COLUMN-DRIFT-FIX；分级 [SLICE]；类型 =
  docs-only 修形片（P104 WP1 漂移清单的修形落地）；规模 = M；
- 步骤链：0（含 OB-154 顺延登记）→ ① 方案书 → **停点 1（停下报
  用户裁定，主控不得自行决定）** → ② 修形执行（按裁定）→ ③ 机械
  核对与重扫 → ④ 门禁 → ⑤ 预审 → ⑥ 独立扫描 → ⑦ 终审 →
  ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩（暂存 + 报授权请求，**不
  commit/push**）；
- 主控 = DeepSeek V4.1 Flash (deepseek) **High**（用户裁定回归默认）；
  ① 架构 = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（operator
  UI 档位 = Max，用户 2026-12-01 裁定保持）；② = `prfrail-implementer`
  + Flash（修形执行 + 一次性脚本）；③ = `prfrail-tester` + Flash
  （锚点实测 / 重扫验证 / 六形状与 numstat）；⑤ = `deep-reasoner` +
  V4 Pro（UI 档 Max）；⑥ = `independent-reviewer` + `MAI Code 2
  Flash (copilot)` **必做**（批量修形脚本与三选一判定的逻辑须独立
  扫描；≤3 轮按 §7.2 判定）；⑦ = `independent-reviewer` +
  `GPT-5.3-Codex (copilot)` **M 档 1 终审 + 2 复审（1+2，§7.5）**
  （不触判据本体 ⇒ 深度档不适用，常规档）；⑧a/⑧b =
  `prfrail-documenter` + Flash；批量辅助 GLM-5.3-Flash ≥2
  （`deep-reasoner` + `GLM-5.3-Flash (glm)`，禁 `glm-5.3`）；盲审
  不抽；探针 0；
- **停点 1 五项候选的推荐方向（仅供用户裁定参照，不得作先例，
  主控不得自行决定）**：
  a. 片名 / 规模 / 类型 = `LEDGER-COLUMN-DRIFT-FIX` / M / docs-only
     修形片（采纳否）；
  b. 修形范围与修法 = 修形底稿 = `P104-STRATEGIC-READINESS/05-scan/
     table-cols.csv` 的 100 条**减去冻结快照命中**（实测 15 条：
     CHECKLIST_v51–v87 等，§11.1 不追改）⇒ **方案书须给出排除后的
     实际可修条数与逐文件清单**；RC 处置映射按 P104 报告 §2 原口径：
     RC-1 只修 9 条分隔行本身多余的 1 格、被连带的 55 条零改动仅
     作重扫验证；RC-2 删表内切块空行并把块首短格行补齐（双语同改）；
     RC-3 越界竖线转义 `\|`；RC-4 删行末重复格；RC-5 补换行拆回两条
     记录；修法三选一（A 转义 > B 改写 > C 归一）与 P104 方案书 §2
     一致；**内容逐字保全**（转义不改字面、改写只动管道相关措辞、
     归一/拆行只动单元格边界）；范围仅**活文档**（`DELIVERY_DIRECTIVE
     {,_EN}` / `CHECKLIST_v88{,_EN}` / `REMAINING_SLICES{,_EN}` /
     `docs/validation/*.md`（排除 evidence/**）/ `docs/` 根与
     `docs/t027/` 其余活跃 `.md`）；**排除**：冻结快照（CHECKLIST_v87
     及更早）、`evidence/**`、`tmp/**`、`schemas/`；`CONTRACTS{,_EN}`
     若在清单内 ⇒ 仅允许 A 类转义、不改任何契约语义（是否纳入修形
     由本项裁定确认）；
  c. 升版 = MINOR v1.90（头部 + §0.3 新行 + §12.4 OB-154 行 +
     本片改动的漂移行；零规则语义变更、零判据改动）；
  d. OB-154 顺延登记（步骤 0，现象 = 试点继续顺延第 31 次，机械
     核对 = 独立登记位最大第 30 次（OB-153），四要素 + 不得作先例）；
  e. 模型与轮次（如上 ⑦ 常规 Codex 1+2 / ⑥ ≤3 必做 / ⑤ 1+1 /
     GLM ≥2 / 探针 0；全部档位**不得加轮**，用尽仍有关键缺口 ⇒
     按停止条件 ⑤ 停）；
- **停止条件（任一命中 ⇒ 停下报终态，不进入下一环）**：① 方案书
  出现 Medium+ 设计风险或与准则冲突；② ⑤⑥⑦ 报 Medium+ 且原位
  重跑后仍未清零（§5.3）；③ R 达 2（§9.2）；④ 临时件 D 达 3（§5.1
  累计上界，P104 先例）；⑤ ⑦ 额度用尽（§7.8.3）；⑥ 主控连续漂移
  ≥2 次。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P105 段尚未登记 ⇒
步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P105 — `LEDGER-COLUMN-DRIFT-FIX`（台账列数漂移修形 · docs-only）
| 字段 | 内容 |
|---|---|
| 标识 | `LEDGER-COLUMN-DRIFT-FIX`（台账编号 = P105；来源 = P104 WP1 漂移清单 + v88 快照 §四 层 3 登记位 + 用户 2026-12-01 点名） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | 底稿 100 条漂移（36 份文档）中活文档部分逐条修形清零（排除冻结快照命中 15 条；RC-1 实修 9 条分隔行 + 55 条连带仅重扫验证；实际改动行数以停点 1 方案书实算为准）；步骤 0 登记 OB-154（顺延第 31 次） |
| 依赖 | P104 闭环；`docs/validation/strategic-readiness{,_EN}.md` §2 的 RC-1…RC-5 表与证据包 `P104-STRATEGIC-READINESS/05-scan/table-cols.csv`；v87 裁定 B 与 P100 DR-9 修形先例；无其它前置 |
| 规模 | M |
| 步骤 | 0 → ① → **停点 1（用户裁定）** → ② 修形 → ③ 重扫与核对 → ④ → ⑤ → ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存，不提交） |
| 现状缺口 | 活文档约 85 条范围内表格列数漂移（不碰不红、一改就红，潜伏雷；冻结快照 15 条不修）；顺延独立登记位待补第 31 次 |
| 交付物 | ① 方案书（RC 处置映射 + 逐文件修法选择 + 重扫验收口径）；② 修形清单（逐行 file:line + 修法 + 前后对照 + 零改动连带行验证记录）；③ 准则 v1.90；④ 报告对 `docs/validation/ledger-column-drift-fix{,_EN}.md`；⑤ 台账 P105 段与完成记录；⑥ 证据包 `docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/` |
| 验收证据 | ① 修形范围内重扫（复用 P104 扫描口径）漂移 = 0（冻结件与排除集不计）；② 三作用域 TOTAL_FAIL=0 + CI 双腿 success；③ 双语六形状全等 + numstat 对称；④ SELFTEST 820/820 不变；⑤ 内容逐字保全抽查（每条修形 diff 只含管道相关差异） |
| 边界 | docs-only：不改任何规则条文、不改判据本体、不动 `tools/gates/**` / `internal/**` / `ci.yml` / workflows / schema / fixtures；不修冻结快照（CHECKLIST_v87 及更早）与 evidence/**；CONTRACTS 若有命中仅 A 类转义（按停点 1 b 裁定）；G5-b 闭集不动；不新增 ADR；不做 gitee；不 commit/push |
| 分级 | `[SLICE]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P105-LEDGER-COLUMN-DRIFT-FIX/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `GPT-5.3-Codex (copilot)` M 档 1+2（不触判据本体 ⇒ 常规档）；⑥ = `MAI Code 2 Flash (copilot)` 必做 ≤3；⑤ = V4 Pro 1+1（UI 档 Max）；GLM-5.3-Flash ≥2；盲审不抽；主控 = Flash High；**预算控制 = 档位 × 轮次硬上限、不得加轮；credits 由 operator 侧计量** |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v88 快照闭环 |

一 背景与目标
- 背景：P104 WP1 体检发现 100 条表格列数漂移（36 份文档；其中冻结
  快照命中 15 条），只列了修形方案未动任何行；这些行「不碰不红、
  一改就红」是后续所有片改台账的潜伏雷；用户 2026-12-01 点名先起
  修形片再起试点片。
- 目标：见权威输入「目标」字段。停点 1 五项候选与停止条件见 〇。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写
§2.2 限定名，以 operator UI 当前显示为准）
- 见 〇 的模型清单；②③ 载体按 §2.2 三元组；⑤ 调用隔离 R2.6；审查
  输入包消毒（§7.3）；计量以轮次与档位为单一可执行真值源（对照 〇
  清单；credits 数值不在回执要求内）。

三 环境声明
- Ubuntu VM 不开、代理不开、不做 gitee、**不 commit/push**；⑨ =
  三作用域 `--all --skip-base` 全绿 + SELFTEST 820/820（不变）+
  双语六形状。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v88{,_EN}.md §一）：HEAD
  实况 `733d3c5`；准则 v1.89；SELFTEST 820/820；三作用域 0；v87/
  v88 = 216/217（磁盘 LF）；机械读数 ADR 48 / OB 153 / DR 20 /
  顺延独立登记位 30；tmp 断言两件。≥2 项不符 ⇒ 先报终态读数再继续；
- 台账 P105 段「⬜ 未立项」→「执行中」（双语）；OB-154 顺延登记
  （§12.4 双语，按推荐方向 d）；R/D = 0 基线；临时件落点；input-list
  + freedom-list；00-briefing 落盘（§13.1.10）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2
  逐字机械读取并附脚本 stdout 原文（若本会话 debug 日志不含
  transcript 须显式标注「未机械校验」并作为已知事实登记，不得引用
  任何未留痕先例）；**提交纪律（P98 纠正口径，硬）**：本片任何
  commit/push 一律不执行，⑩ 停下报授权请求。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v88.md 及 _EN（§一 锚点 / §四 层 3 登记位 /
   §五 / §六）；
2. docs/validation/strategic-readiness{,_EN}.md（P104 报告，§2 的
   RC-1…RC-5 根因表与修法口径）；
3. docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/
   table-cols.csv + table-cols.json（100 条逐行读数）；
4. docs/DELIVERY_DIRECTIVE.md §6.3 的 G1-a 行 / §11.1 / §13.1.10 /
   §13.2.2；
5. 修形先例：P100 的 DR-9 五格重拆（`gates-hygiene{,_EN}.md` 报告）
   与 v87 裁定 B（OB-104/113 单格合并）；
6. docs/CODING_CONVENTIONS.md（.md = BOM + LF；.json = 无 BOM + LF）。

六 修形要点（缺一退回）
- 工作底稿 = table-cols.csv 剔除冻结快照行（15 条）；RC-1 按报告
  口径只修 9 条分隔行、55 条连带行零改动并记录验证；每条 diff 只
  允许管道相关差异（转义符、措辞、单元格边界），其余字节零变动；
- 重扫验收：复用 P104 扫描口径（先剔 `\|`、分隔行/块首行基线、
  列数比对），修形范围内漂移 = 0（冻结件与排除集不计）；
- 六形状与 numstat：CN/EN 同步修形，逐行镜像、numstat 对称；G4b
  新字预检（B 类改写措辞可能引入未登记汉字 ⇒ 预检 + 改写规避或
  按 2026-10-25 裁定登记 cjk-newwords）；
- 停点 1 裁定落地核对：收到用户裁定后逐条核对 a–e，严格按裁定执行
  ②③；裁定超出本片边界 ⇒ 停下报终态；
- 停止条件六条全程生效（见 〇）；
- ⑩：门禁全绿 + 精确暂存 + 报告终态四连 + 提交授权请求（含建议
  提交信息），**不 commit/push**。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. 活文档漂移行逐条修形（范围与 RC 处置映射见停点 1 b；CN/EN 同步）；
2. docs/DELIVERY_DIRECTIVE{,_EN}.md：v1.90（头部 + §0.3 新行 +
   OB-154 行 + 本片触及的漂移行）；
3. docs/t027/REMAINING_SLICES{,_EN}.md：P105 段新增（⬜→🔄→✅）+
   完成记录；
4. docs/validation/ledger-column-drift-fix{,_EN}.md（报告对，新增，
   双语严格镜像 + artifacts 围栏 + sixstage 围栏（⑥ 最终消息逐字
   转录））；
5. 证据包 docs/validation/evidence/P105-LEDGER-COLUMN-DRIFT-FIX/
   （00-briefing、input-list、freedom-list、01-arch 方案书、修形
   清单、重扫输出、审查原文、MANIFEST / SHA256SUMS）。

不动：
6. CHECKLIST_v87{,_EN} 及更早（冻结，§11.1）；evidence/**；tmp/**；
   schemas/；internal/**；ci.yml / workflows；schema / fixtures；
   tools/gates/**（含 g1a.js / selftest.js）；G5-b 闭集；
   ADR_REGISTER；s1-exit / p57 门表；DEV_PLAN；G4b 白名单（不扩）。

八 边界
- 只做本片声明范围与停点 1 裁定方向内的修形；docs-only、不改规则
  语义、不改判据、不改代码；不修冻结件；不 commit/push；不预设
  临时授权；不做 gitee；档位 × 轮次按 〇 清单硬上限、不得加轮。

九 回执要求
- 首行 P105: STARTED；四要素（裁决人=用户、日期=2026-12-01、理由=
  清活文档台账漂移潜伏雷、为试点片铺平台账、依据=本起跑消息 +
  v88 快照 §四 层 3）；
- **停点 1 回执**：① 完成后停下报五项候选（a/b/c/d/e 逐项，附推荐
  方向与风险标注；b 项须给出排除冻结件后的实际可修条数与逐文件
  清单），**不得自行决定**；单次输出 ≤ 10,000 字符；
- 裁定后每环完成出简短进度回执（② DONE → ③ DONE → … → ⑩ STOP）；
  停止条件命中时回执说明命中条款与终态读数；
- ⑩ 回执含：终态四连 + 派单表机械读取口径（§13.2.2，附 stdout
  原文或未机械校验标注）+ 偏离登记（R/D）+ 逐环轮次与档位明细 +
  暂存清单 + 提交授权请求（建议提交信息英文）；
- **任何 commit/push 一律不执行**；仅 origin 口径在授权后适用。
