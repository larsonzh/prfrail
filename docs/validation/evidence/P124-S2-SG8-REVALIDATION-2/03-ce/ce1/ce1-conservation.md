# ce1 守恒反例（P124 S2-SG8-REVALIDATION-2）

> 角色材料：③ tester 证据；判据 = P114 §4 反例①「给受管主体任一 mutation right ⇒ REFUSED、零 dispatch」。
> 本片裁定 a1 + a4：零生产实现；提升腿命令包已备、待用户执行回传；以下只记录**已实测**面，未执行项不写作通过。

## 1 非提升腿（本机实测，可重跑）

- 命令：`go test -count=1 -run "TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows|TestManagedPolicyProofRefusedForRestrictedSubjectWindows" -v ./internal/adapters/`
- 原始捕获：`ce1-restricted-conservation.raw`（EXIT=0）
- 结果：`--- PASS: TestManagedPolicyProofRefusedForRestrictedSubjectWindows (0.38s)`、`--- PASS: TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows (0.23s)`、`ok github.com/larsonzh/prfrail/internal/adapters 1.110s`。
- 实测语义（源库既有测试，未改任何生产/测试代码）：
  - `TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows`（`internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:959`）：对 production-shaped restricted token 的只读密封域调用 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity` ⇒ 返回 `nil` 且摘要合法（即 guard 预检 0 rights 且 nil）；同一域以 process identity 判定 ⇒ `ErrManagedAgentPolicyWriteProof`（证明判定跟随受管主体）。
  - `TestManagedPolicyProofRefusedForRestrictedSubjectWindows`（同文件 `:478`）：先 ACCEPT 控制，再以 `icacls <policy directory> /grant *S-1-1-0:(OI)(CI)W` 授予**一个** mutation right（`:497`），重观测 ⇒ `ErrManagedAgentPolicyWriteProof`、非空摘要、拒因含 `on the policy directory`（`:498-:505`）。
- 结论（非提升面）：**守恒成立**——密封域 ACCEPT（0 rights、nil）；给任一 mutation right 即 REFUSED 且保留非空摘要；未出现任何回落操作员令牌后放行的路径。

## 2 提升腿（命令包已备，待用户执行；本主控会话非提升）

- 命令包：`05-elevated/run-elevated.ps1`
- 含：`TestP116AclRehearsalWindows`（P116 真实 dedicated + s2-acl 四脚本 apply/ACCEPT/REFUSE/revert）与 `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` / `TestDeriveManagedIdentityTokenDedicatedSuccessWindows` / guard-a1 七测。
- 非提升证据：`05-elevated/non-elevated-skip.raw`（`--- SKIP: TestP116AclRehearsalWindows`，原因 = operator token is not an elevated local administrator）；`05-elevated/elevated-refused-non-elevated.txt`（脚本 exit 2, `REFUSED - this session is not elevated`）。
- 当前判定：**待用户执行回传**（不虚报）；历史基线（P121 提升 PASS、P123 A1 7/7 PASS）仅作参照，不冒充本片实测。

## 3 零 dispatch 结构面

- Step 6b 冻结调用 `runtime_agent.go:380` 先于 Step 8 引擎 `runtime_agent.go:499`；拒绝时零启动。
- 本片未提交 `prfrail run`（生产无身份选择面：`internal/console/cli.go:721` 未设 `Identity`；Step 6b 观测仍 current-only：`agent_runner_policy.go:768/:775`）；permit 认领 0、无 run 目录。
- 断言口径：**结构面 + 未提交 run**；不虚报为实测 dispatch（与 P121 §4 口径一致）。
