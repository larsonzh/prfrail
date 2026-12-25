# P139 报告：S2-LT-DURABILITY-SLOT-EVIDENCE（L/T 槽耐久证据生产 · 实现/验证类 · 高风险 · 停于 ⑩ 报授权）

- 切片：`S2-LT-DURABILITY-SLOT-EVIDENCE`（P139；来源 = 台账 P137 段 P139 候选登记（2026-12-24 送达）+ P138 报告下一步建议 + v117 快照 §四/§六「下一项 = 待用户点名新方向」+ 用户 2026-12-25 点名）· 分级 `[SLICE]` · 实现/验证类（L/T 槽耐久证据生产 + 三要件满足性论证 + P138 交接残余收口）· 规模 M-L · **高风险**（kill/crash 注入 = 机器状态与停机语义 / 生产判定面 / 深水轮）
- 日期：2026-12-25 起跑、2026-12-25 收尾 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `5bd520c` · 准则 v1.99（未改）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4 基线）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读（1+1，余 1）· ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派（初始 + fix1–fix7，**未触发** ② 升级条款）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 初始 + fix1 + fix2 · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 2 次（r1/r2，1+1 用尽）· ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 1 次（额度 ≤3）· 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 次 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 5 读（1+4 用尽）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 次（独立输入包）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` 批次 1 / 2 / 3 · 探针 0
- 边界：零 CONTRACTS / 准则 / 门表 / schemas / fixtures（157）/ `tools/gates/**` / P136 rig 与冻结证据改动；H-1-A 下生产解析器零改动、生产 L/T 恒 `unproven`；不宣称 S-G1/S-G8 解锁或平台等级升级；断电恢复不覆盖；提升腿维持阻断、本片不代执行；未执行 commit / push（停于 ⑩ 报授权，仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；本片按 H-1-A 只取证、不接线——证据满足 (a)(b)(c)，但生产解析器接线因记录类覆盖边界冲突暂缓，生产 L/T 保持 `unproven`，不宣称任何等级升级或门解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现/验证类（`[SLICE]`）；M-L；高风险；L/T 槽五切点 × N=5 真实子进程 kill 证据生产 + 三要件满足性论证 + P138 交接残余收口；H-1-A 下解析器零改动 |
| 停点 1 | 用户 2026-12-25 真实裁定：采 H-1-A（仅取证、暂不接线）；a = 采纳 `01-proposal-r1.md` 证据方案；断电恢复不覆盖；⑦ 锁定复核维持起跑授权不重开；b/c/d/e 按候选采纳 |
| 停点 r5 | 用户 2026-12-25 真实裁定（方案 A）：⑦ 1+4 用尽后不追加第 6 读；② 最小整改（PS 空 `reopen.state` 拒绝 + 负例）+ 确定性复核闭合；额度例外第 5 例并入 ADR-065（不得作先例、§7.5 挂账 +1） |
| 证据结果 | 证据**满足 (a)(b)(c)**（前提 P 下，每类独立复算）；区分力门成立；机制证据由 marker trace 与实际令牌给出；corruption 0、孤儿 0 |
| 接线状态 | **未接线**：证据满足 (a)(b)(c)，但生产解析器接线因 CONTRACTS 记录类覆盖边界冲突暂缓，生产 L/T 保持 `unproven`；P135 提升腿维持阻断、本片未执行；不宣称 S-G1/S-G8 解锁 |
| 审查链 | ③ `TEST: PASS WITH FINDINGS`（末行 `TEST: DONE`）· ⑤ r1 `PRE-REVIEW: PASS WITH FIXES` → r2 `PRE-REVIEW: PASS WITH NOTES` · ⑥ r1 `INDEPENDENT SCAN: PASS`（Low 1 / Info 1）· 盲审 1 `BLIND REVIEW: FINDINGS`（Medium 归档批次错位已闭合）· ⑦ Sol r1–r5 `FINDINGS`（High 1 + Medium 9 + Low 2，逐轮闭合；r5 残留由用户裁定方案 A + ② fix7 + 确定性自证闭合）· Neon 1 `CROSS-REVIEW: FINDINGS`（Medium 3 / Low 3 / Info 1，逐项闭合）· GLM 批量审计 3 批次（批次 1 枚举与数字核对通过；批次 2 `MIRROR PASS WITH 1 FINDING`；批次 3 `PASS WITH FINDINGS`；findings 均已闭合） |
| 门禁 | ⑨ 最终读数见 §9（按 `05-gates/` 日志回填）；三作用域 gate `TOTAL_FAIL=0`（tree / index 各 255 项；ci 当前 HEAD 4 项基线段）、双语六形状 / numstat / G4b `unknown=[]` 通过；⑧a 时点预检已由 ⑨ 最终复跑关闭 |
| 计量 | 探针 0；R = 0、D = 0；⑥ 1/3；⑦ Sol 1+4 用尽；⑦ Neon 1；GLM 批次 1 / 2 / 3 均实派（收口见 §11）；② 从未升档 |
| 收口 | 停于 ⑩ 报授权（2 commit + 2 push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；§12 为回填槽 |

**必须登记的结论口径（H-1-A）**：

- 结论句式：「在前提 P 下、该装置与统计分辨率内，证据满足 (a)(b)(c)；但生产解析器接线因 CONTRACTS 记录类覆盖边界冲突暂缓，生产 L/T 保持 `unproven`」。
- 前提 P = Windows 本机 + 本地固定 NTFS 卷 + `windows && c6slot` 构建 + `PrebuildReplaySlots` 四槽激活 + 单主机 + 探针 0 + 注入 = 真实子进程 kill（`TerminateProcess`，页缓存保留，**非断电**）+ 每格 N=5；`powerLossCovered=false`。
- 统计分辨率：独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%；不得跨格或跨类合并外推。
- 载荷冻结（本片实测，槽路径）：L 槽 632 B（SHA-256 `9cae4ed9e1b9e984d1ad35fc924d14c8630cc8e80bbc7bc1e0159a6e3a15f3e8`），T 槽 2312 B（SHA-256 `8b9f69fa5166eccbab0fc1db9b833151ce2fd546809b9339dd5bef37d4684541`）；不得沿用 P136 plain-link 字面 629/2300。
- 术语：`dispatched-unknown`（单槽头已提交，payloadLen>0）≠ replay-store 级 `unknown-block`；`absent` = 未提交/空槽（未提交尾冻结为 absent，不判 corruption）；corruption 一律 fail-closed。
- 三要件（每类）：(a) 25/25 轮全落允许集；区分力门负对照 20/20 absent（`slot-written` + `slot-data-synced`）与正对照 10/10 `dispatched-unknown`（`slot-header-synced`）；(c) 机制证据由 marker trace 与实际令牌给出 5/5 + 5/5。
- 反外推：R/C、L、T 三类互不外推、各自独立复算；P136 五十轮 plain-link 证据（R4）**不**折抵 L/T 槽证据；`launch-identity` / `terminal-closure` 不在覆盖范围且未放行（转 P140 候选）。
- 禁止句式：断电安全、永久耐久、长期保证、跨前提普遍耐久、生产 L/T `proven`、S-G1/S-G8 解锁。

## 2 停点裁定（2026-12-25）

- 停点 1 转录：`docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling.md`；候选：`02-stop1/02-stop1-candidates.md`；方案书：`01-plan/01-proposal-r1.md`。
- 停点 1 关键裁定 H-1-A（引原文）：采 H-1-A（仅取证、暂不接线）；H-1 论断经磁盘实证成立（直接增填 L/T 两条会连带放开 identity/closure，违反 CONTRACTS 记录类覆盖边界句并击穿 B7 守恒钉住）；H-1-B 否决；H-1-C 不在本片执行，转登记 P140 = `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`（未启动）。
- 目标调整（H-1-A 下）：③ 改为解析器零改动，三要件结论与接线暂缓原因如实写入报告 §7/§8；④ 改为提升腿维持阻断、本片不解除不代执行；⑤ 照做（F-4 由 ③ 补专测、L-1 由 ② 收口；L-3 仅接线路径触发、本片不动；M-2 维持）。
- 停点 r5 转录：`02-stop1/02-stop1-ruling-r5.md`；性质 = 用户真实裁定（非自动回复）。
- 停点 r5 裁定（方案 A，引原文）：不追加 ⑦ 第 6 读；② 最小整改（`Get-P139Verdict.ps1` 拒绝空 `reopen.state`，`Test-P139Rig.ps1` 补负例 `round-reopen-state-empty`）；确定性复核闭合（双 shell 复算 fix6 归档不回归 + 自证 PS/Go 对齐 + PSScriptAnalyzer 0 告警）；额度例外第 5 例并入 ADR-065（不得作先例、§7.5 挂账 +1）。
- 停点 r5 收口件：`04-reviews/07-r5-closure.md`；② 整改件：`04-reviews/02-implement-fix7.md`。

## 3 变更概要

### 3.1 代码与装置

| 文件 | 变更 |
|---|---|
| `internal/adapters/agent_runner_native_p139_windows_test.go` | 新增（`//go:build p139native && windows && c6slot`）：`PROOFRAIL_P139_*` 子进程 helper（真实 store + 四槽 `PrebuildReplaySlots` + 仅内存测试接缝抬升 + 真实 `RecordLaunchReceipt` / `RecordTerminalIntent` + stage hook 写 marker 后阻塞待 kill）+ 50 轮矩阵父测试 + 独立磁盘复算与三态判定 |
| `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go` | 新增（`//go:build windows && c6slot`；P138 残余 F-4）：独立 store 实例真槽碰撞环（同载荷 / 分叉载荷）+ 真实 `AgentRunnerTerminalPublisher.PublishTerminal` 端到端与重开无写幂等重放 |
| `internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go` | 修改（P138 残余 L-1）：仅 `c6RunCommitWindowReadRace` 的协程回收顺序（`proceed` 至多关一次 → 回收 writer → 回收 reader → 才恢复 `slotFlushFn`） |
| `tools/p139-rig/Invoke-P139Matrix.ps1` | 新增：矩阵驱动（PS 5.1 / pwsh 双 shell，`-TestName` 校验与 `try/finally` 环境恢复） |
| `tools/p139-rig/Get-P139Verdict.ps1` | 新增：独立复算器（不读 verdict 自证；根形状、精确键集、类型、派生 requestId、允许集、门、机制令牌、三态判定） |
| `tools/p139-rig/New-P139Evidence.ps1` | 新增：证据归档（staging + 双向 SHA-256 校验 + 非覆盖发布 + 路径安全） |
| `tools/p139-rig/Test-P139Rig.ps1` | 新增：装置自测（正例 + 负例 + 归档 / 参数检查；双 shell 读数见 §5） |

### 3.2 证据、文档与登记

- 证据包：`docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（240 项归档件 = 238 载荷 + `MANIFEST.md` / `SHA256SUMS.txt` 两元数据）；最终规范批次归档于 `05-evidence/`（157 件，源自 fix6 批次）；⑨ 最终门禁日志 `05-gates/`（15 件）、派单回执 `06-dispatch-receipts/`（27 件，无 09 派单回执，⑨ 由主控执行）、GLM 批次输出 `06-glm/`（3 件）。
- 报告对：`docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md`（本文件与其镜像）。
- 登记：`docs/ADR_REGISTER{,_EN}.md` ADR-065（停点 1 裁定 H-1-A + 目标调整 + P140 候选 + ⑦ r5 额度例外第 5 例）；`docs/t027/REMAINING_SLICES{,_EN}.md` P139 完成态 + P140 候选；`docs/DEV_PLAN{,_EN}.md` P1.9 P139 条目翻 `[x]`。
- IDE 告警清洁（用户同轮请求，无语义变更）：移除未使用的 `$prebuildConsistent` 赋值；`Flip-P139FirstHexChar` → `Convert-P139FirstHexChar`（批准动词）；本地 gitignored `.vscode/settings.json` 的 gopls buildFlags 加入 `p139native`。

### 3.3 显式零改动清单

- 生产：`internal/adapters/agent_runner_replay_store_c6_evidence.go` 零 diff、`publicationDurabilityProductionEvidence` 仍恰好 1 条 request-completion 证据（R/C）；resolver 本体、L/T 门禁、B7 守恒钉住测试零 diff；默认构建证据集恒空。
- 判据与冻结件：`docs/CONTRACTS{,_EN}.md`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99）、门表 `docs/validation/s1-exit{,_EN}.md`、`schemas/`、fixtures（157）、`tools/gates/**`、`tools/p136-rig/` 与 P136 冻结证据、P134 / P136 rig 与证据、`internal/console/p83_security_findings_test.go`（L-3 未触发）、P125–P138 报告对与证据包、v117 及更早快照、`sessbridge`、`tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读工作集）。

## 4 执行流水线

- 步骤链：0 → ① 证据方案书 → 停点 1（用户裁定）→ ② 证据装置与实现（必派）→ ③ 契约事实核对（必派 ≥1）→ ④ 主控集成 → ⑤ 1+1 → ⑥ 1 次 → 盲审 1 → ⑦ Sol 1+4 + Neon 交叉 1（同环）→ 停点 r5（用户裁定）→ ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报授权。
- 角色与轮次：① `DeepSeek V4 Pro (deepseek)` 1 读（r1）；② `DeepSeek V4.1 Flash (deepseek)` 初始 r1 + fix1–fix7（**从未升档**，② 升级条款未触发）；③ `DeepSeek V4.1 Flash (deepseek)` r1 + fix1 + fix2；⑤ `DeepSeek V4 Pro (deepseek)` r1 / r2（1+1 用尽）；⑥ `MAI Code 2 Flash (copilot)` r1；盲审 `GPT-5.3-Codex (copilot)` r1；⑦ `GPT-6.2 Sol (copilot)` r1–r5（1+4 用尽）；⑦ `Gemini 4 Neon (copilot)` r1；⑧a / ⑧b `DeepSeek V4.1 Flash (deepseek)`；批量辅助 `GLM-5.3-Flash (glm)` 批次 1 / 2 / 3（均实派，输出 `06-glm/batch{1,2,3}.md`）。
- 环境：Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet` 对向覆盖编译面）；探针 0；提升腿由用户本人执行、本片不代执行。
- 返工与临时件：R = 0、D = 0；fix1–fix7 属审查整改轮，均在本片授权链内；临时件闭集 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（含 `baseline-wt/` detached worktree 与各轮矩阵 / 归档目录）。

## 5 证据包与校验

- 证据根 `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`；`05-evidence/` 为最终规范批次（源自 fix6 批次），结构 = 50 轮 × {`round.json`, `marker.json`, `slot.bin`} + `premise.json` + `journal.jsonl` + `matrix/{plan.json, cut.json, reconcile.json, verdict.json, run.log}` = 157 件。
- 原始批次与归档副本逐件 SHA-256 **157/157** 一致（归档日志见 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/final-evidence-archive.txt`）。
- `MANIFEST.md` / `SHA256SUMS.txt` 已按定稿重建（`manifest entries=238 sha=238`；证据树 240 项归档件 = 238 载荷 + 两元数据；`MANIFEST.md` 标题「定稿，⑧b 重建」）；条目集合 ≡ 校验和集合 ≡ 包内载荷集合。
- 载荷（本片实测冻结，入 `premise.json`）：L `launchIntentPayloadBytes=632`、SHA-256 `9cae4ed9e1b9e984d1ad35fc924d14c8630cc8e80bbc7bc1e0159a6e3a15f3e8`；T `terminalIntentPayloadBytes=2312`、SHA-256 `8b9f69fa5166eccbab0fc1db9b833151ce2fd546809b9339dd5bef37d4684541`。
- 逐轮状态分布（`matrix/reconcile.json`）：L 与 T 各 `absent=15` / `dispatched-unknown=10` / `corruption=0` / `void=0`；合计 50 轮（L 25 + T 25）。
- 注入与绑定：50 个互异 PID；`killed=true`、`exitCode=1`、错误字段全空；`journal.jsonl` 50 条且 `prev` 链 50/50 成立；`matrix/verdict.json` 与双 shell 复算一致（`L/T 25/25`、`A/B/C=true`、`neg=10/10`、`pos=5/5`、`mech=5/5`、`counterexamples=0`、`discriminationGate=true`、`totalRounds=50`、`corruption=0`、`orphans=0`、`journalBindings=50`、`premiseSatisfied=true`；`VERDICT proven` 为**证据级**判定，非生产判定）。
- 读数引用：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/`（含 `final-evidence-archive.txt`、`final-evidence-verdict-ps51.txt`、`rig-selftest-*-fix2/fix3/fix4/idefix.txt`、`go-test-default-all.txt`、`go-test-c6slot-adapters.txt`、`go-test-p136native.txt`、`selftest.txt`、`contracts.txt`、`r5-empty-state-ps51.txt` / `-pwsh.txt`、`r5-go-state-rules.txt`）与 `05-evidence/`；⑨ 最终门禁日志 `05-gates/`（11 件 `final-*.txt` + `selftest-final.txt` + 3 件 `gate-final-*.txt`）。编码：本轮以 `normalize-evidence.mjs` 归一 10 项文件（4 件 receipt JSON + 6 件 `05-gates` txt 的 CRLF；不改 JSON 值，含批次 3 审计时被占用未读的 `final-test-c6slot-adapters.txt`）；全证据树复扫 CR=0、`.md` 全 BOM + LF、非 `.md` 无 BOM + LF。

## 6 审查链与结论摘要

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① 方案书 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `01-proposal-r1.md`（`DESIGN: DONE`）：矩阵、装置、复算器、区分力门、机制证据、H-1 契约冲突、提升腿口径、残余处置、停点 1 五项候选 |
| ② 实现 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 8（初始 + fix1–fix7） | 装置与四脚本 + L-1 收口；fix1 ③ F-1 / F-2；fix2 ⑤ R-3 / R-4 / R-5 / R-6 / R-7；fix3 ⑦ F-1..F-6 + Neon N-2 / N-3 / N-4 / N-5；fix4 ⑦ R2-1..R2-3；fix5 ⑦ R3-1 / R3-2；fix6 ⑦ R4-1 / R4-2；fix7 停点 r5 方案 A |
| ③ 契约事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 3（r1 + fix1 + fix2） | r1 `TEST: PASS WITH FINDINGS`（Low 1 / Info 3）→ 末行 `TEST: DONE`；fix1 补强 F-4 断言；fix2 真槽碰撞夹持 |
| ⑤ 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 2（1+1 用尽） | r1 `PRE-REVIEW: PASS WITH FIXES`（Low 7 / Info 3）→ r2 `PRE-REVIEW: PASS WITH NOTES`（新增 0） |
| ⑥ 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1（≤3） | `INDEPENDENT SCAN: PASS`（Low 1：I-1；Info 1：I-2） |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1 | `BLIND REVIEW: FINDINGS`：Medium 1（归档批次错位）→ 已确定性闭合（`07-blind-review-closure.md`） |
| ⑦ 主读 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 5（1+4 用尽） | r1 `FINAL REVIEW: FINDINGS`（High 1 / Medium 6 / Low 2）→ r2 `RE-REVIEW: FINDINGS`（Medium 4）→ r3 `RE-REVIEW: FINDINGS`（Medium 2）→ r4 `RE-REVIEW: FINDINGS`（Medium 1 / Low 1）→ r5 `RE-REVIEW: FINDINGS`（Medium 1：R5-1）；r5 后按用户裁定方案 A 闭合 |
| ⑦ 交叉 | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`：Medium 3（N-1 / N-2 / N-3）、Low 3（N-4 / N-5 / N-6）、Info 1（N-7）；全部闭合或登记 |
| ⑧ 文档 | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2（⑧a 初稿 + ⑧b 定稿） | ⑧a 报告对初稿 + 台账 / DEV_PLAN 完成态同步；⑧b 定稿回填（占位符回填 + artifacts 围栏 255 条） |
| GLM 批量辅助 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 批次 1 / 2 / 3 | 批次 1 枚举与数字核对 PASS；批次 2 `MIRROR PASS WITH 1 FINDING`（F-B2-1：EN 围栏 1 词已修为 `已闭合的 R-1`）；批次 3 `PASS WITH FINDINGS`（D-1 / D-2 编码 CRLF 已归一修复）；输出 `06-glm/batch1.md` / `batch2.md` / `batch3.md` |

### ⑥ r1 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A

INDEPENDENT SCAN: PASS

P139（S2-LT-DURABILITY-SLOT-EVIDENCE）⑥ 独立扫描 r1：未发现 Medium+ 阻断项；Medium+ 数量 = **0**（Critical 0 / High 0 / Medium 0；Low 1 / Info 1）。

## Section B

### 发现清单（Medium+ 数量 = 0）

**I-1 · Low** — `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-independent-scan-r1.json:1-9`
- 证据：文件 413 字节，实测 `CR=8 / LF=8`（CRLF，UTF-8 无 BOM）。
- 影响：违反仓库硬规则「所有 `.json` = UTF-8 无 BOM + LF」；G4a 豁免 evidence tree，门禁不会报，但冻结进最终 pack 后会与 fix2 已闭合的 R-1 先例不一致，且影响 MANIFEST/SHA 重建。
- 必需处置：⑨ 重建 `MANIFEST.md`/`SHA256SUMS.txt` 之前归一为无 BOM + LF（不得改 JSON 值）；归一后复扫。本扫描未改动该文件。

**I-2 · Info** — 证据归档来源与旧格式 verifier 日志
- 证据：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/integration-evidence` 逐文件哈希与 `integration-matrix` **157/157 相同**，与 `integration-matrix2` 为 54 相同 / 103 不同；`04-integration/archived-verdict.txt`、`matrix-verdict-ps51.txt`、`matrix-verdict-pwsh.txt` 为 fix2 前输出格式（无 `counterexamples=` 字段）。用当前最终版 `Get-P139Verdict.ps1` 重跑归档包（PS 5.1 与 pwsh 各一次）均 exit 0、`counterexamples=0`、`VERDICT proven`。
- 影响：⑧a/⑨ 若直接引用旧日志或把 `integration-matrix2` 当作归档来源，会产生引用不一致。
- 必需处置：⑧a 明确哪一份矩阵是最终 pack 规范件；⑨ 在最终打包后用最终版 verifier 重跑并归档最终格式日志。

### 已核实要点

1. **H-1-A 边界 — PASS**
   - `internal/adapters/agent_runner_replay_store_c6_evidence.go` 零 diff，仍恰好 1 条 `RecordClassRequestCompletion`（R/C）条目；默认构建与 c6slot 钉住测试均 PASS（`ok 0.727s` / `ok 0.711s`），生产 L/T 保持 unproven。
   - 受保护面零 diff：`CONTRACTS{,_EN}`、`DELIVERY_DIRECTIVE{,_EN}`、`s1-exit{,_EN}`、`schemas/`、fixtures、`tools/gates/**`、`tools/p136-rig/`、P134/P136/P137/P138 证据包、`p83_security_findings_test.go`、生产 store 代码全部零 diff；`git status -uall` 仅 7 个允许的已跟踪修改 + 34 个允许的新增件；`sessbridge` 工作区干净。
   - 禁止句式检查：仅见禁止/裁定语句（「不宣称 S-G1/S-G8 解锁」「禁止断电安全」等），无生产 L/T proven、无提升腿解除、无门表解锁宣称。
   - 提升腿未解除、未代执行：无生产/gate 改动，`premise.json` 明确 `powerLossCovered=false`、`injection=process-kill`。

2. **L/T 槽 50 轮 kill 证据 — PASS**
   - 新跑 `scan-matrix`：`Invoke-P139Matrix.ps1` exit 0（`go test ok 12.925s`）；`Get-P139Verdict.ps1` PS 5.1 与 pwsh 均 exit 0：`L/T 25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven`；`GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；`VERDICT proven`。
   - 自写独立 Node 复算（新矩阵 + 归档包各一次）：`journal.jsonl` 50 行、`seq` 连续、`prev` 链与三件套 SHA-256 全部吻合；50 round 目录、L/T 各 25、每格 5；状态分布 L/T 各 `absent=15 / dispatched-unknown=10`；逐格与 CONTRACTS 附件 C 进程 kill 列完全一致；门负 20/20、正 10/10；机制 trace L/T 各 5/5 + 5/5；50 个 PID 互异；marker/journal/round/plan 绑定失败 0；corruption 0、orphan 0。
   - 实际字节核验：头 magic `5052534c4f543100`（`PRSLOT1\0`）+ LE uint64 payloadLen；样本尺寸 L：16 / 668（尾 652、plen 0）/ 676（尾 660、plen 0）/ 682（plen 666）/ 680（plen 664）；T：16 / 2358（尾 2342）/ 2370（尾 2354）/ 2379（plen 2363）/ 2376（plen 2360）。payload 为规范 JSON（尾部 LF）；L `receipt.requestId`（`agent-runner-launch-receipt`）、T `intent.requestId`（`agent-runner-terminal-intent`）全部等于派生值 `request-<roundId 小写>`；absent 态 payloadLen 均为 0（未提交尾不判 corruption）。
   - 可复现性：`premise.json` 哈希在 scan-matrix / integration-evidence / integration-matrix2 三者一致；两次独立运行的 50 个 `slot.bin` SHA-256 **50/50 相同**。
   - 归档包：`integration-evidence` 157 文件、50 round、0 `store` 目录、0 隐藏/临时项；与 `integration-matrix` 157/157 哈希一致；独立聚合读数与上述一致。

3. **独立 PS 复算器 — PASS**
   - `tools/p139-rig/Get-P139Verdict.ps1` 先由 `premise.json`、`plan.json`、round/marker/slot.bin、journal 独立复算并交叉核对 cut/reconcile，最后才比对 `matrix/verdict.json`（不回读 verdict 自证）。
   - 直接校验 `slot.bin`（magic/长度/严格 UTF-8/JSON 对象/类特定 requestId 绑定）；钉住派生 requestId（`:824-834`、槽绑定用派生值）；`disproven` 三态与 Go 同构且优先级一致（Go `:1082-1136`，PS `:1104-1109/:1197-1248/:1419-1437`）；`TestP139VerdictStateRules` PASS（`ok 1.761s`）。
   - 未发现绕过或信任可变字段：verdict 仅末段比对；void/越集/corruption/孤儿均 fail-closed；重复键与 `-DateKind` 兼容性限制已在脚本头 `:13-28` 登记（实测 PS 5.1 与 pwsh 对 `{"a":1,"a":2}` 均返回 `a=2`；PS 5.1 日期保持字符串）。

4. **⑤ r1 发现闭合 — PASS（残余均为报告/⑨义务）**
   - R-1：原 5 个违规文件已归一（全证据树 `.md` BOM+LF、`.json` 无 BOM+LF，仅新增 I-1 例外）。
   - R-3：PS 头注释已更正；`03-verify-r1.md` F-3 旧表述仍在 → ⑧a 按准确口径登记（不编辑冻结审查件）。
   - R-4 / R-5 / R-6 / R-7：均落地并有对应负例（`slot-requestid-derived-mismatch`、`attributable-counterexample-disproven`、隔离的 `slot-requestid-binding-mismatch`），双 shell `CHECKS: 50/50`。
   - R-2 / R-8 / R-9 / R-10：属合理 ⑧a/⑨ 义务，非代码阻断；R-8 双 shell 50/50 日志已在 `04-integration` 待打包；`contracts-157.txt` 已移除，`contracts.txt` 4/4；MANIFEST/SHA 仍为步骤 0 初步件（13 条，`freedom-list.md` 哈希过期，现 28 文件）待 ⑨ 重建。

5. **L-1 / F-4 / L-3 / M-2 — PASS**
   - L-1：diff 仅在 `c6RunCommitWindowReadRace`（`c6_lt_windows_test.go:887-1000`）：`proceedOnce` 单次释放、单 deferred 先回收 writer 再 reader 才恢复 `slotFlushFn`，回收超时保留接缝（fail-closed）；聚焦测试 PASS 且 `-count=3` PASS（`ok 3.457s`）。
   - F-4：`agent_runner_replay_store_c6_lt_active_windows_test.go` 覆盖同载荷 8 协程环、分叉载荷 6×2 环、terminal publisher 端到端、重开幂等；`-count=2` PASS（`ok 1.368s`）。
   - L-3：`p83_security_findings_test.go` 零 diff。M-2：`c6_enable.go` 零 diff，`TestC6Prebuild*` PASS（`ok 1.029s`）。

6. **编码/风格/Git 范围 — PASS（除 I-1）**
   - `gofmt -l` 三文件为空；3 个 Go 文件无 BOM + LF，新增代码无 CJK（`c6_lt_windows_test.go:5` 的 CJK 为未改动的既有行）；4 个 `.ps1` 均 BOM + LF + 纯英文；6 个修改文档 BOM+LF，numstat 逐对对称（1/1、1/1、28/28）；`git diff --check` exit 0；无 commit/push/gitee。

## Section C

实际执行命令与读数（独立运行）：
- `git status --porcelain -uall` / `git diff --numstat` / `git diff --check` / 受保护路径与 sessbridge status：仅允许文件；受保护零 diff；sessbridge 空；diff --check exit 0。
- `gofmt -l`（3 个 Go 文件）→ 空。
- `go test -count=1 -tags "c6slot" -timeout 20m -run 'TestC6LTActive|TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow|TestC6PrebuildSetRecordFieldsAreExact' ./internal/adapters` → `ok 1.941s`。
- `go test -count=1 -tags "p139native c6slot" -run '^TestP139VerdictStateRules$' ./internal/adapters` → `ok 1.761s`。
- `go test` 耐久钉住（默认 / c6slot）→ `ok 0.727s` / `ok 0.711s`；`TestC6Prebuild*` → `ok 1.029s`；L-1 `-count=3` → `ok 3.457s`；F-4 `-count=2` → `ok 1.368s`。
- `Test-P139Rig.ps1`：PS 5.1 → `CHECKS: 50/50` exit 0；pwsh 7.7.1 → `CHECKS: 50/50` exit 0。
- 新 50 轮矩阵：`Invoke-P139Matrix.ps1 -Out tmp\...\scan-matrix` → exit 0、`go test ok 12.925s`；`Get-P139Verdict.ps1` PS 5.1 & pwsh → 均 exit 0、`VERDICT proven`（读数见 B-2）。
- 归档包复验：`Get-P139Verdict.ps1` PS 5.1 & pwsh → 均 exit 0、`VERDICT proven`、`counterexamples=0`。
- Node 独立聚合（scan-matrix 与 integration-evidence）：journal 链/哈希、50 轮/25/25/5 格、允许集、门 20/20 与 10/10、机制 5/5、50 唯一 PID、槽字节与绑定、跨运行 slot SHA 50/50 一致、归档 157/157 哈希一致。
- 版本：`go1.27.0 windows/amd64`、Windows PowerShell `5.1.26100.9711`、pwsh `7.7.1`。
- 清理：`scan-matrix` 已删除（`SCAN_MATRIX_EXISTS=False`）；无残留 `adapters.test` 进程。

已检查日志（未重跑长套件，读数取自 ④/fix2 日志）：`04-integration/` 全部 21 件——`go-test-default-all.txt`（15 包全 `ok`，adapters `401.092s`）、`go-test-c6slot-adapters.txt`（`ok 336.029s`）、`go-test-p136native.txt`（`ok 7.785s`）、`go-test-p139-verdict-rules.txt`（`ok 1.975s`）、`matrix-invoke.txt`/`matrix2-invoke.txt`（exitCode=0，`ok 10.276s`/`8.829s`）、`matrix2-verdict-ps51/pwsh.txt`、`archived-verdict.txt`、`new-evidence.txt`（`files=157 bytes=155302`）、`contracts.txt`（4/4 pass）、`rig-selftest-ps51/pwsh-fix2.txt`（50/50）、`selftest.txt`（`SELFTEST: PASS 849/849`）；`build.txt`/`vet*.txt`/`gofmt.txt` 均 0 字节。

**未重跑**：全仓默认 `go test ./...`、c6slot 全包（336s）、`p136native` 矩阵、`GOOS=linux go vet`、npm contracts、三作用域门禁 / SELFTEST 849、Race 腿（本机无 cgo）、`New-P139Evidence.ps1` 重新归档。

## Section D

**UNCOVERED**
- 上述未重跑的长套件、CI ubuntu 腿与 Race 腿（以 ④ 日志与后续 ⑨ 为准）。
- 提升腿按裁定未执行（由用户本人执行）；⑧a 报告对尚未生成；盲审、⑦ Sol 1+4 + Neon 交叉、⑧ 尚未派发；GLM ×3 的实派/未派状态尚未在任何报告登记（起跑要求「未派如实登记」）；P140 未启动。

**剩余非阻断注记 / 报告义务**
1. R-2（⑧a）：`premise.json` 未冻结实测 payload 字节数，亦无「N=5 单侧统计边界」文字。实测值可直接引用：L 已提交 666B（header-written）/664B（header-synced）、T 2363B/2360B；未提交尾 L 652/660B（文件 668/676B）、T 2342/2354B（文件 2358/2370B）；created 16B；不得沿用 P136 的 629B/2300B。
2. R-3 残余（⑧a）：`03-verify-r1.md` F-3 的「两者均 fail-closed corruption」表述不准确；⑧a 须按准确口径登记（PS `ConvertFrom-Json` 接受重复键，Go `evidence.Canonicalize` 拒绝；Go 为严格权威；当前真实 payload 无重复键，无现状影响）。冻结审查件不追改。
3. R-6（⑧a）：注明支持矩阵 = PS 5.1 或 pwsh ≥7.5；pwsh 7.0–7.4 会 fail-closed 误拒时间戳字符串。
4. R-8（⑨）：把 `rig-selftest-{ps51,pwsh}-fix2.txt` 50/50 与最终 `Get-P139Verdict` 双 shell 输出打入 pack。
5. R-9（⑧a）：引用 `contracts.txt`（4/4）与 `tools/contracts/contracts.test.js:89` 的 157 断言，不得引用已删除的 `contracts-157.txt`。
6. R-10（⑨）：重建 `MANIFEST.md`/`SHA256SUMS.txt`，覆盖 pack 全部 payload；当前 13 条、`freedom-list.md` 哈希过期、证据树 28 文件；不得宣称证据包已定稿。
7. I-1（⑨）：归一 `06-dispatch-receipts/06-independent-scan-r1.json` 为无 BOM + LF 后再计算哈希。
8. I-2（⑧a/⑨）：明确规范矩阵件（当前归档 = `integration-matrix`；`integration-matrix2` 为 fix2 后复跑），并用最终版 verifier 重生成/归档最终格式日志，避免引用旧格式 `archived-verdict.txt`。
9. ⑧a 报告口径（H-1-A）：必须采用「证据满足 (a)(b)(c)，但生产解析器接线因 CONTRACTS 记录类覆盖边界冲突暂缓，生产 L/T 保持 `unproven`」；禁止断电安全/永久/长期/跨前提普遍性措辞；禁止暗示 S-G1/S-G8 解锁；明确 `dispatched-unknown` ≠ replay-store `unknown-block`；L/T/R/C 三类互不外推，P136 五十轮 plain-link 证据（R4）不外推 L/T；提升腿维持阻断、本片不代执行。
10. 已登记的可信度/parity 边界（非本片改动项）：PS/Go 槽分类仅做「严格 JSON + 类特定 requestId 绑定」原始校验，完整记录 schema/kind 由生成期 helper 复用生产 decoder 兜底；两复算器均未强制 PID 互异（实测 50/50 互异）；PS 重复键限制见上。

## Section E

只读声明：本次扫描未创建、修改或删除任何仓库文件；未执行 `git add/commit/push`；未触碰 `d:\LZProjects\sessbridge`。仅按指令在 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/scan-matrix` 生成一次 50 轮矩阵临时输出并已完整删除（确认不存在）。

INDEPENDENT SCAN: PASS
```

> 围栏外登记：⑥ r1 结论为 `INDEPENDENT SCAN: PASS`（Low I-1：回执件编码 CRLF，⑨ 前归一；Info I-2：归档来源与旧格式 verifier 日志的引用口径，已按 fix6 规范批次与最终版 verifier 口径处理）；详见 §7。

### ⑧a 自查

1. 成本 / 角色计数一致性：有——`06-dispatch-receipts/` 逐次回执与 §11 计数一致（① 1 / ② 8 / ③ 3 / ⑤ 2 / ⑥ 1 / 盲审 1 / ⑦ Sol 5 / Neon 1 / GLM 3 / ⑧ 2）；⑧b、⑨ 在 ⑧a 时点尚未派发、按占位登记（随后执行，最终计数见 §11）。
2. 「已处置」`file:line`：有——③ F-1 → `tools/p139-rig/Test-P139Rig.ps1` 负例区（fix1）；⑤ R-4 → `tools/p139-rig/Get-P139Verdict.ps1` 派生 requestId 钉住（fix2）；⑤ R-5 → Go / PS 三态（fix2）；⑦ F-1 → `internal/adapters/agent_runner_native_p139_windows_test.go` 固定载荷与 `05-evidence/premise.json` 载荷字段（fix3）；⑦ F-5 → 重开前预建集合与四槽先检（fix3）；⑦ F-6 → 机制令牌 + 降级臂（fix3）；⑦ F-7 / Neon N-1 → `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go`（③ fix1）；⑦ R2-1..R2-4 → 根形状 / 落盘 plan 结构门 / helper 早退归因 / 真槽碰撞（fix4 + ③ fix2）；⑦ R3-1 / R3-2 → 精确键集 / 坏轮与槽损坏对齐（fix5）；⑦ R4-1 / R4-2 → 必填字段类型 / 辅助读取精确键集（fix6）；⑦ R5-1 → `tools/p139-rig/Get-P139Verdict.ps1` 空 `reopen.state` 拒绝（fix7）。
3. 旧口径 grep：有——对 `internal/adapters/agent_runner_native_p139_windows_test.go` 与 `tools/p139-rig/*.ps1` 检索「断电安全 / powerLossCovered 为 true / 生产 proven」类字面（期望无输出）；`git diff --name-only HEAD` 核对零契约 / 准则 / 门表改动（输出见 §9 与 `04-integration` 日志）。
4. 全部 Low / Info 落入报告：有——对照 `04-reviews/05-pre-review-r1.md`、`05-pre-review-r2.md`、`06-independent-scan-r1.md`、`07-blind-review.md`、`07-final-review-sol-r1.md`、`07-re-review-sol-r2..r5.md`、`07-cross-review-neon.md`；逐项登记见 §7。
5. A-NN 编号引用：无（本报告未定义或引用 A-NN）。

### 审查输入包摘要（含盲审隔离证明）

- 审查输入：各阶段以磁盘源码、`git diff HEAD` 原始差异、CONTRACTS 与停点裁定、原始证据字节与 `04-integration` 日志为输入，非摘要替代。
- 盲审隔离：盲审在 ⑦ 前独立派发，**未附审查清单**、未提供前序 ①⑤⑥ 结论，输入仅为最终实现 diff 与任务目标；盲审输出 1 Medium（归档批次错位）+「无其他 Low / Info」；闭合采用确定性闭环（不追加盲审轮）：删除旧批次、以 fix2 后的规范批次重跑归档、逐件 SHA-256 复核 157/157、双 shell 复算（`07-blind-review-closure.md`）。
- 独立交叉：Neon 输入包明确不含前序评审报告（`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/07-review/input-list-neon.md`），独立形成 `CROSS-REVIEW: FINDINGS`。

### 可证伪性（机械检查 + 变异检验）

- 正反例映射：`Test-P139Rig.ps1` 自带正例与逐轮负例（premise 篡改、绑定错配、journal 摘要失配、reconcile 计数篡改、派生 requestId 失配、可归属反例、越集、坏轮、null 根、数组根、键名大小写、字段类型、空 `reopen.state` 等）；Go 侧 `TestP139VerdictStateRules` / `TestP139MechanismDegradeFlushNotExecuted` / `TestP139ReopenPrecheckRejectsMissingPrebuild` 给出状态与降级臂反例。
- 回归守卫：降级臂（`slotFlushFn` 不执行实际 flush）到达 `slot-header-synced` 但机制令牌缺失 ⇒ C 不成立（`TestP139MechanismDegradeFlushNotExecuted`）；预建缺件 ⇒ 该轮无效且不补建（`TestP139ReopenPrecheckRejectsMissingPrebuild`）；盲审批次错位 ⇒ 逐件哈希不等（157/157 复核为闭合证据）。
- 变异 / 破坏检验：本片未对生产文件执行自动变异工具（环境无相应工具）；关键守卫由对抗性负例与独立审查复核（⑦ r1–r5、Neon、⑥ r1）；本机 `-race` 不可用（无 gcc/cgo），Windows `c6slot` 文件不入 Ubuntu Race 腿（§8 边界声明）。
- 可证伪边界：`p139native` 仅本机运行、不进 CI；断电恢复、跨平台与跨记录类不在前提 P；证据级 `proven` 不出本报告 §1 限定句式。

## 7 发现与处置

| 编号 | 严重度 | 来源 | 发现摘要 | 处置 |
|---|---|---|---|---|
| F-1 | Low | ③ | `Test-P139Rig.ps1` 负例未覆盖 4 类变异（premise / 绑定 / journal 摘要 / reconcile 计数） | 已整改（fix1 增加 4 个负例；双 shell 通过） |
| F-2 | Info | ③ | Go 侧 premise 校验缺 `buildTags` / `classes` / `stages` | 已整改（fix1 对齐 PS） |
| F-3 | Info | ③ | 退化输入下 Go / PS 分类细节差异（短头含 magic）；原「两者均 fail-closed corruption」表述不准确 | 已整改（fix1 统一长度下界判 false）；记录在案（Go 严格解码为准，PS `ConvertFrom-Json` 接受重复键） |
| F-4 | Info | ③ | F-4 专测断言缺口（magic / 总长、候选差异性、active store 二次发布、重开 closure 读回） | 已整改（③ fix1 补强，见 `03-verify-r1.md`） |
| R-1 | Low | ⑤ r1 | 5 个证据件编码不符（无 BOM + CRLF / JSON CRLF） | 已整改（归一为 `.md` BOM + LF、`.json` 无 BOM + LF；⑥ I-1 为后续新增 1 件，⑨ 复扫 CR=0；同类残余由 GLM-B3-D1 登记并已归一） |
| R-2 | Low | ⑤ r1 | 方案书要求载荷实测冻结入 premise；当时缺失且无 N=5 统计边界文字 | 已闭合（fix3 落 `launchIntentPayloadBytes` / `terminalIntentPayloadBytes` + SHA-256 入 premise，复算器校验；本报告 §1 写入 N=5 单侧统计边界） |
| R-3 | Low | ⑤ r1 | PS `ConvertFrom-Json` 接受重复键与 Go `Canonicalize` 严格拒绝的 parity 差异；`strict JSON` 措辞不准确 | 已整改（PS 头注释更正）；记录在案（Go 为严格权威） |
| R-4 | Low | ⑤ r1 | PS 未钉住派生 `requestId` 确定值 | 已整改（fix2 钉住 `request-<roundId 小写>` + 负例） |
| R-5 | Low | ⑤ r1 | verdict 缺 `disproven` 三态 | 已整改（fix2 Go / PS 同构三态 + 负例） |
| R-6 | Low | ⑤ r1 | pwsh 7.0–7.4 无 `-DateKind` 会 fail-closed 误拒 | 记录在案（脚本头登记支持矩阵 = PS 5.1 或 pwsh ≥7.5；当前环境 5.1 与 7.7.1 通过） |
| R-7 | Low | ⑤ r1 | 绑定负例未隔离（同时改 reopen） | 已整改（fix2 隔离负例 + 派生钉住负例） |
| R-8 | Info | ⑤ r1 | `Test-P139Rig` 双 shell 原始输出未归档 | 已闭合（`04-integration/rig-selftest-*-fix2/fix3/fix4/idefix.txt`；fix7 双 shell 89/89 读数见 `07-r5-closure.md`） |
| R-9 | Info | ⑤ r1 | `contracts-157.txt` 为用法错误伪日志 | 已整改（删除；引用 `contracts.txt` 的 4/4 与 `tools/contracts/contracts.test.js` 的 157 断言） |
| R-10 | Info | ⑤ r1 | MANIFEST / SHA256SUMS 为步骤 0 初步件 | 已闭合（已重建为定稿：`manifest entries=238 sha=238`；`MANIFEST.md` 标题「定稿，⑧b 重建」） |
| I-1 | Low | ⑥ r1 | 新回执件 CRLF | 已整改（`normalize-evidence.mjs` 归一为无 BOM + LF；全证据树复扫 CR=0） |
| I-2 | Info | ⑥ r1 | 归档来源口径歧义（旧批次与 fix2 批次；旧格式 verifier 日志） | 已闭合（以 fix6 批次为规范归档件；本报告 §5 口径） |
| BF-1 | Medium | 盲审 | 归档副本与最新批次不一致（批次错位） | 已闭合（删除旧批次、以 fix2 批次重跑归档、157/157 逐件 SHA-256 一致、双 shell 复算通过） |
| F-1 | High | ⑦ r1 | 区分力门没有同载荷对照（载荷随切点变动） | 已整改（fix3 按类固定载荷 632 / 2312 B + premise 冻结 + 同载荷对照；r2 确认闭合） |
| F-2 | Medium | ⑦ r1 | PS 跳过必需交叉核对（`null` 空值放行）+ 大小写不精确比较 | 已整改（fix3 拒绝 null / 空值、序数精确比较 + 负例；r2 确认闭合） |
| F-3 | Medium | ⑦ r1 | Go 可落盘与自身校验矛盾的 `proven` | 已整改（fix3 结构有效约束类级与顶层裁决 + 断链回归；r2 确认闭合） |
| F-4 | Medium | ⑦ r1 | 异常路径可留下 helper、kill 错误丢弃 | 已整改（fix3 回收与错误保留；fix4 早退归因与自退守卫；r3 确认闭合） |
| F-5 | Medium | ⑦ r1 | 重开核验可先补建、后记一致 | 已整改（fix3 先验集合与四槽、缺件即无效 + 测试；r2 确认闭合） |
| F-6 | Medium | ⑦ r1 | 降级臂不能区分「返回成功」与「确实 flush」 | 已整改（fix3 机制令牌仅在真实 `WriteAt` / `FlushFileBuffers` 成功后发出；降级臂 C 不成立；r2 确认闭合） |
| F-7 | Medium | ⑦ r1 | F-4 未执行真实终局发布链、碰撞环共用 store | 已整改（③ fix1 真实 `PublishTerminal` 端到端与重开无写幂等；③ fix2 独立 store 真槽碰撞：同载荷各 entries=8 / collisions=7、异载荷各轮 entries=6 / collisions=5；r3 确认闭合） |
| F-8 | Low | ⑦ r1 | 负例日志不能证明拒绝原因 | 已整改（fix3 关键负例断言具体诊断子树） |
| F-9 | Low | ⑦ r1 | 两份回执含 CR | 已整改（⑥ I-1 / ⑤ R-1 同批归一；⑨ 复扫全证据树 CR=0） |
| R2-1 | Medium | ⑦ r2 | PS 形状检查发生在数组解包之后 | 已整改（fix4 根形状前置校验 + 负例；r3 确认闭合） |
| R2-2 | Medium | ⑦ r2 | Go 结构门未校验落盘计划、坏轮计数分歧 | 已整改（fix4 逐项比对 `matrix/plan.json` + null 轮计数；r3 部分确认并转 R3-2） |
| R2-3 | Medium | ⑦ r2 | helper 自退可被误记为成功注入 | 已整改（fix4 入口启动自退守卫、仅父进程 kill 成功记 `killed=true`；r3 确认闭合） |
| R2-4 | Medium | ⑦ r2 | 碰撞环未断言真实槽发布碰撞 | 已整改（③ fix2 夹具断言真实 `fs.ErrExist` 碰撞计数；r3 确认闭合） |
| R3-1 | Medium | ⑦ r3 | 大小写错误的计划键可绕过 Go 结构门 | 已整改（fix5 精确键集；r4 裁决路径闭合、转 R4-2 覆盖全读取；fix6 闭合） |
| R3-2 | Medium | ⑦ r3 | 字段类型错误会让 Go 跳过同轮槽损坏 | 已整改（fix5 坏轮计数与原始槽损坏 Go / PS 对齐、corruption 优先 unresolved；r4 确认夹具通过、转 R4-1；fix6 闭合） |
| R4-1 | Medium | ⑦ r4 | 必填字段类型判定仍不一致（`headerPayloadLen` 为 null、`recordedAt`） | 已整改（fix6 严格类型解码与 null 拒绝 + 负例；r5 确认闭合） |
| R4-2 | Low | ⑦ r4 | Go 辅助读取未全部使用精确键集 | 已整改（fix6 marker / round 读取走精确键集；r5 确认闭合） |
| R5-1 | Medium | ⑦ r5 | PS 漏拒空的 `reopen.state` | 已闭合（用户裁定方案 A：fix7 空串拒绝 + 负例 + 双 shell 复算不回归 + 确定性自证；`07-r5-closure.md`） |
| N-1 | Medium | Neon | `TestC6LTActiveTerminalPublisherEndToEnd` 未调用真实 `AgentRunnerTerminalPublisher` | 已整改（③ fix1 真实 `PublishTerminal` 端到端 + 重开无写幂等；r2 确认闭合） |
| N-2 | Medium | Neon | 轨迹绑定只校验严格递增子序列，非连续前缀 | 已整改（fix3 连续前缀校验 + 负例；r2 确认闭合） |
| N-3 | Medium | Neon | premise 缺实测载荷尺寸（方案书 §B 要求） | 已整改（fix3 冻结 632 / 2312 B + SHA-256 并入 premise 与复算校验；r2 确认闭合） |
| N-4 | Low | Neon | 负对照未断言真实未提交载荷尾（`slotSize > 16`） | 已整改（fix3 按阶段固定槽体形状校验 + 负例） |
| N-5 | Low | Neon | 故障包路径 Go / PS 计分偏差与 `rounds/` 闭集 | 已整改（fix3 / fix4 对齐计数与闭集；r2 确认闭合） |
| N-6 | Low | Neon | `Invoke-P139Matrix.ps1` 环境变量恢复与 `-TestName` 校验 | 已整改（fix3 `try/finally` + 安全字符校验） |
| N-7 | Info | Neon | 卫生项（`exitCode` / 错误字段校验、BOM 容忍、reparse 检查、透传探测值） | 已整改（fix3 补齐 `exitCode != 0` 与空错误字段、reparse 源叶检查；其余记录在案） |
| IDE-1 | Info | 用户同轮请求 | IDE 告警（未使用 `$prebuildConsistent`、动词命名） | 已整改（移除未用赋值、`Convert-P139FirstHexChar` 命名、本地 gopls buildFlags；r4 / r5 确认无行为变更） |
| GLM-B2-1 | Medium | GLM 批次 2 | EN `sixstage` 围栏 1 词被译（`已闭合` → `Closed`），破坏逐字转录口径 | 已整改（EN 围栏第 13 个文本行修为 `已闭合的 R-1`，两侧围栏逐字节一致；GLM 批次 3 复核通过） |
| GLM-B3-D1 | Low | GLM 批次 3 | 4 件 receipt JSON 含 CRLF（`06-glm-batch1/2/3.json`、`08-docs-a.json`） | 已整改（`normalize-evidence.mjs` 归一为无 BOM + LF；不改 JSON 值） |
| GLM-B3-D2 | Low | GLM 批次 3 | 5 件 `05-gates` txt 含 CRLF（另 1 件被占用未读） | 已整改（同轮归一为 LF；实际归一 6 件 `05-gates` txt） |

- ⑦ 终态如实登记：Sol r5 结束于 `RE-REVIEW: FINDINGS`（Medium R5-1），**非 PASS**；由用户 2026-12-25 r5 停止点裁定方案 A + ② fix7 + 主控确定性自证闭合（第 5 例同类额度例外，并入 ADR-065，不得作先例）。
- P138 交接残余终态：F-4 **已闭合**（真实 `AgentRunnerTerminalPublisher.PublishTerminal` 端到端 + 独立 store 真槽碰撞：同载荷 L / T 各 entries=8 / collisions=7，异载荷各轮 entries=6 / collisions=5，`03-verify-fix2.md`）；L-1 **已闭合**（`c6RunCommitWindowReadRace` 回收顺序）；L-3 **未触碰**（H-1-A 未触发接线路径）；M-2 **维持**（schemaVersion `"1"`、7 字段、旧 prebuild-set 重开 fail-closed）。
- 已登记限制（非本片缺陷，按实登记）：PS `ConvertFrom-Json` 接受重复键（Go 严格解码为权威）；PowerShell 7.0–7.4 缺 `-DateKind` 会 fail-closed 误拒（支持矩阵 = PS 5.1 或 pwsh ≥7.5；当前环境 5.1 与 7.7.1 通过）；本机无 `-race`（Windows `c6slot` 文件不入 Ubuntu Race 腿）。

## 8 偏离 / 额度例外 / ⑨ 自检

1. 偏离与计数：R = 0、D = 0；无越界改动；临时件闭集 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（⑧c 清除）。
2. 额度例外（逐项登记，不得作先例，已并入 ADR-065）：
   - ⑦ Sol Max 1+4 用尽后，为收口 ⑦ r5 Medium R5-1 采方案 A 做最小整改与确定性复核（不追加第 6 读、不重跑固定批次），构成同类额度例外第 5 例（前四例 = OB-165 / OB-166 / ADR-063 / ADR-064）；§7.5 修订片挂账 +1。
   - ② 整改角色临时升级条款**未触发**（② 全程 `DeepSeek V4.1 Flash (deepseek)`）。
3. 停点 1 裁定登记的边界与口径（ADR-065）：H-1-A 仅取证、暂不接线；H-1-B 否决；H-1-C 转 P140 候选（未启动）。
4. IDE 告警清洁（用户同轮请求）：移除 `$prebuildConsistent` 未使用赋值；`Convert-P139FirstHexChar` 动词命名；本地 gitignored `.vscode/settings.json` gopls buildFlags 加入 `p139native`；无语义变更，r4 / r5 确认。
5. 已知边界（如实登记）：N=5 统计分辨率（§1）；载荷为槽路径实测（632 / 2312 B），与 P136 plain-link 字面差异（629 / 2300）不混用；注入 = `TerminateProcess`（页缓存保留），非断电；`launch-identity` / `terminal-closure` 未覆盖；本机 `-race` 不可用；`p139native` 不进 CI。
6. ⑧a 自查：见 §6（五条齐，无 A-NN 引用）。
7. ⑨ 自检：最终门禁日志 15 件落 `05-gates/`（gofmt / build / vet×4 均 exit 0 且空输出；`contracts` tests 4 / pass 4 / fail 0；`selftest` 849/849；default-all exit 0；c6slot-adapters 413.458s；p136native 8.706s；p139-state 10.207s）；双 shell 对 fix6 归档复算均 exit 0 / `VERDICT proven`，`Test-P139Rig` fix7 双 shell 89/89，PSScriptAnalyzer 两条规则 0 告警（`07-r5-closure.md`）；`normalize-evidence.mjs` 归一 10 件；`build-manifest.mjs` 重建 `MANIFEST.md` / `SHA256SUMS.txt`（`manifest entries=238 sha=238`）。

## 9 门禁结果

| 项 | 读数（时点） |
|---|---|
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4 基线）；SELFTEST 849/849；HEAD `5bd520c`（`00-step0/`） |
| gofmt（仓库） | exit 0，空输出（`05-gates/final-gofmt.txt`） |
| `go build ./...` | exit 0，空输出（`05-gates/final-build.txt`） |
| `go vet ./...` | exit 0，空输出（`05-gates/final-vet.txt`） |
| `GOOS=linux go vet ./...` | exit 0，空输出（`05-gates/final-vet-linux.txt`） |
| `go vet -tags "c6slot" ./...` | exit 0，空输出（`05-gates/final-vet-c6slot.txt`） |
| `go vet -tags "p139native c6slot" ./...` | exit 0，空输出（`05-gates/final-vet-p139native.txt`） |
| `go test -count=1 ./...`（默认构建） | exit 0（全仓 15 包 `ok`、0 FAIL；adapters 343.171s；`05-gates/final-test-default-all.txt`） |
| `go test -tags "c6slot" ./internal/adapters` | `ok github.com/larsonzh/prfrail/internal/adapters 413.458s`（`05-gates/final-test-c6slot-adapters.txt`） |
| `go test -tags "p136native c6slot" -run TestP136 ./internal/adapters`（P136 不回归） | `ok github.com/larsonzh/prfrail/internal/adapters 8.706s`（`05-gates/final-test-p136native.txt`） |
| P139 native 矩阵 / state / degrade / precheck | `ok github.com/larsonzh/prfrail/internal/adapters 10.207s`（`05-gates/final-test-p139-state.txt`） |
| npm contracts 4/4 + fixtures 157 断言 | `tests 4 / pass 4 / fail 0`（`05-gates/final-contracts.txt`） |
| `SELFTEST: PASS 849/849` | 末行 `SELFTEST: PASS 849/849`（`05-gates/selftest-final.txt`） |
| 三作用域 gate `TOTAL_FAIL=0` | tree / index：各 255 项、`TOTAL_FAIL=0`；ci：当前 HEAD 4 项基线段 `TOTAL_FAIL=0`（P139 变更的 ci 腿待提交后由 CI 复核）；日志 `05-gates/gate-final-{tree,index,ci}.txt` |
| 双语六形状 / numstat / G4b `unknown=[]` | six shapes all true；numstat 对称；G4b newCjk=627、`unknown=[]`（whitelist=65，fence-exempt=194）；G7-b、G8-a/b/d、G9 均 PASS |
| G8 manifest（MANIFEST ≡ SHA256SUMS ≡ 载荷集合） | 已重建（`manifest entries=238 sha=238`；证据树 240 项归档件 = 238 载荷 + 2 元数据） |
| ⑧a 时点预检（非 ⑨ 定稿；tree 作用域） | 已由 ⑨ 最终复跑关闭：tree 与 index 各 255 项、`TOTAL_FAIL=0`；ci 当前 HEAD 4 项基线段亦 `TOTAL_FAIL=0` |

## 10 ⑧c 收尾清洁

- ⑧c 实测（2026-12-25）：临时件闭集 = `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（含 `baseline-wt/` detached worktree、`fix6-matrix`、`fix6-evidence`、`04-integration/`、`05-gates/`、`07-review/` 与机械脚本）；已执行 `git worktree remove --force` + `git worktree prune`，随后精确删除本片 tmp 目录。
- ⑧c/⑩ 复读：`git worktree list` 仅主工作树；`Test-Path` 本片 tmp = False；tmp 顶层仅剩 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/`（一次性 PS 探针已按 ⑩ 收口删除；归档审查与 GLM 审计中的相应提示为历史记录，已随删除关闭）；确认无编辑器缓冲二次落盘残留；`sessbridge` 全程未触碰。

## 11 成本与计量

- 探针 0；R = 0、D = 0；环境：Windows 本机、无 VM、无网络代理、提升腿未代执行。
- 审查额度：① 1 次（V4 Pro 1+1，余 1）· ② 8 次（Flash 必派；初始 + fix1–fix7；**未升档**）· ③ 3 次（Flash；r1 + fix1 + fix2）· ⑤ 2 次（V4 Pro 1+1 用尽）· ⑥ 1 次（MAI，额度 ≤3）· 盲审 1 次（Codex 常规档，另计 +1）· ⑦ Sol 5 次（Max 深度档 1+4 用尽）· ⑦ Neon 1 次（Extra High 交叉）· ⑧ 2 次（⑧a 初稿 + ⑧b 定稿）· GLM 批次 1 / 2 / 3 均实派。
- 回执件：`06-dispatch-receipts/` 逐次落盘（27 件，含 `08-docs-b.json`；无 09 派单回执，⑨ 由主控执行）；GLM 批次 1 输出 `06-glm/batch1.md`（枚举与数字核对通过）、批次 2 `06-glm/batch2.md`（`MIRROR PASS WITH 1 FINDING`，已闭合）、批次 3 `06-glm/batch3.md`（`PASS WITH FINDINGS`，D-1 / D-2 已归一关闭）。
- 额度例外：⑦ 1+4 用尽后的方案 A 收口 = 第 5 例同类额度例外（ADR-065 已并入，不得作先例、§7.5 挂账 +1）。
- 提交授权：停于 ⑩ 报授权（2 commit + 2 push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；本片未执行 commit / push。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 2 commit + 2 push（主提交 + §11.2 回填）；主提交 push：`5bd520c..3f70aed main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `3f70aed`（提交信息 `feat: P139 L/T slot durability evidence (S2)`，暂存集 255 项）；§11.2 回填提交：`docs: P139 closeout backfill CI evidence (§11.2)` |
| CI run 号 | `51793973253`（head `3f70aed`，https://github.com/larsonzh/prfrail/actions/runs/51793973253） |
| CI 结论 | **success**：Go windows-latest / Go ubuntu-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿 `GATE REPORT scope=ci changed=255`、`TOTAL_FAIL=0`；两腿 `SELFTEST: PASS 849/849`；包级 `ok` 证据：windows `internal/adapters 128.127s` / `internal/console 57.734s`、ubuntu `internal/adapters 14.020s` / `internal/console 4.675s`；ubuntu **Race 腿** success（6 包 `ok`：adapters 104.225s / chain 2.040s / console 24.125s / gates 4.229s / guard 4.346s / tickets 5.420s；-race 机器复核通过）；windows Race 与 Contract fixtures 腿 skipped 属预期 |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: P139 closeout backfill CI evidence (§11.2)`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实）；台账 P139 段：不适用（本次授权仅报告 §12 槽回填，不含语义变更）；DEV_PLAN：不适用；ADR：不适用 |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 次数 | 结论摘要 |
|---|---|---|---|---|
| ① 证据方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 1 | 方案书完成 `01-proposal-r1.md`；回执 `06-dispatch-receipts/01-design.json`（2026-12-25T08:26:06+08:00） |
| ② 证据装置与实现 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 8（初始 + fix1–fix7） | 装置与四脚本 + L-1 收口 + 逐轮整改；未升档；回执 `06-dispatch-receipts/02-implement*.json` |
| ③ 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 3（r1 + fix1 + fix2） | r1 `TEST: PASS WITH FINDINGS` → `TEST: DONE`；fix1 F-4 断言补强；fix2 真槽碰撞夹持；回执 `03-verify*.json` |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 2（r1 / r2） | r1 `PRE-REVIEW: PASS WITH FIXES`；r2 `PRE-REVIEW: PASS WITH NOTES`；回执 `05-pre-review-r1.json` / `r2.json` |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS`（Low 1 / Info 1）；逐字转录见 §6；回执 `06-independent-scan-r1.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | 1 | `BLIND REVIEW: FINDINGS`（Medium 1，已确定性闭合）；回执 `07-blind-review.json` |
| ⑦ 主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | 5（r1–r5，1+4 用尽） | r1–r5 均 `FINDINGS`；r5 残留按用户裁定方案 A 闭合；回执 `07-final-review-sol-r1.json` / `07-re-review-sol-r2..r5.json` |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`（Medium 3 / Low 3 / Info 1，全部闭合或登记）；回执 `07-cross-review-neon.json` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 2（⑧a + ⑧b） | ⑧a 报告对初稿 + 台账 / DEV_PLAN 完成态同步（回执 `08-docs-a.json`）；⑧b 定稿回填（占位符 + artifacts 围栏 255 条；回执 `08-docs-b.json`） |
| GLM 批量辅助 | deep-reasoner | `GLM-5.3-Flash (glm)` | 3（批次 1 / 2 / 3） | 批次 1 枚举与数字核对 PASS；批次 2 `MIRROR PASS WITH 1 FINDING`；批次 3 `PASS WITH FINDINGS`；回执 `06-glm-batch1.json` / `06-glm-batch2.json` / `06-glm-batch3.json`；输出 `06-glm/batch{1,2,3}.md` |

> 本片停于 ⑩ 报授权（2 commit + 2 push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；派单表来源为 `06-dispatch-receipts/` 逐次回执；⑨ 由主控执行，无 09 派单回执。

## 14 明确未执行事项 / 先例禁用核对 / 下一步建议

- 明确未执行：resolver 接线（H-1-A）；生产 L/T 仍 `unproven`；提升腿（P135）未解除、未执行；断电恢复未覆盖；无 S-G1/S-G8 解锁、无门表改动；`p83_security_findings_test.go`（L-3）未触碰；P140 未启动；§7.5 修订片挂账维持；gitee 未推送；commit / push 未执行；CI 未触发。
- 先例禁用核对：本片引用的额度例外（ADR-063 / ADR-064 / 本次第 5 例，并入 ADR-065）均标注「不得作为先例」；② 升级条款未触发、未作先例；P136 冻结证据（R4 硬口径）未折抵 L/T 证据；ADR-065 登记内容与本片裁定一致（已核）。
- 下一步建议：用户同轮授权 commit / push（仅 origin SSH）后观察 CI 双腿与包级 `ok` 证据；Race 腿红 ⇒ 停报；v118 快照按 §13.3.2 于用户点名后生成；P140 候选（`S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`）待用户点名；§7.5 修订片另立。

## 15 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/p139-s2-lt-durability-slot-evidence.md	repo
docs/validation/p139-s2-lt-durability-slot-evidence_EN.md	repo
internal/adapters/agent_runner_native_p139_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go	repo
tools/p139-rig/Get-P139Verdict.ps1	repo
tools/p139-rig/Invoke-P139Matrix.ps1	repo
tools/p139-rig/New-P139Evidence.ps1	repo
tools/p139-rig/Test-P139Rig.ps1	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-briefing.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/baseline-summary.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling-r5.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/01-design-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix3.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix4.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix5.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix6.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-fix7.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/02-implement-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/03-verify-fix1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/03-verify-fix2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/03-verify-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-blind-review-closure.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-r5-closure.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-reviews/07-re-review-sol-r5.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/journal.jsonl	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/cut.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/plan.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/reconcile.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/run.log	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/matrix/verdict.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/premise.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-created-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-data-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-header-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/L-slot-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-created-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-data-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-synced-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-header-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-1/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-1/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-1/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-2/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-2/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-2/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-3/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-3/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-3/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-4/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-4/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-4/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-5/marker.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-5/round.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/rounds/T-slot-written-5/slot.bin	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-build.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-contracts.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-gofmt.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-c6slot-adapters.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-default-all.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-p136native.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-test-p139-state.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet-c6slot.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet-linux.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet-p139native.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/final-vet.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-gates/selftest-final.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement-fix7.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/03-verify-fix1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/03-verify-fix2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r4.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-re-review-sol-r5.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-glm/batch1.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-glm/batch2.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-glm/batch3.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/MANIFEST.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/SHA256SUMS.txt	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/freedom-list.md	repo
docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/input-list.md	repo
```
