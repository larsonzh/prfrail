# P104 STRATEGIC-READINESS · 03 验证记录（prfrail-tester）

- 切片：`P104-STRATEGIC-READINESS`（评估类二合一，M 档）
- 角色：③ 测试/验证（DeepSeek V4.1 Flash）
- 时间：2026-11-30
- 工作区：`d:\LZProjects\prfrail`
- 环境：`node v24.17.0`（PowerShell 7 `pwsh`）
- 边界遵守：写入仅限 `tmp/P104-STRATEGIC-READINESS/`；未改 `docs/`、`tools/`、`internal/`；未执行任何写 git 操作；
  **未运行 `gate.js --all`**（④ 职责），只跑只读的 `gate.js --selftest`；脚本与门禁均只读被扫描文件。

---

## 0. 结论总览

| # | 核对项 | 结论 | 关键读数 |
|---|---|---|---|
| 1 | 语法与用法（`node --check` / `--help`） | **PASS** | 两处 exit 0 |
| 2 | 实跑（`--root docs`） | **PASS**（结果为「有漂移」= 预期态） | 503 文件 / 100 行漂移 / exit **1** |
| 3 | OB-138 复现裁决 | **PASS**（G1-a 口径 4/7/+3 为正确组） | CN=EN：`base=4 row=7 delta=+3 pipes=8/8 fix=A` |
| 4 | 排除集（`docs/validation/evidence/`、`tmp/`） | **PASS** | 两处命中 **0 / 0** |
| 5 | 退出码三态 0 / 1 / 2 | **PASS** | 0 / 1 / 2 各实测到位（含 2 例 exit 2） |
| 6 | WP2 枚举验证 | **PASS** | 台账 153 行 / 153 id；草稿 12 候选 **12/12 命中**；开放态 11 id **全覆盖**；层 3 空集 + DR-2/DR-3 已处置可核 |
| 7 | 锚点复核 | **PASS** | `HEAD=fca728a` = `origin/main`；`SELFTEST: PASS 820/820`；porcelain **5** 行 |
| — | 附加观察（非失败项） | 登记 3 条 | O-1 / O-2 / O-3（见 §8） |

---

## 1. 语法与用法

命令（原文）：

```
node --check tmp/P104-STRATEGIC-READINESS/scan-table-cols.js
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --help
```

原始 stdout（摘录，读数未改写）：

```
node-check exit=0
scan-table-cols.js -- P104 WP1 table column drift scanner

Usage:
  node scan-table-cols.js [--root <dir>] [--out <csv>] [--json <json>]
  node scan-table-cols.js --selfcheck
  node scan-table-cols.js --help

Options:
  --root <dir>    Markdown tree to scan (default: docs, relative to the cwd)
  --out <csv>     CSV target (default: table-cols.csv next to this script)
  --json <json>   JSON target (default: table-cols.json next to this script)
  --selfcheck     Assert the OB-138 expectation on the CN and EN directives;
                  writes nothing and accepts no --out / --json
  --help, -h      Print this text and exit 0

Exit codes: 0 = no drift, 1 = drift found, 2 = usage or environment error.
Writes are restricted to <repoRoot>/tmp/**.

Column definition: cells = segments after removing `\|`, minus the leading empty
segment and the trailing whitespace-only segment (identical to G1-a cellCount).
help exit=0
```

结论：**PASS**（语法通过；`--help` 打印完整用法并 exit 0；用法文本已声明列数定义与三态退出码）。

---

## 2. 实跑（`--root docs`）

命令（原文）：

```
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --root docs --out tmp/P104-STRATEGIC-READINESS/table-cols.csv --json tmp/P104-STRATEGIC-READINESS/table-cols.json
```

原始 stdout：

```
scanned 503 markdown file(s) under D:/LZProjects/prfrail/docs
drift rows: 100 -> D:/LZProjects/prfrail/tmp/P104-STRATEGIC-READINESS/table-cols.csv, D:/LZProjects/prfrail/tmp/P104-STRATEGIC-READINESS/table-cols.json
scan exit=1
```

产物形状：

