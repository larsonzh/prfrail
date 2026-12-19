PRE-REVIEW: PASS WITH FIXES

## Section A 范围

只读复核以下磁盘件（行号仅定位，以磁盘原文为准）：

1. `docs/validation/p131-s2-post-reassessment.md`（全文 §1–§15）
2. `docs/validation/p131-s2-post-reassessment_EN.md`（全文，镜像核对）
3. `tmp/P131-S2-POST-REASSESSMENT/04-reviews/05-pre-review-r1.md`（r1 原文，未改动）
4. `tmp/P131-S2-POST-REASSESSMENT/03-verify/tester-findings-disposition.md`（全文）
5. `tmp/P131-S2-POST-REASSESSMENT/02-stop1/02-stop1-ruling.md`（全文）

辅助事实：目录实况（`tmp/…/04-reviews/` 仅 `05-pre-review-r1.md`；`06-dispatch-receipts/` 仅 `01-proposal-r1.json`、`03-verify.json`、`05-pre-review-r1.json`；`docs/validation/evidence/P131-S2-POST-REASSESSMENT/` ENOENT）；全文 grep（「待 ⑥ 运行后转录」0 命中；`PRE-REVIEW: PASS` 0 命中；§11.1/§11.2 引用分布）。

## Section B 发现

| 编号 | 级别 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| F-r2-1 | Medium | §15 派单表 GLM 行（CN :286 / EN :286） | 该行仍写「GLM-BATCH1/2/3: **COMPLETE**」并指向 `06-dispatch-receipts/06-glm-batch*.json`；与 §7 GLM 行「本稿阶段尚未运行」自相矛盾，且磁盘回执目录无任何 `06-glm-batch*.json`。系 H-2 同类缺陷（未运行环节预写结论 + 幽灵回执引用）的残留 | 改为「本稿阶段尚未运行；⑧a 按实际结论落盘」；回执指针注明「（⑨ 落盘）」；GLM 真实运行后由 ⑧a 转录 |
| F-r2-2 | Low | §6 五件机械证据 ④ 与「原始输出见…」句（CN :131 / EN :131） | ④ 写「步骤 0 基线与**⑨ 复读**的 SHA256 / 字节 / LF 恒等」——⑨ 尚未运行（§9 自认「本稿阶段暂存未完成」），预写未来复读结果；「原始输出见证据包 `05-gates/gate-table-zero-change.txt`」指向 ⑨ 才生成的件（现 ENOENT） | ④ 改「⑨ 复读时确认恒等」；末句改「原始输出将在 ⑨ 落盘至 `05-gates/gate-table-zero-change.txt`」 |
| F-r2-3 | Low | §2 :37 / §5.5 :117 / §12 :208 引用「§11.1 不追改 P124 冻结件」；§1 :23 / §13 :211–:214 引用「§11.2 回填提交」（CN/EN 同） | §11 仅有「⑧a 自查」4 条，不存在 §11.1 / §11.2 子节标题，交叉引用悬空；「不追改 P124 冻结件」实义在 §5.5，「回填提交」实义在 §13 | 将引用改写为 §5.5 / §13，或补 §11.1 / §11.2 子节标题 |

无 High 级发现；无新增占位符 / TODO；全程限定语「建议、待用户裁定、不构成门表更新」保留良好；无解锁 / 改门表 / 改准则越界声明。

## Section C 证据与推理（r1 八项逐条核验）

