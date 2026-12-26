# P142 GLM batch1 · 判定式逐因子 / 门表 / 台账事实核对

- 角色：GLM batch1 协助者（deep-reasoner，只读）。全程仅 read/search + 只读 git 查询（rev-parse / diff --name-only / diff --cached --numstat）；未改任何文件、未 commit；未读 ⑤/⑥/盲审/⑦ 报告（保持独立）。
- 核对基准：① `01-plan/01-proposal-r1.md`、③ `03-verify/03-fact-check-report.md`、裁定转录引用与磁盘证据原件；行号锚为定位提示、以磁盘原文为准。

## 逐项核对表

| # | 核对项 | 结论 | 依据（亲自读到的行号与原文） |
|---|---|---|---|
| 1 | 判定式原文引用（P114 §4） | PASS | `P114-S2-STARTUP-RULING/01-arch/01-arch-design.md` §4 落于 `:62-:70`：`:64` `S-G8-unlockable := P1 ∧ P2 ∧ P3`；`:65-:67` P1（guard 身份派生 + 观测切换 + 装配真实使用）/ P2（0 rights + nil、Step 6b、真实 dispatch、S1 对照件摘要 `sha256:3bc7b850…`）/ P3（七项口径）定义；`:68` 正向证据路径「…进入可重评面（重评结论另行裁定；本断言**不宣称已解锁**）」。① §2/§16 与 ③ §1/§2 的引用与原文一致 |
| 2 | 推翻条件④口径（只按「Step 6b 通过且 ② R-1 不可执行」成立） | PASS | P114 `:70` 原文第四项「Step 6b 通过但七项口径任一不可执行。任一成立 ⇒ 断言推翻、S-G8 维持 blocked」；③ §4 表明写命中依据 = anchor 落盘（`identityWriteProof` 非空、shape=creation）+ ② R-1 不可执行，「其余项（③④⑤⑥⑦）只归 P3、不作为④的依据」；① §4 同口径；`05-input-package.md:84` 审查重点同句。引用无走样 |
| 3 | 守恒反例保持 P114 原文口径 | PASS | P114 `:69` 原文「给受管主体授予任一 mutation right ⇒ REFUSED、零 dispatch」；③ §4 以该原文为判据来源，并按 ⑦ H-1 更正如实标注「口径重写 / 零 dispatch 子句已失效」，且明写本片 P135 为 dedicated 正向派发、非 mutation right 获授后的派发、同条件负例未新增（探针 0）——未把正向派发冒充原负例，语义与任务给定口径一致 |
| 4 | P1 三锚：旗标解析 | PASS | `cli.go:350` `agentIdentityFlag := set.String("agent-identity", …)`；`:364-:376` `set.Visit` 区分缺省/显式 + `parseAgentRunnerIdentityFlag`；`:421` `agentIdentity: agentIdentity` 注入 `agentRunnerRunInputs`；`:436` 无 executable/supervised 步骤时拒绝非 current 选择；`:535` 解析函数定义（闭集 `restricted` / `dedicated:<account>`，拒空账户、拒 `\@`） |
| 5 | P1 三锚：装配流向与测试 | PASS | `cli.go:664` `executeAgentRunnerRun` 定义；`:806` `Identity: inputs.agentIdentity`；`runtime_agent.go:220` `agentRunnerValidateIdentitySelectionForRoot(options.AgentCLI.Identity, …)`；`cli_agent_identity_test.go:259` `TestCLIAgentIdentityReachesAgentRunnerAssembly`（旗标到达装配 C1 门、拒绝时无 run state） |
| 6 | P1 三锚：anchor 字段 | PASS | `03-p135-elevated/run-root/policy-anchor.json` 实读：`"identityWiring":"dedicated"`；`"identityWriteProof":"sha256:2070d618cb8b73abc340eecefdb7d37bcb97b04c7cc90d07cf577abe187eb6ce"`；`"managedWriteProof"` 非空；`"managedWriteProofShape":"creation"` |
| 7 | P1 三锚：转录 argv | PASS | `03-transcript-20261226.txt` §9 起 `:430`、C2 程序行 `:434`；`:447-:449` argv 含 `--available-tools *`、`--deny-tool *`、`--deny-url https://*`、`--deny-url http://*`；`:453` `--agent-identity dedicated:pfrail-agent`；`:458` 终局 error 逐字 = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)` |
| 8 | P2：spawn 与终态 | PASS | `managed-process.identity.json` = `{"pid":3060,"startToken":"01dd95348223a6fc"}`；`state-events.jsonl` 逐条读完：序列 8 = step `PENDING→RUNNING`（12:27:44.364Z）、序列 9 = step `RUNNING→FAILED`（12:27:44.880Z）、序列 10 = task `STEPS_RUNNING→FAILED`、序列 11 = chain `RUNNING→FAILED`；无 `COMPLETED`、无 postflight |
| 9 | P2：真实 dispatch 三事件面 | PASS | `inputs/probe-permit6.marker` `"state":"claimed"`、`claimedAt 2026-12-26T12:27:44.2401589Z`；`runs/stub.pid` = `3060`（非空）、`stub-child.pid` 空、`usage.json` = `{"calls":2,"tokens":123,"durationMs":5}`；`launches/` 无 identity、`terminals/` 无 closure 与终局串一致；① §2「部分」与 ③ §2「部分」判定成立 |
| 10 | P2：S1 对照件子面 | PASS | ① §2 与 ③ §2 均记「不成立/未满足」（探针 0、沿用 P124 裁定 b 口径、跨实例逐字节恒等结构性不可行如实标注），无美化 |
| 11 | P3：⑤ 计量 | PASS | `cost-ledger.json` summary = `settledAmountMicros:0` / `unknownReservedAmountMicros:1000` / `settledCalls:0` / `settledTokens:0`；entries 仅 `allocation` 与 `reservation` ⇒ 无结算条目；「部分（不判通过）」成立 |
| 12 | ⑥ 统一裁定：门在真实执行路径 | PASS | `runtime_agent.go:212` `ExecuteAgentRunnerRun`；`:220` 身份选择门；`:276` `agentRunnerValidateEnforcementArgv(...)` 调用（Step 1、permit 认领之前）；`:2005` 函数定义；verified 方向要求（`:2019-:2020` tool 双旗标、`:2025-:2026` network 每族一条 `--deny-url`）与未 verified 反向拒（`:2028-:2032`）与 ③ 逻辑描述一致 |
| 13 | ⑥ 统一裁定：记录源为 gen 离线声明 | PASS | `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go:50` `doDigest`、`:73-:75` `finding`；`:225` `Evidence: []string{doDigest("capability-evidence", "declared")}`；`:239` `EnforcementConfigHash: doDigest("enforcement-config", "declared")`；`:242-:243` `finding("tool-control")` / `finding("network-control")`；`:245` `Evidence: doDigest("enforcement-evidence", "declared")`；`:254` / `:259` availability 同为 declared ⇒ 「⑥ = 部分、不判通过、P3 = 假不变」裁定与磁盘一致 |
| 14 | 门表 CN | PASS | `s1-exit.md` 无独立 S-G8 行；`S-G8|S-G1|解锁` 仅命中 `:52`（门表「核心任务链与 fail-close 场景」状态 `BLOCKED`，内含「其余门（S-G2~S-G6、S-G8）仍待……不得声称 S1 Exit 整体通过」）与 `:62`（不引入 `S-G1`…`S-G8` 编号、不映射行名）；无任何解锁表述 |
| 15 | 门表 EN | PASS | `s1-exit_EN.md` 同仅 `:52`（`BLOCKED` + "the remaining gates (S-G2~S-G6, S-G8) are still pending" + "S1 Exit as a whole is not claimed to pass"）与 `:62`（不映射行名） |
| 16 | 无解锁语句扩散 | PASS | `03-fact-check-report.md` 与 `04-reviews/05-input-package.md` 中「解锁」全部为否定式（不宣称解锁 / 无解锁表述 / 维持 blocked）；台账 P142 段（CN `:3682-:3706` / EN `:3669-:3693`）同样（目标行「本片不宣称解锁、不解锁门表」、停点 1 行「S-G8 维持 blocked、不宣称解锁」） |
| 17 | 台账 CN 起跑登记 | PASS | `REMAINING_SLICES.md:3704`（`:3705` 空行）：HEAD = origin/main = `b660943`；porcelain 0；准则 v1.99；SELFTEST 849/849；滚动窗口 v117=279 / v118=303 / v119=327（no-tail）；ADR 67 / OB 166 / DR 23 / 顺延 33；P141 报告对 no-tail = 470 / P140 = 316；c6slot 证据条目 3（request-completion + launch-intent + terminal-intent） |
| 18 | 台账 EN 起跑登记 | PASS | `REMAINING_SLICES_EN.md:3691`（`:3692` 空行）同值对称 |
| 19 | 台账停点 1 裁定行 | PASS | CN `:3706` / EN `:3693`：判定式 false（P1 = 真 / P2 = 假 / P3 = 假）、推翻条件④首命中 ⇒ 断言推翻、S-G8 维持 blocked、不宣称解锁；登记落点 = 案 B（INSTALLATION §1.2、numstat 各 `+3/-0`、CONTRACTS 零改动）；P122 闭环 = OB-167；③ 复核统一口径；CN/EN 文本对称 |
| 20 | ADR-068 双语对 | PASS | `ADR_REGISTER.md:79`（紧接 `:78` ADR-067）/ `ADR_REGISTER_EN.md:80`（紧接 `:79`）；含口径修正注记（M 档行字面 1+2、不构成额度例外、不按 OB-37 降档登记、历次同类片 1+3/1+4、不得作先例） |
| 21 | OB-167 双语对 | PASS | `DELIVERY_DIRECTIVE.md:1319`（紧接 `:1318` OB-166）/ `DELIVERY_DIRECTIVE_EN.md:1319`（紧接 `:1318`）；实测兑现范围仅 `SeAssignPrimaryTokenPrivilege`、其余特权未实测明写 |
| 22 | INSTALLATION §1.2 双语对 | PASS | CN `:58` 标题 / `:59` 空行 / `:60` 段落 / `:61` 直连 `## 2.`；EN `:58-:60` 同构、`:61` 直连 `## 2.`；段落文字与 ① §7.2 草案逐字一致；「其余特权未实测、不在此声明 / not measured and are not asserted here」在位 |
| 23 | 准则版本 | PASS | `DELIVERY_DIRECTIVE.md:3` 与 `DELIVERY_DIRECTIVE_EN.md:3` 均 v1.99（2026-12-19） |
| 24 | c6slot 证据源码核实 | PASS | `internal/adapters/agent_runner_replay_store_c6_evidence.go:14-:19` premise P = request-completion（R/C 槽，P134）+ launch-intent（L 槽，P139）+ terminal-intent（T 槽，P139）；`:57-:58` / `:62` launch-identity 与 terminal-closure 不在覆盖内；`:18-:19` 不联动 |
| 25 | 硬边界零改动（机械核对） | PASS | `git rev-parse HEAD` = `b660943e4e19e48782f31918b234ff02da76feb3`（与台账 `b660943` 一致）；`git diff HEAD --name-only` 对 `CONTRACTS.md` / `CONTRACTS_EN.md` / `s1-exit.md` / `s1-exit_EN.md` 输出为空；暂存集 name-only 无 CONTRACTS / s1-exit 路径 |
| 26 | 登记件 numstat（机械核对） | PASS | 暂存 `--numstat`：`INSTALLATION{,_EN}.md` 各 `3 0`；`DELIVERY_DIRECTIVE{,_EN}.md` 各 `1 0`；`ADR_REGISTER{,_EN}.md` 各 `1 0`；`REMAINING_SLICES{,_EN}.md` 各 `26 0`；`DEV_PLAN{,_EN}.md` 各 `1 0`——与 ③ §5.1 逐对一致 |
| 27 | ③ 注释漂移旁注核实 | PASS（旁注属实） | `runtime_agent.go:68-:70` 注释 `…no CLI flag sets it.` 与 `cli.go:350` / `:806` 已接线事实不一致；③ 已如实登记为既有漂移、本片 `internal/**` 零改动 |

