# P115 `S2-MANAGED-IDENTITY` · freedom-list（步骤 0 初始落盘）

> 按 §1.7.3：本清单由主控在 ⑥ 之后、⑦ 之前作为编排工件定稿并落盘至固定路径 `docs/validation/evidence/P115-S2-MANAGED-IDENTITY/freedom-list.md`；⑧b 回写进验证报告；⑦ 终审复核审查输入包中的同一清单。本件为步骤 0 占位：只声明路径与初始基线，逐条选择待 ② 实现期按 §1.7.1 行使后登记。

| # | 行使自由度的选择 | 依据条款 | 边界判定 |
|---|---|---|---|
| F-0 | 本件于步骤 0 先落 `tmp/P115-S2-MANAGED-IDENTITY/`，⑧a 迁至证据包固定路径 | §1.7.3 留痕要求 | in-bounds（基线占位） |
| F-2 | 观测面身份 API 的形状偏离：设计 §3 原文为「`ProcessIdentitySpec` + probe 缝」，实现为导出入口 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(..., spec guard.ProcessIdentitySpec, token syscall.Handle)`（token = 调用方提供的受管身份主令牌句柄，0 = 本进程身份），未实现 ProbeFunc 闭包形态 | §1.7.1（契约已明确范围内的实现方式：设计只规定「带受管身份参数 + probe 测试缝」，令牌句柄不可出 guard 包 ⇒ 参数形态由调用方（子片 4 装配）经 guard 派生后传入，probe 缝以未导出注入变量承担 fault-injection 面） | in-bounds（⑧b 回写报告 §「变更概要」并交 ⑦ 复核；生产装配本片仍以 current 调用，零契约改动） |

- 初始基线：R = 0、D = 0；临时件落点 `tmp/P115-S2-MANAGED-IDENTITY/`（⑧c 前只增不删）。
- 逐条选择随实现进度追加；凡触 §1.7.2 任一项即停下升级，不得以 §1.7.1 名义继续。