- **H-1 闭环**：§8「R / D」=「**R = 0、D = 1**（D-1 停点代裁违规，单列非临时件纪律，见 §12）」；§12 D-1 行「**D = 1**（单列，非临时件纪律）」；§1 停点 1 行「登记 D = 1」——三方一致，矛盾消除。EN 镜像同。
- **H-2 主体闭环、一处残留**：§7 的 ⑥/盲审/⑦ 主读/⑦ 交叉/GLM/⑧ 六行均为「本稿阶段尚未运行；⑧a 按实际结论落盘」；:159 占位符「待 ⑥ 运行后转录」已删，改为说明行「在 ⑥ 运行完成后逐字转录于本节」；§9 G8-a/G8-b 改「⑧a 定稿同轮生成 MANIFEST 与 SHA256SUMS，⑨ 复算」；§11 第 1/3/4 条改「⑨ 生成 / ⑧a 生成」；⑤ r1 结果如实写 `PRE-REVIEW: FINDINGS`（2H+2M+4L）。**残留** = §15 GLM 行（见 F-r2-1）。CN/EN 同构。
- **M-1 闭环**：§5.3 反例① 与 §5.5 均为「v111 §三 收尾注记与 §六 已销项」（EN「v111 §3 closeout note / §6 cleared list」）；处置件 F-2 亦用「v111 收尾注记」。
- **M-2 闭环**：§7 停点 1 行改为「已提请；中途代裁按 §1.7.5 判无效；用户 2026-12-19 已作真实裁定（五项全采，§2；D-1，§12）」，与裁定件「代裁无效、不得作先例」及 §12 登记衔接。EN 同。
- **L-1 闭环**：§3「五项前置仅 1 项满足（其余 4 项不满足）」（EN「only 1 of 5 preconditions holds (the other 4 do not)」）。
- **L-2 闭环**：§10「**`tmp/P124-S2-SG8-REVALIDATION-2` 已由 P124 收尾清除**（v111 §三），本片不涉、零触碰」（EN 同义）。
- **L-3 闭环**：§2 a 行与 §7 ⑦ 主读行均补「第 4 次复审只核第 3 次复审 Medium+ 闭合路径」（CN/EN）；裁定件 a-⑦ 原文含该条款，转录一致。
- **L-4 闭环**：报告 §5.1「同名不同体说明」末句补「③ F-1 曾建议…用户 2026-12-19 裁定保留『同名不同体』原词并附位次说明，覆盖该建议措辞」；处置件 F-1 行同步补「（用户 2026-12-19 裁定保留『同名不同体』原词并附位次说明，覆盖 ③ F-1 建议措辞）」。两侧口径冲突消除（EN 同）。
- **裁定件一致性**：02-stop1-ruling.md 五项全采 / 代裁无效（§1.7.5）/ 误进产物五条处置 / D=1 与报告 §2、§12 逐项吻合；其保留「执行口径（按推荐案）」原文并按裁定标记为无效记录，符合处置第 1 条，不判违规。
- **盘面一致性**：`docs/validation/evidence/P131-S2-POST-REASSESSMENT/` 仍 ENOENT，但报告已不再声称其中任何件已生成（仅 §14 计划清单与 F-r2-2 所涉未来指针）。

## Section D 复核点

1. **F-r2-1**：对比 §7 GLM 行与 §15 GLM 行必须一致（grep「GLM-BATCH」两处即可机械复核）；`06-glm-batch*.json` 出现前该行不得再出现 COMPLETE。若 ⑧a 定稿时未改此行进 ⑨，建议升为 High。
2. **F-r2-2**：⑨ 实际运行后 §6 ④ 的恒等句才成立；整改以改措辞为准，不以 ⑨ 跑通替代。
3. **F-r2-3**：grep「§11.1|§11.2」确认引用改指向 §5.5 / §13（或补子节标题）；CN/EN 同步。
4. **回归保护**：八项 r1 整改点与本次三项修正后，重跑 G3(a) 六形状 + numstat 对称门禁；避免整改引入 CN/EN 漂移。
5. **后续环节红线**：⑥/盲审/⑦/GLM/⑧ 的真实结论只能由各自运行后由 ⑧a 转录；`05-pre-review-r2.md` 为本预审落盘位置（§7 ⑤ 行指针正确）。

## Section E 无法验证部分

- 本读只读、禁命令：SHA256/字节/LF（§6 两值 `07864149…` / `6CF72DCA…` 仅与 r1 记录字符串比对一致）、`git diff` 空输出、numstat 对称、六形状精确行数、G4b `unknown=[]`、SELFTEST 849/849、三作用域基线 `TOTAL_FAIL=0`（tree/index changed=0、ci changed=4）均无法重算，仅作字符串级交叉比对。
- `03-verify/03-tester-report.md` 全文、`00-step0/`、`tools/`、`01-plan/01-proposal-r1.md` 本次未展开核对（r1 已核对过锚点，本轮重点在整改闭环）。
- 用户 2026-12-19 裁定的真实消息不可见，裁定件内容以磁盘文本为准，真实性留待用户对 §2 转录的最终认可。
- `06-dispatch-receipts/05-pre-review-r1.json` 等 JSON 内容未读（仅核对文件名存在性）。