```
csv_lines=101          （= 1 表头 + 100 数据行）
json_entries=100
header: file,line,blockStart,baselineCols,rowCols,delta,pipesRaw,pipesAfterUnescape,excerpt,fixOption
distinct files with drift: 36
top files: docs/validation/directive-carrier-adjust.md(15) docs/validation/directive-carrier-adjust_EN.md(15)
           docs/validation/gates-ci-perf.md(9) docs/validation/gates-ci-perf_EN.md(9)
           docs/t027/CHECKLIST_v63_EN.md(7) docs/DELIVERY_DIRECTIVE.md(5) docs/DELIVERY_DIRECTIVE_EN.md(5)
           docs/RFC-proofrail-unattended-ai-engineering-product.md(3) docs/t027/B3A_RIG_DESIGN.md(3)
           docs/validation/ob-triage-assessment.md(2)
```

对 doc 的两处直接比对（`docs/DELIVERY_DIRECTIVE{,_EN}.md` 各 5 行）：

```
docs/DELIVERY_DIRECTIVE.md     line=1008 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE.md     line=1009 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE.md     line=1010 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE.md     line=1011 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE.md     line=1264 blockStart=1153 base=4 row=7 delta=+3 pipes=8/8 fix=A
docs/DELIVERY_DIRECTIVE_EN.md  line=1008 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE_EN.md  line=1009 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE_EN.md  line=1010 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE_EN.md  line=1011 blockStart=1007 base=2 row=3 delta=+1 pipes=4/4 fix=C
docs/DELIVERY_DIRECTIVE_EN.md  line=1264 blockStart=1153 base=4 row=7 delta=+3 pipes=8/8 fix=A
```

结论：**PASS**。退出码 1 是「有漂移」的**约定态**（非失败）；被扫描文件未被改动
（`git status --porcelain -- docs` 的 5 行与步骤 0 落盘状态一致，见 §7）。

---

## 3. OB-138 复现裁决（以磁盘原文为准）

### 3.1 实测读数（CN 与 EN 完全相同）

| 字段 | 实测值 | ① 方案书期望 | ② 草稿断言 | 判定 |
|---|---|---|---|---|
| `line` | **1264** | ≈1264 | — | 一致 |
| `blockStart` | **1153**（OB-27 行） | — | — | 附加读数 |
| `baselineCols` | **4** | 4 | 4 | 一致 |
| `rowCols` | **7** | 9 | 7 | 与 ① 分歧、与 ② 一致 |
| `delta` | **+3** | +5 | +3 | 与 ① 分歧、与 ② 一致 |
| `pipesRaw` | **8** | 8 | 8 | 一致 |
| `pipesAfterUnescape` | **8** | 8 | 8 | 一致 |
| `fixOption` | **A** | A | A | 一致 |

扫描器自带断言复核（只读、不写文件）：

```
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --selfcheck
SELFCHECK PASS CN: line 1264 baselineCols=4 rowCols=7 delta=+3 pipesRaw=8 pipesAfterUnescape=8 fixOption=A
SELFCHECK PASS EN: line 1264 baselineCols=4 rowCols=7 delta=+3 pipesRaw=8 pipesAfterUnescape=8 fixOption=A
SELFCHECK PASS exclusion: evidence tree and tmp hits = 0
SELFCHECK PASS markdown files scanned = 503
exit=0
```

### 3.2 磁盘原文的字节级解剖（`docs/DELIVERY_DIRECTIVE.md:1264`）

```
chars=357 pipesRaw=8 escaped(\|)=0 pipesAfterUnescape=8
raw split segments=7 (after dropping leading/trailing empties)
unescaped split segments=7 (after dropping leading/trailing empties)
  seg[0]=""
  seg[1]="OB-138"
  seg[2]="2026-11-06"
  seg[3]="**P 系「完成记录」的块内字段行不受 G1(e) / G5(e) 覆盖（P58 回填实测）**：P40 起的切片把完成记录写成块内字段行（`"
  seg[4]="完成记录"
  seg[5]="…"
  seg[6]="`），而 `G1(e)` 与 `G5(e)` 只解析 `## 完成记录（追加）` 表内的日期键行 ⇒ …"
  seg[7]="**已处置**：本片 P60 的 J2 已为 G1(e) / G5(e) 各增子判据 (e2)（v1.64；…）"
  seg[8]=""
