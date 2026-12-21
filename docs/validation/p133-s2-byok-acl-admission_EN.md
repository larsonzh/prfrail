# P133 Report: S2-BYOK-ACL-ADMISSION (BYOK/ACL provisioning and admission · implementation-type · stopped at ⑩ requesting commit authorization)

- Slice: `S2-BYOK-ACL-ADMISSION` (P133; source = v113 snapshot §4/§6 "main line A2 kickoff naming" + user naming on 2026-12-20) · classification [SLICE] · implementation-type · size M · medium-high risk (ACL security semantics / credentials / machine state)
- Date: 2026-12-20 to 2026-12-21 · master = `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `7b6c7d8` · directive v1.99 (not bumped) · SELFTEST 849/849 · three scopes measured before edits `TOTAL_FAIL=0` (tree / index changed=0, ci changed=2)
- Role chain: ①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` mandatory · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` mandatory ≥1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · blind review `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 (mandatory, +1 separately) · ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1+2 (plus one narrowed re-review r4/r5 each by user rulings A′/A″; the last was r5) + `Gemini 4 Neon (copilot)` Extra High cross-review 1 · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` dispatched · GLM batch assist `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · probes 0
- Environment: Windows host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, no `proofrail/agent-runner` credential, formal admission state file absent
- Bounds: zero gate-table change, zero CONTRACTS change, zero directive change (v1.99 untouched), zero schemas / fixtures (157) change, zero `tools/gates/**` criterion-body change; no unlock claim for S-G1/S-G8; no commit / push executed (stopped at ⑩ requesting the "2 commit + 2 push" authorization, origin SSH only, never gitee)

> **Global caliber note**: all conclusions in this report are factual records or transcripts of user rulings; line anchors are positioning hints only and disk text prevails; unexecuted items are attributed fail-closed and never passed off as passing; r5 remains `RE-REVIEW: FINDINGS`, and residuals are registered under user ruling A″ dual-track closeout path B, with no pass claim and no unlock claim.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | Implementation-type (ACL provisioning and admission execution + BYOK secret leg provisioning; zero gate-table / contract / directive change); M medium-high risk; `[SLICE]`; non-pilot, no deferral |
| Implementation landed | 13 code/test/script/ledger paths (admission-state Go validation and Windows read, C1 gate wiring, PS state installer, elevated ACL/admission proof test, ledger sync); new `managed_agent_local_account_proof_windows.go` is only a local SAM account-proof wrapper, coverage in §3.1 / §4 |
| Three-stage boundary | ① ACL provisioning → ② admission proof → ③ clearing P127 ②; `agentRunnerManagedProvisioningAdmissionInEffect` is true only for dedicated with subject-bound valid state; ③ remains structurally false and C1 still refuses non-current (necessary but not sufficient, no unlock claim) |
| Stop point 1 | User real ruling 2026-12-20: five items adopted + ② gate subject-binding addendum; A1 elevated leg and BYOK secret leg executor = user; formal state and BYOK credentials listed as declared persistent machine state |
| Formal review | ⑦ Sol r1–r3 and Neon r1 reported Medium+; user ruling A′ added narrowed r4 and registered ⑥ r3 High as RESIDUAL; r4 reported 4 Medium + 1 Low; fix12 class-level sweep; user ruling A″ added the last narrowed r5 |
| r5 conclusion | `RE-REVIEW: FINDINGS` (r4 five points all closed; r5 leaves 3 Medium + 1 Low + 1 new-category residual); per A″ path B the residuals are registered item by item, no further round, no unreviewed post-r5 code change |
| Uncovered legs | Elevated ACL/admission proof leg and BYOK secret leg are UNCOVERED (user-executed); in this session `TestP133AdmissionProofWindows` SKIP; formal admission state file absent; ② production remains false |
| Gate table handling | zero gate-table change (`docs/validation/s1-exit{,_EN}.md` read-only cited, zero rewrite); no gate unlock claim, no self S-G ruling |
| Closure | stop at ⑩ requesting the "2 commit + 2 push" authorization (main commit + directive §11.2 docs-only backfill commit); this slice did not commit or push |

## 2 Stop point 1 ruling transcript

