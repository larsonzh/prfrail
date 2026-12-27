# P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` · ① 修订方案书 r1（§7.5 额度分层第二次修订）

- 切片：P144 · 治理片 docs-only · 规模 M · 中高风险（触准则规则语义：§7.5 额度数值与修订触发段）· 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交
- 角色：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（本稿 = 第 1 读；1+1 中第 2 读保留给停点 1 裁定后的整改复核）
- 日期：2026-12-27 · 环境：Windows 本机 · 探针 0
- **全文口径**：本稿所有准则条文以 `docs/DELIVERY_DIRECTIVE{,_EN}.md` 磁盘原文为准，行号仅作定位提示；本稿只读引用，不修改任何文件（正文由主控落盘）。
- **代裁边界声明**：本稿呈列候选 + 推荐 + 风险标注；**采纳权在用户**（§1.7.5 停点代裁禁令）。任何自动回复不构成裁定。

---

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 修订对象 | §7.5「⑦ · M 档」表行（1+2 → 1+4，含第 3/4 次复审收窄口径）+ §7.5 修订依据段 v1.100 校准句 + 修订触发段第二例触发链闭环句 + §12.4 同类额度例外处置块挂账销项条目 + §12.4 按比例抽查记录块 P144 判定行（不抽）+ 附录 C.0bl + 头部版本行/§0.3 变更日志行 v1.100 + ADR-070 |
| 推荐方案 | **候选 A：M 档行 1+2 → 1+4**（第 3 次复审只核上一轮 Medium+ 闭合路径、第 4 次复审只核第 3 次复审 Medium+ 的闭合路径；适用前提与 L 档行 v1.98 口径同构）。理由：新窗口 4 例全部为 M 档中高风险实现片在 1+2 用尽后的「残余 Medium+ 闭合路径」收窄复审，与 P129（v1.98）「额度外收窄复审并入额度」先例同型；拆行与 P129 停点 1「不选拆行」裁定理由冲突；不改数值与触发段「不得再以临时授权处置」的张力最大 |
| 风险等级 | **中高**（规则数值语义变更；M 档为主力档；升额不保证收敛——P133 r5 后仍余残余、P134 r5 后靠 fix8+③⑤ 复核闭合）；升额的使用纪律靠收窄口径与「超出仍升级」表后句约束 |
| 版本号方案 | **v1.99 → v1.100（MINOR）**；§0.2 定义核对：MINOR = 规则增补（本片无角色集/流水线结构变更 ⇒ 不满足 MAJOR）；G1-b 判据实现正则 `v(\d+\.\d+)` 支持三位 MINOR（`tools/gates/lib/criteria/g1b.js:29/38`，源码已核实）⇒ v1.100 机械可行；备选 v2.0 不推荐（§0.2 裁决注记「自 v2.0 起严格执行 MAJOR/MINOR 定义」，本片按定义非 MAJOR） |
| 窗口与销项 | §1.7.4 (ii) 窗口自 v1.100 整条归零重计（P144 为修订后首片）；§12.4 挂账块 P133 r4/r5（ADR-060）+ P134 r4/r5（OB-165/OB-166）四条销项（条目按 §11.1 保留、不再计数） |
| ⑦ 额度 | 预设 = Sol Max 1 终审 + 2 复审 + Neon Extra High 交叉 1——**低于治理片行 1+4 字面 2 轮**，系用户 2026-12-27 裁定（预算背景 = 本月 Copilot Max 已用 99%），如实标注、不得作先例；用户可同轮另裁 1+4（详见 §11） |
| 盲审 | 按 §7.7 步骤 0 判定 = **不抽**（三触发词不成立；P135–P143 必抽不计入分子；P144 为窗口第 1 片 < 4） |
| 边界 | 零门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）/ `tools/gates/**` 判据本体 / 生产代码 `internal/**` 改动；SELFTEST 849/849 不变；准则升版仅限 §7.5 相关条款 + 配套注记（越界停报） |

---

## 2 判据与口径

### 2.1 §7.5 现状逐项（磁盘原文，`docs/DELIVERY_DIRECTIVE.md` §7.5）

| 表行 | 现值 | 备注（原文要点） |
|---|---|---|
| 架构师 | ≤ 1 | 复杂/高风险切片 |
| 预审员 | ≤ 1（整改后复审 +1） | 不含 ⑦ 盲审叠加 |
| ⑥ MAI | ≤ 3（有效调用） | 见 §7.2 |
| ⑦ · S 档 / 文档型 | 1（终审）+ 1（复审） | 盲审另计 +1、启动前判定并记录 |
| ⑦ · M 档 | **1（终审）+ 2（复审）** | v1.35 起：第 2 次复审须收窄输入 |
| ⑦ · L 档 / 治理片 / 高风险 | 1（终审）+ 4（复审） | v1.35 起第 3 次复审只核上一轮 Medium+ 闭合路径；v1.98 起第 4 次复审只核第 3 次复审 Medium+ 闭合路径 |
| 盲审（§7.7） | 另计 +1 | 不占上面三行次数 |

- 表后句：超出上限 ⇒ 升级到用户裁决。
- 修订依据段：v1.35（ADR-025 依据）+ **v1.98 校准（P129，P97–P128 实证收敛轮次）**：L/治理/高风险行 1+3 → 1+4。
- 修订触发段（v1.96）：同类例外达 §1.7.4 ⑤ 阈值（第 3 例）⇒ 不得再以临时授权处置、必须立项修订 §7.5；修订片 §1.2「目标」必须写明修订对象 + 可机械核验的验收断言；尾句 = 首例触发链（OB-157）已由 P129（v1.98）落地、窗口自 v1.98 归零重计、P124/P126/P127/P128 四条销项。
- 分档判定规则（v1.35）：同时命中多行取复审次数最多的一行；`M-L` 视同 M 档；「治理片」= 修订本准则或 `tools/gates/**` 判据的切片。

### 2.2 §1.7.4 口径（临时授权五要素 + 判定要素）

- **五要素**：① 用户同轮；② 独立留痕（OB/ADR + 四要素）；③ 性质如实标注；④ 不得作为先例；⑤ **第三次授权走切片（v1.35，OB-92 落地）**——同类第 3 次须立项正式修订，不得再以临时授权处置。
- **(i) 同类的定义**：「被突破条款」+「例外类别」两维定类；例外类别五类闭集，其中「审查额度加轮（§7.5 任一角色）」**不按角色拆分**。
- **(ii) 计数锚点与窗口**：唯一真值源 = §12.4 台账 + ADR 登记表登记顺序（同一实例两处登记只计一次）；窗口自被突破条款**最近一次正式修订**（本准则 MINOR 发布）起算，修订落地后**归零重计**，历史实例保留不再计数。

