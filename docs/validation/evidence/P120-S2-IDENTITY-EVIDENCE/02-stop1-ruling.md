# P120 `S2-IDENTITY-EVIDENCE` · 停点 1 裁定转录（用户 2026-12-10）

> 逐字转录自用户停点 1 裁定消息（主控 ⑧a 归档）。裁决人 = 用户；日期 = 2026-12-10；理由 = 方案选型为契约修订唯一入口、须用户定夺；依据 = ① 方案书 `01-proposal/01-proposal.md` + 停点 1 五项候选回执 + 顾问审核（方案书事实抽查全命中、回执无实质偏离）。

## 裁定正文

经顾问审核（方案书事实抽查全命中、回执无实质偏离），对五项候选裁定如下，主控收到后按 ②→⑩ 无人值守推进，停于 ⑩ 报授权：

- **a**：取选项 A（加法式新域），域名取 identity 变体 `proofrail:agent-runner-policy-write-guard-identity:1\n`；四槽域 :2 与跨版本不等式句逐字不动（域版本不升）；C6 判定路径段与冻结锚 Shape 段各加加法式引用句；契约句显式写「该域证据按平台半面各自独立判定、无跨平台继承」，不得弱化 :228 平台等价口径。ACL 证据取子选项 2（并入叙述，不立第三域），A-neg 守恒反例在契约与 fixtures 中保真。不选 B（历史锚断裂不可接受）。
- **b**：确认最小实现面：`internal/adapters/agent_runner_policy_write_guard_domain.go` 新增域常量（:20 既有常量不动）+ 1–2 个钉住测试（新域常量存在性、kind/令牌一致绑定、非 current 平台拒绝）；四槽三半面 / 锚 DTO / `internal/guard/process*.go` 零改动。若实现中意外发现必须动四槽链 ⇒ 停下报终态。
- **c**：不立新 schema（store-local 不进 wire）；fixtures 新增正例 + 负例 + A-neg 反例，落 semantic-scenarios.json 语义层，既有 17 fixtures 语义不动。
- **d**：确认非试点、无需顺延登记（ADR-051 双轨① 序列终结）；⑩ 报告如实引 ADR-051。
- **e**：模型与轮次照录确认：①⑤ 1+1（① 已用 1）；②③⑧ Flash、③ 实派 ≥1（G7-g）、⑧ 实派（附加纪律）；⑥ MAI Code 2 Flash ≤3 必做；⑦ GPT-6.2 Sol Max 深度档 1+3 + Gemini 4 Neon Extra High 交叉 1（双腿同环，计数按两轮）；盲审抽 1（⑦ 前、不附清单、常规档 Codex）；GLM batch4（MANIFEST 草案）于 ⑧a 实派；探针 0；不得中途升档。

**纪律重申**：本片不改准则 v1.96、不改门表、不改 docs/SECURITY.md、不解锁 S-G1/S-G8；不 commit/push，⑩ 停点报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）；停止条件与起跑消息一致。
