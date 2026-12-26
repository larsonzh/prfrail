# P142 `S2-SG8-REVALIDATION-3` · ③ 事实核对报告

- 切片：P142 `S2-SG8-REVALIDATION-3`（S-G8 判定式第三次复验 + 环境前置登记）
- 角色：③ `prfrail-tester`（事实核对者；只读生产与原件）
- 模型：DeepSeek V4.1 Flash (deepseek)
- 时间：2026-12-26T23:24:09+08:00
- 范围声明：只读核对生产代码与原件；探针 0；P135 提升腿未重跑；未改 `03-p135-elevated/` 任何文件；未改生产代码 / 门禁 / 文档其他章节；未 commit；仅写本报告与 `tmp/P142-S2-SG8-REVALIDATION-3/03-verify/` 机读件（`fact-check.js`、`verify-result.json`）。
- 核对输入：`01-plan/01-proposal-r1.md`；`02-stop1/02-stop1-ruling.md`；`03-p135-elevated/`（34 件）；`tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读）；步骤 0 快照 `tmp/P142-S2-SG8-REVALIDATION-3/p135-sha256.txt`；生产代码 `internal/**`；门表与登记文件（只读）。② 自报的 `stop1-copy-report.json` 未作为依据，哈希与字节均由 ③ 独立重算。

## 1 三锚逐锚核对表（P1）

| 锚 | 期望 | 实测（file:line 与片段） | 判定 |
|---|---|---|---|
| A1 旗标解析 | `internal/console/cli.go` 含 `--agent-identity` 解析；存在对应测试文件；旗标值流向受管身份装配 | 声明 `internal/console/cli.go:350`：`agentIdentityFlag := set.String("agent-identity", "", "OS identity the assembled agent CLI runs under (closed set: restricted \| dedicated:<account>; default current)")`。解析 `:364-376`（`set.Visit` 区分缺省与显式 → `parseAgentRunnerIdentityFlag`，定义 `:535`，闭集校验 `restricted` 与 `dedicated:<account>`）→ `:421` 写入 `agentRunnerRunInputs.agentIdentity`；`:436` 无 executable / supervised 步骤时拒绝非 current 选择；装配入口 `executeAgentRunnerRun` `:664` → `:806` `Identity: inputs.agentIdentity`（`AgentRunnerCLIOptions.Identity`）。流向：`internal/console/runtime_agent.go:220` `agentRunnerValidateIdentitySelectionForRoot(options.AgentCLI.Identity, …)` → `:323` `guard.DeriveManagedIdentityToken(...)` → `:466` `identitySpec` → `:1069` `loadAgentRunnerFrozenPolicy(..., runtime.identitySpec, ...)`；spawn 调用 `internal/adapters/agent_runner_pinned_cli.go:306` `guard.StartManaged(... Identity: copyAgentRunnerProcessIdentity(launch.Identity), IdentityLease: identityLease)`。测试文件 `internal/console/cli_agent_identity_test.go`（12021 B）存在，`:259` `TestCLIAgentIdentityReachesAgentRunnerAssembly` 钉住 flag → `AgentRunnerCLIOptions.Identity` → 装配 C1 门（附注：`runtime_agent.go:68-70` 注释仍写 `no CLI flag sets it`，属既有注释漂移，见 §6 说明 2） | 通过 |
| A2 anchor 字段 | 533 B；`identityWiring` = `dedicated`；`identityWriteProof` 非空；`managedWriteProofShape` = `creation`；与原件 SHA256 相等且 = `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333` | 实读 `03-p135-elevated/run-root/policy-anchor.json`（533 B）：`"identityWiring":"dedicated"`；`"identityWriteProof":"sha256:2070d618cb8b73abc340eecefdb7d37bcb97b04c7cc90d07cf577abe187eb6ce"`（71 字符，前缀 `sha256:2070d618…`）；`"managedWriteProof":"sha256:dbe92d42…cca5e"` 非空；`"managedWriteProofShape":"creation"`。SHA256 = `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`；原件 `tmp/P135-S2-REAL-DISPATCH-PILOT/real-tree/run-root/agent-runner-policy/task-dispatch.code-dispatch.1.anchor.json` SHA256 同值（相等） | 通过 |
| A3 转录 argv | `03-p135-elevated/03-transcript-20261226.txt` 30752 B、SHA256 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`；§9 C2 命令行逐字含 `--agent-identity dedicated:pfrail-agent`；核对 §8 四腿与 §2 / §3 特权缺失 1314 证据 | 文件实测 30752 B、SHA256 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`（与 tmp 原件相等；UTF-8 无 BOM、CR 0）。§9 起 `:430`；C2 程序行 `:434`；argv 关键行：`:447` `>>   --agent-run-args --available-tools --agent-run-args *`、`:448` `>>   --agent-run-args --deny-tool --agent-run-args *`、`:449` `>>   --agent-run-args --deny-url --agent-run-args https://* --agent-run-args --deny-url --agent-run-args http://*`、`:453` `>>   --agent-identity dedicated:pfrail-agent`；终局 error 在 `:458`。§8 起 `:386`；四腿读数 `:394-402`：A `StartManaged OK: pid=23360 token="01dd953474f2d4cc"`、B `pid=27072 token="01dd953474f56dc5"`、C `pid=3488 token="01dd953474f72f74"`、D `pid=2788 token="01dd953474f965fd"`，各腿 `Terminate: outcome="stopped" err=<nil>`。§2 起 `:32`：首跑 `:39-41` A/B 报 `A required privilege is not held by the client.`、C OK pid=19988；ACL apply 后 `:49-51` A/B 仍 1314、C OK pid=26720。§3 起 `:60`：`:64` whoami 仅见 `SeIncreaseQuotaPrivilege`；`:67-72` A/B/D 报 1314、C OK；§4.1 `:100-105` 同；§6.1 `:292-297` 重登前仍 1314；§7 `:376-380` 重登后 `SeAssignPrimaryTokenPrivilege` 出现 | 通过 |

**结论**：P1 三子面（guard 实现 / 观测切换 / 装配真实使用）均成立 ⇒ **P1 因子 = 真**。

## 2 P1 / P2 / P3 逐子面复核表

| 因子 | 子面 | 方案书判定 | ③ 实测 | 一致? |
|---|---|---|---|---|
| P1 | guard 机制实现（`StartManaged` 身份派生） | 真 | 真：`guard.DeriveManagedIdentityToken`（`internal/guard/process.go:286`）、`guard.StartManaged`（`:423`）；转录 §8 `:394-402` 四腿全 OK（dedicated A/B/D 与 current C） | 一致 |
| P1 | 观测切换为受管身份 | 真 | 真：anchor `identityWiring=dedicated`、`identityWriteProof` 非空（71 字符）；`runtime_agent.go:220` 身份选择门与 `:1069` 身份观测域冻结策略加载在位 | 一致 |
| P1 | 装配路径真实使用 | 真（自 P131 翻转） | 真：`cli.go:350` → `:421` → `:806` → `runtime_agent.go:220` / `:323`；转录 `:453` argv 含 `--agent-identity dedicated:pfrail-agent`；anchor `identityWiring=dedicated` | 一致 |
| **P1** | **因子结论** | **真** | **真** | 一致 |
| P2 | 受管身份 guard 预检 0 rights 且返回 nil | 真（附陈旧件风险） | 与方案书一致：`acl-apply-result.json` ok=true、actions=4、5 项 verification 全 true；`acl-revert-result.json` ok=true、`acl-revert-diff.txt` = `restoral: zero-difference`；Step 6b 通过并产出 anchor；历史 P133 准入状态文件固定位于机器级用户缓存目录（`internal/console/agent_runner_admission_state_windows.go:70-80`）、不在 run-root；R-7-4 指该机器级 JSON 内 `runRoot` 字段指向已删 P133 目录（`rightsProbed=7 / granted=0`、takenAtUtc 2026-12-22），仅作参照 | 一致 |
| P2 | Step 6b 通过 | 真（自 P124 / P131 翻转） | 真：anchor 落盘（533 B、`managedWriteProof` 非空、shape=creation）；state-events 序列 8 = step `PENDING→RUNNING`（`12:27:44.364Z`，先于 launch-intent 发布与 spawn）、序列 9 = step `RUNNING→FAILED`（`12:27:44.880Z`，spawn 后 identity 拒绝并回收之后）；代码顺序 = `internal/chain/engine.go:427` 先转 `RUNNING` → `:431` `PrepareStepIntent` → `internal/adapters/agent_runner_replay_dispatcher.go:186` 发布 R 槽（`RecordRequest`）→ `:292` 窄重确认 → `:299` `RecordLaunchReceipt` 发布 `launch-intent` → `:306` `StartAgentRunnerProcess` spawn → identity 拒绝并回收后转 `FAILED` | 一致 |
| P2 | 真实 dispatch 三事件 | 部分 | 部分：permit 认领 = `inputs/probe-permit6.marker`（153 B、`"state":"claimed"`、`claimedAt 2026-12-26T12:27:44.2401589Z`、SHA256 `A91B7550…B6896E0`）；R 发布 = `run-root/request.slot` 1141 B / payloadLen 1125 / SHA256 `B2CD5DCC…B2FAFE1`；launch-intent 发布 = `run-root/launch-intent.slot` 831 B / payloadLen 815 / SHA256 `1ED8F22F…D66DA6DE`（含 `agent-runner-launch-receipt` 与 `launch-request-p135-real`）；spawn 成功 = `managed-process.identity.json` `{"pid":3060,"startToken":"01dd95348223a6fc"}`、`stub.pid` = `3060\n`（5 B）、`stdout.log` / `stderr.log` 均 `proofrail-run-complete\n`（23 B）、`usage.json` `{"calls":2,"tokens":123,"durationMs":5}`；**identity 未达成** = `launches/` 仅 `intent.request-p135-real.jsonl`（无 `identity.*`）、`terminals/` 仅 `terminal-intent.request-p135-real.jsonl`（无 `terminal-closure.*`）、终局串含 `process identity publication` 与 `spawned process reclaimed (stopped)` | 一致 |
| P2 | S1 对照件复测摘要 | 不成立 / 未满足 | 未满足：探针 0、无 S1 同身份复测；沿用 P124 裁定 b 口径并如实标注跨实例逐字节恒等不可行（ce3-03） | 一致 |
| **P2** | **因子结论** | **假** | **假** | 一致 |
| P3 | ① 可用性 | 通过（仅可用性面） | 一致：引用 P124 §4 ① 既有读数（`s2-sg8-revalidation-2.md:44`：EXIT=0、status=available、requestsUsed=1、DURATION_MS=19985）；P135 `inputs/availability.json`（572 B）为 gen 离线声明记录——`tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go:50` `doDigest`、`:254` `doDigest("profile-config", profileID)`、`:259` `doDigest("availability-evidence", "declared")`，不能充当真实探针 | 一致 |
| P3 | ② R-1 | R-1 不可执行 | 无新证据（无 BYOK 探针 / 注入工件）；P124 §4 ② 读数五键全 `PRESENT=False`、`ProofRail` MATCHES=0（`s2-sg8-revalidation-2.md:45`）仅引用；维持 R-1 不可执行 | 一致 |
| P3 | ③ 端到端 | 未通过（fail-closed） | 未通过：`state-events.jsonl` 11 条，末 3 条 = step `RUNNING→FAILED`（sequence 9）、task `STEPS_RUNNING→FAILED`（10）、chain `RUNNING→FAILED`（11）；无 `COMPLETED`、无 `postflight`；`final-error.json` `exitCode=1`，终局 error 逐字比对相等；无 completed 终态；特征澄清：C2 为生产装配路径对离线 `agent-stub.exe` 的真实派发（非 P108 要求的真实 host-auth 候选端到端），运行止于 launch-identity 拒绝、未到达 terminal-closure；真实 host-auth 候选未验 | 一致 |
| P3 | ④ 三态 | 未执行（部分观测） | `stub.pid` 非空（5 B，`3060\n`）、`stub-child.pid` 空（0 B）两态出现；缺失态未注入（tmp 工作集无注入脚本 / 注入日志，转录件 `注入` / 超时类检索无命中） | 一致 |
| P3 | ⑤ 计量 | 部分（不判通过） | 部分：`usage.json` 39 B 严格 JSON 解码（calls=2、tokens=123、durationMs=5）；`cost-ledger.json`（1781 B）summary = reservedAmountMicros 1000 / settledAmountMicros 0 / unknownReservedAmountMicros 1000 / reservedCalls 2 / settledCalls 0 / reservedTokens 1000 / settledTokens 0；entries 仅 `allocation` 与 `reservation` ⇒ **R/C 摘要结算条目：无**；与 `inputs/cost.json` 逐字节相同（同 SHA256 `3AABF62282D04F3B1BC025B064728595FF0519CBEBF78F8054FB65C558E9171F`） | 一致 |
| P3 | ⑥ 矩阵对照 | 未执行 | **部分（③ 统一裁定）**：对比门在真实 argv 上实际运行并放行；记录源为 gen 离线声明，不构成真实矩阵对照 ⇒ 仍不判通过（详见 §3） | 否（口径按 ③ 裁定统一；因子结论一致） |
| P3 | ⑦ 负例 | 未执行 | 未执行：无在途注入（无超时 / 外部停止 / 截断工件）；`stopped` 为 identity 拒绝后的回收路径（`internal/adapters/agent_runner_replay_store_launches.go:206` 返回 `process identity publication`；`internal/adapters/agent_runner_replay_dispatcher.go:127` 组装 `spawned process reclaimed (%s)`） | 一致 |
| **P3** | **因子结论** | **假** | **假**（七项无一可判整体通过） | 一致 |

## 3 ⑥ 判读统一裁定（停点 1 ④ 授权项）

**统一口径**：**⑥ = 部分（`agentRunnerValidateEnforcementArgv` 对比门在 C2 真实 argv 上实际运行并放行；但 `enforcement.json` / `capability.json` 的记录源为 `gen` 离线声明，不构成真实矩阵对照）⇒ 仍不判通过。本裁定不改变 P3 = 假。**

依据链：

1. **门存在且已在真实执行路径**：`internal/console/runtime_agent.go:212` 起 `ExecuteAgentRunnerRun`；`:276`（Step 1）调用 `agentRunnerValidateEnforcementArgv(options.CapabilityRecord, options.EnforcementRecord, options.AgentCLI.RunArgs)`；函数定义 `:2005`。该调用位于 `requireProbePermit` 与 Step 2 run-root marker 之前；门若拒绝则不认领 permit、不创建本轮 run-root marker。
2. **门逻辑**：读取 capability / enforcement 的 `Matrix.ToolControl.Status` 与 `Matrix.NetworkControl.Status`；`verified` 时要求 argv 同时含 `--available-tools` 与 `--deny-tool`（tool）以及 `https://*` 与 `http://*` 两条 `--deny-url`（network）；未 `verified` 时反向拒绝 argv 携带这些旗标（`runtime_agent.go:2022-2046`）。
3. **真实 argv 与声明一致**：转录 `:447-449` argv 含 `--available-tools *`、`--deny-tool *`、`--deny-url https://*`、`--deny-url http://*`；`inputs/enforcement.json`（1314 B）matrix `toolControl` / `networkControl` 均 `"status":"verified"`、`disposition` = `verified`；`inputs/capability.json`（2994 B）同两项 `verified`。⇒ 门判定通过。
4. **运行事实佐证**：C2 越过 Step 1 且未中断——`probe-permit6.marker` 已 `claimed`（`2026-12-26T12:27:44.2401589Z`）；`state-events.jsonl` 自 `12:27:44.355Z` 起 11 条；R / launch-intent / runs 产物落盘；spawn pid=3060；转录件、state-events、stdout / stderr、`final-error.json` 均未出现该门的拒绝串（如 `the declared tool control is verified but ...`）。若门拒绝，不会认领本轮 permit、不产生本轮新派发工件（C2 前预置目录与两账本不计入本轮新产物）。
5. **记录源核查**：`tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go:50-52` `doDigest`；`:225` `Evidence: []string{doDigest("capability-evidence", "declared")}`；`:239` `EnforcementConfigHash: doDigest("enforcement-config", "declared")`；`:242-243` `finding("tool-control")` / `finding("network-control")`（`finding` 仅由 `doDigest("finding", note)` 生成，`:73-75`）；`:245` `Evidence: []string{doDigest("enforcement-evidence", "declared")}`。⇒ enforcement / capability 矩阵均为 gen 离线声明，不是对真实候选的探针测量（探针 0）。
6. **口径原文**：P108 §4.3（`docs/validation/s2-enforcement-hookup.md:79`）「矩阵对照 / 准入接受 / enforcement 矩阵与真实 argv 一致即接受」。真实 argv 一致半面成立，但矩阵为离线声明 ⇒ 只能记「部分」，不判整体通过。
7. **影响**：本裁定不改变 **P3 = 假**（其余项 ② 不可执行、③ 未通过、④ 未执行、⑤ 部分、⑦ 未执行）；判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false 不变；门表零改动、不宣称解锁。方案书 §5 ⑥ 原文「未执行」以本节口径为准，报告按 ③ 裁定落笔（停点 1 ④）。

## 4 四反例与推翻条件④复核表

| 项 | 方案书判定 | ③ 复核（含锚） | 一致? |
|---|---|---|---|
| 反例① 守恒 | 成立（按新事实口径；「零 dispatch」子句如实标注已失效） | 成立（原判据保留）：守恒判据 = 受保护域任一 mutation right 获授 ⇒ REFUSED、零 dispatch（P114 §4 原文）；历史 restricted 负例见 P124 ce1（restricted 2/2 PASS）；本片 P135 为受保护域观测通过后的 dedicated 正向派发（非 mutation right 获授后的派发，不等同于原负例）；同条件负例本片未新增（探针 0）；特权缺失 1314 恒拒（转录 §2 `:39-41` / `:49-51`、§3 `:67-72`、§4.1 `:100-105`、§6.1 `:292-297`）与 identity 证据缺失恒拒 + 回收（终局串）为补充实测，不替代原负例；方案书 §3 ① 的「口径重写 / 零 dispatch 子句已失效」表述按 ⑦ H-1 更正 | 更正（结论成立；口径按 ⑦ H-1 更正） |
| 反例② 身份回归 | 成立 | 成立：`internal/guard/process_identity_windows_test.go:412-436` 注释与 `TestStartManagedDedicatedNeverFallsBackWindows`（`:415`）存在，断言拒绝派生不产进程、包 `ErrSpawnOwnership`、spawn 钩子不执行；P124 报告 `:59` 记 `TestStartManagedDedicatedNeverFallsBackWindows` PASS；P135 特权缺失时 dedicated 不回落 current | 一致 |
| 反例③ S1 同身份对照 | 成立（按裁定口径；如实标注不可行面） | 成立：P125 报告 `:100` §4.3 与 `:106` 结论行在位（同实例确定性 + 拒因恒同；跨实例逐字节恒等结构性不可行，引 `03-ce/ce3/ce3-03-digest-root-cause.md`），该文件在 P121 与 P124 证据包均存在；P124 报告 `:60` 记同实例恒等摘要与 `sha256:3bc7b850...7fe5eb` 仅历史记录；本片探针 0、无新 S1 复测 | 一致 |
| 反例④ 平台等价 | 成立 | 成立：证据全为 Windows 本机面（转录 §4.2 显示 Microsoft Windows 11 家庭版 中文版）；无 VM 新证据（步骤 0 摘要 `00-step0/baseline-summary.md:35` 记「不开 Ubuntu VM、不开网络代理」，`GOOS=linux go vet` 对向覆盖编译面 + CI ubuntu 腿补真实测试）；Linux 半面引用既有证据 | 一致 |
| 推翻条件④ | 命中 | 命中成立：Step 6b 通过（anchor 落盘 533 B、`identityWriteProof` 非空、shape=creation）且 ② R-1 不可执行（凭据未供给、本片无新证据）⇒ 按 P114 §4 原文条件④「Step 6b 通过但七项口径任一不可执行」首命中 ⇒ 断言推翻、S-G8 维持 blocked；其余项（③ 未通过、④ 未执行、⑤ 部分、⑥ 部分不判通过、⑦ 未执行）只归 P3、不作为④的依据 | 一致（依据按 ⑦ M-1 收窄为 ② R-1） |

门表状态核对（只读）：`docs/validation/s1-exit.md` 门表无独立 S-G8 行；提及 S-G8 的只有 `:52` 行（门表格「核心任务链与 fail-close 场景」状态 `BLOCKED`，内含「其余门（S-G2~S-G6、S-G8）仍待」）与 `:62` 行（说明本文件不引入 `S-G1`…`S-G8` 编号、不建立与门表行名映射）。门表无任何解锁表述，与「S-G8 维持 blocked、不宣称解锁」一致；本片未改门表（哈希见 §5）。

## 5 ② 登记与证据包核对表

### 5.1 numstat 与闭集

| 路径 | 期望（`git diff --cached --numstat`） | 实测 | 一致? |
|---|---|---|---|
| `docs/INSTALLATION.md` | `3 0` | `3 0` | 是 |
| `docs/INSTALLATION_EN.md` | `3 0` | `3 0` | 是 |
| `docs/DELIVERY_DIRECTIVE.md` | `1 0` | `1 0` | 是 |
| `docs/DELIVERY_DIRECTIVE_EN.md` | `1 0` | `1 0` | 是 |
| `docs/ADR_REGISTER.md` | `1 0` | `1 0` | 是 |
| `docs/ADR_REGISTER_EN.md` | `1 0` | `1 0` | 是 |
| `docs/t027/REMAINING_SLICES.md` | `26 0`（步骤 0 段 + 停点 1 段） | `26 0` | 是 |
| `docs/t027/REMAINING_SLICES_EN.md` | `26 0`（步骤 0 段 + 停点 1 段） | `26 0` | 是 |

- 闭集：`docs/CONTRACTS.md`、`docs/CONTRACTS_EN.md`、`docs/validation/s1-exit.md`、`docs/validation/s1-exit_EN.md` 均不在 `git diff --cached --name-only`；`git diff HEAD --name-only --` 对上述四件为空（工作区与 HEAD 一致）。
- 暂存集范围：除上述登记件与 `docs/DEV_PLAN{,_EN}.md`（各 `1 0`，步骤 0 登记）外，仅 `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/**`；无 `internal/**`、`tools/gates/**`、`schemas/**`、`.github/**` 等越界路径。

### 5.2 落点与文本

| 落点 | 实测 | 关键句摘录 | 一致? |
|---|---|---|---|
| INSTALLATION CN §1.2 | `docs/INSTALLATION.md:58` 标题 `### 1.2 受管身份提升运行的特权前置`；`:59` 空行；`:60` 段落；`:61` `## 2. 下载与离线核验`（段落直连 `## 2.`）；增量 `+3/-0` | `以 \`dedicated\` 身份启动受管进程（提升运行）时，提升令牌须持有 \`SeAssignPrimaryTokenPrivilege\`；…缺失时受管进程启动以 \`CreateProcessAsUserW\` 的 1314 错误 fail-closed，绝不回落当前操作员令牌；…其余受管身份相关特权未实测、不在此声明。`（与方案书 §7.2 草案忽略折行空白后逐字相等） | 是 |
| INSTALLATION EN §1.2 | `docs/INSTALLATION_EN.md:58` 标题 `### 1.2 Privilege Prerequisite for Elevated Managed-Identity Runs`；`:59` 空行；`:60` 段落；`:61` `## 2. Download and Offline Verification`（段落直连 `## 2.`）；增量 `+3/-0` | `Starting a managed process under a \`dedicated\` identity (elevated run) requires the elevated token to hold \`SeAssignPrimaryTokenPrivilege\`; … fails closed with \`CreateProcessAsUserW\` error 1314 and never falls back to the current operator token; … other managed-identity privileges are not measured and are not asserted here.` | 是 |
| OB-167 | `docs/DELIVERY_DIRECTIVE.md:1319`（紧接 `:1318` OB-166），状态格以 `**已登记**` 开头；`docs/DELIVERY_DIRECTIVE_EN.md:1319`（紧接 OB-166），状态格 `**Registered**`；增量各 `+1/-0` | `P122 预登记风险「权限与特权缺失 Medium+」实测兑现并部分闭环登记（P142；用户 2026-12-26 裁定 = OB 登记形态）`；`实测兑现范围**仅** \`SeAssignPrimaryTokenPrivilege\` 一项`；`其余特权未实测、不作闭环宣称`；`OB max 166→167` | 是 |
| ADR-068 | `docs/ADR_REGISTER.md:79` / `docs/ADR_REGISTER_EN.md:80`；增量各 `+1/-0` | CN：`口径修正注记 = §7.5 分层 M 档行字面 = 1+2 ⇒ 本片取 M 档行不构成额度例外、不按 OB-37 降档登记；历次同类片（P124/P131/P141）按高风险行 1+3/1+4 执行、本片经用户 2026-12-26 裁定按 M 档行 1+2 执行（预算背景 = 本月 Copilot Max 已用 99%、额外预算 0%）、不得作先例`；EN 含 `wording correction note`、`not a quota exception`、`not a precedent` | 是 |
| 台账 P142 停点 1 段 | `docs/t027/REMAINING_SLICES.md:3706`（`3705` 空行）/ `docs/t027/REMAINING_SLICES_EN.md:3693`（`3692` 空行）；增量各 `+26/-0` | `停点 1 裁定（2026-12-26，用户真实裁定；转录 \`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/02-stop1/02-stop1-ruling.md\`）：… 判定式 \`S-G8-unlockable := P1 ∧ P2 ∧ P3\` = false：P1 = 真、P2 = 假、P3 = 假 …`；关键要点命中：`S-G8-unlockable`、`blocked`、`案 B`、`OB-167`、`③ 复核统一口径`、`slot-payloadlen-reconciliation.md`、`SeAssignPrimaryTokenPrivilege`（EN 同义键均命中） | 是 |

### 5.3 证据包、原件与零改面

| 项 | 实测 | 一致? |
|---|---|---|
| 证据包件数 | `03-p135-elevated/` 实测 34 件 = 32 份复制件 + 2 份派生件（`final-error.json`、`slot-payloadlen-reconciliation.md`）；映射表 32/32 目标全部存在，逐件 SHA256 与字节数与 tmp 源件相等（不符 0） | 是 |
| `probe-main.raw.txt` | 5023 B、SHA256 `2E08FB5F0F9BA75269743A66E707D983775A868D9AAB9A3D7C19045AEAF732F6`，与 `probe/main.go` 相等；CRLF 字节保真（CR 144、无 BOM） | 是 |
| 派生件 `final-error.json` | 510 B、无 BOM、CR 0、合法 JSON；`finalJson` 四字段（command / ok / exitCode / error）与转录 §9 围栏内 JSON 逐字相等；`error` = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`（161 B） | 是 |
| 派生件 `slot-payloadlen-reconciliation.md` | 11453 B（初验时点读数，2026-12-26T23:24；后经 ⑦ 交叉整改新增 (iv) 与三条要点，最终字节以归档清单为准）、BOM=true、CR 0；含槽位 payloadLen 表（1125 / 815 / 0 / 0）与转录件四处瑕疵（(i) / (ii) / (iii) / (iv)） | 是 |
| 槽位头磁盘实测 | 四槽 magic `PRSLOT1`，payloadLen（uint64 LE）= 1125 / 815 / 0 / 0；均满足 `字节数 = 16 + payloadLen`（1141 / 831 / 16 / 16）；completion 与 terminal-intent 同 SHA256 `A9B0B63E…38615CC1` | 是 |
| tmp 工作集零改动 | 步骤 0 快照 `tmp/P142-S2-SG8-REVALIDATION-3/p135-sha256.txt` 34 条；对 `tmp/P135-S2-REAL-DISPATCH-PILOT/` 的 34 件原件逐件重算 SHA256 与字节数，不符 0（34/34 相等） | 是 |
| 输入侧逐字节相同 | `run-root/cost-ledger.json` 与 `inputs/cost.json` 同 SHA256 `3AABF62282D04F3B1BC025B064728595FF0519CBEBF78F8054FB65C558E9171F`；`run-root/authorization-ledger.jsonl` 与 `inputs/authorization.json` 同 SHA256 `E50CB9B93FE5A4E33A1A485439CE1D86EBAA77D2092EA41002930F6085C38292` | 是 |
| 空改面 `internal/**` / `tools/gates/**` | `git status --porcelain` 暂存集无 `internal/` 与 `tools/gates/` 路径；`git diff` 工作区为空（零 diff） | 是 |
| 准则版本 | `docs/DELIVERY_DIRECTIVE.md:3`：`版本：v1.99。日期：2026-12-19。状态：**CN 正文冻结**（ ... ）` | 是 |
| `docs/CONTRACTS.md` | 106480 B、SHA256 `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` | 是 |
| `docs/CONTRACTS_EN.md` | 128086 B、SHA256 `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` | 是 |
| `docs/validation/s1-exit.md` | 10221 B、SHA256 `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` | 是 |
| `docs/validation/s1-exit_EN.md` | 11792 B、SHA256 `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a` | 是 |

## 6 不一致 / 偏差清单

无。

补充说明（均不构成核对偏差，不影响 `VERIFY: PASS`）：

1. **⑥ 口径统一（停点 1 ④ 预授）**：方案书 §5 ⑥ 记「未执行」；③ 按停点 1 ④ 裁定统一为「部分（对比门在真实 argv 上通过；记录源为 gen 离线声明、不构成真实矩阵对照）⇒ 不判通过」。影响：无（P3 = 假不变、判定式 false 不变、门表零改动）。
2. **生产注释漂移旁注**：`internal/console/runtime_agent.go:68-70` 注释仍写 `no CLI flag sets it`，与 `internal/console/cli.go:350` / `:806` 已落地的 `--agent-identity` 旗标流向不一致；属既有生产注释漂移，本片 `internal/**` 零改动，不影响 P1 三锚成立。建议后续切片（若触及该文件）顺手修正。
3. **门表 S-G8 表述**：`docs/validation/s1-exit.md` 无独立 S-G8 行，S-G8 仅在 `:52` 的 `BLOCKED` 行内以「其余门（S-G2~S-G6、S-G8）仍待」出现，`:62` 明示编号体系不映射门表行名；门表未改、无解锁表述，与「S-G8 维持 blocked」一致。
4. **P135 工作集机器态残留（⑦ 交叉披露）**：`acl-state-rerun6` 未执行 revert（目录内仅 `baseline.json` 与 `apply-result.json` 两件），致 `acl-state-rerun7` 基线捕获时 `run-root` 已含 `pfrail-agent` 显式 deny ACE（`acl-baseline.json` 的 run-root `dacl` 首个 ACE 即该 deny ACE `(D;;DCLCDTCRSDWDWO;;;S-1-5-21-1534623497-3210060989-2537542992-1026)`，原文以 `D:` 前缀起）、`acl-apply-result.json` actions 记 run-root `unchanged`，其 `restoral: zero-difference` 仅相对 `rerun7` 基线成立而非干净态；本片不补跑 revert（tmp 工作集零改动），登记为后续清理 P135 工作集时的连带处置项；不推翻 Step 6b 通过、不改判定式结论。

VERIFY: PASS
