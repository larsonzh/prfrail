# 归档件 — GLM batch2 报告对双语镜像比对（deep-reasoner / GLM-5.3-Flash）（逐字转录）

- 档案：`06-glm/batch2.md`；回执：`06-dispatch-receipts/15-glm-batch2.md`
- 来源：会话日志 `transcripts/4689b71f-….jsonl` 第 4773 行（assistant.message，逐字转录、未改写）
- 说明：本件为 GLM 批量辅助批次的原样输出；结论行与严重度口径以本件为准（处置见回执与报告 §7.1）。

---

# P148 S2-IDENTITY-CLOSURE-PROTOCOL · GLM batch2 报告对双语镜像比对（只读）

## 一、编号核对清单（要点 → 结论 + 证据读数）

1. **行数** — PASS。CN = EN = 284 行（磁盘字节直读，strip BOM/CRLF 归一后逐行比对）。
2. **标题结构** — PASS。两语各 28 个标题，行号与级别**逐一同位**（L1/L11/L23/L31/L33/L46/L56/L63/L70/L84/L89/L93/L96/L117/L121/L129/L131/L174/L181/L189/L210/L216/L222/L229/L231/L249/L255/L263）。
3. **表格行数** — PASS。表行 109 = 109；竖线总数 580 = 580。
4. **粗体数** — PASS。`**` 总数 38 = 38（逐行三元组比对中 `**` 位零差异）。
5. **空行数** — PASS。空行 56 = 56。
6. **反引号总数** — FAIL。CN 716 vs EN 708，差 8，集中在 4 行：L139（EN 丢 `launches/` 一对）、L212/L213（EN 将 `tmp/` 降为普通文本）、L224（EN 将 `§12 回填槽` 降为普通文本）。用户列举的四形状（标题/表行/粗体/空行）全部 PASS；按仓库六形状（v1.33，含反引号）计此位不等。
7. **句级对应** — PASS。逐节通读 + 机械对齐：日期差 1 行（L141 引句）、64hex 哈希差 0 行、编号（DR/OB/ADR/F/RA/H/M/Low/Info/S-G/G/P1xx）差 0 行；数字差 15 行全部为译法差异（「第 3 例」→"third"、"5 次/第 6 次"→"five/the sixth"、圈号节标「一/二/〇/三/六」→"1/2/0/3/6"），无单侧漏句、无错位、无语义漂移。
8. **SHA256 / numstat** — PASS。HEAD=`93e8630` ✓；`git diff --numstat`：CONTRACTS.md 4/4、CONTRACTS_EN.md 4/4 ✓；改前 SHA（`git show HEAD`）= `31d7b59f…`（CN）/`d5f3a69b…`（EN）、改后（工作树）= `8fe52bbd…` / `762bcf0a…`，与报告 §1/§3.1 四值逐一相符。
9. **门禁读数** — PASS（已产出件）。`selftest-final.txt`：`SELFTEST: PASS 849/849` ✓；`test-final.txt`：15 行 `ok` / 0 FAIL ✓；`contracts-final.txt`：pass 4 / fail 0 ✓；`frozen-baseline-sha256.txt`：`total=2827 mismatch=0 missingWorktree=0 indexMismatch=0` ✓；00-step0 三基线 `TOTAL_FAIL=0` ×3 + ci `changed=2` ✓；build/vet-final 0 字节（exit 0 无输出）与 §9 描述相符。
10. **锚点镜像** — PASS。CN L243↔EN L237（槽发布可见性句）、L245↔L239（发布耐久行）、L247↔L241（C6 判定路径行）、L310↔L298（附件 C 表头）实文相符；P137「生产构造器对 `terminals/` …」句在 CN L247 / EN L241 在位（① r2 High 修复属实）；行数实测 CN 416 换行/417 split、EN 408/409，与 §15 数值相符。
11. **审查链结论与回执** — PASS。① r1/r2、③ `TEST: DONE`、⑤ r1/r2 `DESIGN: OK`、⑥ r1/r2/r3、盲审、⑦ Sol r1–r3、Neon `CROSS-REVIEW: PASS`、GLM batch1 结论两语逐字一致；`04-reviews/` 实有 12 件 = ①2+⑤2+⑥3+盲审1+⑦3+Neon1 ✓；`06-dispatch-receipts/` 01–13 共 13 件在位；OB-161 六字段 = `{role, model, stage, startedAt, reason, retryOf}`（准则原文）与 §5 完全一致。
12. **路径引用** — PASS。`02-contract/contracts.diff`、`contract-revision-record.md`、`02-stop1/02-stop1-ruling.md`、`02-stop1-candidates.md`、`01-plan/01-proposal-r1.md`、`03-verify/tester-report.md`、`04-reviews/07-independent-scan-r2.md` 均在位。
13. **freedom-list 三方一致性** — PASS（表体）+ 注记。根级 `…-freedom-list.md` ≡ 包内 `freedom-list.md`（字节相等，3051 B）✓；报告 §16 的 F-1…F-12 表行与清单**逐行同文** ✓；框架行有编排差（清单有自有标题 + 「说明」行、建立时点/主控分两行、尾注分两行 vs §16 合一行）。
14. **编码抽查** — 包内 `.md` 抽 3 件（00-briefing / freedom-list / 04-reviews 07）均 BOM+LF ✓；`.txt`/`.diff` 无 BOM+LF ✓；`02-stop1-ruling.md` BOM+LF ✓（① r2 Medium 修复属实）。**报告对本体现为无 BOM + CRLF（CRLF=283）**，见发现 M-1。
15. **证据包现状 vs 报告声明** — 草稿期现象（不判缺陷）：包内暂缺 `05-gates/`、`06-glm/`、`MANIFEST.md`、`SHA256SUMS.txt`（后三件已获豁免）及 14–16 号回执（GLM/⑧a/⑧b）；终验日志 10 件已在 `tmp/…/05-gates/`，`gate-final-{tree,index,ci}.txt` 尚未产出；tmp 顶层 P148 工作目录仍在（⑧c 未执行，与草稿期一致）。
16. **零越界** — PASS。`git status --porcelain -uall` 共 49 项，全部落在 CONTRACTS×2 / ADR×2 / REMAINING_SLICES×2 / DEV_PLAN×2 / 报告对×2 / 证据包 39 件，无禁改路径（§9 零越界行相符）。
17. **DEV_PLAN 行** — PASS/注记。CN L252 实文「停点 1 已裁定（**2026-12-29**，选项 A 槽容器扩展）」；复选框未勾属 ⑧b 完成态前预期（与 §3.2 声明一致）。CN 报告 L141 引句漏日期，见发现 L-2。
18. **ADR-074** — PASS/注记。`ADR_REGISTER.md` max=074、共 74 条 ✓；短语在 CN L85 / EN L86 在位 ✓；实文字面 = 「低于 **§7.5** M 档行 1+4 字面」，CN 报告 L147 引句漏 §7.5，见发现 L-3。

