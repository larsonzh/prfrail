# 07-blind-review-01（盲审第 1 读 · 逐字归档）

> 性质：盲审回执原文（§13.1.13）。触发 = §7.7 必抽（触「身份」观测语义）；⑦ 前、不附清单、另计 +1、常规档 Codex。本件为归档件，不改写。

BLIND: PASS WITH FIXES

1. Low：CE3 摘要漂移根因口径存在双版本，易被误读为“仅路径导致”。[ce3-01-digest-compare.txt](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-01-digest-compare.txt#L10) 将根因落到 path-bound，[ce3-03-digest-root-cause.md](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-03-digest-root-cause.md#L17) 补充为观测行含 FileID（同路径重建也会变）。建议在汇总件统一以 ce3-03 为权威口径并显式指向两处锚点。

专项审视结论（身份观测语义）：
1. 受管身份派生：有代码与实测支撑。派生失败即拒绝、无回落分支在 [process_windows.go](internal/guard/process_windows.go#L286) 与 [process_windows.go](internal/guard/process_windows.go#L621)；对应非提权回归测试通过见 [ce2-nonElevated.txt](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt#L17)，提权成功面见 [elevated-a1-tests.txt](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-a1-tests.txt#L1)。
2. 观测主体切换：有支撑。身份与令牌一致性校验在 [agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L95) 与 [agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L106)。
3. 绝不回落操作员令牌：有支撑。代码拒绝语义同上，且“never falls back”用例通过见 [ce2-nonElevated.txt](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt#L17)。
4. 守恒 REFUSED：有支撑。受限主体拒绝见 [ce2-nonElevated.txt](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt#L43)，A1 提权拒绝与排练通过见 [elevated-a1-tests.txt](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-a1-tests.txt#L6)、[elevated-guard-test.txt](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-guard-test.txt#L1)、[elevated-summary.json](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json#L2)。
5. 误判通过面：未见把不可执行项写成通过；③-⑦被明确标注为结构性不可执行，见 [seven-items.md](tmp/P121-S2-SG8-REVALIDATION/03-run/seven-items.md#L5) 与 [seven-items.md](tmp/P121-S2-SG8-REVALIDATION/03-run/seven-items.md#L12)。
