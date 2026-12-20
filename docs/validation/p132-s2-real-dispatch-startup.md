# P132 报告：S2-REAL-DISPATCH-STARTUP（真实候选装配启动 · 评估类 docs-only · 停于 ⑩ 不提交）

- 切片：`S2-REAL-DISPATCH-STARTUP`（P132；来源 = v112 快照 §四/§六「待用户点名新方向」+ 用户 2026-12-20 点名）· 分级 [SLICE] · 评估类 docs-only · 规模 S · 低风险（不触生产代码 / 机器状态 / 契约；同 P114 / P122 类）
- 日期：2026-12-20 · 主控 = `DeepSeek V4.1 Flash (deepseek)` High 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `e50906e` · 准则 v1.99（未升版）· SELFTEST 849/849 · 编辑前实测三作用域 `TOTAL_FAIL=0`（tree / index changed=0、ci changed=2）
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② 不派（零实现，台账 / 报告如实登记） · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派 ≥1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1（必抽，触「身份」语义，⑦ 前、不附清单、另计 +1） · ⑦ `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1+1（案 A；§7.5「S 档 / 文档型」行） · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · 探针 0 · 非试点、无顺延（ADR-051 双轨①） · K3.1 Pro 不派；Sol / Neon 不启用
- 环境：Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿
- 边界：零实现、零契约、零门表、零准则改动、零 schema、零 S-G 断言改写；不自行解锁；停于 ⑩ 报「2 commit + 2 push」授权（未执行提交）

> **全文口径总注**：本报告全部结论与方案句为建议态或用户裁定的转录（停点 1 已由用户 2026-12-20 裁定）；行号锚仅作定位提示，以磁盘原文为准；未执行项一律 fail-closed 归因，不冒充通过。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 评估类 docs-only；零实现、零契约、零门表、零准则改动、零 schema、零 S-G 断言改写；② 不派（零实现）；探针 0；非试点、无顺延 |
| 三子项 | ① 生产选择面启用范围（`cli.go` 零改动、生产构造保持零值 `current`；命令面 / 旗标面本片不新增；启用面移交 A2/A3 并届时重裁）；② BYOK 供给执行方案（P114 方向 1 选型：A1 优先 / A2 备选 + B1 host-auth 腿；三段式顺序 ACL 供给 → 准入证明 → 解除 P127 三前置之②；P116 四条复用口径）；③ 真实 dispatch 试点口径（条件式定义：permit 认领 + R 发布 + completed 六事实互异 + 计费可审计；回滚面 = ACL 成对 + 基线零差异；回退态 = S1 现拒绝态） |
| 子项 3 破环路径 | 用户裁定 = b：另立独立协议 / 评估前片（耐久证据生产（A7 先例形态）+ 解析器接线 + ③ 转 `proven`），不并入 A2；主线后续顺序 = A2（供给 / 准入实现）→ 耐久前片 → A3（真实 dispatch 试点候选，含生产选择面启用形态重裁） |
| `[PILOT]` 双轨 | 本片不点；试点单轨候选推迟至相应片起跑时由用户按 ADR-051 双轨① + §12.1 指标裁定；本片方案书仅保留候选建议、不写死为承诺 |
| 停点 1 | 已由用户 2026-12-20 裁定（五项全采，a 含 ⑦ 案 A）；D = 1（步骤 0 违规修改冻结快照 `docs/t027/CHECKLIST_v112.md`，已 `git restore` 恢复） |
| 门表处置 | 门表零改动（`docs/validation/s1-exit{,_EN}.md` 只读引用、零改写）；不宣称任何门解锁、不自行判 S-G 门 |
| 环境 / 探针 | Windows 本机、不开 VM、不开代理、探针 0、无提升腿；提升腿引用 P124 回传终态口径（不重测） |
| 收口 | 拟停于 ⑩ 报「2 commit + 2 push」授权（主提交 + 准则 §11.2 回填提交，仅 origin SSH，绝不 gitee）；本片未执行提交或推送 |

## 2 停点 1 裁定转录

| 候选 | 裁定（用户 2026-12-20） |
|---|---|
| a 三子项方案 + ⑦ 档位两案 | 采纳：子项 1 = `cli.go` 零改动、生产构造保持零值 current、命令面 / 旗标面本片不新增，启用面移交 A2/A3 并届时重裁形态（含 ADR-053 a-i 前提变化后的再裁定与 ADR-052 ③ 冲突消解义务）；子项 2 = P114 方向 1 选型（A1 优先、A2 备选、B1 host-auth 腿）+ 三段式顺序（ACL 供给 → 准入证明 → 解除 P127 ②，必要非充分、不宣称解锁）+ P116 四条复用口径；子项 3 = 条件式试点口径（permit 认领 + R 发布 + completed 六事实互异 + 计费可审计；回滚面 = ACL 成对 + 基线零差异；回退态 = S1 现拒绝态）；⑦ = 案 A（`GPT-5.3-Codex (copilot)` 常规档 1+1；§7.5「S 档 / 文档型」行；启动前一次性设定、全程不升档） |
| 子项 3 破环路径 | 裁定 b：另立独立协议 / 评估前片（职责 = 耐久证据生产（A7 先例形态）+ 解析器接线 + ③ 转 `proven`），不并入 A2；新片编号与命名由后续起跑消息按台账顺延确定；主线顺序调整为 A2（供给 / 准入实现）→ 耐久前片 → A3（真实 dispatch 试点候选，含生产选择面启用形态重裁） |
| `[PILOT]` 点名 | 本片不点：试点单轨候选推迟至相应片起跑时由用户按 ADR-051 双轨① + §12.1 指标裁定；本片方案书仅保留候选建议、不得写死为承诺 |
| b / c / d / e | b 采纳（双语守恒：六形状全等 + numstat 对称 + G4b 改写规避 + G6-4 规避）；c 采纳（波及面与文档同步：DEV_PLAN P1.9 追加 P132 条目（§1.8.2）、ADR 按需顺延 ADR-058、门表 `s1-exit{,_EN}.md` 零改动声明）；d 确认（Windows 本机、不开 VM / 代理、探针 0、无提升腿）；e 确认（本片非试点、无顺延；⑦ 锁定案 A；盲审必抽 1 次（「身份」触发词、另计 +1、不推进窗口）；K3.1 Pro 不派；Sol / Neon 不启用） |
| 提升腿与停报 | 提升腿口径确认（执行人 = 用户、沿用 P117 / P124 形态；本片引用 P124 回传终态、不重测；BYOK 五键 secret 腿先行 = P114 裁定 a）；停报条款确认（任何裁定触及准则 v1.99 / CONTRACTS / schemas / fixtures 157 / `tools/gates/**` 字面 ⇒ 即时停报；本方案书不构成门表更新或解锁声明） |
| 方案书行号锚修正 | `PublicationDurabilityFor` 定义位于 `internal/adapters/agent_runner_replay_store.go:88`；`internal/adapters/agent_runner_replay_store_windows.go` 函数 `:10-12`；注释按磁盘实测为 `:7-9`（用户裁定括注 `:5-10`，差异如实登记于 §11） |
| 违规处置 | 步骤 0 中 `docs/t027/CHECKLIST_v112.md` 被改（numstat 3/3）⇒ 立即 `git restore` 恢复至 `e50906e` 原文；`git diff` 空；记 D = 1（违反不动清单、修改冻结快照；不得自免）；该恢复不构成 v112 可改授权 |

## 3 方案书三子项（定稿）

### 3.1 生产选择面启用范围

- **`cli.go` 零改动**：生产构造保持零值 `current`（`internal/console/cli.go:721-722` 的 `AgentCLI: AgentRunnerCLIOptions{` 字面量无 `Identity` 字段）；本片不新增命令面 / 旗标面。
- **启用边界 = 已落地的 C1 门禁 + 管道**：`internal/console/agent_runner_identity_selection.go:16` 哨兵 `ErrAgentRunnerIdentitySelectionRefused`；`internal/console/runtime_agent.go:220` 调用点 `agentRunnerValidateIdentitySelection(options.AgentCLI.Identity, runtime.GOOS)`；非 current 选择按三前置逐项评估、固定顺序拼缺失清单、拒绝先于 Step 0、零足迹、不静默降级、绝不回落 current（P127 §3.1 / §3.2 C1）。
- **契约锚**：CONTRACTS C1 CN `:239` / EN `:233`；ADR-052 ③ / ADR-053 a-i 前提 = 本机三前置恒假（恒拒绝旗标误导 UX）；该前提在 A2 落地 ②、A3 落地 ③ 后可能改变 ⇒ 启用面形态移交 A2/A3 停点 1 重裁。

### 3.2 BYOK 供给执行方案

- **选型**：继承 P114 方向 1（A 为主：A1 专用本地账户优先、A2 备选；B1 承担 host-auth 腿与加固层；C 仅 Linux 对照；BYOK secret 腿先行）。
- **执行顺序三段式**：① ACL 供给（四槽 deny 矩阵实际施加；成对 apply / revert + 基线）→ ② 准入证明（guard 逐槽逐权观测 + `:1` 身份观测域摘要封存；A5 判据 = 目标 SID + 同一绑定受管令牌 + 适用 mutation rights 均被拒绝；因发现 mutation right 判 `REFUSED` 仅作拒绝证据，不作准入证据，CONTRACTS A5 CN `:237`）→ ③ 解除 P127 三前置之②（结构式转真、以准入证明落盘为准）。③ 解除后 C1 三前置 = 真 / 真 / 假 ⇒ 门禁仍拒非 current（前置③ 耐久 `proven` 仍假）⇒ ② 是必要非充分步骤、不得宣称解锁。
- **P116 资产复用口径四条**：(a) icacls 合并改写根因——`/grant *SID:M` 对同 SID 显式 deny 为合并改写（目录 `0xD0146→0xC0040`、文件 `0xD0116→0xC0000`）⇒ deny 不假定在被授权改 ACL 主体前存活，enforcement 点 = guard 冻结观测（`docs/validation/validation-report-P117.md:21` / `:100`）；(b) 四槽 deny 矩阵 + 继承纪律（run root deny 本层无 `(OI)(CI)`、策略目录带 `(OI)(CI)`、制品 / 锚显式施加、workspace 显式 allow `(OI)(CI)M`；deny 权利集逐项对应 mutation rights，不含 traverse / read，P116 `01-arch/01-arch-design.md` §2.1 / §2.2）；(c) P117 / P118 的 DACL 存在性对等判定（以存在性 + DACL 存在性对等 + 显式 DACL 为准，完整描述符差异降级 `rawDiffLines`，不比对完整 SDDL 文本恒等）；(d) 成对纪律 + 幂等（两次 apply 逐字节同）+ 精确逆（`restoral: zero-difference`）+ 残留零四类（P116 `mechanics-smoke.txt`）。
- **验证面**：排练树先行 → 实树供给 → 供给错误注入 ⇒ guard 拒；四槽观测 0 rights + digest 非空；BYOK 腿 = 五键 `PRESENT=True` + `ProofRail` `MATCHES>0`（对照 P124 §4 ② 现状全 False / 0）；提升腿引用 P124 回传终态口径不重测（P131 §5.5）。

### 3.3 真实 dispatch 试点口径（条件式）

- **可计量定义**：受管身份下、单 requestId 端到端闭环且全链证据可解——① permit 认领（`Unused→Claimed`，线性化点 = 标记文件 `O_CREATE|O_EXCL`+Sync，CONTRACTS `:184`；Sandbox 检查先于 permit 认领，拒绝不耗额度，`:352-354`）；② R 发布（`RecordRequest` 返 `first-dispatch`，launch-intent→identity 二文件协议）；③ completed（terminal-intent → 结算 → C → terminal-closure 链 + 六枚冻结事实互异、可经 `evidence[2..7]` 重建，`usage.json` 严格 JSON 解码，任一缺口 ⇒ uncertain 不得 completed，CONTRACTS A5 / A6 `:267-269`）；④ 计费记录（`usage.json` 严格解码 + 结算条目内嵌 R / C recordHash 可审计；`ai check` 计量不替代 run 级契约，P125 §3.3）。
- **回滚面**：ACL 成对 apply / revert + 基线零差异；回退态 = S1 现拒绝态（安全不降、可用性不变，P122 §6）；run 目录按 requestId 隔离 + 残留零四类；R / C 重放规则（R 终局永不 launch）。
- **结构性阻断与破环**：试点正向面在 Windows 本机受 C1 前置③ 阻断（`PublicationDurabilityFor` 定义于 `internal/adapters/agent_runner_replay_store.go:88`；`agent_runner_replay_store_windows.go:10-12` 的 `replayStorePublicationDurability` 恒以空证据集调用 ⇒ 恒 `unproven`）；B1 升级前置要求（平台 × 前提）真实证据 + 允许集可逐轮复算 + 无反例（P126 §3.2 B1）。破环路径经用户裁定为 **b：另立独立协议 / 评估前片**（耐久证据生产 + 解析器接线 + ③ 转 `proven`），不并入 A2。

## 4 后续片顺序与交接面（建议态、待用户点名）

| 序 | 片 | 范围（候选） | 验收断言（候选） |
|---|---|---|---|
| 1 | A2（供给 / 准入实现片，候选名 `S2-BYOK-ACL-ADMISSION`） | 复用 P116 ACL 唯一写入路径、四槽 deny 实际施加、准入证明采集、BYOK 五键供给、P127 ② 转真 | apply 幂等 / revert 精确逆 / 残留零四类 / 四槽观测 0 rights + `:1` 摘要封存 / 五键 PRESENT + MATCHES>0 / ② 结构式转真落盘 |
| 2 | 耐久前片（另立独立协议 / 评估前片） | 耐久证据生产（A7 先例形态）+ 解析器接线 + ③ 转 `proven` | 证据三要件 + 允许集可逐轮复算 + 无归属反例；仅解除所覆盖记录类拒绝、不外推 |
| 3 | A3（真实 dispatch 试点候选，候选名 `S2-REAL-DISPATCH-PILOT`） | 生产选择面启用形态重裁、受管身份真实 run、permit / R / launch / terminal / usage 全链证据、成对回滚；`[PILOT]` 与否由用户起跑时裁定 | permit Claimed 线性化、R `first-dispatch`、completed + 六事实互异、usage 严格解码 + 结算可审计、回滚残留零；产出 S-G1 / S-G8 复验输入（P122 §4） |

- 三片 / 前片共同硬边界：准则 v1.99、CONTRACTS（除非协议先行）、schemas / fixtures（157）、`tools/gates/**`、门表 `s1-exit{,_EN}.md` 零改动。

## 5 门表零改动证明

| 文件 | SHA256 | 字节 | LF 计数 |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | 76 |

五件机械证据：① 本片 `artifacts` 清单不含两路径；② `git diff` 与 `git diff --cached` 对两路径输出为空（⑨ 落盘 `05-gates/gate-table-zero-change.txt`）；③ `git diff --name-only` 与 `git diff --numstat` 不含两路径；④ ⑨ 以固定基线重算 SHA256 / 字节 / LF 恒等（取证时点写入原始输出）；⑤ 两路径列入 §9 边界零触清单并在 ⑨ 复读确认。

## 6 审查链记录

| 环节 | 角色 | 载体 / 模型 | 额定 | 结果 |
|---|---|---|---|---|
| ① 架构方案书 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: FINDINGS`（7 项提请裁定事项并入停点 1） |
| 停点 1 裁定 | 用户 | — | — | 已裁定（2026-12-20，五项全采；§2） |
| ③ 事实核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 必派 ≥1 | `TEST: PASS WITH FINDINGS`（1 Low + 2 Info，见 `03-verify/03-tester-report.md`） |
| ② 实现 | — | — | 不派 | 不派（零实现，台账 / 报告如实登记） |
| ⑤ 预审 r1 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH FIXES`（1 Low + 3 Info，已整改，见 `04-reviews/05-pre-review-r1.md`） |
| ⑤ 预审 r2 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `RE-PREVIEW: PASS`（见 `04-reviews/05-pre-review-r2.md`） |
| ⑥ 独立扫描 r1 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: FINDINGS`（1 Medium：文档同步未落盘 ⇒ 落盘 ADR-058 与 DEV_PLAN 条目） |
| ⑥ 独立扫描 r2 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: PASS` |
| ⑥ 独立扫描 r3 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: PASS`（格式重发，见下方围栏） |
| 盲审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` 常规档 | 1（必抽，⑦ 前，不附清单） | `BLIND REVIEW: FINDINGS`（1 Medium + 1 Low，已整改，见 `04-reviews/07-blind-review.md`） |
| ⑦ 终审 r1 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` 常规档 | 1+1 | `FINAL REVIEW: PASS`（0 发现，3 Info，见 `04-reviews/07-final-review-codex-r1.md`） |
| GLM 批量辅助 1–3 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×3 | batch1 `FINDINGS`（已裁定不实锚确认）/ batch2 `COMPLETE` / batch3 `FINDINGS`（1 Low 已整改） |
| ⑧ 文档 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 实派 | `DOCS: FINDINGS`（3 缺口已处置，见 `04-reviews/08-documenter.md`） |

> ⑥ 独立扫描 r3 原文（逐字转录，围栏内不改写）：

```sixstage
## Section A 范围
INDEPENDENT SCAN: PASS
范围：复核 P132 切片磁盘基线及 r2 后未提交变更，不扩展至已停止的真实 dispatch。

## Section B 发现
无发现。

## Section C 证据与推理
磁盘仅有双语台账、报告与 P132 文档变动；未发现生产代码、契约或机器状态改动。报告明确停于 ⑩、未提交，门禁读数与分级界面一致。未发现应推翻 PASS 的新事实。

## Section D 可证伪性审计
若出现生产代码或契约改动、门禁失败、双语内容不对称、台账与报告矛盾，或提交后验证暴露差异，PASS 可证伪并改判。

## Section E 无法验证与推翻条件
未执行提交后 CI、真实 dispatch 或产物落盘验证；若要求落盘的证据包缺失且无法由报告替代，则应推翻本结论并转为 FINDINGS。

INDEPENDENT SCAN: PASS
```

## 7 计量与账目

| 项 | 读数 |
|---|---|
| 探针 | **0**（纯评估 docs-only，无外部真实调用） |
| 审查额度（按起跑口径） | ①⑤ 1+1 · ⑥ ≤3 · 盲审 1（另计 +1） · ⑦ 案 A 常规档 1+1 · GLM ×3 · ⑧ 实派 |
| 成本审计 | 按 OB-161 连带执行项，六字段派单回执件逐次落盘于 `06-dispatch-receipts/`（`{role, model, stage, startedAt, reason, retryOf}`） |
| ③ | 实派（G7-g 事实核对） |
| ② | **不派**（零实现；台账 / 报告如实登记） |
| R / D | **R = 0、D = 1**（D-1 步骤 0 违规修改冻结快照 `docs/t027/CHECKLIST_v112.md`，已 `git restore` 恢复；非临时件纪律；见 §11） |
| 环境 | 无 VM、无代理、无提升腿 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位第 33 次不变） |
| 提交授权 | 拟停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee；本片未执行） |

## 8 机械读数与门禁

| 项 | 读数 |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849`（步骤 0 实读；⑨ 复跑写入 `05-gates/`） |
| 三作用域 | 编辑前实测基线 `TOTAL_FAIL=0`（tree / index changed=0、ci changed=2）；⑨ 终态在暂存变更集上复跑写入 `05-gates/` |
| G3(a) 双语对称 | 报告对与台账对逐行镜像（六形状全等）；numstat 对称（⑨ 复读终值） |
| G4b | `unknown=[]`（改写规避、未扩白名单；⑨ 复读） |
| G7-b / G7-f / G7-g | ⑨ 在暂存变更集上复跑确认 |
| G8-a / G8-b | ⑧a 定稿同轮生成 MANIFEST 与 SHA256SUMS，⑨ 复算 |
| 本地验证 | ⑨ 执行后写入 `05-gates/local-validation.txt` |

## 9 边界零触声明

- **零门表**：`docs/validation/s1-exit{,_EN}.md` 零改动；不宣称任何门解锁。
- **零准则改动**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 零改动（v1.99 不动）。
- **零契约**：`docs/CONTRACTS{,_EN}.md` 零改动。
- **零 schema**：`schemas/` 与契约 fixtures（157）零改动；`tools/gates/**` 判据本体零改动。
- **零探针 / 零 VM / 零代理**；无提升腿。
- **冻结件零改动**：`docs/t027/CHECKLIST_v112{,_EN}.md` 及更早快照（步骤 0 违规已恢复、见 §11）、P124–P131 报告对与证据包。
- **sessbridge 仓库零改动**（多根工作区另一根）。
- 本片临时件范围闭集 = `tmp/P132-S2-REAL-DISPATCH-STARTUP/`（⑧c 阶段按闭集清理）。

## 10 ⑧a 自查

1. **成本表机械审计**：六字段派单回执件逐次落盘（OB-161 连带执行项）；汇总件在 ⑨ 生成（`05-gates/receipt-audit.txt`）。
2. **「已处置」`file:line`**：ADR 新增 ADR-058（决策记录）；无新增 OB / DR。
3. **旧口径 grep**：在 ⑨ 生成 `05-gates/old-phrasing-grep.txt`。
4. **⑥ / ⑦ 每轮 Info / Low 全部落入报告**：对照清单 `04-reviews/findings-index.md`（⑧a 生成）。
5. **先例禁用核对**：本片仅引用决策记录（ADR-044 / 045 / 049 / 051 / 052 / 053 / 054）作事实基线，未以任何标注「不得作为先例」的例外条款作授权依据。

## 11 异常与兜底记录

| 编号 | 项 | 事实 | 处置 / 证据 | 计入 D / R |
|---|---|---|---|---|
| D-1 | 步骤 0 违规修改冻结快照 | `docs/t027/CHECKLIST_v112.md` 被改（numstat 3/3，逆向 v112 追改三处；EN 镜像未动） | 用户 2026-12-20 裁定：立即 `git restore` 恢复至 `e50906e` 原文；`git diff` 空；恢复后重跑 tree 门禁 `TOTAL_FAIL=0`（`05-gates/restore-v112.txt`）；不得自免 | **D = 1**（非临时件纪律） |
| — | ③ 发现 | `TEST: PASS WITH FINDINGS`（1 Low + 2 Info） | Low-1（`_windows.go` 注释锚括注 `:5-10` 与磁盘 `:7-9` 差异）按磁盘原文登记并如实披露；Info-1（方案书旧锚保留）由本报告正文明改；Info-2 记录 | 0 |
| — | 方案书行号锚修正 | 用户 2026-12-20 修正要求：`PublicationDurabilityFor` 定义于 `agent_runner_replay_store.go:88`；`_windows.go` 注释按磁盘实测 `:7-9`、函数 `:10-12` | 定稿报告引用已改准（§3.1 / §3.3） | 0 |
| — | ⑤ 预审发现 | `PRE-REVIEW: PASS WITH FIXES`（1 Low + 3 Info，r1）→ r2 `RE-PREVIEW: PASS` | Low-1 台账锚点对齐（已改）；Info-2/3/4 后续落盘动作由 ⑧a/⑧b 闭合 | 0 |
| — | ⑥ 独立扫描发现 | r1 `FINDINGS`（Medium-1：DEV_PLAN P1.9 / ADR-058 未落盘）→ r2 `PASS` → r3 格式重发 `PASS` | 落盘 ADR-058 与 DEV_PLAN P132 条目；sixstage 围栏按 r3 转录（§6） | 0 |
| — | 盲审发现 | `BLIND REVIEW: FINDINGS`（Medium-1：§12 推送时态冲突；Low-1：台账授权来源「预期零」） | §12 改「拟定的两次推送」；台账授权来源改「起跑预期零，停点 1 后按需登记 ADR-058」（后续按实际回填）；见 `04-reviews/07-blind-review.md` | 0 |
| — | ⑦ 终审 | r1 `FINAL REVIEW: PASS`（0 发现，3 Info） | 无需整改；⑦ 额度 1+1 用 1 读、余 1 未用、未加轮 | 0 |
| — | GLM 批量辅助 | batch1 `FINDINGS`（确认已裁定不实锚）/ batch2 `COMPLETE`（形状全等）/ batch3 `FINDINGS`（1 Low：台账「预期零」表述） | batch3 的 Low 已按「实际：…」句式双语回填；batch1 与用户裁定一致 | 0 |

## 12 提交与 CI（准则 §11.2 回填槽）

- 本片两次推送均仅 origin（SSH，绝不 gitee）；未对 gitee 做任何动作。
- 主提交（2026-12-20）：`1149b87`（docs，57 条路径，+2620/−0）已推 origin（SSH，未推 gitee）；CI run `50609217006` 双腿 `success`（`Go ubuntu-latest` 2m52s / `Go windows-latest` 3m6s）——两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=57`、`TOTAL_FAIL=0`；包级 ok：ubuntu Test 15 包 + Race 6 包、windows Test 15 包、`FAIL` 0；ubuntu `Contract fixtures` npm test 4/4（fail 0）；条件作业按设计跳过。
- 回填（2026-12-20）：本节由准则 §11.2 docs-only 回填提交补入本段读数；该回填提交自身的 CI run 只作观察记录，不再新增提交。

## 13 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-briefing.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-baseline.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-ci.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-index.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/00-step0/step0-tree.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/03-verify/03-tester-report.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/03-verify/tester-findings-disposition.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/07-final-review-codex-r1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/08-documenter.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/04-reviews/findings-index.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/gate-table-zero-change.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/local-validation.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/npm-contracts.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/old-phrasing-grep.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/receipt-audit.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/restore-v112.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/05-gates/selftest-final.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/07-final-review-codex-r1.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-dispatch-receipts/08-documenter.json	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-glm/glm-batch1.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-glm/glm-batch2.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/06-glm/glm-batch3.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/MANIFEST.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/SHA256SUMS.txt	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/freedom-list.md	repo
docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/input-list.md	repo
docs/validation/p132-s2-real-dispatch-startup.md	repo
docs/validation/p132-s2-real-dispatch-startup_EN.md	repo
```

## 14 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 架构方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | 见 `06-dispatch-receipts/01-proposal-r1.json` |
| ② 实现 | （不派 — 零实现） | — | 不派（台账 / 报告登记） | 不适用（未派） |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | 见 `06-dispatch-receipts/03-verify.json` |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | 见 `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `RE-PREVIEW: PASS` | 见 `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 见 `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | 见 `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ 独立扫描 r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | 见 `06-dispatch-receipts/06-independent-scan-r3.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 终审 r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `FINAL REVIEW: PASS` | 见 `06-dispatch-receipts/07-final-review-codex-r1.json` |
| GLM 批量辅助 1–3 | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 `FINDINGS` / batch2 `COMPLETE` / batch3 `FINDINGS` | 见 `06-dispatch-receipts/06-glm-batch1..3.json` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: FINDINGS` | 见 `06-dispatch-receipts/08-documenter.json` |
