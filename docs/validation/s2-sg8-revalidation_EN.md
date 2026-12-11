# P121 report: `S2-SG8-REVALIDATION` (S-G8 revalidation · predicate false · S-G8 stays blocked · stopping at ⑩ without committing)

- Slice: `S2-SG8-REVALIDATION` (P121; P114 roadmap sub-slice 4) · class [SLICE] · revalidation + conditional implementation (dead-code removal mandatory) · size M · medium-high risk
- Date: 2026-12-11 · orchestrator = `DeepSeek V4 Pro (deepseek)` Max, one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin = `9ee38b7` · directive v1.96 not bumped
- Role chain: ①⑤ `DeepSeek V4 Pro (deepseek)` · ②③⑧ `DeepSeek V4.1 Flash (deepseek)` · ⑥ `MAI Code 2 Flash (copilot)` · blind review and ⑦ `GPT-5.3-Codex (copilot)` standard tier · GLM `GLM-5.3-Flash (glm)` ×3

## 1 Conclusion summary

- The predicate `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false** (branch A ruling; the stop-1 ruling is transcribed in §2).
- The P1 half "the assembly path really uses it" does not hold: the `ProcessSpec` literal at `internal/adapters/agent_runner_pinned_cli.go:294` carries no `Identity` (zero value = current), `AgentRunnerProcessConfig` has no identity field (`agent_runner_replay_dispatcher.go:41-46`), and the P115 report at `docs/validation/s2-managed-identity.md:10` already recorded "production assembly still calls as current".
- The P2 dispatch half is unreachable: the Step 6b policy freeze (`internal/console/runtime_agent.go:376`) precedes the Step 8 engine (`:465`), so this slice claims zero permits and has no run directory.
- P3: ① passed (`exit=0`, `ok=true`, `status=available`, `requestsUsed=1`); ② is R-1 (BYOK credentials not supplied, so confinement and injection cannot be exercised); ③-⑦ are structurally not executable (fail-closed attribution).
- S-G8 **stays blocked**, the gate table is untouched, and this slice **does not claim an unlock**; the exit = evidence pack + reassessment advice handed to sub-slice 5.
- Overturn conditions assessed one by one: ① not applicable (the process never starts); ②③④ have no triggering evidence (§5).
- This slice stops at ⑩ (the 10 stop point has been reached), uncommitted and unpushed.

## 2 Stop-1 ruling transcription (user, 2026-12-11)

| Candidate / topic | Ruling content |
|---|---|
| a per-item execution plan for the seven items | adopted in full; every item records the four columns "environment + command shape + measured reading + verdict", non-executed items state the structural attribution, and "not executed" is never written as "passed" |
| b counterexample plan and caliber | adopted in full; all four counterexamples run (the plan's "at least 3" floor is not used) |
| c probe budget allocation | adopted in full; total 20, ① pays 1, ② uses zero probes |
| d environment and blast radius | adopted in full; branch A (zero assembly change), precheck-first disposal order, BYOK not supplied, elevated leg run by the user personally |
| e model and round confirmation | adopted in full; one tier (Max) throughout, no mid-slice change |
| question 1 branch choice | **branch A**: revalidate as-is (① availability + all four counterexamples + dead-code removal + ③-⑦ structural attribution); branch B (widen the scope to wire the assembly identity line) is kept for comparison only and must be re-estimated |
| question 2 unreachable-connectivity disposal | precheck first, priority = wait for the network > do not start a temporary proxy by default > exempt ①; if unreachable, stop and report to the user |
| question 3 BYOK credentials | not supplied (R-1 stands; availability is never substituted for the confinement verdict) |
| question 4 elevated-leg execution | executed by the user personally, window = the slice execution period |

## 3 Seven-item per-item results

| Environment | Command shape | Measured reading | Verdict |
|---|---|---|---|
| ① host-auth `ai check`: Windows local host, direct connection (no proxy, no VM); five prechecks green (pinned CLI hits the DR-1 pin, host-auth credentials present, install directory admin-owned read-only, `curl -sI` = HTTP 200) | `prfrail-p121.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json` (explicit model `gpt-6-luna`, no `auto`) | `EXIT=0`, `ok=true`, `status=available`, `requestsUsed=1`, DURATION_MS=20821, `profileConfigHash=sha256:a718e384…379a67c` (identical to P112 C1-r2), `availability.json` SHA256=352B04FA…B7945 | **Passed** (1 paid, 19 remaining; see `03-run/probe-ledger.md`) |
| ② secret/BYOK confinement and injection: Windows local host; read-only precheck, zero probes | presence checks via `[Environment]::GetEnvironmentVariable(<KEY>,'Process')`; `cmdkey /list \| Select-String 'ProofRail'` | all five keys (`COPILOT_PROVIDER_TYPE/BASE_URL/API_KEY/MODEL/WIRE_API`) `PRESENT=False`; `ProofRail` credential targets = 0 | **R-1 not executable** (recorded as such; availability is never substituted for the confinement verdict) |
| ③ host-auth `prfrail run` end-to-end: not applicable - the assembly Step 6b freeze fails closed before dispatch (`runtime_agent.go:376` precedes `:465`), and the production assembly passes a zero-value Identity (`agent_runner_pinned_cli.go:294`), so the observation judges the operator token | not applicable (this slice submitted no `prfrail run`) | live guard evidence: both the name and the handle form are `REFUSED`, each reporting 5 mutation right(s) on the policy directory and its parent (`03-ce/ce3/ce3-00-guard-precheck.txt`); the digest `sha256:fa9d96f1…e41f72` differs from the P112 frozen value, authoritative root cause = the observation line carries the object FileID (`03-ce/ce3/ce3-03-digest-root-cause.md`); permits claimed = 0 (no run submitted, no run directory) | **Structurally not executable (fail-closed)** - attribution: P112 §3 / P85 T2/F01 / `docs/SECURITY.md` trust boundary / plan F2 (assembly does not wire the identity); never written as a pass |
| ④ three-state injection: not applicable - the three-state write/read face depends on child-process artifacts of a real run; no run means no artifact | not applicable | no artifact | **Structurally not executable** (same attribution as ③; P112 §2 wording carried over) |
| ⑤ metering checkable: not applicable - no real run means no `usage.json`, so strict decoding and R/C settlement cannot run; the `ai check` metering record does not substitute for the run-level contract | not applicable | no artifact | **Structurally not executable** (same attribution as ③) |
| ⑥ matrix comparison: not applicable - the contract is "the enforcement matrix equals the real argv", and the real argv exists only at dispatch, so there is no comparison object | not applicable | no real argv artifact; the narrow substitute (P109 assembly unit tests + the `runtime_agent.go:1505` injection surface) does not meet the literal contract and is only registered, never judged as a pass | **Structurally not executable** (same attribution as ③) |
| ⑦ three negative cases: not applicable - timeout / external stop / log truncation need a run in flight | not applicable | no artifact; KL-4 unobserved and the substitute premises C6/C7 equally unexecuted, so the premise does not hold | **Structurally not executable** (same attribution as ③; P112 §2 wording carried over) |

## 4 Four counterexample results

- **① conservation**: the elevated leg `TestP116AclRehearsalWindows` PASS 42.67s with no SKIP (the A-neg face); `elevated-summary.json` shows `ok=true` / `guardExit=0` / empty `residue`. "Zero dispatch" is fixed on the structural face: the `:376` freeze precedes `:465`, and permits claimed = 0, so it is never reported as an observed dispatch.
- **② identity regression**: non-elevated 19 PASS / 2 SKIP (both skipped for lack of elevation, recorded verbatim and moved into the elevated package); the elevated A1 legs PASS - `TestDeriveManagedIdentityTokenDedicatedSuccessWindows` 0.30s, `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` 0.40s; derivation failure means refusal, never a fallback to the operator token.
- **③ S1 same-identity control**: both the name and the handle form REFUSED, each reporting 5 mutation right(s); the digest is not equal across instances - P112 froze `sha256:3bc7b850…` against this slice's `fa9d96f1…`. **Root cause = the observation line carries the FileID, so cross-instance byte equality is structurally impossible while per-instance determinism is empirically proven** (authoritative root-cause file `03-ce/ce3/ce3-03-digest-root-cause.md`: two reruns on the same instance are identical, and a rebuild on the same path is not); **"cross-instance digest caliber correction" is registered as a sub-slice 5 reassessment candidate topic** (this slice changes neither the contract nor the directive).
- **④ platform equivalence**: every evidence item is Windows local-host; there is no VM and no cross-host equivalence claim; the CI ubuntu leg belongs to after the commit only (this slice is uncommitted).

## 5 Per-part predicate conclusions

- **P1 the assembly path really uses it**: does not hold. The `ProcessSpec` literal at `agent_runner_pinned_cli.go:294` carries no `Identity`, so the zero value is current; `AgentRunnerProcessConfig` (`agent_runner_replay_dispatcher.go:41-46`) has no identity field; the P115 report already recorded this wiring gap. The predicate is therefore directly false.
- **P2 the real dispatch face**: unreachable. The Step 6b freeze fails closed before the engine starts, permits claimed = 0, and there is no run directory; "zero dispatch" is fixed by the structural face and the mechanical check together.
- **P3 the seven acceptance items**: ① passed; ② is R-1; ③-⑦ structurally not executable. None of the seven is written as a pass.
- Counterexample-to-predicate mapping: ① conservation ⇐ the P2 zero-dispatch structural face; ② identity regression ⇐ the P3 premises "observation subject / never falls back"; ③ S1 same-identity control ⇐ the empirical evidence of the P1 identity-line gap; ④ platform equivalence ⇐ the legitimacy of the evidence platform for every reading.

| Overturn condition | Assessment |
|---|---|
| ① the managed process still runs with the operator token | not applicable: under branch A the managed process never starts (REFUSED at the Step 6b freeze, zero dispatch), so no "actually running" process exists |
| ② it judges the operator token yet returns nil | no triggering evidence: the observation entry never reaches the execution face and this slice has no reading on that path |
| ③ it still refuses after ACL provisioning and the attribution is not reproducible | no triggering evidence: both forms REFUSED with a constant attribution (5 mutation right(s) on the policy directory and its parent), and two reruns on the same instance produce an identical digest |
| ④ Step 6b passes yet any of the seven items is not executable | no triggering evidence: Step 6b did not pass (REFUSED at the freeze), so the premise does not hold |

### Candidate topic list (handed to sub-slice 5 for reassessment; this slice changes no directive)

- Topic 1: the three-class caliber for ⑤⑥⑦ remediation subjects (orchestration artifact / sub-agent output artifact / hard-boundary list), goal = precise fixation in directive §3.2 / §3.3; first execution in this slice, per-item registration in §7 "remediation subject registration".
- Topic 2: the orchestrator's script-means test - read-only queries and mechanical transforms (encoding / line endings / formatting / hashing / anchor extraction / ledger template write-back) are handled as tools and kept under `tmp/` until cleared; output carrying semantic content ⇒ dispatched to the owning role; a script that must be committed ⇒ goes through ② and the review chain.
- Topic 3: counterexample ③ cross-instance digest caliber correction (already registered, quoted) - the observation line carries the FileID ⇒ cross-instance byte equality is structurally impossible while per-instance determinism is empirically proven; the digest-equality criterion should become "determinism on the same directory instance + identical refusal cause", or use the refusal diagnostic text as the cross-instance control anchor.

## 6 Dead-code removal

- Target: `identityTestSealDirectory` in `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go` (P115 file line :231, zero calls across the package, confirmed a true positive by the user's 2026-12-11 review).
- Deletion surface = 19 (doc comment 4 lines + function body 14 + blank line 1); 999 LF → 980 LF; bytes 47875 → 46969 (−906 B); zero additions, zero edits.

| Stage | SHA256 | Bytes |
|---|---|---|
| Before | `281DDD24B8C3E8DE9A7B27ADE9B7F485015DF01120648A30894FD28BA12EB237` | 47875 |
| After | `9B41DF1C99D40A63129FBDAB596A21A8A9A7E177744052784655FC03DA39A355` | 46969 |

- The frozen hunk is in `02-impl/deadcode-removal.md` §2 (including `git diff --no-index --unified=4`, with an empty `+` side).
- Verification: gofmt output empty, `BUILD_EXIT=0`, `VET_EXIT=0`, `TEST_EXIT=0` (15 packages ok, FAIL 0), `VET_EXIT=0` under `GOOS=linux`; word-boundary residue count 0.
- Five retained objects checked: `identityTestSealDirectoryForDedicatedSubject` (:232), `identityTestRunICACLS` (:199), `identityTestCleanupResetACL` (:273), `identityTestBuiltinAdministratorsSS` (:56), `identityTestBuiltinSystemSID` (:57) all exist and are referenced.

## 7 Review-chain record

| Stage | Carrier | Rounds | Conclusion |
|---|---|---|---|
| ⑤ pre-review | `DeepSeek V4 Pro (deepseek)` | r1 + r2 | `PRE-REVIEW: PASS WITH FIXES` → `RE-REVIEW: PASS` |
| ⑥ independent scan | `MAI Code 2 Flash (copilot)` | r1 (quota 3, used 1, 2 left) | `INDEPENDENT SCAN: PASS` (no findings) |
| blind review | `GPT-5.3-Codex (copilot)` standard tier | r1 (counted separately, +1) | `BLIND: PASS WITH FIXES` (one Low, closed by ⑦ r2) |
| ⑦ final review | `GPT-5.3-Codex (copilot)` standard tier | r1 + r2 (quota 1+2, used 2) | `FINAL REVIEW: PASS WITH FIXES` → `RE-REVIEW: PASS` |

- Remediation mapping: ⑤ r1 F1 (Medium, incomplete carry of the counterexample ③ root cause) → CLOSED (the ③ row of seven-items gained the authoritative FileID pointer and the explicit wording); F2 (Low, deletion-surface arithmetic off by one) → CLOSED (parenthetical 13→14); F3 (Low, ce3-03 anchors slightly off) → CLOSED (re-cited the measured `:654` / `:807` / `:836` / `:848`); I1/I2 (Info) → adopted (probe three-requirement check, sub-slice 5 topic wording).
- Remediation mapping (cont.): the two ⑦ r1 Low items → CLOSED (the tester report keeps its original sentence and adds the orchestrator override note pointing at ce3-03; the ce4 closing sentence is updated to "the elevated leg completed and is green", consistent with the `elevated-summary.json` readings).
- Remediation-subject registration (supplementary discipline 2026-12-11; the six columns copy the `freedom-list.md` "orchestrator direct-fix registration" row by row):

| Artifact | Producing role | Fix nature | Triggering finding | Level | Registration |
|---|---|---|---|---|---|
| `03-run/seven-items.md` ③ row | ③ | mechanical correction (root-cause pointer switched to ce3-03 + FileID line numbers + explicit wording) | ⑤ r1 F1 | Medium | fixed by the orchestrator, no D recorded (user ruling 2026-12-11) |
| `02-impl/deadcode-removal.md` §1 | ② | arithmetic correction (function-body line count 13→14) | ⑤ r1 F2 | Low | fixed by the orchestrator |
| `03-ce/ce3/ce3-03-digest-root-cause.md` | orchestrator (authoring artifact) | line-number correction (FileIDAt :807/:836, observation-line rendering from :848) | ⑤ r1 F3 | Low | fixed by the orchestrator (authoring subject = the orchestrator, recorded in the report review-chain section) |
| `03-run/03-tester-report.md` | ③ | orchestrator override note appended (original text untouched verbatim) | ⑦ r1 L1 | Low | fixed by the orchestrator |
| `03-ce/ce4/ce4-platform-check.md` | ③ | closing-sentence status sync (elevated leg green) | ⑦ r1 L2 | Low | fixed by the orchestrator |

- Note: this slice's three-class caliber = orchestration artifacts fixed by the orchestrator directly; sub-agent output artifacts at Medium+ go to the producing role, while Low/Info or purely mechanical corrections may be fixed directly by the orchestrator and registered in `freedom-list.md`; hard-boundary list items of any level go to the corresponding sub-agent (this slice has zero orchestrator direct fixes on production code / test code / report prose). For orchestrator-authored evidence such as `03-ce/ce3/ce3-03-digest-root-cause.md` the authoring subject = the orchestrator, with mechanical capture + read-based attribution and no judgmental rewrite.
- Review originals are archived verbatim in the evidence pack `04-reviews/`; the five-section verbatim transcription of ⑥ follows (the fence holds the original text, prose outside the fence is not part of the transcription).

```sixstage
## Section A 范围

