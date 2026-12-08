# P114 报告：`S2-STARTUP-RULING`（S2 启动裁定方案选型 · 设计完成 · 停于 ⑩ 不提交）

- 切片：`S2-STARTUP-RULING`（P114）· 分级 `[SLICE]` · 规模 M · 类型 = 评估 / 规划（docs-only）· 低风险
- 日期：2026-12-06 · 主控 = `DeepSeek V4.1 Flash (deepseek)` High · 停点 1 已裁定
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ②③⑧ Flash 载体 · ⑥ 经 ⑦ 确认跳过 · ⑦ `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1+2 · 盲审不抽 · 探针 0
- 基线：HEAD = origin = `a02365b` · 准则 v1.95 未升版 · 工作区改动仅台账一对与新增证据包

## 1 结论摘要

- **结论**：方案选型、S-G8 解锁判定式与五子片路线图已定稿；停点 1 已经用户裁定 a–e 整批采纳（含 BYOK 先行）。
- **未实现**：本片零代码、零契约、零 schema、零门表、零准则改动；S-G1 / S-G8 保持 `blocked`。
- **⑥**：按 §7.2 三条件成立跳过，经 ⑦ 独立确认 `YES`，额度未消耗。
- **⑦**：1 终审 + 1 复审用尽（`PASS WITH FIXES` → `RE-REVIEW: PASS`），0 Medium+。
- **R / D**：R = 0、D = 0；锚点漂移以校准值登记，不计 D（见第 7 节）。

## 2 停点 1 裁定转录

| 项 | 裁定 | 落点 |
|---|---|---|
| a | 方案选型 | 采纳 A 为主（A1 优先、A2 备选）+ B1 承担 host-auth 腿 + C 仅 Linux 对照；附加 BYOK secret 腿先行 |
| b | 可证伪断言 | 采纳 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 与四反例为子片 4 判据输入 |
| c | 路线图 | 采纳五子片；子片 1/4 试点留点名时裁定；第 7 问归入子片 3 协议先行评审 |
| d | 规模与 ⑦ 档位 | 本片 M / Codex 常规档 1+2；子片 1、3 保留 `gpt-5.3-codex` |
| e | 模型与轮次 | 本片配置不变；子片 1 主控升档仅预登记、不构成授权 |
| 指示 | 执行 | 裁定写入方案书 §8；子片 3 的「§7.4」笔误改为 `docs/DELIVERY_DIRECTIVE.md` §5.2/§7.5 |

## 3 方案选型

| 方向 | 机理 | 解除证明 | B2 衔接 | 成本 | 最高风险 | 结论 |
|---|---|---|---|---|---|---|
| A 独立托管身份 | 持久专用 OS 主体（A1 本地账户 / A2 AppContainer） | 观测改判受管主体令牌；DACL 全拒突变权 | 机器纪律部分复用；A2 继承 §8.3 | 中-高 | 凭据到达受管身份（host-auth 腿） | **主推荐** |
| B 受限令牌 per-run | 操作员身份 + 每 run 受限令牌（B1） | 每 run 派生 T 并以 T 实测判定 | B1 基本不复用 appcontainer-b2 | 中 | ACL 自动化与 owner 隐式权语义未证 | 作 host-auth 腿与加固层 |
| C S2 隔离宿主 | 隔离主机/VM 上的非 root 专用 uid | Linux 半面现状即可 | appcontainer-b2 不可复用 | 低-中 | 跨主机证据等价性；不解锁 Windows S-G8 | 仅对照验证宿主 |

- 主推荐：A1 优先、A2 备选；BYOK secret 腿先行解锁 S-G8 最小路径，host-auth 腿随 B1 落地（用户裁定原文见证据包 `03-stop1-ruling.md`）。

## 4 S-G8 解锁可证伪断言

**判定式**：`S-G8-unlockable := P1 ∧ P2 ∧ P3`

| 前置 | 定义与证据锚 |
|---|---|
| P1 | 受管身份/受限令牌机制实现于 guard 与装配注入面，装配路径真实使用 |
| P2 | 受管身份跑 guard 预检得 0 rights 且返回 nil；Step 6b 通过；真实 dispatch 发生 |
| P3 | P108 §4.3 七项验收口径可执行且逐项通过 |

| 反例 | 期望 |
|---|---|
| 守恒 | 给受管主体任一 mutation right ⇒ 仍 REFUSED、零 dispatch |
| 身份回归 | 受管令牌不可用 ⇒ 启动与 guard 均拒，绝不回落操作员令牌 |
| S1 同身份对照 | 操作员令牌复测 ⇒ 仍 REFUSED 且摘要不变 |
| 平台等价 | C 宿主证据不得写作 Windows 面证据 ⇒ 否则断言作废 |

- 本片不宣称 S-G8 已解锁；推翻条件见方案书第 4 节（受管进程仍用操作员令牌、判操作员令牌却返回 nil、ACL 供给后仍拒且归因不可复现、Step 6b 通过但七项任一不可执行）。

## 5 S2 实现子片路线图

| 序 | 子片 | 规模 | 依赖 | 试点候选标注 |
|---|---|---|---|---|
| 1 | `S2-MANAGED-IDENTITY` | M | 停点 1 裁定 + ADR-049 | 中等复杂度、行为变更、真门禁真审查满足；试点由用户点名时裁定 |
| 2 | `S2-ACL-PROVISION` | S/M | 子片 1 | 非实现面，试点待定 |
| 3 | `S2-IDENTITY-EVIDENCE` | M | 子片 2 | 触契约语义，⑦ 保留 `gpt-5.3-codex` |
| 4 | `S2-SG8-REVALIDATION` | M | 子片 1+2+3 | 判据落地满足；试点由用户点名时裁定 |
| 5 | `S2-PRE-REASSESSMENT` | S | 子片 4 | 评估类，不可作试点 |

- 依赖：1 → 2 → 3 → 4 → 5；子片 3 的契约修订走协议先行评审（`CONTRACTS.md:231` 与 `:233` 的域/向量扩法）。

## 6 状态与边界

- **S-G1 / S-G8**：保持 `blocked`；解锁入口 = S2 enforcement 真实接入 ⇒ S2 前重评（本片不执行）。
- **门表 / 准则 / 契约 / schema**：零改动；ADR 未新增；`docs/validation/s1-exit.md` 未触碰。
- **代码**：零改动；方案书引用的代码锚点仅为设计证据，不构成实施。
- **临时件**：`tmp/P114-S2-STARTUP-RULING/`，⑧c 前只增不删，收尾清零。
- **提交**：本片停在 ⑩，只暂存不提交；不 push、不做 gitee。

## 7 审查链记录

| 环 | 载体 | 轮次 | 结论 |
|---|---|---|---|
| ⑤ | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `PASS WITH FIXES`（1 Medium + 2 Low + 2 Info）→ r2 `RE-PREVIEW: PASS` |
| ⑥ | — | — | §7.2 三条件成立，经 ⑦ 确认 `YES` 跳过；原文见下方单行 |
| ⑦ | `independent-reviewer` + `GPT-5.3-Codex (copilot)` | 1+1 | r1 `PASS WITH FIXES`（1 Low + 1 Info）→ r2 `RE-REVIEW: PASS` |

- ⑥ 跳过：§7.2 三条件成立（仅文档与台账、无代码/schema/脚本语义、不涉状态机/门禁判据/证据模型/角色授权），经 ⑦ 独立确认 `YES`，⑥ 额度未消耗。
- ⑤ 额度用尽后主控按 ⑤ r2 的两条 Low/Info 自行修正（补 `docs/DELIVERY_DIRECTIVE.md` 前缀、补 BYOK 引用行），按纪律交 ⑦ 复审确认；⑦ r1 另以实测把 `:326` 校准为 `:325-:327`。
- 锚点校准（③）：P108 §3.1 的 `runtime_agent.go:1488` 实测漂移为 `:1502/:1505`；裁定的 `CONTRACTS:229` 实测 `:228`；F6 的 `observeDomain` `:775` 校准为 `:768`；F3 的拒绝链经两次独立实测保持 `:295/:304/:309/:325-:327/:376`。
- 审查原文逐字归档：证据包 `04-reviews/` 四件（⑤ r1/r2、⑦ r1/r2）；裁定原文 `03-stop1-ruling.md`。

## 8 机械读数与门禁

- `SELFTEST`：`PASS 820/820`（本片不改 `tools/gates/**`）。
- 三作用域（`--all --skip-base`）：`tree` / `index` / `ci` 均 `TOTAL_FAIL=0`；本地 `ci` 读数作用于上一提交，真实 ci 范围待推送后产生。
- 双语六形状：报告对由生成器逐行配对写入，行数、标题行号序列、粗体数、管道数、空行数、反引号数逐项相等。
- numstat 对称：台账对逐对相等、主提交变更集内报告对 `123/0` 对 `123/0`；`G4b` 报 `newCjk=403`、`unknown=[]`。
- ⑧c 全树编码：`tracked=5878`、`text=5779`、`binary=90`、`violations=48`（全部位于冻结证据包；非冻结主树与 P114 新增件均为 0）。
- 提交与 CI：主提交 `5bd493e`，CI run `48040465765` 双腿 success；两腿 `SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=16`、`TOTAL_FAIL=0`；包级 ok：ubuntu 21（Test 15 + Race 6）、windows 15；`FAIL` 0。
- 边界零触：改动路径集限定为台账一对、本报告对与 P114 证据包；`internal/**`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/`、`tools/gates/**`、`docs/validation/s1-exit{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`、`docs/t027/CHECKLIST_v96.md` 零出现。

## 9 结论

- 停点 1 裁定已完整落盘；方案选型与路线图可交子片 1 起跑时复用；S-G8 维持 `blocked`，解锁判定式为子片 4 的判据输入。

DOCS: DONE

## artifacts

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/s2-startup-ruling.md	repo
docs/validation/s2-startup-ruling_EN.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/00-briefing.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/02-stop1-candidates.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/03-stop1-ruling.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/MANIFEST.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/SHA256SUMS.txt	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/freedom-list.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/input-list.md	repo
```
