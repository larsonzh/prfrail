# P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` 双语镜像比对报告（GLM 批量辅助 batch2）

## 1. 方法与范围
- **只读核对**，未修改/暂存/提交/推送任何文件。对象：`docs/DELIVERY_DIRECTIVE.md`（CN 权威）与 `docs/DELIVERY_DIRECTIVE_EN.md`（EN 镜像）。
- 形状统计与标题序列用 node 按磁盘读取（LF 切分 + 行首围栏感知状态机排除代码块内伪标题）；改动面用 read_file/grep 定位后与磁盘抽查（node 双源）交叉验证，排除编辑器脏缓冲假象（CN863/EN863/CN1349/CN1368 磁盘与视图一致）。
- BOM/LF：两文件均 **UTF-8 with BOM**、**CR=0（纯 LF）**，符合 CODING_CONVENTIONS 硬规则。

## 2. 六形状全等性（按 LF 切分）

| 形状 | CN | EN | 结论 |
|---|---|---|---|
| 行数（含尾随换行虚拟行） | 2869 | 2869 | 全等（实测 2868 非尾随 + 尾随 LF ×2） |
| 空行（含尾随虚拟行） | 643 | 643 | 全等（实测 642 + 尾随 LF ×2） |
| 加粗 `**` | 6814 | 6814 | 全等 |
| 竖线 `|` | 4981 | 4981 | 全等 |
| 反引号 | 7826 | 7826 | 全等 |
| 一级标题行号 | [1] | [1] | 全等（第 1 行 `# ProofRail …`；startswith 检测因行首 BOM 假阴性已澄清，两侧行 1 同位同级别） |
| 二级标题行号 | [11,151,315,409,460,526,659,795,948,993,1038,1061,1102,1399,1572,1595,1809] | 同左 | 行号序列完全相等（17 项） |
| 三级标题（参考） | 148 项 | 148 项 | 围栏感知全序列 `identical=true` |

## 3. 七处改动面逐处对比（CN/EN 行号同位对齐）

| # | 位置（CN=EN） | 要点核对 | 结论 |
|---|---|---|---|
| 1 | 行 3 头部 | `v1.100 / 2026-12-27` 完全一致；「CN 正文冻结」= "CN body frozen" | 等价 |
| 2 | §0.3 行 148 v1.100 行 | ①–⑥ 六项逐句对应：「M 档 1+2→1+4」「第 3/4 次复审只核上一轮/第 3 次复审 Medium+ 闭合路径」「收窄口径同 L 档行」= "same narrowing basis as the L tier row"；「本次挂账的四例（P133 r4/r5 / P134 r4/r5）」= "the four charge-account cases of this revision (…)"；⑤ ADR-070「② 升级条款已触发」= "the ② upgrade clause triggered"；不改清单与 SELFTEST 849/849 逐项对应 | 等价 |
| 3 | §7.5 行 863「⑦ · M 档」行 | 「1（终审）+ 4（复审）」= "1 (final review) + 4 (re-reviews)"；v1.100 起第 3/4 次复审收窄 + 括注（修复 diff + 前轮发现 + 机械读数）+ 不得重审全文 + 档位启动前一次性设定/不得中途升档，逐句对应 | 等价 |
| 4 | §7.5 行 871 v1.100 校准段 | 「本次挂账四例」= "the four charge-account cases of this revision"；四例读数（P133 r4: 4M+1L / r5: 3M+1L+1 新类别残余；P134 r4: 2H+2M+2L / r5: 2M+1L）逐值一致；「仅以其中 Medium+ 闭合路径佐证新收窄形态」= "only their Medium+ closure path is taken as evidence for the new narrowing shape"；「不整轮视为同型、不替代 §1.7.4 (ii) 的计数真值源」= "not whole-round same-type samples, and do not replace the §1.7.4 (ii) counting source of truth"；适用前提（第 3 次复审以第 2 次仍余 Medium+ / 第 4 次以第 3 次仍余 Medium+）一致；「1+2 用尽后」= "after exhausting 1+2" | 等价 |
| 5 | §7.5 行 873 第二例触发链 | 枚举（P133 r4/r5 = 第 1/2 例 ADR-060；P134 r4/r5 = 第 3/4 例 OB-165/OB-166）一致；「该枚举仅指本次销项范围」= "this enumeration covers only the write-off scope of this revision"；「全窗同类计数仍按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准」= "…grounded in §1.7.4 (ii), i.e. the §12.4 ledger and the ADR register merged and de-duplicated"；「窗口自 v1.100 整条归零重计」「P144 为修订后首片」「被突破条款按 §7.5 整条计（含 **M 档行**与 ⑦ 行——与首例链的「架构师行」区分准确）」「白名单不因本片改变」「四条销项保留不计数（§11.1）」逐句对应 | 等价 |
| 6 | §12.4 行 1349 ⑬ P144 判定 + 行 1368 P144 销项 | 判定行：不抽、三触发词不成立、按 P131–P134 补登注记 ④ 推窗、P135–P143 均属必抽类（不计入按比例分子）、P144 为窗口内第 1 个非必抽正式切片（1 < 4）⇒ 不抽，逐句对应。销项条目：「销项记录；非例外登记」= "write-off record; not an exception registration"；四条全部销项（保留、不计数）；「被突破条款 = §7.5，含 M 档行与 ⑦ 行；白名单未改」；记录态注记（ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照的 P136 r4 / P137 r4 / P139 r5「额度例外」未入逐行账、不追改、不纳入本销项计数、按 §11.1 保留、补登须用户另行裁定）逐句对应 | 等价 |
| 7 | 附录 C.0bl（2786–2800，15 行块） | 标题/引言（「仅为留痕，无正文效力」= "Record only; no normative effect"）+ 切片/规模 + 触发 + 目标 + 交付物（两处路径逐字符一致）+ 实证 + 范围 + 审查 + 版本（G1-b）+ 附注共 11 字段逐字段一致；**英文 Trigger 行节号确认为 `§4/§6`**（对应 CN「§四/§六」的 v120 快照引用，语义一致）；实证行限定语「仅以其中 Medium+ 闭合路径佐证新收窄形态，不整轮视为同型样本」逐字对应 | 等价 |

