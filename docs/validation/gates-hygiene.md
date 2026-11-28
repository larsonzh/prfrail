# P100 — 门禁入口卫生与表格结构修复（工具片）

> 切片：`GATES-HYGIENE`（P100）；分级 `[SLICE]`；规模 M。日期：2026-11-29。起跑 HEAD = `851fbe2`；准则 v1.84 → **v1.85**（本片升版）。主控 = `DeepSeek V4.1 Flash (deepseek)` High。本报告为 CN 权威版，`_EN` 为严格同位镜像。
> 事实源：`tools/gates/gate.js`、`tools/gates/selftest.js`、`docs/DELIVERY_DIRECTIVE.md` §6.1 / §6.3 / §12.4、`docs/t027/REMAINING_SLICES.md` 已知缺陷表。
> 编码：UTF-8 with BOM + LF。

## 1. 变更概要

- 三项交付：① OB-105 修复（`--list` 摘除手工追加的 `base` 行，使入口自述与入口行为一致）；② 两处真实表格结构缺陷修复（附注行管道转义、DR-9 行补为五格且证据格置空）；③ G1-a 表格结构判据覆盖盲区评估（盲区成立，登记于 OB-105 处置列同格注记）。
- 顺带交付：步骤 0 完成 OB-148 登记（`spawnGit` 静默 stderr；第 26 次顺延）；台账增 P100 段；准则升 MINOR v1.85。
- 停点 1 五项裁定（2026-11-29）全采：修法 A / 断言含 T169（SELFTEST 806 → 810）/ 表格按 ① 方案（第 4 格置空）/ 盲区登记位为同格注记且不立 OB-149 / 升 MINOR v1.85。
- 行为面变化仅两处且均为有意：`--list` 由 19 项降为 18 项（base 行摘除）；`--check=base` 的错误枚举表不再出现 base 行（判据本体、`--all` 路径、base 执行口径均未变）。

## 2. 执行流水线

| 环节 | 角色 / 载体 | 状态 | 备注 |
|---|---|---|---|
| 步骤 0 | 主控 | 完成 | 锚点全符；OB-148 登记；台账立 P100 段 |
| ① 设计 | `deep-reasoner` + `DeepSeek V4 Pro` | 完成 | 三候选 → 荐 A；A/B 方案；T166–T169 草案 |
| ② 实现 | `prfrail-implementer` + `DeepSeek V4.1 Flash` | 完成 | 判据入口 + 断言 + 双语文档 |
| ③ 验证 | `prfrail-tester` + `DeepSeek V4.1 Flash` | 完成 | `TEST: PASS`（3 Low） |
| ④ 门禁 | 主控 | 完成 | 三作用域 `TOTAL_FAIL=0`；SELFTEST 810/810 |
| ⑤ 预审 | `deep-reasoner` + `DeepSeek V4 Pro` | 完成 | `PRE-REVIEW: PASS`（0 发现） |
| ⑥ 扫描 | `independent-reviewer` + `MAI Code 2 Flash` | 完成 | `INDEPENDENT SCAN: PASS`（0 发现） |
| ⑦ 终审 | `independent-reviewer` + `GPT-5.3-Codex` | 完成 | `FINAL REVIEW: PASS`（0 发现，未触发复审） |
| ⑧a 报告 | 主控 | 完成 | 本报告对 |
| ⑨ 验证 | 主控 | 完成 | 三作用域 + SELFTEST，见 §5 |
| ⑧b / ⑧c / ⑩ | 主控 | 完成 | 提交 `41c4eaa` 已推 origin；CI 双腿 success |

## 3. 三项交付与结果

### 3.1 OB-105：入口自述与入口行为一致

- 缺陷：`listCriteria()` 手工追加一行 `base` 说明，而 `main()` 的 `--check` 只认 `CRITERIA` 键 ⇒ `--list` 自述 19 项、`--check=base` 却报 `unknown criterion id: base`（出口码 2），自述与行为自相矛盾。
- 修法（裁定 A）：删除该手工行，使 `--list` 只列 `CRITERIA` 的 18 个键；未知 id 的错误枚举表与 `--list` 同源，自动同步。
- 不变项：`base` 仍在 `--all`（非 `--skip-base`）路径执行，§6.1 的 base 口径未改；`listCriteria` 导出面未变。
- 守护：T166（`--list` 集等于 `CRITERIA` 集且无 base）、T167（每键可选非出口码 2）、T168（`--check=base` 出口码 2 且枚举无 base）、T169（错误枚举与 `--list` 字节相等）。

