# DR-FIX 复评记录（P99 `OB-TRIAGE-ASSESSMENT` 副报告）

> 切片：`OB-TRIAGE-ASSESSMENT`（P99）。日期：2026-11-29。判定主体 = ⑦（S 档终审轮内判定，§12.2）；主控转录落盘。本报告为 CN 权威版，`_EN` 为严格同位镜像。

## 1. 复评背景与口径

- 复评条款 = §12.2：判定主体 = ⑦；锚点 = 对 DR-FIX 提交实跑 G6/G7，**能判红即计可捕获**；OB-14 现象列记载可归类者 2 条（A1 台账元数据类 / C1 审查包完整性类）。
- 复评时点 = `GATES-G1G5`（v1.36）与 `GATES-TIGHTEN`（v1.33）先到者——两者均已到。
- 机械锚点：对 DR-FIX 提交链五提交（`ff259b2` / `9f68a52` / `1b01115` / `c8889dd` / `d6592e9`）各跑 `--check=G6` 与 `--check=G7`（`--scope=range:<c>^..<c>`），stdout 原文归档证据包 `03-mech/`（每件首行 `# exit=<code>`）。
- **执行集差值声明**：裁定 C.1 点名三提交（`ff259b2` / `9f68a52` / `1b01115`）；执行覆盖五提交（另含 `c8889dd` = OB-14 登记、`d6592e9` = 证据与 DR 台账关闭）——两者同属 DR-FIX 提交链，纳入执行集以补全复评面，不改变裁定指定提交的判定地位。

## 2. 机械读数

| 提交 | 内容 | G6 | G7 |
|---|---|---|---|
| `ff259b2` | 修复本体（.go） | exit=0 TOTAL_FAIL=0 | exit=0（无报告在作用域） |
| `9f68a52` | 台账回写 | **exit=2 UsageError**（当时文件无语言声明） | exit=0（无报告在作用域） |
| `1b01115` | 试点报告对 | exit=0（scanned 454） | **exit=1 TOTAL_FAIL=2**（G7-a 缺 artifacts 块 + G7-f sixstage 缺失） |
| `c8889dd` | OB-14 登记 | **exit=2 UsageError**（同上） | exit=0（无报告在作用域） |
| `d6592e9` | 证据登记 | exit=0（scanned 56） | **exit=1 TOTAL_FAIL=2**（G7-a + G7-f） |

## 3. ⑦ 判定逐字

1. **C1（审查包完整性）＝ 可捕获（计 1 条）**：G7-a/G7-f 在 `1b01115`、`d6592e9` 两提交均机械判红（`TOTAL_FAIL=2`），直接坐实「报告无 artifacts 块/缺 sixstage ⇒ 缺证据链」类发现；满足 §12.2 锚点字面「能判红即计可捕获」。
2. **A1（台账元数据类）＝ 不计（0 条）**：G6 对台账两提交（`9f68a52`/`c8889dd`）报 UsageError exit=2——**判据未运行**（当时文件无语言声明 ⇒ fail-closed 拒判），非「运行后判红」；全链五提交 G6 无一判红。理由：① §12.2 锚点字面要求「判红」，UsageError 不满足；② 锚点设计即「避免主观认定」，把「判据未运行」读作「可捕获」需反事实断言「G6 若运行必判红」，恰是锚点要排除的主观口径；③ UsageError 检出的「语言声明缺失」与 A1 的「文档内自冲突/状态行时态」非同类别，不可类别替换。**属裁定 C.4 未覆盖的新事实，须如实上报**。
3. **复算**：可捕获 = 1（C1）；自捕获率 = (2+1)/5 = **3/5 = 60% < 3/4 ⇒ 不达标**。命中 C.4「仅 1 条红 ⇒ 3/5 不达标 ⇒ 停下升级用户裁决，不再二次豁免」。
4. **双轨衔接**：试点已顺延 25 次（OB-128）、无新试点收尾 ⇒ 本复评按**记录项**口径、不宣告试点通过；按 C.4 本片应在 ⑩ 停下上报用户。应上报事项：① 判定结论与十件读数（1 红 + 1 UsageError）；② UsageError 口径裁定（若用户裁定「判据未运行亦可计」⇒ 2/2 红 ⇒ 4/5 达标不触发回退，须用户明示突破「能判红」字面）；③ §12.2 回退路径三选项（暂停本准则 / T027 恢复 v3.1 / 其余活动暂停）是否触发，或按双轨 ③ 合并至新试点收尾时一次判定；④ 后续试点安排（下一片 `[PILOT]` 起跑或继续顺延登记）。最小补充读数集（如需再核）：对 `9f68a52`/`c8889dd` 当时新增台账行以现行 G6-1/G6-2 逐条**手工复算**（非机械锚点、仅佐证）。
5. 落盘待主控转录：`dr-fix-reassessment{,_EN}.md` + §12.4 OB-14 处置列（本判定逐字）。

