# P142 报告：S2-SG8-REVALIDATION-3（S-G8 判定式第三次复验 + 环境前置登记 · 验证复验 + 条件实现类 · M · 中高风险 · 停于 ⑩ 报授权）

- 切片：`S2-SG8-REVALIDATION-3`（P142；来源 = v119 快照 §四/§六「下一项 = 待用户点名新方向（S-G8 复验候选）」+ P131 报告 S-G8 复验面预登记（P127 三缺口实现后重开）+ P135 提升腿达成（2026-12-26 用户执行）+ 用户 2026-12-26 点名（环境前置登记并入本片））· 分级 `[SLICE]` · 验证复验 + 条件实现类 · 规模 M · 中高风险（S-G8 门禁判据验证语义 + 真实候选类判定）· 探针 0
- 日期：2026-12-26 起，2026-12-27 收口 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD `b660943`（`b660943e4e19e48782f31918b234ff02da76feb3`）= origin/main · 准则 v1.99（未升版）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4）· 滚动窗口 v117=279 / v118=303 / v119=327 · ADR 67→68 · OB 166→167 · DR 23 · 顺延 33 · P141 no-tail 470 · P140 316 · c6slot 证据 3 条 · sessbridge 零改动 · tmp 顶层 = `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 次（1+1 余 1）· ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派共 6 次（停点 1 后登记 + blindfix + fix-sol-r1 + fix-sol-r2 + fix-neon + fix-sol-r3）；另 ② 整改 1 次（fix-glm）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 次（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 次（r1；1+1 余 1）· ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 2 次（2/3）· 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 次（另计 +1）· ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 3 读（M 档 1+2 用尽）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 次 · ⑧ 实派 a/b · GLM `deep-reasoner` + `GLM-5.3-Flash (glm)` 3 批（batch1 PASS、batch2 FINDINGS 1 项经 ② fix-glm 闭合 + B2-F-1 由 ⑧b 订正闭合、batch3 PASS）· 探针 0 · R=0 D=0
- 边界：不宣称 S-G1/S-G8 解锁 · 门表零改动 · 准则规则正文与版本 v1.99 零改动（仅 §12.4 追加 OB-167 记录行）· CONTRACTS 零改动 · 零生产代码/门禁/schemas/fixtures（157）· 冻结件与 tmp/P135 零改动 · 停于 ⑩ 报授权 · 仅 origin SSH · 绝不 gitee

> 口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；⑧b 定稿（⑨ 终稿读数见 §9）；不宣称任何门解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 验证复验 + 条件实现类（`[SLICE]`）；M 中高风险；S-G8 判定式第三次复验 + 环境前置登记（案 B）+ P122 风险兑现闭环（OB-167）+ 报告对/证据包；零生产代码、零门禁判据、门表与契约零改动、不宣称解锁 |
| 停点 1 | 用户 2026-12-26 真实裁定 a–e 全采；a = 采纳方案书（判定式 false：P1 真 / P2 假 / P3 假；推翻条件④ 首命中 ⇒ 断言推翻、S-G8 维持 blocked、不宣称解锁）；① 登记落点 = 案 B（`INSTALLATION` §1.2，各 `+3/-0`；案 A 不落 ⇒ `CONTRACTS` 零改动）；② `OB-167`（实测兑现范围仅 `SeAssignPrimaryTokenPrivilege`）；③ ⑦ 案 B = `Sol Max` M 档 1+2 + `Neon Extra High` 交叉 1 同环 + 口径修正（不构成额度例外、不按 OB-37 降档登记、不得作先例）；④ ⑥ 交 ③ 统一；⑤ 转录瑕疵落对账件；b/c/d/e 确认 |
| 判定式结论 | `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（P1 = 真、P2 = 假、P3 = 假）；推翻条件④ 首命中（Step 6b 通过且 ② R-1 不可执行）⇒ 按 P114 §4 原文断言推翻、S-G8 维持 blocked、不宣称 S-G1/S-G8 解锁、门表零改动；即便逐因子全真也只进入可重评面 |
| 环境前置登记 | 案 B 落 `docs/INSTALLATION{,_EN}.md` §1.2（CN/EN 各 `+3/-0`）；案 A 不落 ⇒ `docs/CONTRACTS{,_EN}.md` 零改动（⑨ 机械核对） |
| P122 闭环 | `OB-167` 落 `docs/DELIVERY_DIRECTIVE{,_EN}.md` §12.4（CN/EN 各 `+1/-0`）；实测兑现范围仅 `SeAssignPrimaryTokenPrivilege`；其余特权未实测、不作闭环宣称 |
| 证据保真 | 34 件（32 复制 + 2 派生）；槽位 payloadLen 1125/815/0/0；终局 JSON 逐字；tmp/P135 零改动；披露：四处转录瑕疵 + rerun6 残留 + probe 更名 + 34→32 去重 |
| ③ 复核 | `VERIFY: PASS`；⑥ 统一裁定 = 部分（对比门在真实 argv 上运行并放行；记录源 gen 离线声明、不构成真实矩阵对照 ⇒ 不判通过、不改 P3 = 假） |
| 审查链 | ⑤ PASS WITH FIXES（Medium+ 0）→ ⑥ r1 FINDINGS（Low 1）→ ⑥ r2 PASS → 盲审 PASS WITH FIXES（Medium 2 + Low 1）→ ② blindfix → ⑦ Sol r1 FINDINGS（High 2 / Medium 4 / Low 4）→ ② fix-sol-r1 → Sol r2 FINDINGS（H-1/M-1 输入包残留 + L-5）→ ② fix-sol-r2 → Neon CROSS-REVIEW FINDINGS（Medium 4 / Low 2 / Info 1）→ ② fix-neon → Sol r3 PASS WITH FIXES（H-1/M-1/N-1..N-6 闭合；余 3 Low）→ ② fix-sol-r3 闭合 → GLM batch1 PASS → GLM batch2 FINDINGS（B2-F-1 Medium 由 ⑧b 订正闭合；B2-O-1 / B2-O-2 由 ⑧b 修订；B2-O-4 由 ② fix-glm 闭合）→ GLM batch3 PASS（F-1 由 ② fix-glm 闭合） |
| 门禁 | ⑨ 终稿三作用域 `TOTAL_FAIL=0`（index / tree / ci；含 G8-a / G8-b PASS、G4b unknown=[]）；⑨ 终稿读数见 §9（日志 `05-gates/gate-final-{index,tree,ci}.txt`） |
| 收口 | ✅ 已完成：⑧a 初稿 → ⑧b 定稿 → ⑧c 收尾；停于 ⑩ 报授权（未提交、未推送） |
| 计量 | 探针 0；R = 0、D = 0；无额度例外；回执 22 件（终稿） |

## 2 停点 1 裁定（用户 2026-12-26）

