# P129 `DIRECTIVE-S7.5-QUOTA-RECALIBRATION` · ⑤ 预审 r2（整改后复审 · 只读）

## 一、逐项核对结果（磁盘为准）

**① freedom-list（F-3 / F-4 与证据包同步）— ✅ 通过**
- 证据包 `docs/validation/evidence/P129-…/freedom-list.md` 与 `tmp/P129-…/freedom-list.md`：F-3 / F-4 的 `Approved by` 均已为 `stop point 1 ruling (2026-12-19)`；F-3 Reason 全表已无 `(pending)`（grep 零命中）。
- 两份文件逐行一致（逐段比对无差异）。
- MANIFEST（22 条）与 SHA256SUMS（22 行）均含 `freedom-list.md` 且一一对应；MANIFEST 标注 2154 字节与当前内容手工粗核（含 CJK 多字节 / § / LF）相符。字节级哈希复算超出只读边界（与 ③ 同口径），以 ⑧a 复算为准。

**② `DELIVERY_DIRECTIVE_EN.md:1333` 逗号前空格 — ✅ 通过**
- 现为 `counted separately as +1, regular tier`，逗号前无空格；CN 同行「另计 +1、常规档」与 EN 逐句等价；整行其余分句（P119/P122/P128/P129 窗口累计、满 4 触发、⑦ 前不附清单、另计 +1）CN/EN 对齐。

**③ §12.4 P129 抽查行（CN/EN `:1333`）— ✅ 通过**
- 四要素齐全：停点 1 e（用户 2026-12-19）裁定本片盲审抽 1 次 ✓；该裁定取代 §7.7「从最近 4 片中选触及面最广者」机械口径、如实标注、不改规则 ✓（§7.7 条文 `:905/:906` 仍逐字未动，与「不改规则」一致）；历史片不追补 ✓；跨片触及面比较不作断言 ✓。EN 同构。
- 原 M-1 的「最广者 ⇒ 抽中本片」断言已彻底移除；`最广 / broadest reach` 现仅存于规则原文、OB-82 历史行、P129 取代口径句与历史 C 块，均为合规残留。

**④ §12.4 同类块 P129 条目（CN/EN `:1349`）— ✅ 通过**
- 「销项记录；非例外登记」/「closeout record; not an exception registration」✓；P124/P126/P127/P128 销项、条目保留不计数 ✓；P108 归因注记已覆盖「本块首条（P97/P108/P111 行）与同类计数链行（P97=1/P108=2…）」两处，与 ADR-050（⑤ 类、⑦ 两读额度内）事实一致 ✓；CN/EN 对齐。

**⑤ 已修项保持 — ✅ 全部在盘**
- C.0bj「交付物 / Deliverables」行存在（CN `:2744` / EN `:2744`）；附注含 P108 具体差异（「§12.4 首条 ⑦ 标签与 ADR-050 ⑤ 类不一致」）✓。
- ADR-055（`ADR_REGISTER.md:66` / `_EN.md:67`）：CN「连续 5 片触及额度边界：用满或例外 / 停报」与 EN「five consecutive slices hit the quota boundary: full use or exception / stop」逐句等价 ✓；ADR max 54→55 ✓。
- 台账（`REMAINING_SLICES.md:3298` / `_EN.md:3285`）：状态行「🔄 起跑（2026-12-19 停点 1 已裁定五项全采；v1.98 / ADR-055 已落地；完成记录待 ⑧b）」；起跑登记行「停点 1 已由用户 2026-12-19 裁定（五项全采）」CN/EN 对称 ✓。
- 门禁读数：G1-b（头部 v1.98/2026-12-19 = §0.3 最新行，双文已核）+ G3(a)（修订记录：六形状全等）+ G6-4/G6-5（0 hits / 0 未解析引用）✓；step0 基线读数 `TOTAL_FAIL=0` 且 G4b 基线 PASS ✓；`05-gates/` 改后原始读数尚未归档（见 I-2）。

**⑥ 新问题扫描 — 无 Medium+ 新增**
- 未发现语义漂移、双语不一致、结构缺陷或与停点 1 裁定冲突；§12.4 仍为加法式，历史行（OB-82 等）未被改写。

## 二、发现清单

**Critical 0 / High 0 / Medium 0 / Low 0 / Info 3（非阻断）**

| 级别 | 位置 | 发现 | 建议 |
|---|---|---|---|
| Info | `freedom-list.md` F-9（证据包 + tmp 两份） | 停点 1 e 已裁定「盲审抽 1、⑦ 前、不附清单、另计 +1、常规档 Codex」，§12.4 也归于该裁定，但 F-9 的 `Approved by` 仍为 `start-up determination`（F-3/F-4 已改、F-9 未改）。F-9 Reason 内容与裁定一致，仅批准来源单元格口径残留。 | ⑧a/⑧b 定稿时把 F-9 批准来源补标为「start-up determination + stop point 1 ruling (2026-12-19)」或加注；不影响门禁。 |
| Info | 证据包（`05-gates/` 尚无） | G4b 改后原始 PASS 读数仍未归档；修订记录未列 G4b 行；现状 = step0 基线 G4b PASS + `cjk-newwords.txt` 零新增词条 + 改写规避（F-12）的静态依据。 | 与 r1「Recorded」处置一致：⑧a/⑨ 归档 `05-gates/` 时补 G4b 原始读数并入 MANIFEST/SHA256SUMS。 |
| Info | 证据包 MANIFEST/SHA256SUMS | 只读条件下无法独立复算哈希与字节数；MANIFEST 2154 字节与当前内容粗核相符、两索引 22/22 条目对应。 | ⑧a 复算确认同轮刷新即可；与 ③ 口径一致。 |

## 三、结论行

`RE-PREVIEW: PASS`

## 四、总评

r1 的 M-1（触及面断言）、L-1（ADR-055 措辞）、L-2（C.0bj 交付物行）、L-3（台账停点状态）及全部 Info 整改均已按要求落盘，CN/EN 对称，未引入新 Medium+，与停点 1 裁定（`02-stop1-ruling.md`）无冲突。残留 3 项均为 Info 级且已有既定处置路径（⑧a/⑧b/⑨ 归档），不阻断进入后续环节。本次复审只读、零改动、未执行命令。
