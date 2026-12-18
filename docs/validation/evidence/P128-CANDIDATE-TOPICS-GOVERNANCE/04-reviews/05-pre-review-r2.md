# P128 `CANDIDATE-TOPICS-GOVERNANCE` ⑤ 预审报告（r2 复审 · 只读 · 磁盘原文为准）

**预审员**：⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；本轮为 r1 的复审读（⑤ 额度 1+1 内第 2 读），未修改、创建或删除任何文件；全部关键断言均为本轮独立机械复算。

## 一、r1 发现项逐条闭合核验

### M-1（③ 报告缺失与 04-reviews 空档）— **已闭合 ✅**
- 独立复算：`03-verify/tester-report.md` 与 `04-reviews/03-tester-final-message.md` 的 SHA256 **均为** `ad2acda4fd717f15091f4abcd153366d79539771d2009c7b7129e3055c1b6463`（各 21016 字节）⇒ **逐字一致**。
- `04-reviews/05-pre-review-r1.md` 已落盘归档（8209 B，BOM+LF ✓）。
- `03-verify/tester-findings-disposition.md` 头部「③ 报告 = `03-verify/tester-report.md`」与磁盘实际路径一致；§11.3「子代理结果正文落盘义务」以 `04-reviews/03-tester-final-message.md` 原位归档兑现。`artifacts` 围栏属 ⑧a 报告义务（当前中间态，不重复计）。

### F-1（pre-change-sha256 台账两行不可复算）— **已收敛 ✅**
- 磁盘现为**仅准则对两行**；独立复算 `git show HEAD` blob：CN `909775f4…a5ab`/589971、EN `d4d067cc…9c2b`/718622，与文件两行**逐字节一致**。
- 工作区 SHA256 = 修订记录改后值：CN `007879c0…721d`/595844、EN `50150c51…d52b`/725921 ✓。

### F-2（CRLF）— **已归一，但新回执件漏网（见新发现 N-1）**
- 证据包 14 件全部复核：`.md` 全 BOM+LF、`.txt` 全无 BOM+LF ✓；tmp 既有 `06-glm-batch1.json` 已 LF ✓。
- **例外**：r1 后新落盘的 `tmp/…/06-dispatch-receipts/05-pre-review-r1.json`（281 B）**仍为 CRLF** ⇒ N-1。

### F-3 / F-4 / F-5 — **已落盘修正 ✅**
- F-3：`astra-comparison-data-point.md` 格式偏离描述已改「正式标题（L151）前 L3–L144 为一份完整 §0–§12 草稿；标题后以 `**§N**` 续写 §0–§9、无 `##`；超长行 7 条 >400（1 条 >500）」。
- F-4：`flash-1214-1-5-comparison.md` 审查链拦截面已补 P126 §7.1 `RE-REVIEW: PASS` 与 §7.2/OB-163/原始复审件 FINDINGS 的冲突注记，并取 FINDINGS 口径。
- F-5：①⑤ 来源已改「各片角色链/审查链节（P120 见 `s2-identity-evidence.md` §4 审查链记录）」。

### F-7 / F-8 / F-9 / F-10 — **明确挂 ⑧b/⑧a 或已处置 ✅**
- F-7 → ⑧b 完成记录补注（台账 P128「文档同步」旧字段保持起跑原文，已核）；F-8 → ⑧a 报告收紧注记（C.0bi 边界例行已按收紧措辞落盘，已核 `:2727`）；F-9 → ⑧a MANIFEST/SHA256SUMS 全量重算；F-10 → 本记录处置（§17.3 笔误 → §13.1.10/§5.1/§13.3.17）。

### L-2（OB-164 行成本标签入报告 §8）— **⑧a 承接明确，未闭合 ✅**
- r1 §五 ⑧a 行「报告 §8 带标签成本口径（L-2）」；数据源 `astra-comparison-data-point.md:18` 已带「272K 档：输入 800 / 输出 4000 / 缓存读 40 / 缓存写 1000；1M 档：…，UI 标『极高成本』」带标签形态 ✓。OB-164 行（CN/EN `:1314`）按 r1 允许不动，已核含「数据点入报告 §8」。报告 §8 为 ⑧a 交付物，尚未生成（③ 报告 §5 已声明不可测）——中间态。

### L-3（EN §3.2 术语对齐注记）— **⑧a 承接明确，未闭合 ✅**
- EN:425 磁盘仍为 `the master performs`（与本文件既有术语一致、语义无变化，r1 判定不改文件）；r1 §五 ⑧a 行「C.0bi/§3.2 收紧与术语注记（L-3/F-8）」已承接。⑧a 报告需把「术语对齐」并入收紧注记，不得只注 C.0bi 两处。

