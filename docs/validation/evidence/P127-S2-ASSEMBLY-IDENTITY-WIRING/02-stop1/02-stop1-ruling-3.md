# P127 M2 终裁转录（用户 2026-12-17 · 第三轮）

> 性质：用户直接裁定；照录要点，不由主控自判。

## 一 接受 Sol r5 停报事实

M1/M3/M4 已闭环、仅余 M2；未加轮、未执行 Neon，执行合规。

## 二 处置 = 整改 M2 + Neon 交叉核（额度内，不加 Sol 轮）

1. ② 临时升档整改 M2（用户直接裁定，仅限本单）：
   - 载体 = `prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`；
   - 范围 = M2 单：机器 SID 归属判定替代 `PolicyAccountDomainInformation` 语义依赖（账户 SID 域组件 == 本机机器 SID ⇒ 本机账户；否则拒绝 fail-closed）+ 域账户反例回归测试（域 SID ≠ 机器 SID 拒绝、本机账户通过、无法解析拒绝）+ IDE 告警清理（删除 `managedAgentPolicyDomainWriteProofBody` 残留、平台变体未用参数以 `_` 钉住消告警）；
   - §1.7.4 五要素：触发 = Sol r5 余 M2（域控制器身份归属边界）且 ② Flash 两轮整改未闭环；裁决人 = 用户；日期 = 2026-12-17；理由 = M2 为安全语义级单点修复，升档提高边界完整性；依据 = 本裁定；
   - 登记 = ADR-054（体例同 ADR-032：② 位临时升 V4 Pro、位别偏离、不得作先例、仅本单有效、完成即回退 Flash；ADR max 52→53（ADR-053 三子裁定）→54（本授权），随文档阶段一并落盘）；
   - 本单完成后 ② 回退 Flash；后续任何新整改轮次不自动继承本授权。
2. ③ 补验 M2 整改面；④ gofmt/build/vet/test 全绿 + GOOS=linux + npm 157 + SELFTEST 849 起 + tree TOTAL_FAIL=0。
3. Neon 交叉 1 读（起跑已授权、额度内、本裁定明确启用）：输入 = M2 整改 diff + r4/r5 原文 + 关联测试，并做终态整体交叉核（M1/M3/M4 整改面抽查）。
4. Neon 报 Medium+ ⇒ 终态停报交用户，不再任何轮；Neon PASS ⇒ GLM ×3 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报授权（2 commit + 2 push，仅 origin SSH）。
5. 合规登记（随文档阶段落地）：§12.4 同类额度例外块挂账（P127 / ⑦ / r5 收窄 / F-17 / 不得作先例）；若 Neon 后停报 ⇒ 按 §7.8.5 五字段登记停止决策 OB（OB max 163→164）；ADR-053（三子裁定）+ ADR-054（② 位升档）照本裁定登记；报告如实记 7 轮整改与 r1–r5 收敛轨迹。

## 三 边界重申

⑩ 前禁止 commit/push；`tmp/P124-S2-SG8-REVALIDATION-2` 保留不动；本片不再有任何 Sol 轮；② 升档授权仅限本 M2 单。