### 2.3 新窗口 4 例逐条表（v1.98 归零后；真值源 = §12.4 挂账块逐行 + ADR-060 + OB-165/166 + P133/P134 报告）

| # | 片号/轮 | 例外形态 | 档/风险 | 载体 | 独立留痕 | 结论行（原文要点） | 同类计数 |
|---|---|---|---|---|---|---|---|
| 1 | P133 r4 | ⑦ Sol Max 1+2 用尽后追加收窄复审（用户 A′，2026-12-21） | M 档中高风险（ACL 安全语义/凭据/机器状态） | `GPT-6.2 Sol (copilot)` Max | ADR-060 | `RE-REVIEW: FINDINGS`（4 Medium + 1 Low；fix12 类级整扫） | 新窗口第 1 例 |
| 2 | P133 r5 | 追加最后一次收窄复审（用户 A″，2026-12-21） | 同上 | 同上 | ADR-060 | `RE-REVIEW: FINDINGS`（r4 五项闭合；3 Medium + 1 Low + 1 新类别残余，路径 B 登记） | 第 2 例 |
| 3 | P134 r4 | ⑦ Sol Max 1+2 用尽后 +1 收窄复审（用户裁定） | M 档中高风险（真实机器状态/崩溃注入/生产解析器面） | `GPT-6.2 Sol (copilot)` Max | OB-165 | `FINAL REVIEW: FINDINGS`（2 High + 2 Medium + 2 Low） | 第 3 例 ⇒ **达 §1.7.4 ⑤ 阈值 ⇒ 触发本片修订义务** |
| 4 | P134 r5 | +1 最后一次收窄复审（用户裁定） | 同上 | 同上 | OB-166 | `FINAL REVIEW: FINDINGS`（r4 六项 CLOSED；新增 2 Medium + 1 Low；fix8 + ③⑤ 复核闭合、⑦ 未再读） | 第 4 例（义务维持挂账） |

**口径要点**：4 例全部是 **M 档** 中高风险实现片的 **⑦ M 档行（1+2）** 突破——P129（v1.98）升的是 L/治理/高风险行，**未覆盖 M 档行**，这正是本片修订的实证缺口。4 例的例外形态均为「1+2 用尽后的残余 Medium+ 闭合路径收窄复审」，与 P129 论证「第 5 读残余 Medium+ 闭合路径读并入额度」的形态同型。

### 2.4 必须如实呈列的口径差异（不代裁）

- v120 快照括注「同类额度例外 5 例」、CHECKLIST_v120 P139 完成记录「第 5 例同类额度例外并入 ADR-065、§7.5 挂账 +1」、ADR-065「第 5 例（前四例 = OB-165 / OB-166 / ADR-063 / ADR-064）」、ADR-064「同类例外计数 +1（P134 r4/r5、P136 r4 之后第 4 例）」——**与挂账块逐行账（4 例）不一致**（P133 r4/r5 被 ADR-065 的「前四例」略去；P136 r4（ADR-063 ⑤）/P137 r4（ADR-064）/P139 r5（ADR-065）宣称的例外未入挂账块）。
- 起跑消息已裁定口径：**以挂账块逐行核对为准 = 4 例**；v120 快照「5 例」为历史照录口径、不追改。
- 推荐处置（供停点 1 裁定）：P144 销项条目内附**记录态注记**（同 P108 归因注记形态）：上述 ADR 宣称不追改、不纳入本销项计数、按 §11.1 保留；**本片不补登、不改数**（越界风险）。若用户裁定补登 P136/P137/P139 条目，另开授权。

---

## 3 修订方向选型（≥3 候选，均不可代裁）

### 候选 A：M 档行 1+2 → 1+4（推荐）

- **规则文本变更点**：§7.5 表 M 档行数值与备注列（加 v1.100 第 3/4 次复审收窄口径）；修订依据段追加 v1.100 校准段；修订触发段尾句追加第二例触发链闭环 + 窗口归零句；§12.4 挂账销项 + 抽查块判定行；附录 C.0bl；版本 v1.100。
- **对后续切片成本与行为的影响**：M 档片第 3/4 次复审转为额度内（不再逐片用户裁定 + §1.7.4 五要素留痕）；第 3/4 读为收窄读（输入小），单读成本与单价不变（Sol Max 同输入实测 ≈ 67.9 credits 级，见 §7.5 四读实测注记）；减轻用户裁定负担、提高无人值守可执行性。
- **与 P129 先例一致性**：**同型最高**——「额度外残余 Medium+ 闭合路径收窄复审并入额度」的同一修订模式，收窄口径照搬 L 档行 v1.98 口径。
- **风险**：中高——规则数值语义变更（属 §1.7.2 升级边界，须停点 1 裁定）；M 档为主力档，名义上限上升可能诱发「越宽越用」（以收窄口径 + 表后句「超出仍升级」约束）；升额不保证收敛（P133 r5 仍 FINDINGS、P134 r5 后无 ⑦ 再读）。
- **可机械核验性**：强——表行数值「1（终审）+ 4（复审）」、变更日志行「1+2 → 1+4」、销项条目点名四条均为字面 grep 断言（见 §5）。

### 候选 A′：M 档行 1+2 → 1+3（折中）

- 仅并入第 3 次复审（只核上一轮 Medium+ 闭合路径），第 4 读维持额度外用户裁定。
- 风险：实证 4 例中两片（P133/P134）均用到 r5，1+3 只能覆盖 r4——第 4 读仍将反复触发逐片裁定；**推荐度低于 A**。

### 候选 B：拆行（「M 档中高风险」单独成行，普通 M 档维持 1+2）

- **规则文本变更点**：§7.5 表新增/拆分行 + 分档判定规则补「M 档高风险」判定口径。
- **影响**：精准覆盖实证（4 例全为 M 档中高风险）；普通 M 档成本不变。
- **与 P129 一致性**：**低**——P129 停点 1 明确「不选拆行（治理片同有满额需求、窗口口径复杂化）」（ADR-055），本片拆行与之冲突，需更强实证与用户直接裁定。
- **风险**：中高——「高风险」判定时点/依据的机械性弱；且现行双轨实证（ADR-068 口径：P124/P131/P141 按高风险行 1+3/1+4、P133/P134/P142 按 M 档行 1+2）说明「同时命中多行取复审次数最多」在实践中未被一致适用，拆行会**固化双轨**而非消解。
- **可机械核验性**：中——新行存在性可 grep，但「高风险」判定口径本身难机械断言。