```

`docs/DELIVERY_DIRECTIVE_EN.md:1264` 同形（`chars=819`，`pipesRaw=8 escaped=0 pipesAfterUnescape=8`，
`seg[4]="完成记录"`、`seg[5]="..."`，正文为英文）——**CN / EN 逐结构镜像，漂移同源同形**。

块基准：该块自 `1153`（`| OB-27 | 2026-09-23 | …`）起为连续 `|` 起始行，**块内无分隔行**
（§12.4 台账表为无表头的裸 4 列块），基准取块首行 = 4 个单元格。

### 3.3 哪一组正确：**G1-a 口径 4 / 7 / +3**

三组数字的算术来源（同一行的同一份字节）：

- 行内 `|` 总数 = **8**（`pipesRaw`），`\|` 转义序列 = **0** ⇒ `pipesAfterUnescape` 亦为 **8**。
- 按 `|` 切分共得 9 段；去掉行首空段与行尾空白段后 **7 个单元格** = `rowCols`。
  （截断点为块内联代码 span `` `| 完成记录 | … |` `` 的三个裸管道：`seg[3]→seg[4]→seg[5]→seg[6]`。）
- 基准行 `| OB-27 | 2026-09-23 | 症状 | 处置 |` 有 5 个 `|` ⇒ 4 个单元格 = `baselineCols`。

于是：

1. `baselineCols=4` + `rowCols=7` + `delta=+3` —— **单一自洽口径**（§6.3 G1-a 第 2 条 + `g1a.js` 的
   `cellCount`：剔除 `\|` → 切分 → 去首空段与尾空白段）。**正确组**。
2. ① 方案书的 `rowCols=9` 是「管道数 + 1」（`8 + 1 = 9`），把行首与行尾两个分隔位置当成空格子计数；
   但它与 `baselineCols=4`（cellCount 口径，管道口径下基准应为 `5 + 1 = 6`）**混用两种约定**，
   因此 `delta=+5` 是混算产物而非真实列差。**该组不自洽，不成立**。
3. 在任一种**单一**口径下 `delta` 都等于 **+3**：cellCount 口径 `7-4=+3`；纯管道口径 `(8+1)-(5+1)=+3`。
   三者互证：`8 - 5 = 3` 个多余管道 ⇔ 3 个多余单元格。⇒ **漂移存在**这一结论不受口径影响，
   受影响者只有 `rowCols` 的字面值。

裁决：**以 G1-a 口径 `baselineCols=4 / rowCols=7 / delta=+3` 为准**；① 方案书 §2 与 §7 第 1 条的
`rowCols=9 / delta=+5` 为口径混算，须在 ⑧ 报告中按本节说明（或由 ① 修订期望值），
**`pipesRaw=8 / pipesAfterUnescape=8 / fixOption=A / 行号 1264 / CN=EN 各 1 条** 全部命中，
`excerpt` 含 `` `| 完成记录 | … |` ``，与方案书形态描述一致。

结论：**PASS**（脚本真实复现 OB-138，判据语义与 §6.3 G1-a 第 2 条一致；分歧系方案书侧口径混算，非脚本漂移）。

---

## 4. 排除集验证

`docs/validation/evidence/**` 与 `tmp/**` 在 CSV / JSON 中的命中数：

```
== C. Exclusion-set hits ==
docs/validation/evidence/ hits = 0
tmp/ hits = 0
```

反向佐证（正向命中 0 的另一面）：把扫描根指向 `tmp/` 内的夹具时，文件被排除、扫描数为 0
（见 §5 用例 C1），说明排除是**目录级剪枝**而非事后过滤。

文件总数侧证：`docs/` 下实际 `.md` 计数 503 = 扫描数 503（`docs/validation` 树内 1219 个 md 绝大多数位于
`docs/validation/evidence/**` 而被剪枝；`docs/t027` 124 个在范围内）。

结论：**PASS**（排除集生效，两处命中均为 0）。

---

## 5. 退出码三态验证

夹具目录：`tmp/P104-STRATEGIC-READINESS/cases/`（`clean/a.md` 合规 3 列表；`drift/a.md` 末行多一列）。

命令与读数（原文摘录）：

