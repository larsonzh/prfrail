# P119 ③ 测试工程师报告 · G7-g（③ 派单存在性）判据独立验证（最终快照）

- 切片：`DIRECTIVE-REVIEW-DISPATCH`（P119，治理片）
- 角色：③ `prfrail-tester`（只读判据语义 + 可写测试/报告；**未改动任何生产代码**）
- 日期：2026-12-10；基线 HEAD：`5413321`
- **本版 = ⑦ r1 整改后最终快照（2026-12-10）**：上一版（836 断言 / T186）已被 ⑥/⑦ 整改刷新为
  849 断言 / T187–T189；本版按最终磁盘状态重跑全部验证并替换旧读数。
- 变更集（`git status --porcelain`，8 项 M，与门禁读数一致）：
  `M docs/DELIVERY_DIRECTIVE.md` / `M docs/DELIVERY_DIRECTIVE_EN.md` / `M docs/DEV_PLAN.md` /
  `M docs/DEV_PLAN_EN.md` / `M docs/t027/REMAINING_SLICES.md` / `M docs/t027/REMAINING_SLICES_EN.md` /
  `M tools/gates/lib/criteria/g7.js` / `M tools/gates/selftest.js`
  （另 1 项 untracked：`?? docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/`，属 ⑦ 证据目录；
  `docs/validation/evidence/**` 按 `g7.js:7` / `ctx.EVIDENCE_TREE_PREFIX` 被 G7-g 作用域排除）
  变更集中**没有任何 `docs/validation/*.md` 报告**，故 G7-g 在本次变更集上应判 INFO。

## 报告头被测文件哈希注记（§7.3 结论落地校验 / 材料化口径）

本报告全部读数对应下列**精确磁盘快照**；若二审时哈希不符，本报告结论即失效、须重跑：

| 被测文件 | 字节数 | SHA256 |
|---|---|---|
| `tools/gates/lib/criteria/g7.js` | 53685 | `c1ff16dfb32a3b330984c32816ead0ff9ded17982abc5722b22947484f0eb7af` |
| `tools/gates/selftest.js` | 446114 | `65711f4a599b4694815e1c933e5445eaf65c018656e8f1694fcb6eae94b533f6` |

哈希按**原始字节**（UTF-8、无归一化）计算，口径与 `docs/CODING_CONVENTIONS.md` 一致。

## 0. 结论摘要

| 编号 | 验证项 | 结果 | 关键读数 |
|---|---|---|---|
| V1 | `node --check` 两个被测文件 | PASS | `g7-check-exit=0`、`selftest-check-exit=0` |
| V2 | 全量 selftest | PASS | `SELFTEST: PASS 849/849`（exit 0） |
| V3 | T180–T189 逐行 | PASS | 28 行全 `ok`（T180×2 / T181×2 / T182×2 / T183×1 / T184×1 / T185×1 / T186×7 / T187×4 / T188×4 / T189×4） |
| V4 | 基线 `--check=G7-g --scope=tree` | PASS | `INFO … no changed report in scope`，`TOTAL_FAIL=0` |
| V5 | 四态真文件自测（a/b） | PASS | PASS/FAIL/INFO、PASS/FAIL 与条文逐条一致（见 §3.2） |
| V6 | T187–T189 三枚新针逐字核对 | PASS | 三针各命中 1 次（62 B @1093 / 108 B @1086 / 124 B @1064） |
| V7 | T186 两枚旧针复核（防整改漂移） | PASS | 各命中 1 次（110 B @1100 / 63 B @1132） |
| V8 | 新行为真文件探针（五列硬门 / 围栏跳过） | PASS | 两列行 FAIL、围栏示例后真表 PASS、围栏标题 FAIL（见 §3.3） |
| V9 | 临时文件残留自证 | PASS | `docs/validation/g7g-probe-tmp.md` 不存在；`docs/validation` porcelain 行数 = 0 |
| V10 | 被测文件 SHA256 | PASS | 见「报告头哈希注记」两行 |

