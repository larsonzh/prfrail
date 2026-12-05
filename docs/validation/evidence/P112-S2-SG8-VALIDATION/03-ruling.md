# P112 S2-SG8-VALIDATION 停点 1 裁定（03-ruling · 用户 2026-12-05）

> 本件为停点 1 裁定原文落盘（含主控核对注记）。裁定后 ②→⑩ 按起跑消息无人值守执行；不 commit/push。

## 裁定原文（逐条）

- a 执行矩阵：采纳（C8 超时负例保留——起跑消息负例集含 timeout，不可省略）。
- b 探针额度：采纳。口径统一：8 次付费调用（C1–C8）+ 上界 181 + 冗余 9 = 190；裁 C8 则 151；§7.6 额度用尽即停、重试计入。
- c 三态与负例口径：采纳（构造件按 §13.1.20 给 replay 重建步骤；KL-4 实测并入 C3/C7）。
- d 规模与 ⑦ 档位：采纳（M+高风险 ⇒ §7.5 高风险行 1+3；Sol Max 主读 + Neon Extra High 交叉复核，起跑同轮授权）。
- e 模型与轮次：轮次表采纳。盲审 = 抽 1 次（不采纳「不抽」）：⑦ 前追加、不附清单、另计 +1（§7.5 盲审行，不占 1+3 额度）；模型 = §2.2 ⑦ 载体 + 常规档 GPT-5.3-Codex (copilot)（历史先例 = AGENTRUNNER-PROD-PATCH）；启动前记录理由 = 本片同时履行 §7.7 必抽（停机 + 身份双语义命中）与按比例抽查窗口义务（最近 4 片触及面最广者）。
- R-1：采纳（BYOK 条件可执行；凭据不可得 ⇒ 如实标注 + 替代证据，不伪造读数）。
- R-2：随 e 处置（抽盲审即消解字面张力）。
- R-3：采纳保留 C8；预声明降级条件 = 环境/预算不允许 ⇒ C6/C7 + TimedOut 单测（修正为 agent_runner_native_a6_test.go）替代并如实标注缺口。
- 附加：F-1 文件名引用由 ② 在报告中修正。

## 主控核对注记（裁定后、派 ② 前）

- R-3 修正属实：`internal/adapters/agent_runner_native_a6_test.go` 存在，`TestA6NativeE2` 走 timeout 双向边界、`TestA6NativeE3` 竞速 cancel/timeout；方案书 §7 R-3 的测试文件名已同步更正。
- §8.1 替代证据路径引用 `internal/adapters/p85_t8a_tester_test.go` 属实（P85 T8a = BYOK 禁闭证明门反例）。
- 常量锚点属实：`internal/console/runtime_agent.go:45` = `agentRunnerDefaultRunTimeout = 30 * time.Minute`、`:46` = `agentRunnerDefaultMaxLogBytes = 1 << 20`；`internal/adapters/ai_probe_copilot.go:338` = `--max-ai-credits` 下限 30。
- 盲审判定（启动前判定并记录理由）：**抽 1 次**——本片同时履行 §7.7 必抽（停机 + 身份双语义命中）与按比例抽查窗口义务（最近 4 片触及面最广者）；⑦ 前追加、不附清单、另计 +1（§7.5 盲审行，不占 1+3 额度）；载体 = `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档（先例 = AGENTRUNNER-PROD-PATCH）。
- 「F-1 文件名引用」修正义务随裁定原文转交 ②：② 在 VM 实测中对方案书全部文件名 / 行号引用逐一核验，发现失准即在执行注记与报告中修正并登记。
- R/D 基线维持 R = 0、D = 0；本片全程不 commit/push。
