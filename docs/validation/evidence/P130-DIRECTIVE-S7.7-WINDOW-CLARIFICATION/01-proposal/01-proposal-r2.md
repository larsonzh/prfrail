# P130 ① 二读回执：停点 1 裁定后最终措辞与一致性核验（`DIRECTIVE-S7.7-WINDOW-CLARIFICATION`，2026-12-19，写盘零改动）

以下全部以磁盘原文为准（已逐处回读）；行号仅定位提示。**本回执不落盘、不代裁、不提交。**

---

## 1. 一致性裁决（裁定 vs 现行准则文本，逐项核验）

| 裁定项 | 核验结果 | 依据（磁盘） |
|---|---|---|
| a2（含判定片自身计数 + 抽定归零） | ✅ 无矛盾，可落地 | §7.7 OB-82 句（CN `DELIVERY_DIRECTIVE.md:906`）仅括号含「只计已收尾的正式切片」；§12.4 字段句（`:1327`）为第二处同形。两处同形经 grep 确认**全准则对仅此 2 处**（CN 906/1327、EN 906/1327），无第三处需同步。基础判据句「每 4 片抽 1 片（从最近 4 片中选触及面最广者）」与 OB-82 句其余分句逐字不动 |
| a-1（P129 裁定抽 = 窗口消费） | ✅ 无矛盾 | 与 ADR-056「本次不作任何一类累计」不冲突：ADR-056 所指的是 §1.7.4 (i) 五类闭集的**例外累计**，a-1 消费的是 **§7.7 抽位**——两条独立口径，注记中显式声明。与 §7.5 盲审行（另计 +1）也不冲突：该行只做盲审的成本计数，不管窗口计数 |
| a-2（必抽不计分子写入口径句） | ✅ 无矛盾 | 与 P128 ⑥ 判定行的既有解读「不计入按比例分子」同向，本次正式成文；§7.7 必抽三触发词、§5.2「盲审触发按 §7.7 判定」句均不动 |
| 「触及面最广者」结构事实声明 | ✅ 可落地 | a2 下抽中对象恒为判定片自身 ⇒ 无比较对象；按裁定只声明、不主张比较、不改判据句（P129 ⑦ 行已有「不主张触及面比较」先例措辞） |
| P119「30 片」历史异常 | ✅ 可落地 | §12.4 ⑤ 行措辞与 §7.7「最近 4 片」不一致为历史事实；按 §11.1 不追改 ⑤ 行，只在口径注记加一句保留说明 + 报告 §7 登记 |
| b 双语守恒 | ✅ | 两处同形句的括号文本 CN 侧逐字相同、EN 侧逐字相同；全部新增行 CN/EN 逐句同位；形状预算见 §6 |
| c 波及面 | ✅ | 只触 `DELIVERY_DIRECTIVE{,_EN}`、`ADR_REGISTER{,_EN}`、新报告对、证据包、`REMAINING_SLICES{,_EN}`；`tools/gates/**` ① 一读已实测无判据引用 §7.7 计数句（执行期 ③/⑥ 再核）；SECURITY 信任边界零触碰，触碰即停报（停止条件保持） |
| d 环境 | ✅ | Windows 本机、无 VM/代理、探针 0、无提升腿——与 ① 一读结论一致，无新增动作 |
| e 试点与模型 | ✅ | 非试点、无顺延（登记位 33 不变）；⑦ `GPT-5.3-Codex (copilot)` 常规档 1+4 = §7.5 v1.98 治理片行的**首个适用片**；盲审按 v1.98 字面不抽（三触发词不成立、已收尾非必抽 P119/P122/P128 共 3 片 < 4） |
| ADR-057 | ✅ | ADR max 56→57（今日登记表 56 为准）；ADR-056 不追改 |
| 步骤 0 偏差 | ✅ | 三件未落 tmp 直接落证据包：主控照 seed 副本补落 tmp 并如实登记（G8-a 中态口径），**不计 D**（裁定） |

**结论：裁定可完整实施，无矛盾、无 Medium+ 设计风险、无停止条件命中。** 唯一结构性声明（触及面比较从不生效）已按裁定由口径注记承载，不构成冲突。

---

## 2. 最终逐处措辞（CN / EN，精确到句）

### 2.0 落点裁定：「被抽片不再计入后续窗口 / 抽定后窗口归零重计」放哪

