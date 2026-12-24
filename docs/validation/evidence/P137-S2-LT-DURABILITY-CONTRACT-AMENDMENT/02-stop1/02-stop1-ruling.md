# P137 停点 1 用户裁定转录（2026-12-24 作出；主控照录）

> 性质：用户真实裁定（停点 1 真实停点已过）。本转录按裁定原文逐项照录，不改写裁定实体。
> 依据：停点 1 五项候选 `02-stop1/02-stop1-candidates.md` + ① 方案书 `01-plan/01-proposal-r1.md`。

## 裁定（逐项）

### a 修订方案书

**裁定 = 采纳 S1（槽容器扩展），六处改动照 01-proposal-r1.md 草案全文执行。**

连带裁定：
1. 迁移范围 = L/T 两项（launch-intent、terminal-intent）入 C6 槽容器；launch-identity、terminal-closure 及其它 store-local 记录维持禁迁句；
2. 空槽口径 = 已预建但从未发布（payloadLen 恒 0）的 L/T 槽恒读作 absent、不判 corruption（R2 冻结）；
3. 允许集 = 附件 C 表头注记扩展适用（不复制表体）+ L/T/R-C 槽各自独立复算、禁止跨记录类混算；
4. R4 硬口径 = P136 五十轮 plain link 证据不得外推为 L/T 槽证据；修订后 L/T 仍恒 unproven 直至各自槽证据满足三要件；
5. 新增候选登记（不启动）：L/T 槽取证证据片（编号顺延建议 P139）+ P138 接线片候选并列入台账 P137 段；
6. ⑦ 锁定复核 = 维持起跑消息授权（Sol Max 深度档 M 档 1+2 + Neon 交叉 1 同环），不重开。

### b 双语等价与守恒计划

**采纳**（CN/EN 逐句等价、numstat 对称、G4b 改写规避、守恒句 SHA256 核、③ G7-g 逐锚核）。

### c 波及面与文档同步

**采纳**，并补两条：
1. ② 执行前将 tmp/P137-…/ 下步骤 0 件（00-briefing / freedom-list / input-list / 01-plan / 02-stop1 / 回执件）归位到证据包 `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`（比照 P136 结构）；
2. schemas 与 fixtures（157）触及即停报、属裁定面；CONTRACTS 六处 + ADR-064 + 报告对 + 证据包 + 台账 + DEV_PLAN P1.9 + cjk-newwords 按需；准则 v1.99 / 门表 / `tools/gates/**` / 冻结快照与冻结证据零改动。

### d 环境确认

**确认**（Windows 本机、docs-only、不开 VM/代理、探针 0、提升腿由用户执行）。

### e 轮次确认

**确认锁定**（⑦ 1+2 + Neon 交叉必配；② 默认不派、修订执行由主控承担、⑧ 把关；② 临时升级条款仅按预授权触发（⑦ 额度用尽且缺口大）且须 ADR 登记、不得作先例；①⑤ V4 Pro 1+1 单案；③ Flash ≥1；⑥ MAI ≤3 必做；盲审必抽 1；GLM ×3；探针 0；预设零额度例外；全档不加轮）。

## 裁定后果（主控照录的执行口径）

- 停点 1 通过 ⇒ 进入 ② 按本裁定执行；②→⑩ 无人值守；⑩ 暂存报授权（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；⑨ 按 docs-only 口径（三作用域 TOTAL_FAIL=0 + SELFTEST 849 + 编码门禁 + G1–G9 + 链接可解析 + 双语六形状 + numstat 对称 + G4b unknown=[]；go build/vet/test 与 npm contracts（157）作基线回归照跑）；v117 快照预告维持（P137 闭环后按 §13.3.2，须用户另行点名）。
