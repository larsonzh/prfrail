# P114 输入清单（步骤 0）

| # | 路径 | 用途 | 状态 |
|---|---|---|---|
| 1 | `docs/validation/s2-enforcement-prevalidation.md` | P106 六项前置结论、H-1 / H-3 判语、OB-59 三方向交接 | 已读（全文） |
| 2 | `docs/validation/s2-sg8-validation.md` | P112 方向 2 裁定、方向 1 移交、S1 同身份恒拒实证 | 已读（全文） |
| 3 | `docs/validation/s2-enforcement-hookup.md` | P108 §5 S2 路线图、ADR-049 立项与四要素 | 已读（全文） |
| 4 | `docs/ADR_REGISTER.md`（ADR-044 / 045 / 047 / 048 / 049 / 050 / 051） | 决策记录与已裁边界 | 已读（相关行） |
| 5 | `docs/DELIVERY_DIRECTIVE.md` §12.1 / §12.2 | 试点选择标准、顺延条款、双轨优先规则 | 已读（区间） |
| 6 | `docs/SECURITY.md` §1 / §2 / §4 | 信任边界（S1 同身份不是沙箱）、写权限矩阵、网络默认拒绝 | 已读（全文） |
| 7 | `internal/adapters/agent_runner_policy_write_guard.go`（头部注释） | 恒拒机理自述：S1 上受管身份即操作员身份 | 已读（头部） |
| 8 | `docs/validation/B2-EXTERNAL-ENFORCEMENT.md` §1 / §2 / §8 | B2 定案（外部 OS 强制）、AppContainer + 白名单代理架构、已知限制 | 已读（区间） |
| 9 | `docs/t027/CHECKLIST_v96.md`（S-G8 行与层 1 队列） | S-G8 现状与解锁入口 | 已读（区间） |
| 10 | `docs/validation/p57-closeout-assessment.md` §4.2（S-G1 / S-G8 定义） | 门语义：S-G1 = 真实候选启动并计费；S-G8 = 受监督路径端到端 | 已读（相关行） |
| 11 | `docs/validation/s1-exit.md` §RFC §14 S1 Exit | 门表锚与 P71 适用性说明 | 已读（区间） |
| 12 | `docs/t027/REMAINING_SLICES.md` P112 / P113 段 | 台账体例与上片收口事实 | 已读（区间） |

## 关键事实摘录（供 ① 使用，均来自上列输入）

- 恒拒机理：装配 Step 6b 冻结策略后调用管理身份写入证明；S1 上受管身份 = 操作员身份且策略目录由装配自身创建 ⇒ 所有者持突变权 ⇒ 证明不可能成功 ⇒ fail-closed 拒绝、零启动（`agent_runner_policy_write_guard.go` 头部注释）。
- 拒绝链：`runtime_agent.go:295` permit → `:304` run-root 标记 → `:309` replay store → `:326` snapshot store → `:376` Step 6b 冻结 → `:465` Step 8 引擎；拒绝位于 permit 与引擎之间。
- 观测口径：`CONTRACTS.md:233` 摘要域 `proofrail:agent-runner-policy-write-guard:2`，四槽 `[策略目录 | 父目录 | 制品 | 锚]`；P112 实测 name / handle 两形态同摘要 `sha256:3bc7b850…7fe5eb`，策略目录与父目录各 5 项突变权。
- B2 定案：受管进程在零网络能力 AppContainer 中，唯一出口 = `127.0.0.1:39877` 白名单代理；回环豁免无端口粒度；代理出网属边界外；白名单非穷尽。
- B2 §8.3：候选 1.0.83 在零能力容器内取得模型列表后报「工作区不可访问」，已排除 ACL ⇒ 候选自身在零能力令牌下的行为，B4/B5 不得假设候选可在零能力边界内完整运行。
- B2 §8.4：自建客户端无法完成令牌交换（403）⇒ 计费证据须官方客户端。
- ADR-044：`Sandbox` 接口提前到 S1，Windows 包装 + fail-closed 空实现 + 最小调用点同片落地。
- ADR-045：S1 不做真实 CLI 端到端；S-G8 保持 blocked 直到 S2 enforcement 接入。
- ADR-049：S2 首个实现子片 = 真实候选装配；硬边界 = 不触门表，不追溯改写 ADR-045。
- S-G1 = 「CLI 可真实启动经准入的 AI 候选并计费」；S-G8 = 「受监督路径可在真实 CLI 与真实候选下端到端运行」；两者同源解锁。
- 试点：ADR-051 双轨① 成立、顺延序列终结；S2 装配片曾为 `[PILOT]` 达标片。
