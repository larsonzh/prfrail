# P109 执行自由度清单（初稿，⑥ 后 / ⑦ 前定稿）

| 编号 | 自由度 | 边界判定 | 依据 |
|---|---|---|---|
| F-1 | 可在 `internal/console/**` 与 `internal/adapters/**` 内以加法式扩展装配路径（argv / env / enforcement 矩阵绑定），不改既有导出签名语义 | in-bounds | 切片目标 = 装配实现；§1.7 执行自由度 |
| F-2 | 可按真实候选 capability 重立 enforcement 矩阵的填充口径（同一类型、同一校验，仅事实值来源变化） | in-bounds | `agent_runner_enforcement.go` 的矩阵类型不扩字段 |
| F-3 | 可新增测试（含 A-pos / A-neg 断言矩阵与平台可跳过腿） | in-bounds | 约定：新测试必须做变异检验 |
| F-4 | 可在契约覆盖核查判定「须动契约」时**停下**，不在本片改 `CONTRACTS` / `schemas` / fixtures | in-bounds（强制性） | §1.4 协议先行 |
| F-5 | 不执行真实候选调用、不起探针；若 ① 论证必须真实读数 ⇒ 停点 1 提请裁定 | in-bounds（强制性） | 探针额度 0 |
| F-6 | 不 commit / push；⑩ 只暂存并报授权请求 | in-bounds（强制性） | Git 纪律 |
| F-7 | 批量辅助（GLM）可选、不设实派下限 | 本片按起跑消息执行；与准则 §13.1.7「每片 ≥2 次」的字面差异以 §1.2 起跑消息为唯一落地依据，如实登记、不改准则 | 起跑消息 二 / 四 |
| F-8 | 主控可主动提示「建议升级主控模型」，但不得静默切换 | in-bounds（强制性） | §13.1.8；本片触及 spawn / 进程语义属第 1 类触发条件 |
| F-9 | 主控 ②→⑩ 切换 `DeepSeek V4 Pro (deepseek)`（High 档） | in-bounds（用户同轮授权，停点 1 裁定 e②；§13.1.8 第 1 类触发；升级非降级 ⇒ 无需 OB-37 登记；各环载体与额度不变，派单表如实记录切换） | 停点 1 裁定原文 |

- 定稿要求：⑥ 之后、⑦ 之前落定并进入 ⑦ 输入包（OB-48）；最终落点 = `docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/freedom-list.md`。
