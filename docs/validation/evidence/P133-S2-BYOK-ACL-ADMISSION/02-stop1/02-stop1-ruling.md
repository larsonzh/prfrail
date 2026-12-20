# P133 `S2-BYOK-ACL-ADMISSION` 停点 1 用户真实裁定（2026-12-20）

> 性质：停点 1 真实停点裁定转录；裁决人 = 用户；日期 = 2026-12-20；依据 = ① 方案书 + 停点 1 五项候选回执（`02-stop1-candidates.md`）。

## a 实现方案

采纳 ① 方案书整包（四槽 deny 施加顺序 / 实树口径 / 准入证明采集与 `:1` 摘要封存 / ② 转真 C1-a′ / ⑦ 锁定复核确认：`GPT-6.2 Sol (copilot)` Max 深度档 M 档 1+2 + `Gemini 4 Neon (copilot)` Extra High 交叉 1 同环，起跑消息已授权、不重开），并追加一条绑定要求：② 门禁读取准入状态时，状态 `subjectAccount` / `SID` 必须与本次非 current 选择的 `spec.Account`（既有 SID 解析链）一致，不一致 ⇒ false（fail-closed），并在 §7 增钉住测试（封死跨主体复用缺口；R7 轮换错位共用同一校验）。R6 / R8 按方案书如实登记。

## BYOK 验收口径

父 env 五键 `PRESENT=True` 不作硬验收；按 profile + SecretStore 路径验证（`prfrail secret status` `exists=true` + `cmdkey` 专属前缀 `ProofRail/byok/` 计数 >0 + `prfrail validate` 通过）；`COPILOT_MODEL` 键名差异如实登记为发现项，本片不改生产代码，是否另立对齐片留待后续裁定。

## b 双语等价与守恒

采纳（六形状全等 + numstat 对称 + G4b / G6-4 规避 + hunk SHA256）。

## c 波及面与文档同步

采纳（`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P133 条目；门表 `docs/validation/s1-exit{,_EN}.md` 零改动五件机械证据；ADR 按需 ADR-059；`tools/gates/cjk-newwords.txt` 按需，unknown 即停报）。

## d 环境与用户执行腿

确认（Windows 本机、不开 VM / 代理、探针 0；A1 提升腿与 BYOK secret 腿执行人 = 用户本人；时点 = 停点 1 后、② 实现前）。并确认：准入状态文件（`%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`）与 BYOK 凭据 / 配置 = 声明性持久机器状态，⑧c 不清理、报告显式列出；real-tree 在 revert 零差异后删除。

## e 试点与轮次

确认（不挂 `[PILOT]`；非试点、无顺延（登记位 33）；⑦ 锁定；探针 0；预算与轮次不变）。

## 停报条款

任何裁定触及准则 v1.99 / `docs/CONTRACTS{,_EN}.md` / `schemas/` / fixtures 157 / `tools/gates/**` 字面 ⇒ 即时停报；本方案书不构成门表更新或解锁声明。

## 后续步骤

裁定后按步骤链继续：② 实现（必派）→ ③ 契约事实核对（≥1）→ ④ → ⑤ 1+1 → ⑥ ≤3 → 盲审 1（「身份」触发词；是否叠加「所有权」判定登记）→ ⑦（Sol 1+2 + Neon 1）→ ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报授权（2 commit + 2 push，仅 origin SSH）。任何自动回复不构成裁定。
