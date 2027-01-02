# P149 ⑤ 预审 r1 Low/Info 闭合登记（主控，2027-01-02）

- 输入：`04-reviews/05-pre-review-r1.md`（结论 `PRE-REVIEW: PASS WITH FIXES`，0 Critical / 0 High / 0 Medium；3 Low + 5 Info）。
- 处置性质：3 条 Low 均为「最终报告落盘口径登记」型，不要求修改实现代码、测试、契约或方案书；不改变已裁定方案。闭合落位统一在 ⑧a 的最终报告对与 §8 已知限制/口径节，⑧a 自查第 ④ 条逐条核对。

## 逐条闭合决定

| 编号 | 发现摘要 | 处置 | 最终落位 |
|---|---|---|---|
| L-1 | `round.json` 空 `error`/`killError`/`reapError` 由 `omitempty` 省略（`agent_runner_native_p149_windows_test.go:266-268`） | 接受实现语义：缺省 ≡ 空字符串；两套复算器均按可选键处理（`Get-P149Verdict.ps1:1378,1449`）；与 ③ L-1 同 | 最终报告「已知限制/口径」登记；不记为缺陷 |
| L-2 | 双 shell 输出实际为 P139 风格多行（`CLASS ...` / `GATE ...` / `VERDICT proven` + `P149 VERDICT OK`），方案 §D.7 示例为单行摘要 | 接受实际输出格式：两 shell 输出逐字节一致且含 §D.7 全部语义字段；不改为单行以免破坏双 shell 逐字节一致性 | 最终报告「已知限制/口径」登记差异；报告照实记录实际输出 |
| L-3 | 方案 §D.1 的「拒绝数组根」为一般性措辞，`matrix/plan.json` 与 `matrix/cut.json` 的权威形状恰为 JSON 数组根，其余为对象根 | 接受实现：按每文件权威形状严格校验（`Get-P149Verdict.ps1:1138` 及负例 `negative-plan-wrapped-array` / 对应 Go 校验）；不修改已裁定方案书 | 最终报告「已知限制/口径」说明每文件根形状 |

## Info 处置
- I-1 `-Root` 参数：已在 ③ 任务包更正，最终报告按 `-Root` 记录；② 报告历史写法差异由 ④ 报告登记。
- I-2 PS `ConvertFrom-Json` 重复键限制：最终报告已知限制照录，Go 裁定函数为严格权威。
- I-3 归档不含 `store/`：最终报告登记设计边界与 ③ 的 50 轮 hash 核对（bad=0）。
- I-4 45.1% 与「不得跨格/跨类合并外推」：最终报告对必须照录。
- I-5 `gofmt -l .` 仅命中 P135 tmp 工作集两文件：最终报告说明非本片引入；仓库源码面与 P149 文件 `gofmt -l` 为空。

## 结论
- 3 Low 均已以「⑧a 报告落位 + 现有实现语义」闭合，无需 ② 返工；进入 ⑤ r2（1+1 第 2 读）确认 Low 闭合与无新 Medium+。
