# P147 停点 1 五项候选（待用户裁定；主控只给推荐与风险标注，不代裁）

- 时点：2026-12-29 · 主控：DeepSeek V4.1 Flash (deepseek)，High 档
- 依据：本起跑消息「〇 停点 1」五项 + 方案书 `01-plan/01-proposal-r1.md`

## a 方案书（八门盘点 + 解锁路径 + 选项 A/B/C/D）

- 文件：`tmp/P147-S1-STRATEGIC-DIRECTION/01-plan/01-proposal-r1.md`
- 内容要点：八门逐门现状（照 v125 §四 门表，只读）；四条解锁路径（identity/closure 耐久、真实 host-auth 候选、S-G8 复验、S-G1 重评）逐项列前提/周期/不确定性/证据现状；选项 A/B/C/D 各附落地改动面逐文件 + 门表/准则/CONTRACTS/P36 影响标注 + 风险与成本；可机械核验验收断言 6 条。
- 主控推荐：**A**（风险成本最低、与既有三条建议一致）；若需保留解锁可能 ⇒ **D（A + 另立解锁候选登记）**。
- 风险标注：A 不得被表述为任何门解锁；C 门槛最高（产品级重裁，须同轮明确授权）。
- ⑦ 锁定复核：预设 = **S 档行 1+1、GPT-5.3-Codex (copilot) 常规档**（照 P132 先例；本片触门禁判据语义 ⇒ Codex 承担）。如实标注：分级 S-M 取 S 档行，较同类战略裁定片 P125 / P131 / P143（M 中高 = Sol Max 1+4 + Neon 交叉 1）为**低配、系用户 2026-12-29 裁定、不得作先例**；用户可同轮另裁**升 M 档 = Sol Max 1+4 + Neon 交叉 1**。
- 盲审 §7.7 步骤 0 判定：**不抽**（三触发词 所有权 / 停机 / 身份 均不成立；「身份」字样仅引用既有结论，不新判身份语义；窗口内非必抽计数 < 4）。注：同型评估片 P114 / P132 均抽 Codex 常规档 1，用户可同轮另裁为抽 1。

## b 双语等价与守恒计划

- 报告对镜像（六形状全等 + 行数对称 + numstat 对称）；
- G3(a.1) 对称、G6-4 规避（「数字 + 行」措辞改写）、G4b 新字预检改写（不扩白名单）；
- 冻结件 SHA256 恒等核查；SELFTEST 849/849 不变。
- 主控推荐：**照采**。风险标注：低。

## c 波及面与文档同步清单（§七 全清单 + ADR-073 预登记位）

- 必改：报告对 `docs/validation/p147-s1-strategic-direction{,_EN}.md`；证据包 `docs/validation/evidence/P147-S1-STRATEGIC-DIRECTION/`（MANIFEST + SHA256SUMS 同轮）；台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P147 段；`docs/DEV_PLAN{,_EN}.md` P1.9 P147 条目；`docs/ADR_REGISTER{,_EN}.md` ADR-073；`tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- 可能改（预判零改动，须同轮授权并逐文件列明）：`docs/validation/s1-exit{,_EN}.md`（门表）、`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`docs/PRODUCT_REQUIREMENTS{,_EN}.md`。
- 不动：准则 v1.100、`tools/gates/**` 判据本体、`internal/**`、P36 战略方向、v125 及更早快照、P125–P146 报告对与证据包、README、DOCUMENTATION_PLAN、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、tmp 工作集、.github。
- 主控推荐：**照采**。风险标注：低（若裁定 C ⇒ 转为高风险，须停报）。

## d 环境确认

- Windows 本机；不开 Ubuntu VM、不开网络代理；探针 0；`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿（含 Race）补真实测试。
- 主控推荐：**照采**。风险标注：无。

## e 轮次确认

- ② 预判不派（docs-only 由主控承担）+ 升级条款（用户 2026-12-29 预授权：仅当 ⑦ 复审额度用尽且残余缺陷敞口较大且停点裁定需派 ② 时，② 整改角色可 Flash → DeepSeek V4 Pro 临时升级，下不为例，须 ADR-073 登记、不得作先例）；
- ③ = prfrail-tester + Flash 必派 ≥1（G7-g：门状态引用逐条对齐 v125 §四）；
- ⑤ = deep-reasoner + V4 Pro 1+1；⑥ = independent-reviewer + MAI Code 2 Flash ≤3 必做；
- 盲审 = **不抽**（§7.7 步骤 0 判定；用户可同轮另裁为抽 1）；
- ⑦ = Codex 常规档 1+1（S 档行）；GLM ×3 = deep-reasoner + GLM-5.3-Flash 实派；
- K3.1 Pro 不派；Sol 不出场 ① 位（照 P146 先例）；
- 主控推荐：**照采**。风险标注：低（低配声明已如实标注）。