### 候选 C：不改数值、仅补注（登记型）

- **规则文本变更点**：修订依据段追加 v1.100 注记段（P133/P134 4 例实证 + 裁定维持 1+2 + 口径 = 用尽后残余 Medium+ 按 §7.8.3「用户授权例外」行逐片处置）；修订触发段尾句闭环（本片兑现修订义务、经实证裁定维持数值）；挂账销项 + 附录 C.0bl + ADR-070。
- **影响**：数值不变 ⇒ 后续同类片继续逐片裁定 + 五要素留痕；成本不变。
- **与 P129 一致性**：低（P129 升数值）；但「正式修订 ≠ 必然改值」可成立（触发段义务 = 立项 + 目标含修订对象与验收断言，修订方向由实证与裁定决定；停止条件 ⑦ 明写「裁定不改数值 ⇒ 降为登记型收口并如实申报」）。
- **风险**：低中——与触发段「不得再以临时授权处置」存在张力（维持 1+2 意味着后续第 5 例仍走用户裁定），须停点 1 明示该张力已接受；同类第 5 例将再次触发修订义务。
- **可机械核验性**：中（注记段存在性断言）。

### 候选 D：维持现状零改（仅销项 + 触发段闭环 + 附录 C + ADR）

- 与 C 的区别：连实证注记都不加。
- **风险**：中——4 例实证无任何处置，触发段「正式修订」义务兑现形态最弱；窗口若不归零（无正式修订），第 5 例将再次触发义务；停止条件 ⑦ 允许但降级为登记型收口并如实申报。
- **可机械核验性**：弱（无可核数值变更）。

### 推荐与风险汇总（不代裁）

推荐排序：**A > A′ > C > B > D**。推荐 A 的风险等级 = 中高；采纳权在用户。

---

## 4 修订草案全文 CN/EN（按推荐方案 A；备选要点随附）

### 4.1 §7.5 表「M 档」行（改，逐字拟定）

CN 现文（`docs/DELIVERY_DIRECTIVE.md` §7.5 表）：

```
| ⑦（§5.2 选型矩阵选定）· M 档 | 1（终审）+ 2（复审） | v1.35 起：第 2 次复审须**收窄输入**（只给修复 diff + 前轮发现 + 机械读数），不得重审全文 |
```

CN 改后：

```
| ⑦（§5.2 选型矩阵选定）· M 档 | 1（终审）+ 4（复审） | v1.35 起：第 2 次复审须**收窄输入**（只给修复 diff + 前轮发现 + 机械读数），不得重审全文；v1.100 起：第 3 次复审**只核上一轮 Medium+ 的闭合路径**、第 4 次复审**只核第 3 次复审 Medium+ 的闭合路径**（修复 diff + 前轮发现 + 机械读数），不得重审全文；档位在启动前一次性设定，**不得中途升档** |
```

EN 现文（`docs/DELIVERY_DIRECTIVE_EN.md:862`）：

```
| ⑦ (per §5.2 selection matrix) · M tier | 1 (final review) + 2 (re-reviews) | from v1.35: the second re-review must **narrow its input** (repair diff + prior findings + mechanical readings only) and must not re-review the whole text |
```

EN 改后：

```
| ⑦ (per §5.2 selection matrix) · M tier | 1 (final review) + 4 (re-reviews) | from v1.35: the second re-review must **narrow its input** (repair diff + prior findings + mechanical readings only) and must not re-review the whole text; from v1.100: the third re-review **checks only the closure path of the previous round's Medium+**, and the fourth re-review **checks only the closure path of the third re-review's Medium+** (repair diff + prior findings + mechanical readings), and must not re-review the whole text; the effort tier is set once before launch and **must not be raised mid-flight** |
```

> 备选要点：若裁定 A′（1+3），数值改 `1（终审）+ 3（复审）`、删第 4 次复审子句；若裁定 B（拆行），另拟新行并补分档判定句；若裁定 C/D，本行不动。

### 4.2 修订依据段追加（改；v1.100 校准段，接在 v1.98 校准句后）

CN：

```
**v1.100 校准（P144，依据 v1.98 归零后新窗口 P133 / P134 收敛轮次）**：M 档行由 1+2 升至 1+4——v1.98 归零后新窗口 4 例额度例外（P133 r4 / r5、P134 r4 / r5）全部为 M 档中高风险实现片在 1+2 用尽后的「残余 Medium+ 闭合路径」收窄复审（P133 r4 报 4 Medium + 1 Low、r5 报 3 Medium + 1 Low + 1 新类别残余；P134 r4 报 2 High + 2 Medium + 2 Low、r5 报 2 Medium + 1 Low）；据此把第 3、4 次「残余 Medium+ 闭合路径」收窄读并入额度，第 3 次复审以第 2 次复审仍余 Medium+ 为适用前提、第 4 次复审以第 3 次复审仍余 Medium+ 为适用前提。收窄约束不变（第 3、4 次复审只核前轮 Medium+ 闭合路径）；档位启动前一次性设定、不得中途升档；超出上限仍升级用户裁决。实证明细见附录 C.0bl 与 P144 报告对。
```

EN：

```
**v1.100 recalibration (P144, grounded in the post-v1.98-reset window's P133 / P134 convergence rounds)**: the M tier row is raised from 1+2 to 1+4 — all 4 quota exceptions of the new window after the v1.98 reset (P133 r4 / r5, P134 r4 / r5) are "residual Medium+ closure path" narrow re-reviews of M-tier medium-high-risk implementation slices after exhausting 1+2 (P133 r4 reported 4 Medium + 1 Low, r5 reported 3 Medium + 1 Low + 1 new-category residual; P134 r4 reported 2 High + 2 Medium + 2 Low, r5 reported 2 Medium + 1 Low); on that basis the third and fourth "residual Medium+ closure path" narrow reads are folded into the quota, with the third re-review applicable only when the second still leaves Medium+, and the fourth applicable only when the third still leaves Medium+. The narrowing constraints are unchanged (the third and fourth re-reviews check only the prior round's Medium+ closure path); the effort tier is set once before launch and must not be raised mid-flight; exceeding the cap still escalates to the user. Evidence details are in appendix C.0bl and the P144 report pair.
```