## 二、发现清单

- Medium | docs/validation/p148-s2-identity-closure-protocol.md（全文件）及 _EN.md（全文件） | 报告对当前为 UTF-8 **无 BOM + CRLF**（实测 BOM=false、CRLF=283、loneLF=0），违反 `.md`「BOM+LF」硬规则；同目录前序报告对 p147/p141 实测均 BOM+LF，§9「G4a BOM+LF 全 PASS」当前与磁盘不符，⑨ 复跑 G4a 必翻红 | ⑧a 封包前对两文件做 BOM+LF 归一（内容零改动，归一后复核行数仍 284、六形状不变）
- Low | docs/validation/p148-s2-identity-closure-protocol_EN.md:139 | 引句 "applies to `terminals/` the same … discipline" 相对 CN 原引（含「与 `launches/` 同等」）丢了 `launches/` 一对反引号及对应词；连同 :212/:213/:224（EN 把 `tmp/`、`§12 backfill slot` 降为普通文本）合计反引号 708 vs CN 716，§9「六形状全 true」当前不成立 | EN 侧补回 4 处行内代码（`launches/`、两处 `tmp/`、`§12 backfill slot`）恢复反引号位；或两侧同轮统一省略口径并在 §15 登记豁免注记
- Low | docs/validation/p148-s2-identity-closure-protocol.md:141 | ① r2 Low 处置引句「停点 1 已裁定（选项 A 槽容器扩展）」漏 DEV_PLAN 实文中的「2026-12-29，」（DEV_PLAN.md:252 实测）；EN:141 引句准确 | CN 补为「停点 1 已裁定（2026-12-29，选项 A 槽容器扩展）」，与 EN 对齐
- Low | docs/validation/p148-s2-identity-closure-protocol.md:147 | ⑤ r2 Low-2 摘要引句「低于 M 档行 1+4 字面」漏「§7.5」（ADR_REGISTER.md:85 实文为「低于 §7.5 M 档行 1+4 字面」）；EN:147 引句准确 | CN 补「§7.5」为「低于 §7.5 M 档行 1+4 字面」，与 EN 及 ADR-074 原文对齐
- Info | docs/validation/p148-s2-identity-closure-protocol.md:256（EN 同行） | §15 行数口径注记将 416/408 标为「改前 / 改后」，实测其为 CN/EN 两侧读数（numstat +4/-4 净零 ⇒ 改前=改后），标签易误读 | 改写为「CN / EN 按换行符计 416 / 408」
- Info | docs/validation/p148-s2-identity-closure-protocol.md:263（EN 同行） | §16「与 freedom-list 同内容」仅对 F-1…F-12 表体成立；清单件另有自有标题、「说明」行与分行差异 | 声明改为「F 表逐行同内容」，或把 §16 框架行对齐清单原文
- Info | docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/（草稿期待封包项，不判缺陷） | 包内尚缺 05-gates/、06-glm/、MANIFEST/SHA256SUMS（已豁免）、14–16 号回执；gate-final-{tree,index,ci}.txt 未产出 | ⑧a 封包按 §5/§9/§10/§11/§13 声明补齐五类件后再复跑 G8-a 与镜像六形状
- Info | docs/validation/p148-s2-identity-closure-protocol.md:110（EN 同行） | ⑥ r2 逐字围栏 item 14 第 6 字段写 verdict，OB-161 原文第 6 字段为 retryOf（§5 口径正确）；属逐字转录原样、两语一致 | 围栏保持原样；可在 §15 口径注记登记一句「围栏 verdict 为 ⑥ 原文用词，第 6 字段以 §5 retryOf 为准」

GLM-BATCH2: FINDINGS