| Candidate | Ruling (user 2026-12-20) |
|---|---|
| a implementation plan | adopted the whole ① proposal: reuse `p116-acl-lib.ps1` as the single ACL write path, the four-slot deny matrix, admission proof collection and `:1` digest sealing, BYOK five-key provisioning (secret leg first), ② structural truth persistence and necessary-but-not-sufficient wording; addendum requires the ② gate to verify state `subjectAccount` / `SID` matches the selected non-current `spec.Account` (mismatch ⇒ false, fail-closed), with R7 sharing the same check |
| BYOK acceptance caliber | parent-env five-key `PRESENT=True` is not required; validate through the profile + SecretStore path (`secret status` + `ProofRail/byok/` count >0 + `validate` passes); the `COPILOT_MODEL` key-name difference is recorded as a finding without production code change |
| b / c doc sync | adopted bilingual equivalence/conservation plan and blast-radius list: report pair + evidence pack + ledger + DEV_PLAN P1.9 + ADR as needed; gate-table zero-change declaration; zero contract / schema / directive change |
| d environment | Windows host, no VM / proxy, probes 0; A1 elevated leg and BYOK secret leg executor = user; formal admission state file and BYOK credentials/config are declared persistent machine state, not cleaned by ⑧c and listed in the report; real-tree deleted after revert zero-difference |
| e pilot and rounds | no `[PILOT]`, non-pilot without deferral; ⑦ locked to Sol Max 1+2 + Neon cross-review 1; budget and rounds unchanged; stop-point principle unchanged |
| Stop-and-report boundary | touching the literal text of directive v1.99 / CONTRACTS / schemas / fixtures 157 / `tools/gates/**` stops and reports |

## 3 Implementation plan and landing

### 3.1 Admission state and C1 gate wiring

- **State location and format**: Windows fixed path `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`; schemaVersion 1, read bound 256 KiB + 1; fields include `schemaVersion` / `takenAtUtc` / `subjectAccount` / `subjectSid` / `kind` / `runRoot` / two observation-domain digests / four slot results / `tokenBinding` / `refusal`.
- **Strict decoding**: rejects BOM, non-UTF-8, multiple top-level values, trailing content and duplicate keys at any nesting (Unicode SimpleFold, minimum-rune key); exact key closures at root, `tokenBinding` and `slotResults` elements; timestamp and Windows path closed-set regex; path comparison uses ASCII-only fold + Ordinal.
- **Subject binding**: `subjectSid` must be a local account SID and not the operator; `subjectAccount` resolves via SID to `subjectSid`, and the selected `spec.Account` resolution must equal the same SID; `agentRunnerManagedProvisioningAdmissionInEffect` accepts only `dedicated` with no SID options and no malformed account shape; malformed selections are refused before state read with zero reads.
- **C1 semantics preserved**: `current` zero value short-circuits with zero state reads; non-current evaluates the fixed ①→②→③ order and missing list; in `agentRunnerValidateIdentitySelectionWithPrerequisites`, ③ publication-durability proof remains structurally false, so even ② true still refuses non-current; no unlock claim.
- **New production wrapper responsibility and coverage**: `internal/adapters/managed_agent_local_account_proof_windows.go` exports only `RequireLocalManagedAgentAccountSID`, delegating to the P127-reviewed `managedPolicyRequireLocalAccountSID` for local SAM-domain account proof, adding no ACL write or state logic; covered in `internal/console/agent_runner_admission_state_windows_test.go` (operator SID, fake-domain SID, non-local account refusal and real adapter wiring, `:899-963`) and elevated leg `p133_admission_proof_windows_test.go:1738`; the non-Windows half is always false with compile-surface tests.

### 3.2 PowerShell state installer

- Path `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`; actions `-Set` (`-ProofPath` + `-WitnessPath` + optional `-StatePath`), `-Clear`, `-Status`; `-WitnessPath` is only valid with `-Set` and is required.
- Strict custom recursive JSON parser (no `ConvertFrom-Json`); bounded single-stream read with handle final-path binding (ASCII fold + Ordinal); duplicate keys rejected by scope / case / Unicode SimpleFold; timestamp and path closed sets, four-slot relations, subject SID and local-user exact match, witness `proofSha256` binding and eight all-true booleans.
- Handle-bound write: `P133.PathBinding` validates the parent directory handle final path / non-reparse, `NtCreateFile` creates a temp file relative to the parent handle, `FlushFileBuffers`, `NtSetInformationFile(FileRenameInformation, ReplaceIfExists=1)` performs atomic replacement; failure cleanup is handle-bound; `-Clear` uses `DeleteVerifiedFile`; a missing parent is refused directly without creating any directory or file; pending bytes receive the same bounded validation before replacement; no path-level `Remove-Item` / `New-Item` / `File.Replace` / `File.Move`.
- Encoding: UTF-8 BOM + LF; PS 5.1 and pwsh 7 parse OK; this session ran contract tests only under `%TEMP%` / repository `tmp/` temporary paths and did not install formal state.

### 3.3 Elevated ACL/admission proof and user legs

