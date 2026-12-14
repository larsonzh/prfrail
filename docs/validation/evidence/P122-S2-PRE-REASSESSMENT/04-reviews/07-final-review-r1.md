## Section A 范围

- 角色：⑦ 独立终审 r1（常规档），只读核验，不修改任何既有文件。
- 终审对象：`docs/validation/s2-pre-reassessment.md`（CN 权威）及 `_EN.md`，证据包 `docs/validation/evidence/P122-S2-PRE-REASSESSMENT/`，以及指定参照件（P121、P114、P122 台账段）。
- 机械复算：`git status --porcelain`、`node tools/gates/gate.js --selftest`、`node tools/gates/gate.js --all --skip-base --scope=tree`、证据包集合一致性与 SHA256 全量复算、门表双文件哈希/字节/LF/diff 复算。

## Section B 发现

| **Critical/High/Medium/Low** | file:line | 描述 | 建议修法 |
|---|---|---|---|
| **Medium** | docs/validation/s2-pre-reassessment.md:151 | 主报告仅登记「`| ⑥ 独立扫描 | ... | r1 | 见证据包 \`04-reviews\` 逐字归档 |`」，且 `docs/validation/s2-pre-reassessment.md:157` 写明「`⑥ 独立扫描原文（r1，逐字转录...）`」。但证据包已存在并入清单的 r2：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/MANIFEST.md:28`（`| \`04-reviews/06-independent-scan-r2.md\` | ... | ⑥ 独立扫描 r2 |`），且 r2 含中等级发现：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/06-independent-scan-r2.md:11`（`| **Medium** | G7-f 構式残缺 | ... |`）。=> ⑥ 的 r1/r2 闭环在主报告中未如实完整呈现。 | 在主报告 §9 与派单表同步登记 ⑥ r2（含结论与整改映射），并把 r2 与 r1 的关系写清（继承/覆盖/闭环状态）。 |
| **Medium** | docs/validation/s2-pre-reassessment.md:220 | 主报告将 G7-f 的预期红原因写为「`G7-f（sixstage 未产生）`」。但当前 gate 证据给出的实际红因是「`no SEVERITY row in section B but the conclusion is \`FINDINGS\``」（`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/09-gate-readings.txt:30`）。=> 对“预期时点红”原因披露不精确。 | 将 §11 预期红说明改为与 gate 原因一致（G7-f = Section B 缺严重度表行），并标注该红项在 07 终审工件产出后的转绿条件。 |

## Section C 九项判定

1) 只出建议边界：**PASS**
证据：
- `docs/validation/s2-pre-reassessment.md:10`：「`本片只出建议、不自行判...不改写门表、不宣称任何门解锁。`」
- `docs/validation/s2-pre-reassessment.md:127`：「`本片不改准则、不改契约；上述仅登记为处理建议...`」
- `docs/validation/s2-pre-reassessment_EN.md:10`：「`Advice only, no self-judgement... no gate unlock is claimed.`」

2) 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 与 P121 一致、四反例与推翻条件完整：**PASS**
证据：
- `docs/validation/s2-pre-reassessment.md:35`：「`S-G8-unlockable := P1 ∧ P2 ∧ P3 ... false`」
- `docs/validation/s2-sg8-revalidation.md:10`：「`S-G8-unlockable := P1 ∧ P2 ∧ P3 = false`」
- `docs/validation/s2-pre-reassessment.md:43`（四反例标题）、`:50`（推翻条件标题）
- `docs/validation/s2-sg8-revalidation.md:46`～`:49`（四反例 ①~④），`:60`～`:63`（推翻条件 ①~④）

3) 接线片立项建议七要素齐备 + 风险表逐行追加裁定标注：**PASS**
证据：
- 七要素：名称候选（`docs/validation/s2-pre-reassessment.md:86`）、范围四步（`:92`～`:95`）、规模（`:97`）、⑦ 档位（`:102`）、探针面（`:104`）、步骤链（`:106`）、风险表（`:112`～`:117`）。
- 逐行标注：`docs/validation/s2-pre-reassessment.md:112`～`:117` 每行均含「`属接线片候选风险、待接线片起跑时逐条裁定`」。

