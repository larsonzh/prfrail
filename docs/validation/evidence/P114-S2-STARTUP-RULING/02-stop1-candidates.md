# P114 停点 1 裁定材料（五项候选）

> 性质：**真实停点（已裁定，2026-12-06）**。以下每项给出 ① 的推荐与风险标注；**裁定权在用户**，主控不得自行决定。方案书原文见 `01-arch-design.md`（① 首行 `DESIGN: FINDINGS`，因存在须用户确认的 Medium+ 候选路径风险）。

## a 方案选型

| 方向 | 机理要点 | 对恒拒的解除 | B2 衔接 | 成本 | 最高风险 | ① 推荐 |
|---|---|---|---|---|---|---|
| A 独立托管身份 | 持久专用 OS 主体（A1 本地专用账户 / A2 持久 AppContainer） | 观测改判受管主体令牌；DACL 对主体全拒突变权 | 机器纪律部分复用；proxy 可直接复用；A2 继承 B2 §8.3 候选兼容性 High | 中-高 | 凭据到达受管身份（host-auth 腿）Medium+ | **主推荐（A1 优先、A2 备选）** |
| B 受限令牌 per-run | 操作员身份 + 每 run 受限令牌（B1） | 每 run 派生 T，DACL 拒 T 的受限 SID；以 T 实测判定 | B1 基本不复用 appcontainer-b2；proxy 可直接复用 | 中 | per-run ACL 供给自动化 Medium+；owner 隐式权压制语义未证 Medium+ | 作 host-auth 腿与后续加固层 |
| C S2 隔离宿主 | 隔离主机/VM 上非 root 专用 uid | Linux 半面现状即可（owner ≠ 受管 uid） | appcontainer-b2 不可复用；proxy 可直接复用 | 低-中（仅验证） | 跨主机证据等价性误读 Medium+；**不能解锁 Windows S-G8** | 仅作 Linux 对照验证宿主 |

- ① 主推荐 = **A 为主（A1）+ B1 承担 host-auth 腿与加固 + C 仅验证宿主**；理由六条见方案书 §3。
- 表中「proxy 可直接复用」均指**设计层面**（未在 A/B 下实测）。
- 替代选项：以 B 为主（凭据零成本、但 per-run SID 不可回访、证据链弱于 A）。

## b S-G8 解锁可证伪断言

- 判定式：`S-G8-unlockable := P1 ∧ P2 ∧ P3` —— P1 机制落地、P2 恒拒解除实证（0 rights + nil + Step 6b 通过 + 真实 dispatch）、P3 七项验收口径可执行且通过。
- 反例四类：守恒（给权即拒）、身份回归（令牌不可用即拒、不回落操作员令牌）、S1 同身份对照（摘要仍 `sha256:3bc7b850…7fe5eb`）、平台等价（C 证据不得写作 Windows 证据）。
- 推翻条件：受管进程实际仍用操作员令牌 / guard 判操作员令牌却返回 nil / ACL 供给后仍拒且归因不可复现 / Step 6b 通过但七项任一不可执行。
- 推荐：采纳为复验片（`S2-SG8-REVALIDATION`）的判据输入；**本片不宣称 S-G8 已解锁**。

## c S2 实现子片路线图

| 序 | 子片 | 规模 | 依赖 | 试点候选标注 |
|---|---|---|---|---|
| 1 | `S2-MANAGED-IDENTITY`（身份/令牌形态落地） | M | 停点 1 裁定 + ADR-049 | 中等复杂度 / 行为变更 / 真门禁真审查均满足；`[PILOT]` 与否由用户裁定 |
| 2 | `S2-ACL-PROVISION`（ACL 供给机器纪律） | S/M | 1 | 非实现面；待定 |
| 3 | `S2-IDENTITY-EVIDENCE`（身份进冻结锚，契约先行） | M | 2 | 触契约语义，⑦ 档位见 d |
| 4 | `S2-SG8-REVALIDATION`（七项口径 + 反例） | M | 1+2+3 | 判据落地满足；试点由用户裁定 |
| 5 | `S2-PRE-REASSESSMENT`（S2 前重评建议） | S | 4 | 评估类，**不可作试点** |

- 推荐：采纳该次序与命名；续接 P108 §5（装配→验证→重评）。

## d 规模与 ⑦ 档位确认

- 本片 = M 档（docs-only 评估/规划），⑦ = `GPT-5.3-Codex (copilot)` 常规档 1+2（与起跑消息一致）。
- 后续子片 1/3 为代码 / 契约语义片 ⇒ 按预算策略 ⑦ 应保留 `gpt-5.3-codex`（非 V4 Pro）；是否取深度档由用户在子片起跑时裁定。

## e 模型与轮次

- 本片起跑配置（已生效，不再变更）：主控 `DeepSeek V4.1 Flash (deepseek)` High；① / ⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1；②③⑧ = Flash 载体（`prfrail-implementer` / `prfrail-tester` / `prfrail-documenter`）；⑥ 跳过（§7.2 三条件成立，经 ⑦ 确认）；⑦ 常规档 1+2；盲审不抽；GLM 可选；探针 0。
- 待裁定：子片 1 属底层 spawn / 令牌语义（§13.1.8 第 1 类触发），其主控档位是否升 V4 Pro 需子片起跑同轮授权。

## 附：本片现状（停点 1 时点，裁定前快照）

- 步骤 0 完成：锚点核对全绿（HEAD/origin `a02365b`、porcelain 0、v1.95、SELFTEST 820/820、tree `TOTAL_FAIL=0`、ADR 51 / OB 157 / DR 21 / 顺延 33、tmp 两件）。
- 台账 P114 双语段已落盘（各 `+22/-0`，numstat 对称）；三件临时件已落盘。
- ① 已产出（`DESIGN: FINDINGS`）；②③④⑤⑥⑦⑧a⑨⑧b⑧c⑩ 尚未开始，等待裁定。
- **历史快照**：本附段记录裁定前状态；当前状态见方案书 §8 与台账 P114 段。裁定原文的 BYOK 先行附加见方案书 §8-a。