```
--- C1 drift fixture under tmp ---
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --root tmp/P104-STRATEGIC-READINESS/cases/drift --out tmp/P104-STRATEGIC-READINESS/cases/out-drift.csv --json tmp/P104-STRATEGIC-READINESS/cases/out-drift.json
scanned 0 markdown file(s) under D:/LZProjects/prfrail/tmp/P104-STRATEGIC-READINESS/cases/drift
drift rows: 0 -> ...
exit=0

--- C2 out outside tmp ---
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --root docs --out docs/x.csv --json tmp/P104-STRATEGIC-READINESS/cases/out-x.json
scan-table-cols: refusing to write outside D:/LZProjects/prfrail/tmp: D:/LZProjects/prfrail/docs/x.csv
run with --help for usage
exit=2

--- C3 unknown arg ---
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --bogus
scan-table-cols: unknown argument: --bogus
run with --help for usage
exit=2

--- C4 root docs/checkpoints (candidate exit 0) ---
scanned 0 markdown file(s) under D:/LZProjects/prfrail/docs/checkpoints
drift rows: 0 -> ...
exit=0

--- C5 clean fixture, root spelled UPPER TMP ---
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --root d:\LZProjects\prfrail\TMP\P104-STRATEGIC-READINESS\cases\clean --out tmp/P104-STRATEGIC-READINESS/cases/out-clean.csv --json tmp/P104-STRATEGIC-READINESS/cases/out-clean.json
scanned 1 markdown file(s) under d:/LZProjects/prfrail/TMP/P104-STRATEGIC-READINESS/cases/clean
drift rows: 0 -> ...
exit=0

--- C6 drift fixture, root spelled UPPER TMP ---
node tmp/P104-STRATEGIC-READINESS/scan-table-cols.js --root d:\LZProjects\prfrail\TMP\P104-STRATEGIC-READINESS\cases\drift --out tmp/P104-STRATEGIC-READINESS/cases/out-drift2.csv --json tmp/P104-STRATEGIC-READINESS/cases/out-drift2.json
scanned 1 markdown file(s) under d:/LZProjects/prfrail/TMP/P104-STRATEGIC-READINESS/cases/drift
drift rows: 1 -> ...
exit=1
```

C6 的 CSV 内容（最小用例的完整产物）：

```
file,line,blockStart,baselineCols,rowCols,delta,pipesRaw,pipesAfterUnescape,excerpt,fixOption
TMP/P104-STRATEGIC-READINESS/cases/drift/a.md,6,3,3,4,+1,5,5,| d | e | f | g |,B
```

三态归集：

| 状态 | 用例 | 读数 | 判定 |
|---|---|---|---|
| **0** = 无漂移 | C5（clean 夹具，1 文件 0 行）；C4（`docs/checkpoints` 无 md ⇒ 扫描 0，空跑）；C1（tmp 排除生效 ⇒ 扫描 0） | exit 0 | ✅ |
| **1** = 有漂移（已写文件） | C6（drift 夹具，1 行）；§2 实跑（docs，100 行） | exit 1 | ✅ |
| **2** = 用法/环境错误 | C2（输出越出 `tmp/`）；C3（未知参数） | exit 2 | ✅ |

> C1 与 C4 的 exit 0 是「扫描 0 文件」的空跑态，**不能单独作为无漂移证据**，故另建 C5 取得
> 「1 文件 / 0 漂移 / exit 0」的非空跑证据。C5 / C6 用大写的 `TMP` 拼写根路径才能被扫描——
> 原因见观察 **O-1**；此写法只改路径字面量，不改夹具内容，且写入目标仍在 `tmp/` 内。

结论：**PASS**（0 / 1 / 2 三态各实测至少一次，含两条独立的 exit 2 路径）。

---

## 6. WP2 枚举验证（台账 `| OB-N |` 集合 ↔ 草稿候选集合）

### 6.1 台账枚举（`docs/DELIVERY_DIRECTIVE.md` §12.4 = 行 1115..1294）

```
12.4 range = 1115..1295
ledger rows = 153, distinct ids = 153
status-first-word histogram:
  已处置 = 94
  已裁决 = 33
  已登记 = 14
  观察中 = 6
  待议 = 4
  待办 = 1
  (none) = 1        ← OB-138 行：症状列的裸管道把「处置」列挤到第 7 个单元格
```

`(none)` 可机械定位：`OB-138 @1264`，其第 4 个单元格字面 = `完成记录`（真实处置列内容
`**已处置**：本片 P60 的 J2 …` 被挤到第 7 段）——这正是 OB-138 缺陷本体，构成旁证。

### 6.2 与草稿候选集合比对（`tmp/P104-STRATEGIC-READINESS/02-assessment-draft.md` §2.2）

草稿候选 12 个 id：`OB-69 / OB-19 / OB-21 / OB-59 / OB-75 / OB-7 / OB-10 / OB-33 / OB-107 / OB-111 / OB-147 / OB-120`

```
draft candidate ids present in ledger: 12/12
draft ids missing from ledger: none
```

