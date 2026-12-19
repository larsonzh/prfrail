PRE-REVIEW: FINDINGS

## Section A 范围

只读审查以下磁盘件：

1. `docs/validation/p131-s2-post-reassessment.md`（全文，含 §1–§15）
2. `docs/validation/p131-s2-post-reassessment_EN.md`（全文，镜像核对）
3. `tmp/P131-S2-POST-REASSESSMENT/02-stop1/02-stop1-ruling.md`（停点 1 真实裁定）
4. `tmp/P131-S2-POST-REASSESSMENT/03-verify/03-tester-report.md` 与 `tester-findings-disposition.md`
5. `tmp/P131-S2-POST-REASSESSMENT/01-plan/01-proposal-r1.md`

参照基线已读：`CHECKLIST_v111.md`（§三 D 口径区 / :148 收尾注记 / §四八门表 / §六）、P125 `s2-gate-reassessment.md`（§1/§2/§3/§4/§6）、P124 `s2-sg8-revalidation-2.md`（§3/§4/§5/§6/§7/§9/§16/§17/§18）、P127 `s2-assembly-identity-wiring-2.md`（§1/§3/§5）、P80 `sg6-gatelevel-consolidate.md` §7、`s1-exit.md`（全文 + 行号 grep）、`DELIVERY_DIRECTIVE.md`（§1.7.5 :291、§1.8.2 :305、§7.5 :858–:875、§7.7 :905/:907、§12.4 抽查块）。另核对 `tmp/` 与 `tmp/P131-S2-POST-REASSESSMENT/06-dispatch-receipts/` 目录实况。

## Section B 发现

| 编号 | 级别 | 位置 | 问题 | 修改建议 |
|---|---|---|---|---|
| H-1 | High | `p131-s2-post-reassessment.md` §8「R / D」行；EN 同 | §8 写「**R = 0、D = 0**」，与 §1 结论摘要停点 1 行「登记 D = 1」及 §12 D-1 行「**D = 1**（停点代裁违规）」直接矛盾；D=1 系用户裁定登记项，不得归零 | §8 改为「R = 0、D = 1（D-1 停点代裁违规，单列非临时件纪律，见 §12）」；CN/EN 同步 |
| H-2 | High | §7 审查链表 + :159 ⑥ 围栏；§9 G8-a/G8-b 行；§11 自查 1/3/4 条 | ① :159 ⑥ 围栏是占位符「- 待 ⑥ 运行后转录。」（EN 同「To be transcribed after ⑥ runs」），违反「无占位符残留」；② §7 声称 ⑤ r1 `PRE-REVIEW: PASS`、盲审 `BLIND REVIEW: PASS`、⑦ `FINAL REVIEW: PASS`、GLM ×3 完成、⑧ 实派——但磁盘上 `tmp/…/06-dispatch-receipts/` 仅 `01-proposal-r1.json`、`03-verify.json` 两件，`tmp/…/` 无 `04-reviews/`、`05-gates/`、`06-glm/` 目录，`docs/validation/evidence/P131-S2-POST-REASSESSMENT/` 不存在（ENOENT）；③ §9 称「证据包 MANIFEST 与 SHA256SUMS 同轮重算、自洽」、§11 指向 `05-gates/receipt-audit.txt`、`old-phrasing-grep.txt`、`findings-index.md`，均无对应磁盘件 | 未执行的审查环节不得预写结论：围栏须填入 ⑥ 真实逐字转录；§7/§9/§11 各行的「结果」与证据路径须与实际运行一致（未运行环节写「待运行」，不写 PASS）；⑤ r1 结果以本预审为准 |
| M-1 | Medium | §5.3 反例① 证据锚、§5.5 事实段（CN/EN 同） | 写「P124 §9；v111 **§二** 注记」，磁盘实况：v111 全文含「回传」仅两处——`:148`（§三 尾部「P124 提升腿收尾注记」）与 `:233`（§六 已销项列表）；不存在「§二 注记」 | 改为「v111 §三 收尾注记（:148）与 §六 已销项（:233）」；CN/EN 同步 |
| M-2 | Medium | §7 停点 1 行（CN/EN 同） | 该行仍写「已提请；会话内未获实时响应 ⇒ 按推荐案执行、待用户追认」，是已被裁定**判无效**的代裁口径；与 §2/§12 的「用户 2026-12-19 已裁定五项全采、代裁无效、D=1」不衔接，且与 §1.7.5 禁令的登记语义相悖 | 改为「已提请；中途代裁按 §1.7.5 判无效；用户 2026-12-19 已作真实裁定（五项全采，§2；D-1，§12）」 |
| L-1 | Low | §3「建议结论」行（CN/EN 同） | 「**四前置仅 1 项满足**」自相矛盾：§3 表列 **5** 项前置（S-G1/S-G8/T027/AT-23/独立安全评审），实况 = 1 满足 + 4 不满足（该句自 ① 方案书 §1.1/§1.2 承继） | 改为「五项前置仅 1 项满足（其余 4 项不满足）」 |
| L-2 | Low | §10 边界清单 | 「`tmp/P124-S2-SG8-REVALIDATION-2` 保留」与磁盘不符：`tmp/` 现仅 `.gitkeep`、`gates-cache/`、`P131-S2-POST-REASSESSMENT/`；v111:148 已记该目录「已清除 ⇒ 提升腿义务销项」 | 改为「该目录已由 P124 收尾清除（v111 §三），本片不涉、零触碰」或直接删除该条 |
| L-3 | Low | §2 a-⑦ 行与 §7 ⑦ 行（CN/EN 同） | 停点裁定原文含操作性条款「第 4 次复审只核第 3 次复审 Medium+ 闭合路径」（对应 §7.5 v1.98 高风险行 1+4），报告转录只写「Max 深度档 1+4」，该条款被省略 | 在 §2 或 §7 ⑦ 行补注「第 4 次复审只核第 3 次复审 Medium+ 闭合路径」 |
| L-4 | Low | §5.1「同名不同体说明」 vs `tester-findings-disposition.md` F-1 行 | 处置件 F-1 写明「报告用『位次对应、判据体不同（非同名）』措辞」，而报告按用户裁定保留「同名不同体（P127 原文以 ①②③ 标注、位次对应）」。口径冲突，易被后续复核误判 F-1 未整改 | 报告 §5.1 或处置件 F-1 行加一句「用户 2026-12-19 裁定保留『同名不同体』原词并附位次说明，覆盖 ③ F-1 建议措辞」 |