**未发现判据实现缺陷。** 三条边界观察（OBS-1..OBS-3）见 §6；其中 OBS-1（围栏误判）已被本次
整改（T188/T189）闭合。

## 1. V1 · 语法检查

```
node --check tools/gates/lib/criteria/g7.js      -> g7-check-exit=0
node --check tools/gates/selftest.js             -> selftest-check-exit=0
```

## 2. V2 / V3 · selftest（最终快照）

```
> node tools/gates/gate.js --selftest
SELFTEST: PASS 849/849
exit=0
```

T180–T189 逐行（`Select-String -Pattern 'T18[0-9]'`，28 行全部 `ok`）：

```
ok   T180 G7-g positive: a ③ row dispatched to prfrail-tester passes
ok   T180 G7-g negative: a ③ row with a different carrier fails (shape-anchored count)
ok   T181 G7-g positive: a fixed-form non-empty ③ exemption declaration passes
ok   T181 G7-g negative: a blank-reason ③ exemption is void and the newly added report fails
ok   T182 G7-g negative: a dispatch-table subsection without a ③ row and without a declaration fails
ok   T182 G7-g premise: an EXISTING report with no dispatch table and no declaration is INFO, never FAIL
ok   T183 G7-g negative: a newly added report with no dispatch table and no declaration fails
ok   T184 G7-g historical channel: PASS for an existing report, FAIL for a newly added one
ok   T185 G7-g positive: a heading with a trailing description still locates the subsection
ok   T186 G7-g negative: a prose ③ mention outside the dispatch table does not count
ok   T186 G7-g mutation applied: the carrier equality line matched g7.js
ok   T186 G7-g load-bearing proof: dropping the carrier equality makes the wrong-carrier row pass
ok   T186 restore: g7.js is byte-identical after the carrier mutation window
ok   T186 G7-g mutation applied: the exemption branch matched g7.js
ok   T186 G7-g load-bearing proof: dropping the exemption branch makes the declared waiver fail
ok   T186 restore: g7.js is byte-identical after the skip-branch mutation window
ok   T187 G7-g negative: a two-cell ③ row fails (the five-column requirement)
ok   T187 G7-g mutation applied: the five-cell guard matched g7.js
ok   T187 G7-g load-bearing proof: dropping the five-cell guard makes the two-cell row pass
ok   T187 restore: g7.js is byte-identical after the five-cell mutation window
ok   T188 G7-g negative: a fenced example dispatch table does not count and the new report fails
ok   T188 G7-g positive: the real dispatch table after a fenced example still counts
ok   T188 G7-g mutation applied: the fence-skip block matched g7.js
ok   T188 G7-g load-bearing proof: dropping the fence skip makes the fenced example pass
ok   T188 restore: g7.js is byte-identical after the fence-skip mutation window
ok   T189 G7-g negative: a fenced dispatch-table heading plus its fenced table do not count and the new report fails
ok   T189 G7-g mutation applied: the heading-scan fence block matched g7.js
ok   T189 G7-g load-bearing proof: dropping the heading-scan fence skip makes the fenced heading pass
ok   T189 restore: g7.js is byte-identical after the heading-fence mutation window
```

三组新变异（T187/T188/T189）均同时含 **negative → mutation applied → load-bearing proof → restore
byte-identical** 四段 ⇒ 「删掉守卫即变红」在最终快照上成立，且还原后源码字节不变。

## 3. V4 / V5 / V8 · 门禁实跑与真文件探针

### 3.1 基线（无 `docs/validation/*.md` 变更）

```
> node tools/gates/gate.js --check=G7-g --scope=tree
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=8 check=G7-g
INFO  G7-g ③ dispatch existence :: no changed report in scope
TOTAL_FAIL=0
exit=0
```

untracked 的 `docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/00-briefing.md` **未**计入
（`g7.js:7` 注释：`docs/validation/evidence/**` excluded；`g7.js:221` 用 `EVIDENCE_TREE_PREFIX` 过滤），
故 INFO 与实现一致。

