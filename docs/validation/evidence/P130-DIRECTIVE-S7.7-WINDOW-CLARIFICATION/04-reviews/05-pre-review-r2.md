**PRE-REVIEW: PASS**

## 结论

⑤ 读 2（就地复审，2/2）。读 1 的 Medium #1 已**闭合**；剩余为 2 条新增 Low + 1 条 Info（均为 tmp/ 证据工件卫生问题，无准则语义影响，不构成 Medium+）。⑤ 1+1 额度本读后**用尽**（读 1 + 读 2 = 2）。

---

## 一、Medium #1 闭合核验（磁盘实测）

| 核验点 | 结果 |
|---|---|
| CN ⑧ 行 `docs/DELIVERY_DIRECTIVE.md:1339` | ✅ 现文：v1.98 字面计数 = **P119（不抽）/ P122（不抽）/ P128（不抽）/ P129（已抽）共 4 片**；不再有「已抽不参与候选」式排除。 |
| EN ⑧ 行 `docs/DELIVERY_DIRECTIVE_EN.md:1339` | ✅ 逐义同位（"4 in total … a retroactive draw is infeasible"）。 |
| a1 死结注记准确性 | ✅ 候选集合 = 4 个已收尾片，抽位触发时其余候选（P119/P122/P128）均已过 ⑦ 的历史片 ⇒ 补抽不可行；与 ADR-057「不选 a1（前向死结）」理由一致。 |
| a-1 消解与口径注记一致性 | ✅ 口径注记「被抽片不再计入后续窗口，抽定后窗口归零重计（含用户裁定抽）」= a-1 的法条化；P130 为新窗首片 ⇒ 不抽。 |
| 与 ADR-056/ADR-057 一致性 | ✅ ADR-056「本次不作任何一类累计（§1.7.4 (i) 五类）」与 a-1「消耗 §7.7 抽位、非 §1.7.4 例外序列」互不冲突（两条独立口径，注记已写明）；ADR-057 子项 a-1 同文；停点 1 裁定原文（`02-stop1-ruling.md`）逐字支撑。 |
| 句内自洽 | ✅ 「统一口径自 v1.99 生效，本片按修订前字面经 a-1 消解执行」与 ADR-057「（自 v1.99 起）」、C.0bk 目标行一致；不再自相矛盾。 |
| 与历史行 ⑦（P129）衔接 | ✅ ⑦ 行「共 3 片、未满 4」为 P129 判定时点事实（P129 未收尾），与 ⑧ 行 P130 判定时点（P129 已收尾 ⇒ 4）按「判定时点」锚定区分，无冲突。 |

## 二、新增发现

**Low #1 — `pre-change-sha256.txt` 未按整改摘要更新（WORK 哈希仍为旧值）**
- 位置：`tmp/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/02-directive/pre-change-sha256.txt`（第 1–2 行）。
- 证据：磁盘仍为 `WORK=14881801096c…a7c25`（CN）/ `WORK=9e58606dba1…b71f65`（EN）；而整改摘要声称已更新为 `07867a07a99…fb3c1d` / `7d32fc2fe75…e2617f`。实测当前工作树 `Get-FileHash` = `07867…` / `7d32fc…`（与 `directive-revision-record.md` 的 After 列一致）。ADR 两行 WORK 值已是现值。
- 连带：③ 报告「`pre-change-sha256.txt` / 修订记录的 HEAD 与工作区 SHA256 复算一致」一句对前者已失效。
- 修复指引：一条终端命令替换上述两个 WORK 值（ADR 行不动），复算 SHA256 确认；⑧b 留痕。

**Low #2 — 被取代的「3 片」算术残留于整改前工件**
- 位置与证据：
  1. `tmp/.../03-verify/tester-report.md` 覆盖矩阵第 3 行：「v1.98 字面 P119/P122/P128=3<4（P129 已抽不参与候选）」——与磁盘上已修正的 ⑧ 行（含 P129 共 4）直接矛盾；
  2. 冻结的步骤 0 记录：证据包 `docs/validation/evidence/P130-…/00-step0/step0-baseline.md`「Pre-start determinations」与 `tmp/.../00-briefing.md` 二节盲审行，同为「P119/P122/P128 共 3 片未满 4」——该算术正是 Medium #1 所指错误（P130 起跑时 P129 已收尾，v1.98 字面应为 4）。
- 修复指引：**不要改写**已哈希冻结的证据包文件；在片报告 §7 及/或 ③ 报告处追加对账注记（「步骤 0/③ 时点算术已被最终 ⑧ 行按 a-1 消解取代」），⑧b 一并留痕，避免 ⑨ 审计误判。

**Info #1 — `local-validation.txt` npm 摘要行冗余**
- 位置：`tmp/.../04-integration/local-validation.txt`（末两行）。现同时存在 `npm test (tools/contracts) exit=0` 与替换后的明细行，语义重复但无害（乱码已清零）。可选：合并为一行。

## 三、读数与证据

- **整改未扰动其他部分**（全部实测）：`git diff --numstat HEAD` = directive 对 **+25/-3**、ADR 对 +1/-0、`docs/t027/REMAINING_SLICES{,_EN}.md` +24/-0；六形状独立复算 CN=EN（行 2840 / `**` 6770 / 反引号 7770 / 标题 165 / 空行 639 / `|` 4928）；G1-b 头部与 §0.3 最新行均 v1.99 / 2026-12-19；六个已改 `.md` 均 BOM=True、CRLF=False；`git diff --check` 退出 0；暂存区空；工作树仅 6 个在册改动 + P130 证据目录（未跟踪）。
- **归档 diff 与磁盘一致**：`directive-changes.diff` 与当前 `git diff`（四文件）逐字节相等（cmd 重定向后比较）。
- **哈希链**：四文件工作树 SHA256 与 `directive-revision-record.md` After 列一致（`07867…`/`7d32fc…`/`a7372…`/`9f5a8…`）。
- **ADR-056 未改、ADR-057 仅新增**（ADR 对 diff +1/-0）；§12.4 历史行 ⑤⑥⑦ 未动（diff 仅追加）。
- **修复后门禁预检** `precheck-adr2.txt` 与整改摘要逐项吻合：scope=tree changed=16、TOTAL_FAIL=0、G1-b PASS、G3(a) PASS（directive +25/-3、六形状全 true）、G4a/G4b PASS（newCjk=392 unknown=[]）、G6-4/G6-5 PASS。
- **npm 证据**：`npm-contracts.txt` 为干净原始捕获（tests 4 / pass 4 / fail 0）；`local-validation.txt` 无乱码。

## 四、范围确认

- 全程只读：未创建/修改/删除任何仓库或 tmp 文件（哈希对比与临时 diff 仅写 `%TEMP%`）；未 `git add` / `commit` / `push`。
- 结论行使 §4.1 闭集：`PRE-REVIEW: PASS`（Medium #1 已闭合；2 Low + 1 Info 交 ⑧b 按上方指引处置）。
- ⑤ 1+1 额度已用尽（本读为第 2 读），后续不再有 ⑤ 读轮。