- **台账 id 总数**：**153**（distinct，无重复 id；单行单 id）。
- **草稿覆盖的 id**：12 个（逐一对上台账行号见 §6.3 的开放态清单 + `OB-120 @1246`）。
- **未覆盖但属观察中 / 待议 / 待办的 id：0 个**。

```
ledger rows whose first status word is 观察中/待议/待办/待立项: 11
  OB-7   @1125 [观察中] covered_by_draft=true
  OB-10  @1128 [观察中] covered_by_draft=true
  OB-19  @1137 [待议]   covered_by_draft=true
  OB-21  @1141 [待议]   covered_by_draft=true
  OB-33  @1159 [观察中] covered_by_draft=true
  OB-59  @1185 [待议]   covered_by_draft=true
  OB-69  @1195 [待办]   covered_by_draft=true
  OB-75  @1201 [待议]   covered_by_draft=true
  OB-107 @1233 [观察中] covered_by_draft=true
  OB-111 @1237 [观察中] covered_by_draft=true
  OB-147 @1273 [观察中] covered_by_draft=true
open-state ids NOT covered by the draft: none
```

散账闭合（说明「未覆盖 141 = 已处置/已裁决/已登记」而非漏项）：

```
ledger ids not in draft = 141 = 93(已处置) + 33(已裁决) + 14(已登记) + 1(OB-138，处置列被漂移挤位，真实状态=已处置)
```

即：**所有「开放态」id 均在草稿内；未覆盖者全部是已处置 / 已裁决 / 已登记行**，按 §12.1 不属可选候选，
与草稿「候选全集」的资格定义一致。

`OB-120` 的「不可选」有原文支撑：

```
docs/DELIVERY_DIRECTIVE.md line=1246  statusCell=已处置（2026-11-05，`G4B-CORPUS-DECOUPLE`）
```

### 6.3 层 3 空集与「DR-2 + DR-3 已处置」

层 3 空集（`docs/t027/CHECKLIST_v87.md`）：

```
146: - 层 1 / 层 2 均已出队，层 3 候选登记位已清空（`GATES-G1A-COLUMN-COUNT` 由 P103 消费）；本版不推进任何项。
189: - **性能候选层 3 登记（本版照录空集）**：… 已由 P96 / P95 / P92 / P90 / P94 闭环出层。
216: … 下一步 = **无（队列清空）**；… 层 3 候选登记位已清空（`GATES-G1A-COLUMN-COUNT` 由 P103 消费）；…
```

DR-2 / DR-3 已处置（`docs/t027/REMAINING_SLICES.md` 缺陷表 + 累计发生次数表）：

```
2806: | DR-2 | `TestConnectAuditTrailFailureDeniesAndDoesNotTunnel` | `35563800665`（`d2f508c`） | 双腿绿 | B3c |
2807: | DR-3（第 1 次） | `TestObserveModeAllowsUnknownHostAndLogsIt` | `35575667145`（`7bdfa0c`） | 双腿绿 | B3c |
2809: | DR-3（第 2 次） | `TestObserveModeAllowsUnknownHostAndLogsIt` | `35620891181`（`30cf799`） | 双腿绿 | SW-4（v1.8） |
2811: | **（修复后）** | tools/agent-probe/enforcement-proxy 全套 | **无**（3 连推首跑双腿绿：`35646859765` / `35647349443` / `35648196443`） | — | **DR-FIX 切片** |
```

`OB-14` 行（§12.2 复评承接）亦载明「复评已执行（2026-11-29）… 自捕获率 = (2+1)/5 = 3/5 < 3/4 不达标 …
合并至顺延后新试点收尾时一次判定」，与草稿 §2.4 / §2.5 的表述一致。

结论：**PASS**（153 行台账枚举完整；12 候选 12/12 命中；开放态 11 个 id 无遗漏；层 3 空集与 DR-2/DR-3 已处置
均可由磁盘原文机械核对）。

---

## 7. 锚点复核

```
HEAD=fca728a
origin-main=fca728a
porcelain_count=5
```

`git status --porcelain` 明细（原文）：

```
 M docs/DELIVERY_DIRECTIVE.md
 M docs/DELIVERY_DIRECTIVE_EN.md
 M docs/t027/REMAINING_SLICES.md
 M docs/t027/REMAINING_SLICES_EN.md
?? docs/validation/evidence/P104-STRATEGIC-READINESS/
```

`node tools/gates/gate.js --selftest`（只读；未跑 `--all`）：