### 3.2 四态（在 `docs/validation/g7g-probe-tmp.md` 真建文件；untracked ⇒ 视作「新增报告」）

探针用 `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/probe-write.js` 写入，
表头为五列 `环节 | agentName | 限定名 | 结论 | transcript 偏移`。

| 状态 | 报告内容 | 期望 | 实测 | 判定 |
|---|---|---|---|---|
| a-1 `row_ok` | `### 派单表` + ③ 行，agentName = `prfrail-tester` | PASS | `PASS … 1 changed report(s) carry a ③ dispatch row`，`TOTAL_FAIL=0`，exit 0 | 一致 |
| a-2 `row_bad` | 同上但 agentName = `quick-verifier` | FAIL | `FAIL … g7g-probe-tmp.md:3 the dispatch-table subsection carries no ③ row …`，`TOTAL_FAIL=1`，exit 1 | 一致 |
| b-1 `exempt_ok` | 仅 `- ③ 豁免：纯证据补证类切片（用户同轮明示）` | PASS | `PASS … waived ③ by declaration`，`TOTAL_FAIL=0`，exit 0 | 一致 |
| b-2 `exempt_blank` | 仅 `- ③ 豁免：`（空理由） | FAIL | `FAIL …:0 a newly added report must carry a dispatch-table subsection …`，`TOTAL_FAIL=1`，exit 1 | 一致 |
| 附加 `no_table` | 纯散文、无表无声明 | FAIL（新增报告） | 同 b-2 FAIL 形态，`TOTAL_FAIL=1`，exit 1 | 一致 |
| 删除文件 | 回到基线 | INFO | `INFO … no changed report in scope`，`TOTAL_FAIL=0`，exit 0 | 一致 |

原始输出（UTF-8 控制台，节选）：

```
--- state=row_ok
PASS  G7-g ③ dispatch existence :: 1 changed report(s) carry a ③ dispatch row (`prfrail-tester`)
TOTAL_FAIL=0        gate-exit=0
--- state=row_bad
FAIL  G7-g ③ dispatch existence :: docs/validation/g7g-probe-tmp.md:3 the dispatch-table subsection carries no ③ row (agentName cell equals `prfrail-tester`) and no valid `- ③ 豁免：` declaration (派单表小节存在而无 ③ 行且无有效豁免声明 ⇒ FAIL)
TOTAL_FAIL=1        gate-exit=1
--- state=exempt_ok
PASS  G7-g ③ dispatch existence :: 1 changed report(s) waived ③ by declaration (`- ③ 豁免：` / `- ③ exempt: `)
TOTAL_FAIL=0        gate-exit=0
--- state=exempt_blank
FAIL  G7-g ③ dispatch existence :: docs/validation/g7g-probe-tmp.md:0 a newly added report must carry a dispatch-table subsection with a ③ row (`prfrail-tester`) or an explicit, non-empty ③ exemption declaration (新增报告必须自带含 ③ 行的派单表小节，或给出带非空理由的 ③ 豁免声明)
TOTAL_FAIL=1        gate-exit=1
--- after-removal
INFO  G7-g ③ dispatch existence :: no changed report in scope
TOTAL_FAIL=0
```

### 3.3 新增行为真文件探针（T187/T188/T189 的端到端对应）

| 状态 | 报告内容 | 实测 | 对应测试点 | 判定 |
|---|---|---|---|---|
| `two_cell` | 派单表 + 两列 ③ 行（仅「环节 / agentName」两格） | `FAIL … :3 … carries no ③ row`，`TOTAL_FAIL=1` | T187 五列硬门 | 一致 |
| `fenced_then_real` | 围栏内示例表（错载体）+ 围栏后真实五列表 | `PASS … carry a ③ dispatch row`，`TOTAL_FAIL=0` | T188 围栏跳过/真表仍计数 | 一致 |
| `fenced_heading` | `### 派单表` 与其表全部在围栏内 | `FAIL … :0 … must carry a dispatch-table subsection`，`TOTAL_FAIL=1` | T189 标题扫描跳过围栏 | 一致 |