### 4.3 修订触发段尾句追加（改；第二例触发链闭环，接在现尾句后）

CN：

```
**第二例触发链** = v1.98 归零后新窗口 4 例（P133 r4 / r5 = 第 1 / 2 例（ADR-060）、P134 r4 / r5 = 第 3 / 4 例（OB-165 / OB-166）），已由 P144（v1.100）正式修订落地；§1.7.4 (ii) 窗口自 v1.100 整条归零重计（P144 为修订后首片；「被突破条款」按 §7.5 整条计，含 M 档行与 ⑦ 行的额度例外，§2.2 / §2.4 白名单不因本片改变）；§12.4「同类额度例外处置记录」块内 P133 r4 / r5 与 P134 r4 / r5 四条挂账条目随之销项（条目按 §11.1 保留、不再计数）。
```

EN：

```
**Second trigger chain** = the 4 cases of the new window after the v1.98 reset (P133 r4 / r5 = cases 1 / 2 (ADR-060), P134 r4 / r5 = cases 3 / 4 (OB-165 / OB-166)), formally revised and landed by P144 (v1.100); the §1.7.4 (ii) window restarts in full from v1.100 (P144 is the first slice after the revision; the "breached clause" is counted as §7.5 as a whole, covering the quota exceptions of the M tier row and the ⑦ rows; the §2.2 / §2.4 whitelist is unchanged by this slice); the four charge-account entries P133 r4 / r5 and P134 r4 / r5 in the §12.4 "same-class quota-exception disposition record" block are thereby written off (entries are retained per §11.1 and no longer counted).
```

### 4.4 §12.4 同类额度例外处置记录块：销项条目（新增；P133/P134 既有条目保留不删）

CN：

```
> P144（v1.100，销项记录；非例外登记）：§7.5 正式修订第二次落地（M 档行由 1+2 升至 1+4，第 3 / 4 次复审收窄口径见 §7.5 表行）⇒ 本块挂账条目 P133 r4 / r5（ADR-060；本块 P134 条目引述点名）与 P134 r4 / r5（OB-165 / OB-166）四条全部销项（条目保留、不计数）；§1.7.4 (ii) 窗口自 v1.100 整条归零重计（被突破条款 = §7.5，含 M 档行与 ⑦ 行的额度例外；§2.2 / §2.4 白名单未改）。记录态注记：ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照另称的 P136 r4 / P137 r4 / P139 r5「额度例外」未入本块逐行账（历史照录口径），不追改、不纳入本销项计数，按 §11.1 保留；如用户裁定补登另行处理。
```

EN：

```
> P144 (v1.100, write-off record; not an exception registration): the second formal §7.5 revision lands (the M tier row is raised from 1+2 to 1+4, with the third / fourth re-review narrowing rules in the §7.5 table row) ⇒ the charge-account entries P133 r4 / r5 (ADR-060; named via the citations in this block's P134 entries) and P134 r4 / r5 (OB-165 / OB-166), four in total, are all written off (entries retained, no longer counted); the §1.7.4 (ii) window restarts in full from v1.100 (the breached clause = §7.5, covering the quota exceptions of the M tier row and the ⑦ rows; the §2.2 / §2.4 whitelist is unchanged). Record-state note: the "quota exceptions" additionally claimed for P136 r4 / P137 r4 / P139 r5 in ADR-063 item ⑤ / ADR-064 / ADR-065 and in the v120 snapshot are not in this block's per-slice ledger (historical transcription basis); they are not retro-edited, not counted in this write-off, and retained per §11.1; supplemental registration requires a separate user ruling.
```

- **P133 r4/r5 是否点名**：是——P133 在块内无独立条目（仅 P134 条目引述 + ADR-060），故 P144 销项条目**显式点名 P133 r4 / r5**，销项依据 = ADR-060 + P133 报告 §11（`docs/validation/p133-s2-byok-acl-admission.md` 第 199 行六项登记）。
- **既有条目形态**：P134 r4/r5 两条条目原文不动（§11.1），由 P144 销项条目统一点名销项——与 P129 先例（P124/P126/P127/P128 条目保留、P129 销项条目点名）同形。
- 「待修订挂账（§7.5 表尾）」行与「销项（v1.98，P129）」行：**不动**（已由 P129 销项，与本片销项对象无关）。

### 4.5 §12.4 按比例抽查记录块：P144 判定行（新增）

CN：

```
> ⑬ P144 判定（2026-12-27）：不抽——必抽三触发词（所有权 / 停机 / 身份）不成立；按比例窗口按 P131–P134 补登注记 ④「后续窗口自 P135 起按 §7.7 正常推进」：P135–P143 均为必抽盲审 1 次（不计入分子），P144 为窗口内第 1 个非必抽正式切片（1 < 4）⇒ 不抽。理由随本片报告 §7 记录。
```

EN：

```
> ⑬ P144 determination (2026-12-27): not sampled — the three mandatory triggers (ownership / shutdown / identity) do not hold; the proportional window proceeds per item ④ of the P131–P134 backfill note "the window proceeds normally from P135 under §7.7": P135–P143 are all mandatory blind reviews of 1 each (not counted in the numerator), and P144 is the first non-mandatory formal slice in the window (1 < 4) ⇒ not sampled. Rationale recorded in this slice's report §7.
```

### 4.6 §0.3 变更日志行（新增，四栏：版本/日期/变更/受影响的在飞切片）

CN：

