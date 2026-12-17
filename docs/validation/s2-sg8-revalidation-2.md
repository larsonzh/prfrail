# P124 报告：`S2-SG8-REVALIDATION-2`（再次 S-G8 复验 · 判定式 false · 解锁路径缺口三项 · 停于 ⑩ 不提交）

- 切片：`S2-SG8-REVALIDATION-2`（P124；S-G1/S-G8 解锁路径第七步）· 分级 [SLICE] · 验证复验 + 条件实现（停点 1 裁定 a1+a4，零生产实现）· 规模 M · 中高风险
- 日期：2026-12-15 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `da971f2` · 准则 v1.96 未升版
- 角色链（按授权分列）：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ③⑧ `prfrail-tester` / `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1（不附清单） · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3 · ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1（同环） · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · 探针 20 额度
- 边界：不宣称 S-G8 解锁；不改契约、准则规则语义、schema、门表（§12.4 台账登记（r5 挂账 + OB-159 停止决策）系不升版登记、非规则语义变更）；不 commit / push；结论交 S2 前重评

## 1 结论摘要

- 停点 1 裁定：采纳 a1 + a4（现状复验 + 测试/实验面证据补强；零生产实现、零契约、零门表）；a2/a3 本片不实施；三项 Medium+ 风险 R-1/R-2/R-3 按现状复验口径如实记录。
- 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**（P1、P2、P3 均不成立：P1 仅装配透传半面在库，观测未切换且生产无选择面）。
- P2 结构性归因：身份感知 guard 预检半面已由既有 restricted-token 测试实测（0 rights + nil；对策略目录授单条 `Everyone (OI)(CI)W` ACE 即 REFUSED——非逐权枚举，不能外推到 dedicated ACL 供给面），但「Step 6b 通过 + 真实 dispatch」双平台结构性不可达——生产无身份选择面、Step 6b 观测仍 current-only 且 `CONTRACTS.md:231` 约定后续子片协议先行、Windows `RecordRequest` 耐久门为 unproven、Linux 非 current 一律拒绝。
- P3：① host-auth `ai check` 通过（探针 1/20，剩 19）；② R-1 不可执行；③–⑦ 结构性不可执行（fail-closed 归因，不写作通过）。
- 四反例全量：① 守恒（非提升 restricted 面 PASS；提升 dedicated 面待用户执行回传）；② 身份回归（非提升 30 PASS / 2 提升-only SKIP；P123 7/7 PASS；绝不回落）；③ S1 同身份对照（同实例确定性 + 拒因恒同；跨实例摘要逐字节恒等结构性不可行，FileID 根因）；④ 平台等价（全 Windows 本机面，无跨主机等价声称）。
- 解锁路径剩余缺口三项：**生产选择面 / Step 6b 身份感知观测接入 / Windows RecordRequest 耐久升级**；R-2/R-3 作为后续协议先行子片立项输入。
- 审查链终态（用户 2026-12-15 裁定 A/B）：⑦ 主读 r5 `RE-REVIEW: FINDINGS` 原文保持；Neon 交叉 `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）→ 按用户 2026-12-15 裁定修复、免追加读、独立性降低（不得作先例）、机械核验 + 顾问独立复核 + ⑨ 门禁覆盖；本片不再追加主读/交叉读；⑧a 已完成（报告对 + 证据包 + GLM 批 3 顾问回执修正），⑨ 三作用域 `TOTAL_FAIL=0`，⑧b 已回写，⑧c 按保留规则停（提升腿未执行/回滚未确认，tmp 与隔离恢复路径保留），⑩ 授权获同轮批准（主提交 017d862 已推 origin；回填见 §23）；提升 dedicated 双腿仍为 UNCOVERED（待用户执行回传）。
- S-G8 维持 blocked；不宣称解锁；结论交 S2 前重评。
- 计量：R = 0、D = 0；探针 1/20（付费 1、剩 19）；无 VM、无代理；授权后仅推 origin（SSH），不推 gitee。

## 2 停点 1 裁定转录（用户 2026-12-15）

| 候选 | 裁定内容 |
|---|---|
| a P2/P3 执行途径 | 采纳 a1 + a4（现状复验 + 测试/实验面证据补强；零生产实现、零契约、零门表）；a2/a3 不实施；R-1/R-2/R-3 按现状复验口径如实记录；报告须列解锁路径缺口三项 + 协议先行子片立项建议；交 S2 前重评、不自判 |
| b 七项口径 + 四反例 | 照方案书 §3/§4 全采；③–⑦ 写结构性归因（fail-closed），不得冒充通过；四反例全量；反例③ 按「同实例确定性 + 拒因恒同」并标注跨实例摘要逐字节恒等结构性不可行（ce3-03 根因，候选议题③ 沿用） |
| c 探针预算 | ① `ai check` = 1；重试缓冲 1 仅网络抖动且登记后使用；BYOK 0（未供给凭据）；③–⑦/四反例 0；余 19 不自行动用；超 20 停报追加 |
| d 环境与提升腿 | Windows 本机、不开 VM/代理；提升腿命令包备好（s2-acl 四脚本 + `TestP116AclRehearsalWindows` + A1 双腿 + guard-a1），用户执行一次回传；成对 apply/revert、残留零 |
| e 试点与模型 | ADR-051 双轨① ⇒ 非试点、无顺延；模型与轮次只确认，不升档、不加轮 |
| 执行纪律 | ② 仅在确实产生实现/测试代码改动时派（本裁定零生产实现；本片 ② 未派）；③ 必派（G7-g）；④⑤⑥⑦（Sol Max 1+3 + Neon 交叉 1 同环 + 盲审 1）⑧a⑨⑧b⑧c 照起跑；⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填），仅 origin SSH，绝不 gitee |

## 3 判定式逐项结论

