# P119 ④ 回执转录 · 07-final-r1.md（⑦ 终审第 1 读 · GPT-5.3-Codex Extra High · FINAL REVIEW: FINDINGS）

FINAL REVIEW: FINDINGS

来源说明：以下结论仅基于读取主控落盘材料与磁盘原文，含 `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/07-final/impl-diff.txt`、`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/07-final/gate-tree.txt`、`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/07-final/selftest.txt`、`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/03-tester-report.md`、`docs/DELIVERY_DIRECTIVE.md`、`docs/DELIVERY_DIRECTIVE_EN.md`、`tools/gates/lib/criteria/g7.js`、`tools/gates/selftest.js`。

1. 严重度：Medium
问题：G7-g 的围栏感知存在绕过路径（标题在围栏内时可能被误计入）。
证据：
`docs/DELIVERY_DIRECTIVE.md` L774 引文：三反引号围栏内的示例表不计数。
`tools/gates/lib/criteria/g7.js` L1060 引文：`if (DISPATCH_HEAD_RE.test(String(L[i]).trim())) { start = i; break; }`。
`tools/gates/lib/criteria/g7.js` L1075 引文：`let inFence = false;`（仅在行扫描阶段切围栏，不在标题检索阶段判围栏态）。
`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/03-tester-report.md` L158 引文：派单表整体落在围栏代码块内时仍判 PASS。
处置建议：
在 dispatchSection 标题检索阶段加入全程围栏状态机，忽略围栏内标题；补充一条新自测（建议 T189）覆盖"标题+表格均在围栏内应 FAIL"。

2. 严重度：Medium
问题：③ 独立测试报告与最终封装证据的 selftest 计数不一致（证据链新鲜度不足）。
证据：
`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/03-tester-report.md` L17 引文：SELFTEST: PASS 836/836。
`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/03-tester-report.md` L18 引文：T180–T186 逐行。
`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/07-final/selftest.txt` L850 引文：SELFTEST: PASS 845/845。
`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/07-final/selftest.txt` L843 引文：已含 T188。
处置建议：
对最终实现快照重做一次 ③ 独立测试并刷新 03-tester 报告，确保报告中的总数与具体用例范围（含 T187/T188）与最终工件一致；在报告头补充被测文件哈希以防再次漂移。

3. 严重度：Low
问题：G7-g 免检声明的文档-实现形态存在宽窄漂移（实现额外接受英文别名）。
证据：
`docs/DELIVERY_DIRECTIVE.md` L774 引文：固定豁免声明为 `- ③ 豁免：<非空理由>` 或 `- ③ 历史豁免：<非空理由>`。
`tools/gates/lib/criteria/g7.js` L1039 引文：`(?:豁免|exempt)`。
`tools/gates/lib/criteria/g7.js` L1040 引文：`(?:历史豁免|historical exemption)`。
处置建议：
二选一收敛：要么在 CN/EN 条文显式写入英文别名，要么收紧实现仅接受条文列出的固定形态。

四项审查结论（除上述问题外）：
1. 契约一致性：六项目标落点齐全，且与 §1.7.2、§7.8.3、§11.2 OB-12、§13.2.2 的衔接文字已落地，版本包与 C.0bh 对齐。
2. 判据可证伪性：G7-g 的四态、全文读取、五列门槛、空理由、历史通道、addedInChangeSet、变异针（T186-T188）均有实现与自测锚点；当前主要缺口即上面 Finding 1 的围栏标题路径。
3. 双语镜像：本次新增段在 CN/EN 主干语义上总体同位，§12.4 处置块与 C.0bh 内容对应。
4. 证据链与先例：OB-158 四要素与"不得作为先例"标记已入台账；同类额度例外处置块字段齐全，P119 按比例抽查判定行已登记。

Section E（无法验证部分）：
1. 无法逐条复核"停点 1 十二项裁定"与最终文本的一一映射，因为本轮输入未包含该裁定原文与逐项采纳记录。
2. 无法验证本片最终报告对（docs/validation/directive-review-dispatch 及 EN）是否已按新 G7-g/§11.3 结构完全落盘；现有门禁读数显示本次变更集无报告文件进入作用域。
3. 无法验证"①②③⑧ 与 ⑤⑥⑦ 最终消息正文"是否全部已归档到 04-reviews，因本轮输入未提供该证据目录清单与文件内容。
4. 无法从本轮只读输入独立验证"未 commit/push"这一过程态约束。