```
| v1.100 | 2026-12-27 | **切片 P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` 落地（§7.5 额度分层第二次修订治理片 `[SLICE]`；docs-only；用户 2026-12-27 停点 1 五项全采）**：① §7.5「⑦ · M 档」行 1+2 → 1+4（v1.100 起第 3 次复审只核上一轮 Medium+ 闭合路径、第 4 次复审只核第 3 次复审 Medium+ 的闭合路径，收窄口径同 L 档行；实证依据 = v1.98 归零后新窗口 P133 r4/r5 / P134 r4/r5 四例，附录 C.0bl）；② 修订依据段追加 v1.100 校准段；③ 修订触发段尾句补第二例触发链闭环（P133/P134 链由 P144 落地；§1.7.4 (ii) 窗口自 v1.100 整条归零重计）；④ §12.4 同类额度例外处置块挂账销项（P133 r4/r5 + P134 r4/r5 保留不删、不计数）+ 按比例抽查记录块 P144 判定行（不抽）；⑤ 新增 ADR-070（决策记录 + ② 升级条款如触发）；⑥ 附录 C 增 C.0bl。**不改 §2.2 / §2.4 / §5.2 矩阵 / §6.3 判据本体 / 门表 / CONTRACTS / schemas / fixtures（157）/ `tools/gates/**` / 生产代码；SELFTEST 849/849 不变。** | `P144 DIRECTIVE-S7.5-QUOTA-REVISION-2`（本片） |
```

EN：

```
| v1.100 | 2026-12-27 | **Slice P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` landed (the second quota-tier revision governance `[SLICE]` for §7.5; docs-only; all five stop-1 rulings adopted by the user on 2026-12-27)**: ① the §7.5 "⑦ · M tier" row raised from 1+2 to 1+4 (from v1.100 the third re-review checks only the previous round's Medium+ closure path and the fourth checks only the third re-review's Medium+ closure path, the same narrowing basis as the L tier row; evidence = the 4 cases of P133 r4/r5 / P134 r4/r5 in the new window after the v1.98 reset, appendix C.0bl); ② the basis paragraph gains the v1.100 recalibration segment; ③ the revision-trigger tail sentence records the second trigger chain closed loop (the P133/P134 chain landed by P144; the §1.7.4 (ii) window restarts in full from v1.100); ④ the §12.4 same-class quota-exception block's charge-account write-off (P133 r4/r5 + P134 r4/r5 retained, not counted) + the proportional-sample block's P144 determination row (not sampled); ⑤ new ADR-070 (decision record + the ② upgrade clause if triggered); ⑥ appendix C gains C.0bl. **No change to §2.2 / §2.4 / the §5.2 matrix / §6.3 criteria text / the gate table / CONTRACTS / schemas / fixtures (157) / `tools/gates/**` / production code; SELFTEST stays 849/849.** | `P144 DIRECTIVE-S7.5-QUOTA-REVISION-2` (this slice) |
```

### 4.7 附录 C 新条目草案（核对现末位 = C.0bk ⇒ 下一编号 = **C.0bl**）

CN：

```
### C.0bl P144 DIRECTIVE-S7.5-QUOTA-REVISION-2（v1.100）

> **仅为留痕，无正文效力。**

| 项 | 内容 |
|---|---|
| 切片 / 规模 | P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（治理片 `[SLICE]`；M 档；docs-only；探针 0） |
| 触发 | §7.5「额度分层被突破后的修订触发」段义务（v1.98 归零后新窗口第 3 例达 §1.7.4 ⑤ 阈值；挂账块 4 例 = P133 r4/r5（ADR-060）+ P134 r4/r5（OB-165/OB-166））+ v120 快照 §四/§六「§7.5 修订片挂账候选」+ 用户 2026-12-27 点名起跑 + 停点 1 五项全采 |
| 目标 | §7.5「⑦ · M 档」行 1+2 → 1+4（第 3/4 次复审收窄口径）+ 修订触发段第二例触发链闭环（窗口自 v1.100 整条归零重计）+ §12.4 挂账销项（P133 r4/r5 + P134 r4/r5 保留不计数）+ 按比例抽查块 P144 判定行（不抽）+ ADR-070 |
| 交付物 | 准则对修订 + 报告对 `docs/validation/p144-directive-s7.5-quota-revision-2{,_EN}.md` + 证据包 `docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/` + 台账 / ADR 更新 |
| 实证 | §7.5 修订依据句与 P144 报告对收敛实证表（v1.98 归零后新窗口 4 例：P133 r4/r5、P134 r4/r5，均为 M 档中高风险实现片 1+2 用尽后的残余 Medium+ 闭合路径收窄复审） |
| 范围 | 只改准则 §7.5 / §12.4（加法条目）/ 版本包 / 附录 C.0bl；零门表 / CONTRACTS / schemas / fixtures（157）/ `tools/gates/**` / DEV_PLAN / 生产代码 |
| 审查 | 按该片 ⑩ 回执与报告为准；本块不复述审查读数与模型名单 |
| 版本 | v1.100（头部版本行与 §0.3 最新行一致，G1-b） |
| 附注 | 本块只做指针；条款正文以准则 §7.5 与 §12.4 为准；ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照的同类例外宣称差异为记录态注记、不追溯改史（见 §12.4 P144 销项条目） |
```

EN：

```
### C.0bl P144 DIRECTIVE-S7.5-QUOTA-REVISION-2 (v1.100)

> **Record only; no normative effect.**

| Item | Content |
|---|---|
| Slice / size | P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` (governance `[SLICE]`; M tier; docs-only; probes 0) |
| Trigger | the §7.5 "revision trigger after the quota tiers are breached" obligation (the 3rd case of the post-v1.98-reset window reaches the §1.7.4 ⑤ threshold; the charge-account block's 4 cases = P133 r4/r5 (ADR-060) + P134 r4/r5 (OB-165/OB-166)) + the v120 snapshot §four/§six "§7.5 revision slice charge candidate" + named by the user on 2026-12-27 + all five stop-1 rulings adopted |
| Goal | §7.5 "⑦ · M tier" row 1+2 → 1+4 (third/fourth re-review narrowing rules) + the second trigger chain closed loop in the revision-trigger paragraph (window restarts in full from v1.100) + §12.4 charge-account write-off (P133 r4/r5 + P134 r4/r5 retained, not counted) + the proportional-sample block's P144 determination row (not sampled) + ADR-070 |
| Deliverables | directive pair revision + report pair `docs/validation/p144-directive-s7.5-quota-revision-2{,_EN}.md` + evidence pack `docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/` + ledger / ADR updates |
| Evidence | the §7.5 basis sentence and the P144 report pair's convergence table (4 cases of the new window after the v1.98 reset: P133 r4/r5, P134 r4/r5, all residual Medium+ closure-path narrow re-reviews after M-tier medium-high-risk implementation slices exhausted 1+2) |
| Scope | only the directive's §7.5 / §12.4 (additive entries) / version package / appendix C.0bl change; zero gate table / CONTRACTS / schemas / fixtures (157) / `tools/gates/**` / DEV_PLAN / production code |
| Review | per this slice's ⑩ receipt and report; this block does not restate review readings or model lists |
| Version | v1.100 (header version row equals the latest §0.3 row, G1-b) |
| Note | pointer-only block; normative text is the directive's §7.5 and §12.4; the same-class-exception claim discrepancies in ADR-063 item ⑤ / ADR-064 / ADR-065 and the v120 snapshot are record-state notes and are not retro-edited (see the §12.4 P144 write-off entry) |
```

### 4.8 版本号方案

- **推荐 v1.100（MINOR）**。§0.2 核对：`MAJOR` = 角色集或流水线结构变更（本片无）⇒ 不满足；`MINOR` = 规则增补（§7.5 数值修订 = 规则增补）⇒ 满足。P129 先例 v1.97→v1.98 MINOR 同型。
- 机械前提已核实：G1-b 实现（`tools/gates/lib/criteria/g1b.js:29` `^版本：v(\d+\.\d+)`、`:38` `/^\| v\d+\.\d+ \|/`）对 MINOR 位数无限制 ⇒ `v1.100` 可解析；③ 事实核对时用 `--check=G1` 实测复核。
- 备选 v2.0：不推荐——§0.2 裁决注记「自 v2.0 起严格执行 MAJOR/MINOR 定义」，本片按定义非 MAJOR；若用户裁定 v2.0，须按 OB-37 元规则独立登记（超出字面标准、系用户直接裁定、不得作先例）。

---

## 5 可机械核验的验收断言（本片 §1.2「目标」字段硬要求）

| # | 断言 | 核对方法/命令（⑨ 或 ③ 实测） |
|---|---|---|
| V-1 | §7.5 M 档行数值「1（终审）+ 4（复审）」与 §0.3 v1.100 行「1+2 → 1+4」逐字对应；头部版本 = §0.3 最新行 = v1.100 | `git diff -U0 HEAD -- docs/DELIVERY_DIRECTIVE.md` 定位两 hunk 逐字比对；`node tools/gates/gate.js --check=G1`（G1-b） |
| V-2 | SELFTEST 849/849 不变 | `node tools/gates/gate.js --selftest` 输出 `PASS 849/849`（基线见 `00-step0/selftest-baseline.txt`） |
| V-3 | `tools/gates/**` 判据本体零改动 | `git diff --numstat HEAD -- tools/gates/` 为空；另以 `git ls-files tools/gates` 逐文件 `git hash-object` 与 HEAD 比对（步骤 0 未收录 gates SHA256 基线 ⇒ ③ 前补录 HEAD 哈希清单为基线，属步骤 0 基线缺口补记，见 §14 风险） |
| V-4 | 门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）零改动 | `git diff --numstat HEAD -- docs/validation/s1-exit.md docs/validation/s1-exit_EN.md docs/CONTRACTS.md docs/CONTRACTS_EN.md docs/INSTALLATION.md docs/INSTALLATION_EN.md schemas testdata/contracts` 为空；SHA256 与步骤 0 基线核对（baseline-summary 已给四枚哈希） |
| V-5 | 双语镜像：准则对 numstat 对称 + 六形状全等 + G3(a.1) | `git diff --numstat HEAD -- docs/DELIVERY_DIRECTIVE.md docs/DELIVERY_DIRECTIVE_EN.md` 新增/删除行数相等；`gate.js --check=G3`（六形状 = 行数/标题行号/加粗/竖线/空行/反引号整文件全等） |
| V-6 | G4b unknown=[]（白名单 65 不变） | ⑨ 终态 `gate.js --all` 的 G4b 输出 `unknown=[]`；新字预检差集为空（见 §7 规避点） |
| V-7 | G6-4 零命中（不写会过期字面量） | `git diff -U0 HEAD` 新增行预检：仅照录 P129 先例形态的「SELFTEST 849/849 不变」声明，不新增其它过期字面量；⑨ 终态 G6-4 无 FAIL |
| V-8 | §12.4 挂账销项：P133 r4/r5 + P134 r4/r5 条目保留不删、P144 销项条目点名四条 | `git diff -U0 HEAD -- docs/DELIVERY_DIRECTIVE.md`：P134 两条目行未删（diff 无 `-` 行）；P144 新增行含「P133 r4 / r5」「P134 r4 / r5」「全部销项」字样（grep 断言） |
| V-9 | §12.4 抽查块 P144 判定行（不抽）在位 | grep `⑬ P144 判定` 存在且含「不抽」 |
| V-10 | 附录 C.0bl + 台账 P144 段转正 + ADR-070 + 报告对落盘 | `git diff --numstat HEAD` 五类文件清单核对；G6-7（切片名在 §0.3 与本块标题逐字出现） |

---

## 6 §12.4 挂账销项清单（逐条：块内条目 / 片号 / 处置「保留不删 + 销项注记」）

| 块内条目 | 片号/轮 | 处置 |
|---|---|---|
| P134 r4 条目（`> P134：⑦ 额度加轮 r4（收窄复审）…第 3 例…`） | P134 r4（OB-165） | **保留不删**；由 P144 销项条目统一点名销项（原文不动，§11.1） |
| P134 r5 条目（`> P134：⑦ 额度加轮 r5（收窄复审、第 4 次且最后一次）…`） | P134 r5（OB-166） | **保留不删**；同上 |
| P133 r4/r5（块内无独立条目，仅 P134 条目引述 + ADR-060） | P133 r4/r5 | P144 销项条目**显式点名**销项（依据 = ADR-060 + P133 报告 §11） |
| 历史条目 P97/P108/P111、P113–P118、P124/P126/P127/P128、同类计数链、P129 销项行、「待修订挂账」行、「销项（v1.98，P129）」行 | — | **全部不动**（P129 已销项或历史保留；本片销项范围仅新窗口 4 例） |

---

## 7 双语等价与守恒计划

1. **镜像法**：CN 改一处 ⇒ EN 同位置同 hunk 同语义改写（§11.1 逐句对齐）；本文 §4 已逐句给出 CN/EN 草案，执行时按 4.1–4.7 落盘。
2. **numstat 对称 + G3(a.1)**：准则对 CN/EN 新增/删除行数相等；任一侧出发即生成记录（v1.34 配对口径）。
3. **六形状（G3(a.2)）**：仅准则对强制整文件全等——**风险点**：§7.5 表行与 §12.4 新增行改变「竖线数/加粗数」⇒ CN/EN 必须同增同减；EN 独有句需 CN 配平反引号（OB-73 教训）。
4. **G6-4 规避**：新增行不写新的会过期字面量（行数/文件数/断言总数承诺）；「SELFTEST 849/849 不变」照录 P129/P130 先例形态（该形态在库内已通过）；时点读数只写「由 G3 校验一致」类判据（OB-11 教训）。
5. **G4b 规避**：修订文本用字（校准/销项/触发链/收窄/残余等）均为 HEAD 语料常见字；新增 CJK 字先查 `tools/gates/cjk-newwords.txt`，未知即改写，**绝不扩白名单（65 不变）**；⑨ 前跑 `--check=G4b` 预检。
6. **G6-5/G2 规避**：新增行的 § 引用（§7.5/§1.7.4/§11.1/§12.4/§0.2/§0.3）全部可解析；不得写「待回填」类占位。
7. **G6-7**：切片名 `DIRECTIVE-S7.5-QUOTA-REVISION-2` 在 §0.3 行与 C.0bl 标题逐字出现。

---

## 8 波及面与文档同步清单（§13.1.18；⑧ 把关）

**必改（6 类 + 按需 1 类）**：
1. `docs/DELIVERY_DIRECTIVE{,_EN}.md`——头部版本行 v1.99→v1.100 + 日期、§0.3 新行、§7.5 M 档表行、修订依据段、修订触发段尾句、§12.4 挂账销项条目、抽查块 P144 判定行、附录 C.0bl（CN/EN numstat 严格对称）；
2. 报告对 `docs/validation/p144-directive-s7.5-quota-revision-2{,_EN}.md`（新增，双语镜像，含 §12 回填槽）；
3. 证据包 `docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/`（MANIFEST + SHA256SUMS 同轮重建）；
4. 台账 `docs/t027/REMAINING_SLICES{,_EN}.md`（P144 段候选转正 + 状态行 + 完成记录）；
5. `docs/ADR_REGISTER{,_EN}.md` ADR-070（本片立项 + 停点 1 裁定 + ② 升级条款如触发；体例 ADR-064/066/067/068/069；ADR max 69→70）；
6. `tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。

**显式不动**：门表 `s1-exit{,_EN}`、CONTRACTS、INSTALLATION、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v120 及更早快照（冻结）、P125–P143 报告对与证据包（冻结不追改）、README、OPERATIONS、ARCHITECTURE/BUSINESS_WORKFLOWS（连带波及即停报）、SECURITY（连带信任边界即停报）、DOCUMENTATION_PLAN{,_EN}（v121 快照时更新指针）、S1_SUPPORT_MATRIX/RELEASE_NOTES、sessbridge、tmp/P135-S2-REAL-DISPATCH-PILOT（工作集只读复用）、.github（含 copilot-instructions）。

**COD-1 DEV_PLAN 冲突项推荐处置**：维持步骤 0 处置 = **不写 DEV_PLAN**（准则 §1.8.2「准则治理片不登记 DEV_PLAN」+ §11.2 OB-12 域划分 + P129 先例；起跑消息「有冲突以准则为准」）；风险 = 若用户裁定改写，则 P1.9 追加 P144 条目须同轮显式授权并与 OB-12 冲突登记 ADR-070 内；**不代裁，列入停点 1 候选 c**。

---

## 9 环境确认

- Windows 本机；不开 Ubuntu VM、不开网络代理；探针 0；`GOOS=linux go vet` 对向覆盖编译面；CI ubuntu 腿（含 Race 腿）补真实测试。
- 与起跑消息/步骤 0 一致，无新增环境依赖。

---

## 10 轮次与审查链确认

| 角色 | 载体/模型 | 额度 | 备注 |
|---|---|---|---|
| ① | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | 1+1 | 本稿 = 第 1 读；第 2 读 = 停点 1 裁定后整改复核 |
| ② | `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` | **默认不派** | 治理片零实现（P129/P130 先例）；**升级条款**：仅当 ⑦ 复审额度用尽且残余问题缺口较大且裁定需派 ② 时，② Flash → `DeepSeek V4 Pro (deepseek)` 临时升级——须 ADR-070 登记、下不为例、不得作先例（用户 2026-12-27 预授权） |
| ③ | `prfrail-tester` + Flash | 必派 ≥1 | G7-g；§7.5 数值/挂账块/版本号/G1-b v1.100 事实核对 |
| ⑤ | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | 1+1 | |
| ⑥ | `independent-reviewer` + `MAI Code 2 Flash (copilot)` | ≤3 必做 | |
| 盲审 | 按 §7.7 步骤 0 判定 = **不抽** | 0 | 三触发词不成立；P135–P143 均必抽不计入分子；P144 为窗口第 1 片 < 4 |
| ⑦ | `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max | 预设 1 终审 + 2 复审 | 第 2 次复审收窄输入（§7.5 M 档行现字面）；+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环） |
| ⑧ | `prfrail-documenter` + Flash | 实派 | |
| GLM | `deep-reasoner` + `GLM-5.3-Flash (glm)` | ×3 | batch1 §7.5 数值/挂账块/版本号；batch2 准则对双语镜像比对；batch3 台账/ADR 一致性 |
| 探针 | 0 | — | 全档不加轮（② 升级条款为唯一例外且须 ADR 登记） |

---

## 11 ⑦ 锁定复核

- **§7.5 治理片行字面** = 1（终审）+ 4（复审）。本片 = 治理片 ⇒ 命中该行。
- **预设（用户 2026-12-27 起跑消息裁定）** = Sol Max 1 终审 + 2 复审 + Neon Extra High 交叉 1——**低于治理片行 1+4 字面 2 轮**。
- **关系与风险**：① 低于字面系用户直接裁定（预算背景 = 本月 Copilot Max 已用 99%），如实标注、**不得作先例**；② P130 先例 = 治理片行实际用 1+2 余 2、如实标注；③ 若本片 2 次复审后仍余 Medium+ 且额度用尽 ⇒ 按 §7.8.3「额度用尽」行停报升级，**不得援引未用满的 1+4**；④ 本片不得因自身修订内容对 §7.5 额度行作任何解读——本片在飞额度以起跑消息为准。
- **用户可同轮另裁 1+4**（不构成对本预设的否定，亦不构成先例）。

---

## 12 停点 1 五项候选（a–e；每项推荐 + 风险标注；不代裁）

| 候选 | 内容 | 推荐 | 风险标注 |
|---|---|---|---|
| a 修订方案书 | §7.5 修订方向选型（A/A′/B/C/D）+ 修订草案全文 CN/EN（§4）+ 验收断言（§5）+ 销项清单（§6）+ 升版 v1.100 + ⑦ 锁定复核（§11） | **候选 A（M 档 1+2→1+4）**；备选 A′/C/B/D 已呈列 | 中高（规则数值语义变更、M 档主力档、不保证收敛）；候选 B 与 P129「不选拆行」裁定理由冲突；C/D 与触发段「不得再以临时授权处置」张力最大、降级为登记型 |
| b 双语等价与守恒计划 | §7 计划（镜像法、六形状、numstat、G3(a.1)/G6-4/G4b/G6-5 规避） | 采纳 | 低中（§7.5 表行/§12.4 新增行对六形状敏感，逐句等价纪律成本） |
| c 波及面与文档同步清单 | §8 必改/显式不动清单 + **COD-1 DEV_PLAN 冲突处置** | 采纳；COD-1 推荐 = 维持不写 DEV_PLAN（准则 §1.8.2/§11.2 + P129 先例） | 若裁定改写 DEV_PLAN ⇒ 须同轮显式授权 + OB-12 冲突登记 ADR-070 |
| d 环境确认 | §9（Windows 本机、不开 VM/代理、探针 0） | 确认 | 无 |
| e 轮次确认 | §10（② 默认不派 + 升级条款；③ Flash ≥1；⑤ 1+1；⑥ ≤3；盲审不抽；⑦ Sol Max 1+2 + Neon 交叉 1；⑧ Flash；GLM ×3；探针 0；全档不加轮） | 按预设确认 | ⑦ 低于治理片行 1+4 字面（系用户裁定、不得作先例；2 次复审仍余 Medium+ ⇒ 停报升级；用户可另裁 1+4） |

---

## 13 停止条件核对与残余风险

| # | 停止条件 | 本片核对 |
|---|---|---|
| 1 | 方案/实施出现 Medium+ 风险或触及门表/CONTRACTS 改动需求 | 本片=治理片；若实施触及门表/CONTRACTS/INSTALLATION/schemas/fixtures/判据本体/生产代码 ⇒ **越界停报** |
| 2 | ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零 | 照行 |
| 3 | R 达 2 | 照行（基线 R=0） |
| 4 | 临时件 D 达 3 | 照行（基线 D=0） |
| 5 | ⑦ 额度用尽 | 预设 1+2+Neon 1 用尽且余 Medium+ ⇒ 停报升级（不援引 1+4） |
| 6 | 主控连续漂移 ≥2 | 升 V4 Pro |
| 7 | §7.5 修订方向被裁定为不改数值 | 若停点 1 裁 C/D ⇒ 本片降为登记型收口并如实申报 |

**残余风险**：
- R-1：步骤 0 基线未收录 `tools/gates/**` SHA256 清单 ⇒ ③ 前补录 HEAD 哈希清单为基线（V-3 的基线缺口补记；不改变零改动结论——`git diff --numstat HEAD -- tools/gates/` 为空已足够）。
- R-2：挂账块 4 例与 ADR-063⑤/064/065、v120「5 例」的口径差异——按起跑消息以挂账块为准，销项条目附记录态注记；若用户裁定补登 P136/P137/P139 条目须另开授权。
- R-3：v1.100 的 G1-b 正则兼容已源码核实，仍列入 ③ 实测项。
- R-4：M 档升额后「越宽越用」行为风险——由收窄口径 + 表后句 + R7.1 计量约束，属规则生效后观察项。
- R-5：本片 ⑦ 按低于治理片行字面执行，若 2 次复审不足收敛 ⇒ 停报升级；该事实不构成对 §7.5 数值的任何解读。

---

## 14 证据锚点清单（引用文件 + 关键位置）

| 引用 | 位置 |
|---|---|
| 起跑消息存档 | `docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/00-briefing.md`（全文） |
| 步骤 0 基线 | 同上 `00-step0/baseline-summary.md`（锚点表、A-DRIFT-1、COD-1、§7.7 判定、SHA256 基线四枚） |
| 准则 §7.5 | `docs/DELIVERY_DIRECTIVE.md:854-926`（额度表、SELFTEST 时间预算、修订依据 v1.35/v1.98、修订触发段、分档判定规则、⑦ 成本定义、硬规则 R7.1）；EN `docs/DELIVERY_DIRECTIVE_EN.md:862/870/872` |
| 准则 §1.7.4 | `docs/DELIVERY_DIRECTIVE.md:291-299`（五要素 + (i)(ii) 口径）；§1.7.5 停点代裁禁令 `:300` |
| 准则 §12.4 抽查块 | `docs/DELIVERY_DIRECTIVE.md:1330-1348`（P131–P134 补登注记 ④「后续窗口自 P135 起」= 本片不抽依据） |
| 准则 §12.4 挂账块 | `docs/DELIVERY_DIRECTIVE.md:1349-1369`（4 例逐条 + P129 销项形态 + 待修订挂账/销项行） |
| 准则 §0.2 / §0.3 / 附录 C 尾部 | `:34-40`（版本号定义）/ `:147`（v1.99 行 = 现末行）/ `:2751-2789`（C.0bj/C.0bk 体例，现末位 = C.0bk） |
| 准则 §7.7 / §11.1 / §11.2 / §13.1.18 / §13.3.2 | `:904-912` / `:1062-1064` / `:1067-1077`（OB-12 域划分）/ `:1421` / `:1461` |
| P129 先例报告 | `docs/validation/p129-directive-s7.5-quota-recalibration.md` §1–§3（R-1–R-10 落点、验收断言、六形状/numstat、销项形态） |
| P133 事实 | `docs/validation/p133-s2-byok-acl-admission.md:1-30, 104-105, 159, 199`（r4/r5、ADR-060、新窗第 1/2 例） |
| P134 事实 | `docs/validation/p134-s2-durability-evidence-production.md:1-30, 114-116, 140, 149, 190`（r4/r5、OB-165/166、新窗第 3/4 例） |
| ADR 体例 | `docs/ADR_REGISTER.md:71`（ADR-060）、`:76`（ADR-065）、`:80`（ADR-069）；ADR max 69 ⇒ 下一可用 = ADR-070 |
| v120 快照 | `docs/t027/CHECKLIST_v120.md:13-15`（§四/§六 挂账候选）、`:222-223`（P133/P134 完成记录）、`:228`（P139「第 5 例」宣称）、`:262`（下一项 = 待点名） |
| G1-b 实现 | `tools/gates/lib/criteria/g1b.js:29, 38`（正则 `v(\d+\.\d+)` ⇒ v1.100 可解析） |
| G3(a.2) 六形状 | `docs/DELIVERY_DIRECTIVE.md:711-713`（行数/标题/加粗/竖线/空行/反引号） |

---

（正文完。本稿未修改任何文件；落盘与后续推进由主控按切片纪律执行。）
