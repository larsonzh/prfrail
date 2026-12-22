# P134 报告：S2-DURABILITY-EVIDENCE-PRODUCTION（耐久证据生产与解析器接线 · 实现/验证类 · 停于 ⑩ 请求提交授权）

- 切片：`S2-DURABILITY-EVIDENCE-PRODUCTION`（P134；来源 = v114 快照 §四/§六「主线耐久前片起跑点名」+ P132 停点裁定 b（另立独立协议 / 评估前片，不并入 A2）+ 用户 2026-12-21 点名）· 分级 [SLICE] · 实现/验证类 · 规模 M · 中高风险（真实机器状态 / 崩溃注入 / 生产解析器面）
- 日期：2026-12-21 至 2026-12-22 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `7d626bf` · 准则 v1.99（未升版）· SELFTEST 849/849 · 编辑前实测三作用域 `TOTAL_FAIL=0`（tree / index changed=0、ci changed=4）
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派（fix8 临时升 `DeepSeek V4 Pro (deepseek)`，ADR-061）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派 ≥1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1（必抽、另计 +1）· ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1+2（另经用户裁定各追加 1 次收窄复审 r4 / r5，OB-165 / OB-166；最后一次为 r5；fix8 后无再读）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（未派发，如实登记）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` 实派 · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` batch1 ×1 · 探针 0
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、〇.5 用户执行腿未完成
- 边界：零门表改动、零 CONTRACTS 改动、零准则条文改动（v1.99 不动；`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅记录态追加）、零 schemas / fixtures（157）改动、零 `tools/gates/**` 判据本体改动；不宣称解锁 S-G1/S-G8；不执行 commit / push（停于 ⑩ 请求「2 commit + 2 push」授权，仅 origin SSH、绝不 gitee）

> **全文口径总注**：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；未执行项一律 fail-closed 归因，不冒充通过；**⑦ r5 FINDINGS（2M+1L）经 fix8 闭合（② V4 Pro 整改（ADR-061）+ ③⑤ 复核、⑦ 未再读）；不宣称通过、不宣称解锁**。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现/验证类（耐久证据生产 + 生产解析器接线；零门表 / 契约 / 准则改动）；M 中高风险；`[SLICE]`；非试点、无顺延 |
| 实现落地 | 30 个代码 / 测试 / 脚本路径（新增 15 + 修改 15；含 `agent_runner_replay_store_c6_evidence.go`、`agent_runner_replay_store_c6_enable.go`、`agent_runner_replay_store_windows.go`、`publicationDurabilityProductionEvidence` 测试分档文件、`tools/p134-rig/` 4 脚本等）；默认构建 fail-closed；反 C6 外推 `launch` / `terminal` / `linux` 恒 `unproven` |
| 证据生产 | C6 预建槽真进程 kill 矩阵 50 轮（R/C × 5 阶段 × N=5），`verdict=proven`、负对照 20/20 丢失、正对照 10/10 存活、`counterexamples=0`；结论只在前提 P 下成立 |
| 解析器接线 | `publicationDurabilityProductionEvidence` 仅在 `windows && c6slot` 构建填充 1 条 `{windows,"",request-completion}` 证据；共享声明默认空；`resolvePublicationDurability` 判定逻辑本体零改动；默认构建 fail-closed |
| ③ 判定 | 机械可验 `PublicationDurabilityFor("windows","",RecordClassRequestCompletion)==proven`（仅 c6slot 构建）；② 生产仍 false；不宣称解锁（③ 真后三前置 = 真 / 假 / 真 ⇒ C1 仍拒非 current） |
| 停点 1 | 用户 2026-12-21 真实裁定：方案 X（证据集初始化放 `windows && c6slot` 构建标签文件，默认构建零行为变化）；关键决策 B：本片与当前生产构建不启用 c6slot；⑦ 锁定；a / b / c / d / e 五项裁定见 §2 |
| 审查链 | ① V4 Pro → ② fix1–fix8 → ③ r1–r3 → ⑤ r1–r4 → ⑥ MAI 2 读 → 盲审 1 → ⑦ Sol r1–r5（r4 / r5 为额度例外）+ Neon 交叉（未派发）；GLM batch1 ×1；fix8 后做 ③⑤ 复核、无 ⑦ 再读 |
| r5 与 fix8 闭合 | ⑦ r5 报 `FINAL REVIEW: FINDINGS`（r4 六项全 CLOSED；新增 2 MEDIUM + 1 LOW）；经 fix8 闭合（② V4 Pro 整改（ADR-061）+ ③⑤ 复核、⑦ 未再读）；不宣称通过、不宣称解锁 |
| fix8 后复核 | ③ `PASS WITH FINDINGS`（0 C/H/M，4 LOW 非阻断）；⑤ `PRE-REVIEW: PASS WITH NOTES`（0 C/H/M，1 LOW 非阻断）；两侧均不触发停报 |
| 未覆盖腿 | 〇.5 用户执行腿未完成（BYOK secret 腿、提升态 ACL / 准入证明腿、`Set-P133AdmissionState -Set`）；正式准入状态未安装；② 生产仍 false |
| 门表处置 | 门表零改动（`docs/validation/s1-exit{,_EN}.md` 只读引用、零改写）；不宣称任何门解锁、不自行判 S-G 门 |
| 收口 | 停于 ⑩ 请求「2 commit + 2 push」授权（主提交 + 准则 §11.2 docs-only 回填提交）；本片未执行提交或推送 |

## 2 停点 1 裁定转录

| 候选 | 裁定（用户 2026-12-21） |
|---|---|
| a 实现方案 | **方案 X**：证据集初始化放 `windows && c6slot` 构建标签文件，默认构建零行为变化、fail-closed；禁方案 Y；C6 预建槽真进程 kill 矩阵 50 轮 + 允许集逐轮复算 + 区分力门 + journal + PS 复算器；解析器仅填 1 条 `{windows, "", R-C}` 证据，`launch` / `terminal` / `linux` 反外推；③ 机械可验口径照方案 C 节；锚点修正：`replayStorePublishStageHook` 为测试件钩子；⑦ 锁定复核确认（Sol Max 深度档 M 1+2 + Neon 交叉 1 同环） |
| 关键决策 B | 本片与当前生产构建**不启用 c6slot**（生产二进制维持 fail-closed 现状、零行为变化）；「生产发布构建启用 c6slot」另立候选议题（层 3 括注；ADR-061 仅登记 ② 临时升 V4 Pro，不占该议题），A3 起跑前由用户另行裁定 |
| b 双语守恒 | 采纳：双语镜像 + G4b / G6-4 规避 + unknown 即停报 |
| c 文档同步 | 采纳：DEV_PLAN P1.9 追加 P134 条目；方案 X 与关键决策 B 记录于本报告与台账（ADR-061 按 2026-12-22 用户裁定用于 ② 临时升 V4 Pro；未另立 ADR）；门表零改动声明 |
| d 环境 | 确认：Windows 本机、默认无提升腿、探针 0、不开 VM / 代理；② 实现前先在本机预跑 `-tags c6slot` 现有测试面作环境自证 |
| e 试点与轮次 | 确认：非试点、无顺延；⑦ 锁定；降级臂默认不做；〇.5 用户腿未完成——主控仅登记进度、不代执行、不代裁 |
| 停报边界 | 任何裁定触及准则 v1.99 / CONTRACTS / schemas / fixtures 157 / `tools/gates/**` 字面 ⇒ 即时停报；本方案不构成门表更新或解锁声明 |

## 3 实现方案与落地

### 3.1 证据装置与解析器接线

- `internal/adapters/agent_runner_replay_store_c6_evidence.go`（`//go:build windows && c6slot`）：`init()` 填充 1 条 `{Platform:"windows", Premise:"", RecordClass:RequestCompletion, InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}` 证据；共享 `publicationDurabilityProductionEvidence` 默认空集；`resolvePublicationDurability` 判定逻辑本体零改动；`launch` / `terminal` / `linux` 无条目 ⇒ 恒 `unproven`。
- `internal/adapters/agent_runner_replay_store_c6_enable.go`：c6slot 构建 store 初始 `publicationDurability=unproven`（初始耐久 / 激活门 / 卷前提），仅在 `PrebuildReplaySlots` 首次预建完成或重开核验通过后置 `proven`；预建失败 / 未调用保持 `unproven` 并拒绝写入（零写入）。
- `internal/adapters/agent_runner_replay_store_windows.go`：`replayStoreC6SlotBuild` 运行时标志（c6slot init 置 true；默认构建 false）；默认构建与 Unix 行为不变。
- 机械可验：`PublicationDurabilityFor("windows","",RecordClassRequestCompletion)==proven` 仅 c6slot 构建成立；默认构建 fail-closed；`TestP134...` 双变体定向测试与 pin 测试钉住接线；`premise.json` 为前提下 P 的单一权威，证据源文件注释 / 常量 `p134EvidenceBundlePath` 由可追溯测试钉住。

### 3.2 fix1–fix6 整改与类级整扫

- fix1（③ r1 七 Low）：rig 负例隔离、Go 侧 verifier pin、c6slot console 槽头检查、注释、verifier premise 字段、Invoke `-Out` 祖先拒绝；全量测试于 ④ 补齐。
- fix2（⑤ r1 Low）→ ⑤ r2 `PRE-REVIEW: PASS`；fix3（⑥ r1 1 Medium + 2 Low：未预建 proven 绑定激活门）→ ⑥ r2 独立扫描结论 `PASS`。
- fix4（⑦ r1：1 Critical + 2 High + 3 Medium）、fix5（⑦ r2：1 Critical + 2 High + 3 Medium + 1 Low）逐项整改；⑥ r1 后追加「store 级 proven 绑定成功 PrebuildReplaySlots / slotsActive」激活门（仅 c6slot 构建；默认 Windows / Unix 行为不变）。
- fix6（⑦ r3 类级整扫）：类 A 删除 / 替换安全（C1/H1/M4）+ 类 B 复算真值（H2/M3）+ 类 C 路径判定（M1/M2）+ LOW 头注释；协调者后补：`Move-P134StagingIntoPlace` 有界重试（保持非覆盖）、IDE 告警清理（gopls 本地 tag 增 `p134native`、默认 / c6slot 测试双变体编译 + 运行时 skip、`replayStoreC6SlotBuild` 运行时标志合并初始耐久函数）、dead-code 清理。

### 3.3 fix7（方案 A′）

- `tools/p134-rig/New-P134Evidence.ps1` 删除 `-Replace` 与回滚重命名分支（含白名单函数与句柄重命名 / 删除 P/Invoke）→ 仅支持干净 `-Out`、任何预存在目标（含空目录）在创建 staging / 父目录前拒绝、发布仅非覆盖 `Directory.Move`、单写者纪律文档化；`Test-P134Rig.ps1` 新增静态 `archive-replace-surface-removed` 与反例。
- M1 默认构建 fail-closed 测试按 build tag 分文件（`windows && !c6slot` / `!windows || !c6slot`）并显式断言 `unproven`（禁以被测结果 `t.Skip`）；M2 独立 kernel32 卷探针（非固定 NTFS 显式 SKIP）；L1 verifier 原始输出按声明清单逐件校验（stdout / stderr / exit，exit 行 `rounds=` 按 `roundsPerCell` 校验）；L2 整数范围收紧 Int32、超宽整数结构化失败。

### 3.4 fix8（ADR-061）

- M1：归档入口检查 `$args` / `UnboundArguments` 拒绝任何开关参数（先于路径解析与文件系统操作）+ 静态 15 令牌零残留扫描 + 全新目标 `-Replace` / 未知开关反例（exit=1、目标未创建、源 journal 哈希不变、stderr 命中守卫消息）。
- M2：残留扫描改 `Get-P134RecursiveItems` 全树递归（不跟随 reparse point）+ 嵌套 staging 检出反例；L1：verifier stdout / exit 读取包 try/catch 给结构化摘要 + `FileShare.None` 双反例。

## 4 本地验证与机械读数

| 项 | 读数 |
|---|---|
| 格式 / 构建 / 静态检查 | `gofmt -l internal cmd` 空；`go build ./...` exit 0；`go vet ./...`（默认 / `-tags c6slot` / `-tags "p134native,c6slot"`）exit 0；`GOOS=linux go vet ./...`（默认 / `-tags c6slot`）exit 0（⑨ 最终读数 `05-gates/final/gofmt.txt`、`go-build.txt`、`go-vet-*.txt`；历史 `05-gates/fix6/40-gofmt-build-vet.txt`） |
| 定向测试双变体 | 默认 `TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` PASS；c6slot 8 项 `TestP134...` PASS；`p134native,c6slot` 2 项（`TestP134VerdictVerifierPin` / `TestP134WaitOutcomeClassification`）PASS（`05-gates/final/targeted-default-adapters.txt` / `targeted-c6slot-adapters.txt` / `targeted-native-adapters.txt`） |
| 双 shell `Test-P134Rig.ps1` | PS5.1 `checks=75 failures=0`、pwsh 7 `checks=75 failures=0`（`05-gates/fix8/10-rig-ps51.txt` / `11-rig-pwsh.txt` / `04-selftest-ps51.txt`；③ r3 独立复跑 `checks=75 failures=0 exit=0`） |
| 夹具首跑历史 | `04-build-fix7/01-rig-ps51.txt` 首次 3 失败为夹具 `rounds=` 与 `roundsPerCell` 误用，已修正（历史日志保留） |
| 矩阵 `05-evidence-fix8` | 50 轮：`verdict=proven`、`rounds=50`、`cells=10`、`roundsPerCell=5`、`allowedSetOk=true`、`decisionCellsMechanismOk=true`、`gateOk=true`、负 20/20、正 10/10、`corruption=0`、`orphan=0`、`prebuildReopenOk=true`、`slotBytesUnchanged=true`、`stateInspectConsistent=true`、`journalChainOk=true`、`counterexamples=0`（`05-gates/fix8/20-matrix-fix8.txt`） |
| 双 shell verdict | `21/22`（`05-evidence-fix8`）、`24/25`（归档后 `05-evidence`）均 `GET-P134-VERDICT: PASS` + `verdict=proven` |
| clean `-Out` 归档 | 显式重命名旧 `05-evidence` → `05-evidence-fix7-final`，`New-P134Evidence.ps1` 新建 `05-evidence`（309 项，无 `replacedIdentity`）；`05-gates/fix8/23-archive-fix8.txt` |
| 三作用域门禁 | ⑨ 最终暂存集（531 路径）：index / tree changed=531、ci changed=4，均 `TOTAL_FAIL=0`（`05-gates/final/gate-index.txt` / `gate-tree.txt` / `gate-ci.txt`；fix8 历史 `05-gates/fix8/30/31/32`） |
| SELFTEST / 契约 | `SELFTEST: PASS 849/849`（`05-gates/final/selftest.txt`）；`npm test` 4/4 pass / 0 fail，fixtureCount=157 断言（`05-gates/final/contracts-npm-test.txt`） |
| `git diff --cached --check` | 非证据路径 exit 0；全暂存集 exit 2，仅归档原始历史 diff / 日志中的行尾空白（69 个证据路径），未改任何代码 / 文档路径；如实保留未改写（`05-gates/final/git-diff-cached-check.txt` / `git-diff-cached-check-non-evidence.txt`；历史 fix6 读数 `05-gates/fix6/103-git-diff-cached-check.txt`） |
| 全量 Go 测试 | 默认 `go test -count=1 -timeout 30m ./...` exit 0（adapters 320.564s、console 37.298s，全包 ok；`05-gates/final/go-test-default.txt`）；c6slot 首轮 exit 1 仅 `internal/gates` 已知 DR-6 flake（非本片改动；`go-test-c6slot.txt`），隔离重跑 3/3 PASS（`gates-flake-rerun-1..3.txt`），c6slot 全量重跑 exit 0（adapters 291.876s、console 35.736s、internal/gates 8.542s；`go-test-c6slot-rerun.txt`） |
| 正式机器状态 / 用户腿 | 正式准入状态文件未安装；BYOK secret 腿、提升态 ACL / 准入证明腿未完成；② 生产仍 false |

## 5 门表零改动证明

| 文件 | SHA256 | 字节 | LF 计数 |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | 76 |

五件机械证据：① 本片 `artifacts` 清单不含两路径；② `git diff` 与 `git diff --cached` 对两路径输出为空；③ `git diff --name-only` 与 `git diff --numstat` 不含两路径；④ SHA256 / 字节 / LF 恒等于本表（固定基线复算）；⑤ 两路径列入 §10 边界零触清单并在 ⑨ 复读确认。

法则文本零改动声明：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅记录态追加（OB-165 / OB-166 各 1 条记录 + 同类额度例外挂账 P134 r4 / r5 各 1 条，每文件 +4 行）；v1.99 规则正文与版本号不变。

## 6 审查链记录

| 环节 | 角色 | 载体 / 模型 | 额度 | 结果 |
|---|---|---|---|---|
| ① 架构方案书 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: DONE`（实现方案书 + 停点 1 五候选） |
| 停点 1 裁定 | 用户 | — | — | 已裁定（2026-12-21，方案 X + 关键决策 B；§2） |
| ② 实现 | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)`（fix8 临时 `DeepSeek V4 Pro (deepseek)`，ADR-061） | 必派 | r1 + fix1–fix8（fix7 由协调者按方案 A′ 落地） |
| ③ 事实核对 r1 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 必派 ≥1 | 7 Low（F-1..F-7）；fix1 处置 |
| ③ 复验 r2（fix7） | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 必派 ≥1 | `TEST: DONE`（r4 六项全 CLOSED；3 LOW 非阻断） |
| ③ 复验 r3（fix8） | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 必派 ≥1 | `TEST: DONE`（结论 `PASS WITH FINDINGS`；0 C/H/M，4 LOW 非阻断；独立复跑 rig 75/75） |
| ⑤ 预审 r1 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH FIXES`（3 Low + 4 Info；fix2 处置） |
| ⑤ 预审 r2 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS`（3 Low 闭合、无回归） |
| ⑤ 预检 r3（fix7） | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS`（C1/H1 移除完整；HIGH none） |
| ⑤ 预检 r4（fix8） | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH NOTES`（M1/M2/L1 全 CLOSED；0 C/H/M，1 LOW 非阻断） |
| ⑥ 独立扫描 r1 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | 独立扫描结论 `FINDINGS`（1 Medium + 2 Low；fix3 处置） |
| ⑥ 独立扫描 r2 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3（2/3 用） | 独立扫描结论 `PASS`（Medium / Low 闭合） |
| 盲审 r1 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` 常规档 | 1（另计 +1） | `BLIND REVIEW: PASS WITH FIXES`（1 Low：gate 快照 changed=23 与 26 时点漂移 → 最终暂存集重跑） |
| ⑦ 终审 r1 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `FINAL REVIEW: FINDINGS`（1 Critical + 2 High + 3 Medium；fix4 整改） |
| ⑦ 复审 r2 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `FINAL REVIEW: FINDINGS`（1 Critical + 2 High + 3 Medium + 1 Low；fix5 整改） |
| ⑦ 复审 r3 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2（用尽） | `FINAL REVIEW: FINDINGS`（1 Critical + 2 High + 4 Medium + 1 Low；额度用尽停报；fix6 类级整扫） |
| ⑦ 复审 r4 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 用户裁定 +1（OB-165，新窗第 3 例） | `FINAL REVIEW: FINDINGS`（r3 C1/H1 NOT CLOSED 以 2 High 计 + 2 Medium + 2 Low；r3 其余 H2/M1–M4/LOW CLOSED；fix7 整改） |
| ⑦ 复审 r5 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 用户裁定 +1（OB-166，新窗第 4 例，最后一次） | `FINAL REVIEW: FINDINGS`（r4 C1/H1/M1/M2/L1/L2 全 CLOSED；新增 2 Medium + 1 Low；fix8 闭合） |
| ⑦ 交叉 Neon | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1（未派发） | 未派发（如实登记；本片可选交叉复审未调用） |
| GLM 批量辅助 batch1 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×1 | `GLM BATCH1: DONE`（fix6 diff + 残余清单；0 C/H/M；3 条残余 Low 非阻断） |
| ⑧ 文档 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 实派 | `DOCS: DONE`（报告对 + 证据包 + 台账 + DEV_PLAN；见 `04-reviews/09-documenter-input-final.md` 与派单回执） |

- r4 结论：r3 C1/H1 NOT CLOSED 以 2 HIGH 计 + 2 MEDIUM（M1/M2）+ 2 LOW（L1/L2）；r3 H2/M1–M4/LOW CLOSED。
- fix7 后 r5 结论：r4 C1/H1/M1/M2/L1/L2 全 CLOSED；新增 2 MEDIUM（M1 参数反例 / 静态符号；M2 残留扫描非递归）+ 1 LOW（读原始输出未捕获）。
- fix8 后复核：③ `PASS WITH FINDINGS`（0 C/H/M，4 LOW 非阻断）；⑤ `PRE-REVIEW: PASS WITH NOTES`（0 C/H/M，1 LOW 非阻断）；无 ⑦ 再读（用户裁定）。
- r1 / r2 / r3 历史：均为 `FINAL REVIEW: FINDINGS`（r1 1C + 2H + 3M；r2 1C + 2H + 3M + 1L；r3 1C + 2H + 4M + 1L；计数取自当时输入包原文）；均由后续 fix4 / fix5 / fix6 整改闭合。
- ⑥ 五段（Section A–E）原文未落盘到切片临时目录（`06-input-r1.md`、`06-input-r2.md` 与派单回执留存），本报告不逐字转录、不改写原文；结论行与发现处置见上表与 `04-reviews/findings-index.md`。
- ⑥ 跳过：⑤ / ⑥ / ⑦ 五段原文未落盘到切片临时目录（`06-input-r1.md`、`06-input-r2.md` 与派单回执留存），无法逐字转录；按 §7.2.1 以非空理由豁免转录，不改写原文。

## 7 残余、未覆盖与边界登记

| 编号 | 级别 | 位置 / 项 | 事实 | 处置 |
|---|---|---|---|---|
| R-1 | Low ×3（GLM batch1） | `tools/p134-rig/` | backup 清理非事务化；宽整数 `[int]` cast 诊断非结构化；范围外备注（marker 文件名约束、UNC canonical、不可达 catch） | 记录在案（不阻断；见 `04-reviews/08-glm-batch1-findings.md`） |
| R-2 | Medium ×2 + Low ×1（r5，已闭合） | `tools/p134-rig/` | r5 发现 M1 参数反例 / 静态符号、M2 残留扫描非递归、L1 原始输出读取未捕获 | 已闭合（fix8，ADR-061；③⑤ 复核、⑦ 未再读；不宣称通过） |
| R-3 | Low ×4（③ r3，非阻断） | `tools/p134-rig/` | 12 号 guard 日志缺 exit / created 字段；新反例仅在主 shell 执行；多余位置参数无反例；静态令牌扫描大小写敏感 | 记录在案（不阻断；见 `04-reviews/03-verify-r3-findings.md`） |
| R-4 | Low ×1（⑤ r4，非阻断） | `tools/p134-rig/Test-P134Rig.ps1` | `Get-P134RecursiveItems` 使用 `Get-ChildItem -ErrorAction SilentlyContinue`，不可读子树被静默排除在自检扫描外 | 记录在案（不阻断；见 `04-reviews/05-pre-review-r4-findings.md`） |
| R-5 | 已知限制 | `go test -race` | 本机无 gcc，未运行 race 测试；以并发回归测试 + 锁内复核覆盖该路径 | 记录在案（不冒充通过） |
| R-6 | 已知限制 | 原生 Go 测试 | 改动 tags `p134native && windows && c6slot` 不进默认 CI；linux 腿 vet 覆盖编译面 | 记录在案（A7 先例） |
| R-7 | UNCOVERED | 〇.5 用户执行腿 | BYOK secret 腿、提升态 ACL / 准入证明腿、`Set-P133AdmissionState -Set` 未完成；正式准入状态未安装 | 记录在案（② 生产仍 false；不宣称解锁） |
| R-8 | 前提边界 | 证据结论 | 仅代表前提 P（进程级 kill、非断电、单主机 Windows 24H2 / NTFS 本卷）；不外推 `launch` / `terminal` / 其它平台 / 文件系统 / 共享卷 / 提升态 / 长期保证 | 记录在案（不作跨平台或长期耐久声明） |
| R-9 | 义务挂账 | §7.5 修订片候选 | OB-165 / OB-166：v1.98 窗口第 3 / 第 4 例 ⇒ §7.5 修订片候选义务维持挂账 | 记录在案（A3 前或随治理片处理；本片不改 §7.5 本文字面；不得作先例） |

- 明确不宣称：⑦ 通过、⑦ 清零、⑥ 清零、S-G1/S-G8 解锁、② 生产为真、用户腿已覆盖。

## 8 计量与账目

| 项 | 读数 |
|---|---|
| 探针 | **0**（未做真实模型 / 网络调用；kill 矩阵本机执行，A7 先例） |
| 审查额度（实际） | ①⑤ `DeepSeek V4 Pro` 1+1 · ② Flash 必派（fix8 临时 V4 Pro，ADR-061）· ③ Flash r1–r3 · ⑤ V4 Pro r1–r4 · ⑥ MAI 2 读 · 盲审 Codex 常规 1（另计 +1）· ⑦ Sol Max r1–r3（用尽）+ r4（OB-165）+ r5（OB-166，最后一次）· Neon 未派发 · ⑧ Flash 实派 · GLM batch1 ×1 |
| 成本审计 | 按 OB-161 连带项，六字段派单回执件逐次落盘于 `06-dispatch-receipts/`（`{role, model, stage, startedAt, reason, retryOf}`） |
| ③ | 实派（G7-g 事实核对；r1–r3） |
| ② | 实派（生产代码 / 装置必派；r1 + fix1–fix8） |
| R / D | **R = 0、D = 3**（D-1 = v114 未暂存改动，已 restore，blob `57e32e38cd093020e6ae1f6799feaa2f226749dc`；D-2 = %TEMP% 诊断残留 4 项，已取证清理；D-3 = ⑧c 清理遗漏 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/freedom-list.md` 1 件，已删除；无越界 / 无冻结件改写） |
| 额度口径披露 | 含成 2026-12-22 ② 临时升 `DeepSeek V4 Pro (deepseek)`（ADR-061）仅 fix8；升级非降级、不占 Copilot 预算、不得作先例；fix8 后 ② 恢复白名单口径 |
| 环境 | Windows 本机、非提升、无 VM、无代理、无提升腿执行、无正式准入状态 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位不变） |
| 提交授权 | 停于 ⑩ 请求「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee；本片未执行） |

## 9 机械读数与门禁

| 项 | 读数 |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849`（`05-gates/final/selftest.txt`；步骤 0 与 fix8 `05-gates/fix8/33-selftest.txt` 一致） |
| 三作用域 | ⑨ 最终暂存集（531 路径）：tree changed=531 / index changed=531 / ci changed=4，均 `TOTAL_FAIL=0`（`05-gates/final/gate-index.txt` / `gate-tree.txt` / `gate-ci.txt`；fix8 历史 `05-gates/fix8/30/31/32`） |
| 全量测试 | 默认 `go test -count=1 -timeout 30m ./...` exit 0（adapters 320.564s、console 37.298s，全包 ok；`05-gates/final/go-test-default.txt`）；c6slot 首轮仅 `internal/gates` DR-6 已知 flake（`go-test-c6slot.txt`），隔离重跑 3/3 PASS（`gates-flake-rerun-1..3.txt`），c6slot 全量重跑 exit 0（adapters 291.876s、console 35.736s、internal/gates 8.542s；`go-test-c6slot-rerun.txt`） |
| G3(a) 双语对称 | 报告对、台账对、DEV_PLAN 对新增 / 删除行数对称（`05-gates/final/gate-*.txt` 复读终值）；本报告逐行镜像（行数 / `**` / 竖线 / 反引号数一致） |
| G4b | `unknown=[]`（改写规避、未扩白名单；`05-gates/final/gate-*.txt` 复读） |
| G7-a/b/c/d/e/f/g | ⑨ 在最终暂存变更集上复跑确认（artifacts 围栏 531 路径、派单表 ③ `prfrail-tester`、⑥ 跳过声明全部 PASS；`05-gates/final/gate-index.txt`） |
| G8-a / G8-b | 证据包 `MANIFEST.md` 与 `SHA256SUMS.txt` 同轮生成（491 项 / 489 载荷），⑨ 重建后自洽复算通过（`05-gates/final/gate-*.txt`） |
| 本地验证 | ⑨ 写入 `05-gates/final/local-validation.txt`（已落盘） |
| ⑧a 自查结果 | ⑨ 重建后证据包 491 项（489 载荷 + `MANIFEST.md` + `SHA256SUMS.txt`，含 `05-gates/final/` 25 件）；载荷 1,705,813 B；无 `.log` / `.tmp` / `.bak` 路径；编码扫描 0 违规 |

## 10 边界零触声明

- **零门表**：`docs/validation/s1-exit{,_EN}.md` 零改动；不宣称任何门解锁。
- **零准则条文改动**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅记录态追加（OB-165 / OB-166 + 挂账行，每文件 +4 行；v1.99 规则正文与版本号不动）。
- **零契约**：`docs/CONTRACTS{,_EN}.md` 零改动。
- **零 schema**：`schemas/` 与契约 fixtures（157）零改动；`tools/gates/**` 判据本体零改动。
- **零探针 / 零 VM / 零代理**；无提升腿执行；正式准入状态文件不存在；v114 未改（已 restore）。
- **冻结件零改动**：`docs/t027/CHECKLIST_v114{,_EN}.md` 及更早快照、P124–P133 报告对与证据包。
- **sessbridge 仓库零改动**（多根工作区另一根）；本片临时件范围闭集 = `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`（⑧c 按闭集清理）。

## 11 ⑧a 自查与例外登记

1. **成本表机械审计**：六字段派单回执件逐次落盘于 `06-dispatch-receipts/`（26 件，含 r4 / r5、fix8、③ r3、⑤ r4）。
2. **「已处置」`file:line`**：ADR-061 已由主控按用户 2026-12-22 裁定写入（② 临时升 V4 Pro 执行 fix8；不得作先例；ADR max 60→61），未另加 ADR-062；OB-165 / OB-166 结论行已回填于 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（记录态）。
3. **旧口径 grep**：⑨ 生成 `05-gates/final/old-phrasing-grep.txt`（终稿报告对与 P134 完成记录 0 命中）。
4. **每轮 Info / Low 落入报告**：`04-reviews/findings-index.md`（⑧a 生成）与 `04-reviews/review-chain-index.md`。
5. **先例禁用核对**：本片仅引用决策记录（ADR-044 / 045 / 049 / 051 / 052 / 053 / 054 / 055 / 057 / 058 / 059 / 060 / 061）作事实基线；r4 / r5 额度例外按 §1.7.4 五要素 + §7.8.5 五字段登记（OB-165 / OB-166），均明确「不得作先例」。
6. **r4 / r5 额度例外与 ADR-061**：r4 = v1.98 归零后新窗口第 3 例（达 §1.7.4 ⑤ 阈值 ⇒ 触发 §7.5 修订片义务）；r5 = 新窗口第 4 例（最后一次；义务维持挂账）；ADR-061 = ② 位临时升 `DeepSeek V4 Pro`（升级非降级、不占 Copilot 预算、不得作先例、仅 fix8 三项）。

## 12 异常与兜底记录

| 编号 | 项 | 事实 | 处置 / 证据 | 计入 D / R |
|---|---|---|---|---|
| — | ③ / ⑤ / ⑥ / 盲审 / ⑦ 各轮 | r1–r5 发现按 `findings-index.md` 修复或登记；r4 六项由 fix7 闭合；r5 三项由 fix8 闭合 | 各轮输入包与结论落盘于 `04-reviews/`；无新轮（fix8 后无 ⑦ 再读） | 0 |
| — | 全量测试首轮超时观察 | fix6 首轮默认全量测试因并发 rig 负载触发 adapters 包默认 10m 超时；隔离 30m 超时重跑 PASS（`05-gates/fix6/100-failed-default-full-contended-timeout.txt`、`107-readings-summary.md`） | 观察项（P133 同型）；未改代码 / 测试 | 0 |
| — | 归档 `-Replace` 瞬态 access denied | 工作区 watcher 导致 staging 目录移动瞬态 access denied | fix6 增加发布重试 helper；fix7 删除 `-Replace` 面（单写者纪律） | 0 |
| — | IDE 告警清理 | gopls 本地 tag、默认 / c6slot 测试双变体、运行时标志合并、dead-code 清理 | 见 §3.2；行为默认 / c6slot 不变，双变体测试与 rig 复跑通过 | 0 |
| — | r5 → fix8 闭合口径 | r5 报 2 Medium + 1 Low；用户裁定方案 C′+（不加 ⑦、② 临时升 V4 Pro） | fix8 三项闭合；③ `PASS WITH FINDINGS`、⑤ `PRE-REVIEW: PASS WITH NOTES`；⑦ 未再读 | 0 |
| — | c6slot 首轮全量测试 DR-6 已知 flake | `internal/gates` 的 `TestGuardExecutorCleansDescendantsAfterParentExit` 首轮全量 c6slot 运行红（`descendant identity was not observed`）；该测试为 DR-6 已登记 flake（2026-09-22 首见，非本片改动） | 隔离重跑 3/3 PASS；c6slot 全量重跑 exit 0（`05-gates/final/go-test-c6slot.txt` / `gates-flake-rerun-1..3.txt` / `go-test-c6slot-rerun.txt`） | 0（观察项，未计入 D / R） |
| — | 用户裁定转录 | 2026-12-21 停点 1 裁定；2026-12-21 停止态裁定（D-1、r4、fix6 类扫）；2026-12-22 方案 A′（r5、fix7）；2026-12-22 方案 C′+（fix8、ADR-061） | 转录与登记见 `08-ruling/02-stop-ruling-notes.md`、台账 P134 段（`docs/t027/REMAINING_SLICES{,_EN}.md`）与 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（OB-165 / OB-166） | 0 |
| D-1 | v114 未暂存改动 | 冻结快照 `docs/t027/CHECKLIST_v114.md` 存在未暂存改动且主控回执与实际不符（P132 v112 同型） | 已 `git restore` 恢复至 HEAD = `7d626bf`；blob `57e32e38cd093020e6ae1f6799feaa2f226749dc`；证据 5 件见 `08-ruling/` | **D = 1** |
| D-2 | %TEMP% 诊断残留 | 诊断探针曾向系统 `%TEMP%` 归档（4 项） | 已取证并清理；清理前后清单见 `05-gates/fix6/108` / `109`（P101 自愈档同型） | **D = 2**（含于本片 D = 3；D-3 见 R / D 汇总） |

## 13 提交与 CI（准则 §11.2 回填槽）

- 本片已推送仅 origin（SSH，绝不 gitee）；本片未对 gitee 做任何动作。
- 回填（2026-12-22）：主提交 `d24621b915f45de21553efccdc9226d91a19d399`（`docs: P134 S2-DURABILITY-EVIDENCE-PRODUCTION evidence and resolver wiring`）已推 origin（SSH，绝不 gitee）；CI run `50948091074` 双腿 `completed success`（Go ubuntu-latest / Go windows-latest）；Ubuntu Test 包级 `ok internal/adapters 15.806s`、`ok internal/console 6.871s`，Race `ok internal/adapters 104.615s`、`ok internal/console 25.336s`，Gates `SELFTEST: PASS 849/849`、`TOTAL_FAIL=0`；Windows Test 包级 `ok internal/adapters 156.697s`、`ok internal/console 79.126s`，Gates `SELFTEST: PASS 849/849`、`TOTAL_FAIL=0`；本次 §11.2 docs-only 回填提交仅改报告对 §13，其 CI 仅观察、不再新增提交。
- R / D 汇总：`R = 0`、`D = 3`（D-1 = v114、D-2 = %TEMP%、D-3 = ⑧c 清理遗漏 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/freedom-list.md` 1 件已删除；维持 §12 的 D-1 / D-2 登记行不变）。

## 14 变更清单（artifacts）

本片变更集（最终暂存 531 路径；⑧a 新增报告对、证据包、台账 P134 段与 DEV_PLAN P1.9 条目，⑨ 补入最终日志 `05-gates/final/`；最终以 `git diff --cached --name-only` 为准）：

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-briefing.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/step0-baseline.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-preimpl/c6slot-pretest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-get-verdict.ps5.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-get-verdict.pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-go-vet-c6slot-windows.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-gofmt.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-rerun-get-verdict.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-rerun-matrix.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-c6slot-adapters-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-c6slot-console-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-default-adapters-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-default-console-focused.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-rig.ps5.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/my-test-rig.pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r2-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r2-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r3-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/03-verify-r3-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-input-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-input-r2.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r3-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r3-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r4-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-pre-review-r4-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-r1.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-r2.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/06-input-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/06-input-r2.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/06-r2.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-blind-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r1.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r2.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r3.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r4.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-input-r5.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r2.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r3-review-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r3.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4-review-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r5-review-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r5.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r5.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-fix8.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-fix8.numstat.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-glm-batch1-findings.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/08-glm-batch1-input.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/09-documenter-input-final.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/findings-index.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/review-chain-index.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/journal.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/cut.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/plan.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/reconcile.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/matrix/verdict.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/premise.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/root/completions/completion.p134-r001.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/root/requests/request.p134-r001.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r001/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/root/completions/completion.p134-r002.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/root/requests/request.p134-r002.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r002/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/root/completions/completion.p134-r003.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/root/requests/request.p134-r003.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r003/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/root/completions/completion.p134-r004.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/root/requests/request.p134-r004.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r004/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/root/completions/completion.p134-r005.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/root/requests/request.p134-r005.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r005/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/root/completions/completion.p134-r006.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/root/requests/request.p134-r006.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r006/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/root/completions/completion.p134-r007.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/root/requests/request.p134-r007.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r007/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/root/completions/completion.p134-r008.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/root/requests/request.p134-r008.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r008/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/root/completions/completion.p134-r009.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/root/requests/request.p134-r009.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r009/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/root/completions/completion.p134-r010.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/root/requests/request.p134-r010.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r010/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/root/completions/completion.p134-r011.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/root/requests/request.p134-r011.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r011/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/root/completions/completion.p134-r012.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/root/requests/request.p134-r012.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r012/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/root/completions/completion.p134-r013.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/root/requests/request.p134-r013.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r013/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/root/completions/completion.p134-r014.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/root/requests/request.p134-r014.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r014/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/root/completions/completion.p134-r015.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/root/requests/request.p134-r015.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r015/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/root/completions/completion.p134-r016.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/root/requests/request.p134-r016.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r016/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/root/completions/completion.p134-r017.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/root/requests/request.p134-r017.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r017/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/root/completions/completion.p134-r018.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/root/requests/request.p134-r018.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r018/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/root/completions/completion.p134-r019.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/root/requests/request.p134-r019.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r019/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/root/completions/completion.p134-r020.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/root/requests/request.p134-r020.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r020/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/root/completions/completion.p134-r021.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/root/requests/request.p134-r021.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r021/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/root/completions/completion.p134-r022.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/root/requests/request.p134-r022.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r022/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/root/completions/completion.p134-r023.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/root/requests/request.p134-r023.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r023/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/root/completions/completion.p134-r024.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/root/requests/request.p134-r024.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r024/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/root/completions/completion.p134-r025.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/root/requests/request.p134-r025.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r025/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/root/completions/completion.p134-r026.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/root/requests/request.p134-r026.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r026/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/root/completions/completion.p134-r027.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/root/requests/request.p134-r027.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r027/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/root/completions/completion.p134-r028.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/root/requests/request.p134-r028.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r028/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/root/completions/completion.p134-r029.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/root/requests/request.p134-r029.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r029/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/root/completions/completion.p134-r030.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/root/requests/request.p134-r030.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r030/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/root/completions/completion.p134-r031.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/root/requests/request.p134-r031.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r031/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/root/completions/completion.p134-r032.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/root/requests/request.p134-r032.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r032/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/root/completions/completion.p134-r033.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/root/requests/request.p134-r033.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r033/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/root/completions/completion.p134-r034.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/root/requests/request.p134-r034.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r034/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/root/completions/completion.p134-r035.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/root/requests/request.p134-r035.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r035/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/root/completions/completion.p134-r036.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/root/requests/request.p134-r036.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r036/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/root/completions/completion.p134-r037.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/root/requests/request.p134-r037.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r037/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/root/completions/completion.p134-r038.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/root/requests/request.p134-r038.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r038/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/root/completions/completion.p134-r039.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/root/requests/request.p134-r039.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r039/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/root/completions/completion.p134-r040.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/root/requests/request.p134-r040.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r040/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/root/completions/completion.p134-r041.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/root/requests/request.p134-r041.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r041/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/root/completions/completion.p134-r042.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/root/requests/request.p134-r042.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r042/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/root/completions/completion.p134-r043.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/root/requests/request.p134-r043.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r043/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/root/completions/completion.p134-r044.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/root/requests/request.p134-r044.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r044/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/root/completions/completion.p134-r045.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/root/requests/request.p134-r045.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r045/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/root/completions/completion.p134-r046.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/root/requests/request.p134-r046.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r046/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/root/completions/completion.p134-r047.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/root/requests/request.p134-r047.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r047/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/root/completions/completion.p134-r048.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/root/requests/request.p134-r048.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r048/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/root/completions/completion.p134-r049.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/root/requests/request.p134-r049.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r049/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/helper-output.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/marker.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/root/completions/completion.p134-r050.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/root/prebuild-set.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/root/requests/request.p134-r050.jsonl	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/rounds/r050/round.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/verifier/invoke-matrix.exit.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/verifier/invoke-matrix.stderr.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/verifier/invoke-matrix.stdout.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gates-flake-rerun-1.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gates-flake-rerun-2.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gates-flake-rerun-3.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/git-diff-cached-check-non-evidence.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/git-diff-cached-check.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-build.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-test-c6slot-rerun.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-test-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-test-default.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-default.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-linux-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-linux-default.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/go-vet-p134native-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/gofmt.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/local-validation.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/old-phrasing-grep.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/targeted-c6slot-adapters.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/targeted-default-adapters.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/final/targeted-native-adapters.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/100-console-default-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/100-failed-default-full-contended-timeout.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/100-test-default-adapters-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/101-console-c6slot-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/101-test-c6slot-adapters-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/102-contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/103-git-diff-cached-check.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/104-pin-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/107-readings-summary.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/108-system-temp-leftovers-before-cleanup.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/109-system-temp-leftovers-after-cleanup.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/40-gofmt-build-vet.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/41-tagged-vet-and-pin.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/80-matrix-rerun-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/81-verdict-fix6b-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/82-verdict-fix6b-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/98-rig-final-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix6/99-rig-final-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/01-rig-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/02-rig-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/03-rig-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/10-matrix-fix7.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/11-verdict-fix7-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/12-verdict-fix7-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/13-archive-fix7.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/14-verdict-archive-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/15-verdict-archive-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/20-gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/21-gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/22-gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/23-selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix7/24-contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/01-parse-bom-lf.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/02-tokens.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/03-guard-quick.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/04-selftest-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/10-rig-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/11-rig-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/12-guard-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/20-matrix-fix8.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/21-verdict-fix8-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/22-verdict-fix8-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/23-archive-fix8.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/24-verdict-archive-ps51.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/25-verdict-archive-pwsh.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/30-gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/31-gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/32-gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/33-selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/fix8/34-contracts-npm-test.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/09-r4-final-gate-index.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/10-selftest-final.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/11-r4-final-gate-tree.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/12-r4-final-gate-ci.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-build.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-test-all.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-vet-linux-c6slot.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-vet-linux.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/go-vet.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/gofmt.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/npm-contracts.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-gates/gates/selftest.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-fix8.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/02-implement-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/03-verify-r3.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r3.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/05-pre-review-r4.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r1-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r2-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r3-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r4-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/07-final-review-r5-sol.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/08-documenter.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/06-dispatch-receipts/08-glm-batch1.json	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/00-v114-status-before-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/00-v114-violation-before-restore.diff	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-blob-after-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-diff-after-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-status-after-restore.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/02-stop-ruling-notes.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/MANIFEST.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/SHA256SUMS.txt	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/freedom-list.md	repo
docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/input-list.md	repo
docs/validation/p134-s2-durability-evidence-production.md	repo
docs/validation/p134-s2-durability-evidence-production_EN.md	repo
internal/adapters/agent_runner_native_p134_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_default_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_windows_test.go	repo
internal/adapters/agent_runner_replay_root_test.go	repo
internal/adapters/agent_runner_replay_store.go	repo
internal/adapters/agent_runner_replay_store_a7_test.go	repo
internal/adapters/agent_runner_replay_store_c6_enable.go	repo
internal/adapters/agent_runner_replay_store_c6_evidence.go	repo
internal/adapters/agent_runner_replay_store_c6_noop_test.go	repo
internal/adapters/agent_runner_replay_store_c6_windows_test.go	repo
internal/adapters/agent_runner_replay_store_test.go	repo
internal/adapters/agent_runner_replay_store_unix.go	repo
internal/adapters/agent_runner_replay_store_windows.go	repo
internal/adapters/p134_volume_premise_other.go	repo
internal/adapters/p134_volume_premise_windows.go	repo
internal/adapters/p134_volume_premise_windows_test.go	repo
internal/console/agent_runner_admission_state_windows_test.go	repo
internal/console/agent_runner_identity_selection.go	repo
internal/console/agent_runner_identity_selection_root_c6slot_windows_test.go	repo
internal/console/agent_runner_identity_selection_root_default_windows_test.go	repo
internal/console/agent_runner_identity_selection_test.go	repo
internal/console/agent_runner_p134_durability_common_test.go	repo
internal/console/agent_runner_p134_durability_default_test.go	repo
internal/console/runtime_agent.go	repo
internal/console/runtime_agent_e2e_test.go	repo
tools/p134-rig/Get-P134Verdict.ps1	repo
tools/p134-rig/Invoke-P134Matrix.ps1	repo
tools/p134-rig/New-P134Evidence.ps1	repo
tools/p134-rig/Test-P134Rig.ps1	repo
```

## 15 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 实现方案书 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `DESIGN: DONE` | 见 `06-dispatch-receipts/01-proposal-r1.json` |
| ② 实现 r1 + fix1–fix8 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)`（fix8 临时 `DeepSeek V4 Pro (deepseek)`，ADR-061） | `IMPLEMENT: DONE` | 见 `06-dispatch-receipts/02-implement-*.json` |
| ③ 事实核对 r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS`（7 Low） | 见 `06-dispatch-receipts/03-verify-r1.json` |
| ③ 复验 r2（fix7） | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | 见 `06-dispatch-receipts/03-verify-r2.json` |
| ③ 复验 r3（fix8） | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE`（`PASS WITH FINDINGS`） | 见 `06-dispatch-receipts/03-verify-r3.json` |
| ⑤ 预审 r1–r4 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` / `PRE-REVIEW: PASS` / `PRE-REVIEW: PASS` / `PRE-REVIEW: PASS WITH NOTES` | 见 `06-dispatch-receipts/05-pre-review-r1..r4.json` |
| ⑥ 独立扫描 r1–r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | 结论 `FINDINGS` / 结论 `PASS` | 见 `06-dispatch-receipts/06-independent-scan-r1/r2.json` |
| 盲审 r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: PASS WITH FIXES` | 见 `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 终审 / 复审 r1–r5 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS`（r1–r5 均 FINDINGS；r4 / r5 为额度例外） | 见 `06-dispatch-receipts/07-final-review-r1..r5-sol.json` |
| ⑦ 交叉 Neon | — | `Gemini 4 Neon (copilot)` Extra High | 未派发 | 无回执（如实登记） |
| GLM 批量辅助 batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM BATCH1: DONE` | 见 `06-dispatch-receipts/08-glm-batch1.json` |
| ⑧ 文档 ⑧a | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: DONE` | 见 `06-dispatch-receipts/08-documenter.json` |
