# P147 S1-STRATEGIC-DIRECTION 起跑消息存档（00-briefing）

- 归档时点：2026-12-29
- 归档人：主控（DeepSeek V4.1 Flash (deepseek)，High 档）
- 性质：用户本轮起跑消息原文存档（只读件，不追改）
- 节标映射注记：原消息节标含「〇」「〇.5」「六」；本存档按内容合并为「一…五」，引用以原消息节标为准

## 一 · 切片标识与停点 1

- 编号 P147；标识 S1-STRATEGIC-DIRECTION；分级 [SLICE]；类型 = 评估/规划（docs-only，② 预判不派）；规模 S-M；低风险（不触代码/契约/并发/机器状态；仅呈列裁定选项，不代裁）。
- 目标：
  1. 八门现状盘点：逐门状态与依据照 v125 快照 §四 门表（S-G1 不通过、S-G2~G4 通过、S-G5 第一步已批 + P131 建议第二步维持（Q10=(C) 口径 ADR-046）、S-G6 门级侧成立、S-G7 不可达、S-G8 blocked）——只读引用、不重裁、不新取证；
  2. 解锁路径盘点：P137 协议修订候选（未启动）→ identity/closure 证据 → S-G8 复验 → S-G1 重评；真实 host-auth 候选未验（P135/P142 残余）；逐项附前提 / 周期 / 不确定性 / 证据现状（只读引用）；
  3. 选项草案（供用户停点 1 裁定，不代裁）：A「按现状收口」/ B「继续解锁」/ C「目标重定义」/ D「组合/其它」；每选项必须附落地改动面清单 + 门表/准则/CONTRACTS/P36 影响标注 + 风险与成本评估；
  4. 可机械核验的验收断言（§1.2「目标」字段硬要求）：报告对双语镜像 numstat 对称、零门表 / CONTRACTS / 准则 / P36 改动（除非停点 1 裁定同轮授权并逐文件列明）、冻结件 SHA256 恒等、SELFTEST 849/849 不变、三作用域 TOTAL_FAIL=0、G3(a.1)/G4b/G6-4 规避；
  5. 零门表 / CONTRACTS / 准则 v1.100 / P36 / schemas（38）/ fixtures（17）/ `tools/gates/**` 判据本体改动（预判；若裁定触及 ⇒ 停点 1 呈列、越界即停报）。
- 步骤链：0 → ① 方案书 → 停点 1（选项裁定）→ ② 落地（docs-only 由主控承担；仅当裁定要求实现面时按「二」② 条款派）→ ③ 事实核对（必派 ≥1，G7-g：门状态引用逐条对齐 v125 §四）→ ④ → ⑤ 1+1 → ⑥ ≤3 必做 → 盲审（§7.7 窗口口径判定）→ ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- 停点 1 五项候选：a 方案书；b 双语等价与守恒计划；c 波及面与文档同步清单（§七 全清单 + ADR-073 预登记位）；d 环境确认（Windows 本机、不开 VM/代理、探针 0）；e 轮次确认（② 预判不派 + 升级条款；GLM ×3；盲审判定；K3.1/Sol 不派确认）。
- 停止条件：① 方案揭示 Medium+ 风险或触及门表/准则/CONTRACTS 改动需求而未获同轮授权；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽（例外 = 预授权 ② 升级条款）；⑥ 主控连续漂移 ≥2 次（升 V4 Pro）；⑦ 方案被裁定为「维持现状、无需裁定」⇒ 降为登记型收口并如实申报。
- 代裁禁令（P131 D-1 教训）：任何自动回复不构成裁定。

## 二 · 模型与审查链（起跑一次性设定，不得中途升档）

- 主控 = DeepSeek V4.1 Flash (deepseek) High（全程一档）；
- ① = deep-reasoner + DeepSeek V4 Pro (deepseek) 1+1；GPT-6.2 Sol 不出场 ① 位（照 P146 先例）；
- ② = prfrail-implementer + DeepSeek V4.1 Flash (deepseek) 预判不派（docs-only 主控承担；升级条款见原消息）；
- ③ = prfrail-tester + Flash 必派 ≥1（G7-g）；
- ⑤ = deep-reasoner + V4 Pro 1+1；
- ⑥ = independent-reviewer + MAI Code 2 Flash (copilot) ≤3 必做；
- 盲审 = 步骤 0 按 §7.7 窗口口径严格判定并回执申报（本片预判不命中三触发词 ⇒ 不抽；同型先例 P114/P132 均抽 Codex 常规档 1，用户可同轮另裁）；
- ⑦ = independent-reviewer + GPT-5.3-Codex (copilot) 常规档 1+1（S 档行字面；触门禁判据语义 ⇒ Codex 承担，照 P132 先例；如实标注 S-M 取 S 档行为低配、系用户 2026-12-29 裁定、不得作先例；用户可同轮另裁升 M 档 Sol Max 1+4 + Neon 交叉 1）；
- ⑧ = prfrail-documenter + Flash 实派；批量辅助 = deep-reasoner + GLM-5.3-Flash (glm) ×3 实派；
- 探针 = 0。
- ② 整改角色临时升级授权（用户 2026-12-29 本消息预授权）：仅当 ⑦ 复审额度用尽且残余缺陷敞口较大且停点裁定需派 ② 时，② 整改角色可由 Flash 临时升级为 DeepSeek V4 Pro，下不为例，须 ADR-073 登记、如实标注；
- K3.1 Pro 本片不派。

## 三 · 环境与 ⑨ 验收

- Windows 本机；不开 Ubuntu VM、不开网络代理；探针 0；
- ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849/849 + gofmt/build/vet/linux vet/`go test ./...` + npm contracts（157）+ 双语六形状 + numstat 对称 + G4b unknown=[]。

## 四 · 步骤 0 必做（§13.1）

锚点核对；台账 P147 段双语新增；R/D = 0 基线；临时件 `tmp/P147-S1-STRATEGIC-DIRECTION/`（⑧c 前只增不删）；三件落盘至证据包（00-briefing.md / freedom-list.md / input-list.md）；OB-161 六字段回执件逐次落盘至 `tmp/P147-*/06-dispatch-receipts/`（⑧a 归档）；DEV_PLAN P1.9 P147 行；ADR 顺延预告 = ADR-073。

## 五 · 边界

不改门表、不改准则、不改 CONTRACTS、不改 P36（未获同轮授权即越界停报）、不追改冻结件（SHA256 恒等）、不 commit/push（停于 ⑩ 报授权）、不做 gitee、全档不得加轮、不得自动代裁。