### L-4（片外历史欠账观察项）— **承接位有缺口（Info，不阻断）**
- 抽查记录块仍仅 ⑤ P119、⑥ P128 两行（未补 P120–P127 行 ✓ 符合「不在本片补行」）。
- 但 r1 §五 待整改建议**未列 L-4**，磁盘亦无新登记位（CHECKLIST_v108 §五 为冻结快照）。⇒ **提醒**：⑧b 完成记录应补一句「L-4（P120–P127 抽查登记欠账）观察项去向 = 后续台账片」，防遗失。

### L-5（receipt-audit 时点漂移）— **未闭合，⑧a 必须重算（已确认 ✅）**
- `05-gates/receipt-audit.txt` 仍写 `P128-current files=3`；本轮实测 `tmp/…/06-dispatch-receipts/` **5 件**（01-design-main / 01-design-compare / 03-verify / 05-pre-review-r1 / 06-glm-batch1；r2 回执落盘后还将 +1）。漂移由 4 加大至 5。
- r1 §五 ⑧a 行只显式写了「MANIFEST/SHA256SUMS 全量重算」，**提醒**：⑧a 待办清单应**单列**「receipt-audit.txt 以最终计数重算」并同轮更新 MANIFEST 中该文件字节数/哈希。

## 二、中间态确认与新增检查

- **MANIFEST/SHA256SUMS**：现 8 条，本轮逐条复算 **8/8 全部匹配** ✓（自洽）；未含 `03-verify/`×2、`04-reviews/`×2、`05-gates/local-validation.txt`、`npm-contracts.txt` ⇒ **⑧a 必须全量重算**（含 receipt-audit 刷新后的字节数/哈希），确认成立，不重复计为新发现。
- **工作区边界**：porcelain 仍仅 4 个 ` M`（准则对 +30/−1 对称、台账对 +17/−0 对称，独立复算一致）+ 证据包 `??`，与 r1 一致 ⇒ 无新增改动文件。
- **回执件**：`03-verify.json`、`05-pre-review-r1.json` 六键齐全、`retryOf=null` ✓；`05-pre-review-r1.json` 的 `startedAt` 02:10:03 与 r1 时序自洽。
- **新发现 N-1（Low）**：`tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/06-dispatch-receipts/05-pre-review-r1.json` 为 CRLF（.json 硬规则 = 无 BOM + LF）。系 r1 后新落盘件、F-2 处置时点之后产生。**修法**：⑧a 迁入证据包前归一为 LF 并重算哈希（与 F-2 同口径，不升 Medium）。
- ⑥/⑦ 档位与盲审不抽：台账 P128 段「额度口径披露」与用户陈述一致（⑥ `MAI Code 2 Flash (copilot)` ≤3 必做；⑦ Sol Max 1+3 + Neon Extra High 交叉 1；抽查块 ⑥ P128 判定 = 不抽已登记）；抽查行枚举「P120–P127 已 7 次盲审」经抽验 P122 确为「不抽」（`s2-pre-reassessment.md:152`），枚举与磁盘一致 ✓。

## 三、反例分析（§4.2.1 第 4 条 · 可证伪判据）

1. **判据 A（M-1 真实性）**：`sha256(03-verify/tester-report.md) == sha256(04-reviews/03-tester-final-message.md)`（实测 `ad2acda4…` 双同、21016 B）。若 ⑧a 的 MANIFEST 对两者登记字节数 ≠ 21016 或哈希任一不符 ⇒ G8 校验失败判红。可证伪。
2. **判据 B（F-1 复发守卫）**：若 `pre-change-sha256.txt` 再次出现第 3 行（台账哈希），该行与 `git show HEAD` blob 不可复算 ⇒ F-1 复发，⑧a 前必须剔除。可证伪。
3. **判据 C（L-5 收敛守卫）**：⑧a 后 `receipt-audit.txt` 的 `P128-current files=` 必须等于迁入时实数（当前实测 5，r2 回执落盘后再 +1）；仍为 3 ⇒ 机械不等、L-5 未收敛。可证伪。
4. **判据 D（N-1/编码守卫）**：任一入包 `.json` 含 `\r\n` ⇒ 编码门禁 G4 判红；实测仅 `05-pre-review-r1.json` 命中，归一即可消解。可证伪。

## 四、结论与待办

- M-1 闭合、F 系列全数落地或挂 ⑧a/⑧b、L-2/L-3 承接明确、L-5 在轨待 ⑧a、L-4 承接位待补（Info）、新发现 N-1（Low，⑧a 处置）。**无 Medium 及以上新发现，无规则语义缺陷。**
- ⑧a 待办（更新清单）：报告 §8 带标签成本口径（L-2）；C.0bi/§3.2 收紧与术语对齐注记（L-3/F-8）；P1.9 冲突登记；`receipt-audit.txt` 以最终计数重算（L-5）；MANIFEST/SHA256SUMS 全量重算（F-9）；N-1 归一。
- ⑧b 待办：完成记录补 P1.9 注记（F-7）+ L-4 观察项去向 + 最终 R/D 登记。

PRE-REVIEW: PASS WITH FIXES
