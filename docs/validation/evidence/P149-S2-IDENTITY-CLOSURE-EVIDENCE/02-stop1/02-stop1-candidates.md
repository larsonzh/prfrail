# P149 停点 1 五项候选（主控回执：推荐 + 风险标注；待用户真实裁定）

> 依据：起跑消息〇「停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）」；① 证据方案书 `01-plan/01-proposal-r1.md`（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)` r1 已评审；最终消息逐字副本见 `04-reviews/01-role1-r1.md`，回执见 `06-dispatch-receipts/01-role1-r1.md`）。① r1 结论 = `DESIGN: NEEDS_FIXES`（1 Medium M-1 orphan 口径 + 6 Low；无 Critical/High）；主控已按意见整改入方案书，**① r2（1+1 第 2 读）留待停点 1 裁定后于 ② 前确认闭合**。本文件只给推荐与风险，不构成裁定；用户裁定前不得进入 ②。

## K-1 关键范围确认点（非契约冲突，但需停点 1 明确接受）

**事实（磁盘核对）**
- P148 已将 `launch-identity` / `terminal-closure` 纳入合同层六槽容器；但生产端 `PrebuildReplaySlots` 仍只验证/建立 R/C/L/T 四槽（`agent_runner_replay_store_c6_enable.go`），`prebuild-set.jsonl` 仍为四槽集合；`RecordLaunchIdentity` / `RecordTerminalClosure` 仍走 plain `writeReplayRecordNoReplace` 且 durability 恒 `unproven`（`agent_runner_replay_store_launches.go` / `_terminals.go` / `_windows.go`）。
- c6slot 生产证据集磁盘实测 = **3 条**（恰好 1 条 `request-completion` + 1 条 `launch-intent` + 1 条 `terminal-intent`）；`launch-identity` / `terminal-closure` = **0 条**；默认构建恒空集。起跑消息「仍恰好 1 条 R-C 证据」按 R-C 子项口径澄清，总量按磁盘 3 条登记（方案书 §A 已写明）。
- 本片按用户「只取证不接线」硬边界，拟采用：**生产四槽激活 + rig 以生产 `createReplaySlotWindows` 在两条合同路径预建两新槽（合成六槽前提）**；目标槽发布走生产 `writeReplaySlotNoReplace`，重开读取走生产 `readReplaySlot` + 生产解码器；前置 L/T 槽由生产 `RecordLaunchReceipt` / `RecordTerminalIntent` 完整播种。P150 承接六槽预建全集、`prebuild-set` 覆盖、端点槽发布/读取分派、`loadLaunchIdentitySlot` 的 `launchId` 校验对齐、resolver 两条证据、RA-2 迁移口径与陈旧引用修正。

**处置选项**
- **K-1-A（推荐，主控同列推荐）接受 rig 侧六槽预建边界、只取证不接线**：证据覆盖「槽机制 + 合同路径 + 记录级载荷」；不覆盖 P150 端点接线与六槽预建集合持久化。报告结论句式限「在前提 P 下、该装置与统计分辨率内，证据满足 (a)(b)(c)；但生产解析器 / 判定面未接线，identity/closure 仍恒 `unproven`，不宣称任何门解锁」。风险：低-中（范围边界已披露，P150 承接明确）。
- **K-1-B 若用户要求本片同时接线**：超出起跑消息「只取证不接线」硬边界与零生产改动约束，须同轮明确扩范围并另立/改造切片，本片不自行执行。风险：高（触生产判定面、六槽预建全集与契约/门表接缝，须重新规划）。
- **K-1-C 若用户认为 rig 侧六槽前提不足**：可裁定停报转协议片 / 登记型收口，或改为 P150 接线后再取证；本片不自行选择。风险：中（周期延长）。

**推荐**：K-1-A（按起跑消息既定的只取证不接线口径执行；停点 1 明确确认接受 rig 侧六槽预建边界）。

---

## a 证据方案书 + ⑦ 锁定复核 + 盲审 §7.7 判定回执

**方案要点（出自 01-proposal-r1，已按 ① r1 整改）**
- **前提 P**：Windows 本机 + 本地固定 NTFS 卷 + `windows && c6slot` 构建 + 生产四槽激活 + rig 以生产 `createReplaySlotWindows` 在合同路径预建两新槽合成六槽前提 + 注入 = 真实子进程 kill（`TerminateProcess`，页缓存保留，非断电）+ 记录级实测载荷 + 单主机 + 探针 0 + 无 VM/代理 + 每格 N=5；`powerLossCovered=false`；六槽预建全集接线属 P150。
- **矩阵**：`launch-identity` 25 轮 + `terminal-closure` 25 轮 = 50 轮，各自独立复算、禁止跨类混算；允许集逐字取附件 C 进程 kill 列：`slot-created`/`slot-written`/`slot-data-synced` ⇒ `{absent}`；`slot-header-written`/`slot-header-synced` ⇒ `{dispatched-unknown}`；corruption 一律 fail-closed。
- **身份/路径**：`launch-identity` 槽 = `launches/identity.launch-request-p149-li.jsonl`（`requestId=request-p149-li`，`launchId=launch-<requestId>` 且 `ValidID`）；`terminal-closure` 槽 = `terminals/terminal-closure.request-p149-tc.jsonl`（`requestId=request-p149-tc`）；每类固定载荷由生产构造器 + canonical JSON + LF 生成，本片实测字节/SHA-256 冻结入 premise（**不沿用 P139 632/2312**）；另归档 2 件 `payload/*.bin` 夹具。
- **三要件**：(a) 25/25 落允许集、corruption=0、orphans=0（orphan 仅指前置绑定缺口；解码/绑定失败归 corruption）、六槽预建完成且预集合一致、journal 25/25 绑定、载荷精确匹配；(b) 区分力门每类负 10/10 absent（`slot-written`+`slot-data-synced`）∧ 正 5/5 dispatched-unknown（`slot-header-synced`），全局 20/20 + 10/10；(c) 机制证据每类 `mechanismHeaderWritten=5` ∧ `mechanismHeaderSynced=5`（marker trace 精确前缀 + 实际令牌 `flush-1-executed` / `header-write-executed` / `flush-2-executed`，令牌仅在真实系统操作成功后追加；降级臂 flush #2 返回错误时 C 不成立）。
- **装置**：`tools/p149-rig/` 四脚本（`Invoke-P149Matrix.ps1` / `Get-P149Verdict.ps1` / `New-P149Evidence.ps1` / `Test-P149Rig.ps1`，PS 5.1 + pwsh 7.7 双 shell，注释/输出全英文）+ `internal/adapters/agent_runner_native_p149_windows_test.go`（`//go:build p149native && windows && c6slot`）；复用既有测试接缝，不新增生产接缝。
- **独立复算器**：`Get-P149Verdict.ps1` 不读 verdict 自证；从 premise/plan/round/marker/slot/journal 独立复算；严格键集/类型、状态/绑定/journal 链、载荷夹具/摘要、门/机制/三态；corruption fail-closed；双 shell 同判；`Test-P149Rig.ps1` 正例 + 负例/变异；Go 侧对齐状态规则、降级臂、重开预检。
- **只取证不接线**：`publicationDurabilityProductionEvidence` 仍 3 条（R-C / launch-intent / terminal-intent；identity/closure 0 条）、默认构建空集、identity/closure 恒 `unproven`、拒绝串逐字不变；零 CONTRACTS / 准则 v1.100 / 门表 / schemas（38）/ fixtures（17）/ `tools/gates/**` 判据本体 / 生产代码改动；P134/P136/P139 rig 与冻结证据零改动。
- **载荷与统计**：统计分辨率照录「独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%；不得跨格或跨类合并外推」；禁止断电安全 / 永久耐久 / 长期保证 / 跨前提普遍 / 生产 proven / 门解锁句式。
- **① 评审状态**：r1 `DESIGN: NEEDS_FIXES`；M-1 orphan 口径与 Low L-1…L-6 已整改入方案书；r2 于停点 1 后确认。

**⑦ 锁定复核**：`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档高风险 **1+4 字面满额**（1 终审 + 4 复审；第 3 次复审只核上一轮 Medium+ 闭合路径，第 4 次只核第 3 次 Medium+ 闭合路径）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环；触真实 kill / 机器状态 / 并发语义 = 深水轮 ⇒ Neon 必配）；起跑消息已同轮授权 Max，不低配、不重开（除非用户另裁）。

**盲审 §7.7 判定（步骤 0 逐词回执）**：三触发词逐词——所有权不成立；**停机成立**（真实子进程 kill / 进程回收 = 停机语义）；**身份成立**（`launch-identity` 记录类证据 = 身份语义）；命中「停机」+「身份」⇒ **必抽 1**（Codex 常规档、⑦ 前、不附清单、另计 +1，不推进按比例窗口）。

**推荐**：采纳方案书（含 K-1-A 边界确认与 ① r1 整改；① r2 于停点 1 后确认）；⑦ 锁定照起跑授权；盲审必抽 1。

**风险标注**：低-中（K-1 范围边界已披露、非契约冲突；统计分辨率与非断电为 High 级结论边界，已写入结论句式；无 Critical/High 契约冲突）。

## b 双语等价与守恒计划

- 报告对 `docs/validation/p149-s2-identity-closure-evidence{,_EN}.md` 逐句等价、同序同型；台账 P149 段 / 解锁链注记、DEV_PLAN P1.9、ADR-075 双语镜像；`git diff --numstat` 对称；`artifacts` 围栏逐字节相同；`sixstage` 围栏五段齐全且结论一致。
- 编码：`.md` / `.ps1` = UTF-8 with BOM + LF；`.json` / `.txt` / `.go` = without BOM + LF；rig 脚本与注释全英文；G4b 新字改写规避、`unknown=[]`；G6-4 规避过期字面量；载荷 SHA-256 基线与夹具逐件校验。
- 中文报告与台账继续沿用仓库术语，不扩 `tools/gates/cjk-newwords.txt` 白名单（unknown 即停报）。

**推荐**：采纳。**风险**：低。

## c 波及面与文档同步清单

- **必改/新增**：`internal/adapters/agent_runner_native_p149_windows_test.go`（`p149native && windows && c6slot`）；`tools/p149-rig/` 四脚本；报告对 `docs/validation/p149-s2-identity-closure-evidence{,_EN}.md`（双语镜像，含 §12 回填槽）；证据包 `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮；含 `00-step0` / `01-plan` / `02-stop1` / `03-verify` / `04-reviews` / `05-gates` / `06-dispatch-receipts` / `06-glm` / `05-evidence` 的 premise/journal/rounds/matrix/payload）；台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P149 段 + 解锁链候选段尾注「第二环已启动（P149）」；`docs/DEV_PLAN{,_EN}.md` P1.9 P149 条目；`docs/ADR_REGISTER{,_EN}.md` ADR-075（本片立项 + 停点 1 裁定 + ② 升级条款如触发）；`tools/gates/cjk-newwords.txt`（按需，unknown 即停报）。
- **可能改（预判零改动，停点 1 呈列裁定）**：`docs/CONTRACTS{,_EN}.md`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/validation/s1-exit{,_EN}.md`、`docs/INSTALLATION{,_EN}.md`、`docs/OPERATIONS{,_EN}.md`、`docs/SECURITY{,_EN}.md`、`docs/PRODUCT_REQUIREMENTS{,_EN}.md`、`docs/ARCHITECTURE{,_EN}.md`、`docs/BUSINESS_WORKFLOWS{,_EN}.md`（若连带语义 ⇒ 停报）。
- **零改动声明**：准则 v1.100、门表、`tools/gates/**` 判据本体、`internal/**` 生产代码（除 `agent_runner_native_p149_windows_test.go`）、schemas（38）/ fixtures（17）、P36 与 v127 及更早快照、P125–P148 报告对与证据包、P134/P136/P139 rig 与冻结证据、README、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、tmp 工作集、`.github`。
- **后续链节登记（不启动）**：P150 `S2-IDENTITY-CLOSURE-WIRING`、P151 `S2-SG8-REVALIDATION-4`、P152 `S2-SG1-REASSESSMENT-2`；v128 快照预计 P150 闭环后触发、须用户点名。

**推荐**：采纳。**风险**：低（零生产/契约改动；P150 承接明确）。

## d 环境确认

- Windows 本机；真实子进程 kill 矩阵本机执行；**不开 Ubuntu VM、不开网络代理**；探针 0；提升腿不执行；`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试；p149native 不进 CI（P139 先例）。
- ⑨ 口径：三作用域 `TOTAL_FAIL=0` + `SELFTEST: PASS 849/849` + gofmt / build / vet / `GOOS=linux go vet` / `go test -count=1 ./...` + contracts 4/4（`node --test`）+ 双语六形状 + numstat 对称 + G4b `unknown=[]` + G6-4 零命中；证据包归档逐件 SHA-256 一致；探针 0。
- IDE 告警清洁（若触发）：本机 gitignored `.vscode/settings.json` 的 gopls buildFlags 加 `p149native`；PS 脚本零 PSScriptAnalyzer 告警。

**推荐**：确认。**风险**：低。

## e 轮次确认

- ① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` **1+1**（r1 已评审；r2 留停点 1 后确认）；② = `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` **必派**（证据装置；+ 升级条款：仅当 ⑦ 复审额度用尽且残余缺陷敞口较大且停点裁定需派 ② 时，可由 Flash 临时升级为 `DeepSeek V4 Pro (deepseek)`；下不为例、须 ADR-075 登记、回执如实标注、不得作先例；其余角色与档位不变）；③ = `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` **必派 ≥1**（G7-g）；⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` **1+1**；⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` **≤3 必做**；盲审 = **必抽 1**（Codex 常规档、⑦ 前、不附清单、另计 +1）；⑦ = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 **1 终审 + 4 复审（1+4 字面满额，不低配）** + `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环）；⑧ = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` 实派；批量辅助 = `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 实派（batch1 证据矩阵/数字核对、batch2 报告对双语镜像、batch3 台账/DEV_PLAN/ADR 一致性；未派如实登记）；探针 0；全档不得加轮（② 升级条款唯一例外且须 ADR-075 登记）。

**推荐**：锁定（与起跑消息一致，不低配、不重开）。**风险**：低（⑦ 深水轮按第 3/4 次复审收窄规则收敛；若用尽后仍余 Medium+ ⇒ 按 P139 r5 先例停报用户裁定）。

---

**状态**：停点 1 真实停点；五项候选与 K-1 范围确认点均待用户裁定，裁定前不得进入 ②。
