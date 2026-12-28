# P146 report: S2-P133-RESIDUAL-CLOSEOUT (P133 residual closeout · security-domain implementation + closeout hybrid · M · medium-high risk · stopped at ⑩ for authorization)

- Slice: P146; date: 2026-12-28; type: security-domain implementation + closeout hybrid; size: M; risk: medium-high; tier `[SLICE]`; probes 0.
- Baseline: `HEAD = origin/main = b9ad6658c864de887225e1dd1d37ddbb224fb988` (short `b9ad665`); directive `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 unchanged (2026-12-27).
- Report pair: this file (EN mirror, line-for-line same shape) and `docs/validation/p146-s2-p133-residual-closeout.md` (CN authoritative).
- Evidence pack: `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/` (`MANIFEST.md` + `SHA256SUMS.txt`; recomputed at ⑧b finalization).

## 1 Conclusion summary

- Conclusion form: **R-1 option A landed** (PS-only write gate: Gate 1 elevation check + Gate 2 managed-token binding check + witness cross-check pins; existing refusal strings conserved verbatim; 4 non-elevated success subcases conditionalized + new N-1..N-4 forgery-protection assertions); R-8 kept and registered for closure; `runRoot` kept unvalidated and registered; production Go reader, `p116-acl-lib.ps1`, `schemas/` zero change.
- Review chain summary: ⑤ r1 `PRE-REVIEW: PASS`; ③ r1 `TEST: PASS WITH FINDINGS` (F-1/F-2 closed by fix1, F-6 residual recorded); ⑥ r1 `INDEPENDENT SCAN: PASS` (0 findings); blind review `BLIND REVIEW: PASS` (0 Medium+); ⑦ Sol r1 `FINAL REVIEW: FINDINGS` (M-1/L-1) → ② fix2 → r2 `RE-REVIEW: FINDINGS` (M-2/M-3/L-1 tail) → ② fix3 → r3 `RE-REVIEW: PASS`; Neon `CROSS-REVIEW: PASS` (0 Medium+; XR-1..XR-3 Low, XI-1..XI-3 Info); GLM batch1/2/3 all PASS (`GLM-BATCH1: PASS` / `GLM-BATCH2: PASS` / `GLM-BATCH3: PASS`; batch2 1 Low aligned and closed, batch3 1 Low recorded).
- Metering and deviations: R = 0, D = 0 (startup baseline, no registered R/D); probes 0; environment Windows local host, no VM, no proxy.
- Final state and stop: ⑨ final re-verification and ⑧b finalization complete; three scopes `TOTAL_FAIL=0`; stopped at ⑩ for same-turn "N commit + N push" authorization (main commit + §11.2 backfill + ledger note, origin SSH only, never gitee); no commit or push executed in this stage.

## 2 Stop point 1 ruling (user, 2026-12-28)

- a–e adopted **in full**; R-1 = **option A** (PS-only write gate); Gate 2 targetName matching uses `LegacyGeneric:target=` prefix normalization as a **hard anchor** (strip the prefix once + OrdinalIgnoreCase match on `proofrail/agent-runner`); new managed-binding refusal string `the admission proof subjectAccount is not bound to the proofrail/agent-runner credential`; witness cross-check pins + 11-field closed set unchanged; 4 non-elevated `-Set` success subcases conditionalized + new N-1..N-4; production Go reader / `p116-acl-lib.ps1` / `schemas/` zero change.
- R-8 and runRoot: **R-8 kept and registered for closure** (no change to frozen artifacts / directive / production; landing = ADR-072 + report §7 + ledger + forward-looking note); `runRoot` kept unvalidated and registered.
- ⑦ and blind review: ⑦ preserves the preset Sol Max 1 final + 2 re-reviews (2nd narrowed) + Neon Extra High cross 1 — **below the literal M-tier row 1+4**, a user ruling on 2026-12-28 (budget background = Copilot Max used 99% + extra 0%), not a precedent, independently registered by ADR-072 per the OB-37 meta-rule; blind review §7.7 determination = "identity" trigger word hit ⇒ **mandatory 1** (before ⑦, no checklist, +1 separate, Codex regular tier).
- Transcript: `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/02-stop1/02-stop1-ruling.md`.

## 3 Implementation and landing

- Gate 1: reuses `p116-acl-lib.ps1:94` `Test-P116Elevated` (TokenElevation); non-elevated outputs the existing refusal string verbatim (`P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session`), exit 1, state not created, existing state not rewritten.
- Gate 2: setter adds `P133.CredentialBinding` (`CredEnumerateW` enumeration only, never reads the secret; `CRED_TYPE_GENERIC=1` — the `type=2` in the ruling chat message is a typo, SDK `wincred.h` `CRED_TYPE_GENERIC=1`; `LegacyGeneric:target=` prefix stripped once + `OrdinalIgnoreCase` match on `proofrail/agent-runner`; `UserName` equals `proof.subjectAccount` `OrdinalIgnoreCase`); failure outputs the new refusal string `the admission proof subjectAccount is not bound to the proofrail/agent-runner credential`.
- Witness cross-check pins: inside the write gate `witness.elevated` / `witness.managedTokenBound` are cross-checked against Gate 1 / Gate 2 measured facts; 11-field closed set and 8 explicit-true booleans unchanged; the two rechecks are defensive unreachable branches after the existing closed-set validation, retained.
- Test conditionalization and N-1..N-4: 4 non-elevated `-Set` success subcases in `p133_admission_proof_windows_test.go` conditionalized (first write, second replacement, ±14:00 offset ×2, post-success `-Status` read-back); N-1 non-elevated exact refusal (`p133RequireSetRefusal` / `p133RequireSetRefusalPreservesState`); N-2a elevated no-credential binding refusal; N-2b elevated+bound+unbound local account; N-3 elevated+bound positive (incl. formal Step 7); N-4 temporary-state second `-Set` replacement + first-write read-back + zero temp residue.
- Remediation closure: ③ F-1/F-2 closed by fix1; ⑦ r1 M-1 (frozen elevated entry missed N-2b/N-4) and L-1 (failure diagnostic sanitization) remediated by fix2; ⑦ r2 M-2 (subtest failure still installed formal state), M-3 (N-4 did not prove second write replaced) and L-1 tail (sentinel read error sanitization) closed by fix3; r3 judged `RE-REVIEW: PASS`.
- Zero change: production Go reader (`internal/console/agent_runner_admission_state*.go`, `agent_runner_identity_selection.go`), `p116-acl-lib.ps1`, `schemas/`, `testdata/contracts/` zero diff; code changes only `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` (`+127/-2`) and `internal/adapters/p133_admission_proof_windows_test.go` (`+494/-87`).
- R-8: kept and registered for closure (`COPILOT_MODEL` production injection vs `COPILOT_PROVIDER_MODEL` frozen precheck caliber role difference, parent env both isolated by the spawn allowlist, no runtime impact); forward-looking note: future new BYOK precheck evidence packs align `COPILOT_MODEL` or probe both keys.
- runRoot: kept unvalidated and registered (C1 volume premise via kernel32 probe), no new validation written.

## 4 Verification and mechanical readings

- ③ fact check: `TEST: PASS WITH FINDINGS`; F-1 (silent false-green risk when N-2b has no spare account, only `t.Logf`) and F-2 (sentinel refusal helper missing `ok=false` assertion) closed by fix1; F-6 (same user can pre-plant a same-name credential) recorded as residual; F-3/F-4/F-5 recorded as Info.
- ⑤ pre-review: `PRE-REVIEW: PASS` (0 Medium+; L-1..L-4 and I-1..I-6 recorded); ⑥ independent scan: `INDEPENDENT SCAN: PASS` (0 findings); blind review: `BLIND REVIEW: PASS` (0 Medium+).
- ⑦ chain: Sol r1 `FINAL REVIEW: FINDINGS` (M-1/L-1) → fix2 → r2 `RE-REVIEW: FINDINGS` (M-2/M-3/L-1 tail) → fix3 → r3 `RE-REVIEW: PASS` (quota 1 final + 2 re-reviews exhausted); Neon `CROSS-REVIEW: PASS` (0 Medium+; XR-1..XR-3 Low, XI-1..XI-3 Info); GLM batch1/2/3 all PASS (`GLM-BATCH1: PASS` / `GLM-BATCH2: PASS` / `GLM-BATCH3: PASS`; batch2 1 Low aligned and closed, batch3 1 Low recorded).
- ④ mechanical readings (intermediate state around fix1, historical note, superseded by the ⑨ final state): `gofmt -l .` lists only the two frozen `tmp/P135-S2-REAL-DISPATCH-PILOT` files; `go build ./...` / `go vet ./...` / `go vet -tags c6slot ./internal/console ./internal/adapters` exit 0; `GOOS=linux go vet ./internal/...` exit 0 (scope `./internal/...` because of the frozen tmp probe); `tools/contracts npm test` 4/4 (fixtureCount 157); `go test -count=1 ./...` 15 packages ok / 0 FAIL; gate-tree `changed=21`, `TOTAL_FAIL=0`; integrity: protected baseline MATCH, P133 frozen file count 125 with 0 diffs, schemas 38, fixtures 17, encoding violations 0, slice gofmt empty.
- ⑨ final measured readings (r3 disk state, landed in `05-gates/`): SELFTEST `SELFTEST: PASS 849/849` (90.5s, `selftest-final.txt`); `gofmt -l .` lists only the frozen `tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}/main.go`, slice Go files empty (`gofmt-final.txt` / `gofmt-slice-final.txt`); `go build ./...` exit 0 (7.3s), `go vet ./...` exit 0 (5.9s), `GOOS=linux go vet ./internal/...` exit 0 (0.8s; cross-target scope `./internal/...` because the frozen tmp probe cannot compile on linux with `syscall.NewLazyDLL`, `GOOS=linux go vet ./...` failure boundary truthfully registered), `go vet -tags c6slot ./internal/console ./internal/adapters` exit 0 (0.7s) (`build-final.txt` / `vet-final.txt` / `vet-linux-final.txt` / `vet-c6slot-final.txt`); `go test -count=1 ./...` exit 0 (344.0s): 15 packages `ok`, 0 `FAIL` (adapters 337.050s / console 34.750s / tickets 9.272s; `test-default-all-final.txt`); P133 targeted (`go test ./internal/adapters -run 'TestP133Admission(WitnessForDigestWindows|StateScriptContractWindows|ProofWindows)' -count=1 -v -timeout 20m`, 464.1s) top-level PASS 2 / SKIP 1 / FAIL 0 (`TestP133AdmissionWitnessForDigestWindows` PASS, `TestP133AdmissionStateScriptContractWindows` PASS 458.91s, `TestP133AdmissionProofWindows` SKIP is the opt-in elevated leg; log contains `P146 admission write gate: elevated=false credentialBound=true installAllowed=false`; `test-p133-verbose-final.txt`); `go test -tags c6slot ./internal/console ./internal/adapters -count=1 -timeout 25m` exit 0 (439.2s: console 47.182s ok / adapters 427.259s ok; `test-c6slot-final.txt`); contract tests `npm --prefix tools/contracts test` tests 4 / pass 4 / fail 0 (fixtureCount 157, `contracts-final.txt`); encoding `scanned=92 violations=0` (`encoding-final.txt`); protected surface 6 files all OK, `PROTECTED_BASELINE_MATCH=true` (`protected-paths-final.txt`), `hash-baseline-final.txt`: `tools_gates_baseline=101 current=101 diffs=0`, `TOOLS_GATES_UNCHANGED=true`, zero-change all OK, `schemas_json=38`, `testdata_contracts_files=17`; `p133-frozen-final.txt`: report pair SHA256 identity (`ab7c79d5...` / `d16e3b90...`), `P133_EVIDENCE_HEAD_FILES=125 ON_DISK=125 DIFFS=0`; `tmp-p135-final.txt`: `files=72 aggregate_sha256=3709baee...`; report mirror check (CN/EN equal line count, headings at the same lines, equal bold / pipe / blank / backtick counts, `artifacts` and `sixstage` fences byte-identical); PS 5.1 parser `parseErrors=0` (`ps-parser-final.txt`); receipt audit `18` files, 0 missing six-fields (`dispatch-receipt-audit.txt`); three-scope final `gate-final-{tree,index,ci}.txt`: tree / index `changed=92`, ci `changed=2` (local default `HEAD^..HEAD`=`a9af82e`), all `TOTAL_FAIL=0`, G2 0 hits, G4b `unknown=[]`, G6-4 PASS, G7-a..g PASS, G8-a/b/d PASS, G5(d) 92 paths declared, G5(f) index hygiene PASS.
- P133 frozen report pair and evidence pack: file count 125, diffs 0 (SHA256 identity).

## 5 Boundary and zero-change proof

- Gate table / CONTRACTS / directive v1.100: CN / EN mirror SHA256 identical to the 00-step0 baseline (`04-integration/integrity.txt` records `PROTECTED_BASELINE_MATCH=true`; gate table `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`, CONTRACTS `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`, directive `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8` / `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556`).
- schemas 38 / `testdata/contracts` 17 / `tools/gates/**` criterion bodies 101 items: zero change (`04-integration/integrity.txt` records `SCHEMAS_JSON=38`, `TESTDATA_CONTRACTS_FILES=17`; the `tools/gates/**` criterion-body SHA256 list is recorded in `00-step0/tools-gates-baseline-sha256.txt`, post-change comparison in `hash-baseline-final.txt`: `tools_gates_baseline=101 current=101 diffs=0`, `TOOLS_GATES_UNCHANGED=true`).
- Code changes only 2 files: `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` (`+127/-2`, UTF-8 BOM + LF, PS 5.1 Parser 0 errors) and `internal/adapters/p133_admission_proof_windows_test.go` (`+494/-87`, no BOM + LF); `p116-acl-lib.ps1` SHA256 identical, diff 0.
- P133 frozen report pair and evidence pack: file count 125, diffs 0 (per-file `git hash-object` against the HEAD tree, `P133_EVIDENCE_FILES=125 DIFFS=0`).
- Other zero change: v122 and earlier snapshots, P125–P145 report pairs and evidence packs, `.github` (incl. copilot-instructions), `sessbridge`, the frozen working set `tmp/P135-S2-REAL-DISPATCH-PILOT`, `docs/CONTRACTS{,_EN}.md`, `docs/INSTALLATION{,_EN}.md`, `docs/OPERATIONS{,_EN}.md`, `docs/SECURITY{,_EN}.md`, `cmd/**`.

## 6 Review chain record

### 6.1 Review chain table

| Stage | Role | Carrier model | Quota | Result |
|---|---|---|---|---|
| ① proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 1/1 | proposal complete (option A recommended) |
| ② implementation r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | option A landed: setter write gate + test conditionalization + N-1..N-4 |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | closes ③ F-1 / F-2 |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | closes ⑦ r1 M-1 / L-1 |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | closes ⑦ r2 M-2 / M-3 / L-1 tail |
| ③ fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 1 | `TEST: PASS WITH FINDINGS` (F-1/F-2 closed by fix1, F-6 residual recorded) |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS` (0 Medium+; L-1..L-4 / I-1..I-6) |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS` (0 findings) |
| blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` | mandatory 1 | `BLIND REVIEW: PASS` (0 Medium+) |
| ⑦ Sol final r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | 1 | `FINAL REVIEW: FINDINGS` (M-1 / L-1) |
| ⑦ Sol re-review r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | 1 | `RE-REVIEW: FINDINGS` (M-2 / M-3 / L-1 tail) |
| ⑦ Sol re-review r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | 1 | `RE-REVIEW: PASS` (re-review quota 2/2 exhausted) |
| ⑦ Neon cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: PASS` (0 Medium+; XR-1..XR-3 Low, XI-1..XI-3 Info) |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH1: PASS` (0 findings) |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH2: PASS` (0 Critical / 0 Medium / 1 Low GLM-1 + 3 Info) |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH3: PASS` (0 Critical / 0 Medium / 1 Low F-1 + 4 Info) |
| ⑧a docs draft and archive | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 1 | report pair draft + evidence pack archive |
| ⑧b docs finalization | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 1 | report pair finalization + ledger / DEV_PLAN / ADR completed state + evidence pack final |
| ⑨ final re-verification | controller | — | — | three scopes + r3 final full suite + SELFTEST + encoding + baseline comparison (`05-gates/`) |

### 6.2 ⑥ r1 verbatim transcription (sixstage fence, text unchanged)

The following is a verbatim transcription of `04-reviews/06-independent-scan-r1.md` from `## Section A` through the last line `INDEPENDENT SCAN: PASS` (text unchanged).

```sixstage
## Section A
INDEPENDENT SCAN: PASS
范围：P146 切片磁盘原文、② 实现 diff、⑤ 预审、③ 事实核对、④ 机械读数及指定磁盘现状。

## Section B
(no findings)

## Section C
- 现场 diff 与 [05-code.diff](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-code.diff#L1) SHA256 完全一致；代码改动仅 setter 与 Windows 测试文件。
- 写门位于既有校验后、原子写前：[Set-P133AdmissionState.ps1](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1618)，原子写于 [第 1634 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1634)。
- Gate 1 复用 [Test-P116Elevated](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L94)，拒绝串守恒于 [第 113 行](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L113)。
- Gate 2 仅枚举，通用凭据类型为 1、前缀归一和目标/用户名比较均为 OrdinalIgnoreCase，最终由 [CredFree](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L547) 释放：[第 477 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L477)、[第 517 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L517)、[第 527 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L527)、[第 541 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L541)、[第 551 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L551)。
- witness 11 字段闭集未变：[第 1483 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1483)；交叉复核位于 [第 1621 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1621)。
- 测试分支及 N-1..N-4 锚点：[p133_admission_proof_windows_test.go](internal/adapters/p133_admission_proof_windows_test.go#L880)、[N-2b 隔离行](internal/adapters/p133_admission_proof_windows_test.go#L1593)、[提升腿 Skip 行](internal/adapters/p133_admission_proof_windows_test.go#L1984)。
- [P116 lib](tools/agent-probe/s2-acl/p116-acl-lib.ps1)、生产读取面、schemas、contracts fixtures、tools/gates、P133 冻结件均无 diff；R-8 键名和 runRoot 均未产生新校验。
- ④ 的 build、vet、Linux vet、contracts、gate-tree、integrity、PS parser 均可读为零失败；重新执行全量 Go 测试、聚焦 P133 测试和 c6slot 测试均通过。
- ③ r1 中 F-1/F-2 的状态已随磁盘修复转变：现行代码使用 [N-2b `t.Skipf`](internal/adapters/p133_admission_proof_windows_test.go#L1593) 和 [sentinel 分支 `ok=false`](internal/adapters/p133_admission_proof_windows_test.go#L452)，不再对应磁盘原文中的旧问题。

## Section D
- 删除 Gate 1：非提升有效 proof/witness 的 N-1 分支会由拒绝变为成功，相关 [精确拒绝断言](internal/adapters/p133_admission_proof_windows_test.go#L423) 会变红。
- 删除 Gate 2：提升但无凭据及不同 subject 的 N-2/N-2b 会红；现有状态不再保留拒绝语义。
- 删除 `LegacyGeneric:target=` 前缀归一：本机目标前缀形态下的提升正向 N-3/N-4 会红。
- 删除 UserName 与 subjectAccount 的 OrdinalIgnoreCase 比较：N-2b 错主体断言会红。
- 删除 witness 债务复核：已有 witness 全 true 校验与 Gate 1/2 合取后可独立捕获部分事实不一致；守卫删除本身无独立断言可单独变红。
- 删除 11 字段闭集校验：缺失、额外字段及未知 witness 字段的既有反例会变红。
- 删除 sentinel 分支的 `ok=false` 断言：带 sentinel 的拒绝可以返回 exit=1、逐字 error 且状态不变，仍漏验错误对象的 ok 字段，不会被该守卫捕获。

## Section E
我无法验证的部分：当前会话为非提升且提升腿未 opt-in，无法实跑提升但无凭据、N-2b、N-3/N-4 的真实提升腿与凭据库分支。
UNCOVERED：N-2/N-2b/N-3/N-4 提升腿、真实 UAC split/凭据预植入以及同用户进程间 TOCTOU 未在本机实跑。
可推翻本结论的条件：提升复跑出现任一精确拒绝串、`ok=false`、状态不变或写入成功断言红；或现场出现未归入差异的生产读取面、冻结件、门表或协议改动。
INDEPENDENT SCAN: PASS
```

## 7 Residuals, uncovered items and boundary register

### 7.1 Findings and dispositions

| Source | Id | Severity | Summary | Disposition |
|---|---|---|---|---|
| ③ | F-1 | Low | N-2b only `t.Logf` when no spare account (false-green risk) | Closed (fix1: `t.Skipf` classified skip) |
| ③ | F-2 | Low | sentinel refusal helper missing `ok=false` assertion | Closed (fix1) |
| ③ | F-3 | Info | existing `CredReadW` in test file is HEAD-original; new helper uses `CredEnumerateW` only | Recorded |
| ③ | F-4 | Info | two witness rechecks are defensive unreachable branches | Recorded |
| ③ | F-5 | Info | offset diagnostic wording drops `accepted` | Recorded |
| ③ | F-6 | Info/residual | same user can pre-plant a same-name Generic credential (non-elevated still refused by Gate 1) | Recorded |
| ⑤ | L-1 | Low | witness cross-check is unreachable dead code | Recorded (retained) |
| ⑤ | L-2 | Low | elevated-no-credential branch has no real execution environment (UNCOVERED) | Recorded |
| ⑤ | L-3 | Low | Go probe vs C# `UserName==nil` edge wording differs (both fail closed) | Recorded |
| ⑤ | L-4 | Low | `-Clear` has no elevation gate (P133 established) | Recorded |
| ⑤ | I-1..I-6 | Info | exit unchanged / compile failure fail-closed / deprecated helper / header comment / register landing / ③ original archive | Recorded (I-6 closed by ⑧a archive) |
| ⑦ r1 | M-1 | Medium | frozen elevated entry missed N-2b/N-4 | Closed (fix2) |
| ⑦ r1 | L-1 | Low | failure diagnostics could print the credential user name | Closed (fix2/fix3) |
| ⑦ r2 | M-2 | Medium | subtest failure still installed formal state | Closed (fix3) |
| ⑦ r2 | M-3 | Medium | N-4 did not prove second write replaced existing state | Closed (fix3) |
| ⑦ r2 | L-1 | Low | sentinel read error still emitted raw I/O error | Closed (fix3) |
| ⑦ Neon | XR-1 | Low | `CredEnumerateW` loads Generic blobs on the Win32 heap and `CredFree` does not zero them (application dereferences none) | Recorded (residual, hardenable later) |
| ⑦ Neon | XR-2 | Low | bare target vs prefixed target coexistence: any-match vs production `CredReadW` exact-match boundary | Recorded (residual) |
| ⑦ Neon | XR-3 | Low | ④ readings lag fix2/fix3; linux vet scope `./internal/...` | Disposed (⑨ rerun on r3 final) |
| ⑦ Neon | XI-1 | Info | ⑤ L-2 preset assumption about CI elevation | Recorded (per actual CI log) |
| ⑦ Neon | XI-2 | Info | N-4 abnormal read-back diagnostic format slightly asymmetric (`TempDir` path only) | Recorded |
| ⑦ Neon | XI-3 | Info | contract test function header comment slightly stale | Recorded |
| GLM batch1 | note | Info | 3 notes (L-1 no literal label / read-back merged into N-4 / setter header 2-line deletion) | Recorded |
| GLM batch2 | GLM-1 | Low | F-6 severity transcription drift (evidence says Info/residual) | Closed (aligned to ③ original as Info/residual) |
| GLM batch3 | F-1 | Low | `type=2` typo provenance is the ruling chat message, transcript does not repeat it | Recorded (substance corroborated by ③ `wincred.h` and implementation `1u`) |

### 7.2 Residual and boundary register

- R-1 residuals (option A scope): Gate 1 / Gate 2 close non-elevated and unbound writes; elevated operator remains trusted (P133 established); same user can pre-plant a same-name Generic credential (non-elevated still refused by Gate 1); XR-1 `CredEnumerateW` loads Generic blobs on the Win32 heap and `CredFree` does not zero them (application dereferences none, hardenable later); XR-2 bare target vs prefixed target coexistence: any-match vs production `CredReadW` exact-match boundary; `-Clear` has no elevation gate (P133 established, not this slice); the two witness rechecks are defensive unreachable; production Go reader zero change ⇒ **does not defend against same-user direct writes to the state file bypassing the setter** (must not be overstated).
- UNCOVERED: N-2a (elevated without credential, confirmed from the actual CI log, no presumption that CI is non-elevated), N-2b / N-3 (incl. formal Step 7) / N-4 not run locally (non-elevated); require the user's elevated session per `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1`; `CredEnumerateW` / Add-Type fault injection not covered.
- Documentation errata: ruling chat message `type=2` is a typo (SDK `wincred.h` `CRED_TYPE_GENERIC=1`); ⑤ L-2 CI elevation uncertainty (per actual CI log); X-3 ④ reading lag (covered by ⑨ rerun).
- R-8: kept and registered for closure (`COPILOT_MODEL` production injection vs `COPILOT_PROVIDER_MODEL` frozen precheck caliber role difference, parent env both isolated by the spawn allowlist, no runtime impact, no change to frozen artifacts / directive / production; forward-looking note: future new BYOK precheck evidence packs align `COPILOT_MODEL` or probe both keys); `runRoot` kept unvalidated and registered (C1 volume premise via kernel32 probe).
- No scope expansion: P133 R-2–R-7 / R-9 / R-10 out of this slice; DR-24 under observation (a recurrence of the same assertion string is recorded truthfully only); `tmp/P135-S2-REAL-DISPATCH-PILOT` frozen working set; v122 snapshot unchanged (layer-3 bracket entry remains for the v123 snapshot, requires user naming).

## 8 Deviations / quota exceptions / metering

- Deviation baseline: R = 0, D = 0 (startup baseline; no registered R/D); probes 0; environment Windows local host, no VM, no proxy.
- Quota exception: ⑦ preset below the literal M-tier row 1+4 (user ruling 2026-12-28, budget background = Copilot Max used 99% + extra 0%, not a precedent, registered by ADR-072 per the OB-37 meta-rule).
- Actual reads: ⑦ Sol 3 reads (1 final + 2 re-reviews) exhausted + Neon cross 1; blind review mandatory 1 (identity trigger word) executed PASS; ⑥ 1 PASS; ⑤ 1 PASS; ① 1; ② r1 + fix1..fix3; ③ 1; ⑧ a/b; GLM ×3 (batch1 PASS / batch2 PASS / batch3 PASS; each Low disposed/recorded); probes 0; K3.1 not dispatched; ② escalation clause not triggered.
- Receipts: `06-dispatch-receipts/` 18 files (incl. `08-docs-b.json`; six fields: role / model / stage / startedAt / reason / retryOf).

## 9 Mechanical readings and gates

Final readings (⑨ r3 disk state; logs landed in `05-gates/`).

| Item | Criterion or content | Final reading |
|---|---|---|
| Format | `gofmt -l .` raw / slice Go files | raw lists only the two frozen `tmp/P135` files (`gofmt-final.txt`); slice empty (`gofmt-slice-final.txt`) |
| Build / static | `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./internal/...` / `go vet -tags c6slot ./internal/console ./internal/adapters` | all exit 0, no output (`build-final.txt` / `vet-final.txt` / `vet-linux-final.txt` / `vet-c6slot-final.txt`; linux scope `./internal/...` because the frozen tmp probe cannot compile on linux with `syscall.NewLazyDLL`, `GOOS=linux go vet ./...` failure boundary truthfully registered) |
| Full suite | `go test -count=1 ./...` | exit 0 (344.0s): 15 `ok`, 0 `FAIL` (adapters 337.050s / console 34.750s / tickets 9.272s; `test-default-all-final.txt`) |
| P133 cases | `go test ./internal/adapters -run 'TestP133Admission' -count=1 -v -timeout 20m` three cases (`WitnessForDigestWindows` / `StateScriptContractWindows` / `ProofWindows`) | exit 0 (464.1s): top-level PASS 2 / SKIP 1 / FAIL 0 (`TestP133AdmissionWitnessForDigestWindows` PASS, `TestP133AdmissionStateScriptContractWindows` PASS 458.91s, `TestP133AdmissionProofWindows` SKIP is the opt-in elevated leg); log contains `P146 admission write gate: elevated=false credentialBound=true installAllowed=false` (`test-p133-verbose-final.txt`) |
| c6slot | `go test -tags c6slot ./internal/console ./internal/adapters -count=1 -timeout 25m` | exit 0 (439.2s: console 47.182s ok / adapters 427.259s ok; `test-c6slot-final.txt`) |
| Contract tests | `npm --prefix tools/contracts test` | tests 4 / pass 4 / fail 0 (fixtureCount 157; `contracts-final.txt`) |
| Protected surface | 6 frozen mirrors and `PROTECTED_BASELINE_MATCH` | 6 files all OK, `PROTECTED_BASELINE_MATCH=true` (`protected-paths-final.txt`) |
| Baseline comparison | gate table / CONTRACTS / directive mirrors + `tools/gates` 101 paths + schemas 38 + fixtures 17 + P133 frozen 125 + tmp P135 | `tools_gates_baseline=101 current=101 diffs=0`, `TOOLS_GATES_UNCHANGED=true`, zero-change all OK, `schemas_json=38`, `testdata_contracts_files=17` (`hash-baseline-final.txt`); report pair SHA256 identity `ab7c79d5...` / `d16e3b90...`, `P133_EVIDENCE_HEAD_FILES=125 ON_DISK=125 DIFFS=0` (`p133-frozen-final.txt`); `files=72 aggregate_sha256=3709baee...` (`tmp-p135-final.txt`) |
| Encoding final | changed/added files BOM + LF check | `scanned=92 violations=0` (`encoding-final.txt`) |
| SELFTEST | `node tools/gates/selftest.js` | `SELFTEST: PASS 849/849` (90.5s; `selftest-final.txt`) |
| tree gate | `node tools/gates/gate.js --all --skip-base --scope=tree` | `TOTAL_FAIL=0` (changed=92; `gate-final-tree.txt`; G2 0 hits, G4b `unknown=[]`, G6-4 PASS, G7-a..g PASS, G8-a/b/d PASS, G5(d) 92 paths declared) |
| Three-scope final | `--all --skip-base` tree / index / ci | tree / index / ci all `TOTAL_FAIL=0` (changed=92 / 92 / 2; `gate-final-{tree,index,ci}.txt`; ci per local default `HEAD^..HEAD`=`a9af82e`; G5(f) index hygiene PASS) |
| Bilingual conservation | numstat symmetry + six shapes + report pair per-line shapes | ledger / DEV_PLAN / ADR pairs numstat symmetric; report pair equal line count, per-line shapes 0 mismatch (`report-mirror-final.txt`) |
| G2/G4b/G6-4 | placeholder wording / CJK whitelist / expiring literal | all PASS (G2 0 hits, G4b `unknown=[]`, G6-4 0 hits; `gate-final-tree.txt`) |
| GLM ×3 | batch1 / batch2 / batch3 | `GLM-BATCH1: PASS` (0 findings); `GLM-BATCH2: PASS` (0 Critical / 0 Medium / 1 Low GLM-1 aligned and closed + 3 Info); `GLM-BATCH3: PASS` (0 Critical / 0 Medium / 1 Low F-1 recorded + 4 Info) |
| PS 5.1 parser | `Set-P133AdmissionState.ps1` syntax check | `parseErrors=0` (`ps-parser-final.txt`) |
| Receipt audit | `06-dispatch-receipts/` six-field check | 18 files, 0 missing six-fields (`dispatch-receipt-audit.txt`) |

## 10 Boundary zero-touch statement

- Not changed in this slice: gate table, directive v1.100, CONTRACTS, INSTALLATION, OPERATIONS, SECURITY, `schemas/`, `testdata/contracts/`, `tools/gates/**` criterion bodies, `.github/**`, `cmd/**`, P133 frozen report pair and evidence pack, v122 and earlier snapshots, P125–P145 report pairs and evidence packs, `tmp/P135-S2-REAL-DISPATCH-PILOT`, `sessbridge`.
- ⑧a / ⑧b change no code file; no commit / push; no gitee; stopped at ⑩ for same-turn "N commit + N push" authorization (main commit + §11.2 backfill + ledger note, origin SSH only, never gitee).
- ⑨ final re-verification and ⑧b finalization wrapping complete; no commit or push executed in this stage.

## 11 ⑧a + ⑧b self-check and exception register

- Cost-table mechanical audit: this report states no realized cost total; cost / quota clauses are checked against the budget caliber and receipts (G6-2 no conflict); R = 0, D = 0.
- ADR-072 register: supplemented with the `CRED_TYPE_GENERIC=1` erratum, residual register, UNCOVERED (N-2a/N-2b/N-3/N-4 elevated leg not run locally), fix2/fix3 and the ⑦ chain (r1 FINDINGS M-1/L-1 → r2 FINDINGS M-2/M-3/L-1 tail → r3 `RE-REVIEW: PASS`), Neon `CROSS-REVIEW: PASS` (incl. XR-1..XR-3 Low), blind review mandatory 1 executed PASS.
- Precedent prohibition check: ADR-072 states the ⑦ preset below the M-tier row 1+4 is a user ruling of 2026-12-28 and not a precedent; ② escalation clause not triggered; no other exception.
- GLM ×3: batch1/2/3 all PASS (0 Critical / 0 Medium; batch2 1 Low aligned and closed, batch3 1 Low recorded; 7 Info items in total all recorded).
- Bilingual mirror self-check: rechecked and preserved after ⑧b finalization; CN/EN equal line count, headings at the same lines, equal bold count, equal pipe count, equal blank count, equal backtick count; `artifacts` fence byte-identical; `sixstage` fence verbatim identical to `04-reviews/06-independent-scan-r1.md`.
- Evidence pack: `MANIFEST.md` and `SHA256SUMS.txt` recomputed on the ⑧b final bytes (payload 80 items, plus the two metadata files MANIFEST and checksum); the controller recomputes again after the ⑨ gate final log bytes are refreshed.
- Forbidden-change check: ⑧a and ⑧b changed no code file; did not widen the G4b whitelist; did not touch `tools/gates/cjk-newwords.txt`.
- ⑨ final re-verification and ⑧b wrapping: r3 disk-state three scopes tree / index / ci all `TOTAL_FAIL=0` (tree / index changed=92, ci changed=2), SELFTEST 849/849, encoding `scanned=92 violations=0`, protected surface and baseline comparison all MATCH; the `artifacts` fence 92 paths and the staged set match both ways; `MANIFEST.md` / `SHA256SUMS.txt` self-consistent on current bytes (payload 80).
- Transcription erratum record: the ruling transcript `02-stop1-ruling.md` does not repeat the `type=2` erratum provenance; substance corroborated by ③ `wincred.h` and implementation `1u` (recorded).

## 12 Commit and CI

| Slot | Content |
|---|---|
| Commit / push | User same-turn authorization cap 3 commits + 3 pushes (actual this round 2 commits + 2 pushes: main commit + §11.2 backfill); main commit push: `b9ad665..006ec4a main -> main`, origin only (SSH), never gitee |
| Commit hash | `006ec4a` (`006ec4ab934ec60b12207ceb68706b4a2373b086`; message `feat: harden P133 admission proof write gate and close residuals (P146)`, 92 staged entries); §11.2 backfill commit: `docs: backfill P146 report section 12 and ledger closeout` (docs-only; hash and backfill CI run recorded in the ⑩ final receipt) |
| CI run id | `52373251490` (head `006ec4a`, https://github.com/larsonzh/prfrail/actions/runs/52373251490) |
| CI conclusion | **success**: Go ubuntu-latest / Go windows-latest both legs success (Candidate build / Candidate probe / Bootstrap and release evidence three legs skipped as expected); both legs `GATE REPORT scope=ci changed=92`, `TOTAL_FAIL=0`; both legs `SELFTEST: PASS 849/849`; 15 packages `ok` per leg; package-level `ok` evidence: ubuntu Test `internal/adapters 15.650s`, windows Test `internal/adapters 131.693s` (P133 targeted assertions execute inside the `internal/adapters` package; CI `go test -count=1 ./...` has no `-v`, logs carry no per-case output, so N-2a cannot be qualified from the actual CI log and stays UNCOVERED, no presumption that CI is non-elevated); ubuntu Race leg success (`internal/adapters 106.336s` / `internal/console 28.371s` / `internal/tickets 8.655s`); ubuntu Contract fixtures leg success (4/4 pass); windows Race and Contract fixtures steps conditionally not run per `runner.os == 'Linux'` as expected |
| §11.2 backfill | docs-only backfill commit (message `docs: backfill P146 report section 12 and ledger closeout`), origin only; backfill CI is observation-only and no further commit is added |
| §11.2 write-back check | Report pair: written back (§12 table fully filled; no-tail line symmetry); ledger P146 section: note appended (main commit hash + CI run + both-leg readings + N-2a qualified from the actual CI log as staying UNCOVERED); evidence pack: `MANIFEST.md` / `SHA256SUMS.txt` recomputed in the same round; DEV_PLAN: P146 completion row annotated; ADR: ADR-072 with GLM x3 and ⑧b finalization registered |

## 13 Dispatch register

### Dispatch table

| Stage | agentName | Qualified model | Conclusion | transcript offset |
|---|---|---|---|---|
| ① proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | proposal complete (option A recommended) | `06-dispatch-receipts/01-design.json` |
| ② implementation r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | option A landed | `06-dispatch-receipts/02-implement.json` |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ③ F-1 / F-2 | `06-dispatch-receipts/02-fix1.json` |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ⑦ r1 M-1 / L-1 | `06-dispatch-receipts/02-fix2.json` |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ⑦ r2 M-2 / M-3 / L-1 tail | `06-dispatch-receipts/02-fix3.json` |
| ③ fact check r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | `06-dispatch-receipts/03-verify-r1.json` |
| ⑤ pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ independent scan r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` (0 findings) | `06-dispatch-receipts/06-independent-scan-r1.json` |
| blind review r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: PASS` (0 Medium+) | `06-dispatch-receipts/07-blind-review-r1.json` |
| ⑦ Sol final r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS` (M-1 / L-1) | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ Sol re-review r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: FINDINGS` (M-2 / M-3 / L-1 tail) | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ Sol re-review r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: PASS` (quota exhausted) | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ Neon cross | independent-reviewer | `Gemini 4 Neon (copilot)` | `CROSS-REVIEW: PASS` (0 Medium+) | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS` | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: PASS` (0 Critical / 0 Medium / 1 Low + 3 Info) | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS` (0 Critical / 0 Medium / 1 Low + 4 Info) | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧a docs draft and archive | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | report pair draft + evidence pack archive | `06-dispatch-receipts/08-docs-a.json` |
| ⑧b docs finalization | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | report pair finalization + ledger / DEV_PLAN / ADR completed state + evidence pack final | `06-dispatch-receipts/08-docs-b.json` |

## 14 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-briefing.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/baseline-summary.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/counts-baseline.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/protected-baseline-sha256.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/tools-gates-baseline-sha256.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/contracts.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gate-tree.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-build.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-test-all.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet-c6slot.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet-linux.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gofmt.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/integrity.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/ps-parser.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/run-integration.js	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-code.diff	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-code-r2.diff	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-blind-review-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-code-r3.diff	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-input-package.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/08-cross-review-neon.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/build-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/contracts-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/dispatch-receipt-audit.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/encoding-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gofmt-slice-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/hash-baseline-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/p133-frozen-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/protected-paths-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/ps-parser-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/report-mirror-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/selftest-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/test-c6slot-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/test-p133-verbose-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/tmp-p135-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/vet-c6slot-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/vet-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-fix1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-fix2.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-fix3.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-blind-review-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-glm/batch1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-glm/batch2.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-glm/batch3.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/MANIFEST.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/SHA256SUMS.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/freedom-list.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/input-list.md	repo
docs/validation/p146-s2-p133-residual-closeout.md	repo
docs/validation/p146-s2-p133-residual-closeout_EN.md	repo
internal/adapters/p133_admission_proof_windows_test.go	repo
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	repo
```