另核实无问题项：G6-4「数字 + 行」扫描（`\d\s+行`）仅命中「S-G7 行」「C1 行」等合法锚，无计数型措辞；全程限定语「建议、待用户裁定、不构成门表更新」保留良好；无解锁/改门表/改准则越界声明；无 TODO/TBD 类残留（除 H-2 占位符）。

## Section C 证据与推理

- **H-1**：同报告内 §1（停点 1 行「登记 D = 1（§12）」）、§12（D-1 行「**D = 1**（单列，非临时件纪律）」）与 §8（「R = 0、D = 0」）三方矛盾，以 §12 与停点裁定件（「违规登记：…**D = 1**」）为真值源。
- **H-2**：`list_dir` 实测 `tmp/P131-S2-POST-REASSESSMENT/` 仅含 `00-briefing.md`、`00-step0/`、`01-plan/`、`02-stop1/`、`03-verify/`、`06-dispatch-receipts/`、`freedom-list.md`、`input-list.md`、`tools/`；`06-dispatch-receipts/` 仅 `01-proposal-r1.json`、`03-verify.json`；`docs/validation/evidence/P131-S2-POST-REASSESSMENT` 报 ENOENT。而报告 §7 声称六类审查结果 PASS 并指向 `04-reviews/*`，§9 声称证据包自洽——均无盘面支撑；:159 围栏占位符为直接文本证据。
- **M-1**：对 `CHECKLIST_v111.md` 全文件 grep「2026-12-17|回传」仅命中 :148 与 :233；:148 位于「§三 的 D 口径」块之后、`## §四` 之前，属 §三；:233 在 §六 已销项列表。
- **事实核对通过项**（抽查锚与磁盘一致）：判定式 `P1∧P2∧P3`=false（P124 §3/P125 §4.1 磁盘原文）；P127 §1 三前置 真/假/假 与 §3.2 C1「门禁 + 管道实现；对外启用不实现」、A5「观测半面实现 / 周期不实现」；P80 §7 五前置、S-G7「不重评」口径、`:59`「两项对象不得混用」；P124 §4 ① 读数（EXIT=0、ok=true、requestsUsed=1、DURATION_MS=19985、`sha256:a718e384…379a67c`、探针 1/20）、② 五键 `PRESENT=False`、§5 四反例、§6 四推翻条件、§9 回传成功行（ok=true、三腿 0/0/0、guardA1Pass=7、残留零）；v111 §四 S-G1 不通过/S-G5 第一步/S-G7 不可达/S-G8 blocked 四行；`s1-exit.md:52`「T027 未完成、AT-23 整体未通过」、`:60` 产品所有者批准 BLOCKED、`:59` 独立评审 PASS（T017 基线/Node 24，与 P79 不同对象）；§7.5 高风险行 1+4（v1.98 起，第 4 次复审收窄 Medium+）、§7.7 必抽盲审三触发词（所有权/停机/身份）、§1.7.5 停点代裁禁令（:291）；③ 报告 F-1~F-5 的整改痕迹已落入报告（F-2 时点标注、F-3「四内容列（含序号列共 5 列）」、F-4 不锚 `s1-exit` 独立评审行、F-5 限定语、F-1 见 L-4）。
- **门表读数**：§6 的 SHA256/字节/LF 与 P125 §6.1 参照值逐串一致；`s1-exit.md` 第 76 行为 artifacts 围栏闭合行、`s1-exit_EN.md` 同构，76 LF 与 76 行结构自洽（尾随换行未直接可读）。
- **镜像**：CN/EN 两件章节结构 §1–§15 逐节对应、表格列数与内容对应、⑥ 围栏占位符同构、artifacts/派单表逐行对应；精确行数/六形状数值无法本读验证（见 Section E）。