### 3.2 两处表格结构修复

- 附注行：`-Force | Measure-Object` 的裸管道会使 Markdown 表格多出一格 ⇒ 改为 `\|` 转义；CN/EN 各一处，反转后与 HEAD 逐字节相同。
- DR-9 行：原为三格（编号 + 载体 + 余下内容挤一格），与五列表头不齐 ⇒ 在 `暴露。` / `full chain.` 后插入单一 ` | | `，使证据格为空、共五格；去管道与空白后与 HEAD 内容逐字节相等（CN 603 / EN 1086）。
- 说明：① 方案书的「两处切点」中第一处实为空操作（旧行已带分隔符），仅第二处插入生效；结果与裁定「五格、第 4 格置空」一致（见 §8）。

### 3.3 G1-a 表格结构判据覆盖盲区评估

- 结论：盲区成立，三因：① G1-a 的作用域只判「本片改动的行」，历史存量行不在视野；② 形式检查在反转义后判定，裸管道与转义管道同形；③ 列数比对从未脚本化，五列表头配三格数据行不被发现。
- 处置：按裁定登记于 OB-105 处置列同格注记，并给出建议立片名 `GATES-G1A-COLUMN-COUNT`；不另立 OB-149。

### 3.4 OB-148 登记

- `spawnGit` 静默 stderr（git 子进程失败时诊断缺失）立为 OB-148，首状态「观察中」，四要素齐备并标注「不得作先例」；试点回退路径继续顺延，本片为第 26 次。

## 4. 审查链

- ⑤ 预审（`deep-reasoner` + `DeepSeek V4 Pro`）：`PRE-REVIEW: PASS`，0 发现；③ 的三项 Low 经其独立复算确认属实但均不需本片整改。
- ⑥ 独立扫描（`independent-reviewer` + `MAI Code 2 Flash`）：`INDEPENDENT SCAN: PASS`，0 发现；明确声明未运行 `--selftest`，故 810/810 属 ②③④ 自证。
- ⑦ 终审（`independent-reviewer` + `GPT-5.3-Codex`）：r1 `FINAL REVIEW: PASS`，0 发现，未触发复审（M 档 1+2 配额仅用首轮终审）；其独立哈希复算得「after vs before-replay 仅两件差异」。
- 三份原文逐字归档于 `04-reviews/05-pre-review.txt`、`04-reviews/06-scan.txt`、`04-reviews/07-final-r1.txt`。

## 5. 门禁读数

| 项 | 读数 | 命令 |
|---|---|---|
| SELFTEST | `PASS 810/810`（本片 +4 条） | `node tools/gates/gate.js --selftest` |
| 三作用域 | index / tree / ci 均 `TOTAL_FAIL=0` | `gate.js --all --skip-base` 加 `--scope=index` 等三式 |
| 表格保真 | 附注行反转后与 HEAD 逐字节相同；DR-9 去管道与空白后 603/603、1086/1086 | 片内脚本（⑧c 清除，口径可复算） |
| 双语增量对称 | DD 5/3 与 5/3；REM 23/1 与 23/1 | `git diff --cached --numstat` |
| A/B 唯一差异面 | after 与 before-replay 仅 `b5-list.txt` 与 `b5-check-base.stderr.txt` | `05-ab/` 哈希对照（脚本同目录归档） |
| CI 双腿 | `success`；两腿 `SELFTEST: PASS 810/810`、`changed=25`、`TOTAL_FAIL=0` | run `46198884143`（head `41c4eaa`） |

## 6. 审查结论原文

- 本栏为 ⑥ 的 Section A–E 与结论行逐字；⑤ / ⑦ 结论行同为 `PRE-REVIEW: PASS` 与 `FINAL REVIEW: PASS`，各件全文见 `04-reviews/` 同名归档文件。

