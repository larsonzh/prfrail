# P105 停点 1 五项候选（主控回执原文）

切片：`LEDGER-COLUMN-DRIFT-FIX`（P105）。日期：2026-12-01。状态：**真实停点，等用户裁定 a–e；主控不自行决定**。

> 依据：起跑消息「〇 停点 1」与「九 回执要求」；方案书 = `01-arch/01-arch-design.md`；机器事实表落在 `tmp/P105-LEDGER-COLUMN-DRIFT-FIX/`（local-only，不进变更集）。

## 前置读数（步骤 0 实测）

- HEAD = origin = `733d3c5`，工作区在步骤 0 落盘前洁净；准则 v1.89 → 已升 **v1.90**；SELFTEST 820/820（未改断言）；三作用域（tree 已实测）`TOTAL_FAIL=0`；滚动窗口 v87 / v88 = 216 / 217（LF 计数）；ADR 48 / OB 153 / DR 20；顺延独立登记位 30（OB-153）→ 已补 **OB-154（第 31 次）**；tmp 顶层 `.gitkeep` + `gates-cache`。
- 底稿拆分实测：100 条 = 冻结快照 **15** + 活文档 **85**（27 份文档）；RC 合计（活文档）= RC-1 连带 48 / RC-2 8 / RC-3 26 / RC-4 2 / RC-5 1。

## a. 片名 / 规模 / 类型

- 候选：`LEDGER-COLUMN-DRIFT-FIX` / **M** / docs-only 修形片。
- 推荐：采纳。
- 风险：无（与起跑消息一致；步骤 0 已按此落台账与准则 v1.90）。

## b. 修形范围与修法（须给实际可修条数与逐文件清单）

- **实际可修 = 85 条，分布在 27 份文档**；排除集 = 冻结快照 15 条 + `evidence/**` + `tmp/**` + `schemas/`。
- **RC 处置映射（活文档）**：RC-1 连带 48 条零改动（只改 8 条分隔行）、RC-2 8 条（删切块空行 + 补齐块首短格行）、RC-3 26 条（A 转义）、RC-4 2 条（删行末重复格）、RC-5 1 条（拆回两行）；连带零改动合计 **56** 条。
- **9 vs 8 差异（必须提请裁定确认）**：P104 报告口径的「RC-1 只修 9 条分隔行」中，活文档侧只有 **8** 条（`directive-carrier-adjust{,_EN}` 第 6、73 行；`gates-ci-perf{,_EN}` 第 10、20 行），第 9 条在冻结件 `CHECKLIST_v63_EN:137` ⇒ 不修，其 7 条连带行成为重扫的**预期残留**之一。
- **逐文件清单（27 份）**：
  - RC-1（4 份）：`docs/validation/directive-carrier-adjust.md` / `_EN`（各 15 条连带、改 2 条分隔行）、`docs/validation/gates-ci-perf.md` / `_EN`（各 9 条连带、改 2 条分隔行）。
  - RC-2（2 份）：`docs/DELIVERY_DIRECTIVE.md` / `_EN`（各 4 条连带；删 1 处切块空行 + 补齐 1 条块首短格行）。
  - RC-3（20 份）：`docs/RFC-proofrail-unattended-ai-engineering-product.md`（3）、`docs/t027/A6_PRE_ANALYSIS.md`（1）、`docs/t027/B3A_RIG_DESIGN.md`（3）、`docs/t027/B3B_DESIGN.md`（1）、`docs/t027/REMAINING_SLICES.md` / `_EN`（各 1）、`docs/validation/directive-boundary-clarify.md` / `_EN`（各 1）、`docs/validation/directive-g9c.md` / `_EN`（各 1）、`docs/validation/directive-gates-patch.md` / `_EN`（各 1）、`docs/validation/ob-triage-assessment.md` / `_EN`（各 2）、`docs/validation/s0-spikes.md` / `_EN`（各 1）、`docs/validation/strategic-review-2026-11-02.md` / `_EN`（各 1）、`docs/DELIVERY_DIRECTIVE.md` / `_EN`（各 1，OB-138 行）。
  - RC-4（2 份）：`docs/validation/agentrunner-prod-patch.md` / `_EN`（各 1）。
  - RC-5（1 份）：`docs/t027/A6_PILOT_LAUNCH.md`（1 条拆回两行）。
  - 去重后 27 份（`DELIVERY_DIRECTIVE{,_EN}` 同时属 RC-2 与 RC-3）。
- 推荐：采纳（含 9 vs 8 口径更正）；**B 类改写本片不启用**（A 转义与 C 归一并存即足够，无需改写措辞）。
- 风险（Low，需裁定确认）：
  - **F-4 RFC 归属**：`RFC-proofrail-unattended-ai-engineering-product.md` 为兼容保留的建议书；按底稿属活文档、执行 A 转义。若裁定其属历史域 ⇒ 该 3 条改判排除、RC-3 递减为 23，活文档可修集改为 82、文档数 26。
  - **F-3 由来注记过期**：准则 §6.3 的 G1-a 由来段提到 `A6_PILOT_LAUNCH.md:269` 为既有例外；修后该前提消失，按 §11.1 不改写历史叙事，仅在报告登记闭合事实。
  - **F-5 A 转义渲染**：code span 内转义会显示反斜杠（P104 权威口径 + P100 先例，非本片新增偏差）。

## c. 升版

- 候选：MINOR **v1.90**（头部 + §0.3 新行 + §12.4 OB-154 行 + 本片修形触及的漂移行；零规则语义变更、零判据改动）。
- 推荐：采纳（步骤 0 已按此落盘 v1.90 头部与日志行）。
- 风险：无。

## d. OB-154 顺延登记

- 内容：试点继续顺延第 **31** 次（独立登记位；机械核对 = 最大第 30 次 OB-153），四要素 + 「不得作为先例」。
- 推荐：采纳（步骤 0 已双语落盘）。
- 风险：无（既定模式，OB-151/152/153 同构）。

## e. 模型与轮次

- 候选：⑦ `GPT-5.3-Codex (copilot)` **1 终审 + 2 复审（1+2）**、常规档；⑥ `MAI Code 2 Flash (copilot)` 必做 ≤3；⑤ `DeepSeek V4 Pro (deepseek)` 1+1（UI 档 Max）；批量辅助 `GLM-5.3-Flash (glm)` ≥2；盲审不抽；探针 0；**全部档位不得加轮**。
- 推荐：采纳。
- 风险：若 ⑦ 额度用尽仍有关键缺口 ⇒ 按停止条件 ⑤ 停下报终态（不申请加轮、不静默降级）。

## 停止条件自检（① 结束点）

- ① 无 Medium+ 设计风险（方案书 §6 判定 `DESIGN: DONE`）、与准则无冲突 ⇒ 不触发 ①。
- ②③④⑤⑥ 尚未发生。
- R = 0、D = 0。

## 待用户裁定

请逐项裁定 a–e（可整批采纳，或对 b 的 RFC 归属 / 9 vs 8 口径作单项裁决）。裁定返回后主控按裁定继续 ② → ⑩ 无人值守执行，命中停止条件即停；全程不执行任何 commit/push。
