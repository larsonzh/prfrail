# P115 报告：`S2-MANAGED-IDENTITY`（S2 受管身份落地 · guard 令牌派生与观测受管身份化 · 停于 ⑩ 不提交）

- 切片：`S2-MANAGED-IDENTITY`（P115）· 分级 `[SLICE]` · 规模 M · 类型 = 实现（行为变更）· 中高风险
- 日期：2026-12-08 · 主控 = `DeepSeek V4 Pro (deepseek)` Max（§13.1.8 第 1 类同轮授权升档、全程一档）
- 角色链：①⑤ 1+1+1 · ②③⑧ Flash · ⑥ 3/3 · ⑦ Sol 1+3+1 + Neon 1 · 盲审 1 · 探针 0

## 1 结论摘要

- **目标达成**：guard 受管身份派生（A1 dedicated + B1 restricted）与观测受管身份化落地，双平台测试绿。
- **解锁边界**：本片不解锁 S-G1 / S-G8（ADR-044 附条件 (c) 延续，生产装配仍以 current 调用）。
- **读数**：R = 0、D = 0；探针 0；⑦ 额度用满 + 授权例外收窄 1（Sol 主读 1+3+1、Neon 交叉 1）、盲审 1、⑥ 3/3、⑤ 1+1+1；A1 双腿提升补跑双绿（2026-12-09）。

## 2 停点 1 裁定转录

| 项 | 裁定 | 落点 |
|---|---|---|
| a | A1 = `LogonUserW(BATCH)` 主令牌 + operator Credential Manager（target = `proofrail/agent-runner`）；A1 与 B1 同片；S4U / 服务令牌否定；A2 仅枚举、fail-closed | `deriveDedicatedToken` / `deriveRestrictedToken`（`process_windows.go`） |
| b | `ProcessSpec.Identity` 嵌套闭集、零值 = current；派生失败 wrap `ErrSpawnOwnership`、绝不回落；Windows 换 `CreateProcessAsUserW`；观测 = 真实令牌 impersonate 探测；观测面 API 带缝、生产仍 current | `process.go` / `process_windows.go` / `agent_runner_policy_write_guard_windows.go` |
| c | B1 零机器改动常跑；A1 真实本地账户成对 apply/revert、缺席即 `t.Skip`；预检先行 | 四个测试件（`process_identity_windows_test.go` / `process_identity_linux_test.go` / `agent_runner_policy_write_guard_identity_windows_test.go` / `agent_runner_policy_write_guard_seam_windows_test.go`）+ `03-precheck.md` |
| d | `[SLICE]`，不挂试点指标；⑦ 深度档只确认不改 | 台账 P115 段 |
| e | 模型与轮次确认，不得中途升档 | 本报告 §4 |
| R1 | 凭据不回显不落盘，轮换说明入报告 | §6 |
| R2 | 平台单测先行 + ⑦ 深度档审句柄语义 | 新测试件 + §4 |
| R3 | 成对纪律 + skip | 测试夹具 |
| R4 | 预检 + 明确报分类 | `03-precheck.md` |

## 3 实现与测试