说明：`fenced_heading` 的 `:0` 表示「未定位到小节」（新增报告兜底分支），与实现一致；
`two_cell` 的 `:3` 为 `### 派单表` 行（`sec.start`，1-based）。

## 4. V6 / V7 · 变异针逐字核对（独立于 selftest 自述）

方法：用脚本从 `tools/gates/selftest.js` 源码正则提取 `const` 字面量（`eval` 还原为字符串），
再在 `g7.js` 源码中做字面计数与首现行定位。

三枚**新增针**（最终快照）：

```
G7G_FIVE_CELLS occurrences_in_g7=1 firstLine=1093 bytes=62
  needle="    if (cells.length >= 5) rows.push({ line: k + 1, cells });\n"
  g7-source="    if (cells.length >= 5) rows.push({ line: k + 1, cells });\n"
G7G_FENCE_SKIP occurrences_in_g7=1 firstLine=1086 bytes=108
  needle="    if (/^```/.test(s.trim())) {\n      inFence = !inFence;\n      continue;\n    }\n    if (inFence) continue;\n"
  g7-source="    if (/^```/.test(s.trim())) {\n      inFence = !inFence;\n      continue;\n    }\n    if (inFence) continue;\n"
G7G_HEAD_FENCE occurrences_in_g7=1 firstLine=1064 bytes=124
  needle="    if (/^```/.test(s0.trim())) {\n      fenceForHead = !fenceForHead;\n      continue;\n    }\n    if (fenceForHead) continue;\n"
  g7-source="    if (/^```/.test(s0.trim())) {\n      fenceForHead = !fenceForHead;\n      continue;\n    }\n    if (fenceForHead) continue;\n"
```

两枚**旧针**（T186，复核整改未破坏，行号因新增围栏块后移）：

```
G7G_CARRIER_EQ occurrences_in_g7=1 firstLine=1100 bytes=110
G7G_SKIP_BRANCH occurrences_in_g7=1 firstLine=1132 bytes=63
```

五针在 `g7.js` 中各只出现 **1** 次（`occurrences_in_g7=1`）⇒ `loadMutatedModule` 替换位置唯一，
T186–T189 的「mutation applied / restore byte-identical」不是空断言。

磁盘源码对照（`tools/gates/lib/criteria/g7.js`）：

```js
1061:  let fenceForHead = false;
1064:    if (/^```/.test(s0.trim())) {
1065:      fenceForHead = !fenceForHead;
1066:      continue;
1067:    }
1068:    if (fenceForHead) continue;
...
1083:  let inFence = false;
1086:    if (/^```/.test(s.trim())) {
1087:      inFence = !inFence;
1088:      continue;
1089:    }
1090:    if (inFence) continue;
1093:    if (cells.length >= 5) rows.push({ line: k + 1, cells });
...
1100:  return stripCellMarkers(r.cells[0]).indexOf('③') >= 0 && stripCellMarkers(r.cells[1]) === DISPATCH_CARRIER;
...
1132:      if (skip) {
1133:        skipped++;
1134:        continue;
1135:      }
```

## 5. V9 · 残留自证

```
exists=False                                       # docs/validation/g7g-probe-tmp.md
porcelain-docs-validation-lines=0                  # git status --porcelain docs/validation == 空
```

本次全部探针文件均创建于 gitignore 的 `tmp/P119-.../03-tester/` 下，未进入变更集；
`git status --porcelain` 的 9 行 = 8 项 `M`（本片变更集）+ 1 项 `??`（`docs/validation/evidence/
P119-DIRECTIVE-REVIEW-DISPATCH/`，⑦ 证据目录，非本角色产物）。

## 6. 边界观察（条文未规定的面，**未按缺陷判**，交 ⑤/⑦ 裁决）

| 编号 | 现象 | 实测（最终快照） | 取向 |
|---|---|---|---|
| OBS-1 | ~~派单表整体落在围栏代码块内仍判 PASS~~ | `fenced_table` → **FAIL**（原 PASS） | **已闭合**：T188/T189 的围栏跳过使「引用示例表充当真实派单表」不再误 PASS |
| OBS-2 | 报告含两个派单表小节、③ 行只在第二个时判 FAIL（`dispatchSection` 只取第一个小节，`g7.js` 对应函数） | `two_tables` → FAIL（`:3`） | 条文用单数「派单表小节」+ §11.3 规定报告只有一张派单表 ⇒ 当前行为可接受；多表形态属未定义面 |
| OBS-3 | 声明理由文本中含 G7-e 排除标记（如「示例」）时整行被跳过，声明失效 | `exempt_marker` → FAIL | 与 G6/G7-e 共用同一排除集，属既有约定的一致性，不是本片引入的偏差 |

附带确认：H1 形态 `# 派单表` 仍不计数（`h1_heading` → FAIL）；正则允许 `##`–`####` 与条文
`###`/`####` 相比是**放宽**，不产生漏判方向的风险。