- 性质：用户真实裁定；转录 `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-ruling.md`。
- a：采纳复验方案书——判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（P1 = 真、P2 = 假、P3 = 假）；推翻条件④ 首命中 ⇒ 按 P114 §4 原文「断言推翻、S-G8 维持 blocked」；报告显式写「维持 blocked、不宣称解锁」；三锚（旗标解析 + anchor 字段 + 转录 argv）交 ③ 逐锚核对。
- ①：登记落点 = 案 B（`docs/INSTALLATION{,_EN}.md` §1.2，草案全文 CN/EN 按方案书 §7.2，numstat 各 `+3/-0`）；案 A 不落 ⇒ `docs/CONTRACTS{,_EN}.md` 零改动（⑨ 机械核对）。
- ②：P122 风险兑现闭环 = `OB-167`（§12.4 行，四要素照方案书 §8；实测兑现范围仅 `SeAssignPrimaryTokenPrivilege`、其余特权未实测明写、不作闭环宣称）。
- ③：⑦ = 维持锁定案 B（`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max M 档 1+2，第 2 次复审收窄输入 + `Gemini 4 Neon (copilot)` Extra High 交叉 1，§5.2 组合条款、双腿同环）；口径修正 = §7.5 分层 M 档行字面 = 1+2 ⇒ 本片取 M 档行不构成额度例外、不按 OB-37 降档登记；ADR-068 内如实注记「历次同类片（P124/P131/P141）按高风险行 1+3/1+4 执行、本片经用户 2026-12-26 裁定按 M 档行 1+2 执行（预算背景 = 本月 Copilot Max 已用 99%、额外预算 0%）、不得作先例」。
- ④：⑥ 判读二义（方案书「未执行」vs 主控注「对照门已在真实 argv 通过」）交 ③ 复核统一口径；报告按 ③ 结论落笔、不预判。
- ⑤：转录件瑕疵认可发现与处置——② 落槽位对账件 `03-p135-elevated/slot-payloadlen-reconciliation.md` + 报告 §残余如实登记三处瑕疵（§0/§11 过度声称、§1 缺首轮 C2 逐字输出、§12 说明；⑦ 交叉补记第四处顺序瑕疵）；tmp 转录件零改动、引用以磁盘槽位表与终局 JSON 为准。
- b：采纳 §11（案 B ⇒ INSTALLATION 对镜像 + numstat 对称 + G3(a.1)/G6-4/G4b 规避）。
- c：采纳 §12 全清单；ADR-068 必登记；CONTRACTS 零改动须 ⑨ 机械核对；显式零改动清单逐件对证。
- d：确认（Windows 本机、不开 VM/代理、探针 0、无新提升腿、P135 证据只读引用）。
- e：确认（② Flash 必派 + 升级条款须 ADR-068、下不为例、不得作先例；③ Flash ≥1（G7-g）；⑤ V4 Pro 1+1；⑥ MAI ≤3 必做；盲审必抽 1（触「身份」、⑦ 前、不附清单、另计 +1）；⑦ 案 B；⑧ 实派；GLM ×3 实派；探针 0；全档不加轮）。
- 执行要求：裁定后按 ② → ③ → ④ → ⑤ → ⑥ → 盲审 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 无人值守执行；停于 ⑩ 报授权不提交；仅 origin SSH、绝不 gitee；不宣称 S-G1/S-G8 解锁、门表零改动、不改准则（v1.99）、零生产代码 `internal/**`、P135 提升腿不重跑、判定式结论不得自行改判门表状态。
- 登记：ADR-068 已落 `docs/ADR_REGISTER{,_EN}.md`（ADR max 67→68）；`OB-167` 已落 §12.4（OB max 166→167）。

## 3 判定式复验结论

### 3.1 P1 / P2 / P3 逐因子

| 因子 | 结论 | 依据摘要 |
|---|---|---|
| P1（enforcement 真实接入落地） | **真** | 三锚成立：旗标解析 `cli.go:350` / `:364-376` / `:421` / `:535` / `:664` / `:806` 与 `cli_agent_identity_test.go:259`；anchor `identityWiring=dedicated` / `identityWriteProof` 71 字符 / `managedWriteProofShape=creation` / SHA `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333` / 533 B；转录 §9 `:453` argv 含 `--agent-identity dedicated:pfrail-agent`；§8 四腿 OK |
| P2（S1 同身份恒拒解除实证） | **假** | guard 预检与 Step 6b 通过：acl apply ok=true / 5 项 true / revert zero-difference（仅相对 rerun7 基线，见 §5 披露）；真实 dispatch 三事件 = 部分：permit claimed、R payloadLen 1125、launch-intent payloadLen 815、spawn pid 3060、子进程运行；无 `identity.*`、无 `terminal-closure.*`；state-events 11 条终态 FAILED；终局串原文 = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`；S1 对照件子面未满足：探针 0、P124 裁定 b 口径、跨实例 FileID 不可行 |
| P3（七项验收口径可执行且通过） | **假** | 七项无一可判整体通过（逐项见 3.4）：① 通过（仅可用性面）、② R-1 不可执行、③ 未通过、④ 未执行、⑤ 部分、⑥ 部分、⑦ 未执行 |

合取结果：`S-G8-unlockable := P1 ∧ P2 ∧ P3` = 真 ∧ 假 ∧ 假 = false ⇒ S-G8 维持 blocked；本片不宣称解锁、不改门表、不自行判 S-G 门。

### 3.2 四反例

| 反例 | 结论 | 依据 |
|---|---|---|
| ① 守恒 | **成立（原判据保留）** | 守恒判据 = 受保护域任一 mutation right 获授 ⇒ REFUSED、零 dispatch（P114 §4 原文）；历史 restricted 负例 P124 ce1 2/2 PASS；P135 为受保护域观测通过后的 dedicated 正向派发（非 mutation right 获授后的派发）；同条件负例本片未新增（探针 0）；补充实测（1314 恒拒、identity 恒拒+回收）不替代原负例；方案书 §3 ① 的「口径重写 / 零 dispatch 子句已失效」按 ⑦ H-1 更正 |
| ② 身份回归 | **成立** | 1314 恒拒、current 腿 OK；`TestStartManagedDedicatedNeverFallsBackWindows` 存在 + P124 PASS 引用 |
| ③ S1 同身份对照 | **成立** | 同实例确定性 + 拒因恒同；跨实例不可行如实标注；`sha256:3bc7b850…7fe5eb` 仅历史记录 |
| ④ 平台等价 | **成立** | Windows 本机；无 VM/代理；`GOOS=linux go vet` 编译面 + CI ubuntu 腿 |

### 3.3 四推翻条件

| # | 条件 | 核查 | 依据 |
|---|---|---|---|
| ① | 受管进程实际以操作员令牌运行 | **未命中** | 无回落操作员令牌：anchor `identityWiring=dedicated` + `managed-process.identity.json` + 特权授予前 1314 实证 dedicated 路径 |
| ② | guard 观测仍判定操作员令牌却返回 nil | **未命中** | 观测走身份观测域 + `identityWriteProof` 非空；无操作员令牌被判 nil 证据 |
| ③ | ACL 供给后 REFUSED 且归因不可复现 | **未命中** | apply ok=true、5 项 verification true、revert zero-difference（相对 rerun7 基线口径）、归因可复现 |
| ④ | Step 6b 通过但七项口径任一不可执行 | **命中（首命中）** | Step 6b 通过 且 ② R-1 不可执行 ⇒ 按 P114 §4 原文断言推翻、S-G8 维持 blocked；其余结果只归 P3、不作为④依据 |

条件④ 为首次命中（P124 / P131 时前提不成立）；本片不自行改门表，结论交停点 1 用户裁定（已裁，见 §2）；报告不作任何解锁表述。

### 3.4 P108 §4.3 七项口径

| 项 | 判定 | 依据 |
|---|---|---|
| ① 可用性 | **通过（仅可用性面）** | P124 读数引用；P135 `inputs/availability.json` 为 gen 离线声明（`doDigest(..., "declared")`），不能充当真实探针 |
| ② 禁闭证明与注入 | **R-1 不可执行** | 凭据未供给（P124 口径）；本片无新证据 |
| ③ 端到端终态 | **未通过（fail-closed）** | C2 为生产装配路径对离线 `agent-stub.exe` 的真实派发（非真实 host-auth 候选端到端）；运行止于 launch-identity 拒绝、未到达 terminal-closure；真实 host-auth 候选未验；无 completed / 无 postflight |
| ④ 三态注入 | **未执行（部分观测）** | `stub.pid` 5 B 非空、`stub-child.pid` 0 B 空；缺失态未注入 |
| ⑤ 计量可核 | **部分（不判通过）** | `usage.json` 可严格解码 `{"calls":2,"tokens":123,"durationMs":5}`；`cost-ledger` `settledAmountMicros=0` / `unknownReservedAmountMicros=1000`、无 R/C 摘要结算条目 |
| ⑥ 矩阵对照准入接受 | **部分（不判通过）** | ③ 统一裁定：对比门在真实 argv 上运行并放行；记录源 gen 离线声明、不构成真实矩阵对照；不改 P3 = 假 |
| ⑦ 负例注入 | **未执行** | `stopped` 为 identity 拒绝回收路径、非负例注入 |

结论：`S-G8-unlockable := P1 ∧ P2 ∧ P3` = false ⇒ S-G8 维持 blocked、不宣称 S-G1/S-G8 解锁、门表零改动；即便逐因子全真也只进入可重评面（重评结论另行裁定）；该结论受门表当前 `BLOCKED`（`s1-exit.md:52`）支持（门表无独立 S-G8 行）。

## 4 变更概要与登记

### 4.1 文档登记

| 文件对 | numstat CN/EN | 落点 |
|---|---|---|
| `docs/INSTALLATION{,_EN}.md` | `+3/-0` / `+3/-0` | §1.2 标题 `:58` / 空行 `:59` / 段落 `:60`，直连 `:61` `## 2.`；与方案书 §7.2 案 B 草案逐字一致（⑧a 注：此直连为 +3/-0 裁定形态固有） |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | `+1/-0` / `+1/-0` | §12.4 `OB-167` `:1319`，紧接 OB-166；CN `**已登记**` / EN `**Registered**`；OB max 166→167；含入库副本路径；规则正文与版本 v1.99 未动 |
| `docs/ADR_REGISTER{,_EN}.md` | `+1/-0` / `+1/-0` | ADR-068（CN `:79` / EN `:80`）；ADR max 67→68；含口径修正 + 硬边界（含 CONTRACTS 零改动、准则规则正文与版本 v1.99 零改动仅 §12.4 追加 OB-167 `+1/-0`） |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | `+26/-0` / `+26/-0` | 台账 P142 段（起跑 24 + 停点 1 两行；停点 1 裁定 CN `:3706` / EN `:3693`） |
| `docs/DEV_PLAN{,_EN}.md` | `+1/-0` / `+1/-0` | P142 条目 CN `:247` / EN `:248`；`- [x]` 完成态（⑧b 定稿） |

### 4.2 环境前置登记（案 B）

- 落点：`docs/INSTALLATION{,_EN}.md` §1.2 新节（CN/EN 各 `+3/-0`，标题 + 空行 + 段落；段落直连 `## 2.`）。
- 要点：`dedicated` 提升运行须持 `SeAssignPrimaryTokenPrivilege`；默认仅授 LOCAL SERVICE / NETWORK SERVICE、Administrators 默认不持；缺失时 `CreateProcessAsUserW` 1314 fail-closed、绝不回落当前操作员令牌；环境处置 = LSA 授权 + 注销重登；其余受管身份特权未实测、不在此声明。
- 边界：案 A（CONTRACTS）不落 ⇒ `docs/CONTRACTS{,_EN}.md` 零改动（⑨ 机械核对）。

### 4.3 P122 风险兑现闭环（OB-167）

- 实测兑现范围：**仅** `SeAssignPrimaryTokenPrivilege`（LSA 授权 Administrators + 注销重登 + `secedit` 确认 + 探针四腿 OK + 真实 dispatch 推进至 launch-identity 恒拒并回收）。
- 未宣称面：其余特权未实测、不作闭环宣称；`SeIncreaseQuotaPrivilege` 仅为既有观测，不写入闭环范围（⑦ Sol r1 H-2 整改后 `OB-167` 仅保留 `SeAssignPrimaryTokenPrivilege`）。
- 闭环依据：tmp 原件 SHA256 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1` + 入库副本 `03-p135-elevated/03-transcript-20261226.txt`（`OB-167` 行内并列两路径，⑦ 交叉 N-6 闭合）。

### 4.4 证据包与输入概览

- 证据根：`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`；`03-p135-elevated` 34 件（32 复制 + 2 派生）；`04-reviews/`（输入包、差异快照、⑤/⑥/盲审/⑦ Sol r1–r3/Neon 报告）；`06-dispatch-receipts/` 22 件；`06-glm/` `batch1.md` / `batch2.md` / `batch3.md`；`05-gates/` 04 日志 9 件 + 终稿日志 12 件（命令复验 8 件 + 三作用域 gate-final 3 件 + encoding-final 1 件）；`MANIFEST.md` + `SHA256SUMS.txt`。
- 输入包：`04-reviews/05-input-package.md`（审查共享只读材料，历次整改后定稿）与 5 份差异快照（`05-input-docs.diff`、`05-input-changes.diff`、`07-input-changes.diff`、`07-input-changes-r2.diff`、`07-input-changes-r3.diff`）。
- 证据保真：tmp/P135 工作集零改动（34/34 原件事后复核一致）；`slot-payloadlen-reconciliation.md` 为槽位与瑕疵永久对账依据。

### 4.5 显式零改动清单

- `docs/CONTRACTS{,_EN}.md`：CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`。
- `docs/validation/s1-exit{,_EN}.md`：CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`。
- 准则规则正文与版本（v1.99，仅 §12.4 记录态追加 OB-167）；schemas 与 fixtures（157）；`tools/gates/**`；生产代码 `internal/**`。
- 冻结报告对与证据包（P114 / P121 / P124 / P125 / P131 / P140 / P141 等）；`tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读复用、零改动）。
- sessbridge；README / OPERATIONS / ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY / DOCUMENTATION_PLAN / S1_SUPPORT_MATRIX / RELEASE_NOTES；`.github`。

## 5 证据包与校验

- 证据根：`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`；payload 件数见 `MANIFEST.md`（106 件），连同 `MANIFEST.md` 与 `SHA256SUMS.txt` 构成完整包（108 件）；`SHA256SUMS.txt` 每行 `<64 位小写 hex>  <相对路径>`（相对路径升序，原始字节哈希，含 `probe-main.raw.txt` 的 CRLF 字节）。
- 输入包与差异快照：`04-reviews/05-input-package.md` 与 5 份差异快照 `05-input-docs.diff` / `05-input-changes.diff` / `07-input-changes.diff` / `07-input-changes-r2.diff` / `07-input-changes-r3.diff`。
- ⑥ sixstage 围栏：r1/r2 正文与 `04-reviews/06-independent-scan-r1.md` / `06-independent-scan-r2.md` 去 BOM 后逐字节一致（见 §6 两处围栏）。
- 编码与回执：`06-dispatch-receipts/` 22 件，均含 OB-161 六字段（`role` / `model` / `stage` / `startedAt` / `reason` / `retryOf`）与精确 `startedAt`；逐件 JSON.parse 校验通过；`06-glm-batch1.json` 源含 CRLF（8 处）已按无 BOM + LF 归一（内容不变）；`06-glm/batch1.md` 归一为 BOM + LF；其余复制件逐字节一致。
- 可解析直接链接（自 `docs/validation/` 起）：[证据包 MANIFEST](evidence/P142-S2-SG8-REVALIDATION-3/MANIFEST.md)、[SHA256SUMS](evidence/P142-S2-SG8-REVALIDATION-3/SHA256SUMS.txt)、[③ 事实核对报告](evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md)、[⑥ r1 独立扫描](evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r1.md)、[⑦ Sol r1 终审](evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r1.md)、[⑦ 交叉 Neon](evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-cross-review-neon.md)、[GLM batch2](evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch2.md)。

### 5.1 证据披露要点

- 转录件四处瑕疵（编号 (i)–(iv)，详见 `03-p135-elevated/slot-payloadlen-reconciliation.md` §3）：(i) §0/§11 过度声称「R+C+terminal-intent 落盘」与磁盘空槽不符；(ii) §1 缺首轮 C2 逐字输出；(iii) §12 说明「不涉及仓库文件改动」为归档当时口径；(iv) §0/§9 将执行序写作 spawn → launch receipt，与契约/派发器真实序相反。
- rerun6 残留：`acl-state-rerun6` 未执行 revert，`acl-state-rerun7` 基线捕获时 run-root 已含 `pfrail-agent` 显式 deny ACE，故 `zero-difference` 仅相对 rerun7 基线成立；本片不补跑 revert，登记为后续清理 P135 工作集时的连带处置项。
- probe 更名：`probe/main.go` → `03-p135-elevated/probe-main.raw.txt`（5023 B、144 处 CRLF；以 `.gitattributes` 既有 `docs/validation/evidence/**/*.raw.txt -text` 规则保真；SHA256 `2E08FB5F0F9BA75269743A66E707D983775A868D9AAB9A3D7C19045AEAF732F6`）。
- 34→32 去重：`inputs/authorization.json`、`inputs/cost.json` 分别与 `run-root/authorization-ledger.jsonl`、`run-root/cost-ledger.json` 逐字节相同，故不重复复制（包内 `inputs/` 无此二件）。
- `03-verify/03-fact-check-report.md` 中对账件 `11453 B` 读数为初验时点（2026-12-26T23:24）读数；整改后最终字节以 `MANIFEST.md` 为准。
- ⑥ r2 报告 Section C 一处哈希转述失真串（`…CBV?`）勘误：正确 64 字符值为 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`；核对以该值为准（归档件不改历史原文）。
- `freedom-list.md` F-11 起跑期 OB-37 口径已被停点 1 裁定替代（指向 `02-stop1/02-stop1-ruling.md` 与 ADR-068）：不属额度例外、不按 OB-37 降档登记、不得作先例。
- ⑥ 判读差异：方案书 §5 原文「未执行」以 ③ 统一裁定「部分」为准（对比门在真实 argv 上放行；记录源 gen 离线声明）；不改 P3 = 假。
- 真实 host-auth 候选未验、未到达 terminal-closure、终局未结算（`settledAmountMicros=0`）。