`INDEPENDENT SCAN: PASS`

盲隔离扫描实现面、七项口径、四反例、提升证据、账目及判定台账。

## Section B 发现

`(no findings)`

未发现能推翻本片证据包的材料性缺口；CE3 摘要漂移已如实保留，未冒充通过。

## Section C 证据与推理

- [实现文件](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go)：HEAD→现状精确为 `47875→46969` 字节、仅 `0 添加/19 删除`；SHA 与交付件一致；精确符号残留数为 `0`，保留函数、常量仍存在且被引用。
- 七项：①与 [availability.json](tmp/P121-S2-SG8-REVALIDATION/03-run/availability.json) 对齐，付费 `1`、剩余 `19`；②为 R-1；③–⑦均写结构性不可执行，未替代为 PASS。
- CE1：[提升摘要](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json) 为 `ok=true`、零 SKIP、零 residue。
- CE2：[非提升结果](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt) 为 `19 PASS/2 elevation-SKIP`；提升腿补绿；绝不回落由实现和测试共同证实。
- CE3：摘要包含路径、对象 FileID、DACL 等输入；[实现](internal/adapters/agent_runner_policy_write_guard_windows.go#L654) 与 [观测行](internal/adapters/agent_runner_policy_write_guard_windows.go#L807) 能支撑跨实例不恒等根因；同实例确定性及双形态 REFUSED 已实测。
- CE4 为纯 Windows 本机证据，无跨平台等价声称；P121 台账明确“不宣称解锁”，与判定式一致。

## Section D 可证伪性审计

上述结论可由现状残留、SHA、提升摘要、账目或台账回写逐项反驳。CE3 跨实例漂移是预期证据，若后续证明其拒因或双形态口径并非恒定，才构成判定缺陷。

## Section E 无法验证与推翻条件

未在本轮重新发起付费探针或提升进程；核验依赖原始捕获件。若精确调用残留非零、保留符号失效、提升摘要非绿、账目与可用性不一致，或台账改称解锁，即推翻 PASS。

INDEPENDENT SCAN: PASS
```

## 8 Metering and accounting

- Probes: total 20; this slice issued 1 (① host-auth availability), paid 1, 19 remaining; per-call accounting in `03-run/probe-ledger.md` (registered before execution, settled after).
- BYOK: zero probes (five keys `PRESENT=False` ⇒ R-1); permits claimed = 0; retries 0; no automatic retry.
- Deviations: R = 0, D = 0.
- GLM: `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 (batch1 / batch2 / batch3 all OK; batch3 reported one observation-level mirror deviation = the CN execution-point line lacked "never pass off the unexecuted as passed" ⇒ the orchestrator added the CN line back and the bilingual symmetry holds).
- Archival review: the orchestrator-fixed artifacts are listed item by item in the evidence pack `MANIFEST.md` §4 (fix nature + triggering finding); the `freedom-list.md` checksum has been recomputed in sync (53/53 all match).

## 9 Mechanical readings and gates

- SELFTEST: `SELFTEST: PASS 849/849`.
- Three scopes (at the ⑧b point): tree `changed=62` `TOTAL_FAIL=0`; index `changed=62` `TOTAL_FAIL=0`; ci `changed=4` `TOTAL_FAIL=0` (the local ci scope degrades to HEAD^1..HEAD, the authoritative coverage comes from tree / index, the same caliber as P120).
- G3(a) bilingual symmetry: report pair +254/-0 vs +254/-0 (all six shapes equal); ledger pair +19/-0 vs +19/-0; DEV_PLAN pair +1/-1 vs +1/-1.
- G4b `newCjk=516 unknown=[]` (whitelist=65); G7-b 124 artifact rows all resolvable; G7-f 2 sixstage fences compliant; G7-g the ③ dispatch row hit; G8-a 55 paths OK; G8-b 1 pack self-consistent (53/53 checksums all match).
- Go: `go build` / `go vet` / `go test ./...` all green (15 packages ok); npm contracts `pass 4 / fail 0` (fixtureCount 157).
- Encoding: 62 files G4a-compliant (.md / .ps1 BOM+LF, .json / .txt / .js / .raw / .go.txt without BOM+LF).
- Report pair 254/254 line-by-line five-shape zero mismatch; the artifacts fence 62 entries byte-identical (CN=EN).

> Reading scope: the G3(a) / G4b values converge with the §9 self text (246/506 before writing → 254/512 after convergence); the final value is whatever the gate prints (re-read and confirmed at ⑧b).

## 10 Boundary zero-touch declaration

- Directive v1.96, the s1-exit gate table, `docs/SECURITY.md`, `docs/CONTRACTS{,_EN}.md`, the README, `docs/t027/CHECKLIST_v101.md` and earlier, the P112-P120 reports and evidence packs, and the sessbridge repository are all untouched; zero S-G assertion rewrite.
- The only code change in this slice is the dead-code removal (`internal/adapters`, 1 file); on the docs side only the ledger P121 section, the DEV_PLAN P1.9 sub-slice 4 line, this report pair and the evidence pack changed.

## 11 Dispatch record

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① architecture | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | filled after the ⑩ receipt mechanical read |
| ② implementation | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | filled after the ⑩ receipt mechanical read |
| ③ testing | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: PASS WITH FINDINGS | filled after the ⑩ receipt mechanical read |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS WITH FIXES / RE-REVIEW: PASS | filled after the ⑩ receipt mechanical read |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | filled after the ⑩ receipt mechanical read |
| blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` | BLIND: PASS WITH FIXES | filled after the ⑩ receipt mechanical read |
| ⑦ final review | independent-reviewer | `GPT-5.3-Codex (copilot)` | FINAL REVIEW: PASS WITH FIXES / RE-REVIEW: PASS | filled after the ⑩ receipt mechanical read |
| GLM cross | deep-reasoner | `GLM-5.3-Flash (glm)` | ×3 all OK | filled after the ⑩ receipt mechanical read |
| ⑧ documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE (this row) | filled after the ⑩ receipt mechanical read |

## 12 Commit and CI

- Main commit `ea0a7f0` (chore, 62 files, +2414/-21) pushed to origin (9ee38b7..ea0a7f0, SSH, no gitee); scope = the dead-code removal (1 file) + the report pair + the evidence pack + the ledger pair + the DEV_PLAN pair.
- CI run `48698015374` (head `ea0a7f0`, attempt 1) success on both legs: both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=62`, `TOTAL_FAIL=0`; package-level ok: ubuntu Test 15 + Race 6, windows Test 15, FAIL 0 (the windows Race / Contract fixtures are skipped per runner.os as usual); first run green on both legs, §6.4 not triggered.
- The backfill commit is this commit (4 docs-only files: the report pair §12 + the ledger-pair completion records); its own CI run is observed only per §11.2, with no further commit.

## 13 Change list (artifacts)

```artifacts
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/00-briefing.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/02-impl/deadcode-removal.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-byok/00-byok-credential-recheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-byok/00-byok-credential-recheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-adapters-leg.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-guard-leg.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/01-guard-probe-source.go.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00-guard-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00-guard-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00b-guard-precheck-rerun.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00c-guard-precheck-altpath.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-01-digest-compare.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-02-samelayout.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-02b-sameinstance.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-03-digest-root-cause.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce4/ce4-platform-check.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/01-pinned-cli-recheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/01-pinned-cli-recheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/02-host-auth-credential-recheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/02-host-auth-credential-recheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/03-install-source-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/03-install-source-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/04-admin-install-dir-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/04-admin-install-dir-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/05-connectivity-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/05-connectivity-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/compose.ps1	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/precheck.ps1	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/01-stdout.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/01-stdout.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/02-stderr.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/02-stderr.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/03-tester-report.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/ai-install-source-proof.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/availability.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/chain-host.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/probe-ledger.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/seven-items.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/07-blind-review-01.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/README.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/elevated-a1-tests.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/elevated-guard-test.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/run-elevated.ps1	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/MANIFEST.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/SHA256SUMS.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/freedom-list.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/input-list.md	repo
docs/validation/s2-sg8-revalidation.md	repo
docs/validation/s2-sg8-revalidation_EN.md	repo
internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go	repo
```

DOCS: DONE
