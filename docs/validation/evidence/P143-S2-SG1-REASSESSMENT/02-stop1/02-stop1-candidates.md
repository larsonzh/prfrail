# P143 停点 1 五项候选（主控汇总 · 只给推荐 + 风险标注，不得自行裁定）

> 性质：停点 1 真实停点候选回执；全部结论待用户 2026-12-27 裁定。① 重估方案书原文见 `01-plan/01-proposal-r1.md`（① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；回执 `tmp/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/01-design.json`）。本文件不复制方案书全文，仅汇总候选、推荐与风险标注，并附主控对磁盘事实的补充核对。

## 候选 a：重估方案书（S-G1 因子逐项现状表 + P122 §4 触发条件逐条核查（含前置）+ 结论形态 + 证据锚引用 + ⑦ 锁定复核）

- **推荐**：采纳 `01-proposal-r1.md` 的推荐组合：
  - **建议结论（如实、建议态）**：**S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）；**不附加 PARTIAL 类中间状态词**（ADR-046 先例口径）；不自行判；不宣称 S-G1/S-G8 解锁；S-G8 不在本片（P142 已收口）。
  - **S-G1 三因子逐项现状**（照 P125 §3 口径；与 S-G8 的 P1/P2/P3 严格隔离）：
    - **真实启动** = **不成立**：P142 真实 dispatch 前半达成（permit 认领 / R 发布 payloadLen 1125 / launch-intent 落盘 payloadLen 815 / dedicated spawn 成功、子进程运行）；但 launch-intent→identity 未达成（launch-identity 发布被拒、恒 unproven fail-closed）、无 `identity.*` / `terminal-closure.*`、state-events 终态 FAILED、终局串 `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`、无 completed；前半达成不折算为成立。
    - **准入证据（经准入的 AI 候选）** = **不成立**：⑥ = 部分、不判通过（对比门在真实 argv 上运行并放行；记录源为 gen 离线声明、不构成真实矩阵对照）；C2 为生产装配路径对离线 `agent-stub.exe` 的真实派发、非真实 host-auth 候选端到端；真实 host-auth 候选未验；`ai check` 可用性记录不替代 run 级契约。
    - **计费记录** = **不成立**：`usage.json` 严格解码 `{"calls":2,"tokens":123,"durationMs":5}` 存在；`cost-ledger.json` `settledAmountMicros=0` / `unknownReservedAmountMicros=1000`、无 R/C 摘要结算条目；终局未结算。
    - 三因子合取 = 均不成立 ⇒ 判据句「CLI 可真实启动经准入的 AI 候选并计费」不满足。
  - **P122 §4 重评触发条件逐条核查**：前置（装配身份接线片落地，P123/P127 在库）= **已满足**；真实 dispatch 三事件 = permit 认领 ✓ / R 发布 ✓ / launch-intent→identity ✗；completed = ✗；计费记录 = ✗；重评所需证据（P3 七项口径全部可执行且通过）= 未满足（七项无一可判整体通过）⇒ **触发条件未完全发生 ⇒ 不进入可重评面**。
  - **结论形态**：建议句 =「**建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）」；边界 = 建议态 / 不附加 PARTIAL 类中间状态词 / 门表零改动 / 不宣称 S-G1/S-G8 解锁 / 不自行判。
  - **门表零改动机械证据计划**：`s1-exit{,_EN}.md` 基线 SHA256（CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`，与 P142 零改动参照同值）+ ⑨ 复读 `git diff` 为空 + SHA256 恒等 + ⑩ 前终态回读不含该两路径。
  - **⑦ 锁定复核（本消息预设案 B；用户可同轮另裁）**：主读 = `independent-reviewer` + `GPT-6.2 Sol (copilot)` **Max**、**M 档 1+2**（1 终审 + 2 复审；第 2 次复审收窄输入）+ 交叉 = `independent-reviewer` + `Gemini 4 Neon (copilot)` **Extra High** 交叉 1（§5.2 组合条款、双腿同环排期）。选档依据 = 触 S-G1 门禁判据验证语义 + 真实候选类判定 ⇒ 深度档（Codex/Carbon 不得单独承担）。**额度合规口径**：§7.5 M 档行字面 = 1+2 ⇒ **字面合规、非降档、不按 OB-37 登记**；如实标注「历次同类片（P125/P131/P141）按高风险行 1+3/1+4、本片经用户 2026-12-27 裁定按 M 档行 1+2（预算背景 = 本月 Copilot Max 已用 99%）、不得作先例」。
- **风险标注**：三因子分解口径唯一权威 = P125 §3（如用户另有裁定须同轮指明）；「前半达成」不得改写为中间状态词；P142 转录件四处已披露瑕疵与 rerun6 残留（引用以磁盘槽位表与终局 JSON 为准）；⑥ 统一裁定 = 部分承继、不改 P3 = 假；§7.5 分档判定规则「同时命中多行时取复审次数最多的一行」在字面上会使中高风险片命中高风险行，本片取 M 档行是用户同轮预设、该读法不得作为先例且如实标注义务不可省略；行号锚仅为定位提示、以磁盘为准。

## 候选 b：双语等价与守恒计划

- **推荐**：采纳方案书 §8：报告对 `docs/validation/p143-s2-sg1-reassessment{,_EN}.md` 逐句镜像（CN 权威、EN 严格同位；G3(a.1) 形状全等）；numstat 对称（报告对 CN/EN 同值新增；台账 P143 段 CN/EN 对称；`DEV_PLAN` P1.9 CN/EN 各 `+1/-0`；`ADR_REGISTER` CN/EN 各 `+1/-0`）；**G6-4 规避**（不写「数字 + 行」形态，改「该记录」「行号 N」「509 条」）；**G4b 规避**（同一语料预检，unknown 即停报、不扩白名单）；证据包 `MANIFEST.md` + `SHA256SUMS.txt` 同轮生成、条目集合相等；⑨ 双语六形状 + numstat 对称 + G4b `unknown=[]` 全绿为收口条件。
- **风险标注**：镜像只覆盖形状与逐句等价，语义漂移（节号错位、口径单侧改写）由 ③/⑤/⑦ 人工核验；G4b 新字必须先预检再落盘。

## 候选 c：波及面与文档同步清单

- **推荐**：按起跑消息 §七 全清单：报告对 `docs/validation/p143-s2-sg1-reassessment{,_EN}.md`（含 §12 回填槽）；证据包 `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/`（MANIFEST + SHA256SUMS 同轮）；台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P143 段（候选转正 + 状态行 + 完成记录；不重复新增段）；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P143 条目（§1.8.2）；**`docs/ADR_REGISTER{,_EN}.md` ADR-069 必登记**（本片立项 + 停点 1 裁定 + ② 升级条款如触发；比照 ADR-064 / ADR-066 / ADR-067 / ADR-068 先例）；`tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。**显式零改动**：准则（v1.99）、门表 s1-exit、CONTRACTS、INSTALLATION、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v120 及更早快照（冻结）、P125–P142 报告对与证据包（冻结不追改；含 P136 rig、P139/P140/P141/P142 证据）、README、OPERATIONS、ARCHITECTURE / BUSINESS_WORKFLOWS（若连带波及 ⇒ 停报）、SECURITY（若连带信任边界 ⇒ 停报）、DOCUMENTATION_PLAN{,_EN}（本片不动——v121 快照片届时更新指针）、S1_SUPPORT_MATRIX / RELEASE_NOTES（未到发布，不涉）、sessbridge、tmp/P135-S2-REAL-DISPATCH-PILOT（工作集只读复用）、.github（含 copilot-instructions）。
- **风险标注**：ADR-069 遗漏即结构缺陷；未选项零改动须 ⑨ 机械核对；临时件仅 `tmp/P143-S2-SG1-REASSESSMENT/`（⑧c 前只增不删）。