**放 §12.4 抽查块口径注记（新增 `>` 行），不写入两处同形句。** 理由：
1. 裁定与任务均把两处同形句的改动限定为「仅括号计数对象措辞」，其余逐字不动；
2. 离池/归零语义对历史判定行（尤其 P129 ⑦ 行）有回读解释力，与历史行同居一块并附「历史判定行不追改（§11.1）」从句，避免规范句与历史行并置张力；
3. 规范力由三通道兜住：§12.4 块本就是唯一台账登记位置（块首句）、ADR-057 决策记录、§0.3 v1.99 行。

### 2.1 改点 1+2：两处同形句（仅换括号，CN/EN 各自逐字同形）

**§7.7 OB-82 计数锚点句（CN）** — 现文（磁盘逐字）：
> **窗口自 v1.32 起计**，计数锚点 = 台账「后续批次切片」节的登记顺序（只计已收尾的正式切片）；「已抽」片号与抽样记录逐片登记于 §12.4 表尾的「按比例抽查记录」块（台账登记；报告侧仍按上一条记录）；自 v1.32 窗口的首片起，每片须在启动前判定并在回执中记录理由，无抽查发生时也登记一行，以防锚点漂移。

拟文（CN，仅括号替换，其余逐字）：
> **窗口自 v1.32 起计**，计数锚点 = 台账「后续批次切片」节的登记顺序（计数对象 = 非必抽的正式切片，含判定片自身，v1.99 起；必抽盲审不计入本款分子）；「已抽」片号与抽样记录逐片登记于 §12.4 表尾的「按比例抽查记录」块（台账登记；报告侧仍按上一条记录）；自 v1.32 窗口的首片起，每片须在启动前判定并在回执中记录理由，无抽查发生时也登记一行，以防锚点漂移。

**§12.4 抽查块字段句（CN）** — 现文：
> 窗口自 v1.32 起计；计数锚点 = 台账「后续批次切片」节的登记顺序（只计已收尾的正式切片）；字段 = 片号 / 盲审发现数 / 是否推翻 ⑥ 的 PASS，片号由后续判定片登记。

拟文（CN，括号与新 §7.7 句**逐字相同**）：
> 窗口自 v1.32 起计；计数锚点 = 台账「后续批次切片」节的登记顺序（计数对象 = 非必抽的正式切片，含判定片自身，v1.99 起；必抽盲审不计入本款分子）；字段 = 片号 / 盲审发现数 / 是否推翻 ⑥ 的 PASS，片号由后续判定片登记。

**EN 同形句** — 现文（§7.7 EN）：
> **the window starts at v1.32**, with the counting anchor = the registration order of the "later batch slices" section of the ledger (only closed formal slices count); the "sampled" slice ids and the sampling record are registered slice by slice in the "proportional spot-check record" block at the end of §12.4 (ledger registration; the report side still records per the bullet above); from the first slice of the v1.32 window on, each slice must decide before start and record the reason in its receipt, and a row is registered even when no spot-check occurs, to keep the anchor from drifting.