- **交付面**：`internal/guard/` 与 `internal/adapters/` 的八个 `.go` 修改（`process.go` / `process_windows.go` / `process_linux.go` / `process_unsupported.go` / `agent_runner_policy_write_guard.go` / `agent_runner_policy_write_guard_windows.go` / `agent_runner_policy_write_guard_unix.go` / `agent_runner_policy_write_guard_other.go`）与四个测试件（新）。
- **关键机理**：
  - `IdentityKind` / `ProcessIdentitySpec` / `ProcessSpec.Identity` 闭集 `current` / `dedicated` / `restricted` / `appcontainer`，零值 = current，既有调用面零改动。
  - `deriveManagedIdentityToken`：dedicated = `CredReadW` + `LogonUserW(BATCH)`；restricted = `CreateRestrictedToken` 闭集语义（restricting 仅 Everyone / Users / LOCAL，deny-only 并集）。
  - `start` 按 kind 分支 `CreateProcessW` / `CreateProcessAsUserW`；Job 锚、挂起创建、环境与句柄纪律不变，令牌句柄创建即关。
  - 观测：受管主体 `DuplicateTokenEx` + 专用 goroutine + `runtime.LockOSThread`，impersonate 逐项探测后 `RevertToSelf`；revert 失败不解锁线程（线程随 goroutine 终止）。
  - 导出身份入口 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`，绑定校验（类型 / 账户 SID / restricting 集合相等 / deny-only Administrators）。
- **③ 结论**：r1 `TEST: PASS WITH FINDINGS`（F-1..F-5）→ 复验 `TEST: PASS`；整改轮次五轮（02b / 02c / 02d / 02e + 小修轮）。

## 4 审查链记录

| 环 | 轮次 | 结论 |
|---|---|---|
| ⑤ | 1+1+1 | `PRE-REVIEW: PASS` → `RE-PREVIEW: PASS`；+1 收窄（额度例外）→ `RE-PREVIEW: PASS` |
| ⑥ | 3/3 | r1 `FINDINGS`（四个 Medium）→ r2 `PASS`；r3 `FINDINGS`（清理注册序 Medium，已闭合） |
| 盲审 | 1 | `FINDINGS`（一个 Medium + 一个 Low）→ ⑦ r1 Section C 判定 = 裁定边界内 / 本片无并发写面 |
| ⑦ Sol | 1+3+1 | r1 `FINDINGS`（1 High + 6 Medium + 1 Low）→ r2 `FINDINGS`（两个 Medium）→ r3 `FINDINGS`（两个 Medium）→ r4 `PASS`；+1 收窄（额度例外）→ `RE-REVIEW: PASS` |
| ⑦ Neon | 1 | `FINDINGS`（4 High + 5 Medium + 5 Low，并入 FIX-3 处置） |

- **额度例外授权登记（用户 2026-12-09 同轮，仅限本片、不得作先例）**：
  - ⑤ +1 收窄读（仅 A1 夹具修复增量 + 前轮发现；ADR-050 同类口径）——四要素：裁决人 = 用户；日期 = 2026-12-09；理由 = A1 提升补跑两腿 1326 后的夹具修复轮需预审覆盖；依据 = 用户 2026-12-09 裁定 3。同类计数 = ⑤ 第 2 例（挂账 §7.5 修订片输入）。
  - ⑦ +1 收窄读（仅修复 diff + 前轮发现 + 机械读数；模型 = `GPT-6.2 Sol (copilot)` Max）——四要素：裁决人 = 用户；日期 = 2026-12-09；理由 = ⑦ 额度已用尽（Sol 4/4 + Neon 1/1）、修复轮需终审覆盖；依据 = §7.5 表后句 + §7.8.3 用户授权例外行 + 用户 2026-12-09 裁定 3。同类计数 = ⑦ 第 5 例（挂账 §7.5 修订片输入）。

转录口径：以下为 `04-reviews/06-independent-scan-r2.md` 中 ⑥ 五段与结论行的逐字转录，围栏外文字不入转录。
```sixstage
## Section A
Read-only closure scan covered the three implementation diff hunks and all three requested test files. No edits made.