## 4. 用户裁定（2026-11-29，逐字）

1. UsageError 口径 = 选 (a)：维持 §12.2 字面「能判红即计可捕获」。UsageError（判据未运行、fail-closed 拒判）不计入可捕获 ⇒ 自捕获率 3/5 不达标成立。不采纳 (b)：把「判据未运行」计为「可捕获」须突破 §12.2 冻结字面并引入主观认定，恰为「避免主观认定」句所排除；本片评估类边界禁止改规则条文。UsageError 作为新事实如实记入复评报告与 OB-14 处置列注记（历史提交早于 lang:zh 语言声明 ⇒ G6 无法运行——复评锚点的结构局限），不隐藏不修饰。
2. 回退路径 = 暂不触发，按 §12.2 双轨③执行：复评时点早于顺延后的新试点收尾 ⇒ 复评合并至新试点收尾时一次判定（复评时点不撤销）。本复评按记录项先行：登记 3/5 不达标读数 + UsageError 事实 + 合并口径；不宣告试点通过、不暂停准则、不恢复 v3.1、不暂停其余活动。合并判定规则：新试点① 全部达标 ⇒ 准则视为通过试点、本复评转记录项；② 未达标 ⇒ 回退路径执行并合并判定（不再二次豁免）。
3. 后续试点安排 = 继续顺延（第 26 次，下一片步骤 0 登记）。理由：队列清空、S2 前重评 blocked 至 S2 enforcement，无满足 §12.1 试点选择标准的可起跑对象，不硬造 [PILOT]。下一片（S2 前重评或首个 S2 时代切片）① 阶段须评估是否符合试点选择标准，符合则以 [PILOT] 起跑并声明量化指标。

## 5. 结论与台账落点

- **复评已执行（2026-11-29）**：判定主体 = ⑦；机械锚点十件读数；可捕获 1 条（C1）、UsageError 1 类（A1 不计）；自捕获率 = 3/5 < 3/4 ⇒ 不达标。
- **回退路径暂不触发**：按 §12.2 双轨③ 合并至顺延后新试点收尾时一次判定（复评时点不撤销）；本复评记录项先行、不宣告试点通过。
- **试点继续顺延第 26 次**（下一片步骤 0 登记）。
- 台账落点：§12.4 OB-14 处置列追加本结论（日期 / 判定主体 / 读数 / 合并口径 / UsageError 注记）。

- ⑥ 跳过：本片为评估类，不触判据实现文件；经 ⑦ 确认（P72 先例）。

## 6. artifacts

```artifacts
docs/validation/dr-fix-reassessment.md	repo
docs/validation/dr-fix-reassessment_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/01-arch/01-arch-assessment.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/02-ruling-stop1.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/02b-ruling-reassessment.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-c8889dd.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-d6592e9.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-ff259b2.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-1b01115.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g6-9f68a52.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-c8889dd.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-d6592e9.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-ff259b2.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-1b01115.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/03-mech/drfix-g7-9f68a52.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/04-reviews/05-pre-review-r2.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/input-list.md	repo
```
