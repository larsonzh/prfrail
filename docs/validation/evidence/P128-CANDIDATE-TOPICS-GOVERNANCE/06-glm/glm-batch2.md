## GLM batch2 审核发现清单（P128 CANDIDATE-TOPICS-GOVERNANCE 双语报告对 vs 证据包）

### Medium

- **M-1 · ⑦ Sol r1 严重度计数与归档件不符** — 报告对多处登记 Sol r1 = `6 Medium + 3 Low`（CN `p128-candidate-topics-governance.md:108,128,170,186,197`；EN 镜像同位），但归档件 `04-reviews/07-final-review-sol-r1.md` 实列 **7 Medium + 2 Low**：`「原地行尾归一无法同时满足正文和例表」`在该件 L18 标为 `**Medium｜**`，而报告 §7.2（CN `:186`）把「原地行尾归一测试反例」归入 Low 组。总数相同（9 项）且闭合链（r2/r3 PASS）不受影响；`07-cross-review-neon.md` 亦复述 6M+3L，故为「报告/Neon 计数 vs r1 原件标签」单项严重度不一致。⑧b 应改正计数或如实注记改判。

### Low

- **L-1 · ③ 计数行与 ③ 明细表差一（源证据内部不一致，报告照录）** — `03-verify/tester-report.md` 计数行 `Medium 1 / Low 9` 与 `tester-findings-disposition.md` 头部 `Low 9 / Info 1`，但其 §5 表仅 10 行 = F-1 Medium + F-2–F-9（**8** Low）+ F-10 Info。报告对（CN `:19,:125`；EN 同位）照录声明值 1/9/1，与明细不符。属源证据 off-by-one，建议 ⑧b 注记或由后续台账片澄清。
- **L-2 · 中间态计数已过时（报告自带「⑧b/⑨ 刷新」标记，⑩ 前必须刷新）** — 现证据包 = **50 载荷 / 52 证据文件**，报告写「48 件载荷 / 48 条条目 / 证据文件总数 50 件」（CN `:10,:22,:82,:110,:250,:258,:276,:311,:312`；EN 同位）；`05-gates/receipt-audit.txt` 现为 `P128 files=14 retryOf=5 audit_time=03:58:53`（08a 回执入包后重算），报告写「13 件 / 03:43:52 / 三片合计 67/34」（现应 68/34）（CN `:21,:92,:207,:255,:266,:286,:327`）；§13 `changed=54（4+2+48）`（CN `:311`）与当前树（4 改 + 2 报告 + 52 证据件）不符。
- **L-3 · §20 artifacts 围栏缺 2 个现行文件** — 围栏（CN/EN `:396–453`）56 行、tab 分隔、ASCII 升序、全部路径在盘、CN==EN ✓；但缺 `evidence/.../04-reviews/08a-documenter.md` 与 `.../06-dispatch-receipts/08a-documenter.json`（均在 MANIFEST/SHA256SUMS 中）。GLM batch2/3 与 ⑧b 回执入包后还需再增行——属预期增长，随 L-2 一并在 ⑧b 补齐。

### Info（核对通过项）

- **双语镜像精确**：454 行全等、逐行结构签名差异 0、逐行反引号/加粗计数差异 0、围栏同位（sixstage 222–245、artifacts 396–453）、全局计数一致（管道 721 / 加粗 11 / 反引号 738 / 空行 75+尾行）；两报告均 UTF-8 BOM + LF。
- **关键事实与证据全符**：准则字节 597724/728428、SHA256 `c4f3341a…`/`3c3782bd…`、2797 行、加粗 6728、竖线 4852、空行 633、反引号 7720、标题 163（BOM 感知）、numstat +33/-1 对称、台账 +17/-0、改前哈希 `909775f4…`(589971)/`d4d067cc…`(718622) 与 `pre-change-sha256.txt`（2 行）一致、`directive-changes.diff` 39376 字节与 `git diff HEAD` 归一化后逐字一致、HEAD=origin/main=`32547bd`、SELFTEST 849/849、npm 4/4 + fixtureCount 157、步骤 0 三作用域 TOTAL_FAIL=0（ci changed=2）、R=0/D=1（`step0-baseline.md`）、① 两件回执（V4 Pro 主 + Astra 对照）、① 双案 17,368/25,631 字符 × 290 行与 `DESIGN: DONE`/`NEEDS_CLARIFICATION`、⑤ r1=1M+4L+1I / r2 N-1 Low、⑥ r1 FINDINGS→r2 PASS、Sol r2=1M+2L、r3/r4 PASS、Neon 3M+4L、`GLM-BATCH1: COMPLETE`、回执 14 件六键齐全且 retryOf 非空 5。
- **§1–§20 双语齐全**；§16 五列派单表 17 行（GLM batch2/3 为「⑧b 时更新」占位）；§11 可证伪性、§18 先例禁用、§13 门禁读数（除 L-2 过时行）均在。
- **§12 G2 安全**：`待…回填`/`尚未提交`/`待同轮授权`/`pending the push` 两语 **0 命中**；**G6-4**（数字+行）两语 **0 命中**；**畸形 run-id 模式 0 命中**。
- **边界合规**：Flash 1214 对照与 Astra 均仅记数据点、无任何 allowlist/whitelist 结论；`docs/DEV_PLAN{,_EN}.md` 零 diff（git status 仅准则对+台账对+P128 工件）；CONTRACTS/门表/schemas/README/SECURITY/sessbridge 零改动，报告未宣称禁改面变更。
- **§7.6 sixstage 围栏**：CN 内容与 `04-reviews/06-independent-scan-r2.md` 归一化后逐字一致；EN 为逐句翻译、结论行同形（`INDEPENDENT SCAN: PASS`），与报告自述一致；围栏内「31 payloads/33 文件」为 ⑥r2 时点历史值（逐字转录，可接受）。
- §17「GLM batch2/batch3 尚未派单」为 ⑧a 时点快照（batch2 现正在飞），⑧b 将更新。

GLM-BATCH2: COMPLETE