## 6 审查链

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① 复验方案书 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | 方案书完成（判定式 false + 四反例 + 四推翻条件 + 七项口径 + 两案草案 + ⑦ 锁定复核；`DESIGN: DONE`） |
| ② 停点 1 后登记 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 案 B §1.2 + OB-167 + ADR-068 + 台账停点 1 段 + `03-p135-elevated/` 34 件；各对 numstat 对称 |
| ③ 事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | `VERIFY: PASS`（三锚 + ⑥ 统一裁定 = 部分；Medium+ 0） |
| ④ 本地验证 | 主控 | 1 | gofmt / build / vet / linux vet / go test 默认与 c6slot / contracts 4/4 / SELFTEST 849/849（见 §9） |
| ⑤ r1 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS WITH FIXES`（Medium+ 0；Low 1 L-1 / Info 2 I-1、I-2）；1+1 余 1 |
| ⑥ r1 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: FINDINGS`（Low 1，与 ⑤ L-1 同型）；2/3 |
| ⑥ r2 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS`（0 发现）；2/3 |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1 | `BLIND REVIEW: PASS WITH FIXES`（Medium 2 + Low 1；另计 +1） |
| ② blindfix | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 盲审 Medium 2（台账口径冲突 / DEV_PLAN 状态冲突）+ Low 1（A2 哈希期望文本）整改 |
| ⑦ Sol r1 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: FINDINGS`（High 2 H-1/H-2 / Medium 4 M-1..M-4 / Low 4 L-1..L-4） |
| ② fix-sol-r1 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | Sol r1 各项整改（守恒判据恢复 P114 原文、OB-167 收窄、条件④ 收窄、C2 区分、执行序、台账状态、L-1/L-4 等） |
| ⑦ Sol r2 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: FINDINGS`（H-1/M-1 输入包残留 + L-5；H-2/M-2/M-3/M-4/L-1/L-4 闭合；L-2/L-3 承接） |
| ② fix-sol-r2 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 共享输入包 §3 两行同步（H-1/M-1 残留闭合） |
| ⑦ 交叉（Neon） | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`（Medium 4 N-1..N-4 / Low 2 N-5..N-6 / Info 1 N-7） |
| ② fix-neon | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | Neon N-1..N-6 整改（更名披露、顺序瑕疵第四处、rerun6 残留披露、ADR/台账边界措辞、锚点校准、OB-167 入库副本路径） |
| ⑦ Sol r3 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 1 | `FINAL REVIEW: PASS WITH FIXES`（H-1/M-1/N-1..N-6 闭合；余 3 Low R3-1..R3-3；M 档 1+2 用尽） |
| ② fix-sol-r3 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | Sol r3 R3-1..R3-3 闭合（四处瑕疵摘要统一、准则边界、dacl 引文精度） |
| GLM batch1 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH1: PASS`（27 项核对全 PASS；观察 O-1） |
| GLM batch2 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH2: FINDINGS`（B2-F-1 Medium；观察 B2-O-1..B2-O-4） |
| GLM batch3 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH3: PASS`（核对 14 项全 PASS；Info F-1..F-3） |
| ② fix-glm | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | GLM batch2/batch3 Info 小修（对账件与 ③ 报告 dacl 引文；输入包台账锚点） |
| ⑧ 文档 | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | a / b | ⑧a 报告对初稿；⑧b 定稿回填与完成态同步 |

### ⑥ r1 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A 扫描范围与方法

基于基线 `HEAD=b660943e4e19e48782f31918b234ff02da76feb3`，只读复核共享输入包、三份裁定材料、差异快照、③ 报告、关键派生件、生产装配代码、台账、门表及双语登记原文；逐锚核对 P114 判定式、三锚证据、暂存范围、编码保真与硬边界。

## Section B 发现表

| # | SEVERITY | 位置 | 说明 |
|---|---|---|---|
| 1 | Low | docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/01-plan/01-proposal-r1.md:183；docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md:52 | 方案书复制清单将 `probe/main.go` 写作目标名 `probe-main.go`，实际入库名为 `probe-main.raw.txt`；对账件和③报告已说明字节保真，但该源→目标更名尚缺少报告对单一锚点，⑧a 的清单若未保留映射仍可能造成重检歧义。 |

## Section C 核验细节

- 判定式 `P1=true ∧ P2=false ∧ P3=false` 经三锚复核成立：旗标声明、装配流和真实 argv 在位；anchor 字段与真实 `dedicated:pfrail-agent` 一致；P2 因 launch-identity 未达成且 S1 同身份摘要未满足而假；P3 因七项仍有不可执行、未通过、部分或未执行项而假。
- ⑥统一裁定成立：门在真实 C2 argv 上运行并放行，`enforcement.json/capability.json` 的记录源为 `gen` 离线声明；因此只记为部分，不判通过，不改变 P3=false。
- 推翻条件④首命中成立，报告口径必须维持 blocked；门表无独立解锁证据，未见解锁宣称或门表修改。
- 案 B 文本落点、OB-167、ADR-068 和台账 P142段均与裁定转录对应；CN/EN numstat 分别对称，OB 状态闭集合法，未宣称其他特权已闭环。
- 槽位 payloadLen 与字节数逐槽相符；completion/terminal-intent 均为16字节空槽；三处转录瑕疵和终局 JSON 均已保真登记。
- 暂存快照未显示生产代码、门禁、schema、fixtures、冻结报告对、CONTRACTS或门表改动；P135工作集原件复核口径为34/34相等。

## Section D 可证伪性

- 若三锚中的任一锚失配、真实摘要无法绑定 dedicated身份，或P135 evidence可被证明不是该run的原始产物，P1结论应反转。
- 若 launch-identity发布成功、S1同身份实证补齐且P3七项全部可执行通过，P2/P3可能反转，但任一因子反转不足以推翻当前整体 false。
- 若后续真实矩阵探针取代离线声明并证明⑥通过，只改变P3的⑥子项和 P3整体可重评面，不单独改变当前P2=false。
- L-1可通过⑧a清单明确源→目标映射并与方案书目标名一致而闭合。

## Section E 未验证部分与推翻条件

- 本轮未重跑P135提升腿、未执行VM或代理探针、未改生产代码，未提交或推送。
- MANIFEST与SHA256SUMS尚按既定阶段预告在⑧a补齐，当前G8-a红态属未闭合阶段，不作为本轮额定缺陷。
- P142报告对和其最终双语镜像尚未落盘；⑧a前不得作已归档完成声明。
- 当前证据的编码与SHA256逐项以③及对账件机读结果为依据，本轮未额外启动终端重算字节；若源件重命名后哈希或字节数变化，L-1将升级为保真问题。

INDEPENDENT SCAN: FINDINGS
```