```
SELFTEST: PASS 820/820
selftest exit=0
```

结论：**PASS**。
- `HEAD = origin/main = fca728a`，**无新提交**（本片未 commit / 未 push，符合边界）。
- SELFTEST 与停点 1 记录一致（**820/820**，未变；本片未动 `selftest.js`）。
- porcelain 5 行 = 步骤 0 已落盘的 4 个 tracked 修改 + 1 个未跟踪证据包；`tmp/` 被忽略故不出现，
  本次验证**未新增任何 tracked 变更**。

---

## 8. 附加观察（不判 FAIL，登记给 ④/⑥/⑦）

### O-1 排除判据对路径大小写敏感（`includes('/tmp/')` / `includes('/docs/validation/evidence')`）

- 事实：`tmp/` 内夹具以原样小写路径作 `--root` 时扫描 0 文件（C1）；同一夹具改用大写 `TMP` 拼写
  （Windows 大小写不敏感）时被正常扫描（C5 = 1 文件 / C6 = 1 行）。
- 影响：**不影响正式跑**（`--root docs` 不含 `/tmp/`）；只有在调用方把扫描根指向仓内 `tmp` 时才会
  出现「排除了 / 没排除」的差异。属可复现性说明项（Low，仅记录态）。
- 另注：因该判据，**任何放在 `tmp/` 的夹具都无法被当作 `--root` 扫描**——这是步骤 5 需要用大写拼写的唯一原因。

### O-2 空行切块会让「基准行」被缺陷行劫持（`docs/DELIVERY_DIRECTIVE.md:1006/1007`）

- 事实：CSV 中 1008–1011 四行报 `base=2 row=3 delta=+1 fix=C`，其 `blockStart=1007`。
  磁盘原文显示：1006 为空行 ⇒ 新块自 1007 开始；**1007 行本身只有 2 个单元格**
  （`| 风险 | 症状＋缓解 |`），随后 1008–1011 是正常的 3 单元格行。
- 判据行为：块内无分隔行 ⇒ 基准取块首行（1007，2 单元格），且**基准行自身不参与比对** ⇒
  报告指向 1008–1011，而真正缺失管道的是 1007。
- 影响：漂移**确实存在**（该区段表格列数不一致），但**归因行号偏移 1 行**，且 `fixOption` 落到 `C`
  （「基准取自块首行 + 行多于基准」的窄条件）而非真正的修法。属体检件的口径局限（Low / 记录态），
  与 §6.3 G1-a 第 2 条「块内一致即满足」语义不冲突（G1-a 只判变更行）。

### O-3 方案书期望值 `rowCols=9 / delta=+5` 属两套约定混算

- 见 §3.3。建议 ⑧ 报告按「G1-a 口径 4/7/+3；① 期望的 9/+5 系口径混算」如实说明，
  或由 ① 修订期望值；**不得**改脚本去凑 `9`（那将偏离 G1-a `cellCount`）。

---

## 9. 对方案书 §7 机械核对清单的覆盖映射

| §7 项 | 覆盖情况 | 依据 |
|---|---|---|
| 1. OB-138 必复现（CN/EN 各 1，8/4/9/+5） | ③ 已裁决：**8/4/7/+3 为正确组**，9/+5 系混算 | §3 |
| 2. 命中集合与人工抽查一致 | 部分覆盖：抽查 2 处（§12.4 台账块、`docs/DELIVERY_DIRECTIVE.md:1006-1011` 块）；全量抽查建议 ④/⑧ 补 docs/t027、docs/validation 各 1 | §3 / §8-O-2 |
| 3. WP2 候选集合可核对 | **PASS** | §6 |
| 4. 退出码三态各一次 | **PASS** | §5 |
| 5. 排除集命中 0 | **PASS** | §4 |
| 6. 报告对六形状全等 + numstat 对称 | 不属 ③（⑧/④） | — |
| 7. artifacts / sixstage 围栏 | 不属 ③（⑥/⑦） | — |
| 8. SELFTEST 820/820 不变 | **PASS** | §7 |
| 9. 三作用域 `TOTAL_FAIL=0` + `go build/vet/test` | 不属 ③（④ 跑 `--all`，⑨ 跑三作用域） | — |
| 10. `tmp` 顶层两件 + ⑧c 清理 | 不属 ③（⑧c） | — |
| 11. 无 commit / push | **PASS**（HEAD 未变） | §7 |
| 12. OB-153 行 4 列结构 + 首状态词闭集 | 可由 §6.1 机械核对：`OB-153 @1279` 在 `已裁决` 桶内 | §6.1 |

