TEST: PASS WITH FINDINGS
# P124 S2-SG8-REVALIDATION-2 · ③ 测试报告（prfrail-tester，只读）

## 1. 预检与探针①
- 预检五件：pinned CLI SHA256=D3F3BB7B...0F671EE2、SIZE=144796448（命中 DR-1 pin）；host-auth 凭据在位（`--version` exit 0）；安装目录 admin-owned 只读（Users RX，owner BUILTIN\Administrators）；连通性 HTTP 200（curl exit 0）；BYOK 五键 `PRESENT=False`、`ProofRail MATCHES=0` ⇒ R-1。
- 探针① `ai check`（显式 `gpt-6-luna`，禁 auto）：EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985；`availability.json` 597 B、SHA256=251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE；profileConfigHash=`sha256:a718e384...379a67c`（与 P112 C1-r2/P121 一致）；stderr raw 0 B；付费 1，剩 19。

## 2. 七项口径
① 通过；② R-1 不可执行；③–⑦ 结构性不可执行（fail-closed 归因，不得写作 PASS）。

## 3. 四反例结果
① 守恒：非提升 restricted 面 PASS（ce1 2/2：0 rights ACCEPT、任一 mutation right 即 REFUSED）；提升 dedicated 面待用户执行（`TestP116AclRehearsalWindows` 非提升 SKIP：非 elevated local admin）。
② 身份回归：非提升 30 PASS / 2 提升-only SKIP（guard 14+1、adapters 9+1、console P123 3、adapters P123 4）；P123 7/7 PASS；never-falls-back PASS，绝不回落。
③ 同实例确定性 + 拒因恒同：name/handle 均 REFUSED，拒因含策略目录与父目录各 5 mutation rights；同实例复跑摘要逐字节恒等 `sha256:4185ae84...55694`，异路径 `sha256:57e835cc...49db`；跨实例逐字节恒等结构性不可行（观测行含 FileID，ce3-03，候选议题③）。
④ 平台等价：全 Windows 本机面；无 VM/CI；无跨主机等价声称（Linux 仅 `GOOS=linux` vet/build 编译面）。

## 4. P2 旁证与结构性阻断
P2 第一半面旁证：restricted-token 测试 ACCEPT（0 rights + nil + valid digest）；同域 process identity 判定 REFUSED（ce1/ce2）；但 Step 6b 通过 + 真实 dispatch 未达。
结构性阻断三项：① 生产无身份选择面（`internal/console/cli.go:721`）；② Step 6b 观测仍 current-only（`agent_runner_policy.go:768/:775/:986/:987`；`CONTRACTS.md:231` 后续子片协议先行）；③ Windows `RecordRequest` 耐久门（`agent_runner_replay_store.go:386-387` + `_windows.go:5-8` unproven），Linux 非 current 拒绝（`guard/process_linux.go:63-69`）。
停点 1 裁定 a1+a4：零生产实现、零契约、零门表；② 不派（无实现/测试代码改动）；`prfrail run` 未提交、permit 0、无 run 目录。

## 5. 回归 / 覆盖矩阵（测试 diff：无）
| 编号/测试点 | 测试名 / 命令 | 类型 | 读数 |
|---|---|---|---|
| 反例①/P2 旁证 | `TestManagedPolicyProofRefusedForRestrictedSubjectWindows`、`TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows` | 正/负例 | 2/2 PASS（非提升） |
| 反例② guard | 14 测（含 `TestStartManagedDedicatedNeverFallsBackWindows`）+ `TestDeriveManagedIdentityTokenDedicatedSuccessWindows` | 回归/提升 | 14 PASS / 1 提升-only SKIP |
| 反例② adapters | 9 测 + `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` | 回归/提升 | 9 PASS / 1 提升-only SKIP |
| P123 | console `TestP123*` 3 + adapters `TestP123*` 4 | 回归 | 7/7 PASS |
| 本地验证 | build/vet/test ./...；`GOOS=linux` vet/build；npm contracts | 全量 | 15 包 ok / 0 FAIL；exit 0；4 pass / 0 fail（fixtureCount=157 断言通过） |

## 6. 提升腿状态
`05-elevated/run-elevated.ps1` + README 已备；非提升执行被拒（exit 2 REFUSED）；`TestP116AclRehearsalWindows` 非提升 SKIP（原因：operator token 非 elevated local administrator）；提升腿含 dedicated 成功/拒绝面与 guard-a1 7 测，待用户执行回传，不得写成 PASS。

## 7. FINDINGS
1. 提升腿待用户执行（`elevated-summary.json` 未产生；未虚报）。
2. P2/P3 结构性不可执行；③–⑦ fail-closed，不写 PASS。
3. `prfrail run` 未提交、permit 0、无 run 目录；未冒充实测 dispatch。
4. `04-local-validation.txt` 捕获时 `gofmt -l .` 列出 tmp 探针 `guardprobe/main.go`（非生产源码）；当前复跑为空（该文件现 LF/no BOM，mtime 05:59:38Z 与归一化同刻）；「gofmt 空」与落盘文本字面不一致（Info）。
5. pinned CLI 元数据 VERSION=1.0.83，而 `--version` 自报 1.0.85；SHA256/SIZE 仍命中 pin（Info）。
6. `02-stderr.txt` 为 661 B 包装件（`STDERR_BYTES: 0`）；0 B 的是 `02-stderr.raw`。
7. `03-precheck/03` 与 `04` 同为 `-Section install` 重复采集（输出相同），不影响 admin-owned 只读结论。

## 8. 证据路径（`tmp/P124-S2-SG8-REVALIDATION-2/`）
`03-precheck/`、`03-byok/00-byok-credential-recheck.txt`、`03-run/`（`availability.json`、`probe-ledger.md`、`seven-items.md`、`01-stdout.txt`、`02-stderr.txt`/`.raw`）、`03-ce/ce1..ce4/`（含 `ce3-03-digest-root-cause.md`）、`05-elevated/`、`05-gates/04-local-validation.txt`、`02-stop1/02-stop1-ruling.md`、`01-plan/01-revalidation-plan.md`；`tools/contracts/contracts.test.js:89`。

## 9. 判定式与声明
`S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**；本片不宣称 S-G8 解锁，结论交 S2 前重评。剩余解锁缺口三项：生产选择面 / Step 6b 身份感知观测接入 / Windows RecordRequest 耐久升级。

TEST: DONE

> 主控注记（2026-12-15）：FINDING 4 所述的 tmp 探针编码前态（CRLF）已在 ③ 完成后归一化（LF/no BOM）；`05-gates/04-local-validation.txt` 已重跑并确认 `gofmt -l .` 输出为空（详见重跑捕获）。其余 FINDINGS 照录保留（原始 ③ 正文逐字不动）。
