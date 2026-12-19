# P131 停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）

> 性质：停点 1 真实停点。本节为起跑消息规定的五项候选 + ① 方案书要点 + 推荐与风险标注；采纳权在用户。

| 候选 | 内容（要点） | 推荐 | 风险标注 |
|---|---|---|---|
| a 重评方案三子项 + ⑦ 档位两案 | ① S-G5 第二步（S1 Exit 整体批准）备料：P80 §7 四前置逐门核对（S-G1 重评通过 / S-G8 重评通过 / T027 完成 / AT-23 整体通过 / 独立安全评审已补评）+ 批准前置清单 + 四要素登记形态；② S-G7 可达性重评：P80 §7 口径「不重评、S1 内保持不可达」现状核对；③ S-G8 复验面：判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` 复验 + 七项口径 + 四反例 + 推翻条件四条（只读既有证据、探针 0）；另 P127 三前置真值（真/假/假）到 P124 §3 P1/P2/P3 的映射；**⑦ 档位两案**：案 A = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+4 + `Gemini 4 Neon (copilot)` Extra High 交叉复核 1 读（同环，P124 / P125 同型高风险轮）；案 B = `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1+4（P121 先例） | **采纳三子项方案（照 ① 方案书）**；**⑦ 推荐案 A**（触身份 / ACL / 协议语义的深水轮，§5.2 排除句禁止 `gpt-5.3-codex` 单独承担；P124 / P125 先例；§7.5 v1.98 高风险行额度 1+4 恰可容纳）；案 B 若选须按 OB-37 元规则登记（不得作先例）并如实标注独立性 / 判级门槛风险 | 案 A：成本高（Sol 200/1000、Neon 300/1500 Credits/1M；P87 四读实测 Sol 67.9 / Neon 493.4）；Neon 交叉仅 1 读、Medium+ 时按 §7.8.5 停报。案 B：触碰 §5.2 排除句字面。；两案共用：盲审另计 +1；⑦ 档位启动前一次性锁定、不得中途升档 |
| b 双语等价与守恒计划 | 六形状全等 + numstat 对称（报告对、台账 P131 段、DEV_PLAN P1.9 各 `+N/-0` 对称）；G4b 新字预写规避（unknown 即改写、绝不扩白名单）；G6-4 禁「数字 + 行」措辞 | **采纳** | 低；机械门禁可核 |
| c 波及面与文档同步清单逐项核对 | 必改：报告对 `docs/validation/p131-s2-post-reassessment{,_EN}.md`、证据包 `docs/validation/evidence/P131-S2-POST-REASSESSMENT/`、台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P131 段、`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P131 条目（§1.8.2 产品任务登记口径）、ADR（按需预期零）、`tools/gates/cjk-newwords.txt`（按需）；不动清单逐项（CONTRACTS、门表 `docs/validation/s1-exit{,_EN}.md` 零改动、v111 及更早快照冻结、P124–P130 报告对与证据包冻结、准则零改动、schemas/fixtures 157 不变、README、SECURITY、`tools/gates/**` 判据本体、sessbridge）；门表零改动五件机械证据照 P125 §6 | **采纳** | 低；五件机械证据 + ⑨ 门禁复读 |
| d 环境确认 | Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿；提升 dedicated 面不重测（口径并存见下） | **确认** | 低 |
| e 试点确认 + 模型与轮次确认 | ADR-051 双轨① ⇒ 非试点、无顺延（登记位第 33 次不变）；模型与轮次照起跑一次性设定：主控 Flash Max、①⑤ V4 Pro 1+1、② 预期不派、③ Flash 必派 ≥1（G7-g）、⑥ MAI ≤3、⑦ 停点 1 锁定、盲审必抽 1 次（触「身份」语义，⑦ 前、不附清单、另计 +1、常规档 Codex）、⑧ Flash 实派、GLM ×3、探针 0；按比例窗口不叠加（P131 = 归零后新窗第 2 片未满 4） | **确认** | 低 |

## ① 方案书（DESIGN: FINDINGS）提请用户一并裁定的两项

1. **提升 dedicated 面口径并存（Medium 风险标注）**：P124 §5 反例① 写「提升 dedicated 面……待用户执行回传」（P125 / P127 沿用 UNCOVERED 引用口径）；而 P124 §9 异常表与 v111 §二 注记写「2026-12-17 提升腿回传成功（ok=true、三腿 exit 0/0/0、guardA1Pass=7、skipFound=false、残留零、isolatedCleaned=true）」。① 建议：本片反例① 提升面照录 P124 §9 回传成功事实并并列标注 P124 §5 / P125 / P127 的 UNCOVERED 引用口径，不重测、不写新的 PASS / UNCOVERED 结论；是否把「提升面 UNCOVERED」翻转为「已回传成功」交用户裁定。
2. **判定式映射防误读（Medium 风险标注）**：P127 三前置（① Step 6b 身份感知观测已接入 = 真；② ACL 供给纪律生效且准入经身份观测域证明 = 假；③ 发布耐久 proven = 假）与 P124 §3 的 P1 / P2 / P3 **同名不同体**；① 方案书给出映射：P127 ① 只把 P1 的观测接入子面转真，「装配路径真实使用」子面仍假（生产构造保持 current、`cli.go` 零改动）⇒ P1 整体仍不成立；P2 / P3 仍不成立 ⇒ 判定式仍 = false。请确认该映射口径。

## 推荐汇总

- a：三子项方案采纳；⑦ 推荐**案 A**（Sol Max 1+4 + Neon 交叉 1）；b / c / d / e：采纳 / 确认。
- 风险总括：见上表；无 Medium+ 设计风险阻断（① 的 DESIGN: FINDINGS 为两项提请裁定事项，非阻断性缺陷）。