拟文（EN，仅括号替换）：
> **the window starts at v1.32**, with the counting anchor = the registration order of the "later batch slices" section of the ledger (the counted objects = non-mandatory formal slices, including the deciding slice itself, from v1.99; mandatory blind reviews do not count toward this item's numerator); the "sampled" slice ids and the sampling record are registered slice by slice in the "proportional spot-check record" block at the end of §12.4 (ledger registration; the report side still records per the bullet above); from the first slice of the v1.32 window on, each slice must decide before start and record the reason in its receipt, and a row is registered even when no spot-check occurs, to keep the anchor from drifting.

**EN 字段句** — 现文：
> The window starts at v1.32; the counting anchor = the registration order of the "later batch slices" section of the ledger (only closed formal slices count); the fields = slice number / number of blind-review findings / whether ⑥'s PASS was overturned, with the slice id registered by the later deciding slice.

拟文（EN，括号与新 §7.7 EN 句**逐字相同**）：
> The window starts at v1.32; the counting anchor = the registration order of the "later batch slices" section of the ledger (the counted objects = non-mandatory formal slices, including the deciding slice itself, from v1.99; mandatory blind reviews do not count toward this item's numerator); the fields = slice number / number of blind-review findings / whether ⑥'s PASS was overturned, with the slice id registered by the later deciding slice.

### 2.2 改点 3：§12.4 抽查块新增口径注记（紧接字段句之后、清账登记行之前，4 条 `>` 行）

**CN**：
> **口径注记（v1.99，P130）**：上句与 §7.7 计数锚点句的计数对象口径自 v1.99 起统一——非必抽正式切片**含判定片自身**、必抽盲审**不计入**本款分子；**被抽片不再计入后续窗口，抽定后窗口归零重计**（含用户裁定抽）；**触及面比较**仅在候选含已收尾切片时进行，抽中落在判定片自身时不主张比较。
> **a-1 归类（P129）**：P129 的用户裁定抽（ADR-056）**视为窗口消费**——消耗的是 §7.7 抽位、不是 §1.7.4 例外序列 ⇒ P130 为新窗首片；与 ADR-056「本次不作任何一类累计」不冲突（§1.7.4 例外累计与 §7.7 抽位是两条独立口径）。
> **P119 保留说明**：历史判定行 ⑤ 的「最近已收尾 30 片」措辞与 §7.7「最近 4 片」不一致，按 §11.1 不追改，本注记仅如实保留。
> **ADR-056 归类注记**：P129 的一次盲审为用户停点 1 e 同轮裁定**主动抽取**（未证实 §7.7 豁免、不属必抽、不属本款抽中、不作本款任何一类累计、不得作为先例）；ADR-056 与 §12.4 本块历史判定行 ⑤⑥⑦ 均不追改（§11.1）。

**EN**：
> **Caliber note (v1.99, P130)**: from v1.99 the counted-object caliber of the sentence above and of the §7.7 counting-anchor sentence is unified - non-mandatory formal slices **including the deciding slice itself**, mandatory blind reviews **not counted** toward this item's numerator; **a sampled slice is no longer counted toward later windows, and the window restarts from zero after a draw** (user-ruled draws included); a **reach comparison** is performed only when the candidates include closed slices, and no comparison is asserted when the draw lands on the deciding slice itself.
> **a-1 classification (P129)**: P129's user-ruled draw (ADR-056) **counts as window consumption** - what is consumed is the §7.7 draw slot, not the §1.7.4 exception sequence ⇒ P130 is the new window's first slice; this does not conflict with ADR-056's "not accumulated into any class" (the §1.7.4 exception accumulation and the §7.7 draw slot are two separate calibers).
> **P119 preservation**: the "latest 30 closed slices" wording of historical judgement row ⑤ differs from §7.7's "most recent 4 slices"; per §11.1 it is not rewritten, and this note only preserves it truthfully.
> **ADR-056 classification note**: the single P129 blind review was **proactively drawn** by the user's stop-1 e same-turn ruling (a §7.7 waiver not evidenced, not mandatory, not a draw under this item, not accumulated into any class of this item, never a precedent); ADR-056 and the historical judgement rows ⑤⑥⑦ of this §12.4 block are not retroactively rewritten (§11.1).

### 2.3 改点 4：§12.4 抽查块新增 ⑧ P130 判定行（⑦ 行之后，同类额度块之前）

**CN**：
> ⑧ P130 判定（2026-12-19）：不抽——必抽三触发词（所有权 / 停机 / 身份）不成立；按 v1.98 字面，已收尾非必抽切片为 P119（不抽）/ P122（不抽）/ P128（不抽）共 3 片、未满 4 片（P129 已抽、不参与候选）⇒ 不抽；停点 1 a-1 裁定：P129 的裁定抽视为窗口消费 ⇒ v1.99 统一口径下 P130 为新窗首片、不抽；统一口径自 v1.99 生效，本片按修订前字面执行。理由随本片报告 §7 记录。

**EN**：
> ⑧ P130 judgement (2026-12-19): not drawn - the three mandatory triggers (ownership / shutdown / identity) do not hold; under the v1.98 wording the closed non-mandatory slices are P119 (not drawn) / P122 (not drawn) / P128 (not drawn), 3 in total, below 4 (P129 already drawn, not a candidate) ⇒ not drawn; stop-1 a-1 ruling: P129's ruled draw counts as window consumption ⇒ under the v1.99 unified caliber P130 is the new window's first slice and is not drawn; the unified caliber applies from v1.99, and this slice follows the pre-revision wording. The reason is recorded in this slice's report §7.

---

## 3. ADR-057 草案（CN / EN，体例 ADR-052/ADR-055；ADR-056 不动）

**CN（插入 ADR-056 行之后）**：

| ADR-057 | **P130 §7.7 按比例抽查窗口计数口径统一（用户 2026-12-19 停点 1 五项全采）**：决策 = ① 计数对象口径 = **a2**：非必抽正式切片**含判定片自身**、必抽盲审**不计入**分子、**被抽片不再计入后续窗口、抽定后窗口归零重计**（自 v1.99 起）；② 子项 **a-1**：P129 的用户裁定抽（ADR-056）**视为窗口消费**——消耗的是 §7.7 抽位、非 §1.7.4 例外序列 ⇒ P130 为新窗首片；③ 子项 **a-2**：必抽盲审不计入分子写入口径句；④ 触及面比较声明：仅候选含已收尾切片时比较，抽中落在判定片自身时不主张比较；⑤ P119「最近已收尾 30 片」历史异常：报告登记 + §12.4 抽查块口径注记加保留说明（§11.1 不追改该判定行）；⑥ 两处同形句（§7.7 OB-82 句 / §12.4 字段句）只改括号内容、其余逐字守恒 | 不选 a1（保持「只计已收尾」字面——前向死结：窗口内第 4 个已收尾非必抽片出现时，抽中对象必为已过 ⑦ 的历史片，补抽不可行，ADR-056 已录）；不选 a3（混合口径——「从已收尾中选触及面最广者」子句结构性不可执行，死结同 a1） | **已裁（用户直接裁定，属决策记录）**。四要素：裁决人 = 用户；日期 = 2026-12-19；理由 = 统一 §7.7 按比例抽查窗口计数锚点口径，消除 P128 注记「含在飞计数」与 §7.7 字面「只计已收尾」的漂移；依据 = 用户 2026-12-19 停点 1 裁定消息原文（a 项全采）。**性质**：决策记录（同 ADR-052 / ADR-055），非临时授权例外（§1.7.4 五要素不适用）；**硬边界**：不改 §7.7 判据句「每 4 片抽 1 片（从最近 4 片中选触及面最广者）」，不改 ADR-056 与 §12.4 抽查块历史判定行 ⑤⑥⑦（§11.1），不新增判据，不出白名单结论，零门表 / CONTRACTS / schemas / fixtures（157）/ `tools/gates/**` / 生产代码；ADR max 56→57。**回退**：后续证据若推翻本口径，另立 ADR。 |

**EN（插入 ADR-056 行之后）**：

| ADR-057 | **P130 §7.7 proportional spot-check window counting-caliber unification (user stop-1 five-candidate adoption of 2026-12-19)**: decision = ① the counted-object caliber = **a2**: non-mandatory formal slices **including the deciding slice itself**, mandatory blind reviews **not counted** toward the numerator, **a sampled slice no longer counts toward later windows and the window restarts from zero after a draw** (from v1.99); ② sub-item **a-1**: P129's user-ruled draw (ADR-056) **counts as window consumption** - what is consumed is the §7.7 draw slot, not the §1.7.4 exception sequence ⇒ P130 is the new window's first slice; ③ sub-item **a-2**: mandatory blind reviews not counted toward the numerator is written into the caliber sentence; ④ reach-comparison declaration: comparison only when the candidates include closed slices; no comparison asserted when the draw lands on the deciding slice itself; ⑤ the P119 "latest 30 closed slices" historical anomaly: recorded in the report + a preservation sentence added to the §12.4 spot-check block caliber note (§11.1 does not rewrite that judgement row); ⑥ the two same-wording sentences (§7.7 OB-82 sentence / §12.4 field sentence) change only the parenthetical and are otherwise conserved verbatim | Not chosen: a1 (keep the literal "only closed slices" wording - a forward deadlock: when the 4th closed non-mandatory slice of a window appears, the draw target is necessarily a historical slice that already passed ⑦, and a retroactive draw is infeasible, as ADR-056 records); a3 (mixed caliber - the "choose the broadest-reach among closed slices" sub-clause is structurally infeasible; same deadlock as a1) | **Ruled (direct user ruling, a decision record)**. Four elements: arbiter = user; date = 2026-12-19; reason = to unify the §7.7 proportional spot-check window's counting-anchor caliber and remove the drift between the P128 note's in-flight counting and the §7.7 literal closed-slices-only wording; basis = the user 2026-12-19 stop-1 ruling message (item a adopted in full). **Nature**: decision record (same as ADR-052 / ADR-055), not a temporary-authorization exception (§1.7.4 five elements do not apply); **hard bounds**: the §7.7 judgement sentence "1 slice out of every 4 (choose the one with the broadest reach among the most recent 4)" is unchanged, ADR-056 and the historical judgement rows ⑤⑥⑦ of the §12.4 spot-check block are not rewritten (§11.1), no new criterion, no whitelist conclusion, zero gate table / CONTRACTS / schemas / fixtures (157) / `tools/gates/**` / production code; ADR max 56→57. **Rollback**: if later evidence overturns this caliber, register another ADR. |

---

## 4. 版本包 / §0.3 / C.0bk

### 4.1 头部版本行（仅版本号，日期不变）

- CN：`版本：v1.98。日期：2026-12-19。状态：**CN 正文冻结**（ `_EN` 镜像见 \`docs/DELIVERY_DIRECTIVE_EN.md\`）。` → `版本：v1.99。日期：2026-12-19。状态：…（其余逐字不动）`
- EN：`Version: v1.98. Date: 2026-12-19. Status: **CN body frozen** …` → `Version: v1.99. Date: 2026-12-19. …（其余逐字不动）`

### 4.2 §0.3 新增 v1.99 行（四列，插于 v1.98 行之后）

**CN**：

| v1.99 | 2026-12-19 | **切片 P130 \`DIRECTIVE-S7.7-WINDOW-CLARIFICATION\` 落地（治理片 \`[SLICE]\`；docs-only；用户 2026-12-19 点名起跑，停点 1 五项全采）**：① §7.7 OB-82 计数锚点句与 §12.4 抽查块字段句的计数对象口径统一（两处同形、CN/EN 对称：非必抽正式切片含判定片自身、必抽盲审不计入分子，自 v1.99 起）；② §12.4 抽查块新增口径注记（被抽片不再计入后续窗口、抽定后窗口归零重计；触及面比较声明；a-1 的 P129 窗口消费归类；P119「30 片」历史异常保留说明；ADR-056 归类注记）与 ⑧ P130 判定行（不抽）；③ 新增 ADR-057（决策记录，ADR max 56→57）；④ 附录 C 增 C.0bk。**不改 §2.2 / §2.4 / §5.2 矩阵 / §7.5 数值 / §6.3 判据本体；零门表 / CONTRACTS / schemas / fixtures（157）/ \`tools/gates/**\` / DEV_PLAN / 生产代码；SELFTEST 849/849 不变；不出白名单结论。** | \`P130 DIRECTIVE-S7.7-WINDOW-CLARIFICATION\`（本片） |

**EN**：

| v1.99 | 2026-12-19 | **Slice P130 \`DIRECTIVE-S7.7-WINDOW-CLARIFICATION\` landed (governance \`[SLICE]\`; docs-only; named by the user on 2026-12-19, stop-1 five-candidate adoption)**: ① the §7.7 OB-82 counting-anchor sentence and the §12.4 spot-check block field sentence unify the counted-object caliber (two same-wording spots, CN/EN symmetric: non-mandatory formal slices including the deciding slice itself, mandatory blind reviews not counted toward the numerator, from v1.99); ② the §12.4 spot-check block gains a caliber note (a sampled slice no longer counts toward later windows and the window restarts from zero after a draw; the reach-comparison declaration; the a-1 P129 window-consumption classification; the P119 "30 slices" historical-anomaly preservation sentence; the ADR-056 classification note) and a ⑧ P130 judgement row (not drawn); ③ ADR-057 is added (decision record, ADR max 56→57); ④ appendix C gains C.0bk. **No change to §2.2 / §2.4 / §5.2 matrix / §7.5 values / §6.3 criterion body; zero gate table / CONTRACTS / schemas / fixtures (157) / \`tools/gates/**\` / DEV_PLAN / production code; SELFTEST 849/849 unchanged; no whitelist conclusion.** | \`P130 DIRECTIVE-S7.7-WINDOW-CLARIFICATION\` (this slice) |

### 4.3 附录 C.0bk（指针块；表结构逐行同 C.0bj：标题 + 留痕引文 + 2 列表 + 9 行；C.0bj 与 `### C.1` 之间插入）

**CN**：

### C.0bk P130 DIRECTIVE-S7.7-WINDOW-CLARIFICATION（v1.99）

> **仅为留痕，无正文效力。**

| 项 | 内容 |
|---|---|
| 切片 / 规模 | P130 \`DIRECTIVE-S7.7-WINDOW-CLARIFICATION\`（治理片 \`[SLICE]\`；S-M；docs-only；探针 0） |
| 触发 | v110 快照 §六 候选②（P128 注记口径 vs §7.7 字面计数锚点差异）+ 用户 2026-12-19 点名起跑 + 停点 1 五项全采（2026-12-19） |
| 目标 | 统一 §7.7 按比例抽查窗口计数锚点口径（a2：非必抽正式切片含判定片自身 + 被抽片不再计入后续窗口、抽定后窗口归零重计；a-1：P129 裁定抽视为窗口消费；a-2：必抽盲审不计入分子）；修订 §7.7 OB-82 句与 §12.4 抽查块字段句（两处同形）+ §12.4 口径注记与 ⑧ P130 判定行；升 v1.98→v1.99 MINOR；ADR-057；ADR-056 不追改 |
| 交付物 | 准则对修订 + 报告对 \`docs/validation/p130-directive-s7.7-window-clarification{,_EN}.md\` + 证据包 \`docs/validation/evidence/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/\` + 台账 / ADR 更新 |
| 实证 | 历史判定行 ⑤⑥⑦、P129 报告 §7 与 ADR-056 为唯一真值源；本块不复述读数 |
| 范围 | 只改准则 §7.7 计数锚点句 / §12.4 字段句与口径注记与 ⑧ 判定行 / 版本包 / 附录 C.0bk；零门表 / CONTRACTS / schemas / fixtures（157）/ \`tools/gates/**\` / DEV_PLAN / 生产代码 |
| 审查 | 按该片 ⑩ 回执与报告为准；本块不复述审查读数与模型名单 |
| 版本 | v1.99（头部版本行与 §0.3 最新行一致，G1-b） |
| 附注 | 本块只做指针；口径正文以准则 §7.7 与 §12.4 为准；P119「30 片」历史异常按 §11.1 保留、仅在 §12.4 口径注记加保留说明 |

**EN**：

### C.0bk P130 DIRECTIVE-S7.7-WINDOW-CLARIFICATION (v1.99)

> **Record only; no normative force.**

| Item | Content |
|---|---|
| Slice / tier | P130 \`DIRECTIVE-S7.7-WINDOW-CLARIFICATION\` (governance \`[SLICE]\`; S-M; docs-only; zero probes) |
| Trigger | v110 snapshot §6 candidate ② (the P128 note caliber vs the §7.7 literal counting anchor) + user naming on 2026-12-19 + stop-1 five-candidate adoption (2026-12-19) |
| Goal | unify the §7.7 proportional spot-check window counting-anchor caliber (a2: non-mandatory formal slices including the deciding slice itself + a sampled slice no longer counts toward later windows and the window restarts from zero after a draw; a-1: P129's ruled draw counts as window consumption; a-2: mandatory blind reviews not counted toward the numerator); revise the §7.7 OB-82 sentence and the §12.4 spot-check block field sentence (two same-wording spots) + the §12.4 caliber note and the ⑧ P130 judgement row; v1.98→v1.99 MINOR; ADR-057; ADR-056 not rewritten |
| Deliverables | directive pair revision + report pair \`docs/validation/p130-directive-s7.7-window-clarification{,_EN}.md\` + evidence pack \`docs/validation/evidence/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/\` + ledger / ADR updates |
| Evidence | the historical judgement rows ⑤⑥⑦, the P129 report §7 and ADR-056 are the single source of truth; this block does not restate the readings |
| Scope | only directive §7.7 counting-anchor sentence / §12.4 field sentence and caliber note and ⑧ judgement row / version package / appendix C.0bk; zero gate table / CONTRACTS / schemas / fixtures (157) / \`tools/gates/**\` / DEV_PLAN / production code |
| Review | per that slice's ⑩ receipt and report; this block does not restate review readings or the model list |
| Version | v1.99 (the header version line agrees with the latest §0.3 row, G1-b) |
| Note | this block is a pointer only; the caliber text lives in directive §7.7 and §12.4; the P119 "30 slices" historical anomaly is kept per §11.1 with a preservation sentence only in the §12.4 caliber note |

---

## 5. R-list（报告 §3 用：每项 = 落点 + numstat 期望）

| R 号 | 落点（CN + EN 成对） | numstat 期望（每侧） | 备注 |
|---|---|---|---|
| R-1 | `DELIVERY_DIRECTIVE` 头部版本行 v1.98→v1.99（日期不变） | `+1/-1` | 版本令牌唯一改动 |
| R-2 | §0.3 新增 v1.99 行（v1.98 行后） | `+1/-0` | 四列；变更格内不含未转义 `\|` |
| R-3 | §7.7 OB-82 句括号替换 | `+1/-1` | 仅括号；其余逐字不动 |
| R-4 | §12.4 抽查块字段句括号替换 | `+1/-1` | 括号文本与 R-3 **逐字相同**（CN 侧对 CN、EN 侧对 EN） |
| R-5 | §12.4 口径注记 4 条 `>` 行（字段句后、清账登记行前） | `+4/-0` | 承载 a2 离池/归零、a-1、P119 保留、ADR-056 归类、触及面声明 |
| R-6 | §12.4 ⑧ P130 判定行（⑦ 行后） | `+1/-0` | 不抽；两口径（v1.98 字面 + v1.99 a-1）结论一致 |
| R-7 | 附录 C.0bk（C.0bj 后、`### C.1` 前） | `+15/-0` | 结构逐行同 C.0bj（标题 + 引文 + 2 列表头/分隔 + 9 行） |
| R-8 | `ADR_REGISTER` ADR-057 行（ADR-056 后） | `+1/-0` | ADR max 56→57；ADR-056 零改动 |
| R-9 | 报告对 `docs/validation/p130-directive-s7.7-window-clarification{,_EN}.md`（新增） | `+N/-0`，双侧 N 相等 | 含 sixstage 围栏、派单表五列、⑧a 四条、A-NN、§7 盲审理由 |
| R-10 | 证据包 `docs/validation/evidence/P130-…/`（新增；G8 作用域） | 新增文件 | 含步骤 0 偏差补落三件至 tmp + 如实登记（不计 D） |
| R-11 | `docs/t027/REMAINING_SLICES{,_EN}.md` P130 段状态/完成记录（⑩ 回填） | 对称 | 治理片不写 DEV_PLAN（§13.3.9） |
| R-12 | 零改动证言项（只验证不编辑） | — | CONTRACTS / 门表 s1-exit / schemas+fixtures（157）/ `tools/gates/**` / DEV_PLAN / SECURITY / P124–P129 报告与证据 / CHECKLIST_v110 / sessbridge / §2.2、§2.4、§5.2、§7.5、§6.3 正文 |

**`DELIVERY_DIRECTIVE` 对合计期望 numstat = `+24/-3`（CN 与 EN 必须相等，G3(a) 判定输入）。**

---

## 6. 机械预检注记（G1-b / G1-a / G3(a)+G3(a.2) / G4a / G4b / G6-4 / G6-5 / G6-6 / G7-b·f·g / G8-a·b）

- **G1-b**：头部 v1.99 = §0.3 最新行 v1.99、日期同 2026-12-19。✅（预案内一致，落盘后跑 `gate.js` 终判）
- **G1-a**：新增表行——§0.3 行四列、ADR-057 行四列、C.0bk 两列；所有单元格文本**不含裸 `\|`、无 `\|\|` 空格**（草案已逐格扫描；分隔一律用 `/`、`；`）。✅
- **G3(a)**：每对文件 numstat 对称——`DELIVERY_DIRECTIVE` 对 `+24/-3` 相等、`ADR_REGISTER` 对 `+1/-0` 相等、报告对新增行数相等（构造保证）、`REMAINING_SLICES` 对称。✅（执行期以 `--check=g3` 实读为准）
- **G3(a.2) 六形状**：加粗标记数——口径注记 CN/EN 各 10 段、⑧ 行 0、§0.3 行各 2 段、C.0bk 各 1 段；反引号——§0.3 行各 6、C.0bk 各 4（`[SLICE]`+`tools/gates/**` 各 2×2？**已复核：C.0bk 每侧 6 个反引号**（`DIRECTIVE-S7.7-WINDOW-CLARIFICATION`、`[SLICE]`、两个路径串）——CN/EN 同数同构；ADR 行 0；标题——仅新增 1 个 `###` 级标题（C.0bk），两侧同位；空行——C.0bk 2 处，两侧同位；管道——两侧逐行同数。✅（执行期 `--check=g3` 六形状实读终判）
- **G4a**：全部编辑文件为 `.md` ⇒ UTF-8 **with BOM + LF**（编辑工具写盘时保持既有 BOM+LF，落盘后逐文件 `bom=1` 复核）。✅
- **G4b**：拟插 CN 文本逐字盘点——「计数对象 / 判定片自身 / 分子 / 归零重计 / 被抽片 / 触及面 / 窗口消费 / 保留说明 / 主动抽取 / 新窗首片 / 抽位」各字（含 抽/位/离/池）均为语料既有字符，**未识别新 CJK 字符**；执行期仍跑 `gate.js --check=g4b`，差集非空 ⇒ 改写规避或停报，**绝不扩 `tools/gates/cjk-newwords.txt`**（白名单零改动）。✅
- **G6-4（数字 + 行规避）**：拟插文本已扫——无任何「NN 行」字面；数字后只跟「片 / 起 / 项 / 例」等（「共 3 片、未满 4 片」「30 片」「v1.99 起」均系既有先例形态）；历史判定行引用改为「历史判定行 ⑤」与「历史判定行 ⑤⑥⑦」形态（数字置「行」之后），规避「数字+行」疑义。✅
- **G6-5**：新增文本引用的节号——§7.7 / §12.4 / §11.1 / §1.7.4 / §0.3 / §2.2 / §2.4 / §5.2 / §6.3 / §7.5 / 附录 C.0bk 均存在；C.0bk 落在 G6-5 区域端点（`### C.0` 至 `### C.1`）内。✅
- **G6-6**：ADR-057 首状态词 =「**已裁（用户直接裁定，属决策记录）**」，与 ADR-052/055 已绿先例逐字同款；口径注记与 ⑧ 行为 `>` 记录行、无状态词字段。✅
- **G7-b / G7-f / G7-g**：报告对路径全部在 `artifacts` 围栏内可解析；⑥ 结论入 `sixstage` 围栏（新增报告无历史豁免）；派单表五列逐字机械读取（附 stdout 原文）。执行期义务，预案内。✅
- **G8-a / G8-b**：证据包 `MANIFEST.md` + `SHA256SUMS.txt` 同轮；步骤 0 三件偏差按「中态口径」如实登记（已落证据包、补落 tmp、不虚报、不计 D）。✅

---

## 7. 残余风险与开放问题（无停止条件命中）

1. **P129 ⑦ 历史行保留旧口径措辞（低）**：⑦ 行仍写「窗口内已收尾非必抽切片为 … 共 3 片、未满 4 片」；a-1 归零后新口径下 P129 本应计为第 4 片（规则命中）。按 §11.1 不追改，由口径注记 a-1 行承担回读解释，报告 §7 如实登记该张力。**不构成停止条件**（裁定已固定该处理）。
2. **「触及面最广者」子句静默失效（低）**：a2 下抽中恒为判定片自身、无比较对象——按裁定由注记声明「不主张比较」，判据句不动。属已裁结构事实，非缺陷。
3. **G4b/G6-4 措辞触雷（低）**：预案已逐字预检；执行期任一差集/判红 ⇒ 改写规避或停报，白名单零改动（停止条件保持）。
4. **ADR max 计数时点（低）**：ADR-057 行写「56→57」以落盘时登记表实读为准；若同轮他片并发登记 ADR，须按实际 max 调整并如实注明。
5. **EN 侧「抽位 = draw slot」术语对等（信息级）**：镜像为逐句对等翻译，CN 为权威（§11.1）；无实质风险。
6. **开放问题**：无。裁定已覆盖 ① 一读的全部三个疑点（① 归零口径 → a-1；② 离池语义缺正文 → 口径注记；③ P119「30 片」 → 保留说明 + 报告登记）。

**停止条件（执行期任一命中即停报）**：`tools/gates/**` 出现引用 §7.7 计数句的判据；SECURITY 信任边界措辞被牵动；新 CJK 字差集非空且无法改写；⑤⑥⑦ 报 Medium+ 且重跑未清零；R 达 2；临时件 D 达 3；⑦ 额度用尽仍余 Medium。

—— ① 二读完毕：裁定可实施，最终措辞如上，待 ③/⑤/⑥/⑦ 按流水线推进。
