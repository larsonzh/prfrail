# P134 ⑦ 终审输入包 r1（Sol Max 深度档 · 2026-12-21）

- 切片：`S2-DURABILITY-EVIDENCE-PRODUCTION`（P134）· 实现/验证类 · M 中高风险 · `[SLICE]` · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档。
- HEAD = `7d626bf`；当前索引暂存 26 路径（无未暂存/未跟踪；未 commit / 未 push）。
- 用户停点 1 裁定（2026-12-21）：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/02-stop1/02-stop1-ruling.md`（方案 X；关键决策 B 不启用 c6slot 至生产发布构建；锚点修正 `replayStorePublishStageHook` 为测试件钩子）。
- 批准方案：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/01-plan/01-proposal-r1.md`。
- 变更快照：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/06-r2.diff`（26 路径，240,242 字节）+ `06-r2.numstat.txt`。
- 契约与先例：`docs/CONTRACTS.md` B1/B2（约 :243-245）+ §7 附件 C（约 :310-322）；`docs/validation/t027-b3b-durability.md`（A7 形态五条件）；`docs/validation/s2-identity-observation-durability-protocol.md` §3.2。
- 执行自由度清单：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/freedom-list.md`（含行使记录）。
- 证据包（tmp，⑧a 归档）：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/`（`premise.json`、`rounds/r001..r050/`、`journal.jsonl`、`matrix/{plan,cut,reconcile,verdict}.json`、`verifier/`）。
- 本地验证：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-gates/`（gofmt 空；go build / go vet / GOOS=linux go vet / GOOS=linux go vet -tags c6slot exit 0；`go test -count=1 ./...` exit 0；`SELFTEST: PASS 849/849`；npm contracts 4/4（fixtureCount 157）；gate index `TOTAL_FAIL=0` changed=26（`gate-index-final-prefinal.txt`））。
- 各轮实现/复跑输出：`04-build/`、`04-build-fix1/`、`04-build-fix2/`、`04-build-fix3/`。

## 实现摘要
- 方案 X：`internal/adapters/agent_runner_replay_store_c6_evidence.go`（`//go:build windows && c6slot`）`init()` 填 1 条 `{Platform:"windows", Premise:"", RecordClass:RequestCompletion, InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}`；共享 `publicationDurabilityProductionEvidence` 默认空；`resolvePublicationDurability` 判定逻辑本体零改动。
- 激活绑定（⑥ r1 MEDIUM 修复）：c6slot 构建 store 初始 `publicationDurability=unproven`（`agent_runner_replay_store_initial_windows.go`；Unix/默认 Windows 行为不变）；`prebuildReplaySlots` 首次预建完成/重开核验通过后置 proven（`agent_runner_replay_store_c6_enable.go`）；未预建/预建失败 fail-closed、零写入。
- 反外推：launch / terminal / linux 恒 unproven。
- 真实耐久证据：C6 预建槽真进程 `Process.Kill()`（TerminateProcess；页缓存保留，非断电）；R/C × 5 阶段 × N=5 = 50 轮；允许集取附件 C 进程 kill 列（前 3 阶段未提交；`slot-header-written`/`slot-header-synced` 已提交）；决定格机制证据 = 完整 stage 轨迹；区分力门 = 负对照 20/20 丢失、正对照 10/10 存活；全局不变量 corruption=0 / orphanCompletion=0 / prebuildReopenOk=true / slotBytesUnchanged=true / stateInspectConsistent=true；journal 链 50 行；`verdict=proven`（仅前提 P 下，仅 R/C 类）。
- 复算器与装置：`tools/p134-rig/{Invoke-P134Matrix,Get-P134Verdict,New-P134Evidence,Test-P134Rig}.ps1`（PS5.1/pwsh7 双通过；`Get-P134Verdict` 独立从 rounds+journal+磁盘槽重算允许集/机制证据/区分力门/全局不变量/journal 链及 marker path/payload digest，exit 0；`Test-P134Rig` checks=17 failures=0）。

## 审查链与发现处置（全量清单）
| 环节 | 结论 | 发现与处置 |
|---|---|---|
| ③ 事实核对 r1 | `TEST: PASS WITH FINDINGS` | 7 Low（F-1 rig 负例、F-2 Go verifier pin、F-3 c6slot console 槽头检查、F-4 注释、F-5 verifier premise 字段、F-6 全量/-v 输出、F-7 Invoke -Out 祖先目录）；fix1 已处置（F-6 全量 go test 于 ④ 补齐，`-v` 判据原文 ⑨ 补） |
| ⑤ 预审 r1 | `PRE-REVIEW: PASS WITH FIXES` | 3 Low（console c6slot 预建槽存在断言、console 镜像硬编码、rig allowed-set 负例隔离）+ 4 Info；fix2 处置 |
| ⑤ 预审 r2 | `PRE-REVIEW: PASS` | 三项 Low 闭合；fix2 无回归 |
| ⑥ 扫描 r1 | `INDEPENDENT SCAN: FINDINGS` | 1 Medium（未 Prebuild 的 c6slot store 经构造 proven 放行普通路径）+ 2 Low（verifier marker path/payload 重算与负例；console launch-refusal 槽态断言）；fix3 处置 |
| ⑥ 扫描 r2 | `INDEPENDENT SCAN: PASS` | 无发现；Medium/Low 闭合 |
| 盲审（Codex 常规档，⑦ 前、不附清单） | `BLIND REVIEW: PASS WITH FIXES` | 1 Low（gate 快照 changed=23 vs 当前索引 26 的时点漂移）→ 已在最终暂存集重跑 gate：`changed=26`、`TOTAL_FAIL=0`（`04-gates/gate-index-final-prefinal.txt`）；报告将补快照时点说明 |
| 批量辅助 GLM | （按流程 3 次；见 06-glm/） | 待 ⑧a 前调用（计划：双语/台账/证据索引核对） |

## 范围与边界
- 零 CONTRACTS / 准则 v1.99 / 门表 `s1-exit` / schemas / fixtures(157) / `tools/gates/**` / README / SECURITY / P124–P133 报告与证据包 / sessbridge 改动；未在任何发布构建/工作流启用 c6slot；未 commit / 未 push；探针 0。
- 不宣称解锁（三前置 = 真 / 假 / 真；② 用户执行腿未完成）；门表零改动；`proven` 仅适用于前提 P 下 R/C 记录类（不覆盖 launch/terminal、断电、跨平台、长期）。

## 请终审
- 复核实现/证据/装置/测试与批准方案及 CONTRACTS 的符合性、是否存在未闭合 Medium+ 或新的功能/契约缺陷、审查链闭环是否完整。
- 输出格式：发现清单（`SEVERITY | file:line | 事实 | 最小修复`）+ 末行闭集结论行：`FINAL REVIEW: PASS` / `FINAL REVIEW: PASS WITH FIXES` / `FINAL REVIEW: FINDINGS` / `FINAL REVIEW: PARTIAL`。
- 只读，不改文件。