## 发现表

| 编号 | 级别 | 位置 | 说明 |
|---|---|---|---|
| O-1 | 观察（非 FAIL，不影响判定式 / 门表 / 台账结论） | `03-verify/03-fact-check-report.md` §3 第 2 点（引用 `runtime_agent.go:2022-2046`） | 该行号区间偏宽：对比门定义在 `:2005`，矩阵状态读取与 verified 方向拒绝在 `:2013-:2026`，未 verified 反向拒绝在 `:2028-:2032`，函数止于 `:2035`；`:2036` 起已是 `agentRunnerFrozenEnvKeys` 的文档注释。区间内确含反向拒绝主体逻辑、逻辑描述本身与代码一致，仅定位超覆盖到相邻函数注释。按 ① §1「行号锚仅作定位提示、以磁盘原文为准」惯例不构成核对偏差，无需整改，主控知悉即可 |

## 补充说明（均不构成 FAIL）

1. 哈希与字节级复算（转录件、槽位、SHA256SUMS 等）不在本批任务范围，未重算；本批以内容锚亲读 + 只读 git 机械读数为准。SELFTEST 849/849 等起跑机械读数按台账记录核对，未重跑。
2. ③ §2 引用的引擎内部顺序链（`engine.go` / `agent_runner_replay_dispatcher.go` 各锚）与 `tokenBinding source = proofrail/agent-runner` 等次级声明未逐一回走，属 ③ 核对范围；本批未发现与其冲突的磁盘事实。
3. `GEN/` 工作集为 tmp 只读件，本批仅读其源码锚，未改动。

GLM-BATCH1: PASS
