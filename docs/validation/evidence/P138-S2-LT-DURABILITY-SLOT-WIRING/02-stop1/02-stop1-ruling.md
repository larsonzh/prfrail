# P138 停点 1 用户裁定转录（2026-12-24 作出；主控照录）

> 性质：用户真实裁定（停点 1 真实停点已过）。本转录按裁定原文逐项照录，不改写裁定实体。
> 依据：停点 1 五项候选 `02-stop1/02-stop1-candidates.md` + ① 方案书 `01-plan/01-proposal-r1.md`。

## 裁定（逐项）

### a 实现方案书

**采纳 `01-proposal-r1.md`**，连带裁定：
1. **M-1 = 采纳推荐处置**：最小改造 `agent_runner_native_p136_windows_test.go` helper（L/T 类不 prebuild、按既有 seam 走 plain-link 路径），登记为已知边界；P136 冻结证据（`tools/p136-rig` / 证据包 / 报告）不动、不重建；⑨ 加 `p136native` 聚焦验证。备选（不改并登记）否决——CI 必红不接受。
2. **M-2 = 接受旧 `prebuild-set` 跨版本重开 fail-closed**（安全方向；不升 `schemaVersion`、不加显式 slots 字段；如实登记）。
3. **⑦ 锁定复核** = 维持起跑消息授权（Sol Max 深度档高风险 1+4 + Neon Extra High 交叉 1 双腿同环），不重开。

### b 双语守恒计划

**采纳**（报告对镜像、numstat 对称、G4b 规避、BOM+LF）。

### c 波及面与文档同步

**采纳**（生产代码仅 `internal/adapters/**` 槽接线面（c6slot 构建面）+ 钉住测试 + 报告对 + 证据包 + 台账 + DEV_PLAN P1.9（闭环翻 `[x]`）+ ADR-065 按需 + cjk-newwords 按需；**零 CONTRACTS / 准则 / 门表 / schemas / fixtures（157）/ `tools/gates/**` 改动**；冻结件与工作集不动；① 方案书 §8c 旧表述更正已由主控照录）。

### d 环境确认

**确认**（Windows 本机、不开 VM/代理、探针 0、提升腿由用户执行；⑨ 三口径 + c6slot 构建面 go vet/test + M-1 的 `p136native` 聚焦验证）。

### e 轮次确认

**确认锁定**（① V4 Pro 1+1（已用 1、余 1）；② Flash 必派（升级条款仅按预授权触发且须 ADR 登记、不得作先例）；③ Flash ≥1（G7-g）；⑤ V4 Pro 1+1；⑥ MAI ≤3 必做；盲审必抽 1（停机触发词，另计 +1、不推进窗口）；⑦ Sol Max 高风险 1+4 + Neon 交叉 1 同环（第 2/3 次复审收窄输入、第 4 次只核第 3 次 Medium+ 闭合路径）；⑧ Flash 实派；GLM ×3 按需；探针 0；全档不加轮；② 升级条款唯一例外）。

## 裁定后果（主控照录的执行口径）

- 停点 1 通过 ⇒ 进入 ② 按本裁定执行；②→⑩ 无人值守；⑩ 暂存报授权（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）。
- P139 取证片候选维持排队（本片不取证、L/T 恒 `unproven`）；v118 快照预告维持（P139 闭环后按 §13.3.2，须用户另行点名）。