---

## 10. 现场保留

| 路径 | 说明 |
|---|---|
| `tmp/P104-STRATEGIC-READINESS/table-cols.csv` | 实跑产物（101 行 = 表头 + 100 漂移行） |
| `tmp/P104-STRATEGIC-READINESS/table-cols.json` | 同字段 JSON（100 条） |
| `tmp/P104-STRATEGIC-READINESS/cases/analyze.js` | CSV 解析 + 排除集 + §12.4 枚举的总读数脚本（只读） |
| `tmp/P104-STRATEGIC-READINESS/cases/ob138.js` | OB-138 行与其块基准的字节级解剖（只读） |
| `tmp/P104-STRATEGIC-READINESS/cases/wp2.js` | §12.4 状态词直方图 + 候选集合比对（只读） |
| `tmp/P104-STRATEGIC-READINESS/cases/clean/a.md`、`drift/a.md` | 退出码三态夹具 |
| `tmp/P104-STRATEGIC-READINESS/cases/out-*.{csv,json}` | 三态用例的输出读数 |

全部位于 `tmp/`（⑧c 统一清除）；本角色未删除任何他人产物。

TEST: DONE

## 更正注记（2026-11-30，⑥ r1 整改后追加；主控落盘并如实登记）

- ⑥ r1 报 Low「排除判据大小写敏感」后，脚本 `isExcluded()` 已改为 **大小写不敏感**（`toPosix().toLowerCase()` 后匹配），整改后复跑：`scanned 503` / `drift rows: 100` / 36 文件，与整改前逐项一致。
- 因此上文 **O-1 与 C5 / C6 的读数为整改前现场**：现在大写 `TMP` 拼写同样会被排除，C5 / C6 不再可作「排除判据可绕过」的证据；**正式 `--root docs` 的 exit 1 与 100 行漂移不受影响**（独立证据）。
- 本注记只更正口径，不撤销上文原始读数（保留现场供审计）。

> 本注记由主控落盘，属 ⑥ r1 整改的连带更正，已登记于 freedom-list（F-8）。

## 补证（2026-11-30，⑦ r1 L7 整改后追加）

- 脚本新增测试专用开关 `--no-exclude`（仅测试用途；默认关闭，默认扫描仍排除 `docs/validation/evidence/**` 与 `tmp/**`）。
- 非空无漂移用例：`--root tmp/P104-STRATEGIC-READINESS/cases/clean2 --no-exclude` ⇒ `scanned 1` / `drift rows: 0` / **exit 0**。
- 非空有漂移用例：`--root tmp/P104-STRATEGIC-READINESS/cases/drift --no-exclude` ⇒ `scanned 1` / `drift rows: 1` / **exit 1**。
- 正式扫描（默认口径）：`scanned 503` / `drift rows: 100` / **exit 1**（以不带管道的方式重跑取证）。
- `--selfcheck` 四项 PASS（CN/EN `4/7/+3`、`pipes 8/8`、`fixOption=A`；排除集 0；扫描 503）。

## 更正注记 2（2026-12-01，⑥ r4 授权前 Low#1/Low#2 整改；主控落盘）

- **Low#1 整改**：`pickFixOption` 的转义判定改为显式 `const hasEscapedPipe = line.includes('\\|')`，**仅对 `\|` 转义序列置位**（不再依赖「任意反斜杠」推断），A 类仍附加 `delta > 0` 条件。
- **复跑读数（整改后）**：`node --check` = 0；`--selfcheck` 四项 PASS（扫描基数此时为 **505**，较 ③ 首跑的 503 多 2，原因 = 本片报告对 `docs/validation/strategic-readiness{,_EN}.md` 已落盘并被纳入扫描）；`--root docs` = **scanned 505 / drift rows: 100** / **exit 1**（漂移条数与 ③ 首跑一致，新增 2 份文档零漂移）。
- **Low#2 补证（非空清洁夹具）**：`--root tmp/P104-STRATEGIC-READINESS/cases/clean2 --no-exclude` ⇒ `scanned 1` / `drift rows: 0` / **exit 0**（整改后重跑，取代 C5/C6 的失效证据）。
- 结论：`fixOption` 分布与 100 条命中集合未因 Low#1 整改发生任何变化（A=34 / B=58 / C=8）。
