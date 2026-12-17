# P127 停点 1 候选裁定事项（① 方案书完成后 · 2026-12-17）

- 方案书：`tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/01-design/01-design-plan.md`（421 行 / 26,856 字符）
- 主控：`DeepSeek V4.1 Flash (deepseek)` Max（全程一档）
- ① 载体：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读
- 性质：真实停点；裁定权在用户；主控只给推荐 + 风险标注，不自行决定。

## a 三缺口实现方案（含三项子裁定）

推荐：采纳方案书总体形态。三项子裁定：

| 子项 | 推荐 | 备选 | 风险标注 |
|---|---|---|---|
| a-i 选择面形态 | **A：门禁 + 管道，不加 CLI 旗标**（`cli.go` 零改动，生产构造保持 `current`；`ExecuteAgentRunnerRun` 在 Step 0 前评估 C1 三前置，任一缺失 fail-closed 且零足迹、不静默降级） | B：`prfrail run --identity <kind>` 旗标（与 ADR-052「不引入 K3.1 对照案 CLI 旗标设计」登记冲突，需另行裁定；本机前置三恒假 ⇒ 暴露恒拒绝旗标） | 中（契约字面允许两形态；A 与 ADR-052 登记一致） |
| a-ii 令牌租约 | **单一 run 级令牌租约**（`guard` 新增 `DeriveManagedIdentityToken`/`CloseManagedIdentityToken`；`ProcessSpec.IdentityToken` 借用句柄，借出不拥有、current+非零句柄拒绝；观测与全部串行 spawn 共用同一主令牌，run 结束关闭） | 两次派生同源同绑定（guard 改动面更小；与 P126 §7.3 建议 1「单一令牌租约」有差异，须报告如实登记） | **Medium+**（R-1：guard spawn 路径引入借用令牌句柄，属句柄机器；需 ② 深审 + ③ 契约事实核对覆盖；三重防线 = 借出不拥有 / current+句柄拒绝 / 观察时形状钉住） |
| a-iii 身份域摘要体 | **`kind + "\n" + 槽行`** 于 `:1` 域（把身份种类钉进摘要，restricted 与 dedicated 同 SID 也永不互认） | 不加 kind 前缀（残留在同 SID 异 kind 边角互认风险） | 中偏低（新形状决策；预期登记 ADR-053；不扩判定单元、不加槽） |

方案书覆盖：A1–A5 / B1–B2 / C1 覆盖矩阵（§5，逐条实现/不实现 + 守恒声明）；P126 §7.3 3 High + 2 建议逐条应对（§6）；R-3 记录类分档触碰 launch/terminal 生产门（中风险，机械替换 + 14 处测试字段迁移，Unix 行为不变）。

## b 守恒与测试计划

推荐：采纳。要点：CONTRACTS 对零 diff 断言；既有 fail-closed 句只引用；既有锚不迁移（`omitempty` 字节恒等）；`:2` 域常量与摘要路径零改动、`:1` 不升版；`current` 四槽摘要接线前后字节恒等；三态五面测试；解析器三要件可证伪矩阵；Windows 非提升 restricted 面实机证据；UNCOVERED 口径（提升腿引用 P124 不重测、无 VM/探针 0）；DR-23 观察口径（同断言串只登记不修）。
风险：低。

## c 波及面与文档同步清单

推荐：采纳。代码改动清单 §9.1（console / adapters / guard + 测试；`cli.go` 在推荐 A 下零改动）；文档同步 §9.2（报告对、证据包、台账 P127 段、DEV_PLAN P1.9、ADR 预计 ADR-053、准则 §12.4 预期零 OB）；显式「不动」清单 §9.3（CONTRACTS、准则正文、门表、CHECKLIST_v107 及更早、P124–P126 报告对与证据包、schemas/fixtures 157、tmp/P124-*、README、SECURITY.md、tools/gates/**、sessbridge 仓库）。
风险：低。

## d 环境确认

确认：Windows 本机、非提升、不开 Ubuntu VM、不开网络代理（推送 SSH、gh 直连）、探针 0、无提升腿（UNCOVERED 引用 P124 §5，不重测）。
风险：无。

## e 试点确认 + 模型与轮次确认

确认：ADR-051 双轨① 序列已终结 ⇒ 非试点、无顺延（试点顺延独立登记位维持第 33 次不动）；模型与轮次照起跑消息（① 1+1、② 必派、③ 必派 ≥1、⑤ 1+1、⑥ ≤3、盲审 1、⑦ Sol Max 1+3 + Neon 交叉 1、GLM ×3、⑧ 实派、探针 0），只确认不升档、不加轮。
风险：无。

## 停止条件

1. 方案书 Medium+ 设计风险未获裁定前不进实现（R-1 即此列）。
2. 实现连带需改 `SECURITY.md` 信任边界叙述 ⇒ 停报，不自行改。
3. ⑤⑥⑦ Medium+ 原位重跑未清零；R 达 2；临时件 D 达 3；⑦ 额度用尽。
4. G4b 新字无法改写规避；DR-23 再现同断言串只登记不修；主控连续漂移 ≥2 次 ⇒ 停报升 V4 Pro。