4) 三项候选议题仅为建议，未改准则/契约/schema：**PASS**
证据：
- `docs/validation/s2-pre-reassessment.md:120`～`:126`（三项均为“建议”）
- `docs/validation/s2-pre-reassessment.md:127`：「`本片不改准则、不改契约`」

5) 门表零改动五件证据可机械核验：**PASS**
证据：
- 主报告列举五件：`docs/validation/s2-pre-reassessment.md:131`～`:137`
- 机械复算（当前态）：`file:?`「`docs/validation/s1-exit.md ... SHA256=078641... BYTES=10221 LF=76`」「`docs/validation/s1-exit_EN.md ... SHA256=6CF72D... BYTES=11792 LF=76`」「`git diff ... (empty)`」。
- 证据件落盘：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt`（含双 diff 空输出与读数）。

6) CN/EN 严格同位（行数与逐行形状）+ 语义等价：**PASS**
证据：
- 机械同位：`file:?`「`CN_LINES=278`」「`EN_LINES=278`」「`STRUCT_MISMATCH_COUNT=0`」。
- 关键语义对位：
  - CN `docs/validation/s2-pre-reassessment.md:10` 对 EN `docs/validation/s2-pre-reassessment_EN.md:10`（advice only）
  - CN `docs/validation/s2-pre-reassessment.md:35` 对 EN `docs/validation/s2-pre-reassessment_EN.md:35`（判定式 false）

7) ⑥ 的 r1/r2 发现与 ⑤ 的 r1/r2 闭环登记、是否冒充通过：**PARTIAL（见发现）**
证据：
- ⑤ 闭环已登记：`docs/validation/s2-pre-reassessment.md:150`（`r1 与 r2`），`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/05-pre-review-r2.md:53`（`逐条 CLOSED`），`:57`（`PRE-REVIEW: PASS`）。
- ⑥ 在主报告中仅登记 r1：`docs/validation/s2-pre-reassessment.md:151`、`:157`；而 r2 真实存在且含 Medium 发现：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/MANIFEST.md:28`、`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/06-independent-scan-r2.md:11`～`:13`。
- 未发现“未执行冒充通过”的直接句式，但存在“已执行 r2 未完整回写主报告”的登记缺口。

8) 证据包自洽（MANIFEST == SHA == 载荷；逐件 hash 复算）：**PASS**
证据：
- `file:?` 机械复算输出：
  - `MANIFEST_COUNT=12` / `SHA_COUNT=12` / `PAYLOAD_COUNT=12`
  - `MANIFEST_MINUS_SHA=0` / `SHA_MINUS_MANIFEST=0` / `PAYLOAD_MINUS_MANIFEST=0` / `MANIFEST_MINUS_PAYLOAD=0`
  - `HASH_MISMATCH_COUNT=0`
- 载荷条目与哈希条目均包含 `06-independent-scan-r2.md`：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/MANIFEST.md:28`、`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/SHA256SUMS.txt:10`。

9) 当前 gate 红项是否如实披露为“预期时点红”：**PARTIAL（见发现）**
证据：
- G7-b 已如实披露：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/09-gate-readings.txt:26`（07 终审工件未就绪导致不可解析）。
- G7-f 实际红因为严重度表缺失：`docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/09-gate-readings.txt:30`。
- 主报告预期红描述仍写旧原因：`docs/validation/s2-pre-reassessment.md:220`（`G7-f（sixstage 未产生）`）。

## Section D 本轮只读命令结果（关键行）

- `git status --porcelain`：存在 P122 报告对与证据包新增/暂存项；未见门表双文件改动项。
- `node tools/gates/gate.js --selftest`：`SELFTEST: PASS 849/849`。
- `node tools/gates/gate.js --all --skip-base --scope=tree`：`TOTAL_FAIL=3`，其中 `G7-b`、`G7-f`、`G5(d)` 为红；`G8-b` PASS。

## Section E 无法验证与边界

- 本轮未执行任何写操作，故无法验证“修复后 gate 转绿”终态，仅能对当前证据态作判定。
- 对 `file:?` 的命令输出引用来自本轮终端只读实测，未落盘文件需以命令回放复核。

FINAL REVIEW: PASS WITH FIXES