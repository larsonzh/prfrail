# P111 停点 1 用户裁定（2026-12-04）

> 主控按用户消息转录；裁定内容以用户原文为准。

## 裁定结论

a–e 整批采纳 A。裁定后 ②→⑩ 无人值守；停止条件六条全程生效；不 commit / push。

- **a 采纳 A**：α 命名 + 六字段（intent `requestArgvDigest/TokenCount/Bytes`，identity `spawnArgvDigest/TokenCount/Bytes`）；launcher 经 `AgentRunnerLaunchResult` 回报实际 spawn argv 摘要。
- **b 采纳 A**：新域 `proofrail:agent-runner-launch-argv:1\n`；receipt / identity 两域保持 `:1`、`SchemaVersion` 不动。
- **c 采纳 A**：`schemas/**` 与 `testdata/contracts/**` 零改动；契约测试矩阵全落三个 Go 单测文件（正例 / 反例 / 变异 / 明文哨兵 / 兼容）。
- **d 采纳 A**：M 档（高风险·触协议语义）；⑦ = `GPT-6.2 Sol (copilot)` Max 主读 + `Gemini 4 Neon (copilot)` Extra High 交叉、1+3；全档不得加轮。
- **e 采纳 A**：按台账口径（①⑤ V4 Pro Max 1+1、②③ Flash、⑥ MAI ≤3、⑦ 深度档、⑧ Flash、GLM 可选、主控 Flash High）。

## 执行纪律

- ② 按 §1.4 分两步：②a 契约（CN `:230`/`:251` 与 EN `:224`/`:245` 四处改写）**单独成环** → ②b 代码 + 契约测试矩阵。
- 明文判据三条（设计 §3.4）机械验证；有效 argv 单点同源纪律（δ）落实现。
- ③ 锚点实测（设计附录 A 总项）；④ 门禁 + `go build/vet/test ./...` 全绿；⑤⑥⑦ 按额度。
- ⑨ 三作用域 `--all --skip-base` 全绿 + SELFTEST 820/820 + 双语六形状 + numstat 对称 + G4b 新字预检。
- 硬约束：①②③ 必须派单（P107 教训）；R 达 2 立即停下报终态。
- ⑧c 清 `tmp/P111-S2-ARGV-EVIDENCE/` 后 tmp 顶层复位两件。
- ⑩ 停下报授权（2 commit + 2 push 显式声明，仅 origin）；不 commit/push、不做 gitee、全档不得加轮。