## Section B
- **M-6.1 Closed:** `TestManagedIdentitySpawnPlanKindBasedWindows` asserts empty/current uses `CreateProcessW`, while restricted/dedicated with a zero handle return `ErrSpawnOwnership` and `"returned no token"` ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L271)). `TestStartManagedDedicatedNeverFallsBackWindows` confirms no process or spawn hook ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L356)).
- **M-6.2 Closed:** `TestDeriveManagedIdentityTokenRestrictedCustomSIDsWindows` pins mandatory-plus-caller/custom SID unions ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L173)). `TestManagedSidAndAttributesDeduplicatesWindows` asserts canonical dedupe, and the invalid-SID test requires `ErrSpawnOwnership` ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L235)).
- **M-6.3 Closed:** Account mismatch, unusable secret, missing credential, and logon failure branches are explicitly pinned ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L602), [process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L626), [process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L658)). Dedicated success asserts the derived token SID equals the real account ([process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L788)).
- **M-6.4 Closed:** Both new seam tests pass. They assert `ErrManagedAgentPolicyWriteProof`, empty digest, and the impersonation/revert-specific error text ([agent_runner_policy_write_guard_seam_windows_test.go](internal/adapters/agent_runner_policy_write_guard_seam_windows_test.go#L23), [agent_runner_policy_write_guard_seam_windows_test.go](internal/adapters/agent_runner_policy_write_guard_seam_windows_test.go#L49)). Existing closed-handle, duplicate-denied, and non-token subject tests also pass.

## Section C
No NEW Medium+ finding was introduced by the changed hunks or new helper/seam test files.

## Section D
- `gofmt -l .`: pass, no output.
- `go vet ./internal/guard/ ./internal/adapters/`: pass.
- `go test -count=1 ./internal/guard/... ./internal/adapters/...`: pass.
- Verbose M-6 tests: all executable M-6 assertions passed. Environment-dependent skips are classified for missing `SeIncreaseQuotaPrivilege`, `SeBatchLogonRight`, and `SeImpersonatePrivilege`.

## Section E
The closure is real and mutation-discriminating. Host-only success-face tests remain correctly skipped rather than converted into false passes.

INDEPENDENT SCAN: PASS
```

## 5 变更概要与自由度

- **改动路径集**：`internal/guard/` 四改两新；`internal/adapters/` 四改两新；台账一对（P115 段，⑧b 回写）。
- **F-0**：临时件于步骤 0 落 `tmp/P115-S2-MANAGED-IDENTITY/`，⑧a 迁入证据包固定路径；in-bounds（基线占位）。
- **F-2**：观测面 API 形状偏离——设计为 `ProcessIdentitySpec` + probe 测试缝，实现为导出入口 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(..., spec, token)`（令牌句柄参数，0 = 本进程身份）；已登记、经 ⑦ r4 确认在裁定边界内。

## 6 环境限制与如实声明

- 本机 = 非提升令牌：`SeImpersonatePrivilege` / `SeBatchLogonRight` / `SeAssignPrimaryTokenPrivilege` / `SeIncreaseQuotaPrivilege` 四特权全缺。
- **B1 全链本机实跑**：含 `CreateProcessAsUserW` 实跑 `TestStartManagedRestrictedIdentityWindows` PASS（断言 `restricted-ok` 输出）。
- **A1 双腿提升补跑双绿（2026-12-09）**：dedicated 派生成功面 PASS（derivedSID == accountSID）+ A-neg(A1) 守恒反例 PASS（REFUSED + digest 非空），无 SKIP、exit 0/0、`pfrail_t_` 残留 0；输出归档于证据包 `a1-elevated/` 四件。修复背景：首轮提升补跑两腿 1326 → 夹具修复轮（NetUserAdd 替代 net.exe 管道），详见方案书 §12。
- Linux 半面：本机 `GOOS=linux go vet` 交叉编译通过；执行面待 CI ubuntu 腿（本树未提交，CI 尚未运行）。
- **A1 凭据轮换**：责任 = operator；target `proofrail/agent-runner`；凭据不回显、不入日志 / 配置 / 仓库；轮换 = operator 经 Windows 凭据管理器更换 generic credential 即生效，无需改动代码。
- 测试缝（生产值不变、已注释标注）：`managedCredentialTarget` / `managedPolicyImpersonateFn` / `managedPolicyRevertToSelfFn` / `managedPolicyUnlockThreadFn` / `managedPolicyImpersonationLevelFn` / `managedCredentialWipeHook`。

## 7 机械读数与门禁

- 三作用域：`tree` / `index` 整改后复跑 `TOTAL_FAIL=0`、`ci` `TOTAL_FAIL=0`（首跑 3 项 FAIL = G2 占位句 / G5(d) 围栏缺代码件 / G8-b 元数据行，均就地整改并复跑清零）。
- SELFTEST：`PASS 820/820`（本片零改动 `tools/gates/**`）。
- 双语六形状：两文件行数相等且标题行号序列 / 加粗 / 管道 / 空行 / 反引号逐项相等。
- numstat 对称：台账对与报告对逐对相等（以 `git diff --cached --numstat` 为准）；`G4b` 差集 `unknown=[]`（新增字全部在语料内）。
- ⑧c 全树编码：`tracked=5911 text=5821 binary=90`；本片变更集违规 0；证据包豁免 36；历史遗留 1（`docs/validation/t025-operator-interaction.md` 双 BOM，非本片引入、如实登记）。

## 8 边界零触声明

- 零改动：`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.95）/ `docs/CONTRACTS{,_EN}.md` / `schemas/` / `docs/validation/s1-exit{,_EN}.md` / `docs/ADR_REGISTER{,_EN}.md` / `docs/SECURITY.md` / `docs/DEV_PLAN{,_EN}.md` / `docs/t027/CHECKLIST_v97` 及更早 / `tools/gates/` / `internal/console/` / `.github/` / `go.mod`。
- 冻结不追改：P112 / P113 / P114 报告对与证据包；`internal/console` 零 diff 经审查链三方独立确认。

## 9 回写核对

- 台账：已回写（P115 段状态 + 双语完成记录，含 2026-12-09 补记）。
- 报告：本件。
- ADR：不适用（本片无新 ADR）；DEV_PLAN：不适用（S2 片不回写）。
- 提交与 CI：主提交 `b05167f`（`feat: land the S2 managed identity token derivation and subject-aware observation`，变更集 50 件）已推 origin/main（SSH，未推 gitee）；CI run `48168826657` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`TOTAL_FAIL=0`、`GATE REPORT scope=ci changed=50`；包级 ok：ubuntu Test adapters / console / guard + Race 三包、windows Test 三包，`FAIL` 0）。回填提交自身 run 仅观察、不新增提交（§11.2）。

## 10 artifacts

```artifacts
internal/adapters/agent_runner_policy_write_guard.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_other.go	repo
internal/adapters/agent_runner_policy_write_guard_seam_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_unix.go	repo
internal/adapters/agent_runner_policy_write_guard_windows.go	repo
internal/guard/process.go	repo
internal/guard/process_identity_linux_test.go	repo
internal/guard/process_identity_windows_test.go	repo
internal/guard/process_linux.go	repo
internal/guard/process_unsupported.go	repo
internal/guard/process_windows.go	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/00-briefing.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/01-arch-design.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02-implementer-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02-stop1-candidates.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02b-fix-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02c-fix3-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02d-fix4-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02e-fix5-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/02f-a1-fix-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03-precheck.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03-tester-report.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03b-tester-retest.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/03c-a1-retest.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/05-pre-review-r3.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-blind-review.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r3.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r4.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-final-review-r5.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/04-reviews/07-neon-cross-check-r1.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/adapters-a1-neg.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/adapters-exit.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/guard-dedicated-success.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/a1-elevated/guard-exit.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/MANIFEST.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/SHA256SUMS.txt	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/freedom-list.md	repo
docs/validation/evidence/P115-S2-MANAGED-IDENTITY/input-list.md	repo
docs/validation/s2-managed-identity.md	repo
docs/validation/s2-managed-identity_EN.md	repo
```

DOCS: DONE