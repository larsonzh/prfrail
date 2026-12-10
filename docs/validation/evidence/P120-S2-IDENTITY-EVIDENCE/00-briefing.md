# P120 `S2-IDENTITY-EVIDENCE` · 步骤 0 简报（2026-12-10）

- 切片 = P120 / S2-IDENTITY-EVIDENCE；类型 = 契约修订 + 条件实现；规模 M；中高风险（触契约 / 协议语义）。
- 定位 = P114 路线图子片 3（S-G1/S-G8 解锁路径第三步）；子片 1 P115 身份机制 ✅、子片 2 P116–P118 ACL 供给 ✅。
- 目标 = 对 CONTRACTS「受管身份写保护观测摘要域」段（四槽域 policy-write-guard:2，CN :233 / EN :227）与「C6 判定路径」段（CN :241 / EN :235）做域 / 向量扩法，把 P115 IdentityKind / 令牌观测证据与 P116–P118 ACL 写保护证据域纳入机器契约。
- 链 = 0 → ① 方案书 → 停点 1 → ② → ③ → ④ → ⑤ 1+1 → ⑥ ≤3 → ⑦ 1+3 + 交叉 1 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 暂存不提交。
- 基线（2026-12-10 磁盘实测）：HEAD = origin/main = 04a0661；porcelain 0；准则 v1.96；SELFTEST 849/849；三作用域 TOTAL_FAIL=0（tree/index changed=0、ci changed=4）；tmp 顶层 = .gitkeep + gates-cache；滚动窗口 v98=236 / v99=280 / v100=253；ADR 51 / OB 158 / DR 21 / 试点顺延独立登记位 33。
- 停点 1 五项候选 = a 域 / 向量扩法草案、b 实现波及面、c schema / fixtures 波及面、d 试点确认、e 模型与轮次确认。
- 停止条件：① 方案书出现 Medium+ 设计风险或与准则 / 契约冲突；② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零；③ R 达 2；④ 临时件 D 达 3；⑤ ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次。