### ⑥ r2 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A 扫描范围与方法
基于基线 `HEAD=b660943e4e19e48782f31918b234ff02da76feb3` 的 r2 盲审复核，只读核验共享输入、整改后快照、停点裁定、③ 报告及工作区原文。硬约束复述：不宣称 S-G1/S-G8 解锁；门表、CONTRACTS、准则 v1.99 零改动；生产代码、门禁、Schema、fixtures、冻结证据包、P135 tmp 工作集零改动；探针 0、提升腿未重跑、不提交、不推送、不做 gitee。

## Section B 发现表
| # | SEVERITY | 位置 | 说明 |
|---|---|---|---|
(no findings)

## Section C 核验细节
- 台账旧口径在工作区原文已闭合：[docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3691)、[docs/t027/REMAINING_SLICES_EN.md](docs/t027/REMAINING_SLICES_EN.md#L3678)；中英文均为 M 档 1+2、无额度例外、无 OB-37 降档登记。四份实际文件中未检出旧口径残留。
- DEV_PLAN 状态已改为停点 1 已裁定、进行中：[docs/DEV_PLAN.md](docs/DEV_PLAN.md#L247)、[docs/DEV_PLAN_EN.md](docs/DEV_PLAN_EN.md#L248)，双语状态一致。
- A2 哈希已订正：[③ 报告](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L15)期望与实测均为 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CBV?`? 实际64字符为 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`，与原件及 tmp 原件 SHA256 相等，未检出其他66字符误串。被冻结快照中保留的旧66字符串只存在于 [05-input-changes.diff](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-changes.diff)，属于原样保留的整改前快照，live报告与整改后快照均无此串。
- numstat 对称：ADR/OB/DEV 各 CN/EN `+1/-0`，INSTALLATION 各 `+3/-0`，台账各 `+26/-0`。双语表格扫描未发现列数破损，`〔〕` 无管道字符影响。
- 编码核验：主文档及新增 `.md` 均 BOM+LF；`03-transcript` 等 txt 与 JSON 无 BOM+LF。`probe-main.raw.txt` 的 CRLF 与源件逐字相同，由既有 raw.txt保真规则处理，源/目标 SHA256 相等；不构成新编码缺陷。
- Node UTF-8 对账检出未知新 CJK 字符数为 0；仓库 G6 门 `TOTAL_FAIL=0`，其中 G6-4 PASS。
- P1 真、P2 假、P3 假保持不变；⑥ 裁定为部分；推翻条件④首命中仍成立，公式 `S-G8-unlockable := P1 ∧ P2 ∧ P3 = false`，维持 S-G8 blocked、不宣称解锁。
- 暂存范围未命中 CONTRACTS、门表、准则、生产代码、门禁、Schema、fixtures、冻结切片报告或 P135 tmp 工作集；HEAD 与基线一致，未执行提交或推送。

## Section D 可证伪性
- 若工作区四份改动行重新出现旧口径、或 DEV_PLAN 对 P142 的状态被改回待裁定，即本轮口径同步结论反转。
- 若 policy-anchor 实测、③ 期望与 live 原文任何一处哈希不一致，A2 结论反转。
- 若新提交流中出现禁止目录、冻结报告或门表改动，或 G3/G4b/G6 门禁失败，PASS 结论反转。
- 若 launch-identity/同身份实证补齐且 P3 七项口径全部可执行通过，P2/P3 可重评；当前仍不改变整体公式 false。

## Section E 未验证部分与推翻条件
- P135 提升腿未重跑，VM/代理、网络探针及真实矩阵均未新增；仅复核既有证据。
- MANIFEST 与 SHA256SUMS 仍待 ⑧a 收口；其缺失不转为本轮新增缺陷。
- r1 probe 复制件更名的 Low 映射由既定 ⑧a 残余与清单收口，本轮不要求改文件。
- 推翻条件①②③未命中，④仍首命中；未发现可维持解锁的新证据。
- 未验证部分不得被用于宣称解锁、门表解锁或 S-G1/S-G8 重判。

INDEPENDENT SCAN: PASS
```

## 7 发现与处置

| 编号 | 来源 | 级别 | 处置 |
|---|---|---|---|
| ⑤-L-1 | ⑤ r1 | Low | probe 复制件目标名与方案书跨节清单不一致（`.raw.txt` 保真）→ 报告 §5.1 / MANIFEST 显式披露源→目标映射；闭合 |
| ⑤-I-1 | ⑤ r1 | Info | §1.2 段落直连 `## 2.` 的风格注记（numstat +3/-0 固定形态，CommonMark 语义正确）→ 报告 §4.1 注记；记录态 |
| ⑤-I-2 | ⑤ r1 | Info | ③ 报告两条旁注（生产旧注释漂移、门表无独立 S-G8 行）认可 → 记录态 |
| ⑥-r1-Low | ⑥ r1 | Low | probe 源→目标映射缺报告对单一锚点 → 报告 §5.1 披露 + MANIFEST 归档说明映射（含既有 `-text` 规则）；闭合 |
| 盲审-M-1 | 盲审 | Medium | 台账 / ADR 中 ⑦ 口径互相冲突 → ② blindfix 统一为停点 1 裁定口径（M 档 1+2、不构成额度例外、不按 OB-37 登记、不得作先例）；Sol r1 复核通过 |
| 盲审-M-2 | 盲审 | Medium | DEV_PLAN 仍写待裁定 → ② blindfix 更新为「停点 1 已裁定、进行中」；⑧b 定稿已置 `[x]`；闭合 |
| 盲审-L-1 | 盲审 | Low | ③ 报告 A2 期望哈希文本多写字符 → ② blindfix 订正为 64 字符真值；闭合 |
| Sol-r1-H-1 | ⑦ Sol r1 | High | 守恒判据被改写为「零 dispatch 子句失效」→ ② fix-sol-r1 恢复 P114 原文（受保护域任一 mutation right 获授 ⇒ REFUSED、零 dispatch）；Sol r2/r3 闭合 |
| Sol-r1-H-2 | ⑦ Sol r1 | High | `OB-167` 点名 `SeIncreaseQuotaPrivilege` 超出硬边界 → ② fix-sol-r1 双语删除旁注（仅留 `SeAssignPrimaryTokenPrivilege`）；Sol r2 闭合 |
| Sol-r1-M-1 | ⑦ Sol r1 | Medium | 条件④ 依据并列「未通过」→ ② fix-sol-r1 收窄为 ② R-1 且其余归 P3；r2 发现输入包残留 → ② fix-sol-r2 同步；Sol r3 闭合 |
| Sol-r1-M-2 | ⑦ Sol r1 | Medium | C2 为离线 `agent-stub.exe` 派发而非真实 host-auth 候选 → ② fix-sol-r1 显式区分；保留 ③ 未通过；Sol r2 闭合 |
| Sol-r1-M-3 | ⑦ Sol r1 | Medium | Step 6b 执行序与转录顺序错误 → ② fix-sol-r1 校准 ③ 全序；⑦ 交叉补第四处瑕疵 → 对账件 (iv)；Sol r3（N-2）闭合 |
| Sol-r1-M-4 | ⑦ Sol r1 | Medium | 台账状态仍写待用户裁定 → ② fix-sol-r1 同步为「已裁定、进行中」；Sol r2 闭合 |
| Sol-r1-L-1 | ⑦ Sol r1 | Low | 对比门「无任何产物」表述过强 → ② fix-sol-r1 收窄为「不认领本轮 permit、不产生本轮新派发工件」；Sol r2 闭合 |
| Sol-r1-L-2 | ⑦ Sol r1 | Low | 起跑 `freedom-list.md` F-11 旧 OB-37 口径 → 报告 §5.1 披露指向停点 1 裁定与 ADR-068（不属额度例外、不按 OB-37 登记、不得作先例）；Sol r2 承接 → 闭合 |
| Sol-r1-L-3 | ⑦ Sol r1 | Low | ⑥ r2 报告 Section C 的 `…CBV?` 转述失真串 → 报告 §5.1 勘误（正确 64 字符值）；Sol r2 承接 → 闭合 |
| Sol-r1-L-4 | ⑦ Sol r1 | Low | 输入包无测试包计数 5 处误写 → ② fix-sol-r1 修订；最终报告按日志记 15 包 ok、4 个 `[no test files]`；Sol r2 闭合 |
| Sol-r2-H-1 | ⑦ Sol r2 | High | 共享输入包 §3 残留「零 dispatch 子句已失效」→ ② fix-sol-r2 同步 P114 原文口径；Sol r3 闭合 |
| Sol-r2-M-1 | ⑦ Sol r2 | Medium | 共享输入包条件④ 依据残留学 → ② fix-sol-r2 同步为 ② R-1；Sol r3 闭合 |
| Sol-r2-L-5 | ⑦ Sol r2 | Low | r1 报告工作区相对链接从证据目录不可解析 → 本报告 §5 增补从 `docs/validation/` 出发可解析的 7 个证据锚点链接（`evidence/...` 路径）；⑧b 闭合 |
| Neon-N-1 | ⑦ 交叉 Neon | Medium | probe 更名披露不足 + 对账件自述与机读底稿失配 → ② fix-neon 对账件 §4 补记更名 / CRLF / 去重 / 残留并更正末句；Sol r3 闭合 |
| Neon-N-2 | ⑦ 交叉 Neon | Medium | 转录 §0/§9 执行序写反未登记第四处瑕疵 → ② fix-neon 对账件 §3 补 (iv) 与 ③ 全序校准；Sol r3 闭合 |
| Neon-N-3 | ⑦ 交叉 Neon | Medium | rerun6 未 revert 残留未披露 → ② fix-neon 对账件 §4 与 ③ 报告如实披露（`zero-difference` 仅相对 rerun7 基线）；Sol r3 闭合 |
| Neon-N-4 | ⑦ 交叉 Neon | Medium | ADR-068 / 台账「准则零改动」措辞与 OB-167 矛盾 → ② fix-neon 校准为「规则正文与版本 v1.99 零改动、仅 §12.4 追加 OB-167」；Sol r3 闭合 |
| Neon-N-5 | ⑦ 交叉 Neon | Low | ③ 报告四处引用 / 表述精度瑕疵 → ② fix-neon 校准（反例① 列 2 还原、`:73-75` / `:212`、P133 准入文件说明、完整执行序）；Sol r3 闭合 |
| Neon-N-6 | ⑦ 交叉 Neon | Low | `OB-167` 闭环依据仅列 tmp 路径 → ② fix-neon 并列入库副本路径；Sol r3 闭合 |
| Neon-N-7 | ⑦ 交叉 Neon | Info | 34→32 去重说明 / DEV_PLAN 留 ⑧b / 输入包历史整改痕迹 → ② fix-neon 对账件 §4 补去重说明；DEV_PLAN ⑧b 定稿置 `[x]`；记录态 |
| Sol-r3-R3-1 | ⑦ Sol r3 | Low | 摘要仍写「三处」与对账件 `11453 B` 初验读数时点 → ② fix-sol-r3 同步「四处」并标注初验时点；本报告 §5.1 以四处 + 最终字节为准；闭合 |
| Sol-r3-R3-2 | ⑦ Sol r3 | Low | 输入包「准则零改动」笼统 → ② fix-sol-r3 统一为「规则正文与版本 v1.99 零改动、仅 §12.4 追加 OB-167」；闭合 |
| Sol-r3-R3-3 | ⑦ Sol r3 | Low | `dacl` 引文格式缺 `D:` 前缀 → ② fix-sol-r3 改为「首个 ACE 即该 deny ACE，原文以 `D:` 前缀起」；闭合 |
| GLM-O-1 | GLM batch1 | Info | ③ 报告引用 `runtime_agent.go:2022-2046` 行号区间偏宽，逻辑一致、非 FAIL → 记录态（该锚在 ③ 报告 §3；报告对 §3.4 不引用该行号区间） |
| GLM-B2-F-1 | GLM batch2 | Medium | 报告对 §3.1 P1 行锚 SHA 记为 66 位十六进制（多写 2A）→ ⑧b 订正为 64 位真值 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`；闭合 |
| GLM-B2-O-1 | GLM batch2 | Info | §7 GLM-O-1 行括注定位归属失准 → ⑧b 改写为「该锚在 ③ 报告 §3」；闭合 |
| GLM-B2-O-2 | GLM batch2 | Info | Sol-r2-L-5 行所述相对链接按字面未兑现 → ⑧b 在 §5 增补 7 个可解析证据锚点链接并同步该行措辞；闭合 |
| GLM-B2-O-3 | GLM batch2 | Info | 守恒判据头部转述与 P114 §4 原文用词差异（操作性判据逐字保留）→ 记录态 |
| GLM-B2-O-4 | GLM batch2 | Info | 对账件侧 dacl 引文 D: 前缀笔误（报告对正确）→ ② fix-glm 去除反斜杠；闭合 |
| GLM-B3-F-1 | GLM batch3 | Info | 共享输入包 §4.1 台账锚点偏一行 → ② fix-glm 订正为起跑段 CN :3704 / EN :3691、裁定段 CN :3706 / EN :3693；闭合 |
| GLM-B3-F-2 | GLM batch3 | Info | 台账停点 1 裁定行为忠实缩写（转录与 ADR-068 保留全量）→ 记录态 |
| GLM-B3-F-3 | GLM batch3 | Info | 守恒判据主体名词转述差（操作性判据逐字保留、③ 与输入包同用同一转述）→ 记录态 |

残余开放风险（交后续片）：identity/closure 恒 unproven、真实 host-auth 候选未验、终局未结算、P135 工作集残留后续清理（rerun6 revert 与 tmp/P135 清理）、⑥ r2 转述失真已勘误（正确值见 §5.1）；GLM batch2（1 项 Medium 由 ⑧b 订正闭合；观察 4 项已处置/记录）与 GLM batch3（PASS；Info 3 项已处置/记录）结论见上表；不宣称任何门解锁。

## 8 偏离 / 额度例外 / ⑨ 自检

1. 偏离：R = 0、D = 0；无额度例外；② 升级条款未触发（② 7 次派单均 Flash）；⑦ M 档 1+2 为停点 1 用户裁定锁定案 B + 口径修正，不构成额度例外、不按 OB-37 降档登记、不得作先例。
2. 额度例外：无。配额：① 1/2（1+1 余 1）· ② 7 次派单（必派 6 + fix-glm 1；升级条款未触发）· ③ 1 · ⑤ 1/2（1+1 余 1）· ⑥ 2/3 · 盲审 1（另计 +1）· ⑦ Sol 3/3（M 档 1+2 用尽）· ⑦ Neon 1/1 · GLM 3 批（batch1 PASS、batch2 FINDINGS、batch3 PASS）· ⑧ a/b。
3. ⑨ 自检：④ 已实测通过——`gofmt` / `go build ./...` / `go vet`（范围）/ `GOOS=linux go vet`（范围）/ 默认与 c6slot `go test` 均 exit 0（15 包 ok、4 个 `[no test files]`）/ contracts 4/4 / `SELFTEST: PASS 849/849`；⑨ 全量复验与最终门禁读数已实测通过（日志 `05-gates/*-final.txt`；三作用域 `TOTAL_FAIL=0`，日志 `05-gates/gate-final-*.txt`；编码扫描 violations=0，日志 `05-gates/encoding-final.txt`），见 §9。
4. 行为/证据保真声明：判定式 false；守恒判据保留 P114 原文（受保护域任一 mutation right 获授 ⇒ REFUSED、零 dispatch）；⑥ = 部分；tmp/P135 零改动；四处转录瑕疵与 rerun6 残留披露；probe 更名与 CRLF 保真；不改门表/契约/生产代码/准则正文。
5. 硬边界逐条：同 §4.5（CONTRACTS / 门表 / 准则规则正文与版本 v1.99 / schemas / fixtures 157 / `tools/gates/**` / `internal/**` / 冻结报告对与证据包 / tmp/P135 / sessbridge / README 等 / `.github` 零改动；仅 §12.4 追加 OB-167 记录行）。
6. P79 型安全评审：不触发（未改信任边界 / 秘密 / 权限定义；仅登记环境前置与实测特权范围）。
7. 冻结件零改动：P114 / P121 / P124 / P125 / P131 / P140 / P141 报告对与证据包零 diff；v119 及更早快照零改动；P134 / P136 / P139 rig 与证据零改动。
8. 零越界声明：零准则规则正文/版本、零门表、零 schemas/fixtures（157）、零 `tools/gates/**` 判据本体、零生产代码、零 commit/push、零 gitee、零探针、未重跑提升腿、未自动代裁。
9. 报告对自检：CN/EN 行数与逐行形状 0 mismatch（程序化核对）；⑥ r1/r2 `sixstage` 围栏与源文件去 BOM 后逐字节一致；`artifacts` 围栏覆盖全部暂存改动/新增 repo 文件且条数与 `git status --porcelain -uall` 一致（⑧b 定稿后实测复核，覆盖全部暂存路径）。
10. 最终状态：⑧b 定稿（报告对、MANIFEST、SHA256SUMS、22 件回执、05-gates 21 件日志已落盘并暂存；⑧c 已清理 tmp 本片目录；停于 ⑩ 报授权，未提交未推送）。
11. 审查成本与额度：回执 22 件（`06-dispatch-receipts/`），以回执为准；无额外加轮。

## 9 门禁结果

| 项 | 判据 / 内容 | 读数 |
|---|---|---|
| 本地验证 | `gofmt` / `go build ./...` / `go vet`（范围）/ `GOOS=linux go vet`（范围）/ `go test` 默认 / `go test` c6slot（实现类全量执行） | 全绿（exit 0；默认与 c6slot 均 15 包 `ok`、4 个 `[no test files]`；日志 `05-gates/*-final.txt`） |
| gofmt | 仓库 Go 文件空输出 | exit 0、空输出；`05-gates/gofmt-final.txt` |
| go build | exit 0 | exit 0；`05-gates/build-final.txt` |
| go vet | `go vet ./cmd/... ./internal/... ./tools/... ./examples/...` exit 0 | exit 0；`05-gates/vet-final.txt` |
| linux vet | `GOOS=linux go vet`（同范围）exit 0（对向覆盖编译面） | exit 0；`05-gates/vet-linux-final.txt` |
| go test 默认构建 | exit 0，全包 `ok` | exit 0；15 包 `ok`、4 个 `[no test files]`（`internal/adapters 271.158s`、`internal/console 32.582s`）；`05-gates/test-default-all-final.txt` |
| go test c6slot | `go test -count=1 -tags c6slot`（同范围，Windows 本机 c6slot 构建面）exit 0，全包 `ok` | exit 0；15 包 `ok`、4 个 `[no test files]`（`internal/adapters 277.157s`、`internal/console 33.615s`）；`05-gates/test-c6slot-all-final.txt` |
| npm contracts（157） | `node --test tools/contracts/contracts.test.js`（fixtures 157 未改） | tests 4 / pass 4 / fail 0（duration_ms 915.335）；`05-gates/contracts-final.txt` |
| gate selftest | `SELFTEST: PASS 849/849` 起（基线 849/849） | `SELFTEST: PASS 849/849`（exit 0）；`05-gates/selftest-final.txt` |
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4） | 三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=4）；日志 `00-step0/gate-baseline-{index,tree,ci}.txt` |
| tree 门禁 | ⑨ 终稿三作用域门禁（tree） | `TOTAL_FAIL=0`（G1-a / G2 / G3(a) / G4a / G4b / G5 / G6 / G7-a..G7-g / G8-a / G8-b / G9 PASS；G4b unknown=[]）；日志 `05-gates/gate-final-tree.txt` |
| index 门禁 | ⑨ 终稿三作用域门禁（index） | `TOTAL_FAIL=0`（G1-a / G2 / G3(a) / G4a / G4b / G5 / G6 / G7-a..G7-g / G8-a / G8-b / G9 PASS；G4b unknown=[]）；日志 `05-gates/gate-final-index.txt` |
| ci 门禁 | ⑨ 终稿三作用域门禁（ci） | `TOTAL_FAIL=0`（ci 作用域；G4b unknown=[]）；日志 `05-gates/gate-final-ci.txt` |
| 双语镜像 / numstat / G4b / 编码 | 报告对镜像；登记文档对 numstat 对称；`G4b unknown=[]`；编码 BOM + LF | 报告对镜像 0 mismatch（CN/EN 等行数、逐行形状一致）；逐对对称（`INSTALLATION` `+3/-0`、`DELIVERY_DIRECTIVE` / `ADR_REGISTER` / `DEV_PLAN` 各 `+1/-0`、台账 `+26/-0`）；三作用域均 `TOTAL_FAIL=0`；G3(a) PASS；G4a PASS；G4b PASS（`unknown=[]`）；G6-4 PASS；G5(d) PASS；G9 PASS；终稿编码扫描 violations=0（`05-gates/encoding-final.txt`） |

- 注：表内 ⑨ 终稿读数以 `05-gates/*-final.txt` / `gate-final-*.txt` / `encoding-final.txt` 为准；`*-04.txt` 为 ④ 时点读数保留对照。

## 10 ⑧c 收尾

- ⑧c 收尾已执行：已清除 `tmp/P142-S2-SG8-REVALIDATION-3/` 整目录；保留 `tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读工作集）与 `tmp/gates-cache/`；清理后二次回读确认 tmp 顶层仅 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/` 并复核 staged 与 worktree 一致（`git diff --name-only` 空）。

## 11 计量

- 探针 0；R = 0、D = 0；环境（Windows 本机、无 VM、无代理、提升腿未重跑）。
- 审查额度汇总：① 1/2 · ② 7 次（必派 6 + fix-glm 1） · ③ 1 · ⑤ 1/2 · ⑥ 2/3 · 盲审 1（另计 +1）· ⑦ Sol 3/3（1+2 用尽）· ⑦ Neon 1/1 · GLM 3 批（batch1 PASS、batch2 FINDINGS、batch3 PASS）· ⑧ a/b。
- 派单回执：22 件（OB-161 六字段、精确 `startedAt`）。
- 提交授权：停于 ⑩ 报「N commit + N push」同轮授权（主提交 + §11.2 回填（如发生）+ 台账补记（如需），仅 origin SSH、绝不 gitee）；本片未执行提交与推送。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 2 commit + 2 push（主提交 + §11.2 回填）；主提交 push：`b660943..fbf28cd main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `fbf28cd`（`fbf28cd4e8d03a05c2a4b93eea0e2641e5186781`；提交信息 `docs: revalidate S-G8 formula and register SeAssignPrimaryTokenPrivilege prerequisite (P142)`，暂存集 120 项）；§11.2 回填提交：`docs: P142 closeout backfill CI evidence (§11.2)`（docs-only；hash 与回填 CI run 见 ⑩ 终态回执） |
| CI run 号 | `52002867692`（head `fbf28cd`，https://github.com/larsonzh/prfrail/actions/runs/52002867692） |
| CI 结论 | **success**：Go ubuntu-latest / Go windows-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿 `GATE REPORT scope=ci changed=120`、`TOTAL_FAIL=0`；两腿 `SELFTEST: PASS 849/849`；包级 `ok` 证据：ubuntu `internal/adapters 15.598s` / `internal/console 7.428s`、windows `internal/adapters 107.099s` / `internal/console 56.959s`（两腿各 15 包 `ok`）；ubuntu **Race 腿** success（6 包 `ok`：adapters 107.033s / chain 2.459s / console 28.594s / gates 4.296s / guard 4.801s / tickets 5.759s）、ubuntu **Contract fixtures 腿** success（npm test）；windows Race 与 Contract fixtures 腿 skipped 属预期 |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: P142 closeout backfill CI evidence (§11.2)`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实）；台账 P142 段：已补注（主提交 hash + CI run + 双腿读数 + ⑩ 回执行数笔误登记）；DEV_PLAN：不适用；ADR：不适用 |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 复验方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（`DESIGN: DONE`；判定式 false + 两案草案 + ⑦ 锁定复核） | `06-dispatch-receipts/01-design.json` |
| ② 停点 1 后登记 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 案 B §1.2 + OB-167 + ADR-068 + 台账 + 34 件证据；各对 numstat 对称 | `06-dispatch-receipts/02-stop1-docs.json` |
| ② blindfix | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 盲审 Medium 2 + Low 1 整改 | `06-dispatch-receipts/02-blindfix.json` |
| ② fix-sol-r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r1 H-1/H-2/M-1..M-4/L-1/L-4 等整改 | `06-dispatch-receipts/02-fix-sol-r1.json` |
| ② fix-sol-r2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 共享输入包 §3 两行同步（H-1/M-1 残留闭合） | `06-dispatch-receipts/02-fix-sol-r2.json` |
| ② fix-neon | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Neon N-1..N-7 整改 | `06-dispatch-receipts/02-fix-neon.json` |
| ② fix-sol-r3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r3 R3-1..R3-3 整改闭合 | `06-dispatch-receipts/02-fix-sol-r3.json` |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS`（三锚 + ⑥ 统一裁定 = 部分） | `06-dispatch-receipts/03-fact-check.json` |
| ⑤ r1 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES`（Medium+ 0；Low 1 + Info 2） | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ r1 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS`（Low 1） | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS`（0 发现） | `06-dispatch-receipts/06-independent-scan-r2.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: PASS WITH FIXES`（Medium 2 + Low 1） | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS`（High 2 / Medium 4 / Low 4） | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS`（H-1/M-1 输入包残留 + L-5） | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ 主读 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: PASS WITH FIXES`（余 3 Low；M 档 1+2 用尽） | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ 交叉 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（Medium 4 / Low 2 / Info 1） | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS`（27 项核对；观察 O-1） | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: FINDINGS`（B2-F-1 Medium；观察 B2-O-1..B2-O-4） | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS`（14 项核对全 PASS；F-1..F-3 Info） | `06-dispatch-receipts/06-glm-batch3.json` |
| ② fix-glm | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | GLM batch2/batch3 Info 小修（对账件 / ③ 报告 dacl 引文 + 输入包台账锚点） | `06-dispatch-receipts/02-fix-glm.json` |
| ⑧a 报告初稿 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a 报告对初稿 + MANIFEST/SHA256SUMS + 回执/日志归档（index / tree `TOTAL_FAIL=0`） | `06-dispatch-receipts/08-docs-a.json` |
| ⑧b 报告定稿 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧b 定稿（终稿读数、GLM 发现入表、完成态同步；⑧c 收尾记录） | `06-dispatch-receipts/08-docs-b.json` |

> ⑩ 回执机械读取 transcript 并附 stdout 原文（派单表 22 条与回执 22 件一一对应）；本片停于 ⑩ 报授权（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生）+ 台账补记（如需），仅 origin SSH，绝不 gitee）。

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/INSTALLATION.md	repo
docs/INSTALLATION_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-briefing.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/baseline-summary.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/02-transcript-20261224.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/03-transcript-20261226.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-apply-result.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-baseline.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-revert-diff.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/acl-revert-result.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/final-error.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/availability.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/capability.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/chain.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/enforcement.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/probe-permit6.marker	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/inputs/request.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/probe-main.raw.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/authorization-ledger.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/completion.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/cost-ledger.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/launch-intent.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/lease.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/managed-process.identity.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/ownership.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/policy-anchor.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/policy-body.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/prebuild-set.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/request.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/events.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/logs/stderr.log	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/logs/stdout.log	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/stub-child.pid	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/stub.pid	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/runs/usage.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/state-events.jsonl	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/run-root/terminal-intent.slot	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/slot-payloadlen-reconciliation.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-changes.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-docs.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-package.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes-r2.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes-r3.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/07-input-changes.diff	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/build-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/build-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/contracts-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/contracts-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/encoding-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gate-index-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gofmt-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/selftest-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/selftest-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-c6slot-all-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-c6slot-all-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-default-all-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-linux-04.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-blindfix.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-glm.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-neon.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-sol-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-sol-r2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-fix-sol-r3.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/02-stop1-docs.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/03-fact-check.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch1.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch2.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/06-glm/batch3.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/MANIFEST.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/SHA256SUMS.txt	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/freedom-list.md	repo
docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/input-list.md	repo
docs/validation/p142-s2-sg8-revalidation-3.md	repo
docs/validation/p142-s2-sg8-revalidation-3_EN.md	repo
```

> 本稿为 ⑧b 定稿；artifacts 按终稿暂存集机械生成（含 ⑧b 新增回执与终稿日志路径）；本轮未执行提交与推送。
