# 07-final-review-r1（⑦ 终审第 1 读 · 逐字归档）

> 性质：⑦ 终审回执原文（§13.1.13）。本件为归档件，不改写。

FINAL REVIEW: PASS WITH FIXES

发现（按严重度）
1. Low：反例③根因口径仍有“历史双版本”残留，易被复用时误读。
锚点A：[tmp/P121-S2-SG8-REVALIDATION/03-run/03-tester-report.md](tmp/P121-S2-SG8-REVALIDATION/03-run/03-tester-report.md#L9) 原文含“根因为摘要含 lower(path) 路径输入，异路径实证改变摘要”。
锚点B：[tmp/P121-S2-SG8-REVALIDATION/03-run/seven-items.md](tmp/P121-S2-SG8-REVALIDATION/03-run/seven-items.md#L11) 原文已写“authoritative root cause is the per-object FileID digest input”。
锚点C：[tmp/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-03-digest-root-cause.md](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-03-digest-root-cause.md#L19) 与 [同文件](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-03-digest-root-cause.md#L26) 已明确“跨实例逐字节复现结构性不可行”且列入子片5候选议题。
判定：结论本身未错，但口径未完全收敛到单一权威文本。

2. Low：ce4 平台等价文档末句状态已过时。
锚点A：[tmp/P121-S2-SG8-REVALIDATION/03-ce/ce4/ce4-platform-check.md](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce4/ce4-platform-check.md#L29) 仍写“elevated leg explicitly marked pending user execution”。
锚点B：[tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json#L2) 与 [同文件](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json#L7) 显示已执行并全绿（ok=true, skipFound=false）。
判定：状态陈旧，不影响安全结论，但影响证据一致性。

整改建议
1. 在⑧a汇总中统一以 ce3-03 为权威根因口径；tester 报告保留历史文本时加“已被 ce3-03 覆盖”的显式注记。
2. 更新 ce4 结论句为“提升腿已完成并全绿”，并引用 elevated-summary.json 读数。

补充核验：本轮未见 Medium/High；“S-G8-unlockable=false”与“不宣称解锁”口径一致（[tmp/P121-S2-SG8-REVALIDATION/03-run/seven-items.md](tmp/P121-S2-SG8-REVALIDATION/03-run/seven-items.md#L22)、[docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3145)）。
