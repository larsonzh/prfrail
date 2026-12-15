# P124 S2-SG8-REVALIDATION-2 · review input package (shared facts, no prior review results)

## 1 切片定义与边界
- 切片：P124 `S2-SG8-REVALIDATION-2`，分级 `[SLICE]`，验证复验 + 条件实现类，M 档，中高风险（S-G8 门禁判据验证语义 + 真实候选类）。
- 结论形态：判定式逐项证据 + 四反例 + 推翻条件核查 + 解锁路径剩余缺口三项；交 S2 前重评；**不宣称 S-G8 解锁**。
- 停点 1 裁定（2026-12-15）：采纳 a1 + a4（现状复验 + 测试/实验面证据补强；零生产实现、零契约、零门表）；a2/a3 本片不实施；三项 Medium+ 风险 R-1/R-2/R-3 按现状如实记录；七项口径 + 四反例全量；探针预算 20（① 1）；Windows 本机、不开 VM/代理；提升腿命令包由用户执行一次；非试点、无顺延；模型轮次不升档不加轮。
- 本片已改动 tracked 文件（阶段 ③/④ 时点）：仅 `docs/t027/REMAINING_SLICES.md` 与 `_EN.md`（P124 段各 +17/-0，G3(a) PASS、G4b `unknown=[]`）。**零生产代码 / 零测试代码 / 零契约 / 零准则 / 零门表 / 零 schema / 零 fixtures 改动**；② 未派（无实现/测试代码改动，a4 由既有测试与 tmp 探针承载）。临时件位于 `tmp/P124-S2-SG8-REVALIDATION-2/`（⑧c 前只增不删）。

## 2 关键事实与断言（供独立审查）
| # | 断言 | 锚/证据 |
|---|---|---|
| A1 | P123 装配身份透传管道仍在：`AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `ProcessSpec.Identity`（深拷贝）；零值 current 回归通过 | `runtime_agent.go:71/:1522/:1660`；`agent_runner_replay_dispatcher.go:50/:56/:212/:222`；`chain/agent_runner_launcher.go:42`；`agent_runner_pinned_cli.go:294/:306`；ce2 console 3 PASS + adapters 4 PASS（含 T-L1 restricted spawn、T-L2 identity） |
| A2 | 生产 `prfrail run` 仍无身份选择面（无 CLI 旗标，`AgentRunnerCLIOptions{}` 未设 Identity ⇒ current） | `internal/console/cli.go:721-:740` |
| A3 | Step 6b 观测仍 current-only：`observeDomain` 调 current wrapper；身份感知入口无生产调用方；契约明确后续子片协议先行 | `agent_runner_policy.go:768/:775/:986/:987`；`agent_runner_policy_write_guard_windows.go:95`；`docs/CONTRACTS.md:231` |
| A4 | Windows `RecordRequest` 耐久门先拒：`PublicationDurability=unproven` 时 `RecordRequest` 拒绝；c6slot 激活不改耐久；Linux 非 current 一律拒绝 | `agent_runner_replay_store.go:382/:386-387`；`agent_runner_replay_store_windows.go:5-8`；`agent_runner_replay_store_unix.go:7-14`；`agent_runner_replay_store_c6_windows_test.go:1250`；`guard/process_linux.go:63-69` |
| A5 | P2 第一半面（guard 预检 0 rights + nil）有非提升实测：production-shaped restricted token ACCEPT（valid digest, nil）；同一域 process identity 判定 REFUSED；授予一个 mutation right 即 REFUSED + 非空摘要 | ce1 raw（2 PASS）：`TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows`、`TestManagedPolicyProofRefusedForRestrictedSubjectWindows`（测试源 `agent_runner_policy_write_guard_identity_windows_test.go:478/:959`） |
| A6 | 七项口径：① host-auth `ai check` 通过（EXIT=0/ok=true/status=available/requestsUsed=1/DURATION_MS=19985；availability SHA256=251D87BE...FCEE，597 B）；② R-1（五键 PRESENT=False、ProofRail MATCHES=0）；③–⑦ 结构性不可执行（fail-closed 归因，不写 PASS） | `03-run/seven-items.md`、`03-run/01-stdout.txt`、`availability.json`、`probe-ledger.md`（1/20，剩 19）、`03-byok/00-byok-credential-recheck.txt` |
| A7 | 四反例全量：① 守恒（非提升 restricted PASS；提升 dedicated 腿 `05-elevated` 命令包已备、待用户执行）；② 身份回归（非提升 30 PASS / 2 提升-only SKIP；P123 7 PASS；never-falls-back；绝无回落）；③ S1 同身份对照（name/handle 均 REFUSED、各 5 mutation rights；同实例摘要 `sha256:4185ae84...55694` 两次恒等；异路径 `sha256:57e835cc...49db`；跨实例逐字节恒等结构性不可行 = 观测行含 FileID，`agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849`）；④ 平台等价（全 Windows 本机面，无 VM/CI，无等价声称） | ce1/ce2/ce3/ce4 与 `ce3-03-digest-root-cause.md` |
| A8 | 本地验证：`gofmt -l .` 空；`go build/vet/test -count=1 ./...` 全绿（15 包 ok、0 FAIL）；`GOOS=linux go vet/build ./...` exit 0；`npm --prefix tools/contracts test` 4 pass / 0 fail（`fixtureCount=157` 断言）；SELFTEST 849/849；tree gate `TOTAL_FAIL=0` | `05-gates/04-local-validation.txt`、`05-gates/gate-selftest.txt`、`05-gates/gate-readings-tree.txt` |
| A9 | 解锁路径剩余缺口三项 = 生产选择面 / Step 6b 身份感知观测接入 / Windows `RecordRequest` 耐久升级；后两项需协议先行子片立项（R-2/R-3 输入） | plan §2/§7；`docs/CONTRACTS.md:231`；`agent_runner_replay_store.go:386-387` |
| A10 | 未宣称 S-G8 解锁；判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（P2/P3 不成立）；S-G1/S-G8 交 S2 前重评、不自判 | `03-run/seven-items.md`、plan §2/§9 |

## 3 证据包路径（tmp 内）
- `00-briefing.md`、`input-list.md`、`freedom-list.md`
- `01-plan/01-revalidation-plan.md`
- `02-stop1/02-stop1-candidates.md`、`02-stop1/02-stop1-ruling.md`
- `03-precheck/*`（5 项预检 compose/raw）、`03-byok/00-byok-credential-recheck.txt`
- `03-run/01-stdout.txt`、`02-stderr.txt`、`01-stdout.raw`、`02-stderr.raw`、`availability.json`、`probe-ledger.md`、`seven-items.md`、`03-tester-report.md`、`chain-host.json`
- `03-ce/ce1/`（restricted 守恒+接受）、`03-ce/ce2/`（guard/adapters/P123 回归）、`03-ce/ce3/`（guardprobe + ce3-03 根因）、`03-ce/ce4/ce4-platform-check.md`
- `05-elevated/`（`run-elevated.ps1`、`README.md`、`non-elevated-skip.raw`、`elevated-refused-non-elevated.txt`）
- `05-gates/`（`04-local-validation.txt`、`gate-selftest.txt`、`gate-readings-*.txt`、`08-step0-baseline-*`）

## 4 审查只读约束（对所有审查方）
- 只读：不得创建/修改/删除任何文件（含 tmp/），不得执行命令；报告以最终消息返回，由主控转录落盘。
- 所有 file:line 以磁盘原文为准；数据来源写「读取主控落盘的 `<路径>`」。
- 不宣称 S-G8 解锁；按契约字面判级，不得以能力差异降低门槛。