- `TestP133AdmissionProofWindows` requires explicit opt-in `PROOFRAIL_P133_ELEVATED_ADMISSION=1` and elevated administrator; without opt-in or elevation it SKIPs; checks presence of the dedicated `proofrail/agent-runner` credential; creates an exclusive per-run real tree and output directory, claims ownership by writing a marker verbatim (r5 notes the marker claim does not yet use `O_EXCL`, registered residual), performs four-slot ACL seal, two idempotent applies, `:1`/`:2` observation, two refusal injections, revert zero-difference and zero-residue checks, and only then writes the transient witness in Step 7 and invokes `-Set` / `-Status`.
- **UNCOVERED**: this session is non-elevated, does not opt in, and has no dedicated credential, so the elevated leg SKIPs; the user runs it via `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/README.md` and `run-elevated.ps1`.
- **BYOK five-key leg UNCOVERED**: `COPILOT_PROVIDER_TYPE`, `COPILOT_PROVIDER_BASE_URL`, `COPILOT_PROVIDER_API_KEY`, `COPILOT_PROVIDER_MODEL`, `COPILOT_PROVIDER_WIRE_API`; the user validates through `prfrail secret set` + `secret status` + `validate`; no secret values enter evidence; this slice changes no production code.
- **Declared persistent state**: formal admission state file (absent in this session) and BYOK credentials/config (user-executed) are stop-point-1 declared retained items, not cleaned by ⑧c and listed in the report; real-tree deleted after revert zero-difference.
- **R6/A3 boundary pinned**: the state file represents machine-level admission evidence, not per-run tree provisioning or a runtime lease; ② structural truth must not be read as run-level or publication-durability readiness.

## 4 Local validation and mechanical readings

| Item | Reading |
|---|---|
| Format / build / static checks | `gofmt -l .` empty; `go build ./...` exit 0; `go vet ./...` exit 0; `GOOS=linux go vet ./...` exit 0 |
| Contract tests | `go test ./internal/adapters -run TestP133AdmissionStateScriptContractWindows -count=1 -v` PASS (fix12 reported 342.053s; final focused rerun `-timeout 20m` PASS, `05-gates/04-p133-script-contract-final.txt`, 530.81s; includes missing-parent refusal, precomposed/decomposed combining-character path refusal, handle-bound overwrite, witness digest timing regression) |
| Elevated leg / witness unit | `TestP133AdmissionWitnessForDigestWindows` PASS; `TestP133AdmissionProofWindows` SKIP (not opted in, non-elevated, by design); formal state file absent |
| Console tests | `go test ./internal/console -count=1` ok (fix12 reported 18.253s; includes C1, subject binding, strict decoding, production parsing chain, etc.) |
| Full tests | `go test -count=1 ./...` final rerun exit 0 (adapters 544.210s / console 49.184s / gates 7.943s, log `05-gates/04-go-test-final-rerun2.txt`); the first full rerun was interrupted by the adapters package default 10-minute timeout (PS contract test time plus concurrent load); the known DR-6 flake once hit gates in the first full run (adapters / console both green, see §12) |
| Contract fixtures | `tools/contracts npm test` exit 0, 4/4 pass, fixtureCount=157 assertion (`05-gates/04-npm-contracts-final.txt`) |
| Formal state | `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` absent (`formal_state_exists=false`); ② production remains false |
| Temporary files | only `tmp/P133-S2-BYOK-ACL-ADMISSION/` (cleaned at ⑧c) and `tmp/gates-cache`; no root residue |

## 5 Gate-table zero-change proof

| File | SHA256 | Bytes | LF count |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | 76 |

Five mechanical evidences: ① this slice's `artifacts` list excludes both paths; ② `git diff` and `git diff --cached` output for both paths are empty (⑨ writes `05-gates/gate-table-zero-change.txt`); ③ `git diff --name-only` and `git diff --numstat` exclude both paths; ④ ⑨ recomputes SHA256 / bytes / LF identity against the fixed baseline; ⑤ both paths are in the §10 zero-touch list and re-read at ⑨.

## 6 Review chain record