| 因子 | 结论 | 证据锚 |
|---|---|---|
| P1 装配路径真实使用 | **不成立**：装配身份透传半面已在库（`AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `ProcessSpec.Identity`，每跳深拷贝；零值 current 回归与 P123 7 项测试全绿）；但 P114 P1 还要求「观测切换为受管身份且装配路径真实使用」——Step 6b 观测仍 current-only、生产无选择面（`cli.go:721` 未设 `Identity`）⇒ P1 整体不成立，仅装配半面成立 | `runtime_agent.go:71/:1522/:1660`；`agent_runner_replay_dispatcher.go:50/:56/:212/:222`；`chain/agent_runner_launcher.go:42`；`agent_runner_pinned_cli.go:294/:306`；`agent_runner_policy.go:768/:775/:986/:987`；`cli.go:721`；`03-ce/ce2/*` |
| P2 受管身份 guard 预检 0 rights 且 nil；Step 6b 通过；真实 dispatch | **不成立**：guard 预检半面实测（restricted token ACCEPT nil + valid digest；同域 process identity 判定 REFUSED；对策略目录授单条 `Everyone (OI)(CI)W` ACE 即 REFUSED——非逐权枚举）；但 Step 6b 仍 current-only 且无生产调用方、生产无身份选择面、`CONTRACTS.md:231` 协议先行边界、Windows 耐久门 unproven、Linux 非 current 拒绝 ⇒ Step 6b 通过 + 真实 dispatch 不可达；本片未提交 `prfrail run`，permit 0、无 run 目录 | `03-ce/ce1/*`；`03-ce/ce3/*`；`agent_runner_policy.go:768/:775/:986/:987`；`agent_runner_replay_store.go:382/:386-387`；`_windows.go:5-8`；`process_linux.go:63-69`；`CONTRACTS.md:231` |
| P3 七项验收口径 | **不成立**：① 通过；② R-1；③–⑦ 结构性不可执行（见 §4） | `03-run/seven-items.md`、`03-run/availability.json`、`03-byok/00-byok-credential-recheck.txt` |

## 4 七项口径逐项结果（四列）

| # | 环境 | 命令形态 | 实测读数 | 判定 |
|---|---|---|---|---|
| ① host-auth `ai check` | Windows 本机直连；预检五件全绿 | `prfrail-p124.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json`（显式 `gpt-6-luna`，禁 auto） | EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash=`sha256:a718e384...379a67c`（与 P112 C1-r2/P121 一致）；availability.json SHA256=251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE、597 B | **通过**（探针 1/20，剩 19） |
| ② secret/BYOK 禁闭与注入 | Windows 本机；只读预检、零探针 | 五键 `[Environment]::GetEnvironmentVariable(<KEY>,'Process')` 存在性 + `cmdkey /list` ProofRail 匹配数 | 五键全 `PRESENT=False`；`ProofRail` MATCHES=0 | **R-1 不可执行**（用户未供给凭据；不以可用性替代禁闭结论） |
| ③ host-auth `prfrail run` 端到端 | 不适用（本片未提交 run） | 不适用 | 结构性不可执行：Step 6b 冻结 `runtime_agent.go:380` 先于 Step 8 引擎 `:499`；`observeDomain` 仍 current wrapper；生产无选择面；即便接线 Windows `RecordRequest` 耐久门先拒；permit 0、无 run 目录 | **结构性不可执行（fail-closed）**，不写作通过 |
| ④ 三态注入 | 不适用 | 不适用 | 无 run 无产物 | 结构性不可执行（同③归因） |
| ⑤ 计量可核 | 不适用 | 不适用 | 无 `usage.json`；`ai check` 计量不替代 run 级契约 | 结构性不可执行（同③归因） |
| ⑥ 矩阵对照 | 不适用 | 不适用 | 无真实 argv；窄替代（P109 单测+注入面实读）只登记不判通过 | 结构性不可执行（同③归因） |
| ⑦ 否定三例 | 不适用 | 不适用 | 需在途 run；KL-4 未观测、替代前提不成立 | 结构性不可执行（同③归因） |

结构性归因锚：`internal/console/cli.go:721`（无选择面）；`agent_runner_policy.go:768/:775/:986/:987`（current wrapper）；`agent_runner_replay_store.go:382/:386-387` + `_windows.go:5-8` + `_unix.go:7-14`；`internal/guard/process_linux.go:63-69`；`docs/CONTRACTS.md:231`（后续子片协议先行）。

## 5 四反例结果

| 反例 | 执行与证据 | 判定 |
|---|---|---|
| ① 守恒 | 非提升 restricted 面：`TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows`（`agent_runner_policy_write_guard_identity_windows_test.go:959`）与 `TestManagedPolicyProofRefusedForRestrictedSubjectWindows`（`:478`；`:497` 对策略目录授单条 `Everyone (OI)(CI)W` ACE，非逐权枚举）2/2 PASS（`03-ce/ce1/ce1-restricted-conservation.raw`）；该旁证仅覆盖 restricted 面，不覆盖 dedicated ACL 供给面；提升 dedicated 面（`TestP116AclRehearsalWindows`、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`）命令包 `05-elevated/run-elevated.ps1` 已备，**待用户执行回传**（非提升 SKIP 原因与脚本 exit 2 已留证）；「零 dispatch」以结构面 `runtime_agent.go:380` 先于 `:499` + 未提交 run / permit 0 固化 | 非提升面成立；提升面待执行（不虚报；P121/P123 历史提升 PASS 仅作参照，不冒充本片实测） |
| ② 身份回归 | 非提升 30 PASS / 2 提升-only SKIP（guard 14+1、adapters 9+1、console P123 3、adapters P123 4）；`TestStartManagedDedicatedNeverFallsBackWindows` PASS；P123 T-L1 restricted 实跑与 T-L2 身份判别 PASS；`TestP123*` 7/7 PASS；提升 A1 双腿待用户执行 | 成立（非提升面；提升面待执行） |
| ③ S1 同身份对照 | name/handle 两形态均 REFUSED；策略目录与父目录各 5 mutation rights；同实例复跑摘要逐字节恒等 `sha256:4185ae84...55694`；异路径新建 `sha256:57e835cc...49db`；P112 冻结值 `sha256:3bc7b850...7fe5eb` 仅历史记录。根因：观测行含对象 FileID（`agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849`）⇒ 跨实例逐字节恒等结构性不可行；判据 = 同实例确定性 + 拒因恒同（候选议题③ 沿用） | 成立（按裁定口径并显式标注不可行面） |
| ④ 平台等价 | 全部证据为 Windows 本机面；无 VM 证据；无提交前 CI 证据；Linux 仅 `GOOS=linux` vet/build 编译面；引 `docs/CONTRACTS.md:228` | 成立（无跨主机等价声称） |

- 台账读数：OB-159 登记使 §12.4 机械读数 OB max 158→159（v105 快照复核）；本片不改规则语义，准则未升版。

## 6 推翻条件核查

| 推翻条件（P114 §4） | 本片核查 |
|---|---|
| ① 受管进程仍用操作员令牌 | 不适用：本片零 dispatch，无运行中受管进程；身份感知观测在 restricted 测试中跟随受管主体（同域 process identity 判定 REFUSED 而 restricted ACCEPT），无操作员令牌回落放行证据 |
| ② 判操作员令牌却返回 nil | 无触发证据：身份感知入口绑定 spec/token（kind/令牌不一致即拒，测试 PASS）；Step 6b 仍 current wrapper；未观察到操作员令牌被判 nil |
| ③ ACL 供给后仍拒且归因不可复现 | 无触发证据：restricted 密封域 ACCEPT；对策略目录授单条 `Everyone (OI)(CI)W` ACE 即 REFUSED 且带非空摘要（非逐权枚举）；S1 两形态 REFUSED、拒因恒同（5 mutation rights）、同实例摘要确定 |
| ④ Step 6b 通过但七项任一不可执行 | 前提不成立：Step 6b 未执行（本片未提交 run；生产无选择面 + current-only 观测 + Windows 耐久门）——这是结构性未达，不是运行失败 |

## 7 解锁路径剩余缺口三项与协议先行子片立项建议

1. **生产选择面**：`prfrail run` 仍无设置 `AgentRunnerCLIOptions.Identity` 的入口（`internal/console/cli.go:721` 零值 current）；P123 R-2 已接受该缺口。需单独裁定是否重开 P123 R-2 并设计生产选择面（CLI 旗标/配置面），并与②③捆绑，否则单补选择面不推进 P2。
2. **Step 6b 身份感知观测接入**：`agent_runner_policy.go:768/:775/:986/:987` 仍 current wrapper；身份观测域 `:1` 已由 P120 仅声明未接入；`docs/CONTRACTS.md:231` 明写接入由后续子片协议先行定义。需协议先行定义身份观测域接入冻结锚装配与复验、受管令牌来源/生命周期与 ACL 供给纪律（R-2 立项输入）。
3. **Windows RecordRequest 耐久升级**：`agent_runner_replay_store.go:382/:386-387` 在 Windows `PublicationDurability=unproven` 时拒绝首次派发（`_windows.go:5-8`；c6slot 激活不改耐久）；Linux 有耐久但非 current 身份被拒（`process_linux.go:63-69`）。需协议先行修订发布耐久条款/升级路径（R-3 立项输入）。

**协议先行子片立项建议（建议，待用户裁定；本片不自行立项）**：建议在 S2 前重评后另立协议先行子片（名称候选 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`），范围 = CONTRACTS 身份观测域接入 + 发布耐久升级路径 + 生产选择面边界；退出 = 契约修订获批 + 可实施的任务分解；其后以独立实现片落地三缺口，再行下一次 S-G8 复验。

## 8 变更概要与执行流水线（步骤 / 角色 / 状态 / 耗时 / 返工次数）

- 变更概要：零生产实现、零契约、零 schema、零门表、零测试改动；tracked 改动 = 双语准则 §12.4 台账（r5 挂账行 + OB-159 停止决策行，各 +2/-0）、双语台账 P124 段（状态更新 + 完成记录，各 +19/-0）、`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P124 条目（各 +1/-0）；新增报告对（各 +399/-0）与证据包（101 payload + MANIFEST/SHA256SUMS）；精确暂存范围见 §23 artifacts。

| 步骤 | 角色 / 载体与模型 | 状态 | 耗时（transcript 实测） | 返工次数（R 口径） |
|---|---|---|---|---|
| 步骤 0 锚点 / 台账 P124 登记 | 主控（`DeepSeek V4.1 Flash` Max） | 完成 | 未单独计量 | 0 |
| ① 复验方案 | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | 完成（`DESIGN: FINDINGS`） | 297.8 s（L303） | 0 |
| 停点 1 裁定 | 用户 | 采纳 a1 + a4；② 不派 | 2026-12-15 同轮裁定 | 0 |
| ③ 测试证据 | `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` | 完成（`TEST: PASS WITH FINDINGS`） | 321.0 s（L741） | 0 |
| GLM 批量 1 / 2 | `deep-reasoner` + `GLM-5.3-Flash (glm)` | 完成（batch1 / batch2） | 414.8 s / 194.1 s | 0 |
| ④ 本地验证 | 主控 | 完成（Go 1.22.12 与 1.27.0 双跑；gofmt/build/vet/test/Linux vet-build/npm） | 子命令耗时见 `05-gates/04-local-validation*.txt` | 0 |
| ⑤ 预审 r1 / r2 | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | r1 `PASS WITH FIXES` → 整改 → r2 `PASS` | 249.1 s + 443.4 s | 0（审查循环） |
| ⑥ 独立扫描 r1 / r2 | `independent-reviewer` + `MAI Code 2 Flash (copilot)` | r1 `FINDINGS` → 整改 → r2 `PASS` | 496.1 s + 310.8 s | 0（审查循环） |
| 盲审 | `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 | `PASS WITH FIXES`（2 Low，已登记/解释） | 1187.1 s | 0 |
| ⑦ 主读 r1–r5 | `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max | r1–r5 均 `FINDINGS`（`FINAL REVIEW: FINDINGS` / `RE-REVIEW: FINDINGS` ×4；r5：M1/M2/L1 闭环，残留 2 Medium 仅 README → 裁定 B 主控亲修，独立性降低） | 1762.2 s / 968.3 s / 629.4 s / 521.0 s / 234.7 s（L1914、L2549、L2812、L2997、L3119） | 0（审查循环） |
| ⑦ 交叉 Neon | `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）→ 按用户 2026-12-15 裁定修复、免追加读 | 628.1 s（L3270） | 0（审查循环/用户裁定独立例外） |
| 顾问独立复核（GLM 批 3） | `independent-reviewer` + `GLM-5.3-Flash (glm)` | `ADVISOR REVIEW: FINDINGS`（Medium 1 + Low 1；已按回执修复：整改记录时点标签 + §19 机械头刷新；GLM 批 3 为片内复核（原计划双语比对用途调整）；用户侧顾问独立复核于 ⑩ 授权前完成、结论 = 同意授权） | 475.3 s（L4012） | 0（顾问复核） |
| ⑧a / ⑨ / ⑧b / ⑧c / ⑩ | ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`；其余主控 | ⑧a 完成（报告对 + 证据包迁入；按 GLM 批 3 顾问回执修正）；⑨ 三作用域 `TOTAL_FAIL=0`（tree/index changed=111，ci changed=4）；⑧b 回写完成；⑧c 按保留规则停（提升腿 UNCOVERED，tmp/隔离恢复路径保留）；⑩ 授权获批（主提交 017d862 已推 origin；回填见 §23） | ⑧a 759 s（L3653）；其余见 §19 / §23 | 0 |

## 9 异常与兜底记录

| 项 | 事实 | 处置 / 证据 | 计入 D / R |
|---|---|---|---|
| 停点 1 裁定 | 用户采纳 a1 + a4（现状复验 + 测试/实验面证据补强；零生产实现、零契约、零门表） | ② 未派有据；tmp 台账只增 P124 段；`02-stop1/02-stop1-ruling.md` | 0 / 0 |
| P1 措辞纠正 | ⑦ r1 High：原稿 §1/§3 将 P1 误记为成立（仅凭 P123 装配半面），与 P114「观测切换为受管身份」不符 | 已改为 P1 整体不成立（装配半面已证；观测 current-only；生产无选择面），见 §1/§3；原审查记录保留于 `04-reviews/09-final-review-sol-r1.md` | 0（审查整改） |
| P116 rehearsal 路径与 README 对齐 | 既有测试硬编码 `tmp/P116-S2-ACL-PROVISION/rehearsal-guard`（`internal/adapters/p116_acl_rehearsal_windows_test.go:207`）；本片零测试代码改动 | 不改测试；`05-elevated/run-elevated.ps1` 改为**运行前隔离**：把经核对的基线提交严格限定为 `da971f294fe15f30b6d263e84313f25f70528d78`（`git archive <BaselineCommit>`；校验存在、是 HEAD 祖先、源码区与基线一致，不等即 exit 6）解到 `05-elevated/isolated-repo` 并在其中跑三条提升腿（硬编码路径落在 P124 内，真实工作区 `tmp/P116-S2-ACL-PROVISION` 零触碰）；仅 guard 腿确认通过后把 `rehearsal-guard` 移入 `05-elevated/rehearsal-guard` 并清理隔离副本；失败保留隔离副本原路径、`ok=false`；`isolated-repo`/`isolated-repo.zip`/`rehearsal-guard`/四份旧输出任一存在则 exit 5 不覆盖；**回滚已确认 ⇒ 归档并移出运行目录以解除 exit 5；回滚未确认 ⇒ 停 ⑧a/⑧c 并保留原绝对路径**；摘要记 `baselineCommitFull` 与 `headAtRun`；脚本按 `go.mod` 向上定位仓库根，⑧c 清理 `tmp` 后可从证据包副本运行；见 `05-elevated/README.md` | 0 |
| elevated runner 清理错误处理 | ⑦ r1 Medium：原枚举异常被静默写成零残留、`cmdkey` 未检查退出码、目录枚举静默忽略错误 | 已加 `cleanupErrors` / `rehearsalCaptured` / `rehearsalRelocationError` / `isolatedCleaned` / `isolatedRetained`；任一检查失败使 `ok=false` 并保留读数；非提升复验解析通过 exit 2（解析与非提升读数沿用同哈希 r4 捕获，已在 `elevated-runner-hardening-check.txt` 以 `R4_CARRIED_READINGS` 注明）；见 `05-elevated/run-elevated.ps1`、`05-gates/elevated-runner-hardening-check.txt` | 0 |
| run-elevated 已知边界 | `run-elevated.ps1:239-260`：若 `$rehearsalCaptured` 为 `$true` 但 5 次删除隔离副本均失败，`$cleanupErrors` 非空且 `$ok=$false` 正确触发停 ⑧c，但 `$isolatedRetained` 仅在 else 分支赋值仍为 `$false` | 无实际风险（`cleanupErrors` 非空已强制停 ⑧c）；本轮按裁定 B 保持脚本冻结不改，仅作记录（Neon Low） | 0 |
| run-elevated 检查语义微调（2026-12-17） | 用户 2026-12-17 裁定：仓库合法前移（HEAD=e3137c4，P127 落地 internal/** 118 件），原 L148 判据（工作区与基线 da971f2 的 internal/tools/go.mod/go.sum diff 为空）命中；该检查保护目的已由 L118-121 基线硬检查完全覆盖 | 判据改为「工作区与当前 HEAD 一致」（`git diff --quiet HEAD -- internal tools go.mod go.sum`）；L118-121 基线硬检查、L129-132 祖先检查、L136-141 工作区干净检查逐字不变；Parser 0 错误；执行体仍为 da971f2 隔离副本、补证对象不变；脚本 SHA256 旧 `28037FEE...A300E4` → 中间 `7AC5FF8C...3D85BB` → 最终 `ED7FBB67...2A401D`（含 L367 isolatedSource 文案改 HEAD 口径，仅文案、执行体不变）；2026-12-17 提升腿回传成功：ok=true、三腿 exit 0/0/0、guardA1Pass=7、skipFound=false、residue/residualCreds/cleanupErrors 全空、isolatedRetained=false/isolatedCleaned=true、基线 da971f2…528d78、elevated=true；⑧c 已清 tmp/P124-S2-SG8-REVALIDATION-2（回滚确认） | 0 |
| ⑦ r2 / r3 整改 | ⑦ r2 FINDINGS（3 Medium + 1 Low）：P116 需运行前隔离、失败保留原路径、scope 基线一致、BYOK `cmdkey` 计数；⑦ r3 FINDINGS（3 Medium + 1 Low）：旧输出可能被覆盖、⑧c 可能删回滚失败的恢复树、归档基线未固定/未记录、staged 归一化按错文件类型 | 已改为基线提交 `da971f2` 的 `git archive` 运行前隔离副本（失败保留、成功才搬移+重试清理）；执行前拒绝覆盖七路径（含四份旧输出，exit 5）；⑧c 在 `isolatedRetained=true`/搬移或清理错误时停住，保留原路径不迁移/不删除，回停点处理；摘要记录 `baselineCommitRequested`/`baselineCommitFull`/`headAtRun`；`make-scope-evidence.js` review 统一 HEAD vs worktree、`--staged` 统一 HEAD vs index 并按扩展名归一化；`precheck.ps1` BYOK 分支改为仅计数；详见 `04-reviews/11-sol-r1-remediation.md` §6/§7 | 0 |
| ⑦ r4/r5 与裁定 B | 用户 2026-12-15 裁定 A 授权额度外收窄复审 r5；r4 FINDINGS（2 Medium + 1 Low，M1/M2/L1）；r5 核定 M1/M2/L1 闭环，但新增 2 Medium（README 备份/解除阻塞表述冲突、单代码块两命令）；按裁定 r5 仍余 Medium+ 本应停，用户 2026-12-15 裁定 B 改由主控亲修 README、免 r6 复审 | 已修 README：旧日志归档区分备份与解除阻塞（回滚确认后归档并移出运行目录方可放行 exit 5；未确认则停 ⑧a/⑧c 并保留原绝对路径）、命令块拆为 Option A/B 两个独立代码块只选其一；`run-elevated.ps1` 零改动（SHA256 `28037FEE...A300E4`；2026-12-17 检查语义微调后为 `ED7FBB67...2A401D`，见下条）；证据 `05-gates/r5-readme-fix-check.txt`、`elevated-runner-hardening-check.txt`；freedom-list F-13；独立性降低、不得作先例，由 Neon 交叉 1 读复核覆盖 | 0（审查循环/用户裁定独立例外） |
| Neon 交叉整改（裁定 B） | Neon `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）：M-1 范围证据缺准则对且脚本硬编码、M-2 §18 额度计数与 §8 流水线矛盾、M-3 r4 条数错记；4 Low（README 交接履历与用词、报告侧自查/措辞、检查脚本读数标注、run-elevated 已知边界） | 主控按用户 2026-12-15 裁定 B 全量整改：M-1 `make-scope-evidence.js` 审查模式改为按实际 `trackedChanged` 动态派生并重生成（复核时点 changed=4；终态 tree/index changed=111、ci changed=4 见 §23）；报告 M-2/M-3 与报告侧 Low 由 ⑧a 成稿修复（本稿）；README 侧 Low 主控亲修；检查脚本注明沿用同哈希 r4 捕获；OB-159 双语登记（不升版）；免追加读、独立性降低、不得作先例；修复后由顾问独立复核（GLM 批 3：`ADVISOR REVIEW: FINDINGS` Medium 1 + Low 1，已修复）与机械核验 + ⑨ 门禁覆盖；证据 `05-gates/scope-evidence.md`、`dispatch-audit-stdout.txt`、`gate-readings-{tree,index,ci}.txt`、`04-reviews/20-advisor-glm-batch3.md` | 0（用户裁定独立例外） |
| Go 工具链表述 | 本机 go1.27.0；`go.mod` 声明 go 1.22；CI `GO_VERSION=1.22.12` | 用离线缓存 `GOTOOLCHAIN=go1.22.12` 复跑本地验证：15 包 ok、Linux vet/build 绿、contracts 4/0；见 `05-gates/04-local-validation-go1.22.12.txt`、`04-local-validation-go1.27.0.txt`、`04b-go-toolchain-evidence.txt` | 0 |
| precheck 02 消毒 | ⑦ r1 Medium：`cmdkey /list` 输出含账户/目标标识；r2 Low：BYOK 分支仍可能输出命中行 | 已将 `03-precheck/02-host-auth-credential-recheck.{raw,txt}` 与 `precheck.ps1` 的 host-auth 与 BYOK 两分支都改为只保留匹配计数（不转录账户/目标串）；见 §14 | 0 |
| scope 证据 | ⑦ r1 Medium：原稿「tracked 仅」缺 §11.3 所需的改前/改后文本与 SHA256 实证；r2 指出基线混用索引；r3 Low 指出 staged 归一化按错文件类型；Neon M-1 指出范围证据遗漏准则对且脚本硬编码 | 生成 `05-gates/scope-evidence.md`（审查时点动态派生 4 件：双语准则对 + 双语台账，同一基线改前/改后文本 + 统一 diff + 归一化前后 SHA256）；`make-scope-evidence.js` 支持 ⑨ `--staged` 以 HEAD vs index 动态派生全部 modified tracked docs（6 件：+ DEV_PLAN 对）刷新为 `scope-evidence-final.md`；归一化按扩展名（`.md`/`.ps1` BOM+LF，`.txt`/`.json` 等无 BOM+LF，`.raw` 不改） | 0 |
| 审查头部混写 | ⑦ r1 Medium：原稿把盲审与 ⑦ 主读都写成 Sol | 已按授权分列：盲审 `GPT-5.3-Codex (copilot)` 常规档；⑦ 主读 `GPT-6.2 Sol (copilot)` Max；⑦ 交叉 `Gemini 4 Neon (copilot)` Extra High | 0 |
| 报告章节缺口 | ⑦ r1 Medium：原稿缺 §11.3 要求的流水线、异常、输入隔离、⑧a 自查、可证伪性、清洁、先例核对与五列派单表 | 已补入本稿 §8–§23；终稿 ⑧a 已补入实测读数（本稿） | 0 |
| chain-host 命名漂移 | 盲审 Low #1：`03-run/chain-host.json` 的 task/step/workspace 标签沿用 p121 | 不重跑探针（余 19 不自行动用）；`03-run/README.md` 登记成因与影响；读数绑定本次输入 | 0 |
| gate snapshot 时序 | 盲审 Low #2：`gate-readings-index.txt` 预暂存快照曾为 `TOTAL_FAIL=1` | §16 说明时点：该快照早于暂存；Neon M-1 复核时点三作用域复跑 changed=4、`TOTAL_FAIL=0`；⑨ 终态精确暂存读数为 tree/index changed=111、ci changed=4、`TOTAL_FAIL=0`（见 §23） | 0 |
| ③ 发现 4 | `gofmt -l .` 捕获时列出 tmp 探针 `guardprobe/main.go`（CRLF 前态） | 已归一化并重跑（`gofmt -l .` 输出空）；证据件保留注记；不涉及生产代码 | 0 |
| ③ 发现 5 | pinned CLI 文件元数据 VERSION=1.0.83，`--version` 自报 1.0.85 | SHA256/大小仍命中 pin；如实登记，不改变探针结论 | 0 |
| ③ 发现 6 / 7 | `02-stderr.txt` 为 661 B 包装、raw 0 B；`03-precheck/03` 与 `04` 重复 `-Section install` | 如实登记；不影响结论 | 0 |
| 提升腿 pending | 非提升会话（`IsInRole(Administrator)=False`） | 非提升 SKIP/REFUSED 留证；提升腿命令包按裁定由用户执行一次回传，不写成 PASS；UNCOVERED | 0 |
| 反例③口径修订 | P114 §4 原文「摘要不变」与本片按裁定 b 的「同实例确定性 + 拒因恒同」并存 | 本片不重写 P114 原文；记入 S2 前重评 / 协议修订输入（防两口径并存误读）；锚见 §7 | 0 |

## 10 环境与档位

- 环境：Windows 本机、非提升会话（`IsInRole(Administrator)=False`；账户标识不转录）；不开 Ubuntu VM；不开网络代理。
- pinned CLI：`C:\Program Files\prfrail-copilot\copilot.exe`；SHA256 `D3F3BB7B8BBF68357AD29F514A179D09F76135483D8BFB643131B8600F671EE2`（144,796,448 B）；文件元数据 1.0.83，`--version` 自报 1.0.85。
- 工具链：本机 go1.27.0；`go.mod` 声明 go 1.22；CI 对齐 `GO_VERSION=1.22.12`；本片以 `GOTOOLCHAIN=go1.22.12` 复跑验证。Node v24.17.0；PowerShell 7。
- 档位：主控 `DeepSeek V4.1 Flash (deepseek)` Max 全程一档；①⑤ `DeepSeek V4 Pro (deepseek)` 1+1；③⑧ `DeepSeek V4.1 Flash (deepseek)`；⑥ `MAI Code 2 Flash (copilot)` ≤3；盲审 `GPT-5.3-Codex (copilot)` 常规档 1（不附清单）；⑦ 主读 `GPT-6.2 Sol (copilot)` Max 1+3 + 交叉 `Gemini 4 Neon (copilot)` Extra High 1；GLM `GLM-5.3-Flash (glm)` ×3（实派 2）。未升档、未加轮。
- 时间与基线：2026-12-15；HEAD = origin/main = `da971f2`；准则 v1.96（未升版）。

## 11 审查结论摘要（⑤⑥⑦）

- ⑤ 预审 r1：`PRE-REVIEW: PASS WITH FIXES`（1 INFO：缺「推翻条件核查 + 协议先行子片立项建议」章节 → 已补入本稿 §6/§7）；r2：`RE-PREVIEW: PASS`（2 LOW：§6 空格、plan F1 `:1661`→`:1660` 均已修）。原文见 `04-reviews/04-pre-review-r1.md`、`05-pre-review-r2.md`。
- ⑥ 独立扫描 r1：`INDEPENDENT SCAN: FINDINGS`（2 MEDIUM：双语台账状态仍「停点 1 待裁定」 → 已双语同步为已裁定状态，镜像与 G3(a) 已复验）；r2：`INDEPENDENT SCAN: PASS`（no findings；UNCOVERED：提升腿未回传，按 pending 对待）。原文见 `04-reviews/06-independent-scan-r1.md`、`07-independent-scan-r2.md`；r2 最终消息逐字转录如下：

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
(no findings)

## Section C
- 双语台账状态与停点 1 已闭合 r1：[中文 3204/3208](docs/t027/REMAINING_SLICES.md#L3204) 、[英文 3191/3195](docs/t027/REMAINING_SLICES_EN.md#L3191)；a1+a4、零生产实现、② 未派逐项对应。
- 包、报告、七项口径均明确 P1/P2/P3 状态；报告维持 S-G8 blocked，不宣称解锁。
- CE1 为 2 PASS；CE2 为 30 PASS/2 elevation-only SKIP；CE3 标注同实例确定性且跨实例不可比；CE4 限定 Windows 本机。[提升腿说明](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md)明确 pending，无越权执行。

## Section D
- 可证伪性：若状态/停点行回退或双语不镜像，或提升腿、七项口径被虚报为 PASS，结论应翻为 FINDINGS。
- UNCOVERED 独立句：提升腿回传产物尚未出现，只读审查无法核验真实 elevated 执行；仍按 pending 对待。

## Section E
无法验证：用户环境中的提升腿执行、网络探针重跑及真实门禁/提交结果；本次按只读约束未执行命令。若后续证据出现提升 PASS/SKIP 混报、正向解锁声明或双语台账漂移，则推翻本次 PASS。

INDEPENDENT SCAN: PASS
```

- 盲审（`GPT-5.3-Codex (copilot)` 常规档，首轮不附清单）：`BLIND REVIEW: PASS WITH FIXES`；2 LOW（chain-host 命名漂移、gate snapshot 时序）均已登记并在 §9/§16 与 `03-run/README.md` 解释；无 Medium+。原文见 `04-reviews/08-blind-review-codex.md`。
- ⑦ 主读 r1（`GPT-6.2 Sol (copilot)` Max）：`FINAL REVIEW: FINDINGS`（1 High + 7 Medium + 2 Low）；r2：`RE-REVIEW: FINDINGS`（3 Medium + 1 Low）；r3：`RE-REVIEW: FINDINGS`（3 Medium + 1 Low）；r4：`RE-REVIEW: FINDINGS`（2 Medium + 1 Low，M1/M2/L1）；用户 2026-12-15 裁定 A 授权的额度外收窄复审 r5：`RE-REVIEW: FINDINGS`（M1/M2/L1 三项闭环；残留 2 Medium：README 旧日志归档/exit 5 冲突、单代码块含两条可执行命令）——r5 为**额度外、用户裁定、不得作先例**（新窗口第 1 例，计入 r5 计量；已登记 §12.4 同类额度例外处置记录块）。**⑦ 主读终态结论保持 r5 原文 `RE-REVIEW: FINDINGS`（不改写为 PASS）**；r5 残留 2 Medium 经用户 2026-12-15 裁定 B 由主控亲修、免 r6 复审、独立性降低（不得作先例；freedom-list F-13），由 Neon 交叉 1 读复核覆盖。原文归档于 `04-reviews/09-final-review-sol-r1.md`、`12`–`16`。
- Neon 交叉 1 读（`Gemini 4 Neon (copilot)` Extra High，额度内已授权）：Neon CROSS-REVIEW: FINDINGS（3M+4L）→ 按用户 2026-12-15 裁定修复、免追加读、独立性降低、机械核验 + 顾问独立复核 + ⑨ 门禁覆盖（3 Medium + 4 Low 全量：M-1 范围证据动态派生/重生成 + README 侧 Low 主控亲修 + 报告侧 Low 本稿落实；原文 `04-reviews/18-neon-cross-review.md`）；⑦ 主读终态结论保持 r5 `RE-REVIEW: FINDINGS` 原文（不改写为 PASS）；本片不再追加主读/交叉读，⑧a 已完成。
- 顾问独立复核（GLM 批 3，`independent-reviewer` + `GLM-5.3-Flash (glm)`，原 GLM ×3 授权额度内；非 ⑦/Neon 追加读）：`ADVISOR REVIEW: FINDINGS`（Medium 1 + Low 1：`04-reviews/11-sol-r1-remediation.md` r1 时点标签与 §19 机械头时序漂移）；主控已修正前者并刷新 §19 表/机械头关闭后者；原文 `04-reviews/20-advisor-glm-batch3.md`。
- §7.8.5 停止决策五字段：对象 = ⑦ 交叉 Neon 轮停止；轮次 = 1；依据 = §7.8.5 + 用户 2026-12-15 裁定 B；结论行 = `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）；额度计数 = R7.1 逐字段（主读 r1–r4 = 1+3 额度内；r5 = 额度外收窄复审，新窗口第 1 例；Neon 交叉 = 额度内 1 读）。
- ⑤⑥⑦ 最终消息均逐字归档于 `04-reviews/`（主控未改写；⑥ r2 围栏内为逐字转录）。

## 12 ⑧a 自查（四条）

- ① 成本表机械审计：有——`04-reviews/dispatch-audit.js` 对 transcript 机械解析 `runSubagent`（当前 17 次，含 ⑧ 1 次、GLM 批 3 顾问 1 次）；stdout 原文落盘 `05-gates/dispatch-audit-stdout.txt`；§18 计量与 §19 派单表逐项一致。
- ② 「已处置」`file:line`：无——本片未引用或新增台账「已处置」类条目；台账仅新增 P124 段（含状态与完成记录），准则 §12.4 仅新增 r5 挂账行与 OB-159 停止决策登记行（`05-gates/scope-evidence.md`、`scope-evidence-final.md`）。
- ③ 旧口径 grep：有——命令与结果见 `05-gates/old-wording-grep.txt`（对 live 报告/计划/台账检索四条旧措辞：P1 旧断言、旧行号锚 `:1661`、缺空格形态、单权措辞；命中数为 0；报告落盘前路径为 SKIP_MISSING，⑨ 成稿复跑以最终结果为准；历史审查归档保留原话不改写）。
- ④ ⑥ / ⑦ 每轮 Info / Low 全部落入报告：有——对照清单 `04-reviews/11-sol-r1-remediation.md`（§1 为 r1 时点记录，§6 r2，§7 r3，§8 r4/r5 与裁定 B）：⑤ r1 1 INFO、⑤ r2 2 LOW、⑥ r1 2 MEDIUM、⑥ r2 UNCOVERED、盲审 2 LOW、⑦ r1 1 High + 7 Medium + 2 Low、⑦ r2 3 Medium + 1 Low、⑦ r3 3 Medium + 1 Low、⑦ r4 2 Medium + 1 Low（M1/M2/L1）、⑦ r5（M1/M2/L1 闭环 + 2 Medium README-only → 裁定 B 主控亲修）、Neon `CROSS-REVIEW: FINDINGS` 3 Medium + 4 Low（M-1 范围证据、M-2 计量一致性、M-3 r4 条数；4 Low：README 交接履历与用词、报告侧自查/措辞、检查脚本读数标注、run-elevated 已知边界）、顾问 GLM 批 3 `ADVISOR REVIEW: FINDINGS`（Medium 1 + Low 1，均已修复）均有对应处置与证据路径（`05-gates/r5-readme-fix-check.txt`、`05-gates/elevated-runner-hardening-check.txt`、`05-gates/scope-evidence.md`、`04-reviews/11-sol-r1-remediation.md`、`04-reviews/20-advisor-glm-batch3.md`）。

## 13 A-NN 编号完整性

- 本片为新报告；全文未引用 A-NN 形编号，无缺失实体定义项。

## 14 审查输入包摘要（含盲审隔离证明）

- 共享输入包：`04-reviews/input-package-shared.md`（仅事实与锚点，不含 ⑤/⑥/⑦ 结论）；① 方案 `01-plan/01-revalidation-plan.md`；证据件 `02-stop1/`、`03-precheck/`、`03-byok/`、`03-run/`、`03-ce/ce1..ce4/`、`05-elevated/`、`05-gates/`。
- 盲审隔离证明：盲审为独立首轮，未附任何审查清单、未附 ⑤/⑥ 结论（见 transcript L1631 派单提示词「本环节为盲审：不附任何审查清单」；归档 `04-reviews/08-blind-review-codex.md`）；盲审在 ⑦ 前执行。
- 输入消毒：`03-precheck/02-host-auth-credential-recheck.{raw,txt}` 与 `precheck.ps1` 的 host-auth 与 BYOK 两分支均已去除账户/目标标识，仅保留匹配计数；证据中无凭据值（BYOK 五键仅记录 `PRESENT=False`）；`04b-go-toolchain-evidence.txt` 只含版本信息，不含用户目录路径。
- 输入范围：证据包 `MANIFEST.md` 与 `SHA256SUMS.txt` 已由主控在 ⑧a 报告对就绪后机械迁入生成（101 payload + 2 manifest/SHA）；`tmp/P124-S2-SG8-REVALIDATION-2/` 因提升腿未执行、回滚未确认，按 §17 保留优先规则停止 ⑧c、原地保留（不迁移/不删除）。

## 15 可证伪性（机械检查 + 变异检验）

- 机械检查：本地 `go test -count=1 ./...` 15 包 ok / 0 FAIL（Go 1.22.12 与 1.27.0 双跑）；ce1 2/2 PASS；ce2 30 PASS / 2 elevation-only SKIP；P123 7/7 PASS；ce3 同实例两次摘要逐字节恒等、异路径不同、拒因 5+5 mutation rights；ce4 全 Windows 本机面；`npm --prefix tools/contracts test` 4 pass / 0 fail（`fixtureCount` 断言 157）。
- 变异检验：未执行代码变异（停点 1 裁定 a1 + a4 禁止生产/测试代码改动；② 未派）；以既有守卫与测试的删改推演作为可证伪判据：
  - 若删去 `agent_runner_replay_store.go:386-387` 的 `PublicationDurability() != Proven` 守卫、或把 `_windows.go:5-8` 改为 proven，则 Windows 首派耐久门测试（如 `agent_runner_replay_store_c6_windows_test.go:1250` 及同组）会红；本片「Windows `RecordRequest` 先拒」归因失效。
  - 若把 `agent_runner_policy.go:768/:775/:986/:987` 改接身份感知入口并接通生产选择面，则 P1/P2「观测未切换、生产无选择面」结论应翻，须按真实 run 重评。
  - 若删去 `TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows` 的 0 rights + nil 断言，或删去 `agent_runner_policy_write_guard_identity_windows_test.go:497` 的单条 `Everyone (OI)(CI)W` 授权，则反例①的 ACCEPT/REFUSED 对偶失去一侧，ce1 2/2 PASS 失效。
  - 若删去 P123 身份透传/零值 current 断言（`TestP123*` 7 项），则 P1 装配半面证据失效；若删去 `TestStartManagedDedicatedNeverFallsBackWindows`，反例②「绝不回落」证据失效。
  - 若把 `agent_runner_policy_write_guard_windows.go:848-849` 观测行中的 FileID 移除，则 ce3-03「跨实例摘要逐字节恒等结构性不可行」根因失效；若同实例摘要不再恒等，反例③确定性判据被推翻。
- 未覆盖不变量：提升 dedicated 双腿、真实 `prfrail run` ③–⑦、密钥注入、run 级计量、argv 矩阵、否定三例、Linux 原生运行、跨实例摘要等值、提交后 CI。

## 16 门禁结果（时点口径）

- 本地验证（Go 1.22.12，`05-gates/04-local-validation.txt` / `04-local-validation-go1.22.12.txt`）：`gofmt -l .` 输出空、`go build ./...` 与 `go vet ./...` exit 0、`go test -count=1 ./...` 15 包 ok / 0 FAIL、`GOOS=linux go vet/build ./...` exit 0、`npm --prefix tools/contracts test` 4 pass / 0 fail（`fixtureCount` 断言 157）。
- 本机 Go 1.27.0 复跑同绿（`05-gates/04-local-validation-go1.27.0.txt`）；工具链版本证据 `05-gates/04b-go-toolchain-evidence.txt`。
- SELFTEST：`SELFTEST: PASS 849/849`（`05-gates/gate-selftest.txt`；`tools/gates/**` 零改动）。
- tree scope（终态精确暂存）：`GATE REPORT scope=tree changed=111`、`TOTAL_FAIL=0`（`05-gates/gate-readings-tree.txt`）。
- ci scope（终态）：`GATE REPORT scope=ci changed=4`、`TOTAL_FAIL=0`（`05-gates/gate-readings-ci.txt`）。
- index scope（终态精确暂存）：`GATE REPORT scope=index changed=111`、`TOTAL_FAIL=0`（`05-gates/gate-readings-index.txt`；G5(f) index equals worktree, no untracked path）。
- G3(a) 双语对称：PASS（准则对 +2/-0、台账对 +19/-0、DEV_PLAN 对 +1/-0、报告对 +399/-0；报告对六形状全等）；G4b `unknown=[]`（newCjk=622 whitelist=65；ci newCjk=613）。
- 时点说明：盲审 Low #2 所述预暂存 index 失败快照（changed=0、`TOTAL_FAIL=1`）已被 Neon M-1 复核时点读数（changed=4）覆盖；终态精确暂存读数见 §23（G5(d) 111 declared、G7-b 222 rows OK、G8-b 1 pack self-consistent）。

## 17 ⑧c 收尾清洁记录（§5.1）

- 执行计划：⑧a 证据迁入 `docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/` 后、⑩ 前删除 `tmp/P124-S2-SG8-REVALIDATION-2/`；回读确认 `tmp/` 仅剩 `.gitkeep` 与允许的 `gates-cache`；确认编辑器缓冲未二次落盘；复跑编码检查与门禁并把读数记入 §23。
- 保留优先规则（⑦ r3）：若提升腿未确认回滚成功（`ok=false`、`guardExit!=0`、guard 无 PASS 或含 SKIP）、或 `elevated-summary.json` 显示 `isolatedRetained=true`、`rehearsalRelocationError` 非空、`cleanupErrors` 非空（恢复树/隔离副本保留），**停止 ⑧c**——不迁移、不删除 `05-elevated/isolated-repo` 及其原始路径恢复树（`revert-policy-acl.ps1:66` 校验原绝对路径），保留原路径并回停点处理；仅确认成功且无保留副本后才清理。
- 当前状态（终态）：证据包已迁入 `docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/`（MANIFEST + SHA256SUMS 同轮，G8-b 自洽）；提升 dedicated 双腿未在会话内执行、回滚未确认，按保留优先规则**停止 ⑧c**：`tmp/P124-S2-SG8-REVALIDATION-2/` 原样保留（未清理、未删除），待用户以提升 PowerShell 执行 Option A 并回传输出（`elevated-summary.json` 等）后再按 §17 规则确认与收尾；本片不虚报清洁完成。

## 18 成本与计量

- 探针：总额 20；本片发出 1 次（① host-auth `ai check`），付费 1、剩 19；无重试；逐次账目 `03-run/probe-ledger.md`（登记先于执行、结算于执行后）。
- BYOK：0 探针（五键 `PRESENT=False` ⇒ R-1）；permit 认领 0（未提交 run）。
- 子代理派单（transcript 机械计数）：17 次（① 1、③ 1、GLM 1–2 = 2、⑤ 2、⑥ 2、盲审 1、⑦ 主读 r1–r5 = 5、Neon = 1、⑧ 1、GLM 批 3 顾问 = 1）；stdout 原文 `05-gates/dispatch-audit-stdout.txt`，耗时见 §19 机械读数。
- 额度：① 1 用 1；⑤ 1+1 用 2；⑥ ≤3 用 2；⑦ 主读 r1–r4 = 1+3 额度内；r5 = 额度外收窄复审（新窗口第 1 例）；Neon = 交叉 1 额度内；GLM ≤3 用 3（batch1/2 + batch3 顾问独立复核）；探针 20 用 1；盲审另计 1。
- 账目：`R = 0、D = 0`（审查链整改按既有先例视为正常审查循环，不另计 R/D）；无 VM、无代理；credits 由 operator 侧计量，本报告不估算。
- 非试点、无顺延（ADR-051 双轨①）；模型轮次按起跑设定，未升档；除用户 2026-12-15 裁定 A 授权的 ⑦ 额度外收窄复审 r5 外未加轮（额度外、用户裁定、不得作先例；新窗口第 1 例，计入 r5 计量；已按 F-12 在 `docs/DELIVERY_DIRECTIVE{,_EN}.md` §12.4「同类额度例外处置记录」块登记一行，不升版）。
- 独立性登记（用户 2026-12-15 裁定 B）：r5 残留 2 Medium 由主控亲修 README、免 r6 复审，独立性降低（不得作先例；freedom-list F-13）；Neon 交叉 1 读报 `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）后按裁定 B 停报终态、主控亲修 + ⑧a 成稿、免追加读、不再追加主读/交叉读，独立性降低（不得作先例；freedom-list F-14）；⑧a 已完成；顾问独立复核（GLM 批 3）已回执 FINDINGS（Medium 1 + Low 1）并修复；⑨ 门禁以机械核验覆盖；⑦ 主读终态结论保持 r5 `RE-REVIEW: FINDINGS` 原文。
- §7.8.5 停止决策五字段（OB-159 双语登记）：对象 = ⑦ 交叉 Neon 轮停止；轮次 = 1；依据 = §7.8.5 + 用户 2026-12-15 裁定 B；结论行 = `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）；额度计数 = R7.1 逐字段（主读 r1–r4 = 1+3 额度内；r5 = 额度外收窄复审，新窗口第 1 例；Neon 交叉 = 额度内 1 读）。
- 台账读数：OB-159 登记使 §12.4 机械读数 OB max 158→159（v105 快照复核）；本片不改规则语义、准则未升版。
- Neon 交叉 1 读（`Gemini 4 Neon (copilot)` Extra High，额度内已授权）：`CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low；原文 `04-reviews/18-neon-cross-review.md`）→ 按用户 2026-12-15 裁定修复、免追加读、独立性降低、机械核验 + 顾问独立复核 + ⑨ 门禁覆盖；本片不追加主读/交叉读，⑧a 已完成。
- 提升腿：按 UNCOVERED / pending 用户执行回传，不写成 PASS。

## 19 派单记录

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 复验方案 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | L303/b338029 |
| ③ 测试报告 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: PASS WITH FINDINGS | L741/b906637 |
| GLM 批量 1 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH1: COMPLETE | L955/b1198806 |
| GLM 批量 2 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH2: COMPLETE | L1051/b1323563 |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS WITH FIXES | L1121/b1387585 |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | RE-PREVIEW: PASS | L1259/b1513056 |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: FINDINGS | L1395/b1663842 |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | L1537/b1737197 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | BLIND REVIEW: PASS WITH FIXES | L1631/b1782163 |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | FINAL REVIEW: FINDINGS | L1914/b1913187 |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L2549/b2475060 |
| ⑦ 主读 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L2812/b2749899 |
| ⑦ 主读 r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L2997/b2947109 |
| ⑦ 主读 r5（额度外收窄） | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | RE-REVIEW: FINDINGS | L3119/b3081477 |
| ⑦ 交叉 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: FINDINGS | L3270/b3276517 |
| ⑧a 报告对 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 已完成 ⑧a 双语报告对初稿。 | L3653/b3608711 |
| GLM 批 3 顾问独立复核 | independent-reviewer | `GLM-5.3-Flash (glm)` | ADVISOR REVIEW: FINDINGS | L4012/b4195273 |

- 机械读取头：`TRANSCRIPT_SHA256=E5E1E6EDAF20F85EAC39D45E7A50160898C64091C041C1177E255C1EA4EE88AC`、`TRANSCRIPT_LINES=4138`、`RUN_SUBAGENT_COUNT=17`。
- （本表列 17 条派单的机械读数；stdout 原文附于 `05-gates/dispatch-audit-stdout.txt`。）

## 20 明确未执行事项

- 不宣称 S-G8 解锁；S-G8 维持 blocked；S2 前重评不在本片执行（结论移交）。
- 停点 1 裁定的 a2/a3 不实施：无生产选择面、无 Step 6b 身份观测接线、无 Windows 耐久升级；协议先行子片仅给立项建议。
- ③–⑦ `prfrail run` 实跑未执行（结构性 fail-closed 归因）；② BYOK 未执行（R-1）；无 run 产物、permit 0。
- 提升 dedicated 双腿未在会话内执行（非提升会话；命令包与 README 已备，按裁定由用户执行一次回传，不写成 PASS）；仍为 UNCOVERED。
- 未执行代码变异测试（零生产/测试代码改动）；未开 VM、未开代理、未跑 Linux 原生。
- ⑩ 授权获批后主提交已推 origin（SSH；绝不 gitee），回填提交与 CI 证据见 §23；本片不再新增提交（除授权的回填提交）。
- ⑧a/⑨/⑧b 已由主控完成（报告对、证据包迁入、精确暂存三作用域门禁、台账/DEV_PLAN 回写）；⑧c 按 §17 保留规则停止（提升腿未执行、回滚未确认），`tmp/P124-S2-SG8-REVALIDATION-2/` 原样保留；⑩ 授权获同轮批准；主提交 017d862 已推 origin，回填提交见 §23。

## 21 先例禁用核对

- 本片未引用任何 §12.4 OB 或 `ADR_REGISTER` 中标注「不得作为先例」的例外条目作为授权依据；未引用正文 §1.7.4 ④ / §7.8.4 OB-37 元规则作授权。
- 本片引用 ADR-051 的试点通过决策（双轨①，属决策记录，不是临时授权例外）；该行中关于 P107 测量无效「不得作先例」的子句未被本片引用。
- 本片引用 P114/P121/P123 报告仅作事实与判据基线；未把任何历史例外（如探针额度/模型降级/轮次追加）作为先例。
- 本片未使用模型白名单例外；⑦ Sol Max 1+3 + Neon Extra High 1 与 GLM ×3 均为起跑授权范围；用户 2026-12-15 裁定 A 的 ⑦ 额度外收窄复审 r5（新窗口第 1 例）、裁定 B 的 r5 残留主控亲修免 r6（独立性降低）与 Neon 交叉 3 Medium + 4 Low 按裁定 B 主控亲修 + ⑧a 成稿免追加读（独立性降低；freedom-list F-14）均为用户直接裁定、仅本片有效、**不得作先例**，已分别登记 §12.4 同类额度例外处置记录块、OB-159 停止决策登记与 freedom-list F-12/F-13/F-14。

## 22 下一步建议（含各角色档位建议）

- S-G8 维持 blocked；结论移交 S2 前重评；解锁路径三项缺口（生产选择面 / Step 6b 身份感知观测接入 / Windows `RecordRequest` 耐久升级）作为后续协议先行子片输入。
- 建议立项协议先行子片（候选名 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`）：先修订 `docs/CONTRACTS{,_EN}.md` 身份观测域接入、发布耐久升级路径与生产选择面边界，获批后再开实现片；本轮不自行立项。
- 角色与档位建议（下一片）：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3；⑦ 主读 `GPT-6.2 Sol (copilot)` Max 1+3 + 交叉 `Gemini 4 Neon (copilot)` Extra High 1；盲审 `GPT-5.3-Codex (copilot)` 常规档 1；⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`；GLM ×3；主控 `DeepSeek V4.1 Flash (deepseek)` Max（触契约/身份观测语义，若触发安全阀按策略升 V4 Pro）；探针额度按用户裁定。

## 23 提交与 CI / 回填 / artifacts

- 提交状态：⑩ 授权（2 commit + 2 push，仅 origin SSH，绝不 gitee）已获同轮批准；主提交 `017d862fe8a58f8a7a0f802cc0ee4effa57baa65`（`docs: record the second S-G8 revalidation (P124)`，111 件）已推 origin/main；本回填提交写入回填槽、§8 顾问括注并修正 CI 发现的 raw 归一 hash mismatch；无 gitee 推送。
- 主提交 CI run `49547711798`：双腿 `SELFTEST: PASS 849/849`、Tests 双腿各 15 包 ok / 0 FAIL（包级 ok 逐条：examples/whois-shadow、internal/adapters、internal/applier、internal/chain、internal/console、internal/evidence、internal/gates、internal/guard、internal/release、internal/repair、internal/snapshot、internal/taskdef、internal/tickets、tools/agent-probe/enforcement-proxy、tools/agent-stub）、Gates 双腿 `GATE REPORT scope=ci changed=111`、`TOTAL_FAIL=1`（仅 G8-b：6 个 `.raw` 工作树 CRLF vs 提交/CI LF 归一 hash mismatch）。
- 回填提交（§11.2，本提交）：6 个 `.raw` 统一 LF（与提交 blob/CI 一致；17 raw 同 P121 口径）并重算 `MANIFEST.md`/`SHA256SUMS.txt`；提交前 tree/index 门禁 `TOTAL_FAIL=0`；其自身 CI run 仅观察记录、不再新增提交。
- 回填提交 CI run `49550557600`（head `d9433ca`）双腿 success：两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=6`、`TOTAL_FAIL=0`；Tests 双腿各 15 包 ok / 0 FAIL（包级清单同主提交）；本片最终状态绿色 CI 取证；主提交 run `49547711798` 的 G8-b 失败已在回填提交修复，最终 HEAD 由本 run 证绿。
- 门禁终态读数（⑨ 精确暂存后）：tree/index/ci 均 `TOTAL_FAIL=0`（tree/index changed=111；ci changed=4 为 ⑨ 暂存时点本地读数；推送后主提交 CI scope=ci changed=111（见上））；`SELFTEST: PASS 849/849`；G3(a) CN/EN symmetry PASS（准则对 +2/-0 对 +2/-0、台账对 +19/-0 对 +19/-0、报告对 +399/-0 对 +399/-0）；G4b `unknown=[]`；G5(d) 111 path(s) declared；G7-b 222 artifact row(s) OK；G8-b 1 pack self-consistent；逐项读数 `05-gates/gate-readings-{tree,index,ci}.txt`、`gate-selftest.txt`。
- 变更清单（artifacts 围栏）：以下为完整精确暂存清单（docs 对 + 证据包）；⑨ 复核时以精确暂存为准。

```artifacts
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/s2-sg8-revalidation-2.md	repo
docs/validation/s2-sg8-revalidation-2_EN.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/00-briefing.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/01-plan/01-revalidation-plan.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-byok/00-byok-credential-recheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-byok/00-byok-credential-recheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce1/ce1-conservation.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce1/ce1-restricted-conservation.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-adapters-leg.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-adapters-p123.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-console-p123.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-guard-leg.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce2/ce2-nonElevated.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-00-guard-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-00b-guard-precheck-rerun.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-00c-guard-precheck-altpath.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/ce3-03-digest-root-cause.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce3/guardprobe/main.go	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-ce/ce4/ce4-platform-check.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/01-pinned-cli-recheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/01-pinned-cli-recheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/02-host-auth-credential-recheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/02-host-auth-credential-recheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/03-install-source-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/03-install-source-precheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/04-admin-install-dir-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/04-admin-install-dir-precheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/05-connectivity-precheck.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/05-connectivity-precheck.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/compose.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-precheck/precheck.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/01-stdout.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/01-stdout.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/02-stderr.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/02-stderr.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/03-tester-report.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/ai-install-source-proof.json	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/availability.json	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/chain-host.json	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/compose-run.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/probe-ledger.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/run-probe.cmd	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-run/seven-items.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/01-arch-design-raw.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/03-glm-batch1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/03-glm-batch2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/04-pre-review-r1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/07-independent-scan-r2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/08-blind-review-codex.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/09-final-review-sol-r1.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/11-sol-r1-remediation.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/12-final-review-sol-r2.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/13-final-review-sol-r3.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/14-final-review-sol-r4.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/15-r4-remediation-package.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/16-final-review-sol-r5.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/17-neon-cross-input.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/18-neon-cross-review.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/19-docs-8a.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/20-advisor-glm-batch3.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/dispatch-audit.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/input-package-shared.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/make-r4-package.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/make-r5-check.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/run-elevated.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r5-before/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/04-reviews/r5-before/run-elevated.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/elevated-refused-non-elevated.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/non-elevated-skip.raw	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04-local-validation-go1.22.12.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04-local-validation-go1.27.0.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04-local-validation.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/04b-go-toolchain-evidence.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/08-step0-baseline-ci.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/08-step0-baseline-index.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/08-step0-baseline-tree.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/dispatch-audit-stdout.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/elevated-runner-hardening-check.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-readings-ci.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-readings-index.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-readings-tree.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/gate-selftest.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/make-neon-remediation-check.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/make-scope-evidence.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/migrate-pack.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/neon-remediation-check.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/old-wording-grep.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/old-wording-grep.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/r5-readme-fix-check.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/run-gate-readings.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/run-local-validation.js	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence-final.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/MANIFEST.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/SHA256SUMS.txt	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/freedom-list.md	repo
docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/input-list.md	repo
```