## 7. 覆盖矩阵

| 编号 | 测试名 / 命令 | 类型 | 对应测试点 |
|---|---|---|---|
| V1 | `node --check` ×2 | 静态/边界 | 语法可加载 |
| V2 | `gate.js --selftest` | 回归 | 全量 849 断言 |
| V3 | T180/T181 | 正例+反例 | ③ 行命中、载体不等、豁免非空、空理由 |
| V3 | T182 | 反例+前提 | 有表无行 FAIL；既有报告无表 INFO |
| V3 | T183 | 反例 | 新增报告无表无声明 FAIL |
| V3 | T184 | 反例/边界 | 历史豁免仅既有报告 PASS |
| V3 | T185 | 正例/边界 | 标题带后缀说明 |
| V3 | T186 | 变异（崩溃级） | 散文命中不计数 + 两针删守卫 ⇒ 变红 + 还原字节一致 |
| V3 | T187 | 反例+变异 | 两列 ③ 行不计数（五列硬门）+ 删守卫变红 + 还原 |
| V3 | T188 | 正例+反例+变异 | 围栏示例表不计数、围栏后真表仍计数 + 删守卫变红 + 还原 |
| V3 | T189 | 反例+变异 | 围栏内标题不定位小节 + 删守卫变红 + 还原 |
| V5 | 四态真文件（`--check --scope=tree`） | 端到端 | 判据在真实 ctx（git 变更集 / untracked=新增）下的行为 |
| V8 | 新增行为真文件（`two_cell` / `fenced_then_real` / `fenced_heading`） | 端到端 | T187/T188/T189 的 gate 实跑对应 |
| V6/V7 | 针抽取脚本 | 机械核对 | 五枚变异针与磁盘源码逐字一致且唯一 |

**不可测项**：`--scope=index` / `--scope=range` / `--scope=ci` 下的 G7-g 行为未做真跑
（本片变更集无 `docs/validation/*.md` 报告，且 `range/ci` 需构造提交对，超出本片授权范围）。
`ctx.recordFor` 在非 tree 作用域的契约由 `lib/ctx.js` 既有测试覆盖，G7-g 只消费 `addedInChangeSet`
的统一语义。

## 8. 复现用临时脚本（位于 `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/`，已 gitignore）

- `probe-write.js`：五态写入器（`row_ok` / `row_bad` / `exempt_ok` / `exempt_blank` / `no_table`）。
- `probe-extra.js`：边界四态写入器（`two_tables` / `fenced_table` / `exempt_marker` / `h1_heading`）。
- `verify-needles.js`：T186 两枚旧针抽取 + 逐字计数。

三者仅写入 `docs/validation/g7g-probe-tmp.md`（用完即删）并读取门禁源码，**不写生产代码**。
本轮新增的 `two_cell` / `fenced_then_real` / `fenced_heading` 探针与三枚新针核对器为一次性脚本，
用后即删，未留在目录中。

TEST: DONE