| Stage | Role | Carrier / model | Quota | Result |
|---|---|---|---|---|
| ① architecture plan | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: DONE` (implementation plan + stop point 1 five candidates) |
| Stop point 1 ruling | User | — | — | ruled (2026-12-20, five items adopted + subject-binding addendum; §2) |
| ③ fact check r1 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | mandatory ≥1 | `TEST: BLOCKED` (F-1 Medium: restricted could reuse dedicated state; fixed fix2) |
| ③ fact check r2 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | mandatory ≥1 | `TEST: DONE` (F-1..F-6 main items closed; Low L-1..L-3 recorded) |
| ③ fact check r3 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | mandatory ≥1 | `TEST: DONE` (L-1..L-3 closed; two Low notes handled in fix4) |
| ② implementation | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | mandatory | `IMPLEMENT: DONE` (r1 + fix1..fix12; fix12 = A″ class-level sweep) |
| ⑤ pre-review r1 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH FIXES` (4 Low + 2 Info; L-P1..L-P3 fixed fix5) |
| ⑤ pre-review r2 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS` (0 new findings) |
| ⑥ independent scan r1 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: FINDINGS` (1 High + 2 Medium; Medium fixed fix6) |
| ⑥ independent scan r2 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: PASS` (0 findings; verbatim transcript in the fence below) |
| ⑥ independent scan r3 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 (3/3 exhausted) | `INDEPENDENT SCAN: FINDINGS` (1 High: witness/state provenance forgeable by ordinary caller; registered RESIDUAL by user A′) |
| Blind review | `independent-reviewer` | `GPT-5.3-Codex (copilot)` regular tier | 1 (+1 separately) | `BLIND REVIEW: FINDINGS` (1 Major proof-witness binding + 1 Medium PS duplicate-key parity; fixed fix7) |
| ⑦ final review r1 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `FINAL REVIEW: FINDINGS` (3 High + 4 Medium + 1 Low) |
| ⑦ cross-review r1 Neon | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS` (2 High + 5 Medium + 2 Low) |
| ⑦ re-review r2 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `RE-REVIEW: FINDINGS` (1 High + 5 Medium + 2 Low) |
| ⑦ re-review r3 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 (exhausted) | `RE-REVIEW: FINDINGS` (4 Medium + 3 Low; fixed fix11a/fix11b) |
| ⑦ re-review r4 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | user A′ extra +1 | `RE-REVIEW: FINDINGS` (4 Medium + 1 Low; fix12 class-level sweep; r5 verified five closure) |
| ⑦ re-review r5 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | user A″ last +1 | `RE-REVIEW: FINDINGS` (r4 five closed; 3 Medium + 1 Low + 1 new-category residual; path B registration) |
| ⑧ documentation | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | dispatched | `DOCS: FINDINGS` (gaps disposed: R-4 table raw pipe, R-5 PS comment, exception-draft wording, r3 tester report and verbatim review missing notes, final-reading anchor; see `04-reviews/08-documenter.md`) |
| GLM batch assist 1–3 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×3 | batch1 anchors and evidence consistency / batch2 bilingual mirror / batch3 ledger and DEV_PLAN consistency (see `06-glm/`) |

> ⑥ independent scan r2 body transcript (from Section A; not rewritten inside the fence):

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无发现

