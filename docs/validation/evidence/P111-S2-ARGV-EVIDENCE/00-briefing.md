# P111 `S2-ARGV-EVIDENCE` 步骤 0 简报（2026-12-04）

## 切片标识

| 项 | 值 |
|---|---|
| 编号 | P111 |
| 标识 | `S2-ARGV-EVIDENCE` |
| 类型 | 协议先行 + 行为变更实现 |
| 分级 | `[SLICE]` |
| 规模 | M |
| 风险 | 高（触协议语义） |
| 主控 | `DeepSeek V4.1 Flash (deepseek)` High（起跑档，全程不升档） |

## 目标

兑现 `docs/CONTRACTS.md:230` 的 run 侧 argv 摘要记录义务（P109 遗留项；承接触发 = 验证片 `S2-SG8-VALIDATION` 起跑前必须处理）。按 §1.4 协议先行次序落地：

1. 修订 `docs/CONTRACTS{,_EN}.md`：`CN:230`（argv 脱敏记录口径）与 `CN:251` / `EN:245`（launch-intent / identity 二文件协议字段清单加 argv 摘要字段）；
2. 同步 `schemas/**` 与 `testdata/contracts/**`（范围待停点 1 c 裁定）；
3. run 侧实现：launch-intent / identity 字段填充 + 脱敏（P109 判定的三条落点）；
4. 聚焦测试；
5. 文档回写。

## 步骤链

0 → ① 方案书（字段口径 / 脱敏口径 / 域与摘要设计）→ **停点 1** → ② 落稿（CONTRACTS 双语 → schemas → fixtures → 实现 → 聚焦测试）→ ③ 核对 → ④ 门禁 → ⑤ 预审 → ⑥ 必做 → ⑦ 终审 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存，不提交）。

## 模型与轮次（起跑一次性设定）

- ① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（UI Max）1 读
- ② `prfrail-implementer` + Flash
- ③ `prfrail-tester` + Flash
- ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（UI Max）1+1
- ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 必做 ≤3
- ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` 深度档 Max 主读 + `Gemini 4 Neon (copilot)` Extra High 交叉复核，高风险 1+3（Sol Max 取档 = 本片起跑消息同轮授权）
- ⑧ `prfrail-documenter` + Flash
- GLM 可选不设下限；盲审不抽；探针 0；全档不得加轮

## 步骤 0 锚点实况（2026-12-04 实测）

| 项 | 实测值 |
|---|---|
| HEAD | `42ab827` |
| origin/main | `42ab827` |
| porcelain | 空（0） |
| 准则版本 | v1.94（本片预计不改） |
| tmp 顶层 | `.gitkeep`、`gates-cache` |
| SELFTEST | 820/820（快照锚点，④ 复核） |
| 机械读数 | ADR 51 / OB 156 / DR 20 / 试点顺延登记位 33（序列已终结） |

## 边界

- 只做 `:230` 义务的契约 + 实现。
- 不执行：真实候选端到端、S-G8 验证本体、S2 前重评（后续子片）。
- 不 commit / 不 push；不做 gitee；全档不得加轮。

## 停止条件

任一命中即停下报终态：

1. 方案书出现 Medium+ 设计风险或与准则 / 契约冲突；
2. ⑤⑥⑦ 报 Medium+ 且原位重跑后仍未清零；
3. R 达 2；
4. 临时件 D 达 3；
5. ⑦ 额度用尽；
6. 主控连续漂移 ≥2 次。
