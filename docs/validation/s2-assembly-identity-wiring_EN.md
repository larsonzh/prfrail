# P123 report: S2-ASSEMBLY-IDENTITY-WIRING (assembly identity wiring · stopping at ⑩ without committing)

- Slice: `S2-ASSEMBLY-IDENTITY-WIRING` (P123) · class [SLICE] · implementation (assembly identity wiring) · size M+ · medium-high risk
- Date 2026-12-15 · orchestrator = `DeepSeek V4.1 Flash (deepseek)` Max, one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `58f9298` · directive v1.96 not bumped
- Role chain: ①⑤ `DeepSeek V4 Pro (deepseek)` · ②③⑧ `DeepSeek V4.1 Flash (deepseek)` · ⑥ `MAI Code 2 Flash (copilot)` · blind `GPT-5.3-Codex (copilot)` standard tier · ⑦ main `GPT-6.2 Sol (copilot)` Max · ⑦ cross `Gemini 4 Neon (copilot)` Extra High · GLM `GLM-5.3-Flash (glm)` ×3 · probes 0
- Boundary: this slice only wires the P1 assembly half; S-G8 stays blocked; revalidation waits for the next slice

## 1 Conclusion summary

- Plan A full-chain identity pass-through landed: `AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `agent_runner_pinned_cli.go` `guard.StartManaged` `ProcessSpec.Identity`; SID slices are deep-copied at every hop.
- Zero value = current keeps backward compatibility: production assembly sets no `Identity`, and the existing current path is byte-for-byte unchanged.
- guard derivation / observation / refusal semantics unchanged; no CLI flag, and `FrozenSpawn` / `checkPinnedVersion` / `observeDomain` unchanged.
- Verification: P115 regression all green, A1 elevated leg 7/7 PASS (zero residue), `go test -count=1 ./...` 15 packages ok with 0 FAIL; `gofmt` / `go vet` / `GOOS=linux go vet` / `GOOS=linux go build` all green.
- Review chain all green: ⑤ pre-review PASS, ⑥ independent scan PASS, blind review PASS, ⑦ Sol r1 FINDINGS → r2 PASS, Neon cross-review PASS; no Medium+ left.
- No claim of S-G1 / S-G8 unlock: this slice only wires the P1 assembly half; S-G8 stays blocked; revalidation waits for the next slice.
- Probes 0, no VM, no proxy; this slice stops at ⑩ without commit or push.

## 2 Stop-1 ruling transcription (user, 2026-12-15)

| Candidate | Ruling content |
|---|---|
| a wiring design form | adopt Plan A: the complete `guard.ProcessIdentitySpec` passes through `AgentRunnerCLIOptions` → `AgentRunnerProcessConfig` → `chain.AgentRunnerLaunchRequest` → the `agent_runner_pinned_cli.go` `ProcessSpec` literal, with SID slices deep-copied at every hop; accept `internal/chain` in the blast radius (acyclic, documented direction); accept the complete Spec (not only Kind); accept no CLI flag, production default current, and `FrozenSpawn` not freezing identity (residual risk recorded truthfully); R-1 is not judged as a stop condition ① (calibration disclosure, same caliber as P114 FINDINGS) |
| b test face | adopt the test list: T-C1/C2, T-D1/D2, T-L1 (B1 restricted real spawn) and T-L2 (cross-platform refusal face; the direct guard against an operator-token launch if `:306` drops `Identity`) are mandatory; T-C3 (appcontainer fail-closed) is decided by the implementation round by feasibility; the existing console/adapters/guard full regression + the P115 A1/B1 list rerun + `GOOS=linux` `go vet` / `go build` are mandatory; Q2 executable form stays with the implementation round / ③⑤ |
| c blast radius | confirm the blast-radius closed set (5 production files / 3 packages + 2 new test files + at most 2 minor extensions) and the zero-change list (directive / contract / schema / fixtures / gate table / SECURITY / README / snapshots / historical items / ADR_REGISTER / tools/gates / go.mod / sessbridge); size caliber M+ |
| d elevated leg | confirm the elevated-leg command pack (7 dedicated tests; criteria = ok=true, zero SKIP, exit 0/0, zero pfrail_t_ residue, zero credential residue); execution timing = after the implementation round and before ⑧b, run once by the user and returned; agree not to add a dedicated assembly-level test (proof boundary recorded truthfully) |
| e pilot and models | confirm non-pilot, no deferral (ADR-051 dual track ①), no tier upgrade, no extra round; model rounds locked as stated in the start message |
| discipline | after the ruling proceed unattended along ② → ③ → ④ → ⑤ → ⑥ → blind review → ⑦ (Sol 1+3 + Neon cross 1, both legs in the same round) → ⑧a → ⑨ → ⑧b → ⑧c → ⑩; at ⑩ report the "2 commits + 2 pushes" authorization (origin SSH only, never gitee) |

## 3 Change summary and code anchors

| File | Anchor and change |
|---|---|
| `internal/chain/agent_runner_launcher.go` | adds the `internal/guard` import (`:7`); `AgentRunnerLaunchRequest.Identity` at `:42` (zero value = current, additive field) |
| `internal/adapters/agent_runner_replay_dispatcher.go` | `AgentRunnerProcessConfig.Identity` at `:50`; deep-copy helper `copyAgentRunnerProcessIdentity` at `:56`; dispatch launch identity at `:222` |
| `internal/console/runtime_agent.go` | `AgentRunnerCLIOptions.Identity` at `:71`; deep-copy helper at `:1507`; run request identity at `:1535`; `agentRunnerProcessConfig` at `:1660` and `agentRunnerBindTasks` call at `:1674` |
| `internal/adapters/agent_runner_pinned_cli.go` | `guard.StartManaged` `ProcessSpec` identity at `:306` (`copyAgentRunnerProcessIdentity(launch.Identity)`) |

- Production closed set = 4 files / 3 packages (`internal/console`, `internal/adapters`, `internal/chain`); `internal/console/cli.go` unchanged, no CLI flag added.
- Test closed set: 2 new test files with 7 test functions — console 3 (T-C1, T-C2, binding seam `TestP123IdentityReachesBoundTaskProcessThroughAssembly`), adapters 4 (T-D1, T-D2, T-L1, T-L2).
- T-C3 not implemented (recorded truthfully): on this Windows host `PublicationDurability` is unproven, so `ExecuteAgentRunnerRun` refuses at `RecordRequest` before any spawn and cannot discriminate the identity wiring; the Linux execution face is unavailable locally; fail-closed is pinned by T-L2 and the P115 `TestDeriveManagedIdentityTokenRefusesUnsupportedKindsWindows`.
- Verified unchanged: `checkPinnedVersion` (`:1001` precheck call), `AgentRunnerPinnedCLIConfig`, `AgentRunnerFrozenSpawn`, `reconcileFrozenSpawn`, `internal/console/cli.go`, `observeDomain` in `internal/console/agent_runner_policy.go`, and `internal/guard/**`.

## 4 Backward compatibility, deep copy and fail-closed proof

- Zero value = current: with all four fields zero, guard takes the byte-for-byte identical operator-token path; `managedCurrentIdentityOptionsRefused` does not refuse the all-zero spec; every construction in the repo is a keyed literal, and production assembly still defaults to current.
- Deep copy: `DenyOnlySIDs` and `RestrictedSIDs` are deep-copied at every hop by `copyAgentRunnerProcessIdentity`, nil stays nil and a non-nil empty slice stays non-nil; no aliasing.
- fail-closed: validation is owned solely by guard and never falls back — Linux rejects every non-current kind, and Windows rejects appcontainer / unknown kind / underivable dedicated with `guard.ErrSpawnOwnership`; the assembly and launcher layers copy no criteria and hold no catch/fallback.
- Error chain and cleanup: `redactedLaunchFailure` preserves `Unwrap` and the fixed outer text; a refusal releases the launch slot and platform handles and writes no identity mirror.
- Residual risks (accepted and recorded):

| ID | Residual risk | Status |
|---|---|---|
| R-1 | `internal/chain` coupling / new import (acyclic, direction matches `ARCHITECTURE.md`) | Accepted (stop-1 ruling a) |
| R-2 | no CLI flag, production stays current by default; the real managed-identity dispatch selection face waits for the next slice | Accepted (scope boundary) |
| R-3 | precheck `checkPinnedVersion` stays current while the run may use a managed identity | Accepted (existing asymmetry retained) |
| R-4 | `FrozenSpawn` does not freeze identity; a future live-resolved identity source must return to freeze and reconcile | Accepted (residual risk) |
| R-5 | Step 6b `observeDomain` still observes as current, so P2 stays blocked | Accepted (known gap outside scope) |
| R-6 | SID slice aliasing / shallow copy | Mitigated (deep copy every hop + mutation-isolation assertion) |
| R-7 | zero-value compatibility broken | Mitigated (keyed literals + zero-value tests + full regression) |
| R-8 | precheck and run dual spawn identity asymmetry | Accepted (low risk, no shared state) |
| R-9 | environment / test flake (B1 real spawn, A1 elevated) | Mitigated (P115 precedent + classified skip and user-elevated execution) |

## 5 Tests and verification

| ID | Test function | Package | Result |
|---|---|---|---|
| T-C1 | `TestP123IdentityZeroValueStaysCurrentThroughAssembly` | `internal/console` | PASS |
| T-C2 | `TestP123IdentityPropagatesToProcessConfigAndRunRequest` | `internal/console` | PASS |
| Binding seam | `TestP123IdentityReachesBoundTaskProcessThroughAssembly` | `internal/console` | PASS |
| T-D1 | `TestP123DispatcherCarriesIdentityIntoLaunch` | `internal/adapters` | PASS |
| T-D2 | `TestP123DispatcherZeroIdentityLaunchesCurrent` | `internal/adapters` | PASS |
| T-L1 | `TestP123PinnedCLILauncherRestrictedIdentitySpawnWindows` | `internal/adapters` | PASS (Windows; SKIP on non-Windows) |
| T-L2 | `TestP123PinnedCLILauncherAppliesTheLaunchIdentity` | `internal/adapters` | PASS (Windows; Linux branch to be evidenced by CI) |

- Raw readings: console focused 3 PASS; adapters focused 4 PASS; L1/L2 `-count=3` 6 PASS; P115 B1 non-elevated 8 PASS; adapters observation 7 PASS + 1 SKIP out of 8 (reason: `a local probe account cannot be created on this host: the operator token is not an elevated local administrator`).
- Full readings: `go test -count=1 ./...` 15 packages ok with 0 FAIL (4 more packages have no tests); `gofmt -l .` empty; `go vet ./...`, `GOOS=linux go vet ./...`, `GOOS=linux go build ./...` all exit 0.
- T-L1 note: the Windows restricted real spawn, stdout, stop and handle release are covered; the `restricted-ok` echo does not itself prove the token shape, and identity discrimination is carried by T-L2.
- T-L2 note: the qualified account `p123-probe\qualified` is deterministically refused on both Windows and Linux; the unwrapped-chain assertions cover `errors.Is(guard.ErrSpawnOwnership)`, the fixed redacted text, no `on spawn hook:`, and no handle / no identity mirror.
- T-C3 not implemented: same reason as §3 (unproven durability refuses before spawn; fail-closed is pinned by T-L2 and P115).
- A1 elevated leg (user executed once): `elevated-summary.json` = `{"ok":true,"exit":0,"pass":7,"skip":0,"fail":0,"residualUsers":"","residualCreds":""}`; `guard-a1.txt` is `ok internal/guard (SKIP 0)` with 7 PASS.
- Linux execution evidence: this host only completed the `GOOS=linux` cross vet/build compilation face; Linux execution is to be evidenced by the CI ubuntu leg after authorized commit (recorded truthfully, not claimed as passed).

## 6 Review chain record

| Step | Carrier | Rounds | Conclusion |
|---|---|---|---|
| ⑤ pre-review | `DeepSeek V4 Pro (deepseek)` | r1 | `PRE-REVIEW: PASS`; 0 Medium+; L-1 input-package truncation remediated by regenerating the full input package; L-2 Linux runtime to CI; N-1 to N-3 notes |
| ⑥ independent scan | `MAI Code 2 Flash (copilot)` | r1 | `INDEPENDENT SCAN: PASS`; 0 findings; 4 `UNCOVERED` statements |
| blind review | `GPT-5.3-Codex (copilot)` standard tier | r1 | `BLIND REVIEW: PASS`; no substantive findings |
| ⑦ main | `GPT-6.2 Sol (copilot)` Max | r1 + r2 | r1 `FINAL REVIEW: FINDINGS` (2 Medium, both test-only) → ③b test fix → r2 `RE-REVIEW: PASS` (both CLOSED) |
| ⑦ cross | `Gemini 4 Neon (copilot)` Extra High | r1 | `CROSS-REVIEW: PASS`; 0 Critical/High/Medium/Low; 3 Notes |
| GLM batches | `GLM-5.3-Flash (glm)` | batch1 / batch2 / batch3 | batch1 wiring-facts check COMPLETE; batch2 criteria-chain check COMPLETE; batch3 bilingual mirror comparison done |

- Both ⑦ r1 Medium findings are test reliability issues (T-L1 wait and handle reclamation, T-L2 identity-derivation discrimination); ③b changed only the test file, and ⑦ r2 closed both; production code unchanged.
- ⑥ independent scan ran against the pre-⑦-fix snapshot; ⑦ r2 reviewed the only test fix, with no production change.

| ⑦ r1 finding | Severity | Closure evidence |
|---|---|---|
| Finding 1: T-L1 wait and handle reclamation | Medium | ③b changed to a bounded `WaitAgentRunnerProcess` wait, natural-exit assertions and Stop before log read; ⑦ r2 CLOSED |
| Finding 2: T-L2 identity-derivation discrimination | Medium | ③b switched to the fixed qualified account `p123-probe\qualified` and whole unwrapped-chain assertions (excluding `on spawn hook:`); ⑦ r2 CLOSED |

- The fence below is the verbatim ⑥ independent-scan original (not rewritten inside the fence):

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

## 7 Boundary no-touch and scope closed set

- Production closed set: 4 production files / 3 packages (`internal/console`, `internal/adapters`, `internal/chain`) + 2 new test files + the step-0 ledger pair; `internal/console/cli.go` unchanged (no CLI flag).
- Protected files unchanged: `docs/DELIVERY_DIRECTIVE{,_EN}.md` (v1.96), `docs/CONTRACTS{,_EN}.md`, `schemas/`, contract fixtures, `docs/validation/s1-exit{,_EN}.md` (gate table), `docs/SECURITY.md`, `README.md`, `docs/t027/CHECKLIST_v103{,_EN}.md` and earlier snapshots, P112–P122 reports and evidence packs, `docs/ADR_REGISTER{,_EN}.md`, `tools/gates/`, `go.mod`, and the sessbridge repository.
- Gate-table protected hashes (measured in `02-change-scope.txt`, diffBytes=0): `docs/validation/s1-exit.md` = `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc`, 10221 bytes; `docs/validation/s1-exit_EN.md` = `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`, 11792 bytes.
- Hashes and zero diff for the remaining protected files are in `docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/02-impl/02-change-scope.txt`.

## 8 Mechanical readings and gates

- Step-0 three-scope baseline: tree / index / ci all `TOTAL_FAIL=0`; step-0 `G4b unknown=[]` and `G6 TOTAL_FAIL=0`.
- ④ readings: `gate tree changed=8 TOTAL_FAIL=0`; `SELFTEST: PASS 849/849`.
- Post-⑦-fix Go readings: `go test ./internal/adapters/...` ok; `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./internal/adapters` exit 0.
- Final ⑨ three-scope readings are archived in `docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/09-gate-readings.txt` (three scopes, SELFTEST, Go and npm readings included).

## 9 Metering and accounts

- Probes 0: no real external call, no VM, no network proxy.
- Dispatch metering: ① 1; GLM 3 batches (batch1 / batch2 / batch3); ② 1; ③ 2 (r1 + ③b fix); ⑤ 1; ⑥ 1; blind review 1; ⑦ Sol 2 (quota 1+3, r1 FINDINGS → r2 PASS); Neon cross 1; ⑧ documentation 1.
- Accounts: `R = 0、D = 0`; review-chain remediations follow the existing precedent as a normal review loop and add no R or D.

## 10 Exception handling and deviations

- (a) ⑤ L-1 input-package selftest truncation: the trailing summary of `gate-selftest.txt` was truncated; the orchestrator regenerated the full input package before ⑥ as remediation; no impact on code or tests.
- (b) the ③b test-fix edit once existed only in the editor buffer and not on disk: the orchestrator detected the mismatch by disk readback, applied the same test-only changes to disk with an assertion script, then re-ran `gofmt` and the focused tests; ⑦ r2 closed both findings; no production change, no semantic drift, not counted as D or R.
- (c) both ⑦ r1 Medium findings were test-only, fixed via ③b and closed by ⑦ r2.
- (d) the A1 elevated leg was executed once by the user per ruling d and its evidence returned; 7/7 PASS with zero residue.
- Accounts: temporary-file D cumulative 0; `R = 0` (no gate / native failure; review-chain remediations add no R per existing precedent).

## 11 Write-back check

- The P123 section of the ledger `docs/t027/REMAINING_SLICES{,_EN}.md` is updated to ✅ closed with the completion record (2026-12-15).
- `docs/DEV_PLAN{,_EN}.md` P1.9 has the P123 bullet appended (same shape in both languages).
- Evidence pack `MANIFEST.md` and `SHA256SUMS.txt` are archived in the same round; `tools/gates/cjk-newwords.txt` unchanged.

## 12 Commit and CI

- Main commit `c0c9014` (feat, 37 files) pushed to origin (58f9298..c0c9014, SSH, not to gitee).
- CI run `49457110337` (head `c0c9014`, attempt 1) success on both legs: both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=37`, `TOTAL_FAIL=0`.
- Package-level ok: ubuntu Test 15 packages and Race 6 packages, windows Test 15 packages, FAIL 0; the ubuntu leg Contract fixtures ran 4 tests all green (`fixtureCount` assertion 157), while windows Race and Contract fixtures are skipped as usual per runner.os.
- The backfill commit is this commit (4 docs-only files: report pair §12 and ledger pair completion records); its own CI run is observed per §11.2 with no further commit.

## 13 Change list (artifacts)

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

## 14 Dispatch record

### Dispatch table

| Step | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① wiring proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PROPOSAL: READY | L592/b619486 |
| GLM batches | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 wiring-facts check COMPLETE; batch2 criteria-chain check COMPLETE; batch3 bilingual mirror comparison | batch1 L357/b337596; batch2 L359/b341458; batch3 L3228/b3293380 |
| ② implementation | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENTER: DONE | L922/b993266 |
| ③ testing | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: DONE (r1 + ③b fix) | r1 L1194/b1296588; ③b L2338/b2164698 |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | L1437/b1554131 |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | L1777/b1840627 |
| blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` | BLIND REVIEW: PASS | L1942/b1945357 |
| ⑦ final review main | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | FINAL REVIEW: FINDINGS (r1) → RE-REVIEW: PASS (r2) | r1 L2151/b2044427; r2 L2492/b2362357 |
| ⑦ final review cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: PASS | L2583/b2419195 |
| ⑧ documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE | L2895/b2758985 |

DOCS: DONE