## Section C
- 专用账户形状：选择面在 [agent_runner_identity_selection.go:117](internal/console/agent_runner_identity_selection.go#L117)拒绝空白、`\`、`@`；生产入口在 [runtime_agent.go:217](internal/console/runtime_agent.go#L217)于 Step 0 前调用，无落盘。Windows authorizer 在 [agent_runner_admission_state_windows.go:96](internal/console/agent_runner_admission_state_windows.go#L96)重复拒绝并在读取前返回零读。
- 本地 SAM SID：Go validator 在 [agent_runner_admission_state.go:288](internal/console/agent_runner_admission_state.go#L288)要求本地账户证明；Windows 接线复用 P127 [managed_agent_local_account_proof_windows.go:17](internal/adapters/managed_agent_local_account_proof_windows.go#L17)，并由 [agent_runner_policy_write_guard_windows.go:438](internal/adapters/agent_runner_policy_write_guard_windows.go#L438)校验本机 SAM 域 SID。PS setter 在 [Set-P133AdmissionState.ps1:239](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L239)用 `Get-LocalUser -SID` 精确绑定且拒绝操作员 SID。
- r1 输入中的零读、形状、非法状态、伪域 SID 和本地用户测试均与实现相符；`②` 报告的 console/adapters 测试、vet 和 build 读数未暴露反例。
- r1 Major：批准的 trust model 将 elevation、真实派生、`:1`/`:2` 和拒绝注入留给唯一提升测试，setter 保持字段校验和原子安装。提升测试在 [p133_admission_proof_windows_test.go:545](internal/adapters/p133_admission_proof_windows_test.go#L545)派生专用令牌，在 [p133_admission_proof_windows_test.go:845](internal/adapters/p133_admission_proof_windows_test.go#L845)观测两域，并在 [p133_admission_proof_windows_test.go:1095](internal/adapters/p133_admission_proof_windows_test.go#L1095)的 Step 7 后才调用 setter。

## Section D
- 删除专用账户形状守卫会使空白、`\`、`@` 与零落盘断言变红；删除 Windows 零读前置会使状态读次数断言变红。
- 删除本地 SAM proof callback 会使伪域 SID 的纯 validator 与 Windows live-proof 检查变红；删除 PS 的 `Get-LocalUser -SID` 精确匹配会使非本地 SID 测试变红。
- 删除或提前执行 elevated test 的 setter 调用会破坏生产证明时序断言；但 setter 本身不查 elevation 或派生令牌属已声明 trust-model 边界，不计入 SEVERITY。
- `UNCOVERED: 本只读重扫未实际执行 Windows elevation、真实专用账户派生或读取本机 LOCALAPPDATA；该句覆盖实 机证据缺口，不构成代码发现。`

## Section E
无法验证：本轮未运行本机实机提升测试，也未核验实际 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` 。若实机发现 malformed dedicated 账户仍到达状态读、伪域 SID 被本地 proof 接受、或 Step 7 在拒绝注入/回滚前调 setter，即可推翻本 PASS。

INDEPENDENT SCAN: PASS
```

## 7 Residuals, uncovered items and boundary registration

| ID | Severity | Location / item | Fact | Disposition |
|---|---|---|---|---|
| R-1 | **Residual (⑥ r3 High)** | `Set-P133AdmissionState.ps1` / `p133_admission_proof_windows_test.go` | witness/state provenance can be forged by an ordinary caller; setter does not independently verify elevation or managed-token binding | Recorded (user A′ ruling RESIDUAL; operator is trusted executor; formal state write surface elevated-only; ② true is not unlock; cross-model divergence retained on stricter side) |
| R-2 | **Medium (r5)** | `p133_admission_proof_windows_test.go:1887` | init directory, artifact and anchor writes do not call `requireOwnedTree` before modifying | Recorded (user A″ path B; test-side elevated leg residual; no new round, not fixed) |
| R-3 | **Medium (r5)** | `p133_admission_proof_windows_test.go:2163` | Leg 1 four ICACLS injections check marker only before the first call, not per call | Recorded (path B residual; test-side elevated leg) |
| R-4 | **Medium (r5)** | `p133_admission_proof_windows_test.go:1809` | marker is written with `os.WriteFile`, not claimed with `O_CREATE` plus `O_EXCL`; an existing marker can be overwritten | Recorded (path B residual; test-side elevated leg) |
| R-5 | **Low (r5)** | `p133_admission_proof_windows_test.go:1265,2348`; `Set-P133AdmissionState.ps1:490` | two test final-path assertions use `strings.EqualFold`, accepting non-ASCII case differences; a PS comment wrongly says `-ceq is ordinal too` (no runtime effect) | Recorded (path B residual; test-side diagnostic assertion and comment) |
| R-6 | **New category residual (r5)** | `Set-P133AdmissionState.ps1:297` | temp handle allows shared write; a concurrent writer could modify the staged content between buffer pre-validation and write | Recorded (path B new-category residual; no new round; not an r4 serialization-limit or handle-binding omission) |
| R-7 | **UNCOVERED** | elevated ACL/admission proof leg | this session is non-elevated, not opted in, no `proofrail/agent-runner` credential | Recorded (user-executed; `05-elevated/run-elevated.ps1`; `TestP133AdmissionProofWindows` SKIP) |
| R-8 | **UNCOVERED** | BYOK secret leg | five keys validated by the user through `secret set` / `secret status` / `validate`; `COPILOT_MODEL` key-name difference is a finding | Recorded (user-executed; no production code change in this slice; no secret values committed) |
| R-9 | **Production boundary** | formal admission state file | `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` absent | Recorded (② production remains false; behavior fail-closed; no unlock claim) |
| R-10 | **Environment observation** | `internal/gates` known flake `TestGuardExecutorCleansDescendantsAfterParentExit` | full test once hit the flake (adapters / console both green); isolated gates and targeted test green | Observed (follows DR-6 record, not proactively fixed, not fixed cross-slice; final rerun in §9) |

- Explicit non-claims: r5 passed, ⑦ cleared, ⑥ cleared, S-G1/S-G8 unlocked, ② production true, elevated leg / BYOK leg covered.
- The r4 five findings were closed by fix12 (missing-parent refusal, pre-write byte validation, PS Ordinal comparison, main cleanup ownership entries, capture-overwrite-witness timing); the closure verdict comes from the r5 text, see `04-reviews/07-final-review-r5-sol.md`.

## 8 Accounting and budget

| Item | Reading |
|---|---|
| Probes | **0** (no real model/network call; elevated leg and BYOK leg user-executed) |
| Review quota (actual) | ①⑤ `DeepSeek V4 Pro` 1+1 · ② Flash mandatory (r1 + fix1..fix12) · ③ Flash r1–r3 · ⑥ MAI ≤3 (3/3 exhausted) · blind review Codex regular 1 (+1 separately) · ⑦ Sol Max 1+2 (exhausted) + extra-quota r4 (A′, new window case 1) + r5 (A″, new window case 2, last) · Neon cross-review 1 · ⑧ Flash dispatched · GLM ×3 |
| Cost audit | per OB-161 companion item, six-field dispatch receipts are written each time under `06-dispatch-receipts/` (`{role, model, stage, startedAt, reason, retryOf}`); summary at ⑨ `05-gates/receipt-audit.txt` |
| ③ | dispatched (G7-g fact check; r1–r3) |
| ② | dispatched (production code / ACL script mandatory; r1 + fix1..fix12) |
| R / D | **R = 1, D = 1** (R = 1 = the fix round after the first-run Windows leg red, counted once per §9.2 with the same root cause merged; D-1 = ⑧c cleanup omission of `tmp/P133-S2-BYOK-ACL-ADMISSION/exception-registration-draft.md`, same content as the archived evidence copy, deleted and checked, registered same-type as P105 D-1; no out-of-bounds / no frozen snapshot rewrite; DR-6 is an observation, not counted in R/D) |
| Environment | Windows host, non-elevated, no VM, no proxy, no elevated run, no formal state |
| Pilot / deferral | non-pilot, no deferral (ADR-051 dual-track ①; registration slot unchanged) |
| Commit authorization | stop at ⑩ requesting the "2 commit + 2 push" authorization (origin SSH only, never gitee; this slice did not execute) |

## 9 Mechanical readings and gates

| Item | Reading |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849` (read at step 0; ⑨ re-run writes `05-gates/selftest-final.txt`) |
| Three scopes | pre-edit baseline `TOTAL_FAIL=0`; ⑨ final state (144-path staged set) tree changed=144 / index changed=144 / ci changed=2, all `TOTAL_FAIL=0` (`05-gates/gate-final-tree.txt` / `gate-final-index.txt` / `gate-final-ci.txt`) |
| Full tests | `05-gates/04-go-test-final-rerun2.txt`: `go test -count=1 ./...` exit 0 (adapters 544.210s / console 49.184s / gates 7.943s; first-rerun timeout and DR-6 observation in §12) |
| G3(a) bilingual symmetry | report pair, ledger pair, ADR pair, DEV_PLAN pair mirrored line by line and numstat symmetric (⑨ final read) |
| G4b | `unknown=[]` (rewording avoidance, whitelist not widened; ⑨ re-read) |
| G7-a/b/c/d/e/f/g | ⑨ re-run confirmed on the staged change set (including artifacts fence, six-stage fence, dispatch table ③ `prfrail-tester`) |
| G8-a / G8-b | evidence pack `MANIFEST.md` and `SHA256SUMS.txt` generated in the same round; ⑨ recomputes and passes |
| Local validation | written to `05-gates/local-validation.txt` after ⑨ |

## 10 Zero-touch boundary statement

- **Zero gate table**: `docs/validation/s1-exit{,_EN}.md` zero change; no gate unlock claim.
- **Zero directive change**: `docs/DELIVERY_DIRECTIVE{,_EN}.md` zero change (v1.99 untouched).
- **Zero contracts**: `docs/CONTRACTS{,_EN}.md` zero change.
- **Zero schema**: `schemas/` and contract fixtures (157) zero change; `tools/gates/**` criterion body zero change.
- **Zero probes / zero VM / zero proxy**; no elevated run; formal state file absent.
- **Frozen files zero change**: `docs/t027/CHECKLIST_v113{,_EN}.md` and earlier snapshots, P124–P132 report pairs and evidence packs.
- **sessbridge repo zero change** (the other root of the multi-root workspace).
- This slice's temp workdir closed set = `tmp/P133-S2-BYOK-ACL-ADMISSION/` (cleaned by closed set at ⑧c); declared persistent state in §3.3.

## 11 ⑧a self-check and exception registration

1. **Cost table mechanical audit**: six-field dispatch receipts are written each time under `06-dispatch-receipts/`; summary in `05-gates/receipt-audit.txt`.
2. **"Disposed" `file:line`**: ADR-059 (P133 stop point 1 and provisioning/admission decision record) and ADR-060 (⑦ quota exception r4/r5 registration) are landed; no new OB / DR.
3. **Old-phrasing grep**: generated at ⑨ into `05-gates/old-phrasing-grep.txt`.
4. **Every round Info / Low in the report**: `04-reviews/findings-index.md` (generated at ⑧a).
5. **Precedent prohibition check**: this slice cites only decision records (ADR-044 / 045 / 049 / 051 / 052 / 053 / 054 / 055 / 057 / 058) as factual baseline; r4/r5 quota exceptions are registered per §1.7.4 five elements + §7.8.5 five fields, explicitly "not a precedent", and not used as authorization basis for other slices.
6. **r4/r5 quota exception registration (new window after v1.98 reset, case 1 / case 2, below the 3 threshold so no §7.5 revision-slice obligation)**: ① same-turn user authorization (A′ 2026-12-21, A″ 2026-12-21); ② independent record (ADR-060 + report §11 + evidence pack `exception-registration-draft.md`); ③ nature truthfully annotated (exceeds §7.5 M-tier 1+2, contains a rule-semantics boundary, direct user ruling, P133 only, A″ explicitly last); ④ not a precedent; ⑤ threshold and count (new window case 1, case 2; below 3); §7.8.5 five fields: object = ⑦ Sol Max narrowed re-reviews r4/r5; round = 4, 5; basis = §1.7.4 + §7.5 + user A′/A″; conclusion lines = r4 `RE-REVIEW: FINDINGS` / r5 `RE-REVIEW: FINDINGS` (path B residual registration); quota ledger in §8.

## 12 Anomalies and fallback record

| ID | Item | Fact | Handling / evidence | Counted as D / R |
|---|---|---|---|---|
| — | ③ findings | r1 `TEST: BLOCKED` (F-1 Medium) → r2/r3 `TEST: DONE` | fix2 closed F-1; Low/audit items recorded in `03-verify/` | 0 |
| — | ⑤ pre-review | r1 `PRE-REVIEW: PASS WITH FIXES` → r2 `PRE-REVIEW: PASS` | L-P1..L-P3 closed fix5; L-P4/I-1/I-2 retained under residuals/boundary | 0 |
| — | ⑥ independent scan | r1 FINDINGS → r2 PASS → r3 FINDINGS (1 High, 3/3 exhausted) | r1 Medium fixed fix6; r3 High registered RESIDUAL per user A′ (R-1); no new round | 0 |
| — | Blind / ⑦ r1–r5 | blind Major+Medium → ⑦ Sol/Neon r1 → Sol r2/r3 → A′ r4 → A″ r5 | per-round findings fixed or registered in `findings-index.md`; r4 five closed fix12; r5 residuals R-2..R-6 registered under path B; no new round | 0 |
| — | Known DR-6 flake | full test first hit `TestGuardExecutorCleansDescendantsAfterParentExit` (gates); isolated gates / targeted test passed before rerun; final rerun in §9 | Observed; not proactively fixed, not fixed cross-slice | 0 |
| — | Full-rerun timeout observation | the first full rerun was interrupted by the adapters package default 10-minute timeout (PS contract test time plus concurrent load); isolated gates / targeted test passed, idle rerun exit 0 (§9) | Observation; no code / test change (no unreviewed delta after r5) | 0 |
| — | User ruling transcript | A′ (2026-12-21) added Sol r4 + ⑥ High RESIDUAL; A″ (2026-12-21) added last Sol r5 + class-level sweep + dual-track closeout | full transcript in the conversation record and evidence pack `exception-registration-draft.md`; ADR-060 | 0 |
| — | GLM batch assist | batch1 `FINDINGS` (gate-table log not yet generated, contract log read mid-write); batch2 `FINDINGS` (report CN glued table rows, ledger CN semantic completion); batch3 `COMPLETE` | disposed: generated `gate-table-zero-change.txt`; refreshed contract log; fixed CN rows and ledger CN line; see `06-glm/` | 0 |
| — | ⑧ documentation review | `DOCS: FINDINGS` (R-4 table raw pipe, R-5 missing PS comment, exception-draft nature wording, r3 and some verbatim review files missing, final contract reading anchor) | disposed: fixed report / draft; added terminal summary records; added final reading anchor to §4; see `04-reviews/08-documenter.md` | 0 |
| D-1 | ⑧c cleanup omission | `tmp/P133-S2-BYOK-ACL-ADMISSION/exception-registration-draft.md` residue (SHA256 identical to the archived evidence copy, deleted); same type as P105 D-1, registered by user ruling 2026-12-21 | Cleared and re-read (tmp top-level .gitkeep + gates-cache); receipt assertion corrected; see report §8 / ledger completion record closeout note | **D = 1** |
| — | CI first-run Windows leg red fix round | run `50692541426` Windows leg failed 3 Windows 8.3 short-path tests (ubuntu leg green); fix commit `ea51b38` normalized 8.3 short/long paths, run `50697979633` both legs green | counted once per §9.2 (same root cause merged); fix diff and ③ receipt in §13 | **R = 1** |

## 13 Commit and CI (directive §11.2 backfill slot)

- All pushes in this slice go to origin only (SSH, never gitee); no action on gitee.
- Main commit (2026-12-21): `0a33da0` (144 paths, +38899/-36) pushed to origin (SSH, not gitee); CI run `50692541426` `Go ubuntu-latest` leg `success` (2m45s), `Go windows-latest` leg `failure` (3m14s: 3 Windows 8.3 short-path tests failed, see §12).
- Fix commit (2026-12-21): `ea51b38` (2 paths, +104/-6, English commit message) pushed to origin (SSH, not gitee); CI run `50697979633` both legs `success` (`Go ubuntu-latest` 2m59s / `Go windows-latest` 4m45s) — both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=2`, `TOTAL_FAIL=0`; package-level ok: ubuntu Test 15 packages + Race 6 packages, windows Test 15 packages, `FAIL` 0; ubuntu `Contract fixtures` npm test 4/4 (fail 0); conditional jobs skipped by design.
- Backfill (2026-12-21): this section is filled by the directive §11.2 docs-only backfill commit with the main commit, fix commit and both CI run readings; the backfill commit's own CI run is an observation record only, no further commit is created.
- R/D summary: `R = 1`, `D = 1` (R = 1 = the fix round after the first-run Windows leg red, counted once per §9.2; D = 1 keeps the D-1 registration row in §12 unchanged).

## 14 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-briefing.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-ci.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-index.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-tree-after-ledger.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-tree.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/selftest.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/step0-baseline.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/02-stop1/gate-tree-ruling.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/03-verify/03-tester-report-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/03-verify/03-tester-report-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/03-verify/03-tester-report-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-admission/README.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-input-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-input-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-input-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-blind-diff.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-blind-input.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-cross-review-r1-neon.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r1-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r2-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r3-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r4-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r5-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-documenter.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff-r2.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff-r3.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r4.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r5.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r2-to-r3.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r3-to-r4.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r4-to-r5.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/findings-index.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/review-chain-index.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/review-snapshot-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/review-snapshot-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/README.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-build-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-build.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-adapters-combined.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-dr-targeted.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-dr6-targeted-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-isolated-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-isolated-rerun-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-isolated-rerun.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final-rerun.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final-rerun2.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-rerun.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-rerun2.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gofmt-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gofmt.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-npm-contracts-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-npm-contracts.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-p133-elevated-skip-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-p133-script-contract-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet-linux-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet-linux.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-table-zero-change.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/local-validation.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/old-phrasing-grep.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/receipt-audit.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/selftest-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix10a.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix10b.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix11a.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix11b.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix12.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix7.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix8.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix9.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/03-verify-r3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-blind-review-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-cross-review-r1-neon.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r1-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r2-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r3-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r4-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r5-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/08-documenter.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-glm/glm-batch1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-glm/glm-batch2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-glm/glm-batch3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/MANIFEST.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/SHA256SUMS.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/exception-registration-draft.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/freedom-list.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/input-list.md	repo
docs/validation/p133-s2-byok-acl-admission.md	repo
docs/validation/p133-s2-byok-acl-admission_EN.md	repo
internal/adapters/managed_agent_local_account_proof_windows.go	repo
internal/adapters/p133_admission_proof_windows_test.go	repo
internal/console/agent_runner_admission_state.go	repo
internal/console/agent_runner_admission_state_other.go	repo
internal/console/agent_runner_admission_state_other_test.go	repo
internal/console/agent_runner_admission_state_test.go	repo
internal/console/agent_runner_admission_state_windows.go	repo
internal/console/agent_runner_admission_state_windows_test.go	repo
internal/console/agent_runner_identity_selection.go	repo
internal/console/agent_runner_identity_selection_test.go	repo
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	repo
```

## 15 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① architecture plan | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `DESIGN: DONE` | see `06-dispatch-receipts/01-proposal-r1.json` |
| ② implementation (r1 + fix1..fix12) | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | `IMPLEMENT: DONE` | see `06-dispatch-receipts/02-implement-r1.json` and `02-implement-fix*.json` |
| ③ fact check r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: BLOCKED` | see `06-dispatch-receipts/03-verify-r1.json` |
| ③ fact check r2 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | see `06-dispatch-receipts/03-verify-r2.json` |
| ③ fact check r3 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | see `06-dispatch-receipts/03-verify-r3.json` |
| ⑤ pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | see `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑤ pre-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | see `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ independent scan r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | see `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ independent scan r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | see `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ independent scan r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | see `06-dispatch-receipts/06-independent-scan-r3.json` |
| Blind review r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: FINDINGS` | see `06-dispatch-receipts/07-blind-review-r1.json` |
| ⑦ final review r1 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS` | see `06-dispatch-receipts/07-final-review-r1-sol.json` |
| ⑦ cross-review r1 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` | see `06-dispatch-receipts/07-cross-review-r1-neon.json` |
| ⑦ re-review r2 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | see `06-dispatch-receipts/07-final-review-r2-sol.json` |
| ⑦ re-review r3 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | see `06-dispatch-receipts/07-final-review-r3-sol.json` |
| ⑦ re-review r4 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | see `06-dispatch-receipts/07-final-review-r4-sol.json` |
| ⑦ re-review r5 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | see `06-dispatch-receipts/07-final-review-r5-sol.json` |
| ⑧ documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: FINDINGS` (disposed) | see `06-dispatch-receipts/08-documenter.json` |
| GLM batch assist 1–3 | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 `FINDINGS` (disposed) / batch2 `FINDINGS` (disposed) / batch3 `COMPLETE` | see `06-dispatch-receipts/06-glm-batch1..3.json` |
