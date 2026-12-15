# P124 停点 1 裁定材料（五项候选）

> 性质：**真实停点（待裁定，2026-12-15）**。以下每项给出 ① 的推荐与风险标注；**裁定权在用户**，主控不得自行决定（§1.7.5）。方案书原文见 `01-plan/01-revalidation-plan.md`（① 首行 `DESIGN: FINDINGS`，因存在须用户确认的 Medium+ 结构风险）。

## a P2/P3 执行途径

| 候选 | 内容 | 与零契约边界 | 风险 | ① 推荐 |
|---|---|---|---|---|
| a1 现状复验 | 零生产实现；预检 + ① `ai check` + 四反例 + ③–⑦ 结构性归因 | 不冲突 | P2 必 false（Step 6b current-only + Windows 耐久门 + Linux 非 current 拒绝） | **推荐（基线）** |
| a2 仅补生产选择面 | `cli.go` 加旗标/配置设 `Identity`，不触 Step 6b | 不冲突但推翻 P123 R-2「不加 CLI 旗标」 | 仍在 Step 6b 被 current 观测拒绝；P2 不前进 | 可选，不推进 P2 |
| a3 选择面 + Step 6b 身份感知 | 装配期派生令牌 + `observeDomain` 身份化（另需契约协议先行 + durability 升级） | **冲突**（`CONTRACTS.md:231` 明写后续子片协议先行） | 高；即便全做，Windows `RecordRequest` 仍拒 ⇒ 仍零 dispatch | ❌ 本片不推荐；建议另立协议先行子片 |
| a4 测试与实验面驱动 | 实跑 P116 排练 + P115/P123 身份测试面 + 钉住观察判定面；零生产改动 | 不冲突 | 低；非 Step 6b 通过，仅证据补强 | **推荐（与 a1 组合）** |

- ① 推荐 = **a1 + a4**。关键实读：`runtime_agent.go:380`（Step 6b）先于 `:499`（Step 8）；`agent_runner_policy.go:768/:775` 仍 current wrapper；`CONTRACTS.md:231` 契约边界；`agent_runner_replay_store.go:386-:387` + `_windows.go:5-8` 耐久门；`guard/process_linux.go:63-:69` 非 current 拒绝。

## b 七项口径逐项执行计划 + 四反例全量计划

- 七项：按方案书 §3 四列（环境 + 命令形态 + 实测读数 + 判定）；① `ai check` 1 探针；② BYOK 零探针 R-1；③–⑦ 结构性不可执行（fail-closed 归因，不写作通过）。
- 四反例全量：① 守恒（提升腿 `TestP116AclRehearsalWindows`）；② 身份回归（P115 + P123 T-L1/L2 + A1 双腿）；③ S1 同身份对照（按「同实例确定性 + 拒因恒同」，显式标注跨实例摘要恒等结构性不可行、ce3-03 根因）；④ 平台等价（Windows 本机面，无 VM/跨主机等价声称）。

## c 探针预算分配

| 用途 | 计划 | 缓冲 | 说明 |
|---|---|---|---|
| ① host-auth `ai check` | 1 | 1（仅网络抖动，不自动重试） | 预检绿才发出 |
| ② BYOK | 0（若裁定供给凭据 ⇒ 1） | 0 | 默认 R-1 precheck |
| ③–⑦ / 四反例 | 0 | 0 | 结构性不可执行 / 本地测试 |
| 合计 | **1（默认）** | — | 额度 20，余 19 不自行动用；超 20 停报追加 |

## d 环境与提升腿

- Windows 本机；Go 1.22 工具链；不开 Ubuntu VM、不开网络代理；连通性预检先行（不可达即停报用户）。
- 提升腿（用户本人执行一次、命令包一次回传）：s2-acl 四脚本 + `TestP116AclRehearsalWindows` + A1 双腿 + guard-a1；成对 apply/revert、残留零；判据 = elevated-summary `ok=true`、exit 0/0、`pfrail_t_` 与凭据残留 0。
- 波及面（推荐 a1 + a4）：报告对 + 证据包 + 台账 + DEV_PLAN + cjk-newwords（按需）；若停点含生产选择面才加 `internal/console` 或 adapters 一处 Go 实现。零改动清单见方案书 §6。

## e 试点确认 + 模型与轮次确认

- ADR-051 双轨① ⇒ 本片**非试点、无顺延**、不声明试点指标。
- 模型轮次照起跑：主控 Flash Max 全程一档；①⑤ V4 Pro 1+1；⑥ MAI ≤3；⑦ Sol Max 1+3 + Neon 交叉 1；盲审 1；GLM ×3；③/⑧ 实派；探针 20。**只确认，不升档、不加轮。**

## 附：推荐摘要（不自行决定）

- a = **a1 + a4**（现状复验 + 测试/实验面证据补强；零生产实现）。
- b = 照方案书 §3/§4 全采（结构性归因不得冒充通过）。
- c = ① 1、其余 0、缓冲 1，余 19 保留。
- d = Windows 本机 + 提升腿用户执行一次回传。
- e = 非试点无顺延 + 不升档不加轮。

> 风险标注：R-1 P2 双平台结构性不可达（Medium+）；R-2 a3 触契约先行冲突（Medium+）；R-3 durability 升级属协议先行（Medium+）；R-4 提升腿窗口（Medium）；R-5 反例③口径（Medium）；R-6 探针连通性（Medium）。停止条件 ① 命中（方案书含 Medium+ 结构风险），故本处停于停点 1 等裁定。