## 候选 d：环境确认

- **推荐**：确认 Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0、无新提升腿（P135 证据只读引用、不重跑、不代执行）；`GOOS=linux go vet` 对向覆盖编译面 + CI ubuntu 腿（含 Race 腿）补真实测试；⑨ = 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + gofmt/build/vet/linux vet/`go test ./...` + `go test -tags c6slot`（Windows 本机 c6slot 构建面聚焦）+ npm contracts（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]`。
- **风险标注**：本片零生产代码改动 ⇒ 构建面聚焦照旧；提交前无真实 CI 两腿证据（⑩ 授权后观测）；Linux 仅编译面（承继 P124 §5 ④ 平台等价口径、无跨主机等价声称）。

## 候选 e：轮次确认

- **推荐**：确认起跑消息固定的模型与审查链：主控 Flash Max 全程一档；① V4 Pro 1+1（已用 1 读，余 1 = 停点整改后复核）；② `prfrail-implementer` + Flash **默认不派**（零实现片，P125/P131 先例；仅当停点 1 裁定含实现或升级条款触发时派）+ 临时升级条款（须 ADR-069、下不为例、不得作先例）；③ `prfrail-tester` + Flash 必派 ≥1（G7-g）；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + MAI Code 2 Flash ≤3 必做；盲审必抽 1 次（触「身份」触发词——S-G1 重估涉及 launch-identity 未达成的判定语义；⑦ 前、不附清单、另计 +1、Codex 常规档；不推进窗口）；⑦ 案 B（Sol Max M 档 1+2 + Neon Extra High 交叉 1 同环）；⑧ `prfrail-documenter` + Flash 实派；GLM ×3 实派；探针 0；K3.1 Pro 不派；全档不得加轮（② 升级条款唯一例外且须 ADR-069 登记）。
- **风险标注**：全档不加轮 ⇒ 若审查链连续 FINDINGS 触及额度，正确动作 = 停下升级（§7.8），不得自行加轮；⑦ 取档的历史对照（1+3/1+4）须如实标注、不得作先例。

## 主控补充核对（磁盘事实，供停点 1 裁定参考）

1. 步骤 0 锚点已实测核对：HEAD = origin/main = `84a9594`；porcelain 0（起跑前）；准则 v1.99；SELFTEST 849/849；三作用域 index/tree changed=0、ci changed=2 均 `TOTAL_FAIL=0`；滚动窗口 v118=303 / v119=327 / v120=341（no-tail）；ADR 68 / OB 167 / DR 23 / 顺延 33；P142 报告对 no-tail=509 / P141=470 / P140=316；c6slot 证据 3 条；sessbridge 零改动；tmp 顶层（起跑前）`.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`。
2. 门表零改动基线 SHA256 实读：`docs/validation/s1-exit.md` CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / `s1-exit_EN.md` EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`（与 P142 报告所记零改动参照同值）；`docs/CONTRACTS{,_EN}.md` CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`（P141 最终值，本片零改动参照）。
3. ① 方案书引用行号锚抽核通过：P142 报告 §1 = 行号 11、§3.1 = 行号 45、§3.4 = 行号 75；P125 §3 = 行号 40、§3.2 = 行号 54、§3.3 = 行号 62、§3.4 = 行号 68、§6 = 行号 148；P122 §4 = 行号 59（触发条件行号 64、所需证据行号 65）；P124 §3 = 行号 32、§4 = 行号 40；P127 §3.1 = 行号 69；P140 §3 = 行号 32；P141 §3.2 = 行号 52、§3.4 = 行号 95；ADR-046 = 行号 57；v105 §四 层 1 行 = 行号 159；v120 S-G1 门行 = 行号 253；s1-exit.md BLOCKED 行 = 行号 52。行号仅定位提示，以磁盘原文为准。
4. 步骤 0 产物门禁预检（tree 作用域，未暂存）：G1-a PASS、G3(a) 对称（台账 CN/EN 各 `+24/-0`、DEV_PLAN CN/EN 各 `+1/-0`）、G4b `unknown=[]`、G6-4 PASS；仅 G8-a 因报告对/证据包 MANIFEST 未到 ⑧a 阶段为预期红态（非本阶段缺陷）。
5. ① 回执已落盘：`tmp/P143-S2-SG1-REASSESSMENT/06-dispatch-receipts/01-design.json`（OB-161 六字段，`startedAt` = 2026-12-27T05:41:47+08:00）。