## 4. 漏译 / 错译 / 语义漂移检查（改动面限定语抽查）
- 「不整轮视为同型」「不替代计数真值源」「实际用满（1+2 用尽 → after exhausting 1+2）」「本次挂账（四例 → the four charge-account cases of this revision）」等关键限定语在 148/863/871/873/1349/1368 及 C.0bl 各行**两侧一致**，未发现漏译、错译或语义漂移。
- 「该枚举仅指本次销项范围」「全窗同类计数按 §1.7.4 (ii) 以台账与 ADR 登记表合并去重为准」两侧均完整保留，无收窄/扩张。

## 5. git 与记录文件一致性
- `git diff HEAD --numstat`：CN `23/4`、EN `23/4`，**对称** ✓（两文件均为工作区 `M`，未提交）。
- CN：622487 字节 / `bb13a762…29caf8`（全值 bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8）✓ 与 `02-directive/directive-revision-record.md` 第 24 行一致。
- EN：758436 字节 / `61a73a65…4556`（全值 61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556）✓ 与第 26 行一致。
- `git diff HEAD -- docs/DELIVERY_DIRECTIVE_EN.md` 中确认 C.0bl EN Trigger 行新增内容含 `the v120 snapshot §4/§6 "§7.5 revision slice charge candidate"` ✓。

## 6. 正文要点（Info 观察项，非严重度表格行）
- EN 侧行间存在既有风格差异：⑬ P144 新增判定行用 em dash（`—`）而 ⑧ P130 既有行用连字符（`-`）；M 档行/校准段用 `before launch / mid-flight` 而 L 档行用 `before start-up / mid-slice`。均为 EN 镜像既有惯例延续、CN↔EN 语义等价，非本次改动引入，无需处置。
- C.0bl Trigger 行 CN 用中文节号「§四/§六」、EN 用「§4/§6」，同指 v120 快照对应节，语义一致，属镜像惯例。
- 一级标题检测因行首 BOM 出现 startsWith 假阴性已澄清：两侧行 1 均为一级标题，序列 [1]=[1] 全等。
- 终端管道输出中 `§`/`⑬` 显示为乱码系控制台 GBK 显示层现象，磁盘文件经 SHA256/BOM/双源抽查确认真值正常。

## 7. 发现

| 编号 | 级别 | 位置 | 描述 | 建议 |
|---|---|---|---|---|
| 无 | — | — | — | — |

## 8. 未覆盖声明
- 未做 CN/EN 全文逐字符 diff（以六形状全等 + 标题序列全等 + 七处改动面逐句比对覆盖）。
- 未对改动面之外的历史冻结正文逐句复核翻译质量（非本片范围）。
- CN 侧 diff 未逐行展开（numstat 23/4 对称 + 行号同位读取 + 磁盘双源抽查间接保证）；EN diff 中 `§4/§6` 已实证确认。
- 记录文件中 ADR CN/EN 字节/SHA 等其余条目不在本批范围。

GLM-BATCH2: PASS