```sixstage
## Section A

审查暂存变更集、方案书/停点裁定、判据本体及保护边界；未执行写操作。

## Section B

(no findings)

## Section C

- `tools/gates/gate.js` [line216]：仅删除手工 `base` 行并补注释，差异为 `4+/1-`，无判据逻辑分支改动；API 实测 `18` 键、无 `base`，`--check=base` code=2、枚举字节一致。
- `tools/gates/selftest.js` [line8352]：仅新增 T166–T169，差异 `60+/0-`，既有断言无改动。
- 表格：C.0al CN/EN 在 line2330 完成管道转义，归一化逐字相等；DR-9 CN/EN 从三格修为五格，第 4 格为空，归一化逐字相等。
- 台账：v1.85 [line132]、OB-105 [line1225]、OB-148 [line1268] 声明与事实一致；G6-6 状态词分别为已处置与已裁决，镜像闭集一致。
- 边界：`internal/**`、CI、CONTRACTS、schema、fixtures、workflows、`tools/gates/lib/**` 均无暂存差异。

## Section D

- `git diff HEAD` 与 `git show HEAD:` 逐一复核 gate/selftest 与四份文档。
- 直接调用 gate API 机械复核 18 键、`base` 不可选及两枚举表逐字相等。
- 对目标行剔除管道与空白或规范化转义后逐字比较。
- `git diff --cached --name-only` 及判据目录差异核验边界。

## Section E

未运行 `--selftest`，因此未机械复核运行时 806→810 及全部 T167；仓外脚本对 `--list` 输出的依赖无法枚举核验。若出现 protected 目录差异、目标行归一化不等、T166–T169 失败或第 19 项外部依赖证据，即可推翻当前结论。

INDEPENDENT SCAN: PASS
```

## 7. 成本与计量

- ① 1 次（`DeepSeek V4 Pro`）；② 1 次（`prfrail-implementer` + `DeepSeek V4.1 Flash`）；③ 1 次（`prfrail-tester` + `DeepSeek V4.1 Flash`）；⑤ 1 次（1+1 内）；⑥ 1/3（`MAI Code 2 Flash`）；⑦ 1/3（M 档 1+2 内首轮终审即 PASS）。
- 批量辅助 GLM-5.3-Flash 2 次（modelId `glm-5.3-flash`，串行）：第 1 次核对版本号、台账计数、numstat、双语形状、证据包自洽与两条字面量规则；第 2 次核对 A/B 证据链与 ③ 三项 Low。
- R = 0、D = 0（片内未产生返工计数与偏离计数项；下列登记不计入 D）。

## 8. 偏离与异常

- D-1（②，如实登记）：DR-9 的第一处切点为空操作（旧行已带分隔符），仅第二处插入生效；五格与空证据格结果符合裁定，方案书措辞与实际切点有偏差。
- D-2（②，如实登记）：v1.85 条目措辞在门禁压力下调整三次（避免过期字面量与裸管道），语义未变。
- D-3（②，如实登记）：EN 处置状态词由草稿 `Disposed` 改为闭集词 `Resolved`。
- D-4（②，如实登记）：新增第三组捕获 `before-replay`（旧码 × 当前树），因树作用域判据随改动集变化，仅用 `before` 对照无法隔离代码变量。
- D-5（③，如实登记）：③ 报告括注的「空格净差 4/3」实测为 3/2；去管道与空白后相等的结论不受影响，归档原文不改。
- 观察 O-1（存量，非本片引入）：`REMAINING_SLICES` 的 CN/EN 对存在基线形状差（行数与强调符等），进位差与本片增量无关；DD 对六形状全等。

## 9. 明确未执行事项

- 未改判据本体（`tools/gates/lib/**`）、`internal/**`、`ci.yml`、CONTRACTS、schema、fixtures、workflows、G5-b 闭集与 ADR 登记。
- 未新增 OB-149；未推进其余非终态 OB 的处置；试点第 27 次顺延待下一片步骤 0 登记。
- 未推 gitee；提交 `41c4eaa` 与 CI run `46198884143` 的读数见 §2 与 §5。

## 10. artifacts

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/00-briefing.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/01-arch/01-arch-design.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/02-impl-report.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/03-ruling-stop1.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/03-test-report.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/05-pre-review.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/06-scan.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/ab-report.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/capture.js	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/compare.js	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/proof.js	repo
docs/validation/evidence/P100-GATES-HYGIENE/05-ab/proof.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/MANIFEST.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/SHA256SUMS.txt	repo
docs/validation/evidence/P100-GATES-HYGIENE/freedom-list.md	repo
docs/validation/evidence/P100-GATES-HYGIENE/input-list.md	repo
docs/validation/gates-hygiene.md	repo
docs/validation/gates-hygiene_EN.md	repo
tools/gates/gate.js	repo
tools/gates/selftest.js	repo
```