## Section D 可证伪性 / 复核点

1. **H-1**：`git grep` 或直接读 §8 与 §12 两行即可复核；修复后 §8 D 值应 = 1。
2. **H-2**：复跑前确认 `tmp/P131-S2-POST-REASSESSMENT/06-dispatch-receipts/` 是否新增 05/06/07/08 回执件、`04-reviews/` 与 `05-gates/` 是否落盘；⑥ 围栏必须替换为真实逐字转录，且其结果与 `06-independent-scan-r1.md` 一致。
3. **M-1**：对 v111 全文 grep「回传」仅两处（:148、:233），无 §二 命中，可机械复核。
4. **门表零改动**：复核时重算 `docs/validation/s1-exit{,_EN}.md` 的 SHA256 应等于 `07864149…E20A4FC` / `6CF72DCA…B4339C8A`、字节 10221/11792、LF 76/76；`git diff` 对两路径为空。
5. **判定式**：任何后续证据若出现真实 dispatch/permit 认领/completed 与计费记录，P2/P3 归因可翻转，判定式结论须重评（本片建议态可证伪）。

## Section E 无法验证部分

- 本读禁止执行命令：SHA256/字节/LF 的实际重算、`git diff` 空输出、门表文件尾随换行、报告对精确行数与六形状机械读数（行数/标题行号/加粗/竖线/空行/反引号）均未验证，仅作字符串交叉比对与结构目检。
- `06-dispatch-receipts/*.json` 内容未读；`00-step0/`、`02-stop1-candidates.md`、`tools/` 未展开核对。
- ⑥/盲审/⑦/GLM/⑧ 是否真实运行、其结论是否成立，无磁盘证据可依（即 H-2 本身）；`05-gates/*` 全部件不存在于当前磁盘。
- §14 artifacts 中的 `docs/t027/REMAINING_SLICES{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md` P1.9 条目为待提交波及面，磁盘未改属预期，不判违规。
- ⑤ r1 结论行：本预审即 r1，报告的「r1 `PRE-REVIEW: PASS`」与本次实测结论不符，按 H-2 整改。
