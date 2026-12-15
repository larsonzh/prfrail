# P123 报告：S2-ASSEMBLY-IDENTITY-WIRING（装配身份接线 · 停于 ⑩ 不提交）

- 切片：`S2-ASSEMBLY-IDENTITY-WIRING`（P123）· 分级 [SLICE] · 实现（装配身份接线）· 规模 M+ · 中高风险
- 日期 2026-12-15 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `58f9298` · 准则 v1.96 未升版
- 角色链：①⑤ `DeepSeek V4 Pro (deepseek)` · ②③⑧ `DeepSeek V4.1 Flash (deepseek)` · ⑥ `MAI Code 2 Flash (copilot)` · 盲审 `GPT-5.3-Codex (copilot)` 常规档 · ⑦ 主读 `GPT-6.2 Sol (copilot)` Max · ⑦ 交叉 `Gemini 4 Neon (copilot)` Extra High · GLM `GLM-5.3-Flash (glm)` ×3 · 探针 0
- 边界：本片只接通 P1 装配半面，S-G8 维持 blocked，复验留待下一片

## 1 结论摘要

- 方案 A 全链身份透传落地：`AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `agent_runner_pinned_cli.go` 的 `guard.StartManaged` `ProcessSpec.Identity`；SID 切片每跳深拷贝。
- 零值 = current 保持向后兼容：生产装配不设置 `Identity`，既有 current 路径行为逐字不变。
- guard 派生 / 观测 / 拒绝语义零改动；无 CLI 旗标，`FrozenSpawn` / `checkPinnedVersion` / `observeDomain` 未改。
- 验证：P115 回归全绿、A1 提升 7/7 PASS（零残留）、`go test -count=1 ./...` 15 个包 ok、0 FAIL；`gofmt` / `go vet` / `GOOS=linux go vet` / `GOOS=linux go build` 全绿。
- 审查链全绿：⑤ 预审 PASS、⑥ 独立扫描 PASS、盲审 PASS、⑦ Sol r1 FINDINGS → r2 PASS、Neon 交叉 PASS；无 Medium+ 遗留。
- 不宣称 S-G1 / S-G8 解锁：本片只接通 P1 装配半面，S-G8 维持 blocked，复验留待下一片。
- 探针 0、无 VM、无代理；本片停于 ⑩ 未提交、未推送。

## 2 停点 1 裁定转录（用户 2026-12-15）

| 候选 | 裁定内容 |
|---|---|
| a 接线设计形态 | 采纳方案 A：完整 `guard.ProcessIdentitySpec` 经 `AgentRunnerCLIOptions` → `AgentRunnerProcessConfig` → `chain.AgentRunnerLaunchRequest` → `agent_runner_pinned_cli.go` 的 `ProcessSpec` 字面量全链透传，SID 切片每跳深拷贝；接受 `internal/chain` 入波及面（无环、有文档依据）；接受完整 Spec（非仅 Kind）；接受不加 CLI 旗标、生产默认 current、`FrozenSpawn` 不冻结身份（残留风险如实登记）；R-1 不判为停止条件 ① 命中（校准披露项，P114 FINDINGS 同口径） |
| b 测试面 | 采纳测试清单：T-C1/C2、T-D1/D2、T-L1（B1 restricted 实跑）、T-L2（双平台拒绝面，`:306` 漏接 `Identity` 即错误以操作员令牌启动的直接防线）必做；T-C3（appcontainer fail-closed）由实现轮按可行性定；既有 console/adapters/guard 全量回归 + P115 A1/B1 名单复跑 + `GOOS=linux` `go vet` / `go build` 必做；Q2 可执行文件形态留实现轮/③⑤ |
| c 波及面 | 确认波及面闭集（5 件/3 包生产 + 2 新测试件 + 至多 2 件微扩）与零改动清单（准则/契约/schema/fixtures/门表/SECURITY/README/快照/历史件/ADR_REGISTER/tools/gates/go.mod/sessbridge）；规模按 M+ 口径 |
| d 提升腿 | 确认提升腿命令包（7 个 dedicated 测试，判据 = ok=true、零 SKIP、exit 0/0、pfrail_t_ 残留 0、凭据残留 0）；执行时机 = 实现轮完成后、⑧b 前，由用户本人执行一次回传；同意不新增 dedicated 装配级测试（证明边界如实登记） |
| e 试点与模型 | 确认非试点、无顺延（ADR-051 双轨①）、不升档、不加轮；模型轮次照起跑消息锁定 |
| 纪律 | 裁定后按 ② → ③ → ④ → ⑤ → ⑥ → 盲审 → ⑦（Sol 1+3 + Neon 交叉 1 双腿同环）→ ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 无人值守推进；⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee） |

## 3 变更概要与代码锚点

| 文件 | 锚点与改动 |
|---|---|
| `internal/chain/agent_runner_launcher.go` | 新增 `internal/guard` 导入（`:7`）；`AgentRunnerLaunchRequest.Identity` 在 `:42`（零值 = current，加法字段） |
| `internal/adapters/agent_runner_replay_dispatcher.go` | `AgentRunnerProcessConfig.Identity` 在 `:50`；深拷贝辅助 `copyAgentRunnerProcessIdentity` 在 `:56`；派发 launch 身份在 `:222` |
| `internal/console/runtime_agent.go` | `AgentRunnerCLIOptions.Identity` 在 `:71`；深拷贝辅助在 `:1507`；run 请求身份在 `:1535`；`agentRunnerProcessConfig` 在 `:1660`、`agentRunnerBindTasks` 调用在 `:1674` |
| `internal/adapters/agent_runner_pinned_cli.go` | `guard.StartManaged` 的 `ProcessSpec` 身份在 `:306`（`copyAgentRunnerProcessIdentity(launch.Identity)`） |

- 生产闭集 = 4 件/3 包（`internal/console`、`internal/adapters`、`internal/chain`）；`internal/console/cli.go` 零改动，不加 CLI 旗标。
- 测试闭集：2 件新测试文件含 7 个测试函数——console 3 个（T-C1、T-C2、绑定缝 `TestP123IdentityReachesBoundTaskProcessThroughAssembly`），adapters 4 个（T-D1、T-D2、T-L1、T-L2）。
- T-C3 未实现（如实登记）：Windows 本机 `PublicationDurability` 未证明，`ExecuteAgentRunnerRun` 在 `RecordRequest` 即拒绝、早于任何 spawn，无法判别身份接线；Linux 执行面本机不可用；fail-closed 由 T-L2 与 P115 `TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows` 钉住。
- 核实未改：`checkPinnedVersion`（`:1001` 预检调用）、`AgentRunnerPinnedCLIConfig`、`AgentRunnerFrozenSpawn`、`reconcileFrozenSpawn`、`internal/console/cli.go`、`internal/console/agent_runner_policy.go` 的 `observeDomain`、`internal/guard/**`。

## 4 向后兼容、深拷贝与 fail-closed 证明

- 零值 = current：四字段全零时 guard 走与改前逐字节相同的操作员令牌路径；`managedCurrentIdentityOptionsRefused` 对全零 spec 不拒绝；全仓构造均为 keyed literal，生产装配默认仍为 current。
- 深拷贝：`DenyOnlySIDs` 与 `RestrictedSIDs` 在每一跳由 `copyAgentRunnerProcessIdentity` 深拷贝，nil 保持 nil、非 nil 空切片保持非 nil；无别名传递。
- fail-closed：校验由 guard 单一负责且绝不回落——Linux 非 current 一律拒绝，Windows 对 appcontainer / 未知 kind / 无法派生的 dedicated 返回 `guard.ErrSpawnOwnership`；装配与启动层不复制判据、无 catch/fallback。
- 错误链与清理：`redactedLaunchFailure` 保留 `Unwrap` 与固定外层文案；拒绝时释放 launch slot 与平台句柄，不写身份镜像。
- 残留风险（接受并登记）：

| ID | 残留风险 | 状态 |
|---|---|---|
| R-1 | `internal/chain` 耦合/新导入（无环、方向符合 `ARCHITECTURE.md`） | 接受（停点 1 裁定 a） |
| R-2 | 无 CLI 旗标，生产默认恒为 current；真实受管身份 dispatch 选择面留待下一片 | 接受（范围边界） |
| R-3 | 预检 `checkPinnedVersion` 维持 current、run 可为受管身份 | 接受（既有非对称保留） |
| R-4 | `FrozenSpawn` 不冻结身份；未来若引入活解析身份源需回头冻结与对账 | 接受（残留风险） |
| R-5 | Step 6b `observeDomain` 仍走 current 观测，P2 仍 blocked | 接受（范围外已知缺口） |
| R-6 | SID 切片别名/浅拷贝 | 已缓解（每跳深拷贝 + 变异隔离断言） |
| R-7 | 零值兼容被破坏 | 已缓解（keyed literal + 零值测试 + 全量回归） |
| R-8 | 预检与 run 双 spawn 身份不对称 | 接受（低风险，无共享状态） |
| R-9 | 环境/测试抖动（B1 实跑、A1 提升） | 已缓解（P115 先例 + 分类 skip 与用户提升执行） |

## 5 测试与验证

| ID | 测试函数 | 包 | 结果 |
|---|---|---|---|
| T-C1 | `TestP123IdentityZeroValueStaysCurrentThroughAssembly` | `internal/console` | PASS |
| T-C2 | `TestP123IdentityPropagatesToProcessConfigAndRunRequest` | `internal/console` | PASS |
| 绑定缝 | `TestP123IdentityReachesBoundTaskProcessThroughAssembly` | `internal/console` | PASS |
| T-D1 | `TestP123DispatcherCarriesIdentityIntoLaunch` | `internal/adapters` | PASS |
| T-D2 | `TestP123DispatcherZeroIdentityLaunchesCurrent` | `internal/adapters` | PASS |
| T-L1 | `TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows` | `internal/adapters` | PASS（Windows；非 Windows SKIP） |
| T-L2 | `TestP123PinnedCLILauncherAppliesTheLaunchIdentity` | `internal/adapters` | PASS（Windows；Linux 分支由 CI 补证） |

- 原始读数：console 聚焦 3 PASS；adapters 聚焦 4 PASS；L1/L2 `-count=3` 6 PASS；P115 B1 非提升 8 PASS；adapters 观测面 8 项中 7 PASS + 1 SKIP（原因：`a local probe account cannot be created on this host: the operator token is not an elevated local administrator`）。
- 全量读数：`go test -count=1 ./...` 15 个包 ok、0 FAIL（另 4 个包无测试）；`gofmt -l .` 空输出；`go vet ./...`、`GOOS=linux go vet ./...`、`GOOS=linux go build ./...` 均 exit 0。
- T-L1 说明：Windows restricted 真实 spawn、stdout 与停止/句柄释放已回归；`restricted-ok` 回声本身不证明令牌形状，身份判别由 T-L2 承担。
- T-L2 说明：限定账户 `p123-probe\qualified` 在 Windows 与 Linux 均确定性拒绝；错误链断言含 `errors.Is(guard.ErrSpawnOwnership)`、固定脱敏文案、无 `on spawn hook:` 且无句柄/无身份镜像。
- T-C3 未实现：理由同 §3（durability 未证明导致拒绝早于 spawn；fail-closed 由 T-L2 与 P115 钉住）。
- A1 提升腿（用户执行一次）：`elevated-summary.json` = `{"ok":true,"exit":0,"pass":7,"skip":0,"fail":0,"residualUsers":"","residualCreds":""}`；`guard-a1.txt` 为 `ok internal/guard (SKIP 0)` 且 7 项 PASS。
- Linux 执行证据：本机只完成 `GOOS=linux` 交叉 vet/build 编译面；Linux 实跑由授权提交后的 CI ubuntu 腿补证（如实登记，不冒充通过）。

## 6 审查链记录

| 环节 | 载体 | 轮次 | 结论 |
|---|---|---|---|
| ⑤ 预审 | `DeepSeek V4 Pro (deepseek)` | r1 | `PRE-REVIEW: PASS`；0 Medium+；L-1 输入包截断经重建完整输入包整改；L-2 Linux 实跑交 CI；N-1~N-3 记录项 |
| ⑥ 独立扫描 | `MAI Code 2 Flash (copilot)` | r1 | `INDEPENDENT SCAN: PASS`；0 findings；4 条 `UNCOVERED` 声明 |
| 盲审 | `GPT-5.3-Codex (copilot)` 常规档 | r1 | `BLIND REVIEW: PASS`；无实质发现 |
| ⑦ 主读 | `GPT-6.2 Sol (copilot)` Max | r1 + r2 | r1 `FINAL REVIEW: FINDINGS`（2 Medium，均测试面）→ ③b 测试修复 → r2 `RE-REVIEW: PASS`（两项均 CLOSED） |
| ⑦ 交叉 | `Gemini 4 Neon (copilot)` Extra High | r1 | `CROSS-REVIEW: PASS`；0 Critical/High/Medium/Low；3 Notes |
| GLM 批量 | `GLM-5.3-Flash (glm)` | batch1 / batch2 / batch3 | batch1 接线面事实核对 COMPLETE；batch2 判据链核对 COMPLETE；batch3 双语镜像比对完成 |

- ⑦ r1 两项 Medium 均为测试可靠性问题（T-L1 等待与句柄回收、T-L2 身份派生判别），经 ③b 仅改测试文件后由 ⑦ r2 关闭；生产代码零改动。
- ⑥ 独立扫描针对 ⑦ 修复前快照；⑦ r2 复核了唯一的测试修复，生产面无变化。

| ⑦ r1 发现 | 等级 | 关闭证据 |
|---|---|---|
| Finding 1：T-L1 等待与句柄回收 | Medium | ③b 修为有界 `WaitAgentRunnerProcess` 等待、自然退出断言与先 Stop 后读日志；⑦ r2 CLOSED |
| Finding 2：T-L2 身份派生判别 | Medium | ③b 改用固定限定账户 `p123-probe\qualified` 与整条解包错误链断言（排除 `on spawn hook:`）；⑦ r2 CLOSED |

- 下列围栏为 ⑥ 独立扫描原文逐字转录（围栏内不改写）：

```sixstage
## Section A 范围

INDEPENDENT SCAN: PASS

- 已核对裁定：方案 A、完整 `ProcessIdentitySpec`、不加 CLI 旗标、不冻结 `FrozenSpawn`、mandatory 测试清单。[裁定](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling.md#L13)；[方案](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/01-proposal/01-wiring-proposal.md#L11)
- 变更闭集为 4 个生产文件、2 个新测试及步骤 0 台账一对；无契约、Schema、准则、门表或 guard 改动。
- 输入包记录 `GATE REPORT scope=tree changed=8` 与 `TOTAL_FAIL=0`。[证据包](tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/06-independent/input-package-06.md)

## Section B 发现

无发现（No findings）。

## Section C 证据与推理

- 链路字段完整：`AgentRunnerCLIOptions.Identity` [runtime_agent.go:71](internal/console/runtime_agent.go#L71)、`AgentRunnerProcessConfig.Identity` [agent_runner_replay_dispatcher.go:50](internal/adapters/agent_runner_replay_dispatcher.go#L50)、`AgentRunnerLaunchRequest.Identity` [agent_runner_launcher.go:42](internal/chain/agent_runner_launcher.go#L42)、最终 `ProcessSpec.Identity` [agent_runner_pinned_cli.go:306](internal/adapters/agent_runner_pinned_cli.go#L306)。
- 两个生产 launch 构造点均接入：实时派发 [agent_runner_replay_dispatcher.go:212](internal/adapters/agent_runner_replay_dispatcher.go#L212) 和 A′等待请求 [runtime_agent.go:1525](internal/console/runtime_agent.go#L1525)。
- SID 深拷贝实现保留 nil/空切片语义；零值保持 current。[runtime_agent.go:1504](internal/console/runtime_agent.go#L1504)、[agent_runner_replay_dispatcher.go:57](internal/adapters/agent_runner_replay_dispatcher.go#L57)
- guard 明确写明 `"NONE of them falls back to the operator's token"`：[process_windows.go:286](internal/guard/process_windows.go#L286)；Windows switch 覆盖 current/restricted/dedicated/appcontainer，Linux/unsupported 平台非 current 全拒绝。[process_linux.go:63](internal/guard/process_linux.go#L63)
- 既有脱敏保留 `Unwrap`：[agent_runner_pinned_cli.go:39](internal/adapters/agent_runner_pinned_cli.go#L39)，因此 `ErrSpawnOwnership` 分类可保留。
- T-L1 明确声明 echo 不证明令牌形状：[agent_runner_identity_wiring_test.go:100](internal/adapters/agent_runner_identity_wiring_test.go#L100)。T-L2 钉住下溢身份丢失会启动操作员令牌的反例：[agent_runner_identity_wiring_test.go:181](internal/adapters/agent_runner_identity_wiring_test.go#L181)
- T-L1、T-L2、T-C1、T-C2 和绑定 seam 均存在正向断言或反例断言；T-C3 按裁定保留为可选。
- ④ 原始证据：console 3 项、adapters 4 项、P115 B1 8 项通过；P115 observation 7 通过、1 项因无提升环境显式跳过；全量 Go package summary 全 pass；gate-selftest `849/849`、gate-tree `TOTAL_FAIL=0`。

## Section D 可证伪性审计

- 移除 T-C1：零值仍产生 current、现有字段不变的兼容保证失去红线。
- 移除 T-C2：非零身份、来源 mutation 隔离及每跳 SID 切片拷贝失去红线。
- 移除绑定 seam 测试：`agentRunnerBindTasks` 漏传身份或把 options 直接别名给 bound task/dispatcher 后失去红线。
- 移除 T-D1：派发进 launch 漏传或浅拷贝后，mutating source 就不再转红。
- 移除 T-D2：零值装配意外变成受管身份后失去红线。
- 移除 T-L1：Windows restricted 实启动、stdout、停止、句柄释放和进程消失失去直接证据。
- 移除 T-L2：pinned launcher 缺失 `Identity` 后，underivable dedicated 仍可能在操作员令牌下启动。
- 移除 P115 guard 回归：dedicated never-fallback、restricted success、current zero-value 等既有语义失去守恒证据。
- `UNCOVERED: Linux runtime 实跑 T-L2 和三项 Linux guard 测试未在 ④ 包中物化；GOOS=linux build/vet 只有零字节输出文件，不能单独证明退出码。`
- `UNCOVERED: 本片未物化提升后的 dedicated-success A1 实跑证据；成功语义仍依赖 P115 测试源及后续提升腿回传。`
- `UNCOVERED: 未单独验证 `Account` 与 SID lists 同时穿过全部深拷贝跳点；T-C2/T-D1 当前覆盖 restricted+SID，T-L2 覆盖 dedicated refusal。`
- `UNCOVERED: 绑定后的 task.process 与 dispatcher.Process 之间缺少互相 mutation 的独立性断言。`

## Section E 无法验证与推翻条件

- 当前无法在盲审中补充 Linux runtime 或高权限 Windows 证据；需 CI Ubuntu leg 或用户提升腿回传。
- 若任一 protected file 出现 diff、diff 多出第 4 个之外的生产文件，或出现契约/Schema/准则/门表改动，则推翻范围结论。
- 若任一 launch 路径遗漏 `Identity`、任一 hop 未保留 spec、或 guard 对 managed identity fallback，则推翻生产结论。
- 若 Linux T-L2 成功启动 dedicated 或 T-L1 在错误身份下成功启动，则推翻 fail-closed 与受管身份结论。
- 若提升后的 dedicated success 测试或 P115 重新回归非零失败，则推翻本片守恒主张。

INDEPENDENT SCAN: PASS
```

## 7 边界零触与范围闭集

- 生产闭集：4 件生产文件 / 3 个包（`internal/console`、`internal/adapters`、`internal/chain`）+ 2 件新测试文件 + 步骤 0 台账双语一对；`internal/console/cli.go` 零改动（无 CLI 旗标）。
- 保护件零改动：`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.96）、`docs/CONTRACTS{,_EN}.md`、`schemas/`、契约 fixtures、`docs/validation/s1-exit{,_EN}.md`（门表）、`docs/SECURITY.md`、`README.md`、`docs/t027/CHECKLIST_v103{,_EN}.md` 及更早快照、P112–P122 报告与证据包、`docs/ADR_REGISTER{,_EN}.md`、`tools/gates/`、`go.mod`、sessbridge 仓库。
- 门表保护哈希（`02-change-scope.txt` 实测，diffBytes=0）：`docs/validation/s1-exit.md` = `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc`，字节 10221；`docs/validation/s1-exit_EN.md` = `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`，字节 11792。
- 其余保护件哈希与零 diff 见 `docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/02-impl/02-change-scope.txt`。

## 8 机械读数与门禁

- 步骤 0 三作用域基线：tree / index / ci 均 `TOTAL_FAIL=0`；步骤 0 `G4b unknown=[]`、`G6 TOTAL_FAIL=0`。
- ④ 读数：`gate tree changed=8 TOTAL_FAIL=0`；`SELFTEST: PASS 849/849`。
- ⑦ 修复后 Go 读数：`go test ./internal/adapters/...` ok；`gofmt -l .` 空；`go vet ./...` 与 `GOOS=linux go vet ./internal/adapters` exit 0。
- 最终 ⑨ 三作用域读数已归档于 `docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/09-gate-readings.txt`（含三作用域、SELFTEST 与 Go / npm 读数）。

## 9 计量与账目

- 探针 0：无外部真实调用，不开 VM、不开网络代理。
- 派单计量：① 1 次；GLM 3 批（batch1 / batch2 / batch3）；② 1 次；③ 2 次（r1 + ③b 修复）；⑤ 1 次；⑥ 1 次；盲审 1 次；⑦ Sol 2 次（额度 1+3，r1 FINDINGS → r2 PASS）；Neon 交叉 1 次；⑧ 文档 1 次。
- 账目：`R = 0、D = 0`；审查链整改按既有先例视为正常审查循环，不另计 R 或 D。

## 10 异常处理与偏离

- (a) ⑤ L-1 输入包自检截断：`gate-selftest.txt` 末尾汇总行被截断，主控在 ⑥ 前重建完整输入包整改；对代码与测试零影响。
- (b) ③b 测试修复曾仅存在于编辑器缓冲而未落盘：主控以磁盘回读发现不一致，用带断言的脚本将同一测试面改动应用到磁盘，随后重跑 `gofmt` 与聚焦测试，⑦ r2 关闭两项发现；未改生产代码、无语义漂移，不计 D 或 R。
- (c) ⑦ r1 两项 Medium 均为测试面发现，经 ③b 修复并由 ⑦ r2 关闭。
- (d) A1 提升腿按裁定 d 由用户本人执行一次并回传证据，7/7 PASS、零残留。
- 账目：临时件 D 累计 0 次；`R = 0`（无门禁/原生失败；审查链整改按既有先例不另计 R）。

## 11 回写核对

- 台账 `docs/t027/REMAINING_SLICES{,_EN}.md` 的 P123 段已更新为 ✅ 完成并写入完成记录（2026-12-15）。
- `docs/DEV_PLAN{,_EN}.md` P1.9 已追加 P123 条目（双语同形）。
- 证据包 `MANIFEST.md` 与 `SHA256SUMS.txt` 同轮归档；`tools/gates/cjk-newwords.txt` 零改动。

## 12 提交与 CI

- 主提交 `c0c9014`（feat，37 件）已推 origin（58f9298..c0c9014，SSH，未推 gitee）。
- CI run `49457110337`（head `c0c9014`，attempt 1）双腿 success：两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=37`、`TOTAL_FAIL=0`。
- 包级 ok：ubuntu Test 15 包与 Race 6 包、windows Test 15 包，FAIL 0；ubuntu 腿 Contract fixtures 4 项全过（`fixtureCount` 断言 157），windows 腿 Race 与 Contract fixtures 按 runner.os 常态跳过。
- 回填提交 = 本提交（4 件 docs-only：报告对 §12 与台账对完成记录）；其自身 CI run 按 §11.2 仅观察、不新增提交。

## 13 变更清单（artifacts）

```artifacts
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/00-briefing.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/01-proposal/01-wiring-proposal.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/02-impl/02-change-scope.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/02-impl/02-implementer-report.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/03-test/03-tester-report.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/03-test/03b-tester-fix.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/03-test/focused-adapters-after-fix.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/06-blind-review.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-neon-cross-review.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/08-step0-baseline-ci.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/08-step0-baseline-index.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/08-step0-baseline-tree.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/09-gate-readings.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/MANIFEST.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/SHA256SUMS.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/a1-elevated/elevated-summary.json	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/a1-elevated/guard-a1.txt	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/a1-elevated/run-a1-elevated.ps1	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/freedom-list.md	repo
docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/input-list.md	repo
docs/validation/s2-assembly-identity-wiring.md	repo
docs/validation/s2-assembly-identity-wiring_EN.md	repo
internal/adapters/agent_runner_identity_wiring_test.go	repo
internal/adapters/agent_runner_pinned_cli.go	repo
internal/adapters/agent_runner_replay_dispatcher.go	repo
internal/chain/agent_runner_launcher.go	repo
internal/console/p123_s2_identity_wiring_test.go	repo
internal/console/runtime_agent.go	repo
```

## 14 派单记录

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 接线方案 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PROPOSAL: READY | L592/b619486 |
| GLM 批量 | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 接线面事实核对 COMPLETE；batch2 判据链核对 COMPLETE；batch3 双语镜像比对 | batch1 L357/b337596; batch2 L359/b341458; batch3 L3228/b3293380 |
| ② 实现 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENTER: DONE | L922/b993266 |
| ③ 测试 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: DONE（r1 + ③b 修复） | r1 L1194/b1296588; ③b L2338/b2164698 |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | L1437/b1554131 |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | L1777/b1840627 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` | BLIND REVIEW: PASS | L1942/b1945357 |
| ⑦ 终审主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | FINAL REVIEW: FINDINGS（r1）→ RE-REVIEW: PASS（r2） | r1 L2151/b2044427; r2 L2492/b2362357 |
| ⑦ 终审交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: PASS | L2583/b2419195 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE | L2895/b2758985 |

DOCS: DONE
